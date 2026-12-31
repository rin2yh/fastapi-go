//go:build !arm64 && !amd64

package p25

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p24"
	"unsafe"
)

func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn325(m, a+5, l0, l1, l2)
	return b
}
func Fn1098(m *base.Module, l0 int32) int32 {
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
	c = Fn772(m, br, fK, fJ)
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
	Fn780(m, ok+8817, y, ok+2244)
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
	oF = m.G26
	if l0 == oF {
		goto aR
	}
	oG = m.G14
	if l0 == oG {
		goto aR
	}
	oH = m.G5
	if l0 != oH {
		goto cx
	}
aR:
	oI = m.G26
	fU = base.B2i32(l0 == oI)
cy:
	oK = m.G5
	if fU != 0 {
		goto cz
	}
	e = l0
	f = oK
aS:
	pw = m.G26
	if e == pw {
		goto aT
	}
	px = m.G14
	if e == px {
		goto aT
	}
	py = m.G5
	if e != py {
		goto cA
	}
aT:
	pz = m.G26
	gV = base.B2i32(e == pz)
cB:
	if gV != 0 {
		goto cC
	}
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cG
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[2])))
	ak = Fn769(m, pB)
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
	Fn746(m, cI)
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
	oy = m.G20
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
	d0 = Fn783(m, dZ)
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
	aW = Fn948(m, l0, bt, bt)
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
	oO = m.G20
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
	d3 = Fn783(m, d2)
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
	z = Fn772(m, bx, ge, gf)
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
	o5 = m.G13
	if gl == o5 {
		goto cU
	}
	o6 = m.G11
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
	oX = m.G20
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
	d5 = Fn783(m, d4)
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
	pl = Fn1035(m)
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
	o9 = m.G34
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_Format(m, pa, o8+107293, b+176)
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
	gu = 29282
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gt + gu
	pe = m.G34
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = m.Env.PyErr_Format(m, pf, gt+56032, b+192)
	a = m.M
	ph = m.G5
	G = d6
	H = ph
	I = aj
	goto c
c8:
	gu = 107829
	goto c9
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gA
	gH = m.G1
	if aY != 0 {
		goto da
	}
	gI = 29282
db:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gH + gI
	pp = m.G34
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_Format(m, pq, gH+56032, b+208)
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
	pn = Fn1038(m, pm, 2)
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
	gI = 107829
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
	A = Fn772(m, bJ, hu, hv)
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
	p1 = m.G13
	if hB == p1 {
		goto dl
	}
	p2 = m.G11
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
	r3 = m.G16
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = m.Env.PyErr_Format(m, r4, r2+10760, b+64)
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
	pJ = m.G33
	if g1 == pJ {
		goto du
	}
	pK = m.G5
	if al != pK {
		g2 = m.G1
		pL = *(*int32)(unsafe.Add(a, uint32(g1)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = g2 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = pL
		pM = m.G16
		pN = *(*int32)(unsafe.Add(a, uint32(pM)))
		pO = m.Env.PyErr_Format(m, pN, g2+29047, b)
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
	aZ = Fn772(m, bH, g7, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aZ
	Fn746(m, eb)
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
	Fn815(m, aZ, ec, ec)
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
	pW = m.G20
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
	eh = Fn783(m, eg)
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
	p5 = m.G34
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_Format(m, p6, p4+107293, b+128)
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
	hJ = 29282
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hI + hJ
	p8 = m.G34
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_Format(m, p9, hI+56032, b+144)
	a = m.M
	Q = ej
	goto d
dS:
	hJ = 107829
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
	qc = Fn1035(m)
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
	hT = 29282
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hS + hT
	qd = m.G34
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = m.Env.PyErr_Format(m, qe, hS+56032, b+160)
	a = m.M
	Q = ab
	goto d
dV:
	qg = m.T0[el].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	qh = Fn1038(m, qg, 2)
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
	hT = 107829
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
	qk = m.G20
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
	en = Fn783(m, em)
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
	qw = m.G23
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
	qC = m.G23
	if a4 == qC {
		bT = cV
		goto o
	}
	goto n
dK:
	iX = m.G1
	Fn780(m, iX+8817, 1507, iX+2244)
	a = m.M
	Fn941(m, am, b+240, b+232, b+236)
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
	B = Fn772(m, bV, i9, ja)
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
	qQ = m.G13
	if jf == qQ {
		goto em
	}
	qR = m.G11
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
	qL = m.G20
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
	eE = Fn783(m, eC)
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
	q1 = Fn1035(m)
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
	jA = 29282
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jz + jA
	q2 = m.G34
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_Format(m, q3, jz+56032, b+112)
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
	qU = m.G34
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = m.Env.PyErr_Format(m, qV, qT+107293, b+80)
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
	jn = 29282
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jm + jn
	qX = m.G34
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, jm+56032, b+96)
	a = m.M
	eH = eG
	goto ah
eH:
	jn = 107829
	goto eI
eB:
	q5 = m.T0[eL].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	q6 = Fn1038(m, q5, 2)
	a = m.M
	if 0 <= q6 {
		goto eJ
	}
	R = au
	S = O
	goto e
eC:
	jA = 107829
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
	q9 = m.G20
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	rb = m.Env.PyErr_GivenExceptionMatches(m, jZ, ra)
	a = m.M
	if rb == 0 {
		goto bC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eL:
	j0 = Fn783(m, eN)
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
	rl = m.G23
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
	rr = m.G23
	if a8 == rr {
		b2 = c6
		goto s
	}
	goto r
eP:
	kr = m.G1
	Fn780(m, kr+8817, 1510, kr+2244)
	a = m.M
	Fn941(m, as, b+224, b+244, b+228)
	a = m.M
	da = 0
	a9 = 1512
	w = Fn948(m, e, da, da)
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
	ry = m.G33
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
	aw = Fn948(m, e, b5, b5)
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
	kA = Fn963(m, rI)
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
	ca = Fn772(m, aI, de, dd)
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
	rL = m.G20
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
	kG = Fn783(m, e0)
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
	Fn805(m, rO, rP, rQ, rR)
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
	rU = m.G20
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = m.Env.PyErr_GivenExceptionMatches(m, kO, rV)
	a = m.M
	if rW == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fm:
	kP = Fn783(m, e1)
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
	sa = m.G11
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
	sf = m.G26
	if i == sf {
		goto bW
	}
	sg = m.G14
	if i == sg {
		goto bW
	}
	sh = m.G5
	if i != sh {
		goto fr
	}
bW:
	si = m.G26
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
	x = Fn948(m, i, ds, ds)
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
	bf = Fn948(m, i, fb, fb)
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
	sm = m.G33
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
	mc = Fn963(m, sw)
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
	sI = m.G33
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
	sz = m.G20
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
	fd = Fn783(m, fc)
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
	sE = m.G20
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
	mw = Fn783(m, fe)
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
	C = Fn772(m, ch, mG, mF)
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
	sM = m.G13
	if mN == sM {
		goto f0
	}
	sN = m.G11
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
	no = Fn962(m, aK, s8)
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
	sX = Fn1035(m)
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
	m5 = 29282
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m4 + m5
	sY = m.G34
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = m.Env.PyErr_Format(m, sZ, m4+56032, b+48)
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
	sQ = m.G34
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = m.Env.PyErr_Format(m, sR, sP+107293, b+16)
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
	mV = 29282
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mU + mV
	sT = m.G34
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = m.Env.PyErr_Format(m, sU, mU+56032, b+32)
	a = m.M
	g = fh
	h = ag
	goto a
gh:
	mV = 107829
	goto gi
gb:
	m6 = 0
	s1 = m.T0[fj].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	s2 = Fn1038(m, s1, 2)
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
	m5 = 107829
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
	ay = Fn769(m, te)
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
	tB = Fn1016(m, c, cv, j, cv)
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
	az = Fn769(m, tr)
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
	bl = Fn772(m, aM, dB, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bl
	Fn746(m, cr)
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
	tn = Fn1026(m, aL, bl)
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
	bo = Fn772(m, aO, dD, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bo
	Fn746(m, ct)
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
	tA = Fn1026(m, aN, bo)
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
func Fn2568(m *base.Module, l0 int32) int32 {
	a := m.M
	var p0, v, p1, eF, p2, p3, p4, eG, eH, dm, dH, eI, eJ, eK, eL, eM int32
	var eN, dI, p5, p6, p7, p8, dJ, eO, dK, eP, p9, eQ, dL, qa, eR, qb int32
	var eS, eT, eU, eV, eW, eX, eY, dM, I, b1, eZ, e0, dN, qc, qd, bB int32
	var dn, bf, qe, qf, e1, e2, qg, e3, e4, dO, b2, qh, qi, dP, do, dQ int32
	var dR, dp, dq, dS, dT, dr, dU, qj, qk, e5, e6, ds, ql, dt, e7, e8 int32
	var qm, e9, fa, dV, du, fb, qn, fc, fd, dW, dX, fe, ff, fg, fh, fi int32
	var dY, dZ, qo, qp, qq, fj, L, qr, fk, qs, fl, R, qt, fm, qu, fn int32
	var qv, fo, qw, fp, qx, fq, qy, fr, qz, fs, qA, ft, qB, qC, fu, b3 int32
	var fv, fw, fx, fy, qD, qE, d0, qF, qG, qH, fz, fA, fB, qI, qJ, qK int32
	var qL, d1, qM, qN, qO, qP, d2, qQ, qR, fC, qS, qT, qU, qV, qW, qX int32
	var qY, qZ, q0, q1, N, q2, fD, q3, q4, bC, fE, fF, q5, q6, q7, fG int32
	var fH, d3, q8, q9, bD, fI, ra, rb, rc, fJ, fK, d4, rd, re, bE, fL int32
	var rf, rg, rh, fM, fN, dv, ri, rj, bF, fO, rk, rl, rm, fP, fQ, d5 int32
	var rn, ro, rp, O, fR, fS, dw, fT, bG, fU, rq, rr, rs, fV, fW, bH int32
	var fX, rt, ru, rv, fY, fZ, f0, f1, f2, rw, rx, bg, f3, ry, f4, bI int32
	var f5, rz, rA, rB, f6, f7, f8, f9, ga, rC, rD, bh, gb, rE, gc, bJ int32
	var gd, rF, rG, rH, ge, gf, gg, gh, gi, rI, rJ, bi, gj, rK, gk, bK int32
	var gl, rL, rM, rN, gm, gn, gp, gq, gr, rO, rP, bj, gs, rQ, rR, bL int32
	var gt, gu, rS, rT, rU, gv, gw, gx, gy, gz, rV, rW, bk, gA, rX, gB int32
	var bM, gC, rY, rZ, r0, gD, gE, gF, gG, r1, r2, at, r3, gH, r4, gI int32
	var r5, r6, bl, gJ, gK, gL, gM, r7, r8, r9, gN, gO, d6, sa, sb, sc int32
	var sd, se, sf, au, sg, gP, sh, gQ, si, sj, bN, gR, gS, sk, sl, bO int32
	var gT, gU, gV, gW, sm, sn, so, gX, gY, b4, sp, sq, sr, ss, bm, st int32
	var gZ, g0, su, sv, sw, g1, g2, b5, sx, sy, sz, sA, av, sB, sC, d7 int32
	var g3, g4, g5, sD, sE, sF, g6, g7, b6, sG, sH, sI, sJ, bn, sK, g8 int32
	var g9, sL, sM, sN, ha, hb, b7, sO, sP, sQ, sR, bo, sS, hc, hd, sT int32
	var sU, sV, he, hf, b8, sW, sX, sY, sZ, bp, s0, hg, hh, s1, s2, s3 int32
	var hi, hj, hk, dx, s4, hl, s5, s6, b, dy, b9, s7, s8, s9, ta, J int32
	var tb, dz, tc, td, hm, te, tf, hn, tg, th, ti, tj, tk, ho, tl, tm int32
	var hp, hq, hr, hs, ht, ca, tn, to, tp, tq, aw, tr, ts, tt, tu, hu int32
	var tv, tw, hv, hw, hx, hy, hz, cb, tx, ty, tz, tA, S, tB, tC, d8 int32
	var hA, tD, tE, tF, hB, tG, tH, hC, hD, hE, hF, hG, cc, tI, tJ, tK int32
	var tL, ax, tM, tN, tO, tP, hH, tQ, tR, hI, hJ, hK, hL, hM, cd, tS int32
	var tT, tU, tV, T, tW, tX, d9, hN, tY, tZ, t0, hO, t1, t2, hP, hQ int32
	var hR, hS, hT, ce, t3, t4, t5, t6, ay, t7, t8, t9, ua, hU, ub, uc int32
	var hV, hW, hX, hY, hZ, cf, ud, ue, uf, ug, az, uh, ui, uj, uk, h0 int32
	var ul, um, h1, h2, h3, h4, h5, cg, un, uo, up, uq, aA, ur, us, ut int32
	var uu, h6, uv, uw, h7, h8, h9, ia, ib, ch, ux, uy, uz, uA, aB, uB int32
	var uC, uD, uE, ic, uF, uG, id, ie, ig, ih, ii, ci, uH, uI, uJ, uK int32
	var U, uL, uM, ea, ij, uN, uO, uP, ik, uQ, uR, il, im, in, io, ip int32
	var cj, uS, uT, uU, uV, V, uW, uX, eb, iq, uY, uZ, u0, ir, u1, u2 int32
	var is, it, iu, iv, iw, ck, u3, u4, u5, u6, aC, u7, u8, u9, va, ix int32
	var vb, vc, iy, iz, iA, iB, iC, cl, vd, ve, vf, vg, aD, vh, vi, vj int32
	var vk, iD, vl, vm, iE, iF, iG, iH, iI, cm, vn, vo, vp, vq, aE, vr int32
	var vs, vt, vu, iJ, vv, vw, iK, iL, iM, iN, iO, cn, vx, vy, vz, vA int32
	var aF, vB, vC, vD, vE, iP, vF, vG, iQ, iR, iS, iT, iU, co, vH, vI int32
	var vJ, vK, aG, vL, vM, vN, vO, iV, vP, vQ, iW, iX, iY, iZ, i0, cp int32
	var vR, vS, vT, vU, aH, vV, vW, vX, vY, i1, vZ, v0, i2, i3, i4, i5 int32
	var i6, cq, v1, v2, v3, v4, aI, v5, v6, v7, v8, i7, v9, wa, i8, i9 int32
	var ja, jb, jc, cr, wb, wc, wd, we, aJ, wf, wg, wh, wi, jd, wj, wk int32
	var je, jf, jg, jh, ji, cs, wl, wm, wn, wo, aK, wp, wq, wr, ws, jj int32
	var wt, wu, jk, jl, jm, jn, jo, ct, wv, ww, wx, wy, aL, wz, wA, wB int32
	var wC, jp, wD, wE, jq, jr, js, jt, ju, cu, wF, wG, wH, wI, aM, wJ int32
	var wK, wL, wM, jv, wN, wO, jw, jx, jy, jz, jA, cv, wP, wQ, wR, wS int32
	var W, wT, wU, ec, jB, wV, wW, wX, jC, wY, wZ, jD, jE, jF, jG, jH int32
	var cw, w0, w1, w2, w3, aN, w4, w5, w6, w7, jI, w8, w9, jJ, jK, jL int32
	var jM, jN, cx, xa, xb, xc, xd, aO, xe, xf, xg, xh, jO, xi, xj, jP int32
	var jQ, jR, jS, jT, cy, xk, xl, xm, xn, X, xo, xp, ed, jU, xq, xr int32
	var xs, jV, xt, xu, jW, jX, jY, jZ, j0, cz, xv, xw, xx, xy, aP, xz int32
	var xA, xB, xC, j1, xD, xE, j2, j3, j4, j5, j6, cA, xF, xG, xH, xI int32
	var aQ, xJ, xK, xL, xM, j7, xN, xO, j8, j9, ka, kb, kc, cB, xP, xQ int32
	var xR, xS, aR, xT, xU, xV, xW, kd, xX, xY, ke, kf, kg, kh, ki, cC int32
	var xZ, x0, x1, x2, aS, x3, x4, x5, x6, kj, x7, x8, kk, kl, km, kn int32
	var ko, cD, x9, ya, yb, yc, aT, yd, ye, yf, yg, kp, yh, yi, kq, kr int32
	var ks, kt, ku, cE, yj, yk, yl, ym, aU, yn, yo, yp, yq, kv, yr, ys int32
	var kw, kx, ky, kz, kA, cF, yt, yu, yv, yw, aV, yx, yy, yz, yA, kB int32
	var yB, yC, kC, kD, kE, kF, kG, cG, yD, yE, yF, yG, aW, yH, yI, yJ int32
	var yK, kH, yL, yM, kI, kJ, kK, kL, kM, cH, yN, yO, yP, yQ, Y, yR int32
	var yS, ee, kN, yT, yU, yV, kO, yW, yX, kP, kQ, kR, kS, kT, cI, yY int32
	var yZ, y0, y1, Z, y2, y3, ef, kU, y4, y5, y6, kV, y7, y8, kW, kX int32
	var kY, kZ, k0, cJ, y9, za, zb, zc, aa, zd, ze, eg, k1, zf, zg, zh int32
	var k2, zi, zj, k3, k4, k5, k6, k7, cK, zk, zl, zm, zn, ab, zo, zp int32
	var eh, k8, zq, zr, zs, k9, zt, zu, la, lb, lc, ld, le, cL, zv, zw int32
	var zx, zy, ac, zz, zA, ei, lf, zB, zC, zD, lg, zE, zF, lh, li, lj int32
	var lk, ll, cM, zG, zH, zI, zJ, ad, zK, zL, ej, lm, zM, zN, zO, ln int32
	var zP, zQ, lo, lp, lq, lr, ls, cN, zR, zS, zT, zU, ae, zV, zW, ek int32
	var lt, zX, zY, zZ, lu, z0, z1, lv, lw, lx, ly, lz, cO, z2, z3, z4 int32
	var z5, aX, z6, z7, z8, z9, lA, Aa, Ab, lB, lC, lD, lE, lF, cP, Ac int32
	var Ad, Ae, Af, af, Ag, Ah, el, lG, Ai, Aj, Ak, lH, Al, Am, lI, lJ int32
	var lK, lL, lM, cQ, An, Ao, Ap, Aq, ag, Ar, As, em, lN, At, Au, Av int32
	var lO, Aw, Ax, lP, lQ, lR, lS, lT, cR, Ay, Az, AA, AB, aY, AC, AD int32
	var AE, AF, lU, AG, AH, lV, lW, lX, lY, lZ, AI, l1, en, AJ, bq, AK int32
	var AL, br, AM, AN, AO, l2, AP, AQ, l3, l4, l5, l6, l7, l8, l9, AR int32
	var AS, ma, AT, bs, AU, mb, mc, AV, AW, AX, md, me, mf, mg, AY, AZ int32
	var bP, mh, eo, z, mi, mj, mk, n, ml, mm, bQ, u, mn, mo, mp, mq int32
	var A0, c, mr, ms, mt, mu, mv, mw, mx, A1, A2, my, mz, dA, d, cS int32
	var A3, A4, A5, A6, P, A7, A8, A9, ep, mA, Ba, Bb, Bc, mB, Bd, Be int32
	var mC, mD, mE, mF, cT, Bf, Bg, Bh, Bi, Q, Bj, Bk, Bl, eq, mG, Bm int32
	var Bn, Bo, mH, Bp, Bq, mI, mJ, mK, mL, cU, Br, Bs, Bt, Bu, aZ, Bv int32
	var Bw, Bx, By, mM, Bz, BA, mN, mO, mP, mQ, cV, BB, BC, BD, BE, a0 int32
	var BF, BG, BH, BI, mR, BJ, BK, mS, mT, mU, mV, cW, BL, BM, BN, BO int32
	var a1, BP, BQ, BR, BS, mW, BT, BU, mX, mY, mZ, m0, cX, BV, BW, BX int32
	var BY, ah, BZ, B0, er, m1, B1, B2, B3, m2, B4, B5, m3, m4, m5, m6 int32
	var m7, C, m8, B6, B7, B8, m9, B9, Ca, Cb, na, Cc, Cd, Ce, nb, Cf int32
	var Cg, Ch, Ci, Cj, Ck, nc, Cl, Cm, nd, ne, nf, ng, cY, Cn, Co, Cp int32
	var Cq, a2, Cr, Cs, Ct, Cu, nh, Cv, Cw, ni, nj, nk, nl, cZ, Cx, Cy int32
	var Cz, CA, a3, CB, CC, CD, CE, nm, CF, CG, nn, no, np, nq, ai, es int32
	var CH, CI, CJ, CK, c0, CL, CM, CN, CO, aj, CP, c1, CQ, CR, CS, nr int32
	var CT, CU, ns, nt, nu, nv, ak, et, CV, CW, CX, CY, c2, CZ, C0, C1 int32
	var C2, al, C3, c3, C4, C5, C6, nw, C7, C8, nx, ny, nz, nA, c4, C9 int32
	var Da, Db, Dc, a4, Dd, De, Df, Dg, nB, Dh, Di, nC, nD, nE, nF, c5 int32
	var Dj, Dk, Dl, Dm, am, Dn, Do, eu, nG, Dp, Dq, Dr, nH, Ds, Dt, nI int32
	var nJ, nK, nL, c6, Du, Dv, Dw, Dx, an, Dy, Dz, ev, nM, DA, DB, DC int32
	var nN, DD, DE, nO, nP, nQ, nR, c7, DF, DG, DH, DI, ao, DJ, DK, ew int32
	var nS, DL, DM, DN, nT, DO, DP, nU, nV, nW, nX, ap, ex, DQ, DR, DS int32
	var DT, c8, DU, DV, DW, DX, aq, DY, c9, DZ, D0, D1, nY, D2, D3, nZ int32
	var n0, n1, n2, da, D4, D5, D6, D7, a5, D8, D9, Ea, Eb, n3, Ec, Ed int32
	var n4, n5, n6, n7, db, Ee, Ef, Eg, Eh, a6, Ei, Ej, Ek, El, n8, Em int32
	var En, n9, oa, ob, oc, dc, Eo, Ep, Eq, Er, a7, Es, Et, Eu, Ev, od int32
	var Ew, Ex, oe, of, og, oh, dd, Ey, Ez, EA, EB, a8, EC, ED, EE, EF int32
	var oi, EG, EH, oj, ok, ol, om, de, EI, EJ, EK, EL, a9, EM, EN, EO int32
	var EP, on, EQ, ER, oo, op, oq, or, ES, ET, ba, EU, os, ot, ou, ov int32
	var EV, EW, EX, ow, ox, oy, oz, oA, oB, oC, oD, EY, EZ, bR, ey, oE int32
	var A, oF, oG, oH, B, oI, oJ, K, oK, df, oL, oM, E0, D, oN, oO int32
	var E1, E2, oP, oQ, ez, ar, oR, dg, E3, E4, E5, E6, as, E7, E8, E9 int32
	var Fa, Fb, oS, Fc, Fd, oT, oU, oV, oW, Fe, Ff, bb, oX, oY, oZ, o0 int32
	var o1, o2, Fg, o3, o4, o5, o6, Fh, Fi, Fj, o7, o8, o9, pa, pb, pc int32
	var pd, pe, bS, pf, pg, Fk, Fl, Fm, ph, pi, pj, pk, pl, pm, w, x int32
	var y, pn, po, pp, eA, g, h, i, j, pq, k, pr, E, F, G, H int32
	var ps, bT, bU, bt, bu, bv, bw, pt, pu, pv, pw, px, py, bc, bd, be int32
	var pz, pA, pB, pC, pD, pE, pF, o, l, p, q, r, s, t, pG, pH int32
	var bV, bW, bX, bY, bZ, b0, pI, pJ, dh, di, dj, dk, dl, dB, dC, dD int32
	var dE, dF, pK, pL, bx, by, bz, bA, pM, pN, pO, pP, pQ, pR, pS, Fn int32
	var Fo, Fp, eB, eC, pT, pU, e, f, Fq, pV, Fr, Fs, eD, pW, dG, Ft int32
	var pX, pY, Fu, Fv, Fw, Fx, Fy, Fz, pZ, eE int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = p9, st, sB, sK, sS, s0, tb, tr, tB, tM, tW, t7, uh, ur, uB, uL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uW, u7, vh, vr, vB, vL, vV, v5, wf, wp, wz, wJ, wT, w4, xe, xo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xz, xJ, xT, x3, yd, yn, yx, yH, yR, y2, zd, zo, zz, zK, zV, z6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ag, Ar, AC, AU, A7, A8, Bj, Bk, Bv, BF, BP, BZ, Cr, CB, CP, C3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Dd, Dn, Dy, DJ, DY, D8, Ei, Es, EC, EM, EU, E7, E8, Fg
	p0 = m.G0
	v = p0 - 256
	m.G0 = v
	p1 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[23])))
	if eF == 0 {
		goto bG
	}
	if eF != l0 {
		goto bH
	}
	eE = 0
t:
	m.G0 = v + 256
	return eE
bG:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eG {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eG + 1
bI:
	eH = m.G1
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[23]))) = l0
	dm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[24]))) = dm
	dH = 0
	if dm != 0 {
		goto bJ
	}
	e = dH
	f = 1
a:
	Fq = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[23])))
	if pV == 0 {
		goto bK
	}
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[24])))
	if e^1|base.B2i32(Fs == 0) != 0 {
		dG = pV
		goto bL
	}
	eD = m.G1
	Fn2591(m, eD+73104, f, eD+2886)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[23])))
	if pW == 0 {
		goto h
	}
	dG = pW
bL:
	Ft = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[23]))) = 0
	pX = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < pX {
		goto h
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = pY
	if pY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
h:
	Fy = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[23])))
	if Fz != 0 {
		goto bM
	}
	pZ = -1
bN:
	eE = pZ
	goto t
bH:
	p2 = m.G1
	p3 = m.G6
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	m.Env.PyErr_SetString(m, p4, p2+106017)
	a = m.M
	eE = -1
	goto t
bJ:
	eI = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < eI {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = eI + 1
bO:
	eJ = m.G1
	eK = m.Env.PyImport_AddModuleRef(m, eJ+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[25]))) = eK
	if eK == 0 {
		e = dH
		f = 1
		goto a
	}
	eL = m.G1
	eM = m.Env.PyImport_AddModuleRef(m, eL+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[26]))) = eM
	if eM == 0 {
		e = dH
		f = 1
		goto a
	}
	eN = 0
	dI = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[23])))
	p6 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[25])))
	p7 = m.Env.PyObject_SetAttrString(m, p5, dI+88977, p6)
	a = m.M
	if !(eN <= p7) {
		e = eN
		f = 1
		goto a
	}
	p8 = m.G7
	dJ = *(*int32)(unsafe.Add(a, uint32(p8)))
	if dJ&-65536 == 51314688 {
		goto bP
	}
	eO = 16
	*(*int32)(unsafe.Add(a, uint32(v+32))) = int32(uint32(dJ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(v+36))) = int32(uint32(dJ)>>(uint(eO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 64424509443
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = dK + 73109
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = dK + 58431
	eP = v + 48
	p9 = m.Env.PyOS_snprintf(m, eP, int32(200), dK+79963, v+eO)
	a = m.M
	eQ = 1
	dL = 0
	qa = m.Env.PyErr_WarnEx(m, dL, eP, eQ)
	a = m.M
	if qa < dL {
		e = dL
		f = eQ
		goto a
	}
bP:
	eR = 0
	qb = m.G1
	eS = m.Env.PyTuple_New(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[27]))) = eS
	if eS == 0 {
		e = eR
		f = 1
		goto a
	}
	eT = 0
	eU = m.G1
	eV = m.Env.PyBytes_FromStringAndSize(m, eU+107829, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[28]))) = eV
	if eV == 0 {
		e = eT
		f = 1
		goto a
	}
	eW = 0
	eX = m.G1
	eY = m.Env.PyUnicode_FromStringAndSize(m, eX+107829, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[29]))) = eY
	if eY == 0 {
		e = eW
		f = 1
		goto a
	}
	dM = 0
	I = m.Env.PyBytes_FromStringAndSize(m, dM, int32(10129))
	a = m.M
	if I == dM {
		e = dM
		f = 1
		goto a
	}
	b1 = I + 16
	eZ = 0
	e0 = eZ
	dN = eZ
bQ:
	qc = m.G1
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(qc+231760+dN))))
	bB = e0
	dn = qd | 65280
	bf = dN + 1
bR:
	if dn&1 == 0 {
		goto bS
	}
	qe = m.G1
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(qe+231760+bf))))
	*(*uint8)(unsafe.Add(a, uint32(b1+bB))) = uint8(qf)
	e1 = 1
	dp = bB + e1
	dq = bf + e1
bT:
	if 10129 <= uint32(dp) {
		goto bU
	}
	if dn&512 == 0 {
		e0 = dp
		dN = dq
		goto bQ
	}
	bB = dp
	dn = int32(uint32(dn) >> 1)
	bf = dq
	goto bR
bU:
	if dq != 6805 {
		goto bV
	}
	dS = 0
	dT = dS
	dr = dS
	dU = dS
bW:
	qj = m.G1
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(qj+229888+dr))))
	e5 = qk & 1023
	e6 = 0
	ds = m.Env.PyUnicode_DecodeUTF8(m, b1+dT, e5, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = ds
	if ds == e6 {
		dt = ds
		goto u
	}
	if uint32(dU) < 46 {
		dt = ds
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, v+48)
	a = m.M
	ql = *(*int32)(unsafe.Add(a, uint32(v)+48))
	dt = ql
u:
	if dt != 0 {
		goto bX
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	e = 0
	f = 1
	goto a
bS:
	e2 = bf + 2
	qg = m.G1
	e3 = qg + 231760 + bf
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(e3))))
	dO = e4 & 255
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e3+1))))
	if e4 <= -1 {
		goto bY
	}
	dP = e2
	do = b2
	dQ = dO
w:
	dR = do + 3
	if dR == 0 {
		goto bZ
	}
	base.MemoryCopy(m, b1+bB, b1+(bB-(dQ+do))+-3, dR)
bZ:
	dp = dR + bB
	dq = dP
	goto bT
bY:
	if !(base.I32_extend8_s(b2) < 0) {
		dP = e2
		do = b2 & 31
		dQ = b2<<2&384 + dO
		goto w
	}
	qh = m.G1
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(qh+231760+bf+2))))
	dP = bf + 3
	do = qi
	dQ = b2<<7&16256 + dO
	goto w
bV:
	Fn = m.G1
	Fo = m.G6
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)))
	m.Env.PyErr_SetString(m, Fp, Fn+78467)
	a = m.M
	eB = 0
	eC = 1
	pT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < pT {
		e = eB
		f = eC
		goto a
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = pU
	if pU != 0 {
		e = eB
		f = eC
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = eB
	f = eC
	goto a
b0:
	dV = e9
	du = -288
b1:
	fb = m.G1
	qn = int32(*(*uint16)(unsafe.Add(a, uint32(fb+231472+du+288))))
	fc = qn & 511
	fd = m.Env.PyBytes_FromStringAndSize(m, b1+dV, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb+931268+du+2436))) = fd
	if fd != 0 {
		goto b2
	}
	dW = 0
	dX = 1
	fe = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fe {
		e = dW
		f = dX
		goto a
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ff
	if ff != 0 {
		e = dW
		f = dX
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = dW
	f = dX
	goto a
bX:
	qm = m.G1
	*(*int32)(unsafe.Add(a, uint32(qm+931268+dr+572))) = dt
	e9 = dT + e5
	fa = dU + 1
	if fa != 394 {
		dT = e9
		dr = dr + 4
		dU = fa
		goto bW
	}
	goto b0
b3:
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fh {
		goto x
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fi
	if fi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	dY = 572
b4:
	dZ = 1
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo+931268+dY)))
	qq = m.Env.PyObject_Hash(m, qp)
	a = m.M
	if qq == -1 {
		goto b5
	}
	fj = dY + 4
	if fj != 2436 {
		dY = fj
		goto b4
	}
	L = 0
	qr = m.G1
	fk = m.Env.PyLong_FromLong(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[30]))) = fk
	if fk == L {
		e = L
		f = dZ
		goto a
	}
	qs = m.G1
	fl = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[31]))) = fl
	if fl == 0 {
		e = L
		f = dZ
		goto a
	}
	R = 1
	qt = m.G1
	fm = m.Env.PyLong_FromLong(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[32]))) = fm
	if fm == 0 {
		e = L
		f = R
		goto a
	}
	qu = m.G1
	fn = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[33]))) = fn
	if fn == 0 {
		e = L
		f = R
		goto a
	}
	qv = m.G1
	fo = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[34]))) = fo
	if fo == 0 {
		e = L
		f = R
		goto a
	}
	qw = m.G1
	fp = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[35]))) = fp
	if fp == 0 {
		e = L
		f = R
		goto a
	}
	qx = m.G1
	fq = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[36]))) = fq
	if fq == 0 {
		e = L
		f = R
		goto a
	}
	qy = m.G1
	fr = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[37]))) = fr
	if fr == 0 {
		e = L
		f = R
		goto a
	}
	qz = m.G1
	fs = m.Env.PyLong_FromLong(m, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[38]))) = fs
	if fs == 0 {
		e = L
		f = R
		goto a
	}
	qA = m.G1
	ft = m.Env.PyLong_FromLong(m, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[39]))) = ft
	if ft == 0 {
		e = L
		f = R
		goto a
	}
	qB = m.Env.PyErr_Occurred(m)
	a = m.M
	if qB != 0 {
		goto f
	}
	qC = m.G8
	*(*int32)(unsafe.Add(a, uint32(v))) = qC
	fu = 1
	b3 = m.Env.PyTuple_Pack(m, fu, v)
	a = m.M
	if b3 == 0 {
		goto b6
	}
	fv = m.G1
	fw = Fn2569(m, 0, fv+742672, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[40]))) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fx {
		d0 = fw
		goto b7
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fy
	if fy != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
b8:
	qD = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[40])))
	d0 = qE
b7:
	if d0 != 0 {
		fz = d0
		goto y
	}
b6:
	qF = m.Env.PyErr_Occurred(m)
	a = m.M
	if qF == 0 {
		goto b9
	}
	e = 1
	f = fu
	goto a
b2:
	fg = du + 4
	if fg != 0 {
		dV = dV + fc
		du = fg
		goto b1
	}
	goto b3
f:
	pS = 1
	e = pS
	f = pS
	goto a
l:
	if bA == 0 {
		goto o
	}
	pM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pM {
		goto o
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pN
	if pN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
o:
	if bz == 0 {
		goto p
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pO {
		goto p
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pP
	if pP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
p:
	if by == 0 {
		e = N
		f = bx
		goto a
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pQ {
		e = N
		f = bx
		goto a
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pR
	if pR != 0 {
		e = N
		f = bx
		goto a
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	e = N
	f = bx
	goto a
z:
	pK = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pK {
		bx = dB
		by = dC
		bz = dD
		bA = dF
		goto l
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = pL
	if pL != 0 {
		bx = dB
		by = dC
		bz = dD
		bA = dF
		goto l
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	bx = dB
	by = dC
	bz = dD
	bA = dF
	goto l
m:
	if dk == 0 {
		bx = dh
		by = di
		bz = dj
		bA = dl
		goto l
	}
	dB = dh
	dC = di
	dD = dj
	dE = dk
	dF = dl
	goto z
n:
	pI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pI {
		dh = bV
		di = bW
		dj = bX
		dk = bZ
		dl = b0
		goto m
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = pJ
	if pJ != 0 {
		dh = bV
		di = bW
		dj = bX
		dk = bZ
		dl = b0
		goto m
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	dh = bV
	di = bW
	dj = bX
	dk = bZ
	dl = b0
	goto m
d:
	pG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pG {
		goto A
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pH
	if pH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if r == 0 {
		dh = o
		di = p
		dj = q
		dk = s
		dl = t
		goto m
	}
	bV = o
	bW = p
	bX = q
	bY = r
	bZ = s
	b0 = t
	goto n
B:
	pF = 0
	o = pA
	l = pB
	p = pC
	q = pD
	r = pF
	s = pF
	t = pE
	goto d
i:
	pz = 0
	pA = bc
	pB = bd
	pC = be
	pD = pz
	pE = pz
	goto B
C:
	py = 0
	o = pt
	l = pu
	p = pv
	q = pw
	r = px
	s = py
	t = py
	goto d
j:
	pt = bt
	pu = bu
	pv = bv
	pw = 0
	px = bw
	goto C
k:
	bc = bT
	bd = bU
	be = 0
	goto i
D:
	e = 1
	f = 26
	goto a
g:
	ps = 0
	bV = E
	bW = ps
	bX = ps
	bY = F
	bZ = G
	b0 = H
	goto n
b:
	pr = 0
	E = k
	F = b
	G = pr
	H = pr
	goto g
c:
	pq = 0
	bV = g
	bW = pq
	bX = h
	bY = i
	bZ = pq
	b0 = j
	goto n
E:
	eA = 0
	bV = pn
	bW = eA
	bX = po
	bY = pp
	bZ = eA
	b0 = eA
	goto n
e:
	o = w
	l = n
	p = x
	q = 0
	r = u
	s = c
	t = y
	goto d
b5:
	e = 0
	f = dZ
	goto a
y:
	fA = m.G1
	fB = Fn2569(m, fz, fA+742760, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[41]))) = fB
	if fB != 0 {
		goto ca
	}
	qI = m.Env.PyErr_Occurred(m)
	a = m.M
	if qI != 0 {
		goto f
	}
ca:
	qJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qJ != 0 {
		goto f
	}
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[42])))
	if qL == 0 {
		goto cb
	}
	d1 = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[23])))
	qN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[43])))
	qO = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[44])))
	qP = m.Env.PyObject_SetAttr(m, qM, qN, qO)
	a = m.M
	if qP < 0 {
		goto f
	}
cb:
	d2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if d2 == 0 {
		goto f
	}
	qQ = m.G1
	qR = m.Env.PyDict_GetItemString(m, d2, qQ+73109)
	a = m.M
	if qR != 0 {
		goto cc
	}
	fC = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[23])))
	qT = m.Env.PyDict_SetItemString(m, d2, fC+73109, qS)
	a = m.M
	if qT < 0 {
		goto f
	}
cc:
	qU = Fn2570(m)
	a = m.M
	if qU < 0 {
		goto f
	}
	qV = Fn2571(m)
	a = m.M
	if qV < 0 {
		goto f
	}
	qW = Fn2572(m)
	a = m.M
	if qW < 0 {
		goto f
	}
	qX = Fn2573(m)
	a = m.M
	if qX < 0 {
		goto f
	}
	qY = Fn2574(m)
	a = m.M
	if qY < 0 {
		goto f
	}
	qZ = Fn2575(m)
	a = m.M
	if qZ < 0 {
		goto f
	}
	q0 = Fn2576(m)
	a = m.M
	if q0 < 0 {
		goto f
	}
	q1 = Fn2577(m)
	a = m.M
	if q1 < 0 {
		goto f
	}
	N = 1
	q2 = Fn2578(m)
	a = m.M
	if 0 <= q2 {
		goto cd
	}
	e = N
	f = 1
	goto a
b9:
	qG = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[40])))
	fz = qH
	goto y
cd:
	fD = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = q3
	q4 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = q4
	bC = Fn2579(m, v+48, 2)
	a = m.M
	if bC == 0 {
		e = N
		f = 7
		goto a
	}
	fE = 0
	fF = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[24])))
	q6 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[47])))
	q7 = m.Env.PyDict_SetItem(m, q5, q6, bC)
	a = m.M
	if !(fE <= q7) {
		bc = 7
		bd = bC
		be = fE
		goto i
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fG {
		goto F
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fH
	if fH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
F:
	d3 = 0
	q8 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[48])))
	bD = Fn2580(m, q9, d3, d3)
	a = m.M
	if bD == 0 {
		e = N
		f = 9
		goto a
	}
	fI = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[24])))
	rb = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[48])))
	rc = m.Env.PyDict_SetItem(m, ra, rb, bD)
	a = m.M
	if !(0 <= rc) {
		bc = 9
		bd = bD
		be = d3
		goto i
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fJ {
		goto G
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fK
	if fK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
G:
	d4 = 0
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[49])))
	bE = Fn2580(m, re, d4, d4)
	a = m.M
	if bE == 0 {
		e = N
		f = 10
		goto a
	}
	fL = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[24])))
	rg = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[49])))
	rh = m.Env.PyDict_SetItem(m, rf, rg, bE)
	a = m.M
	if !(0 <= rh) {
		bc = 10
		bd = bE
		be = d4
		goto i
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fM {
		goto H
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fN
	if fN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
H:
	dv = 0
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[50])))
	bF = Fn2580(m, rj, dv, dv)
	a = m.M
	if bF == 0 {
		e = N
		f = 11
		goto a
	}
	fO = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[24])))
	rl = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[50])))
	rm = m.Env.PyDict_SetItem(m, rk, rl, bF)
	a = m.M
	if !(0 <= rm) {
		bc = 11
		bd = bF
		be = dv
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fP {
		goto I
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fQ
	if fQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
I:
	d5 = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rn
	ro = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[53])))
	O = Fn2580(m, rp, v+48, 2)
	a = m.M
	if O == 0 {
		e = N
		f = 12
		goto a
	}
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[52])))
	dw = 12
	fT = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[51])))
	bG = Fn2581(m, O, fT)
	a = m.M
	if bG == 0 {
		bc = dw
		bd = O
		be = dv
		goto i
	}
	fU = 0
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[24])))
	rs = m.Env.PyDict_SetItem(m, rr, fT, bG)
	a = m.M
	if rs < fU {
		bt = dw
		bu = O
		bv = fU
		bw = bG
		goto j
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fV {
		goto J
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fW
	if fW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	bH = Fn2581(m, O, fS)
	a = m.M
	if bH == 0 {
		bT = dw
		bU = O
		goto k
	}
	fX = 0
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[24])))
	rv = m.Env.PyDict_SetItem(m, ru, fS, bH)
	a = m.M
	if rv < fX {
		bt = dw
		bu = O
		bv = fX
		bw = bH
		goto j
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fY {
		goto K
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fZ
	if fZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f0 {
		goto L
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f1
	if f1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	f2 = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rw
	rx = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[55])))
	bg = Fn2580(m, rx, v+48, 1)
	a = m.M
	if bg == 0 {
		e = 1
		f = 15
		goto a
	}
	f3 = 15
	ry = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[54])))
	bI = Fn2581(m, bg, f4)
	a = m.M
	if bI == 0 {
		bT = f3
		bU = bg
		goto k
	}
	f5 = 0
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[24])))
	rB = m.Env.PyDict_SetItem(m, rA, f4, bI)
	a = m.M
	if rB < f5 {
		bt = f3
		bu = bg
		bv = f5
		bw = bI
		goto j
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f6 {
		goto M
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = f7
	if f7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
M:
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f8 {
		goto N
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f9
	if f9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
N:
	ga = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rC
	rD = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[55])))
	bh = Fn2580(m, rD, v+48, 1)
	a = m.M
	if bh == 0 {
		e = 1
		f = 16
		goto a
	}
	gb = 16
	rE = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[56])))
	bJ = Fn2581(m, bh, gc)
	a = m.M
	if bJ == 0 {
		bT = gb
		bU = bh
		goto k
	}
	gd = 0
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[24])))
	rH = m.Env.PyDict_SetItem(m, rG, gc, bJ)
	a = m.M
	if rH < gd {
		bt = gb
		bu = bh
		bv = gd
		bw = bJ
		goto j
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ge {
		goto O
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gf
	if gf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
O:
	gg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gg {
		goto P
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gh
	if gh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
P:
	gi = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rI
	rJ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[58])))
	bi = Fn2580(m, rJ, v+48, 1)
	a = m.M
	if bi == 0 {
		e = 1
		f = 17
		goto a
	}
	gj = 17
	rK = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[57])))
	bK = Fn2581(m, bi, gk)
	a = m.M
	if bK == 0 {
		bT = gj
		bU = bi
		goto k
	}
	gl = 0
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[24])))
	rN = m.Env.PyDict_SetItem(m, rM, gk, bK)
	a = m.M
	if rN < gl {
		bt = gj
		bu = bi
		bv = gl
		bw = bK
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gm {
		goto Q
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gn
	if gn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
Q:
	gp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gp {
		goto R
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gq
	if gq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
R:
	gr = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rO
	rP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[55])))
	bj = Fn2580(m, rP, v+48, 1)
	a = m.M
	if bj == 0 {
		e = 1
		f = 18
		goto a
	}
	gs = 18
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[59])))
	bL = Fn2581(m, bj, rR)
	a = m.M
	if bL == 0 {
		bT = gs
		bU = bj
		goto k
	}
	gt = 0
	gu = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[24])))
	rT = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[60])))
	rU = m.Env.PyDict_SetItem(m, rS, rT, bL)
	a = m.M
	if rU < gt {
		bt = gs
		bu = bj
		bv = gt
		bw = bL
		goto j
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gv {
		goto S
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gw
	if gw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
S:
	gx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gx {
		goto T
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gy
	if gy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
T:
	gz = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rV
	rW = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[62])))
	bk = Fn2580(m, rW, v+48, 1)
	a = m.M
	if bk == 0 {
		e = 1
		f = 19
		goto a
	}
	gA = 19
	rX = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[61])))
	bM = Fn2581(m, bk, gB)
	a = m.M
	if bM == 0 {
		bT = gA
		bU = bk
		goto k
	}
	gC = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[24])))
	r0 = m.Env.PyDict_SetItem(m, rZ, gB, bM)
	a = m.M
	if r0 < gC {
		bt = gA
		bu = bk
		bv = gC
		bw = bM
		goto j
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gD {
		goto U
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gE
	if gE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
U:
	gF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gF {
		goto V
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gG
	if gG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
V:
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[60])))
	at = Fn2582(m, r2)
	a = m.M
	if at == 0 {
		e = 1
		f = 20
		goto a
	}
	r3 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[63])))
	r4 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(r4)+72))
	if gI == 0 {
		goto ce
	}
	r5 = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, at, gH)
	a = m.M
	bl = r5
cf:
	if bl != 0 {
		goto cg
	}
	bc = 20
	bd = at
	be = 0
	goto i
ce:
	r6 = m.Env.PyObject_GetAttr(m, at, gH)
	a = m.M
	bl = r6
	goto cf
cg:
	gJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gJ {
		goto W
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gK
	if gK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	gL = 0
	gM = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[24])))
	r8 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[63])))
	r9 = m.Env.PyDict_SetItem(m, r7, r8, bl)
	a = m.M
	if !(gL <= r9) {
		E = 20
		F = bl
		G = gL
		H = 0
		goto g
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gN {
		goto X
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gO
	if gO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
X:
	d6 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[24])))
	sb = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[64])))
	sc = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[65])))
	sd = m.Env.PyDict_SetItem(m, sa, sb, sc)
	a = m.M
	if !(0 <= sd) {
		e = 1
		f = 22
		goto a
	}
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[49])))
	au = Fn2582(m, sf)
	a = m.M
	if au == 0 {
		goto D
	}
	sg = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[66])))
	sh = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(sh)+72))
	if gQ == 0 {
		goto ch
	}
	si = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, au, gP)
	a = m.M
	bN = si
ci:
	if bN != 0 {
		goto cj
	}
	ph = 26
	pi = 0
	pj = au
ck:
	pk = 0
	dB = ph
	dC = pi
	dD = pk
	dE = pj
	dF = pk
	goto z
ch:
	sj = m.Env.PyObject_GetAttr(m, au, gP)
	a = m.M
	bN = sj
	goto ci
cl:
	pl = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < pl {
		goto h
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = pm
	if pm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto h
cj:
	gR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gR {
		goto Y
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gS
	if gS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = 0
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = sl
	bO = Fn2583(m, bN, v+52, -2147483647)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gT {
		goto Z
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gU
	if gU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
Z:
	if bO == 0 {
		goto D
	}
	gV = 0
	gW = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[24])))
	sn = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[68])))
	so = m.Env.PyDict_SetItem(m, sm, sn, bO)
	a = m.M
	if !(gV <= so) {
		E = 26
		F = bO
		G = gV
		H = 0
		goto g
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gX {
		goto aa
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gY
	if gY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aa:
	b4 = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[69])))
	sq = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[70])))
	sr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[24])))
	ss = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[71])))
	bm = Fn2584(m, b4+741536, sp, sq, sr, ss)
	a = m.M
	if bm == 0 {
		e = 1
		f = 29
		goto a
	}
	st = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	gZ = 0
	g0 = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[24])))
	sv = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[69])))
	sw = m.Env.PyDict_SetItem(m, su, sv, bm)
	a = m.M
	if !(gZ <= sw) {
		E = 29
		F = bm
		G = gZ
		H = 0
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g1 {
		goto ab
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g2
	if g2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ab:
	b5 = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[72])))
	sy = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[70])))
	sz = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[24])))
	sA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[73])))
	av = Fn2584(m, b5+741552, sx, sy, sz, sA)
	a = m.M
	if av == 0 {
		e = 1
		f = 39
		goto a
	}
	sB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	sC = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(av)+64)) = d7
	g3 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < g3 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = g3 + 1
cm:
	g4 = 0
	g5 = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[24])))
	sE = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[72])))
	sF = m.Env.PyDict_SetItem(m, sD, sE, av)
	a = m.M
	if !(g4 <= sF) {
		E = 39
		F = av
		G = g4
		H = 0
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < g6 {
		goto ac
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = g7
	if g7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	b6 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[75])))
	sH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[70])))
	sI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[24])))
	sJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[76])))
	bn = Fn2584(m, b6+741568, sG, sH, sI, sJ)
	a = m.M
	if bn == 0 {
		e = 1
		f = 73
		goto a
	}
	sK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	g8 = 0
	g9 = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[24])))
	sM = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[75])))
	sN = m.Env.PyDict_SetItem(m, sL, sM, bn)
	a = m.M
	if !(g8 <= sN) {
		E = 73
		F = bn
		G = g8
		H = 0
		goto g
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ha {
		goto ad
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hb
	if hb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ad:
	b7 = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[77])))
	sP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[70])))
	sQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[24])))
	sR = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[78])))
	bo = Fn2584(m, b7+741584, sO, sP, sQ, sR)
	a = m.M
	if bo == 0 {
		e = 1
		f = 99
		goto a
	}
	sS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	hc = 0
	hd = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[24])))
	sU = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[77])))
	sV = m.Env.PyDict_SetItem(m, sT, sU, bo)
	a = m.M
	if !(hc <= sV) {
		E = 99
		F = bo
		G = hc
		H = 0
		goto g
	}
	he = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < he {
		goto ae
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hf
	if hf != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ae:
	b8 = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[79])))
	sX = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[70])))
	sY = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[24])))
	sZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[80])))
	bp = Fn2584(m, b8+741600, sW, sX, sY, sZ)
	a = m.M
	if bp == 0 {
		e = 1
		f = 110
		goto a
	}
	s0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	hg = 0
	hh = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[24])))
	s2 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[79])))
	s3 = m.Env.PyDict_SetItem(m, s1, s2, bp)
	a = m.M
	if !(hg <= s3) {
		E = 110
		F = bp
		G = hg
		H = 0
		goto g
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hi {
		goto af
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hj
	if hj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
af:
	hk = 0
	dx = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[27])))
	hl = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[45])))
	s5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[70])))
	s6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[81])))
	b = Fn2585(m, hk, s4, hl, hl, s5, s6)
	a = m.M
	if b == 0 {
		e = 1
		f = 141
		goto a
	}
	dy = 156
	b9 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[82])))
	s8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[70])))
	s9 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[24])))
	ta = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[83])))
	J = Fn2584(m, b9+741616, s7, s8, s9, ta)
	a = m.M
	if J == 0 {
		E = dy
		F = b
		G = hk
		H = 0
		goto g
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	dz = 0
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[84])))
	hm = m.Env.PyObject_CallObject(m, td, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = hm
	if hm == dz {
		E = dy
		F = b
		G = dz
		H = J
		goto g
	}
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[57])))
	hn = Fn2582(m, tf)
	a = m.M
	if hn == 0 {
		E = dy
		F = b
		G = dz
		H = J
		goto g
	}
	tg = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(tg)+8)) = hn
	th = m.G2
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = th + 1288
	ti = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tj = m.G9
	tk = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[85])))
	if ti != tj {
		goto cn
	}
	tl = m.Env.PyDict_SetItem(m, b, ho, J)
	a = m.M
	hp = tl
co:
	hq = 0
	if hp < hq {
		E = dy
		F = b
		G = hq
		H = J
		goto g
	}
	hr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hr {
		goto ag
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hs
	if hs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	ht = 168
	ca = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[86])))
	to = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[70])))
	tp = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[24])))
	tq = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[87])))
	aw = Fn2584(m, ca+741632, tn, to, tp, tq)
	a = m.M
	if aw == 0 {
		k = ht
		goto b
	}
	tr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tt = m.G9
	tu = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[88])))
	if ts != tt {
		goto cp
	}
	tv = m.Env.PyDict_SetItem(m, b, hu, aw)
	a = m.M
	hv = tv
cq:
	hw = 0
	if hv < hw {
		E = ht
		F = b
		G = hw
		H = aw
		goto g
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hx {
		goto ah
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hy
	if hy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ah:
	hz = 173
	cb = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[89])))
	ty = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[70])))
	tz = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[24])))
	tA = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[90])))
	S = Fn2584(m, cb+741648, tx, ty, tz, tA)
	a = m.M
	if S == 0 {
		k = hz
		goto b
	}
	tB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	tC = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = d8
	hA = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hA {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = hA + 1
cr:
	tD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tE = m.G9
	tF = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[92])))
	if tD != tE {
		goto cs
	}
	tG = m.Env.PyDict_SetItem(m, b, hB, S)
	a = m.M
	hC = tG
ct:
	hD = 0
	if hC < hD {
		E = hz
		F = b
		G = hD
		H = S
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hE {
		goto ai
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hF
	if hF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	hG = 197
	cc = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[93])))
	tJ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[70])))
	tK = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[24])))
	tL = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[94])))
	ax = Fn2584(m, cc+741664, tI, tJ, tK, tL)
	a = m.M
	if ax == 0 {
		k = hG
		goto b
	}
	tM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	tN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tO = m.G9
	tP = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[95])))
	if tN != tO {
		goto cu
	}
	tQ = m.Env.PyDict_SetItem(m, b, hH, ax)
	a = m.M
	hI = tQ
cv:
	hJ = 0
	if hI < hJ {
		g = hG
		h = hJ
		i = b
		j = ax
		goto c
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hK {
		goto aj
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hL
	if hL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aj:
	hM = 202
	cd = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[96])))
	tT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[70])))
	tU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[24])))
	tV = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[97])))
	T = Fn2584(m, cd+741680, tS, tT, tU, tV)
	a = m.M
	if T == 0 {
		k = hM
		goto b
	}
	tW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	tX = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = d9
	hN = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hN {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hN + 1
cw:
	tY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tZ = m.G9
	t0 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[99])))
	if tY != tZ {
		goto cx
	}
	t1 = m.Env.PyDict_SetItem(m, b, hO, T)
	a = m.M
	hP = t1
cy:
	hQ = 0
	if hP < hQ {
		g = hM
		h = hQ
		i = b
		j = T
		goto c
	}
	hR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hR {
		goto ak
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hS
	if hS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ak:
	hT = 217
	ce = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[100])))
	t4 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[70])))
	t5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[24])))
	t6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[101])))
	ay = Fn2584(m, ce+741696, t3, t4, t5, t6)
	a = m.M
	if ay == 0 {
		k = hT
		goto b
	}
	t7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t9 = m.G9
	ua = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[102])))
	if t8 != t9 {
		goto cz
	}
	ub = m.Env.PyDict_SetItem(m, b, hU, ay)
	a = m.M
	hV = ub
cA:
	hW = 0
	if hV < hW {
		g = hT
		h = hW
		i = b
		j = ay
		goto c
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hX {
		goto al
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hY
	if hY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
al:
	hZ = 224
	cf = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[103])))
	ue = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[70])))
	uf = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[24])))
	ug = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[104])))
	az = Fn2584(m, cf+741712, ud, ue, uf, ug)
	a = m.M
	if az == 0 {
		k = hZ
		goto b
	}
	uh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uj = m.G9
	uk = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[105])))
	if ui != uj {
		goto cB
	}
	ul = m.Env.PyDict_SetItem(m, b, h0, az)
	a = m.M
	h1 = ul
cC:
	h2 = 0
	if h1 < h2 {
		g = hZ
		h = h2
		i = b
		j = az
		goto c
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h3 {
		goto am
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h4
	if h4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
am:
	h5 = 227
	cg = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[106])))
	uo = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[70])))
	up = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[24])))
	uq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[107])))
	aA = Fn2584(m, cg+741728, un, uo, up, uq)
	a = m.M
	if aA == 0 {
		k = h5
		goto b
	}
	ur = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	us = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ut = m.G9
	uu = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[108])))
	if us != ut {
		goto cD
	}
	uv = m.Env.PyDict_SetItem(m, b, h6, aA)
	a = m.M
	h7 = uv
cE:
	h8 = 0
	if h7 < h8 {
		g = h5
		h = h8
		i = b
		j = aA
		goto c
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h9 {
		goto an
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ia
	if ia != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	ib = 233
	ch = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[109])))
	uy = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[70])))
	uz = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[24])))
	uA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[110])))
	aB = Fn2584(m, ch+741744, ux, uy, uz, uA)
	a = m.M
	if aB == 0 {
		k = ib
		goto b
	}
	uB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uD = m.G9
	uE = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[111])))
	if uC != uD {
		goto cF
	}
	uF = m.Env.PyDict_SetItem(m, b, ic, aB)
	a = m.M
	id = uF
cG:
	ie = 0
	if id < ie {
		g = ib
		h = ie
		i = b
		j = aB
		goto c
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ig {
		goto ao
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ih
	if ih != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	ii = 249
	ci = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[112])))
	uI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[70])))
	uJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[24])))
	uK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[113])))
	U = Fn2584(m, ci+741760, uH, uI, uJ, uK)
	a = m.M
	if U == 0 {
		k = ii
		goto b
	}
	uL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	uM = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = ea
	ij = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ij {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = ij + 1
cH:
	uN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uO = m.G9
	uP = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[115])))
	if uN != uO {
		goto cI
	}
	uQ = m.Env.PyDict_SetItem(m, b, ik, U)
	a = m.M
	il = uQ
cJ:
	im = 0
	if il < im {
		g = ii
		h = im
		i = b
		j = U
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < in {
		goto ap
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = io
	if io != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	ip = 343
	cj = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[116])))
	uT = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[70])))
	uU = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[24])))
	uV = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[117])))
	V = Fn2584(m, cj+741776, uS, uT, uU, uV)
	a = m.M
	if V == 0 {
		k = ip
		goto b
	}
	uW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	uX = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = eb
	iq = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < iq {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = iq + 1
cK:
	uY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uZ = m.G9
	u0 = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[119])))
	if uY != uZ {
		goto cL
	}
	u1 = m.Env.PyDict_SetItem(m, b, ir, V)
	a = m.M
	is = u1
cM:
	it = 0
	if is < it {
		g = ip
		h = it
		i = b
		j = V
		goto c
	}
	iu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iu {
		goto aq
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iv
	if iv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	iw = 363
	ck = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[120])))
	u4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[70])))
	u5 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[24])))
	u6 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[121])))
	aC = Fn2584(m, ck+741792, u3, u4, u5, u6)
	a = m.M
	if aC == 0 {
		k = iw
		goto b
	}
	u7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u9 = m.G9
	va = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[122])))
	if u8 != u9 {
		goto cN
	}
	vb = m.Env.PyDict_SetItem(m, b, ix, aC)
	a = m.M
	iy = vb
cO:
	iz = 0
	if iy < iz {
		g = iw
		h = iz
		i = b
		j = aC
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iA {
		goto ar
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iB
	if iB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ar:
	iC = 410
	cl = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[123])))
	ve = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[70])))
	vf = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[24])))
	vg = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[124])))
	aD = Fn2584(m, cl+741808, vd, ve, vf, vg)
	a = m.M
	if aD == 0 {
		k = iC
		goto b
	}
	vh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	vi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vj = m.G9
	vk = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[125])))
	if vi != vj {
		goto cP
	}
	vl = m.Env.PyDict_SetItem(m, b, iD, aD)
	a = m.M
	iE = vl
cQ:
	iF = 0
	if iE < iF {
		g = iC
		h = iF
		i = b
		j = aD
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iG {
		goto as
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iH
	if iH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
as:
	iI = 418
	cm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[126])))
	vo = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[70])))
	vp = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[24])))
	vq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[127])))
	aE = Fn2584(m, cm+741824, vn, vo, vp, vq)
	a = m.M
	if aE == 0 {
		k = iI
		goto b
	}
	vr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	vs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vt = m.G9
	vu = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[128])))
	if vs != vt {
		goto cR
	}
	vv = m.Env.PyDict_SetItem(m, b, iJ, aE)
	a = m.M
	iK = vv
cS:
	iL = 0
	if iK < iL {
		g = iI
		h = iL
		i = b
		j = aE
		goto c
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iM {
		goto at
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iN
	if iN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
at:
	iO = 422
	cn = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[129])))
	vy = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[70])))
	vz = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[24])))
	vA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[130])))
	aF = Fn2584(m, cn+741840, vx, vy, vz, vA)
	a = m.M
	if aF == 0 {
		k = iO
		goto b
	}
	vB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	vC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vD = m.G9
	vE = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[131])))
	if vC != vD {
		goto cT
	}
	vF = m.Env.PyDict_SetItem(m, b, iP, aF)
	a = m.M
	iQ = vF
cU:
	iR = 0
	if iQ < iR {
		g = iO
		h = iR
		i = b
		j = aF
		goto c
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iS {
		goto au
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iT
	if iT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
au:
	iU = 433
	co = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[132])))
	vI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[70])))
	vJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[24])))
	vK = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[133])))
	aG = Fn2584(m, co+741856, vH, vI, vJ, vK)
	a = m.M
	if aG == 0 {
		k = iU
		goto b
	}
	vL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	vM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vN = m.G9
	vO = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[134])))
	if vM != vN {
		goto cV
	}
	vP = m.Env.PyDict_SetItem(m, b, iV, aG)
	a = m.M
	iW = vP
cW:
	iX = 0
	if iW < iX {
		g = iU
		h = iX
		i = b
		j = aG
		goto c
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iY {
		goto av
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iZ
	if iZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
av:
	i0 = 451
	cp = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[135])))
	vS = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[70])))
	vT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[24])))
	vU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[136])))
	aH = Fn2584(m, cp+741872, vR, vS, vT, vU)
	a = m.M
	if aH == 0 {
		k = i0
		goto b
	}
	vV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vX = m.G9
	vY = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[137])))
	if vW != vX {
		goto cX
	}
	vZ = m.Env.PyDict_SetItem(m, b, i1, aH)
	a = m.M
	i2 = vZ
cY:
	i3 = 0
	if i2 < i3 {
		g = i0
		h = i3
		i = b
		j = aH
		goto c
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i4 {
		goto aw
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i5
	if i5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aw:
	i6 = 463
	cq = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[138])))
	v2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[70])))
	v3 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[24])))
	v4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[139])))
	aI = Fn2584(m, cq+741888, v1, v2, v3, v4)
	a = m.M
	if aI == 0 {
		k = i6
		goto b
	}
	v5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v7 = m.G9
	v8 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[140])))
	if v6 != v7 {
		goto cZ
	}
	v9 = m.Env.PyDict_SetItem(m, b, i7, aI)
	a = m.M
	i8 = v9
c0:
	i9 = 0
	if i8 < i9 {
		g = i6
		h = i9
		i = b
		j = aI
		goto c
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ja {
		goto ax
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jb
	if jb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ax:
	jc = 470
	cr = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[141])))
	wc = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[70])))
	wd = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[24])))
	we = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[142])))
	aJ = Fn2584(m, cr+741904, wb, wc, wd, we)
	a = m.M
	if aJ == 0 {
		k = jc
		goto b
	}
	wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	wg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wh = m.G9
	wi = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[143])))
	if wg != wh {
		goto c1
	}
	wj = m.Env.PyDict_SetItem(m, b, jd, aJ)
	a = m.M
	je = wj
c2:
	jf = 0
	if je < jf {
		g = jc
		h = jf
		i = b
		j = aJ
		goto c
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jg {
		goto ay
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jh
	if jh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ay:
	ji = 474
	cs = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[144])))
	wm = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[70])))
	wn = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[24])))
	wo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[145])))
	aK = Fn2584(m, cs+741920, wl, wm, wn, wo)
	a = m.M
	if aK == 0 {
		k = ji
		goto b
	}
	wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	wq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wr = m.G9
	ws = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[146])))
	if wq != wr {
		goto c3
	}
	wt = m.Env.PyDict_SetItem(m, b, jj, aK)
	a = m.M
	jk = wt
c4:
	jl = 0
	if jk < jl {
		g = ji
		h = jl
		i = b
		j = aK
		goto c
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jm {
		goto az
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jn
	if jn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
az:
	jo = 484
	ct = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[147])))
	ww = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[70])))
	wx = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[24])))
	wy = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[148])))
	aL = Fn2584(m, ct+741936, wv, ww, wx, wy)
	a = m.M
	if aL == 0 {
		k = jo
		goto b
	}
	wz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	wA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wB = m.G9
	wC = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[149])))
	if wA != wB {
		goto c5
	}
	wD = m.Env.PyDict_SetItem(m, b, jp, aL)
	a = m.M
	jq = wD
c6:
	jr = 0
	if jq < jr {
		g = jo
		h = jr
		i = b
		j = aL
		goto c
	}
	js = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < js {
		goto aA
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jt
	if jt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aA:
	ju = 495
	cu = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[150])))
	wG = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[70])))
	wH = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[24])))
	wI = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[151])))
	aM = Fn2584(m, cu+741952, wF, wG, wH, wI)
	a = m.M
	if aM == 0 {
		k = ju
		goto b
	}
	wJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	wK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wL = m.G9
	wM = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[152])))
	if wK != wL {
		goto c7
	}
	wN = m.Env.PyDict_SetItem(m, b, jv, aM)
	a = m.M
	jw = wN
c8:
	jx = 0
	if jw < jx {
		g = ju
		h = jx
		i = b
		j = aM
		goto c
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jy {
		goto aB
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jz
	if jz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aB:
	jA = 506
	cv = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[153])))
	wQ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[70])))
	wR = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[24])))
	wS = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[154])))
	W = Fn2584(m, cv+741968, wP, wQ, wR, wS)
	a = m.M
	if W == 0 {
		k = jA
		goto b
	}
	wT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	wU = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = ec
	jB = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jB {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = jB + 1
c9:
	wV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wW = m.G9
	wX = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[155])))
	if wV != wW {
		goto da
	}
	wY = m.Env.PyDict_SetItem(m, b, jC, W)
	a = m.M
	jD = wY
db:
	jE = 0
	if jD < jE {
		g = jA
		h = jE
		i = b
		j = W
		goto c
	}
	jF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jF {
		goto aC
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jG
	if jG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	jH = 523
	cw = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[156])))
	w1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[70])))
	w2 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[24])))
	w3 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[157])))
	aN = Fn2584(m, cw+741984, w0, w1, w2, w3)
	a = m.M
	if aN == 0 {
		k = jH
		goto b
	}
	w4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w6 = m.G9
	w7 = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[158])))
	if w5 != w6 {
		goto dc
	}
	w8 = m.Env.PyDict_SetItem(m, b, jI, aN)
	a = m.M
	jJ = w8
dd:
	jK = 0
	if jJ < jK {
		g = jH
		h = jK
		i = b
		j = aN
		goto c
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jL {
		goto aD
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jM
	if jM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aD:
	jN = 530
	cx = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[159])))
	xb = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[70])))
	xc = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[24])))
	xd = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[160])))
	aO = Fn2584(m, cx+742000, xa, xb, xc, xd)
	a = m.M
	if aO == 0 {
		k = jN
		goto b
	}
	xe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	xf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xg = m.G9
	xh = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[161])))
	if xf != xg {
		goto de
	}
	xi = m.Env.PyDict_SetItem(m, b, jO, aO)
	a = m.M
	jP = xi
df:
	jQ = 0
	if jP < jQ {
		g = jN
		h = jQ
		i = b
		j = aO
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jR {
		goto aE
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jS
	if jS != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aE:
	jT = 541
	cy = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[162])))
	xl = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[70])))
	xm = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[24])))
	xn = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[163])))
	X = Fn2584(m, cy+742016, xk, xl, xm, xn)
	a = m.M
	if X == 0 {
		k = jT
		goto b
	}
	xo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	xp = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = ed
	jU = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < jU {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = jU + 1
dg:
	xq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xr = m.G9
	xs = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[164])))
	if xq != xr {
		goto dh
	}
	xt = m.Env.PyDict_SetItem(m, b, jV, X)
	a = m.M
	jW = xt
di:
	jX = 0
	if jW < jX {
		g = jT
		h = jX
		i = b
		j = X
		goto c
	}
	jY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jY {
		goto aF
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jZ
	if jZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aF:
	j0 = 559
	cz = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[165])))
	xw = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[70])))
	xx = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[24])))
	xy = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[166])))
	aP = Fn2584(m, cz+742032, xv, xw, xx, xy)
	a = m.M
	if aP == 0 {
		k = j0
		goto b
	}
	xz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	xA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xB = m.G9
	xC = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[167])))
	if xA != xB {
		goto dj
	}
	xD = m.Env.PyDict_SetItem(m, b, j1, aP)
	a = m.M
	j2 = xD
dk:
	j3 = 0
	if j2 < j3 {
		g = j0
		h = j3
		i = b
		j = aP
		goto c
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < j4 {
		goto aG
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = j5
	if j5 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aG:
	j6 = 589
	cA = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[168])))
	xG = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[70])))
	xH = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[24])))
	xI = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[169])))
	aQ = Fn2584(m, cA+742048, xF, xG, xH, xI)
	a = m.M
	if aQ == 0 {
		k = j6
		goto b
	}
	xJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	xK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xL = m.G9
	xM = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[170])))
	if xK != xL {
		goto dl
	}
	xN = m.Env.PyDict_SetItem(m, b, j7, aQ)
	a = m.M
	j8 = xN
dm:
	j9 = 0
	if j8 < j9 {
		g = j6
		h = j9
		i = b
		j = aQ
		goto c
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ka {
		goto aH
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kb
	if kb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aH:
	kc = 608
	cB = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[171])))
	xQ = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[70])))
	xR = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[24])))
	xS = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[172])))
	aR = Fn2584(m, cB+742064, xP, xQ, xR, xS)
	a = m.M
	if aR == 0 {
		k = kc
		goto b
	}
	xT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	xU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xV = m.G9
	xW = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[173])))
	if xU != xV {
		goto dn
	}
	xX = m.Env.PyDict_SetItem(m, b, kd, aR)
	a = m.M
	ke = xX
do:
	kf = 0
	if ke < kf {
		g = kc
		h = kf
		i = b
		j = aR
		goto c
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kg {
		goto aI
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kh
	if kh != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aI:
	ki = 632
	cC = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[174])))
	x0 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[70])))
	x1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[24])))
	x2 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[175])))
	aS = Fn2584(m, cC+742080, xZ, x0, x1, x2)
	a = m.M
	if aS == 0 {
		k = ki
		goto b
	}
	x3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x5 = m.G9
	x6 = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[176])))
	if x4 != x5 {
		goto dp
	}
	x7 = m.Env.PyDict_SetItem(m, b, kj, aS)
	a = m.M
	kk = x7
dq:
	kl = 0
	if kk < kl {
		g = ki
		h = kl
		i = b
		j = aS
		goto c
	}
	km = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < km {
		goto aJ
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kn
	if kn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aJ:
	ko = 641
	cD = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[177])))
	ya = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[70])))
	yb = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[24])))
	yc = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[178])))
	aT = Fn2584(m, cD+742096, x9, ya, yb, yc)
	a = m.M
	if aT == 0 {
		k = ko
		goto b
	}
	yd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	ye = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yf = m.G9
	yg = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[179])))
	if ye != yf {
		goto dr
	}
	yh = m.Env.PyDict_SetItem(m, b, kp, aT)
	a = m.M
	kq = yh
ds:
	kr = 0
	if kq < kr {
		g = ko
		h = kr
		i = b
		j = aT
		goto c
	}
	ks = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ks {
		goto aK
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kt
	if kt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aK:
	ku = 650
	cE = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[180])))
	yk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[70])))
	yl = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[24])))
	ym = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[181])))
	aU = Fn2584(m, cE+742112, yj, yk, yl, ym)
	a = m.M
	if aU == 0 {
		k = ku
		goto b
	}
	yn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	yo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yp = m.G9
	yq = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[182])))
	if yo != yp {
		goto dt
	}
	yr = m.Env.PyDict_SetItem(m, b, kv, aU)
	a = m.M
	kw = yr
du:
	kx = 0
	if kw < kx {
		g = ku
		h = kx
		i = b
		j = aU
		goto c
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ky {
		goto aL
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kz
	if kz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aL:
	kA = 659
	cF = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[183])))
	yu = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[70])))
	yv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[24])))
	yw = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[184])))
	aV = Fn2584(m, cF+742128, yt, yu, yv, yw)
	a = m.M
	if aV == 0 {
		k = kA
		goto b
	}
	yx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	yy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yz = m.G9
	yA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[185])))
	if yy != yz {
		goto dv
	}
	yB = m.Env.PyDict_SetItem(m, b, kB, aV)
	a = m.M
	kC = yB
dw:
	kD = 0
	if kC < kD {
		g = kA
		h = kD
		i = b
		j = aV
		goto c
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kE {
		goto aM
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kF
	if kF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aM:
	kG = 668
	cG = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[186])))
	yE = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[70])))
	yF = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[24])))
	yG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[187])))
	aW = Fn2584(m, cG+742144, yD, yE, yF, yG)
	a = m.M
	if aW == 0 {
		k = kG
		goto b
	}
	yH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	yI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yJ = m.G9
	yK = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[188])))
	if yI != yJ {
		goto dx
	}
	yL = m.Env.PyDict_SetItem(m, b, kH, aW)
	a = m.M
	kI = yL
dy:
	kJ = 0
	if kI < kJ {
		g = kG
		h = kJ
		i = b
		j = aW
		goto c
	}
	kK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kK {
		goto aN
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kL
	if kL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aN:
	kM = 689
	cH = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[189])))
	yO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[70])))
	yP = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[24])))
	yQ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[190])))
	Y = Fn2584(m, cH+742160, yN, yO, yP, yQ)
	a = m.M
	if Y == 0 {
		k = kM
		goto b
	}
	yR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	yS = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = ee
	kN = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < kN {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = kN + 1
dz:
	yT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yU = m.G9
	yV = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[192])))
	if yT != yU {
		goto dA
	}
	yW = m.Env.PyDict_SetItem(m, b, kO, Y)
	a = m.M
	kP = yW
dB:
	kQ = 0
	if kP < kQ {
		g = kM
		h = kQ
		i = b
		j = Y
		goto c
	}
	kR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kR {
		goto aO
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kS
	if kS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aO:
	kT = 711
	cI = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[193])))
	yZ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[70])))
	y0 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[24])))
	y1 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[194])))
	Z = Fn2584(m, cI+742176, yY, yZ, y0, y1)
	a = m.M
	if Z == 0 {
		k = kT
		goto b
	}
	y2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	y3 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = ef
	kU = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < kU {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = kU + 1
dC:
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y5 = m.G9
	y6 = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[195])))
	if y4 != y5 {
		goto dD
	}
	y7 = m.Env.PyDict_SetItem(m, b, kV, Z)
	a = m.M
	kW = y7
dE:
	kX = 0
	if kW < kX {
		g = kT
		h = kX
		i = b
		j = Z
		goto c
	}
	kY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kY {
		goto aP
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kZ
	if kZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	k0 = 745
	cJ = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[196])))
	za = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[70])))
	zb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[24])))
	zc = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[197])))
	aa = Fn2584(m, cJ+742192, y9, za, zb, zc)
	a = m.M
	if aa == 0 {
		k = k0
		goto b
	}
	zd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	ze = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = eg
	k1 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < k1 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = k1 + 1
dF:
	zf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zg = m.G9
	zh = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[199])))
	if zf != zg {
		goto dG
	}
	zi = m.Env.PyDict_SetItem(m, b, k2, aa)
	a = m.M
	k3 = zi
dH:
	k4 = 0
	if k3 < k4 {
		g = k0
		h = k4
		i = b
		j = aa
		goto c
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < k5 {
		goto aQ
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = k6
	if k6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aQ:
	k7 = 796
	cK = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[200])))
	zl = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[70])))
	zm = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[24])))
	zn = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[201])))
	ab = Fn2584(m, cK+742208, zk, zl, zm, zn)
	a = m.M
	if ab == 0 {
		k = k7
		goto b
	}
	zo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	zp = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = eh
	k8 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < k8 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = k8 + 1
dI:
	zq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zr = m.G9
	zs = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[203])))
	if zq != zr {
		goto dJ
	}
	zt = m.Env.PyDict_SetItem(m, b, k9, ab)
	a = m.M
	la = zt
dK:
	lb = 0
	if la < lb {
		g = k7
		h = lb
		i = b
		j = ab
		goto c
	}
	lc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lc {
		goto aR
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ld
	if ld != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aR:
	le = 818
	cL = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[204])))
	zw = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[70])))
	zx = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[24])))
	zy = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[205])))
	ac = Fn2584(m, cL+742224, zv, zw, zx, zy)
	a = m.M
	if ac == 0 {
		k = le
		goto b
	}
	zz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	zA = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = ei
	lf = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < lf {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = lf + 1
dL:
	zB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zC = m.G9
	zD = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[207])))
	if zB != zC {
		goto dM
	}
	zE = m.Env.PyDict_SetItem(m, b, lg, ac)
	a = m.M
	lh = zE
dN:
	li = 0
	if lh < li {
		g = le
		h = li
		i = b
		j = ac
		goto c
	}
	lj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lj {
		goto aS
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lk
	if lk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aS:
	ll = 850
	cM = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[208])))
	zH = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[70])))
	zI = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[24])))
	zJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[209])))
	ad = Fn2584(m, cM+742240, zG, zH, zI, zJ)
	a = m.M
	if ad == 0 {
		k = ll
		goto b
	}
	zK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	zL = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = ej
	lm = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < lm {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = lm + 1
dO:
	zM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zN = m.G9
	zO = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[210])))
	if zM != zN {
		goto dP
	}
	zP = m.Env.PyDict_SetItem(m, b, ln, ad)
	a = m.M
	lo = zP
dQ:
	lp = 0
	if lo < lp {
		g = ll
		h = lp
		i = b
		j = ad
		goto c
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lq {
		goto aT
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lr
	if lr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	ls = 866
	cN = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[211])))
	zS = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[70])))
	zT = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[24])))
	zU = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[212])))
	ae = Fn2584(m, cN+742256, zR, zS, zT, zU)
	a = m.M
	if ae == 0 {
		k = ls
		goto b
	}
	zV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	zW = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = ek
	lt = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < lt {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = lt + 1
dR:
	zX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zY = m.G9
	zZ = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[213])))
	if zX != zY {
		goto dS
	}
	z0 = m.Env.PyDict_SetItem(m, b, lu, ae)
	a = m.M
	lv = z0
dT:
	lw = 0
	if lv < lw {
		g = ls
		h = lw
		i = b
		j = ae
		goto c
	}
	lx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lx {
		goto aU
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ly
	if ly != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aU:
	lz = 879
	cO = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[214])))
	z3 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[70])))
	z4 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[24])))
	z5 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[215])))
	aX = Fn2584(m, cO+742272, z2, z3, z4, z5)
	a = m.M
	if aX == 0 {
		k = lz
		goto b
	}
	z6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z8 = m.G9
	z9 = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[216])))
	if z7 != z8 {
		goto dU
	}
	Aa = m.Env.PyDict_SetItem(m, b, lA, aX)
	a = m.M
	lB = Aa
dV:
	lC = 0
	if lB < lC {
		g = lz
		h = lC
		i = b
		j = aX
		goto c
	}
	lD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < lD {
		goto aV
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lE
	if lE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aV:
	lF = 925
	cP = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[217])))
	Ad = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[70])))
	Ae = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[24])))
	Af = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[218])))
	af = Fn2584(m, cP+742288, Ac, Ad, Ae, Af)
	a = m.M
	if af == 0 {
		k = lF
		goto b
	}
	Ag = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	Ah = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = el
	lG = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < lG {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = lG + 1
dW:
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Aj = m.G9
	Ak = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[219])))
	if Ai != Aj {
		goto dX
	}
	Al = m.Env.PyDict_SetItem(m, b, lH, af)
	a = m.M
	lI = Al
dY:
	lJ = 0
	if lI < lJ {
		g = lF
		h = lJ
		i = b
		j = af
		goto c
	}
	lK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lK {
		goto aW
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lL
	if lL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aW:
	lM = 955
	cQ = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[220])))
	Ao = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[70])))
	Ap = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[24])))
	Aq = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[221])))
	ag = Fn2584(m, cQ+742304, An, Ao, Ap, Aq)
	a = m.M
	if ag == 0 {
		k = lM
		goto b
	}
	Ar = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	As = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = em
	lN = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < lN {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = lN + 1
dZ:
	At = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Au = m.G9
	Av = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[222])))
	if At != Au {
		goto d0
	}
	Aw = m.Env.PyDict_SetItem(m, b, lO, ag)
	a = m.M
	lP = Aw
d1:
	lQ = 0
	if lP < lQ {
		g = lM
		h = lQ
		i = b
		j = ag
		goto c
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lR {
		goto aX
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lS
	if lS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aX:
	lT = 973
	cR = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[223])))
	Az = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[70])))
	AA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[24])))
	AB = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[224])))
	aY = Fn2584(m, cR+742320, Ay, Az, AA, AB)
	a = m.M
	if aY == 0 {
		k = lT
		goto b
	}
	AC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	AD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AE = m.G9
	AF = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[225])))
	if AD != AE {
		goto d2
	}
	AG = m.Env.PyDict_SetItem(m, b, lU, aY)
	a = m.M
	lV = AG
d3:
	lW = 0
	if lV < lW {
		g = lT
		h = lW
		i = b
		j = aY
		goto c
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lX {
		goto aY
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lY
	if lY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aY:
	lZ = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = AI
	l1 = 986
	en = 0
	AJ = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[227])))
	bq = Fn2580(m, AJ, v+48, 1)
	a = m.M
	if bq == en {
		pn = l1
		po = en
		pp = b
		goto E
	}
	AK = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[226])))
	br = Fn2581(m, bq, AL)
	a = m.M
	if br == 0 {
		g = l1
		h = en
		i = b
		j = bq
		goto c
	}
	AM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AN = m.G9
	AO = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[226])))
	if AM != AN {
		goto d4
	}
	AP = m.Env.PyDict_SetItem(m, b, l2, br)
	a = m.M
	l3 = AP
d5:
	l4 = 0
	if l4 <= l3 {
		goto d6
	}
	mr = 986
	ms = br
	mt = l4
	mu = b
	mv = bq
d7:
	mw = 0
	o = mr
	l = ms
	p = mt
	q = mw
	r = mu
	s = mw
	t = mv
	goto d
cn:
	tm = m.Env.PyObject_SetItem(m, b, ho, J)
	a = m.M
	hp = tm
	goto co
cp:
	tw = m.Env.PyObject_SetItem(m, b, hu, aw)
	a = m.M
	hv = tw
	goto cq
cs:
	tH = m.Env.PyObject_SetItem(m, b, hB, S)
	a = m.M
	hC = tH
	goto ct
cu:
	tR = m.Env.PyObject_SetItem(m, b, hH, ax)
	a = m.M
	hI = tR
	goto cv
cx:
	t2 = m.Env.PyObject_SetItem(m, b, hO, T)
	a = m.M
	hP = t2
	goto cy
cz:
	uc = m.Env.PyObject_SetItem(m, b, hU, ay)
	a = m.M
	hV = uc
	goto cA
cB:
	um = m.Env.PyObject_SetItem(m, b, h0, az)
	a = m.M
	h1 = um
	goto cC
cD:
	uw = m.Env.PyObject_SetItem(m, b, h6, aA)
	a = m.M
	h7 = uw
	goto cE
cF:
	uG = m.Env.PyObject_SetItem(m, b, ic, aB)
	a = m.M
	id = uG
	goto cG
cI:
	uR = m.Env.PyObject_SetItem(m, b, ik, U)
	a = m.M
	il = uR
	goto cJ
cL:
	u2 = m.Env.PyObject_SetItem(m, b, ir, V)
	a = m.M
	is = u2
	goto cM
cN:
	vc = m.Env.PyObject_SetItem(m, b, ix, aC)
	a = m.M
	iy = vc
	goto cO
cP:
	vm = m.Env.PyObject_SetItem(m, b, iD, aD)
	a = m.M
	iE = vm
	goto cQ
cR:
	vw = m.Env.PyObject_SetItem(m, b, iJ, aE)
	a = m.M
	iK = vw
	goto cS
cT:
	vG = m.Env.PyObject_SetItem(m, b, iP, aF)
	a = m.M
	iQ = vG
	goto cU
cV:
	vQ = m.Env.PyObject_SetItem(m, b, iV, aG)
	a = m.M
	iW = vQ
	goto cW
cX:
	v0 = m.Env.PyObject_SetItem(m, b, i1, aH)
	a = m.M
	i2 = v0
	goto cY
cZ:
	wa = m.Env.PyObject_SetItem(m, b, i7, aI)
	a = m.M
	i8 = wa
	goto c0
c1:
	wk = m.Env.PyObject_SetItem(m, b, jd, aJ)
	a = m.M
	je = wk
	goto c2
c3:
	wu = m.Env.PyObject_SetItem(m, b, jj, aK)
	a = m.M
	jk = wu
	goto c4
c5:
	wE = m.Env.PyObject_SetItem(m, b, jp, aL)
	a = m.M
	jq = wE
	goto c6
c7:
	wO = m.Env.PyObject_SetItem(m, b, jv, aM)
	a = m.M
	jw = wO
	goto c8
da:
	wZ = m.Env.PyObject_SetItem(m, b, jC, W)
	a = m.M
	jD = wZ
	goto db
dc:
	w9 = m.Env.PyObject_SetItem(m, b, jI, aN)
	a = m.M
	jJ = w9
	goto dd
de:
	xj = m.Env.PyObject_SetItem(m, b, jO, aO)
	a = m.M
	jP = xj
	goto df
dh:
	xu = m.Env.PyObject_SetItem(m, b, jV, X)
	a = m.M
	jW = xu
	goto di
dj:
	xE = m.Env.PyObject_SetItem(m, b, j1, aP)
	a = m.M
	j2 = xE
	goto dk
dl:
	xO = m.Env.PyObject_SetItem(m, b, j7, aQ)
	a = m.M
	j8 = xO
	goto dm
dn:
	xY = m.Env.PyObject_SetItem(m, b, kd, aR)
	a = m.M
	ke = xY
	goto do
dp:
	x8 = m.Env.PyObject_SetItem(m, b, kj, aS)
	a = m.M
	kk = x8
	goto dq
dr:
	yi = m.Env.PyObject_SetItem(m, b, kp, aT)
	a = m.M
	kq = yi
	goto ds
dt:
	ys = m.Env.PyObject_SetItem(m, b, kv, aU)
	a = m.M
	kw = ys
	goto du
dv:
	yC = m.Env.PyObject_SetItem(m, b, kB, aV)
	a = m.M
	kC = yC
	goto dw
dx:
	yM = m.Env.PyObject_SetItem(m, b, kH, aW)
	a = m.M
	kI = yM
	goto dy
dA:
	yX = m.Env.PyObject_SetItem(m, b, kO, Y)
	a = m.M
	kP = yX
	goto dB
dD:
	y8 = m.Env.PyObject_SetItem(m, b, kV, Z)
	a = m.M
	kW = y8
	goto dE
dG:
	zj = m.Env.PyObject_SetItem(m, b, k2, aa)
	a = m.M
	k3 = zj
	goto dH
dJ:
	zu = m.Env.PyObject_SetItem(m, b, k9, ab)
	a = m.M
	la = zu
	goto dK
dM:
	zF = m.Env.PyObject_SetItem(m, b, lg, ac)
	a = m.M
	lh = zF
	goto dN
dP:
	zQ = m.Env.PyObject_SetItem(m, b, ln, ad)
	a = m.M
	lo = zQ
	goto dQ
dS:
	z1 = m.Env.PyObject_SetItem(m, b, lu, ae)
	a = m.M
	lv = z1
	goto dT
dU:
	Ab = m.Env.PyObject_SetItem(m, b, lA, aX)
	a = m.M
	lB = Ab
	goto dV
dX:
	Am = m.Env.PyObject_SetItem(m, b, lH, af)
	a = m.M
	lI = Am
	goto dY
d0:
	Ax = m.Env.PyObject_SetItem(m, b, lO, ag)
	a = m.M
	lP = Ax
	goto d1
d2:
	AH = m.Env.PyObject_SetItem(m, b, lU, aY)
	a = m.M
	lV = AH
	goto d3
d4:
	AQ = m.Env.PyObject_SetItem(m, b, l2, br)
	a = m.M
	l3 = AQ
	goto d5
d8:
	if n == z {
		goto d9
	}
	mx = 0
	A1 = m.G1
	A2 = m.Env.PyDict_SetItemString(m, c, A1+89309, z)
	a = m.M
	if A2 < mx {
		w = bQ
		x = mx
		y = z
		goto e
	}
d9:
	my = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < my {
		goto aZ
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mz
	if mz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aZ:
	dA = 0
	d = m.Env.PyList_New(m, dA)
	a = m.M
	if d == dA {
		oX = bQ
		oY = n
		oZ = dA
		o0 = u
		o1 = c
		goto a0
	}
	cS = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[228])))
	A4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[70])))
	A5 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[24])))
	A6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[229])))
	P = Fn2584(m, cS+742336, A3, A4, A5, A6)
	a = m.M
	if P != 0 {
		goto ea
	}
	w = 991
	x = dA
	y = d
	goto e
d6:
	l5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < l5 {
		goto a1
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = l6
	if l6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a1:
	l7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < l7 {
		goto a2
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = l8
	if l8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a2:
	l9 = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[27])))
	AS = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[45])))
	ma = 141
	AT = m.G8
	bs = Fn2587(m, AT, AS, AR, b)
	a = m.M
	if bs == 0 {
		k = ma
		goto b
	}
	AU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	mb = 0
	mc = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[24])))
	AW = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[45])))
	AX = m.Env.PyDict_SetItem(m, AV, AW, bs)
	a = m.M
	if AX < mb {
		g = ma
		h = mb
		i = b
		j = bs
		goto c
	}
	md = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < md {
		goto a3
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = me
	if me != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a3:
	mf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mf {
		goto a4
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mg
	if mg != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a4:
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[45])))
	bP = Fn2582(m, AZ)
	a = m.M
	if bP == 0 {
		e = 1
		f = 989
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = bP
	mh = 989
	eo = 0
	z = m.Env.PyTuple_FromArray(m, v+48, int32(1))
	a = m.M
	if z == eo {
		pn = mh
		po = eo
		pp = bP
		goto E
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mi {
		goto a5
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mj
	if mj != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a5:
	mk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mk {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = mk + 1
eb:
	n = Fn2588(m, z)
	a = m.M
	if n == 0 {
		g = mh
		h = eo
		i = z
		j = z
		goto c
	}
	ml = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ml {
		goto a6
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mm
	if mm != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a6:
	bQ = 989
	u = Fn2589(m, n)
	a = m.M
	if u == 0 {
		mn = 0
		pA = bQ
		pB = n
		pC = mn
		pD = mn
		pE = z
		goto B
	}
	mo = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[230])))
	A0 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[70])))
	c = Fn2585(m, u, n, mq, mq, A0, mo)
	a = m.M
	if c != 0 {
		goto d8
	}
	mr = bQ
	ms = n
	mt = mo
	mu = u
	mv = z
	goto d7
ec:
	Fg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	Fn2590(m, ar, bb)
	a = m.M
	o3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < o3 {
		goto a7
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = o4
	if o4 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a7:
	o5 = 0
	o6 = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[24])))
	Fi = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[46])))
	Fj = m.Env.PyDict_SetItem(m, Fh, Fi, bb)
	a = m.M
	if o5 <= Fj {
		goto ed
	}
	o = df
	l = K
	p = D
	q = o5
	r = 0
	s = B
	t = bb
	goto d
a0:
	o2 = 0
	o = oX
	l = oY
	p = oZ
	q = o2
	r = o0
	s = o1
	t = o2
	goto d
ea:
	A7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	A8 = m.Env.PyList_Append(m, d, P)
	a = m.M
	A9 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = ep
	mA = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < mA {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = mA + 1
ee:
	Ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bb = m.G9
	Bc = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[85])))
	if Ba != Bb {
		goto ef
	}
	Bd = m.Env.PyDict_SetItem(m, c, mB, P)
	a = m.M
	mC = Bd
eg:
	mD = 0
	if mD <= mC {
		goto eh
	}
	o = 991
	l = n
	p = mD
	q = P
	r = u
	s = c
	t = d
	goto d
ef:
	Be = m.Env.PyObject_SetItem(m, c, mB, P)
	a = m.M
	mC = Be
	goto eg
eh:
	mE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mE {
		goto a8
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mF
	if mF != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a8:
	cT = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[231])))
	Bg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[70])))
	Bh = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[24])))
	Bi = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[232])))
	Q = Fn2584(m, cT+742352, Bf, Bg, Bh, Bi)
	a = m.M
	if Q == 0 {
		w = 998
		x = 0
		y = d
		goto e
	}
	Bj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	Bk = m.Env.PyList_Append(m, d, Q)
	a = m.M
	Bl = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = eq
	mG = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < mG {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = mG + 1
ei:
	Bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bn = m.G9
	Bo = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[92])))
	if Bm != Bn {
		goto ej
	}
	Bp = m.Env.PyDict_SetItem(m, c, mH, Q)
	a = m.M
	mI = Bp
ek:
	mJ = 0
	if mJ <= mI {
		goto el
	}
	o = 998
	l = n
	p = mJ
	q = Q
	r = u
	s = c
	t = d
	goto d
ej:
	Bq = m.Env.PyObject_SetItem(m, c, mH, Q)
	a = m.M
	mI = Bq
	goto ek
el:
	mK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mK {
		goto a9
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mL
	if mL != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a9:
	cU = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[234])))
	Bs = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[70])))
	Bt = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[24])))
	Bu = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[235])))
	aZ = Fn2584(m, cU+742368, Br, Bs, Bt, Bu)
	a = m.M
	if aZ == 0 {
		w = 1014
		x = 0
		y = d
		goto e
	}
	Bv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	Bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bx = m.G9
	By = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[88])))
	if Bw != Bx {
		goto em
	}
	Bz = m.Env.PyDict_SetItem(m, c, mM, aZ)
	a = m.M
	mN = Bz
en:
	mO = 0
	if mO <= mN {
		goto eo
	}
	o = 1014
	l = n
	p = mO
	q = aZ
	r = u
	s = c
	t = d
	goto d
em:
	BA = m.Env.PyObject_SetItem(m, c, mM, aZ)
	a = m.M
	mN = BA
	goto en
eo:
	mP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mP {
		goto ba
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mQ
	if mQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ba:
	cV = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[236])))
	BC = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[70])))
	BD = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[24])))
	BE = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[237])))
	a0 = Fn2584(m, cV+742384, BB, BC, BD, BE)
	a = m.M
	if a0 == 0 {
		w = 1017
		x = 0
		y = d
		goto e
	}
	BF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	BG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BH = m.G9
	BI = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[238])))
	if BG != BH {
		goto ep
	}
	BJ = m.Env.PyDict_SetItem(m, c, mR, a0)
	a = m.M
	mS = BJ
eq:
	mT = 0
	if mT <= mS {
		goto er
	}
	o = 1017
	l = n
	p = mT
	q = a0
	r = u
	s = c
	t = d
	goto d
ep:
	BK = m.Env.PyObject_SetItem(m, c, mR, a0)
	a = m.M
	mS = BK
	goto eq
er:
	mU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mU {
		goto bb
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mV
	if mV != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bb:
	cW = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[239])))
	BM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[70])))
	BN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[24])))
	BO = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[240])))
	a1 = Fn2584(m, cW+742400, BL, BM, BN, BO)
	a = m.M
	if a1 == 0 {
		w = 1021
		x = 0
		y = d
		goto e
	}
	BP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	BQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BR = m.G9
	BS = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[241])))
	if BQ != BR {
		goto es
	}
	BT = m.Env.PyDict_SetItem(m, c, mW, a1)
	a = m.M
	mX = BT
et:
	mY = 0
	if mY <= mX {
		goto eu
	}
	o = 1021
	l = n
	p = mY
	q = a1
	r = u
	s = c
	t = d
	goto d
es:
	BU = m.Env.PyObject_SetItem(m, c, mW, a1)
	a = m.M
	mX = BU
	goto et
eu:
	mZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mZ {
		goto bc
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = m0
	if m0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bc:
	cX = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[242])))
	BW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[70])))
	BX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[24])))
	BY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[243])))
	ah = Fn2584(m, cX+742416, BV, BW, BX, BY)
	a = m.M
	if ah == 0 {
		w = 1050
		x = 0
		y = d
		goto e
	}
	BZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	B0 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = er
	m1 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < m1 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = m1 + 1
ev:
	B1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B2 = m.G9
	B3 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[245])))
	if B1 != B2 {
		goto ew
	}
	B4 = m.Env.PyDict_SetItem(m, c, m2, ah)
	a = m.M
	m3 = B4
ex:
	m4 = 0
	if m4 <= m3 {
		goto ey
	}
	o = 1050
	l = n
	p = m4
	q = ah
	r = u
	s = c
	t = d
	goto d
ew:
	B5 = m.Env.PyObject_SetItem(m, c, m2, ah)
	a = m.M
	m3 = B5
	goto ex
ey:
	m5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < m5 {
		goto bd
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = m6
	if m6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	m7 = 0
	C = m.Env.PySet_New(m, m7)
	a = m.M
	if C == 0 {
		w = 1070
		x = m7
		y = d
		goto e
	}
	m8 = 0
	B6 = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[246])))
	B8 = m.Env.PySet_Add(m, C, B7)
	a = m.M
	if !(m8 <= B8) {
		o = 1070
		l = n
		p = m8
		q = C
		r = u
		s = c
		t = d
		goto d
	}
	m9 = 0
	B9 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[247])))
	Cb = m.Env.PySet_Add(m, C, Ca)
	a = m.M
	if !(m9 <= Cb) {
		o = 1070
		l = n
		p = m9
		q = C
		r = u
		s = c
		t = d
		goto d
	}
	na = 0
	Cc = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[248])))
	Ce = m.Env.PySet_Add(m, C, Cd)
	a = m.M
	if !(na <= Ce) {
		o = 1070
		l = n
		p = na
		q = C
		r = u
		s = c
		t = d
		goto d
	}
	nb = 0
	Cf = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[249])))
	Ch = m.Env.PySet_Add(m, C, Cg)
	a = m.M
	if !(nb <= Ch) {
		o = 1070
		l = n
		p = nb
		q = C
		r = u
		s = c
		t = d
		goto d
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cj = m.G9
	Ck = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[250])))
	if Ci != Cj {
		goto ez
	}
	Cl = m.Env.PyDict_SetItem(m, c, nc, C)
	a = m.M
	nd = Cl
eA:
	ne = 0
	if ne <= nd {
		goto eB
	}
	o = 1070
	l = n
	p = ne
	q = C
	r = u
	s = c
	t = d
	goto d
ez:
	Cm = m.Env.PyObject_SetItem(m, c, nc, C)
	a = m.M
	nd = Cm
	goto eA
eB:
	nf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nf {
		goto be
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ng
	if ng != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
be:
	cY = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[251])))
	Co = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[70])))
	Cp = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[24])))
	Cq = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[252])))
	a2 = Fn2584(m, cY+742432, Cn, Co, Cp, Cq)
	a = m.M
	if a2 == 0 {
		w = 1074
		x = 0
		y = d
		goto e
	}
	Cr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	Cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ct = m.G9
	Cu = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[253])))
	if Cs != Ct {
		goto eC
	}
	Cv = m.Env.PyDict_SetItem(m, c, nh, a2)
	a = m.M
	ni = Cv
eD:
	nj = 0
	if nj <= ni {
		goto eE
	}
	o = 1074
	l = n
	p = nj
	q = a2
	r = u
	s = c
	t = d
	goto d
eC:
	Cw = m.Env.PyObject_SetItem(m, c, nh, a2)
	a = m.M
	ni = Cw
	goto eD
eE:
	nk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nk {
		goto bf
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nl
	if nl != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bf:
	cZ = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[254])))
	Cy = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[70])))
	Cz = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[24])))
	CA = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[255])))
	a3 = Fn2584(m, cZ+742448, Cx, Cy, Cz, CA)
	a = m.M
	if a3 == 0 {
		w = 1129
		x = 0
		y = d
		goto e
	}
	CB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	CC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CD = m.G9
	CE = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[256])))
	if CC != CD {
		goto eF
	}
	CF = m.Env.PyDict_SetItem(m, c, nm, a3)
	a = m.M
	nn = CF
eG:
	no = 0
	if no <= nn {
		goto eH
	}
	o = 1129
	l = n
	p = no
	q = a3
	r = u
	s = c
	t = d
	goto d
eF:
	CG = m.Env.PyObject_SetItem(m, c, nm, a3)
	a = m.M
	nn = CG
	goto eG
eH:
	np = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < np {
		goto bg
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = nq
	if nq != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bg:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		w = 1137
		x = 0
		y = d
		goto e
	}
	es = 0
	CH = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[257])))
	CJ = m.G5
	CK = m.Env.PyDict_SetItem(m, ai, CI, CJ)
	a = m.M
	if !(es <= CK) {
		o = 1137
		l = n
		p = es
		q = ai
		r = u
		s = c
		t = d
		goto d
	}
	c0 = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[258])))
	CM = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[70])))
	CN = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[24])))
	CO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[259])))
	aj = Fn2584(m, c0+742464, CL, CM, CN, CO)
	a = m.M
	if aj == 0 {
		o = 1137
		l = n
		p = es
		q = ai
		r = u
		s = c
		t = d
		goto d
	}
	CP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+68)) = ai
	c1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1 + 1
	if c1 == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	CQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CR = m.G9
	CS = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[260])))
	if CQ != CR {
		goto eI
	}
	CT = m.Env.PyDict_SetItem(m, c, nr, aj)
	a = m.M
	ns = CT
eJ:
	nt = 0
	if nt <= ns {
		goto eK
	}
	o = 1137
	l = n
	p = aj
	q = nt
	r = u
	s = c
	t = d
	goto d
eI:
	CU = m.Env.PyObject_SetItem(m, c, nr, aj)
	a = m.M
	ns = CU
	goto eJ
eK:
	nu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < nu {
		goto bh
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = nv
	if nv != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bh:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		w = 1142
		x = 0
		y = d
		goto e
	}
	et = 0
	CV = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[257])))
	CX = m.G5
	CY = m.Env.PyDict_SetItem(m, ak, CW, CX)
	a = m.M
	if !(et <= CY) {
		o = 1142
		l = n
		p = ak
		q = et
		r = u
		s = c
		t = d
		goto d
	}
	c2 = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[261])))
	C0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[70])))
	C1 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[24])))
	C2 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[262])))
	al = Fn2584(m, c2+742480, CZ, C0, C1, C2)
	a = m.M
	if al == 0 {
		o = 1142
		l = n
		p = ak
		q = et
		r = u
		s = c
		t = d
		goto d
	}
	C3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = ak
	c3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c3 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3 + 1
	if c3 == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	C4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C5 = m.G9
	C6 = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[263])))
	if C4 != C5 {
		goto eL
	}
	C7 = m.Env.PyDict_SetItem(m, c, nw, al)
	a = m.M
	nx = C7
eM:
	ny = 0
	if ny <= nx {
		goto eN
	}
	o = 1142
	l = n
	p = ny
	q = al
	r = u
	s = c
	t = d
	goto d
eL:
	C8 = m.Env.PyObject_SetItem(m, c, nw, al)
	a = m.M
	nx = C8
	goto eM
eN:
	nz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < nz {
		goto bi
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = nA
	if nA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bi:
	c4 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[264])))
	Da = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[70])))
	Db = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[24])))
	Dc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[265])))
	a4 = Fn2584(m, c4+742496, C9, Da, Db, Dc)
	a = m.M
	if a4 == 0 {
		w = 1147
		x = 0
		y = d
		goto e
	}
	Dd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	De = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Df = m.G9
	Dg = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[266])))
	if De != Df {
		goto eO
	}
	Dh = m.Env.PyDict_SetItem(m, c, nB, a4)
	a = m.M
	nC = Dh
eP:
	nD = 0
	if nD <= nC {
		goto eQ
	}
	o = 1147
	l = n
	p = nD
	q = a4
	r = u
	s = c
	t = d
	goto d
eO:
	Di = m.Env.PyObject_SetItem(m, c, nB, a4)
	a = m.M
	nC = Di
	goto eP
eQ:
	nE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nE {
		goto bj
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = nF
	if nF != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bj:
	c5 = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[267])))
	Dk = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[70])))
	Dl = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[24])))
	Dm = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[268])))
	am = Fn2584(m, c5+742512, Dj, Dk, Dl, Dm)
	a = m.M
	if am == 0 {
		w = 1174
		x = 0
		y = d
		goto e
	}
	Dn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	Do = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = eu
	nG = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < nG {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = nG + 1
eR:
	Dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dq = m.G9
	Dr = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[269])))
	if Dp != Dq {
		goto eS
	}
	Ds = m.Env.PyDict_SetItem(m, c, nH, am)
	a = m.M
	nI = Ds
eT:
	nJ = 0
	if nJ <= nI {
		goto eU
	}
	o = 1174
	l = n
	p = nJ
	q = am
	r = u
	s = c
	t = d
	goto d
eS:
	Dt = m.Env.PyObject_SetItem(m, c, nH, am)
	a = m.M
	nI = Dt
	goto eT
eU:
	nK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < nK {
		goto bk
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = nL
	if nL != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bk:
	c6 = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[270])))
	Dv = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[70])))
	Dw = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[24])))
	Dx = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[271])))
	an = Fn2584(m, c6+742528, Du, Dv, Dw, Dx)
	a = m.M
	if an == 0 {
		w = 1177
		x = 0
		y = d
		goto e
	}
	Dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	Dz = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = ev
	nM = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < nM {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = nM + 1
eV:
	DA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DB = m.G9
	DC = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[272])))
	if DA != DB {
		goto eW
	}
	DD = m.Env.PyDict_SetItem(m, c, nN, an)
	a = m.M
	nO = DD
eX:
	nP = 0
	if nP <= nO {
		goto eY
	}
	o = 1177
	l = n
	p = nP
	q = an
	r = u
	s = c
	t = d
	goto d
eW:
	DE = m.Env.PyObject_SetItem(m, c, nN, an)
	a = m.M
	nO = DE
	goto eX
eY:
	nQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < nQ {
		goto bl
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = nR
	if nR != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bl:
	c7 = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[273])))
	DG = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[70])))
	DH = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[24])))
	DI = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[274])))
	ao = Fn2584(m, c7+742544, DF, DG, DH, DI)
	a = m.M
	if ao == 0 {
		w = 1180
		x = 0
		y = d
		goto e
	}
	DJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	DK = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = ew
	nS = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < nS {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = nS + 1
eZ:
	DL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DM = m.G9
	DN = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(DN)+uint32(_consts[275])))
	if DL != DM {
		goto e0
	}
	DO = m.Env.PyDict_SetItem(m, c, nT, ao)
	a = m.M
	nU = DO
e1:
	nV = 0
	if nV <= nU {
		goto e2
	}
	o = 1180
	l = n
	p = nV
	q = ao
	r = u
	s = c
	t = d
	goto d
e0:
	DP = m.Env.PyObject_SetItem(m, c, nT, ao)
	a = m.M
	nU = DP
	goto e1
e2:
	nW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < nW {
		goto bm
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = nX
	if nX != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bm:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		w = 1183
		x = 0
		y = d
		goto e
	}
	ex = 0
	DQ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[276])))
	DS = m.G5
	DT = m.Env.PyDict_SetItem(m, ap, DR, DS)
	a = m.M
	if !(ex <= DT) {
		o = 1183
		l = n
		p = ex
		q = ap
		r = u
		s = c
		t = d
		goto d
	}
	c8 = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[277])))
	DV = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[70])))
	DW = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[24])))
	DX = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[278])))
	aq = Fn2584(m, c8+742560, DU, DV, DW, DX)
	a = m.M
	if aq == 0 {
		o = 1183
		l = n
		p = ex
		q = ap
		r = u
		s = c
		t = d
		goto d
	}
	DY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+68)) = ap
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c9 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9 + 1
	if c9 == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	DZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D0 = m.G9
	D1 = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[279])))
	if DZ != D0 {
		goto e3
	}
	D2 = m.Env.PyDict_SetItem(m, c, nY, aq)
	a = m.M
	nZ = D2
e4:
	n0 = 0
	if n0 <= nZ {
		goto e5
	}
	o = 1183
	l = n
	p = aq
	q = n0
	r = u
	s = c
	t = d
	goto d
e3:
	D3 = m.Env.PyObject_SetItem(m, c, nY, aq)
	a = m.M
	nZ = D3
	goto e4
e5:
	n1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < n1 {
		goto bn
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = n2
	if n2 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bn:
	da = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[280])))
	D5 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[70])))
	D6 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[24])))
	D7 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[281])))
	a5 = Fn2584(m, da+742576, D4, D5, D6, D7)
	a = m.M
	if a5 == 0 {
		w = 1193
		x = 0
		y = d
		goto e
	}
	D8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	D9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ea = m.G9
	Eb = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[282])))
	if D9 != Ea {
		goto e6
	}
	Ec = m.Env.PyDict_SetItem(m, c, n3, a5)
	a = m.M
	n4 = Ec
e7:
	n5 = 0
	if n5 <= n4 {
		goto e8
	}
	o = 1193
	l = n
	p = a5
	q = n5
	r = u
	s = c
	t = d
	goto d
e6:
	Ed = m.Env.PyObject_SetItem(m, c, n3, a5)
	a = m.M
	n4 = Ed
	goto e7
e8:
	n6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < n6 {
		goto bo
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = n7
	if n7 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bo:
	db = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[283])))
	Ef = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[70])))
	Eg = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[24])))
	Eh = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[284])))
	a6 = Fn2584(m, db+742592, Ee, Ef, Eg, Eh)
	a = m.M
	if a6 == 0 {
		w = 1196
		x = 0
		y = d
		goto e
	}
	Ei = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	Ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ek = m.G9
	El = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[285])))
	if Ej != Ek {
		goto e9
	}
	Em = m.Env.PyDict_SetItem(m, c, n8, a6)
	a = m.M
	n9 = Em
fa:
	oa = 0
	if oa <= n9 {
		goto fb
	}
	o = 1196
	l = n
	p = a6
	q = oa
	r = u
	s = c
	t = d
	goto d
e9:
	En = m.Env.PyObject_SetItem(m, c, n8, a6)
	a = m.M
	n9 = En
	goto fa
fb:
	ob = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ob {
		goto bp
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oc
	if oc != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bp:
	dc = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[286])))
	Ep = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[70])))
	Eq = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[24])))
	Er = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[287])))
	a7 = Fn2584(m, dc+742608, Eo, Ep, Eq, Er)
	a = m.M
	if a7 == 0 {
		w = 1199
		x = 0
		y = d
		goto e
	}
	Es = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	Et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Eu = m.G9
	Ev = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[288])))
	if Et != Eu {
		goto fc
	}
	Ew = m.Env.PyDict_SetItem(m, c, od, a7)
	a = m.M
	oe = Ew
fd:
	of = 0
	if of <= oe {
		goto fe
	}
	o = 1199
	l = n
	p = a7
	q = of
	r = u
	s = c
	t = d
	goto d
fc:
	Ex = m.Env.PyObject_SetItem(m, c, od, a7)
	a = m.M
	oe = Ex
	goto fd
fe:
	og = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < og {
		goto bq
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = oh
	if oh != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bq:
	dd = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[289])))
	Ez = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[70])))
	EA = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[24])))
	EB = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[290])))
	a8 = Fn2584(m, dd+742624, Ey, Ez, EA, EB)
	a = m.M
	if a8 == 0 {
		w = 1202
		x = 0
		y = d
		goto e
	}
	EC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	ED = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EE = m.G9
	EF = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[291])))
	if ED != EE {
		goto ff
	}
	EG = m.Env.PyDict_SetItem(m, c, oi, a8)
	a = m.M
	oj = EG
fg:
	ok = 0
	if ok <= oj {
		goto fh
	}
	o = 1202
	l = n
	p = a8
	q = ok
	r = u
	s = c
	t = d
	goto d
ff:
	EH = m.Env.PyObject_SetItem(m, c, oi, a8)
	a = m.M
	oj = EH
	goto fg
fh:
	ol = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ol {
		goto br
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = om
	if om != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
br:
	de = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[292])))
	EJ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[70])))
	EK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[24])))
	EL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[293])))
	a9 = Fn2584(m, de+742640, EI, EJ, EK, EL)
	a = m.M
	if a9 == 0 {
		w = 1206
		x = 0
		y = d
		goto e
	}
	EM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	EN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EO = m.G9
	EP = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[294])))
	if EN != EO {
		goto fi
	}
	EQ = m.Env.PyDict_SetItem(m, c, on, a9)
	a = m.M
	oo = EQ
fj:
	op = 0
	if op <= oo {
		goto fk
	}
	o = 1206
	l = n
	p = a9
	q = op
	r = u
	s = c
	t = d
	goto d
fi:
	ER = m.Env.PyObject_SetItem(m, c, on, a9)
	a = m.M
	oo = ER
	goto fj
fk:
	oq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < oq {
		goto bs
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = or
	if or != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bs:
	ES = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[230])))
	ba = Fn2587(m, u, ET, n, c)
	a = m.M
	if ba == 0 {
		w = bQ
		x = 0
		y = d
		goto e
	}
	EU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	Fn2590(m, d, ba)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < os {
		goto bt
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ot
	if ot != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bt:
	ou = 0
	ov = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[24])))
	EW = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[230])))
	EX = m.Env.PyDict_SetItem(m, EV, EW, ba)
	a = m.M
	if !(ou <= EX) {
		o = bQ
		l = n
		p = ba
		q = ou
		r = u
		s = c
		t = 0
		goto d
	}
	ow = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ow {
		goto bu
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ox
	if ox != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bu:
	oy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oy {
		goto bv
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oz
	if oz != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bv:
	oA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oA {
		goto bw
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = oB
	if oB != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bw:
	oC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oC {
		goto bx
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = oD
	if oD != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bx:
	EY = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[230])))
	bR = Fn2582(m, EZ)
	a = m.M
	if bR == 0 {
		e = 1
		f = 1212
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = bR
	ey = 0
	oE = 1212
	A = m.Env.PyTuple_FromArray(m, v+48, int32(1))
	a = m.M
	if A == ey {
		bc = oE
		bd = bR
		be = ey
		goto i
	}
	oF = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < oF {
		goto by
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = oG
	if oG != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
by:
	oH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oH {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = oH + 1
fl:
	B = Fn2588(m, A)
	a = m.M
	if B == 0 {
		pt = oE
		pu = A
		pv = ey
		pw = 0
		px = A
		goto C
	}
	oI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oI {
		goto bz
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = oJ
	if oJ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bz:
	K = Fn2589(m, B)
	a = m.M
	if K == 0 {
		E = 1212
		F = A
		G = B
		H = 0
		goto g
	}
	oK = 0
	df = 1212
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[46])))
	E0 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[70])))
	D = Fn2585(m, K, B, oM, oM, E0, oK)
	a = m.M
	if D == 0 {
		oN = 0
		o = df
		l = K
		p = oN
		q = oK
		r = A
		s = B
		t = oN
		goto d
	}
	if B == A {
		goto fm
	}
	oO = 0
	E1 = m.G1
	E2 = m.Env.PyDict_SetItemString(m, D, E1+89309, A)
	a = m.M
	if !(oO <= E2) {
		o = df
		l = K
		p = D
		q = oO
		r = A
		s = B
		t = 0
		goto d
	}
fm:
	oP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oP {
		goto bA
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = oQ
	if oQ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bA:
	ez = 0
	ar = m.Env.PyList_New(m, ez)
	a = m.M
	if ar == 0 {
		oR = 0
		o = df
		l = K
		p = D
		q = ez
		r = oR
		s = B
		t = oR
		goto d
	}
	dg = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[295])))
	E4 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[70])))
	E5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[24])))
	E6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[296])))
	as = Fn2584(m, dg+742656, E3, E4, E5, E6)
	a = m.M
	if as == 0 {
		o = 1214
		l = K
		p = D
		q = ez
		r = ar
		s = B
		t = 0
		goto d
	}
	E7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	E8 = m.Env.PyList_Append(m, ar, as)
	a = m.M
	E9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fa = m.G9
	Fb = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[263])))
	if E9 != Fa {
		goto fn
	}
	Fc = m.Env.PyDict_SetItem(m, D, oS, as)
	a = m.M
	oT = Fc
fo:
	oU = 0
	if oU <= oT {
		goto fp
	}
	o = 1214
	l = K
	p = D
	q = oU
	r = ar
	s = B
	t = as
	goto d
fn:
	Fd = m.Env.PyObject_SetItem(m, D, oS, as)
	a = m.M
	oT = Fd
	goto fo
fp:
	oV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < oV {
		goto bB
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = oW
	if oW != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bB:
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[46])))
	bb = Fn2587(m, K, Ff, B, D)
	a = m.M
	if bb != 0 {
		goto ec
	}
	oX = df
	oY = K
	oZ = D
	o0 = ar
	o1 = B
	goto a0
ed:
	o7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < o7 {
		goto bC
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = o8
	if o8 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bC:
	o9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < o9 {
		goto bD
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pa
	if pa != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bD:
	pb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pb {
		goto bE
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pc
	if pc != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bE:
	pd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pd {
		goto bF
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pe
	if pe != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bF:
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		goto f
	}
	pf = 0
	pg = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[24])))
	Fl = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[297])))
	Fm = m.Env.PyDict_SetItem(m, Fk, Fl, bS)
	a = m.M
	if pf <= Fm {
		goto cl
	}
	ph = 1
	pi = pf
	pj = bS
	goto ck
bK:
	Fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fu != 0 {
		goto h
	}
	Fv = m.G1
	Fw = m.G3
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)))
	m.Env.PyErr_SetString(m, Fx, Fv+73104)
	a = m.M
	goto h
bM:
	pZ = 0
	goto bN
}
func Fn8128(m *base.Module, l0 int32) int32 {
	a := m.M
	var ph, b, pi, fc, pj, pk, pl, fd, fe, da, dw, ff, fg, fh, fi, fj int32
	var fk, dx, pm, pn, po, pp, dy, fl, dz, fm, pq, fn, dA, pr, fo, ps int32
	var fp, fq, fr, fs, ft, fu, fv, dB, R, co, fw, fx, dC, pt, pu, bw int32
	var db, aU, pv, pw, fy, fz, px, fA, fB, dD, cp, py, pz, dE, dc, dF int32
	var dG, dd, de, dH, dI, df, dJ, pA, pB, fC, fD, dg, pC, dh, fE, fF int32
	var pD, fG, fH, dK, di, fI, pE, fJ, fK, dL, dM, fL, fM, fN, fO, fP int32
	var dN, Y, Z, pF, pG, pH, fQ, pI, fR, pJ, fS, pK, fT, pL, fU, pM int32
	var fV, pN, fW, pO, fX, pP, fY, pQ, fZ, cq, f0, f1, f2, f3, pR, pS int32
	var dO, pT, pU, pV, f4, f5, f6, f7, f8, f9, ga, pW, pX, pY, pZ, dP int32
	var p0, gb, p1, p2, p3, dQ, p4, p5, p6, p7, dR, p8, p9, gc, qa, qb int32
	var qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, dS, qC, qD, bx, gd, qE int32
	var qF, qG, ge, gf, dT, qH, qI, by, gg, qJ, qK, qL, gh, gi, dU, qM int32
	var qN, bz, gj, qO, qP, qQ, gk, gl, dV, qR, qS, bA, gm, qT, qU, qV int32
	var gn, gp, dW, qW, qX, bB, gq, qY, qZ, q0, gr, gs, dX, q1, q2, bC int32
	var gt, q3, q4, q5, gu, gv, dY, q6, q7, bD, gw, q8, q9, ra, gx, gy int32
	var dZ, rb, rc, bE, gz, rd, re, rf, gA, gB, d0, rg, rh, bF, gC, ri int32
	var rj, rk, gD, gE, d1, rl, rm, bG, gF, rn, ro, rp, gG, gH, d2, rq int32
	var rr, bH, gI, rs, rt, ru, gJ, gK, dj, rv, rw, rx, bI, d3, ry, rz int32
	var d4, gL, bJ, rA, rB, rC, gM, gN, gO, gP, gQ, d5, rD, rE, bK, gR int32
	var rF, rG, rH, gS, gT, d6, rI, rJ, bL, gU, rK, rL, rM, gV, gW, d7 int32
	var rN, rO, bM, gX, rP, rQ, rR, gY, gZ, d8, rS, rT, bN, g0, rU, rV int32
	var rW, g1, g2, d9, rX, rY, bO, g3, rZ, r0, r1, g4, g5, ea, r2, r3 int32
	var bP, g6, r4, r5, r6, g7, g8, eb, r7, r8, bQ, g9, r9, sa, sb, ha int32
	var hb, ec, sc, sd, bR, hc, se, sf, sg, hd, he, ed, sh, si, bS, hf int32
	var sj, sk, sl, hg, hh, ee, sm, sn, bT, hi, so, sp, sq, hj, hk, ef int32
	var sr, ss, bU, hl, st, su, sv, hm, hn, eg, sw, sx, bV, ho, sy, sz int32
	var sA, hp, hq, eh, sB, sC, bW, hr, sD, sE, sF, hs, ht, ei, sG, sH int32
	var bX, hu, sI, sJ, sK, hv, hw, sL, sM, ah, sN, hx, sO, hy, sP, sQ int32
	var bY, hz, hA, hB, hC, sR, sS, bZ, hD, hE, hF, hG, sT, sU, sV, hH int32
	var hI, cr, hJ, sW, sX, sY, sZ, ai, s0, s1, ej, hK, hL, hM, s2, s3 int32
	var s4, hN, hO, ek, el, s5, hP, s6, K, hQ, cs, em, s7, s8, s9, ta int32
	var aj, tb, tc, td, te, hR, tf, tg, hS, hT, hU, hV, dk, hW, ct, th int32
	var ti, tj, tk, aa, tl, tm, en, hX, tn, to, tp, hY, tq, tr, hZ, h0 int32
	var h1, h2, dl, h3, cu, ts, tt, tu, tv, ak, tw, tx, ty, tz, h4, tA int32
	var tB, h5, h6, h7, h8, h9, tC, tD, ia, tE, aV, ib, tF, ic, id, tG int32
	var tH, tI, ie, ig, ih, ii, tJ, tK, al, tL, ij, tM, ik, tN, tO, aW int32
	var il, im, in, L, io, ip, iq, dm, v, ir, is, E, eo, it, iu, tP int32
	var s, tQ, tR, iv, iw, ix, P, dn, iy, cv, tS, tT, tU, tV, ab, tW int32
	var tX, tY, tZ, t0, iz, t1, t2, iA, iB, iC, do, iD, cw, t3, t4, t5 int32
	var t6, am, t7, t8, t9, ua, iE, ub, uc, iF, iG, iH, dp, iI, cx, ud int32
	var ue, uf, ug, an, uh, ui, uj, uk, iJ, ul, um, iK, iL, iM, dq, iN int32
	var cy, un, uo, up, uq, ao, ur, us, ut, uu, iO, uv, uw, iP, iQ, iR int32
	var ux, uy, ap, uz, iS, iT, iU, uA, uB, uC, iV, iW, iX, iY, iZ, i0 int32
	var i1, i2, W, ep, cz, uD, uE, uF, uG, aX, uH, i3, uI, uJ, uK, i4 int32
	var i5, eq, er, uL, i6, uM, X, i7, cA, es, uN, uO, uP, uQ, aq, uR int32
	var uS, uT, uU, i8, uV, uW, i9, ja, jb, jc, jd, uX, uY, je, uZ, aY int32
	var u0, jf, jg, u1, u2, u3, jh, ji, jj, jk, et, eu, u4, jl, u5, n int32
	var jm, cB, ev, u6, u7, u8, u9, ar, va, vb, vc, vd, jn, ve, vf, jo int32
	var jp, jq, jr, js, dr, cC, vg, vh, vi, vj, as, vk, vl, vm, vn, jt int32
	var vo, vp, ju, jv, jw, jx, jy, ew, cD, vq, vr, vs, vt, at, vu, vv int32
	var vw, vx, jz, vy, vz, jA, jB, jC, jD, jE, ex, cE, vA, vB, vC, vD int32
	var au, vE, vF, vG, vH, jF, vI, vJ, jG, jH, jI, jJ, jK, ey, cF, vK int32
	var vL, vM, vN, av, vO, vP, vQ, vR, jL, vS, vT, jM, jN, jO, jP, jQ int32
	var vU, vV, jR, vW, aZ, vX, jS, jT, vY, vZ, v0, jU, jV, jW, jX, v1 int32
	var v2, aw, v3, jY, v4, jZ, v5, v6, b0, j0, j1, j2, j3, v7, v8, b1 int32
	var j4, j5, j6, j7, v9, wa, wb, j8, j9, wc, wd, ax, we, ka, wf, kb int32
	var wg, wh, a0, kc, kd, ez, eA, wi, wj, a1, ke, b2, kf, kg, kh, ki int32
	var kj, kk, kl, wk, wl, wm, km, kn, wn, wo, ay, wp, ko, wq, kp, wr int32
	var ws, b3, kq, kr, ks, wt, wu, b4, kt, ku, kv, kw, wv, ww, wx, kx int32
	var ky, b5, kz, kA, wy, wz, wA, kB, kC, b6, kD, kE, wB, wC, wD, kF int32
	var kG, eB, cG, wE, wF, wG, wH, a2, wI, kH, wJ, wK, wL, kI, kJ, b7 int32
	var cH, wM, wN, wO, wP, a3, wQ, kK, wR, wS, wT, kL, kM, kN, wU, wV int32
	var w, N, kO, ds, O, kP, kQ, V, eC, kR, wW, wX, Q, wY, wZ, kS int32
	var kT, ac, cI, kU, w0, w1, w2, w3, ad, w4, w5, w6, w7, w8, kV, w9 int32
	var xa, kW, kX, kY, xb, xc, az, xd, kZ, k0, k1, k2, xe, xf, xg, k3 int32
	var k4, k5, k6, k7, k8, k9, la, lb, cJ, xh, xi, xj, xk, a4, xl, lc int32
	var xm, xn, xo, ld, le, cK, xp, xq, xr, xs, aA, xt, xu, eD, lf, lg int32
	var lh, xv, xw, xx, li, lj, eE, cL, xy, xz, xA, xB, a5, xC, lk, xD int32
	var xE, xF, ll, lm, eF, cM, xG, xH, xI, xJ, a6, xK, ln, xL, xM, xN int32
	var lo, lp, eG, cN, xO, xP, xQ, xR, a7, xS, lq, xT, xU, xV, lr, ls int32
	var eH, cO, xW, xX, xY, xZ, a8, x0, lt, x1, x2, x3, lu, lv, eI, cP int32
	var x4, x5, x6, x7, a9, x8, lw, x9, ya, yb, lx, ly, b8, cQ, yc, yd int32
	var ye, yf, ba, yg, lz, yh, yi, yj, lA, lB, u, cR, yk, yl, aB, ym int32
	var lC, yn, lD, yo, yp, ae, lE, lF, yq, lG, yr, lH, ys, yt, aC, lI int32
	var lJ, yu, yv, b9, ca, lK, lL, lM, lN, lO, yw, yx, yy, lP, lQ, yz int32
	var yA, aD, lR, yB, lS, yC, lT, yD, yE, af, lU, lV, yF, lW, yG, lX int32
	var yH, yI, aE, lY, lZ, l1, l2, yJ, yK, cb, l3, cc, l4, l5, l6, l7 int32
	var l8, yL, yM, yN, l9, ma, mb, eJ, yO, yP, bb, yQ, yR, cd, ce, mc int32
	var md, me, mf, mg, yS, yT, yU, mh, mi, mj, mk, yV, yW, yX, ml, mm int32
	var eK, cS, yY, yZ, y0, y1, bc, y2, mn, y3, y4, y5, mo, mp, eL, cT int32
	var y6, y7, y8, y9, bd, za, mq, zb, zc, zd, mr, ms, eM, cU, ze, zf int32
	var zg, zh, be, zi, mt, zj, zk, zl, mu, mv, x, mw, cV, zm, zn, zo int32
	var zp, mx, zq, zr, zs, zt, my, zu, zv, zw, zx, eN, zy, zz, zA, zB int32
	var zC, zD, cf, mz, zE, zF, zG, mA, mB, zH, zI, aF, mC, zJ, mD, zK int32
	var mE, zL, zM, bf, mF, mG, mH, zN, zO, zP, mI, mJ, dt, mK, zQ, zR int32
	var zS, mL, mM, t, mN, zT, zU, aG, zV, mO, zW, mP, zX, zY, bg, mQ int32
	var mR, mS, zZ, z0, z1, mT, mU, z2, z3, aH, mV, z4, mW, z5, mX, z6 int32
	var z7, bh, mY, mZ, eO, z8, z9, Aa, m0, m1, Ab, Ac, aI, Ad, m2, Ae int32
	var m3, Af, Ag, bi, m4, m5, m6, Ah, Ai, Aj, m7, m8, Ak, Al, aJ, m9 int32
	var Am, na, An, nb, Ao, Ap, bj, nc, nd, ne, Aq, Ar, As, nf, ng, eP int32
	var At, Au, aK, Av, nh, Aw, ni, Ax, Ay, bk, nj, nk, nl, Az, AA, AB int32
	var nm, nn, AC, AD, aL, AE, no, AF, np, AG, AH, bl, nq, nr, ns, AI int32
	var AJ, AK, nt, nu, nv, nw, AL, AM, AN, nx, ny, eQ, eR, AO, nz, AP int32
	var j, nA, cW, nB, AQ, AR, AS, AT, aM, AU, AV, AW, AX, nC, AY, AZ int32
	var nD, nE, nF, eS, nG, cX, A0, A1, A2, A3, aN, A4, A5, A6, A7, nH int32
	var A8, A9, nI, nJ, nK, eT, nL, cY, Ba, Bb, Bc, Bd, aO, Be, Bf, Bg int32
	var Bh, nM, Bi, Bj, nN, nO, nP, eU, nQ, cZ, Bk, Bl, Bm, Bn, aP, Bo int32
	var Bp, Bq, Br, nR, Bs, Bt, nS, nT, nU, eV, nV, c0, Bu, Bv, Bw, Bx int32
	var aQ, By, Bz, BA, BB, nW, BC, BD, nX, nY, nZ, eW, n0, c1, BE, BF int32
	var BG, BH, aR, BI, BJ, BK, BL, n1, BM, BN, n2, n3, n4, eX, n5, c2 int32
	var BO, BP, BQ, BR, aS, BS, BT, BU, BV, n6, BW, BX, n7, n8, n9, eY int32
	var oa, c3, BY, BZ, B0, B1, aT, B2, B3, B4, B5, ob, B6, B7, oc, od int32
	var oe, of, B8, B9, og, Ca, bm, Cb, oh, Cc, Cd, Ce, oi, oj, ok, ol int32
	var om, Cf, Cg, Ch, Ci, c4, on, Cj, Ck, Cl, Cm, bn, Cn, oo, op, Co int32
	var Cp, Cq, oq, or, eZ, c5, Cr, Cs, Ct, Cu, bo, Cv, os, Cw, Cx, Cy int32
	var ot, ou, ov, Cz, CA, c6, du, ow, ox, oy, oz, cg, oA, oB, CB, CC int32
	var CD, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ int32
	var e0, e1, oR, oS, bp, bq, br, bs, oT, oU, oV, S, T, U, oW, e2 int32
	var e3, e4, oX, e5, e6, o, p, q, r, oY, D, F, G, H, I, J int32
	var oZ, o0, y, z, A, B, C, o1, o2, ch, ci, cj, ck, c, d, e int32
	var f, o3, o4, c7, c8, c9, cl, cm, cn, o5, o6, bt, bu, bv, o7, o8 int32
	var k, l, o9, CE, CF, CG, e7, e8, pa, pb, g, h, i, CH, pc, CI int32
	var CJ, e9, pd, dv, CK, pe, pf, CL, CM, CN, CO, ag, CP, CQ, pg, fa int32
	var fb int32
	var CR, CS int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pq, s0, tb, tl, tw, tF, tW, tX, t7, uh, ur, uz, uH, uR, u0, va
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vk, vu, vE, vO, vX, wI, wQ, w4, w5, xd, xl, xt, xC, xK, xS, x0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x8, yg, y2, za, zi, AU, A4, Be, Bo, By, BI, BS, B2, Cb, Cn, Cv
	ph = m.G0
	b = ph - 256
	m.G0 = b
	pi = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[298])))
	if fc == 0 {
		goto b4
	}
	if fc != l0 {
		goto b5
	}
	fa = 0
	fb = b
r:
	m.G0 = fb + 256
	return fa
b4:
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fd {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fd + 1
b6:
	fe = m.G1
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[298]))) = l0
	da = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[299]))) = da
	dw = 0
	if da != 0 {
		goto b7
	}
	g = b
	h = dw
	i = 1
b:
	CH = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[298])))
	if pc == 0 {
		goto b8
	}
	CI = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[299])))
	if h^1|base.B2i32(CJ == 0) != 0 {
		dv = pc
		goto b9
	}
	e9 = m.G1
	Fn8166(m, e9+8422, i, e9+1010)
	a = m.M
	pd = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[298])))
	if pd == 0 {
		ag = g
		goto i
	}
	dv = pd
b9:
	CK = m.G1
	*(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[298]))) = 0
	pe = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pe {
		ag = g
		goto i
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = pf
	if pf != 0 {
		ag = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	ag = g
i:
	CP = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[298])))
	if CQ != 0 {
		goto ca
	}
	pg = -1
cb:
	fa = pg
	fb = ag
	goto r
b5:
	pj = m.G1
	pk = m.G6
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	m.Env.PyErr_SetString(m, pl, pj+100796)
	a = m.M
	fa = -1
	fb = b
	goto r
b7:
	ff = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ff {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = ff + 1
cc:
	fg = m.G1
	fh = m.Env.PyImport_AddModuleRef(m, fg+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[300]))) = fh
	if fh == 0 {
		g = b
		h = dw
		i = 1
		goto b
	}
	fi = m.G1
	fj = m.Env.PyImport_AddModuleRef(m, fi+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[301]))) = fj
	if fj == 0 {
		g = b
		h = dw
		i = 1
		goto b
	}
	fk = 0
	dx = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[298])))
	pn = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[300])))
	po = m.Env.PyObject_SetAttrString(m, pm, dx+88977, pn)
	a = m.M
	if !(fk <= po) {
		g = b
		h = fk
		i = 1
		goto b
	}
	pp = m.G7
	dy = *(*int32)(unsafe.Add(a, uint32(pp)))
	if dy&-65536 == 51314688 {
		goto cd
	}
	fl = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dy) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dy)>>(uint(fl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dz + 8427
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dz + 58431
	fm = b + 48
	pq = m.Env.PyOS_snprintf(m, fm, int32(200), dz+79963, b+fl)
	a = m.M
	fn = 1
	dA = 0
	pr = m.Env.PyErr_WarnEx(m, dA, fm, fn)
	a = m.M
	if pr < dA {
		g = b
		h = dA
		i = fn
		goto b
	}
cd:
	fo = 0
	ps = m.G1
	fp = m.Env.PyTuple_New(m, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[302]))) = fp
	if fp == 0 {
		g = b
		h = fo
		i = 1
		goto b
	}
	fq = 0
	fr = m.G1
	fs = m.Env.PyBytes_FromStringAndSize(m, fr+107829, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[303]))) = fs
	if fs == 0 {
		g = b
		h = fq
		i = 1
		goto b
	}
	ft = 0
	fu = m.G1
	fv = m.Env.PyUnicode_FromStringAndSize(m, fu+107829, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[304]))) = fv
	if fv == 0 {
		g = b
		h = ft
		i = 1
		goto b
	}
	dB = 0
	R = m.Env.PyBytes_FromStringAndSize(m, dB, int32(7259))
	a = m.M
	if R == dB {
		g = b
		h = dB
		i = 1
		goto b
	}
	co = R + 16
	fw = 0
	fx = fw
	dC = fw
ce:
	pt = m.G1
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(pt+453264+dC))))
	bw = fx
	db = pu | 65280
	aU = dC + 1
cf:
	if db&1 == 0 {
		goto cg
	}
	pv = m.G1
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(pv+453264+aU))))
	*(*uint8)(unsafe.Add(a, uint32(co+bw))) = uint8(pw)
	fy = 1
	dd = bw + fy
	de = aU + fy
ch:
	if 7259 <= uint32(dd) {
		goto ci
	}
	if db&512 == 0 {
		fx = dd
		dC = de
		goto ce
	}
	bw = dd
	db = int32(uint32(db) >> 1)
	aU = de
	goto cf
ci:
	if de != 5214 {
		goto cj
	}
	dH = 0
	dI = dH
	df = dH
	dJ = dH
ck:
	pA = m.G1
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(pA+451312+df))))
	fC = pB & 63
	fD = 0
	dg = m.Env.PyUnicode_DecodeUTF8(m, co+dI, fC, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dg
	if dg == fD {
		dh = dg
		goto s
	}
	if uint32(dJ) < 22 {
		dh = dg
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	pC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dh = pC
s:
	if dh != 0 {
		goto cl
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fE {
		goto t
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fF
	if fF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	g = b
	h = 0
	i = 1
	goto b
cg:
	fz = aU + 2
	px = m.G1
	fA = px + 453264 + aU
	fB = int32(*(*int8)(unsafe.Add(a, uint32(fA))))
	dD = fB & 255
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(fA+1))))
	if fB <= -1 {
		goto cm
	}
	dE = fz
	dc = cp
	dF = dD
u:
	dG = dc + 3
	if dG == 0 {
		goto cn
	}
	base.MemoryCopy(m, co+bw, co+(bw-(dF+dc))+-3, dG)
cn:
	dd = dG + bw
	de = dE
	goto ch
cm:
	if !(base.I32_extend8_s(cp) < 0) {
		dE = fz
		dc = cp & 31
		dF = cp<<2&384 + dD
		goto u
	}
	py = m.G1
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(py+453264+aU+2))))
	dE = aU + 3
	dc = pz
	dF = cp<<7&16256 + dD
	goto u
cj:
	CE = m.G1
	CF = m.G6
	CG = *(*int32)(unsafe.Add(a, uint32(CF)))
	m.Env.PyErr_SetString(m, CG, CE+78467)
	a = m.M
	e7 = 1
	e8 = 0
	pa = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pa {
		g = b
		h = e8
		i = e7
		goto b
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pb
	if pb != 0 {
		g = b
		h = e8
		i = e7
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	g = b
	h = e8
	i = e7
	goto b
co:
	dK = fG
	di = -216
cp:
	fI = m.G1
	pE = int32(*(*uint16)(unsafe.Add(a, uint32(fI+453040+di+216))))
	fJ = pE & 511
	fK = m.Env.PyBytes_FromStringAndSize(m, co+dK, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fI+981924+di+2480))) = fK
	if fK != 0 {
		goto cq
	}
	dL = 1
	dM = 0
	fL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fL {
		g = b
		h = dM
		i = dL
		goto b
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fM
	if fM != 0 {
		g = b
		h = dM
		i = dL
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	g = b
	h = dM
	i = dL
	goto b
cl:
	pD = m.G1
	*(*int32)(unsafe.Add(a, uint32(pD+981924+df+540))) = dh
	fG = dI + fC
	fH = dJ + 1
	if fH != 431 {
		dI = fG
		df = df + 4
		dJ = fH
		goto ck
	}
	goto co
cr:
	fO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	dN = 540
cs:
	Y = 1
	Z = 0
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF+981924+dN)))
	pH = m.Env.PyObject_Hash(m, pG)
	a = m.M
	if pH == -1 {
		g = b
		h = Z
		i = Y
		goto b
	}
	fQ = dN + 4
	if fQ != 2480 {
		dN = fQ
		goto cs
	}
	pI = m.G1
	fR = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[305]))) = fR
	if fR == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	pJ = m.G1
	fS = m.Env.PyFloat_FromDouble(m, float64(0.999))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[306]))) = fS
	if fS == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	pK = m.G1
	fT = m.Env.PyLong_FromLongLong(m, int64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[307]))) = fT
	if fT == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	pL = m.G1
	fU = m.Env.PyLong_FromLongLong(m, int64(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[308]))) = fU
	if fU == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	pM = m.G1
	fV = m.Env.PyLong_FromLongLong(m, int64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[309]))) = fV
	if fV == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	pN = m.G1
	fW = m.Env.PyLong_FromLongLong(m, int64(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[310]))) = fW
	if fW == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	pO = m.G1
	fX = m.Env.PyLong_FromLongLong(m, int64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[311]))) = fX
	if fX == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	pP = m.G1
	fY = m.Env.PyLong_FromLongLong(m, int64(4294967295))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[312]))) = fY
	if fY == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	pQ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = pQ
	fZ = 1
	cq = m.Env.PyTuple_Pack(m, fZ, b)
	a = m.M
	if cq == 0 {
		goto ct
	}
	f0 = m.G1
	f1 = Fn8129(m, 0, f0+840256, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[313]))) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < f2 {
		dO = f1
		goto cu
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = f3
	if f3 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cv:
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[313])))
	dO = pS
cu:
	if dO != 0 {
		f4 = dO
		goto w
	}
ct:
	pT = m.Env.PyErr_Occurred(m)
	a = m.M
	if pT == 0 {
		goto cw
	}
	g = b
	h = fZ
	i = 1
	goto b
cq:
	fN = di + 4
	if fN != 0 {
		dK = dK + fJ
		di = fN
		goto cp
	}
	goto cr
w:
	f5 = m.G1
	f6 = 0
	f7 = Fn8129(m, f4, f5+840344, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[314]))) = f7
	if f7 == f6 {
		goto cx
	}
	f8 = m.G1
	f9 = 0
	ga = Fn8129(m, f9, f8+840364, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[315]))) = ga
	if ga != 0 {
		goto cy
	}
cx:
	pW = m.Env.PyErr_Occurred(m)
	a = m.M
	if pW != 0 {
		goto c
	}
cy:
	pX = m.Env.PyErr_Occurred(m)
	a = m.M
	if pX != 0 {
		goto c
	}
	pY = m.Env.PyErr_Occurred(m)
	a = m.M
	if pY != 0 {
		goto c
	}
	pZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pZ != 0 {
		goto c
	}
	dP = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[313])))
	gb = Fn8129(m, p0, dP+840944, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[316]))) = gb
	if gb != 0 {
		goto cz
	}
	p1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p1 != 0 {
		goto c
	}
cz:
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[317])))
	if p3 == 0 {
		goto cA
	}
	dQ = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[298])))
	p5 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[318])))
	p6 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[319])))
	p7 = m.Env.PyObject_SetAttr(m, p4, p5, p6)
	a = m.M
	if p7 < 0 {
		goto c
	}
cA:
	dR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dR == 0 {
		goto c
	}
	p8 = m.G1
	p9 = m.Env.PyDict_GetItemString(m, dR, p8+8427)
	a = m.M
	if p9 != 0 {
		goto cB
	}
	gc = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[298])))
	qb = m.Env.PyDict_SetItemString(m, dR, gc+8427, qa)
	a = m.M
	if qb < 0 {
		goto c
	}
cB:
	qc = Fn8130(m)
	a = m.M
	if qc < 0 {
		goto c
	}
	qd = Fn8131(m)
	a = m.M
	if qd < 0 {
		goto c
	}
	qe = Fn8132(m)
	a = m.M
	if qe < 0 {
		goto c
	}
	qf = Fn8133(m)
	a = m.M
	if qf < 0 {
		goto c
	}
	qg = Fn8134(m)
	a = m.M
	if qg < 0 {
		goto c
	}
	qh = Fn8135(m)
	a = m.M
	if qh < 0 {
		goto c
	}
	qi = Fn8136(m)
	a = m.M
	if qi < 0 {
		goto c
	}
	qj = Fn8137(m)
	a = m.M
	if qj < 0 {
		goto c
	}
	qk = Fn8138(m)
	a = m.M
	if qk < 0 {
		goto c
	}
	ql = Fn8139(m)
	a = m.M
	if ql < 0 {
		goto c
	}
	qm = Fn8140(m)
	a = m.M
	if qm < 0 {
		goto c
	}
	qn = Fn8141(m)
	a = m.M
	if qn < 0 {
		goto c
	}
	qo = Fn8142(m)
	a = m.M
	if qo < 0 {
		goto c
	}
	qp = Fn8143(m)
	a = m.M
	if qp < 0 {
		goto c
	}
	qq = Fn8144(m)
	a = m.M
	if qq < 0 {
		goto c
	}
	qr = Fn8145(m)
	a = m.M
	if qr < 0 {
		goto c
	}
	qs = Fn8146(m)
	a = m.M
	if qs < 0 {
		goto c
	}
	qt = Fn8147(m)
	a = m.M
	if qt < 0 {
		goto c
	}
	qu = Fn8148(m)
	a = m.M
	if qu < 0 {
		goto c
	}
	qv = Fn8149(m)
	a = m.M
	if qv < 0 {
		goto c
	}
	qw = Fn8150(m)
	a = m.M
	if qw < 0 {
		goto c
	}
	qx = Fn8151(m)
	a = m.M
	if qx < 0 {
		goto c
	}
	qy = Fn8152(m)
	a = m.M
	if qy < 0 {
		goto c
	}
	qz = Fn8153(m)
	a = m.M
	if qz < 0 {
		goto c
	}
	qA = Fn8154(m)
	a = m.M
	if qA < 0 {
		goto c
	}
	qB = Fn8155(m)
	a = m.M
	if qB < 0 {
		goto c
	}
	dS = 0
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[320])))
	bx = Fn8156(m, qD, dS, dS)
	a = m.M
	if bx != 0 {
		goto cC
	}
	k = b
	l = 14
d:
	g = k
	h = 1
	i = l
	goto b
cw:
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[313])))
	f4 = pV
	goto w
c:
	o9 = 1
	g = b
	h = o9
	i = o9
	goto b
cC:
	gd = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[299])))
	qF = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[320])))
	qG = m.Env.PyDict_SetItem(m, qE, qF, bx)
	a = m.M
	if 0 <= qG {
		goto cD
	}
	o = bx
	p = 14
	q = dS
	r = 0
e:
	oY = 0
	D = o
	F = p
	G = q
	H = oY
	I = oY
	J = r
g:
	oZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < oZ {
		goto x
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = o0
	if o0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if H == 0 {
		ch = F
		ci = G
		cj = I
		ck = J
		goto k
	}
	y = F
	z = G
	A = H
	B = I
	C = J
f:
	o1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < o1 {
		ch = y
		ci = z
		cj = B
		ck = C
		goto k
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = o2
	if o2 != 0 {
		ch = y
		ci = z
		cj = B
		ck = C
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ch = y
	ci = z
	cj = B
	ck = C
k:
	if cj == 0 {
		c7 = ch
		c8 = ci
		c9 = ck
		goto l
	}
	c = ch
	d = ci
	e = cj
	f = ck
a:
	o3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o3 {
		c7 = c
		c8 = d
		c9 = f
		goto l
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o4
	if o4 != 0 {
		c7 = c
		c8 = d
		c9 = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c7 = c
	c8 = d
	c9 = f
l:
	if c9 == 0 {
		bt = b
		bu = c7
		bv = c8
		goto m
	}
	cl = c7
	cm = c8
	cn = c9
n:
	o5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < o5 {
		bt = b
		bu = cl
		bv = cm
		goto m
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = o6
	if o6 != 0 {
		bt = b
		bu = cl
		bv = cm
		goto m
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bt = b
	bu = cl
	bv = cm
m:
	if bv == 0 {
		k = bt
		l = bu
		goto d
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < o7 {
		k = bt
		l = bu
		goto d
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = o8
	if o8 != 0 {
		k = bt
		l = bu
		goto d
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	k = bt
	l = bu
	goto d
y:
	k = b
	l = 43
	goto d
cD:
	ge = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ge {
		goto z
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gf
	if gf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
z:
	dT = 0
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[321])))
	by = Fn8156(m, qI, dT, dT)
	a = m.M
	if by == 0 {
		k = b
		l = 15
		goto d
	}
	gg = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[299])))
	qK = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[321])))
	qL = m.Env.PyDict_SetItem(m, qJ, qK, by)
	a = m.M
	if !(0 <= qL) {
		o = by
		p = 15
		q = dT
		r = 0
		goto e
	}
	gh = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gh {
		goto A
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gi
	if gi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
A:
	dU = 0
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[322])))
	bz = Fn8156(m, qN, dU, dU)
	a = m.M
	if bz == 0 {
		k = b
		l = 16
		goto d
	}
	gj = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[299])))
	qP = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[322])))
	qQ = m.Env.PyDict_SetItem(m, qO, qP, bz)
	a = m.M
	if !(0 <= qQ) {
		o = bz
		p = 16
		q = dU
		r = 0
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gk {
		goto B
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gl
	if gl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
B:
	dV = 0
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[323])))
	bA = Fn8156(m, qS, dV, dV)
	a = m.M
	if bA == 0 {
		k = b
		l = 17
		goto d
	}
	gm = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[299])))
	qU = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[323])))
	qV = m.Env.PyDict_SetItem(m, qT, qU, bA)
	a = m.M
	if !(0 <= qV) {
		o = bA
		p = 17
		q = dV
		r = 0
		goto e
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gn {
		goto C
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gp
	if gp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
C:
	dW = 0
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[324])))
	bB = Fn8156(m, qX, dW, dW)
	a = m.M
	if bB == 0 {
		k = b
		l = 18
		goto d
	}
	gq = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[299])))
	qZ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[324])))
	q0 = m.Env.PyDict_SetItem(m, qY, qZ, bB)
	a = m.M
	if !(0 <= q0) {
		o = bB
		p = 18
		q = dW
		r = 0
		goto e
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gr {
		goto D
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gs
	if gs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
D:
	dX = 0
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[325])))
	bC = Fn8156(m, q2, dX, dX)
	a = m.M
	if bC == 0 {
		k = b
		l = 19
		goto d
	}
	gt = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[299])))
	q4 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[325])))
	q5 = m.Env.PyDict_SetItem(m, q3, q4, bC)
	a = m.M
	if !(0 <= q5) {
		o = bC
		p = 19
		q = dX
		r = 0
		goto e
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gu {
		goto E
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gv
	if gv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
E:
	dY = 0
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[326])))
	bD = Fn8156(m, q7, dY, dY)
	a = m.M
	if bD == 0 {
		k = b
		l = 20
		goto d
	}
	gw = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[299])))
	q9 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[326])))
	ra = m.Env.PyDict_SetItem(m, q8, q9, bD)
	a = m.M
	if !(0 <= ra) {
		o = bD
		p = 20
		q = dY
		r = 0
		goto e
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gx {
		goto F
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gy
	if gy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
F:
	dZ = 0
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[327])))
	bE = Fn8156(m, rc, dZ, dZ)
	a = m.M
	if bE == 0 {
		k = b
		l = 21
		goto d
	}
	gz = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[299])))
	re = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[327])))
	rf = m.Env.PyDict_SetItem(m, rd, re, bE)
	a = m.M
	if !(0 <= rf) {
		o = bE
		p = 21
		q = dZ
		r = 0
		goto e
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gA {
		goto G
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gB
	if gB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
G:
	d0 = 0
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[328])))
	bF = Fn8156(m, rh, d0, d0)
	a = m.M
	if bF == 0 {
		k = b
		l = 22
		goto d
	}
	gC = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[299])))
	rj = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[328])))
	rk = m.Env.PyDict_SetItem(m, ri, rj, bF)
	a = m.M
	if !(0 <= rk) {
		o = bF
		p = 22
		q = d0
		r = 0
		goto e
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gD {
		goto H
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gE
	if gE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
H:
	d1 = 0
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[329])))
	bG = Fn8156(m, rm, d1, d1)
	a = m.M
	if bG == 0 {
		k = b
		l = 23
		goto d
	}
	gF = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[299])))
	ro = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[329])))
	rp = m.Env.PyDict_SetItem(m, rn, ro, bG)
	a = m.M
	if !(0 <= rp) {
		o = bG
		p = 23
		q = d1
		r = 0
		goto e
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gG {
		goto I
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gH
	if gH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
I:
	d2 = 0
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[330])))
	bH = Fn8156(m, rr, d2, d2)
	a = m.M
	if bH == 0 {
		k = b
		l = 24
		goto d
	}
	gI = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[299])))
	rt = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[330])))
	ru = m.Env.PyDict_SetItem(m, rs, rt, bH)
	a = m.M
	if !(0 <= ru) {
		o = bH
		p = 24
		q = d2
		r = 0
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gJ {
		goto J
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gK
	if gK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
J:
	dj = m.G1
	CR = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = CR
	rv = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rv
	rw = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rw
	rx = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[334])))
	bI = Fn8156(m, rx, b+48, 4)
	a = m.M
	if bI == 0 {
		k = b
		l = 26
		goto d
	}
	d3 = m.G1
	CS = *(*int64)(unsafe.Add(a, uint32(d3)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = CS
	ry = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rz
	d4 = 0
cE:
	gL = *(*int32)(unsafe.Add(a, uint32(b+48+d4)))
	bJ = Fn8157(m, bI, gL)
	a = m.M
	if bJ == 0 {
		goto K
	}
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[299])))
	rC = m.Env.PyDict_SetItem(m, rB, gL, bJ)
	a = m.M
	if rC < 0 {
		goto K
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gM {
		goto L
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gN
	if gN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
L:
	gO = d4 + 4
	if gO != 16 {
		d4 = gO
		goto cE
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gP {
		goto M
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gQ
	if gQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
M:
	d5 = 0
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[335])))
	bK = Fn8156(m, rE, d5, d5)
	a = m.M
	if bK != 0 {
		goto cF
	}
	k = b
	l = 28
	goto d
o:
	o = K
	p = e5
	q = e6
	r = 0
	goto e
p:
	oX = 0
	D = K
	F = e2
	G = oX
	H = oX
	I = e3
	J = e4
	goto g
h:
	oW = 0
	y = S
	z = oW
	A = T
	B = U
	C = oW
	goto f
N:
	S = oU
	T = oV
	U = 0
	goto h
j:
	oT = 0
	D = bp
	F = bq
	G = br
	H = oT
	I = bs
	J = oT
	goto g
O:
	bp = oR
	bq = 380
	br = oS
	bs = u
	goto j
q:
	bp = e0
	bq = 439
	br = e1
	bs = t
	goto j
P:
	bp = oQ
	bq = 440
	br = 0
	bs = t
	goto j
Q:
	oP = 0
	c = oN
	d = oP
	e = oO
	f = oP
	goto a
R:
	D = oI
	F = oJ
	G = oK
	H = oL
	I = 0
	J = oM
	goto g
S:
	oI = oE
	oJ = oF
	oK = oG
	oL = oH
	oM = 0
	goto R
K:
	oE = bI
	oF = 26
	oG = 0
	oH = bJ
	goto S
cF:
	gR = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[299])))
	rG = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[335])))
	rH = m.Env.PyDict_SetItem(m, rF, rG, bK)
	a = m.M
	if !(0 <= rH) {
		o = bK
		p = 28
		q = d5
		r = 0
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gS {
		goto T
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gT
	if gT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
T:
	d6 = 0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[336])))
	bL = Fn8156(m, rJ, d6, d6)
	a = m.M
	if bL == 0 {
		k = b
		l = 29
		goto d
	}
	gU = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[299])))
	rL = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[336])))
	rM = m.Env.PyDict_SetItem(m, rK, rL, bL)
	a = m.M
	if !(0 <= rM) {
		o = bL
		p = 29
		q = d6
		r = 0
		goto e
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gV {
		goto U
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gW
	if gW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
U:
	d7 = 0
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[337])))
	bM = Fn8156(m, rO, d7, d7)
	a = m.M
	if bM == 0 {
		k = b
		l = 30
		goto d
	}
	gX = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[299])))
	rQ = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[336])))
	rR = m.Env.PyDict_SetItem(m, rP, rQ, bM)
	a = m.M
	if !(0 <= rR) {
		o = bM
		p = 30
		q = d7
		r = 0
		goto e
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gY {
		goto V
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gZ
	if gZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
V:
	d8 = 0
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[338])))
	bN = Fn8156(m, rT, d8, d8)
	a = m.M
	if bN == 0 {
		k = b
		l = 31
		goto d
	}
	g0 = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[299])))
	rV = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[336])))
	rW = m.Env.PyDict_SetItem(m, rU, rV, bN)
	a = m.M
	if !(0 <= rW) {
		o = bN
		p = 31
		q = d8
		r = 0
		goto e
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g1 {
		goto W
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g2
	if g2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
W:
	d9 = 0
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[339])))
	bO = Fn8156(m, rY, d9, d9)
	a = m.M
	if bO == 0 {
		k = b
		l = 32
		goto d
	}
	g3 = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[299])))
	r0 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[336])))
	r1 = m.Env.PyDict_SetItem(m, rZ, r0, bO)
	a = m.M
	if !(0 <= r1) {
		o = bO
		p = 32
		q = d9
		r = 0
		goto e
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < g4 {
		goto X
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = g5
	if g5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
X:
	ea = 0
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[340])))
	bP = Fn8156(m, r3, ea, ea)
	a = m.M
	if bP == 0 {
		k = b
		l = 33
		goto d
	}
	g6 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[299])))
	r5 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[336])))
	r6 = m.Env.PyDict_SetItem(m, r4, r5, bP)
	a = m.M
	if !(0 <= r6) {
		o = bP
		p = 33
		q = ea
		r = 0
		goto e
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < g7 {
		goto Y
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = g8
	if g8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
Y:
	eb = 0
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[341])))
	bQ = Fn8156(m, r8, eb, eb)
	a = m.M
	if bQ == 0 {
		k = b
		l = 34
		goto d
	}
	g9 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[299])))
	sa = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[336])))
	sb = m.Env.PyDict_SetItem(m, r9, sa, bQ)
	a = m.M
	if !(0 <= sb) {
		o = bQ
		p = 34
		q = eb
		r = 0
		goto e
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ha {
		goto Z
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hb
	if hb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
Z:
	ec = 0
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[342])))
	bR = Fn8156(m, sd, ec, ec)
	a = m.M
	if bR == 0 {
		k = b
		l = 35
		goto d
	}
	hc = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[299])))
	sf = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[336])))
	sg = m.Env.PyDict_SetItem(m, se, sf, bR)
	a = m.M
	if !(0 <= sg) {
		o = bR
		p = 35
		q = ec
		r = 0
		goto e
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hd {
		goto aa
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = he
	if he != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aa:
	ed = 0
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[343])))
	bS = Fn8156(m, si, ed, ed)
	a = m.M
	if bS == 0 {
		k = b
		l = 36
		goto d
	}
	hf = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[299])))
	sk = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[336])))
	sl = m.Env.PyDict_SetItem(m, sj, sk, bS)
	a = m.M
	if !(0 <= sl) {
		o = bS
		p = 36
		q = ed
		r = 0
		goto e
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hg {
		goto ab
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hh
	if hh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ab:
	ee = 0
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[344])))
	bT = Fn8156(m, sn, ee, ee)
	a = m.M
	if bT == 0 {
		k = b
		l = 37
		goto d
	}
	hi = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[299])))
	sp = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[336])))
	sq = m.Env.PyDict_SetItem(m, so, sp, bT)
	a = m.M
	if !(0 <= sq) {
		o = bT
		p = 37
		q = ee
		r = 0
		goto e
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hj {
		goto ac
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hk
	if hk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ac:
	ef = 0
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[345])))
	bU = Fn8156(m, ss, ef, ef)
	a = m.M
	if bU == 0 {
		k = b
		l = 38
		goto d
	}
	hl = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[299])))
	su = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[345])))
	sv = m.Env.PyDict_SetItem(m, st, su, bU)
	a = m.M
	if !(0 <= sv) {
		o = bU
		p = 38
		q = ef
		r = 0
		goto e
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hm {
		goto ad
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hn
	if hn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ad:
	eg = 0
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[346])))
	bV = Fn8156(m, sx, eg, eg)
	a = m.M
	if bV == 0 {
		k = b
		l = 39
		goto d
	}
	ho = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[299])))
	sz = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[346])))
	sA = m.Env.PyDict_SetItem(m, sy, sz, bV)
	a = m.M
	if !(0 <= sA) {
		o = bV
		p = 39
		q = eg
		r = 0
		goto e
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hp {
		goto ae
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hq
	if hq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ae:
	eh = 0
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[347])))
	bW = Fn8156(m, sC, eh, eh)
	a = m.M
	if bW == 0 {
		k = b
		l = 40
		goto d
	}
	hr = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[299])))
	sE = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[348])))
	sF = m.Env.PyDict_SetItem(m, sD, sE, bW)
	a = m.M
	if !(0 <= sF) {
		o = bW
		p = 40
		q = eh
		r = 0
		goto e
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hs {
		goto af
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ht
	if ht != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
af:
	ei = 0
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[349])))
	bX = Fn8156(m, sH, ei, ei)
	a = m.M
	if bX == 0 {
		k = b
		l = 41
		goto d
	}
	hu = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[299])))
	sJ = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[348])))
	sK = m.Env.PyDict_SetItem(m, sI, sJ, bX)
	a = m.M
	if !(0 <= sK) {
		o = bX
		p = 41
		q = ei
		r = 0
		goto e
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hv {
		goto ag
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hw
	if hw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ag:
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[327])))
	ah = Fn8158(m, sM)
	a = m.M
	if ah == 0 {
		goto y
	}
	sN = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[350])))
	sO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(sO)+72))
	if hy == 0 {
		goto cG
	}
	sP = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, ah, hx)
	a = m.M
	bY = sP
cH:
	if bY != 0 {
		goto cI
	}
	hz = 0
	c = 43
	d = hz
	e = ah
	f = hz
	goto a
cG:
	sQ = m.Env.PyObject_GetAttr(m, ah, hx)
	a = m.M
	bY = sQ
	goto cH
cI:
	hA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hA {
		goto ah
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hB
	if hB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ah:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hC
	sR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sS
	bZ = Fn8159(m, bY, b+52, -2147483647, hC)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hD {
		goto ai
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hE
	if hE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ai:
	if bZ == 0 {
		goto y
	}
	hF = 0
	hG = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[299])))
	sU = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[352])))
	sV = m.Env.PyDict_SetItem(m, sT, sU, bZ)
	a = m.M
	if !(hF <= sV) {
		o = bZ
		p = 43
		q = hF
		r = 0
		goto e
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hH {
		goto aj
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hI
	if hI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aj:
	cr = m.G1
	hJ = 0
	sW = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[353])))
	sX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[354])))
	sY = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[299])))
	sZ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[355])))
	ai = Fn8160(m, cr+839632, hJ, sW, hJ, sX, sY, sZ)
	a = m.M
	if ai == 0 {
		k = b
		l = 46
		goto d
	}
	s0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	s1 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = ej
	hK = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < hK {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = hK + 1
cJ:
	hL = 0
	hM = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[299])))
	s3 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[353])))
	s4 = m.Env.PyDict_SetItem(m, s2, s3, ai)
	a = m.M
	if !(hL <= s4) {
		o = ai
		p = 46
		q = hL
		r = 0
		goto e
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hN {
		goto ak
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hO
	if hO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ak:
	ek = 0
	el = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[302])))
	hP = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[357])))
	s6 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[354])))
	K = Fn8161(m, ek, s5, hP, hP, s6, ek)
	a = m.M
	if K == 0 {
		k = b
		l = 51
		goto d
	}
	hQ = 52
	cs = m.G1
	em = 0
	s7 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[358])))
	s8 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[354])))
	s9 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[299])))
	ta = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[359])))
	aj = Fn8160(m, cs+839648, em, s7, em, s8, s9, ta)
	a = m.M
	if aj == em {
		e5 = hQ
		e6 = ek
		goto o
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	td = m.G9
	te = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[360])))
	if tc != td {
		goto cK
	}
	tf = m.Env.PyDict_SetItem(m, K, hR, aj)
	a = m.M
	hS = tf
cL:
	hT = 0
	if hS < hT {
		o = K
		p = hQ
		q = hT
		r = aj
		goto e
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hU {
		goto al
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hV
	if hV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	dk = 0
	hW = 55
	ct = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[361])))
	ti = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[354])))
	tj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[299])))
	tk = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[362])))
	aa = Fn8160(m, ct+839664, dk, th, dk, ti, tj, tk)
	a = m.M
	if aa == dk {
		e5 = hW
		e6 = dk
		goto o
	}
	tl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	tm = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = en
	hX = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hX {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = hX + 1
cM:
	tn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	to = m.G9
	tp = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[364])))
	if tn != to {
		goto cN
	}
	tq = m.Env.PyDict_SetItem(m, K, hY, aa)
	a = m.M
	hZ = tq
cO:
	h0 = 0
	if hZ < h0 {
		e2 = hW
		e3 = h0
		e4 = aa
		goto p
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < h1 {
		goto am
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = h2
	if h2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
am:
	dl = 0
	h3 = 71
	cu = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[365])))
	tt = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[354])))
	tu = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[299])))
	tv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[366])))
	ak = Fn8160(m, cu+839680, dl, ts, dl, tt, tu, tv)
	a = m.M
	if ak == dl {
		e5 = h3
		e6 = dl
		goto o
	}
	tw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ty = m.G9
	tz = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[367])))
	if tx != ty {
		goto cP
	}
	tA = m.Env.PyDict_SetItem(m, K, h4, ak)
	a = m.M
	h5 = tA
cQ:
	h6 = 0
	if h5 < h6 {
		e2 = h3
		e3 = h6
		e4 = ak
		goto p
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < h7 {
		goto an
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h8
	if h8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	h9 = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[302])))
	tD = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[357])))
	ia = 51
	tE = m.G8
	aV = Fn8162(m, tE, tD, tC, K)
	a = m.M
	if aV != 0 {
		goto cR
	}
	ib = 0
	o = K
	p = ia
	q = ib
	r = ib
	goto e
cK:
	tg = m.Env.PyObject_SetItem(m, K, hR, aj)
	a = m.M
	hS = tg
	goto cL
cN:
	tr = m.Env.PyObject_SetItem(m, K, hY, aa)
	a = m.M
	hZ = tr
	goto cO
cP:
	tB = m.Env.PyObject_SetItem(m, K, h4, ak)
	a = m.M
	h5 = tB
	goto cQ
cR:
	tF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	ic = 0
	id = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[299])))
	tH = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[357])))
	tI = m.Env.PyDict_SetItem(m, tG, tH, aV)
	a = m.M
	if tI < ic {
		e2 = ia
		e3 = ic
		e4 = aV
		goto p
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ie {
		goto ao
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ig
	if ig != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ao:
	ih = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ih {
		goto ap
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ii
	if ii != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[320])))
	al = Fn8158(m, tK)
	a = m.M
	if al == 0 {
		k = b
		l = 75
		goto d
	}
	tL = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[368])))
	tM = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(tM)+72))
	if ik == 0 {
		goto cS
	}
	tN = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, al, ij)
	a = m.M
	aW = tN
cT:
	if aW != 0 {
		goto cU
	}
	il = 0
	o = al
	p = 75
	q = il
	r = il
	goto e
cS:
	tO = m.Env.PyObject_GetAttr(m, al, ij)
	a = m.M
	aW = tO
	goto cT
cU:
	im = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < im {
		goto aq
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = in
	if in != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	L = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if L == 0 {
		cl = 75
		cm = 0
		cn = aW
		goto n
	}
	io = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < io {
		goto ar
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ip
	if ip != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ar:
	iq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iq {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = iq + 1
cV:
	dm = 75
	v = Fn8163(m, L)
	a = m.M
	if v == 0 {
		o = L
		p = dm
		q = 0
		r = L
		goto e
	}
	ir = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ir {
		goto as
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = is
	if is != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	E = Fn8164(m, v)
	a = m.M
	if E == 0 {
		oE = L
		oF = dm
		oG = 0
		oH = v
		goto S
	}
	eo = 0
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[369])))
	tP = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[354])))
	s = Fn8161(m, E, v, iu, iu, tP, eo)
	a = m.M
	if s == eo {
		oI = L
		oJ = dm
		oK = eo
		oL = v
		oM = E
		goto R
	}
	if v == L {
		goto cW
	}
	tQ = m.G1
	tR = m.Env.PyDict_SetItemString(m, s, tQ+89309, L)
	a = m.M
	if !(0 <= tR) {
		D = L
		F = dm
		G = 0
		H = v
		I = s
		J = E
		goto g
	}
cW:
	iv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iv {
		goto at
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iw
	if iw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	ix = 0
	P = m.Env.PyList_New(m, ix)
	a = m.M
	if P == 0 {
		y = 75
		z = ix
		A = v
		B = s
		C = E
		goto f
	}
	dn = 0
	iy = 76
	cv = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[370])))
	tT = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[354])))
	tU = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[299])))
	tV = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[371])))
	ab = Fn8160(m, cv+839696, dn, tS, dn, tT, tU, tV)
	a = m.M
	if ab == dn {
		D = P
		F = iy
		G = dn
		H = v
		I = s
		J = E
		goto g
	}
	tW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	tX = m.Env.PyList_Append(m, P, ab)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tZ = m.G9
	t0 = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[360])))
	if tY != tZ {
		goto cX
	}
	t1 = m.Env.PyDict_SetItem(m, s, iz, ab)
	a = m.M
	iA = t1
cY:
	if 0 <= iA {
		goto cZ
	}
	D = P
	F = iy
	G = ab
	H = v
	I = s
	J = E
	goto g
cX:
	t2 = m.Env.PyObject_SetItem(m, s, iz, ab)
	a = m.M
	iA = t2
	goto cY
cZ:
	iB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iB {
		goto au
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iC
	if iC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	do = 0
	iD = 81
	cw = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[372])))
	t4 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[354])))
	t5 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[299])))
	t6 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[373])))
	am = Fn8160(m, cw+839712, do, t3, do, t4, t5, t6)
	a = m.M
	if am == do {
		D = P
		F = iD
		G = do
		H = v
		I = s
		J = E
		goto g
	}
	t7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t9 = m.G9
	ua = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[374])))
	if t8 != t9 {
		goto c0
	}
	ub = m.Env.PyDict_SetItem(m, s, iE, am)
	a = m.M
	iF = ub
c1:
	if 0 <= iF {
		goto c2
	}
	D = P
	F = iD
	G = am
	H = v
	I = s
	J = E
	goto g
c0:
	uc = m.Env.PyObject_SetItem(m, s, iE, am)
	a = m.M
	iF = uc
	goto c1
c2:
	iG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iG {
		goto av
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iH
	if iH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
av:
	dp = 0
	iI = 85
	cx = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[375])))
	ue = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[354])))
	uf = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[299])))
	ug = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[376])))
	an = Fn8160(m, cx+839728, dp, ud, dp, ue, uf, ug)
	a = m.M
	if an == dp {
		D = P
		F = iI
		G = dp
		H = v
		I = s
		J = E
		goto g
	}
	uh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(s)+4))
	uj = m.G9
	uk = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[377])))
	if ui != uj {
		goto c3
	}
	ul = m.Env.PyDict_SetItem(m, s, iJ, an)
	a = m.M
	iK = ul
c4:
	if 0 <= iK {
		goto c5
	}
	D = P
	F = iI
	G = an
	H = v
	I = s
	J = E
	goto g
c3:
	um = m.Env.PyObject_SetItem(m, s, iJ, an)
	a = m.M
	iK = um
	goto c4
c5:
	iL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iL {
		goto aw
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iM
	if iM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aw:
	dq = 0
	iN = 88
	cy = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[378])))
	uo = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[354])))
	up = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[299])))
	uq = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[379])))
	ao = Fn8160(m, cy+839744, dq, un, dq, uo, up, uq)
	a = m.M
	if ao == dq {
		D = P
		F = iN
		G = dq
		H = v
		I = s
		J = E
		goto g
	}
	ur = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	us = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ut = m.G9
	uu = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[380])))
	if us != ut {
		goto c6
	}
	uv = m.Env.PyDict_SetItem(m, s, iO, ao)
	a = m.M
	iP = uv
c7:
	if 0 <= iP {
		goto c8
	}
	D = P
	F = iN
	G = ao
	H = v
	I = s
	J = E
	goto g
c6:
	uw = m.Env.PyObject_SetItem(m, s, iO, ao)
	a = m.M
	iP = uw
	goto c7
c8:
	iQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iQ {
		goto ax
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iR
	if iR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ax:
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[369])))
	ap = Fn8162(m, E, uy, v, s)
	a = m.M
	if ap == 0 {
		D = P
		F = 75
		G = 0
		H = v
		I = s
		J = E
		goto g
	}
	uz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	Fn8165(m, P, ap)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iS {
		goto ay
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iT
	if iT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ay:
	iU = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[299])))
	uB = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[369])))
	uC = m.Env.PyDict_SetItem(m, uA, uB, ap)
	a = m.M
	if !(0 <= uC) {
		y = 75
		z = ap
		A = v
		B = s
		C = E
		goto f
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iV {
		goto az
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iW
	if iW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
az:
	iX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iX {
		goto aA
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iY
	if iY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	iZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iZ {
		goto aB
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = i0
	if i0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aB:
	i1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i1 {
		goto aC
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i2
	if i2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aC:
	W = 1
	ep = 0
	cz = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[381])))
	uE = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[354])))
	uF = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[299])))
	uG = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[382])))
	aX = Fn8160(m, cz+839760, ep, uD, ep, uE, uF, uG)
	a = m.M
	if aX == 0 {
		g = b
		h = W
		i = 98
		goto b
	}
	uH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	i3 = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[299])))
	uJ = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[381])))
	uK = m.Env.PyDict_SetItem(m, uI, uJ, aX)
	a = m.M
	if !(0 <= uK) {
		S = 98
		T = aX
		U = ep
		goto h
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i4 {
		goto aD
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i5
	if i5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aD:
	eq = 0
	er = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[302])))
	i6 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[383])))
	uM = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[354])))
	X = Fn8161(m, eq, uL, i6, i6, uM, eq)
	a = m.M
	if X == 0 {
		g = b
		h = W
		i = 108
		goto b
	}
	i7 = 109
	cA = m.G1
	es = 0
	uN = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[384])))
	uO = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[354])))
	uP = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[299])))
	uQ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[385])))
	aq = Fn8160(m, cA+839776, es, uN, es, uO, uP, uQ)
	a = m.M
	if aq == es {
		S = i7
		T = X
		U = eq
		goto h
	}
	uR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	uS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	uT = m.G9
	uU = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[360])))
	if uS != uT {
		goto c9
	}
	uV = m.Env.PyDict_SetItem(m, X, i8, aq)
	a = m.M
	i9 = uV
da:
	ja = 0
	if ja <= i9 {
		goto db
	}
	y = i7
	z = 0
	A = X
	B = ja
	C = aq
	goto f
c9:
	uW = m.Env.PyObject_SetItem(m, X, i8, aq)
	a = m.M
	i9 = uW
	goto da
db:
	jb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jb {
		goto aE
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jc
	if jc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aE:
	jd = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[302])))
	uY = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[383])))
	je = 108
	uZ = m.G8
	aY = Fn8162(m, uZ, uY, uX, X)
	a = m.M
	if aY == 0 {
		oU = je
		oV = X
		goto N
	}
	u0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	jf = 0
	jg = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[299])))
	u2 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[383])))
	u3 = m.Env.PyDict_SetItem(m, u1, u2, aY)
	a = m.M
	if !(jf <= u3) {
		y = je
		z = 0
		A = X
		B = jf
		C = aY
		goto f
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jh {
		goto aF
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ji
	if ji != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aF:
	jj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jj {
		goto aG
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jk
	if jk != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aG:
	et = 0
	eu = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[302])))
	jl = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[386])))
	u5 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[354])))
	n = Fn8161(m, et, u4, jl, jl, u5, et)
	a = m.M
	if n == 0 {
		g = b
		h = W
		i = 114
		goto b
	}
	jm = 115
	cB = m.G1
	ev = 0
	u6 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[387])))
	u7 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[354])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[299])))
	u9 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[388])))
	ar = Fn8160(m, cB+839792, ev, u6, ev, u7, u8, u9)
	a = m.M
	if ar == ev {
		S = jm
		T = n
		U = et
		goto h
	}
	va = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	vb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vc = m.G9
	vd = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[360])))
	if vb != vc {
		goto dc
	}
	ve = m.Env.PyDict_SetItem(m, n, jn, ar)
	a = m.M
	jo = ve
dd:
	jp = 0
	if jp <= jo {
		goto de
	}
	y = jm
	z = 0
	A = n
	B = jp
	C = ar
	goto f
dc:
	vf = m.Env.PyObject_SetItem(m, n, jn, ar)
	a = m.M
	jo = vf
	goto dd
de:
	jq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jq {
		goto aH
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jr
	if jr != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aH:
	js = 122
	dr = 0
	cC = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[389])))
	vh = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[354])))
	vi = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[299])))
	vj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[390])))
	as = Fn8160(m, cC+839808, dr, vg, dr, vh, vi, vj)
	a = m.M
	if as == dr {
		S = js
		T = n
		U = dr
		goto h
	}
	vk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	vl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vm = m.G9
	vn = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[391])))
	if vl != vm {
		goto df
	}
	vo = m.Env.PyDict_SetItem(m, n, jt, as)
	a = m.M
	ju = vo
dg:
	jv = 0
	if jv <= ju {
		goto dh
	}
	y = js
	z = 0
	A = n
	B = jv
	C = as
	goto f
df:
	vp = m.Env.PyObject_SetItem(m, n, jt, as)
	a = m.M
	ju = vp
	goto dg
dh:
	jw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jw {
		goto aI
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jx
	if jx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aI:
	jy = 149
	ew = 0
	cD = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[392])))
	vr = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[354])))
	vs = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[299])))
	vt = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[393])))
	at = Fn8160(m, cD+839824, 8, vq, ew, vr, vs, vt)
	a = m.M
	if at == ew {
		S = jy
		T = n
		U = ew
		goto h
	}
	vu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	vv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vw = m.G9
	vx = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[394])))
	if vv != vw {
		goto di
	}
	vy = m.Env.PyDict_SetItem(m, n, jz, at)
	a = m.M
	jA = vy
dj:
	jB = 0
	if jB <= jA {
		goto dk
	}
	y = jy
	z = 0
	A = n
	B = jB
	C = at
	goto f
di:
	vz = m.Env.PyObject_SetItem(m, n, jz, at)
	a = m.M
	jA = vz
	goto dj
dk:
	jC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jC {
		goto aJ
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jD
	if jD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	jE = 204
	ex = 0
	cE = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[395])))
	vB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[354])))
	vC = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[299])))
	vD = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[396])))
	au = Fn8160(m, cE+839840, 8, vA, ex, vB, vC, vD)
	a = m.M
	if au == ex {
		S = jE
		T = n
		U = ex
		goto h
	}
	vE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	vF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vG = m.G9
	vH = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[397])))
	if vF != vG {
		goto dl
	}
	vI = m.Env.PyDict_SetItem(m, n, jF, au)
	a = m.M
	jG = vI
dm:
	jH = 0
	if jH <= jG {
		goto dn
	}
	y = jE
	z = 0
	A = n
	B = jH
	C = au
	goto f
dl:
	vJ = m.Env.PyObject_SetItem(m, n, jF, au)
	a = m.M
	jG = vJ
	goto dm
dn:
	jI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jI {
		goto aK
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jJ
	if jJ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aK:
	jK = 239
	ey = 0
	cF = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[398])))
	vL = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[354])))
	vM = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[299])))
	vN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[399])))
	av = Fn8160(m, cF+839856, 8, vK, ey, vL, vM, vN)
	a = m.M
	if av == ey {
		S = jK
		T = n
		U = ey
		goto h
	}
	vO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	vP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vQ = m.G9
	vR = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[400])))
	if vP != vQ {
		goto do
	}
	vS = m.Env.PyDict_SetItem(m, n, jL, av)
	a = m.M
	jM = vS
dp:
	jN = 0
	if jN <= jM {
		goto dq
	}
	y = jK
	z = 0
	A = n
	B = jN
	C = av
	goto f
do:
	vT = m.Env.PyObject_SetItem(m, n, jL, av)
	a = m.M
	jM = vT
	goto dp
dq:
	jO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jO {
		goto aL
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jP
	if jP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aL:
	jQ = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[302])))
	vV = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[386])))
	jR = 114
	vW = m.G8
	aZ = Fn8162(m, vW, vV, vU, n)
	a = m.M
	if aZ == 0 {
		oU = jR
		oV = n
		goto N
	}
	vX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	jS = 0
	jT = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[299])))
	vZ = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[386])))
	v0 = m.Env.PyDict_SetItem(m, vY, vZ, aZ)
	a = m.M
	if !(jS <= v0) {
		y = jR
		z = 0
		A = n
		B = jS
		C = aZ
		goto f
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jU {
		goto aM
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jV
	if jV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aM:
	jW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jW {
		goto aN
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jX
	if jX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aN:
	v1 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[321])))
	aw = Fn8158(m, v2)
	a = m.M
	if aw == 0 {
		g = b
		h = W
		i = 253
		goto b
	}
	v3 = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[401])))
	v4 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(v4)+72))
	if jZ == 0 {
		goto dr
	}
	v5 = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, aw, jY)
	a = m.M
	b0 = v5
ds:
	if b0 != 0 {
		goto dt
	}
	j0 = 0
	c = 253
	d = j0
	e = aw
	f = j0
	goto a
dr:
	v6 = m.Env.PyObject_GetAttr(m, aw, jY)
	a = m.M
	b0 = v6
	goto ds
dt:
	j1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < j1 {
		goto aO
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = j2
	if j2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aO:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j3
	v7 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v8
	b1 = Fn8159(m, b0, b+52, -2147483647, j3)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < j4 {
		goto aP
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = j5
	if j5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aP:
	if b1 == 0 {
		g = b
		h = W
		i = 253
		goto b
	}
	j6 = 0
	j7 = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[299])))
	wa = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[403])))
	wb = m.Env.PyDict_SetItem(m, v9, wa, b1)
	a = m.M
	if !(j6 <= wb) {
		S = 253
		T = b1
		U = j6
		goto h
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < j8 {
		goto aQ
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = j9
	if j9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aQ:
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[321])))
	ax = Fn8158(m, wd)
	a = m.M
	if ax == 0 {
		g = b
		h = W
		i = 254
		goto b
	}
	we = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[401])))
	wf = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(wf)+72))
	if kb == 0 {
		goto du
	}
	wg = m.T0[kb].(func(*base.Module, int32, int32) int32)(m, ax, ka)
	a = m.M
	a0 = wg
dv:
	if a0 != 0 {
		goto dw
	}
	cl = 254
	cm = 0
	cn = ax
	goto n
du:
	wh = m.Env.PyObject_GetAttr(m, ax, ka)
	a = m.M
	a0 = wh
	goto dv
dw:
	kc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kc {
		goto aR
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kd
	if kd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aR:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ez
	eA = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wi
	wj = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wj
	a1 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[405])))
	if a1 == ez {
		kj = a0
		goto dx
	}
	ke = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ke {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ke + 1
dy:
	b2 = m.Env.PyObject_Vectorcall(m, a0, b+52, int32(-2147483647), a1)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kf {
		goto aS
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kg
	if kg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aS:
	kh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kh {
		goto aT
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ki
	if ki != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aT:
	if b2 != 0 {
		goto dz
	}
	kj = 0
dx:
	ch = 254
	ci = 0
	cj = kj
	ck = ez
	goto k
dz:
	kk = 0
	kl = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[299])))
	wl = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[406])))
	wm = m.Env.PyDict_SetItem(m, wk, wl, b2)
	a = m.M
	if !(kk <= wm) {
		S = 254
		T = b2
		U = kk
		goto h
	}
	km = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < km {
		goto aU
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kn
	if kn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aU:
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[323])))
	ay = Fn8158(m, wo)
	a = m.M
	if ay == 0 {
		g = b
		h = W
		i = 255
		goto b
	}
	wp = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[407])))
	wq = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(wq)+72))
	if kp == 0 {
		goto dA
	}
	wr = m.T0[kp].(func(*base.Module, int32, int32) int32)(m, ay, ko)
	a = m.M
	b3 = wr
dB:
	if b3 != 0 {
		goto dC
	}
	cl = 255
	cm = 0
	cn = ay
	goto n
dA:
	ws = m.Env.PyObject_GetAttr(m, ay, ko)
	a = m.M
	b3 = ws
	goto dB
dC:
	kq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kq {
		goto aV
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kr
	if kr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aV:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ks
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wu
	b4 = Fn8159(m, b3, b+52, -2147483647, ks)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kt {
		goto aW
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ku
	if ku != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aW:
	if b4 == 0 {
		g = b
		h = W
		i = 255
		goto b
	}
	kv = 0
	kw = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[299])))
	ww = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[408])))
	wx = m.Env.PyDict_SetItem(m, wv, ww, b4)
	a = m.M
	if !(kv <= wx) {
		S = 255
		T = b4
		U = kv
		goto h
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < kx {
		goto aX
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ky
	if ky != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aX:
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 == 0 {
		g = b
		h = W
		i = 256
		goto b
	}
	kz = 0
	kA = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[299])))
	wz = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[409])))
	wA = m.Env.PyDict_SetItem(m, wy, wz, b5)
	a = m.M
	if !(kz <= wA) {
		S = 256
		T = b5
		U = kz
		goto h
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < kB {
		goto aY
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = kC
	if kC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aY:
	b6 = m.Env.PyDict_New(m)
	a = m.M
	if b6 == 0 {
		g = b
		h = W
		i = 257
		goto b
	}
	kD = 0
	kE = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[299])))
	wC = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[410])))
	wD = m.Env.PyDict_SetItem(m, wB, wC, b6)
	a = m.M
	if !(kD <= wD) {
		S = 257
		T = b6
		U = kD
		goto h
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kF {
		goto aZ
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = kG
	if kG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aZ:
	eB = 0
	cG = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[411])))
	wF = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[354])))
	wG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[299])))
	wH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[412])))
	a2 = Fn8160(m, cG+839872, eB, wE, eB, wF, wG, wH)
	a = m.M
	if a2 == 0 {
		g = b
		h = W
		i = 260
		goto b
	}
	wI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	kH = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[299])))
	wK = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[411])))
	wL = m.Env.PyDict_SetItem(m, wJ, wK, a2)
	a = m.M
	if !(0 <= wL) {
		S = 260
		T = a2
		U = eB
		goto h
	}
	kI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kI {
		goto a0
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kJ
	if kJ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a0:
	b7 = 0
	cH = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[413])))
	wN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[354])))
	wO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[299])))
	wP = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[414])))
	a3 = Fn8160(m, cH+839888, b7, wM, b7, wN, wO, wP)
	a = m.M
	if a3 == 0 {
		g = b
		h = W
		i = 264
		goto b
	}
	wQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	kK = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[299])))
	wS = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[413])))
	wT = m.Env.PyDict_SetItem(m, wR, wS, a3)
	a = m.M
	if !(0 <= wT) {
		kL = 0
		y = 264
		z = kL
		A = a3
		B = kL
		C = b7
		goto f
	}
	kM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kM {
		goto a1
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kN
	if kN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a1:
	wU = m.G20
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wV
	w = 1
	N = m.Env.PyTuple_FromArray(m, b+48, w)
	a = m.M
	if N == 0 {
		g = b
		h = w
		i = 268
		goto b
	}
	kO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kO {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = kO + 1
dD:
	ds = 268
	O = Fn8163(m, N)
	a = m.M
	if O == 0 {
		y = ds
		z = N
		A = N
		B = 0
		C = b7
		goto f
	}
	kP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kP {
		goto a2
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kQ
	if kQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a2:
	V = Fn8164(m, O)
	a = m.M
	if V == 0 {
		y = ds
		z = 0
		A = N
		B = O
		C = b7
		goto f
	}
	eC = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[415])))
	wW = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[354])))
	wX = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[416])))
	Q = Fn8161(m, V, O, kR, kR, wW, wX)
	a = m.M
	if Q == 0 {
		y = ds
		z = V
		A = N
		B = O
		C = b7
		goto f
	}
	if O == N {
		goto dE
	}
	wY = m.G1
	wZ = m.Env.PyDict_SetItemString(m, Q, wY+89309, N)
	a = m.M
	if !(0 <= wZ) {
		y = ds
		z = V
		A = N
		B = O
		C = Q
		goto f
	}
dE:
	kS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kS {
		goto a3
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kT
	if kT != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a3:
	ac = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ac == 0 {
		c = 268
		d = V
		e = O
		f = Q
		goto a
	}
	cI = m.G1
	kU = 0
	w0 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[417])))
	w1 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[354])))
	w2 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[299])))
	w3 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[418])))
	ad = Fn8160(m, cI+839904, kU, w0, kU, w1, w2, w3)
	a = m.M
	if ad == 0 {
		y = 271
		z = V
		A = ac
		B = O
		C = Q
		goto f
	}
	w4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	w5 = m.Env.PyList_Append(m, ac, ad)
	a = m.M
	w6 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	w7 = m.G9
	w8 = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[360])))
	if w6 != w7 {
		goto dF
	}
	w9 = m.Env.PyDict_SetItem(m, Q, kV, ad)
	a = m.M
	kW = w9
dG:
	if 0 <= kW {
		goto dH
	}
	D = ad
	F = 271
	G = V
	H = ac
	I = O
	J = Q
	goto g
dF:
	xa = m.Env.PyObject_SetItem(m, Q, kV, ad)
	a = m.M
	kW = xa
	goto dG
dH:
	kX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kX {
		goto a4
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kY
	if kY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a4:
	xb = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[415])))
	az = Fn8162(m, V, xc, O, Q)
	a = m.M
	if az == 0 {
		y = 268
		z = V
		A = ac
		B = O
		C = Q
		goto f
	}
	xd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	Fn8165(m, ac, az)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kZ {
		goto a5
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = k0
	if k0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a5:
	k1 = 0
	k2 = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[299])))
	xf = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[415])))
	xg = m.Env.PyDict_SetItem(m, xe, xf, az)
	a = m.M
	if !(k1 <= xg) {
		D = az
		F = 268
		G = V
		H = k1
		I = O
		J = Q
		goto g
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < k3 {
		goto a6
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = k4
	if k4 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a6:
	k5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k5 {
		goto a7
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = k6
	if k6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a7:
	k7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < k7 {
		goto a8
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = k8
	if k8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a8:
	k9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < k9 {
		goto a9
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = la
	if la != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a9:
	lb = 0
	cJ = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[419])))
	xi = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[354])))
	xj = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[299])))
	xk = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[420])))
	a4 = Fn8160(m, cJ+839920, 8, xh, lb, xi, xj, xk)
	a = m.M
	if a4 == 0 {
		g = b
		h = w
		i = 276
		goto b
	}
	xl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	lc = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[299])))
	xn = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[419])))
	xo = m.Env.PyDict_SetItem(m, xm, xn, a4)
	a = m.M
	if !(0 <= xo) {
		c = 276
		d = lb
		e = a4
		f = 0
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ld {
		goto ba
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = le
	if le != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ba:
	cK = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[421])))
	xq = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[354])))
	xr = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[299])))
	xs = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[422])))
	aA = Fn8160(m, cK+839936, 8, xp, 0, xq, xr, xs)
	a = m.M
	if aA == 0 {
		g = b
		h = w
		i = 286
		goto b
	}
	xt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	xu = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = eD
	lf = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < lf {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = lf + 1
dI:
	lg = 0
	lh = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[299])))
	xw = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[421])))
	xx = m.Env.PyDict_SetItem(m, xv, xw, aA)
	a = m.M
	if !(lg <= xx) {
		c = 286
		d = lg
		e = aA
		f = 0
		goto a
	}
	li = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < li {
		goto bb
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lj
	if lj != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bb:
	eE = 0
	cL = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[424])))
	xz = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[354])))
	xA = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[299])))
	xB = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[425])))
	a5 = Fn8160(m, cL+839952, eE, xy, eE, xz, xA, xB)
	a = m.M
	if a5 == 0 {
		g = b
		h = w
		i = 295
		goto b
	}
	xC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	lk = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[299])))
	xE = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[424])))
	xF = m.Env.PyDict_SetItem(m, xD, xE, a5)
	a = m.M
	if !(0 <= xF) {
		c = 295
		d = eE
		e = a5
		f = 0
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ll {
		goto bc
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lm
	if lm != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bc:
	eF = 0
	cM = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[426])))
	xH = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[354])))
	xI = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[299])))
	xJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[427])))
	a6 = Fn8160(m, cM+839968, eF, xG, eF, xH, xI, xJ)
	a = m.M
	if a6 == 0 {
		g = b
		h = w
		i = 305
		goto b
	}
	xK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	ln = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[299])))
	xM = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[426])))
	xN = m.Env.PyDict_SetItem(m, xL, xM, a6)
	a = m.M
	if !(0 <= xN) {
		c = 305
		d = eF
		e = a6
		f = 0
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lo {
		goto bd
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lp
	if lp != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bd:
	eG = 0
	cN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[428])))
	xP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[354])))
	xQ = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[299])))
	xR = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[429])))
	a7 = Fn8160(m, cN+839984, eG, xO, eG, xP, xQ, xR)
	a = m.M
	if a7 == 0 {
		g = b
		h = w
		i = 349
		goto b
	}
	xS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	lq = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[299])))
	xU = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[428])))
	xV = m.Env.PyDict_SetItem(m, xT, xU, a7)
	a = m.M
	if !(0 <= xV) {
		c = 349
		d = eG
		e = a7
		f = 0
		goto a
	}
	lr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lr {
		goto be
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ls
	if ls != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
be:
	eH = 0
	cO = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[430])))
	xX = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[354])))
	xY = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[299])))
	xZ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[431])))
	a8 = Fn8160(m, cO+840000, eH, xW, eH, xX, xY, xZ)
	a = m.M
	if a8 == 0 {
		g = b
		h = w
		i = 353
		goto b
	}
	x0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	lt = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[299])))
	x2 = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[430])))
	x3 = m.Env.PyDict_SetItem(m, x1, x2, a8)
	a = m.M
	if !(0 <= x3) {
		c = 353
		d = eH
		e = a8
		f = 0
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lu {
		goto bf
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lv
	if lv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bf:
	eI = 0
	cP = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[432])))
	x5 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[354])))
	x6 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[299])))
	x7 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[433])))
	a9 = Fn8160(m, cP+840016, eI, x4, eI, x5, x6, x7)
	a = m.M
	if a9 == 0 {
		g = b
		h = w
		i = 368
		goto b
	}
	x8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	lw = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[299])))
	ya = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[432])))
	yb = m.Env.PyDict_SetItem(m, x9, ya, a9)
	a = m.M
	if !(0 <= yb) {
		c = 368
		d = eI
		e = a9
		f = 0
		goto a
	}
	lx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lx {
		goto bg
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ly
	if ly != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bg:
	b8 = 0
	cQ = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[434])))
	yd = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[354])))
	ye = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[299])))
	yf = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[435])))
	ba = Fn8160(m, cQ+840032, b8, yc, b8, yd, ye, yf)
	a = m.M
	if ba == 0 {
		g = b
		h = w
		i = 372
		goto b
	}
	yg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	lz = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[299])))
	yi = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[434])))
	yj = m.Env.PyDict_SetItem(m, yh, yi, ba)
	a = m.M
	if !(0 <= yj) {
		c = 372
		d = 0
		e = ba
		f = b8
		goto a
	}
	lA = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lA {
		goto bh
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lB
	if lB != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bh:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		g = b
		h = w
		i = 380
		goto b
	}
	cR = 380
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[348])))
	aB = Fn8158(m, yl)
	a = m.M
	if aB == 0 {
		c = cR
		d = 0
		e = u
		f = b8
		goto a
	}
	ym = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[436])))
	yn = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(yn)+72))
	if lD == 0 {
		goto dJ
	}
	yo = m.T0[lD].(func(*base.Module, int32, int32) int32)(m, aB, lC)
	a = m.M
	ae = yo
dK:
	if ae != 0 {
		goto dL
	}
	c = cR
	d = aB
	e = u
	f = b8
	goto a
dJ:
	yp = m.Env.PyObject_GetAttr(m, aB, lC)
	a = m.M
	ae = yp
	goto dK
dL:
	lE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lE {
		goto bi
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lF
	if lF != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bi:
	yq = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[437])))
	yr = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(yr)+72))
	if lH == 0 {
		goto dM
	}
	ys = m.T0[lH].(func(*base.Module, int32, int32) int32)(m, ae, lG)
	a = m.M
	aC = ys
dN:
	if aC != 0 {
		goto dO
	}
	c = cR
	d = 0
	e = u
	f = ae
	goto a
dM:
	yt = m.Env.PyObject_GetAttr(m, ae, lG)
	a = m.M
	aC = yt
	goto dN
dO:
	lI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lI {
		goto bj
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lJ
	if lJ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bj:
	yu = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[428])))
	b9 = Fn8158(m, yv)
	a = m.M
	if b9 == 0 {
		c = cR
		d = aC
		e = u
		f = b8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	ca = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if ca == 0 {
		c = cR
		d = aC
		e = u
		f = b9
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lK {
		goto bk
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lL
	if lL != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bk:
	lM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lM {
		goto bl
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lN
	if lN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bl:
	lO = 0
	yw = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[438])))
	yy = m.Env.PyDict_SetItem(m, u, yx, ca)
	a = m.M
	if yy < lO {
		oR = ca
		oS = lO
		goto O
	}
	lP = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lP {
		goto bm
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = lQ
	if lQ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bm:
	yz = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[336])))
	aD = Fn8158(m, yA)
	a = m.M
	if aD == 0 {
		lR = 0
		c = 381
		d = lR
		e = u
		f = lR
		goto a
	}
	yB = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[436])))
	yC = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(yC)+72))
	if lT == 0 {
		goto dP
	}
	yD = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, aD, lS)
	a = m.M
	af = yD
dQ:
	if af != 0 {
		goto dR
	}
	bp = aD
	bq = 381
	br = 0
	bs = u
	goto j
dP:
	yE = m.Env.PyObject_GetAttr(m, aD, lS)
	a = m.M
	af = yE
	goto dQ
dR:
	lU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lU {
		goto bn
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lV
	if lV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bn:
	yF = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[439])))
	yG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(yG)+72))
	if lX == 0 {
		goto dS
	}
	yH = m.T0[lX].(func(*base.Module, int32, int32) int32)(m, af, lW)
	a = m.M
	aE = yH
dT:
	if aE != 0 {
		goto dU
	}
	c = 381
	d = 0
	e = u
	f = af
	goto a
dS:
	yI = m.Env.PyObject_GetAttr(m, af, lW)
	a = m.M
	aE = yI
	goto dT
dU:
	lY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lY {
		goto bo
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lZ
	if lZ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bo:
	l1 = 0
	l2 = 381
	yJ = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[432])))
	cb = Fn8158(m, yK)
	a = m.M
	if cb == 0 {
		l3 = 0
		D = aE
		F = l2
		G = l3
		H = l1
		I = u
		J = l3
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	cc = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cc == 0 {
		D = aE
		F = l2
		G = 0
		H = l1
		I = u
		J = cb
		goto g
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < l4 {
		goto bp
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = l5
	if l5 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bp:
	l6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < l6 {
		goto bq
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = l7
	if l7 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bq:
	l8 = 0
	yL = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[440])))
	yN = m.Env.PyDict_SetItem(m, u, yM, cc)
	a = m.M
	if !(l8 <= yN) {
		c = 380
		d = cc
		e = u
		f = l8
		goto a
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < l9 {
		goto br
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ma
	if ma != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
br:
	mb = 0
	eJ = 382
	yO = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[415])))
	bb = Fn8158(m, yP)
	a = m.M
	if bb == 0 {
		c = eJ
		d = 0
		e = u
		f = mb
		goto a
	}
	yQ = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[434])))
	cd = Fn8158(m, yR)
	a = m.M
	if cd == 0 {
		c = eJ
		d = bb
		e = u
		f = mb
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	ce = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if ce == 0 {
		c = eJ
		d = bb
		e = u
		f = cd
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mc {
		goto bs
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = md
	if md != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bs:
	me = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < me {
		goto bt
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = mf
	if mf != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bt:
	mg = 0
	yS = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[441])))
	yU = m.Env.PyDict_SetItem(m, u, yT, ce)
	a = m.M
	if yU < mg {
		oR = ce
		oS = mg
		goto O
	}
	mh = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < mh {
		goto bu
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = mi
	if mi != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bu:
	mj = 0
	mk = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[299])))
	yW = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[442])))
	yX = m.Env.PyDict_SetItem(m, yV, yW, u)
	a = m.M
	if !(mj <= yX) {
		c = 379
		d = mj
		e = u
		f = 0
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ml {
		goto bv
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = mm
	if mm != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bv:
	eK = 0
	cS = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[443])))
	yZ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[354])))
	y0 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[299])))
	y1 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[444])))
	bc = Fn8160(m, cS+840048, eK, yY, eK, yZ, y0, y1)
	a = m.M
	if bc == 0 {
		g = b
		h = w
		i = 386
		goto b
	}
	y2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	mn = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[299])))
	y4 = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[443])))
	y5 = m.Env.PyDict_SetItem(m, y3, y4, bc)
	a = m.M
	if !(0 <= y5) {
		c = 386
		d = eK
		e = bc
		f = 0
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mo {
		goto bw
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mp
	if mp != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bw:
	eL = 0
	cT = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[445])))
	y7 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[354])))
	y8 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[299])))
	y9 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[446])))
	bd = Fn8160(m, cT+840064, eL, y6, eL, y7, y8, y9)
	a = m.M
	if bd == 0 {
		g = b
		h = w
		i = 396
		goto b
	}
	za = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	mq = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[299])))
	zc = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[445])))
	zd = m.Env.PyDict_SetItem(m, zb, zc, bd)
	a = m.M
	if !(0 <= zd) {
		c = 396
		d = eL
		e = bd
		f = 0
		goto a
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mr {
		goto bx
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ms
	if ms != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bx:
	eM = 0
	cU = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[447])))
	zf = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[354])))
	zg = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[299])))
	zh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[448])))
	be = Fn8160(m, cU+840080, eM, ze, eM, zf, zg, zh)
	a = m.M
	if be == 0 {
		g = b
		h = w
		i = 417
		goto b
	}
	zi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	mt = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[299])))
	zk = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[447])))
	zl = m.Env.PyDict_SetItem(m, zj, zk, be)
	a = m.M
	if !(0 <= zl) {
		c = 417
		d = eM
		e = be
		f = 0
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mu {
		goto by
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = mv
	if mv != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
by:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		g = b
		h = w
		i = 435
		goto b
	}
	mw = 0
	cV = 435
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[449])))
	zo = m.G33
	zp = m.Env.PyDict_SetItem(m, x, zn, zo)
	a = m.M
	if !(mw <= zp) {
		c = cV
		d = 0
		e = x
		f = mw
		goto a
	}
	mx = 0
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[450])))
	zs = m.G27
	zt = m.Env.PyDict_SetItem(m, x, zr, zs)
	a = m.M
	if !(mx <= zt) {
		c = cV
		d = 0
		e = x
		f = mx
		goto a
	}
	my = 0
	zu = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[451])))
	zw = m.G25
	zx = m.Env.PyDict_SetItem(m, x, zv, zw)
	a = m.M
	if !(my <= zx) {
		c = cV
		d = 0
		e = x
		f = my
		goto a
	}
	eN = 0
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[452])))
	zA = m.G58
	zB = m.Env.PyDict_SetItem(m, x, zz, zA)
	a = m.M
	if !(eN <= zB) {
		c = cV
		d = 0
		e = x
		f = eN
		goto a
	}
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[453])))
	cf = Fn8158(m, zD)
	a = m.M
	if cf == 0 {
		c = cV
		d = 0
		e = x
		f = eN
		goto a
	}
	mz = 0
	zE = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[454])))
	zG = m.Env.PyDict_SetItem(m, x, zF, cf)
	a = m.M
	if !(mz <= zG) {
		bp = cf
		bq = 435
		br = mz
		bs = x
		goto j
	}
	mA = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mA {
		goto bz
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = mB
	if mB != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bz:
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[345])))
	aF = Fn8158(m, zI)
	a = m.M
	if aF == 0 {
		mC = 0
		c = 436
		d = mC
		e = x
		f = mC
		goto a
	}
	zJ = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[455])))
	zK = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(zK)+72))
	if mE == 0 {
		goto dV
	}
	zL = m.T0[mE].(func(*base.Module, int32, int32) int32)(m, aF, mD)
	a = m.M
	bf = zL
dW:
	if bf != 0 {
		goto dX
	}
	bp = aF
	bq = 436
	br = 0
	bs = x
	goto j
dV:
	zM = m.Env.PyObject_GetAttr(m, aF, mD)
	a = m.M
	bf = zM
	goto dW
dX:
	mF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mF {
		goto bA
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mG
	if mG != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bA:
	mH = 0
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[456])))
	zP = m.Env.PyDict_SetItem(m, x, zO, bf)
	a = m.M
	if !(mH <= zP) {
		c = 435
		d = mH
		e = x
		f = bf
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mI {
		goto bB
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mJ
	if mJ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bB:
	dt = 0
	mK = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[299])))
	zR = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[457])))
	zS = m.Env.PyDict_SetItem(m, zQ, zR, x)
	a = m.M
	if !(dt <= zS) {
		c = 434
		d = dt
		e = x
		f = 0
		goto a
	}
	mL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mL {
		goto bC
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mM
	if mM != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bC:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		g = b
		h = w
		i = 439
		goto b
	}
	mN = 439
	zT = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[336])))
	aG = Fn8158(m, zU)
	a = m.M
	if aG == 0 {
		c = mN
		d = dt
		e = t
		f = 0
		goto a
	}
	zV = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[458])))
	zW = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(zW)+72))
	if mP == 0 {
		goto dY
	}
	zX = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, aG, mO)
	a = m.M
	bg = zX
dZ:
	if bg == 0 {
		c = mN
		d = dt
		e = t
		f = aG
		goto a
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < mQ {
		goto bD
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = mR
	if mR != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bD:
	mS = 0
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[459])))
	z1 = m.Env.PyDict_SetItem(m, t, z0, bg)
	a = m.M
	if z1 < mS {
		e0 = bg
		e1 = mS
		goto q
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mT {
		goto bE
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mU
	if mU != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bE:
	z2 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[336])))
	aH = Fn8158(m, z3)
	a = m.M
	if aH != 0 {
		goto d0
	}
	mV = 0
	c = 439
	d = mV
	e = t
	f = mV
	goto a
dY:
	zY = m.Env.PyObject_GetAttr(m, aG, mO)
	a = m.M
	bg = zY
	goto dZ
d0:
	z4 = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[460])))
	z5 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(z5)+72))
	if mX == 0 {
		goto d1
	}
	z6 = m.T0[mX].(func(*base.Module, int32, int32) int32)(m, aH, mW)
	a = m.M
	bh = z6
d2:
	if bh != 0 {
		goto d3
	}
	bp = aH
	bq = 439
	br = 0
	bs = t
	goto j
d1:
	z7 = m.Env.PyObject_GetAttr(m, aH, mW)
	a = m.M
	bh = z7
	goto d2
d3:
	mY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mY {
		goto bF
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = mZ
	if mZ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bF:
	eO = 439
	z8 = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[461])))
	Aa = m.Env.PyDict_SetItem(m, t, z9, bh)
	a = m.M
	if !(0 <= Aa) {
		c = eO
		d = 0
		e = t
		f = bh
		goto a
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < m0 {
		goto bG
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = m1
	if m1 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bG:
	Ab = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[336])))
	aI = Fn8158(m, Ac)
	a = m.M
	if aI == 0 {
		c = eO
		d = 0
		e = t
		f = 0
		goto a
	}
	Ad = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[462])))
	Ae = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(Ae)+72))
	if m3 == 0 {
		goto d4
	}
	Af = m.T0[m3].(func(*base.Module, int32, int32) int32)(m, aI, m2)
	a = m.M
	bi = Af
d5:
	if bi != 0 {
		goto d6
	}
	c = eO
	d = 0
	e = t
	f = aI
	goto a
d4:
	Ag = m.Env.PyObject_GetAttr(m, aI, m2)
	a = m.M
	bi = Ag
	goto d5
d6:
	m4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < m4 {
		goto bH
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = m5
	if m5 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bH:
	m6 = 0
	Ah = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[463])))
	Aj = m.Env.PyDict_SetItem(m, t, Ai, bi)
	a = m.M
	if Aj < m6 {
		e0 = bi
		e1 = m6
		goto q
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < m7 {
		goto bI
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = m8
	if m8 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bI:
	Ak = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[336])))
	aJ = Fn8158(m, Al)
	a = m.M
	if aJ == 0 {
		m9 = 0
		c = 440
		d = m9
		e = t
		f = m9
		goto a
	}
	Am = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[464])))
	An = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(An)+72))
	if nb == 0 {
		goto d7
	}
	Ao = m.T0[nb].(func(*base.Module, int32, int32) int32)(m, aJ, na)
	a = m.M
	bj = Ao
d8:
	if bj == 0 {
		oQ = aJ
		goto P
	}
	nc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < nc {
		goto bJ
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = nd
	if nd != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bJ:
	ne = 0
	Aq = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[465])))
	As = m.Env.PyDict_SetItem(m, t, Ar, bj)
	a = m.M
	if ne <= As {
		goto d9
	}
	c = 439
	d = ne
	e = t
	f = bj
	goto a
d7:
	Ap = m.Env.PyObject_GetAttr(m, aJ, na)
	a = m.M
	bj = Ap
	goto d8
d9:
	nf = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nf {
		goto bK
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ng
	if ng != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bK:
	eP = 440
	At = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[336])))
	aK = Fn8158(m, Au)
	a = m.M
	if aK == 0 {
		c = eP
		d = 0
		e = t
		f = 0
		goto a
	}
	Av = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[466])))
	Aw = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(Aw)+72))
	if ni == 0 {
		goto ea
	}
	Ax = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, aK, nh)
	a = m.M
	bk = Ax
eb:
	if bk != 0 {
		goto ec
	}
	c = eP
	d = 0
	e = t
	f = aK
	goto a
ea:
	Ay = m.Env.PyObject_GetAttr(m, aK, nh)
	a = m.M
	bk = Ay
	goto eb
ec:
	nj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nj {
		goto bL
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nk
	if nk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bL:
	nl = 0
	Az = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[467])))
	AB = m.Env.PyDict_SetItem(m, t, AA, bk)
	a = m.M
	if AB < nl {
		e0 = bk
		e1 = nl
		goto q
	}
	nm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < nm {
		goto bM
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = nn
	if nn != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bM:
	AC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[336])))
	aL = Fn8158(m, AD)
	a = m.M
	if aL == 0 {
		oN = eP
		oO = t
		goto Q
	}
	AE = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[468])))
	AF = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	np = *(*int32)(unsafe.Add(a, uint32(AF)+72))
	if np == 0 {
		goto ed
	}
	AG = m.T0[np].(func(*base.Module, int32, int32) int32)(m, aL, no)
	a = m.M
	bl = AG
ee:
	if bl == 0 {
		oQ = aL
		goto P
	}
	nq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nq {
		goto bN
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nr
	if nr != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bN:
	ns = 0
	AI = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[469])))
	AK = m.Env.PyDict_SetItem(m, t, AJ, bl)
	a = m.M
	if ns <= AK {
		goto ef
	}
	c = 439
	d = ns
	e = t
	f = bl
	goto a
ed:
	AH = m.Env.PyObject_GetAttr(m, aL, no)
	a = m.M
	bl = AH
	goto ee
ef:
	nt = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < nt {
		goto bO
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = nu
	if nu != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bO:
	nv = 0
	nw = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[299])))
	AM = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[470])))
	AN = m.Env.PyDict_SetItem(m, AL, AM, t)
	a = m.M
	if !(nv <= AN) {
		c = 438
		d = nv
		e = t
		f = 0
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nx {
		goto bP
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ny
	if ny != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bP:
	eQ = 0
	eR = m.G1
	AO = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[302])))
	nz = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[471])))
	AP = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[354])))
	j = Fn8161(m, eQ, AO, nz, nz, AP, eQ)
	a = m.M
	if j == 0 {
		g = b
		h = w
		i = 444
		goto b
	}
	nA = 445
	cW = m.G1
	nB = 0
	AQ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[472])))
	AR = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[354])))
	AS = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[299])))
	AT = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[473])))
	aM = Fn8160(m, cW+840096, nB, AQ, nB, AR, AS, AT)
	a = m.M
	if aM == 0 {
		c = nA
		d = 0
		e = j
		f = eQ
		goto a
	}
	AU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	AV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	AW = m.G9
	AX = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[360])))
	if AV != AW {
		goto eg
	}
	AY = m.Env.PyDict_SetItem(m, j, nC, aM)
	a = m.M
	nD = AY
eh:
	if 0 <= nD {
		goto ei
	}
	c = nA
	d = 0
	e = j
	f = aM
	goto a
eg:
	AZ = m.Env.PyObject_SetItem(m, j, nC, aM)
	a = m.M
	nD = AZ
	goto eh
ei:
	nE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nE {
		goto bQ
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nF
	if nF != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bQ:
	eS = 0
	nG = 450
	cX = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[474])))
	A1 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[354])))
	A2 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[299])))
	A3 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[475])))
	aN = Fn8160(m, cX+840112, eS, A0, eS, A1, A2, A3)
	a = m.M
	if aN == 0 {
		c = nG
		d = 0
		e = j
		f = eS
		goto a
	}
	A4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	A5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A6 = m.G9
	A7 = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[476])))
	if A5 != A6 {
		goto ej
	}
	A8 = m.Env.PyDict_SetItem(m, j, nH, aN)
	a = m.M
	nI = A8
ek:
	if 0 <= nI {
		goto el
	}
	c = nG
	d = 0
	e = j
	f = aN
	goto a
ej:
	A9 = m.Env.PyObject_SetItem(m, j, nH, aN)
	a = m.M
	nI = A9
	goto ek
el:
	nJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nJ {
		goto bR
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nK
	if nK != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bR:
	eT = 0
	nL = 456
	cY = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[477])))
	Bb = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[354])))
	Bc = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[299])))
	Bd = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[478])))
	aO = Fn8160(m, cY+840128, eT, Ba, eT, Bb, Bc, Bd)
	a = m.M
	if aO == 0 {
		c = nL
		d = 0
		e = j
		f = eT
		goto a
	}
	Be = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	Bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Bg = m.G9
	Bh = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[479])))
	if Bf != Bg {
		goto em
	}
	Bi = m.Env.PyDict_SetItem(m, j, nM, aO)
	a = m.M
	nN = Bi
en:
	if 0 <= nN {
		goto eo
	}
	c = nL
	d = 0
	e = j
	f = aO
	goto a
em:
	Bj = m.Env.PyObject_SetItem(m, j, nM, aO)
	a = m.M
	nN = Bj
	goto en
eo:
	nO = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nO {
		goto bS
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = nP
	if nP != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bS:
	eU = 0
	nQ = 470
	cZ = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[480])))
	Bl = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[354])))
	Bm = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[299])))
	Bn = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[481])))
	aP = Fn8160(m, cZ+840144, eU, Bk, eU, Bl, Bm, Bn)
	a = m.M
	if aP == 0 {
		c = nQ
		d = 0
		e = j
		f = eU
		goto a
	}
	Bo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	Bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Bq = m.G9
	Br = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[482])))
	if Bp != Bq {
		goto ep
	}
	Bs = m.Env.PyDict_SetItem(m, j, nR, aP)
	a = m.M
	nS = Bs
eq:
	if 0 <= nS {
		goto er
	}
	c = nQ
	d = 0
	e = j
	f = aP
	goto a
ep:
	Bt = m.Env.PyObject_SetItem(m, j, nR, aP)
	a = m.M
	nS = Bt
	goto eq
er:
	nT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nT {
		goto bT
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nU
	if nU != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bT:
	eV = 0
	nV = 477
	c0 = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[483])))
	Bv = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[354])))
	Bw = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[299])))
	Bx = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[484])))
	aQ = Fn8160(m, c0+840160, eV, Bu, eV, Bv, Bw, Bx)
	a = m.M
	if aQ == 0 {
		c = nV
		d = 0
		e = j
		f = eV
		goto a
	}
	By = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	Bz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	BA = m.G9
	BB = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[485])))
	if Bz != BA {
		goto es
	}
	BC = m.Env.PyDict_SetItem(m, j, nW, aQ)
	a = m.M
	nX = BC
et:
	if 0 <= nX {
		goto eu
	}
	c = nV
	d = 0
	e = j
	f = aQ
	goto a
es:
	BD = m.Env.PyObject_SetItem(m, j, nW, aQ)
	a = m.M
	nX = BD
	goto et
eu:
	nY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nY {
		goto bU
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nZ
	if nZ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bU:
	eW = 0
	n0 = 491
	c1 = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[486])))
	BF = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[354])))
	BG = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[299])))
	BH = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[487])))
	aR = Fn8160(m, c1+840176, eW, BE, eW, BF, BG, BH)
	a = m.M
	if aR == 0 {
		c = n0
		d = 0
		e = j
		f = eW
		goto a
	}
	BI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	BJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	BK = m.G9
	BL = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[488])))
	if BJ != BK {
		goto ev
	}
	BM = m.Env.PyDict_SetItem(m, j, n1, aR)
	a = m.M
	n2 = BM
ew:
	if 0 <= n2 {
		goto ex
	}
	c = n0
	d = 0
	e = j
	f = aR
	goto a
ev:
	BN = m.Env.PyObject_SetItem(m, j, n1, aR)
	a = m.M
	n2 = BN
	goto ew
ex:
	n3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < n3 {
		goto bV
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = n4
	if n4 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bV:
	eX = 0
	n5 = 508
	c2 = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[489])))
	BP = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[354])))
	BQ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[299])))
	BR = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[490])))
	aS = Fn8160(m, c2+840192, eX, BO, eX, BP, BQ, BR)
	a = m.M
	if aS == 0 {
		c = n5
		d = 0
		e = j
		f = eX
		goto a
	}
	BS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	BT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	BU = m.G9
	BV = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[491])))
	if BT != BU {
		goto ey
	}
	BW = m.Env.PyDict_SetItem(m, j, n6, aS)
	a = m.M
	n7 = BW
ez:
	if 0 <= n7 {
		goto eA
	}
	c = n5
	d = 0
	e = j
	f = aS
	goto a
ey:
	BX = m.Env.PyObject_SetItem(m, j, n6, aS)
	a = m.M
	n7 = BX
	goto ez
eA:
	n8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < n8 {
		goto bW
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = n9
	if n9 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bW:
	eY = 0
	oa = 540
	c3 = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[492])))
	BZ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[354])))
	B0 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[299])))
	B1 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[493])))
	aT = Fn8160(m, c3+840208, eY, BY, eY, BZ, B0, B1)
	a = m.M
	if aT == 0 {
		c = oa
		d = 0
		e = j
		f = eY
		goto a
	}
	B2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	B3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B4 = m.G9
	B5 = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[494])))
	if B3 != B4 {
		goto eB
	}
	B6 = m.Env.PyDict_SetItem(m, j, ob, aT)
	a = m.M
	oc = B6
eC:
	if 0 <= oc {
		goto eD
	}
	c = oa
	d = 0
	e = j
	f = aT
	goto a
eB:
	B7 = m.Env.PyObject_SetItem(m, j, ob, aT)
	a = m.M
	oc = B7
	goto eC
eD:
	od = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < od {
		goto bX
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oe
	if oe != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bX:
	of = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[302])))
	B9 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[471])))
	og = 444
	Ca = m.G8
	bm = Fn8162(m, Ca, B9, B8, j)
	a = m.M
	if bm == 0 {
		oN = og
		oO = j
		goto Q
	}
	Cb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	oh = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[299])))
	Cd = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[471])))
	Ce = m.Env.PyDict_SetItem(m, Cc, Cd, bm)
	a = m.M
	if !(0 <= Ce) {
		c = og
		d = 0
		e = j
		f = bm
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oi {
		goto bY
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oj
	if oj != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bY:
	ok = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ok {
		goto bZ
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ol
	if ol != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bZ:
	om = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[299])))
	Cg = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[495])))
	Ch = m.G5
	Ci = m.Env.PyDict_SetItem(m, Cf, Cg, Ch)
	a = m.M
	if !(0 <= Ci) {
		g = b
		h = w
		i = 571
		goto b
	}
	c4 = m.G1
	on = 0
	Cj = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[494])))
	Ck = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[354])))
	Cl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[299])))
	Cm = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[496])))
	bn = Fn8160(m, c4+840224, on, Cj, on, Ck, Cl, Cm)
	a = m.M
	if bn == 0 {
		g = b
		h = w
		i = 574
		goto b
	}
	Cn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	oo = 0
	op = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[299])))
	Cp = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[494])))
	Cq = m.Env.PyDict_SetItem(m, Co, Cp, bn)
	a = m.M
	if !(oo <= Cq) {
		c = 574
		d = oo
		e = bn
		f = 0
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oq {
		goto b0
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = or
	if or != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
b0:
	eZ = 0
	c5 = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[497])))
	Cs = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[354])))
	Ct = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[299])))
	Cu = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[498])))
	bo = Fn8160(m, c5+840240, eZ, Cr, eZ, Cs, Ct, Cu)
	a = m.M
	if bo == 0 {
		g = b
		h = w
		i = 585
		goto b
	}
	Cv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	os = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[299])))
	Cx = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[497])))
	Cy = m.Env.PyDict_SetItem(m, Cw, Cx, bo)
	a = m.M
	if !(0 <= Cy) {
		c = 585
		d = eZ
		e = bo
		f = 0
		goto a
	}
	ot = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ot {
		goto b1
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ou
	if ou != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
b1:
	ov = 598
	Cz = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[381])))
	c6 = Fn8158(m, CA)
	a = m.M
	if c6 == 0 {
		g = b
		h = w
		i = ov
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	du = Fn8159(m, c6, b+52, -2147483648, 0)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ow {
		goto b2
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ox
	if ox != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
b2:
	if du == 0 {
		g = b
		h = w
		i = ov
		goto b
	}
	oy = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < oy {
		goto b3
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = oz
	if oz != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
b3:
	cg = m.Env.PyDict_New(m)
	a = m.M
	if cg == 0 {
		goto c
	}
	oA = 0
	oB = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[299])))
	CC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[499])))
	CD = m.Env.PyDict_SetItem(m, CB, CC, cg)
	a = m.M
	if !(oA <= CD) {
		c = 1
		d = oA
		e = cg
		f = 0
		goto a
	}
	oC = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < oC {
		ag = b
		goto i
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = oD
	if oD != 0 {
		ag = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	ag = b
	goto i
b8:
	CL = m.Env.PyErr_Occurred(m)
	a = m.M
	if CL != 0 {
		ag = g
		goto i
	}
	CM = m.G1
	CN = m.G3
	CO = *(*int32)(unsafe.Add(a, uint32(CN)))
	m.Env.PyErr_SetString(m, CO, CM+8422)
	a = m.M
	ag = g
	goto i
ca:
	pg = 0
	goto cb
}
