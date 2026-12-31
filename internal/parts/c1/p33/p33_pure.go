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
	Fn780(m, ot+66059, aZ, ot+2244)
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
	o6 = m.Env.PyErr_Format(m, o5, gk+55781, b+144)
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
	oY = m.Env.PyErr_Format(m, oX, oV+107006, b+112)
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
	o1 = m.Env.PyErr_Format(m, o0, f8+55781, b+128)
	a = m.M
	V = dM
	W = aH
	goto d
d1:
	f9 = 107542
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
	gl = 107542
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
	Fn780(m, d6+66059, dS, d6+2244)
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
	Fn780(m, lx+66059, by, lx+2244)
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
	qT = m.Env.PyErr_Format(m, qS, jl+55781, b+80)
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
	qL = m.Env.PyErr_Format(m, qK, qI+107006, b+48)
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
	qO = m.Env.PyErr_Format(m, qN, ja+55781, b+64)
	a = m.M
	L = d
	N = aN
	O = e
	goto e
fu:
	jb = 107542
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
	jm = 107542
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
	tl = m.Env.PyErr_Format(m, tk, m8+55781, b+32)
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
	sK = m.Env.PyErr_Format(m, sJ, sH+107006, b)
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
	sN = m.Env.PyErr_Format(m, sM, l3+55781, b+16)
	a = m.M
	P = eV
	Q = aV
	goto c
gL:
	l4 = 107542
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
	m9 = 107542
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
	tZ = m.Env.PyErr_Format(m, tY, tW+71878, b+96)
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
func Fn2311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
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
	s3 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[25])))
	ga = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[26])))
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
	iC = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[27])))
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
	yY = m.Env.PyErr_Format(m, yX, qD+55781, b+80)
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
	yU = m.Env.PyErr_Format(m, yT, pL+55781, b+32)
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
	iG = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[28])))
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
	tg = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[25])))
	gb = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[26])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[29])))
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
	iQ = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[30])))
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
	tt = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[25])))
	gc = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[26])))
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
	iW = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[31])))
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
	i0 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[32])))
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
	tG = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[25])))
	ge = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[26])))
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
	i6 = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[33])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[34])))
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
	j2 = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[35])))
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
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[36])))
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
	ux = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[25])))
	gu = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[37])))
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
	t1 = m.Env.PyErr_Format(m, t0, tY+107006, b+48)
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
	t4 = m.Env.PyErr_Format(m, t3, jo+55781, b+64)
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
	jp = 107542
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
	uZ = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[25])))
	gD = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[38])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[35])))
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
	kx = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[39])))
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
	kE = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[35])))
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
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[40])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[35])))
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
	vn = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[25])))
	gN = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[26])))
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
	lC = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[31])))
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
	ma = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[35])))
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
	wM = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[25])))
	g0 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[41])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[42])))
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
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[43])))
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
	wE = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[43])))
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
	w7 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[25])))
	ha = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[44])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[45])))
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
	w0 = m.Env.PyErr_Format(m, wZ, wX+107006, b)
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
	w3 = m.Env.PyErr_Format(m, w2, mS+55781, b+16)
	a = m.M
	fr = mR
	fs = g5
	goto n
fd:
	mT = 107542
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
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[46])))
	xh = m.Env.PyDict_SetItem(m, s, xg, aa)
	a = m.M
	if xh < hd {
		ht = de
		hu = hd
		goto R
	}
	xi = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[47])))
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
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[48])))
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
	nE = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[35])))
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
	xu = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[40])))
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
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[49])))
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
	xF = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[50])))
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
	n0 = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[51])))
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
	n9 = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[51])))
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
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[51])))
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
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[52])))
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
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[53])))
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
	or = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[25])))
	if oq == 0 {
		goto fO
	}
	yd = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[54])))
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
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[55])))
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
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[56])))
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
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[56])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[57])))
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
	yt = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[25])))
	hm = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[54])))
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
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[53])))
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
	pM = 107542
	goto cF
cB:
	qE = 107542
	goto cC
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
	rv = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[58])))
	fo = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[59])))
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
	wE = m.Env.PyErr_Format(m, wD, wB+55781, b+32)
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
	hh = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[58])))
	if hd == 0 {
		goto cy
	}
	rB = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[61])))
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
	hl = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[62])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[60])))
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
	hp = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[63])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[64])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[58])))
	if hN == 0 {
		goto cQ
	}
	rX = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[61])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[65])))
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
	kO = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[66])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[67])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[68])))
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
	fy = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[69])))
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
	io = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[70])))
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
	hZ = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[63])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[64])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[58])))
	if iu == 0 {
		goto c1
	}
	sn = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[69])))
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
	iB = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[70])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[63])))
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
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[71])))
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
	iR = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[72])))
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
	sT = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[58])))
	fH = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[67])))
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
	i5 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[63])))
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
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[71])))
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
	je = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[68])))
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
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[69])))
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
	jh = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[66])))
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
	jj = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[63])))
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
	jm = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[73])))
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
	jv = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[73])))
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
	jA = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[63])))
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
	jC = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[74])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[75])))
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
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[61])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[76])))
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
	ko = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[77])))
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
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[69])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[77])))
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
	kB = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[63])))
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
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[71])))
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
	kK = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[68])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[78])))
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
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[61])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[76])))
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
	ls = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[79])))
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
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[80])))
	am = Fn6228(m, um)
	a = m.M
	if am == 0 {
		goto ao
	}
	un = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[80])))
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
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[69])))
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
	lM = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[63])))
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
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[71])))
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
	uz = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uz
	lW = 0
	uA = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[82])))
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
	lZ = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[83])))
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
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[84])))
	G = Fn6228(m, uG)
	a = m.M
	if G == 0 {
		goto ap
	}
	uH = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[83])))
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
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[85])))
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
	mQ = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[86])))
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
	uW = m.Env.PyErr_Format(m, uV, uT+107006, b)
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
	uZ = m.Env.PyErr_Format(m, uY, mv+55781, b+16)
	a = m.M
	cT = gb
	cU = mu
	cV = c
	cW = d
	goto k
fn:
	mw = 107542
	goto fo
fi:
	u2 = m.G1
	bJ = m.T0[ej].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bJ == 0 {
		gK = u2 + 107542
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
	mW = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[87])))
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
	m2 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[88])))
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
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[61])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[76])))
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
	no = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[89])))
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
	nv = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[63])))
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
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[69])))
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
	nx = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[90])))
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
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[69])))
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
	oB = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[91])))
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
	nJ = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[92])))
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
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[69])))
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
	nN = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[79])))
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
	nR = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[63])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[90])))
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
	nY = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[91])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[93])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[94])))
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
	oD = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[89])))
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
	oI = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[95])))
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
	oL = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[66])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[96])))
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
	ww = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[61])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[76])))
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
	p6 = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[66])))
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
	p8 = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[97])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[98])))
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
	wU = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[58])))
	g1 = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[61])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[76])))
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
func Fn9151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bC, ji, b, c, bD, dC, jj, jk, jl, dD, jm, S, jn, dE, jo, jp int32
	var jq, jr, js, bE, bF, dF, dG, dH, dI, dJ, dK, dL, dM, jt, k, bG int32
	var dN, dO, bi, cw, dP, dQ, cx, T, cy, dR, ju, jv, jw, jx, dS, dT int32
	var aF, jy, dU, dV, jz, jA, dW, e, dX, jB, dY, dZ, d0, aG, d1, d2 int32
	var d3, bH, jC, aH, d4, jD, bI, bJ, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, bK, bL, ee, ef, cz, eg, eh, ei, ej, ek, cA, bj, jE, cB, aI int32
	var jF, el, cC, em, cD, en, jG, aa, s, t, eo, bM, ep, jH, jI, jJ int32
	var eq, jK, U, jL, jM, bN, bO, er, es, et, eu, ev, ew, ex, ey, d int32
	var bP, ez, eA, aT, cE, eB, eC, jN, eD, jO, jP, eE, eF, bQ, eG, jQ int32
	var cF, bk, eH, jR, cG, bl, eI, jS, eJ, bR, eK, eL, bm, jT, jU, jV int32
	var jW, cH, eM, eN, eO, jX, jY, jZ, bS, eP, bn, eQ, bo, eR, bT, eS int32
	var eT, v, j0, j1, bp, ab, j2, bq, j3, br, j4, bs, j5, j6, eU, eV int32
	var i, j, u, g, bt, j7, j8, cI, j9, ka, eW, eX, kb, kc, kd, ke int32
	var D, bU, cJ, kf, kg, eY, eZ, kh, ki, kj, e0, kk, kl, cK, km, kn int32
	var e1, e2, ko, kp, kq, cL, kr, ks, e3, V, e4, kt, ku, kv, e5, kw int32
	var kx, aU, cM, e6, e7, e8, ky, kz, kA, kB, kC, kD, kE, kF, W, e9 int32
	var kG, kH, kI, kJ, fa, kK, kL, aV, cN, fb, fc, fd, kM, kN, kO, kP int32
	var kQ, kR, kS, kT, kU, kV, cO, cP, fe, ff, fg, fh, kW, fi, fj, kX int32
	var aW, aX, ac, aJ, kY, cQ, bV, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var kZ, ft, k0, fu, k1, k2, k3, fv, k4, k5, k6, k7, aY, fw, fx, k8 int32
	var ad, fy, bu, k9, fz, O, fA, aK, cR, bW, fB, fC, fD, fE, bX, fF int32
	var fG, fH, fI, fJ, fK, la, fL, lb, fM, lc, ld, le, fN, lf, lg, lh int32
	var li, aZ, fO, fP, cS, fQ, fR, fS, bY, bZ, fT, fU, lj, lk, ll, lm int32
	var ln, fV, fW, fX, fY, fZ, f0, f1, f2, cT, ae, af, ag, bv, l, n int32
	var o, p, q, F, r, w, b0, f3, f4, f5, f6, f7, b1, f8, f9, b2 int32
	var ga, gb, gc, a0, a1, a2, a3, lo, gd, lp, lq, lr, ge, ls, lt, lu int32
	var lv, G, gf, gg, gh, gi, lw, lx, ly, lz, lA, cU, gj, gk, lB, cV int32
	var gl, b3, gm, gn, gp, gq, bw, b4, gr, gs, gt, gu, gv, gw, gx, gy int32
	var gz, gA, gB, b5, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, f, x, y, h, z, A, lC, gQ, lD, lE, lF, aL, cW, cX int32
	var cY, lG, gR, lH, lI, cZ, lJ, lK, lL, lM, gS, c0, E, gT, gU, gV int32
	var gW, gX, c1, gY, lN, lO, lP, lQ, gZ, g0, aM, lR, g1, g2, lS, lT int32
	var g3, B, g4, lU, g5, g6, g7, aN, g8, g9, ha, b6, lV, hb, aO, lW int32
	var b7, b8, hc, hd, he, hf, hg, hh, hi, hj, hk, bx, b9, hl, hm, c2 int32
	var hn, ho, hp, hq, hr, ca, lX, c3, aP, lY, hs, c4, ht, c5, hu, lZ int32
	var aQ, aR, aS, c6, hv, l3, l4, l5, l6, l7, l8, l9, hw, hx, hy, a4 int32
	var hz, ma, mb, mc, md, me, mf, mg, hA, hB, mh, mi, c7, c8, hC, hD int32
	var cb, cc, hE, hF, a5, hG, mj, mk, ml, hH, mm, C, hI, mn, mo, by int32
	var mp, mq, mr, c9, ms, mt, mu, P, mv, mw, ah, da, hJ, mx, my, mz int32
	var mA, cd, mB, mC, mD, mE, db, hK, mF, mG, mH, mI, mJ, mK, mL, ce int32
	var mM, dc, hL, mN, mO, mP, mQ, mR, mS, mT, hM, mU, hN, hO, hP, hQ int32
	var mV, mW, mX, mY, X, hR, mZ, hS, m0, m1, m2, H, dd, hT, hU, de int32
	var hV, m3, m4, df, hW, hX, m5, dg, hY, m6, hZ, cf, bz, m7, m8, h0 int32
	var h1, m9, na, nb, cg, nc, nd, dh, h2, ne, nf, ng, nh, ni, nj, nk int32
	var h3, nl, h4, ch, h5, nm, nn, no, h6, np, Y, nq, nr, a6, a7, h7 int32
	var h8, di, dj, h9, ia, ci, cj, ck, cl, ib, ai, ns, dk, ic, id, cm int32
	var dl, ie, ig, ih, ii, nt, nu, nv, dm, ij, ik, nw, bA, dn, do, dp int32
	var dq, dr, il, im, in, io, ip, iq, nx, ny, cn, ir, is, it, iu, iv int32
	var aj, ak, al, iw, ix, ds, co, cp, iy, cq, cr, cs, dt, I, J, K int32
	var L, Q, N, R, du, nz, nA, iz, dv, dw, dx, bB, Z, iA, iB, iC int32
	var iD, nB, nC, nD, nE, nF, dy, iE, iF, nG, dz, dA, iG, iH, iI, iJ int32
	var iK, iL, am, an, ao, ap, aq, ar, as, at, iM, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, ct, iN, iO, cu, iP, iQ, cv, iR, iS, iT int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, dB, iU, iV, iW, iX, iY int32
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var nH, nI, je, jf, nJ, nK, jg, jh int64
	var nL, nM float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jl, jq, jw, jJ, jW, jZ, kd, kj, kq, kv, kI, ln, lF, lP, l5, mc
	_, _, _, _, _, _, _, _, _ = ml, mH, mP, mX, m2, nb, ng, no, nv
	bC = 0
	ji = m.G0
	b = ji - 432
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bC
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bD != 0 {
		goto bd
	}
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dC + 3895
	jj = m.G17
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, dC+67918, b)
	a = m.M
	cx = bC
ao:
	T = 0
	au = T
	av = T
	aw = T
	ax = cx
	ay = T
	az = T
	aA = T
	aB = T
	aC = 654
	aD = T
	aE = T
f:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if ct == 0 {
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iN {
		goto p
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iO
	if iO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
p:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if cu == 0 {
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iP {
		goto q
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iQ
	if iQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
q:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if cv == 0 {
		goto r
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iR {
		goto r
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iS
	if iS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
r:
	iT = m.G1
	Fn8894(m, iT+41831, aC, iT+1770)
	a = m.M
	a8 = au
	a9 = av
	ba = aw
	bb = ax
	bc = ay
	bd = az
	be = aA
	bf = aB
	bg = aD
	bh = aE
	dB = 0
ap:
	if bc == 0 {
		goto s
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iU {
		goto s
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iV
	if iV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
s:
	if a8 == 0 {
		goto t
	}
	iW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iW {
		goto t
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iX
	if iX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
t:
	if be == 0 {
		goto u
	}
	iY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iY {
		goto u
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iZ
	if iZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
u:
	if bf == 0 {
		goto v
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < i0 {
		goto v
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = i1
	if i1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
v:
	if bh == 0 {
		goto w
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < i2 {
		goto w
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = i3
	if i3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
w:
	if bd == 0 {
		goto x
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < i4 {
		goto x
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = i5
	if i5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
x:
	if bg == 0 {
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < i6 {
		goto y
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = i7
	if i7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	if ba == 0 {
		goto z
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < i8 {
		goto z
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = i9
	if i9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	if a9 == 0 {
		goto A
	}
	ja = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ja {
		goto A
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jb
	if jb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	if bb == 0 {
		goto B
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jc {
		goto B
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jd
	if jd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
B:
	m.G0 = b + 432
	return dB
be:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cy != 0 {
		goto bf
	}
	dR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dR + 55425
	ju = m.G17
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, dR+67918, b+32)
	a = m.M
	aW = bi
	aX = 656
i:
	ac = 0
	au = ac
	av = ac
	aw = ac
	ax = aW
	ay = k
	az = ac
	aA = ac
	aB = ac
	aC = aX
	aD = ac
	aE = ac
	goto f
bd:
	dD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dD {
		S = bD
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dD + 1
	jm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	S = jm
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = S
	jn = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if jn == 0 {
		dE = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = dE + 77849
		jo = m.G17
		jp = *(*int32)(unsafe.Add(a, uint32(jo)))
		jq = m.Env.PyErr_Format(m, jp, dE+67918, b+16)
		a = m.M
		cx = 0
		goto ao
	}
	jr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	js = m.G32
	if jr == js {
		goto bh
	}
	dJ = S
	dK = 0
	dL = b + 400 | 4
	dM = -2147483645
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dK
	jt = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = jt
	k = Fn8882(m, dJ, dL, dM)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if bG == 0 {
		goto C
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = dO
	if dO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bi
	cw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	dP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	if k != 0 {
		goto be
	}
	cx = bi
	goto ao
bh:
	bE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dF {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dF + 1
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dG {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dG + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bF
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ar:
	dJ = bF
	dK = bE
	dL = b + 400
	dM = 4
	goto bi
c:
	iM = 0
	au = am
	av = iM
	aw = iM
	ax = an
	ay = k
	az = at
	aA = ao
	aB = ap
	aC = aq
	aD = ar
	aE = as
	goto f
g:
	lC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if lC != 0 {
		goto bl
	}
	gQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gQ + 48552
	lD = m.G17
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = m.Env.PyErr_Format(m, lE, gQ+67918, b+48)
	a = m.M
	am = f
	an = 0
	ao = x
	ap = y
	aq = 671
	ar = h
	as = z
	at = A
	goto c
as:
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	f = gJ
	x = gK
	y = gL
	h = gM
	z = gN
	A = gP
	goto g
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if b0 == 0 {
		goto D
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < f3 {
		goto D
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = f4
	if f4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
D:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = f5
	if w == f5 {
		goto E
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f6 {
		goto E
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f7
	if f7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if b1 == 0 {
		goto F
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < f8 {
		goto F
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = f9
	if f9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if b2 == 0 {
		goto G
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ga {
		goto G
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gb
	if gb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
G:
	gc = m.G1
	Fn8894(m, gc+41831, F, gc+1770)
	a = m.M
	Fn9106(m, bj, b+420, b+428, b+424)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = a2
	a3 = m.Env.PyTuple_FromArray(m, b+400, int32(3))
	a = m.M
	if a3 == 0 {
		goto H
	}
	lo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(lo)+64))
	if gd != 0 {
		goto bm
	}
	lp = m.Env.PyObject_Call(m, e, a3, int32(0))
	a = m.M
	G = lp
at:
	gf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gf {
		goto au
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gg
	if gg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	gh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gh {
		goto av
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gi
	if gi != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
av:
	if G == 0 {
		goto H
	}
	lw = m.G26
	if G == lw {
		goto aw
	}
	lx = m.G14
	if G == lx {
		goto aw
	}
	ly = m.G5
	if G != ly {
		goto bn
	}
aw:
	lz = m.G26
	cU = base.B2i32(G == lz)
bo:
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto ax
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gk
	if gk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	if cU < 0 {
		goto H
	}
	if cU != 0 {
		goto bp
	}
	lB = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8903(m, lB, a0, a1, a2)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cV
H:
	gl = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	b3 = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = aa
	if b3 == 0 {
		goto I
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gm {
		goto I
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gn
	if gn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
I:
	if s == 0 {
		goto J
	}
	gp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gp {
		goto J
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gq
	if gq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bw = 0
	b4 = 656
	if t == bw {
		am = l
		an = bw
		ao = n
		ap = o
		aq = b4
		ar = p
		as = q
		at = r
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gr {
		am = l
		an = bw
		ao = n
		ap = o
		aq = b4
		ar = p
		as = q
		at = r
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gs
	if gs != 0 {
		am = l
		an = bw
		ao = n
		ap = o
		aq = b4
		ar = p
		as = q
		at = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	am = l
	an = bw
	ao = n
	ap = o
	aq = b4
	ar = p
	as = q
	at = r
	goto c
d:
	bv = 0
	l = ae
	n = af
	o = bv
	p = bv
	q = bv
	F = ag
	r = bv
	w = bv
	goto a
ay:
	cT = 0
	l = d
	n = f0
	o = f1
	p = cT
	q = cT
	F = eT
	r = cT
	w = f2
	goto a
az:
	fY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fY {
		goto aA
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fZ
	if fZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	f0 = 0
	f1 = 0
	f2 = fX
	goto ay
l:
	fT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fT {
		goto aB
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fU
	if fU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	lj = Fn9090(m)
	a = m.M
	if lj != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bY
	lk = m.G1
	ll = m.G34
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_Format(m, lm, lk+55781, b+384)
	a = m.M
bq:
	fV = 0
	if ab != 0 {
		fX = fV
		goto az
	}
	fW = 0
	f0 = fW
	f1 = fW
	f2 = fV
	goto ay
K:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cR
	if bW == 0 {
		goto L
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fB {
		goto L
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fC
	if fC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fD {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fD + 1
br:
	fE = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = aa
	if bX == 0 {
		goto M
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fF {
		goto M
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fG
	if fG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
M:
	if s == 0 {
		goto N
	}
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		goto N
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	if t == 0 {
		goto O
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fJ {
		goto O
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fK
	if fK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	la = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[99])))
	lb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(lb)+64))
	if fM != 0 {
		goto bs
	}
	lc = m.Env.PyObject_Call(m, e, fL, int32(0))
	a = m.M
	aZ = lc
aC:
	fO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fO {
		goto aD
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fP
	if fP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	if aZ != 0 {
		goto bt
	}
	cS = 0
	au = d
	av = cS
	aw = cS
	ax = cS
	ay = k
	az = g
	aA = i
	aB = j
	aC = 656
	aD = D
	aE = u
	goto f
aE:
	l = d
	n = i
	o = j
	p = D
	q = u
	F = 667
	r = g
	w = cL
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = aK
	if aK != 0 {
		cR = aK
		goto K
	}
	goto aE
P:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cQ
	if bV == 0 {
		goto Q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fk {
		goto Q
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fl
	if fl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Q:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fm
	if s == fm {
		goto R
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fn {
		goto R
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fo
	if fo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if aa == 0 {
		goto S
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fp {
		goto S
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fq
	if fq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	if t == 0 {
		goto T
	}
	fr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fr {
		goto T
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fs
	if fs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	kZ = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[99])))
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(k0)+64))
	if fu != 0 {
		goto bu
	}
	k1 = m.Env.PyObject_Call(m, e, ft, int32(0))
	a = m.M
	aY = k1
aF:
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fw {
		goto aG
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fx
	if fx != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	k8 = m.G5
	if aY != 0 {
		goto bv
	}
	ad = 0
	au = k8
	av = ad
	aw = ad
	ax = ad
	ay = k
	az = ad
	aA = ad
	aB = ad
	aC = 656
	aD = ad
	aE = ad
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = aJ
	kY = m.G5
	if aJ != 0 {
		cQ = aJ
		goto P
	}
	ae = kY
	af = aT
	ag = 669
	goto d
bf:
	jx = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[100])))
	aF = m.Env.X_PyType_Lookup(m, dS, dT)
	a = m.M
	if aF == 0 {
		goto bw
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(jy)+136))
	if dU != 0 {
		goto bx
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dV {
		e = aF
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dV + 1
	e = aF
aH:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dX
	jB = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[101])))
	aG = m.Env.X_PyType_Lookup(m, dZ, d0)
	a = m.M
	if aG == dX {
		goto by
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+136))
	if d2 != 0 {
		goto bz
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = d3 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aG
	aH = aG
	d4 = d1
bB:
	jD = m.G32
	if d4 == jD {
		goto bC
	}
	d9 = aH
	ea = 0
	eb = b + 404
	ec = -2147483648
bD:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ea
	bK = Fn8882(m, d9, eb, ec)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if bL == ed {
		goto U
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ee {
		goto U
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ef
	if ef != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+428))
	eg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eg {
		goto aI
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = eh
	if eh != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aI:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ei
	if bK == ei {
		goto V
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ej {
		goto aJ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ek
	if ek != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aJ:
	cA = b + 404
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	cB = jE
bE:
	aI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if aI == 0 {
		goto bF
	}
	jF = m.G5
	if aI != jF {
		goto bG
	}
bF:
	el = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if el != 0 {
		cB = el
		goto bE
	}
	cC = 0
	aa = cC
	s = cC
	t = cC
bH:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eo
	bM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bM != 0 {
		goto bI
	}
	ep = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ep + 13400
	jH = m.G17
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_Format(m, jI, ep+67918, b+256)
	a = m.M
	ae = eo
	af = 0
	ag = 657
	goto d
bx:
	dW = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, aF, cy, dS)
	a = m.M
	if dW != 0 {
		e = dW
		goto aH
	}
	aW = bi
	aX = 656
	goto i
bw:
	jz = m.G4
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	m.Env.PyErr_SetObject(m, jA, dT)
	a = m.M
	aW = bi
	aX = 656
	goto i
bJ:
	fi = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if fc != 0 {
		goto bK
	}
	fj = fi
bL:
	kX = m.Env.PyLong_FromLong(m, fj+1)
	a = m.M
	aJ = kX
	goto k
bM:
	fg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if e7 != 0 {
		goto bN
	}
	fh = fg
bO:
	kW = m.Env.PyLong_FromLong(m, fh+1)
	a = m.M
	aK = kW
	goto j
V:
	cO = 0
	cP = 656
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fe {
		aW = cO
		aX = cP
		goto i
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ff
	if ff != 0 {
		aW = cO
		aX = cP
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aW = cO
	aX = cP
	goto i
by:
	kU = m.G4
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	m.Env.PyErr_SetObject(m, kV, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	goto V
bz:
	bH = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, aG, dY, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bH
	if bH == 0 {
		goto V
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aH = bH
	d4 = jC
	goto bB
bC:
	bI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d5 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = d5 + 1
bP:
	d6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d6 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d6 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bJ
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d7 {
		goto aK
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d8
	if d8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aK:
	d9 = bJ
	ea = bI
	eb = b + 400
	ec = 1
	goto bD
bG:
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = em + 1
bR:
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	en = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < en {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = en + 1
bS:
	jG = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	aa = aI
	s = cD
	t = jG
	goto bH
bI:
	eq = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eq {
		U = bM
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eq + 1
	jK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	U = jK
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = U
	jL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jM = m.G32
	if jL == jM {
		goto bU
	}
	ev = 0
	ew = U
	ex = cA
	ey = -2147483647
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ev
	d = Fn8882(m, ew, ex, ey)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if bP == 0 {
		goto W
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ez {
		goto W
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = eA
	if eA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
W:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aT
	cE = *(*int32)(unsafe.Add(a, uint32(b)+424))
	eB = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < eB {
		goto aL
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = eC
	if eC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	if d != 0 {
		goto bW
	}
	ae = 0
	af = aT
	ag = 657
	goto d
bU:
	bN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(U)+8))
	er = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < er {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = er + 1
bX:
	es = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < es {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = es + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bO
	et = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < et {
		goto aM
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eu
	if eu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	ev = bN
	ew = bO
	ex = b + 400
	ey = 2
	goto bV
bW:
	jN = m.G5
	if d == jN {
		goto bZ
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jO = m.G13
	if eD == jO {
		goto b0
	}
	jP = m.G11
	if eD != jP {
		goto b1
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eE != 4 {
		bm = eE
		goto aN
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eG {
		cF = eF
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eG + 1
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cF = jQ
b2:
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eH {
		cG = cF
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eH + 1
	jR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cG = jR
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eI {
		eJ = cG
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eI + 1
	jS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eJ = jS
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bl
	bR = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eK {
		i = bQ
		j = bk
		u = bl
		g = bR
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eK + 1
	i = bQ
	j = bk
	u = bl
	g = bR
h:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bt
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j8 = Fn9152(m, i, j7, j)
	a = m.M
	if bt <= j8 {
		goto b5
	}
	l = d
	n = i
	o = j
	p = bt
	q = u
	F = 661
	r = g
	w = 0
	goto a
bZ:
	W = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if W != 0 {
		goto b6
	}
	e9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e9 + 25101
	kG = m.G17
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_Format(m, kH, e9+67918, b+272)
	a = m.M
	kJ = m.G5
	ae = kJ
	af = aT
	ag = 669
	goto d
b1:
	eT = 660
	v = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if v == 0 {
		ae = d
		af = aT
		ag = eT
		goto d
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(j1)+112))
	ab = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ab != 0 {
		goto b7
	}
	bY = j0 + 29282
	bZ = 0
	goto l
b8:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eP {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eP + 1
b9:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bn
	eQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eQ {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eQ + 1
ca:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bo
	eR = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eR {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = eR + 1
cb:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eS {
		i = bS
		j = bn
		u = bo
		g = bT
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eS + 1
	i = bS
	j = bn
	u = bo
	g = bT
	goto h
aN:
	if bm < 5 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 4
	jT = m.G1
	jU = m.G34
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, jT+107006, b+352)
	a = m.M
	ae = d
	af = aT
	ag = 660
	goto d
b0:
	eL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eL == 4 {
		goto b8
	}
	bm = eL
	goto aN
cc:
	cH = 0
	eM = 660
	if bm < cH {
		ae = d
		af = cH
		ag = eM
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bm
	eN = m.G1
	if bm == 1 {
		goto cd
	}
	eO = 29282
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eN + eO
	jX = m.G34
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_Format(m, jY, eN+55781, b+368)
	a = m.M
	ae = d
	af = cH
	ag = eM
	goto d
cd:
	eO = 107542
	goto ce
b7:
	j2 = m.G1
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bq == 0 {
		bY = j2 + 107542
		bZ = 1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bq
	j3 = m.G1
	br = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if br == 0 {
		bY = j3 + 29282
		bZ = 2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = br
	j4 = m.G1
	bs = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bs == 0 {
		bY = j4 + 29282
		bZ = 3
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bs
	j5 = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	j6 = Fn9088(m, j5, 4)
	a = m.M
	if j6 < 0 {
		fX = v
		goto az
	}
	eU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eU {
		i = ab
		j = bq
		u = br
		g = bs
		goto h
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eV
	if eV != 0 {
		i = ab
		j = bq
		u = br
		g = bs
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = ab
	j = bq
	u = br
	g = bs
	goto h
b5:
	cI = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ka = Fn9152(m, j, j9, i)
	a = m.M
	if !(cI <= ka) {
		l = d
		n = i
		o = j
		p = cI
		q = u
		F = 662
		r = g
		w = 0
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if eW != 0 {
		goto cf
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eX + 9151
	kb = m.G17
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, eX+67918, b+288)
	a = m.M
cg:
	l = d
	n = i
	o = j
	p = cI
	q = u
	F = 663
	r = g
	w = 0
	goto a
ch:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bU
	cJ = 664
	kf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kg = Fn9152(m, D, kf, d)
	a = m.M
	if bU <= kg {
		goto ci
	}
	l = d
	n = i
	o = j
	p = D
	q = u
	F = cJ
	r = g
	w = bU
	goto a
cf:
	ke = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = Fn9092(m, eW, ke, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = D
	if D != 0 {
		goto ch
	}
	goto cg
ci:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if eY == 0 {
		eZ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = eZ + 9151
		kh = m.G17
		ki = *(*int32)(unsafe.Add(a, uint32(kh)))
		kj = m.Env.PyErr_Format(m, ki, eZ+67918, b+304)
		a = m.M
		l = d
		n = i
		o = j
		p = D
		q = u
		F = cJ
		r = g
		w = bU
		goto a
	}
	e0 = 0
	kk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kl = Fn9152(m, eY, kk, d)
	a = m.M
	if !(e0 <= kl) {
		l = d
		n = i
		o = j
		p = D
		q = u
		F = cJ
		r = g
		w = e0
		goto a
	}
	cK = 0
	km = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kn = Fn9152(m, d, km, D)
	a = m.M
	if !(cK <= kn) {
		l = d
		n = i
		o = j
		p = D
		q = u
		F = 665
		r = g
		w = cK
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if e1 != 0 {
		goto cj
	}
	e2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = e2 + 9151
	ko = m.G17
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_Format(m, kp, e2+67918, b+320)
	a = m.M
	e3 = cK
ck:
	l = d
	n = i
	o = j
	p = D
	q = u
	F = 666
	r = g
	w = e3
	goto a
cl:
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if V != 0 {
		goto cm
	}
	e4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e4 + 17963
	kt = m.G17
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, e4+67918, b+336)
	a = m.M
	goto aE
cj:
	cL = 0
	kr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ks = Fn9152(m, d, kr, e1)
	a = m.M
	if cL <= ks {
		goto cl
	}
	e3 = cL
	goto ck
cm:
	e5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kw = m.G27
	kx = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[102])))
	if e5 != kw {
		goto cn
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if cM&1 == 0 {
		goto co
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e6 {
		cR = aU
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = e6 + 1
	cR = aU
	goto K
cn:
	kD = m.G25
	if e5 != kD {
		goto cp
	}
	nL = *(*float64)(unsafe.Add(a, uint32(V)+8))
	kE = m.Env.PyFloat_FromDouble(m, base.F64_add(nL, float64(1)))
	a = m.M
	aK = kE
	goto j
co:
	e7 = cM & 2
	e8 = int32(uint32(cM) >> 3)
	if e8 == 1 {
		goto bM
	}
	if e8 != 2 {
		goto cq
	}
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(V)+16)))
	nI = int64(*(*uint32)(unsafe.Add(a, uint32(V)+12)))
	je = nH<<30 | nI
	if e7 != 0 {
		goto cr
	}
	jf = je
cs:
	ky = m.Env.PyLong_FromLongLong(m, jf+1)
	a = m.M
	aK = ky
	goto j
cq:
	kz = m.G27
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+48))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, V, aU)
	a = m.M
	aK = kC
	goto j
cr:
	jf = 0 - je
	goto cs
cp:
	kF = m.Env.PyNumber_InPlaceAdd(m, V, aU)
	a = m.M
	aK = kF
	goto j
b6:
	fa = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kK = m.G27
	kL = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[102])))
	if fa != kK {
		goto ct
	}
	cN = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if cN&1 == 0 {
		goto cu
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fb {
		cQ = aV
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fb + 1
	cQ = aV
	goto P
ct:
	kR = m.G25
	if fa != kR {
		goto cv
	}
	nM = *(*float64)(unsafe.Add(a, uint32(W)+8))
	kS = m.Env.PyFloat_FromDouble(m, base.F64_add(nM, float64(1)))
	a = m.M
	aJ = kS
	goto k
cu:
	fc = cN & 2
	fd = int32(uint32(cN) >> 3)
	if fd == 1 {
		goto bJ
	}
	if fd != 2 {
		goto cw
	}
	nJ = int64(*(*uint32)(unsafe.Add(a, uint32(W)+16)))
	nK = int64(*(*uint32)(unsafe.Add(a, uint32(W)+12)))
	jg = nJ<<30 | nK
	if fc != 0 {
		goto cx
	}
	jh = jg
cy:
	kM = m.Env.PyLong_FromLongLong(m, jh+1)
	a = m.M
	aJ = kM
	goto k
cw:
	kN = m.G27
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+48))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, W, aV)
	a = m.M
	aJ = kQ
	goto k
cx:
	jh = 0 - jg
	goto cy
cv:
	kT = m.Env.PyNumber_InPlaceAdd(m, W, aV)
	a = m.M
	aJ = kT
	goto k
bN:
	fh = 0 - fg
	goto bO
bK:
	fj = 0 - fi
	goto bL
bu:
	k2 = m.G1
	k3 = m.Env.Py_EnterRecursiveCall(m, k2+14230)
	a = m.M
	if k3 != 0 {
		goto aO
	}
	fv = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, e, ft, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fv != 0 {
		aY = fv
		goto aF
	}
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 != 0 {
		goto aO
	}
	k5 = m.G1
	k6 = m.G24
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	m.Env.PyErr_SetString(m, k7, k5+53211)
	a = m.M
aO:
	aY = 0
	goto aF
bv:
	fy = *(*int32)(unsafe.Add(a, uint32(aY)))
	bu = 0
	k9 = m.G5
	if 1073741823 < fy {
		f = k9
		x = bu
		y = bu
		h = bu
		z = bu
		A = bu
		goto g
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fz
	O = 0
	fA = m.G5
	if fz != 0 {
		f = fA
		x = O
		y = O
		h = O
		z = O
		A = O
		goto g
	}
	gJ = fA
	gK = O
	gL = O
	gM = O
	gN = O
	gO = aY
	gP = O
	goto as
bs:
	ld = m.G1
	le = m.Env.Py_EnterRecursiveCall(m, ld+14230)
	a = m.M
	if le != 0 {
		goto aP
	}
	fN = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, e, fL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fN != 0 {
		aZ = fN
		goto aC
	}
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf != 0 {
		goto aP
	}
	lg = m.G1
	lh = m.G24
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	m.Env.PyErr_SetString(m, li, lg+53211)
	a = m.M
aP:
	aZ = 0
	goto aC
bt:
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto aQ
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aQ:
	fS = 0
	a8 = d
	a9 = fS
	ba = fS
	bb = 0
	bc = k
	bd = g
	be = i
	bf = j
	bg = D
	bh = u
	dB = g
	goto ap
bp:
	if a0 == 0 {
		goto X
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gt {
		goto X
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gu
	if gu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
X:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gv
	if a1 == gv {
		goto Y
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gw {
		goto Y
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gx
	if gx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gy
	if a2 == gy {
		goto Z
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gz {
		goto Z
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gA
	if gA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Z:
	gB = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	b5 = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = aa
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gC
	if b5 == gC {
		goto aa
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gD {
		goto aa
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gE
	if gE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aa:
	if s == 0 {
		goto ab
	}
	gF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gF {
		goto ab
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gG
	if gG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	if t == 0 {
		f = l
		x = n
		y = o
		h = p
		z = q
		A = r
		goto g
	}
	gH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gH {
		f = l
		x = n
		y = o
		h = p
		z = q
		A = r
		goto g
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gI
	if gI != 0 {
		f = l
		x = n
		y = o
		h = p
		z = q
		A = r
		goto g
	}
	gJ = l
	gK = n
	gL = o
	gM = p
	gN = q
	gO = t
	gP = r
	goto as
bm:
	lq = m.G1
	lr = m.Env.Py_EnterRecursiveCall(m, lq+14230)
	a = m.M
	if lr != 0 {
		goto aR
	}
	ge = m.T0[gd].(func(*base.Module, int32, int32, int32) int32)(m, e, a3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ge != 0 {
		G = ge
		goto at
	}
	ls = m.Env.PyErr_Occurred(m)
	a = m.M
	if ls != 0 {
		goto aR
	}
	lt = m.G1
	lu = m.G24
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	m.Env.PyErr_SetString(m, lv, lt+53211)
	a = m.M
aR:
	G = 0
	goto at
bn:
	lA = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cU = lA
	goto bo
bl:
	aL = m.Env.PyDict_Copy(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = aL
	cW = 0
	cX = 671
	if aL == cW {
		am = f
		an = cW
		ao = x
		ap = y
		aq = cX
		ar = h
		as = z
		at = A
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+76))
	lG = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(lG)+64))
	if gR == 0 {
		goto cz
	}
	lH = m.G1
	lI = m.Env.Py_EnterRecursiveCall(m, lH+14230)
	a = m.M
	if lI != 0 {
		goto ac
	}
	cZ = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, cY, l1, aL)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cZ == 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cZ
	E = cZ
cB:
	gT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gT {
		goto aS
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gU
	if gU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aS:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gV
	if A == gV {
		goto ad
	}
	gW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gW {
		goto ad
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gX
	if gX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if c1 != 0 {
		goto cC
	}
	gY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gY + 55425
	lN = m.G17
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_Format(m, lO, gY+67918, b+64)
	a = m.M
aT:
	cb = 0
	cc = 673
ae:
	hE = 0
	au = f
	av = hE
	aw = hE
	ax = cb
	ay = k
	az = E
	aA = x
	aB = y
	aC = cc
	aD = h
	aE = z
	goto f
cz:
	c0 = m.Env.PyObject_Call(m, cY, l1, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c0
	if c0 == 0 {
		am = f
		an = cW
		ao = x
		ap = y
		aq = cX
		ar = h
		as = z
		at = A
		goto c
	}
	E = c0
	goto cB
ac:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gS
	am = f
	an = gS
	ao = x
	ap = y
	aq = cX
	ar = h
	as = z
	at = A
	goto c
cA:
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ != 0 {
		goto ac
	}
	lK = m.G1
	lL = m.G24
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	m.Env.PyErr_SetString(m, lM, lK+53211)
	a = m.M
	goto ac
aU:
	iL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iL {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iL + 1
cD:
	a8 = iG
	a9 = iH
	ba = iI
	bb = iJ
	bc = k
	bd = E
	be = x
	bf = y
	bg = iK
	bh = z
	dB = E
	goto ap
b:
	du = 0
	Fn8853(m, du)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn8853(m, nz)
	a = m.M
	Fn8853(m, du)
	a = m.M
	Fn8853(m, Q)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(b)+424))
	Fn8853(m, nA)
	a = m.M
	iz = m.G1
	Fn8894(m, iz+41831, R, iz+1770)
	a = m.M
	Fn9106(m, ca, b+424, b+428, b+420)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dx
	bB = m.Env.PyTuple_FromArray(m, b+400, int32(3))
	a = m.M
	if bB == du {
		goto af
	}
	Z = Fn8891(m, B, bB, 0)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iA {
		goto aV
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iB
	if iB != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aV:
	iC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iC {
		goto aW
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iD
	if iD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aW:
	if Z == 0 {
		goto af
	}
	nB = m.G26
	if Z == nB {
		goto aX
	}
	nC = m.G14
	if Z == nC {
		goto aX
	}
	nD = m.G5
	if Z != nD {
		goto cE
	}
aX:
	nE = m.G26
	dy = base.B2i32(Z == nE)
cF:
	iE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iE {
		goto aY
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iF
	if iF != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aY:
	if dy < 0 {
		goto af
	}
	if dy != 0 {
		goto cG
	}
	nG = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8903(m, nG, dv, dw, dx)
	a = m.M
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dz
af:
	Fn8885(m, ca, aR, aQ, aS)
	a = m.M
	au = I
	av = J
	aw = K
	ax = L
	ay = k
	az = E
	aA = x
	aB = y
	aC = 673
	aD = N
	aE = z
	goto f
m:
	dt = 0
	I = f
	J = dt
	K = dt
	L = dt
	Q = cr
	N = h
	R = cs
	goto b
n:
	cr = 0
	cs = cq
	goto m
o:
	iy = 0
	I = f
	J = iy
	K = C
	L = iy
	Q = co
	N = h
	R = cp
	goto b
ag:
	I = f
	J = P
	K = C
	L = ah
	Q = ds
	N = h
	R = 699
	goto b
aZ:
	I = f
	J = P
	K = C
	L = ah
	Q = ix
	N = h
	R = 704
	goto b
e:
	iw = 0
	I = H
	J = iw
	K = iw
	L = aj
	Q = ak
	N = X
	R = al
	goto b
a0:
	aj = 0
	ak = iv
	al = bz
	goto e
a1:
	if aR == 0 {
		goto ah
	}
	il = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < il {
		goto ah
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = im
	if im != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ah:
	if aQ == 0 {
		goto ai
	}
	in = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < in {
		goto ai
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = io
	if io != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ai:
	if aS == 0 {
		goto aj
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ip {
		goto aj
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iq
	if iq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aj:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[99])))
	cn = Fn8891(m, B, ny, 0)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ir {
		goto a2
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = is
	if is != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a2:
	if cn != 0 {
		goto cH
	}
	au = dr
	av = dn
	aw = do
	ax = dp
	ay = k
	az = E
	aA = x
	aB = y
	aC = 673
	aD = dq
	aE = z
	goto f
cI:
	if a5 != 0 {
		goto cJ
	}
	hQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hQ + 9151
	mV = m.G17
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, hQ+67918, b+112)
	a = m.M
	cq = 708
	goto n
a3:
	dn = hN
	do = hO
	dp = hP
	dq = h
	dr = f
	goto a1
a4:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if hF == 0 {
		goto cI
	}
	if a5 != 0 {
		goto cK
	}
	hG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hG + 9151
	mj = m.G17
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, hG+67918, b+208)
	a = m.M
	cq = 683
	goto n
ak:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = g4
	lU = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[101])))
	aN = m.Env.X_PyType_Lookup(m, g6, g7)
	a = m.M
	if aN == g4 {
		goto cL
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+136))
	if g9 != 0 {
		goto cM
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ha {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ha + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = aN
	hb = g8
	aO = aN
cO:
	lW = m.G32
	if hb == lW {
		goto cP
	}
	hg = -2147483648
	hh = aO
	hi = cA
	hj = 0
cQ:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hj
	bx = Fn8882(m, hh, hi, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bx
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if b9 == hk {
		goto al
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hl {
		goto al
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hm
	if hm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	hn = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hn {
		goto a5
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = ho
	if ho != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
a5:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hp
	if bx == hp {
		goto am
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hq {
		goto a6
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hr
	if hr != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	ca = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(ca)+92))
	c3 = lX
cR:
	aP = *(*int32)(unsafe.Add(a, uint32(c3)))
	if aP == 0 {
		goto cS
	}
	lY = m.G5
	if aP != lY {
		goto cT
	}
cS:
	hs = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if hs != 0 {
		c3 = hs
		goto cR
	}
	c4 = 0
	aQ = c4
	aR = c4
	aS = c4
cU:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if c6 != 0 {
		goto cV
	}
	hv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hv + 72355
	l3 = m.G17
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_Format(m, l4, hv+67918, b+80)
	a = m.M
cW:
	cq = 674
	goto n
cC:
	lQ = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[100])))
	aM = m.Env.X_PyType_Lookup(m, gZ, g0)
	a = m.M
	if aM == 0 {
		goto cX
	}
	lR = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(lR)+136))
	if g1 != 0 {
		goto cY
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g2 {
		B = aM
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = g2 + 1
	B = aM
	goto ak
cY:
	g3 = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, aM, c1, gZ)
	a = m.M
	if g3 != 0 {
		B = g3
		goto ak
	}
	goto aT
cX:
	lS = m.G4
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	m.Env.PyErr_SetObject(m, lT, g0)
	a = m.M
	goto aT
am:
	c7 = 0
	c8 = 673
	hC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hC {
		cb = c7
		cc = c8
		goto ae
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hD
	if hD != 0 {
		cb = c7
		cc = c8
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	cb = c7
	cc = c8
	goto ae
cL:
	mh = m.G4
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	m.Env.PyErr_SetObject(m, mi, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	goto am
cM:
	b6 = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, aN, g5, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b6
	if b6 == 0 {
		goto am
	}
	lV = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	hb = lV
	aO = b6
	goto cO
cP:
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hc {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = hc + 1
cZ:
	hd = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hd {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hd + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b8
	he = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < he {
		goto a7
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hf
	if hf != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a7:
	hg = 1
	hh = b8
	hi = b + 400
	hj = b7
	goto cQ
cT:
	ht = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ht {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ht + 1
c1:
	c5 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hu {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hu + 1
c2:
	lZ = m.Env.PyException_GetTraceback(m, aP)
	a = m.M
	aQ = aP
	aR = c5
	aS = lZ
	goto cU
c3:
	hw = 0
	hx = m.Env.PyDict_Contains(m, c6, k)
	a = m.M
	if hw <= hx {
		goto c4
	}
	cr = hw
	cs = 674
	goto m
cV:
	l6 = m.G5
	if c6 != l6 {
		goto c3
	}
	l7 = m.G1
	l8 = m.G16
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.Env.PyErr_SetString(m, l9, l7+71653)
	a = m.M
	goto cW
c4:
	if hx == 1 {
		hy = 0
		hN = hy
		hO = hy
		hP = 0
		goto a3
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a4 == 0 {
		hz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = hz + 53053
		ma = m.G17
		mb = *(*int32)(unsafe.Add(a, uint32(ma)))
		mc = m.Env.PyErr_Format(m, mb, hz+67918, b+96)
		a = m.M
		cq = 681
		goto n
	}
	md = m.G26
	if a4 == md {
		goto a8
	}
	me = m.G14
	if a4 == me {
		goto a8
	}
	mf = m.G5
	if a4 != mf {
		goto c5
	}
a8:
	mg = m.G26
	hF = base.B2i32(a4 == mg)
	goto a4
c5:
	hA = 0
	hB = m.Env.PyObject_IsTrue(m, a4)
	a = m.M
	if hA <= hB {
		hF = hB
		goto a4
	}
	cr = hA
	cs = 681
	goto m
cK:
	hH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hH {
		C = a5
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hH + 1
	mm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	C = mm
c6:
	hI = 0
	mn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mo = Fn9152(m, C, mn, k)
	a = m.M
	if !(hI <= mo) {
		co = hI
		cp = 684
		goto o
	}
	by = 0
	mp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mq = Fn9152(m, C, mp, E)
	a = m.M
	if !(by <= mq) {
		co = by
		cp = 685
		goto o
	}
	mr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c9 = Fn9092(m, C, mr, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c9
	if c9 == 0 {
		co = by
		cp = 693
		goto o
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c9
	Fn8853(m, ms)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = Fn9092(m, mt, mu, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = P
	if P == 0 {
		co = by
		cp = 694
		goto o
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = Fn9092(m, mv, mw, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ah
	if ah == 0 {
		I = f
		J = P
		K = C
		L = 0
		Q = by
		N = h
		R = 695
		goto b
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = da
	hJ = 696
	mx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	my = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mz = m.G5
	mA = Fn9152(m, mx, my, mz)
	a = m.M
	if mA < da {
		I = f
		J = P
		K = C
		L = ah
		Q = da
		N = h
		R = hJ
		goto b
	}
	cd = 0
	mB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mD = m.G5
	mE = Fn9152(m, mB, mC, mD)
	a = m.M
	if mE < cd {
		I = f
		J = P
		K = C
		L = ah
		Q = cd
		N = h
		R = hJ
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if db == 0 {
		hK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = hK + 72355
		mF = m.G17
		mG = *(*int32)(unsafe.Add(a, uint32(mF)))
		mH = m.Env.PyErr_Format(m, mG, hK+67918, b+224)
		a = m.M
		ds = cd
		goto ag
	}
	mI = m.G5
	if db == mI {
		mJ = m.G1
		mK = m.G16
		mL = *(*int32)(unsafe.Add(a, uint32(mK)))
		m.Env.PyErr_SetString(m, mL, mJ+71505)
		a = m.M
		ds = cd
		goto ag
	}
	ce = 0
	mM = m.Env.PyDict_DelItem(m, db, P)
	a = m.M
	if mM < ce {
		ds = ce
		goto ag
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dc == 0 {
		hL = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = hL + 72355
		mN = m.G17
		mO = *(*int32)(unsafe.Add(a, uint32(mN)))
		mP = m.Env.PyErr_Format(m, mO, hL+67918, b+240)
		a = m.M
		I = f
		J = P
		K = C
		L = ah
		Q = ce
		N = h
		R = 704
		goto b
	}
	mQ = m.G5
	if dc == mQ {
		mR = m.G1
		mS = m.G16
		mT = *(*int32)(unsafe.Add(a, uint32(mS)))
		m.Env.PyErr_SetString(m, mT, mR+71505)
		a = m.M
		ix = ce
		goto aZ
	}
	hM = 0
	mU = m.Env.PyDict_SetItem(m, dc, k, C)
	a = m.M
	if mU < hM {
		ix = hM
		goto aZ
	}
	hN = P
	hO = C
	hP = ah
	goto a3
cJ:
	mY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = Fn9092(m, a5, mY, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = X
	hR = 0
	if X == 0 {
		cr = hR
		cs = 708
		goto m
	}
	Fn8853(m, h)
	a = m.M
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if mZ != 0 {
		goto c7
	}
	hS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hS + 9151
	m0 = m.G17
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_Format(m, m1, hS+67918, b+128)
	a = m.M
c8:
	dd = 0
	I = f
	J = dd
	K = dd
	L = dd
	Q = hR
	N = X
	R = 709
	goto b
c9:
	hT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hT {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = hT + 1
da:
	hU = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(hU))) = X
	de = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hV = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hV {
		df = hU
		hW = de
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = hV + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	df = m3
	hW = m4
db:
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hX {
		dg = df
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hX + 1
	m5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dg = m5
dc:
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = k
	hY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hY {
		hZ = dg
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hY + 1
	m6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hZ = m6
dd:
	*(*int32)(unsafe.Add(a, uint32(hZ)+12)) = E
	Fn8853(m, f)
	a = m.M
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cf
	bz = 710
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m8 = Fn9152(m, X, m7, H)
	a = m.M
	if m8 < cf {
		iv = cf
		goto a0
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if h0 != 0 {
		goto de
	}
	h1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h1 + 9151
	m9 = m.G17
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_Format(m, na, h1+67918, b+144)
	a = m.M
	aj = 0
	ak = cf
	al = bz
	goto e
c7:
	H = m.Env.PyList_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = H
	if H != 0 {
		goto c9
	}
	goto c8
de:
	cg = 0
	nc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nd = Fn9152(m, h0, nc, H)
	a = m.M
	if nd < cg {
		iv = cg
		goto a0
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dh == 0 {
		h2 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = h2 + 72355
		ne = m.G17
		nf = *(*int32)(unsafe.Add(a, uint32(ne)))
		ng = m.Env.PyErr_Format(m, nf, h2+67918, b+160)
		a = m.M
		aj = 0
		ak = cg
		al = bz
		goto e
	}
	nh = m.G5
	if dh == nh {
		ni = m.G1
		nj = m.G16
		nk = *(*int32)(unsafe.Add(a, uint32(nj)))
		m.Env.PyErr_SetString(m, nk, ni+71505)
		a = m.M
		aj = 0
		ak = cg
		al = bz
		goto e
	}
	h3 = 0
	nl = m.Env.PyDict_SetItem(m, dh, k, H)
	a = m.M
	if nl < h3 {
		ie = h3
		ig = bz
		goto a9
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = h4
	ch = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ch != 0 {
		goto df
	}
	h5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h5 + 50807
	nm = m.G17
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, h5+67918, b+176)
	a = m.M
	aj = 0
	ak = h4
	al = 714
	goto e
dg:
	ih = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ih != 0 {
		goto dh
	}
	ii = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ii + 59704
	nt = m.G17
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_Format(m, nu, ii+67918, b+192)
	a = m.M
	aj = cm
	ak = ai
	al = dl
	goto e
a9:
	aj = ie
	ak = 0
	al = ig
	goto e
df:
	h6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < h6 {
		Y = ch
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = h6 + 1
	np = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Y = np
di:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = Y
	nq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	nr = m.G32
	if nq == nr {
		goto dj
	}
	ci = -2147483648
	cj = Y
	ck = 0
	cl = cA
an:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ck
	ai = Fn8882(m, cj, cl, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ai
	ns = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn8853(m, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ib
	dk = *(*int32)(unsafe.Add(a, uint32(b)+424))
	ic = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ic {
		goto ba
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = id
	if id != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ba:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cm
	dl = 714
	if ai != 0 {
		goto dg
	}
	ie = cm
	ig = dl
	goto a9
dj:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h7 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = h7 + 1
dk:
	h8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h8 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = h8 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = a7
	di = 1
	dj = b + 400
	h9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h9 {
		ci = di
		cj = a7
		ck = a6
		cl = dj
		goto an
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ia
	if ia != 0 {
		ci = di
		cj = a7
		ck = a6
		cl = dj
		goto an
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	ci = di
	cj = a7
	ck = a6
	cl = dj
	goto an
dh:
	dm = Fn9153(m, ai, ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dm
	if dm == 0 {
		aj = cm
		ak = ai
		al = dl
		goto e
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ij {
		goto bb
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ik
	if ik != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bb:
	nw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dm
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bA
	Fn8853(m, nw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bA
	dn = bA
	do = bA
	dp = bA
	dq = X
	dr = H
	goto a1
cH:
	it = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < it {
		goto bc
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iu
	if iu != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bc:
	iG = dr
	iH = dn
	iI = do
	iJ = dp
	iK = dq
	goto aU
cG:
	Fn8853(m, dv)
	a = m.M
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dA
	Fn8853(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dA
	Fn8853(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dA
	Fn8885(m, ca, aR, aQ, aS)
	a = m.M
	iG = I
	iH = J
	iI = K
	iJ = L
	iK = N
	goto aU
cE:
	nF = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	dy = nF
	goto cF
}
