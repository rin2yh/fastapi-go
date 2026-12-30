//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p30"
	"unsafe"
)

func Fn1266(m *base.Module, l0 int32) int32 {
	a := m.M
	var lR, b, lS, c1, lT, lU, lV, c2, c3, bN, b5, c4, c5, c6, c7, c8 int32
	var c9, b6, lW, lX, lY, lZ, b7, da, b8, db, l1, dc, b9, l2, dd, l3 int32
	var de, df, dg, dh, di, dj, dk, ca, F, bg, dl, dm, cb, l4, l5, aH int32
	var bO, ao, l6, l7, dn, do, l8, dp, dq, cc, bh, l9, ma, cd, bP, ce int32
	var cf, bQ, bR, cg, ch, bS, ci, mb, mc, dr, ds, bT, md, bU, dt, du int32
	var me, dv, dw, cj, bV, dx, dy, dz, ck, cl, dA, dB, dC, dD, dE, cm int32
	var cn, mf, mg, mh, dF, bW, mi, dG, mj, dH, mk, ml, dI, bi, dJ, dK int32
	var dL, dM, mm, mn, dN, mo, mp, co, mq, dO, mr, ms, mt, cp, mu, mv int32
	var mw, mx, cq, my, mz, dP, mA, mB, mC, mD, mE, mF, mG, mH, bj, bk int32
	var mI, mJ, aI, dQ, mK, mL, mM, dR, dS, dT, mN, cr, mO, ap, dU, mP int32
	var dV, aJ, dW, mQ, mR, mS, dX, dY, dZ, d0, d1, mT, cs, mU, aq, d2 int32
	var mV, d3, aK, d4, mW, mX, mY, d5, d6, d7, d8, bl, mZ, m0, m1, m2 int32
	var ct, m3, E, bX, d9, ea, eb, ag, ec, aL, ed, m4, m5, m6, ee, ef int32
	var aM, eg, m7, m8, m9, eh, ei, aN, ej, na, nb, nc, ek, el, aO, em int32
	var nd, ne, nf, en, eo, ep, eq, er, ng, cu, nh, ar, es, ni, et, aP int32
	var eu, nj, nk, nl, ev, ew, ex, ey, ez, nm, cv, nn, as, eA, no, eB int32
	var aQ, eC, np, nq, nr, eD, eE, eF, eG, cw, ns, nt, nu, at, eH, nv int32
	var eI, aR, eJ, nw, nx, ny, eK, eL, eM, eN, aS, nz, nA, nB, nC, nD int32
	var C, bm, eO, eP, eQ, eR, O, eS, aT, eT, nE, nF, nG, eU, eV, aU int32
	var eW, nH, nI, nJ, eX, eY, aV, eZ, nK, nL, nM, e0, e1, aW, e2, nN int32
	var nO, nP, e3, e4, aX, e5, nQ, nR, nS, e6, e7, e8, e9, cx, nT, nU int32
	var nV, au, fa, nW, fb, aY, fc, nX, nY, nZ, fd, fe, ff, fg, cy, n0 int32
	var fh, n1, P, fi, fj, bY, fk, aZ, fl, n2, n3, n4, fm, fn, a0, fo int32
	var n5, n6, n7, fp, fq, fr, fs, cz, n8, n9, ft, oa, av, fu, ob, fv int32
	var a1, fw, oc, od, oe, fx, fy, fz, fA, of, og, Q, oh, oi, oj, ok int32
	var fB, fC, fD, fE, fF, cA, ol, om, on, aw, fG, oo, fH, a2, fI, op int32
	var oq, or, fJ, fK, fL, fM, bZ, os, ot, ou, fN, ov, R, fO, fP, b0 int32
	var fQ, a3, fR, ow, ox, oy, fS, fT, a4, fU, oz, oA, oB, fV, fW, fX int32
	var fY, cB, oC, oD, oE, oF, c, fZ, t, f0, oG, oH, oI, f1, oJ, f2 int32
	var oK, f3, oL, f4, oM, f5, oN, f6, oO, f7, oP, f8, oQ, f9, oR, ga int32
	var oS, gb, oT, gc, oU, gd, oV, ge, oW, gf, oX, gg, oY, gh, oZ, gi int32
	var o0, gj, o1, gk, o2, gl, o3, gm, o4, gn, o5, gp, o6, gq, o7, gr int32
	var o8, gs, o9, gt, pa, gu, pb, gv, pc, gw, pd, gx, pe, gy, pf, gz int32
	var pg, gA, ph, gB, pi, gC, pj, gD, pk, gE, pl, gF, pm, gG, pn, gH int32
	var po, gI, pp, gJ, pq, gK, pr, gL, ps, gM, pt, gN, pu, gO, pv, gP int32
	var pw, gQ, px, gR, py, gS, pz, gT, pA, cC, gU, pB, pC, pD, gV, gW int32
	var cD, pE, pF, pG, j, d, gX, gY, pH, pI, pJ, gZ, g0, pK, pL, pM int32
	var g1, g2, pN, pO, pP, g3, g4, pQ, pR, pS, g5, g6, pT, pU, pV, g7 int32
	var g8, pW, pX, pY, g9, ha, pZ, p0, p1, hb, hc, p2, p3, p4, hd, he int32
	var p5, p6, p7, hf, hg, p8, p9, qa, hh, hi, qb, qc, qd, hj, hk, qe int32
	var qf, qg, hl, hm, qh, qi, qj, hn, ho, qk, ql, qm, hp, hq, qn, qo int32
	var qp, hr, hs, qq, qr, qs, ht, hu, qt, qu, qv, hv, hw, qw, qx, qy int32
	var hx, hy, qz, qA, qB, hz, hA, qC, qD, qE, hB, hC, qF, qG, qH, hD int32
	var hE, qI, qJ, qK, hF, hG, qL, qM, qN, hH, hI, qO, qP, qQ, hJ, hK int32
	var qR, qS, qT, hL, hM, qU, qV, qW, hN, hO, qX, qY, qZ, hP, hQ, q0 int32
	var q1, q2, hR, hS, q3, q4, q5, hT, hU, q6, q7, q8, hV, hW, q9, ra int32
	var rb, hX, hY, rc, rd, re, hZ, h0, rf, rg, rh, h1, h2, ri, rj, rk int32
	var h3, h4, rl, rm, rn, h5, h6, ro, rp, rq, h7, h8, rr, rs, rt, h9 int32
	var ia, ru, rv, rw, ib, ic, rx, ry, rz, id, ie, rA, rB, rC, ig, ih int32
	var rD, rE, rF, ii, ij, rG, rH, rI, ik, il, rJ, rK, rL, im, in, rM int32
	var rN, rO, io, ip, rP, rQ, rR, iq, ir, rS, rT, rU, is, it, rV, rW int32
	var rX, iu, iv, rY, rZ, r0, iw, ix, r1, r2, r3, iy, iz, r4, r5, r6 int32
	var r7, r8, r9, iA, sa, sb, iB, iC, iD, iE, sc, sd, iF, iG, iH, se int32
	var sf, iI, cE, bn, H, cF, sg, sh, si, sj, S, iJ, sk, sl, sm, iK int32
	var sn, so, sp, bo, iL, sq, sr, ss, st, T, su, iM, iN, iO, iP, iQ int32
	var iR, sv, sw, sx, iS, sy, sz, iT, iU, iV, iW, bp, G, iX, iY, sA int32
	var sB, sC, iZ, i0, sD, sE, sF, i1, i2, sG, sH, sI, i3, i4, sJ, sK int32
	var sL, bq, sM, sN, sO, sP, ah, sQ, br, ax, i5, i6, sR, sS, sT, i7 int32
	var sU, sV, i8, i9, ja, jb, b1, jc, sW, sX, U, sY, sZ, s0, s1, jd int32
	var je, jf, jg, jh, cG, Y, ji, jj, s2, s3, s4, jk, jl, s5, s6, s7 int32
	var cH, bs, s8, s9, ta, tb, Z, tc, bt, td, te, tf, jm, tg, th, jn int32
	var jo, jp, jq, cI, aa, jr, js, ti, tj, tk, jt, ju, tl, tm, tn, cJ int32
	var bu, to, tp, tq, tr, ab, ts, bv, tt, tu, tv, jv, tw, tx, jw, jx int32
	var jy, jz, cK, jA, bw, ty, tz, tA, tB, ai, tC, tD, tE, tF, jB, tG int32
	var tH, jC, jD, jE, jF, jG, tI, tJ, ay, tK, jH, jI, tL, tM, tN, jJ int32
	var jK, jL, jM, cL, tO, tP, tQ, p, cM, aj, jN, jO, tR, tS, tT, cN int32
	var bx, tU, tV, tW, tX, ac, tY, by, tZ, t0, t1, jP, t2, t3, jQ, jR int32
	var jS, jT, bz, ad, jU, jV, t4, t5, t6, jW, bA, t7, t8, t9, ua, az int32
	var ub, bB, jX, uc, ud, aA, jY, jZ, ue, uf, ug, j0, uh, ui, j1, j2 int32
	var j3, j4, cO, a5, uj, uk, ak, ae, j5, j6, ul, um, un, j7, bC, uo int32
	var up, uq, ur, aB, us, bD, aC, j8, j9, ka, kb, ut, uu, uv, kc, uw int32
	var ux, kd, ke, kf, kg, kh, ki, uy, uz, aD, uA, kj, kk, uB, uC, uD int32
	var kl, km, kn, ko, uE, uF, a6, z, I, kp, b2, V, uG, uH, uI, kq int32
	var uJ, kr, uK, uL, uM, aE, ks, a7, kt, ku, kv, kw, kx, ky, kz, uN int32
	var uO, uP, kA, kB, J, kC, cP, kD, uQ, uR, uS, kE, kF, uT, uU, uV int32
	var cQ, bE, uW, uX, uY, uZ, al, u0, bF, kG, u1, u2, u3, kH, kI, K int32
	var cR, kJ, u4, u5, u6, kK, u7, u8, u9, bG, va, vb, vc, vd, am, ve int32
	var bH, kL, kM, vf, vg, vh, kN, kO, bI, vi, vj, af, vk, kP, vl, kQ int32
	var vm, vn, L, b3, kR, kS, kT, vo, vp, a8, kU, cS, kV, kW, kX, a9 int32
	var kY, kZ, k0, k1, vq, vr, vs, k2, k3, x, W, vt, vu, vv, vw, vx int32
	var vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN int32
	var vO, vP, vQ, vR, vS, vT, vU, vV, vW, k4, k5, vX, vY, vZ, k6, k7 int32
	var y, X, k8, v0, v1, v2, k9, v3, v4, v5, la, v6, v7, v8, lb, v9 int32
	var wa, wb, lc, wc, wd, we, ld, wf, wg, wh, le, wi, wj, wk, lf, wl int32
	var wm, wn, lg, wo, wp, wq, lh, wr, ws, wt, li, lj, wu, wv, ww, lk int32
	var ll, N, cT, lm, wx, wy, wz, ln, wA, wB, wC, bJ, wD, wE, wF, wG int32
	var an, wH, bK, lo, lp, wI, wJ, wK, lq, lr, ba, ls, lt, wL, wM, wN int32
	var lu, lv, lw, u, lx, cU, cV, bL, bM, ly, cW, o, D, bb, bc, bd int32
	var lz, A, B, k, l, n, lA, g, f, e, h, i, lB, lC, lD, lE int32
	var q, r, s, lF, lG, be, bf, aF, aG, lH, lI, lJ, wO, wP, wQ, cX int32
	var cY, lK, lL, v, w, wR, lM, wS, wT, cZ, lN, b4, wU, lO, lP, wV int32
	var wW, wX, wY, wZ, w0, lQ, c0 int32
	var w1, w2 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = l1, su, sQ, tc, ts, tC, tK, tY, ub, us, uA, u0, ve, wH
	lR = m.G0
	b = lR - 256
	m.G0 = b
	lS = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[0])))
	if c1 == 0 {
		goto a4
	}
	if c1 != l0 {
		goto a5
	}
	c0 = 0
F:
	m.G0 = b + 256
	return c0
a4:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c2 + 1
a6:
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[0]))) = l0
	bN = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1]))) = bN
	b5 = 0
	if bN != 0 {
		goto a7
	}
	v = b5
	w = 1
f:
	wR = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[0])))
	if lM == 0 {
		goto a8
	}
	wS = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[1])))
	if v^1|base.B2i32(wT == 0) != 0 {
		b4 = lM
		goto a9
	}
	cZ = m.G1
	Fn1282(m, cZ+44748, w, cZ+2208)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[0])))
	if lN == 0 {
		goto j
	}
	b4 = lN
a9:
	wU = m.G1
	*(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[0]))) = 0
	lO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lO {
		goto j
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lP
	if lP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
j:
	wZ = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[0])))
	if w0 != 0 {
		goto ba
	}
	lQ = -1
bb:
	c0 = lQ
	goto F
a5:
	lT = m.G1
	lU = m.G6
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	m.Env.PyErr_SetString(m, lV, lT+102912)
	a = m.M
	c0 = -1
	goto F
a7:
	c4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < c4 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = c4 + 1
bc:
	c5 = m.G1
	c6 = m.Env.PyImport_AddModuleRef(m, c5+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[2]))) = c6
	if c6 == 0 {
		v = b5
		w = 1
		goto f
	}
	c7 = m.G1
	c8 = m.Env.PyImport_AddModuleRef(m, c7+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[3]))) = c8
	if c8 == 0 {
		v = b5
		w = 1
		goto f
	}
	c9 = 0
	b6 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[0])))
	lX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[2])))
	lY = m.Env.PyObject_SetAttrString(m, lW, b6+79008, lX)
	a = m.M
	if !(c9 <= lY) {
		v = c9
		w = 1
		goto f
	}
	lZ = m.G7
	b7 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if b7&-65536 == 51314688 {
		goto bd
	}
	da = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(b7) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(b7)>>(uint(da)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b8 + 44753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b8 + 43003
	db = b + 48
	l1 = m.Env.PyOS_snprintf(m, db, int32(200), b8+57353, b+da)
	a = m.M
	dc = 1
	b9 = 0
	l2 = m.Env.PyErr_WarnEx(m, b9, db, dc)
	a = m.M
	if l2 < b9 {
		v = b9
		w = dc
		goto f
	}
bd:
	dd = 0
	l3 = m.G1
	de = m.Env.PyTuple_New(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[4]))) = de
	if de == 0 {
		v = dd
		w = 1
		goto f
	}
	df = 0
	dg = m.G1
	dh = m.Env.PyBytes_FromStringAndSize(m, dg+104795, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[5]))) = dh
	if dh == 0 {
		v = df
		w = 1
		goto f
	}
	di = 0
	dj = m.G1
	dk = m.Env.PyUnicode_FromStringAndSize(m, dj+104795, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[6]))) = dk
	if dk == 0 {
		v = di
		w = 1
		goto f
	}
	ca = 0
	F = m.Env.PyBytes_FromStringAndSize(m, ca, int32(5355))
	a = m.M
	if F == ca {
		v = ca
		w = 1
		goto f
	}
	bg = F + 16
	dl = 0
	dm = dl
	cb = dl
be:
	l4 = m.G1
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4+166544+cb))))
	aH = dm
	bO = l5 | 65280
	ao = cb + 1
bf:
	if bO&1 == 0 {
		goto bg
	}
	l6 = m.G1
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l6+166544+ao))))
	*(*uint8)(unsafe.Add(a, uint32(bg+aH))) = uint8(l7)
	dn = 1
	bQ = aH + dn
	bR = ao + dn
bh:
	if 5355 <= uint32(bQ) {
		goto bi
	}
	if bO&512 == 0 {
		dm = bQ
		cb = bR
		goto be
	}
	aH = bQ
	bO = int32(uint32(bO) >> 1)
	ao = bR
	goto bf
bi:
	if bR != 3573 {
		goto bj
	}
	cg = 0
	ch = cg
	bS = cg
	ci = cg
bk:
	mb = m.G1
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(mb+165408+bS))))
	dr = mc & 127
	ds = 0
	bT = m.Env.PyUnicode_DecodeUTF8(m, bg+ch, dr, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	if bT == ds {
		bU = bT
		goto G
	}
	if uint32(ci) < 60 {
		bU = bT
		goto G
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bU = md
G:
	if bU != 0 {
		goto bl
	}
	dt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dt {
		goto H
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = du
	if du != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	v = 0
	w = 1
	goto f
bg:
	do = ao + 2
	l8 = m.G1
	dp = l8 + 166544 + ao
	dq = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	cc = dq & 255
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(dp+1))))
	if dq <= -1 {
		goto bm
	}
	cd = do
	bP = bh
	ce = cc
I:
	cf = bP + 3
	if cf == 0 {
		goto bn
	}
	base.MemoryCopy(m, bg+aH, bg+(aH-(ce+bP))+-3, cf)
bn:
	bQ = cf + aH
	bR = cd
	goto bh
bm:
	if !(base.I32_extend8_s(bh) < 0) {
		cd = do
		bP = bh & 31
		ce = bh<<2&384 + cc
		goto I
	}
	l9 = m.G1
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l9+166544+ao+2))))
	cd = ao + 3
	bP = ma
	ce = bh<<7&16256 + cc
	goto I
bj:
	wO = m.G1
	wP = m.G6
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	m.Env.PyErr_SetString(m, wQ, wO+56996)
	a = m.M
	cX = 1
	cY = 0
	lK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lK {
		v = cY
		w = cX
		goto f
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lL
	if lL != 0 {
		v = cY
		w = cX
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = cY
	w = cX
	goto f
bo:
	cj = dv
	bV = -48
bp:
	dx = m.G1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx+166496+bV+48))))
	dz = m.Env.PyBytes_FromStringAndSize(m, bg+cj, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx+795252+bV+1328))) = dz
	if dz != 0 {
		goto bq
	}
	ck = 1
	cl = 0
	dA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dA {
		v = cl
		w = ck
		goto f
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dB
	if dB != 0 {
		v = cl
		w = ck
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = cl
	w = ck
	goto f
bl:
	me = m.G1
	*(*int32)(unsafe.Add(a, uint32(me+795252+bS+204))) = bU
	dv = ch + dr
	dw = ci + 1
	if dw != 269 {
		ch = dv
		bS = bS + 4
		ci = dw
		goto bk
	}
	goto bo
br:
	dD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dD {
		goto J
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dE
	if dE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	cm = 204
bs:
	cn = 1
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf+795252+cm)))
	mh = m.Env.PyObject_Hash(m, mg)
	a = m.M
	if mh == -1 {
		goto bt
	}
	dF = cm + 4
	if dF != 1328 {
		cm = dF
		goto bs
	}
	bW = 0
	mi = m.G1
	dG = m.Env.PyLong_FromLong(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[7]))) = dG
	if dG == bW {
		v = bW
		w = cn
		goto f
	}
	mj = m.G1
	dH = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[8]))) = dH
	if dH == 0 {
		v = bW
		w = cn
		goto f
	}
	mk = m.Env.PyErr_Occurred(m)
	a = m.M
	if mk != 0 {
		goto i
	}
	ml = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = ml
	dI = 1
	bi = m.Env.PyTuple_Pack(m, dI, b)
	a = m.M
	if bi == 0 {
		goto bu
	}
	dJ = m.G1
	dK = Fn1267(m, 0, dJ+658208, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[9]))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dL {
		dN = dK
		goto bv
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dM
	if dM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bw:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[9])))
	dN = mn
bv:
	if dN != 0 {
		goto K
	}
bu:
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo == 0 {
		goto K
	}
	v = dI
	w = 1
	goto f
bq:
	dC = bV + 4
	if dC != 0 {
		cj = cj + dy
		bV = dC
		goto bp
	}
	goto br
i:
	lJ = 1
	v = lJ
	w = lJ
	goto f
l:
	lH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lH {
		v = bj
		w = aF
		goto f
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lI
	if lI != 0 {
		v = bj
		w = aF
		goto f
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	v = bj
	w = aF
	goto f
m:
	if bf == 0 {
		v = bj
		w = be
		goto f
	}
	aF = be
	aG = bf
	goto l
e:
	lF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lF {
		be = q
		bf = r
		goto m
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lG
	if lG != 0 {
		be = q
		bf = r
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	be = q
	bf = r
	goto m
a:
	lB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lB {
		goto L
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lC
	if lC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if e == 0 {
		goto q
	}
	lD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lD {
		goto q
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lE
	if lE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if i == 0 {
		be = g
		bf = h
		goto m
	}
	q = g
	r = h
	s = i
	goto e
b:
	lA = 0
	g = k
	f = l
	e = lA
	h = n
	i = lA
	goto a
g:
	k = A
	l = B
	n = 0
	goto b
k:
	lz = 0
	g = bb
	f = bc
	e = lz
	h = lz
	i = bd
	goto a
h:
	g = 62
	f = j
	e = d
	h = D
	i = 0
	goto a
c:
	g = 62
	f = j
	e = d
	h = 0
	i = o
	goto a
r:
	g = bn
	f = j
	e = H
	h = 0
	i = S
	goto a
s:
	g = bp
	f = j
	e = 0
	h = G
	i = cW
	goto a
M:
	g = bp
	f = j
	e = i3
	h = G
	i = 0
	goto a
n:
	ly = 0
	g = bL
	f = j
	e = ly
	h = ly
	i = bM
	goto a
t:
	g = cG
	f = j
	e = cV
	h = Y
	i = 0
	goto a
u:
	g = cI
	f = j
	e = cU
	h = 0
	i = aa
	goto a
N:
	g = cM
	f = p
	e = 0
	h = aj
	i = lx
	goto a
d:
	v = 1
	w = u
	goto f
O:
	fE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fE {
		goto P
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fF
	if fF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if fD == 0 {
		goto o
	}
	cA = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ol
	om = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[11])))
	on = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[12])))
	aw = Fn1274(m, om, b+48, 1, on, 2)
	a = m.M
	if aw != 0 {
		goto bx
	}
	u = 23
	goto d
bt:
	v = 0
	w = cn
	goto f
K:
	mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if mp != 0 {
		goto i
	}
	co = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[9])))
	dO = Fn1267(m, mq, co+658296, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[13]))) = dO
	if dO != 0 {
		goto by
	}
	mr = m.Env.PyErr_Occurred(m)
	a = m.M
	if mr != 0 {
		goto i
	}
by:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[14])))
	if mt == 0 {
		goto bz
	}
	cp = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[0])))
	mv = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[15])))
	mw = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[16])))
	mx = m.Env.PyObject_SetAttr(m, mu, mv, mw)
	a = m.M
	if mx < 0 {
		goto i
	}
bz:
	cq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cq == 0 {
		goto i
	}
	my = m.G1
	mz = m.Env.PyDict_GetItemString(m, cq, my+44753)
	a = m.M
	if mz != 0 {
		goto bA
	}
	dP = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[0])))
	mB = m.Env.PyDict_SetItemString(m, cq, dP+44753, mA)
	a = m.M
	if mB < 0 {
		goto i
	}
bA:
	mC = Fn1268(m)
	a = m.M
	if mC < 0 {
		goto i
	}
	mD = Fn1269(m)
	a = m.M
	if mD < 0 {
		goto i
	}
	mE = Fn1270(m)
	a = m.M
	if mE < 0 {
		goto i
	}
	mF = Fn1271(m)
	a = m.M
	if mF < 0 {
		goto i
	}
	mG = Fn1272(m)
	a = m.M
	if mG < 0 {
		goto i
	}
	mH = Fn1273(m)
	a = m.M
	if mH < 0 {
		goto i
	}
	bj = 1
	bk = 0
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[17])))
	aI = Fn1274(m, mJ, bk, bk, bk, bk)
	a = m.M
	if aI == 0 {
		v = bj
		w = 3
		goto f
	}
	dQ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[1])))
	mL = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[17])))
	mM = m.Env.PyDict_SetItem(m, mK, mL, aI)
	a = m.M
	if !(0 <= mM) {
		k = 3
		l = aI
		n = bk
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dR {
		goto Q
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dS
	if dS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Q:
	dT = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mN
	cr = 0
	mO = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[19])))
	ap = Fn1274(m, mO, b+48, 1, cr, cr)
	a = m.M
	if ap == 0 {
		u = 4
		goto d
	}
	dU = 4
	mP = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[18])))
	aJ = Fn1275(m, ap, dV)
	a = m.M
	if aJ == 0 {
		k = dU
		l = ap
		n = cr
		goto b
	}
	dW = 0
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[1])))
	mS = m.Env.PyDict_SetItem(m, mR, dV, aJ)
	a = m.M
	if !(dW <= mS) {
		g = dU
		f = ap
		e = aJ
		h = 0
		i = dW
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dX {
		goto R
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dY
	if dY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dZ {
		goto S
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d0
	if d0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	d1 = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mT
	cs = 0
	mU = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[21])))
	aq = Fn1274(m, mU, b+48, 1, cs, cs)
	a = m.M
	if aq == 0 {
		u = 5
		goto d
	}
	d2 = 5
	mV = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[20])))
	aK = Fn1275(m, aq, d3)
	a = m.M
	if aK == 0 {
		k = d2
		l = aq
		n = cs
		goto b
	}
	d4 = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[1])))
	mY = m.Env.PyDict_SetItem(m, mX, d3, aK)
	a = m.M
	if !(d4 <= mY) {
		g = d2
		f = aq
		e = aK
		h = 0
		i = d4
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d5 {
		goto T
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d6
	if d6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	d7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d7 {
		goto U
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d8
	if d8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
U:
	bl = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m2
	ct = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[26])))
	E = Fn1274(m, m3, b+48, 4, ct, ct)
	a = m.M
	if E == 0 {
		u = 6
		goto d
	}
	bX = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[25])))
	ea = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[24])))
	eb = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[23])))
	ag = 6
	ec = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[22])))
	aL = Fn1275(m, E, ec)
	a = m.M
	if aL == 0 {
		k = ag
		l = E
		n = ct
		goto b
	}
	ed = 0
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[1])))
	m6 = m.Env.PyDict_SetItem(m, m5, ec, aL)
	a = m.M
	if !(ed <= m6) {
		g = ag
		f = E
		e = aL
		h = ed
		i = 0
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ee {
		goto V
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ef
	if ef != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
V:
	aM = Fn1275(m, E, eb)
	a = m.M
	if aM == 0 {
		A = ag
		B = E
		goto g
	}
	eg = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[1])))
	m9 = m.Env.PyDict_SetItem(m, m8, eb, aM)
	a = m.M
	if !(eg <= m9) {
		g = ag
		f = E
		e = aM
		h = eg
		i = 0
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eh {
		goto W
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ei
	if ei != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
W:
	aN = Fn1275(m, E, ea)
	a = m.M
	if aN == 0 {
		A = ag
		B = E
		goto g
	}
	ej = 0
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[1])))
	nc = m.Env.PyDict_SetItem(m, nb, ea, aN)
	a = m.M
	if !(ej <= nc) {
		g = ag
		f = E
		e = aN
		h = ej
		i = 0
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ek {
		goto X
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = el
	if el != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	aO = Fn1275(m, E, d9)
	a = m.M
	if aO == 0 {
		A = ag
		B = E
		goto g
	}
	em = 0
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[1])))
	nf = m.Env.PyDict_SetItem(m, ne, d9, aO)
	a = m.M
	if !(em <= nf) {
		g = ag
		f = E
		e = aO
		h = 0
		i = em
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < en {
		goto Y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eo
	if eo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Y:
	ep = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ep {
		goto Z
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eq
	if eq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	er = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ng
	cu = 0
	nh = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[28])))
	ar = Fn1274(m, nh, b+48, 1, cu, cu)
	a = m.M
	if ar == 0 {
		u = 13
		goto d
	}
	es = 13
	ni = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[27])))
	aP = Fn1275(m, ar, et)
	a = m.M
	if aP == 0 {
		k = es
		l = ar
		n = cu
		goto b
	}
	eu = 0
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[1])))
	nl = m.Env.PyDict_SetItem(m, nk, et, aP)
	a = m.M
	if !(eu <= nl) {
		g = es
		f = ar
		e = aP
		h = 0
		i = eu
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ev {
		goto aa
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ew
	if ew != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	ex = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ex {
		goto ab
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ey
	if ey != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	ez = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nm
	cv = 0
	nn = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[30])))
	as = Fn1274(m, nn, b+48, 1, cv, cv)
	a = m.M
	if as == 0 {
		u = 14
		goto d
	}
	eA = 14
	no = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[29])))
	aQ = Fn1275(m, as, eB)
	a = m.M
	if aQ == 0 {
		k = eA
		l = as
		n = cv
		goto b
	}
	eC = 0
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[1])))
	nr = m.Env.PyDict_SetItem(m, nq, eB, aQ)
	a = m.M
	if !(eC <= nr) {
		g = eA
		f = as
		e = aQ
		h = 0
		i = eC
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eD {
		goto ac
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eE
	if eE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ac:
	eF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eF {
		goto ad
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eG
	if eG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	cw = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[32])))
	nu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[33])))
	at = Fn1274(m, nt, b+48, 1, nu, 2)
	a = m.M
	if at == 0 {
		u = 16
		goto d
	}
	eH = 16
	nv = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[31])))
	aR = Fn1275(m, at, eI)
	a = m.M
	if aR == 0 {
		A = eH
		B = at
		goto g
	}
	eJ = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[1])))
	ny = m.Env.PyDict_SetItem(m, nx, eI, aR)
	a = m.M
	if !(eJ <= ny) {
		g = eH
		f = at
		e = aR
		h = 0
		i = eJ
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eK {
		goto ae
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eL
	if eL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ae:
	eM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eM {
		goto af
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eN
	if eN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
af:
	aS = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nB
	w1 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = w1
	nC = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[38])))
	nD = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[39])))
	C = Fn1274(m, nC, b+48, 5, nD, 2)
	a = m.M
	if C == 0 {
		u = 17
		goto d
	}
	bm = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[40])))
	eP = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[37])))
	eQ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[36])))
	eR = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[35])))
	O = 17
	eS = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[34])))
	aT = Fn1275(m, C, eS)
	a = m.M
	if aT == 0 {
		A = O
		B = C
		goto g
	}
	eT = 0
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[1])))
	nG = m.Env.PyDict_SetItem(m, nF, eS, aT)
	a = m.M
	if !(eT <= nG) {
		g = O
		f = C
		e = aT
		h = eT
		i = 0
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eU {
		goto ag
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eV
	if eV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ag:
	aU = Fn1275(m, C, eR)
	a = m.M
	if aU == 0 {
		A = O
		B = C
		goto g
	}
	eW = 0
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[1])))
	nJ = m.Env.PyDict_SetItem(m, nI, eR, aU)
	a = m.M
	if !(eW <= nJ) {
		g = O
		f = C
		e = aU
		h = eW
		i = 0
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eX {
		goto ah
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eY
	if eY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ah:
	aV = Fn1275(m, C, eQ)
	a = m.M
	if aV == 0 {
		A = O
		B = C
		goto g
	}
	eZ = 0
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[1])))
	nM = m.Env.PyDict_SetItem(m, nL, eQ, aV)
	a = m.M
	if !(eZ <= nM) {
		g = O
		f = C
		e = aV
		h = eZ
		i = 0
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e0 {
		goto ai
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e1
	if e1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ai:
	aW = Fn1275(m, C, eP)
	a = m.M
	if aW == 0 {
		A = O
		B = C
		goto g
	}
	e2 = 0
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[1])))
	nP = m.Env.PyDict_SetItem(m, nO, eP, aW)
	a = m.M
	if !(e2 <= nP) {
		g = O
		f = C
		e = aW
		h = e2
		i = 0
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e3 {
		goto aj
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e4
	if e4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aj:
	aX = Fn1275(m, C, eO)
	a = m.M
	if aX == 0 {
		A = O
		B = C
		goto g
	}
	e5 = 0
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[1])))
	nS = m.Env.PyDict_SetItem(m, nR, eO, aX)
	a = m.M
	if !(e5 <= nS) {
		g = O
		f = C
		e = aX
		h = 0
		i = e5
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e6 {
		goto ak
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e7
	if e7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ak:
	e8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e8 {
		goto al
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e9
	if e9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	cx = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[42])))
	nV = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[43])))
	au = Fn1274(m, nU, b+48, 1, nV, 2)
	a = m.M
	if au == 0 {
		u = 18
		goto d
	}
	fa = 18
	nW = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[41])))
	aY = Fn1275(m, au, fb)
	a = m.M
	if aY == 0 {
		A = fa
		B = au
		goto g
	}
	fc = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[1])))
	nZ = m.Env.PyDict_SetItem(m, nY, fb, aY)
	a = m.M
	if !(fc <= nZ) {
		g = fa
		f = au
		e = aY
		h = 0
		i = fc
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fd {
		goto am
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fe
	if fe != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
am:
	ff = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ff {
		goto an
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fg
	if fg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
an:
	cy = m.G1
	w2 = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w2
	n0 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[17])))
	fh = 2
	n1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[45])))
	P = Fn1274(m, n0, b+48, fh, n1, fh)
	a = m.M
	if P == 0 {
		u = 19
		goto d
	}
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[46])))
	bY = 19
	fk = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[44])))
	aZ = Fn1275(m, P, fk)
	a = m.M
	if aZ == 0 {
		A = bY
		B = P
		goto g
	}
	fl = 0
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[1])))
	n4 = m.Env.PyDict_SetItem(m, n3, fk, aZ)
	a = m.M
	if !(fl <= n4) {
		g = bY
		f = P
		e = aZ
		h = fl
		i = 0
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fm {
		goto ao
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fn
	if fn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ao:
	a0 = Fn1275(m, P, fj)
	a = m.M
	if a0 == 0 {
		A = bY
		B = P
		goto g
	}
	fo = 0
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[1])))
	n7 = m.Env.PyDict_SetItem(m, n6, fj, a0)
	a = m.M
	if !(fo <= n7) {
		g = bY
		f = P
		e = a0
		h = 0
		i = fo
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fp {
		goto ap
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fq
	if fq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ap:
	fr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fr {
		goto aq
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fs
	if fs != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aq:
	cz = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n8
	n9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[48])))
	ft = 1
	oa = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[49])))
	av = Fn1274(m, n9, b+48, ft, oa, ft)
	a = m.M
	if av == 0 {
		u = 20
		goto d
	}
	fu = 20
	ob = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[47])))
	a1 = Fn1275(m, av, fv)
	a = m.M
	if a1 == 0 {
		A = fu
		B = av
		goto g
	}
	fw = 0
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[1])))
	oe = m.Env.PyDict_SetItem(m, od, fv, a1)
	a = m.M
	if !(fw <= oe) {
		g = fu
		f = av
		e = a1
		h = 0
		i = fw
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fx {
		goto ar
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fy
	if fy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ar:
	fz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fz {
		goto as
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fA
	if fA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[22])))
	Q = Fn1276(m, og)
	a = m.M
	if Q == 0 {
		u = 22
		goto d
	}
	oh = m.G12
	if Q == oh {
		goto at
	}
	oi = m.G11
	if Q == oi {
		goto at
	}
	oj = m.G5
	if Q != oj {
		goto bB
	}
at:
	ok = m.G12
	fD = base.B2i32(Q == ok)
	goto O
bB:
	fB = 0
	fC = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if fB <= fC {
		fD = fC
		goto O
	}
	k = 22
	l = Q
	n = fB
	goto b
o:
	cB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[1])))
	oD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[50])))
	oE = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[51])))
	oF = m.Env.PyDict_SetItem(m, oC, oD, oE)
	a = m.M
	if 0 <= oF {
		goto bC
	}
	u = 26
	goto d
bx:
	fG = 23
	oo = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[10])))
	a2 = Fn1275(m, aw, fH)
	a = m.M
	if a2 == 0 {
		A = fG
		B = aw
		goto g
	}
	fI = 0
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[1])))
	or = m.Env.PyDict_SetItem(m, oq, fH, a2)
	a = m.M
	if !(fI <= or) {
		g = fG
		f = aw
		e = a2
		h = 0
		i = fI
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fJ {
		goto au
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fK
	if fK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
au:
	fL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fL {
		goto av
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fM
	if fM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	bZ = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[54])))
	fN = 2
	ov = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[55])))
	R = Fn1274(m, ou, b+48, fN, ov, fN)
	a = m.M
	if R == 0 {
		u = 24
		goto d
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[53])))
	b0 = 24
	fQ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[52])))
	a3 = Fn1275(m, R, fQ)
	a = m.M
	if a3 == 0 {
		A = b0
		B = R
		goto g
	}
	fR = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[1])))
	oy = m.Env.PyDict_SetItem(m, ox, fQ, a3)
	a = m.M
	if !(fR <= oy) {
		g = b0
		f = R
		e = a3
		h = fR
		i = 0
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fS {
		goto aw
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fT
	if fT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	a4 = Fn1275(m, R, fP)
	a = m.M
	if a4 == 0 {
		A = b0
		B = R
		goto g
	}
	fU = 0
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[1])))
	oB = m.Env.PyDict_SetItem(m, oA, fP, a4)
	a = m.M
	if !(fU <= oB) {
		g = b0
		f = R
		e = a4
		h = 0
		i = fU
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fV {
		goto ax
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fW
	if fW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ax:
	fX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fX {
		goto o
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fY
	if fY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto o
bC:
	c = m.Env.X_PyDict_NewPresized(m, int32(28))
	a = m.M
	if c == 0 {
		u = 31
		goto d
	}
	fZ = 0
	t = 31
	f0 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[56])))
	oH = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[57])))
	oI = m.Env.PyDict_SetItem(m, c, oG, oH)
	a = m.M
	if oI < fZ {
		k = t
		l = c
		n = fZ
		goto b
	}
	f1 = 0
	oJ = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[58])))
	oK = m.Env.PyDict_SetItem(m, c, f2, f2)
	a = m.M
	if oK < f1 {
		k = t
		l = c
		n = f1
		goto b
	}
	f3 = 0
	oL = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[59])))
	oM = m.Env.PyDict_SetItem(m, c, f4, f4)
	a = m.M
	if oM < f3 {
		k = t
		l = c
		n = f3
		goto b
	}
	f5 = 0
	oN = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[60])))
	oO = m.Env.PyDict_SetItem(m, c, f6, f6)
	a = m.M
	if oO < f5 {
		k = t
		l = c
		n = f5
		goto b
	}
	f7 = 0
	oP = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[61])))
	oQ = m.Env.PyDict_SetItem(m, c, f8, f8)
	a = m.M
	if oQ < f7 {
		k = t
		l = c
		n = f7
		goto b
	}
	f9 = 0
	oR = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[62])))
	oS = m.Env.PyDict_SetItem(m, c, ga, ga)
	a = m.M
	if oS < f9 {
		k = t
		l = c
		n = f9
		goto b
	}
	gb = 0
	oT = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[63])))
	oU = m.Env.PyDict_SetItem(m, c, gc, gc)
	a = m.M
	if oU < gb {
		k = t
		l = c
		n = gb
		goto b
	}
	gd = 0
	oV = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[64])))
	oW = m.Env.PyDict_SetItem(m, c, ge, ge)
	a = m.M
	if oW < gd {
		k = t
		l = c
		n = gd
		goto b
	}
	gf = 0
	oX = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[65])))
	oY = m.Env.PyDict_SetItem(m, c, gg, gg)
	a = m.M
	if oY < gf {
		k = t
		l = c
		n = gf
		goto b
	}
	gh = 0
	oZ = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[66])))
	o0 = m.Env.PyDict_SetItem(m, c, gi, gi)
	a = m.M
	if o0 < gh {
		k = t
		l = c
		n = gh
		goto b
	}
	gj = 0
	o1 = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[67])))
	o2 = m.Env.PyDict_SetItem(m, c, gk, gk)
	a = m.M
	if o2 < gj {
		k = t
		l = c
		n = gj
		goto b
	}
	gl = 0
	o3 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[68])))
	o4 = m.Env.PyDict_SetItem(m, c, gm, gm)
	a = m.M
	if o4 < gl {
		k = t
		l = c
		n = gl
		goto b
	}
	gn = 0
	o5 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[69])))
	o6 = m.Env.PyDict_SetItem(m, c, gp, gp)
	a = m.M
	if o6 < gn {
		k = t
		l = c
		n = gn
		goto b
	}
	gq = 0
	o7 = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[70])))
	o8 = m.Env.PyDict_SetItem(m, c, gr, gr)
	a = m.M
	if o8 < gq {
		k = t
		l = c
		n = gq
		goto b
	}
	gs = 0
	o9 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[71])))
	pa = m.Env.PyDict_SetItem(m, c, gt, gt)
	a = m.M
	if pa < gs {
		k = t
		l = c
		n = gs
		goto b
	}
	gu = 0
	pb = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[72])))
	pc = m.Env.PyDict_SetItem(m, c, gv, gv)
	a = m.M
	if pc < gu {
		k = t
		l = c
		n = gu
		goto b
	}
	gw = 0
	pd = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[73])))
	pe = m.Env.PyDict_SetItem(m, c, gx, gx)
	a = m.M
	if pe < gw {
		k = t
		l = c
		n = gw
		goto b
	}
	gy = 0
	pf = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[74])))
	pg = m.Env.PyDict_SetItem(m, c, gz, gz)
	a = m.M
	if pg < gy {
		k = t
		l = c
		n = gy
		goto b
	}
	gA = 0
	ph = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[75])))
	pi = m.Env.PyDict_SetItem(m, c, gB, gB)
	a = m.M
	if pi < gA {
		k = t
		l = c
		n = gA
		goto b
	}
	gC = 0
	pj = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[76])))
	pk = m.Env.PyDict_SetItem(m, c, gD, gD)
	a = m.M
	if pk < gC {
		k = t
		l = c
		n = gC
		goto b
	}
	gE = 0
	pl = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[77])))
	pm = m.Env.PyDict_SetItem(m, c, gF, gF)
	a = m.M
	if pm < gE {
		k = t
		l = c
		n = gE
		goto b
	}
	gG = 0
	pn = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[78])))
	po = m.Env.PyDict_SetItem(m, c, gH, gH)
	a = m.M
	if po < gG {
		k = t
		l = c
		n = gG
		goto b
	}
	gI = 0
	pp = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[79])))
	pq = m.Env.PyDict_SetItem(m, c, gJ, gJ)
	a = m.M
	if pq < gI {
		k = t
		l = c
		n = gI
		goto b
	}
	gK = 0
	pr = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[80])))
	ps = m.Env.PyDict_SetItem(m, c, gL, gL)
	a = m.M
	if ps < gK {
		k = t
		l = c
		n = gK
		goto b
	}
	gM = 0
	pt = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[81])))
	pu = m.Env.PyDict_SetItem(m, c, gN, gN)
	a = m.M
	if pu < gM {
		k = t
		l = c
		n = gM
		goto b
	}
	gO = 0
	pv = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[82])))
	pw = m.Env.PyDict_SetItem(m, c, gP, gP)
	a = m.M
	if pw < gO {
		k = t
		l = c
		n = gO
		goto b
	}
	gQ = 0
	px = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[83])))
	py = m.Env.PyDict_SetItem(m, c, gR, gR)
	a = m.M
	if py < gQ {
		k = t
		l = c
		n = gQ
		goto b
	}
	gS = 0
	pz = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[84])))
	pA = m.Env.PyDict_SetItem(m, c, gT, gT)
	a = m.M
	if pA < gS {
		bb = t
		bc = c
		bd = gS
		goto k
	}
	cC = 0
	gU = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[1])))
	pC = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[85])))
	pD = m.Env.PyDict_SetItem(m, pB, pC, c)
	a = m.M
	if !(cC <= pD) {
		k = 30
		l = c
		n = cC
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gV {
		goto ay
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gW
	if gW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	cD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[86])))
	pF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[87])))
	pG = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[88])))
	j = Fn1277(m, pE, pF, pG)
	a = m.M
	if j == 0 {
		u = 62
		goto d
	}
	d = m.Env.X_PyDict_NewPresized(m, int32(50))
	a = m.M
	if d == 0 {
		k = 62
		l = j
		n = cC
		goto b
	}
	gX = 0
	gY = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[89])))
	pI = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[34])))
	pJ = m.Env.PyDict_SetItem(m, d, pH, pI)
	a = m.M
	if pJ < gX {
		D = gX
		goto h
	}
	gZ = 0
	g0 = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[90])))
	pL = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[34])))
	pM = m.Env.PyDict_SetItem(m, d, pK, pL)
	a = m.M
	if pM < gZ {
		D = gZ
		goto h
	}
	g1 = 0
	g2 = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[91])))
	pO = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[92])))
	pP = m.Env.PyDict_SetItem(m, d, pN, pO)
	a = m.M
	if pP < g1 {
		D = g1
		goto h
	}
	g3 = 0
	g4 = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[60])))
	pR = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[93])))
	pS = m.Env.PyDict_SetItem(m, d, pQ, pR)
	a = m.M
	if pS < g3 {
		D = g3
		goto h
	}
	g5 = 0
	g6 = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[61])))
	pU = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[93])))
	pV = m.Env.PyDict_SetItem(m, d, pT, pU)
	a = m.M
	if pV < g5 {
		D = g5
		goto h
	}
	g7 = 0
	g8 = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[59])))
	pX = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[93])))
	pY = m.Env.PyDict_SetItem(m, d, pW, pX)
	a = m.M
	if pY < g7 {
		D = g7
		goto h
	}
	g9 = 0
	ha = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[74])))
	p0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[94])))
	p1 = m.Env.PyDict_SetItem(m, d, pZ, p0)
	a = m.M
	if p1 < g9 {
		D = g9
		goto h
	}
	hb = 0
	hc = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[73])))
	p3 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[95])))
	p4 = m.Env.PyDict_SetItem(m, d, p2, p3)
	a = m.M
	if p4 < hb {
		D = hb
		goto h
	}
	hd = 0
	he = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[56])))
	p6 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[96])))
	p7 = m.Env.PyDict_SetItem(m, d, p5, p6)
	a = m.M
	if p7 < hd {
		D = hd
		goto h
	}
	hf = 0
	hg = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[97])))
	p9 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[93])))
	qa = m.Env.PyDict_SetItem(m, d, p8, p9)
	a = m.M
	if qa < hf {
		D = hf
		goto h
	}
	hh = 0
	hi = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[98])))
	qc = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[93])))
	qd = m.Env.PyDict_SetItem(m, d, qb, qc)
	a = m.M
	if qd < hh {
		D = hh
		goto h
	}
	hj = 0
	hk = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[99])))
	qf = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[93])))
	qg = m.Env.PyDict_SetItem(m, d, qe, qf)
	a = m.M
	if qg < hj {
		D = hj
		goto h
	}
	hl = 0
	hm = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[100])))
	qi = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[93])))
	qj = m.Env.PyDict_SetItem(m, d, qh, qi)
	a = m.M
	if qj < hl {
		D = hl
		goto h
	}
	hn = 0
	ho = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[101])))
	ql = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[93])))
	qm = m.Env.PyDict_SetItem(m, d, qk, ql)
	a = m.M
	if qm < hn {
		D = hn
		goto h
	}
	hp = 0
	hq = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[69])))
	qo = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[93])))
	qp = m.Env.PyDict_SetItem(m, d, qn, qo)
	a = m.M
	if qp < hp {
		D = hp
		goto h
	}
	hr = 0
	hs = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[70])))
	qr = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[93])))
	qs = m.Env.PyDict_SetItem(m, d, qq, qr)
	a = m.M
	if qs < hr {
		D = hr
		goto h
	}
	ht = 0
	hu = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[102])))
	qu = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[103])))
	qv = m.Env.PyDict_SetItem(m, d, qt, qu)
	a = m.M
	if qv < ht {
		D = ht
		goto h
	}
	hv = 0
	hw = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[104])))
	qx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[105])))
	qy = m.Env.PyDict_SetItem(m, d, qw, qx)
	a = m.M
	if qy < hv {
		D = hv
		goto h
	}
	hx = 0
	hy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[106])))
	qA = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[107])))
	qB = m.Env.PyDict_SetItem(m, d, qz, qA)
	a = m.M
	if qB < hx {
		o = hx
		goto c
	}
	hz = 0
	hA = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[108])))
	qD = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[109])))
	qE = m.Env.PyDict_SetItem(m, d, qC, qD)
	a = m.M
	if qE < hz {
		o = hz
		goto c
	}
	hB = 0
	hC = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[58])))
	qG = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[93])))
	qH = m.Env.PyDict_SetItem(m, d, qF, qG)
	a = m.M
	if qH < hB {
		o = hB
		goto c
	}
	hD = 0
	hE = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[110])))
	qJ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[111])))
	qK = m.Env.PyDict_SetItem(m, d, qI, qJ)
	a = m.M
	if qK < hD {
		o = hD
		goto c
	}
	hF = 0
	hG = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[112])))
	qM = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[113])))
	qN = m.Env.PyDict_SetItem(m, d, qL, qM)
	a = m.M
	if qN < hF {
		o = hF
		goto c
	}
	hH = 0
	hI = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[62])))
	qP = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[93])))
	qQ = m.Env.PyDict_SetItem(m, d, qO, qP)
	a = m.M
	if qQ < hH {
		o = hH
		goto c
	}
	hJ = 0
	hK = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[71])))
	qS = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[114])))
	qT = m.Env.PyDict_SetItem(m, d, qR, qS)
	a = m.M
	if qT < hJ {
		o = hJ
		goto c
	}
	hL = 0
	hM = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[63])))
	qV = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[115])))
	qW = m.Env.PyDict_SetItem(m, d, qU, qV)
	a = m.M
	if qW < hL {
		o = hL
		goto c
	}
	hN = 0
	hO = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[64])))
	qY = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[116])))
	qZ = m.Env.PyDict_SetItem(m, d, qX, qY)
	a = m.M
	if qZ < hN {
		o = hN
		goto c
	}
	hP = 0
	hQ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[65])))
	q1 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[117])))
	q2 = m.Env.PyDict_SetItem(m, d, q0, q1)
	a = m.M
	if q2 < hP {
		o = hP
		goto c
	}
	hR = 0
	hS = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[66])))
	q4 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[118])))
	q5 = m.Env.PyDict_SetItem(m, d, q3, q4)
	a = m.M
	if q5 < hR {
		o = hR
		goto c
	}
	hT = 0
	hU = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[67])))
	q7 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[118])))
	q8 = m.Env.PyDict_SetItem(m, d, q6, q7)
	a = m.M
	if q8 < hT {
		o = hT
		goto c
	}
	hV = 0
	hW = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[68])))
	ra = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[119])))
	rb = m.Env.PyDict_SetItem(m, d, q9, ra)
	a = m.M
	if rb < hV {
		o = hV
		goto c
	}
	hX = 0
	hY = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[72])))
	rd = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[93])))
	re = m.Env.PyDict_SetItem(m, d, rc, rd)
	a = m.M
	if re < hX {
		o = hX
		goto c
	}
	hZ = 0
	h0 = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[120])))
	rg = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[93])))
	rh = m.Env.PyDict_SetItem(m, d, rf, rg)
	a = m.M
	if rh < hZ {
		o = hZ
		goto c
	}
	h1 = 0
	h2 = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[121])))
	rj = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[122])))
	rk = m.Env.PyDict_SetItem(m, d, ri, rj)
	a = m.M
	if rk < h1 {
		o = h1
		goto c
	}
	h3 = 0
	h4 = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[75])))
	rm = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[93])))
	rn = m.Env.PyDict_SetItem(m, d, rl, rm)
	a = m.M
	if rn < h3 {
		o = h3
		goto c
	}
	h5 = 0
	h6 = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[123])))
	rp = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[93])))
	rq = m.Env.PyDict_SetItem(m, d, ro, rp)
	a = m.M
	if rq < h5 {
		o = h5
		goto c
	}
	h7 = 0
	h8 = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[124])))
	rs = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[125])))
	rt = m.Env.PyDict_SetItem(m, d, rr, rs)
	a = m.M
	if rt < h7 {
		o = h7
		goto c
	}
	h9 = 0
	ia = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[126])))
	rv = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[127])))
	rw = m.Env.PyDict_SetItem(m, d, ru, rv)
	a = m.M
	if rw < h9 {
		o = h9
		goto c
	}
	ib = 0
	ic = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[128])))
	ry = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[93])))
	rz = m.Env.PyDict_SetItem(m, d, rx, ry)
	a = m.M
	if rz < ib {
		o = ib
		goto c
	}
	id = 0
	ie = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[129])))
	rB = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[130])))
	rC = m.Env.PyDict_SetItem(m, d, rA, rB)
	a = m.M
	if rC < id {
		o = id
		goto c
	}
	ig = 0
	ih = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[76])))
	rE = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[93])))
	rF = m.Env.PyDict_SetItem(m, d, rD, rE)
	a = m.M
	if rF < ig {
		o = ig
		goto c
	}
	ii = 0
	ij = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[77])))
	rH = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[131])))
	rI = m.Env.PyDict_SetItem(m, d, rG, rH)
	a = m.M
	if rI < ii {
		o = ii
		goto c
	}
	ik = 0
	il = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[78])))
	rK = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[93])))
	rL = m.Env.PyDict_SetItem(m, d, rJ, rK)
	a = m.M
	if rL < ik {
		o = ik
		goto c
	}
	im = 0
	in = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[132])))
	rN = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[93])))
	rO = m.Env.PyDict_SetItem(m, d, rM, rN)
	a = m.M
	if rO < im {
		o = im
		goto c
	}
	io = 0
	ip = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[79])))
	rQ = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[133])))
	rR = m.Env.PyDict_SetItem(m, d, rP, rQ)
	a = m.M
	if rR < io {
		o = io
		goto c
	}
	iq = 0
	ir = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[80])))
	rT = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[93])))
	rU = m.Env.PyDict_SetItem(m, d, rS, rT)
	a = m.M
	if rU < iq {
		o = iq
		goto c
	}
	is = 0
	it = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[81])))
	rW = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[93])))
	rX = m.Env.PyDict_SetItem(m, d, rV, rW)
	a = m.M
	if rX < is {
		o = is
		goto c
	}
	iu = 0
	iv = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[82])))
	rZ = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[93])))
	r0 = m.Env.PyDict_SetItem(m, d, rY, rZ)
	a = m.M
	if r0 < iu {
		o = iu
		goto c
	}
	iw = 0
	ix = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[83])))
	r2 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[93])))
	r3 = m.Env.PyDict_SetItem(m, d, r1, r2)
	a = m.M
	if r3 < iw {
		o = iw
		goto c
	}
	iy = 0
	iz = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[84])))
	r5 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[93])))
	r6 = m.Env.PyDict_SetItem(m, d, r4, r5)
	a = m.M
	if r6 < iy {
		o = iy
		goto c
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r8 = m.G10
	r9 = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[134])))
	if r7 != r8 {
		goto bD
	}
	sa = m.Env.PyDict_SetItem(m, j, iA, d)
	a = m.M
	iB = sa
bE:
	iC = 0
	if iB < iC {
		o = iC
		goto c
	}
	iD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iD {
		goto az
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iE
	if iE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	sc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sd = m.G10
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[135])))
	iH = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[136])))
	if sc != sd {
		goto bF
	}
	se = m.Env.PyDict_SetItem(m, j, iH, iG)
	a = m.M
	iI = se
bG:
	cE = 0
	if cE <= iI {
		goto bH
	}
	k = 65
	l = j
	n = cE
	goto b
bD:
	sb = m.Env.PyObject_SetItem(m, j, iA, d)
	a = m.M
	iB = sb
	goto bE
bF:
	sf = m.Env.PyObject_SetItem(m, j, iH, iG)
	a = m.M
	iI = sf
	goto bG
bH:
	bn = 140
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		k = bn
		l = j
		n = cE
		goto b
	}
	cF = 0
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[137])))
	si = m.G12
	sj = m.Env.PyDict_SetItem(m, H, sh, si)
	a = m.M
	if !(cF <= sj) {
		g = bn
		f = j
		e = H
		h = 0
		i = cF
		goto a
	}
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		g = bn
		f = j
		e = H
		h = 0
		i = cF
		goto a
	}
	iJ = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[38])))
	sl = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[138])))
	sm = m.Env.PyDict_SetItem(m, S, sk, sl)
	a = m.M
	if sm < 0 {
		goto r
	}
	iK = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[137])))
	so = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[93])))
	sp = m.Env.PyDict_SetItem(m, S, sn, so)
	a = m.M
	if sp < 0 {
		goto r
	}
	bo = m.G1
	iL = 0
	sq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[139])))
	sr = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[87])))
	ss = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	st = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[140])))
	T = Fn1278(m, bo+658032, iL, sq, sr, ss, st)
	a = m.M
	if T == iL {
		goto r
	}
	su = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = H
	iM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iM {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = iM + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = S
	iN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iN {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = iN + 1
bJ:
	iO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iO {
		goto aA
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iP
	if iP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aA:
	iQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iQ {
		goto aB
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iR
	if iR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aB:
	sv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sw = m.G10
	sx = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[141])))
	if sv != sw {
		goto bK
	}
	sy = m.Env.PyDict_SetItem(m, j, iS, T)
	a = m.M
	iT = sy
bL:
	iU = 0
	if iU <= iT {
		goto bM
	}
	g = bn
	f = j
	e = 0
	h = T
	i = iU
	goto a
bK:
	sz = m.Env.PyObject_SetItem(m, j, iS, T)
	a = m.M
	iT = sz
	goto bL
bM:
	iV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iV {
		goto aC
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iW
	if iW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aC:
	bp = 147
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		A = bp
		B = j
		goto g
	}
	iX = 0
	iY = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[142])))
	sB = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[143])))
	sC = m.Env.PyDict_SetItem(m, G, sA, sB)
	a = m.M
	if sC < iX {
		cW = iX
		goto s
	}
	iZ = 0
	i0 = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[144])))
	sE = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[145])))
	sF = m.Env.PyDict_SetItem(m, G, sD, sE)
	a = m.M
	if sF < iZ {
		cW = iZ
		goto s
	}
	i1 = 0
	i2 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[146])))
	sH = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[145])))
	sI = m.Env.PyDict_SetItem(m, G, sG, sH)
	a = m.M
	if sI < i1 {
		cW = i1
		goto s
	}
	i3 = 0
	i4 = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[147])))
	sK = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[29])))
	sL = m.Env.PyDict_SetItem(m, G, sJ, sK)
	a = m.M
	if sL < i3 {
		goto M
	}
	bq = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[148])))
	sN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[87])))
	sO = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[1])))
	sP = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[149])))
	ah = Fn1278(m, bq+658048, 2, sM, sN, sO, sP)
	a = m.M
	if ah == 0 {
		goto M
	}
	sQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = G
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = br + 1
	if br == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	ax = Fn1279(m, ah)
	a = m.M
	if ax == 0 {
		bL = bp
		bM = ah
		goto n
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i5 {
		goto aD
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i6
	if i6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aD:
	sR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sS = m.G10
	sT = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[150])))
	if sR != sS {
		goto bN
	}
	sU = m.Env.PyDict_SetItem(m, j, i7, ax)
	a = m.M
	i8 = sU
bO:
	i9 = 0
	if i9 <= i8 {
		goto bP
	}
	g = bp
	f = j
	e = 0
	h = ax
	i = i9
	goto a
bN:
	sV = m.Env.PyObject_SetItem(m, j, i7, ax)
	a = m.M
	i8 = sV
	goto bO
bP:
	ja = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ja {
		goto aE
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jb
	if jb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aE:
	b1 = 0
	jc = 192
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[22])))
	U = Fn1276(m, sX)
	a = m.M
	if U == b1 {
		bL = jc
		bM = b1
		goto n
	}
	sY = m.G12
	if U == sY {
		goto aF
	}
	sZ = m.G11
	if U == sZ {
		goto aF
	}
	s0 = m.G5
	if U != s0 {
		goto bQ
	}
aF:
	s1 = m.G12
	jf = base.B2i32(U == s1)
bR:
	jg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jg {
		goto aG
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jh
	if jh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aG:
	if jf != 0 {
		goto p
	}
	cG = 194
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		bL = cG
		bM = b1
		goto n
	}
	ji = 0
	jj = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[151])))
	s3 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[152])))
	s4 = m.Env.PyDict_SetItem(m, Y, s2, s3)
	a = m.M
	if s4 < ji {
		cV = ji
		goto t
	}
	jk = 0
	jl = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[147])))
	s6 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[23])))
	s7 = m.Env.PyDict_SetItem(m, Y, s5, s6)
	a = m.M
	if s7 < jk {
		cV = jk
		goto t
	}
	cH = 0
	bs = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[153])))
	s9 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[87])))
	ta = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	tb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[154])))
	Z = Fn1278(m, bs+658064, cH, s8, s9, ta, tb)
	a = m.M
	if Z == cH {
		cV = cH
		goto t
	}
	tc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = Y
	bt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bt {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bt + 1
	if bt == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	td = *(*int32)(unsafe.Add(a, uint32(j)+4))
	te = m.G10
	tf = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[155])))
	if td != te {
		goto bS
	}
	tg = m.Env.PyDict_SetItem(m, j, jm, Z)
	a = m.M
	jn = tg
bT:
	jo = 0
	if jo <= jn {
		goto bU
	}
	g = cG
	f = j
	e = jo
	h = 0
	i = Z
	goto a
bQ:
	jd = 0
	je = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if jd <= je {
		jf = je
		goto bR
	}
	g = jc
	f = j
	e = jd
	h = U
	i = 0
	goto a
p:
	cI = 203
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		bL = cI
		bM = b1
		goto n
	}
	jr = 0
	js = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[91])))
	tj = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[92])))
	tk = m.Env.PyDict_SetItem(m, aa, ti, tj)
	a = m.M
	if tk < jr {
		cU = jr
		goto u
	}
	jt = 0
	ju = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[147])))
	tm = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[156])))
	tn = m.Env.PyDict_SetItem(m, aa, tl, tm)
	a = m.M
	if tn < jt {
		cU = jt
		goto u
	}
	cJ = 0
	bu = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[157])))
	tp = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[87])))
	tq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
	tr = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[158])))
	ab = Fn1278(m, bu+658080, cJ, to, tp, tq, tr)
	a = m.M
	if ab == cJ {
		cU = cJ
		goto u
	}
	ts = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = aa
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bv {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bv + 1
	if bv == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bv
	if bv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
x:
	tt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tu = m.G10
	tv = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[159])))
	if tt != tu {
		goto bV
	}
	tw = m.Env.PyDict_SetItem(m, j, jv, ab)
	a = m.M
	jw = tw
bW:
	jx = 0
	if jx <= jw {
		goto bX
	}
	g = cI
	f = j
	e = 0
	h = ab
	i = jx
	goto a
bS:
	th = m.Env.PyObject_SetItem(m, j, jm, Z)
	a = m.M
	jn = th
	goto bT
bU:
	jp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jp {
		goto p
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jq
	if jq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto p
bV:
	tx = m.Env.PyObject_SetItem(m, j, jv, ab)
	a = m.M
	jw = tx
	goto bW
bX:
	jy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jy {
		goto aH
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jz
	if jz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	cK = 0
	jA = 230
	bw = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[160])))
	tz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[87])))
	tA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	tB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[161])))
	ai = Fn1278(m, bw+658096, cK, ty, tz, tA, tB)
	a = m.M
	if ai == cK {
		bL = jA
		bM = cK
		goto n
	}
	tC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	tD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tE = m.G10
	tF = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[162])))
	if tD != tE {
		goto bY
	}
	tG = m.Env.PyDict_SetItem(m, j, jB, ai)
	a = m.M
	jC = tG
bZ:
	jD = 0
	if jD <= jC {
		goto b0
	}
	g = jA
	f = j
	e = 0
	h = ai
	i = jD
	goto a
bY:
	tH = m.Env.PyObject_SetItem(m, j, jB, ai)
	a = m.M
	jC = tH
	goto bZ
b0:
	jE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jE {
		goto aI
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jF
	if jF != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	jG = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[86])))
	tJ = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[4])))
	ay = Fn1280(m, tI, tJ, j)
	a = m.M
	if ay == 0 {
		k = 62
		l = j
		n = 0
		goto b
	}
	tK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	jH = 0
	jI = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[1])))
	tM = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[86])))
	tN = m.Env.PyDict_SetItem(m, tL, tM, ay)
	a = m.M
	if !(jH <= tN) {
		g = 62
		f = j
		e = 0
		h = ay
		i = jH
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jJ {
		goto aJ
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jK
	if jK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aJ:
	jL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jL {
		goto aK
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jM
	if jM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aK:
	cL = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[163])))
	tP = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[87])))
	tQ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[164])))
	p = Fn1277(m, tO, tP, tQ)
	a = m.M
	if p == 0 {
		u = 235
		goto d
	}
	cM = 238
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		A = cM
		B = p
		goto g
	}
	jN = 0
	jO = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[165])))
	tS = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[86])))
	tT = m.Env.PyDict_SetItem(m, aj, tR, tS)
	a = m.M
	if tT < jN {
		lx = jN
		goto N
	}
	cN = 0
	bx = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[166])))
	tV = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[87])))
	tW = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[1])))
	tX = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[167])))
	ac = Fn1278(m, bx+658112, cN, tU, tV, tW, tX)
	a = m.M
	if ac == cN {
		lx = cN
		goto N
	}
	tY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = aj
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
	if by == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
y:
	tZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	t0 = m.G10
	t1 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[141])))
	if tZ != t0 {
		goto b1
	}
	t2 = m.Env.PyDict_SetItem(m, p, jP, ac)
	a = m.M
	jQ = t2
b2:
	jR = 0
	if jR <= jQ {
		goto b3
	}
	g = cM
	f = p
	e = jR
	h = 0
	i = ac
	goto a
b1:
	t3 = m.Env.PyObject_SetItem(m, p, jP, ac)
	a = m.M
	jQ = t3
	goto b2
b3:
	jS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jS {
		goto aL
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jT
	if jT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	bz = 241
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		A = bz
		B = p
		goto g
	}
	jU = 0
	jV = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[147])))
	t5 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[86])))
	t6 = m.Env.PyDict_SetItem(m, ad, t4, t5)
	a = m.M
	if !(jU <= t6) {
		g = bz
		f = p
		e = ad
		h = 0
		i = jU
		goto a
	}
	jW = 0
	bA = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[168])))
	t8 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[87])))
	t9 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	ua = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[169])))
	az = Fn1278(m, bA+658128, jW, t7, t8, t9, ua)
	a = m.M
	if az == 0 {
		g = bz
		f = p
		e = ad
		h = 0
		i = jW
		goto a
	}
	ub = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ad
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bB {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bB + 1
	if bB == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bB
	if bB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jX
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = Fn1281(m, ud, b+52, -2147483647)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jY {
		goto aM
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jZ
	if jZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aM:
	if aA == 0 {
		bb = bz
		bc = p
		bd = jX
		goto k
	}
	ue = *(*int32)(unsafe.Add(a, uint32(p)+4))
	uf = m.G10
	ug = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[171])))
	if ue != uf {
		goto b4
	}
	uh = m.Env.PyDict_SetItem(m, p, j0, aA)
	a = m.M
	j1 = uh
b5:
	j2 = 0
	if j2 <= j1 {
		goto b6
	}
	g = bz
	f = p
	e = j2
	h = 0
	i = aA
	goto a
b4:
	ui = m.Env.PyObject_SetItem(m, p, j0, aA)
	a = m.M
	j1 = ui
	goto b5
b6:
	j3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < j3 {
		goto aN
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = j4
	if j4 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aN:
	cO = 0
	a5 = 245
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[47])))
	ak = Fn1276(m, uk)
	a = m.M
	if ak == cO {
		bb = a5
		bc = p
		bd = cO
		goto k
	}
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		g = a5
		f = p
		e = 0
		h = ak
		i = cO
		goto a
	}
	j5 = 0
	j6 = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[165])))
	um = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[172])))
	un = m.Env.PyDict_SetItem(m, ae, ul, um)
	a = m.M
	if !(j5 <= un) {
		g = a5
		f = p
		e = ae
		h = ak
		i = j5
		goto a
	}
	j7 = 0
	bC = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[173])))
	up = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[87])))
	uq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	ur = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[174])))
	aB = Fn1278(m, bC+658144, j7, uo, up, uq, ur)
	a = m.M
	if aB == 0 {
		g = a5
		f = p
		e = ae
		h = ak
		i = j7
		goto a
	}
	us = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = ae
	bD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bD {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bD + 1
	if bD == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bD
	if bD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = Fn1281(m, ak, b+52, -2147483647)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j8 {
		goto aO
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j9
	if j9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aO:
	ka = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ka {
		goto aP
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kb
	if kb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	if aC == 0 {
		A = a5
		B = p
		goto g
	}
	ut = *(*int32)(unsafe.Add(a, uint32(p)+4))
	uu = m.G10
	uv = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[175])))
	if ut != uu {
		goto b7
	}
	uw = m.Env.PyDict_SetItem(m, p, kc, aC)
	a = m.M
	kd = uw
b8:
	ke = 0
	if ke <= kd {
		goto b9
	}
	g = a5
	f = p
	e = ke
	h = 0
	i = aC
	goto a
b7:
	ux = m.Env.PyObject_SetItem(m, p, kc, aC)
	a = m.M
	kd = ux
	goto b8
b9:
	kf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kf {
		goto aQ
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kg
	if kg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aQ:
	kh = 235
	ki = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[163])))
	uz = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[4])))
	aD = Fn1280(m, uy, uz, p)
	a = m.M
	if aD == 0 {
		A = kh
		B = p
		goto g
	}
	uA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	kj = 0
	kk = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[1])))
	uC = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[163])))
	uD = m.Env.PyDict_SetItem(m, uB, uC, aD)
	a = m.M
	if !(kj <= uD) {
		g = kh
		f = p
		e = kj
		h = 0
		i = aD
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kl {
		goto aR
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = km
	if km != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aR:
	kn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kn {
		goto aS
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ko
	if ko != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[34])))
	a6 = Fn1276(m, uF)
	a = m.M
	if a6 == 0 {
		u = 261
		goto d
	}
	z = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kp
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	b2 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	V = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = uG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	uH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = uH
	uI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = uI
	kq = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kq
	uJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = uJ
	kr = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kr
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kr
	uK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = uK
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
	uL = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = uL
	uM = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = uM
	aE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[183])))
	if aE == kp {
		kx = a6
		goto ca
	}
	ks = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ks {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ks + 1
cb:
	a7 = m.Env.PyObject_Vectorcall(m, a6, b+48|4, int32(-2147483648), aE)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kt {
		goto aT
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ku
	if ku != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aT:
	kv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kv {
		goto aU
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kw
	if kw != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aU:
	if a7 != 0 {
		goto cc
	}
	kx = 0
ca:
	be = 261
	bf = kx
	goto m
cc:
	ky = 0
	kz = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[1])))
	uO = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[184])))
	uP = m.Env.PyDict_SetItem(m, uN, uO, a7)
	a = m.M
	if !(ky <= uP) {
		k = 261
		l = a7
		n = ky
		goto b
	}
	kA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kA {
		goto aV
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kB
	if kB != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aV:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		u = 314
		goto d
	}
	kC = 0
	cP = 314
	kD = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[38])))
	uR = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[34])))
	uS = m.Env.PyDict_SetItem(m, J, uQ, uR)
	a = m.M
	if uS < kC {
		bb = cP
		bc = J
		bd = kC
		goto k
	}
	kE = 0
	kF = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[147])))
	uU = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[34])))
	uV = m.Env.PyDict_SetItem(m, J, uT, uU)
	a = m.M
	if uV < kE {
		bb = cP
		bc = J
		bd = kE
		goto k
	}
	cQ = 0
	bE = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[185])))
	uX = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[87])))
	uY = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	uZ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[186])))
	al = Fn1278(m, bE+658160, cQ, uW, uX, uY, uZ)
	a = m.M
	if al == cQ {
		bb = cP
		bc = J
		bd = cQ
		goto k
	}
	u0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = J
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bF + 1
	if bF == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	kG = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[1])))
	u2 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[185])))
	u3 = m.Env.PyDict_SetItem(m, u1, u2, al)
	a = m.M
	if !(0 <= u3) {
		aF = 314
		aG = al
		goto l
	}
	kH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kH {
		goto aW
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kI
	if kI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aW:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		u = 335
		goto d
	}
	cR = 335
	kJ = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[38])))
	u5 = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[138])))
	u6 = m.Env.PyDict_SetItem(m, K, u4, u5)
	a = m.M
	if !(0 <= u6) {
		aF = cR
		aG = K
		goto l
	}
	kK = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[147])))
	u8 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[34])))
	u9 = m.Env.PyDict_SetItem(m, K, u7, u8)
	a = m.M
	if !(0 <= u9) {
		aF = cR
		aG = K
		goto l
	}
	bG = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[187])))
	vb = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[87])))
	vc = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[1])))
	vd = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[188])))
	am = Fn1278(m, bG+658176, 0, va, vb, vc, vd)
	a = m.M
	if am == 0 {
		aF = cR
		aG = K
		goto l
	}
	ve = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = K
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH + 1
	if bH == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	kL = 0
	kM = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[1])))
	vg = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[187])))
	vh = m.Env.PyDict_SetItem(m, vf, vg, am)
	a = m.M
	if !(kL <= vh) {
		k = 335
		l = am
		n = kL
		goto b
	}
	kN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kN {
		goto aX
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kO
	if kO != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aX:
	bI = 360
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[34])))
	af = Fn1276(m, vj)
	a = m.M
	if af == 0 {
		u = bI
		goto d
	}
	vk = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[134])))
	vl = *(*int32)(unsafe.Add(a, uint32(af)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(vl)+72))
	if kQ == 0 {
		goto cd
	}
	vm = m.T0[kQ].(func(*base.Module, int32, int32) int32)(m, af, kP)
	a = m.M
	L = vm
ce:
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if L == 0 {
		goto cf
	}
	if 1073741823 < b3 {
		goto aY
	}
	kR = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kR
	if kR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aY:
	kS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kS {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = kS + 1
cg:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kT
	vo = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	a8 = m.Env.PyObject_VectorcallMethod(m, vp, b+48, int32(-2147483647), kT)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kU {
		goto D
	}
	cS = kU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cS
	if cS != 0 {
		kW = cS
		goto ch
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kV {
		goto D
	}
	kW = kV
ch:
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kX
	if kX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if a8 == 0 {
		u = bI
		goto d
	}
	a9 = m.Env.PySet_New(m, a8)
	a = m.M
	if a9 != 0 {
		goto ci
	}
	k = 360
	l = a8
	n = 0
	goto b
cd:
	vn = m.Env.PyObject_GetAttr(m, af, kP)
	a = m.M
	L = vn
	goto ce
cf:
	if 1073741823 < b3 {
		u = bI
		goto d
	}
	lw = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lw
	if lw != 0 {
		u = bI
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	u = bI
	goto d
ci:
	kY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kY {
		goto aZ
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kZ
	if kZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aZ:
	k0 = 0
	k1 = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[1])))
	vr = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[190])))
	vs = m.Env.PyDict_SetItem(m, vq, vr, a9)
	a = m.M
	if !(k0 <= vs) {
		q = 360
		r = k0
		s = a9
		goto e
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < k2 {
		goto a0
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = k3
	if k3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a0:
	x = m.Env.PySet_New(m, int32(0))
	a = m.M
	if x == 0 {
		u = 364
		goto d
	}
	W = 364
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[191])))
	vv = m.Env.PySet_Add(m, x, vu)
	a = m.M
	if !(0 <= vv) {
		q = W
		r = 0
		s = x
		goto e
	}
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[192])))
	vy = m.Env.PySet_Add(m, x, vx)
	a = m.M
	if !(0 <= vy) {
		q = W
		r = 0
		s = x
		goto e
	}
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[54])))
	vB = m.Env.PySet_Add(m, x, vA)
	a = m.M
	if !(0 <= vB) {
		q = W
		r = 0
		s = x
		goto e
	}
	vC = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[193])))
	vE = m.Env.PySet_Add(m, x, vD)
	a = m.M
	if !(0 <= vE) {
		q = W
		r = 0
		s = x
		goto e
	}
	vF = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[194])))
	vH = m.Env.PySet_Add(m, x, vG)
	a = m.M
	if !(0 <= vH) {
		q = W
		r = 0
		s = x
		goto e
	}
	vI = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[195])))
	vK = m.Env.PySet_Add(m, x, vJ)
	a = m.M
	if !(0 <= vK) {
		q = W
		r = 0
		s = x
		goto e
	}
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[196])))
	vN = m.Env.PySet_Add(m, x, vM)
	a = m.M
	if !(0 <= vN) {
		q = W
		r = 0
		s = x
		goto e
	}
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[197])))
	vQ = m.Env.PySet_Add(m, x, vP)
	a = m.M
	if !(0 <= vQ) {
		q = W
		r = 0
		s = x
		goto e
	}
	vR = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[198])))
	vT = m.Env.PySet_Add(m, x, vS)
	a = m.M
	if !(0 <= vT) {
		q = W
		r = 0
		s = x
		goto e
	}
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[199])))
	vW = m.Env.PySet_Add(m, x, vV)
	a = m.M
	if !(0 <= vW) {
		q = W
		r = 0
		s = x
		goto e
	}
	k4 = 0
	k5 = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[1])))
	vY = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[200])))
	vZ = m.Env.PyDict_SetItem(m, vX, vY, x)
	a = m.M
	if !(k4 <= vZ) {
		q = 363
		r = k4
		s = x
		goto e
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k6 {
		goto a1
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = k7
	if k7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a1:
	y = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if y == 0 {
		u = 376
		goto d
	}
	X = 376
	k8 = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[201])))
	v1 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[81])))
	v2 = m.Env.PyDict_SetItem(m, y, v0, v1)
	a = m.M
	if !(0 <= v2) {
		q = X
		r = 0
		s = y
		goto e
	}
	k9 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[202])))
	v4 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[60])))
	v5 = m.Env.PyDict_SetItem(m, y, v3, v4)
	a = m.M
	if !(0 <= v5) {
		q = X
		r = 0
		s = y
		goto e
	}
	la = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[203])))
	v7 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[59])))
	v8 = m.Env.PyDict_SetItem(m, y, v6, v7)
	a = m.M
	if !(0 <= v8) {
		q = X
		r = 0
		s = y
		goto e
	}
	lb = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[204])))
	wa = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[61])))
	wb = m.Env.PyDict_SetItem(m, y, v9, wa)
	a = m.M
	if !(0 <= wb) {
		q = X
		r = 0
		s = y
		goto e
	}
	lc = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[205])))
	wd = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[108])))
	we = m.Env.PyDict_SetItem(m, y, wc, wd)
	a = m.M
	if !(0 <= we) {
		q = X
		r = 0
		s = y
		goto e
	}
	ld = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[206])))
	wg = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[73])))
	wh = m.Env.PyDict_SetItem(m, y, wf, wg)
	a = m.M
	if !(0 <= wh) {
		q = X
		r = 0
		s = y
		goto e
	}
	le = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[207])))
	wj = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[74])))
	wk = m.Env.PyDict_SetItem(m, y, wi, wj)
	a = m.M
	if !(0 <= wk) {
		q = X
		r = 0
		s = y
		goto e
	}
	lf = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[208])))
	wm = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[69])))
	wn = m.Env.PyDict_SetItem(m, y, wl, wm)
	a = m.M
	if !(0 <= wn) {
		q = X
		r = 0
		s = y
		goto e
	}
	lg = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[209])))
	wp = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[110])))
	wq = m.Env.PyDict_SetItem(m, y, wo, wp)
	a = m.M
	if !(0 <= wq) {
		q = X
		r = 0
		s = y
		goto e
	}
	lh = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[210])))
	ws = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[72])))
	wt = m.Env.PyDict_SetItem(m, y, wr, ws)
	a = m.M
	if !(0 <= wt) {
		q = X
		r = 0
		s = y
		goto e
	}
	li = 0
	lj = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[1])))
	wv = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[211])))
	ww = m.Env.PyDict_SetItem(m, wu, wv, y)
	a = m.M
	if !(li <= ww) {
		q = 375
		r = li
		s = y
		goto e
	}
	lk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lk {
		goto a2
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ll
	if ll != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a2:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		u = 389
		goto d
	}
	cT = 389
	lm = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[89])))
	wy = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[34])))
	wz = m.Env.PyDict_SetItem(m, N, wx, wy)
	a = m.M
	if !(0 <= wz) {
		q = cT
		r = 0
		s = N
		goto e
	}
	ln = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[147])))
	wB = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[212])))
	wC = m.Env.PyDict_SetItem(m, N, wA, wB)
	a = m.M
	if !(0 <= wC) {
		q = cT
		r = 0
		s = N
		goto e
	}
	bJ = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[213])))
	wE = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[87])))
	wF = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[1])))
	wG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[214])))
	an = Fn1278(m, bJ+658192, 0, wD, wE, wF, wG)
	a = m.M
	if an == 0 {
		q = cT
		r = 0
		s = N
		goto e
	}
	wH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = N
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bK + 1
	if bK == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	lo = 0
	lp = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[1])))
	wJ = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[213])))
	wK = m.Env.PyDict_SetItem(m, wI, wJ, an)
	a = m.M
	if !(lo <= wK) {
		k = 389
		l = an
		n = lo
		goto b
	}
	lq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lq {
		goto a3
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = lr
	if lr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a3:
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		goto i
	}
	ls = 0
	lt = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[1])))
	wM = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[215])))
	wN = m.Env.PyDict_SetItem(m, wL, wM, ba)
	a = m.M
	if !(ls <= wN) {
		k = 1
		l = ba
		n = ls
		goto b
	}
	lu = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lu {
		goto j
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lv
	if lv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto j
a8:
	wV = m.Env.PyErr_Occurred(m)
	a = m.M
	if wV != 0 {
		goto j
	}
	wW = m.G1
	wX = m.G3
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	m.Env.PyErr_SetString(m, wY, wW+44748)
	a = m.M
	goto j
ba:
	lQ = 0
	goto bb
}
func Fn2507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn2871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dG, rj, b, e, ho, rk, eB, rl, cB, hp, hq, rm, rn, ro, hr, eC int32
	var a1, rp, hs, rq, ht, rr, rs, eD, cC, hu, hv, eE, rt, dH, ru, rv int32
	var hw, hx, hy, hz, rw, eF, rx, cD, hA, hB, ry, rz, rA, hC, eG, a2 int32
	var rB, hD, rC, hE, rD, rE, a3, hF, hG, dI, rF, rG, rH, hH, hI, hJ int32
	var rI, eH, rJ, cE, hK, hL, rK, rL, rM, hM, eI, a4, rN, hN, rO, hO int32
	var rP, rQ, eJ, hP, hQ, eK, rR, dJ, rS, rT, hR, hS, hT, hU, rU, eL int32
	var rV, cF, hV, hW, rW, rX, rY, hX, eM, a5, rZ, hY, r0, hZ, r1, r2 int32
	var a6, h0, h1, eN, r3, r4, r5, h2, h3, h4, h5, r6, eO, r7, cG, h6 int32
	var h7, r8, r9, sa, h8, eP, a7, sb, h9, sc, ia, sd, se, au, ib, ic int32
	var eQ, eR, eS, id, ie, ig, ih, sf, sg, dK, eT, ii, ij, ik, il, im int32
	var in, cH, io, f, dL, ip, iq, eU, ir, is, it, sh, iu, si, iv, sj int32
	var sk, x, iw, sl, sm, ix, iy, dM, iz, sn, iA, eV, iB, iC, cI, so int32
	var sp, sq, sr, eW, iD, iE, iF, ss, st, su, dN, iG, eX, iH, iI, iJ int32
	var eY, cJ, cK, iK, iL, iM, iN, iO, iP, sv, eZ, bL, sw, e0, iQ, sx int32
	var sy, sz, e1, iR, iS, i, j, iT, iU, sA, e2, sB, cL, iV, iW, sC int32
	var sD, sE, iX, av, sF, iY, sG, iZ, sH, sI, e3, e4, i0, i1, e5, sJ int32
	var sK, bM, e6, i2, i3, e7, e8, e9, i4, i5, aF, dO, dP, sL, a8, i6 int32
	var sM, s, i7, i8, i9, ja, fa, jb, jc, dQ, o, sN, jd, sO, je, sP int32
	var sQ, W, jf, jg, jh, ji, sR, jj, sS, sT, aG, jk, sU, sV, p, sW int32
	var jl, jm, jn, jo, jp, sX, fb, jq, sY, sZ, fc, jr, s0, js, s1, jt int32
	var s2, s3, aH, fd, ju, s4, jv, s5, s6, s7, fe, s8, s9, jw, jx, jy int32
	var bN, G, t, H, aw, c, ax, k, a9, l, ba, u, bb, y, bc, w int32
	var bd, z, be, D, ay, I, az, J, aA, ta, tb, jz, q, jA, jB, jC int32
	var d, jD, jE, jF, jG, jH, jI, tc, td, bO, ff, jJ, jK, jL, te, tf int32
	var tg, th, ti, tj, tk, tl, jM, jN, tm, bf, jO, jP, jQ, jR, jS, fg int32
	var fh, tn, to, aI, tp, jT, tq, jU, tr, ts, fi, jV, jW, jX, jY, tt int32
	var fj, tu, bP, fk, tv, tw, fl, cM, jZ, j0, fm, fn, fo, j1, j2, bQ int32
	var dR, dS, tx, aJ, j3, ty, j4, j5, j6, j7, j8, j9, fp, ka, kb, kc int32
	var kd, ke, dT, kf, kg, v, kh, ki, tz, kj, tA, kk, tB, kl, tC, tD int32
	var bR, km, tE, tF, fq, cN, kn, ko, fr, fs, kp, kq, bg, dU, dV, tG int32
	var bS, tH, kr, ks, kt, ku, ft, tI, tJ, kv, r, tK, kw, tL, kx, tM int32
	var tN, bh, fu, fv, tO, tP, aK, tQ, ky, tR, kz, tS, tT, bT, kA, kB int32
	var kC, kD, kE, kF, dW, fw, tU, tV, aL, tW, kG, tX, kH, tY, tZ, fx int32
	var kI, kJ, t0, t1, bU, t2, t3, bV, fy, t4, t5, bW, fz, kK, kL, fA int32
	var fB, fC, kM, kN, cO, dX, dY, t6, kO, kP, kQ, kR, kS, fD, kT, kU int32
	var kV, kW, kX, kY, kZ, k0, k1, k2, g, t7, k3, t8, k4, t9, ua, bi int32
	var k5, fE, k6, k7, ub, fF, uc, ud, ue, uf, k8, ug, k9, uh, ui, fG int32
	var bj, uj, uk, ul, um, aM, un, la, uo, lb, up, uq, bk, ur, lc, ld int32
	var dZ, us, le, ut, fH, lf, lg, lh, li, uu, lj, uv, lk, uw, ux, bl int32
	var uy, ll, uz, lm, ln, d0, uA, uB, uC, fI, lo, lp, uD, d1, uE, uF int32
	var fJ, uG, aN, uH, lq, uI, lr, uJ, uK, aB, uL, ls, lt, uM, uN, d2 int32
	var fK, lu, lv, lw, lx, ly, cP, lz, lA, uO, uP, lB, lC, h, uQ, uR int32
	var lD, uS, uT, fL, uU, aO, uV, uW, fM, fN, lE, lF, lG, lH, lI, cQ int32
	var fO, lJ, C, lK, lL, uX, uY, uZ, u0, u1, lM, lN, u2, u3, fP, lO int32
	var u4, u5, d3, lP, lQ, d4, lR, lS, d5, lT, lU, lV, lW, n, fQ, u6 int32
	var u7, fR, u8, aP, u9, va, fS, fT, lX, lY, lZ, l3, fU, cR, l4, l5 int32
	var vb, l6, l7, bm, fV, vc, vd, ve, vf, vg, l8, l9, vh, vi, ma, d6 int32
	var mb, mc, md, vj, vk, fW, vl, aC, vm, cS, me, vn, vo, vp, vq, fX int32
	var vr, mf, mg, mh, vs, mi, vt, mj, vu, vv, aQ, cT, vw, mk, vx, vy int32
	var vz, ml, vA, vB, aR, d7, d8, fY, mm, mn, aD, vC, vD, aS, aT, vE int32
	var d9, mo, mp, mq, bX, mr, ms, vF, mt, vG, mu, vH, vI, bn, mv, vJ int32
	var fZ, vK, cU, mw, mx, vL, vM, vN, my, f0, bo, vO, mz, vP, mA, vQ int32
	var vR, bp, mB, mC, mD, mE, mF, mG, mH, mI, vS, vT, mJ, mK, K, mL int32
	var vU, mM, vV, mN, vW, vX, ea, vY, f1, mO, vZ, v0, A, f2, mP, mQ int32
	var mR, v1, mS, v2, v3, v4, v5, v6, mT, v7, cV, v8, v9, wa, mU, L int32
	var wb, mV, wc, mW, wd, we, bq, wf, wg, cW, mX, wh, wi, wj, wk, f3 int32
	var wl, br, mY, mZ, cX, f4, wm, m0, m1, f5, m2, m3, f6, m4, m5, m6 int32
	var m7, wn, aU, wo, wp, wq, R, m8, m9, na, bY, wr, ws, bZ, nb, nc int32
	var wt, wu, aV, wv, nd, ne, f7, ww, wx, wy, wz, wA, wB, nf, ng, f8 int32
	var f9, ga, gb, nh, ni, nj, wC, b0, nk, nl, nm, nn, no, np, wD, wE int32
	var gc, cY, nq, nr, gd, ge, ns, nt, eb, ec, aW, wF, nu, wG, aX, nv int32
	var cZ, wH, nw, nx, ny, nz, nA, nB, nC, nD, nE, wI, b1, nF, wJ, nG int32
	var wK, wL, wM, gf, nH, wN, wO, ed, wP, nI, wQ, nJ, wR, nK, nL, nM int32
	var nN, nO, nP, nQ, nR, nS, nT, N, O, S, T, U, V, nU, wS, wT int32
	var aY, ee, nV, wU, nW, wV, nX, wW, wX, aZ, nY, nZ, wY, n0, wZ, n1 int32
	var w0, w1, bs, w2, c0, n2, w3, n3, w4, w5, b2, n4, n5, n6, n7, gg int32
	var n8, n9, gh, oa, ob, w6, gi, oc, od, oe, gj, gk, ef, eg, of, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, og, gl, co, gm, gn, gp, gq, gr, w7, c1, w8, w9 int32
	var cp, xa, oh, oi, xb, xc, oj, ok, ol, om, gs, gt, on, oo, op, oq int32
	var cq, or, os, eh, ot, xd, a0, ou, xe, ov, ow, ox, oy, oz, oA, oB int32
	var oC, oD, oE, oF, xf, ei, gu, oG, oH, xg, oI, oJ, gv, gw, gx, ej int32
	var ek, el, oK, oL, oM, oN, gy, gz, em, en, eo, ep, eq, gA, gB, gC int32
	var gD, gE, gF, oO, oP, oQ, oR, oS, oT, gG, oU, oV, oW, oX, oY, oZ int32
	var o0, o1, gH, gI, E, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, cr, cs, ct, cu, cv, er, o2, o3, o4, o5 int32
	var o6, o7, o8, o9, pa, X, pb, gJ, pc, pd, es, pe, xh, pf, pg, xi int32
	var xj, xk, et, eu, ev, ew, ex, ph, pi, pj, pk, pl, pm, pn, po, aE int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var g0, g1, g2, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB int32
	var pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR int32
	var pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, g3, g4, F int32
	var P, Q, B, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh int32
	var qi, qj, qk, ql, qm, qn, g5, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, qo, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, bK, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, qp, qq, cw, g6, g7, g8, cx, g9, ha, hb int32
	var hc, hd, he, hf, hg, cy, hh, hi, hj, hk, hl, hm, hn, cz, cA, ey int32
	var qr, qs, ez, qt, qu, qv, qw, qx, qy, qz, qA, eA, qB, qC, qD, qE int32
	var qF, qG, qH, dp, dq, dr, ds, dt, qI, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT int32
	var qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9 int32
	var ra, rb, rc, rd, re, rf, rg int32
	var xl, xm, rh, ri int64
	var xn float64
	_, _, _, _, _, _ = sr, su, s7, vz, v5, xk
	dG = 0
	rj = m.G0
	b = rj - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dG
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto ck
	}
	eQ = dG
	eR = 0
	eS = 2195
ak:
	id = 0
	cr = eQ
	cs = eR
	ct = eS
	cu = id
	cv = id
f:
	er = 0
	o2 = cr
	o3 = cs
	o4 = ct
	o5 = er
	o6 = cu
	o7 = cv
	o8 = er
	o9 = er
	pa = er
cl:
	X = 0
	gK = o2
	gL = o3
	gM = o4
	gN = X
	gO = o5
	gP = o6
	gQ = o7
	gR = X
	gS = X
	gT = o8
	gU = o9
	gV = pa
	gW = X
	gX = X
	gY = X
	gZ = X
	g0 = X
	g1 = X
	g2 = X
al:
	pp = 0
	pq = gK
	pr = gL
	ps = gM
	pt = gN
	pu = gO
	pv = gP
	pw = gQ
	px = gR
	py = gS
	pz = gT
	pA = gU
	pB = gV
	pC = gW
	pD = gX
	pE = gY
	pF = gZ
	pG = g0
	pH = g1
	pI = g2
cm:
	pJ = pp
	pK = pq
	pL = pr
	pM = ps
	pN = pt
	pO = pu
	pP = pv
	pQ = pw
	pR = px
	pS = py
	pT = pz
	pU = pA
	pV = pB
	pW = pC
	pX = pD
	pY = pE
	pZ = pF
	p0 = pG
	p1 = pH
	p2 = pI
	p3 = 0
cn:
	p4 = 0
	cw = pJ
	g6 = pK
	g7 = pL
	g8 = pM
	cx = pN
	g9 = pO
	ha = pP
	hb = pQ
	hc = pR
	hd = pS
	he = pT
	hf = pU
	hg = pV
	cy = p4
	hh = pW
	hi = pX
	hj = pY
	hk = pZ
	hl = p0
	hm = p1
	hn = p2
	cz = p3
	cA = p4
am:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ey == 0 {
		goto p
	}
	qr = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < qr {
		goto p
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = qs
	if qs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
p:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ez == 0 {
		goto q
	}
	qt = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < qt {
		goto q
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = qu
	if qu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
q:
	if cx == 0 {
		goto r
	}
	qv = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < qv {
		goto r
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = qw
	if qw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
r:
	if cw == 0 {
		goto s
	}
	qx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < qx {
		goto s
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = qy
	if qy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
s:
	if cz == 0 {
		goto t
	}
	qz = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < qz {
		goto t
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = qA
	if qA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
t:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eA == 0 {
		goto u
	}
	qB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < qB {
		goto u
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = qC
	if qC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
u:
	if cA == 0 {
		goto v
	}
	qD = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < qD {
		goto v
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = qE
	if qE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
v:
	if cy == 0 {
		goto w
	}
	qF = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qF {
		goto w
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qG
	if qG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
w:
	qH = m.G1
	Fn2460(m, qH+70487, g8, qH+2690)
	a = m.M
	dp = g6
	dq = g7
	dr = g9
	ds = ha
	dt = hb
	qI = 0
	du = hc
	dv = hd
	dw = he
	dx = hf
	dy = hg
	dz = hh
	dA = hi
	dB = hj
	dC = hk
	dD = hl
	dE = hm
	dF = hn
co:
	if dq == 0 {
		goto x
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < qJ {
		goto x
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = qK
	if qK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
x:
	if dp == 0 {
		goto y
	}
	qL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < qL {
		goto y
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = qM
	if qM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
y:
	if ds == 0 {
		goto z
	}
	qN = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < qN {
		goto z
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = qO
	if qO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
z:
	if dt == 0 {
		goto A
	}
	qP = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < qP {
		goto A
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = qQ
	if qQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
A:
	if dw == 0 {
		goto B
	}
	qR = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < qR {
		goto B
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = qS
	if qS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
B:
	if dx == 0 {
		goto C
	}
	qT = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < qT {
		goto C
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = qU
	if qU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
C:
	if dy == 0 {
		goto D
	}
	qV = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < qV {
		goto D
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = qW
	if qW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
D:
	if dr == 0 {
		goto E
	}
	qX = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < qX {
		goto E
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = qY
	if qY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
E:
	if dC == 0 {
		goto F
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < qZ {
		goto F
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = q0
	if q0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
F:
	if du == 0 {
		goto G
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < q1 {
		goto G
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = q2
	if q2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
G:
	if dv == 0 {
		goto H
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < q3 {
		goto H
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = q4
	if q4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
H:
	if dD == 0 {
		goto I
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < q5 {
		goto I
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = q6
	if q6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
I:
	if dB == 0 {
		goto J
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < q7 {
		goto J
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = q8
	if q8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
J:
	if dE == 0 {
		goto K
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < q9 {
		goto K
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = ra
	if ra != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
K:
	if dF == 0 {
		goto L
	}
	rb = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < rb {
		goto L
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = rc
	if rc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
L:
	if dA == 0 {
		goto M
	}
	rd = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < rd {
		goto M
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = re
	if re != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
M:
	if dz == 0 {
		goto N
	}
	rf = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < rf {
		goto N
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = rg
	if rg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
N:
	m.G0 = b + 176
	return qI
g:
	qp = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < qp {
		goto an
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = qq
	if qq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
an:
	cw = c2
	g6 = c3
	g7 = c6
	g8 = c4
	cx = c5
	g9 = c7
	ha = c8
	hb = c9
	hc = da
	hd = db
	he = dc
	hf = dd
	hg = de
	cy = df
	hh = dg
	hi = dh
	hj = di
	hk = dj
	hl = dk
	hm = dl
	hn = dm
	cz = dn
	cA = do
	goto am
b:
	qo = 0
	c2 = Y
	c3 = Z
	c4 = aa
	c5 = ab
	c6 = ac
	c7 = ad
	c8 = ae
	c9 = af
	bK = ag
	da = ah
	db = ai
	dc = aj
	dd = ak
	de = al
	df = qo
	dg = am
	dh = an
	di = ao
	dj = ap
	dk = aq
	dl = ar
	dm = as
	dn = at
	do = qo
	goto g
ao:
	g5 = 0
	Y = g5
	Z = p5
	aa = p6
	ab = g5
	ac = p7
	ad = p8
	ae = p9
	af = qa
	ag = qb
	ah = qc
	ai = qd
	aj = qe
	ak = qf
	al = qg
	am = qh
	an = qi
	ao = qj
	ap = qk
	aq = ql
	ar = qm
	as = qn
	at = g5
	goto b
a:
	B = 0
	p5 = B
	p6 = P
	p7 = Q
	p8 = B
	p9 = B
	qa = B
	qb = e
	qc = B
	qd = B
	qe = B
	qf = B
	qg = B
	qh = B
	qi = B
	qj = B
	qk = B
	ql = B
	qm = B
	qn = B
	goto ao
ap:
	P = 2196
	Q = 0
	goto a
aq:
	P = 2197
	Q = dI
	goto a
ar:
	P = 2198
	Q = 0
	goto a
O:
	F = 0
	p5 = f
	p6 = g3
	p7 = e
	p8 = F
	p9 = g4
	qa = F
	qb = x
	qc = F
	qd = F
	qe = F
	qf = F
	qg = F
	qh = F
	qi = F
	qj = F
	qk = F
	ql = F
	qm = F
	qn = F
	goto ao
as:
	aE = 0
	gK = f
	gL = e
	gM = ph
	gN = pi
	gO = pj
	gP = pk
	gQ = pl
	gR = aE
	gS = aE
	gT = pm
	gU = pn
	gV = po
	gW = aE
	gX = aE
	gY = aE
	gZ = aE
	g0 = aE
	g1 = aE
	g2 = aE
	goto al
k:
	ex = 0
	ph = et
	pi = eu
	pj = ex
	pk = ev
	pl = ew
	pm = ex
	pn = ex
	po = ex
	goto as
at:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	pc = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < pc {
		goto au
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = pd
	if pd != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
au:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = es
	pe = 2202
	xh = Fn2678(m)
	a = m.M
	if xh == es {
		goto cp
	}
	et = pe
	eu = bL
	ev = es
	ew = 0
	goto k
cq:
	ie = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ie {
		goto av
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ig
	if ig != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
av:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ih
	sf = *(*int32)(unsafe.Add(a, uint32(au)+4))
	sg = m.G22
	if sf == sg {
		goto cr
	}
	im = b + 116
	in = ih
	cH = au
	io = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = in
	f = Fn2447(m, cH, im, io)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dL == 0 {
		goto P
	}
	ip = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ip {
		goto P
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = iq
	if iq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
P:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eU
	ir = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ir {
		goto aw
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = is
	if is != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aw:
	if f != 0 {
		goto ct
	}
	it = 0
	cr = it
	cs = e
	ct = ib
	cu = eU
	cv = it
	goto f
ck:
	ho = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[216])))
	eB = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[217])))
	rl = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	cB = m.Env.X_PyDict_GetItem_KnownHash(m, rk, eB, rl)
	a = m.M
	if cB == 0 {
		goto cu
	}
	hp = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hp {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hp + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	a1 = cB
cw:
	rp = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[218])))
	rq = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(rq)+72))
	if ht == 0 {
		goto cx
	}
	rr = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, a1, hs)
	a = m.M
	eD = rr
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eD
	cC = 2195
	if eD != 0 {
		goto cz
	}
	P = cC
	Q = 0
	goto a
cu:
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto ax
	}
	rm = m.G17
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = m.Env.PyErr_GivenExceptionMatches(m, hq, rn)
	a = m.M
	if ro != 0 {
		goto cA
	}
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hr
	P = 2195
	Q = hr
	goto a
ax:
	eC = Fn2463(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eC
	if eC != 0 {
		a1 = eC
		goto cw
	}
	P = 2195
	Q = 0
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
cx:
	rs = m.Env.PyObject_GetAttr(m, a1, hs)
	a = m.M
	eD = rs
	goto cy
cz:
	hu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hu {
		goto ay
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hv
	if hv != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ay:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eE
	rt = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[219])))
	rv = m.Env.PyDict_SetItem(m, e, dH, ru)
	a = m.M
	if rv < eE {
		P = cC
		Q = eE
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hw {
		goto az
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = hx
	if hx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
az:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hy
	hz = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[216])))
	eF = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[217])))
	rx = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, rw, eF, rx)
	a = m.M
	if cD == hy {
		goto cB
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < hA {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = hA + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cD
	a2 = cD
cD:
	rB = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[220])))
	rC = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(rC)+72))
	if hE == 0 {
		goto cE
	}
	rD = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, a2, hD)
	a = m.M
	a3 = rD
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a3
	if a3 == 0 {
		goto ap
	}
	hF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hF {
		goto aA
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hG
	if hG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aA:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dI
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[221])))
	rH = m.Env.PyDict_SetItem(m, e, a3, rG)
	a = m.M
	if rH < dI {
		P = cC
		Q = dI
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hH {
		goto aB
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hI
	if hI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aB:
	hJ = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[216])))
	eH = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[217])))
	rJ = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, rI, eH, rJ)
	a = m.M
	if cE == 0 {
		goto cG
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hK {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = hK + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cE
	a4 = cE
cI:
	rN = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[222])))
	rO = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(rO)+72))
	if hO == 0 {
		goto cJ
	}
	rP = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, a4, hN)
	a = m.M
	eJ = rP
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eJ
	if eJ == 0 {
		goto aq
	}
	hP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hP {
		goto aC
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hQ
	if hQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aC:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eK
	rR = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[223])))
	rT = m.Env.PyDict_SetItem(m, e, dJ, rS)
	a = m.M
	if rT < eK {
		P = cC
		Q = eK
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < hR {
		goto aD
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = hS
	if hS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aD:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hT
	hU = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[216])))
	eL = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[217])))
	rV = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, rU, eL, rV)
	a = m.M
	if cF == hT {
		goto cL
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hV {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hV + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cF
	a5 = cF
cN:
	rZ = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[224])))
	r0 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(r0)+72))
	if hZ == 0 {
		goto cO
	}
	r1 = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, a5, hY)
	a = m.M
	a6 = r1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a6
	if a6 == 0 {
		goto ar
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h0 {
		goto aE
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = h1
	if h1 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aE:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eN
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[225])))
	r5 = m.Env.PyDict_SetItem(m, e, a6, r4)
	a = m.M
	if r5 < eN {
		P = cC
		Q = eN
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h2 {
		goto aF
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = h3
	if h3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aF:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h4
	h5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[216])))
	eO = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[226])))
	r7 = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, r6, eO, r7)
	a = m.M
	if cG == h4 {
		goto cQ
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < h6 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = h6 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cG
	a7 = cG
cS:
	sb = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[227])))
	sc = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(sc)+72))
	if ia == 0 {
		goto cT
	}
	sd = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, a7, h9)
	a = m.M
	au = sd
cU:
	ib = 2201
	if au != 0 {
		goto cq
	}
	ic = ib
cV:
	eQ = 0
	eR = e
	eS = ic
	goto ak
cB:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto aG
	}
	ry = m.G17
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	rA = m.Env.PyErr_GivenExceptionMatches(m, hB, rz)
	a = m.M
	if rA != 0 {
		goto cW
	}
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hC
	P = 2196
	Q = hC
	goto a
aG:
	eG = Fn2463(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eG
	if eG == 0 {
		goto ap
	}
	a2 = eG
	goto cD
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
cE:
	rE = m.Env.PyObject_GetAttr(m, a2, hD)
	a = m.M
	a3 = rE
	goto cF
cG:
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL == 0 {
		goto aH
	}
	rK = m.G17
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = m.Env.PyErr_GivenExceptionMatches(m, hL, rL)
	a = m.M
	if rM != 0 {
		goto cX
	}
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hM
	P = 2197
	Q = hM
	goto a
aH:
	eI = Fn2463(m, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eI
	if eI == 0 {
		goto aq
	}
	a4 = eI
	goto cI
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
cJ:
	rQ = m.Env.PyObject_GetAttr(m, a4, hN)
	a = m.M
	eJ = rQ
	goto cK
cL:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW == 0 {
		goto aI
	}
	rW = m.G17
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = m.Env.PyErr_GivenExceptionMatches(m, hW, rX)
	a = m.M
	if rY != 0 {
		goto cY
	}
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hX
	P = 2198
	Q = hX
	goto a
aI:
	eM = Fn2463(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eM
	if eM == 0 {
		goto ar
	}
	a5 = eM
	goto cN
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cO:
	r2 = m.Env.PyObject_GetAttr(m, a5, hY)
	a = m.M
	a6 = r2
	goto cP
cQ:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 == 0 {
		goto aJ
	}
	r8 = m.G17
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = m.Env.PyErr_GivenExceptionMatches(m, h7, r9)
	a = m.M
	if sa != 0 {
		goto cZ
	}
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h8
	eQ = h8
	eR = e
	eS = 2201
	goto ak
aJ:
	eP = Fn2463(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eP
	if eP != 0 {
		a7 = eP
		goto cS
	}
	ic = 2201
	goto cV
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
cT:
	se = m.Env.PyObject_GetAttr(m, a7, h9)
	a = m.M
	au = se
	goto cU
cr:
	dK = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dK
	eT = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ii {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = ii + 1
c0:
	ij = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < ij {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = ij + 1
c1:
	ik = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ik {
		goto aK
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = il
	if il != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aK:
	im = b + 112
	in = dK
	cH = eT
	io = 2
	goto cs
ct:
	sh = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[228])))
	si = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(si)+72))
	if iv == 0 {
		goto c2
	}
	sj = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, l0, iu)
	a = m.M
	x = sj
c3:
	if x != 0 {
		goto c4
	}
	cr = f
	cs = e
	ct = 2202
	cu = eU
	cv = 0
	goto f
c2:
	sk = m.Env.PyObject_GetAttr(m, l0, iu)
	a = m.M
	x = sk
	goto c3
c4:
	iw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sl = m.G32
	if iw == sl {
		goto c5
	}
	sm = m.G37
	if iw != sm {
		goto c6
	}
	ix = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ix != 2 {
		cI = ix
		goto aL
	}
	iy = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < iz {
		iA = iy
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = iz + 1
	sn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	iA = sn
c7:
	eV = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(eV)))
	if iB <= 1073741823 {
		iI = iB
		iJ = dM
		eY = eV
		goto aM
	}
	cJ = dM
	cK = eV
aN:
	iK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iK {
		i = cJ
		j = cK
		goto Q
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iL
	if iL != 0 {
		i = cJ
		j = cK
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = cJ
	j = cK
Q:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iT
	iU = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[216])))
	e2 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[226])))
	sB = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cL = m.Env.X_PyDict_GetItem_KnownHash(m, sA, e2, sB)
	a = m.M
	if cL == iT {
		goto c8
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iV {
		av = cL
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = iV + 1
	av = cL
aO:
	sF = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[229])))
	sG = *(*int32)(unsafe.Add(a, uint32(av)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(sG)+72))
	if iZ == 0 {
		goto c9
	}
	sH = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, av, iY)
	a = m.M
	e3 = sH
da:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e3
	e4 = 2203
	if e3 == 0 {
		et = e4
		eu = av
		ev = i
		ew = j
		goto k
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i0 {
		goto aP
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i1
	if i1 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aP:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	sJ = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	sK = m.G22
	if sJ == sK {
		goto db
	}
	aF = 0
	dO = b + 112 | 4
	dP = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	sL = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[230])))
	if a8 == 0 {
		cr = f
		cs = e
		ct = e4
		cu = i
		cv = j
		goto f
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < i6 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = i6 + 1
dc:
	sM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	s = m.Env.PyObject_Vectorcall(m, sM, dO, dP, a8)
	a = m.M
	if aF == 0 {
		goto S
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < i7 {
		goto S
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = i8
	if i8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < i9 {
		goto aQ
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ja
	if ja != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aQ:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < jb {
		goto aR
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = jc
	if jc != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
aR:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	if s == dQ {
		cr = f
		cs = e
		ct = e4
		cu = i
		cv = j
		goto f
	}
	o = m.Env.PyList_New(m, int32(0))
	a = m.M
	if o != 0 {
		goto dd
	}
	jg = 2205
	jh = 0
de:
	o2 = f
	o3 = e
	o4 = jg
	o5 = dQ
	o6 = i
	o7 = j
	o8 = s
	o9 = jh
	pa = 0
	goto cl
df:
	iN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iN {
		goto aS
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iO
	if iO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	sv = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(sv)+112))
	bL = m.T0[eZ].(func(*base.Module, int32) int32)(m, iP)
	a = m.M
	if bL != 0 {
		goto dg
	}
	pb = 0
	goto at
aT:
	g3 = 2202
	g4 = 0
	goto O
c6:
	iM = m.Env.PyObject_GetIter(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iM
	if iM != 0 {
		goto df
	}
	goto aT
aM:
	*(*int32)(unsafe.Add(a, uint32(eY))) = iI + 1
	cJ = iJ
	cK = eY
	goto aN
dh:
	dN = *(*int32)(unsafe.Add(a, uint32(x)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < iG {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = iG + 1
di:
	eX = *(*int32)(unsafe.Add(a, uint32(x)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741824 <= iH {
		cJ = dN
		cK = eX
		goto aN
	}
	iI = iH
	iJ = dN
	eY = eX
	goto aM
aL:
	if cI < 3 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	so = m.G1
	sp = m.G26
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, so+104471, b+48)
	a = m.M
	goto aT
c5:
	iC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if iC == 2 {
		goto dh
	}
	cI = iC
	goto aL
dj:
	eW = 0
	iD = 2202
	if cI < eW {
		g3 = iD
		g4 = eW
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cI
	iE = m.G1
	if cI == 1 {
		goto dk
	}
	iF = 21106
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE + iF
	ss = m.G26
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.Env.PyErr_Format(m, st, iE+41674, b+64)
	a = m.M
	g3 = iD
	g4 = eW
	goto O
dk:
	iF = 104795
	goto dl
dg:
	sw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	e0 = m.T0[eZ].(func(*base.Module, int32) int32)(m, sw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e0
	if e0 == 0 {
		pb = 1
		goto at
	}
	iQ = 0
	sx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	sy = m.T0[eZ].(func(*base.Module, int32) int32)(m, sx)
	a = m.M
	sz = Fn2681(m, sy, 2)
	a = m.M
	if !(iQ <= sz) {
		et = 2202
		eu = bL
		ev = iQ
		ew = 0
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	iR = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < iR {
		goto aU
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = iS
	if iS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	i = bL
	j = e0
	goto Q
aV:
	cr = f
	cs = e
	ct = 2203
	cu = i
	cv = j
	goto f
c8:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW == 0 {
		goto dm
	}
	sC = m.G17
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = m.Env.PyErr_GivenExceptionMatches(m, iW, sD)
	a = m.M
	if sE == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	iX = Fn2463(m, e2)
	a = m.M
	if iX == 0 {
		goto aV
	}
	av = iX
	goto aO
c9:
	sI = m.Env.PyObject_GetAttr(m, av, iY)
	a = m.M
	e3 = sI
	goto da
db:
	bM = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bM
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < i2 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = i2 + 1
dn:
	i3 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < i3 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = i3 + 1
do:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e6
	e8 = 2
	e9 = b + 112
	i4 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < i4 {
		aF = bM
		dO = e9
		dP = e8
		goto R
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = i5
	if i5 != 0 {
		aF = bM
		dO = e9
		dP = e8
		goto R
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	aF = bM
	dO = e9
	dP = e8
	goto R
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
	ji = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ji {
		jj = W
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ji + 1
	sR = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jj = sR
dq:
	sS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sS
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jj
	sT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aG
	if aG == 0 {
		jp = W
		goto dr
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jk {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = jk + 1
ds:
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[232])))
	p = m.Env.PyObject_VectorcallMethod(m, sV, b+112, int32(-2147483647), aG)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2410(m, sW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jl {
		goto aW
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jm
	if jm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jn {
		goto aX
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jo
	if jo != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aX:
	if p != 0 {
		goto dt
	}
	jp = 0
dr:
	ph = jf
	pi = jp
	pj = dQ
	pk = i
	pl = j
	pm = s
	pn = o
	po = 0
	goto as
dd:
	sN = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[233])))
	sO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	je = *(*int32)(unsafe.Add(a, uint32(sO)+72))
	if je == 0 {
		goto du
	}
	sP = m.T0[je].(func(*base.Module, int32, int32) int32)(m, l0, jd)
	a = m.M
	W = sP
dv:
	jf = 2206
	if W != 0 {
		goto dp
	}
	jg = jf
	jh = o
	goto de
du:
	sQ = m.Env.PyObject_GetAttr(m, l0, jd)
	a = m.M
	W = sQ
	goto dv
dt:
	sX = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[234])))
	jq = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < jq {
		fc = fb
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = jq + 1
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[234])))
	fc = sZ
dw:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jr
	s0 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[235])))
	s1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(s1)+72))
	if jt == jr {
		goto dx
	}
	s2 = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, f, js)
	a = m.M
	aH = s2
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	fd = 0
	ju = 2208
	if aH == fd {
		gH = ju
		gI = fd
		goto aY
	}
	s4 = m.G5
	if aH != s4 {
		goto dz
	}
	jv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = jv + 14935
	s5 = m.G4
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_Format(m, s6, jv+104551, b)
	a = m.M
	gH = 2208
	gI = fd
aY:
	E = 0
	bt = E
	bu = gH
	bv = E
	bw = E
	bx = fc
	by = E
	bz = E
	bA = gI
	bB = E
	bC = E
	bD = E
	bE = E
	bF = E
	bG = E
	bH = E
	bI = E
	bJ = E
h:
	if bx == 0 {
		cw = bt
		g6 = f
		g7 = e
		g8 = bu
		cx = bv
		g9 = bw
		ha = i
		hb = j
		hc = by
		hd = bz
		he = s
		hf = o
		hg = p
		cy = bA
		hh = bB
		hi = bC
		hj = bD
		hk = bE
		hl = bF
		hm = bG
		hn = bH
		cz = bI
		cA = bJ
		goto am
	}
	c2 = bt
	c3 = f
	c4 = bu
	c5 = bv
	c6 = e
	c7 = bw
	c8 = i
	c9 = j
	bK = bx
	da = by
	db = bz
	dc = s
	dd = o
	de = p
	df = bA
	dg = bB
	dh = bC
	di = bD
	dj = bE
	dk = bF
	dl = bG
	dm = bH
	dn = bI
	do = bJ
	goto g
dx:
	s3 = m.Env.PyObject_GetAttr(m, f, js)
	a = m.M
	aH = s3
	goto dy
dz:
	fe = 0
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[236])))
	jw = Fn2676(m, aH, fe, s9, b+160, b+156)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jw
	if jw == fe {
		gH = ju
		gI = fe
		goto aY
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jx {
		goto aZ
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jy
	if jy != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aZ:
	bN = b + 116
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	Fn2410(m, G)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
	aw = G
	ax = fc
	a9 = G
	ba = G
	bb = G
	bc = G
	bd = G
	be = G
	ay = G
	az = G
	aA = G
	H = aw
	c = ax
	k = a9
	l = ba
	u = bb
	y = bc
	w = bd
	z = be
	D = ay
	I = az
	J = aA
l:
	ta = *(*int32)(unsafe.Add(a, uint32(b)+160))
	tb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jz = Fn2677(m, t, ta, b+164, b+168, b+172, tb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jz
	switch jz + 1 {
	case 0:
		goto dA
	case 1:
		goto dB
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if I == 0 {
		goto T
	}
	jA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jA {
		goto T
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jB
	if jB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jC
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if H == jC {
		goto U
	}
	jD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jD {
		goto U
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jE
	if jE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jF {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jF + 1
dC:
	if J == 0 {
		goto V
	}
	jG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jG {
		goto V
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jH
	if jH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tc = m.G24
	td = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[237])))
	if jI != tc {
		goto dD
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ff&1 == 0 {
		goto dE
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jJ {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = jJ + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bO
	v = bO
dG:
	kh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kh {
		goto a0
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ki
	if ki != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	tz = m.G5
	if l2 != tz {
		goto dH
	}
	r = D
dI:
	tK = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[238])))
	tL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(tL)+72))
	if kx == 0 {
		goto dJ
	}
	tM = m.T0[kx].(func(*base.Module, int32, int32) int32)(m, d, kw)
	a = m.M
	bh = tM
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bh
	fu = 2214
	fv = 0
	if bh == fv {
		gG = fu
		goto W
	}
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[217])))
	aK = Fn2441(m, tP)
	a = m.M
	if aK == 0 {
		gG = fu
		goto W
	}
	tQ = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[239])))
	tR = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(tR)+72))
	if kz == 0 {
		goto dL
	}
	tS = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, aK, ky)
	a = m.M
	bT = tS
dM:
	if bT != 0 {
		goto dN
	}
	oX = aK
	oY = fu
	oZ = w
	o0 = z
dO:
	o1 = 0
	c2 = oX
	c3 = f
	c4 = oY
	c5 = t
	c6 = e
	c7 = c
	c8 = i
	c9 = j
	bK = v
	da = d
	db = r
	dc = s
	dd = o
	de = p
	df = o1
	dg = k
	dh = l
	di = oZ
	dj = q
	dk = o0
	dl = y
	dm = u
	dn = o1
	do = fv
	goto g
a1:
	oX = 0
	oY = oU
	oZ = oV
	o0 = oW
	goto dO
W:
	oU = gG
	oV = w
	oW = z
	goto a1
a2:
	Y = 0
	Z = f
	aa = fw
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = r
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = w
	ap = q
	aq = z
	ar = y
	as = u
	at = dW
	goto b
a3:
	Y = oP
	Z = f
	aa = oQ
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = r
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = oR
	ap = q
	aq = oS
	ar = y
	as = u
	at = oT
	goto b
a4:
	oP = oO
	oQ = fw
	oR = w
	oS = z
	oT = dW
	goto a3
X:
	Y = gA
	Z = f
	aa = gB
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = gC
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = gD
	ap = q
	aq = gE
	ar = gF
	as = u
	at = 0
	goto b
m:
	gA = em
	gB = en
	gC = eo
	gD = ep
	gE = eq
	gF = y
	goto X
Y:
	oU = gy
	oV = gz
	oW = g
	goto a1
a5:
	oN = 0
	c2 = oN
	c3 = f
	c4 = oK
	c5 = t
	c6 = e
	c7 = c
	c8 = i
	c9 = j
	bK = v
	da = d
	db = r
	dc = s
	dd = o
	de = p
	df = oN
	dg = k
	dh = l
	di = oL
	dj = q
	dk = g
	dl = y
	dm = u
	dn = oM
	do = fv
	goto g
n:
	em = ej
	en = ek
	eo = r
	ep = el
	eq = g
	goto m
Z:
	Y = gv
	Z = f
	aa = gw
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = r
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = gx
	ap = q
	aq = g
	ar = h
	as = n
	at = 0
	goto b
a6:
	Y = 0
	Z = f
	aa = oI
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = r
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = oJ
	ap = q
	aq = g
	ar = h
	as = n
	at = fV
	goto b
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eh
	ot = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = xd
	a0 = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a0
	if a0 == 0 {
		oD = cq
		oE = eh
		goto dP
	}
	ou = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ou {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ou + 1
dQ:
	xe = m.Env.PyObject_Vectorcall(m, cq, or, os, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xe
	Fn2410(m, eh)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ov {
		goto a8
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ow
	if ow != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ox = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ox {
		goto a9
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = oy
	if oy != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	oz = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < oz {
		goto ba
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = oA
	if oA != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ba:
	oB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if oB != 0 {
		goto dR
	}
	oC = 0
	oD = oC
	oE = oC
dP:
	oF = 0
	xf = m.G5
	c2 = oD
	c3 = f
	c4 = fW
	c5 = t
	c6 = e
	c7 = c
	c8 = i
	c9 = j
	bK = v
	da = d
	db = r
	dc = s
	dd = o
	de = p
	df = oF
	dg = k
	dh = l
	di = xf
	dj = q
	dk = g
	dl = h
	dm = n
	dn = oE
	do = oF
	goto g
dS:
	gs = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	on = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < on {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = on + 1
dT:
	oo = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < oo {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = oo + 1
dU:
	op = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < op {
		goto bb
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oq
	if oq != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bb:
	cq = gs
	or = b + 112
	os = 2
	eh = gt
	goto a7
bc:
	Y = aC
	Z = f
	aa = ok
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = r
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = ol
	ap = q
	aq = g
	ar = h
	as = n
	at = om
	goto b
bd:
	ok = 2228
	ol = oj
	om = fV
	goto bc
be:
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[242])))
	cp = m.Env.PyUnicode_Concat(m, w9, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cp
	xa = m.G5
	if cp == 0 {
		oj = xa
		goto bd
	}
	oh = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < oh {
		goto bf
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = oi
	if oi != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bf:
	xb = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	xc = m.G22
	if xb == xc {
		goto dS
	}
	cq = aC
	or = bN
	os = -2147483647
	eh = 0
	goto a7
aa:
	Fn2410(m, gq)
	a = m.M
	Fn2410(m, gp)
	a = m.M
	w7 = m.G5
	bt = gm
	bu = gn
	bv = t
	bw = c
	bx = v
	by = d
	bz = r
	bA = mf
	bB = k
	bC = l
	bD = w7
	bE = q
	bF = g
	bG = h
	bH = n
	bI = gr
	bJ = 0
	goto h
c:
	gm = aR
	gn = cT
	gp = bX
	gq = d9
	gr = co
	goto aa
bg:
	gl = 0
	bt = gl
	bu = mO
	bv = t
	bw = c
	bx = v
	by = d
	bz = r
	bA = f1
	bB = k
	bC = K
	bD = og
	bE = q
	bF = g
	bG = h
	bH = n
	bI = gl
	bJ = gl
	goto h
d:
	bt = cd
	bu = ce
	bv = t
	bw = c
	bx = v
	by = d
	bz = r
	bA = cf
	bB = cm
	bC = cn
	bD = cg
	bE = q
	bF = ch
	bG = ci
	bH = cj
	bI = ck
	bJ = cl
	goto h
e:
	cd = 0
	ce = b3
	cf = b4
	cg = b5
	ch = b6
	ci = b7
	cj = b8
	ck = b9
	cl = ca
	cm = cb
	cn = cc
	goto d
o:
	of = 0
	b3 = mU
	b4 = ef
	b5 = eg
	b6 = g
	b7 = h
	b8 = n
	b9 = of
	ca = of
	cb = A
	cc = K
	goto e
ab:
	b3 = 2237
	b4 = gj
	b5 = gk
	b6 = g
	b7 = h
	b8 = n
	b9 = L
	ca = 0
	cb = A
	cc = K
	goto e
bh:
	cd = cX
	ce = 2239
	cf = 0
	cg = oe
	ch = g
	ci = h
	cj = n
	ck = L
	cl = R
	cm = A
	cn = K
	goto d
dV:
	b3 = nV
	b4 = 0
	b5 = N
	b6 = O
	b7 = S
	b8 = T
	b9 = l0
	ca = ee
	cb = U
	cc = V
	goto e
bi:
	gK = f
	gL = e
	gM = kf
	gN = kg
	gO = J
	gP = i
	gQ = j
	gR = H
	gS = D
	gT = s
	gU = o
	gV = p
	gW = k
	gX = l
	gY = w
	gZ = I
	g0 = z
	g1 = y
	g2 = u
	goto al
dA:
	dT = 0
	bt = dT
	bu = 2208
	bv = t
	bw = J
	bx = c
	by = H
	bz = D
	bA = dT
	bB = k
	bC = l
	bD = w
	bE = I
	bF = z
	bG = y
	bH = u
	bI = dT
	bJ = dT
	goto h
dB:
	jP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jP {
		goto bj
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jQ
	if jQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bj:
	jR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jR {
		goto bk
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jS
	if jS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bk:
	fg = 2253
	fh = 0
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[243])))
	aI = Fn2441(m, to)
	a = m.M
	if aI == fh {
		kf = fg
		kg = fh
		goto bi
	}
	tp = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[244])))
	tq = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(tq)+72))
	if jU == 0 {
		goto dW
	}
	tr = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, aI, jT)
	a = m.M
	fi = tr
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fi
	if fi != 0 {
		goto dY
	}
	pp = aI
	pq = f
	pr = e
	ps = fg
	pt = fh
	pu = J
	pv = i
	pw = j
	px = H
	py = D
	pz = s
	pA = o
	pB = p
	pC = k
	pD = l
	pE = w
	pF = I
	pG = z
	pH = y
	pI = u
	goto cm
i:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bf
	if bf != 0 {
		v = bf
		goto dG
	}
	jO = 0
	Y = jO
	Z = f
	aa = 2208
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = c
	ah = d
	ai = D
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = w
	ap = q
	aq = z
	ar = y
	as = u
	at = jO
	goto b
dZ:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if jK != 0 {
		goto d0
	}
	jN = jM
d1:
	tm = m.Env.PyLong_FromLong(m, jN+1)
	a = m.M
	bf = tm
	goto i
dD:
	tj = m.G23
	if jI != tj {
		goto d2
	}
	xn = *(*float64)(unsafe.Add(a, uint32(c)+8))
	tk = m.Env.PyFloat_FromDouble(m, base.F64_add(xn, float64(1)))
	a = m.M
	bf = tk
	goto i
dE:
	jK = ff & 2
	jL = int32(uint32(ff) >> 3)
	if jL == 1 {
		goto dZ
	}
	if jL != 2 {
		goto d3
	}
	xl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	xm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	rh = xl<<30 | xm
	if jK != 0 {
		goto d4
	}
	ri = rh
d5:
	te = m.Env.PyLong_FromLongLong(m, ri+1)
	a = m.M
	bf = te
	goto i
d3:
	tf = m.G24
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+48))
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = m.T0[th].(func(*base.Module, int32, int32) int32)(m, c, bO)
	a = m.M
	bf = ti
	goto i
d4:
	ri = 0 - rh
	goto d5
d2:
	tl = m.Env.PyNumber_Add(m, c, bO)
	a = m.M
	bf = tl
	goto i
d0:
	jN = 0 - jM
	goto d1
dW:
	ts = m.Env.PyObject_GetAttr(m, aI, jT)
	a = m.M
	fi = ts
	goto dX
dY:
	jV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jV {
		goto bl
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jW
	if jW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bl:
	jX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jX {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jX + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	jY = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tt
	fj = 0
	tu = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[246])))
	bP = m.Env.PyObject_VectorcallMethod(m, tu, b+112, int32(-2147483646), fj)
	a = m.M
	Fn2410(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fj
	if bP == 0 {
		kf = 2255
		kg = fj
		goto bi
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	tv = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	tw = m.G22
	if tv == tw {
		goto d7
	}
	bQ = 0
	dR = -2147483647
	dS = bN
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bQ
	tx = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	if aJ == 0 {
		kd = bP
		ke = bQ
		goto d8
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < j3 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j3 + 1
d9:
	ty = *(*int32)(unsafe.Add(a, uint32(b)+168))
	j4 = m.Env.PyObject_Vectorcall(m, ty, dS, dR, aJ)
	a = m.M
	Fn2410(m, bQ)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < j5 {
		goto bm
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = j6
	if j6 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bm:
	j7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < j7 {
		goto bn
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j8
	if j8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bn:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j9
	fp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ka = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < ka {
		goto bo
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = kb
	if kb != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bo:
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kc
	if j4 != 0 {
		goto ea
	}
	kd = j9
	ke = kc
d8:
	pJ = kd
	pK = f
	pL = e
	pM = fg
	pN = ke
	pO = J
	pP = i
	pQ = j
	pR = H
	pS = D
	pT = s
	pU = o
	pV = p
	pW = k
	pX = l
	pY = w
	pZ = I
	p0 = z
	p1 = y
	p2 = u
	p3 = 0
	goto cn
d7:
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jZ {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = jZ + 1
eb:
	j0 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < j0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = j0 + 1
ec:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fl
	fn = 2
	fo = b + 112
	j1 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < j1 {
		bQ = cM
		dR = fn
		dS = fo
		goto ac
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = j2
	if j2 != 0 {
		bQ = cM
		dR = fn
		dS = fo
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	bQ = cM
	dR = fn
	dS = fo
	goto ac
ea:
	dp = f
	dq = e
	dr = J
	ds = i
	dt = j
	qI = j4
	du = H
	dv = D
	dw = s
	dx = o
	dy = p
	dz = k
	dA = l
	dB = w
	dC = I
	dD = z
	dE = y
	dF = u
	goto co
bp:
	Fn2410(m, z)
	a = m.M
	t7 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[248])))
	t8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(t8)+72))
	if k4 == 0 {
		goto ed
	}
	t9 = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, d, k3)
	a = m.M
	bi = t9
ee:
	k5 = 2219
	if bi == 0 {
		gy = k5
		gz = w
		goto Y
	}
	fE = Fn2860(m, e, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fE
	if fE == 0 {
		oK = k5
		oL = w
		oM = bi
		goto a5
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < k6 {
		fF = fE
		goto ef
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = k7
	if k7 != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
eg:
	ub = *(*int32)(unsafe.Add(a, uint32(b)+168))
	fF = ub
ef:
	Fn2410(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	uc = m.G5
	if fF == uc {
		goto eh
	}
	N = fF
	O = g
	S = y
	T = u
	U = k
	V = l
j:
	nU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nU {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nU + 1
ei:
	wS = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[249])))
	aY = Fn2441(m, wT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	ee = 0
	nV = 2249
	if aY == ee {
		goto bq
	}
	wU = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[250])))
	wV = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(wV)+72))
	if nX == 0 {
		goto ej
	}
	wW = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, aY, nW)
	a = m.M
	aZ = wW
ek:
	if aZ == 0 {
		goto bq
	}
	nY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nY {
		goto br
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nZ
	if nZ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
br:
	wY = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[251])))
	wZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(wZ)+72))
	if n1 == 0 {
		goto el
	}
	w0 = m.T0[n1].(func(*base.Module, int32, int32) int32)(m, d, n0)
	a = m.M
	bs = w0
em:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bs
	if bs != 0 {
		goto en
	}
	b3 = nV
	b4 = aZ
	b5 = N
	b6 = O
	b7 = S
	b8 = T
	b9 = l0
	ca = ee
	cb = U
	cc = V
	goto e
eo:
	k2 = Fn2444(m, s, q)
	a = m.M
	if k2 != 0 {
		g = k2
		goto bp
	}
	gG = 2217
	goto W
bs:
	em = kZ
	en = k0
	eo = k1
	ep = w
	eq = z
	goto m
bt:
	kZ = kW
	k0 = kX
	k1 = kY
	goto bs
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	kj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kj {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kj + 1
ep:
	tA = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[238])))
	tB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(tB)+72))
	if kl == 0 {
		goto eq
	}
	tC = m.T0[kl].(func(*base.Module, int32, int32) int32)(m, d, kk)
	a = m.M
	bR = tC
er:
	km = 2210
	if bR != 0 {
		goto es
	}
	Y = l2
	Z = f
	aa = km
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = D
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = w
	ap = q
	aq = z
	ar = y
	as = u
	at = 0
	goto b
eq:
	tD = m.Env.PyObject_GetAttr(m, d, kk)
	a = m.M
	bR = tD
	goto er
es:
	tE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tF = m.G22
	if tE != tF {
		bg = l2
		dU = -2147483645
		dV = b + 112 | 4
		goto ad
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fq
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < kn {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = kn + 1
et:
	ko = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ko {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ko + 1
eu:
	fr = 4
	fs = b + 112
	kp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kp {
		bg = cN
		dU = fr
		dV = fs
		goto ad
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = kq
	if kq != 0 {
		bg = cN
		dU = fr
		dV = fs
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	bg = cN
	dU = fr
	dV = fs
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	tG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = tG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	bS = Fn2447(m, bg, dV, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bS
	tH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2410(m, tH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	kr = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kr {
		goto bu
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ks
	if ks != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bu:
	kt = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kt {
		goto bv
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ku
	if ku != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bv:
	if bS == 0 {
		kZ = 0
		k0 = km
		k1 = D
		goto bs
	}
	Fn2410(m, D)
	a = m.M
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ft
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[252])))
	kv = Fn2674(m, bS, tJ)
	a = m.M
	if !(ft <= kv) {
		kW = ft
		kX = 2211
		kY = bS
		goto bt
	}
	if kv != 0 {
		aw = d
		ax = v
		ay = bS
		az = q
		aA = c
		H = aw
		c = ax
		D = ay
		I = az
		J = aA
		goto l
	}
	r = bS
	goto dI
dJ:
	tN = m.Env.PyObject_GetAttr(m, d, kw)
	a = m.M
	bh = tN
	goto dK
dL:
	tT = m.Env.PyObject_GetAttr(m, aK, ky)
	a = m.M
	bT = tT
	goto dM
dN:
	kA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kA {
		goto bw
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kB
	if kB != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bw:
	kC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kC {
		goto bx
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kD
	if kD != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kE {
		goto by
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kF
	if kF != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
by:
	if bh != bT {
		goto eo
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dW
	fw = 2215
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[253])))
	aL = Fn2441(m, tV)
	a = m.M
	if aL == dW {
		goto a2
	}
	tW = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[254])))
	tX = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(tX)+72))
	if kH == 0 {
		goto ev
	}
	tY = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, aL, kG)
	a = m.M
	fx = tY
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fx
	if fx == 0 {
		oO = aL
		goto a4
	}
	kI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kI {
		goto bz
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kJ
	if kJ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bz:
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[255])))
	bU = Fn2441(m, t1)
	a = m.M
	if bU == 0 {
		goto a2
	}
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[255])))
	bV = Fn2441(m, t3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bV
	if bV == 0 {
		oO = bU
		goto a4
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	t4 = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	t5 = m.G22
	if t4 == t5 {
		goto ex
	}
	cO = 0
	dX = -2147483646
	dY = bN
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	kO = Fn2447(m, t6, dY, dX)
	a = m.M
	Fn2410(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kP {
		goto bA
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kQ
	if kQ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bA:
	kR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kR {
		goto bB
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kS
	if kS != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	kT = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < kT {
		goto bC
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = kU
	if kU != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
bC:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kV
	if kO != 0 {
		g = kO
		goto bp
	}
	kW = kV
	kX = fw
	kY = r
	goto bt
ev:
	tZ = m.Env.PyObject_GetAttr(m, aL, kG)
	a = m.M
	fx = tZ
	goto ew
ex:
	bW = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bW
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kK {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = kK + 1
ey:
	kL = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < kL {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = kL + 1
ez:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fz
	fB = 3
	fC = b + 112
	kM = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < kM {
		cO = bW
		dX = fB
		dY = fC
		goto ae
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = kN
	if kN != 0 {
		cO = bW
		dX = fB
		dY = fC
		goto ae
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
	cO = bW
	dX = fB
	dY = fC
	goto ae
ed:
	ua = m.Env.PyObject_GetAttr(m, d, k3)
	a = m.M
	bi = ua
	goto ee
eh:
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[256])))
	if ue == 0 {
		goto bD
	}
	uf = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[248])))
	ug = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(ug)+72))
	if k9 == 0 {
		goto eA
	}
	uh = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, d, k8)
	a = m.M
	fG = uh
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fG
	bj = 2221
	uj = m.G5
	if fG == 0 {
		gy = bj
		gz = uj
		goto Y
	}
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[217])))
	um = m.G5
	aM = Fn2441(m, ul)
	a = m.M
	if aM == 0 {
		gy = bj
		gz = um
		goto Y
	}
	un = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[257])))
	uo = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(uo)+72))
	if lb == 0 {
		goto eC
	}
	up = m.T0[lb].(func(*base.Module, int32, int32) int32)(m, aM, la)
	a = m.M
	bk = up
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	ur = m.G5
	if bk == 0 {
		oK = bj
		oL = ur
		oM = aM
		goto a5
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lc {
		goto bE
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ld
	if ld != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bE:
	dZ = 0
	us = *(*int32)(unsafe.Add(a, uint32(b)+168))
	le = Fn2857(m, us, bk)
	a = m.M
	ut = m.G5
	if le < dZ {
		ej = dZ
		ek = bj
		el = ut
		goto n
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lf = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < lf {
		goto bF
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = lg
	if lg != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lh {
		goto bG
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = li
	if li != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bG:
	if le != 0 {
		goto bD
	}
	uu = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[248])))
	uv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(uv)+72))
	if lk == 0 {
		goto eE
	}
	uw = m.T0[lk].(func(*base.Module, int32, int32) int32)(m, d, lj)
	a = m.M
	bl = uw
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bl
	uy = m.G5
	if bl == 0 {
		ej = dZ
		ek = bj
		el = uy
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	ll = m.Env.PyTuple_FromArray(m, b+112, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ll
	uz = m.G5
	if ll == 0 {
		ej = dZ
		ek = bj
		el = uz
		goto n
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lm {
		goto bH
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ln
	if ln != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bH:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d0
	uA = m.G52
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2495(m, uB, uC, d0, d0)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lo = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < lo {
		goto bI
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = lp
	if lp != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	uD = m.G5
	em = d0
	en = bj
	eo = r
	ep = uD
	eq = g
	goto m
bD:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[226])))
	fJ = 2223
	uG = m.G5
	aN = Fn2441(m, uF)
	a = m.M
	if aN == d1 {
		ej = d1
		ek = fJ
		el = uG
		goto n
	}
	uH = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[258])))
	uI = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(uI)+72))
	if lr == 0 {
		goto eG
	}
	uJ = m.T0[lr].(func(*base.Module, int32, int32) int32)(m, aN, lq)
	a = m.M
	aB = uJ
eH:
	uL = m.G5
	if aB != 0 {
		goto eI
	}
	oP = d1
	oQ = fJ
	oR = uL
	oS = g
	oT = aN
	goto a3
eA:
	ui = m.Env.PyObject_GetAttr(m, d, k8)
	a = m.M
	fG = ui
	goto eB
eC:
	uq = m.Env.PyObject_GetAttr(m, aM, la)
	a = m.M
	bk = uq
	goto eD
eE:
	ux = m.Env.PyObject_GetAttr(m, d, lj)
	a = m.M
	bl = ux
	goto eF
eG:
	uK = m.Env.PyObject_GetAttr(m, aN, lq)
	a = m.M
	aB = uK
	goto eH
eI:
	ls = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ls {
		goto bJ
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lt
	if lt != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bJ:
	uM = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	uN = m.G22
	if uM == uN {
		goto eJ
	}
	ly = 0
	cP = aB
	lz = -2147483647
	lA = bN
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ly
	uO = Fn2447(m, cP, lA, lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = uO
	uP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2410(m, uP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	lB = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lB {
		goto bK
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lC
	if lC != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bK:
	h = *(*int32)(unsafe.Add(a, uint32(b)+168))
	uQ = m.G5
	if h != 0 {
		goto eL
	}
	em = 0
	en = fJ
	eo = r
	ep = uQ
	eq = g
	goto m
eJ:
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d2
	fK = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < lu {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = lu + 1
eM:
	lv = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < lv {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = lv + 1
eN:
	lw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lw {
		goto bL
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lx
	if lx != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bL:
	ly = d2
	cP = fK
	lz = 2
	lA = b + 112
	goto eK
eL:
	Fn2410(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	uR = m.G5
	if h == uR {
		goto eO
	}
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lD
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[259])))
	fL = 2225
	uU = m.G5
	aO = Fn2441(m, uT)
	a = m.M
	if aO != 0 {
		goto eP
	}
	gA = lD
	gB = fL
	gC = r
	gD = uU
	gE = g
	gF = h
	goto X
bM:
	m.Env.X_Py_Dealloc(m, nN)
	a = m.M
	N = nO
	O = nP
	S = nQ
	T = nR
	U = nS
	V = nT
	goto j
bN:
	d5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if lS != 0 {
		goto eQ
	}
	if 1073741823 < d5 {
		goto bO
	}
	lT = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lT
	if lT != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bO:
	lU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lU {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lU + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
af:
	n = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2410(m, u)
	a = m.M
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fQ
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[260])))
	fR = 2226
	u8 = m.G5
	aP = Fn2441(m, u7)
	a = m.M
	if aP == fQ {
		gv = fQ
		gw = fR
		gx = u8
		goto Z
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	va = m.G22
	if u9 == va {
		goto eS
	}
	fU = 0
	cR = aP
	l4 = -2147483647
	l5 = bN
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fU
	vb = Fn2447(m, cR, l5, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = vb
	Fn2410(m, fU)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < l6 {
		goto bP
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = l7
	if l7 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bP:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	fV = 0
	vc = m.G5
	if bm == fV {
		oI = fR
		oJ = vc
		goto a6
	}
	vd = m.G12
	if bm == vd {
		goto bQ
	}
	ve = m.G11
	if bm == ve {
		goto bQ
	}
	vf = m.G5
	if bm != vf {
		goto eU
	}
bQ:
	vg = m.G12
	ma = base.B2i32(bm != vg)
	d6 = bm
eV:
	mb = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < mb {
		goto bR
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = mc
	if mc != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bR:
	md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = md
	if ma == md {
		goto eW
	}
	vj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[261])))
	fW = 2227
	vl = m.G5
	aC = Fn2441(m, vk)
	a = m.M
	if aC == 0 {
		oI = fW
		oJ = vl
		goto a6
	}
	vm = m.G1
	cS = m.Env.PyObject_Repr(m, h)
	a = m.M
	if cS != 0 {
		goto eX
	}
	me = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = me
	vn = m.G5
	ok = 2228
	ol = vn
	om = me
	goto bc
eO:
	u3 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[262])))
	lO = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < lO {
		d3 = fP
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = lO + 1
	u4 = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[262])))
	d3 = u5
eY:
	lP = m.G5
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	if lQ <= 1073741823 {
		goto eZ
	}
	N = d3
	O = g
	S = lP
	T = u
	U = k
	V = l
	goto j
eP:
	uV = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	uW = m.G22
	if uV == uW {
		goto e0
	}
	lI = -2147483647
	cQ = aO
	fO = 0
	lJ = bN
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fO
	C = Fn2447(m, cQ, lJ, lI)
	a = m.M
	Fn2410(m, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	lK = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lK {
		goto bS
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lL
	if lL != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bS:
	uX = m.G5
	if C != 0 {
		goto e2
	}
	gA = 0
	gB = fL
	gC = r
	gD = uX
	gE = g
	gF = h
	goto X
e0:
	fM = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < lE {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = lE + 1
e3:
	lF = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < lF {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = lF + 1
e4:
	lG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lG {
		goto bT
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lH
	if lH != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bT:
	lI = 2
	cQ = fM
	fO = fN
	lJ = b + 112
	goto e1
e2:
	uY = m.G12
	if C == uY {
		goto bU
	}
	uZ = m.G11
	if C == uZ {
		goto bU
	}
	u0 = m.G5
	if C != u0 {
		goto e5
	}
bU:
	u1 = m.G12
	lS = base.B2i32(C == u1)
	goto bN
e5:
	lM = 0
	lN = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	u2 = m.G5
	if lM <= lN {
		lS = lN
		goto bN
	}
	Y = C
	Z = f
	aa = fL
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = r
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = u2
	ap = q
	aq = g
	ar = h
	as = u
	at = lM
	goto b
eZ:
	d4 = m.G5
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = lR
	if lR != 0 {
		N = d3
		O = g
		S = d4
		T = u
		U = k
		V = l
		goto j
	}
	nN = d4
	nO = d3
	nP = g
	nQ = d4
	nR = u
	nS = k
	nT = l
	goto bM
eQ:
	if 1073741823 < d5 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = d5 + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	lV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lV {
		goto af
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lW
	if lW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto af
eS:
	fS = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < lX {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = lX + 1
e7:
	lY = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < lY {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = lY + 1
e8:
	lZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lZ {
		goto bV
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = l3
	if l3 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bV:
	fU = fT
	cR = fS
	l4 = 2
	l5 = b + 112
	goto eT
eU:
	l8 = 0
	l9 = m.Env.PyObject_IsTrue(m, bm)
	a = m.M
	vh = m.G5
	if l9 < l8 {
		gv = l8
		gw = fR
		gx = vh
		goto Z
	}
	vi = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ma = base.B2i32(l9 == 0)
	d6 = vi
	goto eV
eW:
	mf = 0
	mg = m.Env.PySet_New(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mg
	if mg != 0 {
		goto e9
	}
	d7 = 2231
	d8 = 0
ag:
	fY = 0
	gm = fY
	gn = d7
	gp = fY
	gq = fY
	gr = d8
	goto aa
eX:
	vo = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[263])))
	vp = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	vq = m.G25
	if vp == vq {
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = cS
		c1 = cS
		goto be
	}
	fX = Fn2783(m, cS, vo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fX
	vr = m.G5
	if fX != 0 {
		c1 = fX
		goto be
	}
	oj = vr
	goto bd
fa:
	mm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mm {
		goto bW
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mn
	if mn != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bW:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	vC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	vD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aS = aD
	aT = aD
bX:
	vE = Fn2677(m, aR, vD, b+144, b+172, b+148, vC)
	a = m.M
	switch vE + 1 {
	case 0:
		gm = aR
		gn = cT
		gp = aS
		gq = aT
		gr = aD
		goto aa
	case 1:
		goto fb
	default:
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aT == 0 {
		goto ah
	}
	mo = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mo {
		goto ah
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mp
	if mp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ah:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mq
	bX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aS == mq {
		goto ai
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mr {
		goto ai
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ms
	if ms != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ai:
	vF = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[248])))
	vG = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	mu = *(*int32)(unsafe.Add(a, uint32(vG)+72))
	if mu == 0 {
		goto fc
	}
	vH = m.T0[mu].(func(*base.Module, int32, int32) int32)(m, bX, mt)
	a = m.M
	bn = vH
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	if bn == 0 {
		co = aD
		goto c
	}
	mv = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[216])))
	fZ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[217])))
	vK = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, vJ, fZ, vK)
	a = m.M
	if cU == 0 {
		goto fe
	}
	mw = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mw {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = mw + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cU
	bo = cU
fg:
	vO = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[218])))
	vP = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(vP)+72))
	if mA == 0 {
		goto fh
	}
	vQ = m.T0[mA].(func(*base.Module, int32, int32) int32)(m, bo, mz)
	a = m.M
	bp = vQ
fi:
	if bp == 0 {
		co = aD
		goto c
	}
	mB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mB {
		goto bY
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = mC
	if mC != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bY:
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mD
	mE = Fn2858(m, bn, bp)
	a = m.M
	if mD <= mE {
		goto fj
	}
	co = bp
	goto c
e9:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mh
	vs = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[235])))
	vt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(vt)+72))
	if mj == mh {
		goto fk
	}
	vu = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, f, mi)
	a = m.M
	aQ = vu
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aQ
	cT = 2232
	if aQ != 0 {
		goto fm
	}
	d7 = cT
	d8 = 0
	goto ag
fk:
	vv = m.Env.PyObject_GetAttr(m, f, mi)
	a = m.M
	aQ = vv
	goto fl
fm:
	vw = m.G5
	if aQ == vw {
		mk = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = mk + 14935
		vx = m.G4
		vy = *(*int32)(unsafe.Add(a, uint32(vx)))
		vz = m.Env.PyErr_Format(m, vy, mk+104551, b+16)
		a = m.M
		d7 = cT
		d8 = 0
		goto ag
	}
	ml = 0
	vA = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[236])))
	aR = Fn2676(m, aQ, ml, vB, b+140, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	if aR != 0 {
		goto fa
	}
	d7 = cT
	d8 = ml
	goto ag
fb:
	mJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mJ {
		goto bZ
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mK
	if mK != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bZ:
	Fn2410(m, aT)
	a = m.M
	Fn2410(m, aS)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2410(m, l)
	a = m.M
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mL
	vU = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[264])))
	vV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(vV)+72))
	if mN == mL {
		goto fn
	}
	vW = m.T0[mN].(func(*base.Module, int32, int32) int32)(m, n, mM)
	a = m.M
	ea = vW
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ea
	vY = m.G5
	f1 = 0
	mO = 2234
	if ea == f1 {
		og = vY
		goto bg
	}
	vZ = m.G1
	v0 = m.G5
	A = Fn2795(m, vZ+806244, K, ea)
	a = m.M
	if A == 0 {
		og = v0
		goto bg
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	mP = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < mP {
		goto b0
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = mQ
	if mQ != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	mR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	v1 = m.G47
	if mR == v1 {
		goto fp
	}
	mS = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(mR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mS + 7512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v2
	v3 = m.G13
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_Format(m, v4, mS+21069, b+32)
	a = m.M
	v6 = m.G5
	mT = 0
	bt = A
	bu = mO
	bv = t
	bw = c
	bx = v
	by = d
	bz = r
	bA = f1
	bB = k
	bC = K
	bD = v6
	bE = q
	bF = g
	bG = h
	bH = n
	bI = mT
	bJ = mT
	goto h
fc:
	vI = m.Env.PyObject_GetAttr(m, bX, mt)
	a = m.M
	bn = vI
	goto fd
fe:
	mx = m.Env.PyErr_Occurred(m)
	a = m.M
	if mx == 0 {
		goto b1
	}
	vL = m.G17
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	vN = m.Env.PyErr_GivenExceptionMatches(m, mx, vM)
	a = m.M
	if vN != 0 {
		goto fq
	}
	my = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = my
	co = my
	goto c
b1:
	f0 = Fn2463(m, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f0
	if f0 == 0 {
		co = aD
		goto c
	}
	bo = f0
	goto fg
fq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b1
fh:
	vR = m.Env.PyObject_GetAttr(m, bo, mz)
	a = m.M
	bp = vR
	goto fi
fj:
	mF = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mF {
		goto b2
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = mG
	if mG != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	mH = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mH {
		goto b3
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mI
	if mI != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b3:
	if mE == 0 {
		aS = bX
		aT = d9
		goto bX
	}
	vS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vT = m.Env.PySet_Add(m, vS, d9)
	a = m.M
	if vT == 0 {
		aS = bX
		aT = d9
		goto bX
	}
	co = aD
	goto c
fn:
	vX = m.Env.PyObject_GetAttr(m, n, mM)
	a = m.M
	ea = vX
	goto fo
fp:
	Fn2410(m, k)
	a = m.M
	v7 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if v7 == 0 {
		goto fr
	}
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cV
	v8 = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[261])))
	wa = m.G5
	mU = 2236
	L = Fn2441(m, v9)
	a = m.M
	if L == cV {
		ef = cV
		eg = wa
		goto o
	}
	wb = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[265])))
	wc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mW = *(*int32)(unsafe.Add(a, uint32(wc)+72))
	if mW == 0 {
		goto fs
	}
	wd = m.T0[mW].(func(*base.Module, int32, int32) int32)(m, n, mV)
	a = m.M
	bq = wd
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bq
	wf = m.G5
	if bq == 0 {
		gj = cV
		gk = wf
		goto ab
	}
	wg = m.G1
	cW = m.Env.PyObject_Repr(m, bq)
	a = m.M
	if cW != 0 {
		goto fu
	}
	mX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mX
	wh = m.G5
	gj = mX
	gk = wh
	goto ab
fr:
	wM = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[266])))
	nH = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < nH {
		ed = gf
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = nH + 1
	wN = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[266])))
	ed = wO
fv:
	wP = m.G5
	nI = *(*int32)(unsafe.Add(a, uint32(wP)))
	if 1073741823 < nI {
		goto b4
	}
	wQ = m.G5
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(wQ))) = nJ
	if nJ != 0 {
		goto b4
	}
	wR = m.G5
	m.Env.X_Py_Dealloc(m, wR)
	a = m.M
b4:
	nK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < nK {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = nK + 1
fw:
	nL = *(*int32)(unsafe.Add(a, uint32(g)))
	if nL <= 1073741823 {
		goto fx
	}
	N = ed
	O = h
	S = h
	T = n
	U = A
	V = K
	goto j
fs:
	we = m.Env.PyObject_GetAttr(m, n, mV)
	a = m.M
	bq = we
	goto ft
fu:
	wi = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[263])))
	wj = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	wk = m.G25
	if wj != wk {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	br = cW
fz:
	mY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mY {
		goto b5
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mZ
	if mZ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
b5:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cX
	f4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f4
	wm = m.G5
	if f4 != -1 {
		goto fA
	}
	m0 = 0
	cd = cX
	ce = 2238
	cf = m0
	cg = wm
	ch = g
	ci = h
	cj = n
	ck = L
	cl = m0
	cm = A
	cn = K
	goto d
fy:
	f3 = Fn2783(m, cW, wi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f3
	wl = m.G5
	if f3 == 0 {
		gj = cV
		gk = wl
		goto ab
	}
	br = f3
	goto fz
fA:
	if f4 < 2 {
		goto fB
	}
	m1 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[267])))
	m2 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741824 <= m2 {
		aU = f5
		goto b6
	}
	m5 = f5
	m6 = m1 + 811808
	m7 = m2
fC:
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 1
	wn = *(*int32)(unsafe.Add(a, uint32(m6)))
	aU = wn
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	wo = m.G5
	if aU != wo {
		R = aU
		goto fD
	}
	wp = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[268])))
	R = wq
fD:
	m8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < m8 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = m8 + 1
fE:
	m9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < m9 {
		goto b7
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = na
	if na != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
b7:
	bY = Fn2872(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bY
	wr = m.G5
	if bY == 0 {
		oe = wr
		goto bh
	}
	ws = m.G5
	bZ = Fn2825(m, bY)
	a = m.M
	if bZ == 0 {
		oe = ws
		goto bh
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < nb {
		goto b8
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = nc
	if nc != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
b8:
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[269])))
	aV = m.Env.PyUnicode_Join(m, wu, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aV
	wv = m.G5
	if aV != 0 {
		goto fF
	}
	cd = cX
	ce = 2239
	cf = bZ
	cg = wv
	ch = g
	ci = h
	cj = n
	ck = L
	cl = R
	cm = A
	cn = K
	goto d
fB:
	m3 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[270])))
	m4 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < m4 {
		aU = f6
		goto b6
	}
	m5 = f6
	m6 = m3 + 807480
	m7 = m4
	goto fC
fF:
	nd = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < nd {
		goto b9
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ne
	if ne != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
b9:
	f7 = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ww
	wx = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = wx
	wy = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = wy
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	wz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	wA = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	wB = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	nf = wA + wz + wB + 42
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(R)+16))
	f8 = 25
	f9 = 31
	ga = 2
	gb = 7
	nh = *(*int32)(unsafe.Add(a, uint32(br)+16))
	ni = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	nj = ng<<(uint(f8)%32)>>(uint(f9)%32) + int32(uint32(ng)>>(uint(ga)%32))&gb | (nh<<(uint(f8)%32)>>(uint(f9)%32) + int32(uint32(nh)>>(uint(ga)%32))&gb) | (ni<<(uint(f8)%32)>>(uint(f9)%32) + int32(uint32(ni)>>(uint(ga)%32))&gb)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nj
	wC = m.G5
	b0 = Fn2671(m, b+112, 6, nf, nj)
	a = m.M
	if b0 == 0 {
		cd = cX
		ce = 2237
		cf = 0
		cg = wC
		ch = g
		ci = h
		cj = n
		ck = L
		cl = R
		cm = A
		cn = K
		goto d
	}
	nk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nk {
		goto ca
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nl
	if nl != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	nm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nm {
		goto cb
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = nn
	if nn != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cb:
	no = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < no {
		goto cc
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = np
	if np != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cc:
	wD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	wE = m.G22
	if wD == wE {
		goto fG
	}
	eb = -2147483647
	ec = b + 104
	aW = L
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	wF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = wF
	nu = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = wG
	aX = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	if aX != 0 {
		goto fH
	}
	nD = b0
	nE = aW
fI:
	wI = m.G5
	b3 = mU
	b4 = nD
	b5 = wI
	b6 = g
	b7 = h
	b8 = n
	b9 = nE
	ca = 0
	cb = A
	cc = K
	goto e
fG:
	gc = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gc
	cY = *(*int32)(unsafe.Add(a, uint32(L)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < nq {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = nq + 1
fJ:
	nr = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < nr {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = nr + 1
fK:
	gd = 2
	ge = b + 100
	ns = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ns {
		eb = gd
		ec = ge
		aW = cY
		goto aj
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nt
	if nt != 0 {
		eb = gd
		ec = ge
		aW = cY
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	eb = gd
	ec = ge
	aW = cY
	goto aj
fL:
	b1 = 0
	Fn2495(m, cZ, b1, b1, b1)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(cZ)))
	wJ = m.G5
	if 1073741823 < nF {
		ef = b1
		eg = wJ
		goto o
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nG
	wK = m.G5
	if nG != 0 {
		ef = b1
		eg = wK
		goto o
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	wL = m.G5
	ef = b1
	eg = wL
	goto o
fH:
	nv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nv {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = nv + 1
fM:
	cZ = m.Env.PyObject_Vectorcall(m, aW, ec, eb, aX)
	a = m.M
	wH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2410(m, wH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	nw = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < nw {
		goto cd
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = nx
	if nx != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cd:
	ny = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ny {
		goto ce
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nz
	if nz != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ce:
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nB {
		goto cf
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nC
	if nC != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cf:
	if cZ != 0 {
		goto fL
	}
	nD = nA
	nE = 0
	goto fI
fx:
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nM
	if nM != 0 {
		N = ed
		O = h
		S = h
		T = n
		U = A
		V = K
		goto j
	}
	nN = g
	nO = ed
	nP = h
	nQ = h
	nR = n
	nS = A
	nT = K
	goto bM
bq:
	goto dV
ej:
	wX = m.Env.PyObject_GetAttr(m, aY, nW)
	a = m.M
	aZ = wX
	goto ek
el:
	w1 = m.Env.PyObject_GetAttr(m, d, n0)
	a = m.M
	bs = w1
	goto em
en:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	w2 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c0
	if c0 != 0 {
		goto fN
	}
	oa = aZ
	ob = l0
fO:
	b3 = 2248
	b4 = oa
	b5 = N
	b6 = O
	b7 = S
	b8 = T
	b9 = ob
	ca = ee
	cb = U
	cc = V
	goto e
fP:
	w6 = Fn2789(m, o, b2)
	a = m.M
	if w6 != -1 {
		goto fQ
	}
	gi = 0
	cd = b2
	ce = 2247
	cf = gi
	cg = N
	ch = O
	ci = S
	cj = T
	ck = gi
	cl = gi
	cm = U
	cn = V
	goto d
fN:
	n2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < n2 {
		n3 = c0
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = n2 + 1
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	n3 = w3
fR:
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[276])))
	b2 = m.Env.PyObject_VectorcallMethod(m, w5, b+112, int32(-2147483643), n3)
	a = m.M
	Fn2410(m, l0)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < n4 {
		goto cg
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n5
	if n5 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cg:
	n6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < n6 {
		goto ch
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = n7
	if n7 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(b)+168))
	n8 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < n8 {
		goto ci
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = n9
	if n9 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
ci:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gh
	if b2 != 0 {
		goto fP
	}
	oa = gh
	ob = gh
	goto fO
fQ:
	oc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < oc {
		aw = d
		ax = v
		a9 = U
		ba = V
		bb = T
		bc = S
		bd = N
		be = O
		ay = r
		az = q
		aA = c
		H = aw
		c = ax
		k = a9
		l = ba
		u = bb
		y = bc
		w = bd
		z = be
		D = ay
		I = az
		J = aA
		goto l
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = od
	if od != 0 {
		aw = d
		ax = v
		a9 = U
		ba = V
		bb = T
		bc = S
		bd = N
		be = O
		ay = r
		az = q
		aA = c
		H = aw
		c = ax
		k = a9
		l = ba
		u = bb
		y = bc
		w = bd
		z = be
		D = ay
		I = az
		J = aA
		goto l
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	aw = d
	ax = v
	a9 = U
	ba = V
	bb = T
	bc = S
	bd = N
	be = O
	ay = r
	az = q
	aA = c
	H = aw
	c = ax
	k = a9
	l = ba
	u = bb
	y = bc
	w = bd
	z = be
	D = ay
	I = az
	J = aA
	goto l
dR:
	ei = 0
	Fn2495(m, oB, ei, ei, ei)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	oG = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < oG {
		goto cj
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = oH
	if oH != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	xg = m.G5
	gv = ei
	gw = fW
	gx = xg
	goto Z
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pb
	pf = m.G1
	if bL != 0 {
		goto fS
	}
	pg = 21106
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pf + pg
	xi = m.G26
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	xk = m.Env.PyErr_Format(m, xj, pf+41674, b+80)
	a = m.M
	et = pe
	eu = bL
	ev = es
	ew = 0
	goto k
fS:
	pg = 104795
	goto fT
}
func Fn6567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eG, ka, b, eH, cH, eI, dr, eJ, ds, eK, dt, eL, kb, kc, du, eM int32
	var dv, eN, dw, eO, cI, kd, ke, kf, kg, kh, eP, eQ, dx, dy, ki, dz int32
	var dA, aQ, aR, kj, kk, kl, km, eR, eS, cJ, aS, eT, dB, eU, kn, eV int32
	var eW, bG, ko, dC, kp, eX, eY, eZ, e0, e1, e2, e3, d, e4, kq, e5 int32
	var kr, e6, ks, dD, kt, bH, e7, e8, ku, kv, kw, kx, ky, e9, U, kz int32
	var kA, dE, dF, fa, fb, fc, fd, bI, aT, fe, ff, g, fg, fh, fi, fj int32
	var fk, kB, kC, fl, kD, dG, kE, bJ, fm, fn, kF, kG, kH, kI, kJ, fo int32
	var V, kK, kL, dH, dI, fp, fq, fr, fs, bK, aU, ft, fu, aV, fv, fw int32
	var fx, fy, kM, kN, dJ, fz, dK, fA, fB, kO, fC, kP, fD, kQ, W, fE int32
	var cK, fF, ao, kR, fG, ah, kS, kT, kU, fH, fI, kV, dL, fJ, ai, fK int32
	var fL, fM, fN, kW, kX, kY, fO, fP, fQ, P, c, fR, fS, fT, fU, fV int32
	var kZ, k0, fW, fX, fY, fZ, cL, k1, f0, f1, dM, dN, f, cM, f2, k2 int32
	var e, cN, cO, ap, h, k3, k4, f3, k5, dO, f4, dP, f5, f6, dQ, dR int32
	var f7, f8, k6, k7, k8, k9, f9, ga, gb, gc, la, aq, gd, lb, X, ge int32
	var lc, ld, le, lf, lg, dS, gf, gg, gh, lh, gi, gj, li, lj, gk, dT int32
	var lk, gl, ll, lm, o, ln, dU, lo, gm, gn, lp, lq, lr, ls, lt, lu int32
	var lv, lw, lx, ly, lz, cP, lA, gp, lB, dV, cQ, gq, Q, gr, lC, lD int32
	var gs, lE, lF, bL, ar, gt, gu, gv, lG, lH, bM, gw, gx, cR, lI, bN int32
	var gy, lJ, gz, lK, lL, bO, i, gA, gB, gC, lM, dW, lN, bP, gD, gE int32
	var lO, lP, lQ, lR, aj, lS, gF, ak, Y, lT, lU, dX, dY, gG, gH, gI int32
	var gJ, bQ, gK, aW, gL, as, gM, gN, gO, gP, lV, bR, dZ, at, gQ, lW int32
	var d0, lX, bS, gR, gS, lY, lZ, l4, l5, aX, l6, gT, aY, aZ, gU, gV int32
	var gW, gX, gY, l7, d1, l8, bT, gZ, g0, l9, ma, mb, mc, au, md, g1 int32
	var av, Z, me, mf, d2, d3, g2, g3, g4, g5, bU, a0, g6, g7, a1, g8 int32
	var g9, ha, hb, mg, al, mh, d4, cS, hc, hd, he, hf, l, j, n, hg int32
	var mi, mj, d5, k, hh, hi, aa, hj, hk, hl, mk, ml, mm, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, hm, b3, mn, mo, mp, mq, z, b4, hn, mr, d6 int32
	var ms, b5, ho, hp, mt, mu, mv, hq, ab, mw, hr, mx, hs, my, mz, p int32
	var aw, ht, hu, hv, mA, d7, mB, b6, hw, hx, mC, mD, mE, hy, ac, mF int32
	var hz, mG, hA, mH, mI, ad, hB, cT, hC, hD, mJ, mK, d8, d9, hE, hF int32
	var hG, hH, b7, a2, hI, hJ, ae, hK, hL, hM, hN, hO, mL, ea, mM, b8 int32
	var hP, hQ, mN, mO, mP, hR, af, mQ, hS, mR, hT, mS, mT, R, eb, ec int32
	var hU, hV, hW, b9, mU, mV, mW, mX, ca, mY, mZ, ed, ee, hX, hY, hZ int32
	var h0, a3, h1, cb, h2, S, h3, h4, h5, h6, h7, h8, cU, h9, ia, m0 int32
	var ef, m1, cc, ib, ic, m2, m3, m4, id, ag, m5, ie, m6, ig, m7, m8 int32
	var T, ih, eg, ii, ij, ik, m9, eh, na, cd, il, im, nb, nc, nd, in int32
	var ax, ne, nf, ei, ej, io, ip, iq, ir, ay, a4, is, it, ng, iu, nh int32
	var az, iv, a5, iw, ix, iy, iz, iA, iB, iC, iD, ek, iE, iF, iG, iH int32
	var ni, nj, el, em, iI, iJ, iK, iL, a6, cV, iM, iN, nk, aA, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, ce, i0, i1, i2, i3, i4 int32
	var en, cf, cg, ch, ci, i5, i6, i7, i8, i9, ja, jb, jc, cW, jd, je int32
	var jf, jg, jh, ji, jj, jk, jl, cj, cX, cY, a7, cZ, c0, c1, c2, c3 int32
	var jm, jn, c4, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, aB int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, am, bj, bk, bl, jo int32
	var jp, A, B, C, D, E, F, G, H, I, J, K, L, N, O, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, jq, jr, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, js, jt, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, ju, jv, jw, jx, jy int32
	var jz, jA, jB, jC, jD, jE, jF, jG, bB, bC, bD, bE, bF, eA, eB, eC int32
	var eD, eE, eF, jH, q, r, s, t, u, v, w, x, y, jI, cx, cy int32
	var an, cz, cA, dj, cB, cC, cD, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int32
	var jS, jT, jU, jV, jW, dk, jX, jY, dl, jZ, j0, dm, j1, j2, cE, dn int32
	var nl, nm, nn, do, j3, j4, dp, j5, j6, dq, j7, j8, j9, cF, cG int32
	var no, np int64
	_, _, _ = kf, ko, nn
	eG = 0
	ka = m.G0
	b = ka - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	eH = m.G1
	no = *(*int64)(unsafe.Add(a, uint32(eH)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = no
	np = *(*int64)(unsafe.Add(a, uint32(eH)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = np
	if l3 == eG {
		goto P
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cH < 0 {
		goto h
	}
	if cH == 0 {
		goto P
	}
	eI = l1 + l2<<2
	switch l2 {
	case 0:
		goto bl
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto bm
	default:
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	cI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cI + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cI + 21106
	kd = m.G13
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, cI+104387, b)
	a = m.M
i:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dp == 0 {
		goto q
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < j5 {
		goto q
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = j6
	if j6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
q:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dq == 0 {
		goto r
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < j7 {
		goto r
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = j8
	if j8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
r:
	j9 = m.G1
	Fn6406(m, j9+89691, 1698, j9+1553)
	a = m.M
	cF = b
	cG = 0
j:
	m.G0 = cF + 112
	return cG
h:
	do = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if do == 0 {
		goto i
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < j3 {
		goto i
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = j4
	if j4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	dn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dn + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dn + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dn + 21106
	nl = m.G13
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_Format(m, nm, dn+104387, b+32)
	a = m.M
	goto h
bo:
	cE = aR + 2
	goto d
bp:
	cE = aR + 3
	goto d
bq:
	cE = l2 + dy
	goto d
k:
	eS = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[279])))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eU = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[280])))
	if eU < 1 {
		goto S
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cJ)+16))
	if kn != 12 {
		goto S
	}
	eV = m.G1
	eW = eU + -1
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[280]))) = eW
	bG = *(*int32)(unsafe.Add(a, uint32(eV+849780+eW<<2)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bG))) = 0
	ko = m.Env.PyObject_Init(m, bG, cJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, bG)
	a = m.M
	d = bG
br:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dB
	e4 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < e4 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = e4 + 1
bs:
	kq = m.G5
	e5 = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < e5 {
		goto bt
	}
	kr = m.G5
	*(*int32)(unsafe.Add(a, uint32(kr))) = e5 + 1
bt:
	e6 = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[282])))
	dD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[283])))
	kt = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, ks, dD, kt)
	a = m.M
	if bH == 0 {
		goto bu
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < e7 {
		U = bH
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = e7 + 1
	U = bH
T:
	kz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kA = m.G22
	if kz == kA {
		goto bv
	}
	bI = U
	aT = 0
	fe = b + 84
	ff = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	g = Fn6392(m, bI, fe, ff)
	a = m.M
	if aT == 0 {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fg {
		goto s
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fh
	if fh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	fi = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fi {
		goto U
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fj
	if fj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
U:
	fk = 0
	kB = m.G5
	if g != 0 {
		goto bx
	}
	bB = d
	bC = kB
	bD = 1702
	bE = 0
	bF = fk
e:
	eA = 0
	eB = bB
	eC = bC
	eD = bD
	eE = bE
	eF = bF
V:
	jH = 0
	q = eA
	r = jH
	s = b
	t = jH
	u = eB
	v = eC
	w = eD
	x = eE
	y = eF
a:
	jI = m.G1
	Fn6406(m, jI+89691, w, jI+1553)
	a = m.M
	cx = q
	cy = r
	an = s
	cz = t
	cA = 0
	dj = u
	cB = v
	cC = x
	cD = y
by:
	if cB == 0 {
		goto t
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jJ {
		goto t
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jK
	if jK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
t:
	if cC == 0 {
		goto u
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jL {
		goto u
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jM
	if jM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
u:
	if cD == 0 {
		goto v
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jN {
		goto v
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jO
	if jO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
v:
	if cx == 0 {
		goto w
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jP {
		goto w
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jQ
	if jQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
w:
	if cy == 0 {
		goto x
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jR {
		goto x
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jS
	if jS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
x:
	if cz == 0 {
		goto y
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jT {
		goto y
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jU
	if jU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
y:
	jV = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jV {
		goto W
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = jW
	if jW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
W:
	dk = *(*int32)(unsafe.Add(a, uint32(an)+64))
	if dk == 0 {
		goto z
	}
	jX = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jX {
		goto z
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = jY
	if jY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
z:
	dl = *(*int32)(unsafe.Add(a, uint32(an)+68))
	if dl == 0 {
		goto A
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jZ {
		goto A
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = j0
	if j0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
A:
	dm = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if dm == 0 {
		cF = an
		cG = cA
		goto j
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < j1 {
		cF = an
		cG = cA
		goto j
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = j2
	if j2 != 0 {
		cF = an
		cG = cA
		goto j
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	cF = an
	cG = cA
	goto j
X:
	eP = 3
	eQ = l2 & eP
	if eQ == eP {
		dA = l2
		goto bz
	}
	dx = b + 64 + l2<<2
	dy = 0
bA:
	ki = *(*int32)(unsafe.Add(a, uint32(dx)))
	if ki == 0 {
		goto bq
	}
	dz = dy + 1
	if eQ^dz != 3 {
		dx = dx + 4
		dy = dz
		goto bA
	}
	dA = l2 + dz
bz:
	if uint32(l2) < 3 {
		goto k
	}
	aQ = b + 64 + dA<<2
	aR = dA
bB:
	kj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if kj == 0 {
		cE = aR
		goto d
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if kk != 0 {
		goto bC
	}
	cE = aR + 1
	goto d
bl:
	kg = m.G1
	kh = Fn6510(m, l3, eI, b+80, b+64, l2, cH, kg+91764)
	a = m.M
	if kh < 0 {
		goto h
	}
	goto X
P:
	if l2 != 3 {
		goto bn
	}
	du = *(*int32)(unsafe.Add(a, uint32(l1)))
	eM = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < eM {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = eM + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < eN {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = eN + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < eO {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = eO + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
	goto k
Q:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	eL = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < eL {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = eL + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dt
	kb = m.G1
	kc = Fn6510(m, l3, eI, b+80, b+64, l2, cH, kb+91764)
	a = m.M
	if kc < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto X
R:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < eK {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = eK + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ds
	goto Q
bm:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < eJ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = eJ + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	goto R
bC:
	kl = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if kl == 0 {
		goto bo
	}
	km = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	if km == 0 {
		goto bp
	}
	eR = aR + 4
	if eR != 3 {
		aQ = aQ + 16
		aR = eR
		goto bB
	}
	goto k
S:
	dC = 0
	kp = *(*int32)(unsafe.Add(a, uint32(cJ)+152))
	eX = m.T0[kp].(func(*base.Module, int32, int32) int32)(m, cJ, dC)
	a = m.M
	if eX != 0 {
		d = eX
		goto br
	}
	eY = 1698
	eZ = m.G5
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if !(e0 <= 1073741823) {
		e1 = 0
		bB = eZ
		bC = dC
		bD = eY
		bE = e1
		bF = e1
		goto e
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e0 + 1
	e3 = 0
	bB = e2
	bC = dC
	bD = eY
	bE = e3
	bF = e3
	goto e
Y:
	jG = 0
	bB = d
	bC = jF
	bD = 1702
	bE = jG
	bF = jG
	goto e
bu:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto bJ
	}
	ku = m.G17
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.G5
	kx = m.Env.PyErr_GivenExceptionMatches(m, e8, kv)
	a = m.M
	if kx == 0 {
		jF = kw
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	ky = m.G5
	e9 = Fn6409(m, dD)
	a = m.M
	if e9 == 0 {
		jF = ky
		goto Y
	}
	U = e9
	goto T
bv:
	dE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < fa {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = fa + 1
bK:
	fb = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < fb {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = fb + 1
bL:
	fc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fc {
		goto Z
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fd
	if fd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	bI = dE
	aT = dF
	fe = b + 80
	ff = 2
	goto bw
bx:
	kC = m.G5
	if g == kC {
		goto bM
	}
	fl = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[282])))
	dG = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[284])))
	kE = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, kD, dG, kE)
	a = m.M
	if bJ == 0 {
		goto bN
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fm {
		V = bJ
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fm + 1
	V = bJ
aa:
	kK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kL = m.G22
	if kK == kL {
		goto bO
	}
	bK = V
	aU = 0
	ft = b + 84
	fu = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = Fn6392(m, bK, ft, fu)
	a = m.M
	if aU == 0 {
		goto B
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fv {
		goto B
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fw
	if fw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
B:
	fx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fx {
		goto ab
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fy
	if fy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ab:
	kM = m.G5
	if aV != 0 {
		goto bQ
	}
	bB = d
	bC = kM
	bD = 1704
	bE = g
	bF = 0
	goto e
ac:
	bB = d
	bC = jE
	bD = 1704
	bE = g
	bF = fk
	goto e
l:
	if aP == 0 {
		goto C
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ju {
		goto C
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jv
	if jv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	if aO == 0 {
		goto D
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jw {
		goto D
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jx
	if jx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
D:
	if aH == 0 {
		goto E
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jy {
		goto E
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jz
	if jz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
E:
	if aN == 0 {
		goto F
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jA {
		goto F
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jB
	if jB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
F:
	if aM == 0 {
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aI
		w = aJ
		x = aK
		y = aL
		goto a
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jC {
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aI
		w = aJ
		x = aK
		y = aL
		goto a
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jD
	if jD != 0 {
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aI
		w = aJ
		x = aK
		y = aL
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	q = aC
	r = aD
	s = aE
	t = aF
	u = aG
	v = aI
	w = aJ
	x = aK
	y = aL
	goto a
m:
	js = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < js {
		aC = bm
		aD = bn
		aE = bp
		aF = bq
		aG = br
		aH = bs
		aI = bt
		aJ = bu
		aK = bv
		aL = bw
		aM = bx
		aN = by
		aO = bz
		aP = bA
		goto l
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jt
	if jt != 0 {
		aC = bm
		aD = bn
		aE = bp
		aF = bq
		aG = br
		aH = bs
		aI = bt
		aJ = bu
		aK = bv
		aL = bw
		aM = bx
		aN = by
		aO = bz
		aP = bA
		goto l
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aC = bm
	aD = bn
	aE = bp
	aF = bq
	aG = br
	aH = bs
	aI = bt
	aJ = bu
	aK = bv
	aL = bw
	aM = bx
	aN = by
	aO = bz
	aP = bA
	goto l
n:
	if cm == 0 {
		aC = ck
		aD = cl
		aE = b
		aF = cn
		aG = d
		aH = co
		aI = cp
		aJ = cq
		aK = cr
		aL = cs
		aM = ct
		aN = cu
		aO = cv
		aP = cw
		goto l
	}
	bm = ck
	bn = cl
	bo = cm
	bp = b
	bq = cn
	br = d
	bs = co
	bt = cp
	bu = cq
	bv = cr
	bw = cs
	bx = ct
	by = cu
	bz = cv
	bA = cw
	goto m
ad:
	jq = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < jq {
		ck = c5
		cl = c6
		cm = c7
		cn = c9
		co = da
		cp = db
		cq = dc
		cr = dd
		cs = de
		ct = df
		cu = dg
		cv = dh
		cw = di
		goto n
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = jr
	if jr != 0 {
		ck = c5
		cl = c6
		cm = c7
		cn = c9
		co = da
		cp = db
		cq = dc
		cr = dd
		cs = de
		ct = df
		cu = dg
		cv = dh
		cw = di
		goto n
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	ck = c5
	cl = c6
	cm = c7
	cn = c9
	co = da
	cp = db
	cq = dc
	cr = dd
	cs = de
	ct = df
	cu = dg
	cv = dh
	cw = di
	goto n
b:
	if D == 0 {
		ck = A
		cl = B
		cm = C
		cn = E
		co = F
		cp = G
		cq = H
		cr = I
		cs = J
		ct = K
		cu = L
		cv = N
		cw = O
		goto n
	}
	c5 = A
	c6 = B
	c7 = C
	c8 = D
	c9 = E
	da = F
	db = G
	dc = H
	dd = I
	de = J
	df = K
	dg = L
	dh = N
	di = O
	goto ad
c:
	jo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jo {
		goto ae
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jp
	if jp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ae:
	A = a8
	B = a9
	C = ba
	D = bb
	E = bc
	F = be
	G = bf
	H = bg
	I = bh
	J = bi
	K = bj
	L = bk
	N = bd
	O = bl
	goto b
af:
	aB = 0
	if ey == aB {
		A = eo
		B = ep
		C = eq
		D = er
		E = es
		F = et
		G = eu
		H = ev
		I = ew
		J = ex
		K = aB
		L = ez
		N = aB
		O = aB
		goto b
	}
	a8 = eo
	a9 = ep
	ba = eq
	bb = er
	bc = es
	bd = aB
	be = et
	bf = eu
	bg = ev
	bh = ew
	bi = ex
	am = ey
	bj = aB
	bk = ez
	bl = aB
	goto c
o:
	jm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jm {
		goto ag
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jn
	if jn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ag:
	c4 = 0
	eo = cZ
	ep = 0
	eq = c4
	er = cY
	es = c4
	et = c4
	eu = cX
	ev = c0
	ew = c1
	ex = c2
	ey = c3
	ez = c4
	goto af
ah:
	cj = 0
	c5 = jd
	c6 = je
	c7 = jf
	c8 = jg
	c9 = jh
	da = cj
	db = ji
	dc = jj
	dd = jk
	de = jl
	df = cj
	dg = cj
	dh = cj
	di = cj
	goto ad
bR:
	hm = 0
	b3 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[285])))
	mo = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[286])))
	mp = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[282])))
	mq = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[287])))
	z = Fn6396(m, b3+739356, hm, mn, d, mo, mp, mq)
	a = m.M
	if z != 0 {
		goto bS
	}
	jd = l
	je = k
	jf = hm
	jg = aa
	jh = 0
	ji = j
	jj = hk
	jk = g
	jl = n
	goto ah
f:
	jd = bV
	je = bW
	jf = 0
	jg = bX
	jh = bY
	ji = bZ
	jj = b0
	jk = b1
	jl = b2
	goto ah
ai:
	hg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hg {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hg + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	d5 = 0
	k = m.Env.PyObject_VectorcallMethod(m, mj, b+80, int32(-2147483646), d5)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hh {
		goto aj
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hi
	if hi != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aj:
	if k != 0 {
		goto bU
	}
	q = l
	r = 0
	s = b
	t = d5
	u = d
	v = j
	w = 1717
	x = g
	y = n
	goto a
bM:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fE {
		ao = W
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fE + 1
	cK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fF {
		ao = cK
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fF + 1
	ao = cK
ak:
	kR = m.G5
	fG = 0
	ah = m.Env.PyList_New(m, fG)
	a = m.M
	if ah != 0 {
		goto bV
	}
	dL = kR
	fJ = 0
bW:
	cX = dL
	cY = fJ
	a7 = ao
	cZ = fG
	c0 = 1707
	c1 = dL
	c2 = 0
	c3 = W
	goto o
bN:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto bX
	}
	kF = m.G17
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.G5
	kI = m.Env.PyErr_GivenExceptionMatches(m, fn, kG)
	a = m.M
	if kI == 0 {
		jE = kH
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	kJ = m.G5
	fo = Fn6409(m, dG)
	a = m.M
	if fo == 0 {
		jE = kJ
		goto ac
	}
	V = fo
	goto aa
bO:
	dH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < fp {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = fp + 1
bY:
	fq = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < fq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = fq + 1
bZ:
	fr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fr {
		goto al
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fs
	if fs != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	bK = dH
	aU = dI
	ft = b + 80
	fu = 2
	goto bP
bQ:
	kN = m.G5
	dJ = 0
	fz = Fn6403(m, aV, dJ, dJ)
	a = m.M
	if fz == 0 {
		dK = 0
		cX = kN
		cY = dJ
		a7 = aV
		cZ = dK
		c0 = 1704
		c1 = g
		c2 = dK
		c3 = dK
		goto o
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fA {
		goto am
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fB
	if fB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
am:
	kO = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < fC {
		goto an
	}
	kP = m.G5
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = fD
	if fD != 0 {
		goto an
	}
	kQ = m.G5
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
an:
	l = 0
	j = fz
	n = 0
	goto ai
ao:
	fK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fK {
		goto ap
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fL
	if fL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ap:
	fM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fM {
		goto aq
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fN
	if fN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[289])))
	kY = m.Env.PyObject_GetOptionalAttr(m, W, kX, b+80)
	a = m.M
	if kY != 0 {
		goto b0
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fO {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fO + 1
b1:
	c = ai
b2:
	fR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fR {
		goto ar
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fS
	if fS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	fT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fT {
		goto as
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fU
	if fU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
as:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kZ = m.G37
	if fV == kZ {
		goto b3
	}
	k0 = m.G32
	if fV != k0 {
		goto b4
	}
b3:
	fW = 0
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fX {
		dN = fW
		f = c
		cM = fW
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fX + 1
	fY = 0
	dN = fY
	f = c
	cM = fY
at:
	f2 = b + 84
	k2 = m.G5
	e = k2
	cN = dN
	cO = 0
G:
	ap = cN
	h = cO
b5:
	if cM != 0 {
		goto b6
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k4 = m.G37
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if k3 != k4 {
		goto b7
	}
	if f3 <= ap {
		goto p
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(k5+ap<<2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if f4 < 1073741824 {
		f6 = f4
		dQ = dO
		goto au
	}
	dR = dO
av:
	bO = ap + 1
	i = dR
b8:
	if h == 0 {
		goto H
	}
	gA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gA {
		goto H
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gB
	if gB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	gC = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[282])))
	dW = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[283])))
	lN = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, lM, dW, lN)
	a = m.M
	if bP == 0 {
		goto b9
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gD {
		Y = bP
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gD + 1
	Y = bP
aw:
	lT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lU = m.G22
	if lT == lU {
		goto ca
	}
	bQ = Y
	gK = -2147483647
	aW = 0
	gL = f2
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	as = Fn6392(m, bQ, gL, gK)
	a = m.M
	if aW == 0 {
		goto I
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gM {
		goto I
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gN
	if gN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
I:
	gO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gO {
		goto ax
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gP
	if gP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ax:
	lV = m.G5
	bR = 0
	dZ = 1709
	if as != 0 {
		goto cc
	}
	at = 0
	A = i
	B = at
	C = at
	D = f
	E = at
	F = at
	G = e
	H = dZ
	I = lV
	J = c
	K = bR
	L = at
	N = at
	O = at
	goto b
bV:
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[290])))
	kU = m.Env.PyObject_GetOptionalAttr(m, ao, kT, b+80)
	a = m.M
	if kU != 0 {
		goto cd
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fH {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fH + 1
ce:
	ai = ah
	goto ao
cd:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	kV = m.G5
	if fI != 0 {
		ai = fI
		goto ao
	}
	dL = kV
	fJ = ah
	goto bW
b0:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fQ = m.G5
	if fP != 0 {
		c = fP
		goto b2
	}
	P = 0
	a8 = P
	a9 = P
	ba = ai
	bb = P
	bc = P
	bd = P
	be = P
	bf = fQ
	bg = 1707
	bh = fQ
	bi = P
	am = W
	bj = P
	bk = P
	bl = P
	goto c
b4:
	fZ = m.G5
	cL = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if cL == 0 {
		eA = 0
		eB = d
		eC = fZ
		eD = 1708
		eE = fZ
		eF = c
		goto V
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(k1)+112))
	f1 = m.G5
	if f0 != 0 {
		dN = -1
		f = cL
		cM = f0
		goto at
	}
	dM = 0
	bV = dM
	bW = dM
	bX = cL
	bY = dM
	bZ = f1
	b0 = 1708
	b1 = f1
	b2 = c
	goto f
cf:
	gY = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[282])))
	d1 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[284])))
	l8 = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, l7, d1, l8)
	a = m.M
	if bT == 0 {
		goto cg
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gZ {
		Z = bT
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gZ + 1
	Z = bT
ay:
	me = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mf = m.G22
	if me == mf {
		goto ch
	}
	bU = Z
	a0 = 0
	g6 = -2147483647
	g7 = f2
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = Fn6392(m, bU, g7, g6)
	a = m.M
	if a0 == 0 {
		goto J
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g8 {
		goto J
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g9
	if g9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
J:
	ha = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ha {
		goto az
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hb
	if hb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
az:
	mg = m.G5
	if a1 != 0 {
		goto cj
	}
	al = 0
	A = i
	B = al
	C = al
	D = f
	E = al
	F = al
	G = e
	H = 1710
	I = mg
	J = c
	K = al
	L = al
	N = al
	O = al
	goto b
p:
	ga = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ga {
		goto aA
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gb
	if gb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	gc = 0
	la = m.G5
	aq = m.Env.PyList_New(m, gc)
	a = m.M
	if aq != 0 {
		goto ck
	}
	q = h
	r = gc
	s = b
	t = 0
	u = d
	v = e
	w = 1711
	x = la
	y = c
	goto a
b6:
	f7 = m.T0[cM].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if f7 != 0 {
		bO = ap
		i = f7
		goto b8
	}
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto p
	}
	k6 = m.G27
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.G5
	k9 = Fn6436(m, f8, k7)
	a = m.M
	if k9 != 0 {
		goto cl
	}
	f9 = 0
	bV = h
	bW = f9
	bX = f
	bY = f9
	bZ = e
	b0 = 1708
	b1 = k8
	b2 = c
	goto f
au:
	*(*int32)(unsafe.Add(a, uint32(dQ))) = f6 + 1
	dR = dQ
	goto av
b7:
	if f3 <= ap {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f+16+ap<<2)))
	f5 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < f5 {
		dR = dP
		goto av
	}
	f6 = f5
	dQ = dP
	goto au
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
ck:
	gd = 1711
	lb = m.G5
	X = m.Env.PyObject_RichCompare(m, c, aq, int32(2))
	a = m.M
	if X == 0 {
		ge = 0
		bV = h
		bW = ge
		bX = aq
		bY = ge
		bZ = e
		b0 = gd
		b1 = lb
		b2 = c
		goto f
	}
	lc = m.G12
	if X == lc {
		goto aB
	}
	ld = m.G11
	if X == ld {
		goto aB
	}
	le = m.G5
	if X != le {
		goto cm
	}
aB:
	lf = m.G12
	dS = base.B2i32(X == lf)
cn:
	gf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gf {
		goto aC
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gg
	if gg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	gh = 0
	lh = m.G5
	if gh <= dS {
		goto co
	}
	bV = h
	bW = gh
	bX = aq
	bY = 0
	bZ = e
	b0 = gd
	b1 = lh
	b2 = c
	goto f
cm:
	lg = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	dS = lg
	goto cn
co:
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gi {
		goto aD
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gj
	if gj != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aD:
	if dS != 0 {
		goto cp
	}
	li = m.G5
	if e != li {
		l = h
		j = e
		n = c
		goto ai
	}
cp:
	lj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[291])))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(lk)+72))
	if gl == 0 {
		goto cq
	}
	ll = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, dT, gk)
	a = m.M
	o = ll
cr:
	ln = m.G5
	if o != 0 {
		goto cs
	}
	eA = h
	eB = d
	eC = e
	eD = 1713
	eE = ln
	eF = c
	goto V
cq:
	lm = m.Env.PyObject_GetAttr(m, dT, gk)
	a = m.M
	o = lm
	goto cr
cs:
	dU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lo = m.G25
	if dU != lo {
		goto ct
	}
	gm = *(*int32)(unsafe.Add(a, uint32(o)))
	if gm <= 1073741823 {
		goto cu
	}
	Q = o
K:
	gr = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	gs = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	lE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	lF = m.G5
	bL = Fn6531(m, b+80, 3, lE+96, gs<<25>>31+int32(uint32(gs)>>2)&7)
	a = m.M
	if bL != 0 {
		goto cv
	}
	ar = 0
	bm = h
	bn = ar
	bo = Q
	bp = b
	bq = ar
	br = d
	bs = ar
	bt = e
	bu = 1713
	bv = lF
	bw = c
	bx = ar
	by = ar
	bz = ar
	bA = ar
	goto m
aE:
	if 1073741823 < dV {
		Q = cQ
		goto K
	}
	gq = dV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gq
	if gq != 0 {
		Q = cQ
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	Q = cQ
	goto K
ct:
	lp = m.G24
	if dU != lp {
		goto cw
	}
	lq = m.G24
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+44))
	ls = m.T0[lr].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	cP = ls
aF:
	lA = m.G5
	if cP != 0 {
		goto cx
	}
	gp = 0
	cX = e
	cY = gp
	a7 = o
	cZ = h
	c0 = 1713
	c1 = lA
	c2 = c
	c3 = gp
	goto o
cu:
	gn = gm + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = gn
	dV = gn
	cQ = o
	goto aE
cw:
	lt = m.G23
	if dU == lt {
		lu = m.G23
		lv = *(*int32)(unsafe.Add(a, uint32(lu)+44))
		lw = m.T0[lv].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		cP = lw
		goto aF
	}
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[294])))
	lz = m.Env.PyObject_Format(m, o, ly)
	a = m.M
	cP = lz
	goto aF
cx:
	lB = *(*int32)(unsafe.Add(a, uint32(o)))
	dV = lB
	cQ = cP
	goto aE
cv:
	gt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gt {
		goto aG
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gu
	if gu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aG:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	lG = m.G13
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	bM = Fn6392(m, lH, b+108, -2147483647)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gw {
		goto aH
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gx
	if gx != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aH:
	cR = 1712
	lI = m.G5
	if bM == 0 {
		q = h
		r = gv
		s = b
		t = 0
		u = d
		v = e
		w = cR
		x = lI
		y = c
		goto a
	}
	bN = 0
	Fn6447(m, bM, bN, bN)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(bM)))
	lJ = m.G5
	if !(gy <= 1073741823) {
		q = h
		r = bN
		s = b
		t = 0
		u = d
		v = e
		w = cR
		x = lJ
		y = c
		goto a
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gz
	lK = m.G5
	if gz != 0 {
		q = h
		r = bN
		s = b
		t = 0
		u = d
		v = e
		w = cR
		x = lK
		y = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	lL = m.G5
	q = h
	r = bN
	s = b
	t = 0
	u = d
	v = e
	w = cR
	x = lL
	y = c
	goto a
b9:
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE == 0 {
		goto aI
	}
	lO = m.G17
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.G5
	lR = m.Env.PyErr_GivenExceptionMatches(m, gE, lP)
	a = m.M
	if lR != 0 {
		goto cy
	}
	aj = 0
	A = i
	B = aj
	C = aj
	D = f
	E = aj
	F = aj
	G = e
	H = 1709
	I = lQ
	J = c
	K = aj
	L = aj
	N = aj
	O = aj
	goto b
aI:
	lS = m.G5
	gF = Fn6409(m, dW)
	a = m.M
	if gF != 0 {
		Y = gF
		goto aw
	}
	ak = 0
	A = i
	B = ak
	C = ak
	D = f
	E = ak
	F = ak
	G = e
	H = 1709
	I = lS
	J = c
	K = ak
	L = ak
	N = ak
	O = ak
	goto b
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
ca:
	dX = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < gG {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = gG + 1
cz:
	gH = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < gH {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = gH + 1
cA:
	gI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gI {
		goto aJ
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gJ
	if gJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aJ:
	bQ = dX
	gK = 2
	aW = dY
	gL = b + 80
	goto cb
cc:
	gQ = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[282])))
	d0 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[295])))
	lX = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, lW, d0, lX)
	a = m.M
	if bS == 0 {
		goto cB
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gR {
		aZ = bS
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gR + 1
	aZ = bS
aK:
	gU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gU {
		goto aL
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gV
	if gV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aL:
	gW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gW {
		goto aM
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gX
	if gX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aM:
	if as != aZ {
		ap = bO
		h = i
		goto b5
	}
	goto cf
cB:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto aN
	}
	lY = m.G17
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.G5
	l5 = m.Env.PyErr_GivenExceptionMatches(m, gS, lZ)
	a = m.M
	if l5 != 0 {
		goto cC
	}
	aX = 0
	A = i
	B = aX
	C = as
	D = f
	E = aX
	F = aX
	G = e
	H = dZ
	I = l4
	J = c
	K = bR
	L = aX
	N = aX
	O = aX
	goto b
aN:
	l6 = m.G5
	gT = Fn6409(m, d0)
	a = m.M
	if gT != 0 {
		aZ = gT
		goto aK
	}
	aY = 0
	A = i
	B = aY
	C = as
	D = f
	E = aY
	F = aY
	G = e
	H = dZ
	I = l6
	J = c
	K = bR
	L = aY
	N = aY
	O = aY
	goto b
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cg:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 == 0 {
		goto aO
	}
	l9 = m.G17
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.G5
	mc = m.Env.PyErr_GivenExceptionMatches(m, g0, ma)
	a = m.M
	if mc != 0 {
		goto cD
	}
	au = 0
	A = i
	B = au
	C = au
	D = f
	E = au
	F = au
	G = e
	H = 1710
	I = mb
	J = c
	K = bR
	L = au
	N = au
	O = au
	goto b
aO:
	md = m.G5
	g1 = Fn6409(m, d1)
	a = m.M
	if g1 != 0 {
		Z = g1
		goto ay
	}
	av = 0
	A = i
	B = av
	C = av
	D = f
	E = av
	F = av
	G = e
	H = 1710
	I = md
	J = c
	K = bR
	L = av
	N = av
	O = av
	goto b
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
ch:
	d2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < g2 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = g2 + 1
cE:
	g3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < g3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = g3 + 1
cF:
	g4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g4 {
		goto aP
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g5
	if g5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	bU = d2
	a0 = d3
	g6 = 2
	g7 = b + 80
	goto ci
cj:
	mh = m.G5
	d4 = 0
	cS = Fn6403(m, a1, d4, d4)
	a = m.M
	if cS == 0 {
		cX = e
		cY = f
		a7 = a1
		cZ = i
		c0 = 1710
		c1 = mh
		c2 = c
		c3 = d4
		goto o
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hc {
		goto aQ
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hd
	if hd != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aQ:
	he = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < he {
		e = cS
		cN = bO
		cO = i
		goto G
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hf
	if hf != 0 {
		e = cS
		cN = bO
		cO = i
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = cS
	cN = bO
	cO = i
	goto G
bU:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		q = l
		r = k
		s = b
		t = d5
		u = d
		v = j
		w = 1719
		x = g
		y = n
		goto a
	}
	hj = 0
	hk = 1719
	hl = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[296])))
	ml = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[297])))
	mm = m.Env.PyDict_SetItem(m, aa, mk, ml)
	a = m.M
	if hj <= mm {
		goto bR
	}
	bV = l
	bW = k
	bX = aa
	bY = hj
	bZ = j
	b0 = hk
	b1 = g
	b2 = n
	goto f
bS:
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = aa
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4 + 1
	if b4 == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	hn = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[282])))
	d6 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[298])))
	ms = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, mr, d6, ms)
	a = m.M
	if b5 == 0 {
		goto cG
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ho {
		ab = b5
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = ho + 1
	ab = b5
aR:
	mw = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[299])))
	mx = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if hs == 0 {
		goto cH
	}
	my = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, ab, hr)
	a = m.M
	p = my
cI:
	if p != 0 {
		goto cJ
	}
	aw = 0
	a8 = l
	a9 = k
	ba = aw
	bb = aw
	bc = z
	bd = aw
	be = aw
	bf = j
	bg = 1725
	bh = g
	bi = n
	am = ab
	bj = aw
	bk = aw
	bl = aw
	goto c
cG:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto aS
	}
	mt = m.G17
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_GivenExceptionMatches(m, hp, mu)
	a = m.M
	if mv != 0 {
		goto cK
	}
	q = l
	r = k
	s = b
	t = z
	u = d
	v = j
	w = 1725
	x = g
	y = n
	goto a
aS:
	hq = Fn6409(m, d6)
	a = m.M
	if hq != 0 {
		ab = hq
		goto aR
	}
	q = l
	r = k
	s = b
	t = z
	u = d
	v = j
	w = 1725
	x = g
	y = n
	goto a
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cH:
	mz = m.Env.PyObject_GetAttr(m, ab, hr)
	a = m.M
	p = mz
	goto cI
cJ:
	ht = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ht {
		goto aT
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hu
	if hu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aT:
	hv = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[282])))
	d7 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[298])))
	mB = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, mA, d7, mB)
	a = m.M
	if b6 == 0 {
		goto cL
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hw {
		ac = b6
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = hw + 1
	ac = b6
aU:
	mF = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[300])))
	mG = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if hA == 0 {
		goto cM
	}
	mH = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, ac, hz)
	a = m.M
	ad = mH
cN:
	hB = 1726
	if ad != 0 {
		goto cO
	}
	cT = 0
	bm = l
	bn = k
	bo = p
	bp = b
	bq = z
	br = d
	bs = cT
	bt = j
	bu = hB
	bv = g
	bw = n
	bx = cT
	by = cT
	bz = ac
	bA = cT
	goto m
aV:
	cW = 0
	bm = l
	bn = k
	bo = p
	bp = b
	bq = z
	br = d
	bs = cW
	bt = j
	bu = jb
	bv = g
	bw = n
	bx = jc
	by = cW
	bz = cW
	bA = cW
	goto m
aW:
	jb = 1726
	jc = 0
	goto aV
cL:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx == 0 {
		goto cP
	}
	mC = m.G17
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_GivenExceptionMatches(m, hx, mD)
	a = m.M
	if mE == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	hy = Fn6409(m, d7)
	a = m.M
	if hy == 0 {
		goto aW
	}
	ac = hy
	goto aU
cM:
	mI = m.Env.PyObject_GetAttr(m, ac, hz)
	a = m.M
	ad = mI
	goto cN
cO:
	hC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hC {
		goto aX
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hD
	if hD != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aX:
	mJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mK = m.G22
	if mJ == mK {
		goto cQ
	}
	b7 = ad
	a2 = 0
	hI = b + 84
	hJ = -2147483646
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	ae = Fn6392(m, b7, hI, hJ)
	a = m.M
	if a2 == 0 {
		goto M
	}
	hK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hK {
		goto M
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hL
	if hL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
M:
	hM = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hM {
		goto aY
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hN
	if hN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aY:
	if ae != 0 {
		goto cS
	}
	jb = hB
	jc = 0
	goto aV
cQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hE {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hE + 1
cT:
	hF = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hF {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = hF + 1
cU:
	hG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hG {
		goto aZ
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hH
	if hH != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aZ:
	b7 = d8
	a2 = d9
	hI = b + 80
	hJ = 3
	goto cR
cS:
	hO = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[282])))
	ea = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[298])))
	mM = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, mL, ea, mM)
	a = m.M
	if b8 == 0 {
		goto cV
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hP {
		af = b8
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hP + 1
	af = b8
a0:
	mQ = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[301])))
	mR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if hT == 0 {
		goto cW
	}
	mS = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, af, hS)
	a = m.M
	R = mS
cX:
	eb = 1730
	if R != 0 {
		goto cY
	}
	ec = 0
	i5 = af
	i6 = ec
	i7 = eb
	i8 = ec
	i9 = ec
cZ:
	ja = 0
	a8 = l
	a9 = k
	ba = p
	bb = ja
	bc = z
	bd = i5
	be = i6
	bf = j
	bg = i7
	bh = g
	bi = n
	am = ae
	bj = i8
	bk = i9
	bl = ja
	goto c
g:
	i5 = 0
	i6 = cf
	i7 = cg
	i8 = ch
	i9 = ci
	goto cZ
a1:
	en = 0
	cf = en
	cg = 1730
	ch = en
	ci = en
	goto g
cV:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto c0
	}
	mN = m.G17
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, hQ, mO)
	a = m.M
	if mP == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	hR = Fn6409(m, ea)
	a = m.M
	if hR == 0 {
		goto a1
	}
	af = hR
	goto a0
cW:
	mT = m.Env.PyObject_GetAttr(m, af, hS)
	a = m.M
	R = mT
	goto cX
cY:
	hU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hU {
		goto a2
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hV
	if hV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a2:
	hW = 0
	b9 = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[302])))
	mV = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[286])))
	mW = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[282])))
	mX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[303])))
	ca = Fn6396(m, b9+739372, hW, mU, d, mV, mW, mX)
	a = m.M
	if ca == 0 {
		cf = 0
		cg = eb
		ch = hW
		ci = R
		goto g
	}
	mY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	mZ = m.G22
	if mY == mZ {
		goto c1
	}
	a3 = 0
	h1 = b + 84
	cb = R
	h2 = -2147483646
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	S = Fn6392(m, cb, h1, h2)
	a = m.M
	if a3 == 0 {
		goto N
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < h3 {
		goto N
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = h4
	if h4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
N:
	h5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h5 {
		goto a3
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h6
	if h6 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
a3:
	h7 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < h7 {
		goto a4
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = h8
	if h8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
a4:
	cU = 0
	if S != 0 {
		goto c3
	}
	h9 = 0
	cf = h9
	cg = eb
	ch = h9
	ci = cU
	goto g
c1:
	ed = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < hX {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = hX + 1
c4:
	hY = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < hY {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = hY + 1
c5:
	hZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hZ {
		goto a5
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h0
	if h0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a5:
	a3 = ee
	h1 = b + 80
	cb = ed
	h2 = 3
	goto c2
c3:
	ia = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[282])))
	ef = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[298])))
	m1 = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, m0, ef, m1)
	a = m.M
	if cc == 0 {
		goto c6
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ib {
		ag = cc
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ib + 1
	ag = cc
a6:
	m5 = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[304])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if ig == 0 {
		goto c7
	}
	m7 = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, ag, ie)
	a = m.M
	T = m7
c8:
	ih = 1731
	if T != 0 {
		goto c9
	}
	eg = 0
	a8 = l
	a9 = k
	ba = p
	bb = eg
	bc = z
	bd = eg
	be = S
	bf = j
	bg = ih
	bh = g
	bi = n
	am = ae
	bj = eg
	bk = cU
	bl = ag
	goto c
a7:
	cf = S
	cg = 1731
	ch = 0
	ci = cU
	goto g
c6:
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic == 0 {
		goto da
	}
	m2 = m.G17
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, ic, m3)
	a = m.M
	if m4 == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	id = Fn6409(m, ef)
	a = m.M
	if id == 0 {
		goto a7
	}
	ag = id
	goto a6
c7:
	m8 = m.Env.PyObject_GetAttr(m, ag, ie)
	a = m.M
	T = m8
	goto c8
c9:
	ii = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ii {
		goto a8
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ij
	if ij != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a8:
	ik = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[282])))
	eh = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[305])))
	na = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, m9, eh, na)
	a = m.M
	if cd == 0 {
		goto db
	}
	il = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < il {
		ax = cd
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = il + 1
	ax = cd
a9:
	ne = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nf = m.G22
	if ne == nf {
		goto dc
	}
	ay = 0
	a4 = T
	is = -2147483647
	it = b + 80 | 4
dd:
	ng = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	iu = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nh
	az = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[307])))
	if az == 0 {
		iE = ay
		iF = a4
		iG = ax
		goto de
	}
	iv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iv {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = iv + 1
df:
	a5 = m.Env.PyObject_Vectorcall(m, a4, it, is, az)
	a = m.M
	if ay == 0 {
		goto O
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iw {
		goto O
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ix
	if ix != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
O:
	iy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iy {
		goto ba
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iz
	if iz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ba:
	iA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iA {
		goto bb
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iB
	if iB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bb:
	iC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iC {
		goto bc
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iD
	if iD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bc:
	if a5 != 0 {
		goto dg
	}
	ek = 0
	iE = ek
	iF = ek
	iG = ek
de:
	iH = 0
	a8 = l
	a9 = k
	ba = p
	bb = iH
	bc = z
	bd = iE
	be = S
	bf = j
	bg = ih
	bh = g
	bi = n
	am = ae
	bj = iF
	bk = iH
	bl = iG
	goto c
bd:
	cf = S
	cg = 1732
	ch = T
	ci = cU
	goto g
db:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto dh
	}
	nb = m.G17
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_GivenExceptionMatches(m, im, nc)
	a = m.M
	if nd == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	in = Fn6409(m, eh)
	a = m.M
	if in == 0 {
		goto bd
	}
	ax = in
	goto a9
dc:
	ei = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(T)+12))
	io = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < io {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = io + 1
di:
	ip = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < ip {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = ip + 1
dj:
	iq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iq {
		goto be
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ir
	if ir != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
be:
	ay = ej
	a4 = ei
	is = 2
	it = b + 80
	goto dd
dg:
	ni = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nj = m.G22
	if ni == nj {
		goto dk
	}
	a6 = p
	cV = 0
	iM = b + 80 | 4
	iN = -2147483648
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
	nk = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[308])))
	if aA == 0 {
		i0 = a6
		i1 = cV
		i2 = S
		i3 = ae
		i4 = a5
		goto dm
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iO {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = iO + 1
dn:
	iP = m.Env.PyObject_Vectorcall(m, a6, iM, iN, aA)
	a = m.M
	Fn6378(m, cV)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iQ {
		goto bf
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iR
	if iR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bf:
	iS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iS {
		goto bg
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iT
	if iT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bg:
	iU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iU {
		goto bh
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iV
	if iV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bh:
	iW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iW {
		goto bi
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iX
	if iX != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bi:
	iY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iY {
		goto bj
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iZ
	if iZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bj:
	if iP != 0 {
		cx = l
		cy = k
		an = b
		cz = z
		cA = iP
		dj = d
		cB = j
		cC = g
		cD = n
		goto by
	}
	ce = 0
	i0 = ce
	i1 = ce
	i2 = ce
	i3 = ce
	i4 = ce
dm:
	eo = l
	ep = k
	eq = i0
	er = i1
	es = z
	et = i2
	eu = j
	ev = 1725
	ew = g
	ex = n
	ey = i3
	ez = i4
	goto af
dk:
	el = *(*int32)(unsafe.Add(a, uint32(p)+8))
	em = *(*int32)(unsafe.Add(a, uint32(p)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < iI {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = iI + 1
do:
	iJ = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < iJ {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = iJ + 1
dp:
	iK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iK {
		goto bk
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iL
	if iL != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bk:
	a6 = el
	cV = em
	iM = b + 80
	iN = 1
	goto dl
}
func Fn6784(m *base.Module, l0 int32) int32 {
	a := m.M
	var oe, b, of, fk, og, oh, oi, fl, fm, dB, dZ, fn, fo, fp, fq, fr int32
	var fs, d0, oj, ok, ol, om, d1, ft, d2, fu, on, fv, d3, oo, fw, op int32
	var fx, fy, fz, fA, fB, fC, fD, d4, C, ck, fE, fF, d5, oq, or, bz int32
	var dC, a1, os, ot, fG, fH, ou, fI, fJ, d6, cl, ov, ow, d7, dD, d8 int32
	var d9, dE, dF, ea, eb, dG, ec, ox, fK, fL, dH, oy, dI, fM, fN, oz int32
	var fO, fP, ed, dJ, fQ, fR, fS, ee, ef, fT, fU, fV, fW, fX, eg, fY int32
	var oA, oB, oC, fZ, eh, oD, f0, oE, f1, oF, cm, cn, f2, f3, f4, f5 int32
	var f6, oG, f7, oH, oI, oJ, f8, co, f9, ga, gb, gc, oK, oL, gd, oM int32
	var oN, ei, oO, ge, oP, oQ, oR, ej, oS, oT, oU, oV, ek, oW, oX, gf int32
	var oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, cp, pc int32
	var pd, bA, gg, pe, pf, pg, gh, gi, gj, ph, el, pi, a2, gk, pj, gl int32
	var bB, gm, pk, pl, pm, gn, gp, gq, gr, em, pn, gs, po, D, en, gt int32
	var gu, bC, gv, bD, gw, pp, pq, pr, gx, gy, bE, gz, ps, pt, pu, gA int32
	var gB, bF, gC, pv, pw, px, gD, gE, gF, gG, gH, py, gI, pz, a3, gJ int32
	var pA, gK, bG, gL, pB, pC, pD, gM, gN, gO, gP, gQ, pE, eo, pF, a4 int32
	var gR, pG, gS, bH, gT, pH, pI, pJ, gU, gV, gW, gX, U, pK, pL, pM int32
	var pN, pO, pP, pQ, pR, pS, bI, ah, pT, pU, pV, pW, pX, pY, pZ, p0 int32
	var ep, gY, bJ, p1, p2, p3, gZ, g0, g1, g2, g3, g4, p4, g5, p5, a5 int32
	var g6, p6, g7, bK, g8, p7, p8, p9, g9, ha, hb, hc, hd, qa, f, qb int32
	var a6, he, qc, hf, bL, hg, qd, qe, qf, hh, hi, hj, hk, eq, qg, qh int32
	var qi, ai, hl, hm, dK, hn, bM, ho, qj, qk, ql, hp, hq, bN, hr, qm int32
	var qn, qo, hs, ht, hu, hv, qp, qq, aj, qr, qs, qt, qu, hw, hx, hy int32
	var hz, hA, hB, qv, qw, a7, hC, qx, hD, bO, hE, qy, qz, qA, hF, hG int32
	var hH, hI, hJ, qB, qC, h, qD, qE, hK, hL, hM, qF, qG, hN, er, au int32
	var j, hO, hP, qH, qI, qJ, hQ, hR, qK, qL, qM, hS, hT, qN, qO, qP int32
	var hU, hV, qQ, qR, qS, hW, hX, qT, qU, qV, hY, hZ, qW, qX, qY, es int32
	var cq, qZ, q0, q1, q2, ak, q3, q4, et, h0, cr, q5, q6, q7, h1, q8 int32
	var q9, h2, h3, h4, h5, h6, h7, ra, rb, a8, rc, h8, h9, rd, re, rf int32
	var ia, ib, ic, id, rg, rh, al, ri, rj, rk, rl, ie, ig, ih, ii, ij int32
	var ik, rm, rn, a9, il, ro, im, bP, in, rp, rq, rr, io, ip, iq, ir int32
	var is, rs, rt, ba, it, ru, iu, bQ, iv, rv, rw, rx, iw, ix, iy, iz int32
	var iA, ry, rz, bb, iB, rA, iC, bR, iD, rB, rC, rD, iE, iF, iG, iH int32
	var iI, rE, rF, bc, iJ, rG, iK, bS, iL, rH, rI, rJ, iM, iN, iO, iP int32
	var rK, rL, l, bT, H, rM, rN, bd, rO, rP, bU, cs, V, ct, iQ, iR int32
	var iS, iT, rQ, rR, am, cu, rS, rT, be, dL, rU, rV, bV, eu, rW, bW int32
	var ev, iU, iV, av, iW, iX, iY, iZ, i0, i1, i2, i3, rX, rY, aL, ew int32
	var rZ, r0, bf, r1, r2, bX, i4, bY, i5, i6, i7, i8, bg, i9, ja, jb int32
	var jc, jd, je, jf, jg, jh, ji, r3, r4, bZ, b0, jj, jk, jl, jm, b1 int32
	var aw, ax, ay, az, jn, jo, jp, jq, jr, js, r5, r6, r7, jt, ju, r8 int32
	var r9, bh, sa, sb, b2, b3, jv, jw, jx, jy, bi, jz, sc, sd, se, jA int32
	var jB, sf, sg, an, cv, sh, si, bj, sj, sk, b4, b5, jC, jD, jE, jF int32
	var sl, b6, jG, jH, b7, jI, jJ, jK, jL, jM, jN, sm, sn, so, jO, jP int32
	var jQ, b8, jR, sp, sq, sr, jS, jT, ex, ss, st, su, sv, ey, sw, sx int32
	var sy, sz, r, jU, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL int32
	var sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, q, jV, sY, sZ int32
	var s0, jW, s1, s2, s3, jX, s4, s5, s6, jY, s7, s8, s9, jZ, ta, tb int32
	var tc, j0, td, te, tf, j1, tg, th, ti, j2, tj, tk, tl, cw, tm, j3 int32
	var tn, to, tp, aA, tq, j4, j5, j6, j7, j8, j9, ka, kb, tr, ts, tt int32
	var kc, kd, tu, tv, aB, W, ez, ke, tw, tx, ty, kf, tz, tA, tB, cx int32
	var tC, tD, tE, tF, bk, tG, cy, b9, kg, kh, ki, kj, kk, kl, tH, tI int32
	var tJ, km, kn, tK, tL, aM, eA, I, ko, tM, tN, tO, tP, kp, tQ, tR int32
	var tS, tT, eB, tU, tV, tW, tX, J, kq, tY, tZ, t0, kr, t1, t2, t3 int32
	var ks, t4, t5, t6, kt, t7, t8, t9, cz, ua, ku, ub, uc, ud, aN, ue int32
	var kv, kw, kx, ky, kz, kA, ca, kB, kC, kD, kE, kF, kG, uf, ug, uh int32
	var kH, kI, i, kJ, ao, ui, uj, uk, ul, kK, um, un, uo, up, eC, uq int32
	var ur, us, ut, k, kL, kM, uu, uv, uw, kN, kO, ux, uy, uz, kP, kQ int32
	var uA, uB, uC, kR, kS, uD, uE, uF, kT, kU, uG, uH, uI, eD, cA, uJ int32
	var uK, uL, uM, ap, uN, uO, eE, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var uP, uQ, uR, k4, k5, E, k6, dM, k7, uS, uT, uU, k8, k9, uV, uW int32
	var uX, la, lb, uY, uZ, u0, eF, cB, u1, u2, u3, u4, aO, u5, cC, eG int32
	var lc, u6, u7, u8, ld, le, lf, u9, va, g, X, lg, eH, lh, vb, vc int32
	var vd, li, lj, ve, vf, vg, eI, cD, vh, vi, vj, vk, aC, vl, cE, vm int32
	var vn, vo, lk, vp, vq, ll, lm, ln, lo, Y, lp, eJ, lq, vr, vs, vt int32
	var lr, ls, vu, vv, vw, eK, cF, vx, vy, vz, vA, aD, vB, cG, vC, vD int32
	var vE, lt, vF, vG, lu, lv, lw, lx, aE, ly, lz, lA, vH, vI, vJ, lB int32
	var cH, vK, vL, vM, vN, aF, lC, vO, cI, vP, vQ, vR, lD, vS, vT, lE int32
	var lF, lG, lH, lI, vU, vV, bl, vW, lJ, lK, vX, vY, vZ, lL, lM, lN int32
	var lO, Z, lP, eL, lQ, v0, v1, v2, lR, lS, v3, v4, v5, eM, cJ, v6 int32
	var v7, v8, v9, aP, wa, cK, lT, lU, wb, wc, wd, lV, lW, aa, lX, eN int32
	var lY, we, wf, wg, lZ, l1, wh, wi, wj, eO, cL, wk, wl, wm, wn, aQ int32
	var wo, cM, l2, l3, wp, wq, wr, l4, l5, F, l6, dN, l7, ws, wt, wu int32
	var l8, l9, wv, ww, wx, ma, mb, wy, wz, wA, eP, cN, wB, wC, wD, wE int32
	var aR, wF, cO, mc, md, wG, wH, wI, me, mf, ab, mg, eQ, mh, wJ, wK int32
	var wL, mi, mj, wM, wN, wO, eR, cP, wP, wQ, wR, wS, aS, wT, cQ, mk int32
	var ml, wU, wV, wW, mm, mn, ac, mo, eS, mp, wX, wY, wZ, mq, mr, w0 int32
	var w1, w2, eT, cR, w3, w4, w5, w6, aT, w7, cS, ms, mt, w8, w9, xa int32
	var mu, mv, mw, K, dO, xb, xc, xd, mx, xe, xf, xg, my, xh, xi, xj int32
	var mz, mA, xk, xl, xm, mB, mC, s, mD, cT, mE, xn, xo, xp, mF, mG int32
	var xq, xr, xs, mH, mI, xt, xu, xv, mJ, mK, xw, xx, xy, eU, cU, xz int32
	var xA, xB, xC, aU, xD, cV, mL, mM, xE, xF, xG, mN, mO, t, mP, cW int32
	var mQ, xH, xI, xJ, mR, mS, xK, xL, xM, mT, mU, xN, xO, xP, mV, mW int32
	var xQ, xR, xS, eV, cX, xT, xU, xV, xW, aV, xX, cY, mX, mY, xY, xZ int32
	var x0, mZ, m0, ad, m1, eW, m2, x1, x2, x3, m3, m4, x4, x5, x6, eX int32
	var cZ, x7, x8, x9, ya, aW, yb, c0, m5, m6, yc, yd, ye, m7, m8, cb int32
	var m9, na, yf, yg, yh, nb, nc, c1, c2, c3, eY, u, v, w, nd, cc int32
	var cd, ce, cf, c4, c5, c6, c7, c8, c9, ne, nf, ng, nh, ni, nj, nk int32
	var nl, nm, nn, no, np, nq, n, o, p, dP, ae, af, ag, nr, aG, aH int32
	var aI, aJ, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, eZ, e0, e1 int32
	var e2, cg, ch, ci, cj, da, aq, ar, as, at, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, nD, nE, nF, nG, nH, nI, fc, x, y, z, A, B, nJ int32
	var nK, nL, nM, nN, db, dc, dd, de, df, dg, fd, L, G, N, O, P int32
	var Q, R, S, T, nO, nP, dQ, dR, dS, dT, dU, dV, dW, dX, nQ, nR int32
	var dh, di, bm, dj, dk, dl, bn, nS, nT, nU, nV, bo, bp, bq, br, bs int32
	var bt, nW, nX, dm, dn, do, dp, dq, bu, bv, bw, bx, by, nY, nZ, dr int32
	var ds, dt, du, aX, aY, aZ, a0, n0, n1, dv, dw, dx, dy, dz, dA, fe int32
	var n2, n3, n4, yi, yj, yk, ff, fg, n5, n6, n7, n8, d, c, e, yl int32
	var n9, ym, yn, fh, oa, dY, yo, ob, oc, yp, yq, yr, ys, aK, yt, yu int32
	var od, fi, fj int32
	var yv, yw, yx, yy, yz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = on, q3, rc, tq, tG, ue, uN, u5, vl, vB, vO, vW, wa, wo, wF, wT
	_, _, _, _ = w7, xD, xX, yb
	oe = m.G0
	b = oe - 256
	m.G0 = b
	of = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[309])))
	if fk == 0 {
		goto bV
	}
	if fk != l0 {
		goto bW
	}
	fi = 0
	fj = b
aa:
	m.G0 = fj + 256
	return fi
bV:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fl {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fl + 1
bX:
	fm = m.G1
	*(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[309]))) = l0
	dB = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[310]))) = dB
	dZ = 0
	if dB != 0 {
		goto bY
	}
	d = dZ
	c = b
	e = 1
a:
	yl = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[309])))
	if n9 == 0 {
		goto bZ
	}
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[310])))
	if d^1|base.B2i32(yn == 0) != 0 {
		dY = n9
		goto b0
	}
	fh = m.G1
	Fn6807(m, fh+12578, e, fh+839)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[309])))
	if oa == 0 {
		aK = c
		goto m
	}
	dY = oa
b0:
	yo = m.G1
	*(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[309]))) = 0
	ob = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ob {
		aK = c
		goto m
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = oc
	if oc != 0 {
		aK = c
		goto m
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	aK = c
m:
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[309])))
	if yu != 0 {
		goto b1
	}
	od = -1
b2:
	fi = od
	fj = aK
	goto aa
bW:
	og = m.G1
	oh = m.G6
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	m.Env.PyErr_SetString(m, oi, og+99980)
	a = m.M
	fi = -1
	fj = b
	goto aa
bY:
	fn = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fn {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fn + 1
b3:
	fo = m.G1
	fp = m.Env.PyImport_AddModuleRef(m, fo+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[311]))) = fp
	if fp == 0 {
		d = dZ
		c = b
		e = 1
		goto a
	}
	fq = m.G1
	fr = m.Env.PyImport_AddModuleRef(m, fq+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[312]))) = fr
	if fr == 0 {
		d = dZ
		c = b
		e = 1
		goto a
	}
	fs = 0
	d0 = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[309])))
	ok = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[311])))
	ol = m.Env.PyObject_SetAttrString(m, oj, d0+79008, ok)
	a = m.M
	if !(fs <= ol) {
		d = fs
		c = b
		e = 1
		goto a
	}
	om = m.G7
	d1 = *(*int32)(unsafe.Add(a, uint32(om)))
	if d1&-65536 == 51314688 {
		goto b4
	}
	ft = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(d1) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(d1)>>(uint(ft)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d2 + 12583
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d2 + 43003
	fu = b + 48
	on = m.Env.PyOS_snprintf(m, fu, int32(200), d2+57353, b+ft)
	a = m.M
	fv = 1
	d3 = 0
	oo = m.Env.PyErr_WarnEx(m, d3, fu, fv)
	a = m.M
	if oo < d3 {
		d = d3
		c = b
		e = fv
		goto a
	}
b4:
	fw = 0
	op = m.G1
	fx = m.Env.PyTuple_New(m, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[313]))) = fx
	if fx == 0 {
		d = fw
		c = b
		e = 1
		goto a
	}
	fy = 0
	fz = m.G1
	fA = m.Env.PyBytes_FromStringAndSize(m, fz+104795, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[314]))) = fA
	if fA == 0 {
		d = fy
		c = b
		e = 1
		goto a
	}
	fB = 0
	fC = m.G1
	fD = m.Env.PyUnicode_FromStringAndSize(m, fC+104795, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[315]))) = fD
	if fD == 0 {
		d = fB
		c = b
		e = 1
		goto a
	}
	d4 = 0
	C = m.Env.PyBytes_FromStringAndSize(m, d4, int32(5631))
	a = m.M
	if C == d4 {
		d = d4
		c = b
		e = 1
		goto a
	}
	ck = C + 16
	fE = 0
	fF = fE
	d5 = fE
b5:
	oq = m.G1
	or = int32(*(*uint8)(unsafe.Add(a, uint32(oq+533056+d5))))
	bz = fF
	dC = or | 65280
	a1 = d5 + 1
b6:
	if dC&1 == 0 {
		goto b7
	}
	os = m.G1
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(os+533056+a1))))
	*(*uint8)(unsafe.Add(a, uint32(ck+bz))) = uint8(ot)
	fG = 1
	dE = bz + fG
	dF = a1 + fG
b8:
	if 5631 <= uint32(dE) {
		goto b9
	}
	if dC&512 == 0 {
		fF = dE
		d5 = dF
		goto b5
	}
	bz = dE
	dC = int32(uint32(dC) >> 1)
	a1 = dF
	goto b6
b9:
	if dF != 3412 {
		goto ca
	}
	ea = 0
	eb = ea
	dG = ea
	ec = ea
cb:
	ox = m.G1
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(ox+532064+dG))))
	fL = 0
	dH = m.Env.PyUnicode_DecodeUTF8(m, ck+eb, fK, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dH
	if dH == fL {
		dI = dH
		goto ab
	}
	if uint32(ec) < 48 {
		dI = dH
		goto ab
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dI = oy
ab:
	if dI != 0 {
		goto cc
	}
	fM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fM {
		goto ac
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fN
	if fN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	d = 0
	c = b
	e = 1
	goto a
b7:
	fH = a1 + 2
	ou = m.G1
	fI = ou + 533056 + a1
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(fI))))
	d6 = fJ & 255
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(fI+1))))
	if fJ <= -1 {
		goto cd
	}
	d7 = fH
	dD = cl
	d8 = d6
ad:
	d9 = dD + 3
	if d9 == 0 {
		goto ce
	}
	base.MemoryCopy(m, ck+bz, ck+(bz-(d8+dD))+-3, d9)
ce:
	dE = d9 + bz
	dF = d7
	goto b8
cd:
	if !(base.I32_extend8_s(cl) < 0) {
		d7 = fH
		dD = cl & 31
		d8 = cl<<2&384 + d6
		goto ad
	}
	ov = m.G1
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(ov+533056+a1+2))))
	d7 = a1 + 3
	dD = ow
	d8 = cl<<7&16256 + d6
	goto ad
ae:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = n7
	c = b
	e = n8
	goto a
ca:
	yi = m.G1
	yj = m.G6
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	m.Env.PyErr_SetString(m, yk, yi+56996)
	a = m.M
	ff = 0
	fg = 1
	n5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < n5 {
		d = ff
		c = b
		e = fg
		goto a
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = n6
	if n6 != 0 {
		d = ff
		c = b
		e = fg
		goto a
	}
	n7 = ff
	n8 = fg
	goto ae
cf:
	ed = fO
	dJ = -136
cg:
	fQ = m.G1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+532912+dJ+136))))
	fS = m.Env.PyBytes_FromStringAndSize(m, ck+ed, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ+855252+dJ+1336))) = fS
	if fS != 0 {
		goto ch
	}
	ee = 0
	ef = 1
	fT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fT {
		d = ee
		c = b
		e = ef
		goto a
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fU
	if fU == 0 {
		n7 = ee
		n8 = ef
		goto ae
	}
	d = ee
	c = b
	e = ef
	goto a
cc:
	oz = m.G1
	*(*int32)(unsafe.Add(a, uint32(oz+855252+dG+356))) = dI
	fO = eb + fK
	fP = ec + 1
	if fP != 211 {
		eb = fO
		dG = dG + 4
		ec = fP
		goto cb
	}
	goto cf
ci:
	fW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fW {
		goto af
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fX
	if fX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
af:
	eg = 356
cj:
	fY = 1
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA+855252+eg)))
	oC = m.Env.PyObject_Hash(m, oB)
	a = m.M
	if oC == -1 {
		goto ck
	}
	fZ = eg + 4
	if fZ == 1336 {
		goto cl
	}
	eg = fZ
	goto cj
ch:
	fV = dJ + 4
	if fV != 0 {
		ed = ed + fR
		dJ = fV
		goto cg
	}
	goto ci
cl:
	eh = 0
	oD = m.G1
	f0 = m.Env.PyLong_FromLong(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[316]))) = f0
	if f0 == eh {
		d = eh
		c = b
		e = fY
		goto a
	}
	oE = m.Env.PyErr_Occurred(m)
	a = m.M
	if oE != 0 {
		goto b
	}
	f1 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if f1 == 0 {
		goto v
	}
	oF = m.G1
	cm = m.Env.PyUnicode_FromStringAndSize(m, oF+86943, int32(9))
	a = m.M
	if cm == 0 {
		goto v
	}
	cn = m.Env.PyObject_GetItem(m, f1, cm)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < f2 {
		goto ag
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = f3
	if f3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ag:
	if cn == 0 {
		goto v
	}
	f4 = m.Env.PyObject_IsTrue(m, cn)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < f5 {
		goto ah
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = f6
	if f6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ah:
	if f4 == -1 {
		goto v
	}
	oG = m.G1
	*(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[317]))) = f4
cm:
	oJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = oJ
	f8 = 1
	co = m.Env.PyTuple_Pack(m, f8, b)
	a = m.M
	if co == 0 {
		goto cn
	}
	f9 = m.G1
	ga = Fn6785(m, 0, f9+741808, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[318]))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gb {
		gd = ga
		goto co
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = gc
	if gc != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cp:
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[318])))
	gd = oL
co:
	if gd != 0 {
		goto ai
	}
cn:
	oM = m.Env.PyErr_Occurred(m)
	a = m.M
	if oM == 0 {
		goto ai
	}
	d = 1
	c = b
	e = f8
	goto a
ck:
	d = 0
	c = b
	e = fY
	goto a
b:
	n4 = 1
	d = n4
	c = b
	e = n4
	goto a
v:
	f7 = 1
	oH = m.G1
	*(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[317]))) = f7
	oI = m.Env.PyErr_Occurred(m)
	a = m.M
	if oI == 0 {
		goto cm
	}
	d = 1
	c = b
	e = f7
	goto a
ai:
	oN = m.Env.PyErr_Occurred(m)
	a = m.M
	if oN != 0 {
		goto b
	}
	ei = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[318])))
	ge = Fn6785(m, oO, ei+741896, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[319]))) = ge
	if ge != 0 {
		goto cq
	}
	oP = m.Env.PyErr_Occurred(m)
	a = m.M
	if oP != 0 {
		goto b
	}
cq:
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[320])))
	if oR == 0 {
		goto cr
	}
	ej = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[309])))
	oT = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[321])))
	oU = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[322])))
	oV = m.Env.PyObject_SetAttr(m, oS, oT, oU)
	a = m.M
	if oV < 0 {
		goto b
	}
cr:
	ek = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ek == 0 {
		goto b
	}
	oW = m.G1
	oX = m.Env.PyDict_GetItemString(m, ek, oW+12583)
	a = m.M
	if oX != 0 {
		goto cs
	}
	gf = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[309])))
	oZ = m.Env.PyDict_SetItemString(m, ek, gf+12583, oY)
	a = m.M
	if oZ < 0 {
		goto b
	}
cs:
	o0 = Fn6786(m)
	a = m.M
	if o0 < 0 {
		goto b
	}
	o1 = Fn6787(m)
	a = m.M
	if o1 < 0 {
		goto b
	}
	o2 = Fn6788(m)
	a = m.M
	if o2 < 0 {
		goto b
	}
	o3 = Fn6789(m)
	a = m.M
	if o3 < 0 {
		goto b
	}
	o4 = Fn6790(m)
	a = m.M
	if o4 < 0 {
		goto b
	}
	o5 = Fn6791(m)
	a = m.M
	if o5 < 0 {
		goto b
	}
	o6 = Fn6792(m)
	a = m.M
	if o6 < 0 {
		goto b
	}
	o7 = Fn6793(m)
	a = m.M
	if o7 < 0 {
		goto b
	}
	o8 = Fn6794(m)
	a = m.M
	if o8 < 0 {
		goto b
	}
	o9 = Fn6795(m)
	a = m.M
	if o9 < 0 {
		goto b
	}
	pa = Fn6796(m)
	a = m.M
	if pa < 0 {
		goto b
	}
	pb = Fn6797(m)
	a = m.M
	if pb < 0 {
		goto b
	}
	cp = 0
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[323])))
	bA = Fn6798(m, pd, cp, cp)
	a = m.M
	if bA == cp {
		goto b
	}
	gg = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[310])))
	pf = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[323])))
	pg = m.Env.PyDict_SetItem(m, pe, pf, bA)
	a = m.M
	if 0 <= pg {
		goto ct
	}
	z = 1
	A = bA
	B = cp
f:
	nJ = z
	nK = A
	nL = B
	nM = 0
cu:
	nN = 0
	db = nJ
	dc = nK
	dd = nN
	de = nL
	df = nN
	dg = nM
w:
	fd = 0
	L = db
	G = dc
	N = dd
	O = fd
	P = fd
	Q = de
	R = df
	S = dg
	T = fd
h:
	nO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nO {
		goto aj
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nP
	if nP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	if O == 0 {
		dh = L
		di = N
		bm = P
		dj = Q
		dk = R
		dl = S
		bn = T
		goto C
	}
	dQ = L
	dR = N
	dS = O
	dT = P
	dU = Q
	dV = R
	dW = S
	dX = T
cv:
	nQ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < nQ {
		dh = dQ
		di = dR
		bm = dT
		dj = dU
		dk = dV
		dl = dW
		bn = dX
		goto C
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = nR
	if nR != 0 {
		dh = dQ
		di = dR
		bm = dT
		dj = dU
		dk = dV
		dl = dW
		bn = dX
		goto C
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	dh = dQ
	di = dR
	bm = dT
	dj = dU
	dk = dV
	dl = dW
	bn = dX
C:
	if bm == 0 {
		goto D
	}
	nS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nS {
		goto D
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = nT
	if nT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
D:
	if bn == 0 {
		goto E
	}
	nU = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nU {
		goto E
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nV
	if nV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
E:
	if di == 0 {
		dm = b
		dn = dh
		do = dj
		dp = dk
		dq = dl
		goto F
	}
	bo = b
	bp = dh
	bq = di
	br = dj
	bs = dk
	bt = dl
x:
	nW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nW {
		dm = bo
		dn = bp
		do = br
		dp = bs
		dq = bt
		goto F
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nX
	if nX != 0 {
		dm = bo
		dn = bp
		do = br
		dp = bs
		dq = bt
		goto F
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	dm = bo
	dn = bp
	do = br
	dp = bs
	dq = bt
F:
	if dp == 0 {
		dr = dm
		ds = dn
		dt = do
		du = dq
		goto G
	}
	bu = dm
	bv = dn
	bw = do
	bx = dp
	by = dq
y:
	nY = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < nY {
		dr = bu
		ds = bv
		dt = bw
		du = by
		goto G
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = nZ
	if nZ != 0 {
		dr = bu
		ds = bv
		dt = bw
		du = by
		goto G
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	dr = bu
	ds = bv
	dt = bw
	du = by
G:
	if du == 0 {
		dv = dr
		dw = ds
		dx = dt
		goto H
	}
	aX = dr
	aY = ds
	aZ = dt
	a0 = du
q:
	n0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < n0 {
		dv = aX
		dw = aY
		dx = aZ
		goto H
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = n1
	if n1 != 0 {
		dv = aX
		dw = aY
		dx = aZ
		goto H
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	dv = aX
	dw = aY
	dx = aZ
H:
	if dx != 0 {
		dy = dv
		dz = dw
		dA = dx
		goto I
	}
	d = 1
	c = dv
	e = dw
	goto a
I:
	fe = 1
	n2 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < n2 {
		d = fe
		c = dy
		e = dz
		goto a
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = n3
	if n3 != 0 {
		d = fe
		c = dy
		e = dz
		goto a
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	d = fe
	c = dy
	e = dz
	goto a
ct:
	gh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gh {
		goto ak
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gi
	if gi != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ak:
	gj = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ph
	el = 1
	pi = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[325])))
	a2 = Fn6798(m, pi, b+48, el)
	a = m.M
	if a2 == 0 {
		d = el
		c = b
		e = 2
		goto a
	}
	gk = 2
	pj = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[324])))
	bB = Fn6799(m, a2, gl)
	a = m.M
	if bB == 0 {
		z = gk
		A = a2
		B = cp
		goto f
	}
	gm = 0
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[310])))
	pm = m.Env.PyDict_SetItem(m, pl, gl, bB)
	a = m.M
	if pm < gm {
		aw = gk
		ax = a2
		ay = bB
		az = gm
		goto j
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gn {
		goto al
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gp
	if gp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
al:
	gq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gq {
		goto am
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gr
	if gr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
am:
	em = m.G1
	yv = *(*int64)(unsafe.Add(a, uint32(em)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = yv
	pn = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pn
	gs = 3
	po = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[328])))
	D = Fn6798(m, po, b+48, gs)
	a = m.M
	if D == 0 {
		d = el
		c = b
		e = gs
		goto a
	}
	en = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[327])))
	gu = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[329])))
	bC = 3
	gv = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[326])))
	bD = Fn6799(m, D, gv)
	a = m.M
	if bD == 0 {
		x = bC
		y = D
		goto d
	}
	gw = 0
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[310])))
	pr = m.Env.PyDict_SetItem(m, pq, gv, bD)
	a = m.M
	if pr < gw {
		e3 = bC
		e4 = D
		e5 = bD
		e6 = gw
		goto J
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gx {
		goto an
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gy
	if gy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
an:
	bE = Fn6799(m, D, gu)
	a = m.M
	if bE == 0 {
		x = bC
		y = D
		goto d
	}
	gz = 0
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[310])))
	pu = m.Env.PyDict_SetItem(m, pt, gu, bE)
	a = m.M
	if pu < gz {
		aq = bC
		ar = D
		as = bE
		at = gz
		goto i
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gA {
		goto ao
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gB
	if gB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ao:
	bF = Fn6799(m, D, gt)
	a = m.M
	if bF == 0 {
		x = bC
		y = D
		goto d
	}
	gC = 0
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[310])))
	px = m.Env.PyDict_SetItem(m, pw, gt, bF)
	a = m.M
	if px < gC {
		aw = bC
		ax = D
		ay = bF
		az = gC
		goto j
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gD {
		goto ap
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gE
	if gE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ap:
	gF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gF {
		goto aq
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gG
	if gG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	gH = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = py
	gI = 1
	pz = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[331])))
	a3 = Fn6798(m, pz, b+48, gI)
	a = m.M
	if a3 != 0 {
		goto cw
	}
	d = gI
	c = b
	e = 4
	goto a
d:
	z = x
	A = y
	B = 0
	goto f
ar:
	fc = 0
	L = nD
	G = nE
	N = fc
	O = nF
	P = fc
	Q = nG
	R = nH
	S = nI
	T = fc
	goto h
K:
	nD = e7
	nE = e8
	nF = e9
	nG = fa
	nH = 0
	nI = fb
	goto ar
J:
	e7 = e3
	e8 = e4
	e9 = e5
	fa = e6
	fb = 0
	goto K
i:
	e7 = aq
	e8 = ar
	e9 = as
	fa = 0
	fb = at
	goto K
o:
	da = 0
	L = cg
	G = ch
	N = da
	O = da
	P = ci
	Q = da
	R = cj
	S = da
	T = da
	goto h
L:
	L = H
	G = l
	N = eZ
	O = am
	P = 0
	Q = e0
	R = e1
	S = e2
	T = V
	goto h
as:
	eZ = av
	e0 = nC
	e1 = aL
	e2 = 0
	goto L
at:
	nB = 0
	db = nx
	dc = ny
	dd = nz
	de = nB
	df = nA
	dg = nB
	goto w
au:
	db = ns
	dc = nt
	dd = nu
	de = nv
	df = 0
	dg = nw
	goto w
k:
	ns = aG
	nt = aH
	nu = aI
	nv = 0
	nw = aJ
	goto au
n:
	aX = b
	aY = jU
	aZ = 0
	a0 = r
	goto q
l:
	aX = b
	aY = jU
	aZ = q
	a0 = r
	goto q
g:
	nr = 0
	bo = b
	bp = ae
	bq = af
	br = ag
	bs = nr
	bt = nr
	goto x
z:
	bo = b
	bp = eA
	bq = aM
	br = I
	bs = dP
	bt = 0
	goto x
r:
	bo = b
	bp = eA
	bq = aM
	br = I
	bs = J
	bt = 0
	goto x
c:
	nJ = n
	nK = o
	nL = 0
	nM = p
	goto cu
av:
	nq = 0
	dQ = nk
	dR = nl
	dS = nm
	dT = nn
	dU = nq
	dV = no
	dW = nq
	dX = np
	goto cv
aw:
	nk = nf
	nl = ng
	nm = nh
	nn = ni
	no = 0
	np = nj
	goto av
s:
	ne = 0
	nf = c7
	ng = ne
	nh = c8
	ni = c9
	nj = ne
	goto aw
t:
	nf = c4
	ng = g
	nh = c5
	ni = c6
	nj = 0
	goto aw
p:
	ns = cc
	nt = cd
	nu = ce
	nv = cf
	nw = 0
	goto au
A:
	jQ = 0
	b8 = m.Env.PySet_New(m, jQ)
	a = m.M
	if b8 != 0 {
		goto cx
	}
	d = f
	c = b
	e = 47
	goto a
cy:
	jo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jo {
		goto ax
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jp
	if jp != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ax:
	jq = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jq {
		goto ay
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jr
	if jr != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ay:
	js = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[310])))
	r6 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[332])))
	r7 = m.Env.PyDict_SetItem(m, r5, r6, b1)
	a = m.M
	if 0 <= r7 {
		goto cz
	}
	dy = b
	dz = 43
	dA = b1
	goto I
j:
	jn = 0
	nD = aw
	nE = ax
	nF = ay
	nG = jn
	nH = az
	nI = jn
	goto ar
cw:
	gJ = 4
	pA = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[330])))
	bG = Fn6799(m, a3, gK)
	a = m.M
	if bG == 0 {
		x = gJ
		y = a3
		goto d
	}
	gL = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[310])))
	pD = m.Env.PyDict_SetItem(m, pC, gK, bG)
	a = m.M
	if pD < gL {
		aw = gJ
		ax = a3
		ay = bG
		az = gL
		goto j
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gM {
		goto az
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gN
	if gN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
az:
	gO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gO {
		goto aA
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gP
	if gP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aA:
	gQ = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pE
	eo = 1
	pF = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[334])))
	a4 = Fn6798(m, pF, b+48, eo)
	a = m.M
	if a4 == 0 {
		d = eo
		c = b
		e = 5
		goto a
	}
	gR = 5
	pG = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[333])))
	bH = Fn6799(m, a4, gS)
	a = m.M
	if bH == 0 {
		x = gR
		y = a4
		goto d
	}
	gT = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[310])))
	pJ = m.Env.PyDict_SetItem(m, pI, gS, bH)
	a = m.M
	if pJ < gT {
		aw = gR
		ax = a4
		ay = bH
		az = gT
		goto j
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gU {
		goto aB
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gV
	if gV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aB:
	gW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gW {
		goto aC
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gX
	if gX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aC:
	U = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pN
	yw = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = yw
	pO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pP
	yx = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = yx
	pQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = pQ
	pR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = pR
	pS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[345])))
	bI = Fn6798(m, pS, b+48, 12)
	a = m.M
	if bI == 0 {
		d = eo
		c = b
		e = 6
		goto a
	}
	ah = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pT
	pU = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pW
	yy = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = yy
	pX = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pY
	yz = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = yz
	pZ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p0
	ep = 0
cA:
	gY = *(*int32)(unsafe.Add(a, uint32(b+48+ep)))
	bJ = Fn6799(m, bI, gY)
	a = m.M
	if bJ == 0 {
		goto aD
	}
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[310])))
	p3 = m.Env.PyDict_SetItem(m, p2, gY, bJ)
	a = m.M
	if p3 < 0 {
		goto aD
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gZ {
		goto aE
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g0
	if g0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aE:
	g1 = ep + 4
	if g1 != 48 {
		ep = g1
		goto cA
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < g2 {
		goto aF
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = g3
	if g3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aF:
	g4 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p4
	g5 = 1
	p5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[347])))
	a5 = Fn6798(m, p5, b+48, g5)
	a = m.M
	if a5 != 0 {
		goto cB
	}
	d = g5
	c = b
	e = 8
	goto a
aG:
	hz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hz {
		goto aH
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hA
	if hA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aH:
	if hy == 0 {
		goto B
	}
	hB = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qv
	qw = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[349])))
	a7 = Fn6798(m, qw, b+48, 1)
	a = m.M
	if a7 != 0 {
		goto cC
	}
	d = 1
	c = b
	e = 13
	goto a
aD:
	e3 = 6
	e4 = bI
	e5 = bJ
	e6 = 0
	goto J
cB:
	g6 = 8
	p6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[346])))
	bK = Fn6799(m, a5, g7)
	a = m.M
	if bK == 0 {
		x = g6
		y = a5
		goto d
	}
	g8 = 0
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[310])))
	p9 = m.Env.PyDict_SetItem(m, p8, g7, bK)
	a = m.M
	if p9 < g8 {
		aw = g6
		ax = a5
		ay = bK
		az = g8
		goto j
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g9 {
		goto aI
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ha
	if ha != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aI:
	hb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hb {
		goto aJ
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hc
	if hc != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aJ:
	hd = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qa
	f = 1
	qb = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[349])))
	a6 = Fn6798(m, qb, b+48, f)
	a = m.M
	if a6 == 0 {
		d = f
		c = b
		e = 9
		goto a
	}
	he = 9
	qc = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[350])))
	bL = Fn6799(m, a6, hf)
	a = m.M
	if bL == 0 {
		x = he
		y = a6
		goto d
	}
	hg = 0
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[310])))
	qf = m.Env.PyDict_SetItem(m, qe, hf, bL)
	a = m.M
	if qf < hg {
		aw = he
		ax = a6
		ay = bL
		az = hg
		goto j
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hh {
		goto aK
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hi
	if hi != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aK:
	hj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hj {
		goto aL
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hk
	if hk != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aL:
	eq = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[353])))
	ai = Fn6798(m, qi, b+48, 2)
	a = m.M
	if ai == 0 {
		d = f
		c = b
		e = 10
		goto a
	}
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[352])))
	dK = 10
	hn = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[351])))
	bM = Fn6799(m, ai, hn)
	a = m.M
	if bM == 0 {
		x = dK
		y = ai
		goto d
	}
	ho = 0
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[310])))
	ql = m.Env.PyDict_SetItem(m, qk, hn, bM)
	a = m.M
	if ql < ho {
		aq = dK
		ar = ai
		as = bM
		at = ho
		goto i
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hp {
		goto aM
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hq
	if hq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aM:
	bN = Fn6799(m, ai, hm)
	a = m.M
	if bN == 0 {
		x = dK
		y = ai
		goto d
	}
	hr = 0
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[310])))
	qo = m.Env.PyDict_SetItem(m, qn, hm, bN)
	a = m.M
	if qo < hr {
		aw = dK
		ax = ai
		ay = bN
		az = hr
		goto j
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hs {
		goto aN
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ht
	if ht != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aN:
	hu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hu {
		goto aO
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hv
	if hv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[335])))
	aj = Fn6800(m, qq)
	a = m.M
	if aj == 0 {
		d = f
		c = b
		e = 12
		goto a
	}
	qr = m.G12
	if aj == qr {
		goto aP
	}
	qs = m.G11
	if aj == qs {
		goto aP
	}
	qt = m.G5
	if aj != qt {
		goto cD
	}
aP:
	qu = m.G12
	hy = base.B2i32(aj == qu)
	goto aG
cD:
	hw = 0
	hx = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if hw <= hx {
		hy = hx
		goto aG
	}
	z = 12
	A = aj
	B = hw
	goto f
B:
	hJ = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[354])))
	qC = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[355])))
	h = Fn6801(m, qB, qC)
	a = m.M
	if h != 0 {
		goto cE
	}
	d = f
	c = b
	e = 16
	goto a
cC:
	hC = 13
	qx = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[348])))
	bO = Fn6799(m, a7, hD)
	a = m.M
	if bO == 0 {
		x = hC
		y = a7
		goto d
	}
	hE = 0
	qy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[310])))
	qA = m.Env.PyDict_SetItem(m, qz, hD, bO)
	a = m.M
	if qA < hE {
		aw = hC
		ax = a7
		ay = bO
		az = hE
		goto j
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hF {
		goto aQ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hG
	if hG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aQ:
	hH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hH {
		goto B
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hI
	if hI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto B
cE:
	qD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qE = m.G10
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[356])))
	hM = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[357])))
	if qD != qE {
		goto cF
	}
	qF = m.Env.PyDict_SetItem(m, h, hM, hL)
	a = m.M
	hN = qF
cG:
	er = 0
	if er <= hN {
		goto cH
	}
	z = 17
	A = h
	B = er
	goto f
cF:
	qG = m.Env.PyObject_SetItem(m, h, hM, hL)
	a = m.M
	hN = qG
	goto cG
cH:
	au = 19
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		z = au
		A = h
		B = er
		goto f
	}
	hO = 0
	hP = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[358])))
	qI = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[350])))
	qJ = m.Env.PyDict_SetItem(m, j, qH, qI)
	a = m.M
	if qJ < hO {
		aq = au
		ar = h
		as = j
		at = hO
		goto i
	}
	hQ = 0
	hR = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[359])))
	qL = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[360])))
	qM = m.Env.PyDict_SetItem(m, j, qK, qL)
	a = m.M
	if qM < hQ {
		aq = au
		ar = h
		as = j
		at = hQ
		goto i
	}
	hS = 0
	hT = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[361])))
	qO = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[360])))
	qP = m.Env.PyDict_SetItem(m, j, qN, qO)
	a = m.M
	if qP < hS {
		aq = au
		ar = h
		as = j
		at = hS
		goto i
	}
	hU = 0
	hV = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[362])))
	qR = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[360])))
	qS = m.Env.PyDict_SetItem(m, j, qQ, qR)
	a = m.M
	if qS < hU {
		aq = au
		ar = h
		as = j
		at = hU
		goto i
	}
	hW = 0
	hX = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[363])))
	qU = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[360])))
	qV = m.Env.PyDict_SetItem(m, j, qT, qU)
	a = m.M
	if qV < hW {
		aq = au
		ar = h
		as = j
		at = hW
		goto i
	}
	hY = 0
	hZ = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[364])))
	qX = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[360])))
	qY = m.Env.PyDict_SetItem(m, j, qW, qX)
	a = m.M
	if qY < hY {
		aq = au
		ar = h
		as = j
		at = hY
		goto i
	}
	es = 0
	cq = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[365])))
	q0 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[355])))
	q1 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[310])))
	q2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[366])))
	ak = Fn6802(m, cq+741536, qZ, es, q0, q1, q2)
	a = m.M
	if ak == es {
		aq = au
		ar = h
		as = j
		at = es
		goto i
	}
	q3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	q4 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(ak)+64)) = et
	h0 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < h0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = h0 + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = j
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cr + 1
	if cr == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	q5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q6 = m.G10
	q7 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[368])))
	if q5 != q6 {
		goto cJ
	}
	q8 = m.Env.PyDict_SetItem(m, h, h1, ak)
	a = m.M
	h2 = q8
cK:
	h3 = 0
	if h2 < h3 {
		cg = au
		ch = h
		ci = ak
		cj = h3
		goto o
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < h4 {
		goto aR
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h5
	if h5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aR:
	h6 = 16
	h7 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[354])))
	rb = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[313])))
	a8 = Fn6803(m, ra, rb, h)
	a = m.M
	if a8 == 0 {
		x = h6
		y = h
		goto d
	}
	rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	h8 = 0
	h9 = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[310])))
	re = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[354])))
	rf = m.Env.PyDict_SetItem(m, rd, re, a8)
	a = m.M
	if rf < h8 {
		cg = h6
		ch = h
		ci = a8
		cj = h8
		goto o
	}
	ia = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ia {
		goto aS
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ib
	if ib != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aS:
	ic = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ic {
		goto aT
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = id
	if id != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[335])))
	al = Fn6800(m, rh)
	a = m.M
	if al != 0 {
		goto cL
	}
	d = f
	c = b
	e = 36
	goto a
cJ:
	q9 = m.Env.PyObject_SetItem(m, h, h1, ak)
	a = m.M
	h2 = q9
	goto cK
cL:
	ri = m.G12
	if al == ri {
		goto aU
	}
	rj = m.G11
	if al == rj {
		goto aU
	}
	rk = m.G5
	if al != rk {
		goto cM
	}
aU:
	rl = m.G12
	ih = base.B2i32(al == rl)
cN:
	ii = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ii {
		goto aV
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ij
	if ij != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aV:
	if ih == 0 {
		goto A
	}
	ik = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rm
	rn = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[370])))
	a9 = Fn6798(m, rn, b+48, 1)
	a = m.M
	if a9 != 0 {
		goto cO
	}
	d = 1
	c = b
	e = 37
	goto a
cM:
	ie = 0
	ig = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if ie <= ig {
		ih = ig
		goto cN
	}
	z = 36
	A = al
	B = ie
	goto f
cO:
	il = 37
	ro = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[369])))
	bP = Fn6799(m, a9, im)
	a = m.M
	if bP == 0 {
		x = il
		y = a9
		goto d
	}
	in = 0
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[310])))
	rr = m.Env.PyDict_SetItem(m, rq, im, bP)
	a = m.M
	if rr < in {
		cg = il
		ch = a9
		ci = bP
		cj = in
		goto o
	}
	io = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < io {
		goto aW
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ip
	if ip != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aW:
	iq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iq {
		goto aX
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ir
	if ir != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aX:
	is = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[372])))
	ba = Fn6798(m, rt, b+48, 1)
	a = m.M
	if ba == 0 {
		d = 1
		c = b
		e = 39
		goto a
	}
	it = 39
	ru = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[371])))
	bQ = Fn6799(m, ba, iu)
	a = m.M
	if bQ == 0 {
		x = it
		y = ba
		goto d
	}
	iv = 0
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[310])))
	rx = m.Env.PyDict_SetItem(m, rw, iu, bQ)
	a = m.M
	if rx < iv {
		cg = it
		ch = ba
		ci = bQ
		cj = iv
		goto o
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iw {
		goto aY
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ix
	if ix != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aY:
	iy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iy {
		goto aZ
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iz
	if iz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aZ:
	iA = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[374])))
	bb = Fn6798(m, rz, b+48, 1)
	a = m.M
	if bb == 0 {
		d = 1
		c = b
		e = 40
		goto a
	}
	iB = 40
	rA = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[373])))
	bR = Fn6799(m, bb, iC)
	a = m.M
	if bR == 0 {
		x = iB
		y = bb
		goto d
	}
	iD = 0
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[310])))
	rD = m.Env.PyDict_SetItem(m, rC, iC, bR)
	a = m.M
	if rD < iD {
		cg = iB
		ch = bb
		ci = bR
		cj = iD
		goto o
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iE {
		goto a0
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iF
	if iF != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
a0:
	iG = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iG {
		goto a1
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iH
	if iH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a1:
	iI = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rE
	rF = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[376])))
	bc = Fn6798(m, rF, b+48, 1)
	a = m.M
	if bc == 0 {
		d = 1
		c = b
		e = 41
		goto a
	}
	iJ = 41
	rG = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[375])))
	bS = Fn6799(m, bc, iK)
	a = m.M
	if bS == 0 {
		x = iJ
		y = bc
		goto d
	}
	iL = 0
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[310])))
	rJ = m.Env.PyDict_SetItem(m, rI, iK, bS)
	a = m.M
	if rJ < iL {
		cg = iJ
		ch = bc
		ci = bS
		cj = iL
		goto o
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iM {
		goto a2
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iN
	if iN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
a2:
	iO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iO {
		goto a3
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iP
	if iP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a3:
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[337])))
	l = Fn6800(m, rL)
	a = m.M
	if l == 0 {
		d = 1
		c = b
		e = 43
		goto a
	}
	bT = 0
	H = 43
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[340])))
	bd = Fn6800(m, rN)
	a = m.M
	if bd == 0 {
		e3 = H
		e4 = l
		e5 = bT
		e6 = 0
		goto J
	}
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[375])))
	bU = Fn6800(m, rP)
	a = m.M
	if bU == 0 {
		cs = 0
		L = H
		G = l
		N = cs
		O = bT
		P = bd
		Q = cs
		R = cs
		S = cs
		T = cs
		goto h
	}
	V = Fn6804(m, bd, bU)
	a = m.M
	if V == 0 {
		ct = 0
		L = H
		G = l
		N = ct
		O = bU
		P = bd
		Q = ct
		R = ct
		S = ct
		T = ct
		goto h
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iQ {
		goto a4
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iR
	if iR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a4:
	iS = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iS {
		goto a5
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iT
	if iT != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
a5:
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[336])))
	am = Fn6800(m, rR)
	a = m.M
	if am == 0 {
		cu = 0
		L = H
		G = l
		N = cu
		O = bT
		P = cu
		Q = cu
		R = cu
		S = cu
		T = V
		goto h
	}
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[338])))
	be = Fn6800(m, rT)
	a = m.M
	if be == 0 {
		dL = 0
		eZ = dL
		e0 = dL
		e1 = dL
		e2 = dL
		goto L
	}
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[336])))
	bV = Fn6800(m, rV)
	a = m.M
	if bV != 0 {
		goto cP
	}
	eu = 0
	iX = eu
	iY = eu
	iZ = eu
cQ:
	L = H
	G = l
	N = 0
	O = am
	P = be
	Q = iX
	R = iY
	S = iZ
	T = V
	goto h
cR:
	i0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < i0 {
		goto a6
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = i1
	if i1 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a6:
	i2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < i2 {
		goto a7
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = i3
	if i3 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a7:
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[373])))
	aL = Fn6800(m, rY)
	a = m.M
	if aL != 0 {
		goto cS
	}
	ew = 0
	eZ = av
	e0 = ew
	e1 = ew
	e2 = ew
	goto L
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	rW = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rW
	bW = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bW == 0 {
		ev = 0
		L = H
		G = l
		N = bV
		O = am
		P = be
		Q = ev
		R = ev
		S = ev
		T = V
		goto h
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iU {
		goto a8
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iV
	if iV != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
a8:
	av = Fn6804(m, be, bW)
	a = m.M
	if av != 0 {
		goto cR
	}
	iW = 0
	iX = iW
	iY = bW
	iZ = iW
	goto cQ
cS:
	rZ = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[377])))
	bf = Fn6800(m, r0)
	a = m.M
	if bf == 0 {
		nC = 0
		goto as
	}
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[371])))
	bX = Fn6800(m, r2)
	a = m.M
	if bX == 0 {
		i4 = 0
		L = H
		G = l
		N = av
		O = am
		P = bf
		Q = i4
		R = aL
		S = i4
		T = V
		goto h
	}
	bY = Fn6804(m, bf, bX)
	a = m.M
	if bY == 0 {
		L = H
		G = l
		N = av
		O = am
		P = bf
		Q = 0
		R = aL
		S = bX
		T = V
		goto h
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < i5 {
		goto a9
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = i6
	if i6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a9:
	i7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < i7 {
		goto ba
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = i8
	if i8 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	bg = Fn6805(m, b+48, 5)
	a = m.M
	if bg == 0 {
		nC = bY
		goto as
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < i9 {
		goto bb
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ja
	if ja != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bb:
	jb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jb {
		goto bc
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jc
	if jc != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bc:
	jd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jd {
		goto bd
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = je
	if je != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bd:
	jf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jf {
		goto be
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jg
	if jg != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
be:
	jh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jh {
		goto bf
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ji
	if ji != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bf:
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[336])))
	bZ = Fn6800(m, r4)
	a = m.M
	if bZ == 0 {
		aq = H
		ar = l
		as = bT
		at = bg
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	b0 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if b0 == 0 {
		e7 = H
		e8 = l
		e9 = bT
		fa = bZ
		fb = bg
		goto K
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jj {
		goto bg
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jk
	if jk != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bg:
	jl = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jl {
		goto bh
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jm
	if jm != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bh:
	b1 = Fn6804(m, l, b0)
	a = m.M
	if b1 != 0 {
		goto cy
	}
	aw = H
	ax = l
	ay = bT
	az = b0
	goto j
cz:
	jt = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jt {
		goto bi
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ju
	if ju != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bi:
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[378])))
	bh = Fn6800(m, r9)
	a = m.M
	if bh == 0 {
		d = 1
		c = b
		e = 44
		goto a
	}
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[332])))
	b2 = Fn6800(m, sb)
	a = m.M
	if b2 == 0 {
		dy = b
		dz = 44
		dA = bh
		goto I
	}
	b3 = Fn6804(m, bh, b2)
	a = m.M
	if b3 == 0 {
		bu = b
		bv = 44
		bw = bh
		bx = b2
		by = 0
		goto y
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jv {
		goto bj
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jw
	if jw != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bj:
	jx = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jx {
		goto bk
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jy
	if jy != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bk:
	bi = 0
	jz = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[310])))
	sd = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[379])))
	se = m.Env.PyDict_SetItem(m, sc, sd, b3)
	a = m.M
	if !(bi <= se) {
		cc = 44
		cd = b3
		ce = bi
		cf = 0
		goto p
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jA {
		goto bl
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jB
	if jB != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bl:
	sf = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[338])))
	an = Fn6800(m, sg)
	a = m.M
	if an == 0 {
		d = 1
		c = b
		e = 45
		goto a
	}
	cv = 45
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[378])))
	bj = Fn6800(m, si)
	a = m.M
	if bj == 0 {
		cc = cv
		cd = an
		ce = bi
		cf = 0
		goto p
	}
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[354])))
	b4 = Fn6800(m, sk)
	a = m.M
	if b4 == 0 {
		nx = cv
		ny = an
		nz = bi
		nA = bj
		goto at
	}
	b5 = Fn6804(m, bj, b4)
	a = m.M
	if b5 == 0 {
		db = cv
		dc = an
		dd = bi
		de = b4
		df = bj
		dg = 0
		goto w
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jC {
		goto bm
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jD
	if jD != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bm:
	jE = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jE {
		goto bn
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jF
	if jF != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	sl = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sl
	b6 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if b6 == 0 {
		aG = cv
		aH = an
		aI = bi
		aJ = b5
		goto k
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jG {
		goto bo
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jH
	if jH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bo:
	b7 = Fn6804(m, an, b6)
	a = m.M
	if b7 == 0 {
		cc = cv
		cd = an
		ce = bi
		cf = b6
		goto p
	}
	jI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jI {
		goto bp
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jJ
	if jJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bp:
	jK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jK {
		goto bq
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jL
	if jL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bq:
	jM = 0
	jN = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[310])))
	sn = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[380])))
	so = m.Env.PyDict_SetItem(m, sm, sn, b7)
	a = m.M
	if !(jM <= so) {
		aX = b
		aY = 45
		aZ = jM
		a0 = b7
		goto q
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jO {
		goto A
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jP
	if jP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto A
cx:
	jR = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[310])))
	sq = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[381])))
	sr = m.Env.PyDict_SetItem(m, sp, sq, b8)
	a = m.M
	if !(0 <= sr) {
		aX = b
		aY = 47
		aZ = jQ
		a0 = b8
		goto q
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jS {
		goto br
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jT
	if jT != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
br:
	ex = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[310])))
	st = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[382])))
	su = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[383])))
	sv = m.Env.PyDict_SetItem(m, ss, st, su)
	a = m.M
	if !(0 <= sv) {
		d = f
		c = b
		e = 48
		goto a
	}
	ey = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[310])))
	sx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[384])))
	sy = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[385])))
	sz = m.Env.PyDict_SetItem(m, sw, sx, sy)
	a = m.M
	if !(0 <= sz) {
		d = f
		c = b
		e = 49
		goto a
	}
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		d = f
		c = b
		e = 52
		goto a
	}
	jU = 52
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[359])))
	sC = m.G11
	sD = m.Env.PyDict_SetItem(m, r, sB, sC)
	a = m.M
	if sD < 0 {
		goto n
	}
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[361])))
	sG = m.G11
	sH = m.Env.PyDict_SetItem(m, r, sF, sG)
	a = m.M
	if sH < 0 {
		goto n
	}
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[362])))
	sK = m.G11
	sL = m.Env.PyDict_SetItem(m, r, sJ, sK)
	a = m.M
	if sL < 0 {
		goto n
	}
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[363])))
	sO = m.G12
	sP = m.Env.PyDict_SetItem(m, r, sN, sO)
	a = m.M
	if sP < 0 {
		goto n
	}
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[386])))
	sS = m.G5
	sT = m.Env.PyDict_SetItem(m, r, sR, sS)
	a = m.M
	if sT < 0 {
		goto n
	}
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[387])))
	sW = m.G11
	sX = m.Env.PyDict_SetItem(m, r, sV, sW)
	a = m.M
	if sX < 0 {
		goto n
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		goto n
	}
	jV = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[359])))
	sZ = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[360])))
	s0 = m.Env.PyDict_SetItem(m, q, sY, sZ)
	a = m.M
	if s0 < 0 {
		goto l
	}
	jW = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[361])))
	s2 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[360])))
	s3 = m.Env.PyDict_SetItem(m, q, s1, s2)
	a = m.M
	if s3 < 0 {
		goto l
	}
	jX = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[362])))
	s5 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[360])))
	s6 = m.Env.PyDict_SetItem(m, q, s4, s5)
	a = m.M
	if s6 < 0 {
		goto l
	}
	jY = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[363])))
	s8 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[360])))
	s9 = m.Env.PyDict_SetItem(m, q, s7, s8)
	a = m.M
	if s9 < 0 {
		goto l
	}
	jZ = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[386])))
	tb = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[388])))
	tc = m.Env.PyDict_SetItem(m, q, ta, tb)
	a = m.M
	if tc < 0 {
		goto l
	}
	j0 = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[387])))
	te = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[360])))
	tf = m.Env.PyDict_SetItem(m, q, td, te)
	a = m.M
	if tf < 0 {
		goto l
	}
	j1 = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[389])))
	th = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[390])))
	ti = m.Env.PyDict_SetItem(m, q, tg, th)
	a = m.M
	if ti < 0 {
		goto l
	}
	j2 = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[391])))
	tk = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[392])))
	tl = m.Env.PyDict_SetItem(m, q, tj, tk)
	a = m.M
	if tl < 0 {
		goto l
	}
	cw = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[393])))
	j3 = 0
	tn = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[355])))
	to = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[310])))
	tp = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[394])))
	aA = Fn6802(m, cw+741552, tm, j3, tn, to, tp)
	a = m.M
	if aA == j3 {
		goto l
	}
	tq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+68)) = r
	j4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j4 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = j4 + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = q
	j5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < j5 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = j5 + 1
cU:
	j6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j6 {
		goto bs
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j7
	if j7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bs:
	j8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < j8 {
		goto bt
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = j9
	if j9 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bt:
	ka = 0
	kb = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[310])))
	ts = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[393])))
	tt = m.Env.PyDict_SetItem(m, tr, ts, aA)
	a = m.M
	if !(ka <= tt) {
		z = 52
		A = aA
		B = ka
		goto f
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kc {
		goto bu
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kd
	if kd != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bu:
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[344])))
	aB = Fn6800(m, tv)
	a = m.M
	if aB == 0 {
		d = f
		c = b
		e = 107
		goto a
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		aX = b
		aY = 107
		aZ = 0
		a0 = aB
		goto q
	}
	ez = 107
	ke = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[395])))
	tx = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[350])))
	ty = m.Env.PyDict_SetItem(m, W, tw, tx)
	a = m.M
	if !(0 <= ty) {
		bu = b
		bv = ez
		bw = 0
		bx = W
		by = aB
		goto y
	}
	kf = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[391])))
	tA = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[396])))
	tB = m.Env.PyDict_SetItem(m, W, tz, tA)
	a = m.M
	if !(0 <= tB) {
		bu = b
		bv = ez
		bw = 0
		bx = W
		by = aB
		goto y
	}
	cx = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[397])))
	tD = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[355])))
	tE = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[310])))
	tF = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[398])))
	bk = Fn6802(m, cx+741568, tC, 0, tD, tE, tF)
	a = m.M
	if bk == 0 {
		bu = b
		bv = ez
		bw = 0
		bx = W
		by = aB
		goto y
	}
	tG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+76)) = W
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cy + 1
	if cy == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cy
	if cy != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	b9 = Fn6806(m, aB, b+52, -2147483647)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kg {
		goto bv
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kh
	if kh != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bv:
	ki = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ki {
		goto bw
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kj
	if kj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bw:
	if b9 == 0 {
		d = f
		c = b
		e = 107
		goto a
	}
	kk = 0
	kl = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[310])))
	tI = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[397])))
	tJ = m.Env.PyDict_SetItem(m, tH, tI, b9)
	a = m.M
	if !(kk <= tJ) {
		z = 107
		A = b9
		B = kk
		goto f
	}
	km = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < km {
		goto bx
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = kn
	if kn != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bx:
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[344])))
	aM = Fn6800(m, tL)
	a = m.M
	if aM == 0 {
		d = f
		c = b
		e = 112
		goto a
	}
	eA = 112
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		ae = eA
		af = aM
		ag = 0
		goto g
	}
	ko = 0
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[359])))
	tO = m.G11
	tP = m.Env.PyDict_SetItem(m, I, tN, tO)
	a = m.M
	if tP < ko {
		dP = ko
		goto z
	}
	kp = 0
	tQ = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[387])))
	tS = m.G11
	tT = m.Env.PyDict_SetItem(m, I, tR, tS)
	a = m.M
	if tT < kp {
		dP = kp
		goto z
	}
	eB = 0
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[364])))
	tW = m.G11
	tX = m.Env.PyDict_SetItem(m, I, tV, tW)
	a = m.M
	if tX < eB {
		dP = eB
		goto z
	}
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		dP = eB
		goto z
	}
	kq = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[359])))
	tZ = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[360])))
	t0 = m.Env.PyDict_SetItem(m, J, tY, tZ)
	a = m.M
	if t0 < 0 {
		goto r
	}
	kr = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[387])))
	t2 = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[360])))
	t3 = m.Env.PyDict_SetItem(m, J, t1, t2)
	a = m.M
	if t3 < 0 {
		goto r
	}
	ks = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[364])))
	t5 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[360])))
	t6 = m.Env.PyDict_SetItem(m, J, t4, t5)
	a = m.M
	if t6 < 0 {
		goto r
	}
	kt = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[391])))
	t8 = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[392])))
	t9 = m.Env.PyDict_SetItem(m, J, t7, t8)
	a = m.M
	if t9 < 0 {
		goto r
	}
	cz = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[397])))
	ku = 0
	ub = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[355])))
	uc = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[310])))
	ud = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[399])))
	aN = Fn6802(m, cz+741584, ua, ku, ub, uc, ud)
	a = m.M
	if aN == ku {
		goto r
	}
	ue = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+68)) = I
	kv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kv {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = kv + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(aN)+76)) = J
	kw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kw {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = kw + 1
cW:
	kx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kx {
		goto by
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ky
	if ky != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
by:
	kz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kz {
		goto bz
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kA
	if kA != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	ca = Fn6806(m, aM, b+52, -2147483647)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kB {
		goto bA
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kC
	if kC != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bA:
	kD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kD {
		goto bB
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kE
	if kE != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bB:
	if ca == 0 {
		d = f
		c = b
		e = 112
		goto a
	}
	kF = 0
	kG = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[310])))
	ug = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[397])))
	uh = m.Env.PyDict_SetItem(m, uf, ug, ca)
	a = m.M
	if !(kF <= uh) {
		z = 112
		A = ca
		B = kF
		goto f
	}
	kH = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kH {
		goto bC
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kI
	if kI != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bC:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		d = f
		c = b
		e = 119
		goto a
	}
	kJ = 0
	ao = 119
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[359])))
	uk = m.G11
	ul = m.Env.PyDict_SetItem(m, i, uj, uk)
	a = m.M
	if ul < kJ {
		n = ao
		o = i
		p = kJ
		goto c
	}
	kK = 0
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[387])))
	uo = m.G11
	up = m.Env.PyDict_SetItem(m, i, un, uo)
	a = m.M
	if up < kK {
		n = ao
		o = i
		p = kK
		goto c
	}
	eC = 0
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[364])))
	us = m.G11
	ut = m.Env.PyDict_SetItem(m, i, ur, us)
	a = m.M
	if ut < eC {
		n = ao
		o = i
		p = eC
		goto c
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		n = ao
		o = i
		p = eC
		goto c
	}
	kL = 0
	kM = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[395])))
	uv = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[400])))
	uw = m.Env.PyDict_SetItem(m, k, uu, uv)
	a = m.M
	if uw < kL {
		aG = ao
		aH = i
		aI = k
		aJ = kL
		goto k
	}
	kN = 0
	kO = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[359])))
	uy = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[360])))
	uz = m.Env.PyDict_SetItem(m, k, ux, uy)
	a = m.M
	if uz < kN {
		aG = ao
		aH = i
		aI = k
		aJ = kN
		goto k
	}
	kP = 0
	kQ = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[387])))
	uB = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[360])))
	uC = m.Env.PyDict_SetItem(m, k, uA, uB)
	a = m.M
	if uC < kP {
		aG = ao
		aH = i
		aI = k
		aJ = kP
		goto k
	}
	kR = 0
	kS = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[364])))
	uE = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[360])))
	uF = m.Env.PyDict_SetItem(m, k, uD, uE)
	a = m.M
	if uF < kR {
		aG = ao
		aH = i
		aI = k
		aJ = kR
		goto k
	}
	kT = 0
	kU = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[391])))
	uH = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[401])))
	uI = m.Env.PyDict_SetItem(m, k, uG, uH)
	a = m.M
	if uI < kT {
		aG = ao
		aH = i
		aI = k
		aJ = kT
		goto k
	}
	eD = 0
	cA = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[397])))
	uK = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[355])))
	uL = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[310])))
	uM = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[402])))
	ap = Fn6802(m, cA+741600, uJ, eD, uK, uL, uM)
	a = m.M
	if ap == eD {
		aG = ao
		aH = i
		aI = k
		aJ = eD
		goto k
	}
	uN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	uO = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = eE
	kV = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kV {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = kV + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(ap)+68)) = i
	kW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kW {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = kW + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = k
	kX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kX {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = kX + 1
cZ:
	kY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kY {
		goto bD
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kZ
	if kZ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bD:
	k0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < k0 {
		goto bE
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = k1
	if k1 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bE:
	k2 = 0
	k3 = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[310])))
	uQ = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[397])))
	uR = m.Env.PyDict_SetItem(m, uP, uQ, ap)
	a = m.M
	if !(k2 <= uR) {
		c7 = 119
		c8 = ap
		c9 = k2
		goto s
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < k4 {
		goto bF
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = k5
	if k5 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bF:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		d = f
		c = b
		e = 143
		goto a
	}
	k6 = 0
	dM = 143
	k7 = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[404])))
	uT = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[350])))
	uU = m.Env.PyDict_SetItem(m, E, uS, uT)
	a = m.M
	if uU < k6 {
		c7 = dM
		c8 = E
		c9 = k6
		goto s
	}
	k8 = 0
	k9 = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[387])))
	uW = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[360])))
	uX = m.Env.PyDict_SetItem(m, E, uV, uW)
	a = m.M
	if uX < k8 {
		c7 = dM
		c8 = E
		c9 = k8
		goto s
	}
	la = 0
	lb = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[391])))
	uZ = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[396])))
	u0 = m.Env.PyDict_SetItem(m, E, uY, uZ)
	a = m.M
	if u0 < la {
		c7 = dM
		c8 = E
		c9 = la
		goto s
	}
	eF = 0
	cB = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[405])))
	u2 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[355])))
	u3 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[310])))
	u4 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[406])))
	aO = Fn6802(m, cB+741616, u1, eF, u2, u3, u4)
	a = m.M
	if aO == eF {
		c7 = dM
		c8 = E
		c9 = eF
		goto s
	}
	u5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = E
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cC {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cC + 1
	if cC == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	eG = 0
	lc = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[310])))
	u7 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[405])))
	u8 = m.Env.PyDict_SetItem(m, u6, u7, aO)
	a = m.M
	if !(eG <= u8) {
		ae = 143
		af = aO
		ag = eG
		goto g
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ld {
		goto bG
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = le
	if le != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bG:
	lf = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[407])))
	va = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[355])))
	g = Fn6801(m, u9, va)
	a = m.M
	if g == 0 {
		d = f
		c = b
		e = 161
		goto a
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		ae = 162
		af = g
		ag = eG
		goto g
	}
	lg = 0
	eH = 162
	lh = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[408])))
	vc = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[409])))
	vd = m.Env.PyDict_SetItem(m, X, vb, vc)
	a = m.M
	if vd < lg {
		c4 = eH
		c5 = X
		c6 = lg
		goto t
	}
	li = 0
	lj = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[391])))
	vf = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[410])))
	vg = m.Env.PyDict_SetItem(m, X, ve, vf)
	a = m.M
	if vg < li {
		c4 = eH
		c5 = X
		c6 = li
		goto t
	}
	eI = 0
	cD = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[411])))
	vi = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[355])))
	vj = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[310])))
	vk = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[412])))
	aC = Fn6802(m, cD+741632, vh, eI, vi, vj, vk)
	a = m.M
	if aC == eI {
		c4 = eH
		c5 = X
		c6 = eI
		goto t
	}
	vl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = X
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cE + 1
	if cE == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cE
	if cE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	vm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	vn = m.G10
	vo = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[368])))
	if vm != vn {
		goto c0
	}
	vp = m.Env.PyDict_SetItem(m, g, lk, aC)
	a = m.M
	ll = vp
c1:
	lm = 0
	if lm <= ll {
		goto c2
	}
	cc = 162
	cd = aC
	ce = g
	cf = lm
	goto p
c0:
	vq = m.Env.PyObject_SetItem(m, g, lk, aC)
	a = m.M
	ll = vq
	goto c1
c2:
	ln = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ln {
		goto bH
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lo
	if lo != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bH:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		ae = 166
		af = g
		ag = 0
		goto g
	}
	lp = 0
	eJ = 166
	lq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[413])))
	vs = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[390])))
	vt = m.Env.PyDict_SetItem(m, Y, vr, vs)
	a = m.M
	if vt < lp {
		aG = eJ
		aH = Y
		aI = g
		aJ = lp
		goto k
	}
	lr = 0
	ls = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[391])))
	vv = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[414])))
	vw = m.Env.PyDict_SetItem(m, Y, vu, vv)
	a = m.M
	if vw < lr {
		aG = eJ
		aH = Y
		aI = g
		aJ = lr
		goto k
	}
	eK = 0
	cF = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[415])))
	vy = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[355])))
	vz = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[310])))
	vA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[416])))
	aD = Fn6802(m, cF+741648, vx, eK, vy, vz, vA)
	a = m.M
	if aD == eK {
		nx = eJ
		ny = Y
		nz = g
		nA = eK
		goto at
	}
	vB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = Y
	cG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cG {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cG + 1
	if cG == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cG
	if cG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	vC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	vD = m.G10
	vE = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[417])))
	if vC != vD {
		goto c3
	}
	vF = m.Env.PyDict_SetItem(m, g, lt, aD)
	a = m.M
	lu = vF
c4:
	lv = 0
	if lv <= lu {
		goto c5
	}
	c4 = 166
	c5 = aD
	c6 = lv
	goto t
c3:
	vG = m.Env.PyObject_SetItem(m, g, lt, aD)
	a = m.M
	lu = vG
	goto c4
c5:
	lw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lw {
		goto bI
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lx
	if lx != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bI:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		ae = 176
		af = g
		ag = 0
		goto g
	}
	ly = 0
	lz = 176
	lA = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[391])))
	vI = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[410])))
	vJ = m.Env.PyDict_SetItem(m, aE, vH, vI)
	a = m.M
	if vJ < ly {
		c4 = lz
		c5 = aE
		c6 = ly
		goto t
	}
	lB = 0
	cH = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[418])))
	vL = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[355])))
	vM = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[310])))
	vN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[419])))
	aF = Fn6802(m, cH+741664, vK, lB, vL, vM, vN)
	a = m.M
	if aF == 0 {
		lC = 0
		nk = lz
		nl = g
		nm = aE
		nn = lC
		no = lB
		np = lC
		goto av
	}
	vO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = aE
	cI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cI {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cI + 1
	if cI == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cI
	if cI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
R:
	vP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	vQ = m.G10
	vR = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[420])))
	if vP != vQ {
		goto c6
	}
	vS = m.Env.PyDict_SetItem(m, g, lD, aF)
	a = m.M
	lE = vS
c7:
	lF = 0
	if lF <= lE {
		goto c8
	}
	cc = 176
	cd = aF
	ce = g
	cf = lF
	goto p
c6:
	vT = m.Env.PyObject_SetItem(m, g, lD, aF)
	a = m.M
	lE = vT
	goto c7
c8:
	lG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lG {
		goto bJ
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lH
	if lH != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bJ:
	lI = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[407])))
	vV = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[313])))
	bl = Fn6803(m, vU, vV, g)
	a = m.M
	if bl == 0 {
		ae = 161
		af = g
		ag = 0
		goto g
	}
	vW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	lJ = 0
	lK = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[310])))
	vY = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[407])))
	vZ = m.Env.PyDict_SetItem(m, vX, vY, bl)
	a = m.M
	if !(lJ <= vZ) {
		cc = 161
		cd = bl
		ce = g
		cf = lJ
		goto p
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lL {
		goto bK
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lM
	if lM != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bK:
	lN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lN {
		goto bL
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lO
	if lO != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bL:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		d = f
		c = b
		e = 195
		goto a
	}
	lP = 0
	eL = 195
	lQ = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[421])))
	v1 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[422])))
	v2 = m.Env.PyDict_SetItem(m, Z, v0, v1)
	a = m.M
	if v2 < lP {
		u = eL
		v = Z
		w = lP
		goto e
	}
	lR = 0
	lS = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[391])))
	v4 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[423])))
	v5 = m.Env.PyDict_SetItem(m, Z, v3, v4)
	a = m.M
	if v5 < lR {
		u = eL
		v = Z
		w = lR
		goto e
	}
	eM = 0
	cJ = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[424])))
	v7 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[355])))
	v8 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[310])))
	v9 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[425])))
	aP = Fn6802(m, cJ+741680, v6, eM, v7, v8, v9)
	a = m.M
	if aP == eM {
		u = eL
		v = Z
		w = eM
		goto e
	}
	wa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = Z
	cK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cK {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK + 1
	if cK == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK
	if cK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	lT = 0
	lU = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[310])))
	wc = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[424])))
	wd = m.Env.PyDict_SetItem(m, wb, wc, aP)
	a = m.M
	if lT <= wd {
		goto c9
	}
	z = 195
	A = aP
	B = lT
	goto f
e:
	nd = 0
	bo = b
	bp = u
	bq = v
	br = nd
	bs = w
	bt = nd
	goto x
c9:
	lV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lV {
		goto bM
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lW
	if lW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bM:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		d = f
		c = b
		e = 209
		goto a
	}
	lX = 0
	eN = 209
	lY = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[421])))
	wf = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[422])))
	wg = m.Env.PyDict_SetItem(m, aa, we, wf)
	a = m.M
	if wg < lX {
		n = eN
		o = aa
		p = lX
		goto c
	}
	lZ = 0
	l1 = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[391])))
	wi = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[426])))
	wj = m.Env.PyDict_SetItem(m, aa, wh, wi)
	a = m.M
	if wj < lZ {
		n = eN
		o = aa
		p = lZ
		goto c
	}
	eO = 0
	cL = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[427])))
	wl = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[355])))
	wm = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[310])))
	wn = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[428])))
	aQ = Fn6802(m, cL+741696, wk, eO, wl, wm, wn)
	a = m.M
	if aQ == eO {
		c1 = eN
		c2 = aa
		c3 = eO
		goto u
	}
	wo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = aa
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cM + 1
	if cM == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cM
	if cM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	l2 = 0
	l3 = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[310])))
	wq = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[427])))
	wr = m.Env.PyDict_SetItem(m, wp, wq, aQ)
	a = m.M
	if l2 <= wr {
		goto da
	}
	ae = 209
	af = aQ
	ag = l2
	goto g
u:
	eY = 0
	db = c1
	dc = c2
	dd = eY
	de = eY
	df = c3
	dg = eY
	goto w
da:
	l4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < l4 {
		goto bN
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l5
	if l5 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bN:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		d = f
		c = b
		e = 234
		goto a
	}
	l6 = 0
	dN = 234
	l7 = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[429])))
	wt = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[409])))
	wu = m.Env.PyDict_SetItem(m, F, ws, wt)
	a = m.M
	if wu < l6 {
		u = dN
		v = F
		w = l6
		goto e
	}
	l8 = 0
	l9 = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[408])))
	ww = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[409])))
	wx = m.Env.PyDict_SetItem(m, F, wv, ww)
	a = m.M
	if wx < l8 {
		u = dN
		v = F
		w = l8
		goto e
	}
	ma = 0
	mb = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[391])))
	wz = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[409])))
	wA = m.Env.PyDict_SetItem(m, F, wy, wz)
	a = m.M
	if wA < ma {
		u = dN
		v = F
		w = ma
		goto e
	}
	eP = 0
	cN = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[430])))
	wC = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[355])))
	wD = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[310])))
	wE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[431])))
	aR = Fn6802(m, cN+741712, wB, eP, wC, wD, wE)
	a = m.M
	if aR == eP {
		u = dN
		v = F
		w = eP
		goto e
	}
	wF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = F
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cO {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cO + 1
	if cO == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cO
	if cO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	mc = 0
	md = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[310])))
	wH = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[430])))
	wI = m.Env.PyDict_SetItem(m, wG, wH, aR)
	a = m.M
	if !(mc <= wI) {
		z = 234
		A = aR
		B = mc
		goto f
	}
	me = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < me {
		goto bO
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mf
	if mf != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bO:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		d = f
		c = b
		e = 242
		goto a
	}
	mg = 0
	eQ = 242
	mh = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[393])))
	wK = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[350])))
	wL = m.Env.PyDict_SetItem(m, ab, wJ, wK)
	a = m.M
	if wL < mg {
		n = eQ
		o = ab
		p = mg
		goto c
	}
	mi = 0
	mj = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[391])))
	wN = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[432])))
	wO = m.Env.PyDict_SetItem(m, ab, wM, wN)
	a = m.M
	if wO < mi {
		n = eQ
		o = ab
		p = mi
		goto c
	}
	eR = 0
	cP = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[433])))
	wQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[355])))
	wR = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[310])))
	wS = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[434])))
	aS = Fn6802(m, cP+741728, wP, eR, wQ, wR, wS)
	a = m.M
	if aS == eR {
		c1 = eQ
		c2 = ab
		c3 = eR
		goto u
	}
	wT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = ab
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cQ + 1
	if cQ == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cQ
	if cQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
V:
	mk = 0
	ml = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[310])))
	wV = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[433])))
	wW = m.Env.PyDict_SetItem(m, wU, wV, aS)
	a = m.M
	if !(mk <= wW) {
		ae = 242
		af = aS
		ag = mk
		goto g
	}
	mm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mm {
		goto bP
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mn
	if mn != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bP:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		d = f
		c = b
		e = 281
		goto a
	}
	mo = 0
	eS = 281
	mp = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[435])))
	wY = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[436])))
	wZ = m.Env.PyDict_SetItem(m, ac, wX, wY)
	a = m.M
	if wZ < mo {
		u = eS
		v = ac
		w = mo
		goto e
	}
	mq = 0
	mr = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[391])))
	w1 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[437])))
	w2 = m.Env.PyDict_SetItem(m, ac, w0, w1)
	a = m.M
	if w2 < mq {
		u = eS
		v = ac
		w = mq
		goto e
	}
	eT = 0
	cR = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[438])))
	w4 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[355])))
	w5 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[310])))
	w6 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[439])))
	aT = Fn6802(m, cR+741744, w3, eT, w4, w5, w6)
	a = m.M
	if aT == eT {
		u = eS
		v = ac
		w = eT
		goto e
	}
	w7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = ac
	cS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cS {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS + 1
	if cS == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS
	if cS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
W:
	ms = 0
	mt = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[310])))
	w9 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[438])))
	xa = m.Env.PyDict_SetItem(m, w8, w9, aT)
	a = m.M
	if !(ms <= xa) {
		z = 281
		A = aT
		B = ms
		goto f
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mu {
		goto bQ
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mv
	if mv != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bQ:
	mw = 0
	K = m.Env.PySet_New(m, mw)
	a = m.M
	if K == 0 {
		d = f
		c = b
		e = 285
		goto a
	}
	dO = 285
	xb = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[440])))
	xd = m.Env.PySet_Add(m, K, xc)
	a = m.M
	if xd < 0 {
		n = dO
		o = K
		p = mw
		goto c
	}
	mx = 0
	xe = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[441])))
	xg = m.Env.PySet_Add(m, K, xf)
	a = m.M
	if xg < mx {
		n = dO
		o = K
		p = mx
		goto c
	}
	my = 0
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[442])))
	xj = m.Env.PySet_Add(m, K, xi)
	a = m.M
	if xj < my {
		n = dO
		o = K
		p = my
		goto c
	}
	mz = 0
	mA = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[310])))
	xl = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[443])))
	xm = m.Env.PyDict_SetItem(m, xk, xl, K)
	a = m.M
	if xm < mz {
		c1 = dO
		c2 = K
		c3 = mz
		goto u
	}
	mB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < mB {
		goto bR
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mC
	if mC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bR:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		d = f
		c = b
		e = 288
		goto a
	}
	mD = 0
	cT = 288
	mE = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[393])))
	xo = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[350])))
	xp = m.Env.PyDict_SetItem(m, s, xn, xo)
	a = m.M
	if xp < mD {
		n = cT
		o = s
		p = mD
		goto c
	}
	mF = 0
	mG = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[444])))
	xr = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[445])))
	xs = m.Env.PyDict_SetItem(m, s, xq, xr)
	a = m.M
	if xs < mF {
		n = cT
		o = s
		p = mF
		goto c
	}
	mH = 0
	mI = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[446])))
	xu = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[447])))
	xv = m.Env.PyDict_SetItem(m, s, xt, xu)
	a = m.M
	if xv < mH {
		n = cT
		o = s
		p = mH
		goto c
	}
	mJ = 0
	mK = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[391])))
	xx = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[432])))
	xy = m.Env.PyDict_SetItem(m, s, xw, xx)
	a = m.M
	if xy < mJ {
		n = cT
		o = s
		p = mJ
		goto c
	}
	eU = 0
	cU = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[448])))
	xA = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[355])))
	xB = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[310])))
	xC = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[449])))
	aU = Fn6802(m, cU+741760, xz, eU, xA, xB, xC)
	a = m.M
	if aU == eU {
		c1 = cT
		c2 = s
		c3 = eU
		goto u
	}
	xD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = s
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cV + 1
	if cV == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	mL = 0
	mM = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[310])))
	xF = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[448])))
	xG = m.Env.PyDict_SetItem(m, xE, xF, aU)
	a = m.M
	if !(mL <= xG) {
		ae = 288
		af = aU
		ag = mL
		goto g
	}
	mN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mN {
		goto bS
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mO
	if mO != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bS:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		d = f
		c = b
		e = 322
		goto a
	}
	mP = 0
	cW = 322
	mQ = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[393])))
	xI = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[350])))
	xJ = m.Env.PyDict_SetItem(m, t, xH, xI)
	a = m.M
	if xJ < mP {
		u = cW
		v = t
		w = mP
		goto e
	}
	mR = 0
	mS = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[444])))
	xL = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[445])))
	xM = m.Env.PyDict_SetItem(m, t, xK, xL)
	a = m.M
	if xM < mR {
		u = cW
		v = t
		w = mR
		goto e
	}
	mT = 0
	mU = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[446])))
	xO = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[447])))
	xP = m.Env.PyDict_SetItem(m, t, xN, xO)
	a = m.M
	if xP < mT {
		u = cW
		v = t
		w = mT
		goto e
	}
	mV = 0
	mW = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[391])))
	xR = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[432])))
	xS = m.Env.PyDict_SetItem(m, t, xQ, xR)
	a = m.M
	if xS < mV {
		u = cW
		v = t
		w = mV
		goto e
	}
	eV = 0
	cX = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[450])))
	xU = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[355])))
	xV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[310])))
	xW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[451])))
	aV = Fn6802(m, cX+741776, xT, eV, xU, xV, xW)
	a = m.M
	if aV == eV {
		u = cW
		v = t
		w = eV
		goto e
	}
	xX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = t
	cY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cY {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cY + 1
	if cY == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cY
	if cY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	mX = 0
	mY = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[310])))
	xZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[450])))
	x0 = m.Env.PyDict_SetItem(m, xY, xZ, aV)
	a = m.M
	if !(mX <= x0) {
		z = 322
		A = aV
		B = mX
		goto f
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mZ {
		goto bT
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = m0
	if m0 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bT:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		d = f
		c = b
		e = 355
		goto a
	}
	m1 = 0
	eW = 355
	m2 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[452])))
	x2 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[453])))
	x3 = m.Env.PyDict_SetItem(m, ad, x1, x2)
	a = m.M
	if x3 < m1 {
		n = eW
		o = ad
		p = m1
		goto c
	}
	m3 = 0
	m4 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[391])))
	x5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[454])))
	x6 = m.Env.PyDict_SetItem(m, ad, x4, x5)
	a = m.M
	if x6 < m3 {
		n = eW
		o = ad
		p = m3
		goto c
	}
	eX = 0
	cZ = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[455])))
	x8 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[355])))
	x9 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[310])))
	ya = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[456])))
	aW = Fn6802(m, cZ+741792, x7, eX, x8, x9, ya)
	a = m.M
	if aW == eX {
		c1 = eW
		c2 = ad
		c3 = eX
		goto u
	}
	yb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = ad
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0 + 1
	if c0 == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0
	if c0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Z:
	m5 = 0
	m6 = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[310])))
	yd = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[455])))
	ye = m.Env.PyDict_SetItem(m, yc, yd, aW)
	a = m.M
	if !(m5 <= ye) {
		ae = 355
		af = aW
		ag = m5
		goto g
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < m7 {
		goto bU
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = m8
	if m8 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bU:
	cb = m.Env.PyDict_New(m)
	a = m.M
	if cb == 0 {
		goto b
	}
	m9 = 0
	na = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[310])))
	yg = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[457])))
	yh = m.Env.PyDict_SetItem(m, yf, yg, cb)
	a = m.M
	if !(m9 <= yh) {
		ae = 1
		af = cb
		ag = m9
		goto g
	}
	nb = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < nb {
		aK = b
		goto m
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = nc
	if nc != 0 {
		aK = b
		goto m
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	aK = b
	goto m
bZ:
	yp = m.Env.PyErr_Occurred(m)
	a = m.M
	if yp != 0 {
		aK = c
		goto m
	}
	yq = m.G1
	yr = m.G3
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	m.Env.PyErr_SetString(m, ys, yq+12578)
	a = m.M
	aK = c
	goto m
b1:
	od = 0
	goto b2
}
