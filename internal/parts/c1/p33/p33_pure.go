//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p32"
	"unsafe"
)

func Fn802(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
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
	Fn780(m, ot+19099, aN, ot+2244)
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
	gv = 29040
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gu + gv
	pb = m.G34
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = m.Env.PyErr_Format(m, pc, gu+55209, b+240)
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
	o5 = m.Env.PyErr_Format(m, o4, o2+106128, b+208)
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
	gh = 29040
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gg + gh
	o6 = m.G34
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = m.Env.PyErr_Format(m, o7, gg+55209, b+224)
	a = m.M
	bE = dM
	goto h
dx:
	gh = 106664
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
	gv = 106664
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
	Fn780(m, ht+19099, aA, ht+2244)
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
	qc = m.Env.PyErr_Format(m, qb, p9+106128, b+160)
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
	h4 = 29040
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h3 + h4
	qf = m.G34
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.Env.PyErr_Format(m, qg, h3+55209, b+176)
	a = m.M
	qi = m.G5
	bQ = h
	bR = eb
	bS = aC
	bT = qi
	goto u
eg:
	h4 = 106664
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
	rw = m.Env.PyErr_Format(m, rv, rt+106128, b+112)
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
	jU = 29040
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jT + jU
	rx = m.G34
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = m.Env.PyErr_Format(m, ry, jT+55209, b+128)
	a = m.M
	c4 = et
	goto D
e5:
	jU = 106664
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
	rM = m.Env.PyErr_Format(m, rL, rJ+10588, b+96)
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
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = kI + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = se
		sf = m.G16
		sg = *(*int32)(unsafe.Add(a, uint32(sf)))
		sh = m.Env.PyErr_Format(m, sg, kI+28805, b+80)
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
	lr = 29040
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lq + lr
	sm = m.G34
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_Format(m, sn, lq+55209, b+144)
	a = m.M
	eQ = aE
	eR = b2
	eS = eJ
	goto at
fr:
	lr = 106664
	goto fs
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lF
	lI = m.G1
	if aD != 0 {
		goto ft
	}
	lJ = 29040
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lI + lJ
	ss = m.G34
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.Env.PyErr_Format(m, st, lI+55209, b+192)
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
	lJ = 106664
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
	tY = m.Env.Py_EnterRecursiveCall(m, tX+14034)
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
	ud = m.Env.PyErr_Format(m, uc, ua+71107, b)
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
	mV = 29040
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mU + mV
	ta = m.G34
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_Format(m, tb, mU+55209, b+64)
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
	s4 = m.Env.PyErr_Format(m, s3, s1+106128, b+32)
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
	mI = 29040
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mH + mI
	s5 = m.G34
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_Format(m, s6, mH+55209, b+48)
	a = m.M
	X = e2
	Y = aK
	goto b
gj:
	mI = 106664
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
	mV = 106664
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = no + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = tz
		tA = m.G16
		tB = *(*int32)(unsafe.Add(a, uint32(tA)))
		tC = m.Env.PyErr_Format(m, tB, no+28805, b+16)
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
	m.Env.PyErr_SetString(m, t2, t0+52899)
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
func Fn2739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, jw, b, dj, cc, cd, dk, ce, dl, cf, dm, cg, jx, jy, dn, jz int32
	var do, jA, dp, ch, dq, jB, dr, jC, ds, ci, jD, bv, jE, jF, jG, bw int32
	var dt, du, bx, dv, dw, by, dx, cj, ck, cl, dy, jH, dz, jI, dA, cm int32
	var jJ, dB, jK, dC, o, S, e, D, dD, dE, jL, jM, v, dF, dG, dH int32
	var dI, ax, jN, dJ, dK, dL, jO, jP, jQ, bz, dM, dN, bA, dO, dP, dQ int32
	var jR, jS, jT, jU, E, dR, dS, dT, dU, dV, jV, jW, jX, jY, dW, dX int32
	var jZ, j0, dY, j1, dZ, j2, j3, ay, d0, j4, j5, d1, d2, d3, j6, d4 int32
	var j7, d5, j8, j9, Y, d6, az, ka, cn, kb, co, d7, kc, kd, ke, kf int32
	var Z, d8, d9, cp, kg, kh, aS, ea, eb, ec, aT, ed, ee, ki, ef, kj int32
	var eg, kk, kl, d, eh, km, ei, kn, ej, ko, kp, w, kq, ek, kr, el int32
	var ks, kt, em, ku, kv, kw, kx, en, eo, cq, cr, cs, aU, j, ep, eq int32
	var F, ky, kz, kA, kB, er, kC, es, kD, kE, aA, et, eu, kF, kG, ct int32
	var ev, ew, bB, kH, aB, cu, ex, kI, kJ, kK, ey, ez, cv, eA, eB, bC int32
	var bD, q, eC, kL, kM, eD, kN, kO, kP, kQ, eE, bE, kR, kS, aa, eF int32
	var cw, eG, eH, eI, eJ, eK, kT, kU, eL, kV, kW, kX, kY, eM, eN, eO int32
	var f, kZ, k0, k1, k2, eP, eQ, eR, k3, k4, eS, eT, eU, eV, k5, cx int32
	var k6, aV, eW, eX, k7, k8, k9, eY, G, la, eZ, lb, e0, lc, ld, x int32
	var e1, e2, e3, le, lf, bF, bG, e4, e5, e6, e7, aC, e8, aW, e9, y int32
	var fa, fb, fc, fd, fe, ff, lg, lh, li, lj, fg, fh, fi, fj, fk, cy int32
	var aD, lk, fl, ll, fm, lm, ln, ab, fn, fo, bH, lo, lp, n, fp, fq int32
	var aX, fr, fs, ft, lq, lr, aY, fu, fv, fw, ls, lt, fx, fy, fz, fA int32
	var fB, cz, fC, fD, bI, lu, lv, lw, fE, aZ, lx, ly, lz, cA, fF, lA int32
	var fG, lB, lC, ac, fH, lD, lE, fI, fJ, fK, fL, fM, lF, cB, lG, lH int32
	var lI, lJ, lK, fN, lL, cC, lM, lN, a0, lO, cD, T, lP, fO, a1, fP int32
	var bJ, fQ, lQ, U, ad, ae, lR, fR, lS, fS, lT, lU, H, lV, fT, lW int32
	var fU, lX, lY, fV, lZ, l4, l5, l6, fW, fX, fY, fZ, f0, cE, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, bK, l7, l8, l9, ga, gb, gc, ma, mb int32
	var gd, ge, gf, gg, mc, cF, md, me, c, mf, a2, mg, mh, cG, mi, mj int32
	var mk, ml, gh, I, mm, mn, mo, mp, mq, cH, gi, gj, gk, gl, gm, gn int32
	var mr, cI, ms, a3, gp, gq, mt, mu, mv, gr, cJ, mw, a4, mx, my, cK int32
	var mz, mA, mB, mC, gs, J, mD, mE, mF, mG, mH, cL, gt, gu, gv, gw int32
	var mI, mJ, gx, t, gy, bL, mK, mL, gz, gA, gB, mM, aE, mN, mO, a5 int32
	var gC, gD, gE, af, mP, mQ, bM, cM, gF, gG, gH, gI, a6, gJ, cN, gK int32
	var k, gL, gM, gN, gO, a7, gP, mR, mS, gQ, gR, a8, gS, mT, gT, cO int32
	var gU, gV, a9, mU, mV, mW, mX, cP, gW, gX, mY, mZ, m0, ba, gY, cQ int32
	var gZ, g0, cR, g1, cS, cT, g2, g3, r, g4, g5, cU, m1, cV, aF, bb int32
	var g6, g7, g8, g9, m2, ha, hb, m3, m4, m5, hc, m6, m7, hd, he, s int32
	var z, hf, hg, m8, m9, hh, hi, cW, hj, na, hk, cX, bN, K, L, V int32
	var nb, nc, hl, nd, cY, hm, cZ, hn, c0, ho, c1, hp, hq, ne, nf, ng int32
	var hr, hs, ht, hu, bO, aG, hv, hw, nh, hx, ni, hy, nj, nk, u, hz int32
	var hA, nl, nm, bP, hB, c2, hC, hD, hE, hF, hG, hH, hI, bQ, nn, no int32
	var hJ, N, hK, np, nq, hL, hM, nr, ns, hN, hO, nt, nu, hP, hQ, hR int32
	var nv, nw, hS, hT, hU, hV, ag, nx, ny, W, nz, nA, c3, c4, hW, hX int32
	var hY, hZ, h0, c5, bc, h1, h2, h3, h4, h5, nB, nC, nD, nE, bd, nF int32
	var nG, nH, nI, bR, h6, h7, h8, h9, nJ, nK, nL, nM, nN, nO, ia, ib int32
	var c6, ic, id, ah, nP, ie, nQ, ig, nR, nS, O, ih, ii, ij, ik, nT int32
	var nU, bS, c7, il, im, in, io, ip, iq, ir, be, nV, bT, is, it, iu int32
	var iv, iw, ix, iy, iz, iA, iB, bU, c8, c9, nW, nX, nY, da, db, bV int32
	var nZ, bW, n0, n1, n2, n3, n4, bX, iC, iD, iE, n5, n6, n7, bf, ai int32
	var iF, bY, bZ, bg, iG, n8, n9, oa, g, h, i, iH, iI, iJ, iK, iL int32
	var iM, iN, iO, iP, bh, bi, bj, b0, bk, bl, bm, bn, bo, bp, bq, aH int32
	var aI, br, iQ, iR, iS, iT, ob, oc, b1, od, b2, oe, of, b3, iU, og int32
	var oh, A, iV, iW, b4, b5, iX, iY, iZ, i0, oi, oj, ok, ol, aJ, X int32
	var i1, i2, P, Q, R, aK, aj, B, ak, C, al, am, an, ao, ap, b6 int32
	var i3, i4, i5, i6, i7, i8, b7, i9, ja, b8, jb, jc, jd, dc, dd, de int32
	var df, dg, dh, di, aL, aM, aN, aO, aP, aQ, aR, je, jf, aq, ar, as int32
	var at, au, av, aw, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, p, l int32
	var b9, jq, jr, ca, js, jt, cb, ju, jv, bs, bt int32
	var om, on int64
	_, _, _, _, _, _, _, _ = jG, jN, jQ, kQ, kY, mX, m0, m5
	bu = 0
	jw = m.G0
	b = jw - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	dj = m.G1
	om = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = om
	on = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = on
	if l3 == bu {
		goto ac
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto v
	}
	if cc == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 78375
	jN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bu
	}
	dJ = ax + 7696
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dJ
	if l2 < 1 {
		goto bw
	}
	dK = 3
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dK
	if l2 < 1 {
		goto by
	}
	dL = ax + 29040
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dL
	jO = m.G16
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, ax+106044, b)
	a = m.M
i:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bz == 0 {
		goto w
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dM {
		goto w
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dN
	if dN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bA == 0 {
		goto x
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dO {
		goto x
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dP
	if dP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
x:
	dQ = m.G1
	Fn2591(m, dQ+78353, 249, dQ+2886)
	a = m.M
	bs = 0
	bt = b
j:
	m.G0 = bt + 208
	return bs
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if b9 == 0 {
		goto y
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jq {
		goto y
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jr
	if jr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
y:
	ca = *(*int32)(unsafe.Add(a, uint32(l)+164))
	if ca == 0 {
		goto z
	}
	js = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < js {
		goto z
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jt
	if jt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
z:
	cb = *(*int32)(unsafe.Add(a, uint32(l)+168))
	if cb == 0 {
		bs = p
		bt = l
		goto j
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ju {
		bs = p
		bt = l
		goto j
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jv
	if jv != 0 {
		bs = p
		bt = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bs = p
	bt = l
	goto j
k:
	if aq == 0 {
		goto A
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jg {
		goto A
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jh
	if jh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	if aw == 0 {
		goto B
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ji {
		goto B
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jj
	if jj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
B:
	if av == 0 {
		goto C
	}
	jk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jk {
		goto C
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jl
	if jl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	if au == 0 {
		goto D
	}
	jm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jm {
		goto D
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jn
	if jn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
D:
	if at == 0 {
		p = ar
		l = as
		goto b
	}
	jo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jo {
		p = ar
		l = as
		goto b
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jp
	if jp != 0 {
		p = ar
		l = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	p = ar
	l = as
	goto b
l:
	je = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < je {
		aq = aL
		ar = aM
		as = b
		at = aN
		au = aO
		av = aP
		aw = aQ
		goto k
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jf
	if jf != 0 {
		aq = aL
		ar = aM
		as = b
		at = aN
		au = aO
		av = aP
		aw = aQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aq = aL
	ar = aM
	as = b
	at = aN
	au = aO
	av = aP
	aw = aQ
	goto k
ag:
	if di == 0 {
		aq = dc
		ar = dd
		as = b
		at = de
		au = df
		av = dg
		aw = dh
		goto k
	}
	aL = dc
	aM = dd
	aN = de
	aO = df
	aP = dg
	aQ = dh
	aR = di
	goto l
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b6 == 0 {
		goto E
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i3 {
		goto E
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i4
	if i4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
E:
	if B == 0 {
		goto F
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i5 {
		goto F
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = i6
	if i6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if C == 0 {
		goto G
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i7 {
		goto G
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i8
	if i8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b7 == 0 {
		goto H
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < i9 {
		goto H
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ja
	if ja != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
H:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b8 == 0 {
		goto I
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jb {
		goto I
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jc
	if jc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
I:
	jd = m.G1
	Fn2591(m, jd+78353, ak, jd+2886)
	a = m.M
	dc = aj
	dd = 0
	de = al
	df = am
	dg = an
	dh = ao
	di = ap
	goto ag
c:
	aK = 0
	aj = aK
	B = P
	ak = Q
	C = R
	al = aK
	am = aK
	an = aK
	ao = aK
	ap = aK
	goto d
bA:
	jR = m.G26
	if v == jR {
		goto ah
	}
	jS = m.G14
	if v == jS {
		goto ah
	}
	jT = m.G5
	if v != jT {
		goto bB
	}
ah:
	jU = m.G26
	dS = base.B2i32(v == jU)
bC:
	dT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dT {
		goto ai
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dU
	if dU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dV
	if dS == dV {
		goto bD
	}
	jV = m.G26
	if o == jV {
		goto aj
	}
	jW = m.G14
	if o == jW {
		goto aj
	}
	jX = m.G5
	if o != jX {
		goto bE
	}
aj:
	jY = m.G26
	iQ = base.B2i32(o == jY)
bF:
	if iQ == 0 {
		goto bG
	}
	iR = m.G5
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < iS {
		p = iR
		l = b
		goto b
	}
	iT = m.G5
	*(*int32)(unsafe.Add(a, uint32(iT))) = iS + 1
	p = iT
	l = b
	goto b
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+160))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dD + 1
bH:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	v = m.Env.PyObject_VectorcallMethod(m, jM, b+144, int32(-2147483647), dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dH = 283
	if v != 0 {
		goto bA
	}
	dI = 0
	P = dI
	Q = dH
	R = dI
	goto c
ac:
	switch l2 + -1 {
	case 0:
		cj = bu
		ck = 0
		goto al
	case 1:
		dw = bu
		goto am
	case 2:
		goto bI
	default:
		goto bt
	}
v:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bw == 0 {
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dt {
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = du
	if du != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto i
ad:
	cg = 0
	jx = m.G1
	jy = Fn2694(m, l3, l1+l2<<2, b+144, cg, b+160, l2, cc, jx+78375, cg)
	a = m.M
	if jy < cg {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dn != 0 {
		ch = dn
		goto bJ
	}
	jz = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < do {
		goto bK
	}
	jA = m.G5
	*(*int32)(unsafe.Add(a, uint32(jA))) = do + 1
bK:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dp
	ch = dp
bJ:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dq != 0 {
		ci = dq
		goto bL
	}
	jB = m.G14
	dr = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < dr {
		goto bM
	}
	jC = m.G14
	*(*int32)(unsafe.Add(a, uint32(jC))) = dr + 1
bM:
	ds = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ds
	ci = ds
bL:
	if l2 != 0 {
		o = ci
		S = ch
		goto m
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if jD != 0 {
		o = ci
		S = ch
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv + 78375
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv + 106664
	jE = m.G16
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_Format(m, jF, bv+106044, b+112)
	a = m.M
	goto v
ae:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dm {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dm + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	goto ad
af:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dl {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dl + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	goto ae
bs:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dk {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dk + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cd
	goto af
al:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dy {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dy + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cl
	if ck != 0 {
		cm = ck
		goto bR
	}
	jH = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < dz {
		goto bS
	}
	jI = m.G5
	*(*int32)(unsafe.Add(a, uint32(jI))) = dz + 1
bS:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dA
	cm = dA
bR:
	if cj != 0 {
		o = cj
		S = cm
		goto m
	}
	jJ = m.G14
	dB = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < dB {
		goto bT
	}
	jK = m.G14
	*(*int32)(unsafe.Add(a, uint32(jK))) = dB + 1
bT:
	dC = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dC
	o = dC
	S = cm
	goto m
am:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dx {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dx + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	cj = dw
	ck = by
	goto al
bI:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dv {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dv + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	dw = bx
	goto am
bu:
	dJ = ax + 8377
	goto bv
bw:
	dK = 1
	goto bx
by:
	dL = ax + 106664
	goto bz
bB:
	E = 0
	dR = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dR < E {
		aj = E
		B = E
		ak = dH
		C = E
		al = E
		am = E
		an = E
		ao = E
		ap = E
		goto d
	}
	dS = dR
	goto bC
bW:
	iX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+52))
	iZ = *(*int32)(unsafe.Add(a, uint32(iX)+56))
	if iZ == 0 {
		goto an
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	if i0 == 0 {
		goto an
	}
	oi = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	aJ = oi
ao:
	X = 0
	if aJ == X {
		aj = X
		B = X
		ak = iW
		C = iV
		al = X
		am = X
		an = X
		ao = X
		ap = X
		goto d
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < i1 {
		p = aJ
		l = b
		goto b
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = i2
	if i2 != 0 {
		p = aJ
		l = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = aJ
	l = b
	goto b
n:
	P = 0
	Q = b4
	R = b5
	goto c
bD:
	jZ = m.G5
	if S == jZ {
		goto ap
	}
	j0 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[26])))
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if dZ == 0 {
		goto bX
	}
	j2 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, e, dY)
	a = m.M
	ay = j2
bY:
	if ay != 0 {
		goto bZ
	}
	d0 = 0
	P = d0
	Q = 292
	R = d0
	goto c
bE:
	dW = 0
	dX = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dW <= dX {
		iQ = dX
		goto bF
	}
	P = 0
	Q = 284
	R = dW
	goto c
ap:
	ki = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[26])))
	kj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eg == 0 {
		goto b0
	}
	kk = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, e, ef)
	a = m.M
	d = kk
b1:
	eh = 0
	if d != 0 {
		goto b2
	}
	P = 0
	Q = 294
	R = eh
	goto c
bX:
	j3 = m.Env.PyObject_GetAttr(m, e, dY)
	a = m.M
	ay = j3
	goto bY
bZ:
	j4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+84))
	d1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	if j5&33554432 != 0 {
		goto ap
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d3
	j6 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[26])))
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if d5 == d3 {
		goto b3
	}
	j8 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, e, d4)
	a = m.M
	Y = j8
b4:
	d6 = 0
	az = 293
	if Y != 0 {
		goto b5
	}
	P = d6
	Q = az
	R = 0
	goto c
b3:
	j9 = m.Env.PyObject_GetAttr(m, e, d4)
	a = m.M
	Y = j9
	goto b4
b5:
	ka = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[27])))
	kb = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if cn == kb {
		goto b6
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(d7)+84))
	kd = m.G33
	if d7 == kd {
		goto ar
	}
	if kc&268435456 == 0 {
		goto ar
	}
b6:
	ke = m.Env.PyNumber_Remainder(m, cn, co)
	a = m.M
	Z = ke
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Z
	if Z == 0 {
		P = d6
		Q = az
		R = Y
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
as:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	kg = m.G16
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	aS = Fn2583(m, kh, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cp
	ea = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eb
	if eb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
at:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ec
	if aS == ec {
		b4 = az
		b5 = cp
		goto n
	}
	aT = 0
	Fn2626(m, aS, aT, aT)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ed {
		b4 = az
		b5 = aT
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ee
	if ee != 0 {
		b4 = az
		b5 = aT
		goto n
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	P = 0
	Q = az
	R = aT
	goto c
ar:
	kf = m.Env.PyUnicode_Format(m, cn, co)
	a = m.M
	Z = kf
	goto b7
b0:
	kl = m.Env.PyObject_GetAttr(m, e, ef)
	a = m.M
	d = kl
	goto b1
b2:
	km = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[28])))
	kn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if ej == 0 {
		goto b8
	}
	ko = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, e, ei)
	a = m.M
	w = ko
b9:
	if w != 0 {
		goto ca
	}
	cr = 0
	cs = eh
au:
	aU = 0
	aj = aU
	B = cr
	ak = 295
	C = cs
	al = aU
	am = aU
	an = aU
	ao = aU
	ap = d
	goto d
b8:
	kp = m.Env.PyObject_GetAttr(m, e, ei)
	a = m.M
	w = kp
	goto b9
av:
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = F
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[29])))
	kA = m.Env.PyObject_HasAttrWithError(m, j, kz)
	a = m.M
	switch kA + 1 {
	case 0:
		aj = j
		B = F
		ak = 296
		C = F
		al = F
		am = F
		an = F
		ao = F
		ap = d
		goto d
	case 1:
		goto cb
	default:
	}
	kB = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[29])))
	kC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	es = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if es == 0 {
		goto cc
	}
	kD = m.T0[es].(func(*base.Module, int32, int32) int32)(m, j, er)
	a = m.M
	aA = kD
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aA
	if aA != 0 {
		goto ce
	}
	aH = 297
	aI = F
e:
	br = 0
	aj = j
	B = br
	ak = aH
	C = aI
	al = br
	am = br
	an = br
	ao = br
	ap = d
	goto d
ca:
	kq = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[30])))
	kr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	el = *(*int32)(unsafe.Add(a, uint32(kr)+64))
	if el == 0 {
		goto cf
	}
	ks = m.G1
	kt = m.Env.Py_EnterRecursiveCall(m, ks+14034)
	a = m.M
	if kt != 0 {
		goto ax
	}
	em = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, w, ek, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if em != 0 {
		j = em
		goto av
	}
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku != 0 {
		goto ax
	}
	kv = m.G1
	kw = m.G24
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	m.Env.PyErr_SetString(m, kx, kv+52899)
	a = m.M
ax:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = en
	cr = w
	cs = en
	goto au
cf:
	eo = 0
	cq = m.Env.PyObject_Call(m, w, ek, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cq
	if cq != 0 {
		j = cq
		goto av
	}
	cr = w
	cs = eo
	goto au
f:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	kZ = m.G26
	if o == kZ {
		goto ay
	}
	k0 = m.G14
	if o == k0 {
		goto ay
	}
	k1 = m.G5
	if o != k1 {
		goto cg
	}
ay:
	k2 = m.G26
	eR = base.B2i32(o == k2)
ch:
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+84))
	eS = k4 & 268435456
	if eR != 0 {
		goto ci
	}
	eT = 0
	if eS != 0 {
		goto cj
	}
	bf = 0
	ai = d
J:
	iF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iF {
		bY = eT
		bZ = bf
		bg = ai
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = iF + 1
	bY = eT
	bZ = bf
	bg = ai
K:
	iG = 0
	aL = f
	aM = bg
	aN = iG
	aO = iG
	aP = bY
	aQ = bZ
	aR = bg
	goto l
az:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = eO
	goto f
cb:
	kF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kG = m.G33
	if kF != kG {
		goto ck
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		ew = ct
		goto cl
	}
	ev = ct + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ev
	ew = ev
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j
	aB = j
	cu = ew
cm:
	if 1073741823 < cu {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cu + 1
cn:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ex
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	kK = m.Env.PyObject_VectorcallMethod(m, kJ, b+144, int32(-2147483647), ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kK
	ey = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aA:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eA {
		goto aB
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = eB
	if eB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aB:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bC
	bD = 300
	q = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if q == bC {
		aH = bD
		aI = bC
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kL = m.G33
	if eC == kL {
		goto aC
	}
	kM = m.G5
	if q == kM {
		goto aC
	}
	eD = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eD + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kN
	kO = m.G16
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, eD+28805, b+96)
	a = m.M
	aH = bD
	aI = bC
	goto e
cc:
	kE = m.Env.PyObject_GetAttr(m, j, er)
	a = m.M
	aA = kE
	goto cd
ce:
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		f = aA
		goto f
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu == 0 {
		eO = aA
		goto az
	}
	f = aA
	goto f
ck:
	bB = m.Env.PyObject_Str(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bB
	if bB == 0 {
		aH = 300
		aI = F
		goto e
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bB)))
	aB = bB
	cu = kH
	goto cm
aC:
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eE {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eE + 1
co:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	aa = m.Env.PyObject_VectorcallMethod(m, kS, b+144, int32(-2147483647), bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aa
	eF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eF {
		goto L
	}
	cw = eF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		eH = cw
		goto cp
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG
cp:
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eI
	if eI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eJ
	if aa == eJ {
		aH = bD
		aI = bE
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kT = m.G33
	if eK == kT {
		goto cq
	}
	kU = m.G5
	if aa != kU {
		eL = m.G1
		kV = *(*int32)(unsafe.Add(a, uint32(eK)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = eL + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = kV
		kW = m.G16
		kX = *(*int32)(unsafe.Add(a, uint32(kW)))
		kY = m.Env.PyErr_Format(m, kX, eL+28805, b+80)
		a = m.M
		aH = bD
		aI = bE
		goto e
	}
cq:
	eM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eM {
		f = aa
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eN
	if eN != 0 {
		f = aa
		goto f
	}
	eO = aa
	goto az
g:
	aj = f
	B = bk
	ak = bl
	C = bm
	al = bn
	am = bo
	an = bp
	ao = bq
	ap = d
	goto d
h:
	b0 = 0
	bk = bh
	bl = bi
	bm = bj
	bn = b0
	bo = b0
	bp = b0
	bq = b0
	goto g
cg:
	eP = 0
	eQ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if eP <= eQ {
		eR = eQ
		goto ch
	}
	bh = 0
	bi = 302
	bj = eP
	goto h
aD:
	iP = 0
	bh = iP
	bi = 303
	bj = iP
	goto h
aE:
	bh = 0
	bi = e1
	bj = iO
	goto h
aF:
	iN = 0
	bk = iI
	bl = iJ
	bm = iK
	bn = iL
	bo = iN
	bp = iN
	bq = iM
	goto g
a:
	iH = 0
	iI = iH
	iJ = g
	iK = h
	iL = iH
	iM = i
	goto aF
cr:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oa = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, aD, n8, n9, oa)
	a = m.M
	g = da
	h = 0
	i = bV
	goto a
M:
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2567(m, nZ)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bW
	Fn2567(m, db)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2567(m, n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bW
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2567(m, n1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bW
	n2 = m.G51
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = Fn2713(m, aD, n3)
	a = m.M
	if n4 == bW {
		goto cr
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+88)) = iC
	if bX == iC {
		goto N
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iD {
		goto N
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iE
	if iE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
N:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, aD, n5, n6, n7)
	a = m.M
	bf = bV
	ai = d
	goto J
O:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+180))
	nX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2714(m, aX, nW, nX, nY)
	a = m.M
	da = c8
	db = c9
	bV = n
	goto M
ci:
	if eS == 0 {
		goto cs
	}
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	cD = lO
ct:
	T = *(*int32)(unsafe.Add(a, uint32(cD)))
	if T == 0 {
		goto cu
	}
	lP = m.G5
	if T != lP {
		goto cv
	}
cu:
	fO = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if fO != 0 {
		cD = fO
		goto ct
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a1
	U = a1
	ad = a1
	ae = a1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = U
	lR = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[33])))
	lS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if fS == 0 {
		goto cx
	}
	lT = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, d, fR)
	a = m.M
	H = lT
cy:
	if H == 0 {
		goto o
	}
	lV = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[34])))
	lW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lW)+64))
	if fU == 0 {
		goto cz
	}
	lX = m.G1
	lY = m.Env.Py_EnterRecursiveCall(m, lX+14034)
	a = m.M
	if lY != 0 {
		goto o
	}
	fV = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, H, fT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fV != 0 {
		fY = fV
		goto aG
	}
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ != 0 {
		goto o
	}
	l4 = m.G1
	l5 = m.G24
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.Env.PyErr_SetString(m, l6, l4+52899)
	a = m.M
o:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bK
	Fn2567(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bK
	l7 = m.G51
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = Fn2713(m, a0, l8)
	a = m.M
	if l9 != 0 {
		goto cA
	}
	gg = 315
cB:
	Fn2714(m, a0, ae, ad, U)
	a = m.M
	bh = 0
	bi = gg
	bj = bK
	goto h
cj:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eU
	eV = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[35])))
	cx = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[36])))
	k6 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, k5, cx, k6)
	a = m.M
	if aV == eU {
		goto cC
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		G = aV
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eW + 1
	G = aV
aH:
	la = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[37])))
	lb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if e0 == 0 {
		goto cD
	}
	lc = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, G, eZ)
	a = m.M
	x = lc
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = x
	e1 = 303
	if x != 0 {
		goto cF
	}
	bh = G
	bi = e1
	bj = 0
	goto h
cC:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto cG
	}
	k7 = m.G20
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_GivenExceptionMatches(m, eX, k8)
	a = m.M
	if k9 == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	eY = Fn2594(m, cx)
	a = m.M
	if eY == 0 {
		goto aD
	}
	G = eY
	goto aH
cD:
	ld = m.Env.PyObject_GetAttr(m, G, eZ)
	a = m.M
	x = ld
	goto cE
cF:
	e2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e2 {
		goto aI
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e3
	if e3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	le = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lf = m.G32
	if le == lf {
		goto cH
	}
	aC = 0
	e8 = b + 148
	aW = x
	e9 = -2147483647
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aC
	y = Fn2583(m, aW, e8, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y
	if aC == 0 {
		goto P
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fa {
		goto P
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fb
	if fb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
P:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fd {
		goto aJ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fe
	if fe != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aJ:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ff
	if y == ff {
		iO = fc
		goto aE
	}
	lg = m.G26
	if y == lg {
		goto aK
	}
	lh = m.G14
	if y == lh {
		goto aK
	}
	li = m.G5
	if y != li {
		goto cJ
	}
aK:
	lj = m.G26
	fi = base.B2i32(y == lj)
cK:
	fj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fj {
		goto aL
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fk
	if fk != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aL:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cy
	if fi == cy {
		bf = cy
		ai = d
		goto J
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2712(m, aD, b+192, b+188, b+184)
	a = m.M
	lk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[33])))
	ll = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if fm == 0 {
		goto cL
	}
	lm = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, d, fl)
	a = m.M
	ab = lm
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ab
	fn = 305
	if ab != 0 {
		goto cN
	}
	fo = 0
	da = fn
	db = fo
	bV = fo
	goto M
cH:
	bF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < e4 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = e4 + 1
cO:
	e5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < e5 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = e5 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bG
	e6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e6 {
		goto aM
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e7
	if e7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aM:
	aC = bF
	e8 = b + 144
	aW = bG
	e9 = 2
	goto cI
cJ:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if fh < fg {
		iO = fg
		goto aE
	}
	fi = fh
	goto cK
cL:
	ln = m.Env.PyObject_GetAttr(m, d, fl)
	a = m.M
	ab = ln
	goto cM
cN:
	bH = 0
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[34])))
	n = Fn2627(m, ab, lp, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	if n == bH {
		da = fn
		db = bH
		bV = bH
		goto M
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fp {
		goto aN
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fq
	if fq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2712(m, aX, b+180, b+176, b+172)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fr + 1
cQ:
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fs {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fs + 1
cR:
	ft = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	aY = m.Env.PyObject_VectorcallMethod(m, lr, b+144, int32(-2147483646), int32(0))
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	if aY == 0 {
		fE = n
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	fw = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	fx = m.Env.PyObject_VectorcallMethod(m, lt, b+144, int32(-2147483645), int32(0))
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fy {
		goto aQ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fz
	if fz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fA {
		goto aR
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fB
	if fB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aR:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cz
	if fx == cz {
		fE = cz
		goto aP
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto aS
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fD
	if fD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bI
	lu = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn2567(m, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	lv = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn2567(m, lv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bI
	lw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2567(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bI
	fN = fx
cS:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2567(m, lL)
	a = m.M
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	lM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn2567(m, lM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cC
	lN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2567(m, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	bf = n
	ai = fN
	goto J
aP:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aZ
	Fn2567(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	lx = m.G52
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = Fn2713(m, aX, ly)
	a = m.M
	if lz == 0 {
		c8 = 307
		c9 = aZ
		goto O
	}
	cA = m.G1
	Fn2591(m, cA+78353, 307, cA+2886)
	a = m.M
	Fn2705(m, aX, b+196, b+204, b+200)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[41])))
	lA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fG == 0 {
		goto cT
	}
	lB = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, n, fF)
	a = m.M
	ac = lB
cU:
	fH = 309
	if ac == 0 {
		c8 = fH
		c9 = aZ
		goto O
	}
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[42])))
	fI = Fn2627(m, ac, lE, 0)
	a = m.M
	if fI != 0 {
		goto cV
	}
	c8 = fH
	c9 = ac
	goto O
cT:
	lC = m.Env.PyObject_GetAttr(m, n, fF)
	a = m.M
	ac = lC
	goto cU
cV:
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fJ {
		goto aT
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fK
	if fK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aT:
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fL {
		goto aU
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fM
	if fM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aU:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2567(m, lF)
	a = m.M
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cB
	lG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2567(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cB
	lH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2567(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cB
	lI = *(*int32)(unsafe.Add(a, uint32(b)+180))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2714(m, aX, lI, lJ, lK)
	a = m.M
	fN = fI
	goto cS
p:
	mf = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[43])))
	mg = m.G5
	if a2 != mg {
		goto cW
	}
	mh = m.G5
	if f != mh {
		goto q
	}
Q:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gm
	gn = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[35])))
	cI = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[44])))
	ms = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, mr, cI, ms)
	a = m.M
	if a3 == gm {
		goto cX
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gp {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gp + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a3
	ah = a3
cZ:
	nP = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[45])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if ig == 0 {
		goto c0
	}
	nR = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, ah, ie)
	a = m.M
	O = nR
c1:
	ih = 325
	if O == 0 {
		bU = ih
		goto r
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ii {
		goto aV
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ij
	if ij != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aV:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ik
	nT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	nU = m.G32
	if nT == nU {
		goto c2
	}
	ip = -2147483647
	iq = ik
	ir = b + 148
	be = O
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iq
	nV = Fn2583(m, be, ir, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nV
	bT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bT == 0 {
		goto R
	}
	is = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < is {
		goto R
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = it
	if it != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
R:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iv {
		goto aW
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iw
	if iw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aW:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ix == 0 {
		g = ih
		h = iu
		i = c
		goto a
	}
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iy
	iz = ix
	iA = iy
c4:
	iB = 0
	aL = f
	aM = iz
	aN = iB
	aO = iB
	aP = iA
	aQ = c
	aR = d
	goto l
cs:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f9 {
		c = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f9 + 1
	c = d
	goto p
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = T
	fP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fP {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fP + 1
c5:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bJ
	fQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fQ {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fQ + 1
c6:
	lQ = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = lQ
	ad = T
	ae = bJ
	goto cw
cx:
	lU = m.Env.PyObject_GetAttr(m, d, fR)
	a = m.M
	H = lU
	goto cy
aG:
	fZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fZ {
		goto aX
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f0
	if f0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cE
	if ae == cE {
		goto S
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f2
	if f2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f3
	if ad == f3 {
		goto T
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f4 {
		goto T
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f5
	if f5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f6
	if U == f6 {
		goto U
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f7 {
		goto U
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f8
	if f8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	c = fY
	goto p
cz:
	fW = 0
	fX = m.Env.PyObject_Call(m, H, fT, fW)
	a = m.M
	if fX == fW {
		goto o
	}
	fY = fX
	goto aG
c7:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2567(m, mc)
	a = m.M
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cF
	md = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2567(m, md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cF
	me = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2567(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cF
	Fn2714(m, a0, ae, ad, U)
	a = m.M
	c = gd
	goto p
cA:
	ga = m.G1
	Fn2591(m, ga+78353, 315, ga+2886)
	a = m.M
	Fn2705(m, a0, b+204, b+200, b+196)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
c8:
	gc = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	gd = m.Env.PyObject_VectorcallMethod(m, mb, b+144, int32(-2147483646), int32(0))
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ge {
		goto aY
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gf
	if gf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	if gd != 0 {
		goto c7
	}
	gg = 321
	goto cB
r:
	g = bU
	h = 0
	i = c
	goto a
c9:
	mw = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[47])))
	mx = m.G5
	if a4 != mx {
		goto da
	}
	my = m.G5
	if f != my {
		goto s
	}
V:
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[48])))
	gx = Fn2582(m, mJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gx
	t = 329
	if gx == 0 {
		bU = t
		goto r
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gy + 1
db:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	gz = m.Env.PyObject_VectorcallMethod(m, mL, b+144, int32(-2147483647), bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gA {
		aE = gz
		goto dc
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gB
	if gB != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dd:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aE = mM
dc:
	if aE == 0 {
		g = t
		h = bL
		i = c
		goto a
	}
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[50])))
	a5 = m.Env.PyBytes_Join(m, mO, aE)
	a = m.M
	if a5 == 0 {
		g = t
		h = bL
		i = c
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gC {
		goto aZ
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gD
	if gD != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aZ:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gE
	af = *(*int32)(unsafe.Add(a, uint32(b)+200))
	mP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	mQ = m.G32
	if mP == mQ {
		goto de
	}
	a6 = af
	gJ = b + 148
	cN = gE
	gK = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	k = Fn2583(m, a6, gJ, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	Fn2567(m, cN)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gL {
		goto a0
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gM
	if gM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a0:
	gN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gN {
		goto a1
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gO
	if gO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a1:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	if k == a7 {
		g = t
		h = a7
		i = c
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mR = m.G13
	if gP == mR {
		goto dg
	}
	mS = m.G11
	if gP != mS {
		goto dh
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gQ != 2 {
		a9 = gQ
		goto a2
	}
	gR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gS {
		gT = gR
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gS + 1
	mT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gT = mT
di:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a8
	cO = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(cO)))
	if gU <= 1073741823 {
		g0 = gU
		cR = cO
		g1 = a8
		goto a3
	}
	cS = cO
	cT = a8
a4:
	g2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g2 {
		goto a5
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g3
	if g3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	s = cS
	z = cT
W:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m8 = m.G11
	if hg == m8 {
		goto dj
	}
	m9 = m.G13
	if hg != m9 {
		goto dk
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	hh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hh {
		cX = 0
		bN = hf
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hh + 1
	hi = 0
	cX = hi
	bN = hi
a6:
	K = cX
	L = 0
X:
	V = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bN != 0 {
		goto dl
	}
	nb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nc = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if nb != nc {
		goto dm
	}
	if hl <= K {
		goto t
	}
	nd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(nd+K<<2)))
	hm = *(*int32)(unsafe.Add(a, uint32(cY)))
	if hm < 1073741824 {
		c0 = cY
		ho = hm
		goto a7
	}
	c1 = cY
a8:
	bO = K + 1
	aG = c1
dn:
	if L == 0 {
		goto Y
	}
	hv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hv {
		goto Y
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hw
	if hw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	nh = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[51])))
	ni = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(ni)+72))
	if hy == 0 {
		goto do
	}
	nj = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, e, hx)
	a = m.M
	u = nj
dp:
	hz = 0
	if u == hz {
		goto a9
	}
	hA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hA {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hA + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	bP = m.Env.PyObject_VectorcallMethod(m, nm, b+144, int32(-2147483645), int32(0))
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(u)))
	if hB < 1073741824 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
Z:
	if bP == 0 {
		goto a9
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hF {
		K = bO
		L = aG
		goto X
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hG
	if hG != 0 {
		K = bO
		L = aG
		goto X
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	K = bO
	L = aG
	goto X
ba:
	if gl == 0 {
		goto c9
	}
	goto Q
q:
	gh = 324
	I = m.Env.PyObject_RichCompare(m, f, a2, int32(2))
	a = m.M
	if I == 0 {
		bU = gh
		goto r
	}
	mm = m.G26
	if I == mm {
		goto bb
	}
	mn = m.G14
	if I == mn {
		goto bb
	}
	mo = m.G5
	if I != mo {
		goto ds
	}
bb:
	mp = m.G26
	cH = base.B2i32(I == mp)
dt:
	gi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gi {
		goto bc
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gj
	if gj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bc:
	gk = 0
	if cH < gk {
		g = gh
		h = gk
		i = c
		goto a
	}
	gl = cH
	goto ba
cW:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mi = m.G25
	if cG == mi {
		goto q
	}
	mj = m.G27
	if cG != mj {
		goto du
	}
	if f == a2 {
		goto Q
	}
	goto q
du:
	mk = m.G33
	if cG != mk {
		goto q
	}
	if f == a2 {
		goto Q
	}
	ml = m.Env.PyUnicode_Equal(m, f, a2)
	a = m.M
	gl = base.B2i32(ml != 0)
	goto ba
ds:
	mq = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cH = mq
	goto dt
cX:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto bd
	}
	mt = m.G20
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_GivenExceptionMatches(m, gq, mu)
	a = m.M
	if mv != 0 {
		goto dv
	}
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gr
	g = 325
	h = gr
	i = c
	goto a
bd:
	cJ = Fn2594(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cJ
	if cJ != 0 {
		ah = cJ
		goto cZ
	}
	g = 325
	h = 0
	i = c
	goto a
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
be:
	id = 0
	bk = id
	bl = 330
	bm = hj
	bn = id
	bo = s
	bp = z
	bq = c
	goto g
a9:
	bk = 0
	bl = 331
	bm = hz
	bn = aG
	bo = s
	bp = z
	bq = c
	goto g
dw:
	hH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hH {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hH + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	hI = 0
	bQ = 333
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[53])))
	hJ = Fn2740(m, f, no)
	a = m.M
	if hJ < hI {
		g = bQ
		h = hI
		i = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if hJ != 0 {
		goto aa
	}
	hK = 0
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[54])))
	hL = Fn2740(m, N, nq)
	a = m.M
	if hL < hK {
		g = bQ
		h = hK
		i = c
		goto a
	}
	if hL != 0 {
		goto aa
	}
	hM = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[55])))
	hN = Fn2740(m, N, ns)
	a = m.M
	if hN < hM {
		g = bQ
		h = hM
		i = c
		goto a
	}
	if hN != 0 {
		goto aa
	}
	hO = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[56])))
	hP = Fn2740(m, N, nu)
	a = m.M
	if hP < hO {
		g = bQ
		h = hO
		i = c
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hQ {
		goto bf
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hR
	if hR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	if hP != 0 {
		goto u
	}
	nv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(nv)+87)))
	if nw&16 == 0 {
		goto dy
	}
	hS = 0
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	if hT <= 1073741823 {
		goto dz
	}
	c6 = hS
bg:
	ic = 0
	aL = f
	aM = c
	aN = ic
	aO = ic
	aP = c6
	aQ = c
	aR = d
	goto l
bh:
	if gw == 0 {
		goto dw
	}
	goto V
s:
	gs = 326
	J = m.Env.PyObject_RichCompare(m, f, a4, int32(2))
	a = m.M
	if J == 0 {
		bU = gs
		goto r
	}
	mD = m.G26
	if J == mD {
		goto bi
	}
	mE = m.G14
	if J == mE {
		goto bi
	}
	mF = m.G5
	if J != mF {
		goto dA
	}
bi:
	mG = m.G26
	cL = base.B2i32(J == mG)
dB:
	gt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gt {
		goto bj
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gu
	if gu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bj:
	gv = 0
	if cL < gv {
		g = gs
		h = gv
		i = c
		goto a
	}
	gw = cL
	goto bh
da:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mz = m.G25
	if cK == mz {
		goto s
	}
	mA = m.G27
	if cK != mA {
		goto dC
	}
	if f == a4 {
		goto V
	}
	goto s
dC:
	mB = m.G33
	if cK != mB {
		goto s
	}
	if f == a4 {
		goto V
	}
	mC = m.Env.PyUnicode_Equal(m, f, a4)
	a = m.M
	gw = base.B2i32(mC != 0)
	goto bh
dA:
	mH = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cL = mH
	goto dB
de:
	bM = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gF {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gF + 1
dD:
	gG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gG {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gG + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bM
	gH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gH {
		goto bk
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gI
	if gI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bk:
	a6 = bM
	gJ = b + 144
	cN = cM
	gK = 2
	goto df
dh:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r == 0 {
		g = t
		h = a7
		i = c
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g4 {
		goto bl
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g5
	if g5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bl:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cU
	m1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(m1)+112))
	aF = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aF
	if aF == cU {
		g6 = cU
		goto dF
	}
	bb = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bb != 0 {
		goto dG
	}
	g6 = 1
dF:
	g7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g7 {
		goto bm
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g8
	if g8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bm:
	g9 = 0
	m2 = Fn2729(m)
	a = m.M
	if m2 != 0 {
		g = t
		h = g9
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g6
	ha = m.G1
	if aF != 0 {
		goto dH
	}
	hb = 29040
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ha + hb
	m3 = m.G34
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, ha+55209, b+64)
	a = m.M
	g = t
	h = g9
	i = c
	goto a
a3:
	*(*int32)(unsafe.Add(a, uint32(cR))) = g0 + 1
	cS = cR
	cT = g1
	goto a4
dJ:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ba
	gY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gY {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gY + 1
dK:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gZ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= gZ {
		cS = cQ
		cT = ba
		goto a4
	}
	g0 = gZ
	cR = cQ
	g1 = ba
	goto a3
a2:
	if a9 < 3 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	mU = m.G1
	mV = m.G34
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+106128, b+32)
	a = m.M
	g = t
	h = a7
	i = c
	goto a
dg:
	gV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gV == 2 {
		goto dJ
	}
	a9 = gV
	goto a2
dL:
	cP = 0
	if a9 < cP {
		g = t
		h = cP
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	gW = m.G1
	if a9 == 1 {
		goto dM
	}
	gX = 29040
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gW + gX
	mY = m.G34
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, gW+55209, b+48)
	a = m.M
	g = t
	h = cP
	i = c
	goto a
dM:
	gX = 106664
	goto dN
dG:
	hc = 0
	m6 = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	m7 = Fn2728(m, m6, 2)
	a = m.M
	if hc <= m7 {
		goto dO
	}
	iI = bb
	iJ = t
	iK = r
	iL = hc
	iM = c
	goto aF
dH:
	hb = 106664
	goto dI
dO:
	hd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hd {
		s = bb
		z = aF
		goto W
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = he
	if he != 0 {
		s = bb
		z = aF
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = bb
	z = aF
	goto W
dk:
	cW = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cW
	hj = 0
	if cW == hj {
		goto be
	}
	na = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(na)+112))
	if hk == 0 {
		goto be
	}
	cX = -1
	bN = hk
	goto a6
t:
	hs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hs {
		goto bn
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ht
	if ht != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hu {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hu + 1
dP:
	dc = f
	dd = z
	de = L
	df = s
	dg = z
	dh = c
	di = d
	goto ag
dl:
	hp = m.T0[bN].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if hp != 0 {
		bO = K
		aG = hp
		goto dn
	}
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto t
	}
	ne = m.G15
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = Fn2615(m, hq, nf)
	a = m.M
	if ng != 0 {
		goto dQ
	}
	hr = 0
	bk = hr
	bl = 330
	bm = hr
	bn = L
	bo = s
	bp = z
	bq = c
	goto g
a7:
	*(*int32)(unsafe.Add(a, uint32(c0))) = ho + 1
	c1 = c0
	goto a8
dm:
	if hl <= K {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(V+K<<2+16)))
	hn = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hn {
		c1 = cZ
		goto a8
	}
	c0 = cZ
	ho = hn
	goto a7
dQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
do:
	nk = m.Env.PyObject_GetAttr(m, e, hx)
	a = m.M
	u = nk
	goto dp
dr:
	c2 = hB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c2
	if c2 == 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hD = c2
dS:
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hE
	if hE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto Z
dR:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hC {
		goto Z
	}
	hD = hC
	goto dS
dy:
	ia = 0
	ib = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ib {
		bY = ia
		bZ = c
		bg = d
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ib + 1
	bY = ia
	bZ = c
	bg = d
	goto K
dz:
	*(*int32)(unsafe.Add(a, uint32(c))) = hT + 1
	c6 = hS
	goto bg
u:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2712(m, ag, b+192, b+188, b+184)
	a = m.M
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[57])))
	W = Fn2582(m, ny)
	a = m.M
	if W == 0 {
		goto bo
	}
	nz = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nA = m.G32
	if nz == nA {
		goto dT
	}
	h0 = b + 148
	c5 = 0
	bc = W
	h1 = -2147483647
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c5
	h2 = Fn2583(m, bc, h0, h1)
	a = m.M
	Fn2567(m, c5)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h3 {
		goto bp
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = h4
	if h4 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bp:
	if h2 == 0 {
		goto bo
	}
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h5
	nB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, ag, nB, nC, nD)
	a = m.M
	iz = h2
	iA = h5
	goto c4
aa:
	hU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hU {
		goto u
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hV
	if hV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto u
bo:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2567(m, nE)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bd
	nF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2567(m, nF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bd
	nG = m.G34
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = Fn2713(m, ag, nH)
	a = m.M
	if nI == bd {
		goto dV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = h6
	if bR == h6 {
		goto ab
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h7 {
		goto ab
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h8
	if h8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ab:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h9 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h9 + 1
dW:
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, ag, nJ, nK, nL)
	a = m.M
	c6 = 0
	goto bg
dT:
	c3 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hW {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hW + 1
dX:
	hX = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hX {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = hX + 1
dY:
	hY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hY {
		goto bq
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hZ
	if hZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bq:
	h0 = b + 144
	c5 = c4
	bc = c3
	h1 = 2
	goto dU
dV:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, ag, nM, nN, nO)
	a = m.M
	g = 335
	h = bd
	i = c
	goto a
c0:
	nS = m.Env.PyObject_GetAttr(m, ah, ie)
	a = m.M
	O = nS
	goto c1
c2:
	bS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bS
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	il = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < il {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = il + 1
dZ:
	im = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < im {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = im + 1
d0:
	in = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < in {
		goto br
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = io
	if io != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
br:
	ip = 2
	iq = bS
	ir = b + 144
	be = c7
	goto c3
bG:
	ob = m.G5
	oc = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[26])))
	od = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if S != ob {
		goto d1
	}
	if b2 == 0 {
		goto d2
	}
	oe = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, e, b1)
	a = m.M
	b3 = oe
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b3
	if b3 != 0 {
		p = b3
		l = b
		goto b
	}
	iU = 0
	P = iU
	Q = 287
	R = iU
	goto c
d1:
	if b2 == 0 {
		goto d4
	}
	og = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, e, b1)
	a = m.M
	A = og
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = A
	iV = 0
	iW = 289
	if A != 0 {
		goto bW
	}
	b4 = iW
	b5 = iV
	goto n
d2:
	of = m.Env.PyObject_GetAttr(m, e, b1)
	a = m.M
	b3 = of
	goto d3
d4:
	oh = m.Env.PyObject_GetAttr(m, e, b1)
	a = m.M
	A = oh
	goto d5
an:
	if iY == 0 {
		goto d6
	}
	oj = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	if oj != 0 {
		ok = Fn2741(m, A, S)
		a = m.M
		aJ = ok
		goto ao
	}
d6:
	ol = Fn2742(m, A, S)
	a = m.M
	aJ = ol
	goto ao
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
	Fn5720(m, ix+19043, 168, ix+1906)
	a = m.M
	eP = b
	eQ = iw
m:
	m.G0 = eP + 128
	return eQ
cs:
	iy = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[58])))
	ga = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[59])))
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
	iC = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[60])))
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
	Fn5720(m, se+19043, fU, se+1906)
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
	qE = 29040
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qD + qE
	yW = m.G34
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	yY = m.Env.PyErr_Format(m, yX, qD+55209, b+80)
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
	pM = 29040
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pL + pM
	yS = m.G34
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	yU = m.Env.PyErr_Format(m, yT, pL+55209, b+32)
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
	Fn5720(m, ph+19043, 170, ph+1906)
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
	iG = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[61])))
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
	tg = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[58])))
	gb = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[59])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[62])))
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
	iQ = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[63])))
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
	tt = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[58])))
	gc = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[59])))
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
	iW = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[64])))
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
	i0 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[65])))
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
	tG = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[58])))
	ge = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[59])))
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
	i6 = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[66])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[67])))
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
	j2 = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[68])))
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
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[69])))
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
	ux = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[58])))
	gu = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[70])))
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
	t1 = m.Env.PyErr_Format(m, t0, tY+106128, b+48)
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
	jp = 29040
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jo + jp
	t2 = m.G34
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	t4 = m.Env.PyErr_Format(m, t3, jo+55209, b+64)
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
	jp = 106664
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
	uZ = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[58])))
	gD = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[71])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[68])))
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
	kx = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[72])))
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
	kE = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[68])))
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
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[73])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[68])))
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
	vn = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[58])))
	gN = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[59])))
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
	lC = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[64])))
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
	ma = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[68])))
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
	wM = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[58])))
	g0 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[74])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[75])))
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
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[76])))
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
	wE = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[76])))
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
	w7 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[58])))
	ha = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[77])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[78])))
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
	w0 = m.Env.PyErr_Format(m, wZ, wX+106128, b)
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
	mT = 29040
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mS + mT
	w1 = m.G34
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	w3 = m.Env.PyErr_Format(m, w2, mS+55209, b+16)
	a = m.M
	fr = mR
	fs = g5
	goto n
fd:
	mT = 106664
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
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[79])))
	xh = m.Env.PyDict_SetItem(m, s, xg, aa)
	a = m.M
	if xh < hd {
		ht = de
		hu = hd
		goto R
	}
	xi = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[80])))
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
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[81])))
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
	nE = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[68])))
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
	xu = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[73])))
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
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[82])))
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
	xF = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[83])))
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
	n0 = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[84])))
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
	n9 = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[84])))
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
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[84])))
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
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[85])))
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
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[86])))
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
	or = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[58])))
	if oq == 0 {
		goto fO
	}
	yd = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[87])))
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
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[88])))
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
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[89])))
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
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[89])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[90])))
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
	yt = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[58])))
	hm = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[87])))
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
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[86])))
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
	pM = 106664
	goto cF
cB:
	qE = 106664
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
	rv = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[91])))
	fo = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[92])))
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
	wE = m.Env.PyErr_Format(m, wD, wB+55209, b+32)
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
	hh = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[91])))
	if hd == 0 {
		goto cy
	}
	rB = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[94])))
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
	hl = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[95])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[93])))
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
	hp = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[96])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[97])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[91])))
	if hN == 0 {
		goto cQ
	}
	rX = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[94])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[98])))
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
	kO = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[99])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[100])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[101])))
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
	fy = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[102])))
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
	io = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[103])))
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
	hZ = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[96])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[97])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[91])))
	if iu == 0 {
		goto c1
	}
	sn = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[102])))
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
	iB = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[103])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[96])))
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
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[104])))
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
	iR = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[105])))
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
	sT = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[91])))
	fH = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[100])))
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
	i5 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[96])))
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
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[104])))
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
	je = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[101])))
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
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[102])))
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
	jh = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[99])))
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
	jj = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[96])))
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
	jm = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[106])))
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
	jv = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[106])))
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
	jA = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[96])))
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
	jC = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[107])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[108])))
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
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[94])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[109])))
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
	ko = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[110])))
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
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[102])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[110])))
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
	kB = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[96])))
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
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[104])))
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
	kK = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[101])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[111])))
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
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[94])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[109])))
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
	ls = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[112])))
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
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[113])))
	am = Fn6228(m, um)
	a = m.M
	if am == 0 {
		goto ao
	}
	un = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[113])))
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
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[102])))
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
	lM = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[96])))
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
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[104])))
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
	uz = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uz
	lW = 0
	uA = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[115])))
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
	lZ = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[116])))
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
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[117])))
	G = Fn6228(m, uG)
	a = m.M
	if G == 0 {
		goto ap
	}
	uH = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[116])))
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
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[118])))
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
	mQ = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[119])))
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
	gK = u0 + 29040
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
	uW = m.Env.PyErr_Format(m, uV, uT+106128, b)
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
	mw = 29040
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mv + mw
	uX = m.G34
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = m.Env.PyErr_Format(m, uY, mv+55209, b+16)
	a = m.M
	cT = gb
	cU = mu
	cV = c
	cW = d
	goto k
fn:
	mw = 106664
	goto fo
fi:
	u2 = m.G1
	bJ = m.T0[ej].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bJ == 0 {
		gK = u2 + 106664
		gL = mH
		gM = 1
		goto G
	}
	u3 = m.G1
	cO = m.T0[ej].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if cO == 0 {
		gK = u3 + 29040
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
	mW = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[120])))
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
	m2 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[121])))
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
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[94])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[109])))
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
	no = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[122])))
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
	nv = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[96])))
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
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[102])))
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
	nx = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[123])))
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
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[102])))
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
	oB = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[124])))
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
	nJ = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[125])))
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
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[102])))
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
	nN = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[112])))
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
	nR = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[96])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[123])))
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
	nY = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[124])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[126])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[127])))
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
	oD = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[122])))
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
	oI = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[128])))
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
	oL = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[99])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[129])))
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
	ww = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[94])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[109])))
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
	p6 = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[99])))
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
	p8 = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[130])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[131])))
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
	wU = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[91])))
	g1 = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[94])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[109])))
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
