//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p28"
	"unsafe"
)

func Fn1324(m *base.Module, l0 int32) int32 {
	a := m.M
	var fo, oA, b, fp, fq, fr, oB, dD, oC, bG, fs, ft, oD, oE, oF, fu int32
	var dE, aE, oG, oH, cw, cx, fv, fw, fx, fy, fz, be, fA, fB, fC, c int32
	var fD, fE, fF, dF, fG, fH, dG, bH, a0, aF, oI, dH, a1, oJ, fI, dI int32
	var fJ, dJ, fK, oK, a2, v, A, fL, fM, oL, dK, oM, bI, fN, fO, oN int32
	var oO, oP, fP, dL, aG, oQ, oR, cy, cz, fQ, fR, fS, fT, bJ, fU, bf int32
	var fV, q, fW, fX, cA, fY, fZ, f0, aH, f1, oS, oT, f2, f3, cB, f4 int32
	var oU, f5, cC, f6, f7, bK, oV, oW, oX, oY, dM, f8, f9, oZ, o0, o1 int32
	var bL, ga, bM, gb, dN, dO, gc, gd, B, ge, gf, dP, o2, dQ, bg, bN int32
	var gg, gh, gi, gj, o3, gk, gl, o4, o5, o6, o7, o8, gm, gn, aI, w int32
	var gp, gq, o9, pa, gr, cD, gs, pb, gt, pc, pd, pe, dR, cE, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, V, W, bh, bO, dS, bi, cF, gD, gE int32
	var cG, gF, gG, cH, gH, gI, gJ, gK, aJ, dT, gL, bj, gM, bk, gN, ac int32
	var f, gO, pf, dU, pg, bP, gP, gQ, ph, pi, pj, gR, ad, pk, gS, pl int32
	var gT, pm, pn, g, gU, gV, po, pp, pq, pr, gW, ps, gX, dV, gY, dW int32
	var dX, gZ, g0, dY, g1, pt, bQ, g2, dZ, d0, g3, pu, g4, d1, bl, pv int32
	var pw, px, cI, d2, g5, d3, g6, py, g7, d4, g8, pz, g9, bR, d5, pA int32
	var cJ, ha, hb, hc, pB, pC, cK, hd, he, hf, hg, hh, hi, aK, d6, hj int32
	var pD, hk, pE, pF, d7, a3, hl, pG, d8, pH, bS, hm, hn, pI, pJ, pK int32
	var ho, ae, pL, hp, pM, hq, pN, pO, af, hr, hs, pP, pQ, d9, ea, ht int32
	var hu, hv, hw, bT, hx, bm, hy, pR, pS, J, hz, hA, hB, hC, X, pT int32
	var pU, hD, cL, hE, pV, hF, pW, pX, pY, eb, cM, hG, hH, hI, hJ, hK int32
	var hL, cN, hM, hN, hO, cO, hP, hQ, hR, cP, hS, hT, hU, cQ, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, ag, ah, ai, h4, cR, h5, h6, h7, h8 int32
	var h9, ia, ib, ic, id, a4, a5, pZ, p0, p1, ie, d, e, p2, p3, p4 int32
	var p5, ig, ih, ii, bU, bn, cS, ij, p6, ec, p7, bV, ik, il, p8, p9 int32
	var qa, im, ed, bW, in, io, ip, iq, ir, is, aj, i, it, iu, qb, iv int32
	var qc, qd, qe, qf, bX, ee, iw, ix, qg, iy, qh, qi, qj, qk, ql, iz int32
	var qm, iA, qn, bY, iB, qo, iC, cT, iD, iE, qp, ef, cU, iF, iG, iH int32
	var qq, eg, qr, bZ, iI, iJ, qs, qt, qu, iK, eh, aL, qv, ei, a6, qw int32
	var iL, ej, iM, ek, iN, qx, a7, C, x, iO, iP, qy, el, qz, b0, iQ int32
	var iR, qA, qB, qC, em, aM, qD, qE, cV, cW, iS, iT, iU, iV, b1, bo int32
	var iW, iX, r, iY, iZ, i0, i1, i2, aN, i3, qF, qG, i4, i5, cX, i6 int32
	var qH, i7, en, i8, i9, b2, qI, qJ, qK, qL, ja, jb, qM, qN, qO, b3 int32
	var jc, eo, jd, b4, je, D, jf, jg, ep, qP, eq, bp, jh, ji, jj, jk int32
	var qQ, jl, jm, qR, qS, qT, qU, qV, jn, jo, jp, jq, jr, js, jt, ju int32
	var E, b5, jv, jw, jx, a8, jy, jz, er, aO, qW, jA, qX, jB, qY, qZ int32
	var F, es, jC, jD, q0, b6, q1, q2, et, q3, q4, q5, ak, q6, q7, q8 int32
	var q9, ra, eu, jE, jF, rb, b7, jG, jH, jI, jJ, jK, aP, rc, jL, rd int32
	var jM, re, rf, G, jN, jO, rg, b8, rh, ri, ev, rj, rk, rl, jP, al int32
	var rm, rn, ro, rp, rq, ew, jQ, jR, rr, b9, jS, jT, jU, bq, jV, jW int32
	var jX, br, aQ, jY, jZ, rs, j0, rt, j1, ru, rv, H, j2, j3, rw, ca int32
	var rx, ry, ex, rz, rA, rB, j4, am, rC, rD, rE, rF, rG, ey, j5, j6 int32
	var rH, cb, j7, j8, j9, bs, aR, ka, kb, rI, kc, rJ, kd, rK, rL, a9 int32
	var ke, kf, rM, rN, kg, kh, ki, kj, kk, bt, aS, kl, km, rO, kn, rP int32
	var ko, rQ, rR, K, kp, kq, rS, rT, rU, rV, kr, ks, kt, ku, kv, rW int32
	var rX, an, cc, bu, rY, rZ, cY, cZ, kw, kx, ky, kz, cd, ez, kA, kB int32
	var r0, r1, bv, kC, kD, kE, kF, kG, bw, r2, kH, kI, kJ, kK, kL, kM int32
	var kN, kO, kP, kQ, j, bx, L, N, O, kR, c0, c1, c2, c3, kS, kT int32
	var t, by, y, c4, kU, kV, c5, kW, kX, c6, kY, kZ, aT, eA, k0, bz int32
	var k1, bA, k2, h, ao, k3, r3, eB, r4, ce, k4, k5, r5, r6, r7, k6 int32
	var eC, ba, r8, k7, r9, k8, sa, sb, k, k9, la, sc, sd, se, sf, lb int32
	var sg, lc, eD, ld, eE, eF, le, lf, eG, lg, sh, cf, lh, eH, eI, li int32
	var si, lj, eJ, bB, sj, sk, sl, c7, eK, lk, eL, ll, sm, lm, eM, ln int32
	var sn, lo, cg, eN, so, c8, lp, lq, sp, sq, c9, lr, ls, lt, lu, lv int32
	var lw, ch, lx, ci, da, aU, ly, sr, eO, ss, cj, lz, lA, st, su, sv int32
	var eP, eQ, ck, lB, lC, lD, lE, lF, lG, lH, sw, eR, sx, cl, lI, lJ int32
	var sy, sz, sA, lK, ap, sB, sC, eS, eT, lL, lM, lN, lO, cm, lP, bC int32
	var lQ, sD, lR, lS, lT, lU, bD, aV, s, lV, sE, sF, lW, lX, db, lY int32
	var sG, lZ, eU, l1, l2, cn, sH, sI, sJ, sK, eV, l3, l4, sL, sM, sN int32
	var dc, l5, eW, l6, l7, l8, eX, eY, eZ, l9, ma, I, mb, mc, e0, sO int32
	var e1, aW, co, md, me, mf, e2, sP, sQ, sR, mg, mh, aX, aY, mi, mj int32
	var mk, ml, sS, mm, sT, mn, sU, sV, e3, mo, sW, e4, sX, cp, mp, mq int32
	var sY, sZ, s0, mr, aq, s1, ms, s2, mt, s3, s4, ar, mu, mv, s5, s6 int32
	var e5, e6, mw, mx, my, mz, cq, bE, mA, mB, s7, s8, Y, mC, mD, mE int32
	var mF, mG, Z, s9, ta, mH, dd, mI, tb, mJ, tc, td, te, mK, de, mL int32
	var mM, mN, mO, mP, mQ, mR, df, mS, mT, mU, dg, mV, mW, mX, dh, mY int32
	var mZ, m0, di, m1, m2, m3, m4, m5, m6, m7, tf, tg, th, ti, dj, m8 int32
	var m9, tj, tk, tl, e7, e8, na, nb, nc, P, Q, e9, fa, fb, as, at int32
	var au, av, aw, ax, nd, dk, ne, nf, ng, nh, cr, ni, nj, nk, nl, cs int32
	var ct, ay, u, tm, tn, nm, dl, nn, to, no, tp, tq, tr, np, dm, nq int32
	var nr, az, ts, tt, ns, dn, nt, tu, nu, tv, tw, tx, fc, do, nv, nw int32
	var nx, ny, ty, nz, tz, nA, tA, tB, z, bb, nB, nC, tC, fd, tD, cu int32
	var nD, nE, tE, tF, tG, nF, aA, tH, nG, tI, nH, tJ, tK, aa, nI, nJ int32
	var nK, tL, tM, dp, dq, nL, nM, nN, nO, nP, bF, nQ, cv, tN, tO, ab int32
	var nR, nS, nT, nU, dr, tP, tQ, nV, ds, nW, tR, nX, tS, tT, tU, fe int32
	var dt, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, tV, tW, tX, tY, tZ int32
	var n8, t0, t1, ff, n9, oa, ob, fg, fh, l, n, o, p, fi, fj, fk int32
	var fl, fm, oc, aB, R, S, aC, T, U, aZ, aD, du, od, oe, dv, of int32
	var og, dw, oh, oi, oj, ok, dx, ol, om, on, oo, op, oq, or, os, ot int32
	var fn, dy, dz, dA, dB, ou, ov, bc, dC, bd, ow, ox, oy, oz int32
	_, _, _, _, _, _, _, _, _, _, _, _ = oY, o1, o6, pC, qL, qO, qT, sq, sK, sN, tl, tZ
	fo = 0
	oA = m.G0
	b = oA - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fp {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fp + 1
cW:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fq
	fr = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[0])))
	dD = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[1])))
	oC = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, oB, dD, oC)
	a = m.M
	if bG == fq {
		goto cX
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fs {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fs + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bG
	aE = bG
cZ:
	oG = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	oH = m.G32
	if oG == oH {
		goto c0
	}
	fz = aE
	be = 0
	fA = b + 168
	fB = -2147483648
c1:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = be
	c = Fn1001(m, fz, fA, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	if be == fC {
		goto H
	}
	fD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fD {
		goto H
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fE
	if fE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
H:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fF
	dF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < fG {
		goto aV
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = fH
	if fH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if c != 0 {
		goto c2
	}
	dG = fF
aW:
	bH = 0
	aB = l0
	R = bH
	S = dG
	aC = bH
	T = bH
	U = bH
	aZ = 1459
	aD = bH
h:
	du = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if du == 0 {
		goto I
	}
	od = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < od {
		goto I
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = oe
	if oe != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
I:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dv == 0 {
		goto J
	}
	of = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < of {
		goto J
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = og
	if og != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
J:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if dw == 0 {
		goto K
	}
	oh = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < oh {
		goto K
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = oi
	if oi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
K:
	if T == 0 {
		goto L
	}
	oj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < oj {
		goto L
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ok
	if ok != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if dx == 0 {
		goto M
	}
	ol = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ol {
		goto M
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = om
	if om != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
M:
	if R == 0 {
		goto N
	}
	on = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < on {
		goto N
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = oo
	if oo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	if U == 0 {
		goto O
	}
	op = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < op {
		goto O
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oq
	if oq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	if S == 0 {
		goto P
	}
	or = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < or {
		goto P
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = os
	if os != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	ot = m.G1
	Fn1009(m, ot+57759, aZ, ot+2354)
	a = m.M
	fn = 0
	if aC == fn {
		bc = aB
		dC = fn
		bd = aD
		goto Q
	}
	dy = aB
	dz = fn
	dA = aC
	dB = aD
c3:
	ou = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ou {
		bc = dy
		dC = dz
		bd = dB
		goto Q
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = ov
	if ov != 0 {
		bc = dy
		dC = dz
		bd = dB
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	bc = dy
	dC = dz
	bd = dB
Q:
	if bd == 0 {
		goto R
	}
	ow = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ow {
		goto R
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ox
	if ox != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
R:
	if bc == 0 {
		goto S
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < oy {
		goto S
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = oz
	if oz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
S:
	m.G0 = b + 192
	return dC
c2:
	a0 = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	aF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	dH = oI
c4:
	a1 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if a1 == 0 {
		goto c5
	}
	oJ = m.G5
	if a1 != oJ {
		goto c6
	}
c5:
	fI = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if fI != 0 {
		dH = fI
		goto c4
	}
	dI = 0
	a2 = dI
	v = dI
	A = dI
c7:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fL
	fM = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[0])))
	dK = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[2])))
	oM = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, oL, dK, oM)
	a = m.M
	if bI == fL {
		goto c8
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fN {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fN + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	aG = bI
da:
	oQ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	oR = m.G32
	if oQ == oR {
		goto db
	}
	bJ = aG
	fU = -2147483647
	bf = 0
	fV = a0
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bf
	q = Fn1001(m, bJ, fV, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = q
	if bf == 0 {
		goto T
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fW {
		goto T
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fX
	if fX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
T:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cA
	fY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fY {
		goto aX
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fZ
	if fZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aX:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f0
	aH = 1461
	if q == f0 {
		V = cA
		W = aH
		goto d
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oS = m.G16
	if f1 == oS {
		goto dd
	}
	oT = m.G22
	if f1 != oT {
		goto de
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if f2 != 2 {
		bK = f2
		goto aY
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < f4 {
		f5 = f3
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = f4 + 1
	oU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	f5 = oU
df:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < f6 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = f6 + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cC
	dN = cC
	dO = cB
aZ:
	gc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gc {
		goto a0
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gd
	if gd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	aI = dN
	w = dO
U:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gp {
		goto a1
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gq
	if gq != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pa = m.G22
	if o9 != pa {
		goto dh
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gr <= cD {
		goto a2
	}
	if cD <= gr>>1 {
		goto a2
	}
	gs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gs {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gs + 1
di:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cD + 1
	pb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(pb+cD<<2))) = w
t:
	if v == 0 {
		goto V
	}
	gw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gw {
		goto V
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gx
	if gx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	if a2 == 0 {
		goto W
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gy {
		goto W
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gz
	if gz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	if A == 0 {
		a4 = aI
		a5 = w
		goto i
	}
	gA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gA {
		a4 = aI
		a5 = w
		goto i
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gB
	if gB != 0 {
		a4 = aI
		a5 = w
		goto i
	}
	ic = aI
	id = w
dj:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	a4 = ic
	a5 = id
i:
	pZ = m.G5
	p0 = m.G34
	p1 = m.G33
	ie = base.B2i32(c == p1)
	d = a4
	e = a5
j:
	p2 = m.G33
	if d == p2 {
		goto a3
	}
	p3 = m.G34
	if d == p3 {
		goto a3
	}
	p4 = m.G5
	if d != p4 {
		goto dk
	}
a3:
	p5 = m.G33
	ii = base.B2i32(d == p5)
dl:
	if ii == 0 {
		goto a4
	}
	bU = 0
	bn = Fn1176(m, d, bU, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bn
	cS = 1466
	if bn == bU {
		l = d
		n = bU
		o = cS
		p = e
		goto a
	}
	ij = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[0])))
	ec = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[3])))
	p7 = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, p6, ec, p7)
	a = m.M
	if bV == 0 {
		goto dm
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ik {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ik + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bV
	bW = bV
do:
	in = 0
	io = m.Env.PySequence_Contains(m, bW, bn)
	a = m.M
	if io < in {
		l = d
		n = in
		o = cS
		p = e
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ip {
		goto a5
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iq
	if iq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	ir = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ir {
		goto a6
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = is
	if is != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if io != 0 {
		goto a4
	}
	aj = 0
	i = Fn1176(m, d, aj, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	it = 1467
	if i == aj {
		l = d
		n = aj
		o = it
		p = e
		goto a
	}
	iu = 1
	qb = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[4])))
	if i == iv {
		cU = iu
		goto X
	}
	qc = m.G5
	if i == qc {
		goto a7
	}
	qd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qe = m.G15
	if qd != qe {
		goto dp
	}
	qf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if qf != 1 {
		goto a7
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ee = bX & 32
	iw = int32(uint32(bX)>>2) & 7
	if iw == 1 {
		goto dq
	}
	if iw != 2 {
		goto dr
	}
	if ee == 0 {
		goto ds
	}
	if bX&64 != 0 {
		goto dt
	}
	ix = 28
du:
	qg = int32(*(*uint16)(unsafe.Add(a, uint32(i+ix))))
	bY = qg
u:
	if bY == 46 {
		cU = iu
		goto X
	}
a7:
	cU = 0
X:
	iF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iF {
		goto a8
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iG
	if iG != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a8:
	if cU == 0 {
		goto dv
	}
	iH = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[0])))
	eg = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[5])))
	qr = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, qq, eg, qr)
	a = m.M
	if bZ == 0 {
		goto dw
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iI {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iI + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bZ
	az = bZ
dy:
	ts = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tt = m.G22
	if ts != tt {
		goto dz
	}
	ns = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ns <= dn {
		goto a9
	}
	if dn <= ns>>1 {
		goto a9
	}
	nt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nt {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = nt + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dn + 1
	tu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tu+dn<<2))) = az
v:
	nx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nx {
		goto ba
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ny
	if ny != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ba:
	ty = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[6])))
	tz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(tz)+72))
	if nA == 0 {
		goto dB
	}
	tA = m.T0[nA].(func(*base.Module, int32, int32) int32)(m, c, nz)
	a = m.M
	z = tA
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	bb = 1469
	if z == 0 {
		l = d
		n = aj
		o = bb
		p = e
		goto a
	}
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nB
	nC = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[0])))
	fd = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[7])))
	tD = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, tC, fd, tD)
	a = m.M
	if cu == nB {
		goto dD
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nD {
		aA = cu
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = nD + 1
	aA = cu
bb:
	tH = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[8])))
	tI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(tI)+72))
	if nH == 0 {
		goto dE
	}
	tJ = m.T0[nH].(func(*base.Module, int32, int32) int32)(m, aA, nG)
	a = m.M
	aa = tJ
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aa
	if aa != 0 {
		goto dG
	}
	nI = 0
	aB = d
	R = nI
	S = aj
	aC = c
	T = aA
	U = nI
	aZ = bb
	aD = e
	goto h
cX:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto bc
	}
	oD = m.G8
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = m.Env.PyErr_GivenExceptionMatches(m, ft, oE)
	a = m.M
	if oF != 0 {
		goto dH
	}
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fu
	dG = fu
	goto aW
bc:
	dE = Fn1012(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dE
	if dE != 0 {
		aE = dE
		goto cZ
	}
	dG = 0
	goto aW
dH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
c0:
	cw = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fv {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fv + 1
dI:
	fw = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fw {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fw + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cx
	fx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fx {
		goto bd
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fy
	if fy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bd:
	fz = cx
	be = cw
	fA = b + 164
	fB = 1
	goto c1
c6:
	fJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fJ {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fJ + 1
dK:
	dJ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < fK {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = fK + 1
dL:
	oK = m.Env.PyException_GetTraceback(m, a1)
	a = m.M
	a2 = a1
	v = dJ
	A = oK
	goto c7
be:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cF == 0 {
		goto Y
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gD {
		goto Y
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = gE
	if gE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cG == 0 {
		goto Z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gF {
		goto Z
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = gG
	if gG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cH == 0 {
		goto aa
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gH {
		goto aa
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = gI
	if gI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aa:
	if bO == 0 {
		goto ab
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gJ {
		goto ab
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gK
	if gK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+88)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aJ
	if aJ != 0 {
		goto dM
	}
	gL = 0
	ac = gL
	f = gL
ac:
	gO = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[0])))
	dU = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[7])))
	pg = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, pf, dU, pg)
	a = m.M
	if bP == 0 {
		goto dN
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gP {
		ad = bP
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gP + 1
	ad = bP
bf:
	pk = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[9])))
	pl = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(pl)+72))
	if gT == 0 {
		goto dO
	}
	pm = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, ad, gS)
	a = m.M
	g = pm
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	if g != 0 {
		goto dQ
	}
	ag = ad
	ah = 0
	ai = 1463
f:
	h4 = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	cR = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = a2
	if cR == 0 {
		goto ad
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < h5 {
		goto ad
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = h6
	if h6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ad:
	if v == 0 {
		goto ae
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h7 {
		goto ae
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h8
	if h8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	h9 = 0
	if A == h9 {
		goto af
	}
	ia = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ia {
		goto af
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ib
	if ib != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	aB = bh
	R = 0
	S = h9
	aC = c
	T = ag
	U = ah
	aZ = ai
	aD = bi
	goto h
d:
	bh = l0
	bO = V
	dS = W
	bi = 0
	goto be
c8:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto bg
	}
	oN = m.G8
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_GivenExceptionMatches(m, fO, oO)
	a = m.M
	if oP != 0 {
		goto dR
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fP
	V = fP
	W = 1461
	goto d
bg:
	dL = Fn1012(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dL
	if dL != 0 {
		aG = dL
		goto da
	}
	V = 0
	W = 1461
	goto d
dR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
db:
	cy = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fQ {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fQ + 1
dS:
	fR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fR {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fR + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cz
	fS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fS {
		goto bh
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fT
	if fT != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bh:
	bJ = cz
	fU = 2
	bf = cy
	fV = b + 164
	goto dc
de:
	B = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if B == 0 {
		V = cA
		W = aH
		goto d
	}
	ge = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ge {
		goto bi
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gf
	if gf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bi:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dP
	o2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(o2)+112))
	bg = m.T0[dQ].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bg
	if bg == dP {
		gg = dP
		goto dU
	}
	bN = m.T0[dQ].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bN
	if bN != 0 {
		goto dV
	}
	gg = 1
dU:
	gh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gh {
		goto bj
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gi
	if gi != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bj:
	gj = 0
	o3 = Fn1263(m)
	a = m.M
	if o3 != 0 {
		V = gj
		W = aH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gg
	gk = m.G1
	if bg != 0 {
		goto dW
	}
	gl = 26280
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gk + gl
	o4 = m.G39
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = m.Env.PyErr_Format(m, o5, gk+49410, b+144)
	a = m.M
	V = gj
	W = aH
	goto d
dY:
	bL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bL
	ga = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ga {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ga + 1
dZ:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bM
	gb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gb {
		dN = bM
		dO = bL
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gb + 1
	dN = bM
	dO = bL
	goto aZ
aY:
	if bK < 3 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	oV = m.G1
	oW = m.G39
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = m.Env.PyErr_Format(m, oX, oV+98481, b+112)
	a = m.M
	V = cA
	W = aH
	goto d
dd:
	f7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if f7 == 2 {
		goto dY
	}
	bK = f7
	goto aY
d0:
	dM = 0
	if bK < dM {
		V = dM
		W = aH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	f8 = m.G1
	if bK == 1 {
		goto d1
	}
	f9 = 26280
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f8 + f9
	oZ = m.G39
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_Format(m, o0, f8+49410, b+128)
	a = m.M
	V = dM
	W = aH
	goto d
d1:
	f9 = 99017
	goto d2
dV:
	o7 = m.T0[dQ].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	o8 = Fn1266(m, o7, 2)
	a = m.M
	if 0 <= o8 {
		goto d3
	}
	V = B
	W = aH
	goto d
dW:
	gl = 99017
	goto dX
d3:
	gm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gm {
		aI = bN
		w = bg
		goto U
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gn
	if gn != 0 {
		aI = bN
		w = bg
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aI = bN
	w = bg
	goto U
bk:
	bh = aI
	bO = gC
	dS = 1462
	bi = w
	goto be
dh:
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	dR = 0
	cE = m.Env.PyObject_VectorcallMethod(m, pe, b+164, int32(-2147483646), dR)
	a = m.M
	if cE == dR {
		gC = dR
		goto bk
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gu {
		goto t
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = gv
	if gv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	goto t
a2:
	gt = 0
	pc = m.Env.PyList_Append(m, c, w)
	a = m.M
	if gt <= pc {
		goto t
	}
	gC = gt
	goto bk
dM:
	bj = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bj
	gM = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gM {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gM + 1
d4:
	bk = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bk
	if bk == 0 {
		ac = 0
		f = bj
		goto ac
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gN {
		ac = bk
		f = bj
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gN + 1
	ac = bk
	f = bj
	goto ac
bl:
	ag = 0
	ah = h2
	ai = h3
	goto f
bm:
	h2 = 0
	h3 = 1463
	goto bl
dN:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto d5
	}
	ph = m.G8
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_GivenExceptionMatches(m, gQ, pi)
	a = m.M
	if pj == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	gR = Fn1012(m, dU)
	a = m.M
	if gR == 0 {
		goto bm
	}
	ad = gR
	goto bf
dO:
	pn = m.Env.PyObject_GetAttr(m, ad, gS)
	a = m.M
	g = pn
	goto dP
dQ:
	gU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gU {
		goto bn
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gV
	if gV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bn:
	if f == g {
		cJ = 1
		goto ag
	}
	po = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(po)+84))
	if -1 < pp {
		goto ah
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if pq&64 == 0 {
		goto ah
	}
	pr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(pr)+84))
	if -1 < gW {
		goto bo
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if ps&64 == 0 {
		goto bo
	}
	gX = 1
	if f == g {
		bQ = gX
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if dV == 0 {
		goto d6
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	if 1 <= gY {
		goto d7
	}
	g2 = 0
d8:
	cJ = g2
ag:
	ha = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ha {
		goto bp
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hb
	if hb != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bp:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hc
	if aJ == hc {
		goto bq
	}
	pB = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if pB == ac {
		goto bq
	}
	pC = m.Env.PyException_SetTraceback(m, aJ, ac)
	a = m.M
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	*(*int32)(unsafe.Add(a, uint32(aF)+88)) = aJ
	if cK == 0 {
		goto ai
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < hd {
		goto ai
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = he
	if he != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ai:
	if f == 0 {
		goto aj
	}
	hf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hf {
		goto aj
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hg
	if hg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	if ac == 0 {
		goto ak
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hh {
		goto ak
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hi
	if hi != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aK
	if cJ != 0 {
		goto d9
	}
	ag = aK
	ah = 0
	ai = dS
	goto f
ah:
	pA = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	cJ = pA
	goto ag
bo:
	if gW&67108864 == 0 {
		goto ah
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= dZ {
		goto ea
	}
	d5 = 0
br:
	cJ = d5
	goto ag
k:
	g2 = bQ
	goto d8
d6:
	dY = f
eb:
	if dY == 0 {
		goto ec
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(dY)+128))
	if g1 != g {
		dY = g1
		goto eb
	}
	bQ = gX
	goto k
d7:
	dW = dV + 16
	dX = gY + -1
ed:
	gZ = *(*int32)(unsafe.Add(a, uint32(dW)))
	g0 = base.B2i32(gZ == g)
	if gZ == g {
		bQ = g0
		goto k
	}
	if dX != 0 {
		dW = dW + 4
		dX = dX + -1
		goto ed
	}
	bQ = g0
	goto k
ec:
	pt = m.G30
	bQ = base.B2i32(g == pt)
	goto k
ea:
	d0 = g + 16
	g3 = dZ
ee:
	pu = *(*int32)(unsafe.Add(a, uint32(d0)))
	if f == pu {
		goto ef
	}
	g4 = g3 + -1
	if g4 != 0 {
		d0 = d0 + 4
		g3 = g4
		goto ee
	}
	d1 = 0
eg:
	bl = *(*int32)(unsafe.Add(a, uint32(g+16+d1<<2)))
	pv = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if -1 < pw {
		goto l
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if px&64 == 0 {
		goto l
	}
	cI = 1
	if f == bl {
		bR = cI
		goto m
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if d2 == 0 {
		goto eh
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	if g5 < 1 {
		goto l
	}
	d3 = d2 + 16
	g6 = g5
ei:
	py = *(*int32)(unsafe.Add(a, uint32(d3)))
	if py == bl {
		bR = cI
		goto m
	}
	g7 = g6 + -1
	if g7 == 0 {
		goto l
	}
	d3 = d3 + 4
	g6 = g7
	goto ei
ef:
	d5 = 1
	goto br
m:
	d5 = bR
	goto br
ej:
	bR = 0
	goto m
l:
	g9 = d1 + 1
	if g9 != dZ {
		d1 = g9
		goto eg
	}
	goto ej
eh:
	d4 = f
ek:
	if d4 == 0 {
		goto el
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(d4)+128))
	if g8 != bl {
		d4 = g8
		goto ek
	}
	bR = cI
	goto m
el:
	pz = m.G30
	if bl == pz {
		bR = cI
		goto m
	}
	goto l
d9:
	d6 = m.G1
	Fn1009(m, d6+57759, dS, d6+2354)
	a = m.M
	Fn1169(m, aF, b+184, b+180, b+188)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[6])))
	pD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if hk == 0 {
		goto em
	}
	pE = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, c, hj)
	a = m.M
	d7 = pE
en:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d7
	a3 = 1464
	if d7 != 0 {
		goto eo
	}
	ag = aK
	ah = 0
	ai = a3
	goto f
em:
	pF = m.Env.PyObject_GetAttr(m, c, hj)
	a = m.M
	d7 = pF
	goto en
eo:
	hl = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[0])))
	d8 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[7])))
	pH = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, pG, d8, pH)
	a = m.M
	if bS == 0 {
		goto ep
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hm {
		ae = bS
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = hm + 1
	ae = bS
bs:
	pL = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[11])))
	pM = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if hq == 0 {
		goto eq
	}
	pN = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, ae, hp)
	a = m.M
	af = pN
er:
	if af == 0 {
		ag = aK
		ah = ae
		ai = a3
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hr {
		goto bt
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hs
	if hs != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bt:
	pP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	pQ = m.G32
	if pP == pQ {
		goto es
	}
	bT = af
	hx = -2147483647
	bm = 0
	hy = a0
et:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bm
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = pS
	J = Fn1001(m, bT, hy, hx)
	a = m.M
	if bm == 0 {
		goto al
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hz {
		goto al
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hA
	if hA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
al:
	hB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hB {
		goto bu
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hC
	if hC != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bu:
	if J != 0 {
		goto eu
	}
	h2 = 0
	h3 = a3
	goto bl
ep:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto bv
	}
	pI = m.G8
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = m.Env.PyErr_GivenExceptionMatches(m, hn, pJ)
	a = m.M
	if pK != 0 {
		goto ev
	}
	ag = aK
	ah = 0
	ai = a3
	goto f
bv:
	ho = Fn1012(m, d8)
	a = m.M
	if ho != 0 {
		ae = ho
		goto bs
	}
	ag = aK
	ah = 0
	ai = a3
	goto f
ev:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bv
eq:
	pO = m.Env.PyObject_GetAttr(m, ae, hp)
	a = m.M
	af = pO
	goto er
es:
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ht {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = ht + 1
ew:
	hu = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hu {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hu + 1
ex:
	hv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hv {
		goto bw
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hw
	if hw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bw:
	bT = d9
	hx = 2
	bm = ea
	hy = b + 164
	goto et
eu:
	X = *(*int32)(unsafe.Add(a, uint32(b)+176))
	pT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pU = m.G22
	if pT != pU {
		goto ey
	}
	hD = *(*int32)(unsafe.Add(a, uint32(X)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if hD <= cL {
		goto bx
	}
	if cL <= hD>>1 {
		goto bx
	}
	hE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hE {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hE + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cL + 1
	pV = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(pV+cL<<2))) = J
w:
	hI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hI {
		goto by
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hJ
	if hJ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hK {
		goto bz
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hL
	if hL != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bz:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cN == 0 {
		goto am
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < hM {
		goto am
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = hN
	if hN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
am:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hO
	cO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cO == hO {
		goto an
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hP {
		goto an
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = hQ
	if hQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
an:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hR
	cP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cP == hR {
		goto ao
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hS {
		goto ao
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = hT
	if hT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ao:
	hU = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	cQ = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = a2
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hV
	if cQ == hV {
		goto ap
	}
	hW = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hW {
		goto ap
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hX
	if hX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ap:
	if v == 0 {
		goto aq
	}
	hY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hY {
		goto aq
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hZ
	if hZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	if A == 0 {
		a4 = bh
		a5 = bi
		goto i
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h0 {
		a4 = bh
		a5 = bi
		goto i
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h1
	if h1 == 0 {
		ic = bh
		id = bi
		goto dj
	}
	a4 = bh
	a5 = bi
	goto i
ey:
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
	eb = 0
	cM = m.Env.PyObject_VectorcallMethod(m, pY, b+164, int32(-2147483646), eb)
	a = m.M
	if cM == eb {
		ag = J
		ah = eb
		ai = a3
		goto f
	}
	hG = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hG {
		goto w
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = hH
	if hH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	goto w
bx:
	hF = 0
	pW = m.Env.PyList_Append(m, X, J)
	a = m.M
	if pW < hF {
		ag = J
		ah = hF
		ai = a3
		goto f
	}
	goto w
ar:
	oc = 0
	aB = fi
	R = oc
	S = fj
	aC = c
	T = oc
	U = fk
	aZ = fl
	aD = fm
	goto h
a:
	fi = l
	fj = n
	fk = 0
	fl = o
	fm = p
	goto ar
as:
	fi = d
	fj = 0
	fk = fg
	fl = fh
	fm = e
	goto ar
eA:
	fi = d
	fj = 0
	fk = ob
	fl = 1468
	fm = e
	goto ar
dk:
	ig = 0
	ih = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ig <= ih {
		ii = ih
		goto dl
	}
	l = d
	n = ig
	o = 1466
	p = e
	goto a
a4:
	cT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cT
	if cT != 0 {
		goto eB
	}
	l = d
	n = 0
	o = 1493
	p = e
	goto a
dm:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto bA
	}
	p8 = m.G8
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_GivenExceptionMatches(m, il, p9)
	a = m.M
	if qa != 0 {
		goto eC
	}
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = im
	l = d
	n = im
	o = cS
	p = e
	goto a
bA:
	ed = Fn1012(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ed
	if ed == 0 {
		l = d
		n = bU
		o = cS
		p = e
		goto a
	}
	bW = ed
	goto do
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
dp:
	iB = 0
	qo = m.Env.PyObject_RichCompare(m, i, iv, int32(2))
	a = m.M
	iC = Fn1191(m, qo)
	a = m.M
	if iB <= iC {
		cU = iC
		goto X
	}
	fg = iB
	fh = it
	goto as
dr:
	if ee == 0 {
		goto eD
	}
	if bX&64 != 0 {
		goto eE
	}
	iz = 28
eF:
	iA = i + iz
eG:
	qn = *(*int32)(unsafe.Add(a, uint32(iA)))
	bY = qn
	goto u
ds:
	qk = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(qk))))
	bY = ql
	goto u
dq:
	if ee == 0 {
		goto eH
	}
	if bX&64 != 0 {
		goto eI
	}
	iy = 28
eJ:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(i+iy))))
	bY = qh
	goto u
dt:
	ix = 20
	goto du
eH:
	qi = *(*int32)(unsafe.Add(a, uint32(i)+28))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(qi))))
	bY = qj
	goto u
eI:
	iy = 20
	goto eJ
eD:
	qm = *(*int32)(unsafe.Add(a, uint32(i)+28))
	iA = qm
	goto eG
eE:
	iz = 20
	goto eF
eB:
	iD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iD {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iD + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(cT)+16)) = c
	iE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iE {
		ef = cT
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iE + 1
	qp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ef = qp
eL:
	*(*int32)(unsafe.Add(a, uint32(ef)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	dy = d
	dz = ef
	dA = c
	dB = e
	goto c3
dv:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	qv = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	ei = qv
eM:
	a6 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if a6 == 0 {
		goto eN
	}
	qw = m.G5
	if a6 != qw {
		goto eO
	}
eN:
	iL = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if iL != 0 {
		ei = iL
		goto eM
	}
	ej = 0
	a7 = ej
	C = ej
	x = ej
eP:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iO
	iP = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[0])))
	el = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[2])))
	qz = *(*int32)(unsafe.Add(a, uint32(el)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, qy, el, qz)
	a = m.M
	if b0 == iO {
		goto eQ
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iQ {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = iQ + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b0
	aM = b0
eS:
	qD = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	qE = m.G32
	if qD == qE {
		goto eT
	}
	b1 = aM
	bo = 0
	iW = -2147483647
	iX = a0
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	r = Fn1001(m, b1, iX, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = r
	if bo == 0 {
		goto at
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iY {
		goto at
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iZ
	if iZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	i0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i0 {
		goto bB
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i1
	if i1 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bB:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i2
	aN = 1474
	if r == i2 {
		L = d
		N = aN
		O = e
		goto e
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qF = m.G16
	if i3 == qF {
		goto eV
	}
	qG = m.G22
	if i3 != qG {
		goto eW
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if i4 != 2 {
		b2 = i4
		goto bC
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < i6 {
		i7 = i5
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = i6 + 1
	qH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i7 = qH
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cX
	en = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < i8 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = i8 + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = en
	b4 = cX
bD:
	je = *(*int32)(unsafe.Add(a, uint32(r)))
	if je <= 1073741823 {
		goto eZ
	}
	E = b4
	b5 = b + 188
x:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = jv
	if e == jv {
		goto au
	}
	jw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jw {
		goto au
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jx
	if jx != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	jy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jy {
		goto bE
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jz
	if jz != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bE:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = er
	aO = Fn1176(m, E, er, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aO
	if aO != 0 {
		goto e0
	}
	bx = 1475
n:
	t = a8
	by = bx
	y = E
y:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if c4 == 0 {
		goto av
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < kU {
		goto av
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = kV
	if kV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if c5 == 0 {
		goto aw
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kW {
		goto aw
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = kX
	if kX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aw:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if c6 == 0 {
		goto ax
	}
	kY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kY {
		goto ax
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kZ
	if kZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ax:
	aT = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+88)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	if aT != 0 {
		goto e1
	}
	k0 = 0
	h = k0
	ao = k0
ay:
	k3 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[0])))
	eB = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[7])))
	r4 = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, r3, eB, r4)
	a = m.M
	if ce == 0 {
		goto e2
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < k4 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = k4 + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ce
	ba = ce
e4:
	r8 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[9])))
	r9 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(r9)+72))
	if k8 == 0 {
		goto e5
	}
	sa = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, ba, k7)
	a = m.M
	k = sa
e6:
	if k == 0 {
		goto bF
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < k9 {
		goto bG
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = la
	if la != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if h == k {
		c8 = 1
		goto az
	}
	sc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+84))
	if -1 < sd {
		goto aA
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if se&64 == 0 {
		goto aA
	}
	sf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(sf)+84))
	if -1 < lb {
		goto bH
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if sg&64 == 0 {
		goto bH
	}
	lc = 1
	if h == k {
		cf = lc
		goto o
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if eD == 0 {
		goto e7
	}
	ld = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	if 1 <= ld {
		goto e8
	}
	lh = 0
e9:
	c8 = lh
az:
	lp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lp {
		goto bI
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lq
	if lq != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bI:
	if aT == 0 {
		goto bJ
	}
	sp = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if sp == ao {
		goto bJ
	}
	sq = m.Env.PyException_SetTraceback(m, aT, ao)
	a = m.M
bJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	*(*int32)(unsafe.Add(a, uint32(aL)+88)) = aT
	if c9 == 0 {
		goto aB
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < lr {
		goto aB
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ls
	if ls != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aB:
	if h == 0 {
		goto aC
	}
	lt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lt {
		goto aC
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lu
	if lu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aC:
	if ao == 0 {
		goto aD
	}
	lv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lv {
		goto aD
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lw
	if lw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ch
	if c8 == ch {
		P = ch
		Q = by
		goto c
	}
	lx = m.G1
	Fn1009(m, lx+57759, by, lx+2354)
	a = m.M
	Fn1169(m, aL, b+184, b+176, b+188)
	a = m.M
	ci = 0
	da = 1486
	aU = Fn1176(m, t, ci, ci)
	a = m.M
	if aU == ci {
		P = ci
		Q = da
		goto c
	}
	ly = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[0])))
	eO = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[13])))
	ss = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, sr, eO, ss)
	a = m.M
	if cj == 0 {
		goto fa
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lz {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = lz + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cj
	ck = cj
fc:
	lB = 0
	lC = m.Env.PySequence_Contains(m, ck, aU)
	a = m.M
	if lB <= lC {
		goto fd
	}
	as = t
	at = 0
	au = lB
	av = aU
	aw = da
	ax = y
p:
	nd = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	dk = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = a7
	if dk == 0 {
		goto aE
	}
	ne = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ne {
		goto aE
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = nf
	if nf != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aE:
	if x == 0 {
		goto aF
	}
	ng = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ng {
		goto aF
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nh
	if nh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	cr = 0
	if C == cr {
		aB = as
		R = at
		S = au
		aC = c
		T = av
		U = cr
		aZ = aw
		aD = ax
		goto h
	}
	ni = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ni {
		aB = as
		R = at
		S = au
		aC = c
		T = av
		U = cr
		aZ = aw
		aD = ax
		goto h
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nj
	if nj != 0 {
		aB = as
		R = at
		S = au
		aC = c
		T = av
		U = cr
		aZ = aw
		aD = ax
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	aB = as
	R = at
	S = au
	aC = c
	T = av
	U = cr
	aZ = aw
	aD = ax
	goto h
dw:
	iJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iJ == 0 {
		goto bK
	}
	qs = m.G8
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = m.Env.PyErr_GivenExceptionMatches(m, iJ, qt)
	a = m.M
	if qu != 0 {
		goto fe
	}
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iK
	l = d
	n = iK
	o = 1468
	p = e
	goto a
bK:
	eh = Fn1012(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eh
	if eh != 0 {
		az = eh
		goto dy
	}
	l = d
	n = aj
	o = 1468
	p = e
	goto a
fe:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bK
eO:
	iM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iM {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = iM + 1
ff:
	ek = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < iN {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = iN + 1
fg:
	qx = m.Env.PyException_GetTraceback(m, a6)
	a = m.M
	a7 = a6
	C = qx
	x = ek
	goto eP
aG:
	tm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tn = m.G22
	if tm != tn {
		goto fh
	}
	nm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nm <= dl {
		goto bL
	}
	if dl <= nm>>1 {
		goto bL
	}
	nn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nn {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = nn + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dl + 1
	to = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(to+dl<<2))) = u
	d = ay
	e = u
	goto j
q:
	ay = ct
	u = cs
	goto aG
bM:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	cs = nk
	ct = nl
	goto q
bN:
	kS = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kS {
		t = c0
		by = c2
		y = c3
		goto y
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = kT
	if kT != 0 {
		t = c0
		by = c2
		y = c3
		goto y
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	t = c0
	by = c2
	y = c3
	goto y
e:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if kR == 0 {
		t = L
		by = N
		y = O
		goto y
	}
	c0 = L
	c1 = kR
	c2 = N
	c3 = O
	goto bN
eQ:
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == 0 {
		goto bO
	}
	qA = m.G8
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = m.Env.PyErr_GivenExceptionMatches(m, iR, qB)
	a = m.M
	if qC != 0 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
fk:
	L = d
	N = 1474
	O = e
	goto e
bO:
	em = Fn1012(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = em
	if em != 0 {
		aM = em
		goto eS
	}
	goto fk
fj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bO
eT:
	cV = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < iS {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = iS + 1
fl:
	iT = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < iT {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = iT + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cW
	iU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iU {
		goto bP
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iV
	if iV != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bP:
	b1 = cW
	bo = cV
	iW = 2
	iX = b + 164
	goto eU
bQ:
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
	E = js
	b5 = jt
	goto x
eZ:
	jq = je + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jq
	jr = b + 188
	if jq != 0 {
		E = b4
		b5 = jr
		goto x
	}
	js = b4
	jt = jr
	ju = r
	goto bQ
eW:
	D = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	if D == 0 {
		L = d
		N = aN
		O = e
		goto e
	}
	jf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jf {
		goto bR
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jg
	if jg != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bR:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ep
	qP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(qP)+112))
	bp = m.T0[eq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bp
	if bp == ep {
		ji = ep
		goto fn
	}
	jh = m.T0[eq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jh
	if jh != 0 {
		goto fo
	}
	ji = 1
fn:
	jj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jj {
		goto bS
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jk
	if jk != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	qQ = Fn1263(m)
	a = m.M
	if qQ != 0 {
		L = d
		N = aN
		O = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ji
	jl = m.G1
	if bp != 0 {
		goto fp
	}
	jm = 26280
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jl + jm
	qR = m.G39
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = m.Env.PyErr_Format(m, qS, jl+49410, b+80)
	a = m.M
	L = d
	N = aN
	O = e
	goto e
fr:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b3
	jc = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jc {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = jc + 1
fs:
	eo = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eo
	jd = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jd {
		b4 = b3
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = jd + 1
	b4 = b3
	goto bD
bC:
	if b2 < 3 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	qI = m.G1
	qJ = m.G39
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = m.Env.PyErr_Format(m, qK, qI+98481, b+48)
	a = m.M
	L = d
	N = aN
	O = e
	goto e
eV:
	i9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if i9 == 2 {
		goto fr
	}
	b2 = i9
	goto bC
ft:
	if b2 < 0 {
		L = d
		N = aN
		O = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	ja = m.G1
	if b2 == 1 {
		goto fu
	}
	jb = 26280
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ja + jb
	qM = m.G39
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	qO = m.Env.PyErr_Format(m, qN, ja+49410, b+64)
	a = m.M
	L = d
	N = aN
	O = e
	goto e
fu:
	jb = 99017
	goto fv
fo:
	qU = m.T0[eq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	qV = Fn1266(m, qU, 2)
	a = m.M
	if qV < 0 {
		L = d
		N = aN
		O = e
		goto e
	}
	jn = *(*int32)(unsafe.Add(a, uint32(D)))
	if jn <= 1073741823 {
		goto fw
	}
	E = bp
	b5 = b + 184
	goto x
fp:
	jm = 99017
	goto fq
fw:
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jo
	jp = b + 184
	if jo == 0 {
		js = bp
		jt = jp
		ju = D
		goto bQ
	}
	E = bp
	b5 = jp
	goto x
e0:
	qW = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[14])))
	qX = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(qX)+72))
	if jB == 0 {
		goto fx
	}
	qY = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, aO, jA)
	a = m.M
	F = qY
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	es = 1475
	if F == 0 {
		j = es
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jC {
		goto bT
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jD
	if jD != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	q0 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[15])))
	q1 = m.G5
	if b6 != q1 {
		goto fz
	}
	q2 = m.G5
	if F != q2 {
		goto z
	}
	b7 = 1
A:
	jG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jG {
		goto bU
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jH
	if jH != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bU:
	jI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jI
	if b7 == jI {
		goto g
	}
	if ie|(base.B2i32(c == p0)|base.B2i32(c == pZ)) != 0 {
		jK = ie
		goto bV
	}
	jJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= jJ {
		jK = jJ
		goto bV
	}
	j = 1476
b:
	L = a8
	N = j
	O = E
	goto e
fx:
	qZ = m.Env.PyObject_GetAttr(m, aO, jA)
	a = m.M
	F = qZ
	goto fy
fA:
	rb = m.Env.PyUnicode_Equal(m, F, b6)
	a = m.M
	b7 = base.B2i32(rb != 0)
	goto A
z:
	ak = m.Env.PyObject_RichCompare(m, F, b6, int32(2))
	a = m.M
	if ak == 0 {
		j = es
		goto b
	}
	q6 = m.G33
	if ak == q6 {
		goto bW
	}
	q7 = m.G34
	if ak == q7 {
		goto bW
	}
	q8 = m.G5
	if ak != q8 {
		goto fB
	}
bW:
	q9 = m.G33
	eu = base.B2i32(ak == q9)
fC:
	jE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jE {
		goto bX
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jF
	if jF != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bX:
	if eu < 0 {
		j = es
		goto b
	}
	b7 = eu
	goto A
fz:
	et = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q3 = m.G12
	if et == q3 {
		goto z
	}
	q4 = m.G11
	if et != q4 {
		goto fD
	}
	if F != b6 {
		goto z
	}
	b7 = 1
	goto A
fD:
	q5 = m.G15
	if et != q5 {
		goto z
	}
	if F != b6 {
		goto fA
	}
	b7 = 1
	goto A
fB:
	ra = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	eu = ra
	goto fC
bY:
	bx = 1479
	goto n
bZ:
	bx = 1480
	goto n
b0:
	j = 1480
	goto b
b1:
	bx = 1481
	goto n
b2:
	j = 1481
	goto b
g:
	if x == 0 {
		goto aH
	}
	kL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kL {
		goto aH
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kM
	if kM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aH:
	if a7 == 0 {
		goto aI
	}
	kN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kN {
		goto aI
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kO
	if kO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aI:
	if C == 0 {
		cs = E
		ct = a8
		goto q
	}
	kP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kP {
		cs = E
		ct = a8
		goto q
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kQ
	if kQ != 0 {
		ay = a8
		u = E
		goto aG
	}
	nk = E
	nl = a8
	goto bM
bV:
	if jK == 0 {
		goto g
	}
	aP = Fn1176(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	if aP == 0 {
		j = 1477
		goto b
	}
	rc = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[14])))
	rd = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if jM == 0 {
		goto fE
	}
	re = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, aP, jL)
	a = m.M
	G = re
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
	if G != 0 {
		goto fG
	}
	bx = 1477
	goto n
fE:
	rf = m.Env.PyObject_GetAttr(m, aP, jL)
	a = m.M
	G = rf
	goto fF
fG:
	jN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jN {
		goto b3
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jO
	if jO != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	rg = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[16])))
	rh = m.G5
	if b8 != rh {
		goto fH
	}
	ri = m.G5
	if G != ri {
		goto B
	}
	b9 = 1
C:
	jS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jS {
		goto b4
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jT
	if jT != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b4:
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jU
	if b9 == jU {
		goto g
	}
	bq = Fn1176(m, c, -1, 1)
	a = m.M
	if bq != 0 {
		goto fI
	}
	bx = 1478
	goto n
fJ:
	rr = m.Env.PyUnicode_Equal(m, G, b8)
	a = m.M
	b9 = base.B2i32(rr != 0)
	goto C
B:
	jP = 1477
	al = m.Env.PyObject_RichCompare(m, G, b8, int32(2))
	a = m.M
	if al == 0 {
		j = jP
		goto b
	}
	rm = m.G33
	if al == rm {
		goto b5
	}
	rn = m.G34
	if al == rn {
		goto b5
	}
	ro = m.G5
	if al != ro {
		goto fK
	}
b5:
	rp = m.G33
	ew = base.B2i32(al == rp)
fL:
	jQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jQ {
		goto b6
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jR
	if jR != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b6:
	if ew < 0 {
		j = jP
		goto b
	}
	b9 = ew
	goto C
fH:
	ev = *(*int32)(unsafe.Add(a, uint32(G)+4))
	rj = m.G12
	if ev == rj {
		goto B
	}
	rk = m.G11
	if ev != rk {
		goto fM
	}
	if G != b8 {
		goto B
	}
	b9 = 1
	goto C
fM:
	rl = m.G15
	if ev != rl {
		goto B
	}
	if G != b8 {
		goto fJ
	}
	b9 = 1
	goto C
fK:
	rq = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	ew = rq
	goto fL
fI:
	jV = m.Env.PyObject_Size(m, bq)
	a = m.M
	if jV == -1 {
		c0 = a8
		c1 = bq
		c2 = 1478
		c3 = E
		goto bN
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jW {
		goto b7
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jX
	if jX != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if jV < 2 {
		goto g
	}
	br = Fn1176(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = br
	if br == 0 {
		goto bY
	}
	aQ = Fn1176(m, br, -2, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aQ
	if aQ == 0 {
		j = 1479
		goto b
	}
	jY = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jY {
		goto b8
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jZ
	if jZ != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
b8:
	rs = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[14])))
	rt = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(rt)+72))
	if j1 == 0 {
		goto fN
	}
	ru = m.T0[j1].(func(*base.Module, int32, int32) int32)(m, aQ, j0)
	a = m.M
	H = ru
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	if H == 0 {
		goto bY
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j2 {
		goto b9
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j3
	if j3 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	rw = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[15])))
	rx = m.G5
	if ca != rx {
		goto fP
	}
	ry = m.G5
	if H != ry {
		goto D
	}
	cb = 1
E:
	j7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < j7 {
		goto ca
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = j8
	if j8 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ca:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j9
	if cb == j9 {
		goto g
	}
	bs = Fn1176(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bs
	if bs == 0 {
		goto bZ
	}
	aR = Fn1176(m, bs, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	if aR == 0 {
		goto b0
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ka {
		goto cb
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kb
	if kb != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cb:
	rI = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[14])))
	rJ = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if kd == 0 {
		goto fQ
	}
	rK = m.T0[kd].(func(*base.Module, int32, int32) int32)(m, aR, kc)
	a = m.M
	a9 = rK
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a9
	if a9 == 0 {
		goto bZ
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ke {
		goto cc
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kf
	if kf != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cc:
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[17])))
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kg
	kh = Fn1190(m, a9, rN)
	a = m.M
	if kh < kg {
		goto b0
	}
	ki = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ki {
		goto cd
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kj
	if kj != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cd:
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = kk
	if kh == kk {
		goto g
	}
	bt = Fn1176(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bt
	if bt == 0 {
		goto b1
	}
	aS = Fn1176(m, bt, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	if aS == 0 {
		goto b2
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kl {
		goto ce
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = km
	if km != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ce:
	rO = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[18])))
	rP = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(rP)+72))
	if ko == 0 {
		goto fS
	}
	rQ = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, aS, kn)
	a = m.M
	K = rQ
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = K
	if K == 0 {
		goto b1
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kp {
		goto cf
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kq
	if kq != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	rS = m.G33
	if K == rS {
		goto cg
	}
	rT = m.G34
	if K == rT {
		goto cg
	}
	rU = m.G5
	if K != rU {
		goto fU
	}
cg:
	rV = m.G33
	ks = base.B2i32(K == rV)
fV:
	kt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kt {
		goto ch
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ku
	if ku != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if ks != 0 {
		goto g
	}
	kv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kv
	rW = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[19])))
	an = Fn998(m, rX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = an
	cc = 1484
	if an == kv {
		j = cc
		goto b
	}
	bu = Fn1176(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bu
	if bu == 0 {
		j = cc
		goto b
	}
	rY = *(*int32)(unsafe.Add(a, uint32(an)+4))
	rZ = m.G32
	if rY == rZ {
		goto fW
	}
	cd = an
	ez = 0
	kA = -2147483646
	kB = a0
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ez
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = Fn1001(m, cd, kB, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bv
	Fn975(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	kC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kC {
		goto ci
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = kD
	if kD != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < kE {
		goto cj
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = kF
	if kF != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cj:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kG
	if bv == kG {
		j = cc
		goto b
	}
	bw = Fn1176(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bw
	if bw == 0 {
		j = cc
		goto b
	}
	r2 = Fn1244(m, bw, -1, bv, 1)
	a = m.M
	if r2 < 0 {
		j = cc
		goto b
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kH {
		goto ck
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kI
	if kI != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kJ {
		goto cl
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kK
	if kK != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	goto g
fN:
	rv = m.Env.PyObject_GetAttr(m, aQ, j0)
	a = m.M
	H = rv
	goto fO
fY:
	rH = m.Env.PyUnicode_Equal(m, H, ca)
	a = m.M
	cb = base.B2i32(rH != 0)
	goto E
D:
	j4 = 1479
	am = m.Env.PyObject_RichCompare(m, H, ca, int32(2))
	a = m.M
	if am == 0 {
		j = j4
		goto b
	}
	rC = m.G33
	if am == rC {
		goto cm
	}
	rD = m.G34
	if am == rD {
		goto cm
	}
	rE = m.G5
	if am != rE {
		goto fZ
	}
cm:
	rF = m.G33
	ey = base.B2i32(am == rF)
f0:
	j5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < j5 {
		goto cn
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = j6
	if j6 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cn:
	if ey < 0 {
		j = j4
		goto b
	}
	cb = ey
	goto E
fP:
	ex = *(*int32)(unsafe.Add(a, uint32(H)+4))
	rz = m.G12
	if ex == rz {
		goto D
	}
	rA = m.G11
	if ex != rA {
		goto f1
	}
	if H != ca {
		goto D
	}
	cb = 1
	goto E
f1:
	rB = m.G15
	if ex != rB {
		goto D
	}
	if H != ca {
		goto fY
	}
	cb = 1
	goto E
fZ:
	rG = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	ey = rG
	goto f0
fQ:
	rL = m.Env.PyObject_GetAttr(m, aR, kc)
	a = m.M
	a9 = rL
	goto fR
fS:
	rR = m.Env.PyObject_GetAttr(m, aS, kn)
	a = m.M
	K = rR
	goto fT
fU:
	kr = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if kr < 0 {
		goto b2
	}
	ks = kr
	goto fV
fW:
	cY = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kw {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = kw + 1
f2:
	kx = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kx {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kx + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cZ
	ky = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ky {
		goto co
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kz
	if kz != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
co:
	cd = cZ
	ez = cY
	kA = 3
	kB = b + 164
	goto fX
e1:
	bz = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bz
	k1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < k1 {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = k1 + 1
f4:
	bA = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	if bA == 0 {
		h = bz
		ao = 0
		goto ay
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < k2 {
		h = bz
		ao = bA
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = k2 + 1
	h = bz
	ao = bA
	goto ay
aJ:
	as = t
	at = e9
	au = fa
	av = 0
	aw = fb
	ax = y
	goto p
c:
	e9 = 0
	fa = P
	fb = Q
	goto aJ
bF:
	P = 0
	Q = 1485
	goto c
e2:
	k5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k5 == 0 {
		goto cp
	}
	r5 = m.G8
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = m.Env.PyErr_GivenExceptionMatches(m, k5, r6)
	a = m.M
	if r7 != 0 {
		goto f5
	}
	k6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k6
	P = k6
	Q = 1485
	goto c
cp:
	eC = Fn1012(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eC
	if eC == 0 {
		goto bF
	}
	ba = eC
	goto e4
f5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cp
e5:
	sb = m.Env.PyObject_GetAttr(m, ba, k7)
	a = m.M
	k = sb
	goto e6
aA:
	so = m.Env.PyErr_GivenExceptionMatches(m, h, k)
	a = m.M
	c8 = so
	goto az
bH:
	if lb&67108864 == 0 {
		goto aA
	}
	eH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 <= eH {
		goto f6
	}
	eN = 0
cq:
	c8 = eN
	goto az
o:
	lh = cf
	goto e9
e7:
	eG = h
f7:
	if eG == 0 {
		goto f8
	}
	lg = *(*int32)(unsafe.Add(a, uint32(eG)+128))
	if lg != k {
		eG = lg
		goto f7
	}
	cf = lc
	goto o
e8:
	eE = eD + 16
	eF = ld + -1
f9:
	le = *(*int32)(unsafe.Add(a, uint32(eE)))
	lf = base.B2i32(le == k)
	if le == k {
		cf = lf
		goto o
	}
	if eF != 0 {
		eE = eE + 4
		eF = eF + -1
		goto f9
	}
	cf = lf
	goto o
f8:
	sh = m.G30
	cf = base.B2i32(k == sh)
	goto o
f6:
	eI = k + 16
	li = eH
ga:
	si = *(*int32)(unsafe.Add(a, uint32(eI)))
	if h == si {
		goto gb
	}
	lj = li + -1
	if lj != 0 {
		eI = eI + 4
		li = lj
		goto ga
	}
	eJ = 0
gc:
	bB = *(*int32)(unsafe.Add(a, uint32(k+16+eJ<<2)))
	sj = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+84))
	if -1 < sk {
		goto r
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+87)))
	if sl&64 == 0 {
		goto r
	}
	c7 = 1
	if h == bB {
		cg = c7
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if eK == 0 {
		goto gd
	}
	lk = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	if lk < 1 {
		goto r
	}
	eL = eK + 16
	ll = lk
ge:
	sm = *(*int32)(unsafe.Add(a, uint32(eL)))
	if sm == bB {
		cg = c7
		goto s
	}
	lm = ll + -1
	if lm == 0 {
		goto r
	}
	eL = eL + 4
	ll = lm
	goto ge
gb:
	eN = 1
	goto cq
s:
	eN = cg
	goto cq
gf:
	cg = 0
	goto s
r:
	lo = eJ + 1
	if lo != eH {
		eJ = lo
		goto gc
	}
	goto gf
gd:
	eM = h
gg:
	if eM == 0 {
		goto gh
	}
	ln = *(*int32)(unsafe.Add(a, uint32(eM)+128))
	if ln != bB {
		eM = ln
		goto gg
	}
	cg = c7
	goto s
gh:
	sn = m.G30
	if bB == sn {
		cg = c7
		goto s
	}
	goto r
fa:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto cr
	}
	st = m.G8
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	sv = m.Env.PyErr_GivenExceptionMatches(m, lA, su)
	a = m.M
	if sv != 0 {
		goto gi
	}
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eP
	as = t
	at = eP
	au = eP
	av = aU
	aw = da
	ax = y
	goto p
cr:
	eQ = Fn1012(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eQ
	if eQ != 0 {
		ck = eQ
		goto fc
	}
	as = t
	at = 0
	au = ci
	av = aU
	aw = da
	ax = y
	goto p
gi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cr
fd:
	lD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lD {
		goto cs
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lE
	if lE != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cs:
	lF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lF {
		goto ct
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lG
	if lG != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if lC != 1 {
		goto gj
	}
	lH = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[0])))
	eR = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[21])))
	sx = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, sw, eR, sx)
	a = m.M
	if cl == 0 {
		goto gk
	}
	lI = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lI {
		ap = cl
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = lI + 1
	ap = cl
cu:
	sB = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	sC = m.G32
	if sB == sC {
		goto gl
	}
	cm = ap
	lP = -2147483647
	bC = 0
	lQ = a0
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	sD = Fn1001(m, cm, lQ, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = sD
	if bC == 0 {
		goto aK
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lR {
		goto aK
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = lS
	if lS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aK:
	lT = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lT {
		goto cv
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lU
	if lU != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cv:
	bD = 0
	aV = 1487
	s = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if s == bD {
		P = bD
		Q = aV
		goto c
	}
	lV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	sE = m.G16
	if lV == sE {
		goto gn
	}
	sF = m.G22
	if lV != sF {
		goto gp
	}
	lW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if lW != 2 {
		cn = lW
		goto cw
	}
	lX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	db = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < lY {
		lZ = lX
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = lY + 1
	sG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	lZ = sG
gq:
	eU = *(*int32)(unsafe.Add(a, uint32(lZ)+4))
	l1 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if l1 <= 1073741823 {
		l7 = db
		l8 = l1
		eX = eU
		goto cx
	}
	eY = db
	eZ = eU
cy:
	l9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < l9 {
		goto cz
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ma
	if ma != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	aX = eY
	aY = eZ
aL:
	if y == 0 {
		goto aM
	}
	mi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < mi {
		goto aM
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = mj
	if mj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aM:
	mk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < mk {
		goto cA
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ml
	if ml != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cA:
	sS = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[6])))
	sT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(sT)+72))
	if mn == 0 {
		goto gr
	}
	sU = m.T0[mn].(func(*base.Module, int32, int32) int32)(m, c, mm)
	a = m.M
	e3 = sU
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e3
	if e3 == 0 {
		goto aN
	}
	mo = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[0])))
	e4 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[7])))
	sX = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	cp = m.Env.X_PyDict_GetItem_KnownHash(m, sW, e4, sX)
	a = m.M
	if cp == 0 {
		goto gt
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mp {
		aq = cp
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = mp + 1
	aq = cp
cB:
	s1 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[8])))
	s2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(s2)+72))
	if mt == 0 {
		goto gu
	}
	s3 = m.T0[mt].(func(*base.Module, int32, int32) int32)(m, aq, ms)
	a = m.M
	ar = s3
gv:
	if ar == 0 {
		e7 = aq
		e8 = bD
		goto cC
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mu {
		goto cD
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = mv
	if mv != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cD:
	s5 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	s6 = m.G32
	if s5 == s6 {
		goto gw
	}
	cq = ar
	bE = 0
	mA = a0
	mB = -2147483647
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bE
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s8
	Y = Fn1001(m, cq, mA, mB)
	a = m.M
	if bE == 0 {
		goto aO
	}
	mC = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mC {
		goto aO
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mD
	if mD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aO:
	mE = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mE {
		goto cE
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = mF
	if mF != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cE:
	if Y != 0 {
		goto gy
	}
	mG = 0
	e7 = mG
	e8 = mG
cC:
	na = e7
	nb = e8
	nc = 0
gz:
	as = aY
	at = na
	au = nb
	av = nc
	aw = 1488
	ax = aX
	goto p
cF:
	P = 0
	Q = 1487
	goto c
aN:
	e7 = 0
	e8 = bD
	goto cC
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = md
	m8 = m.G1
	if aW != 0 {
		goto gB
	}
	m9 = 26280
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = m8 + m9
	tj = m.G39
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	tl = m.Env.PyErr_Format(m, tk, m8+49410, b+32)
	a = m.M
	e9 = e2
	fa = aW
	fb = aV
	goto aJ
gj:
	tf = m.Env.PyThreadState_Get(m)
	a = m.M
	tg = *(*int32)(unsafe.Add(a, uint32(b)+184))
	th = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ti = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn1034(m, tf, tg, th, ti)
	a = m.M
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dj
	P = dj
	Q = 1491
	goto c
gk:
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ == 0 {
		goto gD
	}
	sy = m.G8
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = m.Env.PyErr_GivenExceptionMatches(m, lJ, sz)
	a = m.M
	if sA == 0 {
		goto cF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gD:
	lK = Fn1012(m, eR)
	a = m.M
	if lK == 0 {
		goto cF
	}
	ap = lK
	goto cu
gl:
	eS = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	lL = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lL {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = lL + 1
gE:
	lM = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < lM {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = lM + 1
gF:
	lN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lN {
		goto cG
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lO
	if lO != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cG:
	cm = eS
	lP = 2
	bC = eT
	lQ = b + 164
	goto gm
gp:
	I = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if I == 0 {
		P = bD
		Q = aV
		goto c
	}
	mb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mb {
		goto cH
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = mc
	if mc != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cH:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e0
	sO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(sO)+112))
	aW = m.T0[e1].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if aW == e0 {
		md = e0
		goto gG
	}
	co = m.T0[e1].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if co != 0 {
		goto gH
	}
	md = 1
gG:
	me = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < me {
		goto cI
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mf
	if mf != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cI:
	e2 = 0
	sP = Fn1263(m)
	a = m.M
	if sP == e2 {
		goto gA
	}
	e9 = e2
	fa = aW
	fb = aV
	goto aJ
cx:
	*(*int32)(unsafe.Add(a, uint32(eX))) = l8 + 1
	eY = l7
	eZ = eX
	goto cy
gI:
	dc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	l5 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < l5 {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = l5 + 1
gJ:
	eW = *(*int32)(unsafe.Add(a, uint32(s)+20))
	l6 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741824 <= l6 {
		eY = dc
		eZ = eW
		goto cy
	}
	l7 = dc
	l8 = l6
	eX = eW
	goto cx
cw:
	if cn < 3 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	sH = m.G1
	sI = m.G39
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_Format(m, sJ, sH+98481, b)
	a = m.M
	P = bD
	Q = aV
	goto c
gn:
	l2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if l2 == 2 {
		goto gI
	}
	cn = l2
	goto cw
gK:
	eV = 0
	if cn < eV {
		P = eV
		Q = aV
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cn
	l3 = m.G1
	if cn == 1 {
		goto gL
	}
	l4 = 26280
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3 + l4
	sL = m.G39
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = m.Env.PyErr_Format(m, sM, l3+49410, b+16)
	a = m.M
	P = eV
	Q = aV
	goto c
gL:
	l4 = 99017
	goto gM
gH:
	sQ = m.T0[e1].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	sR = Fn1266(m, sQ, 2)
	a = m.M
	if !(0 <= sR) {
		as = t
		at = I
		au = aW
		av = co
		aw = aV
		ax = y
		goto p
	}
	mg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mg {
		aX = aW
		aY = co
		goto aL
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mh
	if mh != 0 {
		aX = aW
		aY = co
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aX = aW
	aY = co
	goto aL
gr:
	sV = m.Env.PyObject_GetAttr(m, c, mm)
	a = m.M
	e3 = sV
	goto gs
gt:
	mq = m.Env.PyErr_Occurred(m)
	a = m.M
	if mq == 0 {
		goto gN
	}
	sY = m.G8
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = m.Env.PyErr_GivenExceptionMatches(m, mq, sZ)
	a = m.M
	if s0 == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gN:
	mr = Fn1012(m, e4)
	a = m.M
	if mr == 0 {
		goto aN
	}
	aq = mr
	goto cB
gu:
	s4 = m.Env.PyObject_GetAttr(m, aq, ms)
	a = m.M
	ar = s4
	goto gv
gw:
	e5 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < mw {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = mw + 1
gO:
	mx = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < mx {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = mx + 1
gP:
	my = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < my {
		goto cJ
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mz
	if mz != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cJ:
	cq = e5
	bE = e6
	mA = b + 164
	mB = 2
	goto gx
gy:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+180))
	s9 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ta = m.G22
	if s9 != ta {
		goto gQ
	}
	mH = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if mH <= dd {
		goto cK
	}
	if dd <= mH>>1 {
		goto cK
	}
	mI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mI {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = mI + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = dd + 1
	tb = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(tb+dd<<2))) = Y
F:
	mO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mO {
		goto cL
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mP
	if mP != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mQ {
		goto cM
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = mR
	if mR != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cM:
	df = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if df == 0 {
		goto aP
	}
	mS = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < mS {
		goto aP
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = mT
	if mT != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aP:
	mU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mU
	dg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if dg == mU {
		goto aQ
	}
	mV = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mV {
		goto aQ
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mW
	if mW != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aQ:
	mX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mX
	dh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dh == mX {
		goto aR
	}
	mY = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mY {
		goto aR
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mZ
	if mZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aR:
	m0 = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	di = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = a7
	m1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = m1
	if di == m1 {
		goto aS
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < m2 {
		goto aS
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = m3
	if m3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aS:
	if x == 0 {
		goto aT
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < m4 {
		goto aT
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = m5
	if m5 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aT:
	if C == 0 {
		cs = aX
		ct = aY
		goto q
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < m6 {
		cs = aX
		ct = aY
		goto q
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = m7
	if m7 == 0 {
		nk = aX
		nl = aY
		goto bM
	}
	ay = aY
	u = aX
	goto aG
gS:
	mM = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < mM {
		goto F
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = mN
	if mN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	goto F
cN:
	na = 0
	nb = mL
	nc = Y
	goto gz
gQ:
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
	mK = 0
	de = m.Env.PyObject_VectorcallMethod(m, te, b+164, int32(-2147483646), mK)
	a = m.M
	if de != 0 {
		goto gS
	}
	mL = mK
	goto cN
cK:
	mJ = 0
	tc = m.Env.PyList_Append(m, Z, Y)
	a = m.M
	if tc < mJ {
		mL = mJ
		goto cN
	}
	goto F
gB:
	m9 = 99017
	goto gC
fh:
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	np = 0
	dm = m.Env.PyObject_VectorcallMethod(m, tr, b+164, int32(-2147483646), np)
	a = m.M
	if dm != 0 {
		goto gT
	}
	l = ay
	n = np
	o = 1492
	p = u
	goto a
bL:
	no = 0
	tp = m.Env.PyList_Append(m, c, u)
	a = m.M
	if no <= tp {
		d = ay
		e = u
		goto j
	}
	l = ay
	n = no
	o = 1492
	p = u
	goto a
gT:
	nq = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < nq {
		d = ay
		e = u
		goto j
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = nr
	if nr != 0 {
		d = ay
		e = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	d = ay
	e = u
	goto j
cO:
	goto eA
dz:
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	fc = 0
	do = m.Env.PyObject_VectorcallMethod(m, tx, b+164, int32(-2147483646), fc)
	a = m.M
	if do == fc {
		ob = fc
		goto cO
	}
	nv = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nv {
		goto v
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = nw
	if nw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto v
a9:
	nu = 0
	tv = m.Env.PyList_Append(m, c, az)
	a = m.M
	if nu <= tv {
		goto v
	}
	ob = nu
	goto cO
dB:
	tB = m.Env.PyObject_GetAttr(m, c, nz)
	a = m.M
	z = tB
	goto dC
dD:
	nE = m.Env.PyErr_Occurred(m)
	a = m.M
	if nE == 0 {
		goto gU
	}
	tE = m.G8
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = m.Env.PyErr_GivenExceptionMatches(m, nE, tF)
	a = m.M
	if tG == 0 {
		l = d
		n = aj
		o = bb
		p = e
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gU:
	nF = Fn1012(m, fd)
	a = m.M
	if nF == 0 {
		l = d
		n = aj
		o = bb
		p = e
		goto a
	}
	aA = nF
	goto bb
dE:
	tK = m.Env.PyObject_GetAttr(m, aA, nG)
	a = m.M
	aa = tK
	goto dF
dG:
	nJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < nJ {
		goto cP
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nK
	if nK != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cP:
	tL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	tM = m.G32
	if tL == tM {
		goto gV
	}
	nP = a0
	bF = 0
	nQ = -2147483647
	cv = aa
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bF
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tO
	ab = Fn1001(m, cv, nP, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	if bF == 0 {
		goto aU
	}
	nR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nR {
		goto aU
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nS
	if nS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	nT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nT {
		goto cQ
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nU
	if nU != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cQ:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dr
	if ab == dr {
		l = d
		n = dr
		o = bb
		p = e
		goto a
	}
	tP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	tQ = m.G22
	if tP != tQ {
		goto gX
	}
	nV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if nV <= ds {
		goto cR
	}
	if ds <= nV>>1 {
		goto cR
	}
	nW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nW {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = nW + 1
gY:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ds + 1
	tR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(tR+ds<<2))) = ab
G:
	n0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < n0 {
		goto cS
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = n1
	if n1 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	n2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < n2 {
		goto cT
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = n3
	if n3 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cT:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n4
	n5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+56))
	if n6 == n4 {
		goto gZ
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+4))
	if n7 != 0 {
		goto g0
	}
gZ:
	tV = *(*int32)(unsafe.Add(a, uint32(n5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = tV
	tW = m.G1
	tX = m.G26
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = m.Env.PyErr_Format(m, tY, tW+62991, b+96)
	a = m.M
	n8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n8
	l = d
	n = n8
	o = 1471
	p = e
	goto a
gV:
	dp = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < nL {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = nL + 1
g1:
	nM = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < nM {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = nM + 1
g2:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dq
	nN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nN {
		goto cU
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nO
	if nO != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cU:
	nP = b + 164
	bF = dp
	nQ = 2
	cv = dq
	goto gW
gX:
	tT = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = z
	fe = 0
	dt = m.Env.PyObject_VectorcallMethod(m, tU, b+164, int32(-2147483646), fe)
	a = m.M
	if dt == fe {
		fg = fe
		fh = bb
		goto as
	}
	nY = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < nY {
		goto G
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = nZ
	if nZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	goto G
cR:
	nX = 0
	tS = m.Env.PyList_Append(m, z, ab)
	a = m.M
	if tS < nX {
		fg = nX
		fh = bb
		goto as
	}
	goto G
g0:
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[24])))
	ff = m.T0[n7].(func(*base.Module, int32, int32) int32)(m, d, t1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ff
	if ff == 0 {
		l = d
		n = dr
		o = 1471
		p = e
		goto a
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n9 {
		goto cV
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oa
	if oa != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	d = ff
	goto j
}
func Fn3499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+70167)
	a = m.M
	return 0
}
func Fn3904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j5, uK, b, j6, uL, gR, uM, cR, j7, j8, uN, uO, uP, j9, T, ka int32
	var uQ, gS, uR, cS, kb, kc, uS, uT, uU, kd, gT, ke, kf, A, kg, uV int32
	var uW, gU, gV, kh, ki, kj, kk, cw, kl, bx, km, uX, by, kn, j, ko int32
	var kp, gW, kq, kr, ks, kt, ku, kv, kw, kx, ky, v, kz, d, kA, uY int32
	var uZ, kB, kC, kD, kE, e7, x, u0, kF, y, N, gX, aV, kG, B, u1 int32
	var u2, kH, e8, u3, gY, kI, gZ, kJ, g0, kK, g1, u4, kL, kM, u5, u6 int32
	var u7, kN, kO, kP, kQ, cx, c, kR, u8, u9, kS, kT, kU, e9, fa, fb int32
	var g2, va, kV, O, g3, D, vb, vc, kW, fc, vd, g4, kX, g5, kY, g6 int32
	var kZ, g7, ve, k0, k1, vf, vg, vh, k2, k3, k4, k5, k6, vi, g8, vj int32
	var cT, k7, k8, vk, vl, vm, k9, U, la, g9, P, vn, vo, ha, hb, lb int32
	var lc, ld, le, bz, lf, lg, cy, vp, bA, lh, e, li, lj, hc, lk, ll int32
	var lm, ln, lo, lp, lq, lr, ls, s, lt, vq, hd, vr, cU, lu, lv, vs int32
	var vt, vu, lw, V, lx, he, t, vv, vw, hf, hg, ly, lz, lA, lB, lC int32
	var lD, cz, bB, vx, bC, lE, f, lF, lG, hh, lH, lI, lJ, lK, lL, lM int32
	var lN, lO, lP, E, lQ, g, lR, vy, vz, lS, lT, lU, lV, fd, W, vA int32
	var lW, ac, hi, Q, aW, vB, vC, lX, fe, vD, hj, lY, hk, lZ, l2, hl int32
	var hm, vE, l3, l4, vF, vG, vH, l5, l6, l7, k, l8, cA, X, l9, vI int32
	var vJ, ma, mb, mc, ff, bD, vK, md, hn, F, bE, vL, vM, me, fg, vN int32
	var ho, mf, hp, mg, mh, hq, hr, vO, mi, mj, vP, vQ, vR, cV, mk, ml int32
	var i, bF, n, mm, vS, vT, mn, mo, cW, fh, fi, vU, mp, R, hs, ad int32
	var vV, vW, mq, fj, vX, ht, mr, hu, ms, mt, hv, hw, vY, mu, mv, vZ int32
	var v0, v1, mw, mx, my, mz, o, fk, mA, mB, v2, mC, hx, cX, v3, S int32
	var mD, v4, mE, mF, mG, v5, mH, v6, mI, v7, v8, ae, hy, hz, v9, mJ int32
	var wa, mK, wb, wc, aX, mL, mM, mN, mO, mP, mQ, mR, mS, wd, mT, we int32
	var mU, mV, mW, mX, l, hA, bG, mY, fl, cB, hB, G, mZ, m0, m1, m2 int32
	var m3, m4, m5, m6, wf, wg, wh, m7, wi, cC, fm, hC, wj, wk, z, m8 int32
	var wl, m9, na, nb, nc, nd, ne, nf, wm, hD, wn, cY, ng, nh, wo, wp int32
	var wq, ni, af, wr, ws, hE, hF, nj, nk, nl, nm, cZ, nn, cD, no, np int32
	var Y, nq, nr, ns, nt, nu, wt, wu, wv, ww, nv, nw, nx, ny, nz, wx int32
	var bH, nA, wy, wz, u, nB, nC, nD, ag, nE, wA, wB, nF, nG, fn, nH int32
	var wC, nI, hG, nJ, nK, c0, wD, wE, wF, wG, hH, nL, nM, nN, wH, wI int32
	var wJ, fo, nO, hI, nP, nQ, hJ, nR, c1, c2, nS, nT, H, nU, nV, wK int32
	var hK, bI, c3, nW, wL, wM, aY, nX, nY, nZ, n0, n1, q, p, cE, wN int32
	var wO, ah, hL, wP, wQ, hM, aZ, wR, n2, wS, wT, wU, hN, n3, n4, a0 int32
	var wV, n5, wW, wX, wY, c4, n6, n7, wZ, w0, cF, c5, n8, n9, hO, hP int32
	var oa, ob, fp, bJ, c6, fq, bK, oc, od, oe, of, hQ, w1, og, w2, w3 int32
	var w4, w5, oh, w6, w7, ai, cG, oi, oj, fr, ok, a1, w8, w9, bL, xa int32
	var aj, c7, xb, xc, ol, c8, xd, xe, ak, om, xf, xg, on, xh, xi, xj int32
	var cH, xk, xl, hR, hS, oo, op, oq, or, os, hT, ot, c9, xm, a2, ou int32
	var ov, ow, ox, hU, oy, oz, xn, xo, cI, oA, oB, fs, ft, oC, oD, hV int32
	var xp, xq, xr, cJ, oE, oF, xs, xt, al, oG, hW, xu, xv, hX, a3, xw int32
	var oH, xx, xy, xz, hY, oI, oJ, a4, xA, oK, xB, xC, oL, xD, da, oM int32
	var oN, oO, oP, xE, xF, cK, db, oQ, oR, hZ, h0, oS, oT, fu, bM, dc int32
	var fv, h1, oU, oV, oW, oX, h2, h3, oY, xG, fw, oZ, o0, o1, h4, h5 int32
	var dd, de, o2, o3, o4, o5, o6, fx, o7, o8, o9, pa, pb, pc, pd, pe int32
	var df, h6, pf, pg, ph, pi, xH, pj, pk, xI, xJ, xK, fy, h7, h8, fz int32
	var pl, pm, pn, po, xL, h9, pp, xM, xN, ia, xO, pq, xP, pr, xQ, xR int32
	var ib, cL, ic, xS, ps, xT, pt, xU, xV, am, pu, xW, pv, xX, pw, xY int32
	var xZ, fA, px, py, Z, pz, x0, id, x1, ie, pA, pB, fB, ig, pC, pD int32
	var fC, fD, fE, dg, dh, di, dj, fF, fG, fH, fI, fJ, a5, fK, fL, fM int32
	var fN, fO, an, a6, pE, pF, x2, pG, x3, pH, x4, x5, ao, pI, x6, pJ int32
	var x7, pK, x8, x9, bN, pL, pM, ya, ih, ii, pN, pO, dk, dl, dm, dn int32
	var aa, a7, pP, pQ, pR, yb, ij, yc, do, pS, pT, yd, ye, yf, pU, I int32
	var pV, yg, ik, yh, dp, pW, pX, yi, yj, yk, pY, il, pZ, a8, yl, ym int32
	var fP, im, p0, p1, p2, p3, p4, p5, dq, bO, yn, bP, p6, bQ, p7, p8 int32
	var p9, qa, qb, qc, qd, qe, qf, yo, qg, yp, qh, yq, yr, fQ, qi, ys int32
	var yt, in, io, qj, qk, ql, qm, cM, qn, qo, bR, qp, yu, bS, qq, bT int32
	var qr, qs, qt, qu, ip, qv, qw, qx, qy, qz, qA, iq, qB, qC, qD, yv int32
	var ir, yw, is, qE, qF, fR, fS, qG, qH, qI, qJ, qK, fT, fU, fV, fW int32
	var fX, qL, bU, dr, ds, dt, du, dv, dw, dx, dy, ap, aq, qM, qN, qO int32
	var qP, yx, it, yy, dz, qQ, qR, yz, yA, yB, qS, J, qT, yC, iu, yD int32
	var dA, qU, qV, yE, yF, yG, qW, ar, yH, yI, iv, iw, qX, qY, qZ, q0 int32
	var cN, q1, q2, bV, yJ, bW, q3, bX, q4, q5, q6, q7, q8, q9, ra, rb int32
	var rc, rd, yK, re, yL, rf, yM, yN, bY, rg, yO, yP, yQ, fY, ix, rh int32
	var ri, rj, rk, rl, rm, cO, rn, ro, yR, bZ, rp, b0, fZ, rq, rr, rs int32
	var rt, ru, rv, rw, rx, ry, rz, iy, rA, rB, rC, yS, iz, yT, iA, rD int32
	var rE, f0, rF, iB, iC, iD, rG, rH, rI, rJ, rK, f1, f2, f3, cP, f4 int32
	var f5, f6, rL, rM, ab, K, rN, rO, yU, rP, yV, rQ, yW, yX, L, iE int32
	var yY, dB, yZ, y0, iF, y1, y2, y3, as, y4, y5, y6, y7, y8, iG, rR int32
	var rS, y9, dC, rT, rU, za, iH, rV, zb, zc, iI, dD, dE, dF, r, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, w, rW, rX, zd, rY, ze, rZ, zf, zg, C, iJ int32
	var zh, dG, zi, zj, iK, zk, zl, zm, aP, zn, zo, zp, zq, zr, iL, r0 int32
	var r1, zs, dH, r2, r3, zt, iM, r4, zu, zv, b1, dI, r5, r6, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3 int32
	var i4, d0, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk int32
	var sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA int32
	var sB, sC, sD, sE, sF, sG, sH, f7, i5, i6, i7, i8, i9, ja, jb, h int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, sI, sJ, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, jc int32
	var jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js int32
	var jt, ju, jv, jw, jx, jy, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, sK, sL, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV int32
	var sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, tb int32
	var tc, td, te, tf, tg, th, ti, tj, tk, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int32
	var gw, tl, tm, jz, jA, jB, jC, jD, tn, to, tp, tq, tr, jE, jF, jG int32
	var jH, jI, jJ, jK, jL, jM, b2, ts, tt, tu, tv, tw, tx, ty, tz, tA int32
	var tB, tC, tD, tE, tF, tG, tH, jN, jO, jP, jQ, jR, jS, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, tI, tJ, tK, tL, tM, tN, tO, tP int32
	var tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, b3, bw, aQ int32
	var aR, b4, cQ, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var aS, aT, aU, gx, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue int32
	var uf, j4, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, ug, uh, ci, gP, gQ, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, ui, uj, uk, ul, um, un, uo, up, uq, ur, us int32
	var ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, uI int32
	var uJ int32
	_, _, _, _ = wG, wJ, w4, xK
	j5 = 0
	uK = m.G0
	b = uK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j5
	j6 = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[25])))
	gR = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[26])))
	uM = *(*int32)(unsafe.Add(a, uint32(gR)+12))
	cR = m.Env.X_PyDict_GetItem_KnownHash(m, uL, gR, uM)
	a = m.M
	if cR == j5 {
		goto cL
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < j7 {
		T = cR
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = j7 + 1
	T = cR
aG:
	ka = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[25])))
	gS = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[27])))
	uR = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, uQ, gS, uR)
	a = m.M
	if cS == 0 {
		goto cM
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < kb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = kb + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	kg = cS
cO:
	uV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	uW = m.G32
	if uV == uW {
		goto cP
	}
	cw = T
	kl = b + 68
	bx = 0
	km = -2147483648
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	uX = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[28])))
	if by == 0 {
		kx = cw
		ky = bx
		goto cR
	}
	kn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kn {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = kn + 1
cS:
	j = m.Env.PyObject_Vectorcall(m, cw, kl, km, by)
	a = m.M
	if bx == 0 {
		goto v
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ko {
		goto v
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = kp
	if kp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
v:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kq = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < kq {
		goto aH
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = kr
	if kr != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ks = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ks {
		goto aI
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kt
	if kt != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aI:
	ku = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ku {
		goto aJ
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kv
	if kv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aJ:
	if j != 0 {
		goto cT
	}
	kw = 0
	kx = kw
	ky = kw
cR:
	v = 0
	r7 = v
	r8 = kx
	r9 = v
	sa = 321
	sb = v
	sc = v
	sd = v
	se = v
	sf = v
	sg = v
	sh = v
	si = v
	sj = v
	sk = v
	sl = v
	sm = v
	sn = v
	so = ky
cU:
	sp = r7
	sq = r8
	sr = r9
	ss = sa
	st = sb
	su = sc
	sv = sd
	sw = se
	sx = sf
	sy = sg
	sz = sh
	sA = si
	sB = sj
	sC = sk
	sD = sl
	sE = sm
	sF = sn
	sG = so
	sH = 0
cV:
	f7 = 0
	jc = sp
	jd = f7
	je = sq
	jf = f7
	jg = sr
	jh = ss
	ji = st
	jj = su
	jk = sv
	jl = sw
	jm = sx
	jn = sy
	jo = sz
	jp = sA
	jq = sB
	jr = sC
	js = sD
	jt = sE
	ju = sF
	jv = sG
	jw = sH
	jx = f7
	jy = f7
cW:
	if jv == 0 {
		a9 = jc
		ba = b
		bb = jd
		bc = je
		bd = jf
		be = jg
		bf = jh
		bg = ji
		bh = jj
		bi = jk
		bj = jl
		bk = jm
		bl = jn
		bm = jo
		bn = jp
		bo = jq
		bp = jr
		bq = js
		br = jt
		bs = ju
		bt = jw
		bu = jx
		bv = jy
		goto b
	}
	eK = jc
	eL = jd
	eM = je
	eN = jf
	eO = jg
	eP = jh
	eQ = ji
	eR = jj
	eS = jk
	eT = jl
	eU = jm
	eV = jn
	eW = jo
	eX = jp
	eY = jq
	eZ = jr
	e0 = js
	e1 = jt
	e2 = ju
	e3 = jv
	e4 = jw
	e5 = jx
	e6 = jy
aK:
	sK = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < sK {
		a9 = eK
		ba = b
		bb = eL
		bc = eM
		bd = eN
		be = eO
		bf = eP
		bg = eQ
		bh = eR
		bi = eS
		bj = eT
		bk = eU
		bl = eV
		bm = eW
		bn = eX
		bo = eY
		bp = eZ
		bq = e0
		br = e1
		bs = e2
		bt = e4
		bu = e5
		bv = e6
		goto b
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = sL
	if sL != 0 {
		a9 = eK
		ba = b
		bb = eL
		bc = eM
		bd = eN
		be = eO
		bf = eP
		bg = eQ
		bh = eR
		bi = eS
		bj = eT
		bk = eU
		bl = eV
		bm = eW
		bn = eX
		bo = eY
		bp = eZ
		bq = e0
		br = e1
		bs = e2
		bt = e4
		bu = e5
		bv = e6
		goto b
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	a9 = eK
	ba = b
	bb = eL
	bc = eM
	bd = eN
	be = eO
	bf = eP
	bg = eQ
	bh = eR
	bi = eS
	bj = eT
	bk = eU
	bl = eV
	bm = eW
	bn = eX
	bo = eY
	bp = eZ
	bq = e0
	br = e1
	bs = e2
	bt = e4
	bu = e5
	bv = e6
b:
	if bc == 0 {
		b3 = a9
		bw = ba
		aQ = bb
		aR = bd
		b4 = be
		cQ = bf
		b5 = bg
		b6 = bh
		b7 = bi
		b8 = bj
		b9 = bk
		ca = bl
		cb = bm
		cc = bn
		cd = bo
		ce = bp
		cf = bq
		cg = br
		ch = bs
		aS = bt
		aT = bu
		aU = bv
		goto c
	}
	f9 = a9
	ga = ba
	gb = bb
	gc = bc
	gd = bd
	ge = be
	gf = bf
	gg = bg
	gh = bh
	gi = bi
	gj = bj
	gk = bk
	gl = bl
	gm = bm
	gn = bn
	gp = bo
	gq = bp
	gr = bq
	gs = br
	gt = bs
	gu = bt
	gv = bu
	gw = bv
cX:
	tl = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < tl {
		b3 = f9
		bw = ga
		aQ = gb
		aR = gd
		b4 = ge
		cQ = gf
		b5 = gg
		b6 = gh
		b7 = gi
		b8 = gj
		b9 = gk
		ca = gl
		cb = gm
		cc = gn
		cd = gp
		ce = gq
		cf = gr
		cg = gs
		ch = gt
		aS = gu
		aT = gv
		aU = gw
		goto c
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = tm
	if tm != 0 {
		b3 = f9
		bw = ga
		aQ = gb
		aR = gd
		b4 = ge
		cQ = gf
		b5 = gg
		b6 = gh
		b7 = gi
		b8 = gj
		b9 = gk
		ca = gl
		cb = gm
		cc = gn
		cd = gp
		ce = gq
		cf = gr
		cg = gs
		ch = gt
		aS = gu
		aT = gv
		aU = gw
		goto c
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	b3 = f9
	bw = ga
	aQ = gb
	aR = gd
	b4 = ge
	cQ = gf
	b5 = gg
	b6 = gh
	b7 = gi
	b8 = gj
	b9 = gk
	ca = gl
	cb = gm
	cc = gn
	cd = gp
	ce = gq
	cf = gr
	cg = gs
	ch = gt
	aS = gu
	aT = gv
	aU = gw
c:
	gx = *(*int32)(unsafe.Add(a, uint32(bw)+92))
	if gx == 0 {
		goto w
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < t3 {
		goto w
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = t4
	if t4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
w:
	if aS == 0 {
		goto x
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < t5 {
		goto x
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = t6
	if t6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	if aT == 0 {
		goto y
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < t7 {
		goto y
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = t8
	if t8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
y:
	if aU == 0 {
		goto z
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < t9 {
		goto z
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ua
	if ua != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
z:
	if aQ == 0 {
		goto A
	}
	ub = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ub {
		goto A
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = uc
	if uc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	if aR == 0 {
		goto B
	}
	ud = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ud {
		goto B
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ue
	if ue != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	uf = m.G1
	Fn3770(m, uf+18679, cQ, uf+3699)
	a = m.M
	j4 = 0
	if b4 == j4 {
		ci = b3
		gP = bw
		gQ = j4
		cj = b5
		ck = b6
		cl = b7
		cm = b8
		cn = b9
		co = ca
		cp = cb
		cq = cc
		cr = cd
		cs = ce
		ct = cf
		cu = cg
		cv = ch
		goto C
	}
	gy = b3
	gz = bw
	gA = j4
	gB = b4
	gC = b5
	gD = b6
	gE = b7
	gF = b8
	gG = b9
	gH = ca
	gI = cb
	gJ = cc
	gK = cd
	gL = ce
	gM = cf
	gN = cg
	gO = ch
cY:
	ug = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < ug {
		ci = gy
		gP = gz
		gQ = gA
		cj = gC
		ck = gD
		cl = gE
		cm = gF
		cn = gG
		co = gH
		cp = gI
		cq = gJ
		cr = gK
		cs = gL
		ct = gM
		cu = gN
		cv = gO
		goto C
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = uh
	if uh != 0 {
		ci = gy
		gP = gz
		gQ = gA
		cj = gC
		ck = gD
		cl = gE
		cm = gF
		cn = gG
		co = gH
		cp = gI
		cq = gJ
		cr = gK
		cs = gL
		ct = gM
		cu = gN
		cv = gO
		goto C
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	ci = gy
	gP = gz
	gQ = gA
	cj = gC
	ck = gD
	cl = gE
	cm = gF
	cn = gG
	co = gH
	cp = gI
	cq = gJ
	cr = gK
	cs = gL
	ct = gM
	cu = gN
	cv = gO
C:
	if cj == 0 {
		goto D
	}
	ui = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ui {
		goto D
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = uj
	if uj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
D:
	if ck == 0 {
		goto E
	}
	uk = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < uk {
		goto E
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ul
	if ul != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
E:
	if cl == 0 {
		goto F
	}
	um = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < um {
		goto F
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = un
	if un != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
F:
	if cm == 0 {
		goto G
	}
	uo = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < uo {
		goto G
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = up
	if up != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
G:
	if cn == 0 {
		goto H
	}
	uq = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < uq {
		goto H
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ur
	if ur != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
H:
	if co == 0 {
		goto I
	}
	us = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < us {
		goto I
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ut
	if ut != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
I:
	if cp == 0 {
		goto J
	}
	uu = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < uu {
		goto J
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = uv
	if uv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
J:
	if cq == 0 {
		goto K
	}
	uw = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < uw {
		goto K
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ux
	if ux != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
K:
	if cr == 0 {
		goto L
	}
	uy = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < uy {
		goto L
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = uz
	if uz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
L:
	if cs == 0 {
		goto M
	}
	uA = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < uA {
		goto M
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = uB
	if uB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
M:
	if ct == 0 {
		goto N
	}
	uC = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < uC {
		goto N
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = uD
	if uD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
N:
	if cu == 0 {
		goto O
	}
	uE = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < uE {
		goto O
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = uF
	if uF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
O:
	if cv == 0 {
		goto P
	}
	uG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < uG {
		goto P
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = uH
	if uH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
P:
	if ci == 0 {
		goto Q
	}
	uI = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < uI {
		goto Q
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = uJ
	if uJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
Q:
	m.G0 = gP + 96
	return gQ
aL:
	t2 = 0
	b3 = tJ
	bw = b
	aQ = t2
	aR = t2
	b4 = tK
	cQ = tL
	b5 = tM
	b6 = tN
	b7 = tO
	b8 = tP
	b9 = tQ
	ca = tR
	cb = tS
	cc = tT
	cd = tU
	ce = tV
	cf = tW
	cg = tX
	ch = tY
	aS = tZ
	aT = t0
	aU = t1
	goto c
R:
	tI = 0
	tJ = jN
	tK = jO
	tL = jP
	tM = jQ
	tN = jR
	tO = jS
	tP = jT
	tQ = jU
	tR = jV
	tS = jW
	tT = jX
	tU = jY
	tV = jZ
	tW = j0
	tX = j1
	tY = j2
	tZ = j3
	t0 = tI
	t1 = tI
	goto aL
aM:
	tH = 0
	jN = tH
	jO = ts
	jP = tt
	jQ = tu
	jR = tv
	jS = tw
	jT = tx
	jU = ty
	jV = tz
	jW = tA
	jX = tB
	jY = tC
	jZ = tD
	j0 = tE
	j1 = tF
	j2 = tG
	j3 = tH
	goto R
S:
	b2 = 0
	ts = jF
	tt = jG
	tu = jH
	tv = jI
	tw = jJ
	tx = jK
	ty = jL
	tz = jM
	tA = b2
	tB = b2
	tC = b2
	tD = b2
	tE = b2
	tF = b2
	tG = b2
	goto aM
aN:
	jE = 0
	jF = tn
	jG = to
	jH = tp
	jI = tq
	jJ = tr
	jK = jE
	jL = jE
	jM = jE
	goto S
T:
	tn = jA
	to = jB
	tp = jC
	tq = jD
	tr = 0
	goto aN
aO:
	jz = 0
	jA = jz
	jB = 321
	jC = jz
	jD = jz
	goto T
cL:
	j8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j8 == 0 {
		goto cZ
	}
	uN = m.G8
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uP = m.Env.PyErr_GivenExceptionMatches(m, j8, uO)
	a = m.M
	if uP == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	j9 = Fn3773(m, gR)
	a = m.M
	if j9 == 0 {
		goto aO
	}
	T = j9
	goto aG
aP:
	f8 = 0
	f9 = s3
	ga = b
	gb = f8
	gc = s4
	gd = f8
	ge = s5
	gf = s6
	gg = s7
	gh = s8
	gi = s9
	gj = ta
	gk = tb
	gl = tc
	gm = td
	gn = te
	gp = tf
	gq = tg
	gr = th
	gs = ti
	gt = tj
	gu = tk
	gv = f8
	gw = f8
	goto cX
aQ:
	s2 = 0
	s3 = s2
	s4 = sM
	s5 = sN
	s6 = sO
	s7 = sP
	s8 = sQ
	s9 = sR
	ta = sS
	tb = sT
	tc = sU
	td = sV
	te = sW
	tf = sX
	tg = sY
	th = sZ
	ti = s0
	tj = s1
	tk = s2
	goto aP
cM:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto aR
	}
	uS = m.G8
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	uU = m.Env.PyErr_GivenExceptionMatches(m, kc, uT)
	a = m.M
	if uU != 0 {
		goto c0
	}
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kd
	ke = kd
	kf = 321
c1:
	A = 0
	sM = T
	sN = ke
	sO = kf
	sP = A
	sQ = A
	sR = A
	sS = A
	sT = A
	sU = A
	sV = A
	sW = A
	sX = A
	sY = A
	sZ = A
	s0 = A
	s1 = A
	goto aQ
aR:
	gT = Fn3773(m, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gT
	if gT != 0 {
		kg = gT
		goto cO
	}
	ke = 0
	kf = 321
	goto c1
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
cP:
	gU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < kh {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = kh + 1
c2:
	ki = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < ki {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = ki + 1
c3:
	kj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kj {
		goto aS
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kk
	if kk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aS:
	cw = gU
	kl = b + 64
	bx = gV
	km = 1
	goto cQ
d:
	jc = eo
	jd = eq
	je = er
	jf = es
	jg = j
	jh = et
	ji = eH
	jj = eu
	jk = ev
	jl = ew
	jm = eI
	jn = ex
	jo = ey
	jp = ez
	jq = eA
	jr = eB
	js = eD
	jt = eC
	ju = ep
	jv = eE
	jw = eF
	jx = eG
	jy = eJ
	goto cW
U:
	sI = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < sI {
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
		ey = eb
		ez = ec
		eA = ed
		eB = ee
		eC = eg
		eD = eh
		eE = ei
		eF = ej
		eG = ek
		eH = el
		eI = em
		eJ = en
		goto d
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = sJ
	if sJ != 0 {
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
		ey = eb
		ez = ec
		eA = ed
		eB = ee
		eC = eg
		eD = eh
		eE = ei
		eF = ej
		eG = ek
		eH = el
		eI = em
		eJ = en
		goto d
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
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
	ey = eb
	ez = ec
	eA = ed
	eB = ee
	eC = eg
	eD = eh
	eE = ei
	eF = ej
	eG = ek
	eH = el
	eI = em
	eJ = en
	goto d
aT:
	h = 0
	if d == h {
		eo = h
		ep = h
		eq = i6
		er = N
		es = i7
		et = i8
		eu = h
		ev = h
		ew = h
		ex = h
		ey = h
		ez = h
		eA = h
		eB = h
		eC = h
		eD = h
		eE = h
		eF = i9
		eG = ja
		eH = h
		eI = h
		eJ = jb
		goto d
	}
	d1 = h
	d2 = h
	d3 = i6
	d4 = N
	d5 = i7
	d6 = i8
	d7 = h
	d8 = h
	d9 = h
	ea = h
	eb = h
	ec = h
	ed = h
	ee = h
	ef = d
	eg = h
	eh = h
	ei = h
	ej = i9
	ek = ja
	el = h
	em = h
	en = jb
	goto U
V:
	i5 = 0
	i6 = i5
	i7 = 0
	i8 = 322
	i9 = dI
	ja = i5
	jb = i5
	goto aT
cT:
	kz = 0
	d = m.Env.PyList_New(m, kz)
	a = m.M
	if d == 0 {
		jA = j
		jB = 322
		jC = 0
		jD = kz
		goto T
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uY = m.G22
	if kA == uY {
		goto c4
	}
	uZ = m.G16
	if kA != uZ {
		goto c5
	}
c4:
	kB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kB {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kB + 1
c6:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kC
	N = l0
	gX = kC
c7:
	aV = b + 68
	kG = b + 64 | 4
	B = 0
W:
	if gX != 0 {
		goto c8
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	u2 = m.G22
	kH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u1 != u2 {
		goto c9
	}
	if kH <= e8 {
		goto i
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(u3+e8<<2)))
	kI = *(*int32)(unsafe.Add(a, uint32(gY)))
	if kI < 1073741824 {
		g0 = gY
		kK = kI
		goto aU
	}
	g1 = gY
aV:
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u4 + 1
	w = g1
da:
	if B == 0 {
		goto X
	}
	rW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < rW {
		goto X
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = rX
	if rX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	zd = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[29])))
	ze = *(*int32)(unsafe.Add(a, uint32(w)+4))
	rZ = *(*int32)(unsafe.Add(a, uint32(ze)+72))
	if rZ == 0 {
		goto db
	}
	zf = m.T0[rZ].(func(*base.Module, int32, int32) int32)(m, w, rY)
	a = m.M
	C = zf
dc:
	iJ = 0
	if C == iJ {
		b1 = w
		dI = iJ
		goto e
	}
	zh = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[30])))
	zi = m.G5
	if dG != zi {
		goto dd
	}
	zj = m.G5
	if C != zj {
		goto j
	}
	dH = 1
k:
	r2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < r2 {
		goto aW
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = r3
	if r3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aW:
	if dH == 0 {
		B = w
		goto W
	}
	zt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if zt <= iM {
		goto de
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < r4 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = r4 + 1
df:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iM + 1
	zu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(zu+iM<<2))) = w
	B = w
	goto W
Y:
	d0 = 0
	d1 = iN
	d2 = iO
	d3 = d0
	d4 = iP
	d5 = d0
	d6 = iQ
	d7 = iR
	d8 = iS
	d9 = iT
	ea = iU
	eb = iV
	ec = iW
	ed = iX
	ee = iY
	ef = iZ
	eg = i0
	eh = i1
	ei = i2
	ej = d0
	ek = d0
	el = i3
	em = i4
	en = d0
	goto U
f:
	iN = dJ
	iO = dK
	iP = 0
	iQ = dL
	iR = dM
	iS = dN
	iT = dO
	iU = dP
	iV = dQ
	iW = dR
	iX = dS
	iY = dT
	iZ = dU
	i0 = dV
	i1 = dW
	i2 = dX
	i3 = dY
	i4 = dZ
	goto Y
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	kD = 322
	kE = 0
	e7 = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if e7 == 0 {
		x = 0
		dJ = x
		dK = x
		dL = kD
		dM = x
		dN = x
		dO = x
		dP = x
		dQ = x
		dR = x
		dS = x
		dT = x
		dU = d
		dV = x
		dW = x
		dX = x
		dY = kE
		dZ = x
		goto f
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(u0)+112))
	if kF != 0 {
		N = e7
		gX = kF
		goto c7
	}
	y = 0
	iN = y
	iO = y
	iP = e7
	iQ = kD
	iR = y
	iS = y
	iT = y
	iU = y
	iV = y
	iW = y
	iX = y
	iY = y
	iZ = d
	i0 = y
	i1 = y
	i2 = y
	i3 = kE
	i4 = y
	goto Y
e:
	r5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < r5 {
		goto V
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = r6
	if r6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto V
aX:
	b1 = w
	dI = iJ
	goto e
a:
	if aH != 0 {
		d1 = at
		d2 = au
		d3 = av
		d4 = aw
		d5 = ax
		d6 = ay
		d7 = az
		d8 = aA
		d9 = aB
		ea = aC
		eb = aD
		ec = aE
		ed = aF
		ee = aG
		ef = aH
		eg = aI
		eh = aJ
		ei = aK
		ej = aL
		ek = aM
		el = d
		em = aN
		en = aO
		goto U
	}
	eo = at
	ep = au
	eq = av
	er = aw
	es = ax
	et = ay
	eu = az
	ev = aA
	ew = aB
	ex = aC
	ey = aD
	ez = aE
	eA = aF
	eB = aG
	eC = aI
	eD = aJ
	eE = aK
	eF = aL
	eG = aM
	eH = d
	eI = aN
	eJ = aO
	goto d
g:
	Fn3747(m, dE)
	a = m.M
	r = 0
	at = r
	au = r
	av = r
	aw = dD
	ax = cx
	ay = 323
	az = r
	aA = r
	aB = r
	aC = r
	aD = r
	aE = r
	aF = r
	aG = r
	aH = c
	aI = r
	aJ = r
	aK = r
	aL = dF
	aM = r
	aN = r
	aO = r
	goto a
aY:
	D = 0
Z:
	if g3 != 0 {
		goto dg
	}
	vb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	vc = m.G22
	kW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if vb != vc {
		goto dh
	}
	if kW <= fc {
		goto l
	}
	vd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(vd+fc<<2)))
	kX = *(*int32)(unsafe.Add(a, uint32(g4)))
	if kX < 1073741824 {
		g6 = g4
		kZ = kX
		goto aZ
	}
	g7 = g4
a0:
	ve = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ve + 1
	K = g7
di:
	if D == 0 {
		goto aa
	}
	rN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < rN {
		goto aa
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = rO
	if rO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	yU = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[29])))
	yV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	rQ = *(*int32)(unsafe.Add(a, uint32(yV)+72))
	if rQ == 0 {
		goto dj
	}
	yW = m.T0[rQ].(func(*base.Module, int32, int32) int32)(m, K, rP)
	a = m.M
	L = yW
dk:
	iE = 0
	if L == iE {
		iI = iE
		goto ab
	}
	yY = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[31])))
	yZ = m.G5
	if dB != yZ {
		goto dl
	}
	y0 = m.G5
	if L != y0 {
		goto m
	}
	dC = 1
n:
	rT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < rT {
		goto a1
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = rU
	if rU != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a1:
	if dC == 0 {
		D = K
		goto Z
	}
	za = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if za <= iH {
		goto dm
	}
	rV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rV {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = rV + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iH + 1
	zb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(zb+iH<<2))) = K
	D = K
	goto Z
do:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	fa = 0
	fb = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if fb == fa {
		dD = fa
		dE = fa
		dF = fa
		goto g
	}
	g2 = 0
	va = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(va)+112))
	if kV == g2 {
		dD = fb
		dE = g2
		dF = g2
		goto g
	}
	O = fb
	g3 = kV
	goto aY
dp:
	kU = 0
	if B == kU {
		goto dq
	}
	b1 = B
	dI = 0
	goto e
i:
	kN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kN {
		goto a2
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kO
	if kO != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a2:
	if B == 0 {
		goto ac
	}
	kP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kP {
		goto ac
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kQ
	if kQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	cx = 0
	c = m.Env.PyList_New(m, cx)
	a = m.M
	if c == cx {
		dD = cx
		dE = cx
		dF = cx
		goto g
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u8 = m.G22
	if kR == u8 {
		goto dr
	}
	u9 = m.G16
	if kR != u9 {
		goto do
	}
dr:
	kS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kS {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kS + 1
ds:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kT
	O = l0
	g3 = kT
	goto aY
c8:
	kL = m.T0[gX].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if kL != 0 {
		w = kL
		goto da
	}
	kM = m.Env.PyErr_Occurred(m)
	a = m.M
	if kM == 0 {
		goto i
	}
	u5 = m.G37
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = Fn3794(m, kM, u6)
	a = m.M
	if u7 == 0 {
		goto dp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aU:
	*(*int32)(unsafe.Add(a, uint32(g0))) = kK + 1
	g1 = g0
	goto aV
c9:
	if kH <= e8 {
		goto i
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(N+16+e8<<2)))
	kJ = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < kJ {
		g1 = gZ
		goto aV
	}
	g0 = gZ
	kK = kJ
	goto aU
dq:
	e9 = 0
	i6 = e9
	i7 = kU
	i8 = 322
	i9 = e9
	ja = e9
	jb = e9
	goto aT
ab:
	dD = O
	dE = K
	dF = iI
	goto g
dt:
	iI = L
	goto ab
l:
	k2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < k2 {
		goto a3
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = k3
	if k3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a3:
	if D == 0 {
		goto ad
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < k4 {
		goto ad
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = k5
	if k5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	k6 = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[25])))
	g8 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[32])))
	vj = *(*int32)(unsafe.Add(a, uint32(g8)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, vi, g8, vj)
	a = m.M
	if cT == 0 {
		goto du
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < k7 {
		U = cT
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = k7 + 1
	U = cT
a4:
	la = 0
	g9 = m.Env.PySet_New(m, la)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g9
	if g9 != 0 {
		goto dv
	}
	P = 0
	jN = P
	jO = j
	jP = 325
	jQ = d
	jR = c
	jS = la
	jT = P
	jU = P
	jV = P
	jW = P
	jX = P
	jY = P
	jZ = P
	j0 = P
	j1 = P
	j2 = P
	j3 = U
	goto R
dg:
	k0 = m.T0[g3].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if k0 != 0 {
		K = k0
		goto di
	}
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 == 0 {
		goto l
	}
	vf = m.G37
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	vh = Fn3794(m, k1, vg)
	a = m.M
	if vh != 0 {
		goto dw
	}
	dD = O
	dE = D
	dF = 0
	goto g
aZ:
	*(*int32)(unsafe.Add(a, uint32(g6))) = kZ + 1
	g7 = g6
	goto a0
dh:
	if kW <= fc {
		goto l
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(O+16+fc<<2)))
	kY = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < kY {
		g7 = g5
		goto a0
	}
	g6 = g5
	kZ = kY
	goto aZ
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
a5:
	jA = j
	jB = 324
	jC = d
	jD = c
	goto T
du:
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 == 0 {
		goto dx
	}
	vk = m.G8
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	vm = m.Env.PyErr_GivenExceptionMatches(m, k8, vl)
	a = m.M
	if vm == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	k9 = Fn3773(m, g8)
	a = m.M
	if k9 == 0 {
		goto a5
	}
	U = k9
	goto a4
dv:
	vn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	vo = m.G32
	if vn == vo {
		goto dy
	}
	bz = 0
	lf = -2147483647
	lg = aV
	cy = U
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz
	vp = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[33])))
	if bA == 0 {
		lr = bz
		ls = cy
		goto dA
	}
	lh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lh {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = lh + 1
dB:
	e = m.Env.PyObject_Vectorcall(m, cy, lg, lf, bA)
	a = m.M
	if bz == 0 {
		goto ae
	}
	li = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < li {
		goto ae
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = lj
	if lj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ae:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lk = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < lk {
		goto a6
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = ll
	if ll != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	lm = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lm {
		goto a7
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ln
	if ln != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a7:
	lo = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lo {
		goto a8
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lp
	if lp != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
a8:
	if e != 0 {
		goto dC
	}
	lq = 0
	lr = lq
	ls = lq
dA:
	s = 0
	a9 = s
	ba = b
	bb = s
	bc = lr
	bd = s
	be = j
	bf = 324
	bg = d
	bh = c
	bi = s
	bj = s
	bk = s
	bl = s
	bm = s
	bn = s
	bo = s
	bp = s
	bq = s
	br = s
	bs = s
	bt = ls
	bu = s
	bv = s
	goto b
dy:
	ha = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(U)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < lb {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = lb + 1
dD:
	lc = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < lc {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = lc + 1
dE:
	ld = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ld {
		goto a9
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = le
	if le != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a9:
	bz = hb
	lf = 2
	lg = b + 64
	cy = ha
	goto dz
dC:
	lt = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[25])))
	hd = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[32])))
	vr = *(*int32)(unsafe.Add(a, uint32(hd)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, vq, hd, vr)
	a = m.M
	if cU == 0 {
		goto dF
	}
	lu = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lu {
		V = cU
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = lu + 1
	V = cU
ba:
	lx = 0
	he = m.Env.PySet_New(m, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = he
	if he != 0 {
		goto dG
	}
	t = 0
	eK = t
	eL = t
	eM = t
	eN = lx
	eO = j
	eP = 328
	eQ = d
	eR = c
	eS = e
	eT = t
	eU = t
	eV = t
	eW = t
	eX = t
	eY = t
	eZ = t
	e0 = t
	e1 = t
	e2 = t
	e3 = V
	e4 = t
	e5 = t
	e6 = t
	goto aK
bb:
	tn = j
	to = 327
	tp = d
	tq = c
	tr = e
	goto aN
dF:
	lv = m.Env.PyErr_Occurred(m)
	a = m.M
	if lv == 0 {
		goto dH
	}
	vs = m.G8
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = m.Env.PyErr_GivenExceptionMatches(m, lv, vt)
	a = m.M
	if vu == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	lw = Fn3773(m, hd)
	a = m.M
	if lw == 0 {
		goto bb
	}
	V = lw
	goto ba
dG:
	vv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	vw = m.G32
	if vv == vw {
		goto dI
	}
	lC = -2147483647
	lD = aV
	cz = V
	bB = 0
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = he
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	vx = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[33])))
	if bC == 0 {
		lO = cz
		lP = bB
		goto dK
	}
	lE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lE {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = lE + 1
dL:
	f = m.Env.PyObject_Vectorcall(m, cz, lD, lC, bC)
	a = m.M
	if bB == 0 {
		goto af
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < lF {
		goto af
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = lG
	if lG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
af:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lH = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < lH {
		goto bc
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = lI
	if lI != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	lJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lJ {
		goto bd
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = lK
	if lK != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bd:
	lL = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lL {
		goto be
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lM
	if lM != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
be:
	if f != 0 {
		goto dM
	}
	lN = 0
	lO = lN
	lP = lN
dK:
	E = 0
	sp = E
	sq = E
	sr = j
	ss = 327
	st = d
	su = c
	sv = e
	sw = E
	sx = E
	sy = E
	sz = E
	sA = E
	sB = E
	sC = E
	sD = E
	sE = E
	sF = E
	sG = lO
	sH = lP
	goto cV
dI:
	hf = *(*int32)(unsafe.Add(a, uint32(V)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ly = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < ly {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = ly + 1
dN:
	lz = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < lz {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = lz + 1
dO:
	lA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lA {
		goto bf
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lB
	if lB != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bf:
	lC = 2
	lD = b + 64
	cz = hf
	bB = hg
	goto dJ
dM:
	lQ = 0
	g = m.Env.PyList_New(m, lQ)
	a = m.M
	if g == 0 {
		jF = j
		jG = 330
		jH = d
		jI = c
		jJ = e
		jK = f
		jL = 0
		jM = lQ
		goto S
	}
	lR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vy = m.G22
	if lR == vy {
		goto dP
	}
	vz = m.G16
	if lR != vz {
		goto dQ
	}
dP:
	lS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lS {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lS + 1
dR:
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lT
	hi = lT
	Q = e
dS:
	aW = 0
dT:
	if hi != 0 {
		goto dU
	}
	vB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	vC = m.G22
	lX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if vB != vC {
		goto dV
	}
	if lX <= fe {
		goto o
	}
	vD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(vD+fe<<2)))
	lY = *(*int32)(unsafe.Add(a, uint32(hj)))
	if lY < 1073741824 {
		l2 = lY
		hl = hj
		goto bg
	}
	hm = hj
bh:
	vE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vE + 1
	aq = hm
dW:
	if aW == 0 {
		goto ag
	}
	qM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < qM {
		goto ag
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = qN
	if qN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	qO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = qO
	qP = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[25])))
	it = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[34])))
	yy = *(*int32)(unsafe.Add(a, uint32(it)+12))
	dz = m.Env.X_PyDict_GetItem_KnownHash(m, yx, it, yy)
	a = m.M
	if dz == qO {
		goto dX
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < qQ {
		J = dz
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = qQ + 1
	J = dz
bi:
	qT = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[25])))
	iu = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[35])))
	yD = *(*int32)(unsafe.Add(a, uint32(iu)+12))
	dA = m.Env.X_PyDict_GetItem_KnownHash(m, yC, iu, yD)
	a = m.M
	if dA == 0 {
		goto dY
	}
	qU = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < qU {
		ar = dA
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = qU + 1
	ar = dA
bj:
	yH = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	yI = m.G32
	if yH == yI {
		goto dZ
	}
	cN = ar
	q1 = -2147483648
	q2 = aV
	bV = 0
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	yJ = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[36])))
	if bW == 0 {
		rb = cN
		rc = bV
		goto d1
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < q3 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = q3 + 1
d2:
	bX = m.Env.PyObject_Vectorcall(m, cN, q2, q1, bW)
	a = m.M
	if bV == 0 {
		goto ah
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < q4 {
		goto ah
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = q5
	if q5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ah:
	q6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < q6 {
		goto bk
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = q7
	if q7 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bk:
	q8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < q8 {
		goto bl
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = q9
	if q9 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bl:
	if bX != 0 {
		goto d3
	}
	ra = 0
	rb = ra
	rc = ra
d1:
	rd = 0
	f1 = rb
	f2 = rd
	f3 = 332
	cP = aq
	f4 = J
	f5 = rd
	f6 = rc
ai:
	rL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < rL {
		goto bm
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = rM
	if rM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bm:
	ab = 0
	at = ab
	au = ab
	av = f1
	aw = f2
	ax = 0
	ay = f3
	az = c
	aA = e
	aB = f
	aC = ab
	aD = ab
	aE = ab
	aF = ab
	aG = ab
	aH = g
	aI = ab
	aJ = ab
	aK = Q
	aL = f4
	aM = f5
	aN = ab
	aO = f6
	goto a
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	lU = 336
	lV = 0
	fd = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if fd == 0 {
		W = 0
		dJ = W
		dK = W
		dL = lU
		dM = c
		dN = e
		dO = f
		dP = W
		dQ = W
		dR = W
		dS = W
		dT = W
		dU = g
		dV = W
		dW = W
		dX = W
		dY = d
		dZ = lV
		goto f
	}
	vA = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(vA)+112))
	if lW != 0 {
		hi = lW
		Q = fd
		goto dS
	}
	ac = 0
	dJ = ac
	dK = ac
	dL = lU
	dM = c
	dN = e
	dO = f
	dP = ac
	dQ = ac
	dR = ac
	dS = ac
	dT = ac
	dU = g
	dV = ac
	dW = ac
	dX = fd
	dY = d
	dZ = lV
	goto f
bn:
	rK = 0
	f1 = rK
	f2 = rG
	f3 = rH
	cP = aq
	f4 = rI
	f5 = rJ
	f6 = rK
	goto ai
aj:
	rG = iB
	rH = iC
	rI = iD
	rJ = 0
	goto bn
bo:
	rF = 0
	iB = rF
	iC = 331
	iD = rF
	goto aj
bp:
	iB = 0
	iC = 332
	iD = J
	goto aj
d4:
	iB = b0
	iC = 330
	iD = 0
	goto aj
h:
	Fn3747(m, dv)
	a = m.M
	ap = 0
	at = ap
	au = ap
	av = dr
	aw = ds
	ax = dt
	ay = du
	az = c
	aA = e
	aB = f
	aC = ap
	aD = ap
	aE = ap
	aF = ap
	aG = ap
	aH = k
	aI = ap
	aJ = ap
	aK = dw
	aL = dx
	aM = dy
	aN = g
	aO = l7
	goto a
bq:
	bU = 0
	dr = bU
	ds = bU
	dt = bU
	du = qL
	dv = bU
	dw = bU
	dx = bU
	dy = bU
	goto h
d5:
	l9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	vI = m.G22
	if l9 == vI {
		goto d6
	}
	vJ = m.G16
	if l9 != vJ {
		goto d7
	}
d6:
	ma = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ma {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ma + 1
d8:
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mb
	hn = mb
	F = f
d9:
	bE = 0
ea:
	if hn != 0 {
		goto eb
	}
	vL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	vM = m.G22
	me = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if vL != vM {
		goto ec
	}
	if me <= fg {
		goto p
	}
	vN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(vN+fg<<2)))
	mf = *(*int32)(unsafe.Add(a, uint32(ho)))
	if mf < 1073741824 {
		mh = mf
		hq = ho
		goto br
	}
	hr = ho
bs:
	vO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vO + 1
	a7 = hr
ed:
	if bE == 0 {
		goto ak
	}
	pP = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < pP {
		goto ak
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = pQ
	if pQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ak:
	pR = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[25])))
	ij = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[34])))
	yc = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, yb, ij, yc)
	a = m.M
	if do == 0 {
		goto ee
	}
	pS = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < pS {
		I = do
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = pS + 1
	I = do
bt:
	pV = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[25])))
	ik = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[35])))
	yh = *(*int32)(unsafe.Add(a, uint32(ik)+12))
	dp = m.Env.X_PyDict_GetItem_KnownHash(m, yg, ik, yh)
	a = m.M
	if dp == 0 {
		goto ef
	}
	pW = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < pW {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = pW + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dp
	a8 = dp
eh:
	yl = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ym = m.G32
	if yl == ym {
		goto ei
	}
	p4 = -2147483648
	p5 = aV
	dq = a8
	bO = 0
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	yn = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[36])))
	if bP == 0 {
		qe = bO
		goto ek
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < p6 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = p6 + 1
el:
	bQ = m.Env.PyObject_Vectorcall(m, dq, p5, p4, bP)
	a = m.M
	if bO == 0 {
		goto al
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < p7 {
		goto al
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = p8
	if p8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
al:
	p9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < p9 {
		goto bu
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qa
	if qa != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bu:
	qb = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < qb {
		goto bv
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = qc
	if qc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bv:
	qd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = qd
	if bQ != 0 {
		goto em
	}
	qe = qd
ek:
	qf = 0
	fT = qf
	fU = I
	fV = 340
	fW = qf
	fX = qe
am:
	dr = fT
	ds = 0
	dt = fU
	du = fV
	dv = a7
	dw = F
	dx = fW
	dy = fX
	goto h
en:
	l8 = 336
	cA = 0
	if aW != 0 {
		f1 = cA
		f2 = cA
		f3 = l8
		cP = aW
		f4 = cA
		f5 = cA
		f6 = cA
		goto ai
	}
	X = 0
	iN = X
	iO = X
	iP = cA
	iQ = l8
	iR = c
	iS = e
	iT = f
	iU = X
	iV = X
	iW = X
	iX = X
	iY = X
	iZ = g
	i0 = X
	i1 = X
	i2 = Q
	i3 = d
	i4 = X
	goto Y
o:
	l5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < l5 {
		goto bw
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = l6
	if l6 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bw:
	Fn3747(m, aW)
	a = m.M
	l7 = 0
	k = m.Env.PyList_New(m, l7)
	a = m.M
	if k != 0 {
		goto d5
	}
	qL = 338
	goto bq
dU:
	l3 = m.T0[hi].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if l3 != 0 {
		aq = l3
		goto dW
	}
	l4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l4 == 0 {
		goto o
	}
	vF = m.G37
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = Fn3794(m, l4, vG)
	a = m.M
	if vH == 0 {
		goto en
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bg:
	*(*int32)(unsafe.Add(a, uint32(hl))) = l2 + 1
	hm = hl
	goto bh
dV:
	if lX <= fe {
		goto o
	}
	hk = *(*int32)(unsafe.Add(a, uint32(Q+16+fe<<2)))
	lZ = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < lZ {
		hm = hk
		goto bh
	}
	l2 = lZ
	hl = hk
	goto bg
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	mc = 344
	ff = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ff == 0 {
		qL = mc
		goto bq
	}
	bD = 0
	vK = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	md = *(*int32)(unsafe.Add(a, uint32(vK)+112))
	if md == bD {
		dr = bD
		ds = bD
		dt = bD
		du = mc
		dv = bD
		dw = ff
		dx = bD
		dy = bD
		goto h
	}
	hn = md
	F = ff
	goto d9
bx:
	qK = 0
	fT = qH
	fU = qI
	fV = qJ
	fW = qK
	fX = qK
	goto am
by:
	qG = 0
	qH = qG
	qI = qG
	qJ = 339
	goto bx
eo:
	fS = 0
	dr = fS
	ds = bT
	dt = fS
	du = 338
	dv = a7
	dw = F
	dx = fS
	dy = fS
	goto h
p:
	mk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mk {
		goto bz
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ml
	if ml != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bz:
	Fn3747(m, bE)
	a = m.M
	i = m.Env.PyNumber_Add(m, g, k)
	a = m.M
	if i != 0 {
		goto ep
	}
	jF = j
	jG = 346
	jH = d
	jI = c
	jJ = e
	jK = f
	jL = g
	jM = k
	goto S
eb:
	mi = m.T0[hn].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if mi != 0 {
		a7 = mi
		goto ed
	}
	mj = m.Env.PyErr_Occurred(m)
	a = m.M
	if mj == 0 {
		goto p
	}
	vP = m.G37
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	vR = Fn3794(m, mj, vQ)
	a = m.M
	if vR != 0 {
		goto eq
	}
	cV = 0
	dr = cV
	ds = cV
	dt = cV
	du = 344
	dv = bE
	dw = F
	dx = cV
	dy = cV
	goto h
br:
	*(*int32)(unsafe.Add(a, uint32(hq))) = mh + 1
	hr = hq
	goto bs
ec:
	if me <= fg {
		goto p
	}
	hp = *(*int32)(unsafe.Add(a, uint32(F+16+fg<<2)))
	mg = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < mg {
		hr = hp
		goto bs
	}
	mh = mg
	hq = hp
	goto br
eq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
ep:
	bF = 0
	n = m.Env.PySet_New(m, bF)
	a = m.M
	if n == bF {
		dk = bF
		dl = bF
		dm = bF
		dn = bF
		goto q
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vS = m.G22
	if mm == vS {
		goto er
	}
	vT = m.G16
	if mm != vT {
		goto es
	}
er:
	mn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mn {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mn + 1
et:
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mo
	R = l0
	hs = mo
eu:
	ad = 0
an:
	if hs != 0 {
		goto ev
	}
	vV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	vW = m.G22
	mq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if vV != vW {
		goto ew
	}
	if mq <= fj {
		goto r
	}
	vX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(vX+fj<<2)))
	mr = *(*int32)(unsafe.Add(a, uint32(ht)))
	if mr < 1073741824 {
		mt = mr
		hv = ht
		goto bA
	}
	hw = ht
bB:
	vY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vY + 1
	a6 = hw
ex:
	if ad == 0 {
		goto ao
	}
	pE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pE {
		goto ao
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pF
	if pF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ao:
	x2 = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[37])))
	x3 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(x3)+72))
	if pH == 0 {
		goto ey
	}
	x4 = m.T0[pH].(func(*base.Module, int32, int32) int32)(m, a6, pG)
	a = m.M
	ao = x4
ez:
	pI = 0
	if ao != 0 {
		goto eA
	}
	ih = pI
	ii = 0
bC:
	dk = ih
	dl = ii
	dm = R
	dn = a6
q:
	Fn3747(m, dn)
	a = m.M
	aa = 0
	at = aa
	au = aa
	av = bF
	aw = dk
	ax = dl
	ay = 347
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = aa
	aF = aa
	aG = aa
	aH = n
	aI = aa
	aJ = aa
	aK = dm
	aL = aa
	aM = aa
	aN = g
	aO = aa
	goto a
es:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	cW = 0
	fh = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if fh == cW {
		dk = cW
		dl = cW
		dm = cW
		dn = cW
		goto q
	}
	fi = 0
	vU = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(vU)+112))
	if mp == fi {
		dk = fi
		dl = fi
		dm = fh
		dn = fi
		goto q
	}
	R = fh
	hs = mp
	goto eu
r:
	mx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < mx {
		goto bD
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = my
	if my != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bD:
	Fn3747(m, ad)
	a = m.M
	mz = 0
	o = m.Env.PySet_New(m, mz)
	a = m.M
	if o != 0 {
		goto eB
	}
	fk = 0
	fK = fk
	fL = fk
	fM = 348
	fN = fk
	fO = fk
ap:
	Fn3747(m, fO)
	a = m.M
	an = 0
	at = an
	au = an
	av = mz
	aw = fK
	ax = fL
	ay = fM
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = n
	aF = an
	aG = an
	aH = o
	aI = an
	aJ = an
	aK = fN
	aL = an
	aM = an
	aN = g
	aO = an
	goto a
ev:
	mu = m.T0[hs].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if mu != 0 {
		a6 = mu
		goto ex
	}
	mv = m.Env.PyErr_Occurred(m)
	a = m.M
	if mv == 0 {
		goto r
	}
	vZ = m.G37
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	v1 = Fn3794(m, mv, v0)
	a = m.M
	if v1 != 0 {
		goto eC
	}
	mw = 0
	dk = mw
	dl = mw
	dm = R
	dn = ad
	goto q
bA:
	*(*int32)(unsafe.Add(a, uint32(hv))) = mt + 1
	hw = hv
	goto bB
ew:
	if mq <= fj {
		goto r
	}
	hu = *(*int32)(unsafe.Add(a, uint32(R+16+fj<<2)))
	ms = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < ms {
		hw = hu
		goto bB
	}
	mt = ms
	hv = hu
	goto bA
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
eB:
	mA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mA {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = mA + 1
eD:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mB
	v2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if v2 < 1 {
		mU = mB
		goto bE
	}
	mC = 0
	hx = mC
	cX = mC
eE:
	v3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = *(*int32)(unsafe.Add(a, uint32(v3+hx<<2)))
	mD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mD {
		mE = hx
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = mD + 1
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	mE = v4
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mE + 1
	if cX == 0 {
		goto aq
	}
	mF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mF {
		goto aq
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = mG
	if mG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aq:
	v5 = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[37])))
	v6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(v6)+72))
	if mI == 0 {
		goto eG
	}
	v7 = m.T0[mI].(func(*base.Module, int32, int32) int32)(m, S, mH)
	a = m.M
	ae = v7
eH:
	hy = 0
	hz = 349
	if ae == hy {
		goto bF
	}
	v9 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[38])))
	wa = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(wa)+72))
	if mK == 0 {
		goto eI
	}
	wb = m.T0[mK].(func(*base.Module, int32, int32) int32)(m, ae, mJ)
	a = m.M
	aX = wb
eJ:
	if aX != 0 {
		goto eK
	}
	fK = hy
	fL = ae
	fM = hz
	fN = i
	fO = S
	goto ap
bF:
	fK = hy
	fL = 0
	fM = hz
	fN = i
	fO = S
	goto ap
bE:
	mV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mV {
		goto bG
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mW
	if mW != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bG:
	Fn3747(m, mU)
	a = m.M
	mX = 0
	l = m.Env.PyList_New(m, mX)
	a = m.M
	if l != 0 {
		goto eL
	}
	mY = 351
eM:
	fl = 0
	fF = fl
	fG = fl
	fH = mY
	fI = fl
	fJ = fl
ar:
	Fn3747(m, fJ)
	a = m.M
	a5 = 0
	at = a5
	au = a5
	av = mX
	aw = fF
	ax = fG
	ay = fH
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = n
	aF = o
	aG = a5
	aH = l
	aI = a5
	aJ = a5
	aK = fI
	aL = a5
	aM = a5
	aN = g
	aO = a5
	goto a
eN:
	mU = S
	goto bE
eG:
	v8 = m.Env.PyObject_GetAttr(m, S, mH)
	a = m.M
	ae = v8
	goto eH
eI:
	wc = m.Env.PyObject_GetAttr(m, ae, mJ)
	a = m.M
	aX = wc
	goto eJ
eK:
	mL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < mL {
		goto bH
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mM
	if mM != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bH:
	mN = m.Env.PySet_Contains(m, n, aX)
	a = m.M
	if -1 < mN {
		mQ = mN
		goto bI
	}
	mO = 0
	mP = Fn3905(m, n, aX)
	a = m.M
	if mO <= mP {
		mQ = mP
		goto bI
	}
	fK = aX
	fL = mO
	fM = hz
	fN = i
	fO = S
	goto ap
bI:
	mR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mR {
		goto bJ
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mS
	if mS != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bJ:
	if mQ != 0 {
		goto eO
	}
	wd = m.Env.PySet_Add(m, o, S)
	a = m.M
	if wd != 0 {
		goto bF
	}
eO:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	we = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if mT < we {
		hx = mT
		cX = S
		goto eE
	}
	goto eN
eP:
	cB = m.Env.PySequence_List(m, o)
	a = m.M
	if cB != 0 {
		goto eQ
	}
	hB = 0
	fF = hB
	fG = hB
	fH = hA
	fI = bG
	fJ = hB
	goto ar
eL:
	hA = 361
	bG = m.Env.PySequence_List(m, l0)
	a = m.M
	if bG != 0 {
		goto eP
	}
	mY = hA
	goto eM
eQ:
	G = m.Env.PyNumber_Add(m, bG, cB)
	a = m.M
	if G == 0 {
		mZ = 0
		fF = cB
		fG = mZ
		fH = hA
		fI = bG
		fJ = mZ
		goto ar
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < m0 {
		goto bK
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = m1
	if m1 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bK:
	m2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < m2 {
		goto bL
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = m3
	if m3 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bL:
	m4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < m4 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = m4 + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	m5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < m5 {
		goto bM
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = m6
	if m6 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bM:
	wf = m.G5
	wg = m.G34
	wh = m.G33
	m7 = base.B2i32(l1 == wh)
	wi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cC = 0
	fm = wi
eS:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	wj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if wj <= hC {
		goto eT
	}
	wk = *(*int32)(unsafe.Add(a, uint32(G)+12))
	z = *(*int32)(unsafe.Add(a, uint32(wk+hC<<2)))
	m8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < m8 {
		m9 = hC
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = m8 + 1
	wl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m9 = wl
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = m9 + 1
	if cC == 0 {
		goto as
	}
	na = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < na {
		goto as
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = nb
	if nb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
as:
	if m7|(base.B2i32(l1 == wg)|base.B2i32(l1 == wf)) != 0 {
		ne = m7
		goto bN
	}
	nc = 0
	nd = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if nc <= nd {
		ne = nd
		goto bN
	}
	fC = nc
	fD = 356
	fE = fm
at:
	dg = fC
	dh = fD
	di = 0
	dj = fE
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dj
	fF = G
	fG = dg
	fH = dh
	fI = di
	fJ = z
	goto ar
bO:
	pD = 0
	fC = pD
	fD = pC
	fE = pD
	goto at
bP:
	pC = 356
	goto bO
eV:
	dg = 0
	dh = 351
	di = Z
	dj = ig
	goto s
au:
	xS = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[39])))
	xT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(xT)+72))
	if pt == 0 {
		goto eW
	}
	xU = m.T0[pt].(func(*base.Module, int32, int32) int32)(m, z, ps)
	a = m.M
	am = xU
eX:
	pu = 359
	if am == 0 {
		fC = cL
		fD = pu
		fE = ic
		goto at
	}
	xW = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[40])))
	xX = *(*int32)(unsafe.Add(a, uint32(am)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(xX)+72))
	if pw == 0 {
		goto eY
	}
	xY = m.T0[pw].(func(*base.Module, int32, int32) int32)(m, am, pv)
	a = m.M
	fA = xY
eZ:
	if fA != 0 {
		goto e0
	}
	dg = cL
	dh = pu
	di = am
	dj = 0
	goto s
bQ:
	xO = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[29])))
	xP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(xP)+72))
	if pr == 0 {
		goto e1
	}
	xQ = m.T0[pr].(func(*base.Module, int32, int32) int32)(m, z, pq)
	a = m.M
	ib = xQ
e2:
	if ib != 0 {
		cL = ib
		ic = ia
		goto au
	}
	fC = 0
	fD = 355
	fE = ia
	goto at
bR:
	pm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < pm {
		goto bS
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = pn
	if pn != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bS:
	if pl != 0 {
		ia = 0
		goto bQ
	}
	po = 0
	xL = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[30])))
	pp = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < pp {
		cL = h9
		ic = po
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = pp + 1
	xM = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[30])))
	cL = xN
	ic = po
	goto au
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fm
	nx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nx {
		goto bT
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ny
	if ny != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bT:
	Fn3747(m, cC)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < nz {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = nz + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	wx = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[41])))
	if bH == 0 {
		nD = j
		goto e4
	}
	nA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nA {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = nA + 1
e5:
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[42])))
	u = m.Env.PyObject_VectorcallMethod(m, wz, b+64, int32(-2147483647), bH)
	a = m.M
	Fn3747(m, j)
	a = m.M
	nB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nB {
		goto bU
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = nC
	if nC != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bU:
	if u != 0 {
		goto e6
	}
	nD = 0
e4:
	ag = 0
	a9 = ag
	ba = b
	bb = ag
	bc = nD
	bd = ag
	be = j
	bf = 363
	bg = d
	bh = c
	bi = e
	bj = f
	bk = g
	bl = k
	bm = i
	bn = n
	bo = o
	bp = l
	bq = ag
	br = ag
	bs = ag
	bt = ag
	bu = ag
	bv = ag
	goto b
bN:
	if ne != 0 {
		ia = fm
		goto bQ
	}
	nf = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[25])))
	hD = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[43])))
	wn = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, wm, hD, wn)
	a = m.M
	if cY == 0 {
		goto e7
	}
	ng = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ng {
		af = cY
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ng + 1
	af = cY
bV:
	wr = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ws = m.G32
	if wr == ws {
		goto e8
	}
	cZ = af
	nn = -2147483647
	cD = 0
	no = aV
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD
	np = 0
	Y = Fn3766(m, cZ, no, nn, np)
	a = m.M
	if cD == np {
		goto av
	}
	nq = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nq {
		goto av
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = nr
	if nr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
av:
	ns = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ns {
		goto bW
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nt
	if nt != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bW:
	nu = 356
	if Y == 0 {
		pC = nu
		goto bO
	}
	wt = m.G33
	if Y == wt {
		goto bX
	}
	wu = m.G34
	if Y == wu {
		goto bX
	}
	wv = m.G5
	if Y != wv {
		goto fa
	}
bX:
	ww = m.G33
	pl = base.B2i32(Y == ww)
	goto bR
e7:
	nh = m.Env.PyErr_Occurred(m)
	a = m.M
	if nh == 0 {
		goto fb
	}
	wo = m.G8
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	wq = m.Env.PyErr_GivenExceptionMatches(m, nh, wp)
	a = m.M
	if wq == 0 {
		goto bP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fb:
	ni = Fn3773(m, hD)
	a = m.M
	if ni == 0 {
		goto bP
	}
	af = ni
	goto bV
e8:
	hE = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(af)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < nj {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = nj + 1
fc:
	nk = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < nk {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = nk + 1
fd:
	nl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nl {
		goto bY
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = nm
	if nm != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bY:
	cZ = hE
	nn = 2
	cD = hF
	no = b + 64
	goto e9
fa:
	nv = 0
	nw = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if nv <= nw {
		pl = nw
		goto bR
	}
	dg = nv
	dh = nu
	di = Y
	dj = 0
	goto s
e6:
	nE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	wA = m.G16
	if nE == wA {
		goto fe
	}
	wB = m.G22
	if nE != wB {
		goto ff
	}
	nF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if nF != 2 {
		c0 = nF
		goto bZ
	}
	nG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < nH {
		nI = nG
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = nH + 1
	wC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	nI = wC
fg:
	hG = *(*int32)(unsafe.Add(a, uint32(nI)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(hG)))
	if nJ <= 1073741823 {
		nQ = nJ
		hJ = hG
		nR = fn
		goto b0
	}
	c1 = hG
	c2 = fn
b1:
	nS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nS {
		q = c1
		p = c2
		goto t
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nT
	if nT == 0 {
		nZ = u
		n0 = c1
		n1 = c2
		goto b2
	}
	q = c1
	p = c2
t:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cE
	wN = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[44])))
	ah = Fn3760(m, wO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	hL = 364
	if ah == cE {
		h6 = cE
		goto aw
	}
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[45])))
	hM = Fn3760(m, wQ)
	a = m.M
	if hM == 0 {
		h6 = cE
		goto aw
	}
	aZ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aZ == 0 {
		pe = hM
		goto b3
	}
	wR = m.G15
	n2 = *(*int32)(unsafe.Add(a, uint32(wR)))
	if 1073741823 < n2 {
		goto fh
	}
	wS = m.G15
	*(*int32)(unsafe.Add(a, uint32(wS))) = n2 + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = hM
	wT = m.G15
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = wT
	wU = m.G23
	hN = Fn3768(m, wU, aZ)
	a = m.M
	if hN == 0 {
		o7 = aZ
		goto b4
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < n3 {
		goto b5
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n4
	if n4 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
b5:
	a0 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a0 == 0 {
		pe = hN
		goto b3
	}
	wV = m.G15
	n5 = *(*int32)(unsafe.Add(a, uint32(wV)))
	if 1073741823 < n5 {
		goto fi
	}
	wW = m.G15
	*(*int32)(unsafe.Add(a, uint32(wW))) = n5 + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = hN
	wX = m.G15
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = wX
	wY = m.G23
	c4 = Fn3768(m, wY, a0)
	a = m.M
	if c4 == 0 {
		o7 = a0
		goto b4
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < n6 {
		goto b6
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = n7
	if n7 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
b6:
	wZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	w0 = m.G32
	if wZ == w0 {
		goto fj
	}
	fp = -2147483646
	bJ = ah
	c6 = 0
	fq = aV
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c4
	bK = Fn3766(m, bJ, fq, fp, 0)
	a = m.M
	Fn3747(m, c6)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < oc {
		goto b7
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = od
	if od != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
b7:
	oe = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oe {
		goto b8
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = of
	if of != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
b8:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hQ
	if bK == hQ {
		h6 = hQ
		goto aw
	}
	w1 = m.G5
	if bK != w1 {
		goto fk
	}
	og = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = og + 22052
	w2 = m.G4
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = m.Env.PyErr_Format(m, w3, og+98657, b)
	a = m.M
	w5 = m.G5
	sM = w5
	sN = j
	sO = 364
	sP = d
	sQ = c
	sR = e
	sS = f
	sT = g
	sU = k
	sV = i
	sW = n
	sX = o
	sY = l
	sZ = p
	s0 = q
	s1 = 0
	goto aQ
ay:
	fz = 0
	dJ = fz
	dK = fz
	dL = h7
	dM = c
	dN = e
	dO = f
	dP = k
	dQ = i
	dR = n
	dS = o
	dT = l
	dU = u
	dV = fz
	dW = h8
	dX = fz
	dY = d
	dZ = g
	goto f
b9:
	pg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pg {
		goto ca
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ph
	if ph != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ca:
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = pi
	xH = Fn3897(m)
	a = m.M
	if xH != 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pf
	pj = m.G1
	if bI != 0 {
		goto fm
	}
	pk = 26280
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pj + pk
	xI = m.G39
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	xK = m.Env.PyErr_Format(m, xJ, pj+49410, b+48)
	a = m.M
fl:
	fy = 0
	r7 = fy
	r8 = fy
	r9 = j
	sa = 363
	sb = d
	sc = c
	sd = e
	se = f
	sf = g
	sg = k
	sh = i
	si = n
	sj = o
	sk = l
	sl = pi
	sm = fy
	sn = fy
	so = bI
	goto cU
b2:
	m.Env.X_Py_Dealloc(m, nZ)
	a = m.M
	q = n0
	p = n1
	goto t
fo:
	nU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nU {
		goto cb
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nV
	if nV != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cb:
	wK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(wK)+112))
	bI = m.T0[hK].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if bI != 0 {
		goto fp
	}
	pf = 0
	goto b9
cc:
	h7 = 363
	h8 = 0
	goto ay
ff:
	H = m.Env.PyObject_GetIter(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	if H != 0 {
		goto fo
	}
	goto cc
b0:
	*(*int32)(unsafe.Add(a, uint32(hJ))) = nQ + 1
	c1 = hJ
	c2 = nR
	goto b1
fq:
	fo = *(*int32)(unsafe.Add(a, uint32(u)+16))
	nO = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < nO {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = nO + 1
fr:
	hI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	nP = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741824 <= nP {
		c1 = hI
		c2 = fo
		goto b1
	}
	nQ = nP
	hJ = hI
	nR = fo
	goto b0
bZ:
	if c0 < 3 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	wD = m.G1
	wE = m.G39
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	wG = m.Env.PyErr_Format(m, wF, wD+98481, b+16)
	a = m.M
	goto cc
fe:
	nK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if nK == 2 {
		goto fq
	}
	c0 = nK
	goto bZ
fs:
	hH = 0
	nL = 363
	if c0 < hH {
		h7 = nL
		h8 = hH
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c0
	nM = m.G1
	if c0 == 1 {
		goto ft
	}
	nN = 26280
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nM + nN
	wH = m.G39
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	wJ = m.Env.PyErr_Format(m, wI, nM+49410, b+32)
	a = m.M
	h7 = nL
	h8 = hH
	goto ay
ft:
	nN = 99017
	goto fu
fp:
	c3 = m.T0[hK].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if c3 == 0 {
		pf = 1
		goto b9
	}
	nW = 0
	wL = m.T0[hK].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	wM = Fn3900(m, wL)
	a = m.M
	if !(nW <= wM) {
		aY = 0
		eK = aY
		eL = aY
		eM = c3
		eN = nW
		eO = j
		eP = 363
		eQ = d
		eR = c
		eS = e
		eT = f
		eU = g
		eV = k
		eW = i
		eX = n
		eY = o
		eZ = l
		e0 = aY
		e1 = aY
		e2 = aY
		e3 = bI
		e4 = aY
		e5 = aY
		e6 = aY
		goto aK
	}
	nX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nX {
		q = c3
		p = bI
		goto t
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nY
	if nY != 0 {
		q = c3
		p = bI
		goto t
	}
	nZ = H
	n0 = c3
	n1 = bI
	goto b2
aw:
	ts = j
	tt = hL
	tu = d
	tv = c
	tw = e
	tx = f
	ty = g
	tz = k
	tA = i
	tB = n
	tC = o
	tD = l
	tE = p
	tF = q
	tG = h6
	goto aM
b3:
	df = 0
	b3 = df
	bw = b
	aQ = df
	aR = pe
	b4 = j
	cQ = hL
	b5 = d
	b6 = c
	b7 = e
	b8 = f
	b9 = g
	ca = k
	cb = i
	cc = n
	cd = o
	ce = l
	cf = p
	cg = q
	ch = cE
	aS = df
	aT = df
	aU = df
	goto c
cd:
	tJ = o9
	tK = j
	tL = pa
	tM = d
	tN = c
	tO = e
	tP = f
	tQ = g
	tR = k
	tS = i
	tT = n
	tU = o
	tV = l
	tW = p
	tX = q
	tY = pb
	tZ = pc
	t0 = 0
	t1 = pd
	goto aL
b4:
	o8 = 0
	o9 = o8
	pa = hL
	pb = cE
	pc = o8
	pd = o7
	goto cd
fj:
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	n8 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < n8 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = n8 + 1
fv:
	n9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < n9 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = n9 + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cF
	hO = 3
	hP = b + 64
	oa = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oa {
		fp = hO
		bJ = cF
		c6 = c5
		fq = hP
		goto ax
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ob
	if ob != 0 {
		fp = hO
		bJ = cF
		c6 = c5
		fq = hP
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	fp = hO
	bJ = cF
	c6 = c5
	fq = hP
	goto ax
fk:
	oh = 0
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[46])))
	ai = Fn3896(m, bK, oh, w7, b+84, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	if ai == 0 {
		cG = 0
		a9 = cG
		ba = b
		bb = cG
		bc = bK
		bd = oh
		be = j
		bf = 364
		bg = d
		bh = c
		bi = e
		bj = f
		bk = g
		bl = k
		bm = i
		bn = n
		bo = o
		bp = l
		bq = p
		br = q
		bs = cG
		bt = cG
		bu = cG
		bv = cG
		goto b
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < oi {
		goto ce
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = oj
	if oj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ce:
	fr = 0
	Fn3747(m, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fr
	ok = fr
	a1 = fr
fx:
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bL = ok
fy:
	xa = Fn3894(m, ai, w9, b+88, 0, b+92, w8)
	a = m.M
	switch xa + 1 {
	case 0:
		goto fz
	case 1:
		goto fA
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3747(m, bL)
	a = m.M
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
	xb = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[47])))
	ol = m.Env.PySequence_Contains(m, aj, xc)
	a = m.M
	if c7 <= ol {
		goto fB
	}
	dd = c7
	de = 365
u:
	o2 = 0
	o3 = o2
	o4 = dd
	o5 = de
	o6 = o2
fC:
	fx = 0
	at = a1
	au = aj
	av = o3
	aw = fx
	ax = o4
	ay = o5
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = n
	aF = o
	aG = l
	aH = ai
	aI = q
	aJ = p
	aK = fx
	aL = fx
	aM = fx
	aN = g
	aO = o6
	goto a
az:
	jN = a1
	jO = j
	jP = h4
	jQ = d
	jR = c
	jS = e
	jT = f
	jU = g
	jV = k
	jW = i
	jX = n
	jY = o
	jZ = l
	j0 = p
	j1 = q
	j2 = bL
	j3 = h5
	goto R
cf:
	s3 = a1
	s4 = o1
	s5 = j
	s6 = 373
	s7 = d
	s8 = c
	s9 = e
	ta = f
	tb = g
	tc = k
	td = i
	te = n
	tf = o
	tg = l
	th = p
	ti = q
	tj = bL
	tk = 0
	goto aP
cg:
	dJ = a1
	dK = bL
	dL = oZ
	dM = c
	dN = e
	dO = f
	dP = k
	dQ = i
	dR = n
	dS = o
	dT = l
	dU = o0
	dV = q
	dW = p
	dX = 0
	dY = d
	dZ = g
	goto f
fz:
	oZ = 364
	o0 = ai
	goto cg
fA:
	oE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < oE {
		goto ch
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oF
	if oF != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ch:
	xs = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[44])))
	al = Fn3760(m, xt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	oG = 373
	hW = 0
	if al == hW {
		h4 = oG
		h5 = hW
		goto az
	}
	xu = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[45])))
	hX = Fn3760(m, xv)
	a = m.M
	if hX == 0 {
		h4 = oG
		h5 = hW
		goto az
	}
	a3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a3 == 0 {
		o1 = hX
		goto cf
	}
	xw = m.G15
	oH = *(*int32)(unsafe.Add(a, uint32(xw)))
	if 1073741823 < oH {
		goto fD
	}
	xx = m.G15
	*(*int32)(unsafe.Add(a, uint32(xx))) = oH + 1
fD:
	*(*int32)(unsafe.Add(a, uint32(a3)+20)) = hX
	xy = m.G15
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = xy
	xz = m.G23
	hY = Fn3768(m, xz, a3)
	a = m.M
	if hY != 0 {
		goto fE
	}
	oM = 373
	oN = a3
fF:
	o9 = a1
	pa = oM
	pb = bL
	pc = 0
	pd = oN
	goto cd
fG:
	cJ = 0
	at = ft
	au = aj
	av = cJ
	aw = cJ
	ax = hV
	ay = 367
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = n
	aF = o
	aG = l
	aH = ai
	aI = q
	aJ = p
	aK = cJ
	aL = cJ
	aM = cJ
	aN = g
	aO = cJ
	goto a
fH:
	c8 = 366
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[44])))
	ak = Fn3760(m, xe)
	a = m.M
	if ak == 0 {
		dd = c7
		de = c8
		goto u
	}
	om = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	xf = m.G23
	xg = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[47])))
	if om == xf {
		goto fI
	}
	xh = m.G18
	if om != xh {
		goto fJ
	}
fI:
	xi = Fn3883(m, aj, on)
	a = m.M
	cH = xi
fK:
	if cH != 0 {
		goto fL
	}
	o3 = 0
	o4 = c7
	o5 = c8
	o6 = ak
	goto fC
fB:
	if ol != 1 {
		bL = aj
		goto fy
	}
	goto fH
fJ:
	xj = m.Env.PyObject_GetItem(m, aj, on)
	a = m.M
	cH = xj
	goto fK
fL:
	xk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	xl = m.G32
	if xk == xl {
		goto fM
	}
	os = -2147483646
	hT = 0
	ot = aV
	c9 = ak
fN:
	xm = m.G15
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	a2 = Fn3766(m, c9, ot, os, 0)
	a = m.M
	Fn3747(m, hT)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ou {
		goto ci
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ov
	if ov != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
ci:
	ow = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ow {
		goto cj
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ox
	if ox != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
cj:
	hU = 0
	if a2 == hU {
		dd = hU
		de = c8
		goto u
	}
	oy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oy {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = oy + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	oz = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xn
	xo = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[49])))
	cI = m.Env.PyObject_VectorcallMethod(m, xo, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cI
	Fn3747(m, a2)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oA {
		goto ck
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oB
	if oB != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ck:
	if cI == 0 {
		dd = hU
		de = c8
		goto u
	}
	fs = 0
	ft = Fn3868(m, cI, fs, fs)
	a = m.M
	if ft == fs {
		dd = fs
		de = c8
		goto u
	}
	oC = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oC {
		goto cl
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = oD
	if oD != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cl:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hV
	Fn3747(m, a1)
	a = m.M
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[47])))
	xr = m.Env.PyObject_SetItem(m, aj, xq, ft)
	a = m.M
	if hV <= xr {
		ok = aj
		a1 = ft
		goto fx
	}
	goto fG
fM:
	hR = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	oo = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < oo {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = oo + 1
fP:
	op = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < op {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = op + 1
fQ:
	oq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < oq {
		goto cm
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = or
	if or != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cm:
	os = 3
	hT = hS
	ot = b + 64
	c9 = hR
	goto fN
fR:
	oO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oO {
		goto cn
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oP
	if oP != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cn:
	xE = *(*int32)(unsafe.Add(a, uint32(al)+4))
	xF = m.G32
	if xE == xF {
		goto fS
	}
	fu = -2147483646
	bM = al
	dc = 0
	fv = aV
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	h1 = Fn3766(m, bM, fv, fu, 0)
	a = m.M
	Fn3747(m, dc)
	a = m.M
	oU = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < oU {
		goto co
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = oV
	if oV != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
co:
	oW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oW {
		goto cp
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oX
	if oX != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cp:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h2
	if h1 == h2 {
		h4 = oL
		h5 = h2
		goto az
	}
	h3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h3
	if h3 != 0 {
		goto fT
	}
	oZ = 373
	o0 = h1
	goto cg
fE:
	oI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < oI {
		goto cq
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = oJ
	if oJ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cq:
	a4 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a4 == 0 {
		o1 = hY
		goto cf
	}
	xA = m.G15
	oK = *(*int32)(unsafe.Add(a, uint32(xA)))
	if 1073741823 < oK {
		goto fU
	}
	xB = m.G15
	*(*int32)(unsafe.Add(a, uint32(xB))) = oK + 1
fU:
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = hY
	xC = m.G15
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = xC
	oL = 373
	xD = m.G23
	da = Fn3768(m, xD, a4)
	a = m.M
	if da != 0 {
		goto fR
	}
	oM = oL
	oN = a4
	goto fF
fS:
	cK = *(*int32)(unsafe.Add(a, uint32(al)+8))
	db = *(*int32)(unsafe.Add(a, uint32(al)+12))
	oQ = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < oQ {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = oQ + 1
fV:
	oR = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < oR {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = oR + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	hZ = 3
	h0 = b + 64
	oS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oS {
		fu = hZ
		bM = cK
		dc = db
		fv = h0
		goto aA
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oT
	if oT != 0 {
		fu = hZ
		bM = cK
		dc = db
		fv = h0
		goto aA
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	fu = hZ
	bM = cK
	dc = db
	fv = h0
	goto aA
fT:
	oY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < oY {
		fw = h3
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = oY + 1
	xG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fw = xG
fX:
	*(*int32)(unsafe.Add(a, uint32(fw)+20)) = h1
	*(*int32)(unsafe.Add(a, uint32(fw)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gy = a1
	gz = b
	gA = fw
	gB = j
	gC = d
	gD = c
	gE = e
	gF = f
	gG = g
	gH = k
	gI = i
	gJ = n
	gK = o
	gL = l
	gM = p
	gN = q
	gO = bL
	goto cY
fm:
	pk = 99017
	goto fn
e1:
	xR = m.Env.PyObject_GetAttr(m, z, pq)
	a = m.M
	ib = xR
	goto e2
eW:
	xV = m.Env.PyObject_GetAttr(m, z, ps)
	a = m.M
	am = xV
	goto eX
eY:
	xZ = m.Env.PyObject_GetAttr(m, am, pv)
	a = m.M
	fA = xZ
	goto eZ
e0:
	px = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < px {
		goto cr
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = py
	if py != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cr:
	Z = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Z == 0 {
		dg = cL
		dh = 353
		di = 0
		dj = fA
		goto s
	}
	pz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pz {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = pz + 1
fY:
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = fA
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = cL
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = z
	x0 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	id = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if x0 <= id {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = id + 1
	x1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(x1+id<<2))) = Z
	fB = 0
aB:
	ig = 0
	if fB == ig {
		cC = z
		fm = ig
		goto eS
	}
	goto eV
fZ:
	ie = m.Env.PyList_Append(m, l, Z)
	a = m.M
	pA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < pA {
		fB = ie
		goto aB
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = pB
	if pB != 0 {
		fB = ie
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	fB = ie
	goto aB
ey:
	x5 = m.Env.PyObject_GetAttr(m, a6, pG)
	a = m.M
	ao = x5
	goto ez
f0:
	pN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < pN {
		ad = a6
		goto an
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = pO
	if pO != 0 {
		ad = a6
		goto an
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	ad = a6
	goto an
eA:
	x6 = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[38])))
	x7 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(x7)+72))
	if pK == 0 {
		goto f1
	}
	x8 = m.T0[pK].(func(*base.Module, int32, int32) int32)(m, ao, pJ)
	a = m.M
	bN = x8
f2:
	if bN != 0 {
		goto f3
	}
	ih = ao
	ii = 0
	goto bC
f1:
	x9 = m.Env.PyObject_GetAttr(m, ao, pJ)
	a = m.M
	bN = x9
	goto f2
f3:
	pL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pL {
		goto cs
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pM
	if pM != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cs:
	ya = m.Env.PySet_Add(m, n, bN)
	a = m.M
	if ya == 0 {
		goto f0
	}
	ih = pI
	ii = bN
	goto bC
ee:
	pT = m.Env.PyErr_Occurred(m)
	a = m.M
	if pT == 0 {
		goto f4
	}
	yd = m.G8
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	yf = m.Env.PyErr_GivenExceptionMatches(m, pT, ye)
	a = m.M
	if yf == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f4:
	pU = Fn3773(m, ij)
	a = m.M
	if pU == 0 {
		goto by
	}
	I = pU
	goto bt
ef:
	pX = m.Env.PyErr_Occurred(m)
	a = m.M
	if pX == 0 {
		goto ct
	}
	yi = m.G8
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	yk = m.Env.PyErr_GivenExceptionMatches(m, pX, yj)
	a = m.M
	if yk != 0 {
		goto f5
	}
	pY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = pY
	pZ = pY
f6:
	qH = pZ
	qI = I
	qJ = 340
	goto bx
ct:
	il = Fn3773(m, ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = il
	if il != 0 {
		a8 = il
		goto eh
	}
	pZ = 0
	goto f6
f5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ct
ei:
	fP = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	im = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	p0 = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < p0 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = p0 + 1
f7:
	p1 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < p1 {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = p1 + 1
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fP
	p2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < p2 {
		goto cu
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = p3
	if p3 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cu:
	p4 = 1
	p5 = b + 64
	dq = fP
	bO = im
	goto ej
em:
	yo = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[50])))
	yp = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(yp)+72))
	if qh == 0 {
		goto f9
	}
	yq = m.T0[qh].(func(*base.Module, int32, int32) int32)(m, a7, qg)
	a = m.M
	fQ = yq
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fQ
	if fQ != 0 {
		goto gb
	}
	qi = 0
	fT = bQ
	fU = I
	fV = 341
	fW = qi
	fX = qi
	goto am
f9:
	yr = m.Env.PyObject_GetAttr(m, a7, qg)
	a = m.M
	fQ = yr
	goto ga
gb:
	ys = *(*int32)(unsafe.Add(a, uint32(I)+4))
	yt = m.G32
	if ys == yt {
		goto gc
	}
	cM = I
	qn = kG
	qo = -2147483648
	bR = 0
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	qp = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = yu
	bS = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[51])))
	if bS == 0 {
		qB = bQ
		qC = cM
		qD = bR
		goto ge
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qq {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = qq + 1
gf:
	bT = m.Env.PyObject_Vectorcall(m, cM, qn, qo, bS)
	a = m.M
	if bR == 0 {
		goto aC
	}
	qr = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qr {
		goto aC
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qs
	if qs != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aC:
	qt = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qt {
		goto cv
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qu
	if qu != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cv:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+92))
	qv = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < qv {
		goto cw
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = qw
	if qw != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	qx = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qx {
		goto cx
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = qy
	if qy != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cx:
	qz = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < qz {
		goto cy
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = qA
	if qA != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cy:
	if bT != 0 {
		goto gg
	}
	iq = 0
	qB = iq
	qC = iq
	qD = iq
ge:
	fT = qB
	fU = qC
	fV = 339
	fW = qD
	fX = 0
	goto am
gc:
	in = *(*int32)(unsafe.Add(a, uint32(I)+8))
	io = *(*int32)(unsafe.Add(a, uint32(I)+12))
	qj = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < qj {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = qj + 1
gh:
	qk = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < qk {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = qk + 1
gi:
	ql = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ql {
		goto cz
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = qm
	if qm != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cz:
	cM = in
	qn = b + 64
	qo = 1
	bR = io
	goto gd
gg:
	yv = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if yv <= ir {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ir + 1
	yw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(yw+ir<<2))) = bT
	fR = 0
aD:
	if fR == 0 {
		bE = a7
		goto ea
	}
	goto eo
gj:
	is = m.Env.PyList_Append(m, k, bT)
	a = m.M
	qE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qE {
		fR = is
		goto aD
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = qF
	if qF != 0 {
		fR = is
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	fR = is
	goto aD
dX:
	qR = m.Env.PyErr_Occurred(m)
	a = m.M
	if qR == 0 {
		goto gk
	}
	yz = m.G8
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = m.Env.PyErr_GivenExceptionMatches(m, qR, yA)
	a = m.M
	if yB == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gk:
	qS = Fn3773(m, it)
	a = m.M
	if qS == 0 {
		goto bo
	}
	J = qS
	goto bi
dY:
	qV = m.Env.PyErr_Occurred(m)
	a = m.M
	if qV == 0 {
		goto gl
	}
	yE = m.G8
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = m.Env.PyErr_GivenExceptionMatches(m, qV, yF)
	a = m.M
	if yG == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gl:
	qW = Fn3773(m, iu)
	a = m.M
	if qW == 0 {
		goto bp
	}
	ar = qW
	goto bj
dZ:
	iv = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	qX = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < qX {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = qX + 1
gm:
	qY = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < qY {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = qY + 1
gn:
	qZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qZ {
		goto cA
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = q0
	if q0 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cA:
	cN = iv
	q1 = 1
	q2 = b + 64
	bV = iw
	goto d0
d3:
	yK = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[50])))
	yL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(yL)+72))
	if rf == 0 {
		goto gp
	}
	yM = m.T0[rf].(func(*base.Module, int32, int32) int32)(m, aq, re)
	a = m.M
	bY = yM
gq:
	rg = 0
	if bY != 0 {
		goto gr
	}
	rG = rg
	rH = 333
	rI = J
	rJ = bX
	goto bn
gp:
	yN = m.Env.PyObject_GetAttr(m, aq, re)
	a = m.M
	bY = yN
	goto gq
gr:
	yO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	yP = m.G32
	if yO == yP {
		goto gs
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	rl = yQ
	rm = kG
	cO = J
	rn = -2147483648
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rl
	ro = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = yR
	bZ = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[51])))
	if bZ == 0 {
		rA = bY
		rB = cO
		rC = bX
		goto gu
	}
	rp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rp {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = rp + 1
gv:
	b0 = m.Env.PyObject_Vectorcall(m, cO, rm, rn, bZ)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fZ == 0 {
		goto aE
	}
	rq = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < rq {
		goto aE
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = rr
	if rr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	rs = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < rs {
		goto cB
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = rt
	if rt != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cB:
	ru = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ru {
		goto cC
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = rv
	if rv != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cC:
	rw = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rw {
		goto cD
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = rx
	if rx != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cD:
	ry = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ry {
		goto cE
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = rz
	if rz != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cE:
	if b0 != 0 {
		goto gw
	}
	iy = 0
	rA = iy
	rB = iy
	rC = iy
gu:
	f1 = rA
	f2 = rg
	f3 = 331
	cP = aq
	f4 = rB
	f5 = rC
	f6 = 0
	goto ai
gs:
	fY = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fY
	ix = *(*int32)(unsafe.Add(a, uint32(J)+8))
	rh = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < rh {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = rh + 1
gx:
	ri = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < ri {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = ri + 1
gy:
	rj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < rj {
		goto cF
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = rk
	if rk != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cF:
	rl = fY
	rm = b + 64
	cO = ix
	rn = 1
	goto gt
gw:
	yS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	iz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if yS <= iz {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = iz + 1
	yT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(yT+iz<<2))) = b0
	f0 = 0
aF:
	if f0 == 0 {
		aW = aq
		goto dT
	}
	goto d4
gz:
	iA = m.Env.PyList_Append(m, g, b0)
	a = m.M
	rD = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < rD {
		f0 = iA
		goto aF
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = rE
	if rE != 0 {
		f0 = iA
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	f0 = iA
	goto aF
dj:
	yX = m.Env.PyObject_GetAttr(m, K, rP)
	a = m.M
	L = yX
	goto dk
cG:
	goto dt
gA:
	y9 = m.Env.PyUnicode_Equal(m, L, dB)
	a = m.M
	dC = base.B2i32(y9 != 0)
	goto n
m:
	as = m.Env.PyObject_RichCompare(m, L, dB, int32(2))
	a = m.M
	if as == 0 {
		goto cG
	}
	y4 = m.G33
	if as == y4 {
		goto cH
	}
	y5 = m.G34
	if as == y5 {
		goto cH
	}
	y6 = m.G5
	if as != y6 {
		goto gB
	}
cH:
	y7 = m.G33
	iG = base.B2i32(as == y7)
gC:
	rR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < rR {
		goto cI
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = rS
	if rS != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cI:
	if iG < 0 {
		goto cG
	}
	dC = iG
	goto n
dl:
	iF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	y1 = m.G12
	if iF == y1 {
		goto m
	}
	y2 = m.G11
	if iF != y2 {
		goto gD
	}
	if L != dB {
		goto m
	}
	dC = 1
	goto n
gD:
	y3 = m.G15
	if iF != y3 {
		goto m
	}
	if L != dB {
		goto gA
	}
	dC = 1
	goto n
gB:
	y8 = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	iG = y8
	goto gC
dm:
	zc = m.Env.PyList_Append(m, c, K)
	a = m.M
	if zc == 0 {
		D = K
		goto Z
	}
	iI = iE
	goto ab
db:
	zg = m.Env.PyObject_GetAttr(m, w, rY)
	a = m.M
	C = zg
	goto dc
gE:
	zs = m.Env.PyUnicode_Equal(m, C, dG)
	a = m.M
	dH = base.B2i32(zs != 0)
	goto k
j:
	aP = m.Env.PyObject_RichCompare(m, C, dG, int32(2))
	a = m.M
	if aP != 0 {
		goto gF
	}
	b1 = w
	dI = C
	goto e
dd:
	iK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	zk = m.G12
	if iK == zk {
		goto j
	}
	zl = m.G11
	if iK != zl {
		goto gG
	}
	if C != dG {
		goto j
	}
	dH = 1
	goto k
gG:
	zm = m.G15
	if iK != zm {
		goto j
	}
	if C != dG {
		goto gE
	}
	dH = 1
	goto k
gF:
	zn = m.G33
	if aP == zn {
		goto cJ
	}
	zo = m.G34
	if aP == zo {
		goto cJ
	}
	zp = m.G5
	if aP != zp {
		goto gH
	}
cJ:
	zq = m.G33
	iL = base.B2i32(aP == zq)
gI:
	r0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < r0 {
		goto cK
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = r1
	if r1 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cK:
	if 0 <= iL {
		dH = iL
		goto k
	}
	b1 = w
	dI = C
	goto e
gH:
	zr = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	iL = zr
	goto gI
de:
	zv = m.Env.PyList_Append(m, d, w)
	a = m.M
	if zv == 0 {
		B = w
		goto W
	}
	goto aX
	goto aX
}
func Fn5236(m *base.Module, l0 int32) int32 {
	a := m.M
	var oh, b, oi, et, oj, ok, ol, eu, ev, cO, dg, ew, ex, ey, ez, eA int32
	var eB, dh, om, on, oo, op, di, eC, dj, eD, oq, eE, dk, or, eF, os int32
	var eG, eH, eI, eJ, eK, eL, eM, dl, aG, b2, eN, eO, dm, ot, ou, bF int32
	var cP, bu, ov, ow, eP, eQ, ox, eR, eS, dn, b3, oy, oz, do, cQ, dp int32
	var dq, cR, cS, dr, cT, ds, dt, oA, oB, eT, eU, cU, oC, cV, eV, eW int32
	var oD, eX, eY, oE, be, eZ, oF, e0, oG, e1, oH, e2, oI, e3, oJ, e4 int32
	var oK, e5, oL, e6, e7, e8, du, oM, oN, oO, e9, oP, fa, b4, fb, fc int32
	var fd, fe, oQ, oR, ff, oS, oT, oU, oV, dv, oW, oX, oY, oZ, dw, o0 int32
	var o1, fg, o2, o3, o4, o5, o6, o7, dx, o8, o9, pa, aW, fh, fi, cW int32
	var fj, bG, fk, pb, pc, pd, fl, fm, bH, fn, pe, pf, pg, fo, fp, fq int32
	var fr, dy, ph, pi, aH, dz, fs, ft, bI, fu, bJ, fv, pj, pk, pl, fw int32
	var fx, bK, fy, pm, pn, po, fz, fA, bL, fB, pp, pq, pr, fC, fD, fE int32
	var fF, fG, ps, dA, pt, bv, fH, pu, fI, bM, fJ, pv, pw, px, fK, fL int32
	var fM, fN, dB, py, pz, pA, aX, fO, fP, cX, fQ, bN, fR, pB, pC, pD int32
	var fS, fT, bO, fU, pE, pF, pG, fV, fW, fX, fY, fZ, pH, f0, pI, bw int32
	var f1, pJ, pK, bP, f2, f3, pL, pM, pN, f4, f5, f6, f7, f8, pO, dC int32
	var pP, bx, f9, pQ, pR, bQ, ga, gb, pS, pT, pU, gc, gd, ge, gf, pV int32
	var pW, bR, dD, gg, aa, gh, gi, gj, T, cY, gk, gl, W, gm, aO, pX int32
	var pY, pZ, p0, ao, gn, gp, gq, p1, ab, gr, gs, p2, p3, gt, gu, ay int32
	var gv, gw, p4, p5, p6, gx, gy, p7, p8, p9, gz, gA, qa, qb, qc, gB int32
	var gC, qd, qe, qf, qg, qh, qi, gD, qj, qk, gE, gF, gG, gH, ql, qm int32
	var dE, by, qn, gI, gJ, qo, qp, qq, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, qr, qs, bS, ad, gU, gV, gW, gX, cZ, H, c0, gY, gZ, g0 int32
	var ac, dF, g1, dG, g2, qt, qu, U, g3, g4, qv, qw, g5, g6, g7, aD int32
	var bz, az, g8, g9, qx, qy, qz, ha, hb, qA, qB, qC, hc, hd, qD, qE int32
	var qF, dH, he, qG, qH, qI, b5, qJ, qK, qL, qM, aP, qN, qO, qP, dI int32
	var hf, b6, qQ, qR, qS, hg, qT, qU, hh, hi, hj, hk, hl, qV, qW, bf int32
	var qX, hm, hn, ho, hp, qY, qZ, q0, hq, hr, hs, ht, hu, hv, hw, hx int32
	var q1, q2, bT, ae, dJ, hy, hz, hA, c1, V, dK, hB, hC, dL, af, dM int32
	var hD, q3, q4, X, hE, q5, q6, hF, hG, hH, aI, aJ, hI, c2, hJ, q7 int32
	var q8, q9, hK, hL, ra, rb, rc, dN, hM, rd, re, rf, b7, rg, rh, ri int32
	var rj, aQ, rk, rl, rm, dO, hN, b8, rn, ro, rp, hO, rq, rr, hP, hQ int32
	var hR, hS, hT, rs, rt, bg, ru, hU, hV, hW, hX, rv, rw, rx, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, c3, ry, rz, b9, h7, rA, rB, bU, h8 int32
	var h9, ia, ib, rC, rD, rE, ic, id, ie, rF, rG, ca, ig, rH, rI, bV int32
	var ih, ii, ij, ik, rJ, rK, rL, il, im, rM, rN, dP, ap, in, aK, io int32
	var ip, iq, aY, ir, dQ, is, rO, rP, a4, it, rQ, rR, iu, iv, iw, dR int32
	var rS, rT, bA, rU, ix, iy, rV, rW, rX, iz, iA, iB, iC, iD, iE, iF int32
	var iG, rY, rZ, bW, ag, iH, iI, iJ, aL, iK, iL, iM, cb, iN, aZ, iO int32
	var iP, iQ, iR, dS, dT, iS, r0, r1, a5, iT, r2, r3, iU, iV, dU, r4 int32
	var r5, bB, r6, iW, iX, r7, r8, r9, iY, iZ, i0, i1, i2, i3, i4, i5 int32
	var sa, sb, dV, ah, i6, c4, B, c5, i7, i8, i9, C, c6, ja, jb, sc int32
	var e, jc, sd, se, jd, je, aR, dW, dX, sf, sg, sh, si, aS, jf, sj int32
	var sk, sl, jg, sm, sn, so, jh, sp, sq, sr, cc, ss, st, su, sv, a0 int32
	var sw, ji, jj, jk, jl, jm, jn, sx, sy, sz, jo, sA, sB, jp, jq, jr int32
	var js, a6, dY, jt, ju, sC, sD, sE, cd, sF, sG, sH, sI, a7, sJ, ce int32
	var sK, sL, sM, jv, sN, sO, jw, jx, jy, jz, a8, jA, jB, sP, sQ, sR int32
	var cf, sS, sT, sU, sV, a9, sW, cg, sX, sY, sZ, jC, s0, s1, jD, jE int32
	var jF, jG, ba, dZ, jH, jI, s2, s3, s4, ch, s5, s6, s7, s8, bb, s9 int32
	var ci, ta, tb, tc, jJ, td, te, jK, jL, jM, jN, jO, tf, tg, bC, th int32
	var jP, jQ, ti, tj, tk, jR, jS, jT, jU, jV, jW, jX, jY, tl, tm, bX int32
	var jZ, ai, j0, j1, j2, j3, D, j4, j5, j6, j7, I, j8, j9, ka, tn int32
	var E, kb, to, tp, kc, kd, d0, aj, ak, ke, bh, tq, tr, ts, tt, d1 int32
	var tu, tv, tw, tx, aq, kf, kg, ty, tz, tA, kh, ki, tB, tC, tD, kj int32
	var kk, tE, tF, tG, kl, tH, tI, tJ, cj, tK, tL, tM, tN, aT, tO, tP int32
	var km, kn, ko, kp, kq, kr, tQ, tR, tS, ks, tT, tU, kt, ku, kv, tV int32
	var tW, bi, tX, kw, kx, ky, kz, tY, tZ, t0, kA, kB, kC, kD, kE, kF int32
	var kG, kH, t1, t2, bY, kI, d2, ar, kJ, kK, kL, F, kM, d3, kN, kO int32
	var kP, kQ, Y, d4, kR, kS, t3, J, kT, t4, t5, kU, kV, aA, kW, d5 int32
	var aE, t6, t7, t8, t9, aF, c7, kX, ua, ub, uc, kY, ud, ue, uf, kZ int32
	var ug, uh, ui, ck, uj, uk, ul, um, aU, un, uo, k0, k1, k2, k3, k4 int32
	var k5, up, uq, ur, k6, us, ut, k7, k8, k9, la, lb, uu, uv, bj, uw int32
	var lc, ld, le, lf, ux, uy, uz, lg, lh, li, lj, lk, ll, lm, ln, uA int32
	var uB, bZ, lo, lp, al, lq, lr, ls, G, lt, lu, lv, lw, Z, d6, lx int32
	var ly, uC, K, lz, uD, uE, lA, lB, d7, d8, aB, lC, aC, lD, uF, uG int32
	var uH, uI, d9, uJ, uK, uL, uM, as, lE, lF, uN, uO, uP, lG, lH, uQ int32
	var uR, uS, lI, lJ, uT, uU, uV, ea, lK, uW, uX, uY, cl, uZ, u0, u1 int32
	var u2, aV, u3, u4, lL, lM, lN, lO, lP, lQ, u5, u6, u7, lR, u8, u9 int32
	var lS, lT, lU, lV, lW, va, vb, bk, vc, lX, lY, lZ, l1, vd, ve, vf int32
	var l2, l3, l4, l5, l6, l7, l8, l9, vg, vh, b0, am, ma, mb, mc, aN int32
	var md, me, mf, c8, bc, eb, mg, ec, mh, vi, vj, bl, mi, mj, vk, vl int32
	var mk, ml, mm, vm, vn, bD, vo, mn, mo, vp, vq, vr, mp, mq, mr, ms int32
	var mt, mu, mv, mw, vs, vt, mx, an, my, c9, aM, mz, mA, mB, mC, a1 int32
	var ed, ee, mD, vu, vv, bd, mE, vw, vx, mF, mG, mH, vy, vz, bE, vA int32
	var mI, mJ, vB, vC, vD, mK, mL, mM, mN, mO, mP, mQ, mR, b1, mS, mT int32
	var vE, vF, vG, mU, mV, mW, mX, ef, eg, eh, ei, ej, mY, mZ, m0, m1 int32
	var m2, da, db, dc, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne int32
	var nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu int32
	var nv, nw, nx, ny, nz, nA, nB, ek, nC, nD, nE, nF, bm, bn, bo, bp int32
	var nG, nH, nI, nJ, nK, el, a2, a3, nL, nM, nN, nO, cm, cn, co, cp int32
	var cq, nP, l, n, o, p, q, r, s, u, v, w, x, y, t, z int32
	var A, nQ, nR, L, N, O, P, Q, R, S, nS, nT, cr, cs, ct, cu int32
	var cv, cw, f, g, h, i, j, k, nU, nV, cx, cy, cz, cA, cB, at int32
	var au, av, aw, ax, nW, nX, cC, cD, cE, cF, bq, br, bs, bt, nY, nZ int32
	var cG, cH, cI, cJ, cK, cL, n0, n1, cM, cN, n2, dd, de, em, n3, n4 int32
	var n5, en, eo, n6, n7, vH, vI, vJ, ep, eq, n8, n9, oa, ob, c, d int32
	var vK, oc, vL, vM, er, od, df, vN, oe, of, vO, vP, vQ, vR, vS, vT int32
	var og, es int32
	var vU int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oq, qn, qN, qO, qX, rk, rl, ru, rU, r6, sw, sJ, sW, s9, th, tO
	_, _, _, _, _, _, _, _, _, _ = tP, tX, un, uo, uw, u3, u4, vc, vo, vA
	oh = m.G0
	b = oh - 256
	m.G0 = b
	oi = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[52])))
	if et == 0 {
		goto b3
	}
	if et != l0 {
		goto b4
	}
	es = 0
D:
	m.G0 = b + 256
	return es
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eu {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eu + 1
b5:
	ev = m.G1
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[52]))) = l0
	cO = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[53]))) = cO
	dg = 0
	if cO != 0 {
		goto b6
	}
	c = dg
	d = 1
a:
	vK = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[52])))
	if oc == 0 {
		goto b7
	}
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[53])))
	if c^1|base.B2i32(vM == 0) != 0 {
		df = oc
		goto b8
	}
	er = m.G1
	Fn5253(m, er+18599, d, er+1630)
	a = m.M
	od = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[52])))
	if od == 0 {
		goto i
	}
	df = od
b8:
	vN = m.G1
	*(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[52]))) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < oe {
		goto i
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = of
	if of != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
i:
	vS = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[52])))
	if vT != 0 {
		goto b9
	}
	og = -1
ca:
	es = og
	goto D
b4:
	oj = m.G1
	ok = m.G6
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	m.Env.PyErr_SetString(m, ol, oj+92987)
	a = m.M
	es = -1
	goto D
b6:
	ew = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ew {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ew + 1
cb:
	ex = m.G1
	ey = m.Env.PyImport_AddModuleRef(m, ex+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[54]))) = ey
	if ey == 0 {
		c = dg
		d = 1
		goto a
	}
	ez = m.G1
	eA = m.Env.PyImport_AddModuleRef(m, ez+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[55]))) = eA
	if eA == 0 {
		c = dg
		d = 1
		goto a
	}
	eB = 0
	dh = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[52])))
	on = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[54])))
	oo = m.Env.PyObject_SetAttrString(m, om, dh+79331, on)
	a = m.M
	if !(eB <= oo) {
		c = eB
		d = 1
		goto a
	}
	op = m.G7
	di = *(*int32)(unsafe.Add(a, uint32(op)))
	if di&-65536 == 51314688 {
		goto cc
	}
	eC = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(di) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(di)>>(uint(eC)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dj + 18604
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dj + 50919
	eD = b + 48
	oq = m.Env.PyOS_snprintf(m, eD, int32(200), dj+70480, b+eC)
	a = m.M
	eE = 1
	dk = 0
	or = m.Env.PyErr_WarnEx(m, dk, eD, eE)
	a = m.M
	if or < dk {
		c = dk
		d = eE
		goto a
	}
cc:
	eF = 0
	os = m.G1
	eG = m.Env.PyTuple_New(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[56]))) = eG
	if eG == 0 {
		c = eF
		d = 1
		goto a
	}
	eH = 0
	eI = m.G1
	eJ = m.Env.PyBytes_FromStringAndSize(m, eI+99017, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[57]))) = eJ
	if eJ == 0 {
		c = eH
		d = 1
		goto a
	}
	eK = 0
	eL = m.G1
	eM = m.Env.PyUnicode_FromStringAndSize(m, eL+99017, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[58]))) = eM
	if eM == 0 {
		c = eK
		d = 1
		goto a
	}
	dl = 0
	aG = m.Env.PyBytes_FromStringAndSize(m, dl, int32(5483))
	a = m.M
	if aG == dl {
		c = dl
		d = 1
		goto a
	}
	b2 = aG + 16
	eN = 0
	eO = eN
	dm = eN
cd:
	ot = m.G1
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(ot+316720+dm))))
	bF = eO
	cP = ou | 65280
	bu = dm + 1
ce:
	if cP&1 == 0 {
		goto cf
	}
	ov = m.G1
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(ov+316720+bu))))
	*(*uint8)(unsafe.Add(a, uint32(b2+bF))) = uint8(ow)
	eP = 1
	cR = bF + eP
	cS = bu + eP
cg:
	if 5483 <= uint32(cR) {
		goto ch
	}
	if cP&512 == 0 {
		eO = cR
		dm = cS
		goto cd
	}
	bF = cR
	cP = int32(uint32(cP) >> 1)
	bu = cS
	goto ce
ch:
	if cS != 2755 {
		goto ci
	}
	dr = 0
	cT = dr
	ds = dr
	dt = dr
cj:
	oA = m.G1
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(oA+316224+cT))))
	eT = oB & 2047
	eU = 0
	cU = m.Env.PyUnicode_DecodeUTF8(m, b2+ds, eT, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cU
	if cU == eU {
		cV = cU
		goto E
	}
	if uint32(dt) < 27 {
		cV = cU
		goto E
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cV = oC
E:
	if cV != 0 {
		goto ck
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eV {
		goto u
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eW
	if eW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	c = 0
	d = 1
	goto a
cf:
	eQ = bu + 2
	ox = m.G1
	eR = ox + 316720 + bu
	eS = int32(*(*int8)(unsafe.Add(a, uint32(eR))))
	dn = eS & 255
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(eR+1))))
	if eS <= -1 {
		goto cl
	}
	do = eQ
	cQ = b3
	dp = dn
F:
	dq = cQ + 3
	if dq == 0 {
		goto cm
	}
	base.MemoryCopy(m, b2+bF, b2+(bF-(dp+cQ))+-3, dq)
cm:
	cR = dq + bF
	cS = do
	goto cg
cl:
	if !(base.I32_extend8_s(b3) < 0) {
		do = eQ
		cQ = b3 & 31
		dp = b3<<2&384 + dn
		goto F
	}
	oy = m.G1
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(oy+316720+bu+2))))
	do = bu + 3
	cQ = oz
	dp = b3<<7&16256 + dn
	goto F
G:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	c = oa
	d = ob
	goto a
ci:
	vH = m.G1
	vI = m.G6
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	m.Env.PyErr_SetString(m, vJ, vH+69012)
	a = m.M
	ep = 1
	eq = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < n8 {
		c = eq
		d = ep
		goto a
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = n9
	if n9 != 0 {
		c = eq
		d = ep
		goto a
	}
	oa = eq
	ob = ep
	goto G
cn:
	oE = m.G1
	be = b2 + eX
	eZ = m.Env.PyBytes_FromStringAndSize(m, be, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[59]))) = eZ
	if eZ == 0 {
		goto j
	}
	oF = m.G1
	e0 = m.Env.PyBytes_FromStringAndSize(m, be+34, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[60]))) = e0
	if e0 == 0 {
		goto j
	}
	oG = m.G1
	e1 = m.Env.PyBytes_FromStringAndSize(m, be+74, int32(93))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[61]))) = e1
	if e1 == 0 {
		goto j
	}
	oH = m.G1
	e2 = m.Env.PyBytes_FromStringAndSize(m, be+167, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[62]))) = e2
	if e2 == 0 {
		goto j
	}
	oI = m.G1
	e3 = m.Env.PyBytes_FromStringAndSize(m, be+195, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[63]))) = e3
	if e3 == 0 {
		goto j
	}
	oJ = m.G1
	e4 = m.Env.PyBytes_FromStringAndSize(m, be+240, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[64]))) = e4
	if e4 == 0 {
		goto j
	}
	oK = m.G1
	e5 = m.Env.PyBytes_FromStringAndSize(m, be+252, int32(79))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[65]))) = e5
	if e5 == 0 {
		goto j
	}
	oL = m.G1
	e6 = m.Env.PyBytes_FromStringAndSize(m, be+331, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[66]))) = e6
	if e6 == 0 {
		goto j
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e7 {
		goto H
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e8
	if e8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
H:
	du = 140
co:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM+921060+du)))
	oO = m.Env.PyObject_Hash(m, oN)
	a = m.M
	if oO == -1 {
		goto u
	}
	e9 = du + 4
	if e9 != 660 {
		du = e9
		goto co
	}
	oP = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = oP
	fa = 1
	b4 = m.Env.PyTuple_Pack(m, fa, b)
	a = m.M
	if b4 == 0 {
		goto cp
	}
	fb = m.G1
	fc = Fn5237(m, 0, fb+768656, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[67]))) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fd {
		ff = fc
		goto cq
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = fe
	if fe != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cr:
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[67])))
	ff = oR
cq:
	if ff != 0 {
		goto I
	}
cp:
	oS = m.Env.PyErr_Occurred(m)
	a = m.M
	if oS == 0 {
		goto I
	}
	c = fa
	d = 1
	goto a
ck:
	oD = m.G1
	*(*int32)(unsafe.Add(a, uint32(oD+921060+cT+140))) = cV
	eX = ds + eT
	eY = dt + 1
	if eY != 122 {
		cT = cT + 4
		ds = eX
		dt = eY
		goto cj
	}
	goto cn
j:
	en = 1
	eo = 0
	n6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < n6 {
		c = eo
		d = en
		goto a
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = n7
	if n7 == 0 {
		oa = eo
		ob = en
		goto G
	}
	c = eo
	d = en
	goto a
I:
	oT = m.Env.PyErr_Occurred(m)
	a = m.M
	if oT != 0 {
		goto g
	}
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[68])))
	if oV == 0 {
		goto cs
	}
	dv = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[52])))
	oX = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[69])))
	oY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[70])))
	oZ = m.Env.PyObject_SetAttr(m, oW, oX, oY)
	a = m.M
	if oZ < 0 {
		goto g
	}
cs:
	dw = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dw == 0 {
		goto g
	}
	o0 = m.G1
	o1 = m.Env.PyDict_GetItemString(m, dw, o0+18604)
	a = m.M
	if o1 != 0 {
		goto ct
	}
	fg = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[52])))
	o3 = m.Env.PyDict_SetItemString(m, dw, fg+18604, o2)
	a = m.M
	if o3 < 0 {
		goto g
	}
ct:
	o4 = Fn5238(m)
	a = m.M
	if o4 < 0 {
		goto g
	}
	o5 = Fn5239(m)
	a = m.M
	if o5 < 0 {
		goto g
	}
	o6 = Fn5240(m)
	a = m.M
	if o6 < 0 {
		goto g
	}
	o7 = Fn5241(m)
	a = m.M
	if o7 < 0 {
		goto g
	}
	dx = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[73])))
	aW = Fn5242(m, pa, b+48, 2)
	a = m.M
	if aW == 0 {
		goto g
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[72])))
	cW = 1
	fj = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[71])))
	bG = Fn5243(m, aW, fj)
	a = m.M
	if bG == 0 {
		a2 = cW
		a3 = aW
		goto h
	}
	fk = 0
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[53])))
	pd = m.Env.PyDict_SetItem(m, pc, fj, bG)
	a = m.M
	if pd < fk {
		bm = bG
		bn = cW
		bo = fk
		bp = aW
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fl {
		goto J
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fm
	if fm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	bH = Fn5243(m, aW, fi)
	a = m.M
	if bH == 0 {
		a2 = cW
		a3 = aW
		goto h
	}
	fn = 0
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[53])))
	pg = m.Env.PyDict_SetItem(m, pf, fi, bH)
	a = m.M
	if pg < fn {
		bm = bH
		bn = cW
		bo = fn
		bp = aW
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fo {
		goto K
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fp
	if fp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	fq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fq {
		goto L
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fr
	if fr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
L:
	dy = m.G1
	vU = *(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vU
	ph = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[76])))
	aH = Fn5242(m, pi, b+48, 3)
	a = m.M
	if aH != 0 {
		goto cu
	}
	c = 1
	d = 2
	goto a
g:
	n5 = 1
	c = n5
	d = n5
	goto a
M:
	em = 1
	n3 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < n3 {
		c = em
		d = de
		goto a
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = n4
	if n4 != 0 {
		c = em
		d = de
		goto a
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	c = em
	d = de
	goto a
N:
	c = 1
	d = n2
	goto a
n:
	if cN == 0 {
		n2 = cM
		goto N
	}
	dd = cN
	de = cM
	goto M
v:
	n0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < n0 {
		cM = cJ
		cN = cK
		goto n
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = n1
	if n1 != 0 {
		cM = cJ
		cN = cK
		goto n
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	cM = cJ
	cN = cK
	goto n
o:
	if cI == 0 {
		cM = cG
		cN = cH
		goto n
	}
	cJ = cG
	cK = cH
	cL = cI
	goto v
l:
	nY = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nY {
		cG = bq
		cH = bs
		cI = bt
		goto o
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nZ
	if nZ != 0 {
		cG = bq
		cH = bs
		cI = bt
		goto o
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	cG = bq
	cH = bs
	cI = bt
	goto o
p:
	if cD == 0 {
		cG = cC
		cH = cE
		cI = cF
		goto o
	}
	bq = cC
	br = cD
	bs = cE
	bt = cF
	goto l
f:
	nW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < nW {
		cC = at
		cD = au
		cE = av
		cF = ax
		goto p
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = nX
	if nX != 0 {
		cC = at
		cD = au
		cE = av
		cF = ax
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	cC = at
	cD = au
	cE = av
	cF = ax
	goto p
q:
	if cA == 0 {
		cC = cx
		cD = cy
		cE = cz
		cF = cB
		goto p
	}
	at = cx
	au = cy
	av = cz
	aw = cA
	ax = cB
	goto f
c:
	nU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < nU {
		cx = f
		cy = g
		cz = h
		cA = i
		cB = j
		goto q
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nV
	if nV != 0 {
		cx = f
		cy = g
		cz = h
		cA = i
		cB = j
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cx = f
	cy = g
	cz = h
	cA = i
	cB = j
	goto q
r:
	if cw == 0 {
		cx = cr
		cy = cs
		cz = ct
		cA = cu
		cB = cv
		goto q
	}
	f = cr
	g = cs
	h = ct
	i = cu
	j = cv
	k = cw
	goto c
e:
	nS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nS {
		cr = N
		cs = O
		ct = P
		cu = Q
		cv = R
		cw = S
		goto r
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nT
	if nT != 0 {
		cr = N
		cs = O
		ct = P
		cu = Q
		cv = R
		cw = S
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	cr = N
	cs = O
	ct = P
	cu = Q
	cv = R
	cw = S
	goto r
d:
	nQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nQ {
		goto O
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nR
	if nR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if u == 0 {
		cr = v
		cs = w
		ct = x
		cu = y
		cv = z
		cw = A
		goto r
	}
	L = u
	N = v
	O = w
	P = x
	Q = y
	R = z
	S = A
	goto e
b:
	u = 0
	v = l
	w = n
	x = o
	y = p
	t = q
	z = r
	A = s
	goto d
m:
	nP = 0
	l = cm
	n = cn
	o = co
	p = nP
	q = cp
	r = cq
	s = nP
	goto b
P:
	nO = 0
	cm = nL
	cn = nO
	co = nM
	cp = nN
	cq = nO
	goto m
h:
	nL = a2
	nM = 0
	nN = a3
	goto P
Q:
	el = 0
	u = nG
	v = nH
	w = el
	x = nI
	y = el
	t = nJ
	z = nK
	A = el
	goto d
k:
	nG = bm
	nH = bn
	nI = bo
	nJ = bp
	nK = 0
	goto Q
cu:
	dz = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[75])))
	ft = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[77])))
	bI = 2
	fu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[74])))
	bJ = Fn5243(m, aH, fu)
	a = m.M
	if bJ == 0 {
		a2 = bI
		a3 = aH
		goto h
	}
	fv = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[53])))
	pl = m.Env.PyDict_SetItem(m, pk, fu, bJ)
	a = m.M
	if pl < fv {
		bm = bJ
		bn = bI
		bo = fv
		bp = aH
		goto k
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fw {
		goto R
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fx
	if fx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	bK = Fn5243(m, aH, ft)
	a = m.M
	if bK == 0 {
		a2 = bI
		a3 = aH
		goto h
	}
	fy = 0
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[53])))
	po = m.Env.PyDict_SetItem(m, pn, ft, bK)
	a = m.M
	if po < fy {
		bm = bK
		bn = bI
		bo = fy
		bp = aH
		goto k
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fz {
		goto S
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fA
	if fA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
S:
	bL = Fn5243(m, aH, fs)
	a = m.M
	if bL == 0 {
		a2 = bI
		a3 = aH
		goto h
	}
	fB = 0
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[53])))
	pr = m.Env.PyDict_SetItem(m, pq, fs, bL)
	a = m.M
	if pr < fB {
		bm = bL
		bn = bI
		bo = fB
		bp = aH
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fC {
		goto T
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fD
	if fD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
T:
	fE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fE {
		goto U
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fF
	if fF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
U:
	fG = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ps
	dA = 1
	pt = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[79])))
	bv = Fn5242(m, pt, b+48, dA)
	a = m.M
	if bv == 0 {
		c = dA
		d = 4
		goto a
	}
	fH = 4
	pu = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[78])))
	bM = Fn5243(m, bv, fI)
	a = m.M
	if bM == 0 {
		a2 = fH
		a3 = bv
		goto h
	}
	fJ = 0
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[53])))
	px = m.Env.PyDict_SetItem(m, pw, fI, bM)
	a = m.M
	if px < fJ {
		bm = bM
		bn = fH
		bo = fJ
		bp = bv
		goto k
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fK {
		goto V
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fL
	if fL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
V:
	fM = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fM {
		goto W
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fN
	if fN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
W:
	dB = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[82])))
	aX = Fn5242(m, pA, b+48, 2)
	a = m.M
	if aX == 0 {
		c = dA
		d = 5
		goto a
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[81])))
	cX = 5
	fQ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[80])))
	bN = Fn5243(m, aX, fQ)
	a = m.M
	if bN == 0 {
		a2 = cX
		a3 = aX
		goto h
	}
	fR = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[53])))
	pD = m.Env.PyDict_SetItem(m, pC, fQ, bN)
	a = m.M
	if pD < fR {
		bm = bN
		bn = cX
		bo = fR
		bp = aX
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fS {
		goto X
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fT
	if fT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
X:
	bO = Fn5243(m, aX, fP)
	a = m.M
	if bO == 0 {
		a2 = cX
		a3 = aX
		goto h
	}
	fU = 0
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[53])))
	pG = m.Env.PyDict_SetItem(m, pF, fP, bO)
	a = m.M
	if pG < fU {
		bm = bO
		bn = cX
		bo = fU
		bp = aX
		goto k
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fV {
		goto Y
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fW
	if fW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
Y:
	fX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fX {
		goto Z
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fY
	if fY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Z:
	fZ = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pH
	f0 = 1
	pI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[84])))
	bw = Fn5242(m, pI, b+48, f0)
	a = m.M
	if bw == 0 {
		c = f0
		d = 6
		goto a
	}
	f1 = 6
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[83])))
	bP = Fn5243(m, bw, pK)
	a = m.M
	if bP == 0 {
		a2 = f1
		a3 = bw
		goto h
	}
	f2 = 0
	f3 = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[53])))
	pM = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[85])))
	pN = m.Env.PyDict_SetItem(m, pL, pM, bP)
	a = m.M
	if pN < f2 {
		nC = bP
		nD = f1
		nE = bw
		nF = f2
		goto aa
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f4 {
		goto ab
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f5
	if f5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ab:
	f6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f6 {
		goto ac
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f7
	if f7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ac:
	f8 = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pO
	dC = 1
	pP = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[84])))
	bx = Fn5242(m, pP, b+48, dC)
	a = m.M
	if bx != 0 {
		goto cv
	}
	c = dC
	d = 7
	goto a
aa:
	nG = nC
	nH = nD
	nI = 0
	nJ = nE
	nK = nF
	goto Q
cv:
	f9 = 7
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[86])))
	bQ = Fn5243(m, bx, pR)
	a = m.M
	if bQ == 0 {
		a2 = f9
		a3 = bx
		goto h
	}
	ga = 0
	gb = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[53])))
	pT = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[87])))
	pU = m.Env.PyDict_SetItem(m, pS, pT, bQ)
	a = m.M
	if pU < ga {
		nC = bQ
		nD = f9
		nE = bx
		nF = ga
		goto aa
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gc {
		goto ad
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gd
	if gd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ad:
	ge = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ge {
		goto ae
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gf
	if gf != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ae:
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[75])))
	bR = Fn5244(m, pW)
	a = m.M
	if bR == 0 {
		c = dC
		d = 10
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR
	dD = 0
	gg = 10
	aa = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aa == dD {
		nL = gg
		nM = dD
		nN = bR
		goto P
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gh {
		goto af
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gi
	if gi != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
af:
	gj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gj {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = gj + 1
cw:
	T = Fn5245(m, aa)
	a = m.M
	if T == 0 {
		cY = 0
		u = aa
		v = gg
		w = cY
		x = dD
		y = cY
		t = aa
		z = cY
		A = cY
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gk {
		goto ag
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gl
	if gl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ag:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W != 0 {
		goto cx
	}
	iO = aa
	iP = 10
	iQ = 0
	iR = T
cy:
	m9 = iO
	na = iP
	nb = 0
	nc = iQ
	nd = iR
cz:
	ne = 0
	L = m9
	N = na
	O = nb
	P = ne
	Q = nc
	R = ne
	S = nd
	goto e
ah:
	ek = 0
	u = aa
	v = aO
	w = ek
	x = gm
	y = ek
	t = W
	z = ek
	A = T
	goto d
ai:
	nB = 0
	l = nw
	n = nx
	o = nB
	p = ny
	q = nz
	r = nB
	s = nA
	goto b
aj:
	l = nq
	n = nr
	o = ns
	p = nt
	q = nu
	r = 0
	s = nv
	goto b
ak:
	np = 0
	f = nl
	g = nm
	h = np
	i = np
	j = nn
	k = no
	goto c
al:
	nk = 0
	L = nf
	N = ng
	O = nk
	P = nk
	Q = nh
	R = ni
	S = nj
	goto e
am:
	m8 = 0
	L = m3
	N = m4
	O = m5
	P = m8
	Q = m8
	R = m6
	S = m7
	goto e
s:
	L = aR
	N = dX
	O = B
	P = 0
	Q = e
	R = C
	S = aS
	goto e
t:
	l = da
	n = B
	o = db
	p = e
	q = dc
	r = C
	s = 0
	goto b
an:
	m2 = 0
	at = mZ
	au = m2
	av = m2
	aw = m0
	ax = m1
	goto f
w:
	mY = 0
	f = eg
	g = mY
	h = eh
	i = mY
	j = ei
	k = ej
	goto c
cA:
	kO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kO {
		goto ao
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kP
	if kP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	kQ = 0
	Y = Fn5248(m, kQ, F)
	a = m.M
	if Y != 0 {
		goto cB
	}
	nl = 224
	nm = ar
	nn = kQ
	no = F
	goto ak
ap:
	at = kM
	au = d3
	av = 0
	aw = d3
	ax = kN
	goto f
cC:
	dS = 0
	dT = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[88])))
	r0 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[89])))
	r1 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[90])))
	a5 = Fn5247(m, aZ, aL, iS, iS, dS, r0, r1)
	a = m.M
	if a5 == dS {
		nf = aL
		ng = cb
		nh = ag
		ni = aZ
		nj = dS
		goto al
	}
	if aL == ag {
		goto aq
	}
	iT = 0
	r2 = m.G1
	r3 = m.Env.PyDict_SetItemString(m, a5, r2+79663, ag)
	a = m.M
	if iT <= r3 {
		goto aq
	}
	L = aL
	N = cb
	O = a5
	P = 0
	Q = ag
	R = aZ
	S = iT
	goto e
cx:
	gm = 0
	aO = 10
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[91])))
	pZ = m.G34
	p0 = m.Env.PyDict_SetItem(m, W, pY, pZ)
	a = m.M
	if p0 < gm {
		goto ah
	}
	ao = Fn5246(m, T, W)
	a = m.M
	if ao == 0 {
		goto ah
	}
	gn = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[92])))
	p1 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[89])))
	ab = Fn5247(m, ao, T, gq, gq, W, p1, gn)
	a = m.M
	if ab == 0 {
		gr = 0
		u = aa
		v = aO
		w = gr
		x = gn
		y = ao
		t = W
		z = gr
		A = T
		goto d
	}
	if T == aa {
		goto cD
	}
	gs = 0
	p2 = m.G1
	p3 = m.Env.PyDict_SetItemString(m, ab, p2+79663, aa)
	a = m.M
	if !(gs <= p3) {
		u = aa
		v = aO
		w = ab
		x = gs
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
cD:
	gt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gt {
		goto ar
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gu
	if gu != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		nw = aO
		nx = ab
		ny = ao
		nz = W
		nA = T
		goto ai
	}
	gv = 0
	gw = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[93])))
	p5 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[94])))
	p6 = m.Env.PyDict_SetItem(m, ay, p4, p5)
	a = m.M
	if !(gv <= p6) {
		u = ay
		v = aO
		w = ab
		x = gv
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	gx = 0
	gy = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[95])))
	p8 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[94])))
	p9 = m.Env.PyDict_SetItem(m, ay, p7, p8)
	a = m.M
	if !(gx <= p9) {
		u = ay
		v = aO
		w = ab
		x = gx
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	gz = 0
	gA = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[96])))
	qb = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[94])))
	qc = m.Env.PyDict_SetItem(m, ay, qa, qb)
	a = m.M
	if !(gz <= qc) {
		u = ay
		v = aO
		w = ab
		x = gz
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	gB = 0
	gC = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[97])))
	qe = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[98])))
	qf = m.Env.PyDict_SetItem(m, ay, qd, qe)
	a = m.M
	if !(gB <= qf) {
		u = ay
		v = aO
		w = ab
		x = gB
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	qg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	qh = m.G23
	qi = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[99])))
	if qg != qh {
		goto cE
	}
	qj = m.Env.PyDict_SetItem(m, ab, gD, ay)
	a = m.M
	gE = qj
cF:
	gF = 0
	if gF <= gE {
		goto cG
	}
	u = ay
	v = aO
	w = ab
	x = gF
	y = ao
	t = W
	z = 0
	A = T
	goto d
cE:
	qk = m.Env.PyObject_SetItem(m, ab, gD, ay)
	a = m.M
	gE = qk
	goto cF
cG:
	gG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gG {
		goto as
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gH
	if gH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
as:
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qm
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	by = m.Env.PyObject_VectorcallDict(m, ao, b+48|4, int32(-2147483645), W)
	a = m.M
	if by == dE {
		nq = aO
		nr = ab
		ns = dE
		nt = ao
		nu = W
		nv = T
		goto aj
	}
	qn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	gI = 0
	gJ = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[53])))
	qp = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[92])))
	qq = m.Env.PyDict_SetItem(m, qo, qp, by)
	a = m.M
	if !(gI <= qq) {
		u = by
		v = aO
		w = ab
		x = gI
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	gK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gK {
		goto at
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gL
	if gL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
at:
	gM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gM {
		goto au
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gN
	if gN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	gO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gO {
		goto av
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gP
	if gP != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
av:
	gQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gQ {
		goto aw
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gR
	if gR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aw:
	gS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gS {
		goto ax
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gT
	if gT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[85])))
	bS = Fn5244(m, qs)
	a = m.M
	if bS == 0 {
		c = 1
		d = 17
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS
	ad = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ad == 0 {
		gU = 0
		eg = 17
		eh = gU
		ei = gU
		ej = bS
		goto w
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gV {
		goto ay
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gW
	if gW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ay:
	gX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gX {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gX + 1
cH:
	cZ = 17
	H = Fn5245(m, ad)
	a = m.M
	if H == 0 {
		c0 = 0
		l = cZ
		n = c0
		o = c0
		p = c0
		q = ad
		r = c0
		s = ad
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gY {
		goto az
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gZ
	if gZ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
az:
	g0 = 0
	ac = Fn5248(m, g0, H)
	a = m.M
	if ac == 0 {
		dF = 0
		l = cZ
		n = dF
		o = g0
		p = H
		q = ad
		r = dF
		s = dF
		goto b
	}
	g1 = 0
	dG = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[83])))
	qt = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[89])))
	qu = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[100])))
	U = Fn5247(m, ac, H, g2, g2, g1, qt, qu)
	a = m.M
	if U == 0 {
		g3 = 0
		l = cZ
		n = g3
		o = g1
		p = H
		q = ad
		r = g3
		s = ac
		goto b
	}
	if H == ad {
		goto cI
	}
	g4 = 0
	qv = m.G1
	qw = m.Env.PyDict_SetItemString(m, U, qv+79663, ad)
	a = m.M
	if qw < g4 {
		nq = cZ
		nr = U
		ns = g4
		nt = H
		nu = ad
		nv = ac
		goto aj
	}
cI:
	g5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g5 {
		goto aA
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g6
	if g6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	g7 = 0
	aD = m.Env.PyList_New(m, g7)
	a = m.M
	if aD == 0 {
		f = 17
		g = U
		h = g7
		i = H
		j = 0
		k = ac
		goto c
	}
	bz = 45
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		nw = bz
		nx = U
		ny = H
		nz = aD
		nA = ac
		goto ai
	}
	g8 = 0
	g9 = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[101])))
	qy = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[102])))
	qz = m.Env.PyDict_SetItem(m, az, qx, qy)
	a = m.M
	if !(g8 <= qz) {
		u = az
		v = bz
		w = U
		x = g8
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	ha = 0
	hb = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[103])))
	qB = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[104])))
	qC = m.Env.PyDict_SetItem(m, az, qA, qB)
	a = m.M
	if !(ha <= qC) {
		u = az
		v = bz
		w = U
		x = ha
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	hc = 0
	hd = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[105])))
	qE = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[106])))
	qF = m.Env.PyDict_SetItem(m, az, qD, qE)
	a = m.M
	if !(hc <= qF) {
		u = az
		v = bz
		w = U
		x = hc
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	dH = 0
	he = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[107])))
	qH = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[108])))
	qI = m.Env.PyDict_SetItem(m, az, qG, qH)
	a = m.M
	if !(dH <= qI) {
		u = az
		v = bz
		w = U
		x = dH
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	b5 = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[109])))
	qK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[89])))
	qL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[53])))
	qM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[110])))
	aP = Fn5249(m, b5+768512, qJ, qK, qL, qM)
	a = m.M
	if aP == 0 {
		u = az
		v = bz
		w = U
		x = dH
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	qN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	qO = m.Env.PyList_Append(m, aD, aP)
	a = m.M
	qP = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(aP)+64)) = dI
	hf = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < hf {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = hf + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = az
	b6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b6 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b6 + 1
	if b6 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	qQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	qR = m.G23
	qS = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[112])))
	if qQ != qR {
		goto cK
	}
	qT = m.Env.PyDict_SetItem(m, U, hg, aP)
	a = m.M
	hh = qT
cL:
	hi = 0
	if hh < hi {
		l = bz
		n = U
		o = hi
		p = H
		q = aD
		r = aP
		s = ac
		goto b
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hj {
		goto aB
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hk
	if hk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aB:
	hl = 0
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[83])))
	bf = Fn5250(m, ac, qW, H, U, hl)
	a = m.M
	if bf != 0 {
		goto cM
	}
	l = 17
	n = U
	o = hl
	p = H
	q = aD
	r = 0
	s = ac
	goto b
cK:
	qU = m.Env.PyObject_SetItem(m, U, hg, aP)
	a = m.M
	hh = qU
	goto cL
cM:
	qX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	Fn5251(m, aD, bf)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hm {
		goto aC
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hn
	if hn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	ho = 0
	hp = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[53])))
	qZ = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[83])))
	q0 = m.Env.PyDict_SetItem(m, qY, qZ, bf)
	a = m.M
	if !(ho <= q0) {
		f = 17
		g = U
		h = ho
		i = H
		j = bf
		k = ac
		goto c
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hq {
		goto aD
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hr
	if hr != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aD:
	hs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hs {
		goto aE
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ht
	if ht != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aE:
	hu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hu {
		goto aF
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hv
	if hv != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aF:
	hw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hw {
		goto aG
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hx
	if hx != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aG:
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[87])))
	bT = Fn5244(m, q2)
	a = m.M
	if bT == 0 {
		c = 1
		d = 86
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	ae = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ae == 0 {
		dJ = 0
		at = 86
		au = dJ
		av = dJ
		aw = bT
		ax = dJ
		goto f
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hy {
		goto aH
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hz
	if hz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aH:
	hA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hA {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hA + 1
cN:
	c1 = 86
	V = Fn5245(m, ae)
	a = m.M
	if V == 0 {
		dK = 0
		f = c1
		g = dK
		h = dK
		i = ae
		j = dK
		k = ae
		goto c
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hB {
		goto aI
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hC
	if hC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aI:
	dL = 0
	af = Fn5248(m, dL, V)
	a = m.M
	if af == dL {
		nl = c1
		nm = V
		nn = dL
		no = ae
		goto ak
	}
	dM = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[86])))
	q3 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[89])))
	q4 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[113])))
	X = Fn5247(m, af, V, hD, hD, 0, q3, q4)
	a = m.M
	if X == 0 {
		hE = 0
		f = c1
		g = V
		h = hE
		i = af
		j = hE
		k = ae
		goto c
	}
	if V == ae {
		goto cO
	}
	q5 = m.G1
	q6 = m.Env.PyDict_SetItemString(m, X, q5+79663, ae)
	a = m.M
	if !(0 <= q6) {
		f = c1
		g = V
		h = 0
		i = af
		j = X
		k = ae
		goto c
	}
cO:
	hF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hF {
		goto aJ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hG
	if hG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aJ:
	hH = 0
	aI = m.Env.PyList_New(m, hH)
	a = m.M
	if aI == 0 {
		at = 86
		au = V
		av = hH
		aw = af
		ax = X
		goto f
	}
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		f = 128
		g = V
		h = 0
		i = af
		j = X
		k = aI
		goto c
	}
	hI = 0
	c2 = 128
	hJ = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[114])))
	q8 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[115])))
	q9 = m.Env.PyDict_SetItem(m, aJ, q7, q8)
	a = m.M
	if q9 < hI {
		l = c2
		n = V
		o = hI
		p = af
		q = aJ
		r = X
		s = aI
		goto b
	}
	hK = 0
	hL = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[116])))
	rb = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[117])))
	rc = m.Env.PyDict_SetItem(m, aJ, ra, rb)
	a = m.M
	if rc < hK {
		l = c2
		n = V
		o = hK
		p = af
		q = aJ
		r = X
		s = aI
		goto b
	}
	dN = 0
	hM = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[107])))
	re = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[108])))
	rf = m.Env.PyDict_SetItem(m, aJ, rd, re)
	a = m.M
	if rf < dN {
		l = c2
		n = V
		o = dN
		p = af
		q = aJ
		r = X
		s = aI
		goto b
	}
	b7 = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[118])))
	rh = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[89])))
	ri = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[53])))
	rj = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[119])))
	aQ = Fn5249(m, b7+768528, rg, rh, ri, rj)
	a = m.M
	if aQ == 0 {
		l = c2
		n = V
		o = dN
		p = af
		q = aJ
		r = X
		s = aI
		goto b
	}
	rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	rl = m.Env.PyList_Append(m, aI, aQ)
	a = m.M
	rm = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+64)) = dO
	hN = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hN {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = hN + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = aJ
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b8 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b8 + 1
	if b8 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b8
	if b8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
y:
	rn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ro = m.G23
	rp = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[112])))
	if rn != ro {
		goto cQ
	}
	rq = m.Env.PyDict_SetItem(m, X, hO, aQ)
	a = m.M
	hP = rq
cR:
	hQ = 0
	if hQ <= hP {
		goto cS
	}
	L = aQ
	N = 128
	O = V
	P = hQ
	Q = af
	R = X
	S = aI
	goto e
cQ:
	rr = m.Env.PyObject_SetItem(m, X, hO, aQ)
	a = m.M
	hP = rr
	goto cR
cS:
	hR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hR {
		goto aK
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hS
	if hS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aK:
	hT = 0
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[86])))
	bg = Fn5250(m, af, rt, V, X, hT)
	a = m.M
	if bg == 0 {
		f = 86
		g = V
		h = hT
		i = af
		j = X
		k = aI
		goto c
	}
	ru = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	Fn5251(m, aI, bg)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hU {
		goto aL
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hV
	if hV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aL:
	hW = 0
	hX = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[53])))
	rw = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[86])))
	rx = m.Env.PyDict_SetItem(m, rv, rw, bg)
	a = m.M
	if !(hW <= rx) {
		L = bg
		N = 86
		O = V
		P = 0
		Q = af
		R = X
		S = hW
		goto e
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hY {
		goto aM
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hZ
	if hZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aM:
	h0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h0 {
		goto aN
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h1
	if h1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	h2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h2 {
		goto aO
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h3
	if h3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	h4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h4 {
		goto aP
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = h5
	if h5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	h6 = 157
	c3 = 1
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[81])))
	b9 = Fn5244(m, rz)
	a = m.M
	if b9 == 0 {
		c = c3
		d = h6
		goto a
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h7
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rB
	bU = Fn5252(m, b9, b+52, -2147483647, h7)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h8 {
		goto aQ
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = h9
	if h9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aQ:
	if bU == 0 {
		c = c3
		d = h6
		goto a
	}
	ia = 0
	ib = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[53])))
	rD = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[122])))
	rE = m.Env.PyDict_SetItem(m, rC, rD, bU)
	a = m.M
	if !(ia <= rE) {
		bq = 157
		br = bU
		bs = ia
		bt = 0
		goto l
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ic {
		goto aR
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = id
	if id != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aR:
	ie = 158
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[81])))
	ca = Fn5244(m, rG)
	a = m.M
	if ca == 0 {
		c = c3
		d = ie
		goto a
	}
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ig
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rI
	bV = Fn5252(m, ca, b+52, -2147483647, ig)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ih {
		goto aS
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ii
	if ii != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aS:
	if bV == 0 {
		c = c3
		d = ie
		goto a
	}
	ij = 0
	ik = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[53])))
	rK = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[124])))
	rL = m.Env.PyDict_SetItem(m, rJ, rK, bV)
	a = m.M
	if !(ij <= rL) {
		bq = 158
		br = bV
		bs = ij
		bt = 0
		goto l
	}
	il = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < il {
		goto aT
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = im
	if im != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aT:
	rM = m.G6
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rN
	dP = 1
	ap = m.Env.PyTuple_FromArray(m, b+48, dP)
	a = m.M
	if ap == 0 {
		c = dP
		d = 161
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < in {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = in + 1
cT:
	aK = Fn5245(m, ap)
	a = m.M
	if aK == 0 {
		kM = 161
		d3 = ap
		kN = 0
		goto ap
	}
	io = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < io {
		goto aU
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ip
	if ip != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aU:
	iq = 0
	aY = Fn5248(m, iq, aK)
	a = m.M
	if aY == 0 {
		bq = 161
		br = ap
		bs = iq
		bt = aK
		goto l
	}
	ir = 0
	dQ = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[125])))
	rO = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[89])))
	rP = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[126])))
	a4 = Fn5247(m, aY, aK, is, is, ir, rO, rP)
	a = m.M
	if a4 == 0 {
		at = 161
		au = ap
		av = ir
		aw = aY
		ax = aK
		goto f
	}
	if aK == ap {
		goto cU
	}
	it = 0
	rQ = m.G1
	rR = m.Env.PyDict_SetItemString(m, a4, rQ+79663, ap)
	a = m.M
	if !(it <= rR) {
		L = a4
		N = 161
		O = ap
		P = 0
		Q = aY
		R = aK
		S = it
		goto e
	}
cU:
	iu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iu {
		goto aV
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iv
	if iv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aV:
	iw = 161
	dR = 0
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[125])))
	bA = Fn5250(m, aY, rT, aK, a4, dR)
	a = m.M
	if bA == dR {
		nf = a4
		ng = iw
		nh = aY
		ni = aK
		nj = dR
		goto al
	}
	rU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	ix = 0
	iy = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[53])))
	rW = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[125])))
	rX = m.Env.PyDict_SetItem(m, rV, rW, bA)
	a = m.M
	if !(ix <= rX) {
		L = a4
		N = iw
		O = bA
		P = 0
		Q = aY
		R = aK
		S = ix
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iz {
		goto aW
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iA
	if iA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aW:
	iB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iB {
		goto aX
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iC
	if iC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aX:
	iD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iD {
		goto aY
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iE
	if iE != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aY:
	iF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iF {
		goto aZ
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iG
	if iG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aZ:
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[125])))
	bW = Fn5244(m, rZ)
	a = m.M
	if bW == 0 {
		c = dP
		d = 167
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
	ag = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ag == 0 {
		cJ = 167
		cK = 0
		cL = bW
		goto v
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iH {
		goto a0
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iI
	if iI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a0:
	iJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iJ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = iJ + 1
cV:
	aL = Fn5245(m, ag)
	a = m.M
	if aL == 0 {
		iK = 0
		at = 167
		au = iK
		av = iK
		aw = ag
		ax = ag
		goto f
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iL {
		goto a1
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iM
	if iM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a1:
	cb = 167
	iN = 0
	aZ = Fn5248(m, iN, aL)
	a = m.M
	if aZ != 0 {
		goto cC
	}
	iO = aL
	iP = cb
	iQ = ag
	iR = iN
	goto cy
aq:
	iU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iU {
		goto a2
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iV
	if iV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a2:
	dU = 0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[88])))
	bB = Fn5250(m, aZ, r5, aL, a5, dU)
	a = m.M
	if bB == dU {
		m3 = aL
		m4 = cb
		m5 = a5
		m6 = aZ
		m7 = dU
		goto am
	}
	r6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	iW = 0
	iX = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[53])))
	r8 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[88])))
	r9 = m.Env.PyDict_SetItem(m, r7, r8, bB)
	a = m.M
	if !(iW <= r9) {
		L = aL
		N = cb
		O = a5
		P = 0
		Q = bB
		R = aZ
		S = iW
		goto e
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iY {
		goto a3
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iZ
	if iZ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
a3:
	i0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < i0 {
		goto a4
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = i1
	if i1 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a4:
	i2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i2 {
		goto a5
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i3
	if i3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a5:
	i4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < i4 {
		goto a6
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = i5
	if i5 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a6:
	sa = m.G8
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sb
	dV = 1
	ah = m.Env.PyTuple_FromArray(m, b+48, dV)
	a = m.M
	if ah == 0 {
		c = dV
		d = 174
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i6 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = i6 + 1
cW:
	c4 = 174
	B = Fn5245(m, ah)
	a = m.M
	if B == 0 {
		c5 = 0
		L = ah
		N = c4
		O = c5
		P = c5
		Q = c5
		R = ah
		S = c5
		goto e
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i7 {
		goto a7
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i8
	if i8 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a7:
	i9 = 0
	C = Fn5248(m, i9, B)
	a = m.M
	if C == 0 {
		m9 = ah
		na = c4
		nb = B
		nc = 0
		nd = i9
		goto cz
	}
	c6 = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[127])))
	sc = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[89])))
	e = Fn5247(m, C, B, jb, jb, c6, sc, c6)
	a = m.M
	if e == c6 {
		m3 = ah
		m4 = c4
		m5 = B
		m6 = C
		m7 = c6
		goto am
	}
	if B == ah {
		goto cX
	}
	jc = 0
	sd = m.G1
	se = m.Env.PyDict_SetItemString(m, e, sd+79663, ah)
	a = m.M
	if !(jc <= se) {
		L = ah
		N = c4
		O = B
		P = 0
		Q = e
		R = C
		S = jc
		goto e
	}
cX:
	jd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jd {
		goto a8
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = je
	if je != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a8:
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		at = 175
		au = B
		av = 0
		aw = e
		ax = C
		goto f
	}
	dW = 0
	dX = 175
	sf = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[128])))
	sh = m.G5
	si = m.Env.PyDict_SetItem(m, aR, sg, sh)
	a = m.M
	if !(dW <= si) {
		L = aR
		N = dX
		O = B
		P = 0
		Q = e
		R = C
		S = dW
		goto e
	}
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		L = aR
		N = dX
		O = B
		P = 0
		Q = e
		R = C
		S = dW
		goto e
	}
	jf = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[129])))
	sk = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[130])))
	sl = m.Env.PyDict_SetItem(m, aS, sj, sk)
	a = m.M
	if sl < 0 {
		goto s
	}
	jg = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[128])))
	sn = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[131])))
	so = m.Env.PyDict_SetItem(m, aS, sm, sn)
	a = m.M
	if so < 0 {
		goto s
	}
	jh = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[107])))
	sq = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[108])))
	sr = m.Env.PyDict_SetItem(m, aS, sp, sq)
	a = m.M
	if sr < 0 {
		goto s
	}
	cc = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[132])))
	st = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[89])))
	su = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[53])))
	sv = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[133])))
	a0 = Fn5249(m, cc+768544, ss, st, su, sv)
	a = m.M
	if a0 == 0 {
		goto s
	}
	sw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+68)) = aR
	ji = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ji {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ji + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(a0)+76)) = aS
	jj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jj {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = jj + 1
cZ:
	jk = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jk {
		goto a9
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jl
	if jl != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a9:
	jm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jm {
		goto ba
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jn
	if jn != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ba:
	sx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sy = m.G23
	sz = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[112])))
	if sx != sy {
		goto c0
	}
	sA = m.Env.PyDict_SetItem(m, e, jo, a0)
	a = m.M
	jp = sA
c1:
	jq = 0
	if jq <= jp {
		goto c2
	}
	l = 175
	n = B
	o = jq
	p = e
	q = a0
	r = C
	s = 0
	goto b
c0:
	sB = m.Env.PyObject_SetItem(m, e, jo, a0)
	a = m.M
	jp = sB
	goto c1
c2:
	jr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jr {
		goto bb
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = js
	if js != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bb:
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		at = 190
		au = B
		av = 0
		aw = e
		ax = C
		goto f
	}
	dY = 0
	jt = 190
	ju = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[107])))
	sD = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[130])))
	sE = m.Env.PyDict_SetItem(m, a6, sC, sD)
	a = m.M
	if sE < dY {
		da = jt
		db = dY
		dc = a6
		goto t
	}
	cd = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[134])))
	sG = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[89])))
	sH = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[53])))
	sI = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[135])))
	a7 = Fn5249(m, cd+768560, sF, sG, sH, sI)
	a = m.M
	if a7 == 0 {
		da = jt
		db = dY
		dc = a6
		goto t
	}
	sJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = a6
	ce = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ce {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ce + 1
	if ce == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ce
	if ce != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	sK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sL = m.G23
	sM = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[129])))
	if sK != sL {
		goto c3
	}
	sN = m.Env.PyDict_SetItem(m, e, jv, a7)
	a = m.M
	jw = sN
c4:
	jx = 0
	if jx <= jw {
		goto c5
	}
	f = 190
	g = B
	h = jx
	i = e
	j = C
	k = a7
	goto c
c3:
	sO = m.Env.PyObject_SetItem(m, e, jv, a7)
	a = m.M
	jw = sO
	goto c4
c5:
	jy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jy {
		goto bc
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jz
	if jz != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bc:
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		at = 193
		au = B
		av = 0
		aw = e
		ax = C
		goto f
	}
	jA = 193
	jB = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[107])))
	sQ = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[94])))
	sR = m.Env.PyDict_SetItem(m, a8, sP, sQ)
	a = m.M
	if !(0 <= sR) {
		f = jA
		g = B
		h = 0
		i = e
		j = C
		k = a8
		goto c
	}
	cf = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[136])))
	sT = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[89])))
	sU = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[53])))
	sV = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[137])))
	a9 = Fn5249(m, cf+768576, sS, sT, sU, sV)
	a = m.M
	if a9 == 0 {
		f = jA
		g = B
		h = 0
		i = e
		j = C
		k = a8
		goto c
	}
	sW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+76)) = a8
	cg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cg {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cg + 1
	if cg == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	sX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sY = m.G23
	sZ = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[138])))
	if sX != sY {
		goto c6
	}
	s0 = m.Env.PyDict_SetItem(m, e, jC, a9)
	a = m.M
	jD = s0
c7:
	jE = 0
	if jE <= jD {
		goto c8
	}
	l = 193
	n = B
	o = jE
	p = e
	q = a9
	r = C
	s = 0
	goto b
c6:
	s1 = m.Env.PyObject_SetItem(m, e, jC, a9)
	a = m.M
	jD = s1
	goto c7
c8:
	jF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jF {
		goto bd
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jG
	if jG != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bd:
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		at = 204
		au = B
		av = 0
		aw = e
		ax = C
		goto f
	}
	dZ = 0
	jH = 204
	jI = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[107])))
	s3 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[94])))
	s4 = m.Env.PyDict_SetItem(m, ba, s2, s3)
	a = m.M
	if s4 < dZ {
		da = jH
		db = dZ
		dc = ba
		goto t
	}
	ch = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[139])))
	s6 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[89])))
	s7 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[53])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[140])))
	bb = Fn5249(m, ch+768592, s5, s6, s7, s8)
	a = m.M
	if bb == 0 {
		da = jH
		db = dZ
		dc = ba
		goto t
	}
	s9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = ba
	ci = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ci {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ci + 1
	if ci == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
B:
	ta = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tb = m.G23
	tc = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[141])))
	if ta != tb {
		goto c9
	}
	td = m.Env.PyDict_SetItem(m, e, jJ, bb)
	a = m.M
	jK = td
da:
	jL = 0
	if jL <= jK {
		goto db
	}
	f = 204
	g = B
	h = jL
	i = e
	j = C
	k = bb
	goto c
c9:
	te = m.Env.PyObject_SetItem(m, e, jJ, bb)
	a = m.M
	jK = te
	goto da
db:
	jM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jM {
		goto be
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jN
	if jN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
be:
	jO = 0
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[127])))
	bC = Fn5250(m, C, tg, B, e, jO)
	a = m.M
	if bC == 0 {
		at = 174
		au = B
		av = jO
		aw = e
		ax = C
		goto f
	}
	th = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	jP = 0
	jQ = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[53])))
	tj = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[127])))
	tk = m.Env.PyDict_SetItem(m, ti, tj, bC)
	a = m.M
	if !(jP <= tk) {
		f = 174
		g = B
		h = jP
		i = e
		j = C
		k = bC
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jR {
		goto bf
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jS
	if jS != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bf:
	jT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jT {
		goto bg
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jU
	if jU != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bg:
	jV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jV {
		goto bh
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jW
	if jW != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bh:
	jX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jX {
		goto bi
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jY
	if jY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bi:
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[127])))
	bX = Fn5244(m, tm)
	a = m.M
	if bX == 0 {
		c = dV
		d = 212
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bX
	jZ = 212
	ai = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ai == 0 {
		j0 = 0
		bq = jZ
		br = bX
		bs = j0
		bt = j0
		goto l
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < j1 {
		goto bj
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = j2
	if j2 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bj:
	j3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < j3 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = j3 + 1
dc:
	D = Fn5245(m, ai)
	a = m.M
	if D == 0 {
		bq = jZ
		br = ai
		bs = 0
		bt = ai
		goto l
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < j4 {
		goto bk
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = j5
	if j5 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bk:
	j6 = 212
	j7 = 0
	I = Fn5248(m, j7, D)
	a = m.M
	if I == j7 {
		mZ = j6
		m0 = D
		m1 = ai
		goto an
	}
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[142])))
	ka = 0
	tn = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[89])))
	E = Fn5247(m, I, D, j9, j9, ka, tn, ka)
	a = m.M
	if E == 0 {
		at = j6
		au = I
		av = 0
		aw = D
		ax = ai
		goto f
	}
	if D == ai {
		goto dd
	}
	kb = 0
	to = m.G1
	tp = m.Env.PyDict_SetItemString(m, E, to+79663, ai)
	a = m.M
	if !(kb <= tp) {
		f = 212
		g = I
		h = kb
		i = D
		j = ai
		k = E
		goto c
	}
dd:
	kc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kc {
		goto bl
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kd
	if kd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bl:
	d0 = 0
	aj = m.Env.PyList_New(m, d0)
	a = m.M
	if aj == 0 {
		f = 212
		g = I
		h = d0
		i = D
		j = 0
		k = E
		goto c
	}
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		f = 213
		g = I
		h = d0
		i = D
		j = aj
		k = E
		goto c
	}
	ke = 0
	bh = 213
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[143])))
	ts = m.G5
	tt = m.Env.PyDict_SetItem(m, ak, tr, ts)
	a = m.M
	if tt < ke {
		l = bh
		n = I
		o = ke
		p = D
		q = ak
		r = aj
		s = E
		goto b
	}
	d1 = 0
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[128])))
	tw = m.G5
	tx = m.Env.PyDict_SetItem(m, ak, tv, tw)
	a = m.M
	if tx < d1 {
		l = bh
		n = I
		o = d1
		p = D
		q = ak
		r = aj
		s = E
		goto b
	}
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		l = bh
		n = I
		o = d1
		p = D
		q = ak
		r = aj
		s = E
		goto b
	}
	kf = 0
	kg = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[129])))
	tz = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[130])))
	tA = m.Env.PyDict_SetItem(m, aq, ty, tz)
	a = m.M
	if tA < kf {
		u = aq
		v = bh
		w = I
		x = kf
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	kh = 0
	ki = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[143])))
	tC = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[77])))
	tD = m.Env.PyDict_SetItem(m, aq, tB, tC)
	a = m.M
	if tD < kh {
		u = aq
		v = bh
		w = I
		x = kh
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	kj = 0
	kk = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[128])))
	tF = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[131])))
	tG = m.Env.PyDict_SetItem(m, aq, tE, tF)
	a = m.M
	if tG < kj {
		u = aq
		v = bh
		w = I
		x = kj
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	kl = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[107])))
	tI = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[108])))
	tJ = m.Env.PyDict_SetItem(m, aq, tH, tI)
	a = m.M
	if !(0 <= tJ) {
		u = aq
		v = bh
		w = I
		x = 0
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	cj = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[144])))
	tL = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[89])))
	tM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[53])))
	tN = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[145])))
	aT = Fn5249(m, cj+768608, tK, tL, tM, tN)
	a = m.M
	if aT == 0 {
		u = aq
		v = bh
		w = I
		x = 0
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	tO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	tP = m.Env.PyList_Append(m, aj, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+68)) = ak
	km = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < km {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = km + 1
de:
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = aq
	kn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kn {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = kn + 1
df:
	ko = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ko {
		goto bm
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kp
	if kp != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bm:
	kq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kq {
		goto bn
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kr
	if kr != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bn:
	tQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	tR = m.G23
	tS = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[112])))
	if tQ != tR {
		goto dg
	}
	tT = m.Env.PyDict_SetItem(m, E, ks, aT)
	a = m.M
	kt = tT
dh:
	if 0 <= kt {
		goto di
	}
	f = 213
	g = I
	h = aT
	i = D
	j = aj
	k = E
	goto c
dg:
	tU = m.Env.PyObject_SetItem(m, E, ks, aT)
	a = m.M
	kt = tU
	goto dh
di:
	ku = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ku {
		goto bo
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kv
	if kv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bo:
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[142])))
	bi = Fn5250(m, I, tW, D, E, 0)
	a = m.M
	if bi == 0 {
		f = 212
		g = I
		h = 0
		i = D
		j = aj
		k = E
		goto c
	}
	tX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	Fn5251(m, aj, bi)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kw {
		goto bp
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kx
	if kx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bp:
	ky = 0
	kz = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[53])))
	tZ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[142])))
	t0 = m.Env.PyDict_SetItem(m, tY, tZ, bi)
	a = m.M
	if !(ky <= t0) {
		f = 212
		g = I
		h = bi
		i = D
		j = ky
		k = E
		goto c
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kA {
		goto bq
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kB
	if kB != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bq:
	kC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kC {
		goto br
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kD
	if kD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
br:
	kE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kE {
		goto bs
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kF
	if kF != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bs:
	kG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kG {
		goto bt
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kH
	if kH != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bt:
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[127])))
	bY = Fn5244(m, t2)
	a = m.M
	if bY == 0 {
		c = 1
		d = 224
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	kI = 224
	d2 = 0
	ar = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ar == d2 {
		mZ = kI
		m0 = bY
		m1 = d2
		goto an
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kJ {
		goto bu
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kK
	if kK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bu:
	kL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kL {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = kL + 1
dj:
	F = Fn5245(m, ar)
	a = m.M
	if F != 0 {
		goto cA
	}
	kM = kI
	d3 = ar
	kN = d2
	goto ap
cB:
	d4 = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[146])))
	t3 = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[89])))
	J = Fn5247(m, Y, F, kS, kS, d4, t3, d4)
	a = m.M
	if J == 0 {
		f = 224
		g = ar
		h = 0
		i = Y
		j = d4
		k = F
		goto c
	}
	if F == ar {
		goto dk
	}
	kT = 0
	t4 = m.G1
	t5 = m.Env.PyDict_SetItemString(m, J, t4+79663, ar)
	a = m.M
	if !(kT <= t5) {
		f = 224
		g = ar
		h = J
		i = Y
		j = kT
		k = F
		goto c
	}
dk:
	kU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kU {
		goto bv
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kV
	if kV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bv:
	aA = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aA == 0 {
		kW = 0
		f = 224
		g = kW
		h = J
		i = Y
		j = kW
		k = F
		goto c
	}
	d5 = 225
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		f = d5
		g = aA
		h = J
		i = Y
		j = 0
		k = F
		goto c
	}
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[128])))
	t8 = m.G5
	t9 = m.Env.PyDict_SetItem(m, aE, t7, t8)
	a = m.M
	if t9 < 0 {
		f = d5
		g = aA
		h = J
		i = Y
		j = aE
		k = F
		goto c
	}
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		f = d5
		g = aA
		h = J
		i = Y
		j = aE
		k = F
		goto c
	}
	c7 = 225
	kX = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[129])))
	ub = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[130])))
	uc = m.Env.PyDict_SetItem(m, aF, ua, ub)
	a = m.M
	if uc < 0 {
		L = aF
		N = c7
		O = aA
		P = J
		Q = Y
		R = aE
		S = F
		goto e
	}
	kY = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[128])))
	ue = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[131])))
	uf = m.Env.PyDict_SetItem(m, aF, ud, ue)
	a = m.M
	if uf < 0 {
		L = aF
		N = c7
		O = aA
		P = J
		Q = Y
		R = aE
		S = F
		goto e
	}
	kZ = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[107])))
	uh = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[108])))
	ui = m.Env.PyDict_SetItem(m, aF, ug, uh)
	a = m.M
	if ui < 0 {
		L = aF
		N = c7
		O = aA
		P = J
		Q = Y
		R = aE
		S = F
		goto e
	}
	ck = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[147])))
	uk = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[89])))
	ul = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[53])))
	um = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[148])))
	aU = Fn5249(m, ck+768624, uj, uk, ul, um)
	a = m.M
	if aU == 0 {
		L = aF
		N = c7
		O = aA
		P = J
		Q = Y
		R = aE
		S = F
		goto e
	}
	un = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	uo = m.Env.PyList_Append(m, aA, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+68)) = aE
	k0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < k0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = k0 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = aF
	k1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k1 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = k1 + 1
dm:
	k2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < k2 {
		goto bw
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = k3
	if k3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bw:
	k4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k4 {
		goto bx
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = k5
	if k5 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bx:
	up = *(*int32)(unsafe.Add(a, uint32(J)+4))
	uq = m.G23
	ur = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[112])))
	if up != uq {
		goto dn
	}
	us = m.Env.PyDict_SetItem(m, J, k6, aU)
	a = m.M
	k7 = us
do:
	k8 = 0
	if k8 <= k7 {
		goto dp
	}
	l = 225
	n = aA
	o = J
	p = Y
	q = aU
	r = k8
	s = F
	goto b
dn:
	ut = m.Env.PyObject_SetItem(m, J, k6, aU)
	a = m.M
	k7 = ut
	goto do
dp:
	k9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < k9 {
		goto by
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = la
	if la != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
by:
	lb = 0
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[146])))
	bj = Fn5250(m, Y, uv, F, J, lb)
	a = m.M
	if bj == 0 {
		f = 224
		g = aA
		h = J
		i = Y
		j = lb
		k = F
		goto c
	}
	uw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	Fn5251(m, aA, bj)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lc {
		goto bz
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ld
	if ld != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bz:
	le = 0
	lf = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[53])))
	uy = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[146])))
	uz = m.Env.PyDict_SetItem(m, ux, uy, bj)
	a = m.M
	if !(le <= uz) {
		l = 224
		n = 0
		o = J
		p = Y
		q = bj
		r = le
		s = F
		goto b
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lg {
		goto bA
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lh
	if lh != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bA:
	li = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < li {
		goto bB
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lj
	if lj != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bB:
	lk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lk {
		goto bC
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ll
	if ll != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bC:
	lm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lm {
		goto bD
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ln
	if ln != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bD:
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[127])))
	bZ = Fn5244(m, uB)
	a = m.M
	if bZ == 0 {
		c = 1
		d = 234
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ
	lo = 0
	lp = 234
	al = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if al == 0 {
		eg = lp
		eh = 0
		ei = lo
		ej = bZ
		goto w
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lq {
		goto bE
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = lr
	if lr != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bE:
	ls = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ls {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ls + 1
dq:
	G = Fn5245(m, al)
	a = m.M
	if G == 0 {
		lt = 0
		f = lp
		g = lt
		h = lt
		i = al
		j = lo
		k = al
		goto c
	}
	lu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lu {
		goto bF
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lv
	if lv != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bF:
	lw = 0
	Z = Fn5248(m, lw, G)
	a = m.M
	if Z == 0 {
		at = 234
		au = lw
		av = G
		aw = al
		ax = 0
		goto f
	}
	d6 = 0
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[149])))
	uC = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[89])))
	K = Fn5247(m, Z, G, ly, ly, d6, uC, d6)
	a = m.M
	if K == 0 {
		f = 234
		g = 0
		h = G
		i = al
		j = d6
		k = Z
		goto c
	}
	if G == al {
		goto dr
	}
	lz = 0
	uD = m.G1
	uE = m.Env.PyDict_SetItemString(m, K, uD+79663, al)
	a = m.M
	if !(lz <= uE) {
		l = 234
		n = 0
		o = G
		p = al
		q = K
		r = lz
		s = Z
		goto b
	}
dr:
	lA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lA {
		goto bG
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lB
	if lB != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bG:
	d7 = 0
	d8 = 234
	aB = m.Env.PyList_New(m, d7)
	a = m.M
	if aB == 0 {
		lC = 0
		l = d8
		n = lC
		o = G
		p = lC
		q = K
		r = d7
		s = Z
		goto b
	}
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		l = 235
		n = 0
		o = G
		p = aB
		q = K
		r = d7
		s = Z
		goto b
	}
	lD = 0
	uF = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[143])))
	uH = m.G5
	uI = m.Env.PyDict_SetItem(m, aC, uG, uH)
	a = m.M
	if uI < lD {
		ef = lD
		goto C
	}
	d9 = 0
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[128])))
	uL = m.G5
	uM = m.Env.PyDict_SetItem(m, aC, uK, uL)
	a = m.M
	if uM < d9 {
		ef = d9
		goto C
	}
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		ef = d9
		goto C
	}
	lE = 0
	lF = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[129])))
	uO = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[130])))
	uP = m.Env.PyDict_SetItem(m, as, uN, uO)
	a = m.M
	if lE <= uP {
		goto ds
	}
	u = as
	v = 235
	w = aC
	x = G
	y = aB
	t = K
	z = lE
	A = Z
	goto d
C:
	l = 235
	n = aC
	o = G
	p = aB
	q = K
	r = ef
	s = Z
	goto b
ds:
	lG = 0
	lH = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[143])))
	uR = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[77])))
	uS = m.Env.PyDict_SetItem(m, as, uQ, uR)
	a = m.M
	if !(lG <= uS) {
		u = as
		v = 235
		w = aC
		x = G
		y = aB
		t = K
		z = lG
		A = Z
		goto d
	}
	lI = 0
	lJ = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[128])))
	uU = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[131])))
	uV = m.Env.PyDict_SetItem(m, as, uT, uU)
	a = m.M
	if !(lI <= uV) {
		u = as
		v = 235
		w = aC
		x = G
		y = aB
		t = K
		z = lI
		A = Z
		goto d
	}
	ea = 0
	lK = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[107])))
	uX = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[108])))
	uY = m.Env.PyDict_SetItem(m, as, uW, uX)
	a = m.M
	if !(ea <= uY) {
		u = as
		v = 235
		w = aC
		x = G
		y = aB
		t = K
		z = ea
		A = Z
		goto d
	}
	cl = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[150])))
	u0 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[89])))
	u1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[53])))
	u2 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[151])))
	aV = Fn5249(m, cl+768640, uZ, u0, u1, u2)
	a = m.M
	if aV == 0 {
		u = as
		v = 235
		w = aC
		x = G
		y = aB
		t = K
		z = ea
		A = Z
		goto d
	}
	u3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	u4 = m.Env.PyList_Append(m, aB, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+68)) = aC
	lL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lL {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = lL + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = as
	lM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lM {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = lM + 1
du:
	lN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lN {
		goto bH
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lO
	if lO != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bH:
	lP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lP {
		goto bI
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lQ
	if lQ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bI:
	u5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	u6 = m.G23
	u7 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[112])))
	if u5 != u6 {
		goto dv
	}
	u8 = m.Env.PyDict_SetItem(m, K, lR, aV)
	a = m.M
	lS = u8
dw:
	lT = 0
	if lT <= lS {
		goto dx
	}
	l = 235
	n = lT
	o = G
	p = aB
	q = K
	r = aV
	s = Z
	goto b
dv:
	u9 = m.Env.PyObject_SetItem(m, K, lR, aV)
	a = m.M
	lS = u9
	goto dw
dx:
	lU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lU {
		goto bJ
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = lV
	if lV != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bJ:
	lW = 0
	va = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[149])))
	bk = Fn5250(m, Z, vb, G, K, lW)
	a = m.M
	if bk == 0 {
		l = d8
		n = 0
		o = G
		p = aB
		q = K
		r = lW
		s = Z
		goto b
	}
	vc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	Fn5251(m, aB, bk)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lX {
		goto bK
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lY
	if lY != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bK:
	lZ = 0
	l1 = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[53])))
	ve = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[149])))
	vf = m.Env.PyDict_SetItem(m, vd, ve, bk)
	a = m.M
	if !(lZ <= vf) {
		l = d8
		n = lZ
		o = G
		p = 0
		q = K
		r = bk
		s = Z
		goto b
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < l2 {
		goto bL
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = l3
	if l3 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bL:
	l4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < l4 {
		goto bM
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = l5
	if l5 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bM:
	l6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < l6 {
		goto bN
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = l7
	if l7 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bN:
	l8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < l8 {
		goto bO
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = l9
	if l9 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bO:
	vg = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[125])))
	b0 = Fn5244(m, vh)
	a = m.M
	if b0 == 0 {
		n2 = 246
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b0
	am = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if am == 0 {
		dd = b0
		de = 246
		goto M
	}
	ma = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ma {
		goto bP
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = mb
	if mb != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bP:
	mc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < mc {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = mc + 1
dy:
	aN = Fn5245(m, am)
	a = m.M
	if aN == 0 {
		eg = 246
		eh = am
		ei = 0
		ej = am
		goto w
	}
	md = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < md {
		goto bQ
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = me
	if me != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bQ:
	mf = 0
	c8 = 246
	bc = Fn5248(m, mf, aN)
	a = m.M
	if bc == 0 {
		eb = 0
		l = c8
		n = eb
		o = mf
		p = eb
		q = aN
		r = eb
		s = am
		goto b
	}
	mg = 0
	ec = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[152])))
	vi = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[89])))
	vj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[153])))
	bl = Fn5247(m, bc, aN, mh, mh, mg, vi, vj)
	a = m.M
	if bl == 0 {
		mi = 0
		l = c8
		n = mi
		o = bc
		p = mi
		q = aN
		r = mg
		s = am
		goto b
	}
	if aN == am {
		goto dz
	}
	mj = 0
	vk = m.G1
	vl = m.Env.PyDict_SetItemString(m, bl, vk+79663, am)
	a = m.M
	if vl < mj {
		mW = mj
		mX = am
		goto bR
	}
dz:
	mk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < mk {
		goto bS
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ml
	if ml != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bS:
	mm = 0
	vm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[152])))
	bD = Fn5250(m, bc, vn, aN, bl, mm)
	a = m.M
	if bD != 0 {
		goto dA
	}
	cm = c8
	cn = mm
	co = bc
	cp = aN
	cq = bl
	goto m
bR:
	l = c8
	n = mW
	o = bc
	p = 0
	q = aN
	r = bl
	s = mX
	goto b
dA:
	vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	mn = 0
	mo = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[53])))
	vq = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[152])))
	vr = m.Env.PyDict_SetItem(m, vp, vq, bD)
	a = m.M
	if vr < mn {
		mW = mn
		mX = bD
		goto bR
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mp {
		goto bT
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mq
	if mq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bT:
	mr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mr {
		goto bU
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ms
	if ms != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bU:
	mt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mt {
		goto bV
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mu
	if mu != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bV:
	mv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < mv {
		goto bW
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = mw
	if mw != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bW:
	vs = m.G63
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vt
	mx = 1
	an = m.Env.PyTuple_FromArray(m, b+48, mx)
	a = m.M
	if an == 0 {
		c = mx
		d = 252
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < my {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = my + 1
dB:
	c9 = 252
	aM = Fn5245(m, an)
	a = m.M
	if aM == 0 {
		mz = 0
		cm = c9
		cn = mz
		co = an
		cp = an
		cq = mz
		goto m
	}
	mA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mA {
		goto bX
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = mB
	if mB != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bX:
	mC = 0
	a1 = Fn5248(m, mC, aM)
	a = m.M
	if a1 == 0 {
		cm = c9
		cn = mC
		co = 0
		cp = an
		cq = aM
		goto m
	}
	ed = 0
	ee = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[154])))
	vu = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[89])))
	vv = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[155])))
	bd = Fn5247(m, a1, aM, mD, mD, ed, vu, vv)
	a = m.M
	if bd == ed {
		cm = c9
		cn = ed
		co = a1
		cp = an
		cq = aM
		goto m
	}
	if aM == an {
		goto dC
	}
	mE = 0
	vw = m.G1
	vx = m.Env.PyDict_SetItemString(m, bd, vw+79663, an)
	a = m.M
	if !(mE <= vx) {
		l = c9
		n = mE
		o = a1
		p = 0
		q = an
		r = aM
		s = bd
		goto b
	}
dC:
	mF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mF {
		goto bY
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = mG
	if mG != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bY:
	mH = 0
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[154])))
	bE = Fn5250(m, a1, vz, aM, bd, mH)
	a = m.M
	if bE == 0 {
		f = 252
		g = mH
		h = a1
		i = 0
		j = aM
		k = bd
		goto c
	}
	vA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	mI = 0
	mJ = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[53])))
	vC = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[154])))
	vD = m.Env.PyDict_SetItem(m, vB, vC, bE)
	a = m.M
	if !(mI <= vD) {
		l = 252
		n = mI
		o = a1
		p = 0
		q = bE
		r = aM
		s = bd
		goto b
	}
	mK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mK {
		goto bZ
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mL
	if mL != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bZ:
	mM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mM {
		goto b0
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mN
	if mN != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b0:
	mO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mO {
		goto b1
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mP
	if mP != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
b1:
	mQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < mQ {
		goto b2
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = mR
	if mR != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
b2:
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		goto g
	}
	mS = 0
	mT = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[53])))
	vF = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[156])))
	vG = m.Env.PyDict_SetItem(m, vE, vF, b1)
	a = m.M
	if !(mS <= vG) {
		cJ = 1
		cK = mS
		cL = b1
		goto v
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < mU {
		goto i
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = mV
	if mV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto i
b7:
	vO = m.Env.PyErr_Occurred(m)
	a = m.M
	if vO != 0 {
		goto i
	}
	vP = m.G1
	vQ = m.G3
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	m.Env.PyErr_SetString(m, vR, vP+18599)
	a = m.M
	goto i
b9:
	og = 0
	goto ca
}
func Fn6010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, gW, b, gX, d, aR, aS, b5, aT, b6, gY, gZ, g0, aU, b7, g1 int32
	var aV, b8, g2, g3, b9, g4, g5, g6, g7, ca, g8, g9, ha, hb, aW, cb int32
	var hc, aX, cc, hd, aY, cd, he, aZ, ce, hf, a0, cf, hg, a1, cg, hh int32
	var a2, ch, hi, hj, ci, hk, hl, hm, hn, cj, ho, hp, hq, hr, ck, hs int32
	var ht, hu, hv, cl, hw, hx, hy, hz, cm, hA, hB, hC, hD, cn, hE, hF int32
	var hG, hH, co, hI, hJ, hK, hL, cp, hM, hN, hO, a3, cq, hP, a4, cr int32
	var hQ, a5, cs, hR, a6, ct, hS, a7, cu, hT, a8, cv, hU, a9, cw, hV int32
	var ba, cx, hW, bb, cy, hX, bc, cz, hY, bd, cA, hZ, h0, cB, h1, h2 int32
	var h3, be, cC, h4, h5, cD, h6, h7, cE, aq, cF, bf, h8, ar, h9, ia int32
	var ib, as, cG, cH, bg, cI, ic, cJ, bh, cK, id, bi, cL, ie, ig, cM int32
	var ih, ii, ij, ik, cN, il, im, in, io, bj, cO, ip, bk, cP, iq, bl int32
	var cQ, ir, bm, cR, is, bn, cS, it, bo, cT, iu, bp, cU, iv, iw, cV int32
	var ix, iy, iz, iA, cW, iB, iC, iD, iE, cX, iF, iG, iH, iI, cY, iJ int32
	var iK, iL, iM, cZ, iN, iO, iP, iQ, c0, iR, iS, iT, iU, c1, iV, iW int32
	var iX, iY, c2, iZ, i0, i1, bq, c3, i2, br, c4, i3, bs, c5, i4, bt int32
	var c6, i5, bu, c7, i6, bv, c8, i7, bw, c9, i8, bx, da, i9, by, db int32
	var ja, bz, dc, jb, bA, dd, jc, jd, de, je, jf, jg, bB, df, jh, ji int32
	var dg, jj, jk, dh, at, di, au, dj, jl, dk, Z, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, av, E, jw, jx, jy, jz, jA, jB, jC, jD, e int32
	var jE, z, dl, dm, jF, jG, jH, k, f, dn, do, dp, jI, dq, jJ, dr int32
	var jK, N, jL, ds, dt, du, jM, jN, jO, bC, aw, dv, dw, dx, dy, jP int32
	var dz, dA, jQ, dB, jR, dC, jS, jT, dD, bD, dE, jU, bE, jV, aa, dF int32
	var dG, dH, jW, jX, jY, bF, jZ, bG, ab, dI, dJ, dK, j0, bH, j1, ac int32
	var dL, dM, j2, j3, j4, dN, C, j5, dO, j6, dP, j7, j8, A, dQ, dR int32
	var dS, dT, j9, bI, ka, ad, dU, dV, kb, kc, kd, dW, I, ke, kf, ax int32
	var bJ, dX, dY, dZ, d0, O, d1, d2, d3, bK, kg, kh, ae, d4, ay, az int32
	var d5, d6, d7, d8, bL, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ki int32
	var ej, kj, ek, kk, kl, el, em, km, en, kn, eo, ko, kp, ep, eq, kq int32
	var er, kr, es, ks, kt, et, eu, c, ku, kv, kw, ev, kx, ky, kz, ew int32
	var kA, kB, kC, ex, kD, kE, kF, ey, kG, kH, kI, ez, kJ, kK, kL, eA int32
	var kM, kN, kO, eB, kP, kQ, kR, eC, kS, kT, kU, eD, kV, kW, kX, eE int32
	var kY, kZ, k0, eF, k1, k2, k3, eG, k4, k5, k6, eH, k7, k8, k9, eI int32
	var la, lb, lc, eJ, ld, le, lf, eK, lg, lh, li, eL, lj, lk, ll, eM int32
	var lm, ln, lo, eN, lp, lq, lr, ls, lt, lu, F, eO, bM, lv, eP, lw int32
	var eQ, lx, ly, B, eR, eS, lz, lA, bN, lB, lC, bO, bP, eT, eU, eV int32
	var eW, aA, P, eX, eY, bQ, lD, lE, af, eZ, aB, bR, e0, e1, bS, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, lF, lG, lH, fc, lI, lJ, Q int32
	var fd, fe, ff, fg, lK, fh, fi, fj, fk, fl, lL, lM, fm, fn, fo, g int32
	var fp, lN, lO, R, fq, fr, fs, ft, lP, fu, fv, fw, fx, fy, fz, fA int32
	var fB, i, j, fC, S, lQ, lR, lS, fD, lT, lU, lV, fE, lW, lX, lY int32
	var fF, lZ, l4, l5, fG, l6, l7, l8, bT, l9, ma, mb, aC, fH, fI, fJ int32
	var fK, mc, md, me, mf, fL, fM, fN, fO, fP, fQ, bU, J, fR, mg, mh int32
	var mi, fS, fT, ag, D, mj, fU, bV, ah, ai, fV, mk, aD, fW, aj, ml int32
	var mm, T, fX, fY, mn, fZ, f0, G, mo, mp, mq, f1, ak, mr, ms, H int32
	var f2, f3, f4, aE, mt, f5, mu, f6, mv, mw, K, f7, f8, U, mx, my int32
	var aF, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, bW, bX, bY, aG, bZ int32
	var gj, gk, b0, b1, h, gl, t, u, o, v, w, x, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, b2, V, W, gw, gx, gy, gz, al, am, an, ao int32
	var ap, gA, l, p, q, n, r, s, y, aH, gB, gC, gD, gE, gF, gG int32
	var aI, gH, gI, gJ, b3, aJ, aK, aL, aM, aN, gK, gL, aO, X, L, Y int32
	var gM, gN, gO, gP, gQ, gR, b4, aP, gS, gT, gU, gV int32
	_, _, _ = ib, jL, jO
	aQ = 0
	gW = m.G0
	b = gW - 368
	m.G0 = b
	base.MemoryFill(m, b+208, aQ, int32(140))
	gX = m.G1
	base.MemoryCopy(m, b+64, gX+780464, int32(144))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aQ {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto l
	}
	if aR == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 77850
	jL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ax
	}
	ds = N + 7019
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	if l2 < 1 {
		goto az
	}
	dt = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dt
	if l2 < 1 {
		goto aB
	}
	du = N + 26280
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = du
	jM = m.G26
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = m.Env.PyErr_Format(m, jN, N+98397, b)
	a = m.M
l:
	bC = 0
aD:
	aw = *(*int32)(unsafe.Add(a, uint32(b+208+bC)))
	if aw == 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dv {
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dw
	if dw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	dx = bC + 4
	if dx != 140 {
		bC = dx
		goto aD
	}
	dy = m.G1
	Fn5924(m, dy+74040, 500, dy+1755)
	a = m.M
	gV = 0
aE:
	m.G0 = b + 368
	return gV
z:
	dA = 0
	if dA <= dz {
		goto aF
	}
	V = dA
	W = 551
d:
	gw = V
	gx = f
	gy = e
	gz = W
aG:
	al = gw
	am = gx
	an = 0
	ao = gy
	ap = gz
f:
	gA = 0
	l = gA
	p = al
	q = am
	n = gA
	r = an
	s = ao
	y = ap
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if aH == 0 {
		goto n
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gB {
		goto n
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gC
	if gC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gD {
		goto o
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gE
	if gE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if l == 0 {
		goto p
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gF {
		goto p
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gG
	if gG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aI == 0 {
		goto q
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gH {
		goto q
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gI
	if gI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
q:
	gJ = m.G1
	Fn5924(m, gJ+74040, y, gJ+1755)
	a = m.M
	b3 = 0
	if p == b3 {
		aO = b3
		X = q
		L = r
		Y = s
		goto r
	}
	aJ = b3
	aK = p
	aL = q
	aM = r
	aN = s
aH:
	gK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gK {
		aO = aJ
		X = aL
		L = aM
		Y = aN
		goto r
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gL
	if gL != 0 {
		aO = aJ
		X = aL
		L = aM
		Y = aN
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	aO = aJ
	X = aL
	L = aM
	Y = aN
r:
	if L == 0 {
		goto s
	}
	gM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gM {
		goto s
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gN
	if gN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gO {
		goto A
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gP
	if gP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	gQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gQ {
		goto B
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gR
	if gR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	b4 = 0
aI:
	aP = *(*int32)(unsafe.Add(a, uint32(b+208+b4)))
	if aP == 0 {
		goto t
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gS {
		goto t
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gT
	if gT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	gU = b4 + 4
	if gU != 140 {
		b4 = gU
		goto aI
	}
	gV = aO
	goto aE
aJ:
	jP = m.Env.PyObject_SetAttr(m, k, dq, dm)
	a = m.M
	dz = jP
	goto z
g:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+340))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+336))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+328))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+324))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+320))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+316))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+312))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+308))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+304))
	js = *(*int32)(unsafe.Add(a, uint32(b)+300))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+292))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+288))
	av = *(*int32)(unsafe.Add(a, uint32(b)+284))
	E = *(*int32)(unsafe.Add(a, uint32(b)+280))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+272))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+268))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+264))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+260))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	e = *(*int32)(unsafe.Add(a, uint32(b)+244))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	z = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+224))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	f = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = do + 1
aK:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dp {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dp + 1
aL:
	jI = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[157])))
	jJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(jJ)+76))
	if dr == 0 {
		goto aJ
	}
	jK = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, k, dq, dm)
	a = m.M
	dz = jK
	goto z
w:
	switch l2 + -1 {
	case 0:
		cH = aQ
		goto C
	case 1:
		goto aM
	default:
		goto aw
	}
x:
	gY = m.G1
	gZ = Fn5981(m, l3, l1+l2<<2, b+64, b+208, l2, aR, gY+77850)
	a = m.M
	if gZ < 0 {
		goto l
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if g0 != 0 {
		goto aN
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b7 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b7 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aU
aN:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if g1 != 0 {
		goto aP
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b8 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b8 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aV
aP:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if g2 != 0 {
		goto aR
	}
	g3 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < b9 {
		goto aS
	}
	g4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g4))) = b9 + 1
aS:
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g5
aR:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if g6 != 0 {
		goto aT
	}
	g7 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < ca {
		goto aU
	}
	g8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g8))) = ca + 1
aU:
	g9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g9
aT:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ha != 0 {
		goto aV
	}
	hb = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[158])))
	cb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cb {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cb + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aW
aV:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if hc != 0 {
		goto aX
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cc {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cc + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aX
aX:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if hd != 0 {
		goto aZ
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cd + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aY
aZ:
	he = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if he != 0 {
		goto a1
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ce {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ce + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aZ
a1:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if hf != 0 {
		goto a3
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cf {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cf + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a0
a3:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if hg != 0 {
		goto a5
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cg {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cg + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a1
a5:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hh != 0 {
		goto a7
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ch {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ch + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a2
a7:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if hi != 0 {
		goto a9
	}
	hj = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < ci {
		goto ba
	}
	hk = m.G5
	*(*int32)(unsafe.Add(a, uint32(hk))) = ci + 1
ba:
	hl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hl
a9:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if hm != 0 {
		goto bb
	}
	hn = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < cj {
		goto bc
	}
	ho = m.G5
	*(*int32)(unsafe.Add(a, uint32(ho))) = cj + 1
bc:
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hp
bb:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if hq != 0 {
		goto bd
	}
	hr = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < ck {
		goto be
	}
	hs = m.G5
	*(*int32)(unsafe.Add(a, uint32(hs))) = ck + 1
be:
	ht = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ht
bd:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if hu != 0 {
		goto bf
	}
	hv = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < cl {
		goto bg
	}
	hw = m.G5
	*(*int32)(unsafe.Add(a, uint32(hw))) = cl + 1
bg:
	hx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hx
bf:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if hy != 0 {
		goto bh
	}
	hz = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < cm {
		goto bi
	}
	hA = m.G5
	*(*int32)(unsafe.Add(a, uint32(hA))) = cm + 1
bi:
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hB
bh:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if hC != 0 {
		goto bj
	}
	hD = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < cn {
		goto bk
	}
	hE = m.G5
	*(*int32)(unsafe.Add(a, uint32(hE))) = cn + 1
bk:
	hF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hF
bj:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if hG != 0 {
		goto bl
	}
	hH = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < co {
		goto bm
	}
	hI = m.G5
	*(*int32)(unsafe.Add(a, uint32(hI))) = co + 1
bm:
	hJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hJ
bl:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if hK != 0 {
		goto bn
	}
	hL = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < cp {
		goto bo
	}
	hM = m.G5
	*(*int32)(unsafe.Add(a, uint32(hM))) = cp + 1
bo:
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hN
bn:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hO != 0 {
		goto bp
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cq + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a3
bp:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if hP != 0 {
		goto br
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cr {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cr + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a4
br:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hQ != 0 {
		goto bt
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cs {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cs + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a5
bt:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if hR != 0 {
		goto bv
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ct {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ct + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a6
bv:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if hS != 0 {
		goto bx
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cu + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a7
bx:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if hT != 0 {
		goto bz
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cv {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cv + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a8
bz:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if hU != 0 {
		goto bB
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cw {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cw + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a9
bB:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if hV != 0 {
		goto bD
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cx = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cx {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cx + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ba
bD:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if hW != 0 {
		goto bF
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cy {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cy + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bb
bF:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if hX != 0 {
		goto bH
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cz {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cz + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bc
bH:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if hY != 0 {
		goto bJ
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+80))
	cA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cA + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bd
bJ:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if hZ != 0 {
		goto bL
	}
	h0 = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < cB {
		goto bM
	}
	h1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h1))) = cB + 1
bM:
	h2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = h2
bL:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if h3 != 0 {
		goto bN
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+84))
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cC {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cC + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = be
bN:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if h4 != 0 {
		goto bP
	}
	h5 = m.G33
	cD = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < cD {
		goto bQ
	}
	h6 = m.G33
	*(*int32)(unsafe.Add(a, uint32(h6))) = cD + 1
bQ:
	h7 = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = h7
bP:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if cE != 0 {
		bf = cE
		goto bR
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cF {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cF + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aq
	bf = aq
bR:
	if l2 != 0 {
		au = bf
		goto g
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if h8 != 0 {
		au = bf
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 99017
	h9 = m.G26
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, ar+98397, b+32)
	a = m.M
	goto l
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b6 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b6 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aT
	goto x
av:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b5 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b5 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aS
	goto y
C:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cI {
		cJ = cH
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cI + 1
	ic = *(*int32)(unsafe.Add(a, uint32(b)+212))
	cJ = ic
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bg
	if cJ != 0 {
		goto bW
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cK {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cK + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bh
bW:
	id = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if id != 0 {
		goto bY
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cL {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cL + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bi
bY:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ie != 0 {
		goto b0
	}
	ig = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < cM {
		goto b1
	}
	ih = m.G5
	*(*int32)(unsafe.Add(a, uint32(ih))) = cM + 1
b1:
	ii = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ii
b0:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ij != 0 {
		goto b2
	}
	ik = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < cN {
		goto b3
	}
	il = m.G5
	*(*int32)(unsafe.Add(a, uint32(il))) = cN + 1
b3:
	im = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = im
b2:
	in = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if in != 0 {
		goto b4
	}
	io = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[158])))
	cO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cO {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cO + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bj
b4:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ip != 0 {
		goto b6
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cP {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cP + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bk
b6:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if iq != 0 {
		goto b8
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cQ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cQ + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bl
b8:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ir != 0 {
		goto ca
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cR {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cR + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bm
ca:
	is = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if is != 0 {
		goto cc
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cS {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cS + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bn
cc:
	it = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if it != 0 {
		goto ce
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cT {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cT + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bo
ce:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if iu != 0 {
		goto cg
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cU {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cU + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bp
cg:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if iv != 0 {
		goto ci
	}
	iw = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < cV {
		goto cj
	}
	ix = m.G5
	*(*int32)(unsafe.Add(a, uint32(ix))) = cV + 1
cj:
	iy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iy
ci:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if iz != 0 {
		goto ck
	}
	iA = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < cW {
		goto cl
	}
	iB = m.G5
	*(*int32)(unsafe.Add(a, uint32(iB))) = cW + 1
cl:
	iC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iC
ck:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if iD != 0 {
		goto cm
	}
	iE = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < cX {
		goto cn
	}
	iF = m.G5
	*(*int32)(unsafe.Add(a, uint32(iF))) = cX + 1
cn:
	iG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iG
cm:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if iH != 0 {
		goto co
	}
	iI = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < cY {
		goto cp
	}
	iJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iJ))) = cY + 1
cp:
	iK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iK
co:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if iL != 0 {
		goto cq
	}
	iM = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < cZ {
		goto cr
	}
	iN = m.G5
	*(*int32)(unsafe.Add(a, uint32(iN))) = cZ + 1
cr:
	iO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iO
cq:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if iP != 0 {
		goto cs
	}
	iQ = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < c0 {
		goto ct
	}
	iR = m.G5
	*(*int32)(unsafe.Add(a, uint32(iR))) = c0 + 1
ct:
	iS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iS
cs:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if iT != 0 {
		goto cu
	}
	iU = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < c1 {
		goto cv
	}
	iV = m.G5
	*(*int32)(unsafe.Add(a, uint32(iV))) = c1 + 1
cv:
	iW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = iW
cu:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if iX != 0 {
		goto cw
	}
	iY = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < c2 {
		goto cx
	}
	iZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iZ))) = c2 + 1
cx:
	i0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = i0
cw:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if i1 != 0 {
		goto cy
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c3 + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bq
cy:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if i2 != 0 {
		goto cA
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+44))
	c4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c4 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c4 + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = br
cA:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if i3 != 0 {
		goto cC
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c5 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c5 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bs
cC:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if i4 != 0 {
		goto cE
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+52))
	c6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < c6 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = c6 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bt
cE:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if i5 != 0 {
		goto cG
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	c7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c7 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = c7 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bu
cG:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if i6 != 0 {
		goto cI
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+60))
	c8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c8 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c8 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bv
cI:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if i7 != 0 {
		goto cK
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+64))
	c9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < c9 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = c9 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bw
cK:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if i8 != 0 {
		goto cM
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+68))
	da = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < da {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = da + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bx
cM:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if i9 != 0 {
		goto cO
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+72))
	db = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < db {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = db + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = by
cO:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ja != 0 {
		goto cQ
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dc = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dc {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dc + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bz
cQ:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if jb != 0 {
		goto cS
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+80))
	dd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dd {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dd + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bA
cS:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if jc != 0 {
		goto cU
	}
	jd = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < de {
		goto cV
	}
	je = m.G5
	*(*int32)(unsafe.Add(a, uint32(je))) = de + 1
cV:
	jf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jf
cU:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if jg != 0 {
		goto cW
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+84))
	df = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < df {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = df + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bB
cW:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if jh != 0 {
		goto cY
	}
	ji = m.G33
	dg = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < dg {
		goto cZ
	}
	jj = m.G33
	*(*int32)(unsafe.Add(a, uint32(jj))) = dg + 1
cZ:
	jk = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jk
cY:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if dh != 0 {
		au = dh
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+88))
	di = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < di {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = di + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = at
	au = at
	goto g
aM:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cG {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cG + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = as
	cH = as
	goto C
ax:
	ds = N + 7679
	goto ay
az:
	dt = 1
	goto aA
aB:
	du = N + 99017
	goto aC
aF:
	jQ = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[159])))
	jR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(jR)+76))
	if dC == 0 {
		goto c2
	}
	jS = m.T0[dC].(func(*base.Module, int32, int32, int32) int32)(m, k, dB, dl)
	a = m.M
	dD = jS
c3:
	bD = 0
	if bD <= dD {
		goto c4
	}
	V = bD
	W = 552
	goto d
c2:
	jT = m.Env.PyObject_SetAttr(m, k, dB, dl)
	a = m.M
	dD = jT
	goto c3
c4:
	dE = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[160])))
	bE = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[161])))
	jV = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, jU, bE, jV)
	a = m.M
	if aa == 0 {
		goto c5
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dF < 1073741824 {
		goto c6
	}
	if Z != aa {
		goto u
	}
e:
	ki = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[162])))
	kj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(kj)+76))
	if ek == 0 {
		goto c7
	}
	kk = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, k, ej, Z)
	a = m.M
	el = kk
c8:
	em = 0
	if em <= el {
		goto c9
	}
	V = em
	W = 559
	goto d
D:
	V = bD
	W = 553
	goto d
E:
	V = 0
	W = 554
	goto d
F:
	b2 = 0
	l = A
	p = b2
	q = f
	n = b2
	r = b2
	s = e
	y = 556
	goto b
G:
	al = 0
	am = f
	an = eu
	ao = e
	ap = gv
	goto f
H:
	gu = 0
	l = gu
	p = gp
	q = gq
	n = gr
	r = gu
	s = gs
	y = gt
	goto b
u:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dJ
	dK = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[160])))
	bH = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[163])))
	j1 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, j0, bH, j1)
	a = m.M
	if ac == dJ {
		goto da
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dL {
		C = ac
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dL + 1
	C = ac
I:
	j5 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[164])))
	j6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if dP == 0 {
		goto db
	}
	j7 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, C, dO)
	a = m.M
	A = j7
dc:
	dQ = 554
	if A != 0 {
		goto dd
	}
	gp = 0
	gq = f
	gr = C
	gs = e
	gt = dQ
	goto H
J:
	if 1073741823 < bG {
		goto K
	}
	dI = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dI
	if dI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	if Z != ab {
		goto u
	}
	goto e
c5:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto de
	}
	jW = m.G8
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, dH, jX)
	a = m.M
	if jY == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	bF = Fn5927(m, bE)
	a = m.M
	if bF == 0 {
		goto D
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = jZ
	ab = bF
	goto J
c6:
	dG = dF + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dG
	bG = dG
	ab = aa
	goto J
K:
	if Z == ab {
		goto e
	}
	goto u
da:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto df
	}
	j2 = m.G8
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, dM, j3)
	a = m.M
	if j4 == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	dN = Fn5927(m, bH)
	a = m.M
	if dN == 0 {
		goto E
	}
	C = dN
	goto I
db:
	j8 = m.Env.PyObject_GetAttr(m, C, dO)
	a = m.M
	A = j8
	goto dc
dd:
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dR {
		goto L
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dS
	if dS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	dT = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[160])))
	bI = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[165])))
	ka = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, j9, bI, ka)
	a = m.M
	if ad == 0 {
		goto dg
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dU {
		I = ad
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dU + 1
	I = ad
M:
	ke = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kf = m.G32
	if ke == kf {
		goto dh
	}
	O = A
	d1 = 0
	d2 = b + 64 | 4
	d3 = -2147483647
di:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	bK = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kh
	ae = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ae
	if ae == 0 {
		ee = O
		ef = I
		goto dj
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d4 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = d4 + 1
dk:
	ay = m.Env.PyObject_Vectorcall(m, O, d2, d3, ae)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if az == 0 {
		goto v
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d5 {
		goto v
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d6
	if d6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d7 {
		goto N
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d8
	if d8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+360))
	d9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < d9 {
		goto O
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ea
	if ea != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
O:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ec {
		goto P
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ed
	if ed != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	if ay != 0 {
		goto dl
	}
	ee = 0
	ef = eb
dj:
	eg = 0
	l = ee
	p = eg
	q = f
	n = ef
	r = eg
	s = e
	y = dQ
	goto b
dg:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto dm
	}
	kb = m.G8
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_GivenExceptionMatches(m, dV, kc)
	a = m.M
	if kd == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	dW = Fn5927(m, bI)
	a = m.M
	if dW == 0 {
		goto F
	}
	I = dW
	goto M
dh:
	ax = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ax
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dX {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dX + 1
dn:
	dY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dY {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dY + 1
do:
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dZ {
		goto Q
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d0
	if d0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	O = bJ
	d1 = ax
	d2 = b + 64
	d3 = 2
	goto di
dl:
	eh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eh {
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ei
	if ei != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
c7:
	kl = m.Env.PyObject_SetAttr(m, k, ej, Z)
	a = m.M
	el = kl
	goto c8
c9:
	km = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[169])))
	kn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(kn)+76))
	if eo == 0 {
		goto dp
	}
	ko = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, k, en, dj)
	a = m.M
	ep = ko
dq:
	eq = 0
	if eq <= ep {
		goto dr
	}
	V = eq
	W = 560
	goto d
dp:
	kp = m.Env.PyObject_SetAttr(m, k, en, dj)
	a = m.M
	ep = kp
	goto dq
dr:
	kq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[170])))
	kr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	es = *(*int32)(unsafe.Add(a, uint32(kr)+76))
	if es == 0 {
		goto ds
	}
	ks = m.T0[es].(func(*base.Module, int32, int32, int32) int32)(m, k, er, dk)
	a = m.M
	et = ks
dt:
	eu = 0
	if eu <= et {
		goto du
	}
	gv = 561
	goto G
ds:
	kt = m.Env.PyObject_SetAttr(m, k, er, dk)
	a = m.M
	et = kt
	goto dt
du:
	c = m.Env.X_PyDict_NewPresized(m, int32(20))
	a = m.M
	if c == 0 {
		gv = 563
		goto G
	}
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[171])))
	kw = m.Env.PyDict_SetItem(m, c, kv, jH)
	a = m.M
	if 0 <= kw {
		goto dv
	}
	gl = 0
dw:
	t = f
	u = 0
	o = c
	v = gl
	w = e
	x = 563
c:
	gm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gm {
		goto R
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gn
	if gn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	gp = v
	gq = t
	gr = u
	gs = w
	gt = x
	goto H
dv:
	ev = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[172])))
	kz = m.Env.PyDict_SetItem(m, c, ky, jG)
	a = m.M
	if kz < ev {
		h = ev
		goto a
	}
	ew = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[173])))
	kC = m.Env.PyDict_SetItem(m, c, kB, z)
	a = m.M
	if kC < ew {
		h = ew
		goto a
	}
	ex = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[174])))
	kF = m.Env.PyDict_SetItem(m, c, kE, jD)
	a = m.M
	if kF < ex {
		h = ex
		goto a
	}
	ey = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[175])))
	kI = m.Env.PyDict_SetItem(m, c, kH, jC)
	a = m.M
	if kI < ey {
		h = ey
		goto a
	}
	ez = 0
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[176])))
	kL = m.Env.PyDict_SetItem(m, c, kK, jm)
	a = m.M
	if kL < ez {
		h = ez
		goto a
	}
	eA = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[177])))
	kO = m.Env.PyDict_SetItem(m, c, kN, jB)
	a = m.M
	if kO < eA {
		h = eA
		goto a
	}
	eB = 0
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[178])))
	kR = m.Env.PyDict_SetItem(m, c, kQ, jA)
	a = m.M
	if kR < eB {
		h = eB
		goto a
	}
	eC = 0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[179])))
	kU = m.Env.PyDict_SetItem(m, c, kT, jz)
	a = m.M
	if kU < eC {
		h = eC
		goto a
	}
	eD = 0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[180])))
	kX = m.Env.PyDict_SetItem(m, c, kW, jy)
	a = m.M
	if kX < eD {
		h = eD
		goto a
	}
	eE = 0
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[181])))
	k0 = m.Env.PyDict_SetItem(m, c, kZ, jx)
	a = m.M
	if k0 < eE {
		h = eE
		goto a
	}
	eF = 0
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[182])))
	k3 = m.Env.PyDict_SetItem(m, c, k2, jw)
	a = m.M
	if k3 < eF {
		h = eF
		goto a
	}
	eG = 0
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[183])))
	k6 = m.Env.PyDict_SetItem(m, c, k5, jv)
	a = m.M
	if k6 < eG {
		h = eG
		goto a
	}
	eH = 0
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[184])))
	k9 = m.Env.PyDict_SetItem(m, c, k8, jt)
	a = m.M
	if k9 < eH {
		h = eH
		goto a
	}
	eI = 0
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[185])))
	lc = m.Env.PyDict_SetItem(m, c, lb, js)
	a = m.M
	if lc < eI {
		h = eI
		goto a
	}
	eJ = 0
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[186])))
	lf = m.Env.PyDict_SetItem(m, c, le, jr)
	a = m.M
	if lf < eJ {
		h = eJ
		goto a
	}
	eK = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[187])))
	li = m.Env.PyDict_SetItem(m, c, lh, jq)
	a = m.M
	if li < eK {
		h = eK
		goto a
	}
	eL = 0
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[188])))
	ll = m.Env.PyDict_SetItem(m, c, lk, jp)
	a = m.M
	if ll < eL {
		h = eL
		goto a
	}
	eM = 0
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[189])))
	lo = m.Env.PyDict_SetItem(m, c, ln, jo)
	a = m.M
	if lo < eM {
		h = eM
		goto a
	}
	eN = 0
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[190])))
	lr = m.Env.PyDict_SetItem(m, c, lq, jn)
	a = m.M
	if lr < eN {
		h = eN
		goto a
	}
	ls = m.G5
	if av == ls {
		goto h
	}
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[163])))
	F = Fn5906(m, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = F
	eO = 585
	bM = 0
	if F == bM {
		goto S
	}
	lv = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[164])))
	lw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if eQ == 0 {
		goto dx
	}
	lx = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, F, eP)
	a = m.M
	B = lx
dy:
	if B == 0 {
		goto S
	}
	eR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eR {
		goto T
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eS
	if eS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[165])))
	bN = Fn5906(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bN
	if bN != 0 {
		goto dz
	}
	l = 0
	p = c
	q = f
	n = B
	r = bM
	s = e
	y = 587
	goto b
a:
	gl = h
	goto dw
S:
	al = c
	am = f
	an = bM
	ao = e
	ap = eO
	goto f
h:
	fb = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[191])))
	lH = m.Env.PyDict_SetItem(m, c, lG, jl)
	a = m.M
	if fb <= lH {
		goto dA
	}
	al = c
	am = f
	an = fb
	ao = e
	ap = 590
	goto f
dx:
	ly = m.Env.PyObject_GetAttr(m, F, eP)
	a = m.M
	B = ly
	goto dy
dz:
	lB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lC = m.G32
	if lB == lC {
		goto dB
	}
	aA = 0
	P = B
	eX = b + 64 | 4
	eY = -2147483647
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	bQ = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lE
	af = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = af
	if af == 0 {
		e7 = aA
		e8 = P
		goto dD
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eZ {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eZ + 1
dE:
	aB = m.Env.PyObject_Vectorcall(m, P, eX, eY, af)
	a = m.M
	Fn5895(m, aA)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+360))
	e0 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < e0 {
		goto U
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = e1
	if e1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(b)+364))
	e2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < e2 {
		goto V
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = e3
	if e3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e4 {
		goto W
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e5
	if e5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	if aB != 0 {
		goto dF
	}
	e6 = 0
	e7 = e6
	e8 = e6
dD:
	l = e7
	p = c
	q = f
	n = e8
	r = 0
	s = e
	y = eO
	goto b
dB:
	bO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eT {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eT + 1
dG:
	eU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eU {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eU + 1
dH:
	eV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eV {
		goto X
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eW
	if eW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	aA = bP
	P = bO
	eX = b + 64
	eY = 2
	goto dC
dF:
	e9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e9 {
		goto h
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fa
	if fa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto h
dA:
	fc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fc {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fc + 1
dI:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[161])))
	Q = Fn5906(m, lJ)
	a = m.M
	if Q != 0 {
		goto dJ
	}
	b1 = 0
Y:
	t = f
	u = b1
	o = e
	v = c
	w = e
	x = 591
	goto c
dJ:
	fd = Fn5982(m, e, Q)
	a = m.M
	if fd < 0 {
		b1 = Q
		goto Y
	}
	fe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fe {
		goto Z
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff
	if ff != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if fd != 0 {
		goto dK
	}
	fg = 0
	lK = m.G5
	fh = Fn5982(m, e, lK)
	a = m.M
	if fh < fg {
		b1 = fg
		goto Y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		goto aa
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fj
	if fj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	if fh != 0 {
		goto i
	}
	g = e
j:
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fp {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fp + 1
dL:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[161])))
	R = Fn5906(m, lO)
	a = m.M
	if R != 0 {
		goto dM
	}
	b0 = 0
ab:
	t = f
	u = b0
	o = f
	v = c
	w = g
	x = 593
	goto c
i:
	lL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(lL)+87)))
	if lM&16 != 0 {
		goto dN
	}
	g = e
	goto j
dK:
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto i
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	if fl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto i
dN:
	fm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fm {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fm + 1
dO:
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fn {
		g = z
		goto j
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fo
	if fo != 0 {
		g = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = z
	goto j
dM:
	fq = Fn5982(m, f, R)
	a = m.M
	if fq < 0 {
		b0 = R
		goto ab
	}
	fr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fr {
		goto ac
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fs
	if fs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	if fq != 0 {
		goto dP
	}
	ft = 0
	lP = m.G5
	fu = Fn5982(m, f, lP)
	a = m.M
	if fu < ft {
		b0 = ft
		goto ab
	}
	fv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fv {
		goto ad
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fw
	if fw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if fu != 0 {
		goto k
	}
	i = f
dQ:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto dR
	}
	gw = c
	gx = i
	gy = g
	gz = 597
	goto aG
k:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fz {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fz + 1
dS:
	fA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fA {
		goto ae
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fB
	if fB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	i = z
	goto dQ
dP:
	fx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fx {
		goto k
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fy
	if fy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto k
dR:
	fC = 0
	S = 597
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[193])))
	lS = m.Env.PyDict_SetItem(m, j, lR, jF)
	a = m.M
	if !(fC <= lS) {
		t = i
		u = fC
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	fD = 0
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[194])))
	lV = m.Env.PyDict_SetItem(m, j, lU, jE)
	a = m.M
	if !(fD <= lV) {
		t = i
		u = fD
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	fE = 0
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[195])))
	lY = m.Env.PyDict_SetItem(m, j, lX, i)
	a = m.M
	if !(fE <= lY) {
		t = i
		u = fE
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	fF = 0
	lZ = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[196])))
	l5 = m.Env.PyDict_SetItem(m, j, l4, g)
	a = m.M
	if !(fF <= l5) {
		t = i
		u = fF
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	fG = 0
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[197])))
	l8 = m.Env.PyDict_SetItem(m, j, l7, ju)
	a = m.M
	if !(fG <= l8) {
		t = i
		u = fG
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	bT = 0
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[198])))
	mb = m.Env.PyDict_SetItem(m, j, ma, au)
	a = m.M
	if !(bT <= mb) {
		t = i
		u = bT
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	aC = Fn5983(m, c, j)
	a = m.M
	if aC == 0 {
		t = i
		u = bT
		o = j
		v = c
		w = g
		x = 595
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fH {
		goto af
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fI
	if fI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fJ {
		goto ag
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fK
	if fK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ag:
	mc = m.G33
	if E == mc {
		goto ah
	}
	md = m.G34
	if E == md {
		goto ah
	}
	me = m.G5
	if E != me {
		goto dT
	}
ah:
	mf = m.G33
	fN = base.B2i32(E == mf)
dU:
	if fN == 0 {
		goto dV
	}
	fO = *(*int32)(unsafe.Add(a, uint32(E)))
	if fO < 1073741824 {
		fQ = fO
		bU = E
		goto ai
	}
	J = E
aj:
	fR = 0
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[199])))
	mi = m.Env.PyDict_SetItem(m, c, mh, J)
	a = m.M
	if fR <= mi {
		goto dW
	}
	l = 0
	p = c
	q = i
	n = J
	r = fR
	s = g
	y = 605
	goto b
dT:
	fL = 0
	fM = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if fL <= fM {
		fN = fM
		goto dU
	}
	al = c
	am = i
	an = fL
	ao = g
	ap = 605
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(bU))) = fQ + 1
	J = bU
	goto aj
dV:
	fP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fP {
		J = av
		goto aj
	}
	fQ = fP
	bU = av
	goto ai
dW:
	fS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fS {
		goto ak
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fT
	if fT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ak:
	ag = 0
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == ag {
		bY = ag
		aG = ag
		bZ = ag
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	mj = m.Env.PyDict_Size(m, c)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fU {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fU + 1
dX:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = bV
	ah = bV
	ai = bV
am:
	fV = 1
	mk = Fn5984(m, c, mj, b+356, b+364, b+360, fV)
	a = m.M
	switch mk + fV {
	case 0:
		bY = ah
		aG = c
		bZ = ai
		goto al
	case 1:
		goto dY
	default:
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+364))
	Fn5895(m, ai)
	a = m.M
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fW
	aj = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Fn5895(m, ah)
	a = m.M
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[161])))
	T = Fn5906(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = T
	if T == fW {
		goto dZ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fX {
		goto an
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fY
	if fY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	if aj == T {
		ah = aj
		ai = aD
		goto am
	}
	mn = m.Env.PyDict_SetItem(m, D, aD, aj)
	a = m.M
	if mn == 0 {
		ah = aj
		ai = aD
		goto am
	}
dZ:
	bY = aj
	aG = c
	bZ = aD
al:
	Fn5895(m, bZ)
	a = m.M
	Fn5895(m, bY)
	a = m.M
	gj = 607
	gk = 0
	if aG == gk {
		l = gk
		p = c
		q = i
		n = D
		r = ag
		s = g
		y = gj
		goto b
	}
	t = i
	u = D
	o = aG
	v = c
	w = g
	x = gj
	goto c
dY:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fZ {
		goto ao
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f0
	if f0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	Fn5895(m, ai)
	a = m.M
	Fn5895(m, ah)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = G
	if G != 0 {
		goto d0
	}
	mo = m.G1
	mp = m.G6
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	m.Env.PyErr_SetString(m, mq, mo+46945)
	a = m.M
	bW = 0
	bX = 609
ap:
	l = bW
	p = c
	q = i
	n = 0
	r = D
	s = g
	y = bX
	goto b
d0:
	f1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f1 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = f1 + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	H = Fn5921(m, ms, b+68, -2147483646)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f2 {
		goto aq
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f3
	if f3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = f4
	aE = 609
	if H == f4 {
		bW = ak
		bX = aE
		goto ap
	}
	mt = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[201])))
	mu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if f6 == 0 {
		goto d2
	}
	mv = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, H, f5)
	a = m.M
	K = mv
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = K
	if K != 0 {
		goto d4
	}
	l = ak
	p = c
	q = i
	n = H
	r = D
	s = g
	y = aE
	goto b
d2:
	mw = m.Env.PyObject_GetAttr(m, H, f5)
	a = m.M
	K = mw
	goto d3
d4:
	f7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f7 {
		goto ar
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f8
	if f8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	U = m.Env.PyDict_Copy(m, D)
	a = m.M
	if U == 0 {
		bW = ak
		bX = aE
		goto ap
	}
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[202])))
	aF = Fn5985(m, K, my, U)
	a = m.M
	if aF == 0 {
		l = ak
		p = c
		q = i
		n = U
		r = D
		s = g
		y = aE
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f9 {
		goto as
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ga
	if ga != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gb {
		goto at
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gc
	if gc != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	gd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gd {
		goto au
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ge
	if ge != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
au:
	gf = m.G5
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < gg {
		gi = gf
		goto d5
	}
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(gh))) = gg + 1
	gi = gh
d5:
	aJ = gi
	aK = c
	aL = i
	aM = D
	aN = g
	goto aH
}
