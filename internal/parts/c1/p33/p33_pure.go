//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p32"
	"unsafe"
)

func Fn1096(m *base.Module, l0 int32) int32 {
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
	c = Fn772(m, fz, fA, fB)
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
	Fn780(m, ot+66310, aZ, ot+2244)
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
	q = Fn772(m, bJ, fV, fU)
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
	oS = m.G13
	if f1 == oS {
		goto dd
	}
	oT = m.G11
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
	pa = m.G11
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
	p0 = m.G14
	p1 = m.G26
	ie = base.B2i32(c == p1)
	d = a4
	e = a5
j:
	p2 = m.G26
	if d == p2 {
		goto a3
	}
	p3 = m.G14
	if d == p3 {
		goto a3
	}
	p4 = m.G5
	if d != p4 {
		goto dk
	}
a3:
	p5 = m.G26
	ii = base.B2i32(d == p5)
dl:
	if ii == 0 {
		goto a4
	}
	bU = 0
	bn = Fn948(m, d, bU, bU)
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
	i = Fn948(m, d, aj, aj)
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
	qe = m.G33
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
	tt = m.G11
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
	oD = m.G20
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
	dE = Fn783(m, dD)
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
	oN = m.G20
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
	dL = Fn783(m, dK)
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
	o3 = Fn1035(m)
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
	gl = 29282
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gk + gl
	o4 = m.G34
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = m.Env.PyErr_Format(m, o5, gk+56032, b+144)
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
	oW = m.G34
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = m.Env.PyErr_Format(m, oX, oV+107293, b+112)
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
	f9 = 29282
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f8 + f9
	oZ = m.G34
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_Format(m, o0, f8+56032, b+128)
	a = m.M
	V = dM
	W = aH
	goto d
d1:
	f9 = 107829
	goto d2
dV:
	o7 = m.T0[dQ].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	o8 = Fn1038(m, o7, 2)
	a = m.M
	if 0 <= o8 {
		goto d3
	}
	V = B
	W = aH
	goto d
dW:
	gl = 107829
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
	ph = m.G20
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_GivenExceptionMatches(m, gQ, pi)
	a = m.M
	if pj == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	gR = Fn783(m, dU)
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
	pt = m.G23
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
	pz = m.G23
	if bl == pz {
		bR = cI
		goto m
	}
	goto l
d9:
	d6 = m.G1
	Fn780(m, d6+66310, dS, d6+2244)
	a = m.M
	Fn941(m, aF, b+184, b+180, b+188)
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
	J = Fn772(m, bT, hy, hx)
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
	pI = m.G20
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
	ho = Fn783(m, d8)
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
	pU = m.G11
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
	p8 = m.G20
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
	ed = Fn783(m, ec)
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
	iC = Fn963(m, qo)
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
	r = Fn772(m, b1, iX, iW)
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
	qF = m.G13
	if i3 == qF {
		goto eV
	}
	qG = m.G11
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
	aO = Fn948(m, E, er, er)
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
	Fn780(m, lx+66310, by, lx+2244)
	a = m.M
	Fn941(m, aL, b+184, b+176, b+188)
	a = m.M
	ci = 0
	da = 1486
	aU = Fn948(m, t, ci, ci)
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
	qs = m.G20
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
	eh = Fn783(m, eg)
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
	tn = m.G11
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
	qA = m.G20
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
	em = Fn783(m, el)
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
	qQ = Fn1035(m)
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
	jm = 29282
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jl + jm
	qR = m.G34
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = m.Env.PyErr_Format(m, qS, jl+56032, b+80)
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
	qJ = m.G34
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = m.Env.PyErr_Format(m, qK, qI+107293, b+48)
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
	jb = 29282
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ja + jb
	qM = m.G34
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	qO = m.Env.PyErr_Format(m, qN, ja+56032, b+64)
	a = m.M
	L = d
	N = aN
	O = e
	goto e
fu:
	jb = 107829
	goto fv
fo:
	qU = m.T0[eq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	qV = Fn1038(m, qU, 2)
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
	jm = 107829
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
	q6 = m.G26
	if ak == q6 {
		goto bW
	}
	q7 = m.G14
	if ak == q7 {
		goto bW
	}
	q8 = m.G5
	if ak != q8 {
		goto fB
	}
bW:
	q9 = m.G26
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
	q3 = m.G25
	if et == q3 {
		goto z
	}
	q4 = m.G27
	if et != q4 {
		goto fD
	}
	if F != b6 {
		goto z
	}
	b7 = 1
	goto A
fD:
	q5 = m.G33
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
	aP = Fn948(m, c, -1, 1)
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
	bq = Fn948(m, c, -1, 1)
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
	rm = m.G26
	if al == rm {
		goto b5
	}
	rn = m.G14
	if al == rn {
		goto b5
	}
	ro = m.G5
	if al != ro {
		goto fK
	}
b5:
	rp = m.G26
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
	rj = m.G25
	if ev == rj {
		goto B
	}
	rk = m.G27
	if ev != rk {
		goto fM
	}
	if G != b8 {
		goto B
	}
	b9 = 1
	goto C
fM:
	rl = m.G33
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
	br = Fn948(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = br
	if br == 0 {
		goto bY
	}
	aQ = Fn948(m, br, -2, 1)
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
	bs = Fn948(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bs
	if bs == 0 {
		goto bZ
	}
	aR = Fn948(m, bs, -1, 1)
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
	kh = Fn962(m, a9, rN)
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
	bt = Fn948(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bt
	if bt == 0 {
		goto b1
	}
	aS = Fn948(m, bt, -1, 1)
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
	rS = m.G26
	if K == rS {
		goto cg
	}
	rT = m.G14
	if K == rT {
		goto cg
	}
	rU = m.G5
	if K != rU {
		goto fU
	}
cg:
	rV = m.G26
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
	an = Fn769(m, rX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = an
	cc = 1484
	if an == kv {
		j = cc
		goto b
	}
	bu = Fn948(m, c, -1, 1)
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
	bv = Fn772(m, cd, kB, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bv
	Fn746(m, ez)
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
	bw = Fn948(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bw
	if bw == 0 {
		j = cc
		goto b
	}
	r2 = Fn1016(m, bw, -1, bv, 1)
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
	rC = m.G26
	if am == rC {
		goto cm
	}
	rD = m.G14
	if am == rD {
		goto cm
	}
	rE = m.G5
	if am != rE {
		goto fZ
	}
cm:
	rF = m.G26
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
	rz = m.G25
	if ex == rz {
		goto D
	}
	rA = m.G27
	if ex != rA {
		goto f1
	}
	if H != ca {
		goto D
	}
	cb = 1
	goto E
f1:
	rB = m.G33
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
	r5 = m.G20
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
	eC = Fn783(m, eB)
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
	sh = m.G23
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
	sn = m.G23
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
	st = m.G20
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
	eQ = Fn783(m, eO)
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
	sD = Fn772(m, cm, lQ, lP)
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
	sE = m.G13
	if lV == sE {
		goto gn
	}
	sF = m.G11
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
	Y = Fn772(m, cq, mA, mB)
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
	m9 = 29282
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = m8 + m9
	tj = m.G34
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	tl = m.Env.PyErr_Format(m, tk, m8+56032, b+32)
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
	Fn805(m, tf, tg, th, ti)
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
	sy = m.G20
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = m.Env.PyErr_GivenExceptionMatches(m, lJ, sz)
	a = m.M
	if sA == 0 {
		goto cF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gD:
	lK = Fn783(m, eR)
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
	sP = Fn1035(m)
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
	sI = m.G34
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_Format(m, sJ, sH+107293, b)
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
	l4 = 29282
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3 + l4
	sL = m.G34
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = m.Env.PyErr_Format(m, sM, l3+56032, b+16)
	a = m.M
	P = eV
	Q = aV
	goto c
gL:
	l4 = 107829
	goto gM
gH:
	sQ = m.T0[e1].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	sR = Fn1038(m, sQ, 2)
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
	sY = m.G20
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = m.Env.PyErr_GivenExceptionMatches(m, mq, sZ)
	a = m.M
	if s0 == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gN:
	mr = Fn783(m, e4)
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
	ta = m.G11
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
	m9 = 107829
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
	tE = m.G20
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
	nF = Fn783(m, fd)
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
	ab = Fn772(m, cv, nP, nQ)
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
	tQ = m.G11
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
	tX = m.G16
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = m.Env.PyErr_Format(m, tY, tW+72129, b+96)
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
func Fn2782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jF, b, a1, jG, cy, cz, dR, cA, dS, cB, dT, cC, dU, cD, dV, cE int32
	var dW, cF, dX, cG, dY, cH, jH, jI, jJ, jK, cI, dZ, jL, jM, d0, jN int32
	var jO, jP, jQ, d1, jR, jS, d2, jT, bG, d3, a2, d4, jU, d5, jV, d6 int32
	var a3, jW, cJ, jX, cK, jY, cL, d7, cM, d8, cN, d9, cO, ea, cP, eb int32
	var cQ, ec, cR, ed, cS, ee, jZ, j0, cT, ef, j1, j2, eg, j3, j4, j5 int32
	var j6, eh, j7, j8, ei, j9, bH, ej, cU, ek, ka, el, kb, em, a4, kc int32
	var en, eo, kd, ke, kf, P, B, Q, a5, q, C, c, s, ep, kg, kh int32
	var ki, kj, kk, kl, eq, er, es, R, et, eu, ev, ew, ex, e, ey, ez int32
	var eA, cV, km, kn, w, eB, eC, ko, a6, kp, kq, cW, kr, ks, kt, eD int32
	var G, eE, ku, kv, kw, kx, ky, cX, eF, eG, eH, kz, a7, eI, eJ, kA int32
	var cY, eK, kB, kC, eL, kD, kE, eM, eN, eO, eP, f, eQ, kF, S, eR int32
	var kG, kH, D, eS, eT, eU, eV, eW, bI, kI, kJ, kK, kL, eX, eY, eZ int32
	var e0, e1, kM, kN, kO, kP, e2, e3, kQ, cZ, e4, kR, kS, a8, e5, e6 int32
	var e7, kT, T, e8, kU, kV, x, e9, fa, fb, fc, fd, bJ, fe, kW, kX int32
	var ff, fg, fh, fi, fj, bK, bL, bM, bN, bO, bP, kY, fk, fl, kZ, c0 int32
	var bQ, bR, bS, fm, g, bT, a9, fn, c1, j, k, l, d, z, k0, k1 int32
	var fo, k2, c2, fp, c3, fq, c4, fr, c5, fs, ft, k3, k4, k5, fu, fv int32
	var n, av, fw, k6, k7, fx, fy, bU, fz, k8, fA, c6, fB, fC, ba, k9 int32
	var la, lb, lc, fD, fE, fF, ld, le, lf, bV, fG, c7, fH, fI, fJ, c8 int32
	var bb, bc, fK, fL, y, fM, fN, lg, c9, U, bd, lh, li, fO, fP, fQ int32
	var fR, fS, h, o, fT, fU, fV, fW, lj, da, fX, lk, ll, H, fY, fZ int32
	var f0, f1, lm, ln, V, f2, f3, f4, f5, lo, lp, aw, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, lq, bW, lr, E, gf, gg, ls, lt, lu, gh, I int32
	var lv, lw, db, dc, gi, gj, gk, gl, be, gm, ax, gn, bX, gp, gq, gr int32
	var gs, gt, gu, gv, gw, lx, ly, lz, gx, J, lA, lB, dd, de, gy, gz int32
	var gA, gB, bf, gC, ay, gD, bY, gE, gF, gG, gH, gI, gJ, gK, i, lC int32
	var lD, lE, lF, gL, gM, gN, gO, gP, gQ, lG, df, lH, bg, gR, gS, lI int32
	var lJ, lK, gT, K, lL, gU, lM, gV, lN, lO, F, gW, gX, W, gY, gZ int32
	var g0, lP, g1, lQ, lR, dg, dh, g2, g3, g4, g5, az, g6, g7, bh, bZ int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, di, hi, hj, hk, hl, hm int32
	var lS, hn, ho, lT, lU, lV, hp, hq, hr, hs, ht, hu, hv, X, bi, bj int32
	var bk, bl, bm, bn, bo, hw, hx, hy, lW, hz, lX, dj, lY, bp, hA, hB int32
	var lZ, l4, l5, hC, L, l6, l7, dk, dl, hD, hE, hF, hG, bq, aA, hH int32
	var hI, b0, hJ, hK, hL, hM, hN, hO, Y, l8, dm, l9, br, hP, hQ, ma int32
	var mb, mc, hR, N, md, hS, me, hT, mf, mg, A, bs, hU, hV, hW, mh int32
	var dn, mi, bt, hX, hY, mj, mk, ml, hZ, O, mm, mn, do, dp, h0, h1 int32
	var h2, h3, aB, h4, bu, h5, dq, h6, h7, h8, h9, aC, b1, ia, ib, mo int32
	var mp, dr, ds, ic, id, ie, ig, bv, aD, ih, ii, b2, ij, ik, il, im int32
	var in, io, ip, iq, aE, dt, du, dv, dw, dx, b3, ir, dy, t, p, u int32
	var v, is, mq, mr, aF, it, iu, iv, iw, ix, ms, mt, mu, mv, iy, iz int32
	var iA, mw, mx, b4, iB, iC, iD, iE, my, mz, iF, iG, iH, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, iI, dI, dJ, dK, dL, dM, dN, dO, dP, b5 int32
	var iJ, iK, aG, aH, aI, aJ, aK, aL, aM, aN, iL, iM, Z, aa, ab, ac int32
	var ad, ae, af, bw, bx, by, bz, bA, bB, bC, iN, iO, ag, ah, ai, aj int32
	var ak, al, am, an, aO, aP, aQ, aR, aS, aT, aU, aV, iP, iQ, b6, b7 int32
	var b8, b9, ca, cb, cc, iR, cd, ce, cf, iS, iT, iU, iV, iW, ao, ap int32
	var aq, ar, as, at, au, iX, bD, aW, aX, r, aY, aZ, a0, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, cg, i8, i9, ch, ja, jb, ci, jc, jd int32
	var cj, je, jf, ck, jg, jh, cl, ji, jj, cm, jk, jl, cn, jm, jn, dQ int32
	var co, mA, mB, mC, cp, jo, jp, cq, jq, jr, cr, js, jt, cs, ju, jv int32
	var ct, jw, jx, cu, jy, jz, cv, jA, jB, cw, jC, jD, jE, bE, bF int32
	var cx, mD, mE, mF, mG int64
	_, _, _, _, _, _ = kc, kf, lc, lf, lV, mC
	jF = m.G0
	b = jF - 192
	m.G0 = b
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	a1 = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jG
	mD = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mG
	if l3 == 0 {
		goto ah
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cy < 0 {
		goto u
	}
	if cy == 0 {
		goto ah
	}
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
		goto am
	case 5:
		goto an
	case 6:
		goto ao
	case 7:
		goto ap
	case 8:
		goto bF
	default:
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 + 52251
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4 + 29282
	kc = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bH
	}
	en = a4 + 7868
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	if l2 < 3 {
		goto bJ
	}
	eo = 8
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	kd = m.G16
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, a4+107209, b)
	a = m.M
i:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cq == 0 {
		goto v
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jq {
		goto v
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jr
	if jr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cr == 0 {
		goto w
	}
	js = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < js {
		goto w
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jt
	if jt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
w:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cs == 0 {
		goto x
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ju {
		goto x
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jv
	if jv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
x:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ct == 0 {
		goto y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jw {
		goto y
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jx
	if jx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
y:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cu == 0 {
		goto z
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jy {
		goto z
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jz
	if jz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
z:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cv == 0 {
		goto A
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jA {
		goto A
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jB
	if jB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
A:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cw == 0 {
		goto B
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jC {
		goto B
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jD
	if jD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
B:
	jE = m.G1
	Fn2591(m, jE+52229, 745, jE+2886)
	a = m.M
	bE = 0
	bF = b
j:
	m.G0 = bF + 192
	return bE
u:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cp == 0 {
		goto i
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jo {
		goto i
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jp
	if jp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co + 52251
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = co + 29282
	mA = m.G16
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, co+107209, b+80)
	a = m.M
	goto u
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	q = *(*int32)(unsafe.Add(a, uint32(b)+172))
	C = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	s = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ep = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ep {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ep + 1
bL:
	kg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg)+87)))
	if kh&4 == 0 {
		goto bM
	}
	e = s
k:
	ey = 0
	ez = m.Env.PySequence_Contains(m, c, q)
	a = m.M
	if ez < ey {
		iR = ey
		goto aq
	}
	if ez != 0 {
		goto ar
	}
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eA {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eA + 1
bN:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cV
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	w = m.Env.PyObject_VectorcallMethod(m, kn, b+112, int32(-2147483647), cV)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eB {
		goto as
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eC
	if eC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	if w == 0 {
		iR = cV
		goto aq
	}
	ko = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[31])))
	kp = m.G5
	if a6 != kp {
		goto bO
	}
	kq = m.G5
	if w != kq {
		goto l
	}
	a7 = 1
m:
	eI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eI {
		goto at
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eJ
	if eJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	if a7 == 0 {
		goto ar
	}
	kA = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[32])))
	eK = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eK {
		f = cY
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = eK + 1
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[32])))
	f = kC
au:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	kF = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[33])))
	if S == 0 {
		eW = c
		goto bQ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eR {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eR + 1
bR:
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[34])))
	D = m.Env.PyObject_VectorcallMethod(m, kH, b+112, int32(-2147483646), S)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto av
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	eU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eU {
		goto aw
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eV
	if eV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	if D != 0 {
		goto bS
	}
	eW = 0
bQ:
	bI = 0
	dB = bI
	dC = bI
	dD = bI
	dE = eW
	dF = 770
	dG = f
	dH = bI
bT:
	if dE != 0 {
		goto bU
	}
	ag = dB
	ah = b
	ai = dC
	aj = dD
	ak = e
	al = dF
	am = dH
	an = dG
e:
	if ai == 0 {
		b6 = ag
		b7 = ah
		b8 = aj
		b9 = ak
		ca = al
		cb = am
		cc = an
		goto D
	}
	aO = ag
	aP = ah
	aQ = ai
	aR = aj
	aS = ak
	aT = al
	aU = am
	aV = an
E:
	iP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iP {
		b6 = aO
		b7 = aP
		b8 = aR
		b9 = aS
		ca = aT
		cb = aU
		cc = aV
		goto D
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iQ
	if iQ != 0 {
		b6 = aO
		b7 = aP
		b8 = aR
		b9 = aS
		ca = aT
		cb = aU
		cc = aV
		goto D
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	b6 = aO
	b7 = aP
	b8 = aR
	b9 = aS
	ca = aT
	cb = aU
	cc = aV
D:
	ao = b9
	ap = b6
	aq = b7
	ar = cc
	as = b8
	at = ca
	au = cb
b:
	iX = m.G1
	Fn2591(m, iX+52229, at, iX+2886)
	a = m.M
	bD = ao
	aW = 0
	aX = ap
	r = aq
	aY = ar
	aZ = as
	a0 = au
ax:
	if aY == 0 {
		goto F
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iY {
		goto F
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iZ
	if iZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if aZ == 0 {
		goto G
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i0 {
		goto G
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i1
	if i1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
G:
	if a0 == 0 {
		goto H
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i2 {
		goto H
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i3
	if i3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
H:
	if aX == 0 {
		goto I
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i4 {
		goto I
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i5
	if i5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
I:
	i6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i6 {
		goto ay
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = i7
	if i7 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ay:
	cg = *(*int32)(unsafe.Add(a, uint32(r)+160))
	if cg == 0 {
		goto J
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < i8 {
		goto J
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = i9
	if i9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
J:
	ch = *(*int32)(unsafe.Add(a, uint32(r)+164))
	if ch == 0 {
		goto K
	}
	ja = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ja {
		goto K
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jb
	if jb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
K:
	ci = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if ci == 0 {
		goto L
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jc {
		goto L
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jd
	if jd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
L:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if cj == 0 {
		goto M
	}
	je = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < je {
		goto M
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jf
	if jf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
M:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+176))
	if ck == 0 {
		goto N
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jg {
		goto N
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jh
	if jh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
N:
	cl = *(*int32)(unsafe.Add(a, uint32(r)+180))
	if cl == 0 {
		goto O
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ji {
		goto O
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jj
	if jj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
O:
	cm = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if cm == 0 {
		goto P
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jk {
		goto P
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jl
	if jl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
P:
	cn = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if cn == 0 {
		bE = aW
		bF = r
		goto j
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jm {
		bE = aW
		bF = r
		goto j
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jn
	if jn != 0 {
		bE = aW
		bF = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bE = aW
	bF = r
	goto j
ah:
	switch l2 + -3 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto bV
	default:
		goto bG
	}
ai:
	cH = 0
	jH = m.G1
	jI = Fn2694(m, l3, l1+l2<<2, b+112, cH, b+160, l2, cy, jH+52251, cH)
	a = m.M
	if jI < cH {
		goto u
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jJ != 0 {
		goto bW
	}
	jK = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[35])))
	dZ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dZ {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dZ + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cI
bW:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if jL != 0 {
		goto bY
	}
	jM = m.G26
	d0 = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < d0 {
		goto bZ
	}
	jN = m.G26
	*(*int32)(unsafe.Add(a, uint32(jN))) = d0 + 1
bZ:
	jO = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jO
bY:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if jP != 0 {
		goto b0
	}
	jQ = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < d1 {
		goto b1
	}
	jR = m.G5
	*(*int32)(unsafe.Add(a, uint32(jR))) = d1 + 1
b1:
	jS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jS
b0:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if d2 != 0 {
		a2 = d2
		goto b2
	}
	jT = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[36])))
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d3 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	a2 = bG
b2:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if d4 != 0 {
		a3 = d4
		goto b4
	}
	jU = m.G14
	d5 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < d5 {
		goto b5
	}
	jV = m.G14
	*(*int32)(unsafe.Add(a, uint32(jV))) = d5 + 1
b5:
	d6 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d6
	a3 = d6
b4:
	if 2 < uint32(l2) {
		P = a2
		B = a3
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if jW != 0 {
		goto b6
	}
	dQ = l2
	goto C
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < dY {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = dY + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cG
	goto ai
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < dX {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = dX + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cF
	goto aj
al:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dW {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dW + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	goto ak
am:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dV {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dV + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	goto al
an:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dU + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC
	goto am
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dT {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dT + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	goto an
ap:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dS {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dS + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cA
	goto ao
bF:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dR {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dR + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cz
	goto ap
b6:
	cJ = l2 + 1
	if cJ == 3 {
		P = a2
		B = a3
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b+160+cJ<<2)))
	if jX == 0 {
		dQ = cJ
		goto C
	}
	cK = l2 + 2
	if cK == 3 {
		P = a2
		B = a3
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b+160+cK<<2)))
	if jY == 0 {
		dQ = cK
		goto C
	}
	P = a2
	B = a3
	goto a
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ec {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ec + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ed {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ed + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ee {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ee + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cS
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jZ != 0 {
		goto ci
	}
	j0 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[35])))
	ef = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ef {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ef + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cT
ci:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if j1 != 0 {
		goto ck
	}
	j2 = m.G26
	eg = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < eg {
		goto cl
	}
	j3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(j3))) = eg + 1
cl:
	j4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = j4
ck:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if j5 != 0 {
		goto cm
	}
	j6 = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < eh {
		goto cn
	}
	j7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j7))) = eh + 1
cn:
	j8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j8
cm:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ei != 0 {
		cU = ei
		goto co
	}
	j9 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[36])))
	ej = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ej {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ej + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bH
	cU = bH
co:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ek != 0 {
		P = cU
		B = ek
		goto a
	}
	ka = m.G14
	el = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < el {
		goto cq
	}
	kb = m.G14
	*(*int32)(unsafe.Add(a, uint32(kb))) = el + 1
cq:
	em = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = em
	P = cU
	B = em
	goto a
aA:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < eb {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = eb + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cP
	goto az
aB:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ea {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ea + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cO
	goto aA
aC:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < d9 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = d9 + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cN
	goto aB
aD:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < d8 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = d8 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cM
	goto aC
bV:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < d7 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = d7 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cL
	goto aD
bH:
	en = a4 + 8549
	goto bI
bJ:
	eo = 3
	goto bK
aE:
	iW = 0
	ao = iS
	ap = iW
	aq = b
	ar = iT
	as = iU
	at = iV
	au = iW
	goto b
n:
	iS = cd
	iT = ce
	iU = 0
	iV = cf
	goto aE
bM:
	ki = m.G26
	if Q == ki {
		goto aF
	}
	kj = m.G14
	if Q == kj {
		goto aF
	}
	kk = m.G5
	if Q != kk {
		goto cw
	}
aF:
	kl = m.G26
	es = base.B2i32(Q == kl)
cx:
	if es != 0 {
		goto cy
	}
	e = s
	goto k
cw:
	eq = 0
	er = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if eq <= er {
		es = er
		goto cx
	}
	cd = s
	ce = eq
	cf = 763
	goto n
cy:
	R = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if R == 0 {
		cd = s
		ce = 0
		cf = 764
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = et + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = Q
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eu + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = P
	ev = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ev {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ev + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = s
	ew = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ew {
		e = R
		goto k
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ex
	if ex != 0 {
		e = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = R
	goto k
aq:
	cd = e
	ce = iR
	cf = 766
	goto n
Q:
	iN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iN {
		ag = bx
		ah = b
		ai = by
		aj = bz
		ak = e
		al = bA
		am = bB
		an = bC
		goto e
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iO
	if iO != 0 {
		ag = bx
		ah = b
		ai = by
		aj = bz
		ak = e
		al = bA
		am = bB
		an = bC
		goto e
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ag = bx
	ah = b
	ai = by
	aj = bz
	ak = e
	al = bA
	am = bB
	an = bC
	goto e
c:
	if Z == 0 {
		ag = aa
		ah = b
		ai = ab
		aj = ac
		ak = e
		al = ad
		am = ae
		an = af
		goto e
	}
	bw = Z
	bx = aa
	by = ab
	bz = ac
	bA = ad
	bB = ae
	bC = af
	goto Q
o:
	iL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iL {
		Z = aG
		aa = aH
		ab = aI
		ac = aJ
		ad = aK
		ae = aL
		af = aM
		goto c
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iM
	if iM != 0 {
		Z = aG
		aa = aH
		ab = aI
		ac = aJ
		ad = aK
		ae = aL
		af = aM
		goto c
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	Z = aG
	aa = aH
	ab = aI
	ac = aJ
	ad = aK
	ae = aL
	af = aM
	goto c
aG:
	iJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iJ {
		goto aH
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iK
	if iK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aH:
	if dP == 0 {
		Z = dI
		aa = dJ
		ab = dK
		ac = dL
		ad = dM
		ae = dN
		af = dO
		goto c
	}
	aG = dI
	aH = dJ
	aI = dK
	aJ = dL
	aK = dM
	aL = dN
	aM = dO
	aN = dP
	goto o
R:
	iS = e
	iT = f
	iU = dz
	iV = dA
	goto aE
S:
	dz = 0
	dA = 772
	goto R
d:
	is = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < is {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = is + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, mr, b+112, int32(-2147483646), int32(0))
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < it {
		goto aI
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iu
	if iu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	if aF != 0 {
		goto cD
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 789
	au = v
	goto b
aJ:
	dy = 0
	t = dy
	p = ir
	u = dy
	v = dy
	goto d
T:
	dz = 0
	dA = 774
	goto R
U:
	b3 = 0
	bw = A
	bx = b3
	by = b3
	bz = b3
	bA = 775
	bB = b3
	bC = f
	goto Q
V:
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	t = dt
	p = du
	u = dv
	v = dx
	goto d
aK:
	lW = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[38])))
	if hy != 0 {
		goto cE
	}
	lX = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[39])))
	lY = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, hz, dj, lY)
	a = m.M
	if bp == 0 {
		goto cF
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hA {
		L = bp
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hA + 1
	L = bp
aL:
	l6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l7 = m.G32
	if l6 == l7 {
		goto cG
	}
	bq = L
	aA = 0
	hH = -2147483645
	hI = b + 112 | 4
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	b0 = Fn2583(m, bq, hI, hH)
	a = m.M
	if aA == 0 {
		goto W
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hJ {
		goto W
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hK
	if hK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	hL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hL {
		goto aM
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hM
	if hM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aM:
	if b0 == 0 {
		goto S
	}
	hN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hN {
		ir = b0
		goto aJ
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hO
	Y = 0
	if hO == Y {
		dt = Y
		du = b0
		dv = Y
		dw = f
		dx = Y
		goto V
	}
	t = Y
	p = b0
	u = Y
	v = Y
	goto d
f:
	hw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hw {
		goto aN
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hx
	if hx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	dB = bi
	dC = bk
	dD = bl
	dE = bm
	dF = bn
	dG = bj
	dH = bo
	goto bT
aO:
	X = hp
	bi = hq
	bj = hr
	bk = hu
	bl = hs
	bm = 0
	bn = ht
	bo = hv
	goto f
p:
	fn = b + 112 | 4
	c1 = 0
	j = c1
	k = c1
	l = c1
	d = a8
	z = bT
g:
	if a9 != 0 {
		goto cI
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k1 = m.G11
	fo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k0 != k1 {
		goto cJ
	}
	if fo <= z {
		goto q
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(k2+z<<2)))
	fp = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fp < 1073741824 {
		c4 = c2
		fr = fp
		goto aP
	}
	c5 = c2
aQ:
	n = c5
	av = z + 1
cK:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k6 = m.G13
	if fw == k6 {
		goto cL
	}
	k7 = m.G11
	if fw != k7 {
		goto cM
	}
	fx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fx != 2 {
		ba = fx
		goto aR
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fz {
		fA = fy
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fz + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fA = k8
cN:
	c6 = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(c6)))
	if fB <= 1073741823 {
		fI = bU
		fJ = fB
		c8 = c6
		goto aS
	}
	bb = bU
	bc = c6
aT:
	fK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fK {
		h = bb
		o = bc
		goto r
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fL
	if fL == 0 {
		fQ = n
		fR = bb
		fS = bc
		goto aU
	}
	h = bb
	o = bc
r:
	if k == 0 {
		goto X
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fT {
		goto X
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	if fU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if l == 0 {
		goto Y
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto Y
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	lj = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[36])))
	fX = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fX {
		H = da
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fX + 1
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[36])))
	H = ll
cO:
	if j == 0 {
		goto Z
	}
	fY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fY {
		goto Z
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fZ
	if fZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f0 + 1
cP:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f1
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	V = m.Env.PyObject_VectorcallMethod(m, ln, b+112, int32(-2147483647), f1)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto aV
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aV:
	if V != 0 {
		goto cQ
	}
	di = 781
aW:
	hi = H
	hj = di
cR:
	ag = hi
	ah = b
	ai = g
	aj = h
	ak = e
	al = hj
	am = o
	an = d
	goto e
aX:
	if 1073741823 < c0 {
		g = bQ
		bT = bR
		a9 = bS
		goto p
	}
	fm = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fm
	if fm != 0 {
		g = bQ
		bT = bR
		a9 = bS
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	g = bQ
	bT = bR
	a9 = bS
	goto p
cS:
	kY = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(kY)+112))
	if fk != 0 {
		goto cT
	}
	fl = 0
	hp = x
	hq = fl
	hr = a8
	hs = fj
	ht = fi
	hu = bK
	hv = fl
	goto aO
s:
	bP = 0
	X = bL
	bi = bP
	bj = bM
	bk = bP
	bl = bN
	bm = bP
	bn = bO
	bo = bP
	goto f
ar:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eL {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eL + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	eM = 0
	eN = m.Env.PyObject_VectorcallMethod(m, kE, b+112, int32(-2147483646), eM)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aY
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if eN != 0 {
		f = eN
		goto au
	}
	cd = e
	ce = eM
	cf = 769
	goto n
cV:
	kz = m.Env.PyUnicode_Equal(m, w, a6)
	a = m.M
	a7 = base.B2i32(kz != 0)
	goto m
l:
	eD = 766
	G = m.Env.PyObject_RichCompare(m, w, a6, int32(2))
	a = m.M
	if G != 0 {
		goto cW
	}
	eE = 0
	bL = w
	bM = eE
	bN = eE
	bO = eD
	goto s
bO:
	cW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kr = m.G25
	if cW == kr {
		goto l
	}
	ks = m.G27
	if cW != ks {
		goto cX
	}
	if w != a6 {
		goto l
	}
	a7 = 1
	goto m
cX:
	kt = m.G33
	if cW != kt {
		goto l
	}
	if w != a6 {
		goto cV
	}
	a7 = 1
	goto m
cW:
	ku = m.G26
	if G == ku {
		goto aZ
	}
	kv = m.G14
	if G == kv {
		goto aZ
	}
	kw = m.G5
	if G != kw {
		goto cY
	}
aZ:
	kx = m.G26
	cX = base.B2i32(G == kx)
cZ:
	eF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eF {
		goto a0
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eG
	if eG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a0:
	eH = 0
	if eH <= cX {
		a7 = cX
		goto m
	}
	bL = w
	bM = eH
	bN = 0
	bO = eD
	goto s
cY:
	ky = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cX = ky
	goto cZ
bS:
	kI = m.G26
	if D == kI {
		goto a1
	}
	kJ = m.G14
	if D == kJ {
		goto a1
	}
	kK = m.G5
	if D != kK {
		goto c0
	}
a1:
	kL = m.G26
	eZ = base.B2i32(D == kL)
c1:
	e0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e0 {
		goto a2
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e1
	if e1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	if eZ != 0 {
		goto c2
	}
	kM = m.G26
	if f == kM {
		goto a3
	}
	kN = m.G14
	if f == kN {
		goto a3
	}
	kO = m.G5
	if f != kO {
		goto c3
	}
a3:
	kP = m.G26
	hy = base.B2i32(f == kP)
	goto aK
c0:
	eX = 0
	eY = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eX <= eY {
		eZ = eY
		goto c1
	}
	bL = D
	bM = f
	bN = eX
	bO = 770
	goto s
c2:
	kQ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[36])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < e4 {
		a8 = cZ
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = e4 + 1
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[36])))
	a8 = kS
c4:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e5 {
		goto a4
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e6
	if e6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a4:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	kT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[40])))
	if T != 0 {
		goto c6
	}
	fd = c
c7:
	bJ = 0
	Z = fd
	aa = bJ
	ab = bJ
	ac = bJ
	ad = 778
	ae = bJ
	af = a8
	goto c
c3:
	e2 = 0
	e3 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if e2 <= e3 {
		hy = e3
		goto aK
	}
	dz = e2
	dA = 771
	goto R
c8:
	fe = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kW = m.G11
	if fe == kW {
		goto c9
	}
	kX = m.G13
	if fe != kX {
		goto da
	}
c9:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if ff <= 1073741823 {
		goto db
	}
	g = x
	bT = 0
	a9 = 0
	goto p
c6:
	e8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = e8 + 1
dc:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[41])))
	x = m.Env.PyObject_VectorcallMethod(m, kV, b+112, int32(-2147483647), T)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto a5
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a5:
	fb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fb {
		goto a6
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fc
	if fc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a6:
	if x != 0 {
		goto c8
	}
	fd = 0
	goto c7
da:
	fi = 778
	fj = 0
	bK = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if bK != 0 {
		goto cS
	}
	bL = x
	bM = a8
	bN = fj
	bO = fi
	goto s
db:
	fg = ff + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	fh = 0
	c0 = fg
	bQ = x
	bR = fh
	bS = fh
	goto aX
cT:
	kZ = *(*int32)(unsafe.Add(a, uint32(x)))
	c0 = kZ
	bQ = bK
	bR = -1
	bS = fk
	goto aX
a7:
	hl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hl {
		goto a8
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hm
	if hm != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	lS = Fn2729(m)
	a = m.M
	if lS != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hk
	hn = m.G1
	if U != 0 {
		goto de
	}
	ho = 29282
df:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hn + ho
	lT = m.G34
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, hn+56032, b+64)
	a = m.M
dd:
	Z = U
	aa = j
	ab = g
	ac = k
	ad = 778
	ae = l
	af = d
	goto c
aa:
	di = 782
	goto aW
ab:
	di = 784
	goto aW
a9:
	hi = i
	hj = hh
	goto cR
dg:
	hh = 788
	goto a9
q:
	fu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fu {
		t = j
		p = d
		u = k
		v = l
		goto d
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fv
	if fv != 0 {
		t = j
		p = d
		u = k
		v = l
		goto d
	}
	dt = j
	du = d
	dv = k
	dw = g
	dx = l
	goto V
cI:
	fs = m.T0[a9].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if fs != 0 {
		n = fs
		av = z
		goto cK
	}
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto q
	}
	k3 = m.G15
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = Fn2615(m, ft, k4)
	a = m.M
	if k5 != 0 {
		goto dh
	}
	aO = j
	aP = b
	aQ = g
	aR = k
	aS = e
	aT = 778
	aU = l
	aV = d
	goto E
aP:
	*(*int32)(unsafe.Add(a, uint32(c4))) = fr + 1
	c5 = c4
	goto aQ
cJ:
	if fo <= z {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g+16+z<<2)))
	fq = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fq {
		c5 = c3
		goto aQ
	}
	c4 = c3
	fr = fq
	goto aP
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
aU:
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
	h = fR
	o = fS
	goto r
di:
	fM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fM {
		goto ba
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fN
	if fN != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ba:
	lg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(lg)+112))
	U = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if U != 0 {
		goto dj
	}
	hk = 0
	goto a7
bb:
	hp = n
	hq = j
	hr = d
	hs = k
	ht = 778
	hu = g
	hv = l
	goto aO
cM:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto di
	}
	goto bb
aS:
	*(*int32)(unsafe.Add(a, uint32(c8))) = fJ + 1
	bb = fI
	bc = c8
	goto aT
dk:
	bV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fG {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fG + 1
dl:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741824 <= fH {
		bb = bV
		bc = c7
		goto aT
	}
	fI = bV
	fJ = fH
	c8 = c7
	goto aS
aR:
	if ba < 3 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	k9 = m.G1
	la = m.G34
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, k9+107293, b+32)
	a = m.M
	goto bb
cL:
	fC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fC == 2 {
		goto dk
	}
	ba = fC
	goto aR
dm:
	fD = 0
	if ba < fD {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	fE = m.G1
	if ba == 1 {
		goto do
	}
	fF = 29282
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fE + fF
	ld = m.G34
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_Format(m, le, fE+56032, b+48)
	a = m.M
dn:
	X = n
	bi = j
	bj = d
	bk = g
	bl = k
	bm = fD
	bn = 778
	bo = l
	goto f
do:
	fF = 107829
	goto dp
dj:
	bd = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bd == 0 {
		hk = 1
		goto a7
	}
	lh = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	li = Fn2728(m, lh, 2)
	a = m.M
	if !(0 <= li) {
		dI = U
		dJ = j
		dK = g
		dL = k
		dM = 778
		dN = l
		dO = d
		dP = y
		b5 = bd
		goto aG
	}
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fO {
		h = U
		o = bd
		goto r
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fP
	if fP != 0 {
		h = U
		o = bd
		goto r
	}
	fQ = y
	fR = U
	fS = bd
	goto aU
cQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f4 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = f4 + 1
dq:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f5
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	aw = m.Env.PyObject_VectorcallMethod(m, lp, b+112, int32(-2147483647), f5)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f6 {
		goto bc
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f7
	if f7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bc:
	f8 = 781
	if aw == 0 {
		X = V
		bi = H
		bj = d
		bk = g
		bl = h
		bm = 0
		bn = f8
		bo = o
		goto f
	}
	f9 = Fn2716(m, V, aw)
	a = m.M
	if !(0 <= f9) {
		X = V
		bi = H
		bj = d
		bk = g
		bl = h
		bm = aw
		bn = f8
		bo = o
		goto f
	}
	ga = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ga {
		goto bd
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gb
	if gb != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bd:
	gc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gc {
		goto be
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gd
	if gd != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
be:
	ge = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[38])))
	bW = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[39])))
	lr = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, lq, bW, lr)
	a = m.M
	if f9 == 0 {
		goto dr
	}
	if E == 0 {
		goto ds
	}
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		I = E
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gf + 1
	I = E
bf:
	lv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lw = m.G32
	if lv == lw {
		goto dt
	}
	be = I
	gm = -2147483645
	ax = 0
	gn = fn
du:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	bX = Fn2583(m, be, gn, gm)
	a = m.M
	if ax == 0 {
		goto ac
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gp {
		goto ac
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gq
	if gq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ac:
	gr = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gr {
		goto bg
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gs
	if gs != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bg:
	if bX == 0 {
		goto aa
	}
	gt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gt {
		i = bX
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gu
	if gu == 0 {
		gK = bX
		goto bh
	}
	i = bX
t:
	lC = m.G26
	if d == lC {
		goto bi
	}
	lD = m.G14
	if d == lD {
		goto bi
	}
	lE = m.G5
	if d != lE {
		goto dv
	}
bi:
	lF = m.G26
	gM = base.B2i32(d == lF)
dw:
	if gM != 0 {
		goto dx
	}
	gN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gN {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gN + 1
dy:
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gO {
		j = i
		k = h
		l = o
		d = i
		z = av
		goto g
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gP
	if gP != 0 {
		j = i
		k = h
		l = o
		d = i
		z = av
		goto g
	}
	hg = i
dz:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	k = h
	l = o
	d = hg
	z = av
	goto g
bh:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = gK
	goto t
dr:
	if E == 0 {
		goto dA
	}
	gv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gv {
		J = E
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gv + 1
	J = E
bj:
	lA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lB = m.G32
	if lA == lB {
		goto dB
	}
	bf = J
	gC = -2147483645
	ay = 0
	gD = fn
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	bY = Fn2583(m, bf, gD, gC)
	a = m.M
	if ay == 0 {
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gE {
		goto ad
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gF
	if gF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	gG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gG {
		goto bk
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gH
	if gH != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bk:
	if bY == 0 {
		goto ab
	}
	gI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gI {
		i = bY
		goto t
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gJ
	if gJ != 0 {
		i = bY
		goto t
	}
	gK = bY
	goto bh
ds:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto dD
	}
	ls = m.G20
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, gg, lt)
	a = m.M
	if lu == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	gh = Fn2594(m, bW)
	a = m.M
	if gh == 0 {
		goto aa
	}
	I = gh
	goto bf
dt:
	db = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gi {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gi + 1
dE:
	gj = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gj {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gj + 1
dF:
	gk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gk {
		goto bl
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gl
	if gl != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bl:
	be = db
	gm = 4
	ax = dc
	gn = b + 112
	goto du
dA:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto dG
	}
	lx = m.G20
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, gw, ly)
	a = m.M
	if lz == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	gx = Fn2594(m, bW)
	a = m.M
	if gx == 0 {
		goto ab
	}
	J = gx
	goto bj
dB:
	dd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	de = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gy {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gy + 1
dH:
	gz = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gz {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gz + 1
dI:
	gA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gA {
		goto bm
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gB
	if gB != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bm:
	bf = dd
	gC = 4
	ay = de
	gD = b + 112
	goto dC
dv:
	gL = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= gL {
		gM = gL
		goto dw
	}
	hh = 785
	goto a9
bn:
	goto dg
dx:
	gQ = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[38])))
	df = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[42])))
	lH = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lG, df, lH)
	a = m.M
	if bg == 0 {
		goto dJ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gR {
		K = bg
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gR + 1
	K = bg
bo:
	lL = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[43])))
	lM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gV == 0 {
		goto dK
	}
	lN = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, K, gU)
	a = m.M
	F = lN
dL:
	if F != 0 {
		goto dM
	}
	bw = K
	bx = i
	by = g
	bz = h
	bA = 788
	bB = o
	bC = d
	goto Q
dJ:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dN
	}
	lI = m.G20
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, gS, lJ)
	a = m.M
	if lK == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	gT = Fn2594(m, df)
	a = m.M
	if gT == 0 {
		goto bn
	}
	K = gT
	goto bo
dK:
	lO = m.Env.PyObject_GetAttr(m, K, gU)
	a = m.M
	F = lO
	goto dL
dM:
	gW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gW {
		goto bp
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gX
	if gX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bp:
	W = m.Env.PyList_New(m, int32(2))
	a = m.M
	if W == 0 {
		aG = 0
		aH = i
		aI = g
		aJ = h
		aK = 788
		aL = o
		aM = d
		aN = F
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gY {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gY + 1
dO:
	gZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = d
	g0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g0 {
		g1 = gZ
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g0 + 1
	lP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	g1 = lP
dP:
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = i
	lQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lR = m.G32
	if lQ == lR {
		goto dQ
	}
	az = 0
	g6 = -2147483647
	g7 = b + 116
	bh = F
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	bZ = Fn2583(m, bh, g7, g6)
	a = m.M
	if az == 0 {
		goto ae
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < g8 {
		goto ae
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g9
	if g9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ae:
	ha = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ha {
		goto bq
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hb
	if hb != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bq:
	hc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hc {
		goto br
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hd
	if hd != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
br:
	if bZ != 0 {
		goto dS
	}
	aO = i
	aP = b
	aQ = g
	aR = h
	aS = e
	aT = 788
	aU = o
	aV = d
	goto E
dQ:
	dg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < g2 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = g2 + 1
dT:
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < g3 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = g3 + 1
dU:
	g4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g4 {
		goto bs
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g5
	if g5 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bs:
	az = dh
	g6 = 2
	g7 = b + 112
	bh = dg
	goto dR
dS:
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < he {
		j = i
		k = h
		l = o
		d = bZ
		z = av
		goto g
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hf
	if hf != 0 {
		j = i
		k = h
		l = o
		d = bZ
		z = av
		goto g
	}
	hg = bZ
	goto dz
de:
	ho = 107829
	goto df
cE:
	l8 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[42])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, hz, dm, l9)
	a = m.M
	if br == 0 {
		goto dV
	}
	hP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hP {
		N = br
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hP + 1
	N = br
bt:
	md = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[43])))
	me = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if hT == 0 {
		goto dW
	}
	mf = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, N, hS)
	a = m.M
	A = mf
dX:
	if A != 0 {
		goto dY
	}
	bs = 0
	aG = bs
	aH = bs
	aI = bs
	aJ = bs
	aK = 774
	aL = bs
	aM = f
	aN = N
	goto o
cF:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dZ
	}
	lZ = m.G20
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, hB, l4)
	a = m.M
	if l5 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	hC = Fn2594(m, dj)
	a = m.M
	if hC == 0 {
		goto S
	}
	L = hC
	goto aL
cG:
	dk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hD {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hD + 1
d0:
	hE = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hE {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hE + 1
d1:
	hF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hF {
		goto bu
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hG
	if hG != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bu:
	bq = dk
	aA = dl
	hH = 4
	hI = b + 112
	goto cH
dV:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto d2
	}
	ma = m.G20
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, hQ, mb)
	a = m.M
	if mc == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	hR = Fn2594(m, dm)
	a = m.M
	if hR == 0 {
		goto T
	}
	N = hR
	goto bt
dW:
	mg = m.Env.PyObject_GetAttr(m, N, hS)
	a = m.M
	A = mg
	goto dX
dY:
	hU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hU {
		goto bv
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hV
	if hV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bv:
	hW = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[38])))
	dn = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[39])))
	mi = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, mh, dn, mi)
	a = m.M
	if bt == 0 {
		goto d3
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hX {
		O = bt
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hX + 1
	O = bt
bw:
	mm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mn = m.G32
	if mm == mn {
		goto d4
	}
	aB = 0
	h4 = b + 112 | 4
	bu = O
	h5 = -2147483645
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	dq = Fn2583(m, bu, h4, h5)
	a = m.M
	if aB == 0 {
		goto af
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h6 {
		goto af
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h7
	if h7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
af:
	h8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h8 {
		goto bx
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h9
	if h9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bx:
	if dq == 0 {
		goto U
	}
	aC = m.Env.PyList_New(m, int32(2))
	a = m.M
	if aC != 0 {
		goto d6
	}
	b1 = 0
	aG = A
	aH = b1
	aI = b1
	aJ = b1
	aK = 775
	aL = b1
	aM = f
	aN = dq
	goto o
d3:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto d7
	}
	mj = m.G20
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_GivenExceptionMatches(m, hY, mk)
	a = m.M
	if ml == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	hZ = Fn2594(m, dn)
	a = m.M
	if hZ == 0 {
		goto U
	}
	O = hZ
	goto bw
d4:
	do = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(O)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < h0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = h0 + 1
d8:
	h1 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < h1 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = h1 + 1
d9:
	h2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h2 {
		goto by
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h3
	if h3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
by:
	aB = dp
	h4 = b + 112
	bu = do
	h5 = 4
	goto d5
d6:
	ia = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ia {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ia + 1
ea:
	ib = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(ib)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(ib))) = f
	mo = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mp = m.G32
	if mo == mp {
		goto eb
	}
	bv = A
	aD = 0
	ih = b + 116
	ii = -2147483647
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	b2 = Fn2583(m, bv, ih, ii)
	a = m.M
	if aD == 0 {
		goto ag
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ij {
		goto ag
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ik
	if ik != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	il = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < il {
		goto bz
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = im
	if im != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bz:
	in = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < in {
		goto bA
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = io
	if io != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bA:
	if b2 == 0 {
		goto T
	}
	ip = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ip {
		ir = b2
		goto aJ
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iq
	aE = 0
	if iq != 0 {
		t = aE
		p = b2
		u = aE
		v = aE
		goto d
	}
	dt = aE
	du = b2
	dv = aE
	dw = f
	dx = aE
	goto V
eb:
	dr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ic {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ic + 1
ed:
	id = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < id {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = id + 1
ee:
	ie = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ie {
		goto bB
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ig
	if ig != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bB:
	bv = dr
	aD = ds
	ih = b + 112
	ii = 2
	goto ec
cD:
	iv = Fn2746(m, p, aF)
	a = m.M
	if !(0 <= iv) {
		aO = t
		aP = b
		aQ = aF
		aR = u
		aS = e
		aT = 789
		aU = v
		aV = p
		goto E
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iw {
		goto bC
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ix
	if ix != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bC:
	if iv == 0 {
		goto h
	}
	ms = m.G26
	if B == ms {
		goto bD
	}
	mt = m.G14
	if B == mt {
		goto bD
	}
	mu = m.G5
	if B != mu {
		goto ef
	}
bD:
	mv = m.G26
	iz = base.B2i32(B == mv)
eg:
	if iz == 0 {
		goto eh
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iA {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iA + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	b4 = m.Env.PyObject_VectorcallMethod(m, mx, b+112, int32(-2147483645), int32(0))
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iB {
		goto bE
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iC
	if iC != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bE:
	if b4 != 0 {
		goto ej
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 791
	au = v
	goto b
h:
	iF = m.G5
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if iG <= 1073741823 {
		goto ek
	}
	bD = e
	aW = iF
	aX = t
	r = b
	aY = p
	aZ = u
	a0 = v
	goto ax
ef:
	iy = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= iy {
		iz = iy
		goto eg
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 790
	au = v
	goto b
eh:
	my = m.Env.PyObject_DelItem(m, c, q)
	a = m.M
	if 0 <= my {
		goto el
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 793
	au = v
	goto b
ej:
	iD = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iD {
		goto h
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iE
	if iE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto h
el:
	mz = m.Env.PyObject_SetItem(m, c, q, p)
	a = m.M
	if 0 <= mz {
		goto h
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 794
	au = v
	goto b
ek:
	iH = m.G5
	*(*int32)(unsafe.Add(a, uint32(iH))) = iG + 1
	bD = e
	aW = iH
	aX = t
	r = b
	aY = p
	aZ = u
	a0 = v
	goto ax
bU:
	iI = 0
	dI = iI
	dJ = dB
	dK = dC
	dL = dD
	dM = dF
	dN = dH
	dO = dG
	dP = iI
	b5 = dE
	goto aG
}
func Fn3971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, la, b, lb, ba, bE, bF, cC, bG, lc, ld, le, lf, cD, lg, lh int32
	var li, lj, cE, lk, ll, lm, ln, cF, lo, lp, lq, lr, bH, cG, ls, lt int32
	var cH, lu, lv, lw, lx, bI, cI, ly, lz, bJ, cJ, lA, lB, bK, cK, lC int32
	var lD, cL, lE, lF, lG, lH, cM, lI, lJ, lK, lL, cN, lM, lN, lO, bL int32
	var cO, lP, lQ, cP, lR, lS, lT, lU, bM, cQ, lV, lW, bN, cR, lX, lY int32
	var bO, cS, lZ, l4, cT, l5, l6, l7, l8, cU, l9, ma, mb, mc, cV, md int32
	var me, mf, mg, cW, mh, mi, mj, mk, cX, ml, mm, mn, mo, cY, mp, mq int32
	var mr, ms, cZ, mt, mu, mv, mw, c0, mx, my, mz, mA, c1, mB, mC, mD int32
	var mE, bP, c2, mF, mG, c3, mH, mI, mJ, mK, c4, mL, mM, mN, mO, c5 int32
	var mP, mQ, mR, mS, c6, mT, mU, mV, mW, c7, mX, mY, mZ, m0, c8, m1 int32
	var m2, m3, m4, c9, m5, m6, da, bb, db, bQ, dc, m7, dd, m8, de, bR int32
	var df, m9, dg, na, dh, bS, di, nb, dj, nc, dk, bT, dl, nd, dm, ne int32
	var dn, bU, do, nf, dp, ng, dq, bV, nh, bc, ni, nj, nk, bd, dr, nl int32
	var nm, ds, nn, no, np, nq, dt, nr, ns, nt, nu, du, nv, nw, nx, ny int32
	var bW, dv, nz, nA, dw, nB, nC, nD, nE, bX, dx, nF, nG, bY, dy, nH int32
	var nI, bZ, dz, nJ, nK, dA, nL, nM, nN, nO, dB, nP, nQ, nR, nS, dC int32
	var nT, nU, nV, b0, dD, nW, nX, dE, nY, nZ, n0, n1, b1, dF, n2, n3 int32
	var b2, dG, n4, n5, b3, dH, n6, n7, dI, n8, n9, oa, ob, dJ, oc, od int32
	var oe, of, dK, og, oh, oi, oj, dL, ok, ol, om, on, dM, oo, op, oq int32
	var or, dN, os, ot, ou, ov, dO, ow, ox, oy, oz, dP, oA, oB, oC, oD int32
	var dQ, oE, oF, oG, oH, b4, dR, oI, oJ, dS, oK, oL, oM, oN, dT, oO int32
	var oP, oQ, oR, dU, oS, oT, oU, oV, dV, oW, oX, oY, oZ, dW, o0, o1 int32
	var o2, o3, dX, o4, o5, o6, o7, dY, o8, o9, dZ, be, d0, b5, d1, pa int32
	var d2, pb, d3, b6, d4, pc, d5, pd, d6, b7, d7, pe, d8, pf, d9, b8 int32
	var ea, pg, eb, ph, ec, b9, ed, pi, ee, pj, ef, am, bf, aK, aL, bg int32
	var bh, pk, eg, pl, pm, y, pn, po, eh, aa, ei, ej, ek, pp, pq, pr int32
	var el, em, en, eo, ep, eq, ps, pt, pu, z, er, es, et, eu, ev, ew int32
	var pv, ex, aM, ey, c, pw, ez, px, bi, py, pz, pA, ca, bj, eA, eB int32
	var eC, eD, pB, eE, eF, pC, eG, pD, eH, pE, pF, eI, pG, eJ, pH, eK int32
	var pI, pJ, eL, pK, eM, pL, eN, pM, pN, eO, pO, eP, pP, eQ, pQ, pR int32
	var eR, pS, eS, pT, eT, pU, pV, eU, pW, eV, pX, eW, pY, pZ, eX, p0 int32
	var eY, p1, eZ, p2, p3, e0, p4, e1, p5, e2, p6, p7, e3, p8, e4, p9 int32
	var e5, qa, qb, e6, qc, e7, qd, e8, qe, qf, e9, qg, fa, qh, fb, qi int32
	var qj, fc, qk, fd, ql, fe, qm, qn, ff, qo, fg, qp, fh, qq, qr, fi int32
	var qs, fj, qt, fk, qu, qv, fl, qw, fm, qx, fn, qy, qz, fo, qA, fp int32
	var qB, fq, qC, qD, fr, qE, qF, qG, qH, fs, ft, fu, A, aN, j, qI int32
	var fv, qJ, fw, qK, qL, fx, fy, fz, fA, qM, fB, qN, fC, qO, qP, fD int32
	var qQ, fE, qR, fF, qS, qT, fG, fH, fI, fJ, qU, fK, qV, qW, fL, qX int32
	var fM, qY, fN, qZ, q0, q1, q2, fO, q3, fP, q4, fQ, q5, q6, q7, q8 int32
	var fR, q9, fS, ra, fT, rb, rc, k, rd, re, rf, rg, fU, fV, fW, fX int32
	var fY, rh, ri, rj, fZ, rk, f0, rl, rm, l, f1, rn, ro, rp, rq, f2 int32
	var f3, f4, f5, f6, rr, rs, rt, ru, rv, rw, rx, f7, ry, f8, rz, rA int32
	var n, f9, rB, rC, rD, rE, ga, gb, gc, gd, ge, rF, rG, rH, rI, rJ int32
	var rK, rL, rM, gf, gg, gh, rN, rO, J, rP, gi, rQ, gj, rR, rS, B int32
	var gk, gl, gm, rT, rU, cb, cc, gn, gp, gq, gr, aO, cd, gs, gt, C int32
	var gu, gv, aP, o, rV, gw, rW, gx, rX, rY, gy, gz, gA, gB, rZ, r0 int32
	var r1, r2, gC, gD, r3, r4, K, r5, gE, r6, gF, r7, r8, p, gG, gH int32
	var r9, sa, an, sb, sc, ce, cf, gI, gJ, gK, gL, bk, ao, gM, gN, cg int32
	var sd, se, ab, gO, bl, gP, gQ, gR, gS, gT, gU, ch, gV, gW, gX, gY int32
	var gZ, g0, sf, g1, sg, g2, sh, si, g3, g4, sj, sk, L, sl, sm, ci int32
	var cj, g5, g6, g7, g8, aQ, ck, g9, ha, ac, hb, hc, sn, hd, so, he int32
	var sp, sq, hf, hg, hh, hi, ad, sr, hj, ss, hk, st, su, hl, hm, hn int32
	var ho, sv, sw, N, sx, hp, sy, hq, sz, sA, D, hr, hs, sB, sC, cl int32
	var cm, ht, hu, hv, hw, hx, ap, hy, bm, sD, ae, hz, af, hA, hB, hC int32
	var hD, hE, hF, hG, sE, hH, sF, hI, sG, sH, hJ, hK, hL, hM, sI, sJ int32
	var O, sK, hN, sL, hO, sM, sN, g, hP, hQ, sO, hR, sP, hS, sQ, sR int32
	var E, hT, sS, hU, sT, hV, sU, sV, P, hW, hX, sW, hY, sX, hZ, sY int32
	var sZ, F, h0, h1, h2, s0, h3, s1, h4, s2, s3, aq, h5, h6, s4, s5 int32
	var cn, co, h7, h8, h9, ia, ib, cp, ic, aR, Q, id, ie, ig, ih, ii int32
	var ij, s6, ik, s7, il, s8, s9, G, im, ta, in, tb, io, tc, td, ip int32
	var iq, ir, is, it, iu, te, iv, tf, iw, ag, tg, ix, th, iy, ti, tj int32
	var iz, iA, iB, iC, tk, iD, tl, iE, tm, tn, h, iF, to, tp, ar, tq int32
	var tr, aS, iG, iH, ts, tt, bn, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var iR, tu, iS, tv, iT, tw, tx, f, iU, iV, ty, tz, as, tA, tB, aT int32
	var iW, tC, tD, bo, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, tE, i7 int32
	var tF, i8, tG, tH, i, i9, ja, tI, tJ, at, tK, tL, aU, jb, jc, jd int32
	var tM, tN, bp, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, e, jo, jp int32
	var tO, tP, tQ, tR, jq, tS, tT, tU, tV, jr, tW, tX, tY, tZ, js, t0 int32
	var t1, t2, t3, jt, t4, t5, t6, t7, ju, t8, t9, ua, ub, bq, uc, ud int32
	var ue, uf, ug, uh, R, ui, jv, uj, jw, uk, ul, ah, jx, jy, jz, jA int32
	var um, un, q, jB, jC, jD, br, uo, up, au, jE, cq, jF, jG, jH, uq int32
	var ur, av, cr, jI, jJ, jK, us, ut, uu, cs, jL, jM, bs, uv, uw, ux int32
	var uy, uz, jN, ct, jO, uA, uB, uC, uD, uE, H, uF, jP, uG, uH, uI int32
	var uJ, uK, uL, uM, uN, uO, jQ, jR, uP, jS, uQ, jT, uR, uS, jU, jV int32
	var jW, jX, uT, uU, I, uV, jY, uW, jZ, uX, uY, aw, uZ, u0, cu, cv int32
	var j0, j1, j2, j3, cw, j4, j5, aV, ai, j6, j7, j8, j9, u1, ka, u2 int32
	var kb, u3, u4, kc, kd, ke, kf, u5, kg, kh, aj, u6, ki, u7, kj, u8 int32
	var u9, kk, kl, km, kn, va, ko, vb, kp, vc, vd, ve, vf, kq, kr, ks int32
	var vg, vh, bt, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF int32
	var kG, kH, S, bu, bv, bw, bx, cx, cy, kI, kJ, kK, kL, r, s, t int32
	var kM, kN, kO, kP, kQ, kR, kS, T, U, V, W, X, Y, Z, kT, kU int32
	var aW, aX, aY, aZ, a0, a1, ax, ay, az, aA, aB, aC, kV, kW, a2, a3 int32
	var a4, a5, a6, by, bz, bA, bB, bC, kX, kY, aD, aE, aF, aG, u, v int32
	var w, x, kZ, k0, a7, a8, a9, aH, aI, aJ, k1, k2, ak, al, k3, k4 int32
	var d, k5, cz, cA, bD, k6, k7, k8, k9 int32
	_, _, _ = nk, pA, uO
	cB = 0
	la = m.G0
	b = la - 416
	m.G0 = b
	base.MemoryFill(m, b+256, cB, int32(160))
	lb = m.G1
	base.MemoryCopy(m, b+80, lb+765008, int32(164))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == cB {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE < 0 {
		goto m
	}
	if bE == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi + 107829
	py = m.G16
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.Env.PyErr_Format(m, pz, bi+107209, b+16)
	a = m.M
m:
	ca = 0
aX:
	bj = *(*int32)(unsafe.Add(a, uint32(b+256+ca)))
	if bj == 0 {
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eA {
		goto n
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eB
	if eB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
n:
	eC = ca + 4
	if eC != 160 {
		ca = eC
		goto aX
	}
	eD = m.G1
	Fn3811(m, eD+87598, 74, eD+1634)
	a = m.M
	k9 = 0
aY:
	m.G0 = b + 416
	return k9
z:
	eF = 0
	if eF <= eE {
		goto aZ
	}
	d = 896
a:
	k5 = m.G1
	Fn3811(m, k5+87598, d, k5+1634)
	a = m.M
	cz = eF
A:
	cA = 0
a0:
	bD = *(*int32)(unsafe.Add(a, uint32(b+256+cA)))
	if bD == 0 {
		goto o
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < k6 {
		goto o
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = k7
	if k7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
o:
	k8 = cA + 4
	if k8 != 160 {
		cA = k8
		goto a0
	}
	k9 = cz
	goto aY
a1:
	pB = m.Env.PyObject_SetAttr(m, c, ey, am)
	a = m.M
	eE = pB
	goto z
h:
	pk = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+388))
	pl = *(*int32)(unsafe.Add(a, uint32(b)+384))
	pm = *(*int32)(unsafe.Add(a, uint32(b)+380))
	y = *(*int32)(unsafe.Add(a, uint32(b)+376))
	pn = *(*int32)(unsafe.Add(a, uint32(b)+372))
	po = *(*int32)(unsafe.Add(a, uint32(b)+368))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+364))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+356))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+352))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+348))
	pp = *(*int32)(unsafe.Add(a, uint32(b)+344))
	pq = *(*int32)(unsafe.Add(a, uint32(b)+340))
	pr = *(*int32)(unsafe.Add(a, uint32(b)+336))
	el = *(*int32)(unsafe.Add(a, uint32(b)+332))
	em = *(*int32)(unsafe.Add(a, uint32(b)+328))
	en = *(*int32)(unsafe.Add(a, uint32(b)+324))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ps = *(*int32)(unsafe.Add(a, uint32(b)+308))
	pt = *(*int32)(unsafe.Add(a, uint32(b)+304))
	pu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	z = *(*int32)(unsafe.Add(a, uint32(b)+296))
	er = *(*int32)(unsafe.Add(a, uint32(b)+292))
	es = *(*int32)(unsafe.Add(a, uint32(b)+288))
	et = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+272))
	pv = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ey = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[45])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+256))
	pw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(pw)+76))
	if ez == 0 {
		goto a1
	}
	px = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, c, ey, am)
	a = m.M
	eE = px
	goto z
x:
	if l2 != 1 {
		goto aW
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if dr < 1073741824 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bd
a3:
	nm = m.G5
	ds = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < ds {
		goto a4
	}
	nn = m.G5
	*(*int32)(unsafe.Add(a, uint32(nn))) = ds + 1
a4:
	no = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = no
a5:
	np = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if np != 0 {
		goto a6
	}
	nq = m.G14
	dt = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < dt {
		goto a7
	}
	nr = m.G14
	*(*int32)(unsafe.Add(a, uint32(nr))) = dt + 1
a7:
	ns = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ns
a6:
	nt = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if nt != 0 {
		goto a8
	}
	nu = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < du {
		goto a9
	}
	nv = m.G5
	*(*int32)(unsafe.Add(a, uint32(nv))) = du + 1
a9:
	nw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = nw
a8:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if nx != 0 {
		goto ba
	}
	ny = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[46])))
	dv = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dv {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dv + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bW
ba:
	nz = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if nz != 0 {
		goto bc
	}
	nA = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < dw {
		goto bd
	}
	nB = m.G5
	*(*int32)(unsafe.Add(a, uint32(nB))) = dw + 1
bd:
	nC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = nC
bc:
	nD = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if nD != 0 {
		goto be
	}
	nE = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[47])))
	dx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dx {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dx + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bX
be:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if nF != 0 {
		goto bg
	}
	nG = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[48])))
	dy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dy {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dy + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bY
bg:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if nH != 0 {
		goto bi
	}
	nI = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[49])))
	dz = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dz + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bZ
bi:
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if nJ != 0 {
		goto bk
	}
	nK = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < dA {
		goto bl
	}
	nL = m.G5
	*(*int32)(unsafe.Add(a, uint32(nL))) = dA + 1
bl:
	nM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = nM
bk:
	nN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if nN != 0 {
		goto bm
	}
	nO = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < dB {
		goto bn
	}
	nP = m.G5
	*(*int32)(unsafe.Add(a, uint32(nP))) = dB + 1
bn:
	nQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = nQ
bm:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if nR != 0 {
		goto bo
	}
	nS = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < dC {
		goto bp
	}
	nT = m.G5
	*(*int32)(unsafe.Add(a, uint32(nT))) = dC + 1
bp:
	nU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = nU
bo:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if nV != 0 {
		goto bq
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dD {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dD + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b0
bq:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if nW != 0 {
		goto bs
	}
	nX = m.G26
	dE = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < dE {
		goto bt
	}
	nY = m.G26
	*(*int32)(unsafe.Add(a, uint32(nY))) = dE + 1
bt:
	nZ = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = nZ
bs:
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if n0 != 0 {
		goto bu
	}
	n1 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[50])))
	dF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dF {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dF + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = b1
bu:
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if n2 != 0 {
		goto bw
	}
	n3 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[51])))
	dG = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dG + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = b2
bw:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if n4 != 0 {
		goto by
	}
	n5 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[52])))
	dH = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dH {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dH + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b3
by:
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if n6 != 0 {
		goto bA
	}
	n7 = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < dI {
		goto bB
	}
	n8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n8))) = dI + 1
bB:
	n9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n9
bA:
	oa = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if oa != 0 {
		goto bC
	}
	ob = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < dJ {
		goto bD
	}
	oc = m.G5
	*(*int32)(unsafe.Add(a, uint32(oc))) = dJ + 1
bD:
	od = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = od
bC:
	oe = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if oe != 0 {
		goto bE
	}
	of = m.G5
	dK = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < dK {
		goto bF
	}
	og = m.G5
	*(*int32)(unsafe.Add(a, uint32(og))) = dK + 1
bF:
	oh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = oh
bE:
	oi = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if oi != 0 {
		goto bG
	}
	oj = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < dL {
		goto bH
	}
	ok = m.G5
	*(*int32)(unsafe.Add(a, uint32(ok))) = dL + 1
bH:
	ol = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ol
bG:
	om = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if om != 0 {
		goto bI
	}
	on = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < dM {
		goto bJ
	}
	oo = m.G5
	*(*int32)(unsafe.Add(a, uint32(oo))) = dM + 1
bJ:
	op = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = op
bI:
	oq = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if oq != 0 {
		goto bK
	}
	or = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < dN {
		goto bL
	}
	os = m.G5
	*(*int32)(unsafe.Add(a, uint32(os))) = dN + 1
bL:
	ot = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ot
bK:
	ou = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if ou != 0 {
		goto bM
	}
	ov = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < dO {
		goto bN
	}
	ow = m.G5
	*(*int32)(unsafe.Add(a, uint32(ow))) = dO + 1
bN:
	ox = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ox
bM:
	oy = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if oy != 0 {
		goto bO
	}
	oz = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < dP {
		goto bP
	}
	oA = m.G5
	*(*int32)(unsafe.Add(a, uint32(oA))) = dP + 1
bP:
	oB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = oB
bO:
	oC = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if oC != 0 {
		goto bQ
	}
	oD = m.G5
	dQ = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < dQ {
		goto bR
	}
	oE = m.G5
	*(*int32)(unsafe.Add(a, uint32(oE))) = dQ + 1
bR:
	oF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = oF
bQ:
	oG = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if oG != 0 {
		goto bS
	}
	oH = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[47])))
	dR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dR {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dR + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b4
bS:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if oI != 0 {
		goto bU
	}
	oJ = m.G26
	dS = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if 1073741823 < dS {
		goto bV
	}
	oK = m.G26
	*(*int32)(unsafe.Add(a, uint32(oK))) = dS + 1
bV:
	oL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = oL
bU:
	oM = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if oM != 0 {
		goto bW
	}
	oN = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < dT {
		goto bX
	}
	oO = m.G5
	*(*int32)(unsafe.Add(a, uint32(oO))) = dT + 1
bX:
	oP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = oP
bW:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if oQ != 0 {
		goto bY
	}
	oR = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(oR)))
	if 1073741823 < dU {
		goto bZ
	}
	oS = m.G5
	*(*int32)(unsafe.Add(a, uint32(oS))) = dU + 1
bZ:
	oT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = oT
bY:
	oU = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if oU != 0 {
		goto b0
	}
	oV = m.G5
	dV = *(*int32)(unsafe.Add(a, uint32(oV)))
	if 1073741823 < dV {
		goto b1
	}
	oW = m.G5
	*(*int32)(unsafe.Add(a, uint32(oW))) = dV + 1
b1:
	oX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = oX
b0:
	oY = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if oY != 0 {
		goto b2
	}
	oZ = m.G5
	dW = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if 1073741823 < dW {
		goto b3
	}
	o0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o0))) = dW + 1
b3:
	o1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = o1
b2:
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if o2 != 0 {
		goto b4
	}
	o3 = m.G26
	dX = *(*int32)(unsafe.Add(a, uint32(o3)))
	if 1073741823 < dX {
		goto b5
	}
	o4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(o4))) = dX + 1
b5:
	o5 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = o5
b4:
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if o6 != 0 {
		goto b6
	}
	o7 = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < dY {
		goto b7
	}
	o8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o8))) = dY + 1
b7:
	o9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = o9
b6:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if dZ != 0 {
		b5 = dZ
		goto b8
	}
	be = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < d0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = d0 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = be
	b5 = be
b8:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if d1 != 0 {
		b6 = d1
		goto ca
	}
	pa = m.G26
	d2 = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < d2 {
		goto cb
	}
	pb = m.G26
	*(*int32)(unsafe.Add(a, uint32(pb))) = d2 + 1
cb:
	d3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d3
	b6 = d3
ca:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if d4 != 0 {
		b7 = d4
		goto cc
	}
	pc = m.G5
	d5 = *(*int32)(unsafe.Add(a, uint32(pc)))
	if 1073741823 < d5 {
		goto cd
	}
	pd = m.G5
	*(*int32)(unsafe.Add(a, uint32(pd))) = d5 + 1
cd:
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = d6
	b7 = d6
cc:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if d7 != 0 {
		b8 = d7
		goto ce
	}
	pe = m.G26
	d8 = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < d8 {
		goto cf
	}
	pf = m.G26
	*(*int32)(unsafe.Add(a, uint32(pf))) = d8 + 1
cf:
	d9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = d9
	b8 = d9
ce:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if ea != 0 {
		b9 = ea
		goto cg
	}
	pg = m.G5
	eb = *(*int32)(unsafe.Add(a, uint32(pg)))
	if 1073741823 < eb {
		goto ch
	}
	ph = m.G5
	*(*int32)(unsafe.Add(a, uint32(ph))) = eb + 1
ch:
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ec
	b9 = ec
cg:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if ed != 0 {
		am = b9
		bf = b5
		aK = b6
		aL = b7
		bg = b8
		bh = ed
		goto h
	}
	pi = m.G5
	ee = *(*int32)(unsafe.Add(a, uint32(pi)))
	if 1073741823 < ee {
		goto ci
	}
	pj = m.G5
	*(*int32)(unsafe.Add(a, uint32(pj))) = ee + 1
ci:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ef
	am = b9
	bf = b5
	aK = b6
	aL = b7
	bg = b8
	bh = ef
	goto h
y:
	bG = 0
	lc = m.G1
	ld = Fn3972(m, l3, l1+l2<<2, b+80, bG, b+256, l2, bE, lc+87686, bG)
	a = m.M
	if ld < bG {
		goto m
	}
	le = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if le != 0 {
		goto cj
	}
	lf = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < cD {
		goto ck
	}
	lg = m.G5
	*(*int32)(unsafe.Add(a, uint32(lg))) = cD + 1
ck:
	lh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lh
cj:
	li = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if li != 0 {
		goto cl
	}
	lj = m.G14
	cE = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < cE {
		goto cm
	}
	lk = m.G14
	*(*int32)(unsafe.Add(a, uint32(lk))) = cE + 1
cm:
	ll = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ll
cl:
	lm = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if lm != 0 {
		goto cn
	}
	ln = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < cF {
		goto co
	}
	lo = m.G5
	*(*int32)(unsafe.Add(a, uint32(lo))) = cF + 1
co:
	lp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = lp
cn:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if lq != 0 {
		goto cp
	}
	lr = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[46])))
	cG = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cG {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cG + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bH
cp:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ls != 0 {
		goto cr
	}
	lt = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < cH {
		goto cs
	}
	lu = m.G5
	*(*int32)(unsafe.Add(a, uint32(lu))) = cH + 1
cs:
	lv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = lv
cr:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lw != 0 {
		goto ct
	}
	lx = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[47])))
	cI = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cI {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cI + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bI
ct:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if ly != 0 {
		goto cv
	}
	lz = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[48])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cJ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cJ + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bJ
cv:
	lA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if lA != 0 {
		goto cx
	}
	lB = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[49])))
	cK = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cK {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cK + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bK
cx:
	lC = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if lC != 0 {
		goto cz
	}
	lD = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < cL {
		goto cA
	}
	lE = m.G5
	*(*int32)(unsafe.Add(a, uint32(lE))) = cL + 1
cA:
	lF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = lF
cz:
	lG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if lG != 0 {
		goto cB
	}
	lH = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < cM {
		goto cC
	}
	lI = m.G5
	*(*int32)(unsafe.Add(a, uint32(lI))) = cM + 1
cC:
	lJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lJ
cB:
	lK = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if lK != 0 {
		goto cD
	}
	lL = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < cN {
		goto cE
	}
	lM = m.G5
	*(*int32)(unsafe.Add(a, uint32(lM))) = cN + 1
cE:
	lN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = lN
cD:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if lO != 0 {
		goto cF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cO {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cO + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bL
cF:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if lP != 0 {
		goto cH
	}
	lQ = m.G26
	cP = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < cP {
		goto cI
	}
	lR = m.G26
	*(*int32)(unsafe.Add(a, uint32(lR))) = cP + 1
cI:
	lS = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = lS
cH:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if lT != 0 {
		goto cJ
	}
	lU = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[50])))
	cQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cQ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cQ + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bM
cJ:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if lV != 0 {
		goto cL
	}
	lW = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[51])))
	cR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cR {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cR + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bN
cL:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if lX != 0 {
		goto cN
	}
	lY = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[52])))
	cS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cS {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cS + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bO
cN:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if lZ != 0 {
		goto cP
	}
	l4 = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < cT {
		goto cQ
	}
	l5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l5))) = cT + 1
cQ:
	l6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l6
cP:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if l7 != 0 {
		goto cR
	}
	l8 = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < cU {
		goto cS
	}
	l9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l9))) = cU + 1
cS:
	ma = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ma
cR:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if mb != 0 {
		goto cT
	}
	mc = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < cV {
		goto cU
	}
	md = m.G5
	*(*int32)(unsafe.Add(a, uint32(md))) = cV + 1
cU:
	me = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = me
cT:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if mf != 0 {
		goto cV
	}
	mg = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < cW {
		goto cW
	}
	mh = m.G5
	*(*int32)(unsafe.Add(a, uint32(mh))) = cW + 1
cW:
	mi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mi
cV:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if mj != 0 {
		goto cX
	}
	mk = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < cX {
		goto cY
	}
	ml = m.G5
	*(*int32)(unsafe.Add(a, uint32(ml))) = cX + 1
cY:
	mm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = mm
cX:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if mn != 0 {
		goto cZ
	}
	mo = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < cY {
		goto c0
	}
	mp = m.G5
	*(*int32)(unsafe.Add(a, uint32(mp))) = cY + 1
c0:
	mq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = mq
cZ:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if mr != 0 {
		goto c1
	}
	ms = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < cZ {
		goto c2
	}
	mt = m.G5
	*(*int32)(unsafe.Add(a, uint32(mt))) = cZ + 1
c2:
	mu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = mu
c1:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if mv != 0 {
		goto c3
	}
	mw = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < c0 {
		goto c4
	}
	mx = m.G5
	*(*int32)(unsafe.Add(a, uint32(mx))) = c0 + 1
c4:
	my = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = my
c3:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if mz != 0 {
		goto c5
	}
	mA = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < c1 {
		goto c6
	}
	mB = m.G5
	*(*int32)(unsafe.Add(a, uint32(mB))) = c1 + 1
c6:
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = mC
c5:
	mD = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if mD != 0 {
		goto c7
	}
	mE = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[47])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < c2 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = c2 + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bP
c7:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if mF != 0 {
		goto c9
	}
	mG = m.G26
	c3 = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < c3 {
		goto da
	}
	mH = m.G26
	*(*int32)(unsafe.Add(a, uint32(mH))) = c3 + 1
da:
	mI = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = mI
c9:
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if mJ != 0 {
		goto db
	}
	mK = m.G5
	c4 = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < c4 {
		goto dc
	}
	mL = m.G5
	*(*int32)(unsafe.Add(a, uint32(mL))) = c4 + 1
dc:
	mM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = mM
db:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if mN != 0 {
		goto dd
	}
	mO = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < c5 {
		goto de
	}
	mP = m.G5
	*(*int32)(unsafe.Add(a, uint32(mP))) = c5 + 1
de:
	mQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = mQ
dd:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if mR != 0 {
		goto df
	}
	mS = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < c6 {
		goto dg
	}
	mT = m.G5
	*(*int32)(unsafe.Add(a, uint32(mT))) = c6 + 1
dg:
	mU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = mU
df:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if mV != 0 {
		goto dh
	}
	mW = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < c7 {
		goto di
	}
	mX = m.G5
	*(*int32)(unsafe.Add(a, uint32(mX))) = c7 + 1
di:
	mY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = mY
dh:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if mZ != 0 {
		goto dj
	}
	m0 = m.G26
	c8 = *(*int32)(unsafe.Add(a, uint32(m0)))
	if 1073741823 < c8 {
		goto dk
	}
	m1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(m1))) = c8 + 1
dk:
	m2 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = m2
dj:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if m3 != 0 {
		goto dl
	}
	m4 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < c9 {
		goto dm
	}
	m5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m5))) = c9 + 1
dm:
	m6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = m6
dl:
	da = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if da != 0 {
		bQ = da
		goto dn
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	db = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < db {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = db + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bb
	bQ = bb
dn:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if dc != 0 {
		bR = dc
		goto dp
	}
	m7 = m.G26
	dd = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < dd {
		goto dq
	}
	m8 = m.G26
	*(*int32)(unsafe.Add(a, uint32(m8))) = dd + 1
dq:
	de = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = de
	bR = de
dp:
	df = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if df != 0 {
		bS = df
		goto dr
	}
	m9 = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < dg {
		goto ds
	}
	na = m.G5
	*(*int32)(unsafe.Add(a, uint32(na))) = dg + 1
ds:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dh
	bS = dh
dr:
	di = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if di != 0 {
		bT = di
		goto dt
	}
	nb = m.G26
	dj = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < dj {
		goto du
	}
	nc = m.G26
	*(*int32)(unsafe.Add(a, uint32(nc))) = dj + 1
du:
	dk = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dk
	bT = dk
dt:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if dl != 0 {
		bU = dl
		goto dv
	}
	nd = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < dm {
		goto dw
	}
	ne = m.G5
	*(*int32)(unsafe.Add(a, uint32(ne))) = dm + 1
dw:
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dn
	bU = dn
dv:
	do = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if do != 0 {
		bV = do
		goto dx
	}
	nf = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < dp {
		goto dy
	}
	ng = m.G5
	*(*int32)(unsafe.Add(a, uint32(ng))) = dp + 1
dy:
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = dq
	bV = dq
dx:
	if l2 != 0 {
		am = bU
		bf = bQ
		aK = bR
		aL = bS
		bg = bT
		bh = bV
		goto h
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if nh != 0 {
		am = bU
		bf = bQ
		aK = bR
		aL = bS
		bg = bT
		bh = bV
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc + 107829
	ni = m.G16
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, bc+107209, b+48)
	a = m.M
	goto m
aV:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cC {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cC + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bF
	goto y
a2:
	*(*int32)(unsafe.Add(a, uint32(bd))) = dr + 1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bd
	nl = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if nl != 0 {
		goto a5
	}
	goto a3
aZ:
	pC = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[53])))
	pD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(pD)+76))
	if eH == 0 {
		goto dA
	}
	pE = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, ex)
	a = m.M
	eI = pE
dB:
	if 0 <= eI {
		goto dC
	}
	d = 897
	goto a
dA:
	pF = m.Env.PyObject_SetAttr(m, c, eG, ex)
	a = m.M
	eI = pF
	goto dB
dC:
	pG = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[54])))
	pH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(pH)+76))
	if eK == 0 {
		goto dD
	}
	pI = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, c, eJ, ew)
	a = m.M
	eL = pI
dE:
	if 0 <= eL {
		goto dF
	}
	d = 898
	goto a
dD:
	pJ = m.Env.PyObject_SetAttr(m, c, eJ, ew)
	a = m.M
	eL = pJ
	goto dE
dF:
	pK = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[55])))
	pL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(pL)+76))
	if eN == 0 {
		goto dG
	}
	pM = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, c, eM, ev)
	a = m.M
	eO = pM
dH:
	if 0 <= eO {
		goto dI
	}
	d = 899
	goto a
dG:
	pN = m.Env.PyObject_SetAttr(m, c, eM, ev)
	a = m.M
	eO = pN
	goto dH
dI:
	pO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[56])))
	pP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(pP)+76))
	if eQ == 0 {
		goto dJ
	}
	pQ = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, c, eP, eu)
	a = m.M
	eR = pQ
dK:
	if 0 <= eR {
		goto dL
	}
	d = 900
	goto a
dJ:
	pR = m.Env.PyObject_SetAttr(m, c, eP, eu)
	a = m.M
	eR = pR
	goto dK
dL:
	pS = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[57])))
	pT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(pT)+76))
	if eT == 0 {
		goto dM
	}
	pU = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, c, eS, et)
	a = m.M
	eU = pU
dN:
	if 0 <= eU {
		goto dO
	}
	d = 901
	goto a
dM:
	pV = m.Env.PyObject_SetAttr(m, c, eS, et)
	a = m.M
	eU = pV
	goto dN
dO:
	pW = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[58])))
	pX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(pX)+76))
	if eW == 0 {
		goto dP
	}
	pY = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, c, eV, ek)
	a = m.M
	eX = pY
dQ:
	if 0 <= eX {
		goto dR
	}
	d = 902
	goto a
dP:
	pZ = m.Env.PyObject_SetAttr(m, c, eV, ek)
	a = m.M
	eX = pZ
	goto dQ
dR:
	p0 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[59])))
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(p1)+76))
	if eZ == 0 {
		goto dS
	}
	p2 = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, c, eY, ej)
	a = m.M
	e0 = p2
dT:
	if 0 <= e0 {
		goto dU
	}
	d = 903
	goto a
dS:
	p3 = m.Env.PyObject_SetAttr(m, c, eY, ej)
	a = m.M
	e0 = p3
	goto dT
dU:
	p4 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[60])))
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(p5)+76))
	if e2 == 0 {
		goto dV
	}
	p6 = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, c, e1, ei)
	a = m.M
	e3 = p6
dW:
	if 0 <= e3 {
		goto dX
	}
	d = 904
	goto a
dV:
	p7 = m.Env.PyObject_SetAttr(m, c, e1, ei)
	a = m.M
	e3 = p7
	goto dW
dX:
	p8 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[61])))
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(p9)+76))
	if e5 == 0 {
		goto dY
	}
	qa = m.T0[e5].(func(*base.Module, int32, int32, int32) int32)(m, c, e4, es)
	a = m.M
	e6 = qa
dZ:
	if 0 <= e6 {
		goto d0
	}
	d = 905
	goto a
dY:
	qb = m.Env.PyObject_SetAttr(m, c, e4, es)
	a = m.M
	e6 = qb
	goto dZ
d0:
	qc = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[62])))
	qd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(qd)+76))
	if e8 == 0 {
		goto d1
	}
	qe = m.T0[e8].(func(*base.Module, int32, int32, int32) int32)(m, c, e7, er)
	a = m.M
	e9 = qe
d2:
	if 0 <= e9 {
		goto d3
	}
	d = 906
	goto a
d1:
	qf = m.Env.PyObject_SetAttr(m, c, e7, er)
	a = m.M
	e9 = qf
	goto d2
d3:
	qg = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[63])))
	qh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(qh)+76))
	if fb == 0 {
		goto d4
	}
	qi = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, c, fa, eh)
	a = m.M
	fc = qi
d5:
	if 0 <= fc {
		goto d6
	}
	d = 907
	goto a
d4:
	qj = m.Env.PyObject_SetAttr(m, c, fa, eh)
	a = m.M
	fc = qj
	goto d5
d6:
	qk = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[64])))
	ql = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(ql)+76))
	if fe == 0 {
		goto d7
	}
	qm = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, c, fd, eq)
	a = m.M
	ff = qm
d8:
	if 0 <= ff {
		goto d9
	}
	d = 908
	goto a
d7:
	qn = m.Env.PyObject_SetAttr(m, c, fd, eq)
	a = m.M
	ff = qn
	goto d8
d9:
	qo = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[65])))
	qp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(qp)+76))
	if fh == 0 {
		goto ea
	}
	qq = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, c, fg, ep)
	a = m.M
	fi = qq
eb:
	if 0 <= fi {
		goto ec
	}
	d = 909
	goto a
ea:
	qr = m.Env.PyObject_SetAttr(m, c, fg, ep)
	a = m.M
	fi = qr
	goto eb
ec:
	qs = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[66])))
	qt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(qt)+76))
	if fk == 0 {
		goto ed
	}
	qu = m.T0[fk].(func(*base.Module, int32, int32, int32) int32)(m, c, fj, eo)
	a = m.M
	fl = qu
ee:
	if 0 <= fl {
		goto ef
	}
	d = 910
	goto a
ed:
	qv = m.Env.PyObject_SetAttr(m, c, fj, eo)
	a = m.M
	fl = qv
	goto ee
ef:
	qw = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[67])))
	qx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(qx)+76))
	if fn == 0 {
		goto eg
	}
	qy = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, c, fm, en)
	a = m.M
	fo = qy
eh:
	if 0 <= fo {
		goto ei
	}
	d = 911
	goto a
eg:
	qz = m.Env.PyObject_SetAttr(m, c, fm, en)
	a = m.M
	fo = qz
	goto eh
ei:
	qA = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[68])))
	qB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(qB)+76))
	if fq == 0 {
		goto ej
	}
	qC = m.T0[fq].(func(*base.Module, int32, int32, int32) int32)(m, c, fp, eg)
	a = m.M
	fr = qC
ek:
	if 0 <= fr {
		goto el
	}
	d = 912
	goto a
ej:
	qD = m.Env.PyObject_SetAttr(m, c, fp, eg)
	a = m.M
	fr = qD
	goto ek
el:
	qE = m.G26
	if z == qE {
		goto B
	}
	qF = m.G14
	if z == qF {
		goto B
	}
	qG = m.G5
	if z != qG {
		goto em
	}
B:
	qH = m.G26
	ft = base.B2i32(z == qH)
en:
	if ft == 0 {
		goto eo
	}
	fu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fu {
		j = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fu + 1
	j = z
e:
	qI = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[69])))
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(qJ)+76))
	if fw == 0 {
		goto ep
	}
	qK = m.T0[fw].(func(*base.Module, int32, int32, int32) int32)(m, c, fv, j)
	a = m.M
	fx = qK
eq:
	fy = 0
	if fy <= fx {
		goto er
	}
	r = 913
	s = fy
	t = j
b:
	kM = 0
	kN = r
	kO = s
	kP = kM
	kQ = kM
	kR = t
es:
	kS = 0
	T = kS
	U = kN
	V = kO
	W = kS
	X = kP
	Y = kQ
	Z = kR
f:
	kT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kT {
		aW = T
		aX = U
		aY = V
		aZ = W
		a0 = X
		a1 = Y
		goto p
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kU
	if kU != 0 {
		aW = T
		aX = U
		aY = V
		aZ = W
		a0 = X
		a1 = Y
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aW = T
	aX = U
	aY = V
	aZ = W
	a0 = X
	a1 = Y
p:
	if aY == 0 {
		a2 = aW
		a3 = aX
		a4 = aZ
		a5 = a0
		a6 = a1
		goto q
	}
	ax = aW
	ay = aX
	az = aY
	aA = aZ
	aB = a0
	aC = a1
r:
	kV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kV {
		a2 = ax
		a3 = ay
		a4 = aA
		a5 = aB
		a6 = aC
		goto q
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kW
	if kW != 0 {
		a2 = ax
		a3 = ay
		a4 = aA
		a5 = aB
		a6 = aC
		goto q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	a2 = ax
	a3 = ay
	a4 = aA
	a5 = aB
	a6 = aC
q:
	if a5 == 0 {
		aD = a2
		aE = a3
		aF = a4
		aG = a6
		goto i
	}
	by = a2
	bz = a3
	bA = a4
	bB = a5
	bC = a6
et:
	kX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kX {
		aD = by
		aE = bz
		aF = bA
		aG = bC
		goto i
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kY
	if kY != 0 {
		aD = by
		aE = bz
		aF = bA
		aG = bC
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	aD = by
	aE = bz
	aF = bA
	aG = bC
i:
	if aG == 0 {
		a7 = aD
		a8 = aE
		a9 = aF
		goto s
	}
	u = aD
	v = aE
	w = aF
	x = aG
d:
	kZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kZ {
		a7 = u
		a8 = v
		a9 = w
		goto s
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = k0
	if k0 != 0 {
		a7 = u
		a8 = v
		a9 = w
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	a7 = u
	a8 = v
	a9 = w
s:
	if a9 == 0 {
		ak = a7
		al = a8
		goto t
	}
	aH = a7
	aI = a8
	aJ = a9
u:
	k1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < k1 {
		ak = aH
		al = aI
		goto t
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = k2
	if k2 != 0 {
		ak = aH
		al = aI
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	ak = aH
	al = aI
t:
	if ak == 0 {
		d = al
		goto a
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < k3 {
		d = al
		goto a
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = k4
	if k4 != 0 {
		d = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = al
	goto a
em:
	fs = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= fs {
		ft = fs
		goto en
	}
	d = 913
	goto a
eo:
	A = m.Env.PyList_New(m, int32(0))
	a = m.M
	if A == 0 {
		d = 913
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		j = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aN + 1
	if aN == 1073741823 {
		j = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		j = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = A
	goto e
ep:
	qL = m.Env.PyObject_SetAttr(m, c, fv, j)
	a = m.M
	fx = qL
	goto eq
er:
	fz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fz {
		goto C
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fA
	if fA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	qM = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[70])))
	qN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(qN)+76))
	if fC == 0 {
		goto eu
	}
	qO = m.T0[fC].(func(*base.Module, int32, int32, int32) int32)(m, c, fB, aK)
	a = m.M
	fD = qO
ev:
	if 0 <= fD {
		goto ew
	}
	d = 914
	goto a
eu:
	qP = m.Env.PyObject_SetAttr(m, c, fB, aK)
	a = m.M
	fD = qP
	goto ev
ew:
	qQ = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[71])))
	qR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(qR)+76))
	if fF == 0 {
		goto ex
	}
	qS = m.T0[fF].(func(*base.Module, int32, int32, int32) int32)(m, c, fE, aL)
	a = m.M
	fG = qS
ey:
	if 0 <= fG {
		goto ez
	}
	d = 915
	goto a
ex:
	qT = m.Env.PyObject_SetAttr(m, c, fE, aL)
	a = m.M
	fG = qT
	goto ey
ez:
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[72])))
	fJ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[73])))
	qU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(qU)+76))
	if fK == 0 {
		goto eA
	}
	qV = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, c, fJ, fI)
	a = m.M
	fL = qV
eB:
	if 0 <= fL {
		goto eC
	}
	d = 916
	goto a
eA:
	qW = m.Env.PyObject_SetAttr(m, c, fJ, fI)
	a = m.M
	fL = qW
	goto eB
eC:
	qX = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[74])))
	qY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(qY)+76))
	if fN == 0 {
		goto eD
	}
	qZ = m.G5
	q0 = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, c, fM, qZ)
	a = m.M
	fO = q0
eE:
	if 0 <= fO {
		goto eF
	}
	d = 947
	goto a
eD:
	q1 = m.G5
	q2 = m.Env.PyObject_SetAttr(m, c, fM, q1)
	a = m.M
	fO = q2
	goto eE
eF:
	q3 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[75])))
	q4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(q4)+76))
	if fQ == 0 {
		goto eG
	}
	q5 = m.G5
	q6 = m.T0[fQ].(func(*base.Module, int32, int32, int32) int32)(m, c, fP, q5)
	a = m.M
	fR = q6
eH:
	if 0 <= fR {
		goto eI
	}
	d = 948
	goto a
eG:
	q7 = m.G5
	q8 = m.Env.PyObject_SetAttr(m, c, fP, q7)
	a = m.M
	fR = q8
	goto eH
eI:
	q9 = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[61])))
	ra = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(ra)+72))
	if fT == 0 {
		goto eJ
	}
	rb = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, c, fS)
	a = m.M
	k = rb
eK:
	if k != 0 {
		goto eL
	}
	d = 949
	goto a
eJ:
	rc = m.Env.PyObject_GetAttr(m, c, fS)
	a = m.M
	k = rc
	goto eK
eL:
	rd = m.G26
	if k == rd {
		goto D
	}
	re = m.G14
	if k == re {
		goto D
	}
	rf = m.G5
	if k != rf {
		goto eM
	}
D:
	rg = m.G26
	fW = base.B2i32(k == rg)
eN:
	fX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fX {
		goto E
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fY
	if fY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	rh = m.G1
	if fW == 0 {
		goto j
	}
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[76])))
	if ri == 0 {
		goto j
	}
	rj = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[54])))
	rk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(rk)+72))
	if f0 == 0 {
		goto eO
	}
	rl = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, c, fZ)
	a = m.M
	l = rl
eP:
	f1 = 950
	if l == 0 {
		d = f1
		goto a
	}
	rn = m.G26
	if l == rn {
		goto F
	}
	ro = m.G14
	if l == ro {
		goto F
	}
	rp = m.G5
	if l != rp {
		goto eQ
	}
F:
	rq = m.G26
	f4 = base.B2i32(l == rq)
eR:
	f5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f5 {
		goto G
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f6
	if f6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if f4 != 0 {
		goto eS
	}
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[77])))
	rt = m.G12
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	Fn3844(m, ru, rs, 0)
	a = m.M
	d = f1
	goto a
eM:
	fU = 0
	fV = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if fU <= fV {
		fW = fV
		goto eN
	}
	r = 949
	s = fU
	t = k
	goto b
j:
	rJ = m.G26
	if y == rJ {
		goto H
	}
	rK = m.G14
	if y == rK {
		goto H
	}
	rL = m.G5
	if y != rL {
		goto eT
	}
H:
	rM = m.G26
	gg = base.B2i32(y == rM)
eU:
	if gg == 0 {
		goto eV
	}
	gh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gh {
		o = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gh + 1
	o = y
g:
	rV = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[78])))
	rW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(rW)+76))
	if gx == 0 {
		goto eW
	}
	rX = m.T0[gx].(func(*base.Module, int32, int32, int32) int32)(m, c, gw, o)
	a = m.M
	gy = rX
eX:
	gz = 0
	if gz <= gy {
		goto eY
	}
	r = 952
	s = gz
	t = o
	goto b
eO:
	rm = m.Env.PyObject_GetAttr(m, c, fZ)
	a = m.M
	l = rm
	goto eP
eQ:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if f2 <= f3 {
		f4 = f3
		goto eR
	}
	r = 950
	s = f2
	t = l
	goto b
eS:
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[76])))
	if rw == 0 {
		goto j
	}
	rx = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[57])))
	ry = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(ry)+72))
	if f8 == 0 {
		goto eZ
	}
	rz = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, c, f7)
	a = m.M
	n = rz
e0:
	f9 = 951
	if n == 0 {
		d = f9
		goto a
	}
	rB = m.G26
	if n == rB {
		goto I
	}
	rC = m.G14
	if n == rC {
		goto I
	}
	rD = m.G5
	if n != rD {
		goto e1
	}
I:
	rE = m.G26
	gc = base.B2i32(n == rE)
e2:
	gd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gd {
		goto J
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ge
	if ge != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if gc != 0 {
		goto j
	}
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[79])))
	rH = m.G12
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	Fn3844(m, rI, rG, 0)
	a = m.M
	d = f9
	goto a
eZ:
	rA = m.Env.PyObject_GetAttr(m, c, f7)
	a = m.M
	n = rA
	goto e0
e1:
	ga = 0
	gb = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if ga <= gb {
		gc = gb
		goto e2
	}
	r = 951
	s = ga
	t = n
	goto b
eT:
	gf = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= gf {
		gg = gf
		goto eU
	}
	d = 963
	goto a
eV:
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[80])))
	J = Fn3791(m, rO)
	a = m.M
	if J == 0 {
		d = 963
		goto a
	}
	rP = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[81])))
	rQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(rQ)+72))
	if gj == 0 {
		goto e3
	}
	rR = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, J, gi)
	a = m.M
	B = rR
e4:
	if B != 0 {
		goto e5
	}
	gk = 0
	u = gk
	v = 963
	w = gk
	x = J
	goto d
e3:
	rS = m.Env.PyObject_GetAttr(m, J, gi)
	a = m.M
	B = rS
	goto e4
e5:
	gl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gl {
		goto K
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gm
	if gm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	rT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rU = m.G32
	if rT == rU {
		goto e6
	}
	aO = B
	cd = 0
	gs = b + 84
	gt = -2147483648
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	C = Fn3796(m, aO, gs, gt)
	a = m.M
	Fn3769(m, cd)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gu {
		goto L
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gv
	if gv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
L:
	if C != 0 {
		goto e8
	}
	d = 963
	goto a
e6:
	cb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gn {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gn + 1
e9:
	gp = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gp {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gp + 1
fa:
	gq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gq {
		goto M
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gr
	if gr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	aO = cb
	cd = cc
	gs = b + 80
	gt = 1
	goto e7
e8:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		o = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aP + 1
	if aP == 1073741823 {
		o = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		o = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = C
	goto g
eW:
	rY = m.Env.PyObject_SetAttr(m, c, gw, o)
	a = m.M
	gy = rY
	goto eX
eY:
	gA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gA {
		goto N
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gB
	if gB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	rZ = m.G26
	if aa == rZ {
		goto O
	}
	r0 = m.G14
	if aa == r0 {
		goto O
	}
	r1 = m.G5
	if aa != r1 {
		goto fb
	}
O:
	r2 = m.G26
	gD = base.B2i32(aa == r2)
fc:
	if gD == 0 {
		goto k
	}
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[82])))
	K = Fn3791(m, r4)
	a = m.M
	if K != 0 {
		goto fd
	}
	d = 965
	goto a
fb:
	gC = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if 0 <= gC {
		gD = gC
		goto fc
	}
	d = 964
	goto a
P:
	kL = 0
	by = kL
	bz = kI
	bA = kL
	bB = kJ
	bC = kK
	goto et
v:
	kI = cx
	kJ = cy
	kK = 0
	goto P
k:
	sf = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[83])))
	sg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(sg)+76))
	if g2 == 0 {
		goto fe
	}
	sh = m.T0[g2].(func(*base.Module, int32, int32, int32) int32)(m, c, g1, aa)
	a = m.M
	g3 = sh
ff:
	if 0 <= g3 {
		goto fg
	}
	d = 972
	goto a
fd:
	r5 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[84])))
	r6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(r6)+72))
	if gF == 0 {
		goto fh
	}
	r7 = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, K, gE)
	a = m.M
	p = r7
fi:
	if p != 0 {
		goto fj
	}
	aH = 0
	aI = 965
	aJ = K
	goto u
fh:
	r8 = m.Env.PyObject_GetAttr(m, K, gE)
	a = m.M
	p = r8
	goto fi
fj:
	gG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gG {
		goto Q
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gH
	if gH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[85])))
	an = Fn3791(m, sa)
	a = m.M
	if an == 0 {
		cx = 969
		cy = p
		goto v
	}
	sb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	sc = m.G32
	if sb == sc {
		goto fk
	}
	bk = 0
	ao = p
	gM = b + 80 | 4
	gN = -2147483647
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	cg = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sd
	se = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = se
	ab = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[88])))
	if ab == 0 {
		gV = bk
		gW = an
		gX = ao
		goto fm
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gO {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gO + 1
fn:
	bl = m.Env.PyObject_Vectorcall(m, ao, gM, gN, ab)
	a = m.M
	Fn3769(m, bk)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gP {
		goto R
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gQ
	if gQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
R:
	gR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gR {
		goto S
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gS
	if gS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	gT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gT {
		goto T
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gU
	if gU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
T:
	if bl != 0 {
		goto fo
	}
	ch = 0
	gV = ch
	gW = ch
	gX = ch
fm:
	gY = 0
	aW = gY
	aX = 965
	aY = gV
	aZ = gW
	a0 = gX
	a1 = gY
	goto p
fk:
	ce = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gI {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gI + 1
fp:
	gJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gJ {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gJ + 1
fq:
	gK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gK {
		goto U
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gL
	if gL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	bk = cf
	ao = ce
	gM = b + 80
	gN = 2
	goto fl
fo:
	gZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gZ {
		goto k
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = g0
	if g0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto k
fe:
	si = m.Env.PyObject_SetAttr(m, c, g1, aa)
	a = m.M
	g3 = si
	goto ff
fg:
	g4 = 989
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[89])))
	L = Fn3791(m, sk)
	a = m.M
	if L == 0 {
		d = g4
		goto a
	}
	sl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	sm = m.G32
	if sl == sm {
		goto fr
	}
	aQ = L
	ck = 0
	g9 = b + 84
	ha = -2147483648
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	ac = Fn3796(m, aQ, g9, ha)
	a = m.M
	Fn3769(m, ck)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hb {
		goto V
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hc
	if hc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	if ac == 0 {
		d = g4
		goto a
	}
	sn = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[90])))
	so = *(*int32)(unsafe.Add(a, uint32(c)+4))
	he = *(*int32)(unsafe.Add(a, uint32(so)+76))
	if he == 0 {
		goto ft
	}
	sp = m.T0[he].(func(*base.Module, int32, int32, int32) int32)(m, c, hd, ac)
	a = m.M
	hf = sp
fu:
	hg = 0
	if hg <= hf {
		goto fv
	}
	r = 973
	s = hg
	t = ac
	goto b
fr:
	ci = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < g5 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = g5 + 1
fw:
	g6 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < g6 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = g6 + 1
fx:
	g7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g7 {
		goto W
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g8
	if g8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	aQ = ci
	ck = cj
	g9 = b + 80
	ha = 1
	goto fs
ft:
	sq = m.Env.PyObject_SetAttr(m, c, hd, ac)
	a = m.M
	hf = sq
	goto fu
fv:
	hh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hh {
		goto X
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hi
	if hi != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		d = 1006
		goto a
	}
	sr = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[91])))
	ss = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(ss)+76))
	if hk == 0 {
		goto fy
	}
	st = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, c, hj, ad)
	a = m.M
	hl = st
fz:
	hm = 0
	if hm <= hl {
		goto fA
	}
	r = 990
	s = hm
	t = ad
	goto b
fy:
	su = m.Env.PyObject_SetAttr(m, c, hj, ad)
	a = m.M
	hl = su
	goto fz
fA:
	hn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hn {
		goto Y
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ho
	if ho != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[80])))
	N = Fn3791(m, sw)
	a = m.M
	if N == 0 {
		d = 1007
		goto a
	}
	sx = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[81])))
	sy = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(sy)+72))
	if hq == 0 {
		goto fB
	}
	sz = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, N, hp)
	a = m.M
	D = sz
fC:
	if D != 0 {
		goto fD
	}
	cx = 1007
	cy = N
	goto v
fB:
	sA = m.Env.PyObject_GetAttr(m, N, hp)
	a = m.M
	D = sA
	goto fC
fD:
	hr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hr {
		goto Z
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hs
	if hs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	sB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	sC = m.G32
	if sB == sC {
		goto fE
	}
	hx = b + 80 | 4
	ap = D
	hy = -2147483648
	bm = 0
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = po
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pl
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pn
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = pu
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = pt
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pp
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pq
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pr
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ps
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	sD = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[92])))
	if ae == 0 {
		hF = ap
		hG = bm
		goto fG
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hz {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hz + 1
fH:
	af = m.Env.PyObject_Vectorcall(m, ap, hx, hy, ae)
	a = m.M
	Fn3769(m, bm)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hA {
		goto aa
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hB
	if hB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	hC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hC {
		goto ab
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hD
	if hD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	if af != 0 {
		goto fI
	}
	hE = 0
	hF = hE
	hG = hE
fG:
	aD = 0
	aE = 1007
	aF = hF
	aG = hG
	goto i
fE:
	cl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ht {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ht + 1
fJ:
	hu = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hu {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = hu + 1
fK:
	hv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hv {
		goto ac
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hw
	if hw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	hx = b + 80
	ap = cl
	hy = 1
	bm = cm
	goto fF
fI:
	sE = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[93])))
	sF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(sF)+76))
	if hI == 0 {
		goto fL
	}
	sG = m.T0[hI].(func(*base.Module, int32, int32, int32) int32)(m, c, hH, af)
	a = m.M
	hJ = sG
fM:
	hK = 0
	if hK <= hJ {
		goto fN
	}
	r = 1007
	s = hK
	t = af
	goto b
fL:
	sH = m.Env.PyObject_SetAttr(m, c, hH, af)
	a = m.M
	hJ = sH
	goto fM
fN:
	hL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hL {
		goto ad
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hM
	if hM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ad:
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[80])))
	O = Fn3791(m, sJ)
	a = m.M
	if O == 0 {
		d = 1025
		goto a
	}
	sK = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[94])))
	sL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(sL)+72))
	if hO == 0 {
		goto fO
	}
	sM = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, O, hN)
	a = m.M
	g = sM
fP:
	if g != 0 {
		goto fQ
	}
	cx = 1025
	cy = O
	goto v
fO:
	sN = m.Env.PyObject_GetAttr(m, O, hN)
	a = m.M
	g = sN
	goto fP
fQ:
	hP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hP {
		goto ae
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hQ
	if hQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	sO = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[93])))
	sP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(sP)+72))
	if hS == 0 {
		goto fR
	}
	sQ = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, c, hR)
	a = m.M
	E = sQ
fS:
	if E != 0 {
		goto fT
	}
	hT = 0
	u = hT
	v = 1026
	w = hT
	x = g
	goto d
fR:
	sR = m.Env.PyObject_GetAttr(m, c, hR)
	a = m.M
	E = sR
	goto fS
fT:
	sS = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[95])))
	sT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(sT)+72))
	if hV == 0 {
		goto fU
	}
	sU = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, E, hU)
	a = m.M
	P = sU
fV:
	if P != 0 {
		goto fW
	}
	kI = 1026
	kJ = E
	kK = g
	goto P
fU:
	sV = m.Env.PyObject_GetAttr(m, E, hU)
	a = m.M
	P = sV
	goto fV
fW:
	hW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hW {
		goto af
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hX
	if hX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	sW = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[93])))
	sX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if hZ == 0 {
		goto fX
	}
	sY = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, c, hY)
	a = m.M
	F = sY
fY:
	h0 = 0
	h1 = 1026
	if F != 0 {
		goto fZ
	}
	h2 = 0
	ax = h0
	ay = h1
	az = P
	aA = h2
	aB = h2
	aC = g
	goto r
fX:
	sZ = m.Env.PyObject_GetAttr(m, c, hY)
	a = m.M
	F = sZ
	goto fY
fZ:
	s0 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[96])))
	s1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(s1)+72))
	if h4 == 0 {
		goto f0
	}
	s2 = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, F, h3)
	a = m.M
	aq = s2
f1:
	if aq != 0 {
		goto f2
	}
	ax = h0
	ay = h1
	az = P
	aA = 0
	aB = F
	aC = g
	goto r
f0:
	s3 = m.Env.PyObject_GetAttr(m, F, h3)
	a = m.M
	aq = s3
	goto f1
f2:
	h5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < h5 {
		goto ag
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = h6
	if h6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ag:
	s4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s5 = m.G32
	if s4 == s5 {
		goto f3
	}
	ib = b + 84
	cp = 0
	ic = -2147483646
	aR = g
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	Q = Fn3796(m, aR, ib, ic)
	a = m.M
	Fn3769(m, cp)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < id {
		goto ah
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ie
	if ie != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	ig = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ig {
		goto ai
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ih
	if ih != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ai:
	ii = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ii {
		goto aj
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ij
	if ij != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aj:
	if Q != 0 {
		goto f5
	}
	d = 1025
	goto a
f3:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	co = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h7 {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = h7 + 1
f6:
	h8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h8 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = h8 + 1
f7:
	h9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h9 {
		goto ak
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ia
	if ia != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	ib = b + 80
	cp = co
	ic = 3
	aR = cn
	goto f4
f5:
	s6 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[93])))
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	il = *(*int32)(unsafe.Add(a, uint32(s7)+72))
	if il == 0 {
		goto f8
	}
	s8 = m.T0[il].(func(*base.Module, int32, int32) int32)(m, c, ik)
	a = m.M
	G = s8
f9:
	im = 1025
	if G != 0 {
		goto ga
	}
	r = im
	s = 0
	t = Q
	goto b
f8:
	s9 = m.Env.PyObject_GetAttr(m, c, ik)
	a = m.M
	G = s9
	goto f9
ga:
	ta = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[96])))
	tb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	io = *(*int32)(unsafe.Add(a, uint32(tb)+76))
	if io == 0 {
		goto gb
	}
	tc = m.T0[io].(func(*base.Module, int32, int32, int32) int32)(m, G, in, Q)
	a = m.M
	ip = tc
gc:
	iq = 0
	if ip < iq {
		bu = im
		bv = iq
		bw = G
		bx = Q
		goto l
	}
	ir = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ir {
		goto al
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = is
	if is != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
al:
	it = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < it {
		goto am
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iu
	if iu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
am:
	te = m.G5
	if el != te {
		goto gd
	}
	iv = m.Env.PyDict_New(m)
	a = m.M
	if iv != 0 {
		ag = iv
		goto an
	}
	d = 1030
	goto a
gb:
	td = m.Env.PyObject_SetAttr(m, G, in, Q)
	a = m.M
	ip = td
	goto gc
l:
	kN = bu
	kO = bv
	kP = 0
	kQ = bw
	kR = bx
	goto es
an:
	tg = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[97])))
	th = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(th)+76))
	if iy == 0 {
		goto ge
	}
	ti = m.T0[iy].(func(*base.Module, int32, int32, int32) int32)(m, c, ix, ag)
	a = m.M
	iz = ti
gf:
	iA = 0
	if iA <= iz {
		goto gg
	}
	u = iA
	v = 1028
	w = 0
	x = ag
	goto d
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	tf = m.G9
	iw = Fn3796(m, tf, b+84, -2147483647)
	a = m.M
	if iw != 0 {
		ag = iw
		goto an
	}
	d = 1030
	goto a
ge:
	tj = m.Env.PyObject_SetAttr(m, c, ix, ag)
	a = m.M
	iz = tj
	goto gf
gg:
	iB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iB {
		goto ao
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iC
	if iC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ao:
	tk = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[97])))
	tl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(tl)+72))
	if iE == 0 {
		goto gh
	}
	tm = m.T0[iE].(func(*base.Module, int32, int32) int32)(m, c, iD)
	a = m.M
	h = tm
gi:
	if h != 0 {
		goto gj
	}
	d = 1031
	goto a
gh:
	tn = m.Env.PyObject_GetAttr(m, c, iD)
	a = m.M
	h = tn
	goto gi
gj:
	iF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iF {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iF + 1
gk:
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[98])))
	ar = Fn3791(m, tp)
	a = m.M
	if ar != 0 {
		goto gl
	}
	iG = 0
gm:
	iH = 0
	T = h
	U = 1031
	V = iG
	W = iH
	X = 0
	Y = iH
	Z = h
	goto f
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bn = m.Env.PyObject_VectorcallMethod(m, tt, b+80, int32(-2147483645), int32(0))
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iI {
		goto ap
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iJ
	if iJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ap:
	iK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iK {
		goto aq
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iL
	if iL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aq:
	iM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iM {
		goto ar
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iN
	if iN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ar:
	iO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iO {
		goto as
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iP
	if iP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	if bn != 0 {
		goto gp
	}
	d = 1031
	goto a
gl:
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[100])))
	aS = Fn3791(m, tr)
	a = m.M
	if aS != 0 {
		goto gn
	}
	iG = ar
	goto gm
gp:
	iQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iQ {
		goto at
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iR
	if iR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
at:
	tu = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[97])))
	tv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(tv)+72))
	if iT == 0 {
		goto gq
	}
	tw = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, c, iS)
	a = m.M
	f = tw
gr:
	iU = 1032
	if f == 0 {
		d = iU
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iV {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = iV + 1
gs:
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[101])))
	as = Fn3791(m, tz)
	a = m.M
	if as != 0 {
		goto gt
	}
	aH = f
	aI = 1033
	aJ = f
	goto u
gq:
	tx = m.Env.PyObject_GetAttr(m, c, iS)
	a = m.M
	f = tx
	goto gr
gt:
	tA = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[102])))
	aT = Fn3791(m, tB)
	a = m.M
	if aT == 0 {
		iW = 0
		ax = f
		ay = 1033
		az = as
		aA = f
		aB = iW
		aC = iW
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	bo = m.Env.PyObject_VectorcallMethod(m, tD, b+80, int32(-2147483645), int32(0))
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iX {
		goto au
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iY
	if iY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	iZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iZ {
		goto av
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = i0
	if i0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
av:
	i1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < i1 {
		goto aw
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = i2
	if i2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aw:
	i3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i3 {
		goto ax
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i4
	if i4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if bo == 0 {
		d = iU
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < i5 {
		goto ay
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = i6
	if i6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ay:
	tE = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[97])))
	tF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(tF)+72))
	if i8 == 0 {
		goto gu
	}
	tG = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, c, i7)
	a = m.M
	i = tG
gv:
	i9 = 1037
	if i == 0 {
		d = i9
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ja {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ja + 1
gw:
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[103])))
	at = Fn3791(m, tJ)
	a = m.M
	if at != 0 {
		goto gx
	}
	jb = 1038
	jc = 0
gy:
	jd = 0
	T = jd
	U = jb
	V = jc
	W = i
	X = 0
	Y = jd
	Z = i
	goto f
gu:
	tH = m.Env.PyObject_GetAttr(m, c, i7)
	a = m.M
	i = tH
	goto gv
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bp = m.Env.PyObject_VectorcallMethod(m, tN, b+80, int32(-2147483645), int32(0))
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < je {
		goto az
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jf
	if jf != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	jg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jg {
		goto aA
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jh
	if jh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aA:
	ji = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ji {
		goto aB
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jj
	if jj != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aB:
	jk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jk {
		goto aC
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jl
	if jl != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aC:
	if bp == 0 {
		d = i9
		goto a
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jm {
		goto aD
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jn
	if jn != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aD:
	e = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if e != 0 {
		goto gA
	}
	d = 1043
	goto a
gx:
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[104])))
	aU = Fn3791(m, tL)
	a = m.M
	if aU != 0 {
		goto gz
	}
	jb = 1039
	jc = at
	goto gy
gA:
	jo = 0
	jp = 1043
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[105])))
	tQ = m.G5
	tR = m.Env.PyDict_SetItem(m, e, tP, tQ)
	a = m.M
	if tR < jo {
		S = jo
		goto c
	}
	jq = 0
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[106])))
	tU = m.G5
	tV = m.Env.PyDict_SetItem(m, e, tT, tU)
	a = m.M
	if tV < jq {
		S = jq
		goto c
	}
	jr = 0
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[107])))
	tY = m.G5
	tZ = m.Env.PyDict_SetItem(m, e, tX, tY)
	a = m.M
	if tZ < jr {
		S = jr
		goto c
	}
	js = 0
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[108])))
	t2 = m.G26
	t3 = m.Env.PyDict_SetItem(m, e, t1, t2)
	a = m.M
	if t3 < js {
		S = js
		goto c
	}
	jt = 0
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[109])))
	t6 = m.G26
	t7 = m.Env.PyDict_SetItem(m, e, t5, t6)
	a = m.M
	if t7 < jt {
		S = jt
		goto c
	}
	ju = 0
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[110])))
	ua = m.G26
	ub = m.Env.PyDict_SetItem(m, e, t9, ua)
	a = m.M
	if ub < ju {
		S = ju
		goto c
	}
	bq = 0
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[111])))
	ue = m.G26
	uf = m.Env.PyDict_SetItem(m, e, ud, ue)
	a = m.M
	if uf < bq {
		S = bq
		goto c
	}
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[112])))
	R = Fn3791(m, uh)
	a = m.M
	if R == 0 {
		kA = bq
		goto aE
	}
	ui = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[113])))
	uj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(uj)+72))
	if jw == 0 {
		goto gB
	}
	uk = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, R, jv)
	a = m.M
	ah = uk
gC:
	if ah != 0 {
		goto gD
	}
	jx = 0
	kE = bq
	kF = R
	kG = jx
	kH = jx
gE:
	T = 0
	U = 1050
	V = kE
	W = kF
	X = kG
	Y = kH
	Z = e
	goto f
c:
	r = jp
	s = S
	t = e
	goto b
aF:
	kD = 0
	kE = kB
	kF = kD
	kG = kC
	kH = kD
	goto gE
aE:
	kB = kA
	kC = 0
	goto aF
gB:
	ul = m.Env.PyObject_GetAttr(m, R, jv)
	a = m.M
	ah = ul
	goto gC
gD:
	jy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jy {
		goto aG
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jz
	if jz != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aG:
	jA = 0
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[114])))
	q = Fn3846(m, ah, un, jA)
	a = m.M
	if q == 0 {
		kB = jA
		kC = ah
		goto aF
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jB {
		goto aH
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jC
	if jC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aH:
	jD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jD {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = jD + 1
gF:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	au = m.Env.PyObject_VectorcallMethod(m, up, b+80, int32(-2147483647), br)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jE {
		goto w
	}
	cq = jE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	if cq != 0 {
		jG = cq
		goto gG
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jF {
		goto w
	}
	jG = jF
gG:
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jH
	if jH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if au == 0 {
		kA = br
		goto aE
	}
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[116])))
	av = Fn3973(m, au, ur)
	a = m.M
	if av == 0 {
		cr = 0
		T = au
		U = 1051
		V = br
		W = cr
		X = cr
		Y = cr
		Z = e
		goto f
	}
	jI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jI {
		goto aI
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jJ
	if jJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aI:
	jK = 0
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[117])))
	uu = m.Env.PyDict_SetItem(m, e, ut, av)
	a = m.M
	if !(jK <= uu) {
		cs = 0
		T = cs
		U = jp
		V = jK
		W = av
		X = cs
		Y = cs
		Z = e
		goto f
	}
	jL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jL {
		goto aJ
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jM
	if jM != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aJ:
	bs = 0
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[118])))
	ux = m.G5
	uy = m.Env.PyDict_SetItem(m, e, uw, ux)
	a = m.M
	if uy < bs {
		S = bs
		goto c
	}
	uz = m.G5
	if aM == uz {
		goto gH
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jN {
		H = aM
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = jN + 1
	H = aM
aK:
	uF = m.Env.PyDict_Update(m, e, H)
	a = m.M
	if -1 < uF {
		goto gI
	}
	jP = 1053
	uG = m.G4
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = m.Env.PyErr_ExceptionMatches(m, uH)
	a = m.M
	if uI != 0 {
		goto gJ
	}
	bu = jP
	bv = bs
	bw = e
	bx = H
	goto l
gH:
	ct = m.Env.PyDict_New(m)
	a = m.M
	if ct == 0 {
		jO = 0
		u = jO
		v = 1053
		w = jO
		x = e
		goto d
	}
	uA = m.G5
	if ct != uA {
		H = ct
		goto aK
	}
	uB = m.G1
	uC = m.G16
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	m.Env.PyErr_SetString(m, uD, uB+67885)
	a = m.M
	uE = m.G5
	bu = 1053
	bv = 0
	bw = e
	bx = uE
	goto l
gI:
	jQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jQ {
		goto aL
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jR
	if jR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aL:
	uP = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[119])))
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(uQ)+76))
	if jT == 0 {
		goto gK
	}
	uR = m.T0[jT].(func(*base.Module, int32, int32, int32) int32)(m, c, jS, e)
	a = m.M
	jU = uR
gL:
	jV = 0
	if jV <= jU {
		goto gM
	}
	u = jV
	v = 1042
	w = 0
	x = e
	goto d
gJ:
	uJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = uK
	uL = m.G1
	uM = m.G16
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	uO = m.Env.PyErr_Format(m, uN, uL+59481, b)
	a = m.M
	bu = jP
	bv = bs
	bw = e
	bx = H
	goto l
gK:
	uS = m.Env.PyObject_SetAttr(m, c, jS, e)
	a = m.M
	jU = uS
	goto gL
gM:
	jW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jW {
		goto aM
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jX
	if jX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	uT = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[120])))
	I = Fn3791(m, uU)
	a = m.M
	if I == 0 {
		d = 1055
		goto a
	}
	uV = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[119])))
	uW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(uW)+72))
	if jZ == 0 {
		goto gN
	}
	uX = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, c, jY)
	a = m.M
	aw = uX
gO:
	if aw != 0 {
		goto gP
	}
	aH = 0
	aI = 1055
	aJ = I
	goto u
gN:
	uY = m.Env.PyObject_GetAttr(m, c, jY)
	a = m.M
	aw = uY
	goto gO
gP:
	uZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	u0 = m.G32
	if uZ == u0 {
		goto gQ
	}
	cw = 0
	j4 = b + 84
	j5 = -2147483647
	aV = I
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ai = Fn3796(m, aV, j4, j5)
	a = m.M
	Fn3769(m, cw)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < j6 {
		goto aN
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = j7
	if j7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aN:
	j8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < j8 {
		goto aO
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = j9
	if j9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aO:
	if ai != 0 {
		goto gS
	}
	d = 1055
	goto a
gQ:
	cu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(I)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < j0 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = j0 + 1
gT:
	j1 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < j1 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = j1 + 1
gU:
	j2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j2 {
		goto aP
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = j3
	if j3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aP:
	cw = cv
	j4 = b + 80
	j5 = 2
	aV = cu
	goto gR
gS:
	u1 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[121])))
	u2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(u2)+76))
	if kb == 0 {
		goto gV
	}
	u3 = m.T0[kb].(func(*base.Module, int32, int32, int32) int32)(m, c, ka, ai)
	a = m.M
	kc = u3
gW:
	kd = 0
	if kd <= kc {
		goto gX
	}
	u = kd
	v = 1055
	w = 0
	x = ai
	goto d
gV:
	u4 = m.Env.PyObject_SetAttr(m, c, ka, ai)
	a = m.M
	kc = u4
	goto gW
gX:
	ke = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ke {
		goto aQ
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kf
	if kf != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aQ:
	u5 = m.G5
	if em != u5 {
		goto gY
	}
	kg = m.Env.PyList_New(m, int32(0))
	a = m.M
	if kg != 0 {
		aj = kg
		goto aR
	}
	d = 1058
	goto a
aR:
	u6 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[122])))
	u7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(u7)+76))
	if kj == 0 {
		goto gZ
	}
	u8 = m.T0[kj].(func(*base.Module, int32, int32, int32) int32)(m, c, ki, aj)
	a = m.M
	kk = u8
g0:
	kl = 0
	if kl <= kk {
		goto g1
	}
	u = kl
	v = 1057
	w = 0
	x = aj
	goto d
gY:
	kh = m.Env.PySequence_List(m, em)
	a = m.M
	if kh != 0 {
		aj = kh
		goto aR
	}
	d = 1058
	goto a
gZ:
	u9 = m.Env.PyObject_SetAttr(m, c, ki, aj)
	a = m.M
	kk = u9
	goto g0
g1:
	km = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < km {
		goto aS
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kn
	if kn != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aS:
	va = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[123])))
	vb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(vb)+76))
	if kp == 0 {
		goto g2
	}
	vc = m.G5
	vd = m.T0[kp].(func(*base.Module, int32, int32, int32) int32)(m, c, ko, vc)
	a = m.M
	kq = vd
g3:
	if 0 <= kq {
		goto g4
	}
	d = 1060
	goto a
g2:
	ve = m.G5
	vf = m.Env.PyObject_SetAttr(m, c, ko, ve)
	a = m.M
	kq = vf
	goto g3
g4:
	kr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kr {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kr + 1
g5:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ks
	vg = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bt = m.Env.PyObject_VectorcallMethod(m, vh, b+80, int32(-2147483647), ks)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kt {
		goto aT
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ku
	if ku != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aT:
	if bt == 0 {
		d = 1061
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kv {
		goto aU
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = kw
	if kw != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aU:
	kx = m.G5
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < ky {
		cz = kx
		goto A
	}
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(kz))) = ky + 1
	cz = kz
	goto A
}
func Fn6855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ru, b, g9, rv, fo, rw, cq, ha, hb, rx, ry, rz, hc, aC, hd, he int32
	var hf, hg, rA, hh, rB, fp, rC, cr, hi, hj, rD, rE, rF, hk, L, rG int32
	var hl, rH, hm, rI, rJ, E, hn, ho, rK, hp, rL, hq, rM, rN, aD, cs int32
	var rO, rP, fq, fr, hr, hs, ht, hu, hv, bB, hw, aE, rQ, aF, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, hG, fs, hH, hI, hJ, aG, rR, ft, rS int32
	var ct, hK, hL, rT, rU, rV, hM, aH, hN, hO, hP, hQ, rW, hR, rX, fu int32
	var rY, cu, hS, hT, rZ, r0, r1, hU, N, r2, hV, r3, hW, r4, r5, F int32
	var hX, hY, r6, hZ, r7, h0, r8, r9, aI, sa, sb, fv, fw, h1, h2, h3 int32
	var h4, h5, bC, aJ, h6, sc, aK, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, fx, ii, ij, ik, bD, sd, fy, se, cv, il, im, sf, sg, sh, in int32
	var O, si, io, sj, ip, sk, sl, aL, iq, ir, is, it, iu, iv, iw, sm int32
	var ix, sn, fz, so, cw, iy, iz, sp, sq, sr, iA, P, ss, iB, st, iC int32
	var su, sv, f, iD, iE, iF, sw, iG, sx, iH, sy, sz, x, iI, iJ, sA int32
	var sB, iK, s, iL, fA, iM, iN, iO, fB, fC, fD, cx, sC, iP, sD, iQ int32
	var sE, sF, t, cy, fE, sG, iR, sH, iS, sI, sJ, g, fF, sK, sL, sM int32
	var sN, iT, iU, sO, fG, sP, cz, iV, iW, sQ, sR, sS, iX, aM, iY, iZ int32
	var i0, i1, sT, fH, sU, cA, i2, i3, sV, sW, sX, i4, e, sY, i5, sZ int32
	var i6, s0, s1, y, i7, i8, s2, s3, i9, l, ja, fI, jb, jc, jd, s4 int32
	var je, s5, jf, s6, s7, n, jg, d9, s8, jh, s9, ji, ta, tb, o, fJ int32
	var tc, jj, td, jk, te, tf, Q, jl, tg, jm, th, jn, ti, tj, p, jo int32
	var jp, jq, tk, tl, tm, jr, js, jt, cB, tn, fK, ea, ju, u, to, jv int32
	var tp, jw, tq, tr, aN, jx, ts, jy, jz, tt, jA, tu, jB, tv, tw, R int32
	var tx, jC, ty, jD, tz, tA, aO, jE, jF, tB, tC, fL, fM, jG, jH, jI int32
	var jJ, jK, eb, jL, bE, tD, aP, jM, cC, jN, jO, jP, jQ, jR, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, aQ, j1, j2, j3, j4, j5, j6, j7, fN int32
	var tE, tF, ah, tG, tH, fO, fP, j8, j9, ka, kb, bF, kc, ec, kd, tI int32
	var aR, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, tJ, tK, ai, tL, ko int32
	var tM, kp, tN, tO, aS, kq, kr, ks, kt, ku, kv, tP, tQ, i, tR, kw int32
	var tS, kx, tT, tU, q, ky, kz, kA, tV, kB, tW, kC, tX, tY, z, kD int32
	var kE, tZ, t0, kF, aj, kG, fQ, kH, kI, kJ, t1, kK, t2, kL, t3, t4 int32
	var ak, kM, kN, fR, fS, fT, fU, fV, t5, kO, t6, kP, t7, t8, aT, fW int32
	var t9, ua, fX, fY, kQ, kR, kS, kT, kU, ed, bG, kV, ub, aU, kW, cD int32
	var kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, cE, k7, k8, k9, la, lb int32
	var cF, uc, ud, al, ue, uf, fZ, f0, lc, ld, le, lf, lg, lh, ee, bH int32
	var ug, aV, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, uh, ls, ui, lt int32
	var uj, uk, aW, lu, lv, lw, lx, ly, lz, ul, um, am, un, lA, uo, lB int32
	var up, uq, S, lC, lD, ur, us, f1, f2, lE, lF, lG, lH, cG, f3, lI int32
	var lJ, c, lK, lL, ut, lM, uu, lN, uv, uw, A, f4, lO, ux, uy, lP int32
	var an, lQ, f5, lR, lS, lT, lU, lV, uz, lW, uA, aX, lX, lY, uB, lZ int32
	var uC, l2, uD, uE, l3, l4, l5, l6, uF, uG, G, uH, l7, uI, l8, uJ int32
	var uK, aY, l9, uL, uM, cH, cI, ma, mb, uN, uO, f6, f7, mc, md, me int32
	var mf, f8, mg, cJ, mh, d, mi, mj, mk, ml, mm, uP, uQ, mn, mo, ef int32
	var mp, uR, f9, eg, mq, uS, mr, ga, ms, mt, cK, uT, uU, uV, uW, gb int32
	var mu, mv, mw, uX, uY, uZ, eh, mx, ei, my, gc, mz, mA, gd, mB, mC int32
	var cL, cM, cN, mD, mE, r, mF, mG, u0, mH, u1, ej, bI, u2, bJ, u3 int32
	var cO, mI, u4, u5, mJ, mK, mL, mM, mN, mO, mP, v, H, B, u6, mQ int32
	var u7, mR, u8, u9, mS, mT, ge, mU, mV, va, mW, vb, mX, vc, vd, mY int32
	var mZ, ek, m0, m1, ve, m2, vf, m3, vg, vh, m4, m5, m6, m7, vi, vj int32
	var ao, vk, vl, gf, gg, m8, m9, na, nb, el, nc, bK, nd, vm, aZ, ne int32
	var nf, ng, nh, ni, nj, nk, nl, nm, nn, vn, vo, ap, vp, no, vq, np int32
	var vr, vs, a0, nq, nr, ns, nt, nu, vt, nv, vu, nw, vv, vw, T, vx int32
	var nx, vy, ny, vz, vA, C, nz, nA, vB, vC, vD, vE, nB, nC, gh, nD int32
	var nE, nF, nG, nH, nI, vF, vG, aq, vH, nJ, vI, nK, vJ, vK, j, nL int32
	var nM, a1, cP, vL, vM, ar, vN, nN, vO, nO, vP, vQ, w, nP, nQ, vR int32
	var nR, vS, nS, vT, vU, U, nT, vV, nU, vW, nV, vX, vY, as, nW, nX int32
	var vZ, nY, v0, nZ, v1, v2, a2, gi, v3, v4, gj, gk, n0, n1, n2, n3 int32
	var bL, n4, em, n5, v5, a3, n6, gl, n7, n8, n9, oa, ob, oc, od, oe int32
	var en, of, og, oh, oi, oj, a4, at, v6, v7, v8, gm, gn, ok, ol, om int32
	var on, bM, eo, oo, op, v9, a5, oq, or, os, ot, ou, ov, ow, ox, gp int32
	var oy, oz, oA, bN, wa, oB, wb, oC, wc, wd, gq, I, we, wf, au, wg int32
	var oD, wh, oE, wi, wj, D, oF, oG, oH, wk, oI, wl, oJ, wm, wn, av int32
	var oK, gr, wo, oL, wp, oM, wq, wr, a6, cQ, ws, wt, gs, gt, oN, oO int32
	var oP, oQ, bO, ep, oR, oS, wu, a7, oT, cR, oU, oV, oW, oX, oY, oZ int32
	var o0, o1, eq, o2, o3, o4, o5, er, wv, ww, aw, wx, wy, gu, gv, o6 int32
	var o7, o8, o9, es, bP, pa, pb, wz, a8, pc, pd, pe, pf, pg, ph, pi int32
	var pj, pk, cS, a9, ba, bb, bc, pl, pm, pn, po, pp, gw, gx, gy, gz int32
	var gA, gB, pq, gC, gD, gE, gF, gG, gH, gI, gJ, pr, ps, pt, pu, pv int32
	var pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, gK, gL int32
	var gM, pK, pL, wA, wB, wC, wD, wE, pM, gN, gO, gP, et, pN, pO, pP int32
	var cT, cU, cV, cW, pQ, gQ, gR, gS, gT, gU, gV, J, pR, pS, pT, gW int32
	var eu, ev, ew, ex, ey, ez, eA, pU, pV, pW, eB, eC, eD, pX, pY, bd int32
	var pZ, p0, ax, cX, gX, h, wF, wG, wH, p1, p2, p3, p4, wI, gY, eE int32
	var p5, K, wJ, p6, wK, p7, wL, wM, ay, wN, p8, wO, p9, wP, wQ, be int32
	var wR, wS, gZ, g0, qa, qb, qc, qd, qe, bf, qf, bQ, wT, bg, qg, cY int32
	var qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw int32
	var bh, qx, qy, qz, qA, qB, qC, qD, qE, qF, wU, g1, wV, cZ, qG, qH int32
	var wW, wX, wY, qI, V, wZ, w0, g2, g3, qJ, qK, qL, qM, bR, qN, bi int32
	var qO, w1, bj, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, g4, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, q0, q1, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, bS, bT int32
	var eS, eT, eU, q2, q3, q4, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, dz, g5, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, q5, q6, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, g6, g7, q7 int32
	var e6, e7, e8, e9, bU, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, q8 int32
	var q9, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, ra, rb, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, rc, rd, cb, cc, cd, ce, cf, cg, ch, fa, fb int32
	var fc, fd, fe, ff, fg, re, rf, bu, bv, bw, bx, by, bz, fh, fi, fj int32
	var fk, fl, fm, rg, rh, d2, d3, d4, d5, d6, ci, cj, ck, cl, cm, ri int32
	var rj, d7, bA, fn, d8, rk, rl, rm, g8, cn, co, cp, rn, ro, k, rp int32
	var rq, rr, az, aA, rs, rt, aB int32
	_, _, _ = uW, uZ, wE
	ru = m.G0
	b = ru - 80
	m.G0 = b
	g9 = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[125])))
	fo = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[126])))
	rw = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, rv, fo, rw)
	a = m.M
	if cq == 0 {
		goto cn
	}
	ha = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ha {
		aC = cq
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ha + 1
	aC = cq
S:
	hd = m.Env.PyObject_IsInstance(m, l1, aC)
	a = m.M
	if hd != -1 {
		goto co
	}
	he = 0
	a9 = he
	ba = aC
	bb = 1913
	bc = he
d:
	pl = a9
	pm = ba
	pn = bb
	po = bc
	pp = 0
cp:
	gw = pl
	gx = 0
	gy = pm
	gz = pn
	gA = po
	gB = pp
T:
	pq = 0
	gC = gw
	gD = gx
	gE = gy
	gF = gz
	gG = gA
	gH = pq
	gI = pq
	gJ = gB
U:
	pr = gC
	ps = gD
	pt = gE
	pu = gF
	pv = gG
	pw = gH
	px = 0
	py = gI
	pz = gJ
cq:
	pA = 0
	W = pr
	X = ps
	Y = pt
	Z = pu
	aa = pv
	ab = pw
	ac = pA
	ad = pA
	ae = px
	af = py
	ag = pz
e:
	q0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < q0 {
		c0 = W
		c1 = X
		c2 = Z
		c3 = aa
		c4 = ab
		c5 = ac
		c6 = ad
		c7 = ae
		c8 = af
		c9 = ag
		goto l
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = q1
	if q1 != 0 {
		c0 = W
		c1 = X
		c2 = Z
		c3 = aa
		c4 = ab
		c5 = ac
		c6 = ad
		c7 = ae
		c8 = af
		c9 = ag
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	c0 = W
	c1 = X
	c2 = Z
	c3 = aa
	c4 = ab
	c5 = ac
	c6 = ad
	c7 = ae
	c8 = af
	c9 = ag
l:
	da = c0
	db = c1
	dc = 0
	dd = c2
	de = c3
	df = c4
	dg = c5
	dh = c6
	di = c7
	dj = c8
	dk = c9
v:
	if dk == 0 {
		bk = da
		bl = db
		bm = dc
		bn = dd
		bo = de
		bp = df
		bq = dg
		br = dh
		bs = di
		bt = dj
		goto g
	}
	eV = da
	eW = db
	eX = dc
	eY = dd
	eZ = de
	e0 = df
	e1 = dg
	e2 = dh
	e3 = di
	e4 = dj
	e5 = dk
cr:
	q5 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < q5 {
		bk = eV
		bl = eW
		bm = eX
		bn = eY
		bo = eZ
		bp = e0
		bq = e1
		br = e2
		bs = e3
		bt = e4
		goto g
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = q6
	if q6 != 0 {
		bk = eV
		bl = eW
		bm = eX
		bn = eY
		bo = eZ
		bp = e0
		bq = e1
		br = e2
		bs = e3
		bt = e4
		goto g
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
	bk = eV
	bl = eW
	bm = eX
	bn = eY
	bo = eZ
	bp = e0
	bq = e1
	br = e2
	bs = e3
	bt = e4
g:
	if bl == 0 {
		dK = bk
		dL = bm
		dM = bn
		dN = bo
		dO = bp
		dP = bq
		dQ = br
		dR = bs
		dS = bt
		goto w
	}
	dA = bk
	dB = bl
	dC = bm
	dD = bn
	dE = bo
	dF = bp
	dG = bq
	dH = br
	dI = bs
	dJ = bt
V:
	q8 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < q8 {
		dK = dA
		dL = dC
		dM = dD
		dN = dE
		dO = dF
		dP = dG
		dQ = dH
		dR = dI
		dS = dJ
		goto w
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = q9
	if q9 != 0 {
		dK = dA
		dL = dC
		dM = dD
		dN = dE
		dO = dF
		dP = dG
		dQ = dH
		dR = dI
		dS = dJ
		goto w
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	dK = dA
	dL = dC
	dM = dD
	dN = dE
	dO = dF
	dP = dG
	dQ = dH
	dR = dI
	dS = dJ
w:
	if dO == 0 {
		bV = dK
		bW = dL
		bX = dM
		bY = dN
		bZ = dP
		b0 = dQ
		b1 = dR
		b2 = dS
		goto m
	}
	dT = dK
	dU = dL
	dV = dM
	dW = dN
	dX = dO
	dY = dP
	dZ = dQ
	d0 = dR
	d1 = dS
W:
	ra = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < ra {
		bV = dT
		bW = dU
		bX = dV
		bY = dW
		bZ = dY
		b0 = dZ
		b1 = d0
		b2 = d1
		goto m
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = rb
	if rb != 0 {
		bV = dT
		bW = dU
		bX = dV
		bY = dW
		bZ = dY
		b0 = dZ
		b1 = d0
		b2 = d1
		goto m
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	bV = dT
	bW = dU
	bX = dV
	bY = dW
	bZ = dY
	b0 = dZ
	b1 = d0
	b2 = d1
m:
	if b2 == 0 {
		cb = bV
		cc = bW
		cd = bX
		ce = bY
		cf = bZ
		cg = b0
		ch = b1
		goto n
	}
	b3 = bV
	b4 = bW
	b5 = bX
	b6 = bY
	b7 = bZ
	b8 = b0
	b9 = b1
	ca = b2
x:
	rc = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < rc {
		cb = b3
		cc = b4
		cd = b5
		ce = b6
		cf = b7
		cg = b8
		ch = b9
		goto n
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = rd
	if rd != 0 {
		cb = b3
		cc = b4
		cd = b5
		ce = b6
		cf = b7
		cg = b8
		ch = b9
		goto n
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	cb = b3
	cc = b4
	cd = b5
	ce = b6
	cf = b7
	cg = b8
	ch = b9
n:
	if ch == 0 {
		bu = cb
		bv = cc
		bw = cd
		bx = ce
		by = cf
		bz = cg
		goto h
	}
	fa = cb
	fb = cc
	fc = cd
	fd = ce
	fe = cf
	ff = cg
	fg = ch
cs:
	re = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < re {
		bu = fa
		bv = fb
		bw = fc
		bx = fd
		by = fe
		bz = ff
		goto h
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = rf
	if rf != 0 {
		bu = fa
		bv = fb
		bw = fc
		bx = fd
		by = fe
		bz = ff
		goto h
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
	bu = fa
	bv = fb
	bw = fc
	bx = fd
	by = fe
	bz = ff
h:
	if bz == 0 {
		d2 = bu
		d3 = bv
		d4 = bw
		d5 = bx
		d6 = by
		goto y
	}
	fh = bu
	fi = bv
	fj = bw
	fk = bx
	fl = by
	fm = bz
ct:
	rg = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < rg {
		d2 = fh
		d3 = fi
		d4 = fj
		d5 = fk
		d6 = fl
		goto y
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = rh
	if rh != 0 {
		d2 = fh
		d3 = fi
		d4 = fj
		d5 = fk
		d6 = fl
		goto y
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	d2 = fh
	d3 = fi
	d4 = fj
	d5 = fk
	d6 = fl
y:
	if d6 == 0 {
		d7 = d2
		bA = d3
		fn = d4
		d8 = d5
		goto z
	}
	ci = d2
	cj = d3
	ck = d4
	cl = d5
	cm = d6
A:
	ri = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ri {
		d7 = ci
		bA = cj
		fn = ck
		d8 = cl
		goto z
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = rj
	if rj != 0 {
		d7 = ci
		bA = cj
		fn = ck
		d8 = cl
		goto z
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	d7 = ci
	bA = cj
	fn = ck
	d8 = cl
z:
	if bA == 0 {
		goto B
	}
	rk = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rk {
		goto B
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rl
	if rl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
B:
	rm = m.G1
	Fn6255(m, rm+6414, fn, rm+2714)
	a = m.M
	g8 = 0
	if d8 == g8 {
		az = d7
		aA = g8
		goto o
	}
	cn = d7
	co = g8
	cp = d8
C:
	rn = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < rn {
		az = cn
		aA = co
		goto o
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ro
	if ro != 0 {
		az = cn
		aA = co
		goto o
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	az = cn
	aA = co
o:
	if az == 0 {
		aB = aA
		goto b
	}
	rs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < rs {
		aB = aA
		goto b
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = rt
	if rt != 0 {
		aB = aA
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aB = aA
b:
	m.G0 = b + 80
	return aB
X:
	rr = m.G1
	Fn6255(m, rr+6414, rq, rr+2714)
	a = m.M
	az = rp
	aA = 0
	goto o
a:
	rp = 0
	rq = k
	goto X
Y:
	k = 1913
	goto a
cn:
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb == 0 {
		goto cu
	}
	rx = m.G20
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = m.Env.PyErr_GivenExceptionMatches(m, hb, ry)
	a = m.M
	if rz == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	hc = Fn6258(m, fo)
	a = m.M
	if hc == 0 {
		goto Y
	}
	aC = hc
	goto S
Z:
	k = 1914
	goto a
p:
	bU = 0
	dA = e6
	dB = e7
	dC = bU
	dD = e8
	dE = e9
	dF = bU
	dG = bU
	dH = bU
	dI = bU
	dJ = bU
	goto V
D:
	q7 = 0
	e6 = q7
	e7 = g6
	e8 = g7
	e9 = q7
	goto p
aa:
	k = 1918
	goto a
ab:
	k = 1919
	goto a
ac:
	k = 1923
	goto a
ad:
	k = 1924
	goto a
i:
	g5 = 0
	eV = g5
	eW = g5
	eX = ds
	eY = dt
	eZ = g5
	e0 = du
	e1 = dv
	e2 = dw
	e3 = dx
	e4 = dy
	e5 = dz
	goto cr
j:
	ds = dl
	dt = dm
	du = 0
	dv = dn
	dw = do
	dx = dp
	dy = dq
	dz = dr
	goto i
ae:
	dl = q3
	dm = fF
	dn = q4
	do = 0
	dp = t
	dq = f
	dr = s
	goto j
q:
	q2 = m.G1
	Fn6255(m, q2+6414, eU, q2+2714)
	a = m.M
	cn = eS
	co = 0
	cp = eT
	goto C
f:
	eS = 0
	eT = bS
	eU = bT
	goto q
af:
	bS = cY
	bT = 1931
	goto f
E:
	g4 = 0
	if eK == g4 {
		c0 = eI
		c1 = eJ
		c2 = eL
		c3 = g4
		c4 = eM
		c5 = eN
		c6 = eO
		c7 = eP
		c8 = eQ
		c9 = eR
		goto l
	}
	W = eI
	X = eJ
	Y = eK
	Z = eL
	aa = g4
	ab = eM
	ac = eN
	ad = eO
	ae = eP
	af = eQ
	ag = eR
	goto e
r:
	cn = 0
	co = eG
	cp = eH
	goto C
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if pY != 0 {
		goto cv
	}
	if 1073741823 < bd {
		goto ah
	}
	pZ = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = pZ
	if pZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	p0 = 0
	ax = m.Env.PyList_New(m, p0)
	a = m.M
	if ax != 0 {
		goto cw
	}
	q3 = 0
	q4 = p0
	goto ae
ai:
	k = 1935
	goto a
aj:
	k = 1936
	goto a
s:
	pX = 0
	ci = pX
	cj = eB
	ck = eC
	cl = pX
	cm = eD
	goto A
ak:
	eB = 0
	eC = pV
	eD = pW
	goto s
t:
	pU = 0
	dT = pU
	dU = eu
	dV = ev
	dW = pU
	dX = ew
	dY = ex
	dZ = ey
	d0 = ez
	d1 = eA
	goto W
al:
	gW = 0
	W = gW
	X = gW
	Y = pR
	Z = pS
	aa = pT
	ab = o
	ac = e
	ad = n
	ae = u
	af = l
	ag = gW
	goto e
am:
	J = 0
	if gQ != 0 {
		W = J
		X = J
		Y = gQ
		Z = gR
		aa = gS
		ab = J
		ac = gT
		ad = gU
		ae = gV
		af = J
		ag = J
		goto e
	}
	c0 = J
	c1 = J
	c2 = gR
	c3 = gS
	c4 = J
	c5 = gT
	c6 = gU
	c7 = gV
	c8 = J
	c9 = J
	goto l
k:
	pQ = 0
	fh = cT
	fi = pQ
	fj = cU
	fk = cV
	fl = pQ
	fm = cW
	goto ct
an:
	pP = 0
	cT = pP
	cU = pN
	cV = pP
	cW = pO
	goto k
ao:
	k = 1958
	goto a
F:
	et = 0
	fa = et
	fb = gN
	fc = gO
	fd = et
	fe = et
	ff = et
	fg = gP
	goto cs
ap:
	bS = c
	bT = 1964
	goto f
G:
	pK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pK {
		goto aq
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pL
	if pL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	wA = Fn6738(m)
	a = m.M
	if wA != 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gK
	wB = m.G1
	wC = m.G34
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	wE = m.Env.PyErr_Format(m, wD, wB+56032, b+32)
	a = m.M
cx:
	pM = 0
	cb = 0
	cc = pM
	cd = 1961
	ce = c
	cf = bI
	cg = pM
	ch = gL
	goto n
ar:
	pJ = 0
	W = pB
	X = pC
	Y = pD
	Z = pE
	aa = c
	ab = pF
	ac = pG
	ad = pJ
	ae = pH
	af = pJ
	ag = pI
	goto e
co:
	hf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hf {
		goto as
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hg
	if hg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
as:
	rA = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[125])))
	if hd == 0 {
		goto cy
	}
	rB = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[128])))
	rC = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, hh, fp, rC)
	a = m.M
	if cr == 0 {
		goto cz
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hi {
		L = cr
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hi + 1
	L = cr
at:
	rG = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[129])))
	rH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(rH)+72))
	if hm == 0 {
		goto cA
	}
	rI = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, L, hl)
	a = m.M
	E = rI
cB:
	if E != 0 {
		goto cC
	}
	g6 = L
	g7 = 1914
	goto D
cy:
	rR = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[127])))
	rS = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, hh, ft, rS)
	a = m.M
	if ct == 0 {
		goto cD
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hK {
		aH = ct
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = hK + 1
	aH = ct
au:
	hN = m.Env.PyObject_IsInstance(m, l1, aH)
	a = m.M
	if hN != -1 {
		goto cE
	}
	hO = 0
	a9 = hO
	ba = aH
	bb = 1918
	bc = hO
	goto d
cz:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto cF
	}
	rD = m.G20
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	rF = m.Env.PyErr_GivenExceptionMatches(m, hj, rE)
	a = m.M
	if rF == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	hk = Fn6258(m, fp)
	a = m.M
	if hk == 0 {
		goto Z
	}
	L = hk
	goto at
cA:
	rJ = m.Env.PyObject_GetAttr(m, L, hl)
	a = m.M
	E = rJ
	goto cB
cC:
	hn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hn {
		goto av
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ho
	if ho != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
av:
	rK = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[130])))
	rL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(rL)+72))
	if hq == 0 {
		goto cG
	}
	rM = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, l0, hp)
	a = m.M
	aD = rM
cH:
	if aD != 0 {
		goto cI
	}
	cs = 0
	eu = cs
	ev = 1916
	ew = E
	ex = cs
	ey = cs
	ez = cs
	eA = cs
	goto t
cG:
	rN = m.Env.PyObject_GetAttr(m, l0, hp)
	a = m.M
	aD = rN
	goto cH
cI:
	rO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	rP = m.G32
	if rO == rP {
		goto cJ
	}
	hv = -2147483648
	bB = E
	hw = b + 52
	aE = 0
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	rQ = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[131])))
	if aF == 0 {
		hH = aD
		hI = bB
		hJ = aE
		goto cL
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hx {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = hx + 1
cM:
	hy = m.Env.PyObject_Vectorcall(m, bB, hw, hv, aF)
	a = m.M
	if aE == 0 {
		goto H
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hz {
		goto H
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hA
	if hA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	hB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hB {
		goto aw
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hC
	if hC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aw:
	hD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hD {
		goto ax
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hE
	if hE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ax:
	hF = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hF {
		goto ay
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hG
	if hG != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ay:
	if hy != 0 {
		aB = hy
		goto b
	}
	fs = 0
	hH = fs
	hI = fs
	hJ = fs
cL:
	aG = 0
	da = aG
	db = hH
	dc = aG
	dd = 1914
	de = aG
	df = hI
	dg = aG
	dh = aG
	di = aG
	dj = aG
	dk = hJ
	goto v
cJ:
	fq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < hr {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = hr + 1
cN:
	hs = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < hs {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = hs + 1
cO:
	ht = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ht {
		goto az
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hu
	if hu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
az:
	hv = 1
	bB = fq
	hw = b + 48
	aE = fr
	goto cK
cD:
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL == 0 {
		goto cP
	}
	rT = m.G20
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = m.Env.PyErr_GivenExceptionMatches(m, hL, rU)
	a = m.M
	if rV == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	hM = Fn6258(m, ft)
	a = m.M
	if hM == 0 {
		goto aa
	}
	aH = hM
	goto au
cE:
	hP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hP {
		goto aA
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hQ
	if hQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aA:
	rW = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[125])))
	if hN == 0 {
		goto cQ
	}
	rX = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[128])))
	rY = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, hR, fu, rY)
	a = m.M
	if cu == 0 {
		goto cR
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hS {
		N = cu
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = hS + 1
	N = cu
aB:
	r2 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[132])))
	r3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(r3)+72))
	if hW == 0 {
		goto cS
	}
	r4 = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, N, hV)
	a = m.M
	F = r4
cT:
	if F != 0 {
		goto cU
	}
	fB = 1919
	fC = 0
	fD = N
aC:
	cx = 0
	b3 = cx
	b4 = cx
	b5 = fB
	b6 = fC
	b7 = cx
	b8 = cx
	b9 = cx
	ca = fD
	goto x
cV:
	if i != 0 {
		goto cW
	}
	k = 1957
	goto a
cX:
	t5 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[133])))
	t6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(t6)+72))
	if kP == 0 {
		goto cY
	}
	t7 = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, l1, kO)
	a = m.M
	aT = t7
cZ:
	if aT != 0 {
		goto c0
	}
	fW = 0
	ds = kM
	dt = kN
	du = ak
	dv = q
	dw = fW
	dx = fW
	dy = fW
	dz = aj
	goto i
I:
	fV = 0
	dl = fR
	dm = fS
	dn = fT
	do = fV
	dp = fV
	dq = fV
	dr = fU
	goto j
c1:
	sO = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[134])))
	sP = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, ix, fG, sP)
	a = m.M
	if cz == 0 {
		goto c2
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iV {
		aM = cz
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = iV + 1
	aM = cz
aD:
	iY = m.Env.PyObject_IsInstance(m, l1, aM)
	a = m.M
	if iY != -1 {
		goto c3
	}
	e6 = 0
	e7 = aM
	e8 = 1935
	e9 = it
	goto p
c4:
	sC = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[135])))
	sD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if iQ == 0 {
		goto c5
	}
	sE = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, l1, iP)
	a = m.M
	t = sE
c6:
	cy = 0
	if t != 0 {
		goto c7
	}
	fE = 0
	dl = cy
	dm = 1926
	dn = fE
	do = fE
	dp = fE
	dq = f
	dr = s
	goto j
cQ:
	sd = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[136])))
	se = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, hR, fy, se)
	a = m.M
	if cv == 0 {
		goto c8
	}
	il = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < il {
		O = cv
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = il + 1
	O = cv
aE:
	si = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[137])))
	sj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(sj)+72))
	if ip == 0 {
		goto c9
	}
	sk = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, O, io)
	a = m.M
	aL = sk
da:
	if aL != 0 {
		goto db
	}
	iq = 0
	a9 = iq
	ba = O
	bb = 1923
	bc = iq
	goto d
cR:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT == 0 {
		goto dc
	}
	rZ = m.G20
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r1 = m.Env.PyErr_GivenExceptionMatches(m, hT, r0)
	a = m.M
	if r1 == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	hU = Fn6258(m, fu)
	a = m.M
	if hU == 0 {
		goto ab
	}
	N = hU
	goto aB
cS:
	r5 = m.Env.PyObject_GetAttr(m, N, hV)
	a = m.M
	F = r5
	goto cT
cU:
	hX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hX {
		goto aF
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hY
	if hY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	r6 = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[130])))
	r7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(r7)+72))
	if h0 == 0 {
		goto dd
	}
	r8 = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, l0, hZ)
	a = m.M
	aI = r8
de:
	if aI != 0 {
		goto df
	}
	g6 = F
	g7 = 1921
	goto D
dd:
	r9 = m.Env.PyObject_GetAttr(m, l0, hZ)
	a = m.M
	aI = r9
	goto de
df:
	sa = *(*int32)(unsafe.Add(a, uint32(F)+4))
	sb = m.G32
	if sa == sb {
		goto dg
	}
	h5 = -2147483648
	bC = F
	aJ = 0
	h6 = b + 52
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	sc = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[131])))
	if aK == 0 {
		ii = bC
		ij = aJ
		ik = aI
		goto di
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h7 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = h7 + 1
dj:
	h8 = m.Env.PyObject_Vectorcall(m, bC, h6, h5, aK)
	a = m.M
	if aJ == 0 {
		goto J
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h9 {
		goto J
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ia
	if ia != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
J:
	ib = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ib {
		goto aG
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ic
	if ic != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aG:
	id = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < id {
		goto aH
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ie
	if ie != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aH:
	ig = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ig {
		goto aI
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ih
	if ih != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aI:
	if h8 != 0 {
		aB = h8
		goto b
	}
	fx = 0
	ii = fx
	ij = fx
	ik = fx
di:
	bD = 0
	bk = bD
	bl = ii
	bm = bD
	bn = 1919
	bo = bD
	bp = ij
	bq = bD
	br = bD
	bs = bD
	bt = ik
	goto g
dg:
	fv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < h1 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = h1 + 1
dk:
	h2 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < h2 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = h2 + 1
dl:
	h3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < h3 {
		goto aJ
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = h4
	if h4 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	h5 = 1
	bC = fv
	aJ = fw
	h6 = b + 48
	goto dh
c8:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto dm
	}
	sf = m.G20
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = m.Env.PyErr_GivenExceptionMatches(m, im, sg)
	a = m.M
	if sh == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	in = Fn6258(m, fy)
	a = m.M
	if in == 0 {
		goto ac
	}
	O = in
	goto aE
c9:
	sl = m.Env.PyObject_GetAttr(m, O, io)
	a = m.M
	aL = sl
	goto da
db:
	ir = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ir {
		goto aK
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = is
	if is != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aK:
	it = 0
	iu = m.Env.PyObject_IsInstance(m, l1, aL)
	a = m.M
	if iu == -1 {
		e6 = 0
		e7 = aL
		e8 = 1923
		e9 = it
		goto p
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iv {
		goto aL
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iw
	if iw != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aL:
	sm = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[125])))
	if iu == 0 {
		goto c1
	}
	sn = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[136])))
	so = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, ix, fz, so)
	a = m.M
	if cw == 0 {
		goto dn
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iy {
		P = cw
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = iy + 1
	P = cw
aM:
	ss = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[137])))
	st = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(st)+72))
	if iC == 0 {
		goto do
	}
	su = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, P, iB)
	a = m.M
	f = su
dp:
	if f != 0 {
		goto dq
	}
	iD = 0
	fR = iD
	fS = 1924
	fT = iD
	fU = P
	goto I
dn:
	iz = m.Env.PyErr_Occurred(m)
	a = m.M
	if iz == 0 {
		goto dr
	}
	sp = m.G20
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_GivenExceptionMatches(m, iz, sq)
	a = m.M
	if sr == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	iA = Fn6258(m, fz)
	a = m.M
	if iA == 0 {
		goto ad
	}
	P = iA
	goto aM
do:
	sv = m.Env.PyObject_GetAttr(m, P, iB)
	a = m.M
	f = sv
	goto dp
dq:
	iE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iE {
		goto aN
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iF
	if iF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aN:
	sw = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[130])))
	sx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(sx)+72))
	if iH == 0 {
		goto ds
	}
	sy = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, l0, iG)
	a = m.M
	x = sy
dt:
	iI = 1925
	if x != 0 {
		goto du
	}
	fB = iI
	fC = 0
	fD = f
	goto aC
ds:
	sz = m.Env.PyObject_GetAttr(m, l0, iG)
	a = m.M
	x = sz
	goto dt
du:
	iJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iJ {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = iJ + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	iK = 0
	s = m.Env.PyObject_VectorcallMethod(m, sB, b+48, int32(-2147483646), iK)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iL {
		goto K
	}
	fA = iL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fA
	if fA != 0 {
		iN = fA
		goto dw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iM {
		goto K
	}
	iN = iM
dw:
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iO
	if iO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if s != 0 {
		goto c4
	}
	fB = iI
	fC = iK
	fD = f
	goto aC
c5:
	sF = m.Env.PyObject_GetAttr(m, l1, iP)
	a = m.M
	t = sF
	goto c6
c7:
	sG = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[139])))
	sH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(sH)+72))
	if iS == 0 {
		goto dx
	}
	sI = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, l1, iR)
	a = m.M
	g = sI
dy:
	fF = 1927
	if g != 0 {
		goto dz
	}
	q3 = cy
	q4 = 0
	goto ae
dx:
	sJ = m.Env.PyObject_GetAttr(m, l1, iR)
	a = m.M
	g = sJ
	goto dy
dz:
	sK = m.G26
	if g == sK {
		goto aO
	}
	sL = m.G14
	if g == sL {
		goto aO
	}
	sM = m.G5
	if g != sM {
		goto dA
	}
aO:
	sN = m.G26
	pY = base.B2i32(g == sN)
	goto ag
dA:
	iT = 0
	iU = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if iT <= iU {
		pY = iU
		goto ag
	}
	dl = 0
	dm = fF
	dn = iT
	do = g
	dp = t
	dq = f
	dr = s
	goto j
c2:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW == 0 {
		goto dB
	}
	sQ = m.G20
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = m.Env.PyErr_GivenExceptionMatches(m, iW, sR)
	a = m.M
	if sS == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	iX = Fn6258(m, fG)
	a = m.M
	if iX == 0 {
		goto ai
	}
	aM = iX
	goto aD
c3:
	iZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iZ {
		goto aP
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = i0
	if i0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aP:
	if iY == 0 {
		goto dC
	}
	i1 = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[125])))
	fH = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[134])))
	sU = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, sT, fH, sU)
	a = m.M
	if cA == 0 {
		goto dD
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < i2 {
		e = cA
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = i2 + 1
	e = cA
aQ:
	sY = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[130])))
	sZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(sZ)+72))
	if i6 == 0 {
		goto dE
	}
	s0 = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, l0, i5)
	a = m.M
	y = s0
dF:
	i7 = 1937
	if y == 0 {
		pV = i7
		pW = e
		goto ak
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i8 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = i8 + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	i9 = 0
	l = m.Env.PyObject_VectorcallMethod(m, s3, b+48, int32(-2147483646), i9)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ja {
		goto L
	}
	fI = ja + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fI
	if fI != 0 {
		jc = fI
		goto dH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jb {
		goto L
	}
	jc = jb
dH:
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jd
	if jd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if l == 0 {
		eB = i9
		eC = i7
		eD = e
		goto s
	}
	s4 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[135])))
	s5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(s5)+72))
	if jf == 0 {
		goto dI
	}
	s6 = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, l1, je)
	a = m.M
	n = s6
dJ:
	jg = 0
	if n != 0 {
		goto dK
	}
	d9 = 0
	b3 = d9
	b4 = d9
	b5 = 1938
	b6 = jg
	b7 = e
	b8 = d9
	b9 = d9
	ca = l
	goto x
dC:
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[136])))
	ai = Fn6228(m, tK)
	a = m.M
	if ai != 0 {
		goto dL
	}
	k = 1949
	goto a
dD:
	i3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i3 == 0 {
		goto dM
	}
	sV = m.G20
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = m.Env.PyErr_GivenExceptionMatches(m, i3, sW)
	a = m.M
	if sX == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dM:
	i4 = Fn6258(m, fH)
	a = m.M
	if i4 == 0 {
		goto aj
	}
	e = i4
	goto aQ
dE:
	s1 = m.Env.PyObject_GetAttr(m, l0, i5)
	a = m.M
	y = s1
	goto dF
dI:
	s7 = m.Env.PyObject_GetAttr(m, l1, je)
	a = m.M
	n = s7
	goto dJ
dK:
	s8 = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[133])))
	s9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if ji == 0 {
		goto dN
	}
	ta = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, l1, jh)
	a = m.M
	o = ta
dO:
	if o != 0 {
		goto dP
	}
	fJ = 0
	b3 = fJ
	b4 = fJ
	b5 = 1939
	b6 = jg
	b7 = e
	b8 = n
	b9 = fJ
	ca = l
	goto x
dN:
	tb = m.Env.PyObject_GetAttr(m, l1, jh)
	a = m.M
	o = tb
	goto dO
dP:
	tc = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[130])))
	td = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(td)+72))
	if jk == 0 {
		goto dQ
	}
	te = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, l0, jj)
	a = m.M
	Q = te
dR:
	if Q != 0 {
		goto dS
	}
	jl = 0
	eu = jl
	ev = 1940
	ew = o
	ex = e
	ey = n
	ez = jl
	eA = l
	goto t
dQ:
	tf = m.Env.PyObject_GetAttr(m, l0, jj)
	a = m.M
	Q = tf
	goto dR
dS:
	tg = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[140])))
	th = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(th)+72))
	if jn == 0 {
		goto dT
	}
	ti = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, Q, jm)
	a = m.M
	p = ti
dU:
	if p != 0 {
		goto dV
	}
	jo = 0
	ds = jo
	dt = 1940
	du = o
	dv = e
	dw = n
	dx = jo
	dy = l
	dz = Q
	goto i
dT:
	tj = m.Env.PyObject_GetAttr(m, Q, jm)
	a = m.M
	p = tj
	goto dU
dV:
	jp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jp {
		goto aR
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jq
	if jq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aR:
	tk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tl = m.G11
	if tk != tl {
		goto aS
	}
	tm = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, p)
	a = m.M
	if tm == 0 {
		goto aS
	}
	jr = *(*int32)(unsafe.Add(a, uint32(p)))
	if jr <= 1073741823 {
		goto dW
	}
	u = p
M:
	to = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[140])))
	tp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(tp)+72))
	if jw == 0 {
		goto dX
	}
	tq = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, l1, jv)
	a = m.M
	aN = tq
dY:
	if aN != 0 {
		goto dZ
	}
	eu = 0
	ev = 1940
	ew = o
	ex = e
	ey = n
	ez = u
	eA = l
	goto t
aT:
	if 1073741823 < fK {
		u = ea
		goto M
	}
	ju = fK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ju
	if ju != 0 {
		u = ea
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	u = ea
	goto M
aS:
	jt = m.Env.PySequence_List(m, p)
	a = m.M
	if jt != 0 {
		goto d0
	}
	cB = 0
	W = cB
	X = cB
	Y = p
	Z = 1940
	aa = cB
	ab = o
	ac = e
	ad = n
	ae = cB
	af = l
	ag = cB
	goto e
dW:
	js = jr + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = js
	fK = js
	ea = p
	goto aT
d0:
	tn = *(*int32)(unsafe.Add(a, uint32(p)))
	fK = tn
	ea = jt
	goto aT
dX:
	tr = m.Env.PyObject_GetAttr(m, l1, jv)
	a = m.M
	aN = tr
	goto dY
dZ:
	jx = 0
	ts = m.Env.PyList_Extend(m, u, aN)
	a = m.M
	if !(jx <= ts) {
		pR = aN
		pS = 1940
		pT = jx
		goto al
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jy {
		goto aU
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jz
	if jz != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aU:
	tt = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[130])))
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(tu)+72))
	if jB == 0 {
		goto d1
	}
	tv = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, l0, jA)
	a = m.M
	R = tv
d2:
	if R != 0 {
		goto d3
	}
	eu = 0
	ev = 1942
	ew = o
	ex = e
	ey = n
	ez = u
	eA = l
	goto t
d1:
	tw = m.Env.PyObject_GetAttr(m, l0, jA)
	a = m.M
	R = tw
	goto d2
d3:
	tx = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[141])))
	ty = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(ty)+72))
	if jD == 0 {
		goto d4
	}
	tz = m.T0[jD].(func(*base.Module, int32, int32) int32)(m, R, jC)
	a = m.M
	aO = tz
d5:
	if aO != 0 {
		goto d6
	}
	pR = R
	pS = 1942
	pT = 0
	goto al
d4:
	tA = m.Env.PyObject_GetAttr(m, R, jC)
	a = m.M
	aO = tA
	goto d5
d6:
	jE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jE {
		goto aV
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jF
	if jF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	tB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tC = m.G32
	if tB == tC {
		goto d7
	}
	jK = b + 48 | 4
	eb = 0
	jL = -2147483647
	bE = e
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eb
	tD = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[142])))
	if aP == 0 {
		j1 = eb
		j2 = o
		j3 = bE
		j4 = n
		j5 = u
		j6 = l
		j7 = aO
		goto d9
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jM {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = jM + 1
ea:
	cC = m.Env.PyObject_Vectorcall(m, bE, jK, jL, aP)
	a = m.M
	Fn6160(m, eb)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jN {
		goto aW
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jO
	if jO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aW:
	jP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jP {
		goto aX
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jQ
	if jQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	jR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jR {
		goto aY
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jS
	if jS != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aY:
	jT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jT {
		goto aZ
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jU
	if jU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aZ:
	jV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jV {
		goto a0
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jW
	if jW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a0:
	jX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jX {
		goto a1
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jY
	if jY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a1:
	jZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jZ {
		goto a2
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = j0
	if j0 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a2:
	if cC != 0 {
		goto eb
	}
	aQ = 0
	j1 = aQ
	j2 = aQ
	j3 = aQ
	j4 = aQ
	j5 = aQ
	j6 = aQ
	j7 = aQ
d9:
	fN = 0
	da = fN
	db = fN
	dc = j1
	dd = 1936
	de = fN
	df = j2
	dg = j3
	dh = j4
	di = j5
	dj = j6
	dk = j7
	goto v
d7:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jG = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < jG {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = jG + 1
ec:
	jH = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < jH {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = jH + 1
ed:
	jI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jI {
		goto a3
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jJ
	if jJ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a3:
	jK = b + 48
	eb = fM
	jL = 2
	bE = fL
	goto d8
eb:
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[128])))
	ah = Fn6228(m, tF)
	a = m.M
	if ah == 0 {
		bS = cC
		bT = 1945
		goto f
	}
	tG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	tH = m.G32
	if tG == tH {
		goto ee
	}
	bF = ah
	kc = b + 52
	ec = 0
	kd = -2147483648
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec
	tI = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[143])))
	if aR == 0 {
		kl = bF
		km = ec
		goto eg
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ke {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ke + 1
eh:
	kf = m.Env.PyObject_Vectorcall(m, bF, kc, kd, aR)
	a = m.M
	Fn6160(m, ec)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kg {
		goto a4
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kh
	if kh != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a4:
	ki = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ki {
		goto a5
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = kj
	if kj != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
a5:
	if kf != 0 {
		eG = kf
		eH = cC
		goto r
	}
	kk = 0
	kl = kk
	km = kk
eg:
	kn = 0
	gQ = kl
	gR = 1945
	gS = cC
	gT = km
	gU = kn
	gV = kn
	goto am
ee:
	fO = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < j8 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = j8 + 1
ei:
	j9 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < j9 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = j9 + 1
ej:
	ka = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ka {
		goto a6
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kb
	if kb != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a6:
	bF = fO
	kc = b + 48
	ec = fP
	kd = 1
	goto ef
dL:
	tL = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[144])))
	tM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(tM)+72))
	if kp == 0 {
		goto ek
	}
	tN = m.T0[kp].(func(*base.Module, int32, int32) int32)(m, ai, ko)
	a = m.M
	aS = tN
el:
	if aS != 0 {
		goto em
	}
	g6 = ai
	g7 = 1949
	goto D
ek:
	tO = m.Env.PyObject_GetAttr(m, ai, ko)
	a = m.M
	aS = tO
	goto el
em:
	kq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kq {
		goto a7
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kr
	if kr != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a7:
	ks = m.Env.PyObject_IsInstance(m, l1, aS)
	a = m.M
	if ks == -1 {
		kt = 0
		a9 = kt
		ba = aS
		bb = 1949
		bc = kt
		goto d
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ku {
		goto a8
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kv
	if kv != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a8:
	tP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[136])))
	i = Fn6228(m, tQ)
	a = m.M
	if ks == 0 {
		goto cV
	}
	if i == 0 {
		k = 1950
		goto a
	}
	tR = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[144])))
	tS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(tS)+72))
	if kx == 0 {
		goto en
	}
	tT = m.T0[kx].(func(*base.Module, int32, int32) int32)(m, i, kw)
	a = m.M
	q = tT
eo:
	if q != 0 {
		goto ep
	}
	ky = 0
	fR = ky
	fS = 1950
	fT = ky
	fU = i
	goto I
en:
	tU = m.Env.PyObject_GetAttr(m, i, kw)
	a = m.M
	q = tU
	goto eo
ep:
	kz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kz {
		goto a9
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kA
	if kA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a9:
	tV = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[130])))
	tW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(tW)+72))
	if kC == 0 {
		goto eq
	}
	tX = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, l0, kB)
	a = m.M
	z = tX
er:
	kD = 1951
	if z == 0 {
		pV = kD
		pW = q
		goto ak
	}
	kE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kE {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = kE + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	tZ = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	kF = 0
	aj = m.Env.PyObject_VectorcallMethod(m, t0, b+48, int32(-2147483646), kF)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kG {
		goto N
	}
	fQ = kG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fQ
	if fQ != 0 {
		kI = fQ
		goto et
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kH {
		goto N
	}
	kI = kH
et:
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kJ
	if kJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	if aj == 0 {
		eB = kF
		eC = kD
		eD = q
		goto s
	}
	t1 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[135])))
	t2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(t2)+72))
	if kL == 0 {
		goto eu
	}
	t3 = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, l1, kK)
	a = m.M
	ak = t3
ev:
	kM = 0
	kN = 1951
	if ak != 0 {
		goto cX
	}
	fR = kM
	fS = kN
	fT = q
	fU = aj
	goto I
eq:
	tY = m.Env.PyObject_GetAttr(m, l0, kB)
	a = m.M
	z = tY
	goto er
eu:
	t4 = m.Env.PyObject_GetAttr(m, l1, kK)
	a = m.M
	ak = t4
	goto ev
cY:
	t8 = m.Env.PyObject_GetAttr(m, l1, kO)
	a = m.M
	aT = t8
	goto cZ
c0:
	t9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ua = m.G32
	if t9 == ua {
		goto ew
	}
	kU = -2147483646
	ed = 0
	bG = q
	kV = b + 48 | 4
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ed
	ub = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[145])))
	if aU == 0 {
		k7 = ed
		k8 = ak
		k9 = bG
		la = aT
		lb = aj
		goto ey
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kW {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = kW + 1
ez:
	cD = m.Env.PyObject_Vectorcall(m, bG, kV, kU, aU)
	a = m.M
	Fn6160(m, ed)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kX {
		goto ba
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kY
	if kY != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ba:
	kZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kZ {
		goto bb
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = k0
	if k0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bb:
	k1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < k1 {
		goto bc
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = k2
	if k2 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bc:
	k3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < k3 {
		goto bd
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = k4
	if k4 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bd:
	k5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < k5 {
		goto be
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = k6
	if k6 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
be:
	if cD != 0 {
		goto eA
	}
	cE = 0
	k7 = cE
	k8 = cE
	k9 = cE
	la = cE
	lb = cE
ey:
	cF = 0
	da = cF
	db = k7
	dc = cF
	dd = 1950
	de = cF
	df = k8
	dg = k9
	dh = cF
	di = la
	dj = cF
	dk = lb
	goto v
ew:
	fX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < kQ {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = kQ + 1
eB:
	kR = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < kR {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = kR + 1
eC:
	kS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kS {
		goto bf
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kT
	if kT != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bf:
	kU = 3
	ed = fY
	bG = fX
	kV = b + 48
	goto ex
eA:
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[128])))
	al = Fn6228(m, ud)
	a = m.M
	if al == 0 {
		bS = cD
		bT = 1953
		goto f
	}
	ue = *(*int32)(unsafe.Add(a, uint32(al)+4))
	uf = m.G32
	if ue == uf {
		goto eD
	}
	lg = b + 52
	lh = -2147483648
	ee = 0
	bH = al
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ee
	ug = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[143])))
	if aV == 0 {
		lp = ee
		lq = bH
		goto eF
	}
	li = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < li {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = li + 1
eG:
	lj = m.Env.PyObject_Vectorcall(m, bH, lg, lh, aV)
	a = m.M
	Fn6160(m, ee)
	a = m.M
	lk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lk {
		goto bg
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ll
	if ll != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bg:
	lm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < lm {
		goto bh
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ln
	if ln != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bh:
	if lj != 0 {
		eG = lj
		eH = cD
		goto r
	}
	lo = 0
	lp = lo
	lq = lo
eF:
	lr = 0
	bu = lr
	bv = lr
	bw = 1953
	bx = cD
	by = lp
	bz = lq
	goto h
eD:
	fZ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < lc {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = lc + 1
eH:
	ld = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < ld {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ld + 1
eI:
	le = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < le {
		goto bi
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lf
	if lf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bi:
	lg = b + 48
	lh = 1
	ee = f0
	bH = fZ
	goto eE
cW:
	uh = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[146])))
	ui = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(ui)+72))
	if lt == 0 {
		goto eJ
	}
	uj = m.T0[lt].(func(*base.Module, int32, int32) int32)(m, i, ls)
	a = m.M
	aW = uj
eK:
	if aW != 0 {
		goto eL
	}
	lu = 0
	a9 = lu
	ba = i
	bb = 1957
	bc = lu
	goto d
eJ:
	uk = m.Env.PyObject_GetAttr(m, i, ls)
	a = m.M
	aW = uk
	goto eK
eL:
	lv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lv {
		goto bj
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lw
	if lw != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bj:
	lx = m.Env.PyObject_IsInstance(m, l1, aW)
	a = m.M
	if lx == -1 {
		pN = 1957
		pO = aW
		goto an
	}
	ly = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ly {
		goto bk
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lz
	if lz != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bk:
	if lx == 0 {
		goto eM
	}
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[147])))
	am = Fn6228(m, um)
	a = m.M
	if am == 0 {
		goto ao
	}
	un = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[147])))
	uo = *(*int32)(unsafe.Add(a, uint32(am)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(uo)+72))
	if lB == 0 {
		goto eN
	}
	up = m.T0[lB].(func(*base.Module, int32, int32) int32)(m, am, lA)
	a = m.M
	S = up
eO:
	if S != 0 {
		goto eP
	}
	gN = 0
	gO = 1958
	gP = am
	goto F
eM:
	vn = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[136])))
	ap = Fn6228(m, vo)
	a = m.M
	if ap != 0 {
		goto eQ
	}
	k = 1969
	goto a
eN:
	uq = m.Env.PyObject_GetAttr(m, am, lA)
	a = m.M
	S = uq
	goto eO
eP:
	lC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lC {
		goto bl
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lD
	if lD != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bl:
	ur = *(*int32)(unsafe.Add(a, uint32(S)+4))
	us = m.G32
	if ur == us {
		goto eR
	}
	cG = S
	f3 = 0
	lI = b + 52
	lJ = -2147483647
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f3
	c = Fn6235(m, cG, lI, lJ, 0)
	a = m.M
	Fn6160(m, f3)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < lK {
		goto bm
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = lL
	if lL != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bm:
	if c == 0 {
		goto ao
	}
	ut = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[130])))
	uu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(uu)+72))
	if lN == 0 {
		goto eT
	}
	uv = m.T0[lN].(func(*base.Module, int32, int32) int32)(m, l0, lM)
	a = m.M
	A = uv
eU:
	f4 = 1959
	if A == 0 {
		bS = c
		bT = f4
		goto f
	}
	lO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lO {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = lO + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	lP = 0
	an = m.Env.PyObject_VectorcallMethod(m, uy, b+48, int32(-2147483646), lP)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lQ {
		goto O
	}
	f5 = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f5
	if f5 != 0 {
		lS = f5
		goto eW
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lR {
		goto O
	}
	lS = lR
eW:
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lT
	if lT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	if an == 0 {
		eS = lP
		eT = c
		eU = f4
		goto q
	}
	lU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lU {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = lU + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	lV = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uz
	lW = 0
	uA = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[149])))
	aX = m.Env.PyObject_VectorcallMethod(m, uA, b+48, int32(-2147483646), lW)
	a = m.M
	Fn6160(m, an)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lX {
		goto bn
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = lY
	if lY != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bn:
	if aX == 0 {
		eS = lW
		eT = c
		eU = f4
		goto q
	}
	uB = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[150])))
	uC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l2 = *(*int32)(unsafe.Add(a, uint32(uC)+76))
	if l2 == 0 {
		goto eY
	}
	uD = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, c, lZ, aX)
	a = m.M
	l3 = uD
eZ:
	l4 = 0
	if l4 <= l3 {
		goto e0
	}
	cT = l4
	cU = 1959
	cV = c
	cW = aX
	goto k
eR:
	f1 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < lE {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = lE + 1
e1:
	lF = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < lF {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = lF + 1
e2:
	lG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < lG {
		goto bo
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = lH
	if lH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bo:
	cG = f1
	f3 = f2
	lI = b + 48
	lJ = 2
	goto eS
eT:
	uw = m.Env.PyObject_GetAttr(m, l0, lM)
	a = m.M
	A = uw
	goto eU
eY:
	uE = m.Env.PyObject_SetAttr(m, c, lZ, aX)
	a = m.M
	l3 = uE
	goto eZ
e0:
	l5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < l5 {
		goto bp
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = l6
	if l6 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bp:
	uF = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[151])))
	G = Fn6228(m, uG)
	a = m.M
	if G == 0 {
		goto ap
	}
	uH = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[150])))
	uI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(uI)+72))
	if l8 == 0 {
		goto e3
	}
	uJ = m.T0[l8].(func(*base.Module, int32, int32) int32)(m, c, l7)
	a = m.M
	aY = uJ
e4:
	if aY != 0 {
		goto e5
	}
	l9 = 0
	ci = l9
	cj = l9
	ck = 1964
	cl = c
	cm = G
	goto A
e3:
	uK = m.Env.PyObject_GetAttr(m, c, l7)
	a = m.M
	aY = uK
	goto e4
e5:
	uL = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[152])))
	cH = m.Env.PyNumber_Add(m, aY, uM)
	a = m.M
	if cH == 0 {
		cI = 0
		dT = cI
		dU = cI
		dV = 1964
		dW = c
		dX = aY
		dY = G
		dZ = cI
		d0 = cI
		d1 = cI
		goto W
	}
	ma = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ma {
		goto bq
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mb
	if mb != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bq:
	uN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	uO = m.G32
	if uN == uO {
		goto e6
	}
	f8 = 0
	mg = b + 52
	cJ = G
	mh = -2147483647
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	d = Fn6235(m, cJ, mg, mh, 0)
	a = m.M
	Fn6160(m, f8)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < mi {
		goto br
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mj
	if mj != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
br:
	mk = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < mk {
		goto bs
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ml
	if ml != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bs:
	if d == 0 {
		goto ap
	}
	mm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uP = m.G13
	if mm == uP {
		goto e8
	}
	uQ = m.G11
	if mm != uQ {
		goto e9
	}
	mn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mn != 3 {
		cK = mn
		goto bt
	}
	mo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(mo)))
	mp = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < mp {
		f9 = mo
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = mp + 1
	uR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f9 = uR
fa:
	eg = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	mq = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < mq {
		mr = f9
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = mq + 1
	uS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mr = uS
fb:
	ga = *(*int32)(unsafe.Add(a, uint32(mr)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(ga)))
	if ms <= 1073741823 {
		mA = ms
		gd = ga
		mB = ef
		mC = eg
		goto bu
	}
	cL = ga
	cM = ef
	cN = eg
bv:
	mD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mD {
		v = cL
		H = cM
		B = cN
		goto u
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mE
	if mE == 0 {
		mM = cL
		mN = cM
		mO = d
		mP = cN
		goto bw
	}
	v = cL
	H = cM
	B = cN
u:
	u6 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[153])))
	u7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(u7)+76))
	if mR == 0 {
		goto fc
	}
	u8 = m.T0[mR].(func(*base.Module, int32, int32, int32) int32)(m, c, mQ, H)
	a = m.M
	mS = u8
fd:
	mT = 0
	if mT <= mS {
		goto fe
	}
	ge = 0
	pB = mT
	pC = ge
	pD = v
	pE = 1961
	pF = ge
	pG = H
	pH = B
	pI = ge
	goto ar
e6:
	f6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	mc = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < mc {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = mc + 1
ff:
	md = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < md {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = md + 1
fg:
	me = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < me {
		goto bx
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mf
	if mf != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bx:
	f8 = f7
	mg = b + 48
	cJ = f6
	mh = 2
	goto e7
bw:
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
	v = mM
	H = mN
	B = mP
	goto u
fh:
	mF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mF {
		goto by
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mG
	if mG != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
by:
	u0 = m.G1
	mH = 0
	u1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(u1)+112))
	bI = m.T0[ej].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bI != 0 {
		goto fi
	}
	gK = u0 + 29282
	gL = mH
	gM = 0
	goto G
bz:
	cT = 0
	cU = 1961
	cV = c
	cW = d
	goto k
e9:
	r = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if r != 0 {
		goto fh
	}
	goto bz
bu:
	*(*int32)(unsafe.Add(a, uint32(gd))) = mA + 1
	cL = gd
	cM = mB
	cN = mC
	goto bv
fj:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mx = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < mx {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = mx + 1
fk:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+20))
	my = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < my {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = my + 1
fl:
	gc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	mz = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741824 <= mz {
		cL = gc
		cM = eh
		cN = ei
		goto bv
	}
	mA = mz
	gd = gc
	mB = eh
	mC = ei
	goto bu
bt:
	if cK < 4 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	uT = m.G1
	uU = m.G34
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = m.Env.PyErr_Format(m, uV, uT+107293, b)
	a = m.M
	goto bz
e8:
	mt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mt == 3 {
		goto fj
	}
	cK = mt
	goto bt
fm:
	gb = 0
	mu = 1961
	if cK < gb {
		cT = gb
		cU = mu
		cV = c
		cW = d
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cK
	mv = m.G1
	if cK == 1 {
		goto fn
	}
	mw = 29282
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mv + mw
	uX = m.G34
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = m.Env.PyErr_Format(m, uY, mv+56032, b+16)
	a = m.M
	cT = gb
	cU = mu
	cV = c
	cW = d
	goto k
fn:
	mw = 107829
	goto fo
fi:
	u2 = m.G1
	bJ = m.T0[ej].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bJ == 0 {
		gK = u2 + 107829
		gL = mH
		gM = 1
		goto G
	}
	u3 = m.G1
	cO = m.T0[ej].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if cO == 0 {
		gK = u3 + 29282
		gL = bJ
		gM = 2
		goto G
	}
	mI = 0
	u4 = m.T0[ej].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	u5 = Fn6741(m, u4, 3)
	a = m.M
	if !(mI <= u5) {
		mJ = 0
		pB = mI
		pC = mJ
		pD = cO
		pE = 1961
		pF = r
		pG = bI
		pH = bJ
		pI = mJ
		goto ar
	}
	mK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < mK {
		v = cO
		H = bI
		B = bJ
		goto u
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = mL
	if mL != 0 {
		v = cO
		H = bI
		B = bJ
		goto u
	}
	mM = cO
	mN = bI
	mO = r
	mP = bJ
	goto bw
fc:
	u9 = m.Env.PyObject_SetAttr(m, c, mQ, H)
	a = m.M
	mS = u9
	goto fd
fe:
	mU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mU {
		goto bA
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mV
	if mV != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bA:
	va = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[154])))
	vb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(vb)+76))
	if mX == 0 {
		goto fp
	}
	vc = m.T0[mX].(func(*base.Module, int32, int32, int32) int32)(m, c, mW, B)
	a = m.M
	mY = vc
fq:
	mZ = 0
	if mZ <= mY {
		goto fr
	}
	ek = 0
	pr = mZ
	ps = ek
	pt = v
	pu = 1962
	pv = c
	pw = ek
	px = B
	py = ek
	pz = ek
	goto cq
fp:
	vd = m.Env.PyObject_SetAttr(m, c, mW, B)
	a = m.M
	mY = vd
	goto fq
fr:
	m0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < m0 {
		goto bB
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = m1
	if m1 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bB:
	ve = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[155])))
	vf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(vf)+76))
	if m3 == 0 {
		goto fs
	}
	vg = m.T0[m3].(func(*base.Module, int32, int32, int32) int32)(m, c, m2, v)
	a = m.M
	m4 = vg
ft:
	m5 = 0
	if m5 <= m4 {
		goto fu
	}
	a9 = m5
	ba = v
	bb = 1963
	bc = c
	goto d
fs:
	vh = m.Env.PyObject_SetAttr(m, c, m2, v)
	a = m.M
	m4 = vh
	goto ft
fu:
	m6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < m6 {
		goto bC
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = m7
	if m7 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bC:
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[128])))
	ao = Fn6228(m, vj)
	a = m.M
	if ao == 0 {
		bS = c
		bT = 1965
		goto f
	}
	vk = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	vl = m.G32
	if vk == vl {
		goto fv
	}
	el = 0
	nc = b + 52
	bK = ao
	nd = -2147483648
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = el
	vm = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[143])))
	if aZ == 0 {
		nl = el
		nm = bK
		goto fx
	}
	ne = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ne {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ne + 1
fy:
	nf = m.Env.PyObject_Vectorcall(m, bK, nc, nd, aZ)
	a = m.M
	Fn6160(m, el)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ng {
		goto bD
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nh
	if nh != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bD:
	ni = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ni {
		goto bE
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = nj
	if nj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bE:
	if nf != 0 {
		eG = nf
		eH = c
		goto r
	}
	nk = 0
	nl = nk
	nm = nk
fx:
	nn = 0
	gQ = nl
	gR = 1965
	gS = c
	gT = nn
	gU = nn
	gV = nm
	goto am
fv:
	gf = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < m8 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = m8 + 1
fz:
	m9 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < m9 {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = m9 + 1
fA:
	na = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < na {
		goto bF
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = nb
	if nb != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bF:
	el = gg
	nc = b + 48
	bK = gf
	nd = 1
	goto fw
eQ:
	vp = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[156])))
	vq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	np = *(*int32)(unsafe.Add(a, uint32(vq)+72))
	if np == 0 {
		goto fB
	}
	vr = m.T0[np].(func(*base.Module, int32, int32) int32)(m, ap, no)
	a = m.M
	a0 = vr
fC:
	if a0 != 0 {
		goto fD
	}
	pN = 1969
	pO = ap
	goto an
fB:
	vs = m.Env.PyObject_GetAttr(m, ap, no)
	a = m.M
	a0 = vs
	goto fC
fD:
	nq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < nq {
		goto bG
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = nr
	if nr != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bG:
	ns = m.Env.PyObject_IsInstance(m, l1, a0)
	a = m.M
	if ns == -1 {
		gN = 0
		gO = 1969
		gP = a0
		goto F
	}
	nt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < nt {
		goto bH
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = nu
	if nu != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bH:
	if ns == 0 {
		goto fE
	}
	vt = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[130])))
	vu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(vu)+72))
	if nw == 0 {
		goto fF
	}
	vv = m.T0[nw].(func(*base.Module, int32, int32) int32)(m, l0, nv)
	a = m.M
	T = vv
fG:
	if T != 0 {
		goto fH
	}
	k = 1970
	goto a
bI:
	nH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nH {
		goto bJ
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nI
	if nI != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bJ:
	if nG == 0 {
		goto fI
	}
	vF = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[136])))
	aq = Fn6228(m, vG)
	a = m.M
	if aq != 0 {
		goto fJ
	}
	k = 1971
	goto a
fE:
	nD = m.G5
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < nE {
		aB = nD
		goto b
	}
	nF = m.G5
	*(*int32)(unsafe.Add(a, uint32(nF))) = nE + 1
	aB = nF
	goto b
fF:
	vw = m.Env.PyObject_GetAttr(m, l0, nv)
	a = m.M
	T = vw
	goto fG
fH:
	vx = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[157])))
	vy = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ny = *(*int32)(unsafe.Add(a, uint32(vy)+72))
	if ny == 0 {
		goto fK
	}
	vz = m.T0[ny].(func(*base.Module, int32, int32) int32)(m, T, nx)
	a = m.M
	C = vz
fL:
	if C != 0 {
		goto fM
	}
	gN = 0
	gO = 1970
	gP = T
	goto F
fK:
	vA = m.Env.PyObject_GetAttr(m, T, nx)
	a = m.M
	C = vA
	goto fL
fM:
	nz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nz {
		goto bK
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nA
	if nA != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bK:
	vB = m.G26
	if C == vB {
		goto bL
	}
	vC = m.G14
	if C == vC {
		goto bL
	}
	vD = m.G5
	if C != vD {
		goto fN
	}
bL:
	vE = m.G26
	nG = base.B2i32(C == vE)
	goto bI
fN:
	nB = 0
	nC = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if nB <= nC {
		nG = nC
		goto bI
	}
	gh = 0
	bu = gh
	bv = nB
	bw = 1970
	bx = gh
	by = gh
	bz = C
	goto h
bM:
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[136])))
	au = Fn6228(m, wf)
	a = m.M
	if au != 0 {
		goto fO
	}
	rp = I
	rq = 1976
	goto X
fI:
	wa = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[158])))
	wb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(wb)+72))
	if oC == 0 {
		goto fP
	}
	wc = m.T0[oC].(func(*base.Module, int32, int32) int32)(m, l1, oB)
	a = m.M
	gq = wc
fQ:
	if gq != 0 {
		I = gq
		goto bM
	}
	k = 1975
	goto a
fJ:
	vH = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[159])))
	vI = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(vI)+72))
	if nK == 0 {
		goto fR
	}
	vJ = m.T0[nK].(func(*base.Module, int32, int32) int32)(m, aq, nJ)
	a = m.M
	j = vJ
fS:
	if j != 0 {
		goto fT
	}
	eB = 0
	eC = 1971
	eD = aq
	goto s
fR:
	vK = m.Env.PyObject_GetAttr(m, aq, nJ)
	a = m.M
	j = vK
	goto fS
fT:
	nL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nL {
		goto bN
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nM
	if nM != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bN:
	a1 = 1972
	cP = 0
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[136])))
	ar = Fn6228(m, vM)
	a = m.M
	if ar == 0 {
		a9 = 0
		ba = j
		bb = a1
		bc = cP
		goto d
	}
	vN = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[146])))
	vO = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	nO = *(*int32)(unsafe.Add(a, uint32(vO)+72))
	if nO == 0 {
		goto fU
	}
	vP = m.T0[nO].(func(*base.Module, int32, int32) int32)(m, ar, nN)
	a = m.M
	w = vP
fV:
	if w != 0 {
		goto fW
	}
	pl = 0
	pm = j
	pn = a1
	po = cP
	pp = ar
	goto cp
fU:
	vQ = m.Env.PyObject_GetAttr(m, ar, nN)
	a = m.M
	w = vQ
	goto fV
fW:
	nP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < nP {
		goto bO
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = nQ
	if nQ != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bO:
	vR = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[130])))
	vS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(vS)+72))
	if nS == 0 {
		goto fX
	}
	vT = m.T0[nS].(func(*base.Module, int32, int32) int32)(m, l0, nR)
	a = m.M
	U = vT
fY:
	if U != 0 {
		goto fZ
	}
	nT = 0
	gw = nT
	gx = w
	gy = j
	gz = a1
	gA = cP
	gB = nT
	goto T
fX:
	vU = m.Env.PyObject_GetAttr(m, l0, nR)
	a = m.M
	U = vU
	goto fY
fZ:
	vV = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[157])))
	vW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(vW)+72))
	if nV == 0 {
		goto f0
	}
	vX = m.T0[nV].(func(*base.Module, int32, int32) int32)(m, U, nU)
	a = m.M
	as = vX
f1:
	if as != 0 {
		goto f2
	}
	gw = 0
	gx = w
	gy = j
	gz = a1
	gA = cP
	gB = U
	goto T
f0:
	vY = m.Env.PyObject_GetAttr(m, U, nU)
	a = m.M
	as = vY
	goto f1
f2:
	nW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < nW {
		goto bP
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = nX
	if nX != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bP:
	vZ = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[158])))
	v0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(v0)+72))
	if nZ == 0 {
		goto f3
	}
	v1 = m.T0[nZ].(func(*base.Module, int32, int32) int32)(m, l1, nY)
	a = m.M
	a2 = v1
f4:
	if a2 != 0 {
		goto f5
	}
	gi = 0
	gC = gi
	gD = w
	gE = j
	gF = a1
	gG = cP
	gH = gi
	gI = as
	gJ = gi
	goto U
f3:
	v2 = m.Env.PyObject_GetAttr(m, l1, nY)
	a = m.M
	a2 = v2
	goto f4
f5:
	v3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	v4 = m.G32
	if v3 == v4 {
		goto f6
	}
	bL = w
	n4 = b + 52
	em = 0
	n5 = -2147483647
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = em
	v5 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[160])))
	if a3 == 0 {
		of = bL
		og = em
		oh = as
		oi = a2
		goto f8
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < n6 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = n6 + 1
f9:
	gl = m.Env.PyObject_Vectorcall(m, bL, n4, n5, a3)
	a = m.M
	Fn6160(m, em)
	a = m.M
	n7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < n7 {
		goto bQ
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = n8
	if n8 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bQ:
	n9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < n9 {
		goto bR
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oa
	if oa != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bR:
	ob = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ob {
		goto bS
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = oc
	if oc != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bS:
	od = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < od {
		goto bT
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = oe
	if oe != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bT:
	if gl != 0 {
		goto ga
	}
	en = 0
	of = en
	og = en
	oh = en
	oi = en
f8:
	oj = 0
	gC = oj
	gD = of
	gE = j
	gF = a1
	gG = oj
	gH = og
	gI = oh
	gJ = oi
	goto U
f6:
	gj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	n0 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < n0 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = n0 + 1
gb:
	n1 = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < n1 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = n1 + 1
gc:
	n2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < n2 {
		goto bU
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = n3
	if n3 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bU:
	bL = gj
	n4 = b + 48
	em = gk
	n5 = 2
	goto f7
ga:
	a4 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if a4 == 0 {
		at = 0
		W = at
		X = at
		Y = j
		Z = a1
		aa = at
		ab = at
		ac = gl
		ad = at
		ae = at
		af = at
		ag = at
		goto e
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	*(*int32)(unsafe.Add(a, uint32(v6))) = gl
	v7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v8 = m.G32
	if v7 == v8 {
		goto gd
	}
	bM = j
	eo = 0
	oo = -2147483648
	op = b + 52
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eo
	v9 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[161])))
	if a5 == 0 {
		oy = a4
		oz = bM
		oA = eo
		goto gf
	}
	oq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < oq {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = oq + 1
gg:
	or = m.Env.PyObject_Vectorcall(m, bM, op, oo, a5)
	a = m.M
	Fn6160(m, eo)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < os {
		goto bV
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ot
	if ot != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bV:
	ou = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ou {
		goto bW
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ov
	if ov != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bW:
	ow = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ow {
		goto bX
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ox
	if ox != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bX:
	if or != 0 {
		I = or
		goto bM
	}
	gp = 0
	oy = gp
	oz = gp
	oA = gp
gf:
	bN = 0
	eI = bN
	eJ = oy
	eK = oz
	eL = 1971
	eM = bN
	eN = bN
	eO = bN
	eP = oA
	eQ = bN
	eR = bN
	goto E
gd:
	gm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ok = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < ok {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = ok + 1
gh:
	ol = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < ol {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = ol + 1
gi:
	om = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < om {
		goto bY
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = on
	if on != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bY:
	bM = gm
	eo = gn
	oo = 1
	op = b + 48
	goto ge
fP:
	wd = m.Env.PyObject_GetAttr(m, l1, oB)
	a = m.M
	gq = wd
	goto fQ
fO:
	wg = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[156])))
	wh = *(*int32)(unsafe.Add(a, uint32(au)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(wh)+72))
	if oE == 0 {
		goto gj
	}
	wi = m.T0[oE].(func(*base.Module, int32, int32) int32)(m, au, oD)
	a = m.M
	D = wi
gk:
	if D != 0 {
		goto gl
	}
	oF = 0
	ci = I
	cj = oF
	ck = 1976
	cl = oF
	cm = au
	goto A
gj:
	wj = m.Env.PyObject_GetAttr(m, au, oD)
	a = m.M
	D = wj
	goto gk
gl:
	oG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < oG {
		goto bZ
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = oH
	if oH != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bZ:
	wk = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[162])))
	wl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oJ = *(*int32)(unsafe.Add(a, uint32(wl)+72))
	if oJ == 0 {
		goto gm
	}
	wm = m.T0[oJ].(func(*base.Module, int32, int32) int32)(m, l1, oI)
	a = m.M
	av = wm
gn:
	oK = 1977
	gr = 0
	if av == gr {
		e6 = I
		e7 = D
		e8 = oK
		e9 = gr
		goto p
	}
	wo = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[133])))
	wp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(wp)+72))
	if oM == 0 {
		goto gp
	}
	wq = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, l1, oL)
	a = m.M
	a6 = wq
gq:
	if a6 != 0 {
		goto gr
	}
	cQ = 0
	dA = I
	dB = D
	dC = cQ
	dD = oK
	dE = gr
	dF = cQ
	dG = av
	dH = cQ
	dI = cQ
	dJ = cQ
	goto V
gm:
	wn = m.Env.PyObject_GetAttr(m, l1, oI)
	a = m.M
	av = wn
	goto gn
gp:
	wr = m.Env.PyObject_GetAttr(m, l1, oL)
	a = m.M
	a6 = wr
	goto gq
gr:
	ws = *(*int32)(unsafe.Add(a, uint32(D)+4))
	wt = m.G32
	if ws == wt {
		goto gs
	}
	bO = D
	ep = 0
	oR = -2147483647
	oS = b + 48 | 4
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ep
	wu = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[163])))
	if a7 == 0 {
		o2 = bO
		o3 = ep
		o4 = av
		o5 = a6
		goto gu
	}
	oT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < oT {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = oT + 1
gv:
	cR = m.Env.PyObject_Vectorcall(m, bO, oS, oR, a7)
	a = m.M
	Fn6160(m, ep)
	a = m.M
	oU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < oU {
		goto b0
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = oV
	if oV != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
b0:
	oW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < oW {
		goto b1
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oX
	if oX != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b1:
	oY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < oY {
		goto b2
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = oZ
	if oZ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
b2:
	o0 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < o0 {
		goto b3
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = o1
	if o1 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
b3:
	if cR != 0 {
		goto gw
	}
	eq = 0
	o2 = eq
	o3 = eq
	o4 = eq
	o5 = eq
gu:
	er = 0
	eI = I
	eJ = o2
	eK = o3
	eL = 1976
	eM = er
	eN = o4
	eO = er
	eP = o5
	eQ = er
	eR = er
	goto E
gs:
	gs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(D)+12))
	oN = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < oN {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = oN + 1
gx:
	oO = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < oO {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = oO + 1
gy:
	oP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < oP {
		goto b4
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = oQ
	if oQ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
b4:
	bO = gs
	ep = gt
	oR = 2
	oS = b + 48
	goto gt
gw:
	wv = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[128])))
	aw = Fn6228(m, ww)
	a = m.M
	if aw == 0 {
		eS = I
		eT = cR
		eU = 1979
		goto q
	}
	wx = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	wy = m.G32
	if wx == wy {
		goto gz
	}
	es = 0
	bP = aw
	pa = -2147483648
	pb = b + 52
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = es
	wz = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[143])))
	if a8 == 0 {
		pj = es
		pk = bP
		goto gB
	}
	pc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pc {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = pc + 1
gC:
	pd = m.Env.PyObject_Vectorcall(m, bP, pb, pa, a8)
	a = m.M
	Fn6160(m, es)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pe {
		goto b5
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pf
	if pf != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
b5:
	pg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pg {
		goto b6
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ph
	if ph != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
b6:
	if pd != 0 {
		cn = I
		co = pd
		cp = cR
		goto C
	}
	pi = 0
	pj = pi
	pk = pi
gB:
	cS = 0
	bk = I
	bl = pj
	bm = pk
	bn = 1979
	bo = cR
	bp = cS
	bq = cS
	br = cS
	bs = cS
	bt = cS
	goto g
gz:
	gu = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	o6 = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < o6 {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = o6 + 1
gD:
	o7 = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < o7 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = o7 + 1
gE:
	o8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < o8 {
		goto b7
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = o9
	if o9 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
b7:
	es = gv
	bP = gu
	pa = 1
	pb = b + 48
	goto gA
c:
	wF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wG = m.G11
	if wF != wG {
		goto b8
	}
	wH = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if wH == 0 {
		goto b8
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if p1 <= 1073741823 {
		goto gF
	}
	K = h
P:
	wJ = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[133])))
	wK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(wK)+72))
	if p7 == 0 {
		goto gG
	}
	wL = m.T0[p7].(func(*base.Module, int32, int32) int32)(m, l1, p6)
	a = m.M
	ay = wL
gH:
	if ay != 0 {
		goto gI
	}
	dl = cy
	dm = 1928
	dn = 0
	do = K
	dp = t
	dq = f
	dr = s
	goto j
b9:
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
	h = gX
	goto c
cw:
	cX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cX {
		h = ax
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cX + 1
	if cX == 1073741823 {
		h = ax
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cX
	if cX != 0 {
		h = ax
		goto c
	}
	gX = ax
	goto b9
cv:
	if 1073741823 < bd {
		h = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
	if bd == 1073741823 {
		h = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd == 0 {
		gX = g
		goto b9
	}
	h = g
	goto c
ca:
	if 1073741823 < gY {
		K = eE
		goto P
	}
	p5 = gY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = p5
	if p5 != 0 {
		K = eE
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	K = eE
	goto P
b8:
	p3 = m.Env.PySequence_List(m, h)
	a = m.M
	if p3 != 0 {
		goto gJ
	}
	p4 = 0
	ds = cy
	dt = fF
	du = h
	dv = p4
	dw = p4
	dx = t
	dy = f
	dz = s
	goto i
gF:
	p2 = p1 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = p2
	gY = p2
	eE = h
	goto ca
gJ:
	wI = *(*int32)(unsafe.Add(a, uint32(h)))
	gY = wI
	eE = p3
	goto ca
gG:
	wM = m.Env.PyObject_GetAttr(m, l1, p6)
	a = m.M
	ay = wM
	goto gH
gI:
	wN = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[164])))
	wO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p9 = *(*int32)(unsafe.Add(a, uint32(wO)+72))
	if p9 == 0 {
		goto gK
	}
	wP = m.T0[p9].(func(*base.Module, int32, int32) int32)(m, l1, p8)
	a = m.M
	be = wP
gL:
	if be != 0 {
		goto gM
	}
	ds = cy
	dt = 1929
	du = ay
	dv = 0
	dw = K
	dx = t
	dy = f
	dz = s
	goto i
gK:
	wQ = m.Env.PyObject_GetAttr(m, l1, p8)
	a = m.M
	be = wQ
	goto gL
gM:
	wR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wS = m.G32
	if wR == wS {
		goto gN
	}
	qe = b + 48 | 4
	bf = 0
	qf = -2147483647
	bQ = f
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	wT = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[165])))
	if bg == 0 {
		qx = bf
		qy = ay
		qz = be
		qA = K
		qB = t
		qC = bQ
		qD = s
		goto gP
	}
	qg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < qg {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = qg + 1
gQ:
	cY = m.Env.PyObject_Vectorcall(m, bQ, qe, qf, bg)
	a = m.M
	if bf == 0 {
		goto Q
	}
	qh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < qh {
		goto Q
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = qi
	if qi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
Q:
	qj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qj {
		goto cb
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qk
	if qk != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cb:
	ql = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ql {
		goto cc
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = qm
	if qm != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cc:
	qn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qn {
		goto cd
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qo
	if qo != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cd:
	qp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qp {
		goto ce
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qq
	if qq != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ce:
	qr = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < qr {
		goto cf
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = qs
	if qs != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cf:
	qt = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < qt {
		goto cg
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = qu
	if qu != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cg:
	qv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qv {
		goto ch
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qw
	if qw != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ch:
	if cY != 0 {
		goto gR
	}
	bh = 0
	qx = bh
	qy = bh
	qz = bh
	qA = bh
	qB = bh
	qC = bh
	qD = bh
gP:
	qE = 0
	eI = qE
	eJ = qE
	eK = qx
	eL = 1924
	eM = qy
	eN = qz
	eO = qA
	eP = qB
	eQ = qC
	eR = qD
	goto E
gN:
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	qa = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < qa {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = qa + 1
gS:
	qb = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < qb {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = qb + 1
gT:
	qc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qc {
		goto ci
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = qd
	if qd != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ci:
	qe = b + 48
	bf = g0
	qf = 2
	bQ = gZ
	goto gO
gR:
	qF = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[125])))
	g1 = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[128])))
	wV = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	cZ = m.Env.X_PyDict_GetItem_KnownHash(m, wU, g1, wV)
	a = m.M
	if cZ == 0 {
		goto gU
	}
	qG = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qG {
		V = cZ
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qG + 1
	V = cZ
cj:
	wZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	w0 = m.G32
	if wZ == w0 {
		goto gV
	}
	bR = V
	qN = b + 52
	bi = 0
	qO = -2147483648
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	w1 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[143])))
	if bj == 0 {
		qY = bR
		qZ = bi
		goto gX
	}
	qP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < qP {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = qP + 1
gY:
	qQ = m.Env.PyObject_Vectorcall(m, bR, qN, qO, bj)
	a = m.M
	if bi == 0 {
		goto R
	}
	qR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qR {
		goto R
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = qS
	if qS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
R:
	qT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < qT {
		goto ck
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = qU
	if qU != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ck:
	qV = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qV {
		goto cl
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qW
	if qW != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cl:
	if qQ != 0 {
		eG = qQ
		eH = cY
		goto r
	}
	qX = 0
	qY = qX
	qZ = qX
gX:
	eF = 0
	bV = eF
	bW = qY
	bX = 1931
	bY = cY
	bZ = eF
	b0 = eF
	b1 = eF
	b2 = qZ
	goto m
gU:
	qH = m.Env.PyErr_Occurred(m)
	a = m.M
	if qH == 0 {
		goto gZ
	}
	wW = m.G20
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	wY = m.Env.PyErr_GivenExceptionMatches(m, qH, wX)
	a = m.M
	if wY == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gZ:
	qI = Fn6258(m, g1)
	a = m.M
	if qI == 0 {
		goto af
	}
	V = qI
	goto cj
gV:
	g2 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	qJ = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < qJ {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(g3))) = qJ + 1
g0:
	qK = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < qK {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = qK + 1
g1:
	qL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < qL {
		goto cm
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = qM
	if qM != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cm:
	bR = g2
	qN = b + 48
	bi = g3
	qO = 1
	goto gW
}
func Fn9808(m *base.Module, l0 int32) {
	a := m.M
	var c, h, i, j, f, d, k, l, n, o, b, p, e, q, g, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if h == 0 {
		b = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if i&64 == 0 {
		d = c
		goto d
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		b = f
		goto a
	}
	d = f
d:
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l != k+5569 {
		b = d
		goto a
	}
	n = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = o
a:
	p = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	if 7 < e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q != 16 {
		goto c
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(g+994852+e<<2+812))) = l0
	return
b:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto b
}
