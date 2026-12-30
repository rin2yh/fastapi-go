//go:build !arm64 && !amd64

package p24

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p23"
	"unsafe"
)

func Fn2420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var rz, c, rA, gO, rB, gP, rC, rD, P, rE, gQ, rF, gR, rG, rH, n int32
	var gS, gT, rI, gU, rJ, gV, rK, rL, T, gW, rM, fi, rN, bL, gX, gY int32
	var rO, rP, rQ, gZ, Y, rR, g0, rS, g1, rT, rU, a7, U, rV, rW, fj int32
	var fk, g2, g3, g4, g5, a8, bM, g6, g7, rX, rY, g8, f, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, rZ, r0, hi, a9, hj, hk, hl, hm, r1, r2 int32
	var hn, ba, ho, hp, hq, hr, r3, r4, hs, bb, ht, hu, hv, hw, r5, r6 int32
	var bc, bd, hx, hy, r7, hz, r8, fl, r9, bN, hA, hB, sa, sb, sc, sd int32
	var se, hC, fm, sf, hD, sg, hE, sh, j, si, hF, sj, fn, sk, bO, hG int32
	var hH, sl, sm, sn, so, sp, hI, fo, sq, hJ, sr, hK, ss, d, st, hL int32
	var su, fp, sv, bP, hM, hN, sw, sx, sy, sz, sA, hO, fq, sB, hP, sC int32
	var hQ, sD, k, sE, hR, sF, fr, sG, bQ, hS, hT, sH, sI, sJ, sK, sL int32
	var hU, fs, sM, hV, sN, hW, sO, l, sP, ft, hX, sQ, sR, dO, sS, fu int32
	var hY, sT, sU, fv, hZ, h0, fw, be, aD, sV, sW, sX, dP, fx, fy, b int32
	var g, e, p, af, h, i, h1, h2, h3, h4, h5, sY, sZ, s0, s1, q int32
	var fz, h6, h7, h8, s2, fA, s3, bR, h9, ia, s4, s5, s6, ib, s7, ic int32
	var s8, id, s9, ta, ie, ig, tb, ih, tc, ii, td, te, ij, ik, il, aE int32
	var im, in, io, tf, ip, tg, fB, th, bS, iq, ir, ti, tj, tk, is, aF int32
	var it, iu, iv, iw, tl, tm, tn, to, ix, iy, iz, tp, tq, bT, bU, iA int32
	var iB, fC, fD, iC, iD, at, dQ, dR, aG, fE, dS, iE, iF, iG, iH, fF int32
	var iI, iJ, iK, tr, ts, iL, fG, tt, iM, iN, tu, tv, tw, tx, ty, tz int32
	var tA, tB, tC, fH, tD, bV, iO, iP, tE, tF, tG, iQ, aH, iR, iS, iT int32
	var iU, iV, iW, tH, tI, G, iX, iY, dT, iZ, i0, tJ, i1, i2, tK, tL int32
	var tM, tN, tO, i3, i4, tP, fI, tQ, bW, i5, i6, tR, tS, tT, i7, aI int32
	var i8, i9, ja, jb, fJ, jc, jd, je, tU, tV, jf, jg, jh, ji, jj, o int32
	var tW, jk, jl, tX, tY, tZ, t0, jm, t1, jn, t2, t3, t4, ag, t5, jo int32
	var jp, t6, t7, au, jq, t8, t9, jr, ua, ub, js, jt, ju, jv, jw, Z int32
	var jx, jy, jz, jA, uc, jB, ud, jC, ue, uf, X, jD, jE, ug, uh, dU int32
	var jF, fK, jG, jH, jI, jJ, jK, jL, ui, uj, av, uk, ul, fL, fM, jM int32
	var jN, jO, jP, dV, bf, jQ, jR, um, aJ, jS, bX, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, j4, j5, un, fN, j6, j7, j8, uo, up, bY int32
	var bZ, j9, ka, fO, fP, kb, kc, aw, dW, dX, aK, kd, dY, ke, kf, kg int32
	var kh, ki, kj, kk, uq, ur, b0, b1, kl, km, fQ, fR, kn, ko, ax, dZ int32
	var d0, aL, fS, d1, kp, kq, kr, ks, kt, ku, kv, kw, us, ut, bg, fT int32
	var kx, ky, kz, uu, uv, uw, ux, uy, uz, uA, uB, kA, kB, kC, uC, uD int32
	var b2, b3, kD, kE, fU, fV, kF, kG, ay, d2, d3, aM, kH, d4, kI, kJ int32
	var kK, kL, kM, kN, kO, kP, kQ, kR, kS, uE, bh, aN, fW, fX, kT, kU int32
	var kV, kW, uF, uG, bi, fY, kX, kY, kZ, uH, uI, uJ, uK, uL, uM, uN int32
	var uO, k0, k1, uP, bj, ah, k2, k3, k4, k5, uQ, uR, uS, uT, ai, k6 int32
	var k7, k8, uU, fZ, uV, b4, k9, la, uW, uX, uY, lb, aO, lc, ld, le int32
	var lf, lg, lh, li, uZ, u0, b5, b6, lj, lk, f0, f1, ll, lm, az, d5 int32
	var d6, aP, f2, d7, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, u1 int32
	var f3, u2, b7, ly, lz, u3, u4, u5, lA, b8, lB, lC, lD, u6, u7, lE int32
	var f4, u8, lF, lG, u9, va, vb, vc, vd, ve, vf, vg, lH, lI, vh, aa int32
	var lJ, lK, lL, lM, vi, f5, vj, b9, lN, lO, vk, vl, vm, lP, ca, lQ int32
	var lR, lS, f6, lT, lU, vn, vo, cb, lV, lW, lX, lY, lZ, l3, vp, vq int32
	var cc, l4, l5, l6, l7, l8, H, vr, l9, ma, vs, vt, vu, vv, vw, mb int32
	var f7, f8, mc, md, vx, vy, cd, ce, me, mf, f9, ga, mg, mh, aA, aQ int32
	var d8, d9, mi, ea, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, vz, gb int32
	var vA, cf, mt, mu, vB, vC, vD, mv, cg, mw, mx, my, mz, vE, eb, mA int32
	var vF, vG, vH, vI, mB, vJ, mC, mD, vK, vL, vM, vN, vO, mE, gc, gd int32
	var vP, vQ, ab, vR, mF, vS, vT, bk, vU, vV, bl, mG, mH, vW, vX, ge int32
	var gf, mI, mJ, mK, mL, ec, bm, mM, mN, vY, aR, mO, ch, mP, mQ, mR int32
	var mS, mT, mU, gg, mV, mW, mX, mY, mZ, m0, m1, vZ, v0, ci, cj, m2 int32
	var m3, gh, gi, m4, m5, aB, ed, ee, aS, m6, ef, m7, m8, m9, na, nb int32
	var nc, nd, ne, nf, gj, ng, nh, ni, v1, v2, ck, cl, nj, nk, gk, gl int32
	var nl, nm, aT, cm, eg, eh, ei, nn, no, np, nq, nr, v3, v4, cn, co int32
	var ns, nt, gm, gn, nu, nv, aC, ej, ek, aU, gp, el, nw, nx, ny, nz int32
	var gq, nA, nB, nC, v5, v6, nD, gr, v7, nE, nF, v8, v9, wa, wb, wc int32
	var wd, we, wf, nG, nH, nI, wg, wh, cp, cq, nJ, nK, gs, gt, nL, nM int32
	var aV, cr, em, en, eo, nN, nO, nP, nQ, nR, nS, nT, nU, nV, wi, ac int32
	var nW, nX, nY, wj, gu, wk, cs, nZ, n0, wl, wm, wn, n1, ct, n2, n3 int32
	var Q, R, S, gv, ad, n4, n5, n6, wo, gw, wp, cu, n7, n8, wq, wr int32
	var ws, n9, cv, oa, ob, wt, oc, wu, od, wv, oe, of, og, oh, oi, oj int32
	var ww, wx, aj, wy, gx, wz, ok, wA, wB, wC, wD, aW, ol, wE, wF, gy int32
	var gz, om, on, oo, op, ep, bn, oq, or, wG, aX, os, cw, ot, ou, ov int32
	var ow, ox, oy, gA, oz, oA, oB, gB, gC, gD, gE, gF, gG, oC, oD, oE int32
	var gH, wH, oF, wI, oG, oH, oI, oJ, wJ, oK, wK, oL, wL, gI, wM, cx int32
	var oM, oN, wN, wO, wP, wQ, wR, oO, ak, wS, oP, wT, oQ, wU, wV, ae int32
	var wW, oR, oS, oT, wX, wY, bo, gJ, oU, oV, oW, wZ, w0, w1, w2, w3 int32
	var w4, w5, w6, oX, oY, w7, bp, w8, cy, cz, cA, cB, cC, oZ, o0, o1 int32
	var o2, o3, o4, bq, br, bs, bt, bu, bv, bw, o5, o6, o7, bx, w9, xa int32
	var gK, gL, o8, o9, pa, pb, cD, by, pc, pd, pe, V, pf, pg, ph, pi int32
	var pj, pk, pl, xb, pm, pn, po, xc, pp, pq, xd, xe, W, pr, ps, xf int32
	var pt, xg, xh, pu, gM, xi, pv, pw, xj, xk, xl, xm, xn, xo, xp, xq int32
	var px, py, xr, al, xs, pz, pA, pB, xt, pC, pD, am, an, ao, ap, aq int32
	var ar, as, J, K, L, N, O, I, pE, xu, xv, bz, gN, pF, pG, pH int32
	var xw, xx, xy, xz, xA, xB, xC, xD, pI, pJ, xE, bA, cE, pK, pL, pM int32
	var pN, pO, eq, er, es, et, eu, ev, ew, pP, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2 int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, p3, p4, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, p5, p6, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, p7, p8, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, p9, qa, qb int32
	var qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH int32
	var qI, qJ, qK, qL, qM, qN, qO, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, dz, r, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, qP, dA, dB, qQ, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5 int32
	var q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri int32
	var xF, xG, rj, rk, xH, xI, rl, rm, xJ, xK, rn, ro, xL, xM, rp, rq int64
	var xN, xO, rr, rs, xP, xQ, rt, ru, xR, xS, rv, rw, xT, xU, rx, ry int64
	var xV, xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6, x7 float64
	rz = m.G0
	c = rz - 32
	m.G0 = c
	rA = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[0])))
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(rB)+72))
	if gP == 0 {
		goto cz
	}
	rC = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, l0, gO)
	a = m.M
	P = rC
cA:
	if P != 0 {
		goto cB
	}
	gS = 0
	gT = 882
cC:
	qd = gS
	qe = gT
	qf = 0
cD:
	qg = qd
	qh = qe
	qi = qf
	qj = 0
cE:
	qk = 0
	ql = qg
	qm = qh
	qn = qi
	qo = qj
	qp = qk
	qq = qk
cF:
	qr = ql
	qs = qm
	qt = qn
	qu = qo
	qv = qp
	qw = qq
	qx = 0
cG:
	qy = qr
	qz = qs
	qA = qt
	qB = qu
	qC = qv
	qD = qw
	qE = qx
	qF = 0
cH:
	qG = qy
	qH = qz
	qI = qA
	qJ = qB
	qK = qC
	qL = qD
	qM = qE
	qN = qF
	qO = 0
cI:
	bB = 0
	bC = qG
	bD = qH
	bE = qI
	bF = qJ
	bG = qK
	bH = qL
	bI = qM
	bJ = qN
	bK = qO
i:
	dz = 0
	r = bB
	s = bC
	t = bD
	u = bE
	v = bF
	w = bG
	x = bH
	y = bI
	z = bJ
	A = bK
	B = dz
	C = dz
	D = dz
	E = dz
	F = dz
a:
	qP = m.G1
	Fn2215(m, qP+42788, t, qP+741)
	a = m.M
	dA = r
	dB = s
	qQ = 0
	dC = u
	dD = v
	dE = w
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
cJ:
	if dB == 0 {
		goto y
	}
	qR = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < qR {
		goto y
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = qS
	if qS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
y:
	if dC == 0 {
		goto z
	}
	qT = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < qT {
		goto z
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = qU
	if qU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
z:
	if dD == 0 {
		goto A
	}
	qV = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < qV {
		goto A
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = qW
	if qW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
A:
	if dE == 0 {
		goto B
	}
	qX = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < qX {
		goto B
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = qY
	if qY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
B:
	if dF == 0 {
		goto C
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < qZ {
		goto C
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = q0
	if q0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
C:
	if dG == 0 {
		goto D
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < q1 {
		goto D
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = q2
	if q2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
D:
	if dH == 0 {
		goto E
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < q3 {
		goto E
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = q4
	if q4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
E:
	if dI == 0 {
		goto F
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < q5 {
		goto F
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = q6
	if q6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
F:
	if dA == 0 {
		goto G
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < q7 {
		goto G
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = q8
	if q8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
G:
	if dJ == 0 {
		goto H
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < q9 {
		goto H
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ra
	if ra != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
H:
	if dK == 0 {
		goto I
	}
	rb = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < rb {
		goto I
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = rc
	if rc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
I:
	if dL == 0 {
		goto J
	}
	rd = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < rd {
		goto J
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = re
	if re != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
J:
	if dM == 0 {
		goto K
	}
	rf = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < rf {
		goto K
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = rg
	if rg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
K:
	if dN == 0 {
		goto L
	}
	rh = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < rh {
		goto L
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ri
	if ri != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
L:
	m.G0 = c + 32
	return qQ
cz:
	rD = m.Env.PyObject_GetAttr(m, l0, gO)
	a = m.M
	P = rD
	goto cA
cK:
	rI = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[1])))
	rJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if gV == 0 {
		goto cL
	}
	rK = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, l0, gU)
	a = m.M
	T = rK
cM:
	if T != 0 {
		goto cN
	}
	qd = P
	qe = 884
	qf = n
	goto cD
cB:
	rE = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[2])))
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(rF)+72))
	if gR == 0 {
		goto cO
	}
	rG = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, l0, gQ)
	a = m.M
	n = rG
cP:
	if n != 0 {
		goto cK
	}
	gS = P
	gT = 883
	goto cC
cO:
	rH = m.Env.PyObject_GetAttr(m, l0, gQ)
	a = m.M
	n = rH
	goto cP
cL:
	rL = m.Env.PyObject_GetAttr(m, l0, gU)
	a = m.M
	T = rL
	goto cM
cN:
	gW = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[3])))
	fi = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[4])))
	rN = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, rM, fi, rN)
	a = m.M
	if bL == 0 {
		goto cQ
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gX {
		Y = bL
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = gX + 1
	Y = bL
at:
	rR = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[5])))
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(rS)+72))
	if g1 == 0 {
		goto cR
	}
	rT = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, l0, g0)
	a = m.M
	a7 = rT
cS:
	if a7 != 0 {
		goto cT
	}
	U = 0
	ex = U
	ey = P
	ez = 885
	eA = T
	eB = Y
	eC = U
	eD = U
	eE = U
	eF = U
	eG = U
	eH = U
	eI = U
	eJ = U
	eK = U
	eL = U
	eM = U
	eN = U
cU:
	p3 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < p3 {
		cO = ex
		cP = ey
		cQ = ez
		cR = eA
		cS = eC
		cT = eD
		cU = eE
		cV = eF
		cW = eG
		cX = eH
		cY = eI
		cZ = eJ
		c0 = eK
		c1 = eL
		c2 = eM
		c3 = eN
		goto M
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = p4
	if p4 != 0 {
		cO = ex
		cP = ey
		cQ = ez
		cR = eA
		cS = eC
		cT = eD
		cU = eE
		cV = eF
		cW = eG
		cX = eH
		cY = eI
		cZ = eJ
		c0 = eK
		c1 = eL
		c2 = eM
		c3 = eN
		goto M
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	cO = ex
	cP = ey
	cQ = ez
	cR = eA
	cS = eC
	cT = eD
	cU = eE
	cV = eF
	cW = eG
	cX = eH
	cY = eI
	cZ = eJ
	c0 = eK
	c1 = eL
	c2 = eM
	c3 = eN
M:
	if c2 == 0 {
		dk = cO
		dl = cP
		dm = cQ
		dn = cR
		do = cS
		dp = cT
		dq = cU
		dr = cV
		ds = cW
		dt = cX
		du = cY
		dv = cZ
		dw = c0
		dx = c1
		dy = c3
		goto N
	}
	c4 = cO
	c5 = cP
	c6 = cQ
	c7 = cR
	c8 = cS
	c9 = cT
	da = cU
	db = cV
	dc = cW
	dd = cX
	de = cY
	df = cZ
	dg = c0
	dh = c1
	di = c2
	dj = c3
au:
	p5 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < p5 {
		dk = c4
		dl = c5
		dm = c6
		dn = c7
		do = c8
		dp = c9
		dq = da
		dr = db
		ds = dc
		dt = dd
		du = de
		dv = df
		dw = dg
		dx = dh
		dy = dj
		goto N
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = p6
	if p6 != 0 {
		dk = c4
		dl = c5
		dm = c6
		dn = c7
		do = c8
		dp = c9
		dq = da
		dr = db
		ds = dc
		dt = dd
		du = de
		dv = df
		dw = dg
		dx = dh
		dy = dj
		goto N
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	dk = c4
	dl = c5
	dm = c6
	dn = c7
	do = c8
	dp = c9
	dq = da
	dr = db
	ds = dc
	dt = dd
	du = de
	dv = df
	dw = dg
	dx = dh
	dy = dj
N:
	if dy == 0 {
		r = dk
		s = dl
		t = dm
		u = n
		v = dn
		w = do
		x = dp
		y = dq
		z = dr
		A = ds
		B = dt
		C = du
		D = dv
		E = dw
		F = dx
		goto a
	}
	eO = dk
	eP = dl
	eQ = dm
	eR = dn
	eS = do
	eT = dp
	eU = dq
	eV = dr
	eW = ds
	eX = dt
	eY = du
	eZ = dv
	e0 = dw
	e1 = dx
	e2 = dy
cV:
	p7 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < p7 {
		r = eO
		s = eP
		t = eQ
		u = n
		v = eR
		w = eS
		x = eT
		y = eU
		z = eV
		A = eW
		B = eX
		C = eY
		D = eZ
		E = e0
		F = e1
		goto a
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = p8
	if p8 != 0 {
		r = eO
		s = eP
		t = eQ
		u = n
		v = eR
		w = eS
		x = eT
		y = eU
		z = eV
		A = eW
		B = eX
		C = eY
		D = eZ
		E = e0
		F = e1
		goto a
	}
	e3 = eO
	e4 = eP
	e5 = eQ
	e6 = eR
	e7 = eS
	e8 = eT
	e9 = eU
	fa = eV
	fb = eW
	fc = eX
	fd = eY
	fe = eZ
	ff = e0
	fg = e1
	fh = e2
O:
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
	r = e3
	s = e4
	t = e5
	u = n
	v = e6
	w = e7
	x = e8
	y = e9
	z = fa
	A = fb
	B = fc
	C = fd
	D = fe
	E = ff
	F = fg
	goto a
av:
	qg = P
	qh = 885
	qi = n
	qj = T
	goto cE
cQ:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto cW
	}
	rO = m.G15
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_GivenExceptionMatches(m, gY, rP)
	a = m.M
	if rQ == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	gZ = Fn2218(m, fi)
	a = m.M
	if gZ == 0 {
		goto av
	}
	Y = gZ
	goto at
cR:
	rU = m.Env.PyObject_GetAttr(m, l0, g0)
	a = m.M
	a7 = rU
	goto cS
aw:
	bB = bc
	bC = P
	bD = 891
	bE = n
	bF = T
	bG = f
	bH = qc
	bI = ba
	bJ = bb
	bK = bd
	goto i
ax:
	bB = bc
	bC = P
	bD = 893
	bE = n
	bF = T
	bG = f
	bH = j
	bI = qb
	bJ = bb
	bK = bd
	goto i
ay:
	bB = bc
	bC = P
	bD = 895
	bE = n
	bF = T
	bG = f
	bH = j
	bI = d
	bJ = qa
	bK = bd
	goto i
az:
	bB = bc
	bC = P
	bD = 897
	bE = n
	bF = T
	bG = f
	bH = j
	bI = d
	bJ = k
	bK = p9
	goto i
aA:
	r = b
	s = g
	t = 912
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
cT:
	rV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	rW = m.G28
	if rV == rW {
		goto cX
	}
	a8 = 0
	bM = Y
	g6 = c + 20
	g7 = -2147483646
cY:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a7
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = rY
	g8 = 0
	f = Fn2205(m, bM, g6, g7, g8)
	a = m.M
	if a8 == g8 {
		goto P
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g9 {
		goto P
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ha
	if ha != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
P:
	hb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hb {
		goto aB
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hc
	if hc != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aB:
	hd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hd {
		goto aC
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = he
	if he != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aC:
	if f != 0 {
		goto cZ
	}
	hf = 0
	ql = P
	qm = 885
	qn = n
	qo = T
	qp = hf
	qq = hf
	goto cF
cX:
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < g2 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = g2 + 1
c0:
	g3 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < g3 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = g3 + 1
c1:
	g4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g4 {
		goto aD
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g5
	if g5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aD:
	a8 = fk
	bM = fj
	g6 = c + 16
	g7 = 3
	goto cY
cZ:
	hg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hg {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hg + 1
c2:
	hh = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = rZ
	r0 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	hi = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, r0, c+16, int32(-2147483646), hi)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hj {
		goto aE
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hk
	if hk != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aE:
	if a9 == 0 {
		qr = P
		qs = 886
		qt = n
		qu = T
		qv = f
		qw = 0
		qx = hi
		goto cG
	}
	hl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hl {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hl + 1
c3:
	hm = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	hn = 0
	ba = m.Env.PyObject_VectorcallMethod(m, r2, c+16, int32(-2147483646), hn)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ho {
		goto aF
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hp
	if hp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	if ba == 0 {
		qy = P
		qz = 887
		qA = n
		qB = T
		qC = f
		qD = a9
		qE = 0
		qF = hn
		goto cH
	}
	hq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hq {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hq + 1
c4:
	hr = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	hs = 0
	bb = m.Env.PyObject_VectorcallMethod(m, r4, c+16, int32(-2147483646), hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ht {
		goto aG
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hu
	if hu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	if bb == 0 {
		qG = P
		qH = 888
		qI = n
		qJ = T
		qK = f
		qL = a9
		qM = ba
		qN = 0
		qO = hs
		goto cI
	}
	hv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hv {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hv + 1
c5:
	hw = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r5
	r6 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	bc = 0
	bd = m.Env.PyObject_VectorcallMethod(m, r6, c+16, int32(-2147483646), bc)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hx {
		goto aH
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hy
	if hy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aH:
	if bd == 0 {
		bB = bc
		bC = P
		bD = 889
		bE = n
		bF = T
		bG = f
		bH = a9
		bI = ba
		bJ = bb
		bK = 0
		goto i
	}
	r7 = m.G5
	if a9 != r7 {
		j = a9
		goto c6
	}
	hz = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[3])))
	fl = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[12])))
	r9 = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, r8, fl, r9)
	a = m.M
	if bN == 0 {
		goto c7
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hA {
		fm = bN
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = hA + 1
	fm = bN
aI:
	sf = m.G5
	hD = *(*int32)(unsafe.Add(a, uint32(sf)))
	if 1073741823 < hD {
		goto aJ
	}
	sg = m.G5
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(sg))) = hE
	if hE != 0 {
		goto aJ
	}
	sh = m.G5
	m.Env.X_Py_Dealloc(m, sh)
	a = m.M
aJ:
	j = fm
c6:
	si = m.G5
	if ba != si {
		d = ba
		goto c8
	}
	hF = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[3])))
	fn = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[13])))
	sk = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, sj, fn, sk)
	a = m.M
	if bO == 0 {
		goto c9
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hG {
		fo = bO
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hG + 1
	fo = bO
aK:
	sq = m.G5
	hJ = *(*int32)(unsafe.Add(a, uint32(sq)))
	if 1073741823 < hJ {
		goto aL
	}
	sr = m.G5
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(sr))) = hK
	if hK != 0 {
		goto aL
	}
	ss = m.G5
	m.Env.X_Py_Dealloc(m, ss)
	a = m.M
aL:
	d = fo
c8:
	st = m.G5
	if bb != st {
		k = bb
		goto da
	}
	hL = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[3])))
	fp = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[13])))
	sv = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, su, fp, sv)
	a = m.M
	if bP == 0 {
		goto db
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hM {
		fq = bP
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hM + 1
	fq = bP
aM:
	sB = m.G5
	hP = *(*int32)(unsafe.Add(a, uint32(sB)))
	if 1073741823 < hP {
		goto aN
	}
	sC = m.G5
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(sC))) = hQ
	if hQ != 0 {
		goto aN
	}
	sD = m.G5
	m.Env.X_Py_Dealloc(m, sD)
	a = m.M
aN:
	k = fq
da:
	sE = m.G5
	if bd != sE {
		l = bd
		goto dc
	}
	hR = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[3])))
	fr = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[12])))
	sG = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, sF, fr, sG)
	a = m.M
	if bQ == 0 {
		goto dd
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hS {
		fs = bQ
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hS + 1
	fs = bQ
aO:
	sM = m.G5
	hV = *(*int32)(unsafe.Add(a, uint32(sM)))
	if 1073741823 < hV {
		goto aP
	}
	sN = m.G5
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(sN))) = hW
	if hW != 0 {
		goto aP
	}
	sO = m.G5
	m.Env.X_Py_Dealloc(m, sO)
	a = m.M
aP:
	l = fs
dc:
	sP = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[14])))
	hX = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < hX {
		dO = ft
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = hX + 1
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[14])))
	dO = sR
de:
	sS = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[15])))
	hY = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < hY {
		fv = fu
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = hY + 1
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[15])))
	fv = sU
df:
	hZ = 0
	h0 = Fn2421(m, dO, l2)
	a = m.M
	if hZ <= h0 {
		goto dg
	}
	fw = 0
	r = dO
	s = P
	t = 901
	u = n
	v = T
	w = f
	x = j
	y = d
	z = k
	A = l
	B = fv
	C = hZ
	D = fw
	E = fw
	F = fw
	goto a
c7:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dh
	}
	sa = m.G15
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = m.G5
	sd = m.Env.PyErr_GivenExceptionMatches(m, hB, sb)
	a = m.M
	if sd == 0 {
		qc = sc
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	se = m.G5
	hC = Fn2218(m, fl)
	a = m.M
	if hC == 0 {
		qc = se
		goto aw
	}
	fm = hC
	goto aI
c9:
	hH = m.Env.PyErr_Occurred(m)
	a = m.M
	if hH == 0 {
		goto di
	}
	sl = m.G15
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = m.G5
	so = m.Env.PyErr_GivenExceptionMatches(m, hH, sm)
	a = m.M
	if so == 0 {
		qb = sn
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	sp = m.G5
	hI = Fn2218(m, fn)
	a = m.M
	if hI == 0 {
		qb = sp
		goto ax
	}
	fo = hI
	goto aK
db:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto dj
	}
	sw = m.G15
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.G5
	sz = m.Env.PyErr_GivenExceptionMatches(m, hN, sx)
	a = m.M
	if sz == 0 {
		qa = sy
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	sA = m.G5
	hO = Fn2218(m, fp)
	a = m.M
	if hO == 0 {
		qa = sA
		goto ay
	}
	fq = hO
	goto aM
dd:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT == 0 {
		goto dk
	}
	sH = m.G15
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = m.G5
	sK = m.Env.PyErr_GivenExceptionMatches(m, hT, sI)
	a = m.M
	if sK == 0 {
		p9 = sJ
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	sL = m.G5
	hU = Fn2218(m, fr)
	a = m.M
	if hU == 0 {
		p9 = sL
		goto az
	}
	fs = hU
	goto aO
dg:
	be = c + 20
	aD = c + 16 | 4
	sV = m.G5
	sW = m.G12
	sX = m.G11
	dP = base.B2i32(n == sX)
	fx = dP | (base.B2i32(n == sW) | base.B2i32(n == sV))
	fy = 0
	b = dO
	g = P
	e = T
	p = fv
	af = fy
	h = fy
	i = fy
	h1 = h0
dl:
	if h1 == 0 {
		goto dm
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+52))
	h4 = *(*int32)(unsafe.Add(a, uint32(h2)+56))
	if h4 == 0 {
		goto aQ
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	if h5 == 0 {
		goto aQ
	}
	sY = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, l1, b)
	a = m.M
	q = sY
aR:
	fz = 0
	if q != 0 {
		goto dn
	}
	r = b
	s = g
	t = 902
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = af
	D = h
	E = i
	F = fz
	goto a
f:
	if a0 == 0 {
		cO = b
		cP = g
		cQ = aY
		cR = aZ
		cS = f
		cT = j
		cU = d
		cV = k
		cW = l
		cX = a1
		cY = q
		cZ = a2
		c0 = a3
		c1 = a4
		c2 = a5
		c3 = a6
		goto M
	}
	ex = b
	ey = g
	ez = aY
	eA = aZ
	eB = a0
	eC = f
	eD = j
	eE = d
	eF = k
	eG = l
	eH = a1
	eI = q
	eJ = a2
	eK = a3
	eL = a4
	eM = a5
	eN = a6
	goto cU
aS:
	m.Env.X_Py_Dealloc(m, pT)
	a = m.M
	aY = pU
	aZ = pV
	a0 = pW
	a1 = pX
	a2 = pY
	a3 = pZ
	a4 = p0
	a5 = p1
	a6 = p2
	goto f
Q:
	pQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if pQ <= 1073741823 {
		goto do
	}
	aY = cG
	aZ = cH
	a0 = cI
	a1 = cJ
	a2 = cK
	a3 = cL
	a4 = 0
	a5 = cM
	a6 = cN
	goto f
q:
	pP = 0
	cF = eq
	cG = er
	cH = es
	cI = et
	cJ = eu
	cK = ev
	cL = ew
	cM = pP
	cN = pP
	goto Q
aT:
	r = b
	s = g
	t = 917
	u = n
	v = pO
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
dp:
	r = cE
	s = J
	t = 901
	u = n
	v = K
	w = f
	x = j
	y = d
	z = k
	A = l
	B = L
	C = q
	D = N
	E = O
	F = pM
	goto a
R:
	im = Fn2397(m, g, aE)
	a = m.M
	if 0 <= im {
		goto dq
	}
	eq = aE
	er = 905
	es = e
	et = 0
	eu = p
	ev = h
	ew = i
	goto q
dm:
	s7 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[0])))
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	id = *(*int32)(unsafe.Add(a, uint32(s8)+76))
	if id == 0 {
		goto dr
	}
	s9 = m.T0[id].(func(*base.Module, int32, int32, int32) int32)(m, l0, ic, g)
	a = m.M
	ie = s9
ds:
	ig = 0
	if ig <= ie {
		goto dt
	}
	r = b
	s = g
	t = 1024
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = af
	D = h
	E = i
	F = ig
	goto a
aQ:
	if h3 == 0 {
		goto du
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	if sZ != 0 {
		s0 = Fn2223(m, l1, b)
		a = m.M
		q = s0
		goto aR
	}
du:
	s1 = Fn2224(m, l1, b)
	a = m.M
	q = s1
	goto aR
dn:
	if af == 0 {
		goto S
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h6 {
		goto S
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h7
	if h7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
S:
	h8 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[3])))
	fA = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[16])))
	s3 = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, s2, fA, s3)
	a = m.M
	if bR == 0 {
		goto dv
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h9 {
		aE = bR
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = h9 + 1
	aE = bR
	goto R
dv:
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto aU
	}
	s4 = m.G15
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	s6 = m.Env.PyErr_GivenExceptionMatches(m, ia, s5)
	a = m.M
	if s6 != 0 {
		goto dw
	}
	r = b
	s = g
	t = 905
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fz
	goto a
aU:
	ib = Fn2218(m, fA)
	a = m.M
	if ib != 0 {
		aE = ib
		goto R
	}
	r = b
	s = g
	t = 905
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fz
	goto a
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
dr:
	ta = m.Env.PyObject_SetAttr(m, l0, ic, g)
	a = m.M
	ie = ta
	goto ds
dt:
	tb = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[1])))
	tc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(tc)+76))
	if ii == 0 {
		goto dx
	}
	td = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, l0, ih, e)
	a = m.M
	ij = td
dy:
	ik = 0
	if ik <= ij {
		goto dz
	}
	r = b
	s = g
	t = 1025
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = af
	D = h
	E = i
	F = ik
	goto a
dx:
	te = m.Env.PyObject_SetAttr(m, l0, ih, e)
	a = m.M
	ij = te
	goto dy
dz:
	il = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < il {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = il + 1
dA:
	dA = b
	dB = g
	qQ = l2
	dC = n
	dD = e
	dE = f
	dF = j
	dG = d
	dH = k
	dI = l
	dJ = p
	dK = af
	dL = h
	dM = i
	dN = 0
	goto cJ
dq:
	in = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < in {
		goto aV
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = io
	if io != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aV:
	tf = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[3])))
	if im == 0 {
		goto dB
	}
	tg = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[17])))
	th = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, ip, fB, th)
	a = m.M
	if bS == 0 {
		goto dC
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iq {
		aF = bS
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = iq + 1
	aF = bS
aW:
	it = 0
	iu = Fn2397(m, q, aF)
	a = m.M
	if it <= iu {
		goto dD
	}
	eq = aF
	er = 912
	es = e
	et = it
	eu = p
	ev = h
	ew = i
	goto q
b:
	pE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	xu = m.G26
	xv = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[18])))
	if pE != xu {
		goto dE
	}
	gN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if gN&1 == 0 {
		goto dF
	}
	pF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pF {
		cE = bz
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = pF + 1
	cE = bz
aX:
	pK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < pK {
		goto aY
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = pL
	if pL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aY:
	pM = 0
	pN = Fn2421(m, cE, l2)
	a = m.M
	if pM <= pN {
		b = cE
		g = J
		e = K
		p = L
		af = q
		h = N
		i = O
		h1 = pN
		goto dl
	}
	goto dp
d:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	J = an
	K = ao
	L = ap
	N = aq
	O = ar
	I = as
	goto b
T:
	w9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	xa = m.G28
	if w9 == xa {
		goto dG
	}
	cD = ae
	by = 0
	pc = aD
	pd = -2147483645
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = by
	pe = 0
	V = Fn2205(m, cD, pc, pd, pe)
	a = m.M
	if by == pe {
		goto U
	}
	pf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pf {
		goto U
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pg
	if pg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
U:
	ph = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ph {
		goto aZ
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pi
	if pi != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aZ:
	pj = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < pj {
		goto a0
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = pk
	if pk != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a0:
	pl = 0
	xb = m.G11
	if V != 0 {
		goto dI
	}
	r = b
	s = g
	t = 917
	u = n
	v = xb
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = pl
	goto a
r:
	o5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if o5 <= 1073741823 {
		goto dJ
	}
	aY = br
	aZ = bs
	a0 = bt
	a1 = bu
	a2 = h
	a3 = i
	a4 = bv
	a5 = bw
	a6 = 0
	goto f
a1:
	bq = oZ
	br = o0
	bs = o1
	bt = o2
	bu = o3
	bv = o4
	bw = 0
	goto r
j:
	oZ = cy
	o0 = cz
	o1 = cA
	o2 = 0
	o3 = cB
	o4 = cC
	goto a1
a2:
	wH = m.G11
	oF = *(*int32)(unsafe.Add(a, uint32(wH)))
	if 1073741823 < oF {
		goto dK
	}
	wI = m.G11
	*(*int32)(unsafe.Add(a, uint32(wI))) = oF + 1
dK:
	oG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < oG {
		goto a3
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = oH
	if oH != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a3:
	if fx != 0 {
		oK = dP
		goto a4
	}
	oI = 0
	oJ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	wJ = m.G11
	if oI <= oJ {
		oK = oJ
		goto a4
	}
	r = b
	s = g
	t = 916
	u = n
	v = wJ
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = oI
	goto a
dL:
	gG = 0
	Fn2252(m, cw, gG, gG)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if oC <= 1073741823 {
		goto dM
	}
	r = b
	s = g
	t = 914
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = gG
	goto a
a5:
	if gB != 0 {
		bq = gB
		br = gC
		bs = e
		bt = gD
		bu = p
		bv = gE
		bw = gF
		goto r
	}
	aY = gC
	aZ = e
	a0 = gD
	a1 = p
	a2 = h
	a3 = i
	a4 = gE
	a5 = gF
	a6 = 0
	goto f
a6:
	if og == 0 {
		goto a2
	}
	if fx != 0 {
		oj = dP
		goto a7
	}
	oh = 0
	oi = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if oh <= oi {
		oj = oi
		goto a7
	}
	r = b
	s = g
	t = 913
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = oh
	goto a
g:
	if ad != 0 {
		goto dN
	}
	r = b
	s = g
	t = 925
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fF
	goto a
a8:
	r = b
	s = g
	t = 929
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
e:
	vr = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[15])))
	if H == l9 {
		goto a9
	}
	ma = *(*int32)(unsafe.Add(a, uint32(H)+4))
	vs = m.G26
	if ma != vs {
		goto dO
	}
	vt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if vt&-6 != 10 {
		goto dP
	}
	vu = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f7 = base.B2i32(vu != 1)
ba:
	if f7 == 0 {
		goto a9
	}
dP:
	f8 = 0
	mc = Fn2423(m, b, H)
	a = m.M
	if f8 <= mc {
		goto dQ
	}
	Q = b
	R = 944
	S = f8
c:
	r = Q
	s = g
	t = R
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = H
	F = S
	goto a
bb:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	H = l8
	goto e
bc:
	lZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < lZ {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = lZ + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	l3 = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = vp
	vq = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	cc = m.Env.PyObject_VectorcallMethod(m, vq, c+16, int32(-2147483644), int32(0))
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < l4 {
		goto bd
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l5
	if l5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bd:
	if cc != 0 {
		goto dS
	}
	r = b
	s = g
	t = 940
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = i
	F = dT
	goto a
be:
	lT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < lT {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = lT + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	lU = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	cb = m.Env.PyObject_VectorcallMethod(m, vo, c+16, int32(-2147483644), int32(0))
	a = m.M
	lV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < lV {
		goto bf
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = lW
	if lW != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bf:
	if cb != 0 {
		goto dU
	}
	r = b
	s = g
	t = 938
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = i
	F = dT
	goto a
V:
	if f6 == 0 {
		goto bc
	}
	goto be
bg:
	r = b
	s = g
	t = 990
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
W:
	fW = 0
	fX = 1003
	kT = Fn2421(m, aN, l2)
	a = m.M
	if kT < fW {
		cy = aN
		cz = fX
		cA = e
		cB = o
		cC = fW
		goto j
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kU {
		goto bh
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kV
	if kV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bh:
	if kT == 0 {
		goto bi
	}
	kW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	uF = m.G26
	uG = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[18])))
	if kW != uF {
		goto dV
	}
	fY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fY&1 == 0 {
		goto dW
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kX {
		ah = bi
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = kX + 1
	ah = bi
bj:
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+52))
	k4 = *(*int32)(unsafe.Add(a, uint32(k2)+56))
	if k4 == 0 {
		goto bk
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	if k5 == 0 {
		goto bk
	}
	uQ = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, l1, ah)
	a = m.M
	ai = uQ
bl:
	if ai == 0 {
		cy = ah
		cz = fX
		cA = e
		cB = o
		cC = fW
		goto j
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < k6 {
		goto bm
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = k7
	if k7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bm:
	k8 = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[3])))
	fZ = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[17])))
	uV = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, uU, fZ, uV)
	a = m.M
	if b4 == 0 {
		goto dX
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < k9 {
		aO = b4
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = k9 + 1
	aO = b4
bn:
	lc = 0
	ld = Fn2423(m, ai, aO)
	a = m.M
	if lc <= ld {
		goto dY
	}
	bq = aO
	br = fX
	bs = e
	bt = 0
	bu = o
	bv = lc
	bw = ai
	goto r
k:
	if bh != 0 {
		aN = bh
		goto W
	}
	r = b
	s = g
	t = 1003
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = kt
	goto a
dZ:
	kR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ky != 0 {
		goto d0
	}
	kS = kR
d1:
	uE = m.Env.PyLong_FromLong(m, kS+1)
	a = m.M
	bh = uE
	goto k
bo:
	kA = 0
	kB = Fn2423(m, b, l2)
	a = m.M
	if kA <= kB {
		goto d2
	}
	r = b
	s = g
	t = 1013
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = kA
	goto a
bp:
	j6 = 0
	j7 = Fn2423(m, b, o)
	a = m.M
	if j6 <= j7 {
		goto d3
	}
	r = b
	s = g
	t = 998
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = j6
	goto a
X:
	if fN == 0 {
		goto bo
	}
	goto bp
d4:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if iM != 0 {
		goto d5
	}
	j5 = j4
d6:
	un = m.Env.PyLong_FromLong(m, j5+-1)
	a = m.M
	ad = un
	goto g
dB:
	tC = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[21])))
	tD = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, ip, fH, tD)
	a = m.M
	if bV == 0 {
		goto d7
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iO {
		aH = bV
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = iO + 1
	aH = bV
bq:
	iR = 0
	iS = Fn2397(m, g, aH)
	a = m.M
	if iR <= iS {
		goto d8
	}
	cy = aH
	cz = 929
	cA = e
	cB = p
	cC = iR
	goto j
dC:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto d9
	}
	ti = m.G15
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = m.Env.PyErr_GivenExceptionMatches(m, ir, tj)
	a = m.M
	if tk == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d9:
	is = Fn2218(m, fB)
	a = m.M
	if is == 0 {
		goto aA
	}
	aF = is
	goto aW
dD:
	iv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iv {
		goto br
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iw
	if iw != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
br:
	if iu == 0 {
		goto ea
	}
	tl = m.G11
	if e == tl {
		goto bs
	}
	tm = m.G12
	if e == tm {
		goto bs
	}
	tn = m.G5
	if e != tn {
		goto eb
	}
bs:
	to = m.G11
	og = base.B2i32(e == to)
	goto a6
ea:
	iz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iz {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iz + 1
ec:
	tp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tq = m.G28
	if tp == tq {
		goto ed
	}
	at = 0
	dQ = be
	dR = -2147483648
	aG = j
Y:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fE
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	dS = Fn2205(m, aG, dQ, dR, fE)
	a = m.M
	if at == fE {
		goto Z
	}
	iE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iE {
		goto Z
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iF
	if iF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	iG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iG {
		goto bt
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iH
	if iH != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bt:
	fF = 0
	if dS != 0 {
		goto ee
	}
	r = b
	s = g
	t = 924
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fF
	goto a
eb:
	ix = 0
	iy = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ix <= iy {
		og = iy
		goto a6
	}
	r = b
	s = g
	t = 913
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = ix
	goto a
ed:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iA {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = iA + 1
ef:
	iB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iB {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = iB + 1
eg:
	fC = 1
	fD = c + 16
	iC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iC {
		at = bU
		dQ = fD
		dR = fC
		aG = bT
		goto Y
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iD
	if iD != 0 {
		at = bU
		dQ = fD
		dR = fC
		aG = bT
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	at = bU
	dQ = fD
	dR = fC
	aG = bT
	goto Y
ee:
	iI = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < iI {
		goto bu
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = iJ
	if iJ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bu:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tr = m.G26
	ts = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[18])))
	if iK != tr {
		goto eh
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fG&1 == 0 {
		goto ei
	}
	tt = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	ad = tt
	goto g
eh:
	tz = m.G27
	if iK != tz {
		goto ej
	}
	xV = *(*float64)(unsafe.Add(a, uint32(b)+8))
	tA = m.Env.PyFloat_FromDouble(m, base.F64_add(xV, float64(-1)))
	a = m.M
	ad = tA
	goto g
ei:
	iM = fG & 2
	iN = int32(uint32(fG) >> 3)
	if iN == 1 {
		goto d4
	}
	if iN != 2 {
		goto ek
	}
	xF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	xG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	rj = xF<<30 | xG
	if iM != 0 {
		goto el
	}
	rk = rj
em:
	tu = m.Env.PyLong_FromLongLong(m, rk+-1)
	a = m.M
	ad = tu
	goto g
ek:
	tv = m.G26
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+48))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+4))
	ty = m.T0[tx].(func(*base.Module, int32, int32) int32)(m, b, iL)
	a = m.M
	ad = ty
	goto g
el:
	rk = 0 - rj
	goto em
ej:
	tB = m.Env.PyNumber_InPlaceSubtract(m, b, iL)
	a = m.M
	ad = tB
	goto g
d7:
	iP = m.Env.PyErr_Occurred(m)
	a = m.M
	if iP == 0 {
		goto en
	}
	tE = m.G15
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = m.Env.PyErr_GivenExceptionMatches(m, iP, tF)
	a = m.M
	if tG == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	iQ = Fn2218(m, fH)
	a = m.M
	if iQ == 0 {
		goto a8
	}
	aH = iQ
	goto bq
d8:
	iT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iT {
		goto bv
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iU
	if iU != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bv:
	if iS == 0 {
		goto eo
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iV {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iV + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	iW = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tH
	tI = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	G = m.Env.PyObject_VectorcallMethod(m, tI, c+16, int32(-2147483644), int32(0))
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iX {
		goto bw
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = iY
	if iY != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bw:
	dT = 0
	if G != 0 {
		goto eq
	}
	r = b
	s = g
	t = 932
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = dT
	goto a
eo:
	i4 = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[3])))
	fI = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[23])))
	tQ = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, tP, fI, tQ)
	a = m.M
	if bW == 0 {
		goto er
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < i5 {
		aI = bW
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = i5 + 1
	aI = bW
bx:
	i8 = 0
	i9 = Fn2397(m, g, aI)
	a = m.M
	if i8 <= i9 {
		goto es
	}
	cy = aI
	cz = 990
	cA = e
	cB = p
	cC = i8
	goto j
eq:
	iZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iZ {
		goto by
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i0
	if i0 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
by:
	tJ = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[15])))
	if G == i1 {
		goto bc
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	tK = m.G26
	if i2 != tK {
		goto et
	}
	tL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if tL&-6 != 10 {
		goto be
	}
	tM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f6 = base.B2i32(tM != 1)
	goto V
et:
	tN = m.G27
	if i2 == tN {
		xW = *(*float64)(unsafe.Add(a, uint32(G)+8))
		f6 = base.F64_ne(xW, float64(-1))
		goto V
	}
	tO = m.Env.PyObject_RichCompare(m, G, i1, int32(3))
	a = m.M
	i3 = Fn2338(m, tO)
	a = m.M
	if 0 <= i3 {
		f6 = i3
		goto V
	}
	r = b
	s = g
	t = 937
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = i
	F = 0
	goto a
er:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto eu
	}
	tR = m.G15
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	tT = m.Env.PyErr_GivenExceptionMatches(m, i6, tS)
	a = m.M
	if tT == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eu:
	i7 = Fn2218(m, fI)
	a = m.M
	if i7 == 0 {
		goto bg
	}
	aI = i7
	goto bx
es:
	ja = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ja {
		goto bz
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jb
	if jb != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bz:
	if i9 == 0 {
		goto ev
	}
	fJ = 0
	jc = Fn2421(m, p, b)
	a = m.M
	if fJ <= jc {
		goto ew
	}
	r = b
	s = g
	t = 992
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fJ
	goto a
ev:
	t2 = m.G1
	t3 = Fn2422(m, g)
	a = m.M
	t4 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[24])))
	ag = Fn2362(m, t3, t4)
	a = m.M
	if ag != 0 {
		goto ex
	}
	r = b
	s = g
	t = 1018
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
ew:
	if jc == 0 {
		o = p
		goto bA
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jd {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jd + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	je = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tU
	tV = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	jf = m.Env.PyObject_VectorcallMethod(m, tV, c+16, int32(-2147483644), int32(0))
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jg {
		goto bB
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = jh
	if jh != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bB:
	if jf != 0 {
		goto ez
	}
	r = b
	s = g
	t = 993
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fJ
	goto a
bA:
	tW = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[15])))
	if o == jk {
		goto bo
	}
	jl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	tX = m.G26
	if jl != tX {
		goto eA
	}
	tY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if tY&-6 != 10 {
		goto bp
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fN = base.B2i32(tZ != 1)
	goto X
ez:
	ji = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ji {
		goto bC
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jj
	if jj != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bC:
	o = jf
	goto bA
eA:
	t0 = m.G27
	if jl == t0 {
		xX = *(*float64)(unsafe.Add(a, uint32(o)+8))
		fN = base.F64_ne(xX, float64(-1))
		goto X
	}
	jm = 0
	t1 = m.Env.PyObject_RichCompare(m, o, jk, int32(3))
	a = m.M
	jn = Fn2338(m, t1)
	a = m.M
	if jm <= jn {
		fN = jn
		goto X
	}
	r = b
	s = g
	t = 997
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = jm
	goto a
ex:
	t5 = m.G1
	jo = 1018
	jp = 0
	t6 = Fn2422(m, b)
	a = m.M
	t7 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[24])))
	au = Fn2362(m, t6, t7)
	a = m.M
	if au == 0 {
		oZ = ag
		o0 = jo
		o1 = e
		o2 = jp
		o3 = p
		o4 = 0
		goto a1
	}
	jq = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t8
	t9 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t9
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	jr = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = au
	ua = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ub = *(*int32)(unsafe.Add(a, uint32(au)+8))
	js = *(*int32)(unsafe.Add(a, uint32(au)+16))
	jt = 25
	ju = 31
	jv = 2
	jw = 7
	Z = Fn2363(m, c+16, 4, ua+ub+29, js<<(uint(jt)%32)>>(uint(ju)%32)+int32(uint32(js)>>(uint(jv)%32))&jw|(jr<<(uint(jt)%32)>>(uint(ju)%32)+int32(uint32(jr)>>(uint(jv)%32))&jw))
	a = m.M
	if Z == 0 {
		bq = ag
		br = jo
		bs = e
		bt = jp
		bu = p
		bv = 0
		bw = au
		goto r
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jx {
		goto bD
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jy
	if jy != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bD:
	jz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jz {
		goto bE
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jA
	if jA != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bE:
	uc = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[27])))
	ud = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(ud)+72))
	if jC == 0 {
		goto eB
	}
	ue = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, l0, jB)
	a = m.M
	X = ue
eC:
	jD = 1019
	if X == 0 {
		r = b
		s = g
		t = jD
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = Z
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jE {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = jE + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	dU = m.Env.PyObject_VectorcallMethod(m, uh, c+4, int32(-2147483646), int32(0))
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jF {
		goto aa
	}
	fK = jF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fK
	if fK != 0 {
		jH = fK
		goto eE
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jG {
		goto aa
	}
	jH = jG
eE:
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jI
	if jI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aa:
	if dU == 0 {
		r = b
		s = g
		t = jD
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = Z
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < jJ {
		goto bF
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = jK
	if jK != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bF:
	jL = 1020
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[29])))
	av = Fn2197(m, uj)
	a = m.M
	if av == 0 {
		r = b
		s = g
		t = jL
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = Z
		goto a
	}
	uk = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ul = m.G28
	if uk == ul {
		goto eF
	}
	dV = 0
	bf = av
	jQ = -2147483647
	jR = c + 8
eG:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dV
	um = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[30])))
	if aJ == 0 {
		jY = dV
		jZ = bf
		goto eH
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jS {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jS + 1
eI:
	bX = m.Env.PyObject_Vectorcall(m, bf, jR, jQ, aJ)
	a = m.M
	Fn2183(m, dV)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jT {
		goto bG
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jU
	if jU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bG:
	jV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jV {
		goto bH
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jW
	if jW != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bH:
	if bX != 0 {
		goto eJ
	}
	jX = 0
	jY = jX
	jZ = jX
eH:
	gB = jY
	gC = 1020
	gD = 0
	gE = Z
	gF = jZ
	goto a5
eB:
	uf = m.Env.PyObject_GetAttr(m, l0, jB)
	a = m.M
	X = uf
	goto eC
eF:
	fL = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(av)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < jM {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = jM + 1
eK:
	jN = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < jN {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = jN + 1
eL:
	jO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jO {
		goto bI
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jP
	if jP != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bI:
	dV = fM
	bf = fL
	jQ = 2
	jR = c + 4
	goto eG
eJ:
	j0 = 0
	Fn2252(m, bX, j0, j0)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < j1 {
		r = b
		s = g
		t = jL
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = Z
		goto a
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = j2
	j3 = 1020
	if j2 == 0 {
		e3 = b
		e4 = g
		e5 = j3
		e6 = e
		e7 = f
		e8 = j
		e9 = d
		fa = k
		fb = l
		fc = p
		fd = q
		fe = h
		ff = i
		fg = Z
		fh = bX
		goto O
	}
	r = b
	s = g
	t = j3
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = Z
	goto a
d5:
	j5 = 0 - j4
	goto d6
d3:
	if j7 == 0 {
		goto s
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < j8 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = j8 + 1
eM:
	uo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	up = m.G28
	if uo == up {
		goto eN
	}
	aw = 0
	dW = aD
	dX = -2147483645
	aK = k
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	kd = 0
	dY = Fn2205(m, aK, dW, dX, kd)
	a = m.M
	if aw == kd {
		goto ac
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ke {
		goto ac
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kf
	if kf != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ac:
	kg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kg {
		goto bJ
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kh
	if kh != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bJ:
	if dY != 0 {
		goto eO
	}
	r = b
	s = g
	t = 999
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = 0
	goto a
s:
	kk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kk {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kk + 1
eP:
	uq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ur = m.G28
	if uq == ur {
		goto eQ
	}
	ax = 0
	dZ = be
	d0 = -2147483648
	aL = l
ad:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fS
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	d1 = Fn2205(m, aL, dZ, d0, fS)
	a = m.M
	if ax == fS {
		goto ae
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kp {
		goto ae
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kq
	if kq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	kr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kr {
		goto bK
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ks
	if ks != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bK:
	kt = 0
	if d1 != 0 {
		goto eR
	}
	r = b
	s = g
	t = 1000
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = kt
	goto a
eN:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	j9 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < j9 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j9 + 1
eS:
	ka = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ka {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ka + 1
eT:
	fO = 4
	fP = c + 16
	kb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kb {
		aw = bZ
		dW = fP
		dX = fO
		aK = bY
		goto ab
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kc
	if kc != 0 {
		aw = bZ
		dW = fP
		dX = fO
		aK = bY
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aw = bZ
	dW = fP
	dX = fO
	aK = bY
	goto ab
eO:
	ki = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ki {
		goto s
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = kj
	if kj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	goto s
eQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < kl {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = kl + 1
eU:
	km = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < km {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = km + 1
eV:
	fQ = 1
	fR = c + 16
	kn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kn {
		ax = b1
		dZ = fR
		d0 = fQ
		aL = b0
		goto ad
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ko
	if ko != 0 {
		ax = b1
		dZ = fR
		d0 = fQ
		aL = b0
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ax = b1
	dZ = fR
	d0 = fQ
	aL = b0
	goto ad
eR:
	ku = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < ku {
		goto bL
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = kv
	if kv != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
bL:
	kw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	us = m.G26
	ut = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[18])))
	if kw != us {
		goto eW
	}
	fT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fT&1 == 0 {
		goto eX
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kx {
		aN = bg
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = kx + 1
	aN = bg
	goto W
eW:
	uz = m.G27
	if kw != uz {
		goto eY
	}
	xY = *(*float64)(unsafe.Add(a, uint32(o)+8))
	uA = m.Env.PyFloat_FromDouble(m, base.F64_add(xY, float64(1)))
	a = m.M
	bh = uA
	goto k
eX:
	ky = fT & 2
	kz = int32(uint32(fT) >> 3)
	if kz == 1 {
		goto dZ
	}
	if kz != 2 {
		goto eZ
	}
	xH = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	xI = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	rl = xH<<30 | xI
	if ky != 0 {
		goto e0
	}
	rm = rl
e1:
	uu = m.Env.PyLong_FromLongLong(m, rm+1)
	a = m.M
	bh = uu
	goto k
eZ:
	uv = m.G26
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+48))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	uy = m.T0[ux].(func(*base.Module, int32, int32) int32)(m, o, bg)
	a = m.M
	bh = uy
	goto k
e0:
	rm = 0 - rl
	goto e1
eY:
	uB = m.Env.PyNumber_Add(m, o, bg)
	a = m.M
	bh = uB
	goto k
d2:
	if kB == 0 {
		goto t
	}
	kC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kC {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = kC + 1
e2:
	uC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	uD = m.G28
	if uC == uD {
		goto e3
	}
	ay = 0
	d2 = aD
	d3 = -2147483645
	aM = k
af:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay
	kH = 0
	d4 = Fn2205(m, aM, d2, d3, kH)
	a = m.M
	if ay == kH {
		goto ag
	}
	kI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kI {
		goto ag
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kJ
	if kJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ag:
	kK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kK {
		goto bM
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kL
	if kL != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bM:
	if d4 != 0 {
		goto e4
	}
	r = b
	s = g
	t = 1014
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = 0
	goto a
t:
	kO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kO {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kO + 1
e5:
	kP = *(*int32)(unsafe.Add(a, uint32(b)))
	if kP <= 1073741823 {
		goto e6
	}
	J = g
	K = e
	L = o
	N = h
	O = i
	I = l2
	goto b
e3:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kD {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = kD + 1
e7:
	kE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kE {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = kE + 1
e8:
	fU = 4
	fV = c + 16
	kF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kF {
		ay = b3
		d2 = fV
		d3 = fU
		aM = b2
		goto af
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kG
	if kG != 0 {
		ay = b3
		d2 = fV
		d3 = fU
		aM = b2
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ay = b3
	d2 = fV
	d3 = fU
	aM = b2
	goto af
e4:
	kM = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < kM {
		goto t
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = kN
	if kN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	goto t
e6:
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kQ
	if kQ == 0 {
		am = b
		an = g
		ao = e
		ap = o
		aq = h
		ar = i
		as = l2
		goto d
	}
	J = g
	K = e
	L = o
	N = h
	O = i
	I = l2
	goto b
d0:
	kS = 0 - kR
	goto d1
bN:
	lS = 0
	c4 = b
	c5 = g
	c6 = 1003
	c7 = e
	c8 = f
	c9 = j
	da = d
	db = k
	dc = l
	dd = o
	de = q
	df = h
	dg = i
	dh = lS
	di = ai
	dj = lS
	goto au
bO:
	r = o
	s = g
	t = 1006
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = lr
	goto a
bi:
	lD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	u6 = m.G26
	u7 = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[18])))
	if lD != u6 {
		goto e9
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f4&1 == 0 {
		goto fa
	}
	u8 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	aa = u8
l:
	lJ = 0
	if aa != 0 {
		goto fb
	}
	r = b
	s = g
	t = 1008
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = lJ
	goto a
m:
	if bj != 0 {
		ah = bj
		goto bj
	}
	r = b
	s = g
	t = 1003
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = 0
	goto a
fc:
	k0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if kY != 0 {
		goto fd
	}
	k1 = k0
fe:
	uP = m.Env.PyLong_FromLong(m, k1+1)
	a = m.M
	bj = uP
	goto m
dV:
	uM = m.G27
	if kW != uM {
		goto ff
	}
	xZ = *(*float64)(unsafe.Add(a, uint32(o)+8))
	uN = m.Env.PyFloat_FromDouble(m, base.F64_add(xZ, float64(1)))
	a = m.M
	bj = uN
	goto m
dW:
	kY = fY & 2
	kZ = int32(uint32(fY) >> 3)
	if kZ == 1 {
		goto fc
	}
	if kZ != 2 {
		goto fg
	}
	xJ = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	xK = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	rn = xJ<<30 | xK
	if kY != 0 {
		goto fh
	}
	ro = rn
fi:
	uH = m.Env.PyLong_FromLongLong(m, ro+1)
	a = m.M
	bj = uH
	goto m
fg:
	uI = m.G26
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+48))
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = m.T0[uK].(func(*base.Module, int32, int32) int32)(m, o, bi)
	a = m.M
	bj = uL
	goto m
fh:
	ro = 0 - rn
	goto fi
ff:
	uO = m.Env.PyNumber_Add(m, o, bi)
	a = m.M
	bj = uO
	goto m
fd:
	k1 = 0 - k0
	goto fe
bk:
	if k3 == 0 {
		goto fj
	}
	uR = *(*int32)(unsafe.Add(a, uint32(k3)+12))
	if uR != 0 {
		uS = Fn2223(m, l1, ah)
		a = m.M
		ai = uS
		goto bl
	}
fj:
	uT = Fn2224(m, l1, ah)
	a = m.M
	ai = uT
	goto bl
dX:
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la == 0 {
		goto fk
	}
	uW = m.G15
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_GivenExceptionMatches(m, la, uX)
	a = m.M
	if uY == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fk:
	lb = Fn2218(m, fZ)
	a = m.M
	if lb == 0 {
		goto bN
	}
	aO = lb
	goto bn
dY:
	le = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < le {
		goto bP
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lf
	if lf != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bP:
	lg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lg {
		goto bQ
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lh
	if lh != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bQ:
	if ld == 0 {
		goto bi
	}
	li = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < li {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = li + 1
fl:
	uZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u0 = m.G28
	if uZ == u0 {
		goto fm
	}
	az = 0
	d5 = be
	d6 = -2147483648
	aP = j
ah:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az
	d7 = Fn2205(m, aP, d5, d6, f2)
	a = m.M
	if az == f2 {
		goto ai
	}
	ln = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ln {
		goto ai
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lo
	if lo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ai:
	lp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lp {
		goto bR
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lq
	if lq != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bR:
	lr = 0
	if d7 != 0 {
		goto fn
	}
	r = b
	s = g
	t = 1004
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = lr
	goto a
fm:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lj {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = lj + 1
fo:
	lk = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < lk {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = lk + 1
fp:
	f0 = 1
	f1 = c + 16
	ll = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ll {
		az = b6
		d5 = f1
		d6 = f0
		aP = b5
		goto ah
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lm
	if lm != 0 {
		az = b6
		d5 = f1
		d6 = f0
		aP = b5
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	az = b6
	d5 = f1
	d6 = f0
	aP = b5
	goto ah
fn:
	ls = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ls {
		goto bS
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = lt
	if lt != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bS:
	lu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lu {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = lu + 1
fq:
	lv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lv {
		goto bT
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = lw
	if lw != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bT:
	lx = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[3])))
	f3 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[21])))
	u2 = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, u1, f3, u2)
	a = m.M
	if b7 == 0 {
		goto fr
	}
	ly = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ly {
		b8 = b7
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ly + 1
	b8 = b7
bU:
	lB = *(*int32)(unsafe.Add(a, uint32(g)))
	if lB <= 1073741823 {
		goto fs
	}
	J = b8
	K = e
	L = o
	N = h
	O = i
	I = o
	goto b
fr:
	lz = m.Env.PyErr_Occurred(m)
	a = m.M
	if lz == 0 {
		goto ft
	}
	u3 = m.G15
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	u5 = m.Env.PyErr_GivenExceptionMatches(m, lz, u4)
	a = m.M
	if u5 == 0 {
		goto bO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ft:
	lA = Fn2218(m, f3)
	a = m.M
	if lA == 0 {
		goto bO
	}
	b8 = lA
	goto bU
fs:
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lC
	if lC == 0 {
		am = g
		an = b8
		ao = e
		ap = o
		aq = h
		ar = i
		as = o
		goto d
	}
	J = b8
	K = e
	L = o
	N = h
	O = i
	I = o
	goto b
fu:
	lH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if lF != 0 {
		goto fv
	}
	lI = lH
fw:
	vh = m.Env.PyLong_FromLong(m, lI+-1)
	a = m.M
	aa = vh
	goto l
e9:
	ve = m.G27
	if lD != ve {
		goto fx
	}
	x0 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	vf = m.Env.PyFloat_FromDouble(m, base.F64_add(x0, float64(-1)))
	a = m.M
	aa = vf
	goto l
fa:
	lF = f4 & 2
	lG = int32(uint32(f4) >> 3)
	if lG == 1 {
		goto fu
	}
	if lG != 2 {
		goto fy
	}
	xL = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	xM = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	rp = xL<<30 | xM
	if lF != 0 {
		goto fz
	}
	rq = rp
fA:
	u9 = m.Env.PyLong_FromLongLong(m, rq+-1)
	a = m.M
	aa = u9
	goto l
fy:
	va = m.G26
	vb = *(*int32)(unsafe.Add(a, uint32(va)+48))
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+4))
	vd = m.T0[vc].(func(*base.Module, int32, int32) int32)(m, o, lE)
	a = m.M
	aa = vd
	goto l
fz:
	rq = 0 - rp
	goto fA
fx:
	vg = m.Env.PyNumber_Subtract(m, o, lE)
	a = m.M
	aa = vg
	goto l
fv:
	lI = 0 - lH
	goto fw
fb:
	lK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lK {
		goto bV
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = lL
	if lL != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bV:
	lM = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[3])))
	f5 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[16])))
	vj = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	b9 = m.Env.X_PyDict_GetItem_KnownHash(m, vi, f5, vj)
	a = m.M
	if b9 == 0 {
		goto fB
	}
	lN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lN {
		ca = b9
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = lN + 1
	ca = b9
bW:
	lQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if lQ <= 1073741823 {
		goto fC
	}
	J = ca
	K = e
	L = o
	N = h
	O = i
	I = aa
	goto b
bX:
	r = aa
	s = g
	t = 1009
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = lJ
	goto a
fB:
	lO = m.Env.PyErr_Occurred(m)
	a = m.M
	if lO == 0 {
		goto fD
	}
	vk = m.G15
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	vm = m.Env.PyErr_GivenExceptionMatches(m, lO, vl)
	a = m.M
	if vm == 0 {
		goto bX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fD:
	lP = Fn2218(m, f5)
	a = m.M
	if lP == 0 {
		goto bX
	}
	ca = lP
	goto bW
fC:
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lR
	if lR == 0 {
		am = g
		an = ca
		ao = e
		ap = o
		aq = h
		ar = i
		as = aa
		goto d
	}
	J = ca
	K = e
	L = o
	N = h
	O = i
	I = aa
	goto b
dU:
	if i == 0 {
		H = cb
		goto e
	}
	lX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lX {
		H = cb
		goto e
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lY
	if lY == 0 {
		l8 = cb
		goto bb
	}
	H = cb
	goto e
dS:
	if i == 0 {
		H = cc
		goto e
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < l6 {
		H = cc
		goto e
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = l7
	if l7 != 0 {
		H = cc
		goto e
	}
	l8 = cc
	goto bb
aj:
	r = b
	s = g
	t = gv
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = H
	F = 0
	goto a
bY:
	Q = H
	R = 951
	S = f8
	goto c
a9:
	if fx != 0 {
		mz = dP
		goto bZ
	}
	my = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= my {
		mz = my
		goto bZ
	}
	gv = 954
	goto aj
dO:
	vv = m.G27
	if ma == vv {
		x1 = *(*float64)(unsafe.Add(a, uint32(H)+8))
		f7 = base.F64_ne(x1, float64(-1))
		goto ba
	}
	vw = m.Env.PyObject_RichCompare(m, H, l9, int32(3))
	a = m.M
	mb = Fn2338(m, vw)
	a = m.M
	if 0 <= mb {
		f7 = mb
		goto ba
	}
	gv = 942
	goto aj
dQ:
	if mc == 0 {
		goto u
	}
	md = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < md {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = md + 1
fE:
	vx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vy = m.G28
	if vx == vy {
		goto fF
	}
	aA = 0
	aQ = d
	d8 = -2147483645
	d9 = aD
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA
	mi = 0
	ea = Fn2205(m, aQ, d9, d8, mi)
	a = m.M
	if aA == mi {
		goto al
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mj {
		goto al
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mk
	if mk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
al:
	ml = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ml {
		goto b0
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mm
	if mm != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
b0:
	if ea != 0 {
		goto fG
	}
	Q = b
	R = 945
	S = 0
	goto c
u:
	mp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mp {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = mp + 1
fH:
	mq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mq {
		goto b1
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mr
	if mr != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b1:
	ms = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[3])))
	gb = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[23])))
	vA = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, vz, gb, vA)
	a = m.M
	if cf == 0 {
		goto fI
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mt {
		cg = cf
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mt + 1
	cg = cf
b2:
	mw = *(*int32)(unsafe.Add(a, uint32(g)))
	if mw <= 1073741823 {
		goto fJ
	}
	J = cg
	K = e
	L = G
	N = h
	O = H
	I = H
	goto b
fF:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	me = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < me {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = me + 1
fK:
	mf = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < mf {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = mf + 1
fL:
	f9 = 4
	ga = c + 16
	mg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mg {
		aA = ce
		aQ = cd
		d8 = f9
		d9 = ga
		goto ak
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mh
	if mh != 0 {
		aA = ce
		aQ = cd
		d8 = f9
		d9 = ga
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aA = ce
	aQ = cd
	d8 = f9
	d9 = ga
	goto ak
fG:
	mn = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < mn {
		goto u
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = mo
	if mo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	goto u
fI:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto fM
	}
	vB = m.G15
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	vD = m.Env.PyErr_GivenExceptionMatches(m, mu, vC)
	a = m.M
	if vD == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fM:
	mv = Fn2218(m, gb)
	a = m.M
	if mv == 0 {
		goto bY
	}
	cg = mv
	goto b2
fJ:
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = mx
	if mx == 0 {
		am = g
		an = cg
		ao = e
		ap = G
		aq = h
		ar = H
		as = H
		goto d
	}
	J = cg
	K = e
	L = G
	N = h
	O = H
	I = H
	goto b
bZ:
	vE = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[15])))
	if mz != 0 {
		goto fN
	}
	if G == eb {
		goto b3
	}
	mA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	vF = m.G26
	if mA != vF {
		goto fO
	}
	vG = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if vG&-6 != 10 {
		goto fP
	}
	vH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gj = base.B2i32(vH != 1)
b4:
	if gj == 0 {
		goto b3
	}
fP:
	ng = 0
	nh = Fn2423(m, b, G)
	a = m.M
	if ng <= nh {
		goto fQ
	}
	Q = b
	R = 960
	S = ng
	goto c
h:
	if ac != 0 {
		goto fR
	}
	Q = b
	R = 964
	S = gq
	goto c
fS:
	nU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if nE != 0 {
		goto fT
	}
	nV = nU
fU:
	wi = m.Env.PyLong_FromLong(m, nV+-1)
	a = m.M
	ac = wi
	goto h
b5:
	J = g
	K = e
	L = G
	N = h
	O = H
	I = l2
	goto b
b3:
	nG = 0
	nH = Fn2423(m, b, l2)
	a = m.M
	if nG <= nH {
		goto fV
	}
	Q = b
	R = 969
	S = nG
	goto c
fN:
	if G == eb {
		goto b6
	}
	mD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	vK = m.G26
	if mD != vK {
		goto fW
	}
	vL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if vL&-6 != 10 {
		goto fX
	}
	vM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gc = base.B2i32(vM != 1)
b7:
	if gc == 0 {
		goto b6
	}
fX:
	gd = 977
	vP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[29])))
	ab = Fn2197(m, vQ)
	a = m.M
	if ab == 0 {
		Q = b
		R = gd
		S = dT
		goto c
	}
	vR = m.G1
	mF = 0
	vS = Fn2422(m, b)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[24])))
	bk = Fn2362(m, vS, vT)
	a = m.M
	if bk != 0 {
		goto fY
	}
	eq = ab
	er = 980
	es = e
	et = mF
	eu = G
	ev = h
	ew = H
	goto q
fO:
	vI = m.G27
	if mA == vI {
		x2 = *(*float64)(unsafe.Add(a, uint32(G)+8))
		gj = base.F64_ne(x2, float64(-1))
		goto b4
	}
	mB = 0
	vJ = m.Env.PyObject_RichCompare(m, G, eb, int32(3))
	a = m.M
	mC = Fn2338(m, vJ)
	a = m.M
	if mB <= mC {
		gj = mC
		goto b4
	}
	Q = b
	R = 959
	S = mB
	goto c
fZ:
	cF = bm
	cG = 977
	cH = e
	cI = bl
	cJ = G
	cK = h
	cL = H
	cM = 0
	cN = ec
	goto Q
b6:
	mZ = 0
	m0 = Fn2423(m, b, l2)
	a = m.M
	if mZ <= m0 {
		goto f0
	}
	Q = b
	R = 986
	S = mZ
	goto c
fW:
	vN = m.G27
	if mD == vN {
		x3 = *(*float64)(unsafe.Add(a, uint32(G)+8))
		gc = base.F64_ne(x3, float64(-1))
		goto b7
	}
	vO = m.Env.PyObject_RichCompare(m, G, eb, int32(3))
	a = m.M
	mE = Fn2338(m, vO)
	a = m.M
	if 0 <= mE {
		gc = mE
		goto b7
	}
	gv = 976
	goto aj
fY:
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[31])))
	bl = m.Env.PyUnicode_Concat(m, vV, bk)
	a = m.M
	if bl == 0 {
		cF = ab
		cG = 978
		cH = e
		cI = mF
		cJ = G
		cK = h
		cL = H
		cM = bk
		cN = 0
		goto Q
	}
	mG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mG {
		goto b8
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mH
	if mH != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
b8:
	vW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	vX = m.G28
	if vW == vX {
		goto f1
	}
	ec = 0
	bm = ab
	mM = -2147483647
	mN = be
f2:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ec
	vY = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[30])))
	if aR == 0 {
		goto fZ
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mO {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = mO + 1
f3:
	ch = m.Env.PyObject_Vectorcall(m, bm, mN, mM, aR)
	a = m.M
	Fn2183(m, ec)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mP {
		goto b9
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = mQ
	if mQ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
b9:
	mR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mR {
		goto ca
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mS
	if mS != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ca:
	mT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < mT {
		goto cb
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = mU
	if mU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cb:
	if ch != 0 {
		goto f4
	}
	Q = b
	R = gd
	S = 0
	goto c
f1:
	ge = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	mI = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < mI {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = mI + 1
f5:
	mJ = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < mJ {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = mJ + 1
f6:
	mK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mK {
		goto cc
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mL
	if mL != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cc:
	ec = gf
	bm = ge
	mM = 2
	mN = c + 16
	goto f2
f4:
	gg = 0
	Fn2252(m, ch, gg, gg)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mV {
		Q = b
		R = gd
		S = gg
		goto c
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mW
	mX = 977
	mY = 0
	if mW != 0 {
		Q = b
		R = mX
		S = mY
		goto c
	}
	e3 = b
	e4 = g
	e5 = mX
	e6 = e
	e7 = f
	e8 = j
	e9 = d
	fa = k
	fb = l
	fc = G
	fd = q
	fe = h
	ff = H
	fg = mY
	fh = ch
	goto O
f0:
	if m0 == 0 {
		goto v
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m1 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = m1 + 1
f7:
	vZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v0 = m.G28
	if vZ == v0 {
		goto f8
	}
	aB = 0
	ed = -2147483645
	ee = aD
	aS = d
am:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB
	m6 = 0
	ef = Fn2205(m, aS, ee, ed, m6)
	a = m.M
	if aB == m6 {
		goto an
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < m7 {
		goto an
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = m8
	if m8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
an:
	m9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < m9 {
		goto cd
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = na
	if na != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cd:
	if ef != 0 {
		goto f9
	}
	Q = b
	R = 987
	S = 0
	goto c
v:
	nd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nd {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = nd + 1
ga:
	ne = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ne {
		goto b5
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = nf
	if nf == 0 {
		am = b
		an = g
		ao = e
		ap = G
		aq = h
		ar = H
		as = l2
		goto d
	}
	J = g
	K = e
	L = G
	N = h
	O = H
	I = l2
	goto b
f8:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m2 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < m2 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = m2 + 1
gb:
	m3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < m3 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = m3 + 1
gc:
	gh = 4
	gi = c + 16
	m4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m4 {
		aB = cj
		ed = gh
		ee = gi
		aS = ci
		goto am
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m5
	if m5 != 0 {
		aB = cj
		ed = gh
		ee = gi
		aS = ci
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aB = cj
	ed = gh
	ee = gi
	aS = ci
	goto am
f9:
	nb = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nb {
		goto v
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = nc
	if nc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	goto v
fQ:
	if nh == 0 {
		goto w
	}
	ni = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ni {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ni + 1
gd:
	v1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v2 = m.G28
	if v1 == v2 {
		goto ge
	}
	aT = d
	cm = 0
	eg = aD
	eh = -2147483645
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cm
	ei = Fn2205(m, aT, eg, eh, 0)
	a = m.M
	Fn2183(m, cm)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nn {
		goto ce
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = no
	if no != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ce:
	if ei != 0 {
		goto gf
	}
	Q = b
	R = 961
	S = 0
	goto c
w:
	nr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nr {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = nr + 1
gg:
	v3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v4 = m.G28
	if v3 == v4 {
		goto gh
	}
	aC = 0
	ej = -2147483648
	ek = be
	aU = l
ap:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gp
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	el = Fn2205(m, aU, ek, ej, gp)
	a = m.M
	if aC == gp {
		goto aq
	}
	nw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nw {
		goto aq
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nx
	if nx != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aq:
	ny = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ny {
		goto cf
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nz
	if nz != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cf:
	gq = 0
	if el != 0 {
		goto gi
	}
	Q = b
	R = 962
	S = gq
	goto c
ge:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nj {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = nj + 1
gj:
	nk = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < nk {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = nk + 1
gk:
	gk = 4
	gl = c + 16
	nl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nl {
		aT = ck
		cm = cl
		eg = gl
		eh = gk
		goto ao
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nm
	if nm != 0 {
		aT = ck
		cm = cl
		eg = gl
		eh = gk
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aT = ck
	cm = cl
	eg = gl
	eh = gk
	goto ao
gf:
	np = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < np {
		goto w
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = nq
	if nq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	goto w
gh:
	cn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ns = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ns {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ns + 1
gl:
	nt = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nt {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = nt + 1
gm:
	gm = 1
	gn = c + 16
	nu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nu {
		aC = co
		ej = gm
		ek = gn
		aU = cn
		goto ap
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nv
	if nv != 0 {
		aC = co
		ej = gm
		ek = gn
		aU = cn
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aC = co
	ej = gm
	ek = gn
	aU = cn
	goto ap
gi:
	nA = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < nA {
		goto cg
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = nB
	if nB != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cg:
	nC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	v5 = m.G26
	v6 = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[18])))
	if nC != v5 {
		goto gn
	}
	gr = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if gr&1 == 0 {
		goto gp
	}
	v7 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	ac = v7
	goto h
gn:
	wd = m.G27
	if nC != wd {
		goto gq
	}
	x4 = *(*float64)(unsafe.Add(a, uint32(G)+8))
	we = m.Env.PyFloat_FromDouble(m, base.F64_add(x4, float64(-1)))
	a = m.M
	ac = we
	goto h
gp:
	nE = gr & 2
	nF = int32(uint32(gr) >> 3)
	if nF == 1 {
		goto fS
	}
	if nF != 2 {
		goto gr
	}
	xN = int64(*(*uint32)(unsafe.Add(a, uint32(G)+16)))
	xO = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	rr = xN<<30 | xO
	if nE != 0 {
		goto gs
	}
	rs = rr
gt:
	v8 = m.Env.PyLong_FromLongLong(m, rs+-1)
	a = m.M
	ac = v8
	goto h
gr:
	v9 = m.G26
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+48))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+4))
	wc = m.T0[wb].(func(*base.Module, int32, int32) int32)(m, G, nD)
	a = m.M
	ac = wc
	goto h
gs:
	rs = 0 - rr
	goto gt
gq:
	wf = m.Env.PyNumber_Subtract(m, G, nD)
	a = m.M
	ac = wf
	goto h
fV:
	if nH == 0 {
		goto x
	}
	nI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nI {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = nI + 1
gu:
	wg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wh = m.G28
	if wg == wh {
		goto gv
	}
	aV = d
	cr = 0
	em = aD
	en = -2147483645
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cr
	eo = Fn2205(m, aV, em, en, 0)
	a = m.M
	Fn2183(m, cr)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nN {
		goto ch
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nO
	if nO != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ch:
	if eo != 0 {
		goto gw
	}
	Q = b
	R = 970
	S = 0
	goto c
x:
	nR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nR {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = nR + 1
gx:
	nS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < nS {
		goto b5
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = nT
	if nT == 0 {
		am = b
		an = g
		ao = e
		ap = G
		aq = h
		ar = H
		as = l2
		goto d
	}
	J = g
	K = e
	L = G
	N = h
	O = H
	I = l2
	goto b
gv:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < nJ {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = nJ + 1
gy:
	nK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < nK {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = nK + 1
gz:
	gs = 4
	gt = c + 16
	nL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nL {
		aV = cp
		cr = cq
		em = gt
		en = gs
		goto ar
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nM
	if nM != 0 {
		aV = cp
		cr = cq
		em = gt
		en = gs
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aV = cp
	cr = cq
	em = gt
	en = gs
	goto ar
gw:
	nP = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < nP {
		goto x
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = nQ
	if nQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
	goto x
fT:
	nV = 0 - nU
	goto fU
fR:
	nW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < nW {
		goto ci
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = nX
	if nX != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ci:
	nY = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[3])))
	gu = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[16])))
	wk = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, wj, gu, wk)
	a = m.M
	if cs == 0 {
		goto gA
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nZ {
		ct = cs
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = nZ + 1
	ct = cs
cj:
	n2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if n2 <= 1073741823 {
		goto gB
	}
	J = ct
	K = e
	L = G
	N = h
	O = H
	I = ac
	goto b
ck:
	Q = ac
	R = 965
	S = gq
	goto c
gA:
	n0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n0 == 0 {
		goto gC
	}
	wl = m.G15
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	wn = m.Env.PyErr_GivenExceptionMatches(m, n0, wm)
	a = m.M
	if wn == 0 {
		goto ck
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gC:
	n1 = Fn2218(m, gu)
	a = m.M
	if n1 == 0 {
		goto ck
	}
	ct = n1
	goto cj
gB:
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = n3
	if n3 == 0 {
		am = g
		an = ct
		ao = e
		ap = G
		aq = h
		ar = H
		as = ac
		goto d
	}
	J = ct
	K = e
	L = G
	N = h
	O = H
	I = ac
	goto b
dN:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n4 {
		goto cl
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n5
	if n5 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
cl:
	n6 = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[3])))
	gw = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[21])))
	wp = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, wo, gw, wp)
	a = m.M
	if cu == 0 {
		goto gD
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < n7 {
		cv = cu
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = n7 + 1
	cv = cu
cm:
	oa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < oa {
		goto cn
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ob
	if ob != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cn:
	wt = m.G12
	oc = *(*int32)(unsafe.Add(a, uint32(wt)))
	if 1073741823 < oc {
		goto gE
	}
	wu = m.G12
	*(*int32)(unsafe.Add(a, uint32(wu))) = oc + 1
gE:
	od = *(*int32)(unsafe.Add(a, uint32(e)))
	wv = m.G12
	if od <= 1073741823 {
		goto gF
	}
	J = cv
	K = wv
	L = p
	N = h
	O = i
	I = ad
	goto b
co:
	r = ad
	s = g
	t = 926
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fF
	goto a
gD:
	n8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n8 == 0 {
		goto gG
	}
	wq = m.G15
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = m.Env.PyErr_GivenExceptionMatches(m, n8, wr)
	a = m.M
	if ws == 0 {
		goto co
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gG:
	n9 = Fn2218(m, gw)
	a = m.M
	if n9 == 0 {
		goto co
	}
	cv = n9
	goto cm
gF:
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = oe
	of = m.G12
	if oe == 0 {
		am = e
		an = cv
		ao = of
		ap = p
		aq = h
		ar = i
		as = ad
		goto d
	}
	J = cv
	K = of
	L = p
	N = h
	O = i
	I = ad
	goto b
a7:
	if oj == 0 {
		goto a2
	}
	ww = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[29])))
	aj = Fn2197(m, wx)
	a = m.M
	if aj == 0 {
		r = b
		s = g
		t = 914
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = 0
		goto a
	}
	wy = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[32])))
	wz = m.G5
	if gx == wz {
		goto gH
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wA = *(*int32)(unsafe.Add(a, uint32(ok)+84))
	wB = m.G10
	if ok == wB {
		goto cp
	}
	if wA&268435456 == 0 {
		goto cp
	}
gH:
	wC = m.Env.PyNumber_Remainder(m, gx, b)
	a = m.M
	aW = wC
gI:
	if aW != 0 {
		goto gJ
	}
	ol = 0
	c4 = b
	c5 = g
	c6 = 914
	c7 = e
	c8 = f
	c9 = j
	da = d
	db = k
	dc = l
	dd = p
	de = q
	df = h
	dg = i
	dh = ol
	di = aj
	dj = ol
	goto au
cp:
	wD = m.Env.PyUnicode_Format(m, gx, b)
	a = m.M
	aW = wD
	goto gI
gJ:
	wE = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	wF = m.G28
	if wE == wF {
		goto gK
	}
	ep = 0
	bn = aj
	oq = -2147483647
	or = be
gL:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ep
	wG = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[30])))
	if aX == 0 {
		oz = aW
		oA = ep
		oB = bn
		goto gM
	}
	os = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < os {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = os + 1
gN:
	cw = m.Env.PyObject_Vectorcall(m, bn, or, oq, aX)
	a = m.M
	Fn2183(m, ep)
	a = m.M
	ot = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ot {
		goto cq
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ou
	if ou != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cq:
	ov = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ov {
		goto cr
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ow
	if ow != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cr:
	ox = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ox {
		goto cs
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = oy
	if oy != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cs:
	if cw != 0 {
		goto dL
	}
	gA = 0
	oz = gA
	oA = gA
	oB = gA
gM:
	gB = oz
	gC = 914
	gD = oA
	gE = 0
	gF = oB
	goto a5
gK:
	gy = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	om = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < om {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = om + 1
gO:
	on = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < on {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = on + 1
gP:
	oo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < oo {
		goto ct
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = op
	if op != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ct:
	ep = gz
	bn = gy
	oq = 2
	or = c + 16
	goto gL
dM:
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = oD
	oE = 914
	gH = 0
	if oD == gH {
		e3 = b
		e4 = g
		e5 = oE
		e6 = e
		e7 = f
		e8 = j
		e9 = d
		fa = k
		fb = l
		fc = p
		fd = q
		fe = h
		ff = i
		fg = gH
		fh = cw
		goto O
	}
	r = b
	s = g
	t = oE
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = gH
	goto a
a4:
	wK = m.G11
	if oK != 0 {
		J = g
		K = wK
		L = p
		N = h
		O = i
		I = b
		goto b
	}
	oL = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[3])))
	gI = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[33])))
	wM = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, wL, gI, wM)
	a = m.M
	if cx == 0 {
		goto gQ
	}
	oM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < oM {
		ak = cx
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = oM + 1
	ak = cx
cu:
	wS = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[34])))
	wT = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(wT)+72))
	if oQ == 0 {
		goto gR
	}
	wU = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, ak, oP)
	a = m.M
	ae = wU
gS:
	wW = m.G11
	if ae != 0 {
		goto gT
	}
	eO = b
	eP = g
	eQ = 917
	eR = wW
	eS = f
	eT = j
	eU = d
	eV = k
	eW = l
	eX = p
	eY = q
	eZ = h
	e0 = i
	e1 = 0
	e2 = ak
	goto cV
gQ:
	oN = m.Env.PyErr_Occurred(m)
	a = m.M
	if oN == 0 {
		goto gU
	}
	wN = m.G15
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	wP = m.G11
	wQ = m.Env.PyErr_GivenExceptionMatches(m, oN, wO)
	a = m.M
	if wQ == 0 {
		pO = wP
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gU:
	wR = m.G11
	oO = Fn2218(m, gI)
	a = m.M
	if oO == 0 {
		pO = wR
		goto aT
	}
	ak = oO
	goto cu
gR:
	wV = m.Env.PyObject_GetAttr(m, ak, oP)
	a = m.M
	ae = wV
	goto gS
gT:
	oR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < oR {
		goto cv
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = oS
	if oS != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cv:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wX = m.G26
	wY = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[18])))
	if oT != wX {
		goto gV
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gJ&1 == 0 {
		goto gW
	}
	oU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < oU {
		bx = bo
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = oU + 1
	bx = bo
	goto T
n:
	w8 = m.G11
	if bp != 0 {
		bx = bp
		goto T
	}
	cy = ae
	cz = 917
	cA = w8
	cB = p
	cC = 0
	goto j
gX:
	oX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if oV != 0 {
		goto gY
	}
	oY = oX
gZ:
	w7 = m.Env.PyLong_FromLong(m, oY+1)
	a = m.M
	bp = w7
	goto n
gV:
	w4 = m.G27
	if oT != w4 {
		goto g0
	}
	x5 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	w5 = m.Env.PyFloat_FromDouble(m, base.F64_add(x5, float64(1)))
	a = m.M
	bp = w5
	goto n
gW:
	oV = gJ & 2
	oW = int32(uint32(gJ) >> 3)
	if oW == 1 {
		goto gX
	}
	if oW != 2 {
		goto g1
	}
	xP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	xQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	rt = xP<<30 | xQ
	if oV != 0 {
		goto g2
	}
	ru = rt
g3:
	wZ = m.Env.PyLong_FromLongLong(m, ru+1)
	a = m.M
	bp = wZ
	goto n
g1:
	w0 = m.G26
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+48))
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	w3 = m.T0[w2].(func(*base.Module, int32, int32) int32)(m, b, bo)
	a = m.M
	bp = w3
	goto n
g2:
	ru = 0 - rt
	goto g3
g0:
	w6 = m.Env.PyNumber_Add(m, b, bo)
	a = m.M
	bp = w6
	goto n
gY:
	oY = 0 - oX
	goto gZ
dJ:
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = o6
	o7 = 0
	if o6 != 0 {
		aY = br
		aZ = bs
		a0 = bt
		a1 = bu
		a2 = h
		a3 = i
		a4 = bv
		a5 = bw
		a6 = o7
		goto f
	}
	pT = bq
	pU = br
	pV = bs
	pW = bt
	pX = bu
	pY = h
	pZ = i
	p0 = bv
	p1 = bw
	p2 = o7
	goto aS
dG:
	gK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	o8 = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < o8 {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = o8 + 1
g4:
	o9 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < o9 {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = o9 + 1
g5:
	pa = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < pa {
		goto cw
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = pb
	if pb != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cw:
	cD = gK
	by = gL
	pc = c + 16
	pd = 4
	goto dH
dI:
	if h == 0 {
		goto as
	}
	pm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pm {
		goto as
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = pn
	if pn != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	po = m.G5
	xc = m.G11
	if V == po {
		J = g
		K = xc
		L = p
		N = po
		O = i
		I = b
		goto b
	}
	pp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pp {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = pp + 1
g6:
	pq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = pq
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	W = m.Env.PyObject_VectorcallMethod(m, xe, c+16, int32(-2147483647), pq)
	a = m.M
	pr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pr {
		goto cx
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ps
	if ps != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cx:
	xf = m.G11
	if W == 0 {
		r = b
		s = g
		t = 919
		u = n
		v = xf
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = V
		E = i
		F = pl
		goto a
	}
	pt = *(*int32)(unsafe.Add(a, uint32(W)+4))
	xg = m.G26
	xh = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[18])))
	if pt != xg {
		goto g7
	}
	gM = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if gM&1 == 0 {
		goto g8
	}
	xi = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	al = xi
o:
	xs = m.G11
	if al != 0 {
		goto g9
	}
	eq = W
	er = 919
	es = xs
	et = 0
	eu = p
	ev = V
	ew = i
	goto q
ha:
	px = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if pv != 0 {
		goto hb
	}
	py = px
hc:
	xr = m.Env.PyLong_FromLong(m, py+-1)
	a = m.M
	al = xr
	goto o
g7:
	xo = m.G27
	if pt != xo {
		goto hd
	}
	x6 = *(*float64)(unsafe.Add(a, uint32(W)+8))
	xp = m.Env.PyFloat_FromDouble(m, base.F64_add(x6, float64(-1)))
	a = m.M
	al = xp
	goto o
g8:
	pv = gM & 2
	pw = int32(uint32(gM) >> 3)
	if pw == 1 {
		goto ha
	}
	if pw != 2 {
		goto he
	}
	xR = int64(*(*uint32)(unsafe.Add(a, uint32(W)+16)))
	xS = int64(*(*uint32)(unsafe.Add(a, uint32(W)+12)))
	rv = xR<<30 | xS
	if pv != 0 {
		goto hf
	}
	rw = rv
hg:
	xj = m.Env.PyLong_FromLongLong(m, rw+-1)
	a = m.M
	al = xj
	goto o
he:
	xk = m.G26
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+48))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+4))
	xn = m.T0[xm].(func(*base.Module, int32, int32) int32)(m, W, pu)
	a = m.M
	al = xn
	goto o
hf:
	rw = 0 - rv
	goto hg
hd:
	xq = m.Env.PyNumber_Subtract(m, W, pu)
	a = m.M
	al = xq
	goto o
hb:
	py = 0 - px
	goto hc
g9:
	pz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < pz {
		goto cy
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = pA
	if pA != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cy:
	pB = *(*int32)(unsafe.Add(a, uint32(b)))
	xt = m.G11
	if !(pB <= 1073741823) {
		J = g
		K = xt
		L = p
		N = V
		O = i
		I = al
		goto b
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = pC
	pD = m.G11
	if pC != 0 {
		J = g
		K = pD
		L = p
		N = V
		O = i
		I = al
		goto b
	}
	am = b
	an = g
	ao = pD
	ap = p
	aq = V
	ar = i
	as = al
	goto d
p:
	if bA != 0 {
		cE = bA
		goto aX
	}
	r = I
	s = J
	t = 1022
	u = n
	v = K
	w = f
	x = j
	y = d
	z = k
	A = l
	B = L
	C = q
	D = N
	E = O
	F = 0
	goto a
hh:
	pI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if pG != 0 {
		goto hi
	}
	pJ = pI
hj:
	xE = m.Env.PyLong_FromLong(m, pJ+1)
	a = m.M
	bA = xE
	goto p
dE:
	xB = m.G27
	if pE != xB {
		goto hk
	}
	x7 = *(*float64)(unsafe.Add(a, uint32(I)+8))
	xC = m.Env.PyFloat_FromDouble(m, base.F64_add(x7, float64(1)))
	a = m.M
	bA = xC
	goto p
dF:
	pG = gN & 2
	pH = int32(uint32(gN) >> 3)
	if pH == 1 {
		goto hh
	}
	if pH != 2 {
		goto hl
	}
	xT = int64(*(*uint32)(unsafe.Add(a, uint32(I)+16)))
	xU = int64(*(*uint32)(unsafe.Add(a, uint32(I)+12)))
	rx = xT<<30 | xU
	if pG != 0 {
		goto hm
	}
	ry = rx
hn:
	xw = m.Env.PyLong_FromLongLong(m, ry+1)
	a = m.M
	bA = xw
	goto p
hl:
	xx = m.G26
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+48))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	xA = m.T0[xz].(func(*base.Module, int32, int32) int32)(m, I, bz)
	a = m.M
	bA = xA
	goto p
hm:
	ry = 0 - rx
	goto hn
hk:
	xD = m.Env.PyNumber_InPlaceAdd(m, I, bz)
	a = m.M
	bA = xD
	goto p
hi:
	pJ = 0 - pI
	goto hj
do:
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = pR
	pS = 0
	if pR != 0 {
		aY = cG
		aZ = cH
		a0 = cI
		a1 = cJ
		a2 = cK
		a3 = cL
		a4 = pS
		a5 = cM
		a6 = cN
		goto f
	}
	pT = cF
	pU = cG
	pV = cH
	pW = cI
	pX = cJ
	pY = cK
	pZ = cL
	p0 = pS
	p1 = cM
	p2 = cN
	goto aS
}
func Fn3280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hy, b, dh, hz, cc, cd, di, ce, dj, hA, hB, dk, hC, dl, hD, dm int32
	var cf, hE, bx, hF, hG, hH, by, dn, do, bz, dp, cg, ch, dq, hI, dr int32
	var hJ, ds, f, i, ci, dt, cj, hK, du, dv, dw, dx, aH, hL, dy, dz int32
	var dA, hM, hN, hO, bA, dB, dC, dD, ck, aI, dE, dF, dG, dH, cl, dI int32
	var hP, dJ, dK, cm, aJ, dL, aO, hQ, cn, bB, dM, h, dN, c, dO, aa int32
	var hR, co, ab, hS, dP, cp, dQ, cq, dR, hT, ac, u, v, dS, hU, dT int32
	var hV, dU, hW, hX, S, hY, dV, hZ, dW, h0, h1, ad, aP, h2, h3, g int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, h4, h5, d6, d7, bC, d8, h6 int32
	var cr, bD, d9, h7, ea, cs, eb, ec, aQ, h8, h9, ia, ib, ed, ee, ic int32
	var id, ie, bE, ef, bF, eg, ct, eh, ei, ej, cu, ek, aR, aS, aT, el int32
	var em, w, en, eo, ig, ih, bG, T, ep, ii, aK, ij, aU, ik, il, eq int32
	var er, es, et, eu, ev, r, k, s, ew, ex, ey, ez, eA, eB, im, in int32
	var eC, eD, eE, io, cv, eF, eG, p, ip, iq, eH, eI, eJ, ir, cw, bH int32
	var eK, l, eL, x, is, eM, it, eN, iu, iv, Q, iw, eO, ix, eP, iy int32
	var iz, e, bI, eQ, eR, j, aV, eS, cx, aL, cy, n, cz, aW, cA, q int32
	var cB, eT, eU, eV, iA, iB, aX, aY, eW, eX, cC, cD, eY, eZ, bJ, ae int32
	var U, bK, e0, d, e1, e2, e3, e4, e5, e6, e7, iC, iD, iE, iF, e8 int32
	var e9, fa, bL, cE, fb, fc, fd, fe, ff, iG, cF, iH, aZ, fg, fh, fi int32
	var iI, iJ, iK, cG, iL, aM, V, t, bM, fj, fk, fl, fm, fn, iM, cH int32
	var iN, a0, fo, fp, fq, iO, iP, iQ, cI, iR, W, aN, y, a1, fr, fs int32
	var ft, fu, fv, fw, iS, fx, iT, fy, iU, iV, af, fz, cJ, fA, fB, z int32
	var fC, fD, bN, fE, iW, iX, fF, fG, cK, fH, fI, fJ, cL, cM, cN, iY int32
	var fK, fL, fM, bO, bP, bQ, bR, bS, bT, fN, bU, fO, fP, fQ, fR, fS int32
	var fT, fU, bV, bW, bX, bY, bZ, b0, b1, fV, fW, b2, cO, cP, fX, fY int32
	var iZ, i0, i1, i2, i3, cQ, cR, cS, cT, fZ, f0, a2, a3, a4, f1, f2 int32
	var a5, a6, b3, b4, f3, f4, X, f5, f6, f7, f8, f9, a7, i4, ag, Y int32
	var i5, ga, i6, i7, i8, i9, ja, cU, gb, gc, cV, jb, gd, cW, ge, jc int32
	var jd, cX, je, b5, gf, b6, gg, gh, gi, gj, b7, gk, gl, gm, gn, gp int32
	var gq, gr, ah, gs, b8, gt, gu, gv, gw, gx, gy, gz, gA, o, cY, gB int32
	var gC, gD, gE, gF, cZ, c0, c1, c2, c3, c4, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, gP, gQ, R, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, gR, gS, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, g7, g8, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, a8, a9 int32
	var ba, bb, bc, bd, b9, be, bf, bg, bh, bi, g9, dg, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, ha, hb, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, Z, P, aG, hs, ht, ca, hu, hv, cb, hw, hx int32
	var bv, bw int32
	var jf int64
	_, _, _, _, _, _ = hH, hL, hO, ib, ie, i3
	hy = m.G0
	b = hy - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	dh = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hz
	jf = *(*int64)(unsafe.Add(a, uint32(dh)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jf
	if l3 == 0 {
		goto Y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto r
	}
	if cc == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 9346
	hL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aX
	}
	dy = aH + 4318
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
	if l2 < 1 {
		goto aZ
	}
	dz = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dz
	if l2 < 1 {
		goto a1
	}
	dA = aH + 18628
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dA
	hM = m.G13
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, aH+88888, b)
	a = m.M
g:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bA == 0 {
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dB {
		goto s
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dC
	if dC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
s:
	dD = m.G1
	Fn3185(m, dD+9193, 310, dD+1049)
	a = m.M
	bv = 0
	bw = b
h:
	m.G0 = bw + 144
	return bv
e:
	hs = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hs {
		goto ab
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ht
	if ht != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(P)+104))
	if ca == 0 {
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hu {
		goto t
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hv
	if hv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(P)+108))
	if cb == 0 {
		bv = Z
		bw = P
		goto h
	}
	hw = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hw {
		bv = Z
		bw = P
		goto h
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hx
	if hx != 0 {
		bv = Z
		bw = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bv = Z
	bw = P
	goto h
i:
	if aD == 0 {
		goto u
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hc {
		goto u
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hd
	if hd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
u:
	if ay == 0 {
		goto v
	}
	he = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < he {
		goto v
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hf
	if hf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
v:
	if az == 0 {
		goto w
	}
	hg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hg {
		goto w
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hh
	if hh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
w:
	if aA == 0 {
		goto x
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hi {
		goto x
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hj
	if hj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if aw == 0 {
		goto y
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hk {
		goto y
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hl
	if hl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
y:
	if aE == 0 {
		goto z
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hm {
		goto z
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hn
	if hn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ho {
		goto A
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hp
	if hp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aF == 0 {
		Z = av
		P = ax
		aG = aB
		goto e
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hq {
		Z = av
		P = ax
		aG = aB
		goto e
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hr
	if hr != 0 {
		Z = av
		P = ax
		aG = aB
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	Z = av
	P = ax
	aG = aB
	goto e
B:
	ha = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ha {
		av = bj
		aw = bk
		ax = bl
		ay = bm
		az = bn
		aA = bo
		aB = bp
		aC = br
		aD = bs
		aE = bt
		aF = bu
		goto i
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hb
	if hb != 0 {
		av = bj
		aw = bk
		ax = bl
		ay = bm
		az = bn
		aA = bo
		aB = bp
		aC = br
		aD = bs
		aE = bt
		aF = bu
		goto i
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	av = bj
	aw = bk
	ax = bl
	ay = bm
	az = bn
	aA = bo
	aB = bp
	aC = br
	aD = bs
	aE = bt
	aF = bu
	goto i
j:
	g9 = m.G1
	Fn3185(m, g9+9193, b9, g9+1049)
	a = m.M
	dg = 0
	if be == dg {
		av = dg
		aw = a8
		ax = a9
		ay = ba
		az = bb
		aA = bc
		aB = bd
		aC = bf
		aD = bg
		aE = bh
		aF = bi
		goto i
	}
	bj = dg
	bk = a8
	bl = a9
	bm = ba
	bn = bb
	bo = bc
	bp = bd
	bq = be
	br = bf
	bs = bg
	bt = bh
	bu = bi
	goto B
C:
	a8 = c5
	a9 = b
	ba = de
	bb = db
	bc = df
	bd = c8
	b9 = c9
	be = da
	bf = c6
	bg = dd
	bh = c7
	bi = dc
	goto j
ac:
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	c5 = gX
	c6 = gY
	c7 = gZ
	c8 = g0
	c9 = g1
	da = g3
	db = g4
	dc = g5
	dd = g6
	de = g7
	df = g8
	goto C
k:
	if ak == 0 {
		goto D
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gT {
		goto D
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gU
	if gU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	if ao == 0 {
		c5 = ai
		c6 = aj
		c7 = al
		c8 = am
		c9 = an
		da = ap
		db = aq
		dc = ar
		dd = as
		de = at
		df = au
		goto C
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gV {
		c5 = ai
		c6 = aj
		c7 = al
		c8 = am
		c9 = an
		da = ap
		db = aq
		dc = ar
		dd = as
		de = at
		df = au
		goto C
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gW
	if gW != 0 {
		a8 = ai
		a9 = b
		ba = at
		bb = aq
		bc = au
		bd = am
		b9 = an
		be = ap
		bf = aj
		bg = as
		bh = al
		bi = ar
		goto j
	}
	gX = ai
	gY = aj
	gZ = al
	g0 = am
	g1 = an
	g2 = ao
	g3 = ap
	g4 = aq
	g5 = ar
	g6 = as
	g7 = at
	g8 = au
	goto ac
a:
	gR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gR {
		ai = A
		aj = B
		ak = C
		al = D
		am = F
		an = G
		ao = H
		ap = I
		aq = J
		ar = K
		as = L
		at = N
		au = O
		goto k
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gS
	if gS != 0 {
		ai = A
		aj = B
		ak = C
		al = D
		am = F
		an = G
		ao = H
		ap = I
		aq = J
		ar = K
		as = L
		at = N
		au = O
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ai = A
	aj = B
	ak = C
	al = D
	am = F
	an = G
	ao = H
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = O
	goto k
ad:
	R = 0
	A = R
	B = R
	C = gP
	D = R
	E = f
	F = f
	G = 311
	H = gQ
	I = R
	J = R
	K = R
	L = R
	N = R
	O = R
	goto a
ae:
	gP = 0
	gQ = gO
	goto ad
f:
	dN = 0
	c = m.Env.PyList_New(m, dN)
	a = m.M
	if c != 0 {
		goto a3
	}
	dO = m.G1
	Fn3185(m, dO+9193, 312, dO+1049)
	a = m.M
	Z = dN
	P = b
	aG = h
	goto e
af:
	if 1073741823 < cn {
		h = bB
		goto f
	}
	dM = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		h = bB
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = bB
	goto f
a4:
	if 1073741823 < cj {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
a5:
	ck = 0
	aI = m.Env.PyLong_FromLong(m, ck)
	a = m.M
	if aI == ck {
		gO = ck
		goto ae
	}
	dE = 0
	dF = Fn3281(m, aI, f)
	a = m.M
	if dF < dE {
		gP = aI
		gQ = dE
		goto ad
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ag:
	if dF == 0 {
		goto a6
	}
	cl = 0
	dI = m.Env.PyLong_FromLong(m, cl)
	a = m.M
	if dI == cl {
		gO = cl
		goto ae
	}
	hP = *(*int32)(unsafe.Add(a, uint32(f)))
	cm = hP
	aJ = dI
a7:
	if 1073741823 < cm {
		goto ah
	}
	dL = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aO {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aO + 1
	if aO == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	hQ = *(*int32)(unsafe.Add(a, uint32(f)))
	cn = hQ
	bB = aJ
	goto af
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ci {
		cj = ci
		goto a8
	}
	dt = ci + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	cj = dt
a8:
	hK = m.G5
	if f != hK {
		goto a4
	}
	du = m.G5
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < dv {
		h = du
		goto f
	}
	dw = m.G5
	dx = dv + 1
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	cn = dx
	bB = dw
	goto af
Y:
	switch l2 + -1 {
	case 0:
		cg = 0
		goto ai
	case 1:
		goto a9
	default:
		goto aW
	}
r:
	by = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if by == 0 {
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dn {
		goto g
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = do
	if do != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto g
Z:
	hA = m.G1
	hB = Fn3225(m, l3, l1+l2<<2, b+112, b+104, l2, cc, hA+9346)
	a = m.M
	if hB < 0 {
		goto r
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dk != 0 {
		cf = dk
		goto ba
	}
	hC = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < dl {
		goto bb
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = dl + 1
bb:
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dm
	cf = dm
ba:
	if l2 != 0 {
		f = cf
		goto l
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if hE != 0 {
		f = cf
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx + 9346
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx + 89434
	hF = m.G13
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, bx+88888, b+80)
	a = m.M
	goto r
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dj {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dj + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	goto Z
aV:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < di {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = di + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cd
	goto aa
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dq {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dq + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	if cg != 0 {
		f = cg
		goto l
	}
	hI = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < dr {
		goto bf
	}
	hJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(hJ))) = dr + 1
bf:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	f = ds
	goto l
a9:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dp {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dp + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	cg = bz
	goto ai
aX:
	dy = aH + 5029
	goto aY
aZ:
	dz = 1
	goto a0
a1:
	dA = aH + 89434
	goto a2
a6:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(dJ <= 1073741823) {
		h = f
		goto f
	}
	dK = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	cm = dK
	aJ = f
	goto a7
a3:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	co = hR
bh:
	ab = *(*int32)(unsafe.Add(a, uint32(co)))
	if ab == 0 {
		goto bi
	}
	hS = m.G5
	if ab != hS {
		goto bj
	}
bi:
	dP = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if dP != 0 {
		co = dP
		goto bh
	}
	cp = 0
	ac = cp
	u = cp
	v = cp
bk:
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dS {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dS + 1
bl:
	hU = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[38])))
	hV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if dU == 0 {
		goto bm
	}
	hW = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, i, dT)
	a = m.M
	S = hW
bn:
	if S != 0 {
		goto bo
	}
	b3 = i
	b4 = 0
bp:
	f3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < f3 {
		X = b4
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = f4
	if f4 != 0 {
		X = b4
		goto m
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	X = b4
m:
	if X == 0 {
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f5 {
		goto b
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f6
	if f6 == 0 {
		f9 = X
		goto aj
	}
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	i4 = m.G60
	if a7 == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(i4)))
	if ag != Y {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = 0
	b6 = a7
br:
	gg = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gg {
		goto F
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gh
	if gh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
F:
	gi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gi {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gi + 1
bs:
	gj = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = ac
	if b7 == 0 {
		goto G
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gk {
		goto G
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gl
	if gl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
G:
	if u == 0 {
		goto H
	}
	gm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gm {
		goto H
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gn
	if gn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	gp = 0
	if v == gp {
		goto I
	}
	gq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gq {
		goto I
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gr
	if gr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	ah = 0
	bj = c
	bk = ah
	bl = b
	bm = ah
	bn = ah
	bo = ah
	bp = h
	bq = c
	br = ah
	bs = gp
	bt = ah
	bu = ah
	goto B
bj:
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dQ + 1
bt:
	cq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dR + 1
bu:
	hT = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	ac = ab
	u = cq
	v = hT
	goto bk
bm:
	hX = m.Env.PyObject_GetAttr(m, i, dT)
	a = m.M
	S = hX
	goto bn
ak:
	gN = 0
	a8 = gG
	a9 = b
	ba = gH
	bb = gI
	bc = gJ
	bd = h
	b9 = gK
	be = c
	bf = gN
	bg = gL
	bh = gM
	bi = gN
	goto j
J:
	gG = cZ
	gH = c0
	gI = c1
	gJ = c2
	gK = c3
	gL = c4
	gM = 0
	goto ak
al:
	cZ = 0
	c0 = gB
	c1 = gC
	c2 = gD
	c3 = gE
	c4 = gF
	goto J
aj:
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	goto b
o:
	f7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f7 {
		goto b
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f8
	if f8 != 0 {
		goto b
	}
	f9 = g
	goto aj
bo:
	hY = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[39])))
	hZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dW == 0 {
		goto bv
	}
	h0 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, i, dV)
	a = m.M
	ad = h0
bw:
	if ad != 0 {
		goto bx
	}
	a2 = i
	a3 = 0
	a4 = S
am:
	f1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f1 {
		a5 = a2
		a6 = a3
		goto K
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f2
	if f2 != 0 {
		a5 = a2
		a6 = a3
		goto K
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	a5 = a2
	a6 = a3
K:
	if a5 == 0 {
		X = a6
		goto m
	}
	b3 = a5
	b4 = a6
	goto bp
bv:
	h1 = m.Env.PyObject_GetAttr(m, i, dV)
	a = m.M
	ad = h1
	goto bw
bx:
	aP = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aP == 0 {
		a2 = i
		a3 = ad
		a4 = S
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	g = m.Env.PyObject_VectorcallMethod(m, h3, b+112, int32(-2147483643), int32(0))
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		goto an
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dY
	if dY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	dZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dZ {
		goto ao
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d0
	if d0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d1 {
		goto ap
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d2
	if d2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	d3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d3 {
		goto aq
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d4
	if d4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aq:
	if g == 0 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h4 = m.G21
	if d5 == h4 {
		goto by
	}
	h5 = m.G20
	if d5 != h5 {
		goto bz
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d6 != 3 {
		aQ = d6
		goto ar
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d8 {
		cr = d7
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d8 + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cr = h6
bA:
	bD = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < d9 {
		ea = cr
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = d9 + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ea = h7
bB:
	cs = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(cs)))
	if eb <= 1073741823 {
		ei = bD
		ej = eb
		cu = cs
		ek = bC
		goto as
	}
	aR = bD
	aS = cs
	aT = bC
at:
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		r = aR
		k = aS
		s = aT
		goto p
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em == 0 {
		es = g
		et = aR
		eu = aS
		ev = aT
		goto au
	}
	r = aR
	k = aS
	s = aT
p:
	if u == 0 {
		goto L
	}
	ew = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ew {
		goto L
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ex
	if ex != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	if ac == 0 {
		goto M
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ey {
		goto M
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ez
	if ez != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
M:
	if v == 0 {
		goto N
	}
	eA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eA {
		goto N
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eB
	if eB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	im = *(*int32)(unsafe.Add(a, uint32(s)+4))
	in = m.G35
	if im != in {
		goto bC
	}
	eC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eC {
		p = s
		goto bD
	}
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = eD
	cv = eD
	eF = s
bE:
	if 1073741823 < cv {
		goto av
	}
	eG = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eG
	if eG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	p = eF
bD:
	ip = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iq = m.G35
	if ip != iq {
		goto bF
	}
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	if eH <= 1073741823 {
		goto bG
	}
	l = r
O:
	eL = 0
	x = m.Env.PyNumber_Or(m, p, l)
	a = m.M
	if x != 0 {
		goto bH
	}
	cZ = eL
	c0 = l
	c1 = k
	c2 = 0
	c3 = 319
	c4 = p
	goto J
aw:
	fZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fZ {
		goto ax
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f0
	if f0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	if cT == 0 {
		a5 = cR
		a6 = cS
		goto K
	}
	a2 = cR
	a3 = cS
	a4 = cT
	goto am
P:
	fX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fX {
		goto ay
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fY
	if fY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	iZ = Fn3260(m)
	a = m.M
	if iZ != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	i0 = m.G1
	i1 = m.G38
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_Format(m, i2, i0+37992, b+64)
	a = m.M
bI:
	cQ = 0
	if T == cQ {
		X = b2
		goto m
	}
	cR = cQ
	cS = b2
	cT = cQ
	goto aw
au:
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	r = et
	k = eu
	s = ev
	goto p
bz:
	w = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if w == 0 {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < en {
		goto az
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eo
	if eo != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
az:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ih)+112))
	T = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if T != 0 {
		goto bJ
	}
	ep = 0
	b2 = ep
	cO = ep
	cP = ig + 18628
	goto P
as:
	*(*int32)(unsafe.Add(a, uint32(cu))) = ej + 1
	aR = ei
	aS = cu
	aT = ek
	goto at
bK:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ef {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ef + 1
bL:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eg {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eg + 1
bM:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741824 <= eh {
		aR = bF
		aS = ct
		aT = bE
		goto at
	}
	ei = bF
	ej = eh
	cu = ct
	ek = bE
	goto as
ar:
	if aQ < 4 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	h8 = m.G1
	h9 = m.G38
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, h8+88972, b+32)
	a = m.M
	goto o
by:
	ec = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ec == 3 {
		goto bK
	}
	aQ = ec
	goto ar
bN:
	if aQ < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	ed = m.G1
	if aQ == 1 {
		goto bO
	}
	ee = 18628
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ed + ee
	ic = m.G38
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, ed+37992, b+48)
	a = m.M
	goto o
bO:
	ee = 89434
	goto bP
bJ:
	ii = m.G1
	aK = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aK == 0 {
		b2 = 0
		cO = 1
		cP = ii + 89434
		goto P
	}
	ij = m.G1
	aU = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aU == 0 {
		b2 = aK
		cO = 2
		cP = ij + 18628
		goto P
	}
	ik = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	il = Fn3262(m, ik, 3)
	a = m.M
	if !(0 <= il) {
		cR = w
		cS = aK
		cT = aU
		goto aw
	}
	eq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eq {
		r = aK
		k = aU
		s = T
		goto p
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = er
	if er != 0 {
		r = aK
		k = aU
		s = T
		goto p
	}
	es = w
	et = aK
	eu = aU
	ev = T
	goto au
aA:
	gB = r
	gC = k
	gD = 0
	gE = fV
	gF = fW
	goto al
bC:
	eE = m.Env.PyFrozenSet_New(m, s)
	a = m.M
	if eE == 0 {
		fV = 317
		fW = s
		goto aA
	}
	io = *(*int32)(unsafe.Add(a, uint32(s)))
	cv = io
	eF = eE
	goto bE
aB:
	if 1073741823 < cw {
		l = bH
		goto O
	}
	eK = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eK
	if eK != 0 {
		l = bH
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = bH
	goto O
bF:
	eJ = m.Env.PyFrozenSet_New(m, r)
	a = m.M
	if eJ != 0 {
		goto bQ
	}
	fV = 318
	fW = p
	goto aA
bG:
	eI = eH + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = eI
	cw = eI
	bH = r
	goto aB
bQ:
	ir = *(*int32)(unsafe.Add(a, uint32(r)))
	cw = ir
	bH = eJ
	goto aB
bH:
	is = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[41])))
	it = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if eN == 0 {
		goto bR
	}
	iu = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, i, eM)
	a = m.M
	Q = iu
bS:
	if Q != 0 {
		goto bT
	}
	cZ = eL
	c0 = l
	c1 = k
	c2 = x
	c3 = 320
	c4 = p
	goto J
bR:
	iv = m.Env.PyObject_GetAttr(m, i, eM)
	a = m.M
	Q = iv
	goto bS
bT:
	iw = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[42])))
	ix = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if eP == 0 {
		goto bU
	}
	iy = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, Q, eO)
	a = m.M
	e = iy
bV:
	if e != 0 {
		goto bW
	}
	bI = 0
	bO = bI
	bP = Q
	bQ = bI
	bR = bI
	bS = 320
	bT = bI
Q:
	fN = bO
	bU = bP
	fO = bQ
	fP = bR
	fQ = bS
	fR = 0
	fS = bT
bX:
	fT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aC:
	bV = fN
	bW = 0
	bX = fO
	bY = fP
	bZ = fQ
	b0 = fR
	b1 = fS
aD:
	if bY == 0 {
		ai = e
		aj = bV
		ak = bW
		al = bX
		am = h
		an = bZ
		ao = b0
		ap = c
		aq = k
		ar = b1
		as = p
		at = l
		au = x
		goto k
	}
	A = e
	B = bV
	C = bW
	D = bX
	E = bY
	F = h
	G = bZ
	H = b0
	I = c
	J = k
	K = b1
	L = p
	N = l
	O = x
	goto a
bU:
	iz = m.Env.PyObject_GetAttr(m, Q, eO)
	a = m.M
	e = iz
	goto bV
bW:
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aE:
	j = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if j == 0 {
		gG = e
		gH = l
		gI = k
		gJ = x
		gK = 321
		gL = p
		gM = 0
		goto ak
	}
	aV = 0
	eS = m.Env.PyIter_Next(m, j)
	a = m.M
	if eS == aV {
		cL = aV
		cM = aV
		cN = aV
		goto aF
	}
	cx = 0
	cy = cx
	cz = eS
	cA = cx
	cB = cx
	aL = cy
	n = cz
	aW = cA
	q = cB
bY:
	if aW == 0 {
		goto R
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eT {
		goto R
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eU
	if eU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
R:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eV + 1
bZ:
	iA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iB = m.G28
	if iA == iB {
		goto b0
	}
	bJ = -2147483647
	ae = e
	U = 0
	bK = b + 116
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	e0 = 0
	d = Fn3178(m, ae, bK, bJ, e0)
	a = m.M
	if U == e0 {
		goto T
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e1 {
		goto T
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e2
	if e2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e3 {
		goto aG
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e4
	if e4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aG:
	if d != 0 {
		goto b1
	}
	e5 = 0
	A = e
	B = aL
	C = e5
	D = n
	E = j
	F = h
	G = 322
	H = e5
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
aF:
	iY = Fn3260(m)
	a = m.M
	if iY == 0 {
		goto b2
	}
	A = e
	B = cL
	C = 0
	D = cM
	E = j
	F = h
	G = 321
	H = aV
	I = c
	J = k
	K = cN
	L = p
	N = l
	O = x
	goto a
aH:
	bV = d
	bW = fJ
	bX = n
	bY = j
	bZ = fz
	b0 = 0
	b1 = a1
	goto aD
b3:
	fJ = fI
	goto aH
b0:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eW {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eW + 1
b4:
	eX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eX {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eX + 1
b5:
	cC = 2
	cD = b + 112
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eY {
		bJ = cC
		ae = aX
		U = aY
		bK = cD
		goto S
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eZ
	if eZ != 0 {
		bJ = cC
		ae = aX
		U = aY
		bK = cD
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bJ = cC
	ae = aX
	U = aY
	bK = cD
	goto S
b1:
	if aL == 0 {
		goto U
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e6 {
		goto U
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e7
	if e7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	iC = m.G11
	if d == iC {
		goto aI
	}
	iD = m.G12
	if d == iD {
		goto aI
	}
	iE = m.G5
	if d != iE {
		goto b6
	}
aI:
	iF = m.G11
	fa = base.B2i32(d == iF)
b7:
	if fa == 0 {
		cK = q
		goto aJ
	}
	bL = 0
	cE = 324
	fb = m.Env.PySequence_Contains(m, p, n)
	a = m.M
	if bL <= fb {
		goto b8
	}
	A = e
	B = d
	C = bL
	D = n
	E = j
	F = h
	G = cE
	H = 0
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
b6:
	e8 = 0
	e9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if e8 <= e9 {
		fa = e9
		goto b7
	}
	A = e
	B = d
	C = e8
	D = n
	E = j
	F = h
	G = 323
	H = 0
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
aK:
	goto b3
aJ:
	fH = m.Env.PyIter_Next(m, j)
	a = m.M
	if fH != 0 {
		cy = d
		cz = fH
		cA = n
		cB = cK
		aL = cy
		n = cz
		aW = cA
		q = cB
		goto bY
	}
	cL = d
	cM = n
	cN = cK
	goto aF
b8:
	if fb == 1 {
		goto b9
	}
	fc = m.G12
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < fd {
		t = fc
		goto c
	}
	fe = m.G12
	*(*int32)(unsafe.Add(a, uint32(fe))) = fd + 1
	t = fe
c:
	bM = 325
	fj = m.Env.PySequence_Contains(m, l, n)
	a = m.M
	if fj < 0 {
		bO = d
		bP = t
		bQ = n
		bR = j
		bS = bM
		bT = q
		goto Q
	}
	if fj == 1 {
		goto ca
	}
	fk = m.G12
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < fl {
		y = fk
		goto d
	}
	fm = m.G12
	*(*int32)(unsafe.Add(a, uint32(fm))) = fl + 1
	y = fm
d:
	a1 = Fn3264(m, t, y)
	a = m.M
	if a1 != 0 {
		goto cb
	}
	fN = d
	bU = t
	fO = n
	fP = j
	fQ = bM
	fR = y
	fS = q
	goto bX
b9:
	ff = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[43])))
	cF = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[44])))
	iH = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, iG, cF, iH)
	a = m.M
	if aZ == 0 {
		goto cc
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fg {
		t = aZ
		goto c
	}
	fh = fg + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fh
	aM = fh
	V = aZ
cd:
	if 1073741823 < aM {
		t = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
	if aM == 1073741823 {
		t = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	if aM != 0 {
		t = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	t = V
	goto c
cc:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto aL
	}
	iI = m.G15
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, fi, iJ)
	a = m.M
	if iK != 0 {
		goto ce
	}
	A = e
	B = d
	C = bL
	D = n
	E = j
	F = h
	G = cE
	H = 0
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
aL:
	cG = Fn3191(m, cF)
	a = m.M
	if cG != 0 {
		goto cf
	}
	A = e
	B = d
	C = bL
	D = n
	E = j
	F = h
	G = cE
	H = 0
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
cf:
	iL = *(*int32)(unsafe.Add(a, uint32(cG)))
	aM = iL
	V = cG
	goto cd
ca:
	fn = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[43])))
	cH = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[45])))
	iN = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, iM, cH, iN)
	a = m.M
	if a0 == 0 {
		goto cg
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fo {
		y = a0
		goto d
	}
	fp = fo + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fp
	W = a0
	aN = fp
ch:
	if 1073741823 < aN {
		y = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN + 1
	if aN == 1073741823 {
		y = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN
	if aN != 0 {
		y = W
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	y = W
	goto d
cg:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto ci
	}
	iO = m.G15
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_GivenExceptionMatches(m, fq, iP)
	a = m.M
	if iQ == 0 {
		bO = d
		bP = t
		bQ = n
		bR = j
		bS = bM
		bT = q
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	cI = Fn3191(m, cH)
	a = m.M
	if cI == 0 {
		bO = d
		bP = t
		bQ = n
		bR = j
		bS = bM
		bT = q
		goto Q
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cI)))
	W = cI
	aN = iR
	goto ch
cb:
	fr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fr {
		goto aM
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fs
	if fs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	ft = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ft {
		goto aN
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fu
	if fu != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aN:
	if q == 0 {
		goto V
	}
	fv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fv {
		goto V
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fw
	if fw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	iS = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[46])))
	iT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if fy == 0 {
		goto cj
	}
	iU = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, d, fx)
	a = m.M
	af = iU
ck:
	fz = 326
	if af != 0 {
		goto cl
	}
	fJ = 0
	goto aH
cj:
	iV = m.Env.PyObject_GetAttr(m, d, fx)
	a = m.M
	af = iV
	goto ck
cl:
	cJ = Fn3265(m, a1, af)
	a = m.M
	if cJ == 0 {
		fI = af
		goto aK
	}
	fA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fA {
		goto aO
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fB
	if fB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z == 0 {
		bV = d
		bW = 0
		bX = n
		bY = j
		bZ = fz
		b0 = cJ
		b1 = a1
		goto aD
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fC + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = cJ
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	fD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fD <= bN {
		goto aP
	}
	if bN <= fD>>1 {
		goto aP
	}
	fE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fE {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fE + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN + 1
	iW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iW+bN<<2))) = z
co:
	fF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fF {
		goto aQ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fG
	if fG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aQ:
	cK = a1
	goto aJ
aP:
	iX = m.Env.PyList_Append(m, c, z)
	a = m.M
	if iX == -1 {
		fI = z
		goto aK
	}
	goto co
b2:
	fK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fK {
		goto aR
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fL
	if fL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aR:
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fM {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fM + 1
cp:
	bj = c
	bk = e
	bl = b
	bm = l
	bn = k
	bo = x
	bp = h
	bq = c
	br = cL
	bs = p
	bt = cM
	bu = cN
	goto B
n:
	gs = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = ac
	if b8 == 0 {
		goto W
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gt {
		goto W
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gu
	if gu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
W:
	if u == 0 {
		goto X
	}
	gv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gv {
		goto X
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gw
	if gw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	gx = 0
	if v == gx {
		goto aS
	}
	gy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gy {
		goto aS
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gz
	gA = 314
	o = 0
	if gz == o {
		gX = o
		gY = o
		gZ = o
		g0 = h
		g1 = gA
		g2 = v
		g3 = c
		g4 = o
		g5 = o
		g6 = o
		g7 = o
		g8 = o
		goto ac
	}
	a8 = o
	a9 = b
	ba = o
	bb = o
	bc = o
	bd = h
	b9 = gA
	be = c
	bf = o
	bg = o
	bh = o
	bi = o
	goto j
bq:
	i5 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(i5)+84))
	if ga&67108864 == 0 {
		goto cq
	}
	i6 = Fn3226(m, ag, Y)
	a = m.M
	cX = i6
aT:
	if cX == 0 {
		goto n
	}
	je = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	b5 = je
aU:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = gf
	if b5 == gf {
		goto F
	}
	b6 = b5
	goto br
cq:
	i7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+84))
	if -1 < i8 {
		goto q
	}
	if -1 < ga {
		goto q
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if i9&1073741824 == 0 {
		goto q
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if ja&64 == 0 {
		goto q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if cU == 0 {
		goto cr
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if gb < 1 {
		goto n
	}
	gc = gb
	cV = cU + 16
cs:
	jb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if jb == Y {
		b5 = a7
		goto aU
	}
	gd = gc + -1
	if gd == 0 {
		goto n
	}
	gc = gd
	cV = cV + 4
	goto cs
q:
	jd = m.Env.PyErr_GivenExceptionMatches(m, ag, Y)
	a = m.M
	cX = jd
	goto aT
cr:
	cW = ag
ct:
	if cW == 0 {
		goto cu
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cW)+128))
	if ge != Y {
		cW = ge
		goto ct
	}
	b5 = a7
	goto aU
cu:
	jc = m.G18
	cX = base.B2i32(Y == jc)
	goto aT
aS:
	cY = 0
	gB = cY
	gC = cY
	gD = cY
	gE = 314
	gF = gx
	goto al
}
func Fn7465(m *base.Module) int32 {
	a := m.M
	var us, b, jU, ut, hu, uu, dA, jV, jW, uv, uw, ux, jX, ay, uy, jY int32
	var uz, jZ, uA, uB, N, j0, j1, j2, uC, dB, uD, uE, hv, uF, uG, uH int32
	var j3, az, uI, uJ, uK, uL, uM, hw, j4, j5, j6, uN, dC, j7, j8, hx int32
	var uO, uP, ae, j9, ka, uQ, uR, O, kb, kc, uS, uT, uU, uV, kd, ke int32
	var uW, hy, uX, dD, kf, kg, uY, uZ, u0, kh, aA, u1, ki, u2, kj, u3 int32
	var u4, P, kk, kl, u5, dE, u6, u7, hz, u8, u9, va, km, aB, vb, vc int32
	var vd, ve, vf, hA, kn, ko, kp, vg, dF, kq, kr, ks, vh, hB, vi, dG int32
	var kt, ku, vj, vk, vl, kv, br, vm, vn, kw, kx, ky, kz, vo, hC, vp int32
	var dH, kA, kB, vq, vr, vs, kC, aC, vt, kD, vu, kE, vv, vw, dI, kF int32
	var kG, kH, vx, hD, vy, dJ, kI, kJ, vz, vA, vB, kK, aD, vC, kL, vD int32
	var kM, vE, vF, bs, kN, kO, kP, vG, vH, kQ, kR, kS, kT, vI, fk, vJ int32
	var am, kU, kV, vK, vL, vM, kW, aE, vN, kX, vO, kY, vP, vQ, aF, af int32
	var kZ, k0, k1, vR, vS, k2, vT, vU, vV, ag, an, k3, k4, k5, k6, vW int32
	var vX, k7, j, k8, hE, k9, la, lb, lc, vY, vZ, ld, le, fl, lf, v0 int32
	var hF, fm, lg, v1, lh, hG, li, lj, dK, v2, v3, v4, v5, hH, lk, ll int32
	var lm, v6, v7, v8, fn, ln, fo, lo, hI, lp, lq, lr, ls, hJ, dL, dM int32
	var dN, lt, lu, Q, lv, lw, v9, wa, fp, cw, lx, wb, cx, wc, dO, ly int32
	var wd, we, aQ, lz, lA, lB, lC, lD, lE, dP, dQ, dR, lF, lG, lH, lI int32
	var lJ, wf, wg, wh, lK, aG, wi, lL, wj, lM, wk, wl, aH, ao, lN, lO int32
	var wm, wn, hK, hL, lP, lQ, lR, lS, lT, dS, cy, lU, lV, i, lW, lX int32
	var lY, lZ, l0, wo, wp, l1, l2, fq, l3, wq, hM, fr, l4, wr, hN, fs int32
	var l5, ws, hO, ft, l6, wt, l7, hP, l8, l9, dT, wu, wv, ww, wx, hQ int32
	var ma, mb, mc, wy, wz, wA, fu, md, fv, me, fw, mf, fx, mg, hR, mh int32
	var mi, mj, mk, ml, mm, hS, dU, dV, dW, dX, dY, mn, mo, B, mp, mq int32
	var wB, wC, cz, bt, fy, wD, hT, aR, mr, wE, bu, wF, cA, wG, dZ, ms int32
	var wH, wI, cB, mt, mu, mv, mw, mx, my, mz, mA, ap, I, aq, ar, J int32
	var mB, hU, wJ, wK, aS, wL, mC, wM, mD, wN, wO, bv, bw, mE, mF, mG int32
	var wP, wQ, cC, cD, mH, mI, mJ, mK, wR, mL, wS, mM, wT, wU, bx, mN int32
	var wV, wW, aI, cE, mO, mP, mQ, mR, wX, mS, wY, mT, wZ, w0, by, mU int32
	var w1, w2, mV, cF, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, cG int32
	var cH, d0, d1, cI, m7, m8, m9, w3, w4, w5, w6, w7, na, d, f, c int32
	var e, g, h, fz, w8, w9, nb, xa, xb, aT, xc, nc, xd, nd, xe, xf int32
	var bz, ne, nf, ng, nh, xg, xh, ni, nj, nk, xi, hV, nl, xj, xk, K int32
	var nm, nn, no, xl, xm, aU, xn, xo, hW, hX, np, nq, nr, ns, d2, hY int32
	var nt, nu, xp, xq, W, nv, nw, nx, ny, nz, v, nA, cJ, nB, xr, xs int32
	var xt, nC, nD, xu, xv, xw, nE, nF, xx, xy, xz, nG, nH, xA, xB, xC int32
	var nI, nJ, xD, xE, xF, hZ, xG, nK, xH, fA, nL, nM, nN, nO, ah, d3 int32
	var xI, xJ, nP, cK, xK, nQ, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU int32
	var xV, fB, nR, nS, nT, xW, xX, cL, nU, xY, xZ, nV, nW, nX, h0, cM int32
	var nY, x0, x1, nZ, n0, n1, x2, h1, n2, x3, x4, L, n3, n4, h2, ai int32
	var x5, x6, n5, n6, n7, x7, h3, fC, n8, aV, n9, x8, x9, R, oa, ob int32
	var h4, ya, oc, od, yb, yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, fD int32
	var ym, h5, fE, oe, S, of, og, oh, yn, yo, yp, yq, yr, ys, yt, T int32
	var h6, yu, oi, oj, yv, yw, yx, yy, yz, yA, yB, yC, yD, yE, yF, fF int32
	var yG, fG, h7, ok, as, yH, yI, ol, yJ, yK, om, on, oo, op, oq, at int32
	var h8, or, os, ot, ou, ov, ow, X, ox, oy, yL, yM, yN, oz, oA, yO int32
	var yP, yQ, yR, yS, aW, yT, oB, yU, oC, yV, yW, bA, oD, oE, oF, oG int32
	var U, oH, oI, oJ, h9, yX, oK, oL, yY, yZ, y0, y1, y2, y3, y4, y5 int32
	var y6, y7, y8, fH, y9, fI, ia, oM, aX, za, zb, cN, oN, oO, oP, fJ int32
	var oQ, oR, oS, fK, oT, aJ, oU, ib, oV, oW, zc, zd, cO, oX, ze, zf int32
	var oY, oZ, o0, o1, zg, zh, cP, zi, zj, z, d4, o2, o3, o4, zk, zl int32
	var d5, d6, o5, o6, ic, id, o7, o8, bB, d7, fL, fM, o9, pa, pb, pc int32
	var pd, ie, pe, pf, zm, zn, cQ, pg, zo, zp, ph, pi, pj, zq, ig, pk int32
	var zr, zs, aK, pl, pm, ih, zt, zu, Y, pn, po, zv, pp, zw, aj, pq int32
	var pr, zx, zy, C, zz, zA, zB, zC, ps, pt, pu, ii, pv, pw, zD, zE int32
	var cR, px, zF, zG, py, pz, pA, zH, zI, aY, zJ, pB, zK, pC, zL, zM int32
	var bC, pD, pE, pF, zN, zO, pG, pH, pI, zP, zQ, aZ, zR, zS, ij, ik int32
	var pJ, pK, pL, pM, d8, il, pN, pO, a0, pP, pQ, zT, pR, zU, pS, zV int32
	var zW, bD, pT, pU, pV, zX, zY, aL, pW, pX, pY, pZ, zZ, z0, a1, z1 int32
	var p0, z2, p1, z3, z4, a2, cS, p2, p3, p4, p5, z5, z6, a3, z7, p6 int32
	var z8, p7, z9, Aa, aM, p8, p9, Ab, qa, Ac, qb, Ad, Ae, d9, qc, qd int32
	var qe, qf, ak, im, Af, Ag, A, qg, Ah, Ai, a4, Aj, Ak, in, io, qh int32
	var qi, qj, qk, ea, ql, qm, ip, eb, qn, qo, Al, Am, qp, k, qq, qr int32
	var fN, qs, An, Ao, qt, qu, fO, qv, Ap, iq, fP, qw, Aq, qx, ir, qy int32
	var qz, ec, Ar, As, At, Au, is, qA, qB, qC, Av, Aw, Ax, fQ, qD, fR int32
	var qE, it, qF, qG, qH, iu, qI, ed, ee, ef, qJ, qK, V, qL, qM, Ay int32
	var Az, fS, cT, qN, AA, cU, AB, eg, qO, AC, AD, qP, qQ, qR, qS, qT int32
	var qU, bE, bF, bG, qV, qW, qX, qY, qZ, fT, q0, a5, a6, a7, AE, AF int32
	var AG, AH, AI, iv, iw, ix, q1, q2, AJ, AK, AL, AM, AN, bH, bI, bJ int32
	var bK, fU, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg int32
	var rh, ri, rj, iy, AO, AP, fV, rk, rl, rm, fW, eh, ei, ej, ek, el int32
	var em, en, eo, ep, rn, ro, rp, rq, rr, iz, eq, rs, rt, ru, rv, rw int32
	var rx, er, iA, es, ry, rz, rA, rB, rC, rD, fX, et, au, iB, AQ, rE int32
	var AR, AS, AT, AU, AV, AW, AX, AY, AZ, A0, A1, fY, iC, iD, rF, rG int32
	var rH, rI, rJ, rK, rL, rM, aN, A2, A3, rN, A4, A5, rO, rP, rQ, rR int32
	var rS, iE, iF, rT, rU, rV, rW, bL, rX, rY, rZ, r0, fZ, r1, r2, r3 int32
	var eu, w, x, D, E, F, G, H, y, a8, r4, r5, r6, A6, iG, A7 int32
	var A8, ev, r7, r8, A9, iH, Ba, Bb, cV, r9, sa, Bc, Bd, iI, sb, sc int32
	var iJ, sd, se, sf, sg, sh, si, sj, sk, sl, sm, a9, ba, bb, bc, bd int32
	var ew, iK, iL, iM, iN, iO, iP, iQ, sn, so, sp, sq, f0, iR, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, f1, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, sr, i5, i6, i7, ss, st, Be int32
	var Bf, Bg, Bh, Bi, gf, gg, gh, gi, gj, l, su, sv, sw, Bj, i8, Bk int32
	var ex, sx, sy, Bl, Bm, Bn, sz, aO, Bo, sA, Bp, sB, Bq, Br, i9, Z int32
	var sC, sD, av, aw, gk, sE, aa, sF, sG, ab, ac, ad, al, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, sH, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, sI, sJ, ja, jb int32
	var jc, jd, aP, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW int32
	var ey, b0, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, sX, sY int32
	var je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, sZ, s0, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, g0, s1, s2, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, s3, eX int32
	var s4, ax, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th, ti int32
	var tj, tk, tl, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, tm, tn, eY, eZ, e0, hh, e1, e2, e3, e4, e5, e6, ch int32
	var e7, e8, e9, fa, to, tp, tq, jr, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, tr, ts, ci, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, tt, tu, tv, dl, js, jt, dm, n, o, p, q int32
	var r, s, t, u, fb, fc, fd, fe, ff, fg, fh, fi, fj, tw, tx, ty int32
	var tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO int32
	var tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, ju, jv int32
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, t3, jH, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, t4, t5, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh int32
	var ui, uj, uk, ul, um, un, uo, up, uq, ur, cv int32
	_, _, _, _, _, _, _, _, _, _, _ = v5, v8, wx, wA, w7, yr, Au, Ax, AI, AN, Bi
	us = m.G0
	b = us - 224
	m.G0 = b
	jU = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[47])))
	hu = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[48])))
	uu = *(*int32)(unsafe.Add(a, uint32(hu)+12))
	dA = m.Env.X_PyDict_GetItem_KnownHash(m, ut, hu, uu)
	a = m.M
	if dA == 0 {
		goto cJ
	}
	jV = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < jV {
		ay = dA
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = jV + 1
	ay = dA
ap:
	uy = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[49])))
	uz = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(uz)+72))
	if jZ == 0 {
		goto cK
	}
	uA = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, ay, jY)
	a = m.M
	N = uA
cL:
	j0 = 0
	if N != 0 {
		goto cM
	}
	jb = ay
	jc = j0
	jd = 671
aq:
	aP = 0
	sK = aP
	sL = jb
	sM = aP
	sN = jc
	sO = jd
	sP = aP
	sQ = aP
	sR = aP
	sS = aP
	sT = aP
	sU = aP
	sV = aP
cN:
	sW = 0
	ey = sK
	b0 = sL
	ez = sM
	eA = sN
	eB = sO
	eC = sW
	eD = sW
	eE = sP
	eF = sQ
	eG = sR
	eH = sS
	eI = sT
	eJ = sU
	eK = sV
o:
	sX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < sX {
		goto ar
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = sY
	if sY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ar:
	je = ey
	jf = eA
	jg = eB
	jh = eC
	ji = eK
	jj = eD
	jk = ez
	jl = eE
	jm = eF
	jn = eG
	jo = eH
	jp = eI
	jq = eJ
cO:
	if jh == 0 {
		eL = je
		eM = jf
		eN = jg
		eO = ji
		eP = jj
		eQ = jk
		eR = jl
		eS = jm
		eT = jn
		eU = jo
		eV = jp
		eW = jq
		goto A
	}
	gC = je
	gD = jf
	gE = jg
	gF = jh
	gG = ji
	gH = jj
	gI = jk
	gJ = jl
	gK = jm
	gL = jn
	gM = jo
	gN = jp
	gO = jq
cP:
	sZ = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < sZ {
		eL = gC
		eM = gD
		eN = gE
		eO = gG
		eP = gH
		eQ = gI
		eR = gJ
		eS = gK
		eT = gL
		eU = gM
		eV = gN
		eW = gO
		goto A
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = s0
	if s0 != 0 {
		eL = gC
		eM = gD
		eN = gE
		eO = gG
		eP = gH
		eQ = gI
		eR = gJ
		eS = gK
		eT = gL
		eU = gM
		eV = gN
		eW = gO
		goto A
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
	eL = gC
	eM = gD
	eN = gE
	eO = gG
	eP = gH
	eQ = gI
	eR = gJ
	eS = gK
	eT = gL
	eU = gM
	eV = gN
	eW = gO
A:
	if eP == 0 {
		cW = eL
		cX = eM
		cY = eN
		cZ = eO
		c0 = eQ
		c1 = eR
		c2 = eS
		c3 = eT
		c4 = eU
		c5 = eV
		c6 = eW
		goto p
	}
	gP = eL
	gQ = eM
	gR = eN
	gS = eO
	gT = eP
	gU = eQ
	gV = eR
	gW = eS
	gX = eT
	gY = eU
	gZ = eV
	g0 = eW
cQ:
	s1 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < s1 {
		cW = gP
		cX = gQ
		cY = gR
		cZ = gS
		c0 = gU
		c1 = gV
		c2 = gW
		c3 = gX
		c4 = gY
		c5 = gZ
		c6 = g0
		goto p
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = s2
	if s2 != 0 {
		cW = gP
		cX = gQ
		cY = gR
		cZ = gS
		c0 = gU
		c1 = gV
		c2 = gW
		c3 = gX
		c4 = gY
		c5 = gZ
		c6 = g0
		goto p
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	cW = gP
	cX = gQ
	cY = gR
	cZ = gS
	c0 = gU
	c1 = gV
	c2 = gW
	c3 = gX
	c4 = gY
	c5 = gZ
	c6 = g0
p:
	be = 0
	if cW == be {
		b1 = be
		b2 = be
		b3 = cX
		b4 = cY
		b5 = cZ
		b6 = c0
		b7 = c1
		b8 = c2
		b9 = c3
		ca = c4
		cb = c5
		cc = c6
		cd = be
		ce = be
		cf = be
		cg = be
		goto j
	}
	bf = cW
	bg = cX
	bh = cY
	bi = cZ
	bj = c0
	bk = c1
	bl = c2
	bm = c3
	bn = c4
	bo = c5
	bp = c6
	bq = be
k:
	s3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if s3 <= 1073741823 {
		goto cR
	}
	eX = 0
	b1 = eX
	b2 = eX
	b3 = bg
	b4 = bh
	b5 = bi
	b6 = bj
	b7 = bk
	b8 = bl
	b9 = bm
	ca = bn
	cb = bo
	cc = bp
	cd = eX
	ce = eX
	cf = eX
	cg = bq
j:
	if b5 == 0 {
		eY = b1
		eZ = b2
		e0 = b3
		hh = b4
		e1 = b6
		e2 = b7
		e3 = b8
		e4 = b9
		e5 = ca
		e6 = cb
		ch = cc
		e7 = cd
		e8 = ce
		e9 = cf
		fa = cg
		goto B
	}
	g1 = b1
	g2 = b2
	g3 = b3
	g4 = b4
	g5 = b5
	g6 = b6
	g7 = b7
	g8 = b8
	g9 = b9
	ha = ca
	hb = cb
	hc = cc
	hd = cd
	he = ce
	hf = cf
	hg = cg
cS:
	tm = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < tm {
		eY = g1
		eZ = g2
		e0 = g3
		hh = g4
		e1 = g6
		e2 = g7
		e3 = g8
		e4 = g9
		e5 = ha
		e6 = hb
		ch = hc
		e7 = hd
		e8 = he
		e9 = hf
		fa = hg
		goto B
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = tn
	if tn != 0 {
		eY = g1
		eZ = g2
		e0 = g3
		hh = g4
		e1 = g6
		e2 = g7
		e3 = g8
		e4 = g9
		e5 = ha
		e6 = hb
		ch = hc
		e7 = hd
		e8 = he
		e9 = hf
		fa = hg
		goto B
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
	eY = g1
	eZ = g2
	e0 = g3
	hh = g4
	e1 = g6
	e2 = g7
	e3 = g8
	e4 = g9
	e5 = ha
	e6 = hb
	ch = hc
	e7 = hd
	e8 = he
	e9 = hf
	fa = hg
B:
	if ch == 0 {
		goto C
	}
	to = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < to {
		goto C
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = tp
	if tp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
C:
	tq = m.G1
	Fn7350(m, tq+35340, hh, tq+2462)
	a = m.M
	jr = 0
	if eZ == jr {
		ci = eY
		hi = e0
		hj = jr
		hk = e1
		hl = e2
		hm = e3
		hn = e4
		ho = e5
		hp = e6
		hq = e7
		hr = e8
		hs = e9
		ht = fa
		goto D
	}
	c7 = eY
	c8 = eZ
	c9 = e0
	da = jr
	db = e1
	dc = e2
	dd = e3
	de = e4
	df = e5
	dg = e6
	dh = e7
	di = e8
	dj = e9
	dk = fa
E:
	tr = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < tr {
		ci = c7
		hi = c9
		hj = da
		hk = db
		hl = dc
		hm = dd
		hn = de
		ho = df
		hp = dg
		hq = dh
		hr = di
		hs = dj
		ht = dk
		goto D
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ts
	if ts != 0 {
		ci = c7
		hi = c9
		hj = da
		hk = db
		hl = dc
		hm = dd
		hn = de
		ho = df
		hp = dg
		hq = dh
		hr = di
		hs = dj
		ht = dk
		goto D
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	ci = c7
	hi = c9
	hj = da
	hk = db
	hl = dc
	hm = dd
	hn = de
	ho = df
	hp = dg
	hq = dh
	hr = di
	hs = dj
	ht = dk
D:
	tt = 0
	if ci == tt {
		goto F
	}
	tu = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < tu {
		goto F
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = tv
	if tv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
F:
	jH = tt
	jI = hi
	jJ = hj
	jK = hk
	jL = hl
	jM = hm
	jN = hn
	jO = ho
	jP = hp
	jQ = hq
	jR = hr
	jS = hs
	jT = ht
cT:
	if jI == 0 {
		cj = jH
		ck = jJ
		cl = jK
		cm = jL
		cn = jM
		co = jN
		cp = jO
		cq = jP
		cr = jQ
		cs = jR
		ct = jS
		cu = jT
		goto G
	}
	dn = jH
	do = jI
	dp = jJ
	dq = jK
	dr = jL
	ds = jM
	dt = jN
	du = jO
	dv = jP
	dw = jQ
	dx = jR
	dy = jS
	dz = jT
H:
	t4 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < t4 {
		cj = dn
		ck = dp
		cl = dq
		cm = dr
		cn = ds
		co = dt
		cp = du
		cq = dv
		cr = dw
		cs = dx
		ct = dy
		cu = dz
		goto G
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = t5
	if t5 != 0 {
		cj = dn
		ck = dp
		cl = dq
		cm = dr
		cn = ds
		co = dt
		cp = du
		cq = dv
		cr = dw
		cs = dx
		ct = dy
		cu = dz
		goto G
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	cj = dn
	ck = dp
	cl = dq
	cm = dr
	cn = ds
	co = dt
	cp = du
	cq = dv
	cr = dw
	cs = dx
	ct = dy
	cu = dz
G:
	if cl == 0 {
		goto I
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < t6 {
		goto I
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = t7
	if t7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
I:
	if cm == 0 {
		goto J
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < t8 {
		goto J
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = t9
	if t9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
J:
	if cn == 0 {
		goto K
	}
	ua = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ua {
		goto K
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ub
	if ub != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
K:
	if co == 0 {
		goto L
	}
	uc = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < uc {
		goto L
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ud
	if ud != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
L:
	if cp == 0 {
		goto M
	}
	ue = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ue {
		goto M
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = uf
	if uf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
M:
	if cu == 0 {
		goto N
	}
	ug = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ug {
		goto N
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = uh
	if uh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
N:
	if cj == 0 {
		goto O
	}
	ui = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ui {
		goto O
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = uj
	if uj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
O:
	if cs == 0 {
		goto P
	}
	uk = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < uk {
		goto P
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ul
	if ul != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
P:
	if cr == 0 {
		goto Q
	}
	um = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < um {
		goto Q
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = un
	if un != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
Q:
	if ct == 0 {
		goto R
	}
	uo = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < uo {
		goto R
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = up
	if up != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
R:
	if cq == 0 {
		cv = ck
		goto g
	}
	uq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < uq {
		cv = ck
		goto g
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ur
	if ur != 0 {
		cv = ck
		goto g
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	cv = ck
g:
	m.G0 = b + 224
	return cv
S:
	t3 = m.G1
	Fn7350(m, t3+35340, jv, t3+2462)
	a = m.M
	jH = ju
	jI = jw
	jJ = 0
	jK = jx
	jL = jy
	jM = jz
	jN = jA
	jO = jB
	jP = jC
	jQ = jD
	jR = jE
	jS = jF
	jT = jG
	goto cT
as:
	ju = tR
	jv = tS
	jw = tT
	jx = tU
	jy = tV
	jz = tW
	jA = tX
	jB = tY
	jC = 0
	jD = tZ
	jE = t0
	jF = t1
	jG = t2
	goto S
at:
	tR = tG
	tS = tH
	tT = tI
	tU = tJ
	tV = tK
	tW = tL
	tX = tM
	tY = tN
	tZ = tO
	t0 = tP
	t1 = 0
	t2 = tQ
	goto as
au:
	tG = tw
	tH = tx
	tI = ty
	tJ = tz
	tK = tA
	tL = tB
	tM = tC
	tN = tD
	tO = 0
	tP = tE
	tQ = tF
	goto at
l:
	tw = fb
	tx = fc
	ty = fd
	tz = fe
	tA = ff
	tB = fg
	tC = fh
	tD = fi
	tE = 0
	tF = fj
	goto au
a:
	fb = 0
	fc = n
	fd = o
	fe = p
	ff = q
	fg = r
	fh = s
	fi = t
	fj = u
	goto l
T:
	dm = 0
	n = js
	o = jt
	p = dm
	q = dm
	r = dm
	s = dm
	t = dm
	u = dm
	goto a
h:
	js = dl
	jt = 0
	goto T
av:
	dl = 671
	goto h
cJ:
	jW = m.Env.PyErr_Occurred(m)
	a = m.M
	if jW == 0 {
		goto cU
	}
	uv = m.G15
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	ux = m.Env.PyErr_GivenExceptionMatches(m, jW, uw)
	a = m.M
	if ux == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	jX = Fn7352(m, hu)
	a = m.M
	if jX == 0 {
		goto av
	}
	ay = jX
	goto ap
cK:
	uB = m.Env.PyObject_GetAttr(m, ay, jY)
	a = m.M
	N = uB
	goto cL
aw:
	m.Env.X_Py_Dealloc(m, s5)
	a = m.M
	b1 = s6
	b2 = s7
	b3 = s8
	b4 = s9
	b5 = ta
	b6 = tb
	b7 = tc
	b8 = td
	b9 = te
	ca = tf
	cb = tg
	cc = th
	cd = ti
	ce = tj
	cf = tk
	cg = tl
	goto j
cM:
	j1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < j1 {
		goto ax
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = j2
	if j2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ax:
	uC = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[50])))
	uD = m.G5
	if dB != uD {
		goto cV
	}
	uE = m.G5
	if N != uE {
		goto q
	}
	dC = 1
r:
	j7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < j7 {
		goto ay
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = j8
	if j8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	if dC == 0 {
		goto cW
	}
	hx = 0
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[51])))
	ae = Fn7335(m, uP, hx, hx)
	a = m.M
	if ae != 0 {
		goto cX
	}
	js = 672
	jt = hx
	goto T
az:
	sI = *(*int32)(unsafe.Add(a, uint32(gl)))
	if sI <= 1073741823 {
		goto cY
	}
	b1 = gm
	b2 = gn
	b3 = gp
	b4 = gq
	b5 = gr
	b6 = gs
	b7 = gt
	b8 = gu
	b9 = gv
	ca = gw
	cb = gx
	cc = 0
	cd = gy
	ce = gz
	cf = gA
	cg = gB
	goto j
f:
	sH = 0
	gl = bM
	gm = sH
	gn = sH
	gp = bN
	gq = bO
	gr = bP
	gs = bQ
	gt = bR
	gu = bS
	gv = bT
	gw = bU
	gx = bV
	gy = bW
	gz = bX
	gA = bY
	gB = bZ
	goto az
b:
	al = 0
	bM = ab
	bN = al
	bO = ac
	bP = ad
	bQ = al
	bR = al
	bS = al
	bT = al
	bU = al
	bV = al
	bW = al
	bX = al
	bY = al
	bZ = al
	goto f
aA:
	ab = sF
	ac = sG
	ad = 0
	goto b
cZ:
	uN = m.Env.PyUnicode_Equal(m, N, dB)
	a = m.M
	dC = base.B2i32(uN != 0)
	goto r
q:
	j3 = 671
	az = m.Env.PyObject_RichCompare(m, N, dB, int32(2))
	a = m.M
	if az == 0 {
		sF = N
		sG = j3
		goto aA
	}
	uI = m.G11
	if az == uI {
		goto aB
	}
	uJ = m.G12
	if az == uJ {
		goto aB
	}
	uK = m.G5
	if az != uK {
		goto c0
	}
aB:
	uL = m.G11
	hw = base.B2i32(az == uL)
c1:
	j4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j4 {
		goto aC
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j5
	if j5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aC:
	j6 = 0
	if j6 <= hw {
		dC = hw
		goto r
	}
	ab = N
	ac = j3
	ad = j6
	goto b
cV:
	hv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	uF = m.G27
	if hv == uF {
		goto q
	}
	uG = m.G26
	if hv != uG {
		goto c2
	}
	if N != dB {
		goto q
	}
	dC = 1
	goto r
c2:
	uH = m.G10
	if hv != uH {
		goto q
	}
	if N != dB {
		goto cZ
	}
	dC = 1
	goto r
c0:
	uM = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	hw = uM
	goto c1
s:
	sE = m.G1
	Fn7350(m, sE+35340, gk, sE+2462)
	a = m.M
	aa = 0
	c7 = O
	c8 = ae
	c9 = aa
	da = aa
	db = aa
	dc = aa
	dd = aa
	de = aa
	df = aa
	dg = aa
	dh = aa
	di = aa
	dj = aa
	dk = aa
	goto E
aD:
	if su == 0 {
		goto c3
	}
	sv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < sv {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = sv + 1
c4:
	aw = 0
	c7 = O
	c8 = ae
	c9 = 0
	da = O
	db = aw
	dc = aw
	dd = aw
	de = aw
	df = aw
	dg = aw
	dh = aw
	di = aw
	dj = aw
	dk = aw
	goto E
cW:
	ke = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[47])))
	hy = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[48])))
	uX = *(*int32)(unsafe.Add(a, uint32(hy)+12))
	dD = m.Env.X_PyDict_GetItem_KnownHash(m, uW, hy, uX)
	a = m.M
	if dD == 0 {
		goto c5
	}
	kf = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < kf {
		aA = dD
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = kf + 1
	aA = dD
aE:
	u1 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[49])))
	u2 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(u2)+72))
	if kj == 0 {
		goto c6
	}
	u3 = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, aA, ki)
	a = m.M
	P = u3
c7:
	if P != 0 {
		goto c8
	}
	jb = aA
	jc = j0
	jd = 678
	goto aq
cX:
	j9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < j9 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = j9 + 1
c9:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ka
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae
	O = m.Env.PyObject_VectorcallMethod(m, uR, b+192, int32(-2147483647), ka)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kb {
		goto aF
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kc
	if kc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	if O == 0 {
		gk = 673
		goto s
	}
	uS = m.G11
	if O == uS {
		goto aG
	}
	uT = m.G12
	if O == uT {
		goto aG
	}
	uU = m.G5
	if O != uU {
		goto da
	}
aG:
	uV = m.G11
	su = base.B2i32(O == uV)
	goto aD
da:
	kd = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if 0 <= kd {
		su = kd
		goto aD
	}
	gk = 674
	goto s
t:
	dl = 678
	goto h
c5:
	kg = m.Env.PyErr_Occurred(m)
	a = m.M
	if kg == 0 {
		goto db
	}
	uY = m.G15
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	u0 = m.Env.PyErr_GivenExceptionMatches(m, kg, uZ)
	a = m.M
	if u0 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	kh = Fn7352(m, hy)
	a = m.M
	if kh == 0 {
		goto t
	}
	aA = kh
	goto aE
c6:
	u4 = m.Env.PyObject_GetAttr(m, aA, ki)
	a = m.M
	P = u4
	goto c7
c8:
	kk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kk {
		goto aH
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kl
	if kl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aH:
	u5 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[53])))
	u6 = m.G5
	if dE != u6 {
		goto dc
	}
	u7 = m.G5
	if P != u7 {
		goto u
	}
	dF = 0
v:
	kq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kq {
		goto aI
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kr
	if kr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aI:
	if dF != 0 {
		goto aJ
	}
	ks = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[47])))
	hB = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[48])))
	vi = *(*int32)(unsafe.Add(a, uint32(hB)+12))
	dG = m.Env.X_PyDict_GetItem_KnownHash(m, vh, hB, vi)
	a = m.M
	if dG == 0 {
		goto dd
	}
	kt = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < kt {
		br = dG
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = kt + 1
	br = dG
aK:
	vm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[54])))
	kw = m.Env.PyObject_HasAttrWithError(m, br, vn)
	a = m.M
	if kw != -1 {
		goto de
	}
	ab = br
	ac = 678
	ad = 0
	goto b
df:
	vg = m.Env.PyUnicode_Equal(m, P, dE)
	a = m.M
	dF = base.B2i32(vg == 0)
	goto v
u:
	km = 678
	aB = m.Env.PyObject_RichCompare(m, P, dE, int32(3))
	a = m.M
	if aB == 0 {
		sF = P
		sG = km
		goto aA
	}
	vb = m.G11
	if aB == vb {
		goto aL
	}
	vc = m.G12
	if aB == vc {
		goto aL
	}
	vd = m.G5
	if aB != vd {
		goto dg
	}
aL:
	ve = m.G11
	hA = base.B2i32(aB == ve)
dh:
	kn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kn {
		goto aM
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ko
	if ko != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aM:
	kp = 0
	if kp <= hA {
		dF = hA
		goto v
	}
	ab = P
	ac = km
	ad = kp
	goto b
dc:
	hz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	u8 = m.G27
	if hz == u8 {
		goto u
	}
	u9 = m.G26
	if hz != u9 {
		goto di
	}
	if P != dE {
		goto u
	}
	dF = 0
	goto v
di:
	va = m.G10
	if hz != va {
		goto u
	}
	if P != dE {
		goto df
	}
	dF = 0
	goto v
dg:
	vf = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	hA = vf
	goto dh
aN:
	dl = 680
	goto h
dj:
	kH = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[47])))
	hD = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[48])))
	vy = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	dJ = m.Env.X_PyDict_GetItem_KnownHash(m, vx, hD, vy)
	a = m.M
	if dJ == 0 {
		goto dk
	}
	kI = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < kI {
		aD = dJ
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = kI + 1
	aD = dJ
aO:
	vC = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[55])))
	vD = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(vD)+72))
	if kM == 0 {
		goto dl
	}
	vE = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, aD, kL)
	a = m.M
	bs = vE
dm:
	if bs != 0 {
		goto dn
	}
	jb = aD
	jc = 0
	jd = 683
	goto aq
aJ:
	kz = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[47])))
	hC = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[56])))
	vp = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	dH = m.Env.X_PyDict_GetItem_KnownHash(m, vo, hC, vp)
	a = m.M
	if dH == 0 {
		goto do
	}
	kA = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kA {
		aC = dH
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = kA + 1
	aC = dH
aP:
	vt = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[57])))
	vu = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(vu)+72))
	if kE == 0 {
		goto dp
	}
	vv = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, aC, kD)
	a = m.M
	dI = vv
dq:
	if dI != 0 {
		goto dr
	}
	ab = aC
	ac = 680
	ad = 0
	goto b
dd:
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku == 0 {
		goto ds
	}
	vj = m.G15
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	vl = m.Env.PyErr_GivenExceptionMatches(m, ku, vk)
	a = m.M
	if vl == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	kv = Fn7352(m, hB)
	a = m.M
	if kv == 0 {
		goto t
	}
	br = kv
	goto aK
de:
	kx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kx {
		goto aQ
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ky
	if ky != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aQ:
	if kw != 0 {
		goto dj
	}
	goto aJ
do:
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB == 0 {
		goto dt
	}
	vq = m.G15
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	vs = m.Env.PyErr_GivenExceptionMatches(m, kB, vr)
	a = m.M
	if vs == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	kC = Fn7352(m, hC)
	a = m.M
	if kC == 0 {
		goto aN
	}
	aC = kC
	goto aP
dp:
	vw = m.Env.PyObject_GetAttr(m, aC, kD)
	a = m.M
	dI = vw
	goto dq
dr:
	kF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kF {
		cv = dI
		goto g
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kG
	if kG != 0 {
		cv = dI
		goto g
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	cv = dI
	goto g
aR:
	dl = 683
	goto h
dk:
	kJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kJ == 0 {
		goto du
	}
	vz = m.G15
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	vB = m.Env.PyErr_GivenExceptionMatches(m, kJ, vA)
	a = m.M
	if vB == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	kK = Fn7352(m, hD)
	a = m.M
	if kK == 0 {
		goto aR
	}
	aD = kK
	goto aO
dl:
	vF = m.Env.PyObject_GetAttr(m, aD, kL)
	a = m.M
	bs = vF
	goto dm
dn:
	kN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kN {
		goto aS
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kO
	if kO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aS:
	kP = 0
	vG = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[58])))
	kQ = m.Env.PySequence_Contains(m, bs, vH)
	a = m.M
	if !(kP <= kQ) {
		ab = bs
		ac = 683
		ad = kP
		goto b
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kR {
		goto aT
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kS
	if kS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aT:
	kT = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[47])))
	fk = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[48])))
	vJ = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, vI, fk, vJ)
	a = m.M
	if kQ != 1 {
		goto dv
	}
	if am == 0 {
		goto dw
	}
	kU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kU {
		aE = am
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = kU + 1
	aE = am
aU:
	vN = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[55])))
	vO = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(vO)+72))
	if kY == 0 {
		goto dx
	}
	vP = m.T0[kY].(func(*base.Module, int32, int32) int32)(m, aE, kX)
	a = m.M
	aF = vP
dy:
	if aF != 0 {
		goto dz
	}
	af = 0
	gC = af
	gD = af
	gE = 684
	gF = aE
	gG = af
	gH = af
	gI = af
	gJ = af
	gK = af
	gL = af
	gM = af
	gN = af
	gO = af
	goto cP
aV:
	dl = 684
	goto h
U:
	l = 0
	if gg == l {
		je = gf
		jf = l
		jg = gh
		jh = gi
		ji = l
		jj = gj
		jk = l
		jl = l
		jm = l
		jn = l
		jo = l
		jp = l
		jq = l
		goto cO
	}
	ey = gf
	b0 = gg
	ez = l
	eA = l
	eB = gh
	eC = gi
	eD = gj
	eE = l
	eF = l
	eG = l
	eH = l
	eI = l
	eJ = l
	eK = l
	goto o
V:
	ss = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ss {
		goto aW
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = st
	if st != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aW:
	Be = Fn7427(m)
	a = m.M
	if Be != 0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i7
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i6
	Bf = m.G1
	Bg = m.G38
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	Bi = m.Env.PyErr_Format(m, Bh, Bf+37992, b+112)
	a = m.M
dA:
	gf = 0
	gg = i5
	gh = 684
	gi = cw
	gj = 0
	goto U
aX:
	fb = fz
	fc = 696
	fd = d
	fe = f
	ff = c
	fg = e
	fh = g
	fi = h
	fj = 0
	goto l
w:
	sr = 0
	g1 = sr
	g2 = sr
	g3 = f1
	g4 = f2
	g5 = f3
	g6 = f4
	g7 = f5
	g8 = f6
	g9 = f7
	ha = f8
	hb = f9
	hc = ga
	hd = gb
	he = gc
	hf = gd
	hg = ge
	goto cS
W:
	f1 = iS
	f2 = iR
	f3 = iT
	f4 = iU
	f5 = iV
	f6 = iW
	f7 = iX
	f8 = iY
	f9 = iZ
	ga = i0
	gb = i1
	gc = i2
	gd = i3
	ge = i4
	goto w
aY:
	f0 = 0
	iR = sn
	iS = d
	iT = so
	iU = f
	iV = c
	iW = e
	iX = g
	iY = h
	iZ = sp
	i0 = sq
	i1 = f0
	i2 = f0
	i3 = f0
	i4 = f0
	goto W
X:
	sn = iO
	so = iP
	sp = 0
	sq = iQ
	goto aY
Y:
	n = iL
	o = iK
	p = f
	q = c
	r = iN
	s = g
	t = h
	u = iM
	goto a
d:
	ew = 0
	f1 = a9
	f2 = ba
	f3 = bb
	f4 = f
	f5 = c
	f6 = bd
	f7 = g
	f8 = h
	f9 = ew
	ga = bc
	gb = ew
	gc = ew
	gd = ew
	ge = ew
	goto w
aZ:
	m.Env.X_Py_Dealloc(m, sd)
	a = m.M
	dn = 0
	do = se
	dp = sf
	dq = f
	dr = sg
	ds = sh
	dt = g
	du = h
	dv = si
	dw = sj
	dx = sk
	dy = sl
	dz = sm
	goto H
c:
	a8 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if a8 == 0 {
		iJ = fz
		goto Z
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < r4 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = r4 + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = w
	r5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < r5 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = r5 + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = y
	r6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < r6 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = r6 + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a8
	A6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A6
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iG
	A7 = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[59])))
	ev = Fn7342(m, A8, b+184, -2147483646)
	a = m.M
	Fn7327(m, iG)
	a = m.M
	r7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < r7 {
		goto a0
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = r8
	if r8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a0:
	if ev == 0 {
		iJ = iG
		goto Z
	}
	A9 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A9
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iH
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ev
	cV = Fn7342(m, Bb, b+184, -2147483646)
	a = m.M
	Fn7327(m, iH)
	a = m.M
	r9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < r9 {
		goto a1
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = sa
	if sa != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
a1:
	if cV == 0 {
		iJ = iH
		goto Z
	}
	Bc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[61])))
	iI = m.Env.PyUnicode_Join(m, Bd, cV)
	a = m.M
	if iI != 0 {
		goto dE
	}
	bM = cV
	bN = w
	bO = 751
	bP = 0
	bQ = f
	bR = x
	bS = y
	bT = g
	bU = h
	bV = D
	bW = E
	bX = F
	bY = G
	bZ = H
	goto f
a2:
	eu = 0
	w = r1
	x = r2
	D = eu
	E = eu
	F = eu
	G = eu
	H = eu
	y = r3
	goto c
a3:
	fZ = 0
	dn = rY
	do = d
	dp = rZ
	dq = f
	dr = c
	ds = e
	dt = g
	du = h
	dv = fZ
	dw = fZ
	dx = fZ
	dy = fZ
	dz = r0
	goto H
aa:
	A2 = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = A3
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = au
	rN = *(*int32)(unsafe.Add(a, uint32(au)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aN
	A4 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	A5 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	rP = 25
	rQ = 31
	rR = 2
	rS = 7
	iE = Fn7344(m, b+192, 3, A4+A5+1, rO<<(uint(rP)%32)>>(uint(rQ)%32)+int32(uint32(rO)>>(uint(rR)%32))&rS|(rN<<(uint(rP)%32)>>(uint(rQ)%32)+int32(uint32(rN)>>(uint(rR)%32))&rS))
	a = m.M
	if iE != 0 {
		goto dF
	}
	iF = 0
	bf = au
	bg = d
	bh = 719
	bi = aN
	bj = f
	bk = c
	bl = e
	bm = g
	bn = h
	bo = iF
	bp = iF
	bq = iF
	goto k
a4:
	rM = 0
	bf = rI
	bg = d
	bh = rJ
	bi = rM
	bj = f
	bk = c
	bl = e
	bm = g
	bn = h
	bo = rK
	bp = rM
	bq = rL
	goto k
a5:
	rI = rF
	rJ = rG
	rK = 0
	rL = rH
	goto a4
ab:
	rF = iC
	rG = iD
	rH = 0
	goto a5
ac:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AQ = m.G10
	if iB != AQ {
		goto dG
	}
	rE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rE {
		aN = c
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = rE + 1
	aN = c
	goto aa
a6:
	et = 0
	w = d
	x = c
	D = et
	E = et
	F = et
	G = et
	H = et
	y = e
	goto c
a7:
	fX = 0
	bM = rA
	bN = L
	bO = rB
	bP = rC
	bQ = f
	bR = c
	bS = e
	bT = g
	bU = h
	bV = rD
	bW = fX
	bX = fX
	bY = fX
	bZ = fX
	goto f
a8:
	rz = 0
	rA = ry
	rB = 723
	rC = rz
	rD = rz
	goto a7
ad:
	es = 0
	f1 = L
	f2 = 723
	f3 = iA
	f4 = f
	f5 = c
	f6 = e
	f7 = g
	f8 = h
	f9 = es
	ga = n9
	gb = es
	gc = es
	gd = es
	ge = es
	goto w
a9:
	er = 0
	bM = rt
	bN = ru
	bO = rv
	bP = rw
	bQ = f
	bR = c
	bS = rx
	bT = g
	bU = h
	bV = er
	bW = er
	bX = er
	bY = er
	bZ = er
	goto f
ba:
	rt = X
	ru = L
	rv = 727
	rw = rs
	rx = at
	goto a9
ae:
	eq = 0
	bM = iz
	bN = L
	bO = 728
	bP = eq
	bQ = f
	bR = c
	bS = at
	bT = g
	bU = h
	bV = eq
	bW = eq
	bX = eq
	bY = eq
	bZ = X
	goto f
bb:
	rI = rp
	rJ = rq
	rK = rr
	rL = 0
	goto a4
bc:
	tR = 0
	tS = rn
	tT = aK
	tU = f
	tV = c
	tW = e
	tX = g
	tY = h
	tZ = aj
	t0 = Y
	t1 = C
	t2 = ro
	goto as
m:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	w = eh
	x = ei
	D = ek
	E = el
	F = em
	G = en
	H = eo
	y = ep
	goto c
bd:
	if rh != 0 {
		goto dH
	}
	ri = 0
	w = aK
	x = c
	D = ri
	E = aj
	F = Y
	G = C
	H = ri
	y = e
	goto c
be:
	n = 742
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
bf:
	sn = 748
	so = A
	sp = A
	sq = 0
	goto aY
bg:
	bM = q3
	bN = q5
	bO = q4
	bP = q6
	bQ = q7
	bR = q8
	bS = q9
	bT = ra
	bU = rb
	bV = rc
	bW = rd
	bX = re
	bY = rf
	bZ = rg
	goto f
bh:
	fz = 0
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[62])))
	nb = Fn7339(m, d, w9)
	a = m.M
	if nb < fz {
		goto aX
	}
	if nb != 0 {
		goto bi
	}
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[56])))
	aT = Fn7338(m, xb)
	a = m.M
	if aT == 0 {
		goto aX
	}
	xc = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[57])))
	xd = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(xd)+72))
	if nd == 0 {
		goto dI
	}
	xe = m.T0[nd].(func(*base.Module, int32, int32) int32)(m, aT, nc)
	a = m.M
	bz = xe
dJ:
	if bz != 0 {
		goto dK
	}
	ne = 0
	bH = aT
	bI = 696
	bJ = ne
	bK = ne
i:
	fU = 0
	q3 = bH
	q4 = bI
	q5 = d
	q6 = bJ
	q7 = f
	q8 = c
	q9 = e
	ra = g
	rb = h
	rc = bK
	rd = fU
	re = fU
	rf = fU
	rg = fU
	goto bg
bj:
	d = dQ
	f = dP
	c = dR
	e = na
	g = 0
	h = 0
	goto bh
dv:
	if am == 0 {
		goto dL
	}
	lI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lI {
		aG = am
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = lI + 1
	aG = am
bk:
	wi = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[54])))
	wj = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(wj)+72))
	if lM == 0 {
		goto dM
	}
	wk = m.T0[lM].(func(*base.Module, int32, int32) int32)(m, aG, lL)
	a = m.M
	aH = wk
dN:
	if aH != 0 {
		goto dO
	}
	ao = 0
	sK = ao
	sL = aG
	sM = ao
	sN = ao
	sO = 688
	sP = ao
	sQ = ao
	sR = ao
	sS = ao
	sT = ao
	sU = ao
	sV = ao
	goto cN
dw:
	kV = m.Env.PyErr_Occurred(m)
	a = m.M
	if kV == 0 {
		goto dP
	}
	vK = m.G15
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	vM = m.Env.PyErr_GivenExceptionMatches(m, kV, vL)
	a = m.M
	if vM == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dP:
	kW = Fn7352(m, fk)
	a = m.M
	if kW == 0 {
		goto aV
	}
	aE = kW
	goto aU
dx:
	vQ = m.Env.PyObject_GetAttr(m, aE, kX)
	a = m.M
	aF = vQ
	goto dy
dz:
	kZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kZ {
		goto bl
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = k0
	if k0 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bl:
	k1 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	vR = m.G9
	vS = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[58])))
	if k1 == vR {
		goto dQ
	}
	vT = m.G22
	if k1 != vT {
		goto dR
	}
dQ:
	vU = Fn7340(m, aF, k2)
	a = m.M
	ag = vU
dS:
	if ag != 0 {
		goto dT
	}
	an = 0
	gP = an
	gQ = an
	gR = 684
	gS = an
	gT = aF
	gU = an
	gV = an
	gW = an
	gX = an
	gY = an
	gZ = an
	g0 = an
	goto cQ
dR:
	vV = m.Env.PyObject_GetItem(m, aF, k2)
	a = m.M
	ag = vV
	goto dS
dT:
	k3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k3 {
		goto bm
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = k4
	if k4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bm:
	k5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k5 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = k5 + 1
dU:
	k6 = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = vW
	vX = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ag
	k7 = 0
	j = m.Env.PyObject_VectorcallMethod(m, vX, b+192, int32(-2147483646), k7)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k8 {
		goto af
	}
	hE = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hE
	if hE != 0 {
		la = hE
		goto dV
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k9 {
		goto af
	}
	la = k9
dV:
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lb
	if lb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
af:
	if j == 0 {
		js = 684
		jt = k7
		goto T
	}
	lc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	vY = m.G21
	if lc == vY {
		goto dW
	}
	vZ = m.G20
	if lc != vZ {
		goto dX
	}
	ld = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ld != 3 {
		dK = ld
		goto bn
	}
	le = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(le)))
	lf = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lf {
		hF = le
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = lf + 1
	v0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hF = v0
dY:
	fm = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lg {
		lh = hF
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = lg + 1
	v1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lh = v1
dZ:
	hG = *(*int32)(unsafe.Add(a, uint32(lh)+8))
	li = *(*int32)(unsafe.Add(a, uint32(hG)))
	if li <= 1073741823 {
		lq = fm
		lr = li
		ls = fl
		hJ = hG
		goto bo
	}
	dL = fm
	dM = fl
	dN = hG
bp:
	lt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lt {
		dP = dL
		dQ = dM
		dR = dN
		goto x
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lu
	if lu == 0 {
		lB = j
		lC = dL
		lD = dM
		lE = dN
		goto bq
	}
	dP = dL
	dQ = dM
	dR = dN
x:
	lF = m.G5
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < lG {
		na = lF
		goto bj
	}
	lH = m.G5
	*(*int32)(unsafe.Add(a, uint32(lH))) = lG + 1
	na = lH
	goto bj
bq:
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
	dP = lC
	dQ = lD
	dR = lE
	goto x
d0:
	lv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lv {
		goto br
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lw
	if lw != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
br:
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(wa)+112))
	cw = m.T0[fp].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if cw != 0 {
		goto d1
	}
	lx = 0
	i5 = lx
	i6 = v9 + 18628
	i7 = lx
	goto V
bs:
	ab = j
	ac = 684
	ad = 0
	goto b
dX:
	Q = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if Q != 0 {
		goto d0
	}
	goto bs
bo:
	*(*int32)(unsafe.Add(a, uint32(hJ))) = lr + 1
	dL = lq
	dM = ls
	dN = hJ
	goto bp
d2:
	fn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ln = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < ln {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = ln + 1
d3:
	fo = *(*int32)(unsafe.Add(a, uint32(j)+20))
	lo = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < lo {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = lo + 1
d4:
	hI = *(*int32)(unsafe.Add(a, uint32(j)+24))
	lp = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741824 <= lp {
		dL = fo
		dM = fn
		dN = hI
		goto bp
	}
	lq = fo
	lr = lp
	ls = fn
	hJ = hI
	goto bo
bn:
	if dK < 4 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	v2 = m.G1
	v3 = m.G38
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_Format(m, v4, v2+88972, b+80)
	a = m.M
	goto bs
dW:
	lj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lj == 3 {
		goto d2
	}
	dK = lj
	goto bn
d5:
	hH = 0
	lk = 684
	if dK < hH {
		ab = j
		ac = lk
		ad = hH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dK
	ll = m.G1
	if dK == 1 {
		goto d6
	}
	lm = 18628
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ll + lm
	v6 = m.G38
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = m.Env.PyErr_Format(m, v7, ll+37992, b+96)
	a = m.M
	ab = j
	ac = lk
	ad = hH
	goto b
d6:
	lm = 89434
	goto d7
d1:
	wb = m.G1
	cx = m.T0[fp].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if cx == 0 {
		i5 = 0
		i6 = wb + 89434
		i7 = 1
		goto V
	}
	wc = m.G1
	dO = m.T0[fp].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if dO == 0 {
		i5 = cx
		i6 = wc + 18628
		i7 = 2
		goto V
	}
	ly = 0
	wd = m.T0[fp].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	we = Fn7430(m, wd, 3)
	a = m.M
	if !(ly <= we) {
		aQ = 0
		ey = Q
		b0 = cx
		ez = aQ
		eA = ly
		eB = 684
		eC = cw
		eD = dO
		eE = aQ
		eF = aQ
		eG = aQ
		eH = aQ
		eI = aQ
		eJ = aQ
		eK = aQ
		goto o
	}
	lz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lz {
		dP = cx
		dQ = cw
		dR = dO
		goto x
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lA
	if lA != 0 {
		dP = cx
		dQ = cw
		dR = dO
		goto x
	}
	lB = Q
	lC = cx
	lD = cw
	lE = dO
	goto bq
ag:
	dl = 688
	goto h
dL:
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ == 0 {
		goto d8
	}
	wf = m.G15
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	wh = m.Env.PyErr_GivenExceptionMatches(m, lJ, wg)
	a = m.M
	if wh == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d8:
	lK = Fn7352(m, fk)
	a = m.M
	if lK == 0 {
		goto ag
	}
	aG = lK
	goto bk
dM:
	wl = m.Env.PyObject_GetAttr(m, aG, lL)
	a = m.M
	aH = wl
	goto dN
dO:
	lN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lN {
		goto bt
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lO
	if lO != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bt:
	wm = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	wn = m.G28
	if wm == wn {
		goto d9
	}
	lT = b + 196
	dS = aH
	cy = 0
	lU = -2147483648
ea:
	lV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cy
	i = Fn7342(m, dS, lT, lU)
	a = m.M
	if cy == lV {
		goto ah
	}
	lW = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lW {
		goto ah
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lX
	if lX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ah:
	lY = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lY {
		goto bu
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = lZ
	if lZ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bu:
	if i == 0 {
		goto ag
	}
	l0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	wo = m.G21
	if l0 == wo {
		goto eb
	}
	wp = m.G20
	if l0 != wp {
		goto ec
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l1 != 5 {
		dT = l1
		goto bv
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(l2)))
	l3 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < l3 {
		hM = l2
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = l3 + 1
	wq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hM = wq
ed:
	fr = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < l4 {
		hN = hM
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = l4 + 1
	wr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hN = wr
ee:
	fs = *(*int32)(unsafe.Add(a, uint32(hN)+8))
	l5 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < l5 {
		hO = hN
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = l5 + 1
	ws = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hO = ws
ef:
	ft = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	l6 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < l6 {
		l7 = hO
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = l6 + 1
	wt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l7 = wt
eg:
	hP = *(*int32)(unsafe.Add(a, uint32(l7)+16))
	l8 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if l8 <= 1073741823 {
		mi = fs
		mj = l8
		mk = fq
		ml = fr
		mm = ft
		hS = hP
		goto bw
	}
	dU = fs
	dV = fq
	dW = fr
	dX = ft
	dY = hP
bx:
	mn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mn {
		ap = dU
		I = dV
		aq = dW
		ar = dX
		J = dY
		goto y
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mo
	if mo == 0 {
		mv = i
		mw = dU
		mx = dV
		my = dW
		mz = dX
		mA = dY
		goto by
	}
	ap = dU
	I = dV
	aq = dW
	ar = dX
	J = dY
y:
	mB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mB {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = mB + 1
eh:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = I
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[64])))
	aS = m.Env.PyObject_VectorcallMethod(m, wK, b+192, int32(-2147483647), hU)
	a = m.M
	Fn7327(m, I)
	a = m.M
	if aS != 0 {
		goto ei
	}
	m0 = 692
	m1 = I
	m2 = hU
ej:
	m3 = m0
	m4 = m1
	m5 = m2
	m6 = J
ek:
	n = m3
	o = m4
	p = m5
	q = m6
	r = ap
	s = aq
	t = ar
	u = 0
	goto a
d9:
	hK = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < lP {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = lP + 1
el:
	lQ = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < lQ {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = lQ + 1
em:
	lR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lR {
		goto bz
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lS
	if lS != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bz:
	lT = b + 192
	dS = hK
	cy = hL
	lU = 1
	goto ea
n:
	m7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < m7 {
		goto bA
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = m8
	if m8 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bA:
	m9 = 688
	w3 = Fn7427(m)
	a = m.M
	if w3 != 0 {
		gf = cG
		gg = cH
		gh = m9
		gi = bt
		gj = cI
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d1
	w4 = m.G1
	w5 = m.G38
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	w7 = m.Env.PyErr_Format(m, w6, w4+37992, b+160)
	a = m.M
	gf = cG
	gg = cH
	gh = m9
	gi = bt
	gj = cI
	goto U
by:
	m.Env.X_Py_Dealloc(m, mv)
	a = m.M
	ap = mw
	I = mx
	aq = my
	ar = mz
	J = mA
	goto y
en:
	mp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mp {
		goto bB
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mq
	if mq != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bB:
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(wC)+112))
	bt = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if bt != 0 {
		goto eo
	}
	fy = 0
	cG = fy
	cH = fy
	d0 = fy
	d1 = wB + 18628
	cI = fy
	goto n
bC:
	ab = i
	ac = 688
	ad = 0
	goto b
ec:
	B = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if B != 0 {
		goto en
	}
	goto bC
bw:
	*(*int32)(unsafe.Add(a, uint32(hS))) = mj + 1
	dU = mi
	dV = mk
	dW = ml
	dX = mm
	dY = hS
	goto bx
ep:
	fu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	md = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < md {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = md + 1
eq:
	fv = *(*int32)(unsafe.Add(a, uint32(i)+20))
	me = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < me {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = me + 1
er:
	fw = *(*int32)(unsafe.Add(a, uint32(i)+24))
	mf = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < mf {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = mf + 1
es:
	fx = *(*int32)(unsafe.Add(a, uint32(i)+28))
	mg = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mg {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = mg + 1
et:
	hR = *(*int32)(unsafe.Add(a, uint32(i)+32))
	mh = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741824 <= mh {
		dU = fw
		dV = fu
		dW = fv
		dX = fx
		dY = hR
		goto bx
	}
	mi = fw
	mj = mh
	mk = fu
	ml = fv
	mm = fx
	hS = hR
	goto bw
bv:
	if dT < 6 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 5
	wu = m.G1
	wv = m.G38
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = m.Env.PyErr_Format(m, ww, wu+88972, b+128)
	a = m.M
	goto bC
eb:
	l9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l9 == 5 {
		goto ep
	}
	dT = l9
	goto bv
eu:
	hQ = 0
	ma = 688
	if dT < hQ {
		ab = i
		ac = ma
		ad = hQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dT
	mb = m.G1
	if dT == 1 {
		goto ev
	}
	mc = 18628
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mb + mc
	wy = m.G38
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = m.Env.PyErr_Format(m, wz, mb+37992, b+144)
	a = m.M
	ab = i
	ac = ma
	ad = hQ
	goto b
ev:
	mc = 89434
	goto ew
eo:
	wD = m.G1
	hT = 0
	aR = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if aR == 0 {
		mr = 0
		cG = hT
		cH = mr
		d0 = 1
		d1 = wD + 89434
		cI = mr
		goto n
	}
	wE = m.G1
	bu = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if bu == 0 {
		cG = hT
		cH = 0
		d0 = 2
		d1 = wE + 18628
		cI = aR
		goto n
	}
	wF = m.G1
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if cA == 0 {
		cG = hT
		cH = bu
		d0 = 3
		d1 = wF + 18628
		cI = aR
		goto n
	}
	wG = m.G1
	dZ = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if dZ == 0 {
		cG = cA
		cH = bu
		d0 = 4
		d1 = wG + 18628
		cI = aR
		goto n
	}
	ms = 0
	wH = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	wI = Fn7430(m, wH, 5)
	a = m.M
	if !(ms <= wI) {
		cB = 0
		ey = cA
		b0 = bu
		ez = cB
		eA = ms
		eB = 688
		eC = bt
		eD = aR
		eE = cB
		eF = cB
		eG = cB
		eH = cB
		eI = cB
		eJ = B
		eK = dZ
		goto o
	}
	mt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mt {
		ap = bu
		I = bt
		aq = aR
		ar = cA
		J = dZ
		goto y
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mu
	if mu != 0 {
		ap = bu
		I = bt
		aq = aR
		ar = cA
		J = dZ
		goto y
	}
	mv = B
	mw = bu
	mx = bt
	my = aR
	mz = cA
	mA = dZ
	goto by
ei:
	wL = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[65])))
	wM = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(wM)+72))
	if mD == 0 {
		goto ex
	}
	wN = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, aS, mC)
	a = m.M
	bv = wN
ey:
	if bv != 0 {
		goto ez
	}
	bw = 0
	q3 = aS
	q4 = 692
	q5 = I
	q6 = bw
	q7 = bw
	q8 = J
	q9 = ap
	ra = aq
	rb = ar
	rc = bw
	rd = bw
	re = bw
	rf = bw
	rg = bw
	goto bg
ex:
	wO = m.Env.PyObject_GetAttr(m, aS, mC)
	a = m.M
	bv = wO
	goto ey
ez:
	mE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mE {
		goto bD
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mF
	if mF != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bD:
	mG = 0
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[66])))
	cC = Fn7402(m, bv, wQ, mG)
	a = m.M
	if cC == 0 {
		cD = 0
		iR = 692
		iS = I
		iT = bv
		iU = cD
		iV = J
		iW = ap
		iX = aq
		iY = ar
		iZ = cD
		i0 = mG
		i1 = cD
		i2 = cD
		i3 = cD
		i4 = cD
		goto W
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mH {
		goto bE
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mI
	if mI != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bE:
	mJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mJ {
		goto bF
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mK
	if mK != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bF:
	wR = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[65])))
	wS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(wS)+72))
	if mM == 0 {
		goto eA
	}
	wT = m.T0[mM].(func(*base.Module, int32, int32) int32)(m, J, mL)
	a = m.M
	bx = wT
eB:
	if bx != 0 {
		goto eC
	}
	m0 = 693
	m1 = cC
	m2 = 0
	goto ej
eA:
	wU = m.Env.PyObject_GetAttr(m, J, mL)
	a = m.M
	bx = wU
	goto eB
eC:
	mN = 0
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[67])))
	aI = Fn7402(m, bx, wW, mN)
	a = m.M
	if aI == 0 {
		cE = 0
		bM = bx
		bN = cC
		bO = 693
		bP = mN
		bQ = cE
		bR = J
		bS = ap
		bT = aq
		bU = ar
		bV = cE
		bW = cE
		bX = cE
		bY = cE
		bZ = cE
		goto f
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mO {
		goto bG
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mP
	if mP != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bG:
	mQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mQ {
		goto bH
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = mR
	if mR != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bH:
	wX = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[65])))
	wY = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(wY)+72))
	if mT == 0 {
		goto eD
	}
	wZ = m.T0[mT].(func(*base.Module, int32, int32) int32)(m, aI, mS)
	a = m.M
	by = wZ
eE:
	if by != 0 {
		goto eF
	}
	m3 = 694
	m4 = cC
	m5 = 0
	m6 = aI
	goto ek
eD:
	w0 = m.Env.PyObject_GetAttr(m, aI, mS)
	a = m.M
	by = w0
	goto eE
eF:
	mU = 0
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[68])))
	mV = Fn7402(m, by, w2, mU)
	a = m.M
	if mV == 0 {
		cF = 0
		f1 = cC
		f2 = 694
		f3 = by
		f4 = cF
		f5 = aI
		f6 = ap
		f7 = aq
		f8 = ar
		f9 = cF
		ga = mU
		gb = cF
		gc = cF
		gd = cF
		ge = cF
		goto w
	}
	mW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < mW {
		goto bI
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = mX
	if mX != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bI:
	mY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mY {
		goto bJ
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mZ
	if mZ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bJ:
	d = cC
	f = 0
	c = mV
	e = ap
	g = aq
	h = ar
	goto bh
eG:
	d3 = 0
	xI = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[69])))
	nP = Fn7339(m, d, xJ)
	a = m.M
	if d3 <= nP {
		goto eH
	}
	n = 715
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = d3
	goto a
bi:
	xi = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[62])))
	nl = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < nl {
		K = hV
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = nl + 1
	xj = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[62])))
	K = xk
eI:
	nm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nm {
		goto bK
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nn
	if nn != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bK:
	no = 698
	xl = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[70])))
	aU = Fn7338(m, xm)
	a = m.M
	if aU != 0 {
		goto eJ
	}
	fb = fz
	fc = no
	fd = K
	fe = f
	ff = c
	fg = e
	fh = g
	fi = h
	fj = 0
	goto l
dI:
	xf = m.Env.PyObject_GetAttr(m, aT, nc)
	a = m.M
	bz = xf
	goto dJ
dK:
	nf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nf {
		goto bL
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ng
	if ng != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bL:
	nh = 0
	xg = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[62])))
	ni = Fn7339(m, bz, xh)
	a = m.M
	if !(nh <= ni) {
		iO = 696
		iP = bz
		iQ = nh
		goto X
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nj {
		goto bM
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = nk
	if nk != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bM:
	if ni == 0 {
		goto eG
	}
	goto bi
eJ:
	xn = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	xo = m.G28
	if xn == xo {
		goto eK
	}
	d2 = aU
	hY = 0
	nt = b + 196
	nu = -2147483647
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hY
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = xq
	W = Fn7342(m, d2, nt, nu)
	a = m.M
	Fn7327(m, hY)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < nv {
		goto bN
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = nw
	if nw != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bN:
	nx = 0
	if W != 0 {
		goto eM
	}
	n = no
	o = K
	p = f
	q = c
	r = e
	s = g
	t = h
	u = nx
	goto a
eK:
	hW = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	np = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < np {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(hX))) = np + 1
eN:
	nq = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < nq {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = nq + 1
eO:
	nr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nr {
		goto bO
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ns
	if ns != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bO:
	d2 = hW
	hY = hX
	nt = b + 192
	nu = 2
	goto eL
eM:
	ny = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ny {
		goto bP
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nz
	if nz != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bP:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		iK = K
		iL = 708
		iM = nx
		iN = W
		goto Y
	}
	nA = 0
	cJ = 708
	nB = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[72])))
	xs = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[73])))
	xt = m.Env.PyDict_SetItem(m, v, xr, xs)
	a = m.M
	if xt < nA {
		a9 = K
		ba = cJ
		bb = v
		bc = nA
		bd = W
		goto d
	}
	nC = 0
	nD = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[74])))
	xv = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[75])))
	xw = m.Env.PyDict_SetItem(m, v, xu, xv)
	a = m.M
	if xw < nC {
		a9 = K
		ba = cJ
		bb = v
		bc = nC
		bd = W
		goto d
	}
	nE = 0
	nF = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[76])))
	xy = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[75])))
	xz = m.Env.PyDict_SetItem(m, v, xx, xy)
	a = m.M
	if xz < nE {
		a9 = K
		ba = cJ
		bb = v
		bc = nE
		bd = W
		goto d
	}
	nG = 0
	nH = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[77])))
	xB = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[75])))
	xC = m.Env.PyDict_SetItem(m, v, xA, xB)
	a = m.M
	if xC < nG {
		a9 = K
		ba = cJ
		bb = v
		bc = nG
		bd = W
		goto d
	}
	nI = 0
	nJ = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[78])))
	xE = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[79])))
	xF = m.Env.PyDict_SetItem(m, v, xD, xE)
	a = m.M
	if xF < nI {
		a9 = K
		ba = cJ
		bb = v
		bc = nI
		bd = W
		goto d
	}
	hZ = 0
	xG = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[80])))
	xH = m.Env.PyDict_SetItem(m, v, nK, nK)
	a = m.M
	if xH < hZ {
		a9 = K
		ba = cJ
		bb = v
		bc = hZ
		bd = W
		goto d
	}
	fA = Fn7340(m, v, c)
	a = m.M
	if fA == 0 {
		a9 = K
		ba = 714
		bb = v
		bc = hZ
		bd = W
		goto d
	}
	nL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nL {
		goto bQ
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nM
	if nM != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bQ:
	nN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nN {
		r1 = K
		r2 = fA
		r3 = W
		goto a2
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nO
	ah = 0
	if nO == ah {
		eh = K
		ei = fA
		ej = c
		ek = ah
		el = ah
		em = ah
		en = ah
		eo = ah
		ep = W
		goto m
	}
	w = K
	x = fA
	D = ah
	E = ah
	F = ah
	G = ah
	H = ah
	y = W
	goto c
eH:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if nP == 0 {
		goto eP
	}
	xK = m.G10
	if cK != xK {
		goto eQ
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nQ {
		au = d
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = nQ + 1
	au = d
	goto ac
eP:
	nR = 720
	nS = *(*int32)(unsafe.Add(a, uint32(cK)+56))
	if nS == 0 {
		a6 = cK
		a7 = nR
		goto e
	}
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+4))
	if nT == 0 {
		a6 = cK
		a7 = nR
		goto e
	}
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[81])))
	cL = m.T0[nT].(func(*base.Module, int32, int32) int32)(m, d, xX)
	a = m.M
	if cL != 0 {
		goto eR
	}
	n = 720
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = d3
	goto a
eQ:
	xL = m.G26
	if cK != xL {
		goto eS
	}
	xM = m.G26
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+44))
	xO = m.T0[xN].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	fB = xO
bR:
	if fB != 0 {
		au = fB
		goto ac
	}
	n = 719
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = d3
	goto a
eS:
	xP = m.G27
	if cK == xP {
		xQ = m.G27
		xR = *(*int32)(unsafe.Add(a, uint32(xQ)+44))
		xS = m.T0[xR].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		fB = xS
		goto bR
	}
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[82])))
	xV = m.Env.PyObject_Format(m, d, xU)
	a = m.M
	fB = xV
	goto bR
ai:
	q1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < q1 {
		goto bS
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = q2
	if q2 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bS:
	AJ = Fn7427(m)
	a = m.M
	if AJ != 0 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iv
	AK = m.G1
	AL = m.G38
	AM = *(*int32)(unsafe.Add(a, uint32(AL)))
	AN = m.Env.PyErr_Format(m, AM, AK+37992, b+48)
	a = m.M
eT:
	cW = cT
	cX = d
	cY = 747
	cZ = ix
	c0 = f
	c1 = c
	c2 = e
	c3 = g
	c4 = h
	c5 = A
	c6 = 0
	goto p
e:
	AE = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = AE
	AF = m.G1
	AG = m.G13
	AH = *(*int32)(unsafe.Add(a, uint32(AG)))
	AI = m.Env.PyErr_Format(m, AH, AF+52105, b)
	a = m.M
	n = a7
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = d3
	goto a
eR:
	nU = 0
	xY = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[83])))
	nV = Fn7339(m, cL, xZ)
	a = m.M
	if !(nU <= nV) {
		bH = cL
		bI = 720
		bJ = nU
		bK = 0
		goto i
	}
	nW = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nW {
		goto bT
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = nX
	if nX != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bT:
	if nV == 0 {
		goto eU
	}
	h0 = 0
	cM = Fn7343(m, e, h0, h0)
	a = m.M
	if cM != 0 {
		goto eV
	}
	n = 721
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = h0
	goto a
eU:
	oU = 730
	ib = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(ib)+56))
	if oV == 0 {
		a6 = ib
		a7 = oU
		goto e
	}
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+4))
	if oW == 0 {
		a6 = ib
		a7 = oU
		goto e
	}
	zc = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[84])))
	cO = m.T0[oW].(func(*base.Module, int32, int32) int32)(m, d, zd)
	a = m.M
	if cO != 0 {
		goto eW
	}
	n = 730
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
eV:
	nY = 0
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[85])))
	nZ = Fn7466(m, cM, x1)
	a = m.M
	if !(nY <= nZ) {
		bH = cM
		bI = 721
		bJ = nY
		bK = 0
		goto i
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < n0 {
		goto bU
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = n1
	if n1 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bU:
	if nZ == 0 {
		goto a6
	}
	x2 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[86])))
	n2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < n2 {
		L = h1
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(h1))) = n2 + 1
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[86])))
	L = x4
eX:
	n3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n3 {
		goto bV
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n4
	if n4 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bV:
	h2 = 0
	ai = Fn7343(m, e, h2, h2)
	a = m.M
	if ai == 0 {
		n = 723
		o = L
		p = f
		q = c
		r = e
		s = g
		t = h
		u = h2
		goto a
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	x6 = m.G26
	if x5 != x6 {
		goto eY
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if n5 <= 1073741823 {
		goto eZ
	}
	aV = ai
aj:
	n9 = 0
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[87])))
	R = Fn7467(m, aV, x9)
	a = m.M
	if R == n9 {
		iA = aV
		goto ad
	}
	oa = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < oa {
		goto bW
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ob
	if ob != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bW:
	h4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ya = m.G10
	if h4 != ya {
		goto e0
	}
	oc = *(*int32)(unsafe.Add(a, uint32(R)))
	if oc <= 1073741823 {
		goto e1
	}
	S = R
ak:
	of = *(*int32)(unsafe.Add(a, uint32(e)+4))
	og = *(*int32)(unsafe.Add(a, uint32(of)+56))
	if og == 0 {
		goto e2
	}
	oh = *(*int32)(unsafe.Add(a, uint32(og)+4))
	if oh != 0 {
		goto e3
	}
e2:
	yn = *(*int32)(unsafe.Add(a, uint32(of)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yn
	yo = m.G1
	yp = m.G13
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	yr = m.Env.PyErr_Format(m, yq, yo+52105, b+64)
	a = m.M
	iA = S
	goto ad
bX:
	if 1073741823 < h3 {
		aV = fC
		goto aj
	}
	n8 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = n8
	if n8 != 0 {
		aV = fC
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aV = fC
	goto aj
eY:
	n7 = m.Env.PyNumber_Long(m, ai)
	a = m.M
	if n7 == 0 {
		ry = ai
		goto a8
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	h3 = x7
	fC = n7
	goto bX
eZ:
	n6 = n5 + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = n6
	h3 = n6
	fC = ai
	goto bX
bY:
	if 1073741823 < h5 {
		S = fE
		goto ak
	}
	oe = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = oe
	if oe != 0 {
		S = fE
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = fE
	goto ak
e0:
	yb = m.G26
	if h4 != yb {
		goto e4
	}
	yc = m.G26
	yd = *(*int32)(unsafe.Add(a, uint32(yc)+44))
	ye = m.T0[yd].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	fD = ye
bZ:
	if fD == 0 {
		ry = R
		goto a8
	}
	ym = *(*int32)(unsafe.Add(a, uint32(R)))
	h5 = ym
	fE = fD
	goto bY
e1:
	od = oc + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = od
	h5 = od
	fE = R
	goto bY
e4:
	yf = m.G27
	if h4 == yf {
		yg = m.G27
		yh = *(*int32)(unsafe.Add(a, uint32(yg)+44))
		yi = m.T0[yh].(func(*base.Module, int32) int32)(m, R)
		a = m.M
		fD = yi
		goto bZ
	}
	yj = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[82])))
	yl = m.Env.PyObject_Format(m, R, yk)
	a = m.M
	fD = yl
	goto bZ
e3:
	ys = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[88])))
	T = m.T0[oh].(func(*base.Module, int32, int32) int32)(m, e, yt)
	a = m.M
	if T == 0 {
		iA = S
		goto ad
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	yu = m.G10
	if h6 != yu {
		goto e5
	}
	oi = *(*int32)(unsafe.Add(a, uint32(T)))
	if oi <= 1073741823 {
		goto e6
	}
	as = T
al:
	yH = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = yI
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = S
	ol = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = as
	yJ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	yK = *(*int32)(unsafe.Add(a, uint32(as)+8))
	om = *(*int32)(unsafe.Add(a, uint32(as)+16))
	on = 25
	oo = 31
	op = 2
	oq = 7
	at = Fn7344(m, b+192, 3, yJ+yK+1, om<<(uint(on)%32)>>(uint(oo)%32)+int32(uint32(om)>>(uint(op)%32))&oq|(ol<<(uint(on)%32)>>(uint(oo)%32)+int32(uint32(ol)>>(uint(op)%32))&oq))
	a = m.M
	if at != 0 {
		goto e7
	}
	h8 = 0
	bf = as
	bg = L
	bh = 723
	bi = S
	bj = f
	bk = c
	bl = e
	bm = g
	bn = h
	bo = h8
	bp = h8
	bq = h8
	goto k
b0:
	if 1073741823 < h7 {
		as = fG
		goto al
	}
	ok = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ok
	if ok != 0 {
		as = fG
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	as = fG
	goto al
e5:
	yv = m.G26
	if h6 != yv {
		goto e8
	}
	yw = m.G26
	yx = *(*int32)(unsafe.Add(a, uint32(yw)+44))
	yy = m.T0[yx].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	fF = yy
b1:
	if fF != 0 {
		goto e9
	}
	rA = T
	rB = 723
	rC = S
	rD = 0
	goto a7
e6:
	oj = oi + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = oj
	fG = T
	h7 = oj
	goto b0
e8:
	yz = m.G27
	if h6 == yz {
		yA = m.G27
		yB = *(*int32)(unsafe.Add(a, uint32(yA)+44))
		yC = m.T0[yB].(func(*base.Module, int32) int32)(m, T)
		a = m.M
		fF = yC
		goto b1
	}
	yD = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[82])))
	yF = m.Env.PyObject_Format(m, T, yE)
	a = m.M
	fF = yF
	goto b1
e9:
	yG = *(*int32)(unsafe.Add(a, uint32(T)))
	fG = fF
	h7 = yG
	goto b0
e7:
	or = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < or {
		goto b2
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = os
	if os != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
b2:
	ot = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ot {
		goto b3
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ou
	if ou != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
b3:
	ov = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ov {
		goto b4
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ow
	if ow != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b4:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		iK = L
		iL = 727
		iM = 0
		iN = at
		goto Y
	}
	ox = 0
	oy = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[90])))
	yM = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[91])))
	yN = m.Env.PyDict_SetItem(m, X, yL, yM)
	a = m.M
	if yN < ox {
		rs = ox
		goto ba
	}
	oz = 0
	oA = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[92])))
	yP = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[93])))
	yQ = m.Env.PyDict_SetItem(m, X, yO, yP)
	a = m.M
	if yQ < oz {
		rs = oz
		goto ba
	}
	yR = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[56])))
	aW = Fn7338(m, yS)
	a = m.M
	if aW == 0 {
		fb = 0
		fc = 728
		fd = L
		fe = f
		ff = c
		fg = at
		fh = g
		fi = h
		fj = X
		goto l
	}
	yT = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[94])))
	yU = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if oC == 0 {
		goto fa
	}
	yV = m.T0[oC].(func(*base.Module, int32, int32) int32)(m, aW, oB)
	a = m.M
	bA = yV
fb:
	if bA == 0 {
		iz = aW
		goto ae
	}
	oD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < oD {
		goto b5
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = oE
	if oE != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b5:
	oF = 728
	oG = 0
	U = Fn7340(m, X, bA)
	a = m.M
	if U != 0 {
		goto fc
	}
	oH = 0
	bf = bA
	bg = L
	bh = oF
	bi = oH
	bj = f
	bk = c
	bl = at
	bm = g
	bn = h
	bo = oG
	bp = oH
	bq = X
	goto k
fa:
	yW = m.Env.PyObject_GetAttr(m, aW, oB)
	a = m.M
	bA = yW
	goto fb
fc:
	oI = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < oI {
		goto b6
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = oJ
	if oJ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
b6:
	h9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	yX = m.G10
	if h9 != yX {
		goto fd
	}
	oK = *(*int32)(unsafe.Add(a, uint32(U)))
	if oK <= 1073741823 {
		goto fe
	}
	aX = U
am:
	za = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[89])))
	cN = m.Env.PyUnicode_Concat(m, zb, aX)
	a = m.M
	if cN != 0 {
		goto ff
	}
	oN = 0
	bf = aX
	bg = L
	bh = oF
	bi = oN
	bj = f
	bk = c
	bl = at
	bm = g
	bn = h
	bo = oG
	bp = oN
	bq = X
	goto k
b7:
	if 1073741823 < ia {
		aX = fI
		goto am
	}
	oM = ia + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oM
	if oM != 0 {
		aX = fI
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	aX = fI
	goto am
fd:
	yY = m.G26
	if h9 != yY {
		goto fg
	}
	yZ = m.G26
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+44))
	y1 = m.T0[y0].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	fH = y1
b8:
	if fH == 0 {
		iz = U
		goto ae
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(U)))
	fI = fH
	ia = y9
	goto b7
fe:
	oL = oK + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = oL
	fI = U
	ia = oL
	goto b7
fg:
	y2 = m.G27
	if h9 == y2 {
		y3 = m.G27
		y4 = *(*int32)(unsafe.Add(a, uint32(y3)+44))
		y5 = m.T0[y4].(func(*base.Module, int32) int32)(m, U)
		a = m.M
		fH = y5
		goto b8
	}
	y6 = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[82])))
	y8 = m.Env.PyObject_Format(m, U, y7)
	a = m.M
	fH = y8
	goto b8
ff:
	oO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < oO {
		goto b9
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = oP
	if oP != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b9:
	fJ = m.Env.PyNumber_InPlaceAdd(m, c, cN)
	a = m.M
	if fJ == 0 {
		iz = cN
		goto ae
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < oQ {
		goto ca
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = oR
	if oR != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ca:
	oS = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(oS <= 1073741823) {
		fK = 0
		w = L
		x = fJ
		D = fK
		E = fK
		F = fK
		G = fK
		H = X
		y = at
		goto c
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oT
	aJ = 0
	if oT == aJ {
		eh = L
		ei = fJ
		ej = c
		ek = aJ
		el = aJ
		em = aJ
		en = aJ
		eo = X
		ep = at
		goto m
	}
	w = L
	x = fJ
	D = aJ
	E = aJ
	F = aJ
	G = aJ
	H = X
	y = at
	goto c
eW:
	oX = 0
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[95])))
	oY = Fn7339(m, cO, zf)
	a = m.M
	if !(oX <= oY) {
		rp = cO
		rq = 730
		rr = oX
		goto bb
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < oZ {
		goto cb
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = o0
	if o0 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cb:
	if oY == 0 {
		goto fh
	}
	o1 = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = zg
	zh = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[97])))
	cP = Fn7335(m, zh, b+192, 1)
	a = m.M
	if cP != 0 {
		goto fi
	}
	n = 731
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
fh:
	pd = 733
	ie = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(ie)+56))
	if pe == 0 {
		a6 = ie
		a7 = pd
		goto e
	}
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+4))
	if pf == 0 {
		a6 = ie
		a7 = pd
		goto e
	}
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[98])))
	cQ = m.T0[pf].(func(*base.Module, int32, int32) int32)(m, d, zn)
	a = m.M
	if cQ != 0 {
		goto fj
	}
	n = 733
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
fi:
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[96])))
	z = Fn7336(m, cP, zj)
	a = m.M
	if z == 0 {
		iC = cP
		iD = 731
		goto ab
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d4 + 1
	if d4 == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d4
	if d4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	o2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < o2 {
		goto cc
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = o3
	if o3 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
cc:
	o4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < o4 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = o4 + 1
fk:
	zk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	zl = m.G28
	if zk == zl {
		goto fl
	}
	bB = z
	d7 = 0
	fL = -2147483648
	fM = b + 196
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d7
	o9 = Fn7342(m, bB, fM, fL)
	a = m.M
	Fn7327(m, d7)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < pa {
		goto cd
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = pb
	if pb != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cd:
	pc = 0
	if o9 != 0 {
		rY = z
		rZ = o9
		r0 = pc
		goto a3
	}
	fb = z
	fc = 732
	fd = d
	fe = f
	ff = c
	fg = e
	fh = g
	fi = h
	fj = pc
	goto l
fl:
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	o5 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < o5 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = o5 + 1
fm:
	o6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < o6 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = o6 + 1
fn:
	ic = 1
	id = b + 192
	o7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < o7 {
		bB = d5
		d7 = d6
		fL = ic
		fM = id
		goto ao
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = o8
	if o8 != 0 {
		bB = d5
		d7 = d6
		fL = ic
		fM = id
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bB = d5
	d7 = d6
	fL = ic
	fM = id
	goto ao
fj:
	pg = 0
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[99])))
	ph = Fn7339(m, cQ, zp)
	a = m.M
	if !(pg <= ph) {
		rp = cQ
		rq = 733
		rr = pg
		goto bb
	}
	pi = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < pi {
		goto ce
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = pj
	if pj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ce:
	if ph == 0 {
		goto fo
	}
	zq = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[99])))
	pk = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < pk {
		aK = ig
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = pk + 1
	zr = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[99])))
	aK = zs
fp:
	pl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < pl {
		goto cf
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = pm
	if pm != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cf:
	ih = 0
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[100])))
	Y = Fn7335(m, zu, ih, ih)
	a = m.M
	if Y != 0 {
		goto fq
	}
	n = 735
	o = aK
	p = f
	q = c
	r = e
	s = g
	t = h
	u = ih
	goto a
fo:
	pu = 740
	ii = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(ii)+56))
	if pv == 0 {
		a6 = ii
		a7 = pu
		goto e
	}
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+4))
	if pw == 0 {
		a6 = ii
		a7 = pu
		goto e
	}
	zD = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[98])))
	cR = m.T0[pw].(func(*base.Module, int32, int32) int32)(m, d, zE)
	a = m.M
	if cR != 0 {
		goto fr
	}
	n = 740
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
fq:
	pn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < pn {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = pn + 1
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Y
	po = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = zv
	pp = 0
	zw = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[102])))
	aj = m.Env.PyObject_VectorcallMethod(m, zw, b+192, int32(-2147483646), pp)
	a = m.M
	Fn7327(m, Y)
	a = m.M
	if aj == 0 {
		tw = 0
		tx = 736
		ty = aK
		tz = f
		tA = c
		tB = e
		tC = g
		tD = h
		tE = Y
		tF = pp
		goto au
	}
	pq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pq {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = pq + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aj
	pr = 0
	zx = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[103])))
	C = m.Env.PyObject_VectorcallMethod(m, zy, b+192, int32(-2147483646), pr)
	a = m.M
	Fn7327(m, aj)
	a = m.M
	if C == 0 {
		tG = 0
		tH = 737
		tI = aK
		tJ = f
		tK = c
		tL = e
		tM = g
		tN = h
		tO = aj
		tP = Y
		tQ = pr
		goto at
	}
	zz = m.G11
	if C == zz {
		goto cg
	}
	zA = m.G12
	if C == zA {
		goto cg
	}
	zB = m.G5
	if C != zB {
		goto fu
	}
cg:
	zC = m.G11
	rh = base.B2i32(C == zC)
	goto bd
fu:
	ps = 0
	pt = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if ps <= pt {
		rh = pt
		goto bd
	}
	rn = 738
	ro = ps
	goto bc
fr:
	px = 0
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[104])))
	py = Fn7339(m, cR, zG)
	a = m.M
	if !(px <= py) {
		rF = cR
		rG = 740
		rH = px
		goto a5
	}
	pz = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < pz {
		goto ch
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = pA
	if pA != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ch:
	if py == 0 {
		goto a6
	}
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[56])))
	aY = Fn7338(m, zI)
	a = m.M
	if aY == 0 {
		n = 741
		o = d
		p = f
		q = c
		r = e
		s = g
		t = h
		u = 0
		goto a
	}
	zJ = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[57])))
	zK = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(zK)+72))
	if pC == 0 {
		goto fv
	}
	zL = m.T0[pC].(func(*base.Module, int32, int32) int32)(m, aY, pB)
	a = m.M
	bC = zL
fw:
	if bC != 0 {
		goto fx
	}
	iC = aY
	iD = 741
	goto ab
fv:
	zM = m.Env.PyObject_GetAttr(m, aY, pB)
	a = m.M
	bC = zM
	goto fw
fx:
	pD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pD {
		goto ci
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pE
	if pE != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ci:
	pF = 0
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[105])))
	pG = Fn7339(m, bC, zO)
	a = m.M
	if !(pF <= pG) {
		iO = 741
		iP = bC
		iQ = pF
		goto X
	}
	pH = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < pH {
		goto cj
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = pI
	if pI != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cj:
	if pG == 0 {
		goto fy
	}
	zP = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[106])))
	aZ = Fn7338(m, zQ)
	a = m.M
	if aZ == 0 {
		goto be
	}
	zR = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	zS = m.G28
	if zR == zS {
		goto fz
	}
	d8 = aZ
	il = 0
	pN = -2147483648
	pO = b + 196
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = il
	a0 = Fn7342(m, d8, pO, pN)
	a = m.M
	Fn7327(m, il)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < pP {
		goto ck
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = pQ
	if pQ != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ck:
	if a0 == 0 {
		goto be
	}
	zT = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[107])))
	zU = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	pS = *(*int32)(unsafe.Add(a, uint32(zU)+72))
	if pS == 0 {
		goto fB
	}
	zV = m.T0[pS].(func(*base.Module, int32, int32) int32)(m, a0, pR)
	a = m.M
	bD = zV
fC:
	if bD != 0 {
		goto fD
	}
	iO = 742
	iP = a0
	iQ = 0
	goto X
fy:
	im = 0
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[108])))
	A = Fn7335(m, Ag, im, im)
	a = m.M
	if A != 0 {
		goto fE
	}
	n = 746
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = im
	goto a
fz:
	ij = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	pJ = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < pJ {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(ik))) = pJ + 1
fF:
	pK = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < pK {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = pK + 1
fG:
	pL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pL {
		goto cl
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pM
	if pM != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cl:
	d8 = ij
	il = ik
	pN = 1
	pO = b + 192
	goto fA
fB:
	zW = m.Env.PyObject_GetAttr(m, a0, pR)
	a = m.M
	bD = zW
	goto fC
fD:
	pT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pT {
		goto cm
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pU
	if pU != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cm:
	pV = 0
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[109])))
	aL = Fn7402(m, bD, zY, pV)
	a = m.M
	if aL == 0 {
		bH = bD
		bI = 742
		bJ = pV
		bK = 0
		goto i
	}
	pW = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < pW {
		goto cn
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = pX
	if pX != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cn:
	pY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pY {
		goto co
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pZ
	if pZ != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
co:
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[56])))
	a1 = Fn7338(m, z0)
	a = m.M
	if a1 == 0 {
		n = 743
		o = d
		p = f
		q = c
		r = aL
		s = g
		t = h
		u = 0
		goto a
	}
	z1 = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[57])))
	z2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(z2)+72))
	if p1 == 0 {
		goto fH
	}
	z3 = m.T0[p1].(func(*base.Module, int32, int32) int32)(m, a1, p0)
	a = m.M
	a2 = z3
fI:
	if a2 != 0 {
		goto fJ
	}
	cS = 0
	iR = 743
	iS = d
	iT = a1
	iU = f
	iV = c
	iW = aL
	iX = g
	iY = h
	iZ = cS
	i0 = cS
	i1 = cS
	i2 = cS
	i3 = cS
	i4 = cS
	goto W
fH:
	z4 = m.Env.PyObject_GetAttr(m, a1, p0)
	a = m.M
	a2 = z4
	goto fI
fJ:
	p2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < p2 {
		goto cp
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = p3
	if p3 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cp:
	p4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p4 {
		goto cq
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p5
	if p5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cq:
	z5 = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[56])))
	a3 = Fn7338(m, z6)
	a = m.M
	if a3 == 0 {
		iK = a2
		iL = 744
		iM = 0
		iN = aL
		goto Y
	}
	z7 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[110])))
	z8 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(z8)+72))
	if p7 == 0 {
		goto fK
	}
	z9 = m.T0[p7].(func(*base.Module, int32, int32) int32)(m, a3, p6)
	a = m.M
	aM = z9
fL:
	if aM != 0 {
		goto fM
	}
	rt = a3
	ru = a2
	rv = 744
	rw = 0
	rx = aL
	goto a9
fK:
	Aa = m.Env.PyObject_GetAttr(m, a3, p6)
	a = m.M
	aM = Aa
	goto fL
fM:
	p8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < p8 {
		goto cr
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = p9
	if p9 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cr:
	Ab = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[111])))
	Ac = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(Ac)+72))
	if qb == 0 {
		goto fN
	}
	Ad = m.T0[qb].(func(*base.Module, int32, int32) int32)(m, aM, qa)
	a = m.M
	d9 = Ad
fO:
	if d9 != 0 {
		goto fP
	}
	a9 = a2
	ba = 744
	bb = aM
	bc = 0
	bd = aL
	goto d
fN:
	Ae = m.Env.PyObject_GetAttr(m, aM, qa)
	a = m.M
	d9 = Ae
	goto fO
fP:
	qc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < qc {
		goto cs
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = qd
	if qd != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cs:
	qe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qe {
		r1 = a2
		r2 = d9
		r3 = aL
		goto a2
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = qf
	ak = 0
	if qf == ak {
		eh = a2
		ei = d9
		ej = c
		ek = ak
		el = ak
		em = ak
		en = ak
		eo = ak
		ep = aL
		goto m
	}
	w = a2
	x = d9
	D = ak
	E = ak
	F = ak
	G = ak
	H = ak
	y = aL
	goto c
fE:
	qg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qg {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = qg + 1
fQ:
	Ah = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[106])))
	a4 = Fn7338(m, Ai)
	a = m.M
	if a4 == 0 {
		goto bf
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	Ak = m.G28
	if Aj == Ak {
		goto fR
	}
	ea = a4
	ql = b + 196
	qm = -2147483648
	ip = 0
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ip
	eb = Fn7342(m, ea, ql, qm)
	a = m.M
	Fn7327(m, ip)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qn {
		goto ct
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = qo
	if qo != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ct:
	if eb == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = A
	Al = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eb
	qp = 0
	k = m.Env.PyObject_VectorcallMethod(m, Am, b+192, int32(-2147483643), qp)
	a = m.M
	Fn7327(m, A)
	a = m.M
	qq = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < qq {
		goto cu
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = qr
	if qr != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cu:
	if k != 0 {
		goto fT
	}
	fN = 0
	ju = fN
	jv = 747
	jw = d
	jx = f
	jy = c
	jz = e
	jA = g
	jB = h
	jC = A
	jD = fN
	jE = fN
	jF = fN
	jG = qp
	goto S
fR:
	in = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	io = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	qh = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < qh {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = qh + 1
fU:
	qi = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < qi {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = qi + 1
fV:
	qj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < qj {
		goto cv
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = qk
	if qk != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cv:
	ea = in
	ql = b + 192
	qm = 1
	ip = io
	goto fS
fT:
	qs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	An = m.G21
	if qs == An {
		goto fW
	}
	Ao = m.G20
	if qs != Ao {
		goto fX
	}
	qt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if qt != 3 {
		ec = qt
		goto cw
	}
	qu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(qu)))
	qv = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < qv {
		iq = qu
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = qv + 1
	Ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	iq = Ap
fY:
	fP = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	qw = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < qw {
		qx = iq
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = qw + 1
	Aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	qx = Aq
fZ:
	ir = *(*int32)(unsafe.Add(a, uint32(qx)+8))
	qy = *(*int32)(unsafe.Add(a, uint32(ir)))
	if qy <= 1073741823 {
		qG = qy
		qH = fO
		iu = ir
		qI = fP
		goto cx
	}
	ed = fO
	ee = ir
	ef = fP
cy:
	qJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < qJ {
		bE = ed
		bF = ee
		bG = ef
		goto z
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qK
	if qK == 0 {
		qR = k
		qS = ed
		qT = ee
		qU = ef
		goto cz
	}
	bE = ed
	bF = ee
	bG = ef
z:
	qV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < qV {
		goto cA
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = qW
	if qW != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cA:
	qX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < qX {
		goto cB
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = qY
	if qY != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cB:
	qZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if qZ <= 1073741823 {
		goto f0
	}
	fT = 0
	w = bE
	x = bF
	D = A
	E = fT
	F = fT
	G = fT
	H = fT
	y = bG
	goto c
cz:
	m.Env.X_Py_Dealloc(m, qR)
	a = m.M
	bE = qS
	bF = qT
	bG = qU
	goto z
f1:
	qL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < qL {
		goto cC
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qM
	if qM != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cC:
	Ay = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(Az)+112))
	cT = m.T0[fS].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if cT != 0 {
		goto f2
	}
	qN = 0
	iv = Ay + 18628
	iw = qN
	ix = qN
	goto ai
cD:
	bH = k
	bI = 747
	bJ = 0
	bK = A
	goto i
fX:
	V = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if V != 0 {
		goto f1
	}
	goto cD
cx:
	*(*int32)(unsafe.Add(a, uint32(iu))) = qG + 1
	ed = qH
	ee = iu
	ef = qI
	goto cy
f3:
	fQ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	qD = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < qD {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = qD + 1
f4:
	fR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	qE = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < qE {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = qE + 1
f5:
	it = *(*int32)(unsafe.Add(a, uint32(k)+24))
	qF = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741824 <= qF {
		ed = fQ
		ee = it
		ef = fR
		goto cy
	}
	qG = qF
	qH = fQ
	iu = it
	qI = fR
	goto cx
cw:
	if ec < 4 {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	Ar = m.G1
	As = m.G38
	At = *(*int32)(unsafe.Add(a, uint32(As)))
	Au = m.Env.PyErr_Format(m, At, Ar+88972, b+16)
	a = m.M
	goto cD
fW:
	qz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if qz == 3 {
		goto f3
	}
	ec = qz
	goto cw
f6:
	is = 0
	qA = 747
	if ec < is {
		bH = k
		bI = qA
		bJ = is
		bK = A
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ec
	qB = m.G1
	if ec == 1 {
		goto f7
	}
	qC = 18628
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qB + qC
	Av = m.G38
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)))
	Ax = m.Env.PyErr_Format(m, Aw, qB+37992, b+32)
	a = m.M
	bH = k
	bI = qA
	bJ = is
	bK = A
	goto i
f7:
	qC = 89434
	goto f8
f2:
	AA = m.G1
	cU = m.T0[fS].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if cU == 0 {
		iv = AA + 89434
		iw = 1
		ix = 0
		goto ai
	}
	AB = m.G1
	eg = m.T0[fS].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if eg == 0 {
		iv = AB + 18628
		iw = 2
		ix = cU
		goto ai
	}
	qO = 0
	AC = m.T0[fS].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	AD = Fn7430(m, AC, 3)
	a = m.M
	if !(qO <= AD) {
		ey = cT
		b0 = V
		ez = f
		eA = d
		eB = 747
		eC = 0
		eD = eg
		eE = c
		eF = e
		eG = g
		eH = h
		eI = A
		eJ = qO
		eK = cU
		goto o
	}
	qP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < qP {
		bE = cT
		bF = eg
		bG = cU
		goto z
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = qQ
	if qQ != 0 {
		bE = cT
		bF = eg
		bG = cU
		goto z
	}
	qR = V
	qS = cT
	qT = eg
	qU = cU
	goto cz
f0:
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q0
	a5 = 0
	if q0 != 0 {
		w = bE
		x = bF
		D = A
		E = a5
		F = a5
		G = a5
		H = a5
		y = bG
		goto c
	}
	eh = bE
	ei = bF
	ej = c
	ek = A
	el = a5
	em = a5
	en = a5
	eo = a5
	ep = bG
	goto m
dH:
	rj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < rj {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = rj + 1
f9:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iy
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = C
	AO = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[113])))
	fV = m.Env.PyObject_VectorcallMethod(m, AP, b+192, int32(-2147483647), iy)
	a = m.M
	Fn7327(m, C)
	a = m.M
	if fV == 0 {
		rn = 739
		ro = iy
		goto bc
	}
	rk = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(rk <= 1073741823) {
		rl = 0
		w = aK
		x = c
		D = rl
		E = aj
		F = Y
		G = C
		H = rl
		y = fV
		goto c
	}
	rm = rk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = rm
	fW = 0
	if rm != 0 {
		w = aK
		x = c
		D = fW
		E = aj
		F = Y
		G = C
		H = fW
		y = fV
		goto c
	}
	eh = aK
	ei = c
	ej = e
	ek = fW
	el = aj
	em = Y
	en = C
	eo = fW
	ep = fV
	goto m
dG:
	AR = m.G26
	if iB != AR {
		goto ga
	}
	AS = m.G26
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+44))
	AU = m.T0[AT].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	fY = AU
cE:
	if fY != 0 {
		aN = fY
		goto aa
	}
	iC = au
	iD = 719
	goto ab
ga:
	AV = m.G27
	if iB == AV {
		AW = m.G27
		AX = *(*int32)(unsafe.Add(a, uint32(AW)+44))
		AY = m.T0[AX].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		fY = AY
		goto cE
	}
	AZ = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[82])))
	A1 = m.Env.PyObject_Format(m, c, A0)
	a = m.M
	fY = A1
	goto cE
dF:
	rT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < rT {
		goto cF
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = rU
	if rU != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cF:
	rV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < rV {
		rX = 0
		goto gb
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = rW
	bL = 0
	if rW == bL {
		sd = aN
		se = d
		sf = iE
		sg = c
		sh = e
		si = bL
		sj = bL
		sk = bL
		sl = bL
		sm = bL
		goto aZ
	}
	rX = bL
gb:
	rY = 0
	rZ = iE
	r0 = rX
	goto a3
Z:
	ju = iJ
	jv = 751
	jw = w
	jx = f
	jy = x
	jz = y
	jA = g
	jB = h
	jC = D
	jD = E
	jE = F
	jF = G
	jG = H
	goto S
dE:
	sb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < sb {
		goto gc
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = sc
	if sc == 0 {
		sd = cV
		se = w
		sf = iI
		sg = x
		sh = y
		si = D
		sj = E
		sk = F
		sl = G
		sm = H
		goto aZ
	}
gc:
	dn = 0
	do = w
	dp = iI
	dq = f
	dr = x
	ds = y
	dt = g
	du = h
	dv = D
	dw = E
	dx = F
	dy = G
	dz = H
	goto H
c3:
	sw = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[47])))
	i8 = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[56])))
	Bk = *(*int32)(unsafe.Add(a, uint32(i8)+12))
	ex = m.Env.X_PyDict_GetItem_KnownHash(m, Bj, i8, Bk)
	a = m.M
	if ex == 0 {
		goto gd
	}
	sx = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < sx {
		aO = ex
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = sx + 1
	aO = ex
cG:
	Bo = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[57])))
	Bp = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(Bp)+72))
	if sB == 0 {
		goto ge
	}
	Bq = m.T0[sB].(func(*base.Module, int32, int32) int32)(m, aO, sA)
	a = m.M
	i9 = Bq
gf:
	if i9 != 0 {
		goto gg
	}
	Z = 0
	gl = aO
	gm = O
	gn = ae
	gp = Z
	gq = 676
	gr = Z
	gs = Z
	gt = Z
	gu = Z
	gv = Z
	gw = Z
	gx = Z
	gy = Z
	gz = Z
	gA = Z
	gB = Z
	goto az
gd:
	sy = m.Env.PyErr_Occurred(m)
	a = m.M
	if sy == 0 {
		goto cH
	}
	Bl = m.G15
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	Bn = m.Env.PyErr_GivenExceptionMatches(m, sy, Bm)
	a = m.M
	if Bn != 0 {
		goto gh
	}
	gk = 676
	goto s
cH:
	sz = Fn7352(m, i8)
	a = m.M
	if sz != 0 {
		aO = sz
		goto cG
	}
	gk = 676
	goto s
gh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cH
ge:
	Br = m.Env.PyObject_GetAttr(m, aO, sA)
	a = m.M
	i9 = Br
	goto gf
gg:
	sC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sC {
		goto cI
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sD
	if sD != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cI:
	av = 0
	c7 = O
	c8 = ae
	c9 = 0
	da = i9
	db = av
	dc = av
	dd = av
	de = av
	df = av
	dg = av
	dh = av
	di = av
	dj = av
	dk = av
	goto E
cY:
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = sJ
	ja = 0
	if sJ == ja {
		s5 = gl
		s6 = gm
		s7 = gn
		s8 = gp
		s9 = gq
		ta = gr
		tb = gs
		tc = gt
		td = gu
		te = gv
		tf = gw
		tg = gx
		th = ja
		ti = gy
		tj = gz
		tk = gA
		tl = gB
		goto aw
	}
	b1 = gm
	b2 = gn
	b3 = gp
	b4 = gq
	b5 = gr
	b6 = gs
	b7 = gt
	b8 = gu
	b9 = gv
	ca = gw
	cb = gx
	cc = ja
	cd = gy
	ce = gz
	cf = gA
	cg = gB
	goto j
cR:
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = s4
	ax = 0
	if s4 != 0 {
		b1 = ax
		b2 = ax
		b3 = bg
		b4 = bh
		b5 = bi
		b6 = bj
		b7 = bk
		b8 = bl
		b9 = bm
		ca = bn
		cb = bo
		cc = bp
		cd = ax
		ce = ax
		cf = ax
		cg = bq
		goto j
	}
	s5 = bf
	s6 = ax
	s7 = ax
	s8 = bg
	s9 = bh
	ta = bi
	tb = bj
	tc = bk
	td = bl
	te = bm
	tf = bn
	tg = bo
	th = bp
	ti = ax
	tj = ax
	tk = ax
	tl = bq
	goto aw
}
func Fn9852(m *base.Module, l0 int32) int32 {
	a := m.M
	var oY, c, oZ, ff, o0, o1, o2, fg, fh, c7, c8, fi, fj, fk, fl, fm int32
	var fn, dU, o3, o4, o5, o6, dV, fo, dW, fp, o7, fq, dX, o8, dY, o9 int32
	var fr, dZ, fs, ft, d0, fu, fv, d1, C, bW, fw, fx, d2, pa, pb, bs int32
	var c9, aT, pc, pd, fy, fz, pe, fA, fB, d3, bX, pf, pg, d4, da, d5 int32
	var d6, db, dc, d7, d8, dd, d9, ph, pi, fC, fD, de, pj, df, fE, fF int32
	var pk, fG, fH, ea, dg, fI, fJ, fK, eb, ec, fL, fM, fN, fO, fP, ed int32
	var bt, pl, pm, pn, fQ, bu, po, fR, pp, fS, pq, fT, pr, fU, ps, fV int32
	var pt, pu, fW, bY, fX, fY, fZ, f0, pv, pw, f1, px, py, ee, pz, f2 int32
	var pA, pB, pC, ef, pD, pE, pF, pG, eg, pH, pI, f3, pJ, pK, pL, pM int32
	var pN, pO, pP, z, pQ, bZ, pR, pS, bv, f4, pT, pU, pV, f5, f6, b0 int32
	var pW, pX, bw, f7, pY, pZ, p0, f8, f9, b1, p1, p2, bx, ga, p3, p4 int32
	var p5, gb, gc, b2, p6, p7, by, gd, p8, p9, qa, ge, gf, b3, qb, qc int32
	var bz, gg, qd, qe, qf, gh, gi, b4, qg, qh, bA, gj, qi, qj, qk, gk int32
	var gl, b5, ql, qm, bB, gm, qn, qo, qp, gn, gp, b6, qq, qr, bC, gq int32
	var qs, qt, qu, gr, gs, bD, qv, qw, bE, gt, qx, qy, qz, gu, gv, dh int32
	var qA, qB, qC, qD, O, gw, gx, di, gy, bF, gz, qE, qF, qG, gA, gB int32
	var bG, gC, qH, qI, qJ, gD, gE, gF, gG, eh, qK, qL, gH, qM, aU, gI int32
	var qN, gJ, bH, gK, qO, qP, qQ, gL, gM, gN, gO, qR, qS, bI, gP, gQ int32
	var qT, qU, qV, gR, gS, gT, b7, qW, qX, qY, qZ, aV, q0, gU, q1, q2 int32
	var q3, gV, gW, gX, b8, q4, q5, q6, q7, aW, q8, gY, q9, ra, rb, gZ int32
	var g0, rc, g1, rd, re, g2, rf, rg, rh, ri, aX, g3, g4, rj, rk, rl int32
	var g5, g6, g7, b9, rm, rn, ro, rp, aY, rq, g8, rr, rs, rt, g9, ha int32
	var ei, dj, ru, hb, rv, rw, r, A, dk, rx, ry, bJ, hc, ca, rz, rA int32
	var rB, rC, aZ, rD, rE, a0, hd, he, hf, hg, rF, rG, rH, hh, rI, rJ int32
	var hi, hj, hk, hl, ej, hm, cb, rK, rL, rM, rN, Z, rO, rP, rQ, rR int32
	var hn, rS, rT, ho, hp, hq, hr, ek, hs, cc, rU, rV, rW, rX, T, rY int32
	var rZ, r0, r1, r2, ht, r3, r4, hu, hv, hw, hx, hy, r5, r6, r7, aa int32
	var r8, hz, hA, hB, hC, r9, sa, sb, hD, hE, hF, hG, sc, sd, ab, dl int32
	var el, se, sf, ac, sg, hH, sh, hI, si, sj, a1, hJ, hK, hL, hM, hN int32
	var em, hO, hP, y, cd, hQ, hR, hS, hT, hU, D, hV, hW, hX, hY, P int32
	var dm, en, hZ, sk, sl, j, eo, h0, sm, sn, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, ep, U, h9, eq, ce, so, sp, sq, sr, bK, ss, ia, st, su int32
	var a2, ib, ic, sv, sw, sx, id, sy, sz, ie, ig, ih, ii, er, ij, cf int32
	var sA, sB, sC, sD, V, sE, sF, sG, sH, sI, ik, sJ, sK, il, im, in int32
	var io, es, ip, cg, sL, sM, sN, sO, ad, sP, sQ, sR, sS, iq, sT, sU int32
	var ir, is, it, iu, et, iv, ch, sV, sW, sX, sY, ae, sZ, s0, s1, s2 int32
	var iw, s3, s4, ix, iy, iz, iA, eu, iB, ci, s5, s6, s7, s8, W, s9 int32
	var ta, tb, tc, td, iC, te, tf, iD, iE, iF, iG, ev, ew, cj, tg, th int32
	var ti, tj, a3, tk, a4, iH, iI, tl, tm, tn, iJ, to, tp, iK, iL, iM int32
	var iN, ck, Q, iO, iP, tq, tr, ts, iQ, iR, tt, tu, tv, cl, tw, tx int32
	var ty, tz, af, tA, cm, a5, iS, iT, iU, tB, tC, tD, iV, tE, tF, iW int32
	var iX, iY, iZ, tG, tH, ag, tI, i0, i1, i2, i3, tJ, tK, tL, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, tM, tN, bL, jh, ji int32
	var x, jj, jk, jl, q, cn, jm, jn, s, jo, jp, jq, jr, js, jt, ex int32
	var co, ey, ju, tO, tP, i, jv, jw, tQ, tR, jx, jy, jz, t, jA, cp int32
	var tS, tT, tU, tV, ah, tW, tX, tY, tZ, jB, t0, t1, jC, jD, jE, jF int32
	var jG, t2, t3, ai, t4, jH, t5, jI, t6, t7, a6, jJ, jK, jL, cq, t8 int32
	var t9, ua, ub, a7, uc, ud, a8, jM, jN, jO, jP, ue, uf, ug, jQ, uh int32
	var ui, jR, jS, jT, jU, jV, cr, uj, uk, ul, um, aj, un, uo, up, uq int32
	var jW, ur, us, jX, jY, jZ, j0, j1, ut, uu, ak, uv, j2, uw, j3, ux int32
	var uy, a9, j4, j5, j6, cs, uz, uA, uB, uC, ba, j7, uD, uE, bb, j8 int32
	var j9, ka, kb, uF, uG, uH, kc, uI, uJ, kd, ke, kf, kg, uK, uL, al int32
	var ct, cu, cv, cw, cx, cy, uM, kh, ki, kj, kk, uN, uO, uP, kl, km int32
	var kn, ko, kp, kq, kr, ks, kt, cz, uQ, uR, uS, uT, am, uU, uV, ez int32
	var ku, kv, kw, uW, uX, uY, kx, ky, dn, uZ, kz, u0, u1, b, u2, u3 int32
	var kA, kB, kC, u4, u5, kD, kE, kF, cA, u6, u7, u8, u9, X, va, vb int32
	var eA, kG, vc, vd, ve, kH, vf, vg, kI, kJ, kK, kL, kM, cB, vh, vi int32
	var vj, vk, an, vl, vm, vn, vo, kN, vp, vq, kO, kP, kQ, kR, kS, cC int32
	var vr, vs, vt, vu, ao, vv, vw, vx, vy, kT, vz, vA, kU, kV, kW, kX int32
	var Y, kY, kZ, vB, vC, vD, vE, k0, cD, vF, vG, vH, vI, R, k1, vJ int32
	var vK, eB, k2, cE, vL, vM, vN, k3, vO, vP, k4, k5, k6, k7, eC, k8 int32
	var cF, vQ, vR, vS, vT, ap, vU, vV, vW, vX, k9, vY, vZ, la, lb, lc int32
	var ld, eD, eE, cG, v0, v1, v2, v3, bM, v4, le, v5, v6, bc, lf, lg int32
	var v7, v8, v9, lh, wa, wb, li, lj, lk, ll, eF, eG, cH, wc, wd, we int32
	var wf, bN, wg, lm, wh, wi, bd, ln, lo, wj, wk, wl, lp, wm, wn, lq int32
	var lr, ls, lt, eH, eI, cI, wo, wp, wq, wr, bO, ws, lu, wt, wu, be int32
	var lv, lw, wv, ww, wx, lx, wy, wz, ly, lz, lA, lB, eJ, eK, cJ, wA int32
	var wB, wC, wD, bP, wE, lC, wF, wG, bf, lD, lE, wH, wI, wJ, lF, wK int32
	var wL, lG, lH, lI, lJ, eL, eM, cK, wM, wN, wO, wP, bQ, wQ, lK, wR int32
	var wS, bg, lL, lM, wT, wU, wV, lN, wW, wX, lO, lP, lQ, lR, eN, lS int32
	var cL, wY, wZ, w0, w1, aq, w2, w3, w4, w5, lT, w6, w7, lU, lV, lW int32
	var lX, eO, lY, cM, w8, w9, xa, xb, ar, xc, xd, xe, xf, lZ, xg, xh int32
	var l1, l2, l3, l4, eP, l5, cN, xi, xj, xk, xl, as, xm, xn, xo, xp int32
	var l6, xq, xr, l7, l8, l9, ma, eQ, mb, cO, xs, xt, xu, xv, at, xw int32
	var xx, xy, xz, mc, xA, xB, md, me, mf, mg, eR, mh, cP, xC, xD, xE int32
	var xF, au, xG, xH, xI, xJ, mi, xK, xL, mj, mk, ml, mm, eS, mn, cQ int32
	var xM, xN, xO, xP, av, xQ, xR, xS, xT, mo, xU, xV, mp, mq, mr, ms int32
	var eT, mt, cR, xW, xX, xY, xZ, aw, x0, x1, x2, x3, mu, x4, x5, mv int32
	var mw, mx, my, eU, mz, cS, x6, x7, x8, x9, ax, ya, yb, yc, yd, mA int32
	var ye, yf, mB, mC, mD, mE, eV, mF, cT, yg, yh, yi, yj, ay, yk, yl int32
	var ym, yn, mG, yo, yp, mH, mI, mJ, mK, eW, mL, cU, yq, yr, ys, yt int32
	var az, yu, yv, yw, yx, mM, yy, yz, mN, mO, mP, mQ, eX, mR, cV, yA int32
	var yB, yC, yD, aA, yE, yF, yG, yH, mS, yI, yJ, mT, mU, mV, mW, eY int32
	var mX, cW, yK, yL, yM, yN, aB, yO, yP, yQ, yR, mY, yS, yT, mZ, m0 int32
	var m1, m2, eZ, m3, cX, yU, yV, yW, yX, aC, yY, yZ, y0, y1, m4, y2 int32
	var y3, m5, m6, m7, m8, e0, m9, cY, y4, y5, y6, y7, aD, y8, y9, za int32
	var zb, na, zc, zd, nb, nc, nd, ne, e1, nf, cZ, ze, zf, zg, zh, aE int32
	var zi, zj, zk, zl, ng, zm, zn, nh, ni, nj, nk, e2, nl, c0, zo, zp int32
	var zq, zr, aF, zs, zt, zu, zv, nm, zw, zx, nn, no, np, nq, zy, zz int32
	var nr, zA, zB, ns, bh, zC, zD, zE, nt, zF, zG, nu, nv, nw, nx, e3 int32
	var e4, c1, zH, zI, zJ, zK, bR, zL, ny, zM, zN, bi, nz, nA, zO, zP int32
	var zQ, nB, zR, zS, nC, nD, nE, nF, nG, zT, zU, nH, zV, bj, zW, nI int32
	var nJ, zX, zY, zZ, nK, nL, nM, nN, N, nO, do, nP, z0, z1, z2, nQ int32
	var nR, z3, z4, z5, nS, nT, z6, z7, z8, nU, nV, z9, Aa, Ab, nW, nX int32
	var f, g, h, nY, e5, e6, e7, nZ, n0, n1, n2, aG, aH, aI, n3, n4 int32
	var n5, n6, n7, dp, dq, dr, n8, n9, oa, ob, aJ, aK, aL, bk, bl, oc int32
	var od, oe, ds, dt, du, dv, e8, e9, fa, dw, of, og, oh, oi, oj, ok int32
	var bS, bT, bU, bV, ol, om, on, oo, op, oq, aM, aN, aO, aP, aQ, aR int32
	var aS, or, u, v, w, os, ot, ou, ov, ow, dx, dy, dz, dA, dB, dC int32
	var ox, dD, dE, dF, dG, dH, dI, dJ, dK, E, B, F, G, H, I, J int32
	var K, L, oy, oz, dL, dM, dN, dO, dP, dQ, dR, dS, oA, oB, c2, c3 int32
	var c4, c5, c6, bm, bn, oC, oD, oE, oF, k, l, n, o, p, oG, oH int32
	var bo, bp, bq, br, oI, oJ, oK, oL, oM, oN, oO, Ac, Ad, Ae, fb, fc int32
	var oP, oQ, oR, oS, S, d, e, Af, oT, Ag, Ah, fd, oU, dT, Ai, oV int32
	var oW, Aj, Ak, Al, Am, An, Ao, oX, fe int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o7, q0, q8, rq, rD, rE, rO, rY, rZ, r8, ss, sE, sF, sP, sZ, s9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ta, tk, tA, tI, tW, uc, ud, un, uD, uE, uM, uU, va, vl, vv, vJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vU, v4, wg, ws, wE, wQ, w2, xc, xm, xw, xG, xQ, x0, ya, yk, yu
	_, _, _, _, _, _, _, _ = yE, yO, yY, y8, zi, zs, zL, zW
	oY = m.G0
	c = oY - 256
	m.G0 = c
	oZ = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[114])))
	if ff == 0 {
		goto bH
	}
	if ff != l0 {
		goto bI
	}
	fe = 0
B:
	m.G0 = c + 256
	return fe
bH:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fg {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fg + 1
bJ:
	fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[114]))) = l0
	c7 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[115]))) = c7
	c8 = 0
	if c7 == c8 {
		S = c8
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fi {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fi + 1
bK:
	fj = m.G1
	fk = m.Env.PyImport_AddModuleRef(m, fj+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[116]))) = fk
	if fk == 0 {
		S = c8
		goto g
	}
	fl = m.G1
	fm = m.Env.PyImport_AddModuleRef(m, fl+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[117]))) = fm
	if fm == 0 {
		S = c8
		goto g
	}
	fn = 0
	dU = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[114])))
	o4 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[116])))
	o5 = m.Env.PyObject_SetAttrString(m, o3, dU+71284, o4)
	a = m.M
	if o5 < fn {
		S = fn
		goto g
	}
	o6 = m.G7
	dV = *(*int32)(unsafe.Add(a, uint32(o6)))
	if dV&-65536 == 51314688 {
		goto bL
	}
	fo = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(dV) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(dV)>>(uint(fo)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	dW = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dW + 38761
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dW + 38923
	fp = c + 48
	o7 = m.Env.PyOS_snprintf(m, fp, int32(200), dW+58098, c+fo)
	a = m.M
	fq = 1
	dX = 0
	o8 = m.Env.PyErr_WarnEx(m, dX, fp, fq)
	a = m.M
	if o8 < dX {
		d = fq
		e = dX
		goto a
	}
bL:
	dY = 0
	o9 = m.G1
	fr = m.Env.PyTuple_New(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[118]))) = fr
	if fr == dY {
		S = dY
		goto g
	}
	dZ = 0
	fs = m.G1
	ft = m.Env.PyBytes_FromStringAndSize(m, fs+89434, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[119]))) = ft
	if ft == dZ {
		S = dZ
		goto g
	}
	d0 = 0
	fu = m.G1
	fv = m.Env.PyUnicode_FromStringAndSize(m, fu+89434, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[120]))) = fv
	if fv == d0 {
		S = d0
		goto g
	}
	d1 = 0
	C = m.Env.PyBytes_FromStringAndSize(m, d1, int32(7160))
	a = m.M
	if C == d1 {
		d = 1
		e = d1
		goto a
	}
	bW = C + 16
	fw = 0
	fx = fw
	d2 = fw
bM:
	pa = m.G1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(pa+578864+d2))))
	bs = fx
	c9 = pb | 65280
	aT = d2 + 1
bN:
	if c9&1 == 0 {
		goto bO
	}
	pc = m.G1
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(pc+578864+aT))))
	*(*uint8)(unsafe.Add(a, uint32(bW+bs))) = uint8(pd)
	fy = 1
	db = bs + fy
	dc = aT + fy
bP:
	if 7160 <= uint32(db) {
		goto bQ
	}
	if c9&512 == 0 {
		fx = db
		d2 = dc
		goto bM
	}
	bs = db
	c9 = int32(uint32(c9) >> 1)
	aT = dc
	goto bN
bI:
	o0 = m.G1
	o1 = m.G6
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	m.Env.PyErr_SetString(m, o2, o0+87271)
	a = m.M
	fe = -1
	goto B
h:
	An = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[114])))
	if Ao != 0 {
		goto bR
	}
	oX = -1
bS:
	fe = oX
	goto B
a:
	Af = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[114])))
	if oT == 0 {
		goto bT
	}
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[115])))
	if e^1|base.B2i32(Ah == 0) != 0 {
		dT = oT
		goto bU
	}
	fd = m.G1
	Fn9872(m, fd+38756, d, fd+2403)
	a = m.M
	oU = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[114])))
	if oU == 0 {
		goto h
	}
	dT = oU
bU:
	Ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[114]))) = 0
	oV = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < oV {
		goto h
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = oW
	if oW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	goto h
g:
	d = 1
	e = S
	goto a
bQ:
	if dc != 4321 {
		goto bV
	}
	d7 = 0
	d8 = d7
	dd = d7
	d9 = d7
bW:
	ph = m.G1
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(ph+577712+dd))))
	fC = pi & 4095
	fD = 0
	de = m.Env.PyUnicode_DecodeUTF8(m, bW+d8, fC, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = de
	if de == fD {
		df = de
		goto C
	}
	if uint32(d9) < 29 {
		df = de
		goto C
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	pj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	df = pj
C:
	if df != 0 {
		goto bX
	}
	fE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fE {
		goto D
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fF
	if fF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	S = 0
	goto g
bO:
	fz = aT + 2
	pe = m.G1
	fA = pe + 578864 + aT
	fB = int32(*(*int8)(unsafe.Add(a, uint32(fA))))
	d3 = fB & 255
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(fA+1))))
	if fB <= -1 {
		goto bY
	}
	d4 = fz
	da = bX
	d5 = d3
E:
	d6 = da + 3
	if d6 == 0 {
		goto bZ
	}
	base.MemoryCopy(m, bW+bs, bW+(bs-(d5+da))+-3, d6)
bZ:
	db = d6 + bs
	dc = d4
	goto bP
bY:
	if !(base.I32_extend8_s(bX) < 0) {
		d4 = fz
		da = bX & 31
		d5 = bX<<2&384 + d3
		goto E
	}
	pf = m.G1
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(pf+578864+aT+2))))
	d4 = aT + 3
	da = pg
	d5 = bX<<7&16256 + d3
	goto E
F:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = oR
	e = oS
	goto a
bV:
	Ac = m.G1
	Ad = m.G6
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	m.Env.PyErr_SetString(m, Ae, Ac+57320)
	a = m.M
	fb = 0
	fc = 1
	oP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < oP {
		d = fc
		e = fb
		goto a
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = oQ
	if oQ != 0 {
		d = fc
		e = fb
		goto a
	}
	oR = fc
	oS = fb
	goto F
b0:
	ea = fG
	dg = -172
b1:
	fI = m.G1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI+578688+dg+172))))
	fK = m.Env.PyBytes_FromStringAndSize(m, bW+ea, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fI+841764+dg+1464))) = fK
	if fK != 0 {
		goto b2
	}
	eb = 0
	ec = 1
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fL {
		d = ec
		e = eb
		goto a
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fM
	if fM == 0 {
		oR = ec
		oS = eb
		goto F
	}
	d = ec
	e = eb
	goto a
bX:
	pk = m.G1
	*(*int32)(unsafe.Add(a, uint32(pk+841764+dd+320))) = df
	fG = d8 + fC
	fH = d9 + 1
	if fH != 243 {
		d8 = fG
		dd = dd + 4
		d9 = fH
		goto bW
	}
	goto b0
b3:
	fO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fO {
		goto G
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fP
	if fP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	ed = 320
b4:
	bt = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl+841764+ed)))
	pn = m.Env.PyObject_Hash(m, pm)
	a = m.M
	if pn == -1 {
		S = bt
		goto g
	}
	fQ = ed + 4
	if fQ != 1464 {
		ed = fQ
		goto b4
	}
	bu = 1
	po = m.G1
	fR = m.Env.PyLong_FromLong(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[121]))) = fR
	if fR == 0 {
		d = bu
		e = bt
		goto a
	}
	pp = m.G1
	fS = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[122]))) = fS
	if fS == 0 {
		d = bu
		e = bt
		goto a
	}
	pq = m.G1
	fT = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[123]))) = fT
	if fT == 0 {
		d = bu
		e = bt
		goto a
	}
	pr = m.G1
	fU = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[124]))) = fU
	if fU == 0 {
		d = bu
		e = bt
		goto a
	}
	ps = m.G1
	fV = m.Env.PyLong_FromLong(m, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[125]))) = fV
	if fV == 0 {
		d = bu
		e = bt
		goto a
	}
	pt = m.Env.PyErr_Occurred(m)
	a = m.M
	if pt != 0 {
		goto e
	}
	pu = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = pu
	fW = 1
	bY = m.Env.PyTuple_Pack(m, fW, c)
	a = m.M
	if bY == 0 {
		goto b5
	}
	fX = m.G1
	fY = Fn9853(m, 0, fX+743616, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[126]))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fZ {
		f1 = fY
		goto b6
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = f0
	if f0 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
b7:
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[126])))
	f1 = pw
b6:
	if f1 != 0 {
		goto H
	}
b5:
	px = m.Env.PyErr_Occurred(m)
	a = m.M
	if px == 0 {
		goto H
	}
	d = fW
	e = 1
	goto a
b2:
	fN = dg + 4
	if fN != 0 {
		ea = ea + fJ
		dg = fN
		goto b1
	}
	goto b3
e:
	oO = 1
	d = oO
	e = oO
	goto a
H:
	py = m.Env.PyErr_Occurred(m)
	a = m.M
	if py != 0 {
		goto e
	}
	ee = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[126])))
	f2 = Fn9853(m, pz, ee+743704, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[127]))) = f2
	if f2 != 0 {
		goto b8
	}
	pA = m.Env.PyErr_Occurred(m)
	a = m.M
	if pA != 0 {
		goto e
	}
b8:
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[128])))
	if pC == 0 {
		goto b9
	}
	ef = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[114])))
	pE = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[129])))
	pF = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[130])))
	pG = m.Env.PyObject_SetAttr(m, pD, pE, pF)
	a = m.M
	if pG < 0 {
		goto e
	}
b9:
	eg = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eg == 0 {
		goto e
	}
	pH = m.G1
	pI = m.Env.PyDict_GetItemString(m, eg, pH+38761)
	a = m.M
	if pI != 0 {
		goto ca
	}
	f3 = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[114])))
	pK = m.Env.PyDict_SetItemString(m, eg, f3+38761, pJ)
	a = m.M
	if pK < 0 {
		goto e
	}
ca:
	pL = Fn9854(m)
	a = m.M
	if pL < 0 {
		goto e
	}
	pM = Fn9855(m)
	a = m.M
	if pM < 0 {
		goto e
	}
	pN = Fn9856(m)
	a = m.M
	if pN < 0 {
		goto e
	}
	pO = Fn9857(m)
	a = m.M
	if pO < 0 {
		goto e
	}
	pP = Fn9858(m)
	a = m.M
	if pP < 0 {
		goto e
	}
	z = 1
	pQ = Fn9859(m)
	a = m.M
	if pQ < 0 {
		S = z
		goto g
	}
	bZ = 0
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[131])))
	bv = Fn9860(m, pS, bZ, bZ, bZ, bZ)
	a = m.M
	if bv == 0 {
		d = 10
		e = z
		goto a
	}
	f4 = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[115])))
	pU = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[131])))
	pV = m.Env.PyDict_SetItem(m, pT, pU, bv)
	a = m.M
	if 0 <= pV {
		goto cb
	}
	u = 10
	v = bv
	w = bZ
d:
	os = u
	ot = v
	ou = w
	ov = 0
cc:
	ow = 0
	dx = os
	dy = ot
	dz = ow
	dA = ou
	dB = ow
	dC = ov
q:
	ox = 0
	dD = dx
	dE = dy
	dF = dz
	dG = dA
	dH = dB
	dI = dC
	dJ = ox
	dK = ox
r:
	E = dD
	B = dE
	F = dF
	G = dG
	H = dH
	I = 0
	J = dI
	K = dJ
	L = dK
f:
	oy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oy {
		goto I
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oz
	if oz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if I == 0 {
		c2 = E
		c3 = F
		c4 = G
		c5 = H
		c6 = J
		bm = K
		bn = L
		goto s
	}
	dL = E
	dM = F
	dN = G
	dO = H
	dP = I
	dQ = J
	dR = K
	dS = L
cd:
	oA = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oA {
		c2 = dL
		c3 = dM
		c4 = dN
		c5 = dO
		c6 = dQ
		bm = dR
		bn = dS
		goto s
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = oB
	if oB != 0 {
		c2 = dL
		c3 = dM
		c4 = dN
		c5 = dO
		c6 = dQ
		bm = dR
		bn = dS
		goto s
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	c2 = dL
	c3 = dM
	c4 = dN
	c5 = dO
	c6 = dQ
	bm = dR
	bn = dS
s:
	if bm == 0 {
		goto t
	}
	oC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oC {
		goto t
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oD
	if oD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
t:
	if bn == 0 {
		goto u
	}
	oE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oE {
		goto u
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = oF
	if oF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
u:
	if c5 == 0 {
		bo = c2
		bp = c3
		bq = c4
		br = c6
		goto v
	}
	k = c2
	l = c3
	n = c4
	o = c5
	p = c6
c:
	oG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < oG {
		bo = k
		bp = l
		bq = n
		br = p
		goto v
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = oH
	if oH != 0 {
		bo = k
		bp = l
		bq = n
		br = p
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bo = k
	bp = l
	bq = n
	br = p
v:
	if bp == 0 {
		goto w
	}
	oI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < oI {
		goto w
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = oJ
	if oJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
w:
	if br == 0 {
		goto x
	}
	oK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < oK {
		goto x
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = oL
	if oL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
x:
	if bq == 0 {
		d = bo
		e = z
		goto a
	}
	oM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < oM {
		d = bo
		e = z
		goto a
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = oN
	if oN != 0 {
		d = bo
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	d = bo
	e = z
	goto a
cb:
	f5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f5 {
		goto J
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f6
	if f6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	b0 = 0
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[132])))
	bw = Fn9860(m, pX, b0, b0, b0, b0)
	a = m.M
	if bw == 0 {
		d = 11
		e = z
		goto a
	}
	f7 = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[115])))
	pZ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[132])))
	p0 = m.Env.PyDict_SetItem(m, pY, pZ, bw)
	a = m.M
	if !(0 <= p0) {
		u = 11
		v = bw
		w = b0
		goto d
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f8 {
		goto K
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f9
	if f9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	b1 = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[133])))
	bx = Fn9860(m, p2, b1, b1, b1, b1)
	a = m.M
	if bx == 0 {
		d = 12
		e = z
		goto a
	}
	ga = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[115])))
	p4 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[133])))
	p5 = m.Env.PyDict_SetItem(m, p3, p4, bx)
	a = m.M
	if !(0 <= p5) {
		u = 12
		v = bx
		w = b1
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gb {
		goto L
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gc
	if gc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
L:
	b2 = 0
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[134])))
	by = Fn9860(m, p7, b2, b2, b2, b2)
	a = m.M
	if by == 0 {
		d = 13
		e = z
		goto a
	}
	gd = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[115])))
	p9 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[134])))
	qa = m.Env.PyDict_SetItem(m, p8, p9, by)
	a = m.M
	if !(0 <= qa) {
		u = 13
		v = by
		w = b2
		goto d
	}
	ge = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ge {
		goto M
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gf
	if gf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
M:
	b3 = 0
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[135])))
	bz = Fn9860(m, qc, b3, b3, b3, b3)
	a = m.M
	if bz == 0 {
		d = 14
		e = z
		goto a
	}
	gg = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[115])))
	qe = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[135])))
	qf = m.Env.PyDict_SetItem(m, qd, qe, bz)
	a = m.M
	if !(0 <= qf) {
		u = 14
		v = bz
		w = b3
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gh {
		goto N
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gi
	if gi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
N:
	b4 = 0
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[136])))
	bA = Fn9860(m, qh, b4, b4, b4, b4)
	a = m.M
	if bA == 0 {
		d = 15
		e = z
		goto a
	}
	gj = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[115])))
	qj = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[136])))
	qk = m.Env.PyDict_SetItem(m, qi, qj, bA)
	a = m.M
	if !(0 <= qk) {
		u = 15
		v = bA
		w = b4
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gk {
		goto O
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gl
	if gl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
O:
	b5 = 0
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[137])))
	bB = Fn9860(m, qm, b5, b5, b5, b5)
	a = m.M
	if bB == 0 {
		d = 16
		e = z
		goto a
	}
	gm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[115])))
	qo = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[137])))
	qp = m.Env.PyDict_SetItem(m, qn, qo, bB)
	a = m.M
	if !(0 <= qp) {
		u = 16
		v = bB
		w = b5
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gn {
		goto P
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gp
	if gp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
P:
	b6 = 0
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[138])))
	bC = Fn9860(m, qr, b6, b6, b6, b6)
	a = m.M
	if bC == 0 {
		d = 17
		e = z
		goto a
	}
	gq = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[115])))
	qt = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[138])))
	qu = m.Env.PyDict_SetItem(m, qs, qt, bC)
	a = m.M
	if !(0 <= qu) {
		u = 17
		v = bC
		w = b6
		goto d
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gr {
		goto Q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gs
	if gs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Q:
	bD = 0
	qv = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[139])))
	bE = Fn9860(m, qw, bD, bD, bD, bD)
	a = m.M
	if bE == 0 {
		d = 18
		e = z
		goto a
	}
	gt = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[115])))
	qy = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[139])))
	qz = m.Env.PyDict_SetItem(m, qx, qy, bE)
	a = m.M
	if !(0 <= qz) {
		u = 18
		v = bE
		w = bD
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gu {
		goto R
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gv
	if gv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
R:
	dh = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qA
	qB = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[142])))
	qD = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[143])))
	O = Fn9860(m, qC, c+48, 2, qD, 1)
	a = m.M
	if O == 0 {
		d = 20
		e = 1
		goto a
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[141])))
	di = 20
	gy = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[140])))
	bF = Fn9861(m, O, gy)
	a = m.M
	if bF == 0 {
		u = di
		v = O
		w = bD
		goto d
	}
	gz = 0
	qE = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[115])))
	qG = m.Env.PyDict_SetItem(m, qF, gy, bF)
	a = m.M
	if qG < gz {
		bS = di
		bT = O
		bU = gz
		bV = bF
		goto m
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gA {
		goto S
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gB
	if gB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
S:
	bG = Fn9861(m, O, gx)
	a = m.M
	if bG == 0 {
		oj = di
		ok = O
		goto T
	}
	gC = 0
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[115])))
	qJ = m.Env.PyDict_SetItem(m, qI, gx, bG)
	a = m.M
	if qJ < gC {
		of = di
		og = O
		oh = bG
		oi = gC
		goto U
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gD {
		goto V
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gE
	if gE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
V:
	gF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gF {
		goto W
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gG
	if gG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	eh = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[145])))
	gH = 1
	qM = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[146])))
	aU = Fn9860(m, qL, c+48, gH, qM, gH)
	a = m.M
	if aU != 0 {
		goto ce
	}
	d = 21
	e = 1
	goto a
i:
	or = 0
	E = aM
	B = aN
	F = aO
	G = aP
	H = aQ
	I = aR
	J = aS
	K = or
	L = or
	goto f
X:
	oq = 0
	aM = ol
	aN = om
	aO = oq
	aP = on
	aQ = oq
	aR = oo
	aS = op
	goto i
m:
	ol = bS
	om = bT
	on = bU
	oo = bV
	op = 0
	goto X
T:
	u = oj
	v = ok
	w = 0
	goto d
U:
	ol = of
	om = og
	on = 0
	oo = oh
	op = oi
	goto X
ce:
	gI = 21
	qN = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[144])))
	bH = Fn9861(m, aU, gJ)
	a = m.M
	if bH == 0 {
		oj = gI
		ok = aU
		goto T
	}
	gK = 0
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[115])))
	qQ = m.Env.PyDict_SetItem(m, qP, gJ, bH)
	a = m.M
	if qQ < gK {
		of = gI
		og = aU
		oh = bH
		oi = gK
		goto U
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gL {
		goto Y
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gM
	if gM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
Y:
	gN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gN {
		goto Z
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gO
	if gO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Z:
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qS
	bI = Fn9862(m, c+48, 1)
	a = m.M
	if bI == 0 {
		d = 23
		e = 1
		goto a
	}
	gP = 0
	gQ = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[115])))
	qU = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[148])))
	qV = m.Env.PyDict_SetItem(m, qT, qU, bI)
	a = m.M
	if !(gP <= qV) {
		u = 23
		v = bI
		w = gP
		goto d
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gR {
		goto aa
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gS
	if gS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aa:
	gT = 0
	b7 = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[149])))
	qX = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[150])))
	qY = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[115])))
	qZ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[151])))
	aV = Fn9863(m, b7+742896, gT, qW, qX, qY, qZ)
	a = m.M
	if aV == 0 {
		d = 26
		e = 1
		goto a
	}
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	gU = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[115])))
	q2 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[149])))
	q3 = m.Env.PyDict_SetItem(m, q1, q2, aV)
	a = m.M
	if !(0 <= q3) {
		u = 26
		v = aV
		w = gT
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gV {
		goto ab
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gW
	if gW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ab:
	gX = 0
	b8 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[152])))
	q5 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[150])))
	q6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[115])))
	q7 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[153])))
	aW = Fn9863(m, b8+742912, gX, q4, q5, q6, q7)
	a = m.M
	if aW == 0 {
		d = 45
		e = 1
		goto a
	}
	q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	gY = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[115])))
	ra = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[152])))
	rb = m.Env.PyDict_SetItem(m, q9, ra, aW)
	a = m.M
	if !(0 <= rb) {
		u = 45
		v = aW
		w = gX
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gZ {
		goto ac
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = g0
	if g0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ac:
	rc = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[154])))
	rd = m.G9
	re = *(*int32)(unsafe.Add(a, uint32(rd)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if g2 == 0 {
		goto cf
	}
	rf = m.G9
	rg = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, rf, g1)
	a = m.M
	aX = rg
cg:
	if aX != 0 {
		goto ch
	}
	d = 72
	e = 1
	goto a
cf:
	rh = m.G9
	ri = m.Env.PyObject_GetAttr(m, rh, g1)
	a = m.M
	aX = ri
	goto cg
ch:
	g3 = 0
	g4 = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[115])))
	rk = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[155])))
	rl = m.Env.PyDict_SetItem(m, rj, rk, aX)
	a = m.M
	if !(g3 <= rl) {
		u = 72
		v = aX
		w = g3
		goto d
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < g5 {
		goto ad
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = g6
	if g6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ad:
	g7 = 0
	b9 = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[156])))
	rn = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[150])))
	ro = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[115])))
	rp = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[157])))
	aY = Fn9863(m, b9+742928, g7, rm, rn, ro, rp)
	a = m.M
	if aY == 0 {
		d = 76
		e = 1
		goto a
	}
	rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	g8 = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[115])))
	rs = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[156])))
	rt = m.Env.PyDict_SetItem(m, rr, rs, aY)
	a = m.M
	if !(0 <= rt) {
		u = 76
		v = aY
		w = g7
		goto d
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g9 {
		goto ae
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ha
	if ha != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ae:
	ei = 0
	dj = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[118])))
	hb = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[158])))
	rv = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[150])))
	rw = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[159])))
	r = Fn9864(m, ei, ru, hb, hb, rv, rw)
	a = m.M
	if r == 0 {
		d = 84
		e = 1
		goto a
	}
	A = m.Env.PyList_New(m, int32(0))
	a = m.M
	if A == 0 {
		u = 84
		v = r
		w = ei
		goto d
	}
	dk = 89
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[141])))
	bJ = Fn9865(m, ry)
	a = m.M
	if bJ == 0 {
		bS = dk
		bT = r
		bU = ei
		bV = A
		goto m
	}
	hc = 0
	ca = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[160])))
	rA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[150])))
	rB = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[115])))
	rC = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[161])))
	aZ = Fn9863(m, ca+742944, hc, rz, rA, rB, rC)
	a = m.M
	if aZ != 0 {
		goto ci
	}
	ct = dk
	cu = r
	cv = hc
	cw = bJ
	cx = A
	cy = 0
n:
	aM = ct
	aN = cu
	aO = 0
	aP = cv
	aQ = cw
	aR = cx
	aS = cy
	goto i
y:
	dw = 0
	E = e8
	B = r
	F = dw
	G = dw
	H = dw
	I = A
	J = e9
	K = fa
	L = dw
	goto f
o:
	E = ds
	B = D
	F = dt
	G = du
	H = j
	I = P
	J = dv
	K = U
	L = 0
	goto f
af:
	ds = oc
	dt = 0
	du = od
	dv = oe
	goto o
k:
	oc = bk
	od = 0
	oe = bl
	goto af
j:
	ds = aJ
	dt = aK
	du = 0
	dv = aL
	goto o
ag:
	oc = oa
	od = ob
	oe = 0
	goto af
ah:
	n9 = 0
	E = ck
	B = D
	F = n9
	G = n9
	H = j
	I = P
	J = Q
	K = U
	L = iQ
	goto f
p:
	n8 = 0
	E = dp
	B = s
	F = dq
	G = n8
	H = q
	I = t
	J = i
	K = dr
	L = n8
	goto f
ai:
	n7 = 0
	E = n4
	B = s
	F = n5
	G = n7
	H = q
	I = t
	J = i
	K = n7
	L = n6
	goto f
cj:
	uM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	Fn9868(m, t, al)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kh {
		goto aj
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ki
	if ki != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	kj = 0
	kk = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[115])))
	uO = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[162])))
	uP = m.Env.PyDict_SetItem(m, uN, uO, al)
	a = m.M
	if kj <= uP {
		goto ck
	}
	kl = 0
	dD = co
	dE = s
	dF = kj
	dG = kl
	dH = q
	dI = i
	dJ = al
	dK = kl
	goto r
ci:
	rD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	rE = m.Env.PyList_Append(m, A, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	a0 = Fn9866(m, bJ, c+52, -2147483647)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hd {
		goto ak
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = he
	if he != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ak:
	hf = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hf {
		goto al
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hg
	if hg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
al:
	if a0 == 0 {
		bS = dk
		bT = r
		bU = 0
		bV = A
		goto m
	}
	rF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rG = m.G9
	rH = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[163])))
	if rF != rG {
		goto cl
	}
	rI = m.Env.PyDict_SetItem(m, r, hh, a0)
	a = m.M
	hi = rI
cm:
	hj = 0
	if hi < hj {
		e8 = dk
		e9 = hj
		fa = a0
		goto y
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hk {
		goto am
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hl
	if hl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
am:
	ej = 0
	hm = 93
	cb = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[164])))
	rL = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[150])))
	rM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[115])))
	rN = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[165])))
	Z = Fn9863(m, cb+742960, ej, rK, rL, rM, rN)
	a = m.M
	if Z == ej {
		bS = hm
		bT = r
		bU = ej
		bV = A
		goto m
	}
	rO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	rP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rQ = m.G9
	rR = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[166])))
	if rP != rQ {
		goto cn
	}
	rS = m.Env.PyDict_SetItem(m, r, hn, Z)
	a = m.M
	ho = rS
co:
	hp = 0
	if ho < hp {
		e8 = hm
		e9 = hp
		fa = Z
		goto y
	}
	hq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hq {
		goto an
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hr
	if hr != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	ek = 0
	hs = 96
	cc = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[167])))
	rV = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[150])))
	rW = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[115])))
	rX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[168])))
	T = Fn9863(m, cc+742976, ek, rU, rV, rW, rX)
	a = m.M
	if T == ek {
		bS = hs
		bT = r
		bU = ek
		bV = A
		goto m
	}
	rY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	rZ = m.Env.PyList_Append(m, A, T)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	r1 = m.G9
	r2 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[169])))
	if r0 != r1 {
		goto cp
	}
	r3 = m.Env.PyDict_SetItem(m, r, ht, T)
	a = m.M
	hu = r3
cq:
	hv = 0
	if hu < hv {
		e8 = hs
		e9 = hv
		fa = T
		goto y
	}
	hw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hw {
		goto ao
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hx
	if hx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ao:
	hy = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[118])))
	r6 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[158])))
	r7 = m.G8
	aa = Fn9867(m, r7, r6, r5, r)
	a = m.M
	if aa != 0 {
		goto cr
	}
	bS = 84
	bT = r
	bU = 0
	bV = A
	goto m
cl:
	rJ = m.Env.PyObject_SetItem(m, r, hh, a0)
	a = m.M
	hi = rJ
	goto cm
cn:
	rT = m.Env.PyObject_SetItem(m, r, hn, Z)
	a = m.M
	ho = rT
	goto co
cp:
	r4 = m.Env.PyObject_SetItem(m, r, ht, T)
	a = m.M
	hu = r4
	goto cq
cr:
	r8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	Fn9868(m, A, aa)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hz {
		goto ap
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hA
	if hA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	hB = 0
	hC = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[115])))
	sa = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[158])))
	sb = m.Env.PyDict_SetItem(m, r9, sa, aa)
	a = m.M
	if hB <= sb {
		goto cs
	}
	hJ = 84
	hK = r
	hL = 0
	hM = hB
	hN = aa
ct:
	em = 0
	dD = hJ
	dE = hK
	dF = em
	dG = hL
	dH = em
	dI = hM
	dJ = hN
	dK = em
	goto r
cu:
	hO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hO {
		goto aq
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hP
	if hP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ab
	y = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if y != 0 {
		goto cv
	}
	cd = 0
	E = el
	B = ab
	F = cd
	G = dl
	H = cd
	I = a1
	J = cd
	K = cd
	L = cd
	goto f
cs:
	hD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hD {
		goto ar
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hE
	if hE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	hF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hF {
		goto as
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hG
	if hG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[158])))
	ab = Fn9865(m, sd)
	a = m.M
	if ab == 0 {
		d = 101
		e = 1
		goto a
	}
	dl = 0
	el = 101
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[139])))
	ac = Fn9865(m, sf)
	a = m.M
	if ac == dl {
		u = el
		v = ab
		w = dl
		goto d
	}
	sg = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[170])))
	sh = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(sh)+72))
	if hI == 0 {
		goto cw
	}
	si = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, ac, hH)
	a = m.M
	a1 = si
cx:
	if a1 != 0 {
		goto cu
	}
	hJ = el
	hK = ab
	hL = dl
	hM = 0
	hN = ac
	goto ct
cw:
	sj = m.Env.PyObject_GetAttr(m, ac, hH)
	a = m.M
	a1 = sj
	goto cx
cv:
	hQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hQ {
		goto at
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hR
	if hR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	hS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hS {
		goto au
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hT
	if hT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
au:
	hU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hU {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hU + 1
cy:
	D = Fn9869(m, y)
	a = m.M
	if D != 0 {
		goto cz
	}
	hV = 0
	jp = 101
	jq = hV
	jr = y
	js = y
	jt = hV
cA:
	ex = 0
	dL = jp
	dM = ex
	dN = ex
	dO = jq
	dP = jr
	dQ = ex
	dR = js
	dS = jt
	goto cd
cB:
	co = 176
	ey = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[162])))
	tO = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[150])))
	tP = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[171])))
	i = Fn9864(m, s, q, ju, ju, tO, tP)
	a = m.M
	if i != 0 {
		goto cC
	}
	jv = 0
	ct = co
	cu = s
	cv = jv
	cw = q
	cx = x
	cy = jv
	goto n
cz:
	hW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hW {
		goto av
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hX
	if hX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	hY = 0
	P = Fn9870(m, D)
	a = m.M
	if P == 0 {
		dm = 0
		dD = 101
		dE = D
		dF = dm
		dG = hY
		dH = dm
		dI = dm
		dJ = y
		dK = dm
		goto r
	}
	en = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[172])))
	sk = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[150])))
	sl = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[173])))
	j = Fn9864(m, P, D, hZ, hZ, sk, sl)
	a = m.M
	if j != 0 {
		goto cD
	}
	eo = 0
	h2 = 101
	h3 = eo
	h4 = hY
	h5 = eo
	h6 = eo
cE:
	E = h2
	B = D
	F = h3
	G = h4
	H = h5
	I = P
	J = h6
	K = y
	L = 0
	goto f
aw:
	h7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h7 {
		goto ax
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h8
	if h8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	ep = 0
	U = m.Env.PyList_New(m, ep)
	a = m.M
	if U != 0 {
		goto cF
	}
	h9 = 0
	i4 = 101
	i5 = h9
	i6 = h9
	i7 = ep
cG:
	i8 = 0
	E = i4
	B = D
	F = i5
	G = i6
	H = j
	I = P
	J = i7
	K = i8
	L = i8
	goto f
cD:
	if D == y {
		goto aw
	}
	h0 = 0
	sm = m.G1
	sn = m.Env.PyDict_SetItemString(m, j, sm+71720, y)
	a = m.M
	if h0 <= sn {
		goto aw
	}
	h1 = 0
	h2 = 101
	h3 = h1
	h4 = h1
	h5 = j
	h6 = h0
	goto cE
cH:
	i9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i9 {
		goto ay
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ja
	if ja != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	jb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jb {
		goto az
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jc
	if jc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
az:
	jd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jd {
		goto aA
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = je
	if je != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	jf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jf {
		goto aB
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jg
	if jg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[172])))
	bL = Fn9865(m, tN)
	a = m.M
	if bL != 0 {
		goto cI
	}
	d = 176
	e = 1
	goto a
cF:
	eq = 112
	ce = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[174])))
	sp = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[150])))
	sq = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[115])))
	sr = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[175])))
	bK = Fn9863(m, ce+742992, 1, so, sp, sq, sr)
	a = m.M
	if bK == 0 {
		bk = eq
		bl = ep
		goto k
	}
	ss = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bK
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ia
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[176])))
	a2 = Fn9866(m, su, c+52, -2147483647)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ib {
		goto aC
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ic
	if ic != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aC:
	if a2 == 0 {
		bk = eq
		bl = ia
		goto k
	}
	sv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sw = m.G9
	sx = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[177])))
	if sv != sw {
		goto cJ
	}
	sy = m.Env.PyDict_SetItem(m, j, id, a2)
	a = m.M
	ie = sy
cK:
	ig = 0
	if ie < ig {
		aJ = eq
		aK = a2
		aL = ig
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ih {
		goto aD
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ii
	if ii != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aD:
	er = 0
	ij = 118
	cf = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[178])))
	sB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[150])))
	sC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[115])))
	sD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[179])))
	V = Fn9863(m, cf+743008, er, sA, sB, sC, sD)
	a = m.M
	if V == er {
		bk = ij
		bl = er
		goto k
	}
	sE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	sF = m.Env.PyList_Append(m, U, V)
	a = m.M
	sG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sH = m.G9
	sI = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[180])))
	if sG != sH {
		goto cL
	}
	sJ = m.Env.PyDict_SetItem(m, j, ik, V)
	a = m.M
	il = sJ
cM:
	im = 0
	if il < im {
		aJ = ij
		aK = V
		aL = im
		goto j
	}
	in = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < in {
		goto aE
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = io
	if io != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aE:
	es = 0
	ip = 122
	cg = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[181])))
	sM = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[150])))
	sN = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[115])))
	sO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[182])))
	ad = Fn9863(m, cg+743024, es, sL, sM, sN, sO)
	a = m.M
	if ad == es {
		bk = ip
		bl = es
		goto k
	}
	sP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	sQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sR = m.G9
	sS = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[183])))
	if sQ != sR {
		goto cN
	}
	sT = m.Env.PyDict_SetItem(m, j, iq, ad)
	a = m.M
	ir = sT
cO:
	is = 0
	if ir < is {
		aJ = ip
		aK = ad
		aL = is
		goto j
	}
	it = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < it {
		goto aF
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iu
	if iu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aF:
	et = 0
	iv = 125
	ch = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[184])))
	sW = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[150])))
	sX = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[115])))
	sY = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[185])))
	ae = Fn9863(m, ch+743040, et, sV, sW, sX, sY)
	a = m.M
	if ae == et {
		bk = iv
		bl = et
		goto k
	}
	sZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	s0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s1 = m.G9
	s2 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[186])))
	if s0 != s1 {
		goto cP
	}
	s3 = m.Env.PyDict_SetItem(m, j, iw, ae)
	a = m.M
	ix = s3
cQ:
	iy = 0
	if ix < iy {
		aJ = iv
		aK = ae
		aL = iy
		goto j
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iz {
		goto aG
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iA
	if iA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aG:
	eu = 0
	iB = 135
	ci = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[187])))
	s6 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[150])))
	s7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[115])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[188])))
	W = Fn9863(m, ci+743056, eu, s5, s6, s7, s8)
	a = m.M
	if W == eu {
		bk = iB
		bl = eu
		goto k
	}
	s9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	ta = m.Env.PyList_Append(m, U, W)
	a = m.M
	tb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tc = m.G9
	td = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[189])))
	if tb != tc {
		goto cR
	}
	te = m.Env.PyDict_SetItem(m, j, iC, W)
	a = m.M
	iD = te
cS:
	iE = 0
	if iD < iE {
		aJ = iB
		aK = W
		aL = iE
		goto j
	}
	iF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iF {
		goto aH
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iG
	if iG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aH:
	ev = 0
	ew = 146
	cj = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[190])))
	th = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[150])))
	ti = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[115])))
	tj = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[191])))
	a3 = Fn9863(m, cj+743072, 2, tg, th, ti, tj)
	a = m.M
	if a3 == ev {
		bk = ew
		bl = ev
		goto k
	}
	tk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	a4 = Fn9871(m, a3)
	a = m.M
	if a4 == 0 {
		aJ = ew
		aK = a3
		aL = ev
		goto j
	}
	iH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iH {
		goto aI
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iI
	if iI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aI:
	tl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tm = m.G9
	tn = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[192])))
	if tl != tm {
		goto cT
	}
	to = m.Env.PyDict_SetItem(m, j, iJ, a4)
	a = m.M
	iK = to
cU:
	iL = 0
	if iL <= iK {
		goto cV
	}
	ds = ew
	dt = iL
	du = 0
	dv = a4
	goto o
cJ:
	sz = m.Env.PyObject_SetItem(m, j, id, a2)
	a = m.M
	ie = sz
	goto cK
cL:
	sK = m.Env.PyObject_SetItem(m, j, ik, V)
	a = m.M
	il = sK
	goto cM
cN:
	sU = m.Env.PyObject_SetItem(m, j, iq, ad)
	a = m.M
	ir = sU
	goto cO
cP:
	s4 = m.Env.PyObject_SetItem(m, j, iw, ae)
	a = m.M
	ix = s4
	goto cQ
cR:
	tf = m.Env.PyObject_SetItem(m, j, iC, W)
	a = m.M
	iD = tf
	goto cS
cT:
	tp = m.Env.PyObject_SetItem(m, j, iJ, a4)
	a = m.M
	iK = tp
	goto cU
cV:
	iM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iM {
		goto aJ
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iN
	if iN != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aJ:
	ck = 165
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		oa = ck
		ob = 0
		goto ag
	}
	iO = 0
	iP = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[193])))
	tr = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[194])))
	ts = m.Env.PyDict_SetItem(m, Q, tq, tr)
	a = m.M
	if ts < iO {
		aJ = ck
		aK = iO
		aL = Q
		goto j
	}
	iQ = 0
	iR = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[195])))
	tu = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[194])))
	tv = m.Env.PyDict_SetItem(m, Q, tt, tu)
	a = m.M
	if tv < iQ {
		goto ah
	}
	cl = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[196])))
	tx = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[150])))
	ty = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[115])))
	tz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[197])))
	af = Fn9863(m, cl+743088, 2, tw, tx, ty, tz)
	a = m.M
	if af == 0 {
		goto ah
	}
	tA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = Q
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cm {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm + 1
	if cm == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	a5 = Fn9871(m, af)
	a = m.M
	if a5 == 0 {
		iS = 0
		ds = ck
		dt = af
		du = iS
		dv = iS
		goto o
	}
	iT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iT {
		goto aK
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iU
	if iU != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aK:
	tB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tC = m.G9
	tD = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[198])))
	if tB != tC {
		goto cW
	}
	tE = m.Env.PyDict_SetItem(m, j, iV, a5)
	a = m.M
	iW = tE
cX:
	iX = 0
	if iW < iX {
		aJ = ck
		aK = iX
		aL = a5
		goto j
	}
	iY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iY {
		goto aL
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iZ
	if iZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aL:
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[172])))
	ag = Fn9867(m, P, tH, D, j)
	a = m.M
	if ag != 0 {
		goto cY
	}
	oa = 101
	ob = 0
	goto ag
cW:
	tF = m.Env.PyObject_SetItem(m, j, iV, a5)
	a = m.M
	iW = tF
	goto cX
cY:
	tI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	Fn9868(m, U, ag)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i0 {
		goto aM
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i1
	if i1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	i2 = 0
	i3 = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[115])))
	tK = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[172])))
	tL = m.Env.PyDict_SetItem(m, tJ, tK, ag)
	a = m.M
	if i2 <= tL {
		goto cH
	}
	i4 = 101
	i5 = i2
	i6 = 0
	i7 = ag
	goto cG
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bL
	jh = 0
	ji = 176
	x = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if x == 0 {
		os = ji
		ot = bL
		ou = 0
		ov = jh
		goto cc
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jj {
		goto aN
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jk
	if jk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aN:
	jl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jl {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jl + 1
cZ:
	q = Fn9869(m, x)
	a = m.M
	if q == 0 {
		cn = 0
		E = ji
		B = x
		F = cn
		G = cn
		H = cn
		I = x
		J = jh
		K = cn
		L = cn
		goto f
	}
	jm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jm {
		goto aO
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jn
	if jn != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	s = Fn9870(m, q)
	a = m.M
	if s != 0 {
		goto cB
	}
	jo = 0
	jp = 176
	jq = q
	jr = x
	js = jo
	jt = jo
	goto cA
cC:
	if q == x {
		goto c0
	}
	jw = 0
	tQ = m.G1
	tR = m.Env.PyDict_SetItemString(m, i, tQ+71720, x)
	a = m.M
	if !(jw <= tR) {
		aM = co
		aN = s
		aO = jw
		aP = 0
		aQ = q
		aR = x
		aS = i
		goto i
	}
c0:
	jx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jx {
		goto aP
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jy
	if jy != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aP:
	jz = 0
	t = m.Env.PyList_New(m, jz)
	a = m.M
	if t == 0 {
		dx = co
		dy = s
		dz = jz
		dA = 0
		dB = q
		dC = i
		goto q
	}
	jA = 0
	cp = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[199])))
	tT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[150])))
	tU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[115])))
	tV = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[200])))
	ah = Fn9863(m, cp+743104, jA, tS, tT, tU, tV)
	a = m.M
	if ah == 0 {
		aM = 182
		aN = s
		aO = jA
		aP = 0
		aQ = q
		aR = t
		aS = i
		goto i
	}
	tW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	tY = m.G9
	tZ = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[180])))
	if tX != tY {
		goto c1
	}
	t0 = m.Env.PyDict_SetItem(m, i, jB, ah)
	a = m.M
	jC = t0
c2:
	jD = 0
	if jD <= jC {
		goto c3
	}
	dp = 182
	dq = jD
	dr = ah
	goto p
c1:
	t1 = m.Env.PyObject_SetItem(m, i, jB, ah)
	a = m.M
	jC = t1
	goto c2
c3:
	jE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jE {
		goto aQ
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jF
	if jF != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aQ:
	jG = 0
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[131])))
	ai = Fn9865(m, t3)
	a = m.M
	if ai == 0 {
		aM = 185
		aN = s
		aO = jG
		aP = 0
		aQ = q
		aR = t
		aS = i
		goto i
	}
	t4 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[201])))
	t5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(t5)+72))
	if jI == 0 {
		goto c4
	}
	t6 = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, ai, jH)
	a = m.M
	a6 = t6
c5:
	if a6 != 0 {
		goto c6
	}
	n4 = 185
	n5 = jG
	n6 = ai
	goto ai
c4:
	t7 = m.Env.PyObject_GetAttr(m, ai, jH)
	a = m.M
	a6 = t7
	goto c5
c6:
	jJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jJ {
		goto aR
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jK
	if jK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aR:
	jL = 0
	cq = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[202])))
	t9 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[150])))
	ua = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[115])))
	ub = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[203])))
	a7 = Fn9863(m, cq+743120, jL, t8, t9, ua, ub)
	a = m.M
	if a7 == 0 {
		aM = 185
		aN = s
		aO = jL
		aP = a6
		aQ = q
		aR = t
		aS = i
		goto i
	}
	uc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	ud = m.Env.PyList_Append(m, t, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	a8 = Fn9866(m, a6, c+52, -2147483647)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jM {
		goto aS
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jN
	if jN != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aS:
	jO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jO {
		goto aT
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jP
	if jP != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aT:
	if a8 == 0 {
		ct = 185
		cu = s
		cv = 0
		cw = q
		cx = t
		cy = i
		goto n
	}
	ue = *(*int32)(unsafe.Add(a, uint32(i)+4))
	uf = m.G9
	ug = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[204])))
	if ue != uf {
		goto c7
	}
	uh = m.Env.PyDict_SetItem(m, i, jQ, a8)
	a = m.M
	jR = uh
c8:
	jS = 0
	if jS <= jR {
		goto c9
	}
	dp = 185
	dq = jS
	dr = a8
	goto p
c7:
	ui = m.Env.PyObject_SetItem(m, i, jQ, a8)
	a = m.M
	jR = ui
	goto c8
c9:
	jT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jT {
		goto aU
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jU
	if jU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aU:
	jV = 0
	cr = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[205])))
	uk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[150])))
	ul = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[115])))
	um = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[206])))
	aj = Fn9863(m, cr+743136, jV, uj, uk, ul, um)
	a = m.M
	if aj == 0 {
		aM = 189
		aN = s
		aO = jV
		aP = 0
		aQ = q
		aR = t
		aS = i
		goto i
	}
	un = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	up = m.G9
	uq = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[183])))
	if uo != up {
		goto da
	}
	ur = m.Env.PyDict_SetItem(m, i, jW, aj)
	a = m.M
	jX = ur
db:
	jY = 0
	if jY <= jX {
		goto dc
	}
	dp = 189
	dq = jY
	dr = aj
	goto p
da:
	us = m.Env.PyObject_SetItem(m, i, jW, aj)
	a = m.M
	jX = us
	goto db
dc:
	jZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jZ {
		goto aV
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = j0
	if j0 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aV:
	j1 = 0
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[131])))
	ak = Fn9865(m, uu)
	a = m.M
	if ak == 0 {
		aM = 192
		aN = s
		aO = j1
		aP = 0
		aQ = q
		aR = t
		aS = i
		goto i
	}
	uv = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[201])))
	uw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(uw)+72))
	if j3 == 0 {
		goto dd
	}
	ux = m.T0[j3].(func(*base.Module, int32, int32) int32)(m, ak, j2)
	a = m.M
	a9 = ux
de:
	if a9 != 0 {
		goto df
	}
	n4 = 192
	n5 = j1
	n6 = ak
	goto ai
dd:
	uy = m.Env.PyObject_GetAttr(m, ak, j2)
	a = m.M
	a9 = uy
	goto de
df:
	j4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < j4 {
		goto aW
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j5
	if j5 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aW:
	j6 = 0
	cs = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[207])))
	uA = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[150])))
	uB = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[115])))
	uC = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[208])))
	ba = Fn9863(m, cs+743152, j6, uz, uA, uB, uC)
	a = m.M
	if ba == 0 {
		j7 = 0
		E = 192
		B = s
		F = a9
		G = j7
		H = q
		I = t
		J = i
		K = j7
		L = j6
		goto f
	}
	uD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	uE = m.Env.PyList_Append(m, t, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	bb = Fn9866(m, a9, c+52, -2147483647)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < j8 {
		goto aX
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = j9
	if j9 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aX:
	ka = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ka {
		goto aY
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kb
	if kb != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aY:
	if bb == 0 {
		ct = 192
		cu = s
		cv = 0
		cw = q
		cx = t
		cy = i
		goto n
	}
	uF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	uG = m.G9
	uH = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[209])))
	if uF != uG {
		goto dg
	}
	uI = m.Env.PyDict_SetItem(m, i, kc, bb)
	a = m.M
	kd = uI
dh:
	ke = 0
	if ke <= kd {
		goto di
	}
	dp = 192
	dq = ke
	dr = bb
	goto p
dg:
	uJ = m.Env.PyObject_SetItem(m, i, kc, bb)
	a = m.M
	kd = uJ
	goto dh
di:
	kf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kf {
		goto aZ
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kg
	if kg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aZ:
	uK = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[162])))
	al = Fn9867(m, s, uL, q, i)
	a = m.M
	if al != 0 {
		goto cj
	}
	ct = co
	cu = s
	cv = 0
	cw = q
	cx = t
	cy = i
	goto n
ck:
	km = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < km {
		goto a0
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kn
	if kn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a0:
	ko = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ko {
		goto a1
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kp
	if kp != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	kq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kq {
		goto a2
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kr
	if kr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a2:
	ks = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ks {
		goto a3
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kt
	if kt != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a3:
	cz = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[210])))
	uR = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[150])))
	uS = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[115])))
	uT = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[211])))
	am = Fn9863(m, cz+743168, 0, uQ, uR, uS, uT)
	a = m.M
	if am == 0 {
		d = 197
		e = 1
		goto a
	}
	uU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	uV = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = ez
	ku = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ku {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = ku + 1
dj:
	kv = 0
	kw = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[115])))
	uX = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[210])))
	uY = m.Env.PyDict_SetItem(m, uW, uX, am)
	a = m.M
	if kv <= uY {
		goto dk
	}
	aG = 197
	aH = kv
	aI = am
l:
	n3 = 0
	k = aG
	l = n3
	n = aH
	o = aI
	p = n3
	goto c
dk:
	kx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kx {
		goto a4
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ky
	if ky != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a4:
	dn = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[118])))
	kz = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[147])))
	u0 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[150])))
	u1 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[213])))
	b = Fn9864(m, 0, uZ, kz, kz, u0, u1)
	a = m.M
	if b == 0 {
		d = 207
		e = 1
		goto a
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u3 = m.G9
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[214])))
	kC = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[215])))
	if u2 != u3 {
		goto dl
	}
	u4 = m.Env.PyDict_SetItem(m, b, kC, kB)
	a = m.M
	kD = u4
dm:
	kE = 0
	if kE <= kD {
		goto dn
	}
	aG = 310
	aH = kE
	aI = b
	goto l
dl:
	u5 = m.Env.PyObject_SetItem(m, b, kC, kB)
	a = m.M
	kD = u5
	goto dm
dn:
	kF = 0
	cA = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[216])))
	u7 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[150])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[115])))
	u9 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[217])))
	X = Fn9863(m, cA+743184, kF, u6, u7, u8, u9)
	a = m.M
	if X == 0 {
		aG = 312
		aH = kF
		aI = b
		goto l
	}
	va = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	vb = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = eA
	kG = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < kG {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = kG + 1
do:
	vc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vd = m.G9
	ve = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[163])))
	if vc != vd {
		goto dp
	}
	vf = m.Env.PyDict_SetItem(m, b, kH, X)
	a = m.M
	kI = vf
dq:
	kJ = 0
	if kJ <= kI {
		goto dr
	}
	e5 = 312
	e6 = X
	e7 = kJ
a5:
	nZ = e5
	n0 = e6
	n1 = e7
	n2 = 0
ds:
	dx = nZ
	dy = n0
	dz = 0
	dA = n1
	dB = b
	dC = n2
	goto q
dp:
	vg = m.Env.PyObject_SetItem(m, b, kH, X)
	a = m.M
	kI = vg
	goto dq
dr:
	kK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kK {
		goto a6
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kL
	if kL != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a6:
	kM = 0
	cB = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[219])))
	vi = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[150])))
	vj = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[115])))
	vk = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[220])))
	an = Fn9863(m, cB+743200, kM, vh, vi, vj, vk)
	a = m.M
	if an == 0 {
		aG = 325
		aH = kM
		aI = b
		goto l
	}
	vl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	vm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vn = m.G9
	vo = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[221])))
	if vm != vn {
		goto dt
	}
	vp = m.Env.PyDict_SetItem(m, b, kN, an)
	a = m.M
	kO = vp
du:
	kP = 0
	if kP <= kO {
		goto dv
	}
	e5 = 325
	e6 = an
	e7 = kP
	goto a5
dt:
	vq = m.Env.PyObject_SetItem(m, b, kN, an)
	a = m.M
	kO = vq
	goto du
dv:
	kQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kQ {
		goto a7
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kR
	if kR != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a7:
	kS = 0
	cC = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[222])))
	vs = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[150])))
	vt = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[115])))
	vu = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[223])))
	ao = Fn9863(m, cC+743216, kS, vr, vs, vt, vu)
	a = m.M
	if ao == 0 {
		aG = 334
		aH = kS
		aI = b
		goto l
	}
	vv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	vw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vx = m.G9
	vy = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[224])))
	if vw != vx {
		goto dw
	}
	vz = m.Env.PyDict_SetItem(m, b, kT, ao)
	a = m.M
	kU = vz
dx:
	kV = 0
	if kV <= kU {
		goto dy
	}
	e5 = 334
	e6 = ao
	e7 = kV
	goto a5
dw:
	vA = m.Env.PyObject_SetItem(m, b, kT, ao)
	a = m.M
	kU = vA
	goto dx
dy:
	kW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kW {
		goto a8
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kX
	if kX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a8:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		aG = 337
		aH = 0
		aI = b
		goto l
	}
	kY = 0
	kZ = 337
	vB = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[225])))
	vD = m.G5
	vE = m.Env.PyDict_SetItem(m, Y, vC, vD)
	a = m.M
	if !(kY <= vE) {
		nZ = kZ
		n0 = Y
		n1 = 0
		n2 = kY
		goto ds
	}
	k0 = 0
	cD = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[226])))
	vG = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[150])))
	vH = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[115])))
	vI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[227])))
	R = Fn9863(m, cD+743232, k0, vF, vG, vH, vI)
	a = m.M
	if R == 0 {
		k1 = 0
		dx = kZ
		dy = Y
		dz = k0
		dA = k1
		dB = b
		dC = k1
		goto q
	}
	vJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	vK = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = eB
	k2 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < k2 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = k2 + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = Y
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE + 1
	if cE == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	vL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vM = m.G9
	vN = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[229])))
	if vL != vM {
		goto dA
	}
	vO = m.Env.PyDict_SetItem(m, b, k3, R)
	a = m.M
	k4 = vO
dB:
	k5 = 0
	if k5 <= k4 {
		goto dC
	}
	k = 337
	l = 0
	n = k5
	o = b
	p = R
	goto c
dA:
	vP = m.Env.PyObject_SetItem(m, b, k3, R)
	a = m.M
	k4 = vP
	goto dB
dC:
	k6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < k6 {
		goto a9
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = k7
	if k7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a9:
	eC = 0
	k8 = 357
	cF = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[230])))
	vR = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[150])))
	vS = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[115])))
	vT = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[231])))
	ap = Fn9863(m, cF+743248, eC, vQ, vR, vS, vT)
	a = m.M
	if ap == eC {
		f = k8
		g = b
		h = eC
		goto b
	}
	vU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	vV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vW = m.G9
	vX = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[232])))
	if vV != vW {
		goto dD
	}
	vY = m.Env.PyDict_SetItem(m, b, k9, ap)
	a = m.M
	la = vY
dE:
	lb = 0
	if lb <= la {
		goto dF
	}
	k = k8
	l = lb
	n = 0
	o = b
	p = ap
	goto c
b:
	nY = 0
	k = f
	l = nY
	n = nY
	o = g
	p = h
	goto c
dD:
	vZ = m.Env.PyObject_SetItem(m, b, k9, ap)
	a = m.M
	la = vZ
	goto dE
dF:
	lc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lc {
		goto ba
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ld
	if ld != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ba:
	eD = 0
	eE = 360
	cG = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[233])))
	v1 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[150])))
	v2 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[115])))
	v3 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[234])))
	bM = Fn9863(m, cG+743264, eD, v0, v1, v2, v3)
	a = m.M
	if bM == eD {
		f = eE
		g = b
		h = eD
		goto b
	}
	v4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bM
	le = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = le
	v5 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[235])))
	bc = Fn9866(m, v6, c+52, -2147483647)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lf {
		goto bb
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lg
	if lg != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bb:
	if bc == 0 {
		f = eE
		g = b
		h = le
		goto b
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v8 = m.G9
	v9 = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[236])))
	if v7 != v8 {
		goto dG
	}
	wa = m.Env.PyDict_SetItem(m, b, lh, bc)
	a = m.M
	li = wa
dH:
	lj = 0
	if lj <= li {
		goto dI
	}
	k = eE
	l = lj
	n = 0
	o = b
	p = bc
	goto c
dG:
	wb = m.Env.PyObject_SetItem(m, b, lh, bc)
	a = m.M
	li = wb
	goto dH
dI:
	lk = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lk {
		goto bc
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ll
	if ll != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bc:
	eF = 0
	eG = 364
	cH = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[237])))
	wd = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[150])))
	we = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[115])))
	wf = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[238])))
	bN = Fn9863(m, cH+743280, eF, wc, wd, we, wf)
	a = m.M
	if bN == eF {
		f = eG
		g = b
		h = eF
		goto b
	}
	wg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bN
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lm
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[235])))
	bd = Fn9866(m, wi, c+52, -2147483647)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ln {
		goto bd
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lo
	if lo != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bd:
	if bd == 0 {
		f = eG
		g = b
		h = lm
		goto b
	}
	wj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wk = m.G9
	wl = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[239])))
	if wj != wk {
		goto dJ
	}
	wm = m.Env.PyDict_SetItem(m, b, lp, bd)
	a = m.M
	lq = wm
dK:
	lr = 0
	if lr <= lq {
		goto dL
	}
	k = eG
	l = lr
	n = 0
	o = b
	p = bd
	goto c
dJ:
	wn = m.Env.PyObject_SetItem(m, b, lp, bd)
	a = m.M
	lq = wn
	goto dK
dL:
	ls = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ls {
		goto be
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lt
	if lt != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
be:
	eH = 0
	eI = 368
	cI = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[240])))
	wp = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[150])))
	wq = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[115])))
	wr = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[241])))
	bO = Fn9863(m, cI+743296, eH, wo, wp, wq, wr)
	a = m.M
	if bO == eH {
		f = eI
		g = b
		h = eH
		goto b
	}
	ws = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bO
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lu
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[235])))
	be = Fn9866(m, wu, c+52, -2147483647)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lv {
		goto bf
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = lw
	if lw != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bf:
	if be == 0 {
		f = eI
		g = b
		h = lu
		goto b
	}
	wv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ww = m.G9
	wx = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[242])))
	if wv != ww {
		goto dM
	}
	wy = m.Env.PyDict_SetItem(m, b, lx, be)
	a = m.M
	ly = wy
dN:
	lz = 0
	if lz <= ly {
		goto dO
	}
	k = eI
	l = lz
	n = 0
	o = b
	p = be
	goto c
dM:
	wz = m.Env.PyObject_SetItem(m, b, lx, be)
	a = m.M
	ly = wz
	goto dN
dO:
	lA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lA {
		goto bg
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lB
	if lB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bg:
	eJ = 0
	eK = 372
	cJ = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[243])))
	wB = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[150])))
	wC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[115])))
	wD = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[244])))
	bP = Fn9863(m, cJ+743312, eJ, wA, wB, wC, wD)
	a = m.M
	if bP == eJ {
		f = eK
		g = b
		h = eJ
		goto b
	}
	wE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bP
	lC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lC
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[235])))
	bf = Fn9866(m, wG, c+52, -2147483647)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < lD {
		goto bh
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = lE
	if lE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bh:
	if bf == 0 {
		f = eK
		g = b
		h = lC
		goto b
	}
	wH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wI = m.G9
	wJ = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[245])))
	if wH != wI {
		goto dP
	}
	wK = m.Env.PyDict_SetItem(m, b, lF, bf)
	a = m.M
	lG = wK
dQ:
	lH = 0
	if lH <= lG {
		goto dR
	}
	k = eK
	l = lH
	n = 0
	o = b
	p = bf
	goto c
dP:
	wL = m.Env.PyObject_SetItem(m, b, lF, bf)
	a = m.M
	lG = wL
	goto dQ
dR:
	lI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lI {
		goto bi
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lJ
	if lJ != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bi:
	eL = 0
	eM = 376
	cK = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[246])))
	wN = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[150])))
	wO = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[115])))
	wP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[247])))
	bQ = Fn9863(m, cK+743328, eL, wM, wN, wO, wP)
	a = m.M
	if bQ == eL {
		f = eM
		g = b
		h = eL
		goto b
	}
	wQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bQ
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lK
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[235])))
	bg = Fn9866(m, wS, c+52, -2147483647)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lL {
		goto bj
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lM
	if lM != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bj:
	if bg == 0 {
		f = eM
		g = b
		h = lK
		goto b
	}
	wT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wU = m.G9
	wV = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[248])))
	if wT != wU {
		goto dS
	}
	wW = m.Env.PyDict_SetItem(m, b, lN, bg)
	a = m.M
	lO = wW
dT:
	lP = 0
	if lP <= lO {
		goto dU
	}
	k = eM
	l = lP
	n = 0
	o = b
	p = bg
	goto c
dS:
	wX = m.Env.PyObject_SetItem(m, b, lN, bg)
	a = m.M
	lO = wX
	goto dT
dU:
	lQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lQ {
		goto bk
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lR
	if lR != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bk:
	eN = 0
	lS = 380
	cL = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[249])))
	wZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[150])))
	w0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[115])))
	w1 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[250])))
	aq = Fn9863(m, cL+743344, eN, wY, wZ, w0, w1)
	a = m.M
	if aq == eN {
		f = lS
		g = b
		h = eN
		goto b
	}
	w2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w4 = m.G9
	w5 = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[251])))
	if w3 != w4 {
		goto dV
	}
	w6 = m.Env.PyDict_SetItem(m, b, lT, aq)
	a = m.M
	lU = w6
dW:
	lV = 0
	if lV <= lU {
		goto dX
	}
	k = lS
	l = lV
	n = 0
	o = b
	p = aq
	goto c
dV:
	w7 = m.Env.PyObject_SetItem(m, b, lT, aq)
	a = m.M
	lU = w7
	goto dW
dX:
	lW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lW {
		goto bl
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lX
	if lX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bl:
	eO = 0
	lY = 385
	cM = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[252])))
	w9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[150])))
	xa = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[115])))
	xb = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[253])))
	ar = Fn9863(m, cM+743360, eO, w8, w9, xa, xb)
	a = m.M
	if ar == eO {
		f = lY
		g = b
		h = eO
		goto b
	}
	xc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	xd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xe = m.G9
	xf = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[254])))
	if xd != xe {
		goto dY
	}
	xg = m.Env.PyDict_SetItem(m, b, lZ, ar)
	a = m.M
	l1 = xg
dZ:
	l2 = 0
	if l2 <= l1 {
		goto d0
	}
	k = lY
	l = l2
	n = 0
	o = b
	p = ar
	goto c
dY:
	xh = m.Env.PyObject_SetItem(m, b, lZ, ar)
	a = m.M
	l1 = xh
	goto dZ
d0:
	l3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < l3 {
		goto bm
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = l4
	if l4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bm:
	eP = 0
	l5 = 389
	cN = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[255])))
	xj = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[150])))
	xk = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[115])))
	xl = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[256])))
	as = Fn9863(m, cN+743376, eP, xi, xj, xk, xl)
	a = m.M
	if as == eP {
		f = l5
		g = b
		h = eP
		goto b
	}
	xm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	xn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xo = m.G9
	xp = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[257])))
	if xn != xo {
		goto d1
	}
	xq = m.Env.PyDict_SetItem(m, b, l6, as)
	a = m.M
	l7 = xq
d2:
	l8 = 0
	if l8 <= l7 {
		goto d3
	}
	k = l5
	l = l8
	n = 0
	o = b
	p = as
	goto c
d1:
	xr = m.Env.PyObject_SetItem(m, b, l6, as)
	a = m.M
	l7 = xr
	goto d2
d3:
	l9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < l9 {
		goto bn
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ma
	if ma != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bn:
	eQ = 0
	mb = 392
	cO = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[258])))
	xt = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[150])))
	xu = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[115])))
	xv = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[259])))
	at = Fn9863(m, cO+743392, eQ, xs, xt, xu, xv)
	a = m.M
	if at == eQ {
		f = mb
		g = b
		h = eQ
		goto b
	}
	xw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	xx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xy = m.G9
	xz = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[260])))
	if xx != xy {
		goto d4
	}
	xA = m.Env.PyDict_SetItem(m, b, mc, at)
	a = m.M
	md = xA
d5:
	me = 0
	if me <= md {
		goto d6
	}
	k = mb
	l = me
	n = 0
	o = b
	p = at
	goto c
d4:
	xB = m.Env.PyObject_SetItem(m, b, mc, at)
	a = m.M
	md = xB
	goto d5
d6:
	mf = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mf {
		goto bo
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mg
	if mg != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bo:
	eR = 0
	mh = 395
	cP = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[261])))
	xD = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[150])))
	xE = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[115])))
	xF = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[262])))
	au = Fn9863(m, cP+743408, eR, xC, xD, xE, xF)
	a = m.M
	if au == eR {
		f = mh
		g = b
		h = eR
		goto b
	}
	xG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	xH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xI = m.G9
	xJ = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[263])))
	if xH != xI {
		goto d7
	}
	xK = m.Env.PyDict_SetItem(m, b, mi, au)
	a = m.M
	mj = xK
d8:
	mk = 0
	if mk <= mj {
		goto d9
	}
	k = mh
	l = mk
	n = 0
	o = b
	p = au
	goto c
d7:
	xL = m.Env.PyObject_SetItem(m, b, mi, au)
	a = m.M
	mj = xL
	goto d8
d9:
	ml = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ml {
		goto bp
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mm
	if mm != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bp:
	eS = 0
	mn = 398
	cQ = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[264])))
	xN = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[150])))
	xO = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[115])))
	xP = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[265])))
	av = Fn9863(m, cQ+743424, eS, xM, xN, xO, xP)
	a = m.M
	if av == eS {
		f = mn
		g = b
		h = eS
		goto b
	}
	xQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	xR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xS = m.G9
	xT = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[266])))
	if xR != xS {
		goto ea
	}
	xU = m.Env.PyDict_SetItem(m, b, mo, av)
	a = m.M
	mp = xU
eb:
	mq = 0
	if mq <= mp {
		goto ec
	}
	k = mn
	l = mq
	n = 0
	o = b
	p = av
	goto c
ea:
	xV = m.Env.PyObject_SetItem(m, b, mo, av)
	a = m.M
	mp = xV
	goto eb
ec:
	mr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < mr {
		goto bq
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ms
	if ms != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bq:
	eT = 0
	mt = 401
	cR = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[267])))
	xX = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[150])))
	xY = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[115])))
	xZ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[268])))
	aw = Fn9863(m, cR+743440, eT, xW, xX, xY, xZ)
	a = m.M
	if aw == eT {
		f = mt
		g = b
		h = eT
		goto b
	}
	x0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x2 = m.G9
	x3 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[269])))
	if x1 != x2 {
		goto ed
	}
	x4 = m.Env.PyDict_SetItem(m, b, mu, aw)
	a = m.M
	mv = x4
ee:
	mw = 0
	if mw <= mv {
		goto ef
	}
	k = mt
	l = mw
	n = 0
	o = b
	p = aw
	goto c
ed:
	x5 = m.Env.PyObject_SetItem(m, b, mu, aw)
	a = m.M
	mv = x5
	goto ee
ef:
	mx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mx {
		goto br
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = my
	if my != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
br:
	eU = 0
	mz = 404
	cS = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[270])))
	x7 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[150])))
	x8 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[115])))
	x9 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[271])))
	ax = Fn9863(m, cS+743456, eU, x6, x7, x8, x9)
	a = m.M
	if ax == eU {
		f = mz
		g = b
		h = eU
		goto b
	}
	ya = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	yb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yc = m.G9
	yd = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[272])))
	if yb != yc {
		goto eg
	}
	ye = m.Env.PyDict_SetItem(m, b, mA, ax)
	a = m.M
	mB = ye
eh:
	mC = 0
	if mC <= mB {
		goto ei
	}
	k = mz
	l = mC
	n = 0
	o = b
	p = ax
	goto c
eg:
	yf = m.Env.PyObject_SetItem(m, b, mA, ax)
	a = m.M
	mB = yf
	goto eh
ei:
	mD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mD {
		goto bs
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mE
	if mE != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bs:
	eV = 0
	mF = 410
	cT = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[273])))
	yh = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[150])))
	yi = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[115])))
	yj = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[274])))
	ay = Fn9863(m, cT+743472, eV, yg, yh, yi, yj)
	a = m.M
	if ay == eV {
		f = mF
		g = b
		h = eV
		goto b
	}
	yk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	yl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ym = m.G9
	yn = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[275])))
	if yl != ym {
		goto ej
	}
	yo = m.Env.PyDict_SetItem(m, b, mG, ay)
	a = m.M
	mH = yo
ek:
	mI = 0
	if mI <= mH {
		goto el
	}
	k = mF
	l = mI
	n = 0
	o = b
	p = ay
	goto c
ej:
	yp = m.Env.PyObject_SetItem(m, b, mG, ay)
	a = m.M
	mH = yp
	goto ek
el:
	mJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mJ {
		goto bt
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mK
	if mK != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bt:
	eW = 0
	mL = 413
	cU = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[276])))
	yr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[150])))
	ys = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[115])))
	yt = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[277])))
	az = Fn9863(m, cU+743488, eW, yq, yr, ys, yt)
	a = m.M
	if az == eW {
		f = mL
		g = b
		h = eW
		goto b
	}
	yu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	yv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yw = m.G9
	yx = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[278])))
	if yv != yw {
		goto em
	}
	yy = m.Env.PyDict_SetItem(m, b, mM, az)
	a = m.M
	mN = yy
en:
	mO = 0
	if mO <= mN {
		goto eo
	}
	k = mL
	l = mO
	n = 0
	o = b
	p = az
	goto c
em:
	yz = m.Env.PyObject_SetItem(m, b, mM, az)
	a = m.M
	mN = yz
	goto en
eo:
	mP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < mP {
		goto bu
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mQ
	if mQ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bu:
	eX = 0
	mR = 421
	cV = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[279])))
	yB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[150])))
	yC = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[115])))
	yD = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[280])))
	aA = Fn9863(m, cV+743504, eX, yA, yB, yC, yD)
	a = m.M
	if aA == eX {
		f = mR
		g = b
		h = eX
		goto b
	}
	yE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	yF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yG = m.G9
	yH = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[145])))
	if yF != yG {
		goto ep
	}
	yI = m.Env.PyDict_SetItem(m, b, mS, aA)
	a = m.M
	mT = yI
eq:
	mU = 0
	if mU <= mT {
		goto er
	}
	k = mR
	l = mU
	n = 0
	o = b
	p = aA
	goto c
ep:
	yJ = m.Env.PyObject_SetItem(m, b, mS, aA)
	a = m.M
	mT = yJ
	goto eq
er:
	mV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mV {
		goto bv
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mW
	if mW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bv:
	eY = 0
	mX = 430
	cW = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[281])))
	yL = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[150])))
	yM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[115])))
	yN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[282])))
	aB = Fn9863(m, cW+743520, eY, yK, yL, yM, yN)
	a = m.M
	if aB == eY {
		f = mX
		g = b
		h = eY
		goto b
	}
	yO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	yP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yQ = m.G9
	yR = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[283])))
	if yP != yQ {
		goto es
	}
	yS = m.Env.PyDict_SetItem(m, b, mY, aB)
	a = m.M
	mZ = yS
et:
	m0 = 0
	if m0 <= mZ {
		goto eu
	}
	k = mX
	l = m0
	n = 0
	o = b
	p = aB
	goto c
es:
	yT = m.Env.PyObject_SetItem(m, b, mY, aB)
	a = m.M
	mZ = yT
	goto et
eu:
	m1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < m1 {
		goto bw
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = m2
	if m2 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bw:
	eZ = 0
	m3 = 433
	cX = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[284])))
	yV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[150])))
	yW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[115])))
	yX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[285])))
	aC = Fn9863(m, cX+743536, eZ, yU, yV, yW, yX)
	a = m.M
	if aC == eZ {
		f = m3
		g = b
		h = eZ
		goto b
	}
	yY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y0 = m.G9
	y1 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[286])))
	if yZ != y0 {
		goto ev
	}
	y2 = m.Env.PyDict_SetItem(m, b, m4, aC)
	a = m.M
	m5 = y2
ew:
	m6 = 0
	if m6 <= m5 {
		goto ex
	}
	k = m3
	l = m6
	n = 0
	o = b
	p = aC
	goto c
ev:
	y3 = m.Env.PyObject_SetItem(m, b, m4, aC)
	a = m.M
	m5 = y3
	goto ew
ex:
	m7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < m7 {
		goto bx
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = m8
	if m8 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bx:
	e0 = 0
	m9 = 436
	cY = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[287])))
	y5 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[150])))
	y6 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[115])))
	y7 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[288])))
	aD = Fn9863(m, cY+743552, e0, y4, y5, y6, y7)
	a = m.M
	if aD == e0 {
		f = m9
		g = b
		h = e0
		goto b
	}
	y8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	za = m.G9
	zb = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[289])))
	if y9 != za {
		goto ey
	}
	zc = m.Env.PyDict_SetItem(m, b, na, aD)
	a = m.M
	nb = zc
ez:
	nc = 0
	if nc <= nb {
		goto eA
	}
	k = m9
	l = nc
	n = 0
	o = b
	p = aD
	goto c
ey:
	zd = m.Env.PyObject_SetItem(m, b, na, aD)
	a = m.M
	nb = zd
	goto ez
eA:
	nd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nd {
		goto by
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ne
	if ne != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
by:
	e1 = 0
	nf = 440
	cZ = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[290])))
	zf = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[150])))
	zg = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[115])))
	zh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[291])))
	aE = Fn9863(m, cZ+743568, e1, ze, zf, zg, zh)
	a = m.M
	if aE == e1 {
		f = nf
		g = b
		h = e1
		goto b
	}
	zi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	zj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zk = m.G9
	zl = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[292])))
	if zj != zk {
		goto eB
	}
	zm = m.Env.PyDict_SetItem(m, b, ng, aE)
	a = m.M
	nh = zm
eC:
	ni = 0
	if ni <= nh {
		goto eD
	}
	k = nf
	l = ni
	n = 0
	o = b
	p = aE
	goto c
eB:
	zn = m.Env.PyObject_SetItem(m, b, ng, aE)
	a = m.M
	nh = zn
	goto eC
eD:
	nj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nj {
		goto bz
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nk
	if nk != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bz:
	e2 = 0
	nl = 443
	c0 = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[293])))
	zp = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[150])))
	zq = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[115])))
	zr = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[294])))
	aF = Fn9863(m, c0+743584, e2, zo, zp, zq, zr)
	a = m.M
	if aF == e2 {
		f = nl
		g = b
		h = e2
		goto b
	}
	zs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	zt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zu = m.G9
	zv = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[295])))
	if zt != zu {
		goto eE
	}
	zw = m.Env.PyDict_SetItem(m, b, nm, aF)
	a = m.M
	nn = zw
eF:
	no = 0
	if no <= nn {
		goto eG
	}
	k = nl
	l = no
	n = 0
	o = b
	p = aF
	goto c
eE:
	zx = m.Env.PyObject_SetItem(m, b, nm, aF)
	a = m.M
	nn = zx
	goto eF
eG:
	np = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < np {
		goto bA
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = nq
	if nq != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bA:
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[295])))
	nr = m.Env.PyObject_GetItem(m, b, zz)
	a = m.M
	if nr != 0 {
		bh = nr
		goto bB
	}
	zA = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[295])))
	ns = Fn9865(m, zB)
	a = m.M
	if ns != 0 {
		bh = ns
		goto bB
	}
	aG = 447
	aH = 0
	aI = b
	goto l
bB:
	zC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zD = m.G9
	zE = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[296])))
	if zC != zD {
		goto eH
	}
	zF = m.Env.PyDict_SetItem(m, b, nt, bh)
	a = m.M
	nu = zF
eI:
	nv = 0
	if nv <= nu {
		goto eJ
	}
	k = 447
	l = 0
	n = nv
	o = b
	p = bh
	goto c
eH:
	zG = m.Env.PyObject_SetItem(m, b, nt, bh)
	a = m.M
	nu = zG
	goto eI
eJ:
	nw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nw {
		goto bC
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = nx
	if nx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bC:
	e3 = 0
	e4 = 449
	c1 = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[297])))
	zI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[150])))
	zJ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[115])))
	zK = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[298])))
	bR = Fn9863(m, c1+743600, e3, zH, zI, zJ, zK)
	a = m.M
	if bR == e3 {
		f = e4
		g = b
		h = e3
		goto b
	}
	zL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bR
	ny = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ny
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[235])))
	bi = Fn9866(m, zN, c+52, -2147483647)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nz {
		goto bD
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = nA
	if nA != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bD:
	if bi == 0 {
		f = e4
		g = b
		h = ny
		goto b
	}
	zO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zP = m.G9
	zQ = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[299])))
	if zO != zP {
		goto eK
	}
	zR = m.Env.PyDict_SetItem(m, b, nB, bi)
	a = m.M
	nC = zR
eL:
	nD = 0
	if nD <= nC {
		goto eM
	}
	k = e4
	l = nD
	n = 0
	o = b
	p = bi
	goto c
eK:
	zS = m.Env.PyObject_SetItem(m, b, nB, bi)
	a = m.M
	nC = zS
	goto eL
eM:
	nE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nE {
		goto bE
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = nF
	if nF != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bE:
	nG = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[118])))
	zU = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[147])))
	nH = 207
	zV = m.G8
	bj = Fn9867(m, zV, zU, zT, b)
	a = m.M
	if bj == 0 {
		aG = nH
		aH = 0
		aI = b
		goto l
	}
	zW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	nI = 0
	nJ = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[115])))
	zY = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[147])))
	zZ = m.Env.PyDict_SetItem(m, zX, zY, bj)
	a = m.M
	if !(nI <= zZ) {
		k = nH
		l = nI
		n = 0
		o = b
		p = bj
		goto c
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nK {
		goto bF
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nL
	if nL != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bF:
	nM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < nM {
		goto bG
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = nN
	if nN != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bG:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		goto e
	}
	nO = 0
	do = 1
	nP = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[300])))
	z1 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[301])))
	z2 = m.Env.PyDict_SetItem(m, N, z0, z1)
	a = m.M
	if z2 < nO {
		f = do
		g = N
		h = nO
		goto b
	}
	nQ = 0
	nR = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[302])))
	z4 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[303])))
	z5 = m.Env.PyDict_SetItem(m, N, z3, z4)
	a = m.M
	if z5 < nQ {
		f = do
		g = N
		h = nQ
		goto b
	}
	nS = 0
	nT = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[304])))
	z7 = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[305])))
	z8 = m.Env.PyDict_SetItem(m, N, z6, z7)
	a = m.M
	if z8 < nS {
		f = do
		g = N
		h = nS
		goto b
	}
	nU = 0
	nV = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[115])))
	Aa = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[306])))
	Ab = m.Env.PyDict_SetItem(m, z9, Aa, N)
	a = m.M
	if Ab < nU {
		f = do
		g = N
		h = nU
		goto b
	}
	nW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < nW {
		goto h
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = nX
	if nX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto h
bT:
	Aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Aj != 0 {
		goto h
	}
	Ak = m.G1
	Al = m.G3
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	m.Env.PyErr_SetString(m, Am, Ak+38756)
	a = m.M
	goto h
bR:
	oX = 0
	goto bS
}
