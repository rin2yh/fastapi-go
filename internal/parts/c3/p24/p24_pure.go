//go:build !arm64 && !amd64

package p24

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p23"
	"unsafe"
)

func Fn4018(m *base.Module, l0 int32) int32 {
	a := m.M
	var qu, c, qv, cI, do, qw, qx, dp, bZ, dq, d, l, v, qy, dr, qz int32
	var ds, qA, qB, E, dt, e, qC, qD, qE, qF, du, dv, dw, dx, dy, qG int32
	var dz, qH, dA, qI, qJ, F, qK, qL, qM, qN, dB, dC, dD, dE, dF, qO int32
	var dG, qP, dH, qQ, qR, D, qS, qT, dI, qU, dJ, qV, qW, qX, qY, az int32
	var dK, dL, dM, dN, qZ, dO, q0, dP, q1, q2, G, dQ, dR, dS, q3, q4 int32
	var bw, dT, cJ, dU, dV, dW, dX, dY, dZ, b, q5, d0, q6, q7, q8, q9 int32
	var bx, cK, d1, d2, ra, d3, rb, rc, rd, re, rf, d4, rg, d5, rh, by int32
	var d6, ri, d7, rj, d8, rk, d9, rl, rm, A, ea, rn, ro, bg, cL, eb int32
	var ec, ed, rp, rq, rr, rs, rt, ru, rv, rw, ee, ef, rx, bh, am, eg int32
	var eh, ry, ei, rz, ej, rA, rB, ek, el, em, en, rC, eo, rD, ep, rE int32
	var rF, aA, eq, rG, rH, er, es, et, rI, eu, rJ, ev, rK, rL, an, rM int32
	var cM, cN, b0, rN, rO, rP, ew, ai, ex, ey, rQ, b1, rR, rS, rT, ez int32
	var ao, eA, rU, rV, eB, rW, rX, eC, eD, eE, eF, eG, bz, eH, eI, eJ int32
	var eK, rY, rZ, b2, eL, eM, eN, eO, r0, eP, r1, eQ, r2, r3, bi, bA int32
	var eR, eS, r4, eT, eU, eV, r5, eW, r6, r7, eX, r8, eY, r9, eZ, sa int32
	var sb, x, e0, sc, e1, sd, se, sf, sg, bB, cO, e2, e3, sh, e4, si int32
	var sj, sk, sl, sm, e5, sn, e6, so, bC, sp, e7, b3, e8, e9, sq, sr int32
	var ss, st, fa, su, fb, sv, fc, sw, sx, ap, sy, fd, sz, fe, sA, sB int32
	var aB, ff, fg, fh, fi, fj, fk, fl, sC, sD, sE, sF, fm, sG, fn, sH int32
	var fo, sI, sJ, aq, sK, fp, sL, fq, sM, sN, aC, fr, fs, ft, fu, fv int32
	var fw, fx, sO, sP, sQ, sR, fy, fz, sS, fA, sT, fB, sU, sV, n, sW int32
	var fC, sX, sY, sZ, s0, bD, cP, fD, fE, s1, fF, s2, s3, s4, s5, s6 int32
	var fG, s7, fH, s8, bE, fI, s9, fJ, fK, ta, fL, tb, tc, td, bF, cQ int32
	var fM, fN, te, fO, tf, tg, th, ti, tj, fP, tk, fQ, tl, bG, fR, tm int32
	var fS, tn, to, tp, bH, fT, fU, fV, fW, fX, tq, tr, ts, tt, fY, fZ int32
	var f0, tu, f1, f2, tv, tw, tx, ty, f3, tz, f4, f5, tA, tB, aD, f6 int32
	var f7, f8, f9, tC, b4, tD, ga, tE, tF, aE, gb, tG, tH, gc, gd, ge int32
	var gf, tI, tJ, b5, gg, gh, gi, gj, gk, tK, gl, tL, tM, gm, tN, gn int32
	var tO, gp, tP, tQ, H, gq, tR, tS, tT, tU, gr, gs, tV, gt, tW, tX int32
	var aF, gu, gv, gw, gx, tY, b6, tZ, gy, t0, t1, I, gz, gA, gB, t2 int32
	var t3, b7, gC, cR, gD, gE, gF, gG, gH, t4, gI, t5, gJ, t6, t7, B int32
	var gK, t8, t9, bj, cS, gL, gM, gN, ua, ub, uc, ud, ue, uf, ug, uh int32
	var ui, gO, uj, uk, y, ul, gP, um, un, uo, up, bI, cT, gQ, gR, uq int32
	var gS, ur, us, ut, uu, uv, gT, uw, gU, ux, bJ, gV, uy, gW, gX, gY int32
	var uz, b8, gZ, g0, uA, b9, uB, g1, uC, uD, aG, g2, g3, g4, uE, ca int32
	var uF, g5, uG, uH, aH, aI, g6, g7, uI, g8, uJ, g9, uK, uL, ha, hb int32
	var hc, hd, uM, he, uN, uO, aJ, hf, hg, hh, hi, uP, hj, uQ, hk, uR int32
	var uS, aK, uT, hl, hm, hn, ho, hp, uU, hq, uV, uW, hr, uX, hs, uY int32
	var uZ, J, ht, u0, u1, u2, u3, hu, hv, hw, hx, hy, u4, hz, u5, hA int32
	var u6, u7, aL, hB, hC, hD, hE, u8, hF, u9, hG, va, vb, hH, hI, vc int32
	var hJ, vd, hK, ve, vf, K, hL, vg, vh, vi, vj, hM, hN, hO, hP, hQ int32
	var vk, hR, vl, hS, vm, vn, aM, hT, hU, hV, hW, vo, cU, hX, vp, vq int32
	var cV, hY, hZ, vr, h0, vs, h1, vt, vu, h2, h3, vv, h4, vw, h5, vx int32
	var vy, aN, h6, h7, h8, h9, vz, ia, vA, ib, vB, vC, aO, ic, id, ie int32
	var ig, vD, ih, vE, ii, vF, vG, L, vH, vI, vJ, vK, ij, ik, il, im int32
	var in, vL, io, vM, ip, vN, vO, aP, iq, ir, is, it, vP, iu, vQ, iv int32
	var vR, vS, aQ, aR, iw, ix, vT, iy, vU, iz, vV, vW, iA, iB, iC, iD int32
	var vX, iE, vY, iF, vZ, v0, N, v1, v2, v3, v4, iG, iH, iI, iJ, v5 int32
	var cb, v6, iK, v7, v8, aS, v9, iL, iM, wa, iN, wb, wc, O, iO, iP int32
	var wd, we, cc, iQ, cW, iR, iS, iT, iU, iV, iW, wf, iX, wg, iY, wh int32
	var wi, aT, wj, wk, iZ, i0, i1, i2, wl, wm, cd, i3, i4, i5, i6, i7 int32
	var wn, i8, wo, wp, i9, wq, ja, wr, jb, ws, wt, P, jc, wu, wv, ww int32
	var wx, jd, je, jf, jg, wy, jh, wz, ji, wA, wB, Q, wC, wD, wE, wF int32
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, bk, ar, ju, jv, wG int32
	var jw, wH, jx, wI, wJ, jy, jz, jA, wK, jB, wL, jC, wM, wN, R, wO int32
	var wP, wQ, wR, jD, jE, jF, jG, jH, jI, jJ, wS, jK, wT, wU, jL, wV int32
	var jM, wW, jN, wX, wY, S, jO, wZ, w0, w1, w2, jP, jQ, jR, jS, w3 int32
	var jT, w4, jU, w5, w6, T, w7, w8, w9, xa, jV, jW, jX, jY, jZ, j0 int32
	var j1, j2, xb, j3, xc, j4, xd, xe, U, xf, xg, xh, xi, j5, j6, j7 int32
	var j8, j9, ka, kb, kc, xj, ce, xk, kd, xl, xm, aU, ke, xn, xo, kf int32
	var kg, kh, ki, kj, xp, xq, cf, kk, kl, cX, xr, xs, km, xt, xu, bK int32
	var cY, kn, ko, kp, cZ, xv, kq, xw, xx, aV, kr, ks, kt, ku, xy, kv int32
	var xz, kw, xA, xB, aW, kx, ky, kz, kA, c0, kB, xC, kC, xD, kD, xE int32
	var xF, as, xG, kE, xH, kF, xI, xJ, aX, aY, kG, kH, kI, kJ, xK, kK int32
	var xL, kL, xM, xN, kM, kN, kO, xO, kP, xP, kQ, xQ, xR, aZ, a0, kR int32
	var kS, xS, kT, xT, kU, xU, xV, kV, kW, kX, kY, xW, kZ, xX, k0, xY int32
	var xZ, k1, k2, cg, ch, k3, k4, k5, k6, x0, ci, x1, k7, x2, x3, a1 int32
	var k8, x4, x5, k9, la, lb, lc, ld, x6, x7, cj, le, lf, c1, x8, x9 int32
	var lg, ya, yb, bL, c2, lh, li, lj, c3, yc, lk, yd, ye, a2, ll, lm int32
	var ln, yf, ck, yg, cl, yh, yi, V, yj, yk, yl, ym, lo, yn, yo, W int32
	var lp, cm, yp, yq, yr, ys, lq, lr, ls, lt, lu, yt, lv, yu, lw, yv int32
	var yw, a3, lx, ly, lz, lA, yx, lB, yy, lC, yz, yA, at, yB, lD, yC int32
	var lE, yD, yE, a4, lF, lG, lH, lI, lJ, lK, lL, yF, lM, yG, lN, yH int32
	var yI, cn, lO, lP, yJ, lQ, yK, lR, yL, yM, lS, lT, yN, lU, yO, lV int32
	var yP, yQ, a5, a6, lW, lX, yR, lY, yS, lZ, yT, yU, l1, l2, l3, l4 int32
	var l5, l6, l7, l8, l9, ma, yV, mb, yW, mc, yX, yY, a7, a8, md, me int32
	var yZ, mf, y0, mg, y1, y2, mh, mi, mj, mk, ml, mm, mn, y3, mo, y4 int32
	var y5, mp, mq, mr, ms, y6, mt, y7, y8, mu, mv, c4, c5, mw, mx, y9 int32
	var my, mz, za, zb, zc, zd, mA, ze, mB, mC, zf, zg, a9, mD, mE, mF int32
	var zh, co, zi, mG, zj, zk, ba, zl, zm, mH, mI, mJ, mK, zn, zo, cp int32
	var mL, mM, zp, mN, zq, mO, zr, zs, X, mP, zt, zu, zv, zw, mQ, zx int32
	var mR, zy, zz, bb, mS, mT, mU, zA, cq, zB, mV, zC, zD, Y, mW, cr int32
	var mX, mY, zE, zF, cs, mZ, c6, m0, m1, m2, m3, m4, zG, m5, zH, m6 int32
	var zI, zJ, C, m7, zK, zL, bl, c7, m8, m9, na, zM, zN, zO, zP, zQ int32
	var zR, zS, zT, zU, nb, zV, zW, Z, nc, zX, zY, zZ, z0, nd, ne, nf int32
	var ng, z1, nh, ni, nj, z2, nk, z3, nl, z4, z5, bc, nm, nn, no, np int32
	var z6, c8, nq, z7, z8, c9, nr, ns, z9, nt, Aa, nu, Ab, Ac, nv, nw int32
	var Ad, nx, Ae, ny, Af, Ag, bd, nz, nA, nB, nC, nD, Ah, nE, nF, Ai int32
	var Aj, nG, nH, nI, nJ, nK, Ak, nL, Al, Am, nM, nN, An, nO, nP, Ao int32
	var Ap, be, nQ, nR, nS, nT, nU, Aq, nV, nW, Ar, As, nX, nY, nZ, n0 int32
	var n1, At, n2, Au, Av, n3, n4, Aw, n5, n6, Ax, Ay, bf, n7, n8, n9 int32
	var oa, Az, ct, AA, ob, AB, AC, aa, AD, AE, AF, AG, oc, od, AH, oe int32
	var AI, AJ, ab, AK, AL, AM, AN, of, og, oh, oi, oj, AO, cu, AP, cv int32
	var AQ, AR, ok, ol, om, on, oo, AS, op, AT, AU, oq, or, AV, AW, os int32
	var AX, ot, AY, ou, AZ, A0, ac, ov, A1, A2, A3, A4, ow, ox, oy, oz int32
	var oA, A5, oB, A6, oC, A7, A8, ad, A9, Ba, Bb, Bc, oD, oE, oF, oG int32
	var oH, oI, oJ, oK, oL, oM, Bd, oN, Be, oO, Bf, Bg, oP, oQ, Bh, oR int32
	var Bi, oS, Bj, Bk, oT, oU, oV, oW, bm, au, oX, oY, Bl, oZ, Bm, o0 int32
	var Bn, Bo, o1, o2, o, p, q, o3, o4, cw, cx, o5, o6, o7, Bp, o8 int32
	var Bq, o9, Br, Bs, ae, Bt, Bu, Bv, Bw, pa, pb, pc, pd, af, Bx, pe int32
	var By, pf, Bz, BA, w, pg, ph, pi, BB, pj, BC, BD, pk, BE, pl, BF int32
	var pm, BG, BH, ag, da, BI, BJ, BK, BL, pn, po, pp, pq, BM, bM, BN int32
	var BO, db, BP, BQ, BR, BS, aj, BT, BU, BV, BW, BX, dc, pr, ps, pt int32
	var BY, pu, BZ, pv, B0, pw, B1, B2, r, B3, px, B4, py, B5, B6, z int32
	var B7, ak, B8, dd, pz, B9, de, pA, Ca, pB, pC, Cb, bN, df, pD, dg int32
	var pE, pF, pG, pH, bO, pI, dh, di, dj, Cc, Cd, dk, pJ, Ce, Cf, Cg int32
	var Ch, bP, pK, cy, al, Ci, Cj, Ck, Cl, Cm, cz, pL, pM, bQ, ah, pN int32
	var pO, Cn, Co, Cp, Cq, pP, pQ, av, Cr, Cs, dl, Ct, Cu, Cv, bn, pR int32
	var pS, Cw, Cx, cA, pT, pU, pV, pW, pX, Cy, Cz, cB, pY, pZ, p0, p1 int32
	var bo, bp, aw, bq, p2, p3, p4, ax, ay, cC, cD, cE, s, t, u, p5 int32
	var p6, p7, p8, p9, qa, qb, bR, br, bS, bT, qc, qd, cF, cG, cH, qe int32
	var qf, qg, bU, bV, bW, bX, bY, f, g, h, i, j, k, qh, dm, bs int32
	var dn, bt, bu, qi, qj, qk, ql, qm, qn int32
	var CA, CB, qo, qp, CC, CD, qq, qr, CE, CF, qs, qt int64
	var CG, CH, CI, bv float64
	qu = m.G0
	c = qu - 32
	m.G0 = c
	qv = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[0])))
	do = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < do {
		dp = cI
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = do + 1
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[0])))
	dp = qx
cO:
	bZ = c + 12
	dq = 0
	d = dp
	l = dq
	v = dq
c:
	qy = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[1])))
	qz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(qz)+72))
	if ds == 0 {
		goto cP
	}
	qA = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, l0, dr)
	a = m.M
	E = qA
cQ:
	dt = 135
	e = 0
	if E == e {
		bY = dt
		goto u
	}
	qC = m.G9
	if E == qC {
		goto ah
	}
	qD = m.G10
	if E == qD {
		goto ah
	}
	qE = m.G5
	if E != qE {
		goto cR
	}
ah:
	qF = m.G9
	dw = base.B2i32(E == qF)
cS:
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dx {
		goto ai
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dy
	if dy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	if dw == 0 {
		goto aj
	}
	qG = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[2])))
	qH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(qH)+72))
	if dA == 0 {
		goto cT
	}
	qI = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, l0, dz)
	a = m.M
	F = qI
cU:
	if F == 0 {
		bY = dt
		goto u
	}
	qK = m.G9
	if F == qK {
		goto ak
	}
	qL = m.G10
	if F == qL {
		goto ak
	}
	qM = m.G5
	if F != qM {
		goto cV
	}
ak:
	qN = m.G9
	dD = base.B2i32(F == qN)
cW:
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto al
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	if dD == 0 {
		goto aj
	}
	qO = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[2])))
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(qP)+72))
	if dH == 0 {
		goto cX
	}
	qQ = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, l0, dG)
	a = m.M
	D = qQ
cY:
	if D != 0 {
		goto cZ
	}
	bY = 136
u:
	f = c
	g = d
	h = bY
	i = e
	j = l
	k = 0
a:
	qh = m.G1
	Fn3911(m, qh+39452, h, qh+720)
	a = m.M
	dm = f
	bs = g
	dn = i
	bt = j
	bu = k
am:
	if bs == 0 {
		goto N
	}
	qi = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qi {
		goto N
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qj
	if qj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
N:
	if bt == 0 {
		goto O
	}
	qk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qk {
		goto O
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ql
	if ql != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
O:
	if bu == 0 {
		goto P
	}
	qm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < qm {
		goto P
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = qn
	if qn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
P:
	m.G0 = dm + 32
	return dn
m:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	f = c
	g = d
	h = bV
	i = e
	j = bW
	k = bX
	goto a
an:
	qe = *(*int32)(unsafe.Add(a, uint32(cF)))
	if qe <= 1073741823 {
		goto c0
	}
	f = c
	g = d
	h = cG
	i = e
	j = cH
	k = 0
	goto a
v:
	qc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < qc {
		goto ao
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = qd
	if qd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ao:
	if bR != 0 {
		cF = bR
		cG = bS
		cH = bT
		goto an
	}
	f = c
	g = d
	h = bS
	i = e
	j = bT
	k = 0
	goto a
ap:
	bR = p9
	br = qa
	bS = qb
	bT = l
	goto v
aq:
	p9 = p7
	qa = p8
	qb = 135
	goto ap
ar:
	f = c
	g = d
	h = 142
	i = e
	j = b
	k = 0
	goto a
as:
	cF = ai
	cG = 143
	cH = b
	goto an
d:
	p5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < p5 {
		f = c
		g = d
		h = t
		i = e
		j = b
		k = u
		goto a
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = p6
	if p6 == 0 {
		bU = s
		bV = t
		bW = b
		bX = u
		goto m
	}
	f = c
	g = d
	h = t
	i = e
	j = b
	k = u
	goto a
Q:
	if cC == 0 {
		f = c
		g = d
		h = cD
		i = e
		j = b
		k = cE
		goto a
	}
	s = cC
	t = cD
	u = cE
	goto d
g:
	cC = ax
	cD = ay
	cE = 0
	goto Q
at:
	ax = p4
	ay = 154
	goto g
i:
	p2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < p2 {
		goto au
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = p3
	if p3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
au:
	cC = bo
	cD = bq
	cE = bp
	goto Q
c1:
	Bx = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[3])))
	By = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(By)+72))
	if pf == 0 {
		goto c2
	}
	Bz = m.T0[pf].(func(*base.Module, int32, int32) int32)(m, l0, pe)
	a = m.M
	w = Bz
c3:
	if w != 0 {
		goto c4
	}
	f = c
	g = d
	h = 266
	i = e
	j = b
	k = bA
	goto a
cP:
	qB = m.Env.PyObject_GetAttr(m, l0, dr)
	a = m.M
	E = qB
	goto cQ
cR:
	du = 0
	dv = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if dv < du {
		p7 = du
		p8 = E
		goto aq
	}
	dw = dv
	goto cS
h:
	q5 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[4])))
	if b == d0 {
		goto R
	}
	q6 = m.G5
	if b == q6 {
		goto j
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q8 = m.G14
	if q7 != q8 {
		goto c5
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q9 != 1 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cK = bx & 32
	d1 = int32(uint32(bx)>>2) & 7
	if d1 == 1 {
		goto c6
	}
	if d1 != 2 {
		goto c7
	}
	if cK == 0 {
		goto c8
	}
	if bx&64 != 0 {
		goto c9
	}
	d2 = 28
da:
	ra = int32(*(*uint16)(unsafe.Add(a, uint32(b+d2))))
	by = ra
w:
	if by == 10 {
		goto R
	}
j:
	rC = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[5])))
	rD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(rD)+72))
	if ep == 0 {
		goto db
	}
	rE = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, l0, eo)
	a = m.M
	aA = rE
dc:
	if aA != 0 {
		goto dd
	}
	f = c
	g = d
	h = 141
	i = e
	j = b
	k = 0
	goto a
av:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = dZ
	goto h
aj:
	qZ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[6])))
	q0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(q0)+72))
	if dP == 0 {
		goto de
	}
	q1 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, l0, dO)
	a = m.M
	G = q1
df:
	dQ = 138
	if G == 0 {
		bY = dQ
		goto u
	}
	dR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dR {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dR + 1
dg:
	dS = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q3
	q4 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	bw = m.Env.PyObject_VectorcallMethod(m, q4, c+8, int32(-2147483646), int32(0))
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dT {
		goto S
	}
	cJ = dT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		dV = cJ
		goto dh
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dU {
		goto S
	}
	dV = dU
dh:
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dW
	if dW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	if bw == 0 {
		bY = dQ
		goto u
	}
	if l == 0 {
		b = bw
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dX {
		b = bw
		goto h
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dY
	if dY != 0 {
		b = bw
		goto h
	}
	dZ = bw
	goto av
cT:
	qJ = m.Env.PyObject_GetAttr(m, l0, dz)
	a = m.M
	F = qJ
	goto cU
cV:
	dB = 0
	dC = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if dC < dB {
		p7 = dB
		p8 = F
		goto aq
	}
	dD = dC
	goto cW
cX:
	qR = m.Env.PyObject_GetAttr(m, l0, dG)
	a = m.M
	D = qR
	goto cY
cZ:
	qS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	qT = m.G31
	if qS != qT {
		goto di
	}
	dI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	qU = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dI <= qU>>1 {
		goto dj
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dJ
	qV = *(*int32)(unsafe.Add(a, uint32(D)+12))
	qW = *(*int32)(unsafe.Add(a, uint32(qV+dJ<<2)))
	az = qW
aw:
	if az != 0 {
		goto dk
	}
	p9 = 0
	qa = D
	qb = 136
	goto ap
di:
	qY = Fn4020(m, D)
	a = m.M
	az = qY
	goto aw
dj:
	qX = Fn4019(m, D)
	a = m.M
	az = qX
	goto aw
dk:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto ax
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	if l == 0 {
		b = az
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dM {
		b = az
		goto h
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dN
	if dN == 0 {
		dZ = az
		goto av
	}
	b = az
	goto h
de:
	q2 = m.Env.PyObject_GetAttr(m, l0, dO)
	a = m.M
	G = q2
	goto df
e:
	goto c1
n:
	if v == 0 {
		l = b
		goto c
	}
	af = v
	goto e
ay:
	o6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < o6 {
		goto az
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = o7
	if o7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
az:
	if o5 != 0 {
		af = v
		goto e
	}
	Bp = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[9])))
	Bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(Bq)+72))
	if o9 == 0 {
		goto dl
	}
	Br = m.T0[o9].(func(*base.Module, int32, int32) int32)(m, l0, o8)
	a = m.M
	ae = Br
dm:
	if ae != 0 {
		goto dn
	}
	f = c
	g = d
	h = mP
	i = e
	j = b
	k = 0
	goto a
x:
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	l = b
	v = cw
	goto c
do:
	o3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < o3 {
		l = b
		goto c
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = o4
	if o4 != 0 {
		l = b
		goto c
	}
	cw = v
	cx = au
	goto x
b:
	bo = 0
	bp = o
	aw = p
	bq = q
	goto i
R:
	rj = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[10])))
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(rk)+72))
	if d9 == 0 {
		goto dp
	}
	rl = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, l0, d8)
	a = m.M
	A = rl
dq:
	if A != 0 {
		goto dr
	}
	f = c
	g = d
	h = 140
	i = e
	j = b
	k = 0
	goto a
c5:
	d6 = 0
	ri = m.Env.PyObject_RichCompare(m, b, d0, int32(2))
	a = m.M
	d7 = Fn3998(m, ri)
	a = m.M
	if d6 <= d7 {
		goto ds
	}
	f = c
	g = d
	h = 139
	i = e
	j = b
	k = d6
	goto a
c7:
	if cK == 0 {
		goto dt
	}
	if bx&64 != 0 {
		goto du
	}
	d4 = 28
dv:
	d5 = b + d4
dw:
	rh = *(*int32)(unsafe.Add(a, uint32(d5)))
	by = rh
	goto w
c8:
	re = *(*int32)(unsafe.Add(a, uint32(b)+28))
	rf = int32(*(*uint16)(unsafe.Add(a, uint32(re))))
	by = rf
	goto w
c6:
	if cK == 0 {
		goto dx
	}
	if bx&64 != 0 {
		goto dy
	}
	d3 = 28
dz:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(b+d3))))
	by = rb
	goto w
c9:
	d2 = 20
	goto da
dx:
	rc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(rc))))
	by = rd
	goto w
dy:
	d3 = 20
	goto dz
dt:
	rg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d5 = rg
	goto dw
du:
	d4 = 20
	goto dv
ds:
	if d7 == 0 {
		goto j
	}
	goto R
dp:
	rm = m.Env.PyObject_GetAttr(m, l0, d8)
	a = m.M
	A = rm
	goto dq
dr:
	ea = *(*int32)(unsafe.Add(a, uint32(A)+4))
	rn = m.G12
	ro = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[7])))
	if ea != rn {
		goto dA
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cL&1 == 0 {
		goto dB
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eb {
		am = bg
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eb + 1
	am = bg
aA:
	eg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eg {
		goto aB
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eh
	if eh != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aB:
	ry = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[10])))
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(rz)+76))
	if ej == 0 {
		goto dC
	}
	rA = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, l0, ei, am)
	a = m.M
	ek = rA
dD:
	el = 0
	if el <= ek {
		goto dE
	}
	s = am
	t = 140
	u = el
	goto d
o:
	if bh != 0 {
		am = bh
		goto aA
	}
	o = 0
	p = A
	q = 140
	goto b
dF:
	ee = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if ec != 0 {
		goto dG
	}
	ef = ee
dH:
	rx = m.Env.PyLong_FromLong(m, ef+1)
	a = m.M
	bh = rx
	goto o
dA:
	ru = m.G34
	if ea != ru {
		goto dI
	}
	CG = *(*float64)(unsafe.Add(a, uint32(A)+8))
	rv = m.Env.PyFloat_FromDouble(m, base.F64_add(CG, float64(1)))
	a = m.M
	bh = rv
	goto o
dB:
	ec = cL & 2
	ed = int32(uint32(cL) >> 3)
	if ed == 1 {
		goto dF
	}
	if ed != 2 {
		goto dJ
	}
	CA = int64(*(*uint32)(unsafe.Add(a, uint32(A)+16)))
	CB = int64(*(*uint32)(unsafe.Add(a, uint32(A)+12)))
	qo = CA<<30 | CB
	if ec != 0 {
		goto dK
	}
	qp = qo
dL:
	rp = m.Env.PyLong_FromLongLong(m, qp+1)
	a = m.M
	bh = rp
	goto o
dJ:
	rq = m.G12
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+48))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	rt = m.T0[rs].(func(*base.Module, int32, int32) int32)(m, A, bg)
	a = m.M
	bh = rt
	goto o
dK:
	qp = 0 - qo
	goto dL
dI:
	rw = m.Env.PyNumber_InPlaceAdd(m, A, bg)
	a = m.M
	bh = rw
	goto o
dG:
	ef = 0 - ee
	goto dH
dC:
	rB = m.Env.PyObject_SetAttr(m, l0, ei, am)
	a = m.M
	ek = rB
	goto dD
dE:
	em = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < em {
		goto j
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = en
	if en != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto j
db:
	rF = m.Env.PyObject_GetAttr(m, l0, eo)
	a = m.M
	aA = rF
	goto dc
dd:
	eq = 0
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[11])))
	er = Fn3997(m, aA, rH)
	a = m.M
	if !(eq <= er) {
		s = aA
		t = 141
		u = eq
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < es {
		goto aC
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = et
	if et != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aC:
	if er == 0 {
		goto y
	}
	rI = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[12])))
	rJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if ev == 0 {
		goto dM
	}
	rK = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, l0, eu)
	a = m.M
	an = rK
dN:
	if an == 0 {
		goto ar
	}
	rM = m.G1
	cM = 0
	cN = 142
	b0 = m.Env.PyObject_Repr(m, an)
	a = m.M
	if b0 == cM {
		bR = cM
		br = an
		bS = cN
		bT = b
		goto v
	}
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[13])))
	rO = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	rP = m.G14
	if rO == rP {
		ai = b0
		goto dO
	}
	ew = Fn4000(m, b0, rN)
	a = m.M
	if ew == 0 {
		bR = cM
		br = an
		bS = cN
		bT = b
		goto v
	}
	ai = ew
dO:
	ex = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aD:
	rQ = m.G1
	b1 = m.Env.PyObject_Repr(m, b)
	a = m.M
	if b1 == 0 {
		goto as
	}
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[13])))
	rS = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	rT = m.G14
	if rS == rT {
		ao = b1
		goto dP
	}
	ez = Fn4000(m, b1, rR)
	a = m.M
	if ez == 0 {
		goto as
	}
	ao = ez
dP:
	eA = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = rU
	rV = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = rV
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	eB = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ao
	rW = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	rX = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	eD = 25
	eE = 31
	eF = 2
	eG = 7
	bz = Fn4004(m, c+16, 4, rW+rX+34, eC<<(uint(eD)%32)>>(uint(eE)%32)+int32(uint32(eC)>>(uint(eF)%32))&eG|(eB<<(uint(eD)%32)>>(uint(eE)%32)+int32(uint32(eB)>>(uint(eF)%32))&eG))
	a = m.M
	if bz != 0 {
		goto dQ
	}
	bR = ai
	br = ao
	bS = cN
	bT = b
	goto v
y:
	r0 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[12])))
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if eQ == 0 {
		goto dR
	}
	r2 = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, l0, eP)
	a = m.M
	bi = r2
dS:
	bA = 0
	if bi != 0 {
		goto dT
	}
	f = c
	g = d
	h = 144
	i = e
	j = b
	k = bA
	goto a
dM:
	rL = m.Env.PyObject_GetAttr(m, l0, eu)
	a = m.M
	an = rL
	goto dN
dQ:
	eH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eH {
		goto aE
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eI
	if eI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aE:
	eJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eJ {
		goto aF
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eK
	if eK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bz
	b2 = Fn3903(m, rZ, bZ, -2147483647)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eL {
		goto aG
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eM
	if eM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aG:
	if b2 == 0 {
		goto ar
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eN {
		goto y
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = eO
	if eO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto y
dR:
	r3 = m.Env.PyObject_GetAttr(m, l0, eP)
	a = m.M
	bi = r3
	goto dS
dT:
	eR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eR {
		goto aH
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eS
	if eS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aH:
	r4 = m.G5
	if bi != r4 {
		goto dU
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[17])))
	eV = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[3])))
	r5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(r5)+76))
	if eW == 0 {
		goto dV
	}
	r6 = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, l0, eV, eU)
	a = m.M
	eX = r6
dW:
	if 0 <= eX {
		af = v
		goto e
	}
	f = c
	g = d
	h = 145
	i = e
	j = b
	k = 0
	goto a
dU:
	r8 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[12])))
	r9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(r9)+72))
	if eZ == 0 {
		goto dX
	}
	sa = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, l0, eY)
	a = m.M
	x = sa
dY:
	if x != 0 {
		goto dZ
	}
	f = c
	g = d
	h = 147
	i = e
	j = b
	k = bA
	goto a
dV:
	r7 = m.Env.PyObject_SetAttr(m, l0, eV, eU)
	a = m.M
	eX = r7
	goto dW
dX:
	sb = m.Env.PyObject_GetAttr(m, l0, eY)
	a = m.M
	x = sb
	goto dY
dZ:
	e0 = 1
	sc = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[0])))
	if x == e1 {
		b3 = e0
		goto T
	}
	sd = m.G5
	if x == sd {
		goto aI
	}
	se = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sf = m.G14
	if se != sf {
		goto d0
	}
	sg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if sg != 1 {
		goto aI
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cO = bB & 32
	e2 = int32(uint32(bB)>>2) & 7
	if e2 == 1 {
		goto d1
	}
	if e2 != 2 {
		goto d2
	}
	if cO == 0 {
		goto d3
	}
	if bB&64 != 0 {
		goto d4
	}
	e3 = 28
d5:
	sh = int32(*(*uint16)(unsafe.Add(a, uint32(x+e3))))
	bC = sh
z:
	if bC == 32 {
		b3 = e0
		goto T
	}
aI:
	b3 = 0
T:
	e8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	if b3 == 0 {
		goto d6
	}
	sq = m.G9
	if b == sq {
		goto aK
	}
	sr = m.G10
	if b == sr {
		goto aK
	}
	ss = m.G5
	if b != ss {
		goto d7
	}
aK:
	st = m.G9
	mw = base.B2i32(b == st)
d8:
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if mw != 0 {
		goto d9
	}
	y9 = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[12])))
	mz = *(*int32)(unsafe.Add(a, uint32(mx)+76))
	if mz == 0 {
		goto ea
	}
	za = m.G5
	zb = m.T0[mz].(func(*base.Module, int32, int32, int32) int32)(m, l0, my, za)
	a = m.M
	mA = zb
eb:
	if 0 <= mA {
		af = v
		goto e
	}
	f = c
	g = d
	h = 149
	i = e
	j = b
	k = 0
	goto a
d0:
	sp = m.Env.PyObject_RichCompare(m, x, e1, int32(2))
	a = m.M
	e7 = Fn3998(m, sp)
	a = m.M
	if 0 <= e7 {
		b3 = e7
		goto T
	}
	ax = x
	ay = 147
	goto g
d2:
	if cO == 0 {
		goto ec
	}
	if bB&64 != 0 {
		goto ed
	}
	e5 = 28
ee:
	e6 = x + e5
ef:
	so = *(*int32)(unsafe.Add(a, uint32(e6)))
	bC = so
	goto z
d3:
	sl = *(*int32)(unsafe.Add(a, uint32(x)+28))
	sm = int32(*(*uint16)(unsafe.Add(a, uint32(sl))))
	bC = sm
	goto z
d1:
	if cO == 0 {
		goto eg
	}
	if bB&64 != 0 {
		goto eh
	}
	e4 = 28
ei:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(x+e4))))
	bC = si
	goto z
d4:
	e3 = 20
	goto d5
eg:
	sj = *(*int32)(unsafe.Add(a, uint32(x)+28))
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(sj))))
	bC = sk
	goto z
eh:
	e4 = 20
	goto ei
ec:
	sn = *(*int32)(unsafe.Add(a, uint32(x)+28))
	e6 = sn
	goto ef
ed:
	e5 = 20
	goto ee
d6:
	su = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[12])))
	sv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(sv)+72))
	if fc == 0 {
		goto ej
	}
	sw = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, l0, fb)
	a = m.M
	ap = sw
ek:
	if ap != 0 {
		goto el
	}
	f = c
	g = d
	h = 183
	i = e
	j = b
	k = bA
	goto a
d7:
	fa = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= fa {
		mw = fa
		goto d8
	}
	f = c
	g = d
	h = 148
	i = e
	j = b
	k = 0
	goto a
ej:
	sx = m.Env.PyObject_GetAttr(m, l0, fb)
	a = m.M
	ap = sx
	goto ek
el:
	sy = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[18])))
	sz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(sz)+72))
	if fe == 0 {
		goto em
	}
	sA = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, l0, fd)
	a = m.M
	aB = sA
en:
	ff = 183
	if aB == 0 {
		c4 = ap
		c5 = ff
		goto U
	}
	fg = 0
	fh = m.Env.PySequence_Contains(m, aB, ap)
	a = m.M
	if fh < fg {
		bo = aB
		bp = fg
		aw = ap
		bq = ff
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fi {
		goto aL
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fj
	if fj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aL:
	fk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fk {
		goto aM
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fl
	if fl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aM:
	if fh != 1 {
		goto eo
	}
	sC = m.G9
	if b == sC {
		goto aN
	}
	sD = m.G10
	if b == sD {
		goto aN
	}
	sE = m.G5
	if b != sE {
		goto ep
	}
aN:
	sF = m.G9
	k6 = base.B2i32(b == sF)
eq:
	x0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(x0)+72))
	if k6 != 0 {
		goto er
	}
	x1 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[5])))
	if ci == 0 {
		goto es
	}
	x2 = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, l0, k7)
	a = m.M
	a1 = x2
et:
	if a1 != 0 {
		goto eu
	}
	f = c
	g = d
	h = 186
	i = e
	j = b
	k = 0
	goto a
em:
	sB = m.Env.PyObject_GetAttr(m, l0, fd)
	a = m.M
	aB = sB
	goto en
U:
	o = 0
	p = c4
	q = c5
	goto b
eo:
	sG = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[12])))
	sH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(sH)+72))
	if fo == 0 {
		goto ev
	}
	sI = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, l0, fn)
	a = m.M
	aq = sI
ew:
	if aq != 0 {
		goto ex
	}
	f = c
	g = d
	h = 203
	i = e
	j = b
	k = 0
	goto a
ep:
	fm = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= fm {
		k6 = fm
		goto eq
	}
	f = c
	g = d
	h = 185
	i = e
	j = b
	k = 0
	goto a
ev:
	sJ = m.Env.PyObject_GetAttr(m, l0, fn)
	a = m.M
	aq = sJ
	goto ew
ex:
	sK = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[19])))
	sL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(sL)+72))
	if fq == 0 {
		goto ey
	}
	sM = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, l0, fp)
	a = m.M
	aC = sM
ez:
	fr = 203
	if aC == 0 {
		c4 = aq
		c5 = fr
		goto U
	}
	fs = 0
	ft = m.Env.PySequence_Contains(m, aC, aq)
	a = m.M
	if ft < fs {
		bo = aC
		bp = fs
		aw = aq
		bq = fr
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aO:
	fw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fw {
		goto aP
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fx
	if fx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aP:
	if ft != 1 {
		goto eA
	}
	sO = m.G9
	if b == sO {
		goto aQ
	}
	sP = m.G10
	if b == sP {
		goto aQ
	}
	sQ = m.G5
	if b != sQ {
		goto eB
	}
aQ:
	sR = m.G9
	kc = base.B2i32(b == sR)
eC:
	xj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(xj)+72))
	if kc != 0 {
		goto eD
	}
	xk = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[5])))
	if ce == 0 {
		goto eE
	}
	xl = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, l0, kd)
	a = m.M
	aU = xl
eF:
	if aU != 0 {
		goto eG
	}
	f = c
	g = d
	h = 205
	i = e
	j = b
	k = 0
	goto a
ey:
	sN = m.Env.PyObject_GetAttr(m, l0, fp)
	a = m.M
	aC = sN
	goto ez
eA:
	sS = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[12])))
	sT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(sT)+72))
	if fB == 0 {
		goto eH
	}
	sU = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, l0, fA)
	a = m.M
	n = sU
eI:
	if n != 0 {
		goto eJ
	}
	f = c
	g = d
	h = 216
	i = e
	j = b
	k = 0
	goto a
eB:
	fy = 0
	fz = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if fy <= fz {
		kc = fz
		goto eC
	}
	f = c
	g = d
	h = 204
	i = e
	j = b
	k = fy
	goto a
eH:
	sV = m.Env.PyObject_GetAttr(m, l0, fA)
	a = m.M
	n = sV
	goto eI
eJ:
	sW = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[20])))
	if n == fC {
		goto aR
	}
	sX = m.G5
	if n == sX {
		goto eK
	}
	sY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	sZ = m.G14
	if sY != sZ {
		goto eL
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if s0 != 1 {
		goto V
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cP = bD & 32
	fD = int32(uint32(bD)>>2) & 7
	if fD == 1 {
		goto eM
	}
	if fD != 2 {
		goto eN
	}
	if cP == 0 {
		goto eO
	}
	if bD&64 != 0 {
		goto eP
	}
	fE = 28
eQ:
	s1 = int32(*(*uint16)(unsafe.Add(a, uint32(n+fE))))
	bE = s1
A:
	if bE != 97 {
		goto V
	}
aR:
	fW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fW {
		goto W
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fX
	if fX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	tq = m.G9
	if b == tq {
		goto aS
	}
	tr = m.G10
	if b == tr {
		goto aS
	}
	ts = m.G5
	if b != ts {
		goto eR
	}
aS:
	tt = m.G9
	fZ = base.B2i32(b == tt)
eS:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fZ != 0 {
		goto eT
	}
	tu = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[12])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f0)+76))
	if f2 == 0 {
		goto eU
	}
	tv = m.G5
	tw = m.T0[f2].(func(*base.Module, int32, int32, int32) int32)(m, l0, f1, tv)
	a = m.M
	f3 = tw
eV:
	if 0 <= f3 {
		af = v
		goto e
	}
	f = c
	g = d
	h = 218
	i = e
	j = b
	k = 0
	goto a
aT:
	o = fV
	p = n
	q = 216
	goto b
p:
	fT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fT {
		goto aU
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fU
	if fU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aU:
	if bH == 0 {
		l = b
		goto c
	}
	goto W
eK:
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[21])))
	tp = m.G5
	bH = base.B2i32(to == tp)
	goto p
V:
	fK = 1
	ta = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[21])))
	if n == fL {
		bH = fK
		goto p
	}
	tb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	tc = m.G14
	if tb != tc {
		goto eW
	}
	td = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if td != 1 {
		goto eX
	}
	bF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cQ = bF & 32
	fM = int32(uint32(bF)>>2) & 7
	if fM == 1 {
		goto eY
	}
	if fM != 2 {
		goto eZ
	}
	if cQ == 0 {
		goto e0
	}
	if bF&64 != 0 {
		goto e1
	}
	fN = 28
e2:
	te = int32(*(*uint16)(unsafe.Add(a, uint32(n+fN))))
	bG = te
B:
	if bG == 99 {
		bH = fK
		goto p
	}
eX:
	bH = 0
	goto p
eL:
	fI = 0
	s9 = m.Env.PyObject_RichCompare(m, n, fC, int32(2))
	a = m.M
	fJ = Fn3998(m, s9)
	a = m.M
	if fJ < fI {
		fV = fI
		goto aT
	}
	if fJ != 0 {
		goto aR
	}
	goto V
eN:
	if cP == 0 {
		goto e3
	}
	if bD&64 != 0 {
		goto e4
	}
	fG = 28
e5:
	fH = n + fG
e6:
	s8 = *(*int32)(unsafe.Add(a, uint32(fH)))
	bE = s8
	goto A
eO:
	s5 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(s5))))
	bE = s6
	goto A
eM:
	if cP == 0 {
		goto e7
	}
	if bD&64 != 0 {
		goto e8
	}
	fF = 28
e9:
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+fF))))
	bE = s2
	goto A
eP:
	fE = 20
	goto eQ
e7:
	s3 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(s3))))
	bE = s4
	goto A
e8:
	fF = 20
	goto e9
e3:
	s7 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fH = s7
	goto e6
e4:
	fG = 20
	goto e5
eW:
	fR = 0
	tm = m.Env.PyObject_RichCompare(m, n, fL, int32(2))
	a = m.M
	fS = Fn3998(m, tm)
	a = m.M
	if fS < fR {
		fV = fR
		goto aT
	}
	bH = fS
	goto p
eZ:
	if cQ == 0 {
		goto fa
	}
	if bF&64 != 0 {
		goto fb
	}
	fP = 28
fc:
	fQ = n + fP
fd:
	tl = *(*int32)(unsafe.Add(a, uint32(fQ)))
	bG = tl
	goto B
e0:
	ti = *(*int32)(unsafe.Add(a, uint32(n)+28))
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(ti))))
	bG = tj
	goto B
eY:
	if cQ == 0 {
		goto fe
	}
	if bF&64 != 0 {
		goto ff
	}
	fO = 28
fg:
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(n+fO))))
	bG = tf
	goto B
e1:
	fN = 20
	goto e2
fe:
	tg = *(*int32)(unsafe.Add(a, uint32(n)+28))
	th = int32(*(*uint8)(unsafe.Add(a, uint32(tg))))
	bG = th
	goto B
ff:
	fO = 20
	goto fg
fa:
	tk = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fQ = tk
	goto fd
fb:
	fP = 20
	goto fc
eR:
	fY = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= fY {
		fZ = fY
		goto eS
	}
	f = c
	g = d
	h = 217
	i = e
	j = b
	k = 0
	goto a
eT:
	tz = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[22])))
	f5 = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if f5 == 0 {
		goto fh
	}
	tA = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, l0, f4)
	a = m.M
	aD = tA
fi:
	if aD != 0 {
		goto fj
	}
	f = c
	g = d
	h = 220
	i = e
	j = b
	k = 0
	goto a
eU:
	tx = m.G5
	ty = m.Env.PyObject_SetAttr(m, l0, f1, tx)
	a = m.M
	f3 = ty
	goto eV
fh:
	tB = m.Env.PyObject_GetAttr(m, l0, f4)
	a = m.M
	aD = tB
	goto fi
fj:
	f6 = 0
	f7 = m.Env.PySequence_Contains(m, aD, b)
	a = m.M
	if !(f6 <= f7) {
		o = f6
		p = aD
		q = 220
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f8 {
		goto aV
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f9
	if f9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aV:
	tC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(tC)+72))
	if f7 != 1 {
		goto fk
	}
	tD = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[5])))
	if b4 == 0 {
		goto fl
	}
	tE = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, l0, ga)
	a = m.M
	aE = tE
fm:
	if aE != 0 {
		goto fn
	}
	f = c
	g = d
	h = 221
	i = e
	j = b
	k = 0
	goto a
aW:
	o = ka
	p = kb
	q = 224
	goto b
aX:
	j1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < j1 {
		goto aY
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = j2
	if j2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aY:
	if j0 != 0 {
		af = v
		goto e
	}
	xb = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[9])))
	xc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(xc)+72))
	if j4 == 0 {
		goto fo
	}
	xd = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, l0, j3)
	a = m.M
	U = xd
fp:
	if U != 0 {
		goto fq
	}
	f = c
	g = d
	h = gq
	i = e
	j = b
	k = 0
	goto a
fk:
	tV = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[23])))
	if b4 == 0 {
		goto fr
	}
	tW = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, l0, gt)
	a = m.M
	aF = tW
fs:
	if aF != 0 {
		goto ft
	}
	f = c
	g = d
	h = 228
	i = e
	j = b
	k = 0
	goto a
fl:
	tF = m.Env.PyObject_GetAttr(m, l0, ga)
	a = m.M
	aE = tF
	goto fm
fn:
	gb = 0
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[24])))
	gc = Fn3997(m, aE, tH)
	a = m.M
	if !(gb <= gc) {
		o = gb
		p = aE
		q = 221
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gd {
		goto aZ
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ge
	if ge != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aZ:
	if gc == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	gf = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = tI
	tJ = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[16])))
	b5 = Fn3903(m, tJ, bZ, -2147483647)
	a = m.M
	if b5 != 0 {
		goto fu
	}
	f = c
	g = d
	h = 222
	i = e
	j = b
	k = 0
	goto a
C:
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[0])))
	gk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[12])))
	tK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(tK)+76))
	if gl == 0 {
		goto fv
	}
	tL = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, l0, gk, gj)
	a = m.M
	gm = tL
fw:
	if 0 <= gm {
		goto fx
	}
	f = c
	g = d
	h = 223
	i = e
	j = b
	k = 0
	goto a
fu:
	gg = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gg {
		goto C
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gh
	if gh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto C
fv:
	tM = m.Env.PyObject_SetAttr(m, l0, gk, gj)
	a = m.M
	gm = tM
	goto fw
fx:
	tN = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[3])))
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(tO)+72))
	if gp == 0 {
		goto fy
	}
	tP = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, l0, gn)
	a = m.M
	H = tP
fz:
	gq = 224
	if H != 0 {
		goto fA
	}
	f = c
	g = d
	h = gq
	i = e
	j = b
	k = 0
	goto a
fy:
	tQ = m.Env.PyObject_GetAttr(m, l0, gn)
	a = m.M
	H = tQ
	goto fz
fA:
	tR = m.G9
	if H == tR {
		goto a0
	}
	tS = m.G10
	if H == tS {
		goto a0
	}
	tT = m.G5
	if H != tT {
		goto fB
	}
a0:
	tU = m.G9
	j0 = base.B2i32(H == tU)
	goto aX
fB:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if gr <= gs {
		j0 = gs
		goto aX
	}
	ka = gr
	kb = H
	goto aW
fr:
	tX = m.Env.PyObject_GetAttr(m, l0, gt)
	a = m.M
	aF = tX
	goto fs
ft:
	gu = 0
	gv = m.Env.PySequence_Contains(m, aF, b)
	a = m.M
	if !(gu <= gv) {
		o = gu
		p = aF
		q = 228
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gw {
		goto a1
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gx
	if gx != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a1:
	tY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(tY)+72))
	if gv != 1 {
		goto fC
	}
	tZ = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[6])))
	if b6 == 0 {
		goto fD
	}
	t0 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, l0, gy)
	a = m.M
	I = t0
fE:
	gz = 229
	if I != 0 {
		goto fF
	}
	f = c
	g = d
	h = gz
	i = e
	j = b
	k = 0
	goto a
X:
	ju = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ju {
		goto a2
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jv
	if jv != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a2:
	wG = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[10])))
	wH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(wH)+76))
	if jx == 0 {
		goto fG
	}
	wI = m.T0[jx].(func(*base.Module, int32, int32, int32) int32)(m, l0, jw, ar)
	a = m.M
	jy = wI
fH:
	if 0 <= jy {
		goto fI
	}
	s = ar
	t = 230
	u = 0
	goto d
q:
	if bk != 0 {
		ar = bk
		goto X
	}
	o = 0
	p = B
	q = 230
	goto b
D:
	gZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gZ {
		goto a3
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g0
	if g0 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a3:
	uA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(uA)+72))
	if b8 == 0 {
		goto fJ
	}
	uB = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[1])))
	if b9 == 0 {
		goto fK
	}
	uC = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, l0, g1)
	a = m.M
	aG = uC
fL:
	if aG != 0 {
		goto fM
	}
	f = c
	g = d
	h = 238
	i = e
	j = b
	k = 0
	goto a
fN:
	gX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if gM != 0 {
		goto fO
	}
	gY = gX
fP:
	uz = m.Env.PyLong_FromLong(m, gY+1)
	a = m.M
	bk = uz
	goto q
fC:
	ui = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[12])))
	if b6 == 0 {
		goto fQ
	}
	uj = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, l0, gO)
	a = m.M
	y = uj
fR:
	if y != 0 {
		goto fS
	}
	f = c
	g = d
	h = 237
	i = e
	j = b
	k = 0
	goto a
fD:
	t1 = m.Env.PyObject_GetAttr(m, l0, gy)
	a = m.M
	I = t1
	goto fE
fF:
	gA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gA {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = gA + 1
fT:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gB
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	b7 = m.Env.PyObject_VectorcallMethod(m, t3, c+8, int32(-2147483647), gB)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gC {
		goto Y
	}
	cR = gC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cR
	if cR != 0 {
		gE = cR
		goto fU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gD {
		goto Y
	}
	gE = gD
fU:
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gF
	if gF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	if b7 == 0 {
		f = c
		g = d
		h = gz
		i = e
		j = b
		k = 0
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gG {
		goto a4
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gH
	if gH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a4:
	t4 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[10])))
	t5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(t5)+72))
	if gJ == 0 {
		goto fV
	}
	t6 = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, l0, gI)
	a = m.M
	B = t6
fW:
	if B != 0 {
		goto fX
	}
	f = c
	g = d
	h = 230
	i = e
	j = b
	k = 0
	goto a
fV:
	t7 = m.Env.PyObject_GetAttr(m, l0, gI)
	a = m.M
	B = t7
	goto fW
fX:
	gK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	t8 = m.G12
	t9 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[7])))
	if gK != t8 {
		goto fY
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cS&1 == 0 {
		goto fZ
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gL {
		ar = bj
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gL + 1
	ar = bj
	goto X
fY:
	uf = m.G34
	if gK != uf {
		goto f0
	}
	CH = *(*float64)(unsafe.Add(a, uint32(B)+8))
	ug = m.Env.PyFloat_FromDouble(m, base.F64_add(CH, float64(1)))
	a = m.M
	bk = ug
	goto q
fZ:
	gM = cS & 2
	gN = int32(uint32(cS) >> 3)
	if gN == 1 {
		goto fN
	}
	if gN != 2 {
		goto f1
	}
	CC = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	CD = int64(*(*uint32)(unsafe.Add(a, uint32(B)+12)))
	qq = CC<<30 | CD
	if gM != 0 {
		goto f2
	}
	qr = qq
f3:
	ua = m.Env.PyLong_FromLongLong(m, qr+1)
	a = m.M
	bk = ua
	goto q
f1:
	ub = m.G12
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+48))
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = m.T0[ud].(func(*base.Module, int32, int32) int32)(m, B, bj)
	a = m.M
	bk = ue
	goto q
f2:
	qr = 0 - qq
	goto f3
f0:
	uh = m.Env.PyNumber_InPlaceAdd(m, B, bj)
	a = m.M
	bk = uh
	goto q
fQ:
	uk = m.Env.PyObject_GetAttr(m, l0, gO)
	a = m.M
	y = uk
	goto fR
fS:
	ul = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[21])))
	if y == gP {
		b8 = 1
		goto D
	}
	um = m.G5
	if y == um {
		b8 = 0
		goto D
	}
	un = *(*int32)(unsafe.Add(a, uint32(y)+4))
	uo = m.G14
	if un != uo {
		goto f4
	}
	up = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if up != 1 {
		goto f5
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cT = bI & 32
	gQ = int32(uint32(bI)>>2) & 7
	if gQ == 1 {
		goto f6
	}
	if gQ != 2 {
		goto f7
	}
	if cT == 0 {
		goto f8
	}
	if bI&64 != 0 {
		goto f9
	}
	gR = 28
ga:
	uq = int32(*(*uint16)(unsafe.Add(a, uint32(y+gR))))
	bJ = uq
E:
	if bJ == 99 {
		gV = 1
		goto gb
	}
f5:
	gV = 0
gb:
	b8 = gV
	goto D
f4:
	uy = m.Env.PyObject_RichCompare(m, y, gP, int32(2))
	a = m.M
	gW = Fn3998(m, uy)
	a = m.M
	if 0 <= gW {
		b8 = gW
		goto D
	}
	ax = y
	ay = 237
	goto g
f7:
	if cT == 0 {
		goto gc
	}
	if bI&64 != 0 {
		goto gd
	}
	gT = 28
ge:
	gU = y + gT
gf:
	ux = *(*int32)(unsafe.Add(a, uint32(gU)))
	bJ = ux
	goto E
f8:
	uu = *(*int32)(unsafe.Add(a, uint32(y)+28))
	uv = int32(*(*uint16)(unsafe.Add(a, uint32(uu))))
	bJ = uv
	goto E
f6:
	if cT == 0 {
		goto gg
	}
	if bI&64 != 0 {
		goto gh
	}
	gS = 28
gi:
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(y+gS))))
	bJ = ur
	goto E
f9:
	gR = 20
	goto ga
gg:
	us = *(*int32)(unsafe.Add(a, uint32(y)+28))
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(us))))
	bJ = ut
	goto E
gh:
	gS = 20
	goto gi
gc:
	uw = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gU = uw
	goto gf
gd:
	gT = 20
	goto ge
fO:
	gY = 0 - gX
	goto fP
fJ:
	uX = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[9])))
	if b9 == 0 {
		goto gj
	}
	uY = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, l0, hs)
	a = m.M
	J = uY
gk:
	ht = 245
	if J != 0 {
		goto gl
	}
	f = c
	g = d
	h = ht
	i = e
	j = b
	k = 0
	goto a
fK:
	uD = m.Env.PyObject_GetAttr(m, l0, g1)
	a = m.M
	aG = uD
	goto fL
fM:
	g2 = m.Env.PySequence_Contains(m, aG, b)
	a = m.M
	if !(0 <= g2) {
		s = aG
		t = 238
		u = 0
		goto d
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g3 {
		goto a5
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g4
	if g4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a5:
	uE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(uE)+72))
	if g2 != 1 {
		goto gm
	}
	uF = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[3])))
	if ca == 0 {
		goto gn
	}
	uG = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, l0, g5)
	a = m.M
	aH = uG
gp:
	if aH != 0 {
		goto gq
	}
	f = c
	g = d
	h = 239
	i = e
	j = b
	k = 0
	goto a
gm:
	uM = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[22])))
	if ca == 0 {
		goto gr
	}
	uN = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, l0, he)
	a = m.M
	aJ = uN
gs:
	if aJ != 0 {
		goto gt
	}
	f = c
	g = d
	h = 241
	i = e
	j = b
	k = 0
	goto a
gn:
	uH = m.Env.PyObject_GetAttr(m, l0, g5)
	a = m.M
	aH = uH
	goto gp
gq:
	aI = Fn4022(m, aH, b)
	a = m.M
	if aI == 0 {
		s = aH
		t = 239
		u = 0
		goto d
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g6 {
		goto a6
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g7
	if g7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a6:
	uI = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[3])))
	uJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(uJ)+76))
	if g9 == 0 {
		goto gu
	}
	uK = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, l0, g8, aI)
	a = m.M
	ha = uK
gv:
	hb = 0
	if hb <= ha {
		goto gw
	}
	o = hb
	p = aI
	q = 239
	goto b
gu:
	uL = m.Env.PyObject_SetAttr(m, l0, g8, aI)
	a = m.M
	ha = uL
	goto gv
gw:
	hc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hc {
		l = b
		goto c
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hd
	if hd != 0 {
		l = b
		goto c
	}
	cw = v
	cx = aI
	goto x
gr:
	uO = m.Env.PyObject_GetAttr(m, l0, he)
	a = m.M
	aJ = uO
	goto gs
gt:
	hf = 0
	hg = m.Env.PySequence_Contains(m, aJ, b)
	a = m.M
	if !(hf <= hg) {
		o = hf
		p = aJ
		q = 241
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hh {
		goto a7
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hi
	if hi != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a7:
	if hg != 0 {
		goto F
	}
	uP = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[2])))
	uQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(uQ)+72))
	if hk == 0 {
		goto gx
	}
	uR = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, l0, hj)
	a = m.M
	aK = uR
gy:
	if aK != 0 {
		goto gz
	}
	f = c
	g = d
	h = 242
	i = e
	j = b
	k = 0
	goto a
F:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[0])))
	hp = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[12])))
	uU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(uU)+76))
	if hq == 0 {
		goto gA
	}
	uV = m.T0[hq].(func(*base.Module, int32, int32, int32) int32)(m, l0, hp, ho)
	a = m.M
	hr = uV
gB:
	if 0 <= hr {
		af = v
		goto e
	}
	f = c
	g = d
	h = 243
	i = e
	j = b
	k = 0
	goto a
gx:
	uS = m.Env.PyObject_GetAttr(m, l0, hj)
	a = m.M
	aK = uS
	goto gy
gz:
	uT = Fn4023(m, aK, b)
	a = m.M
	if uT == -1 {
		o = 0
		p = aK
		q = 242
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hl {
		goto F
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hm
	if hm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto F
gA:
	uW = m.Env.PyObject_SetAttr(m, l0, hp, ho)
	a = m.M
	hr = uW
	goto gB
gj:
	uZ = m.Env.PyObject_GetAttr(m, l0, hs)
	a = m.M
	J = uZ
	goto gk
gl:
	u0 = m.G9
	if J == u0 {
		goto a8
	}
	u1 = m.G10
	if J == u1 {
		goto a8
	}
	u2 = m.G5
	if J != u2 {
		goto gC
	}
a8:
	u3 = m.G9
	hw = base.B2i32(J == u3)
gD:
	hx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hx {
		goto a9
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hy
	if hy != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a9:
	if hw == 0 {
		goto ba
	}
	u4 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[18])))
	u5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(u5)+72))
	if hA == 0 {
		goto gE
	}
	u6 = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, l0, hz)
	a = m.M
	aL = u6
gF:
	if aL != 0 {
		goto gG
	}
	f = c
	g = d
	h = ht
	i = e
	j = b
	k = 0
	goto a
bb:
	o = js
	p = jt
	q = 245
	goto b
gC:
	hu = 0
	hv = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if hv < hu {
		js = hu
		jt = J
		goto bb
	}
	hw = hv
	goto gD
ba:
	vc = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[9])))
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(vd)+72))
	if hK == 0 {
		goto gH
	}
	ve = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, l0, hJ)
	a = m.M
	K = ve
gI:
	hL = 247
	if K != 0 {
		goto gJ
	}
	f = c
	g = d
	h = hL
	i = e
	j = b
	k = 0
	goto a
gE:
	u7 = m.Env.PyObject_GetAttr(m, l0, hz)
	a = m.M
	aL = u7
	goto gF
gG:
	hB = 0
	hC = m.Env.PySequence_Contains(m, aL, b)
	a = m.M
	if hC < hB {
		js = hB
		jt = aL
		goto bb
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hD {
		goto bc
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hE
	if hE != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bc:
	if hC != 1 {
		goto ba
	}
	u8 = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[12])))
	u9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(u9)+76))
	if hG == 0 {
		goto gK
	}
	va = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, l0, hF, b)
	a = m.M
	hH = va
gL:
	hI = 0
	if hI <= hH {
		l = b
		goto c
	}
	f = c
	g = d
	h = 246
	i = e
	j = b
	k = hI
	goto a
gK:
	vb = m.Env.PyObject_SetAttr(m, l0, hF, b)
	a = m.M
	hH = vb
	goto gL
gH:
	vf = m.Env.PyObject_GetAttr(m, l0, hJ)
	a = m.M
	K = vf
	goto gI
gJ:
	vg = m.G9
	if K == vg {
		goto bd
	}
	vh = m.G10
	if K == vh {
		goto bd
	}
	vi = m.G5
	if K != vi {
		goto gM
	}
bd:
	vj = m.G9
	hO = base.B2i32(K == vj)
gN:
	hP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hP {
		goto be
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hQ
	if hQ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
be:
	if hO == 0 {
		goto bf
	}
	vk = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[19])))
	vl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(vl)+72))
	if hS == 0 {
		goto gO
	}
	vm = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, l0, hR)
	a = m.M
	aM = vm
gP:
	if aM != 0 {
		goto gQ
	}
	f = c
	g = d
	h = hL
	i = e
	j = b
	k = 0
	goto a
bg:
	o = jq
	p = jr
	q = 247
	goto b
gM:
	hM = 0
	hN = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if hN < hM {
		jq = hM
		jr = K
		goto bg
	}
	hO = hN
	goto gN
bf:
	vv = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[27])))
	vw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(vw)+72))
	if h5 == 0 {
		goto gR
	}
	vx = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, l0, h4)
	a = m.M
	aN = vx
gS:
	if aN == 0 {
		goto bh
	}
	h6 = 0
	h7 = m.Env.PySequence_Contains(m, aN, b)
	a = m.M
	if h7 < h6 {
		jo = h6
		jp = aN
		goto bi
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h8 {
		goto bj
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = h9
	if h9 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bj:
	if h7 == 1 {
		goto Z
	}
	vz = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[18])))
	vA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(vA)+72))
	if ib == 0 {
		goto gT
	}
	vB = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, l0, ia)
	a = m.M
	aO = vB
gU:
	if aO == 0 {
		goto bh
	}
	ic = 0
	id = m.Env.PySequence_Contains(m, aO, b)
	a = m.M
	if id < ic {
		jo = ic
		jp = aO
		goto bi
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ie {
		goto bk
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ig
	if ig != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bk:
	if id == 1 {
		goto Z
	}
	vD = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[28])))
	vE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(vE)+72))
	if ii == 0 {
		goto gV
	}
	vF = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, l0, ih)
	a = m.M
	L = vF
gW:
	if L != 0 {
		goto gX
	}
	f = c
	g = d
	h = 251
	i = e
	j = b
	k = 0
	goto a
gO:
	vn = m.Env.PyObject_GetAttr(m, l0, hR)
	a = m.M
	aM = vn
	goto gP
gQ:
	hT = 0
	hU = m.Env.PySequence_Contains(m, aM, b)
	a = m.M
	if hU < hT {
		jq = hT
		jr = aM
		goto bg
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hV {
		goto bl
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hW
	if hW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bl:
	if hU != 1 {
		goto bf
	}
	vo = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[20])))
	hX = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hX {
		cV = cU
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hX + 1
	vp = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[20])))
	cV = vq
gY:
	hY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hY {
		goto bm
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hZ
	if hZ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bm:
	vr = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[12])))
	vs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(vs)+76))
	if h1 == 0 {
		goto gZ
	}
	vt = m.T0[h1].(func(*base.Module, int32, int32, int32) int32)(m, l0, h0, b)
	a = m.M
	h2 = vt
g0:
	h3 = 0
	if h3 <= h2 {
		d = cV
		l = b
		goto c
	}
	f = c
	g = cV
	h = 249
	i = e
	j = b
	k = h3
	goto a
gZ:
	vu = m.Env.PyObject_SetAttr(m, l0, h0, b)
	a = m.M
	h2 = vu
	goto g0
gR:
	vy = m.Env.PyObject_GetAttr(m, l0, h4)
	a = m.M
	aN = vy
	goto gS
bh:
	f = c
	g = d
	h = 250
	i = e
	j = b
	k = 0
	goto a
bi:
	o = jo
	p = jp
	q = 250
	goto b
bn:
	vX = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[1])))
	vY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(vY)+72))
	if iF == 0 {
		goto g1
	}
	vZ = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, l0, iE)
	a = m.M
	N = vZ
g2:
	if N != 0 {
		goto g3
	}
	f = c
	g = d
	h = 255
	i = e
	j = b
	k = 0
	goto a
Z:
	vP = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[3])))
	vQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(vQ)+72))
	if iv == 0 {
		goto g4
	}
	vR = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, l0, iu)
	a = m.M
	aQ = vR
g5:
	if aQ != 0 {
		goto g6
	}
	f = c
	g = d
	h = 253
	i = e
	j = b
	k = 0
	goto a
gT:
	vC = m.Env.PyObject_GetAttr(m, l0, ia)
	a = m.M
	aO = vC
	goto gU
gV:
	vG = m.Env.PyObject_GetAttr(m, l0, ih)
	a = m.M
	L = vG
	goto gW
gX:
	vH = m.G9
	if L == vH {
		goto bo
	}
	vI = m.G10
	if L == vI {
		goto bo
	}
	vJ = m.G5
	if L != vJ {
		goto g7
	}
bo:
	vK = m.G9
	il = base.B2i32(L == vK)
g8:
	im = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < im {
		goto bp
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = in
	if in != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bp:
	if il == 0 {
		goto bn
	}
	vL = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[1])))
	vM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(vM)+72))
	if ip == 0 {
		goto g9
	}
	vN = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, l0, io)
	a = m.M
	aP = vN
ha:
	if aP != 0 {
		goto hb
	}
	f = c
	g = d
	h = 252
	i = e
	j = b
	k = 0
	goto a
g7:
	ij = 0
	ik = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if ij <= ik {
		il = ik
		goto g8
	}
	o = ij
	p = L
	q = 251
	goto b
g9:
	vO = m.Env.PyObject_GetAttr(m, l0, io)
	a = m.M
	aP = vO
	goto ha
hb:
	iq = 0
	ir = m.Env.PySequence_Contains(m, aP, b)
	a = m.M
	if !(iq <= ir) {
		o = iq
		p = aP
		q = 252
		goto b
	}
	is = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < is {
		goto bq
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = it
	if it != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bq:
	if ir != 0 {
		goto bn
	}
	goto Z
g4:
	vS = m.Env.PyObject_GetAttr(m, l0, iu)
	a = m.M
	aQ = vS
	goto g5
g6:
	aR = Fn4022(m, aQ, b)
	a = m.M
	if aR == 0 {
		o = 0
		p = aQ
		q = 253
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iw {
		goto br
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ix
	if ix != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
br:
	vT = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[3])))
	vU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(vU)+76))
	if iz == 0 {
		goto hc
	}
	vV = m.T0[iz].(func(*base.Module, int32, int32, int32) int32)(m, l0, iy, aR)
	a = m.M
	iA = vV
hd:
	iB = 0
	if iB <= iA {
		goto he
	}
	s = aR
	t = 253
	u = iB
	goto d
hc:
	vW = m.Env.PyObject_SetAttr(m, l0, iy, aR)
	a = m.M
	iA = vW
	goto hd
he:
	iC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iC {
		l = b
		goto c
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iD
	if iD != 0 {
		l = b
		goto c
	}
	cw = v
	cx = aR
	goto x
g1:
	v0 = m.Env.PyObject_GetAttr(m, l0, iE)
	a = m.M
	N = v0
	goto g2
g3:
	v1 = m.G9
	if N == v1 {
		goto bs
	}
	v2 = m.G10
	if N == v2 {
		goto bs
	}
	v3 = m.G5
	if N != v3 {
		goto hf
	}
bs:
	v4 = m.G9
	iH = base.B2i32(N == v4)
hg:
	iI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iI {
		goto bt
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iJ
	if iJ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bt:
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(v5)+72))
	if iH == 0 {
		goto hh
	}
	v6 = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[2])))
	if cb == 0 {
		goto hi
	}
	v7 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, l0, iK)
	a = m.M
	aS = v7
hj:
	if aS != 0 {
		goto hk
	}
	f = c
	g = d
	h = 256
	i = e
	j = b
	k = 0
	goto a
hf:
	iG = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if 0 <= iG {
		iH = iG
		goto hg
	}
	ax = N
	ay = 255
	goto g
r:
	wf = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[5])))
	wg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(wg)+72))
	if iY == 0 {
		goto hl
	}
	wh = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, l0, iX)
	a = m.M
	aT = wh
hm:
	if aT != 0 {
		goto hn
	}
	f = c
	g = d
	h = 259
	i = e
	j = b
	k = 0
	goto a
bu:
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
	goto r
hh:
	wa = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[29])))
	if cb == 0 {
		goto ho
	}
	wb = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, l0, iN)
	a = m.M
	O = wb
hp:
	iO = 258
	if O != 0 {
		goto hq
	}
	f = c
	g = d
	h = iO
	i = e
	j = b
	k = 0
	goto a
hi:
	v8 = m.Env.PyObject_GetAttr(m, l0, iK)
	a = m.M
	aS = v8
	goto hj
hk:
	v9 = Fn4023(m, aS, b)
	a = m.M
	if v9 == -1 {
		s = aS
		t = 256
		u = 0
		goto d
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iL {
		goto r
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iM
	if iM == 0 {
		iW = aS
		goto bu
	}
	goto r
ho:
	wc = m.Env.PyObject_GetAttr(m, l0, iN)
	a = m.M
	O = wc
	goto hp
hq:
	iP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iP {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = iP + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	wd = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	cc = m.Env.PyObject_VectorcallMethod(m, we, c+8, int32(-2147483646), int32(0))
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iQ {
		goto aa
	}
	cW = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cW
	if cW != 0 {
		iS = cW
		goto hs
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iR {
		goto aa
	}
	iS = iR
hs:
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iT
	if iT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	if cc == 0 {
		f = c
		g = d
		h = iO
		i = e
		j = b
		k = 0
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iU {
		goto r
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iV
	if iV != 0 {
		goto r
	}
	iW = cc
	goto bu
hl:
	wi = m.Env.PyObject_GetAttr(m, l0, iX)
	a = m.M
	aT = wi
	goto hm
hn:
	wj = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[24])))
	iZ = Fn3997(m, aT, wk)
	a = m.M
	if !(0 <= iZ) {
		s = aT
		t = 259
		u = 0
		goto d
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < i0 {
		goto bv
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = i1
	if i1 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bv:
	if iZ == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	i2 = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = wl
	wm = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[16])))
	cd = Fn3903(m, wm, bZ, -2147483647)
	a = m.M
	if cd != 0 {
		goto ht
	}
	f = c
	g = d
	h = 260
	i = e
	j = b
	k = 0
	goto a
G:
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[0])))
	i7 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[12])))
	wn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(wn)+76))
	if i8 == 0 {
		goto hu
	}
	wo = m.T0[i8].(func(*base.Module, int32, int32, int32) int32)(m, l0, i7, i6)
	a = m.M
	i9 = wo
hv:
	if 0 <= i9 {
		goto hw
	}
	f = c
	g = d
	h = 261
	i = e
	j = b
	k = 0
	goto a
ht:
	i3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < i3 {
		goto G
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = i4
	if i4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	goto G
hu:
	wp = m.Env.PyObject_SetAttr(m, l0, i7, i6)
	a = m.M
	i9 = wp
	goto hv
hw:
	wq = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[3])))
	wr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(wr)+72))
	if jb == 0 {
		goto hx
	}
	ws = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, l0, ja)
	a = m.M
	P = ws
hy:
	jc = 262
	if P != 0 {
		goto hz
	}
	f = c
	g = d
	h = jc
	i = e
	j = b
	k = 0
	goto a
hx:
	wt = m.Env.PyObject_GetAttr(m, l0, ja)
	a = m.M
	P = wt
	goto hy
hz:
	wu = m.G9
	if P == wu {
		goto bw
	}
	wv = m.G10
	if P == wv {
		goto bw
	}
	ww = m.G5
	if P != ww {
		goto hA
	}
bw:
	wx = m.G9
	je = base.B2i32(P == wx)
hB:
	jf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jf {
		goto bx
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jg
	if jg != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bx:
	if je != 0 {
		af = v
		goto e
	}
	wy = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[9])))
	wz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(wz)+72))
	if ji == 0 {
		goto hC
	}
	wA = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, l0, jh)
	a = m.M
	Q = wA
hD:
	if Q != 0 {
		goto hE
	}
	f = c
	g = d
	h = jc
	i = e
	j = b
	k = 0
	goto a
by:
	ax = jn
	ay = 262
	goto g
hA:
	jd = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if jd < 0 {
		jn = P
		goto by
	}
	je = jd
	goto hB
hC:
	wB = m.Env.PyObject_GetAttr(m, l0, jh)
	a = m.M
	Q = wB
	goto hD
hE:
	wC = m.G9
	if Q == wC {
		goto bz
	}
	wD = m.G10
	if Q == wD {
		goto bz
	}
	wE = m.G5
	if Q != wE {
		goto hF
	}
bz:
	wF = m.G9
	jk = base.B2i32(Q == wF)
hG:
	jl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jl {
		goto bA
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jm
	if jm != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bA:
	if jk == 0 {
		l = b
		goto c
	}
	goto n
hF:
	jj = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if jj < 0 {
		jn = Q
		goto by
	}
	jk = jj
	goto hG
fG:
	wJ = m.Env.PyObject_SetAttr(m, l0, jw, ar)
	a = m.M
	jy = wJ
	goto fH
fI:
	jz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jz {
		goto bB
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jA
	if jA != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bB:
	wK = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[9])))
	wL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(wL)+72))
	if jC == 0 {
		goto hH
	}
	wM = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, l0, jB)
	a = m.M
	R = wM
hI:
	if R != 0 {
		goto hJ
	}
	f = c
	g = d
	h = 231
	i = e
	j = b
	k = 0
	goto a
hH:
	wN = m.Env.PyObject_GetAttr(m, l0, jB)
	a = m.M
	R = wN
	goto hI
hJ:
	wO = m.G9
	if R == wO {
		goto bC
	}
	wP = m.G10
	if R == wP {
		goto bC
	}
	wQ = m.G5
	if R != wQ {
		goto hK
	}
bC:
	wR = m.G9
	jE = base.B2i32(R == wR)
hL:
	jF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jF {
		goto bD
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jG
	if jG != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bD:
	if jE == 0 {
		l = b
		goto c
	}
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[0])))
	jJ = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[12])))
	wS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(wS)+76))
	if jK == 0 {
		goto hM
	}
	wT = m.T0[jK].(func(*base.Module, int32, int32, int32) int32)(m, l0, jJ, jI)
	a = m.M
	jL = wT
hN:
	if 0 <= jL {
		goto hO
	}
	f = c
	g = d
	h = 232
	i = e
	j = b
	k = 0
	goto a
hK:
	jD = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if 0 <= jD {
		jE = jD
		goto hL
	}
	ax = R
	ay = 231
	goto g
hM:
	wU = m.Env.PyObject_SetAttr(m, l0, jJ, jI)
	a = m.M
	jL = wU
	goto hN
hO:
	wV = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[3])))
	wW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(wW)+72))
	if jN == 0 {
		goto hP
	}
	wX = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, l0, jM)
	a = m.M
	S = wX
hQ:
	jO = 233
	if S != 0 {
		goto hR
	}
	f = c
	g = d
	h = jO
	i = e
	j = b
	k = 0
	goto a
hP:
	wY = m.Env.PyObject_GetAttr(m, l0, jM)
	a = m.M
	S = wY
	goto hQ
hR:
	wZ = m.G9
	if S == wZ {
		goto bE
	}
	w0 = m.G10
	if S == w0 {
		goto bE
	}
	w1 = m.G5
	if S != w1 {
		goto hS
	}
bE:
	w2 = m.G9
	jQ = base.B2i32(S == w2)
hT:
	jR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jR {
		goto bF
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jS
	if jS != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bF:
	if jQ != 0 {
		af = v
		goto e
	}
	w3 = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[9])))
	w4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(w4)+72))
	if jU == 0 {
		goto hU
	}
	w5 = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, l0, jT)
	a = m.M
	T = w5
hV:
	if T != 0 {
		goto hW
	}
	f = c
	g = d
	h = jO
	i = e
	j = b
	k = 0
	goto a
bG:
	ax = jZ
	ay = 233
	goto g
hS:
	jP = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if jP < 0 {
		jZ = S
		goto bG
	}
	jQ = jP
	goto hT
hU:
	w6 = m.Env.PyObject_GetAttr(m, l0, jT)
	a = m.M
	T = w6
	goto hV
hW:
	w7 = m.G9
	if T == w7 {
		goto bH
	}
	w8 = m.G10
	if T == w8 {
		goto bH
	}
	w9 = m.G5
	if T != w9 {
		goto hX
	}
bH:
	xa = m.G9
	jW = base.B2i32(T == xa)
hY:
	jX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jX {
		goto bI
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jY
	if jY != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bI:
	if jW == 0 {
		l = b
		goto c
	}
	goto n
hX:
	jV = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if jV < 0 {
		jZ = T
		goto bG
	}
	jW = jV
	goto hY
fo:
	xe = m.Env.PyObject_GetAttr(m, l0, j3)
	a = m.M
	U = xe
	goto fp
fq:
	xf = m.G9
	if U == xf {
		goto bJ
	}
	xg = m.G10
	if U == xg {
		goto bJ
	}
	xh = m.G5
	if U != xh {
		goto hZ
	}
bJ:
	xi = m.G9
	j7 = base.B2i32(U == xi)
h0:
	j8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j8 {
		goto bK
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = j9
	if j9 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bK:
	if j7 == 0 {
		l = b
		goto c
	}
	goto n
hZ:
	j5 = 0
	j6 = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if j6 < j5 {
		ka = j5
		kb = U
		goto aW
	}
	j7 = j6
	goto h0
eD:
	xv = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[18])))
	if ce == 0 {
		goto h1
	}
	xw = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, l0, kq)
	a = m.M
	aV = xw
h2:
	if aV != 0 {
		goto h3
	}
	f = c
	g = d
	h = 211
	i = e
	j = b
	k = 0
	goto a
eE:
	xm = m.Env.PyObject_GetAttr(m, l0, kd)
	a = m.M
	aU = xm
	goto eF
eG:
	ke = 0
	xn = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[24])))
	kf = Fn3997(m, aU, xo)
	a = m.M
	if !(ke <= kf) {
		s = aU
		t = 205
		u = ke
		goto d
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kg {
		goto bL
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kh
	if kh != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bL:
	if kf == 0 {
		goto H
	}
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ki
	kj = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = xp
	xq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[16])))
	cf = Fn3903(m, xq, c+12, -2147483647)
	a = m.M
	if cf != 0 {
		goto h4
	}
	f = c
	g = d
	h = 206
	i = e
	j = b
	k = ki
	goto a
H:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cX
	xr = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = xs
	km = 208
	xt = m.G26
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	bK = Fn3903(m, xu, c+12, -2147483647)
	a = m.M
	if bK == cX {
		f = c
		g = d
		h = km
		i = e
		j = b
		k = cX
		goto a
	}
	cY = 0
	Fn3947(m, bK, cY, cY)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kn {
		f = c
		g = d
		h = km
		i = e
		j = b
		k = cY
		goto a
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ko
	kp = 208
	cZ = 0
	if ko == cZ {
		bU = bK
		bV = kp
		bW = b
		bX = cZ
		goto m
	}
	f = c
	g = d
	h = kp
	i = e
	j = b
	k = cZ
	goto a
h4:
	kk = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < kk {
		goto H
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kl
	if kl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	goto H
h1:
	xx = m.Env.PyObject_GetAttr(m, l0, kq)
	a = m.M
	aV = xx
	goto h2
h3:
	kr = 0
	ks = m.Env.PySequence_Contains(m, aV, d)
	a = m.M
	if !(kr <= ks) {
		s = aV
		t = 211
		u = kr
		goto d
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kt {
		goto bM
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ku
	if ku != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bM:
	if ks != 1 {
		goto k
	}
	xy = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[12])))
	xz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(xz)+72))
	if kw == 0 {
		goto h5
	}
	xA = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, l0, kv)
	a = m.M
	aW = xA
h6:
	if aW != 0 {
		goto h7
	}
	f = c
	g = d
	h = 212
	i = e
	j = b
	k = 0
	goto a
bN:
	k3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if k3 <= 1073741823 {
		goto h8
	}
	f = c
	g = d
	h = ch
	i = e
	j = b
	k = 0
	goto a
k:
	xO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[3])))
	xP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(xP)+72))
	if kQ == 0 {
		goto h9
	}
	xQ = m.T0[kQ].(func(*base.Module, int32, int32) int32)(m, l0, kP)
	a = m.M
	aZ = xQ
ia:
	if aZ != 0 {
		goto ib
	}
	f = c
	g = d
	h = 214
	i = e
	j = b
	k = 0
	goto a
h5:
	xB = m.Env.PyObject_GetAttr(m, l0, kv)
	a = m.M
	aW = xB
	goto h6
h7:
	kx = 0
	ky = Fn4008(m, b, aW)
	a = m.M
	if !(kx <= ky) {
		s = aW
		t = 212
		u = kx
		goto d
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kz {
		goto bO
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kA
	if kA != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bO:
	if ky == 0 {
		goto k
	}
	c0 = 0
	kB = Fn4008(m, b, d)
	a = m.M
	if !(c0 <= kB) {
		f = c
		g = d
		h = 212
		i = e
		j = b
		k = c0
		goto a
	}
	if kB == 0 {
		goto k
	}
	xC = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[3])))
	xD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(xD)+72))
	if kD == 0 {
		goto ic
	}
	xE = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, l0, kC)
	a = m.M
	as = xE
id:
	if as != 0 {
		goto ie
	}
	f = c
	g = d
	h = 213
	i = e
	j = b
	k = c0
	goto a
ic:
	xF = m.Env.PyObject_GetAttr(m, l0, kC)
	a = m.M
	as = xF
	goto id
ie:
	xG = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[12])))
	xH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(xH)+72))
	if kF == 0 {
		goto ig
	}
	xI = m.T0[kF].(func(*base.Module, int32, int32) int32)(m, l0, kE)
	a = m.M
	aX = xI
ih:
	if aX != 0 {
		goto ii
	}
	s = as
	t = 213
	u = 0
	goto d
ig:
	xJ = m.Env.PyObject_GetAttr(m, l0, kE)
	a = m.M
	aX = xJ
	goto ih
ii:
	aY = Fn4022(m, as, aX)
	a = m.M
	if aY == 0 {
		bo = as
		bp = 0
		aw = aX
		bq = 213
		goto i
	}
	kG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kG {
		goto bP
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kH
	if kH != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bP:
	kI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kI {
		goto bQ
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kJ
	if kJ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bQ:
	xK = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[3])))
	xL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(xL)+76))
	if kL == 0 {
		goto ij
	}
	xM = m.T0[kL].(func(*base.Module, int32, int32, int32) int32)(m, l0, kK, aY)
	a = m.M
	kM = xM
ik:
	if 0 <= kM {
		goto il
	}
	cg = aY
	ch = 213
	goto bN
ij:
	xN = m.Env.PyObject_SetAttr(m, l0, kK, aY)
	a = m.M
	kM = xN
	goto ik
il:
	kN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kN {
		goto k
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kO
	if kO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto k
h9:
	xR = m.Env.PyObject_GetAttr(m, l0, kP)
	a = m.M
	aZ = xR
	goto ia
ib:
	a0 = Fn4022(m, aZ, b)
	a = m.M
	if a0 == 0 {
		cg = aZ
		ch = 214
		goto bN
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kR {
		goto bR
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kS
	if kS != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bR:
	xS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[3])))
	xT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(xT)+76))
	if kU == 0 {
		goto im
	}
	xU = m.T0[kU].(func(*base.Module, int32, int32, int32) int32)(m, l0, kT, a0)
	a = m.M
	kV = xU
in:
	kW = 0
	if kW <= kV {
		goto io
	}
	o = kW
	p = a0
	q = 214
	goto b
im:
	xV = m.Env.PyObject_SetAttr(m, l0, kT, a0)
	a = m.M
	kV = xV
	goto in
io:
	kX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kX {
		goto bS
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kY
	if kY != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bS:
	xW = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[12])))
	xX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(xX)+76))
	if k0 == 0 {
		goto ip
	}
	xY = m.T0[k0].(func(*base.Module, int32, int32, int32) int32)(m, l0, kZ, d)
	a = m.M
	k1 = xY
iq:
	k2 = 0
	if k2 <= k1 {
		l = b
		goto c
	}
	f = c
	g = d
	h = 215
	i = e
	j = b
	k = k2
	goto a
ip:
	xZ = m.Env.PyObject_SetAttr(m, l0, kZ, d)
	a = m.M
	k1 = xZ
	goto iq
h8:
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = k4
	k5 = 0
	if k4 != 0 {
		f = c
		g = d
		h = ch
		i = e
		j = b
		k = k5
		goto a
	}
	bU = cg
	bV = ch
	bW = b
	bX = k5
	goto m
er:
	yc = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[12])))
	if ci == 0 {
		goto ir
	}
	yd = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, l0, lk)
	a = m.M
	a2 = yd
is:
	if a2 != 0 {
		goto it
	}
	f = c
	g = d
	h = 190
	i = e
	j = b
	k = 0
	goto a
es:
	x3 = m.Env.PyObject_GetAttr(m, l0, k7)
	a = m.M
	a1 = x3
	goto et
eu:
	k8 = 0
	x4 = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[24])))
	k9 = Fn3997(m, a1, x5)
	a = m.M
	if !(k8 <= k9) {
		s = a1
		t = 186
		u = k8
		goto d
	}
	la = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < la {
		goto bT
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lb
	if lb != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bT:
	if k9 == 0 {
		goto I
	}
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lc
	ld = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x6
	x7 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[16])))
	cj = Fn3903(m, x7, c+12, -2147483647)
	a = m.M
	if cj != 0 {
		goto iu
	}
	f = c
	g = d
	h = 187
	i = e
	j = b
	k = lc
	goto a
I:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c1
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x9
	lg = 189
	ya = m.G26
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	bL = Fn3903(m, yb, c+12, -2147483647)
	a = m.M
	if bL == c1 {
		f = c
		g = d
		h = lg
		i = e
		j = b
		k = c1
		goto a
	}
	c2 = 0
	Fn3947(m, bL, c2, c2)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lh {
		f = c
		g = d
		h = lg
		i = e
		j = b
		k = c2
		goto a
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = li
	lj = 189
	c3 = 0
	if li == c3 {
		bU = bL
		bV = lj
		bW = b
		bX = c3
		goto m
	}
	f = c
	g = d
	h = lj
	i = e
	j = b
	k = c3
	goto a
iu:
	le = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < le {
		goto I
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lf
	if lf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	goto I
ir:
	ye = m.Env.PyObject_GetAttr(m, l0, lk)
	a = m.M
	a2 = ye
	goto is
it:
	ll = Fn4007(m, b, a2)
	a = m.M
	if !(0 <= ll) {
		s = a2
		t = 190
		u = 0
		goto d
	}
	lm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lm {
		goto bU
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ln
	if ln != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bU:
	yf = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[9])))
	yg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(yg)+72))
	if ll == 0 {
		goto iv
	}
	if cl == 0 {
		goto iw
	}
	yh = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, l0, ck)
	a = m.M
	V = yh
ix:
	if V != 0 {
		goto iy
	}
	f = c
	g = d
	h = 191
	i = e
	j = b
	k = 0
	goto a
bV:
	l9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l9 {
		goto bW
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ma
	if ma != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bW:
	if l8 != 0 {
		goto iz
	}
	yV = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[3])))
	yW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(yW)+72))
	if mc == 0 {
		goto iA
	}
	yX = m.T0[mc].(func(*base.Module, int32, int32) int32)(m, l0, mb)
	a = m.M
	a7 = yX
iB:
	if a7 != 0 {
		goto iC
	}
	f = c
	g = d
	h = 192
	i = e
	j = b
	k = 0
	goto a
iv:
	if cl == 0 {
		goto iD
	}
	yn = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, l0, ck)
	a = m.M
	W = yn
iE:
	lp = 197
	cm = 0
	if W == cm {
		f = c
		g = d
		h = lp
		i = e
		j = b
		k = cm
		goto a
	}
	yp = m.G9
	if W == yp {
		goto bX
	}
	yq = m.G10
	if W == yq {
		goto bX
	}
	yr = m.G5
	if W != yr {
		goto iF
	}
bX:
	ys = m.G9
	ls = base.B2i32(W == ys)
iG:
	lt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lt {
		goto bY
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lu
	if lu != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bY:
	if ls == 0 {
		goto ab
	}
	yt = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[19])))
	yu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(yu)+72))
	if lw == 0 {
		goto iH
	}
	yv = m.T0[lw].(func(*base.Module, int32, int32) int32)(m, l0, lv)
	a = m.M
	a3 = yv
iI:
	if a3 == 0 {
		f = c
		g = d
		h = lp
		i = e
		j = b
		k = cm
		goto a
	}
	lx = 0
	ly = m.Env.PySequence_Contains(m, a3, b)
	a = m.M
	if ly < lx {
		l6 = lx
		l7 = a3
		goto bZ
	}
	lz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lz {
		goto b0
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lA
	if lA != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
b0:
	if ly != 1 {
		goto ab
	}
	yx = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[12])))
	yy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(yy)+72))
	if lC == 0 {
		goto iJ
	}
	yz = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, l0, lB)
	a = m.M
	at = yz
iK:
	if at != 0 {
		goto iL
	}
	f = c
	g = d
	h = 197
	i = e
	j = b
	k = 0
	goto a
iw:
	yi = m.Env.PyObject_GetAttr(m, l0, ck)
	a = m.M
	V = yi
	goto ix
iy:
	yj = m.G9
	if V == yj {
		goto b1
	}
	yk = m.G10
	if V == yk {
		goto b1
	}
	yl = m.G5
	if V != yl {
		goto iM
	}
b1:
	ym = m.G9
	l8 = base.B2i32(V == ym)
	goto bV
iM:
	lo = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if 0 <= lo {
		l8 = lo
		goto bV
	}
	ax = V
	ay = 191
	goto g
iD:
	yo = m.Env.PyObject_GetAttr(m, l0, ck)
	a = m.M
	W = yo
	goto iE
bZ:
	o = l6
	p = l7
	q = 197
	goto b
iF:
	lq = 0
	lr = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if lr < lq {
		l6 = lq
		l7 = W
		goto bZ
	}
	ls = lr
	goto iG
ab:
	yN = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[3])))
	yO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(yO)+72))
	if lV == 0 {
		goto iN
	}
	yP = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, l0, lU)
	a = m.M
	a5 = yP
iO:
	if a5 != 0 {
		goto iP
	}
	f = c
	g = d
	h = 202
	i = e
	j = b
	k = cm
	goto a
iH:
	yw = m.Env.PyObject_GetAttr(m, l0, lv)
	a = m.M
	a3 = yw
	goto iI
iJ:
	yA = m.Env.PyObject_GetAttr(m, l0, lB)
	a = m.M
	at = yA
	goto iK
iL:
	yB = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[36])))
	yC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(yC)+72))
	if lE == 0 {
		goto iQ
	}
	yD = m.T0[lE].(func(*base.Module, int32, int32) int32)(m, l0, lD)
	a = m.M
	a4 = yD
iR:
	lF = 198
	if a4 == 0 {
		c4 = at
		c5 = lF
		goto U
	}
	lG = 0
	lH = m.Env.PySequence_Contains(m, a4, at)
	a = m.M
	if lH < lG {
		bo = a4
		bp = lG
		aw = at
		bq = lF
		goto i
	}
	lI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lI {
		goto b2
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lJ
	if lJ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
b2:
	lK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lK {
		goto b3
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lL
	if lL != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
b3:
	if lH != 1 {
		goto ab
	}
	yF = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[12])))
	yG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(yG)+72))
	if lN == 0 {
		goto iS
	}
	yH = m.T0[lN].(func(*base.Module, int32, int32) int32)(m, l0, lM)
	a = m.M
	cn = yH
iT:
	if cn != 0 {
		goto iU
	}
	f = c
	g = d
	h = 199
	i = e
	j = b
	k = 0
	goto a
iQ:
	yE = m.Env.PyObject_GetAttr(m, l0, lD)
	a = m.M
	a4 = yE
	goto iR
iS:
	yI = m.Env.PyObject_GetAttr(m, l0, lM)
	a = m.M
	cn = yI
	goto iT
iU:
	lO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lO {
		goto b4
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lP
	if lP != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b4:
	yJ = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[12])))
	yK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(yK)+76))
	if lR == 0 {
		goto iV
	}
	yL = m.T0[lR].(func(*base.Module, int32, int32, int32) int32)(m, l0, lQ, b)
	a = m.M
	lS = yL
iW:
	lT = 0
	if lT <= lS {
		d = cn
		l = b
		v = 1
		goto c
	}
	f = c
	g = cn
	h = 200
	i = e
	j = b
	k = lT
	goto a
iV:
	yM = m.Env.PyObject_SetAttr(m, l0, lQ, b)
	a = m.M
	lS = yM
	goto iW
iN:
	yQ = m.Env.PyObject_GetAttr(m, l0, lU)
	a = m.M
	a5 = yQ
	goto iO
iP:
	a6 = Fn4022(m, a5, b)
	a = m.M
	if a6 == 0 {
		s = a5
		t = 202
		u = 0
		goto d
	}
	lW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lW {
		goto b5
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lX
	if lX != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
b5:
	yR = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[3])))
	yS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(yS)+76))
	if lZ == 0 {
		goto iX
	}
	yT = m.T0[lZ].(func(*base.Module, int32, int32, int32) int32)(m, l0, lY, a6)
	a = m.M
	l1 = yT
iY:
	l2 = 0
	if l2 <= l1 {
		goto iZ
	}
	o = l2
	p = a6
	q = 202
	goto b
iX:
	yU = m.Env.PyObject_SetAttr(m, l0, lY, a6)
	a = m.M
	l1 = yU
	goto iY
iZ:
	l3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < l3 {
		l = b
		v = 1
		goto c
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = l4
	l5 = 1
	if l4 != 0 {
		l = b
		v = l5
		goto c
	}
	cw = l5
	cx = a6
	goto x
iz:
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[20])))
	ms = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[12])))
	y6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(y6)+76))
	if mt == 0 {
		goto i0
	}
	y7 = m.T0[mt].(func(*base.Module, int32, int32, int32) int32)(m, l0, ms, mr)
	a = m.M
	mu = y7
i1:
	mv = 0
	if mv <= mu {
		l = b
		v = 1
		goto c
	}
	f = c
	g = d
	h = 196
	i = e
	j = b
	k = mv
	goto a
iA:
	yY = m.Env.PyObject_GetAttr(m, l0, mb)
	a = m.M
	a7 = yY
	goto iB
iC:
	a8 = Fn4022(m, a7, b)
	a = m.M
	if a8 == 0 {
		s = a7
		t = 192
		u = 0
		goto d
	}
	md = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < md {
		goto b6
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = me
	if me != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
b6:
	yZ = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[3])))
	y0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(y0)+76))
	if mg == 0 {
		goto i2
	}
	y1 = m.T0[mg].(func(*base.Module, int32, int32, int32) int32)(m, l0, mf, a8)
	a = m.M
	mh = y1
i3:
	mi = 0
	if mi <= mh {
		goto i4
	}
	o = mi
	p = a8
	q = 192
	goto b
i2:
	y2 = m.Env.PyObject_SetAttr(m, l0, mf, a8)
	a = m.M
	mh = y2
	goto i3
i4:
	mj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < mj {
		goto b7
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = mk
	if mk != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
b7:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[0])))
	mn = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[12])))
	y3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(y3)+76))
	if mo == 0 {
		goto i5
	}
	y4 = m.T0[mo].(func(*base.Module, int32, int32, int32) int32)(m, l0, mn, mm)
	a = m.M
	mp = y4
i6:
	if 0 <= mp {
		af = 1
		goto e
	}
	f = c
	g = d
	h = 193
	i = e
	j = b
	k = 0
	goto a
i5:
	y5 = m.Env.PyObject_SetAttr(m, l0, mn, mm)
	a = m.M
	mp = y5
	goto i6
i0:
	y8 = m.Env.PyObject_SetAttr(m, l0, ms, mr)
	a = m.M
	mu = y8
	goto i1
d9:
	ze = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[22])))
	mC = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if mC == 0 {
		goto i7
	}
	zf = m.T0[mC].(func(*base.Module, int32, int32) int32)(m, l0, mB)
	a = m.M
	a9 = zf
i8:
	if a9 != 0 {
		goto i9
	}
	f = c
	g = d
	h = 151
	i = e
	j = b
	k = bA
	goto a
ea:
	zc = m.G5
	zd = m.Env.PyObject_SetAttr(m, l0, my, zc)
	a = m.M
	mA = zd
	goto eb
i7:
	zg = m.Env.PyObject_GetAttr(m, l0, mB)
	a = m.M
	a9 = zg
	goto i8
i9:
	mD = m.Env.PySequence_Contains(m, a9, b)
	a = m.M
	if !(0 <= mD) {
		s = a9
		t = 151
		u = 0
		goto d
	}
	mE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < mE {
		goto b8
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = mF
	if mF != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b8:
	zh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	co = *(*int32)(unsafe.Add(a, uint32(zh)+72))
	if mD != 1 {
		goto ja
	}
	zi = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[5])))
	if co == 0 {
		goto jb
	}
	zj = m.T0[co].(func(*base.Module, int32, int32) int32)(m, l0, mG)
	a = m.M
	ba = zj
jc:
	if ba != 0 {
		goto jd
	}
	f = c
	g = d
	h = 152
	i = e
	j = b
	k = 0
	goto a
ja:
	zx = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[23])))
	if co == 0 {
		goto je
	}
	zy = m.T0[co].(func(*base.Module, int32, int32) int32)(m, l0, mR)
	a = m.M
	bb = zy
jf:
	if bb != 0 {
		goto jg
	}
	f = c
	g = d
	h = 158
	i = e
	j = b
	k = 0
	goto a
jb:
	zk = m.Env.PyObject_GetAttr(m, l0, mG)
	a = m.M
	ba = zk
	goto jc
jd:
	zl = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[24])))
	mH = Fn3997(m, ba, zm)
	a = m.M
	if !(0 <= mH) {
		s = ba
		t = 152
		u = 0
		goto d
	}
	mI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mI {
		goto b9
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mJ
	if mJ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
b9:
	if mH == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	mK = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = zn
	zo = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[16])))
	cp = Fn3903(m, zo, bZ, -2147483647)
	a = m.M
	if cp != 0 {
		goto jh
	}
	f = c
	g = d
	h = 153
	i = e
	j = b
	k = 0
	goto a
J:
	zp = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[3])))
	zq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(zq)+72))
	if mO == 0 {
		goto ji
	}
	zr = m.T0[mO].(func(*base.Module, int32, int32) int32)(m, l0, mN)
	a = m.M
	X = zr
jj:
	mP = 154
	if X != 0 {
		goto jk
	}
	f = c
	g = d
	h = mP
	i = e
	j = b
	k = 0
	goto a
jh:
	mL = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mL {
		goto J
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = mM
	if mM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto J
ji:
	zs = m.Env.PyObject_GetAttr(m, l0, mN)
	a = m.M
	X = zs
	goto jj
jk:
	zt = m.G9
	if X == zt {
		goto ca
	}
	zu = m.G10
	if X == zu {
		goto ca
	}
	zv = m.G5
	if X != zv {
		goto jl
	}
ca:
	zw = m.G9
	o5 = base.B2i32(X == zw)
	goto ay
jl:
	mQ = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if 0 <= mQ {
		o5 = mQ
		goto ay
	}
	p4 = X
	goto at
je:
	zz = m.Env.PyObject_GetAttr(m, l0, mR)
	a = m.M
	bb = zz
	goto jf
jg:
	mS = m.Env.PySequence_Contains(m, bb, b)
	a = m.M
	if !(0 <= mS) {
		s = bb
		t = 158
		u = 0
		goto d
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mT {
		goto cb
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mU
	if mU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cb:
	zA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(zA)+72))
	if mS != 1 {
		goto jm
	}
	zB = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[6])))
	if cq == 0 {
		goto jn
	}
	zC = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, l0, mV)
	a = m.M
	Y = zC
jo:
	mW = 159
	cr = 0
	if Y == cr {
		f = c
		g = d
		h = mW
		i = e
		j = b
		k = cr
		goto a
	}
	mX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mX {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = mX + 1
jp:
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mY
	zE = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	cs = m.Env.PyObject_VectorcallMethod(m, zF, c+8, int32(-2147483647), mY)
	a = m.M
	mZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mZ {
		goto ac
	}
	c6 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c6
	if c6 != 0 {
		m1 = c6
		goto jq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	m0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < m0 {
		goto ac
	}
	m1 = m0
jq:
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = m2
	if m2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ac:
	if cs == 0 {
		f = c
		g = d
		h = mW
		i = e
		j = b
		k = cr
		goto a
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < m3 {
		goto cc
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = m4
	if m4 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cc:
	zG = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[10])))
	zH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(zH)+72))
	if m6 == 0 {
		goto jr
	}
	zI = m.T0[m6].(func(*base.Module, int32, int32) int32)(m, l0, m5)
	a = m.M
	C = zI
js:
	if C != 0 {
		goto jt
	}
	f = c
	g = d
	h = 160
	i = e
	j = b
	k = cr
	goto a
ad:
	oX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < oX {
		goto cd
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = oY
	if oY != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cd:
	Bl = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[10])))
	Bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(Bm)+76))
	if o0 == 0 {
		goto ju
	}
	Bn = m.T0[o0].(func(*base.Module, int32, int32, int32) int32)(m, l0, oZ, au)
	a = m.M
	o1 = Bn
jv:
	o2 = 0
	if o2 <= o1 {
		goto do
	}
	o = o2
	p = au
	q = 160
	goto b
s:
	if bm != 0 {
		au = bm
		goto ad
	}
	s = C
	t = 160
	u = 0
	goto d
ce:
	o = oV
	p = oW
	q = 161
	goto b
cf:
	ni = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ni {
		goto cg
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nj
	if nj != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cg:
	if nh == 0 {
		goto ch
	}
	z2 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[19])))
	z3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(z3)+72))
	if nl == 0 {
		goto jw
	}
	z4 = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, l0, nk)
	a = m.M
	bc = z4
jx:
	if bc != 0 {
		goto jy
	}
	f = c
	g = d
	h = nc
	i = e
	j = b
	k = 0
	goto a
jz:
	nf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if m9 != 0 {
		goto jA
	}
	ng = nf
jB:
	z1 = m.Env.PyLong_FromLong(m, ng+1)
	a = m.M
	bm = z1
	goto s
jm:
	zU = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[9])))
	if cq == 0 {
		goto jC
	}
	zV = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, l0, nb)
	a = m.M
	Z = zV
jD:
	nc = 161
	if Z != 0 {
		goto jE
	}
	f = c
	g = d
	h = nc
	i = e
	j = b
	k = 0
	goto a
jn:
	zD = m.Env.PyObject_GetAttr(m, l0, mV)
	a = m.M
	Y = zD
	goto jo
jr:
	zJ = m.Env.PyObject_GetAttr(m, l0, m5)
	a = m.M
	C = zJ
	goto js
jt:
	m7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	zK = m.G12
	zL = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[7])))
	if m7 != zK {
		goto jF
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if c7&1 == 0 {
		goto jG
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < m8 {
		au = bl
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = m8 + 1
	au = bl
	goto ad
jF:
	zR = m.G34
	if m7 != zR {
		goto jH
	}
	CI = *(*float64)(unsafe.Add(a, uint32(C)+8))
	zS = m.Env.PyFloat_FromDouble(m, base.F64_add(CI, float64(1)))
	a = m.M
	bm = zS
	goto s
jG:
	m9 = c7 & 2
	na = int32(uint32(c7) >> 3)
	if na == 1 {
		goto jz
	}
	if na != 2 {
		goto jI
	}
	CE = int64(*(*uint32)(unsafe.Add(a, uint32(C)+16)))
	CF = int64(*(*uint32)(unsafe.Add(a, uint32(C)+12)))
	qs = CE<<30 | CF
	if m9 != 0 {
		goto jJ
	}
	qt = qs
jK:
	zM = m.Env.PyLong_FromLongLong(m, qt+1)
	a = m.M
	bm = zM
	goto s
jI:
	zN = m.G12
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+48))
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	zQ = m.T0[zP].(func(*base.Module, int32, int32) int32)(m, C, bl)
	a = m.M
	bm = zQ
	goto s
jJ:
	qt = 0 - qs
	goto jK
jH:
	zT = m.Env.PyNumber_InPlaceAdd(m, C, bl)
	a = m.M
	bm = zT
	goto s
jC:
	zW = m.Env.PyObject_GetAttr(m, l0, nb)
	a = m.M
	Z = zW
	goto jD
jE:
	zX = m.G9
	if Z == zX {
		goto ci
	}
	zY = m.G10
	if Z == zY {
		goto ci
	}
	zZ = m.G5
	if Z != zZ {
		goto jL
	}
ci:
	z0 = m.G9
	nh = base.B2i32(Z == z0)
	goto cf
jL:
	nd = 0
	ne = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if nd <= ne {
		nh = ne
		goto cf
	}
	oV = nd
	oW = Z
	goto ce
jA:
	ng = 0 - nf
	goto jB
ch:
	Ad = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[27])))
	Ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ny = *(*int32)(unsafe.Add(a, uint32(Ae)+72))
	if ny == 0 {
		goto jM
	}
	Af = m.T0[ny].(func(*base.Module, int32, int32) int32)(m, l0, nx)
	a = m.M
	bd = Af
jN:
	if bd != 0 {
		goto jO
	}
	f = c
	g = d
	h = 164
	i = e
	j = b
	k = 0
	goto a
jw:
	z5 = m.Env.PyObject_GetAttr(m, l0, nk)
	a = m.M
	bc = z5
	goto jx
jy:
	nm = 0
	nn = m.Env.PySequence_Contains(m, bc, b)
	a = m.M
	if nn < nm {
		oV = nm
		oW = bc
		goto ce
	}
	no = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < no {
		goto cj
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = np
	if np != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cj:
	if nn != 1 {
		goto ch
	}
	z6 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[20])))
	nq = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < nq {
		c9 = c8
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = nq + 1
	z7 = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[20])))
	c9 = z8
jP:
	nr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nr {
		goto ck
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ns
	if ns != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ck:
	z9 = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[12])))
	Aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(Aa)+76))
	if nu == 0 {
		goto jQ
	}
	Ab = m.T0[nu].(func(*base.Module, int32, int32, int32) int32)(m, l0, nt, b)
	a = m.M
	nv = Ab
jR:
	nw = 0
	if nw <= nv {
		d = c9
		l = b
		goto c
	}
	f = c
	g = c9
	h = 163
	i = e
	j = b
	k = nw
	goto a
jQ:
	Ac = m.Env.PyObject_SetAttr(m, l0, nt, b)
	a = m.M
	nv = Ac
	goto jR
jM:
	Ag = m.Env.PyObject_GetAttr(m, l0, nx)
	a = m.M
	bd = Ag
	goto jN
jO:
	nz = 0
	nA = m.Env.PySequence_Contains(m, bd, b)
	a = m.M
	if !(nz <= nA) {
		o = nz
		p = bd
		q = 164
		goto b
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nB {
		goto cl
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nC
	if nC != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cl:
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if nA != 1 {
		goto jS
	}
	Ah = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[3])))
	nF = *(*int32)(unsafe.Add(a, uint32(nD)+76))
	if nF == 0 {
		goto jT
	}
	Ai = m.T0[nF].(func(*base.Module, int32, int32, int32) int32)(m, l0, nE, b)
	a = m.M
	nG = Ai
jU:
	nH = 0
	if nH <= nG {
		goto jV
	}
	f = c
	g = d
	h = 165
	i = e
	j = b
	k = nH
	goto a
jS:
	An = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[1])))
	nP = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if nP == 0 {
		goto jW
	}
	Ao = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, l0, nO)
	a = m.M
	be = Ao
jX:
	if be != 0 {
		goto jY
	}
	f = c
	g = d
	h = 167
	i = e
	j = b
	k = 0
	goto a
jT:
	Aj = m.Env.PyObject_SetAttr(m, l0, nE, b)
	a = m.M
	nG = Aj
	goto jU
jV:
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[20])))
	nK = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[12])))
	Ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(Ak)+76))
	if nL == 0 {
		goto jZ
	}
	Al = m.T0[nL].(func(*base.Module, int32, int32, int32) int32)(m, l0, nK, nJ)
	a = m.M
	nM = Al
j0:
	nN = 0
	if nN <= nM {
		l = b
		goto c
	}
	f = c
	g = d
	h = 166
	i = e
	j = b
	k = nN
	goto a
jZ:
	Am = m.Env.PyObject_SetAttr(m, l0, nK, nJ)
	a = m.M
	nM = Am
	goto j0
jW:
	Ap = m.Env.PyObject_GetAttr(m, l0, nO)
	a = m.M
	be = Ap
	goto jX
jY:
	nQ = 0
	nR = m.Env.PySequence_Contains(m, be, b)
	a = m.M
	if !(nQ <= nR) {
		o = nQ
		p = be
		q = 167
		goto b
	}
	nS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nS {
		goto cm
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nT
	if nT != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cm:
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if nR != 1 {
		goto j1
	}
	Aq = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[3])))
	nW = *(*int32)(unsafe.Add(a, uint32(nU)+76))
	if nW == 0 {
		goto j2
	}
	Ar = m.T0[nW].(func(*base.Module, int32, int32, int32) int32)(m, l0, nV, b)
	a = m.M
	nX = Ar
j3:
	nY = 0
	if nY <= nX {
		goto j4
	}
	f = c
	g = d
	h = 168
	i = e
	j = b
	k = nY
	goto a
j1:
	Aw = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[18])))
	n6 = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if n6 == 0 {
		goto j5
	}
	Ax = m.T0[n6].(func(*base.Module, int32, int32) int32)(m, l0, n5)
	a = m.M
	bf = Ax
j6:
	if bf != 0 {
		goto j7
	}
	f = c
	g = d
	h = 170
	i = e
	j = b
	k = 0
	goto a
j2:
	As = m.Env.PyObject_SetAttr(m, l0, nV, b)
	a = m.M
	nX = As
	goto j3
j4:
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[21])))
	n1 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[12])))
	At = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(At)+76))
	if n2 == 0 {
		goto j8
	}
	Au = m.T0[n2].(func(*base.Module, int32, int32, int32) int32)(m, l0, n1, n0)
	a = m.M
	n3 = Au
j9:
	n4 = 0
	if n4 <= n3 {
		l = b
		goto c
	}
	f = c
	g = d
	h = 169
	i = e
	j = b
	k = n4
	goto a
j8:
	Av = m.Env.PyObject_SetAttr(m, l0, n1, n0)
	a = m.M
	n3 = Av
	goto j9
j5:
	Ay = m.Env.PyObject_GetAttr(m, l0, n5)
	a = m.M
	bf = Ay
	goto j6
j7:
	n7 = 0
	n8 = m.Env.PySequence_Contains(m, bf, b)
	a = m.M
	if !(n7 <= n8) {
		o = n7
		p = bf
		q = 170
		goto b
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < n9 {
		goto cn
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = oa
	if oa != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cn:
	Az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(Az)+72))
	if n8 != 1 {
		goto ka
	}
	AA = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[9])))
	if ct == 0 {
		goto kb
	}
	AB = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, l0, ob)
	a = m.M
	aa = AB
kc:
	if aa != 0 {
		goto kd
	}
	f = c
	g = d
	h = 171
	i = e
	j = b
	k = 0
	goto a
co:
	oL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < oL {
		goto cp
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = oM
	if oM != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cp:
	if oK != 0 {
		goto cq
	}
	Bd = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[3])))
	Be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(Be)+76))
	if oO == 0 {
		goto ke
	}
	Bf = m.T0[oO].(func(*base.Module, int32, int32, int32) int32)(m, l0, oN, b)
	a = m.M
	oP = Bf
kf:
	oQ = 0
	if oQ <= oP {
		goto cq
	}
	f = c
	g = d
	h = 172
	i = e
	j = b
	k = oQ
	goto a
ka:
	AH = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[28])))
	if ct == 0 {
		goto kg
	}
	AI = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, l0, oe)
	a = m.M
	ab = AI
kh:
	if ab != 0 {
		goto ki
	}
	f = c
	g = d
	h = 174
	i = e
	j = b
	k = 0
	goto a
kb:
	AC = m.Env.PyObject_GetAttr(m, l0, ob)
	a = m.M
	aa = AC
	goto kc
kd:
	AD = m.G9
	if aa == AD {
		goto cr
	}
	AE = m.G10
	if aa == AE {
		goto cr
	}
	AF = m.G5
	if aa != AF {
		goto kj
	}
cr:
	AG = m.G9
	oK = base.B2i32(aa == AG)
	goto co
kj:
	oc = 0
	od = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if oc <= od {
		oK = od
		goto co
	}
	o = oc
	p = aa
	q = 171
	goto b
kg:
	AJ = m.Env.PyObject_GetAttr(m, l0, oe)
	a = m.M
	ab = AJ
	goto kh
ki:
	AK = m.G9
	if ab == AK {
		goto cs
	}
	AL = m.G10
	if ab == AL {
		goto cs
	}
	AM = m.G5
	if ab != AM {
		goto kk
	}
cs:
	AN = m.G9
	oh = base.B2i32(ab == AN)
kl:
	oi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < oi {
		goto ct
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = oj
	if oj != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ct:
	AO = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[3])))
	AP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(AP)+76))
	if oh == 0 {
		goto km
	}
	if cv == 0 {
		goto kn
	}
	AQ = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, l0, cu, b)
	a = m.M
	ok = AQ
ko:
	ol = 0
	if ol <= ok {
		goto kp
	}
	f = c
	g = d
	h = 175
	i = e
	j = b
	k = ol
	goto a
kk:
	of = 0
	og = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if of <= og {
		oh = og
		goto kl
	}
	o = of
	p = ab
	q = 174
	goto b
km:
	if cv == 0 {
		goto kq
	}
	AV = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, l0, cu, b)
	a = m.M
	os = AV
kr:
	if 0 <= os {
		goto ks
	}
	f = c
	g = d
	h = 178
	i = e
	j = b
	k = 0
	goto a
kn:
	AR = m.Env.PyObject_SetAttr(m, l0, cu, b)
	a = m.M
	ok = AR
	goto ko
kp:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[20])))
	oo = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[12])))
	AS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	op = *(*int32)(unsafe.Add(a, uint32(AS)+76))
	if op == 0 {
		goto kt
	}
	AT = m.T0[op].(func(*base.Module, int32, int32, int32) int32)(m, l0, oo, on)
	a = m.M
	oq = AT
ku:
	or = 0
	if or <= oq {
		l = b
		goto c
	}
	f = c
	g = d
	h = 176
	i = e
	j = b
	k = or
	goto a
kt:
	AU = m.Env.PyObject_SetAttr(m, l0, oo, on)
	a = m.M
	oq = AU
	goto ku
kq:
	AW = m.Env.PyObject_SetAttr(m, l0, cu, b)
	a = m.M
	os = AW
	goto kr
ks:
	AX = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[3])))
	AY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(AY)+72))
	if ou == 0 {
		goto kv
	}
	AZ = m.T0[ou].(func(*base.Module, int32, int32) int32)(m, l0, ot)
	a = m.M
	ac = AZ
kw:
	ov = 179
	if ac != 0 {
		goto kx
	}
	f = c
	g = d
	h = ov
	i = e
	j = b
	k = 0
	goto a
kv:
	A0 = m.Env.PyObject_GetAttr(m, l0, ot)
	a = m.M
	ac = A0
	goto kw
kx:
	A1 = m.G9
	if ac == A1 {
		goto cu
	}
	A2 = m.G10
	if ac == A2 {
		goto cu
	}
	A3 = m.G5
	if ac != A3 {
		goto ky
	}
cu:
	A4 = m.G9
	oy = base.B2i32(ac == A4)
kz:
	oz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < oz {
		goto cv
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = oA
	if oA != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cv:
	if oy != 0 {
		af = v
		goto e
	}
	A5 = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[9])))
	A6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(A6)+72))
	if oC == 0 {
		goto kA
	}
	A7 = m.T0[oC].(func(*base.Module, int32, int32) int32)(m, l0, oB)
	a = m.M
	ad = A7
kB:
	if ad != 0 {
		goto kC
	}
	f = c
	g = d
	h = ov
	i = e
	j = b
	k = 0
	goto a
cw:
	o = oI
	p = oJ
	q = 179
	goto b
ky:
	ow = 0
	ox = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if ox < ow {
		oI = ow
		oJ = ac
		goto cw
	}
	oy = ox
	goto kz
kA:
	A8 = m.Env.PyObject_GetAttr(m, l0, oB)
	a = m.M
	ad = A8
	goto kB
kC:
	A9 = m.G9
	if ad == A9 {
		goto cx
	}
	Ba = m.G10
	if ad == Ba {
		goto cx
	}
	Bb = m.G5
	if ad != Bb {
		goto kD
	}
cx:
	Bc = m.G9
	oF = base.B2i32(ad == Bc)
kE:
	oG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < oG {
		goto cy
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = oH
	if oH != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cy:
	if oF == 0 {
		l = b
		goto c
	}
	goto n
kD:
	oD = 0
	oE = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if oE < oD {
		oI = oD
		oJ = ad
		goto cw
	}
	oF = oE
	goto kE
cq:
	Bh = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[12])))
	Bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(Bi)+76))
	if oS == 0 {
		goto kF
	}
	Bj = m.T0[oS].(func(*base.Module, int32, int32, int32) int32)(m, l0, oR, b)
	a = m.M
	oT = Bj
kG:
	oU = 0
	if oU <= oT {
		l = b
		goto c
	}
	f = c
	g = d
	h = 173
	i = e
	j = b
	k = oU
	goto a
ke:
	Bg = m.Env.PyObject_SetAttr(m, l0, oN, b)
	a = m.M
	oP = Bg
	goto kf
kF:
	Bk = m.Env.PyObject_SetAttr(m, l0, oR, b)
	a = m.M
	oT = Bk
	goto kG
ju:
	Bo = m.Env.PyObject_SetAttr(m, l0, oZ, au)
	a = m.M
	o1 = Bo
	goto jv
dl:
	Bs = m.Env.PyObject_GetAttr(m, l0, o8)
	a = m.M
	ae = Bs
	goto dm
dn:
	Bt = m.G9
	if ae == Bt {
		goto cz
	}
	Bu = m.G10
	if ae == Bu {
		goto cz
	}
	Bv = m.G5
	if ae != Bv {
		goto kH
	}
cz:
	Bw = m.G9
	pb = base.B2i32(ae == Bw)
kI:
	pc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < pc {
		goto cA
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = pd
	if pd != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cA:
	if pb == 0 {
		l = b
		goto c
	}
	goto n
kH:
	pa = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if pa < 0 {
		p4 = ae
		goto at
	}
	pb = pa
	goto kI
c2:
	BA = m.Env.PyObject_GetAttr(m, l0, pe)
	a = m.M
	w = BA
	goto c3
c4:
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[17])))
	pi = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[3])))
	BB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(BB)+76))
	if pj == 0 {
		goto kJ
	}
	BC = m.T0[pj].(func(*base.Module, int32, int32, int32) int32)(m, l0, pi, ph)
	a = m.M
	pk = BC
kK:
	if 0 <= pk {
		goto kL
	}
	f = c
	g = d
	h = 267
	i = e
	j = b
	k = w
	goto a
kJ:
	BD = m.Env.PyObject_SetAttr(m, l0, pi, ph)
	a = m.M
	pk = BD
	goto kK
kL:
	BE = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[9])))
	BF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pm = *(*int32)(unsafe.Add(a, uint32(BF)+72))
	if pm == 0 {
		goto kM
	}
	BG = m.T0[pm].(func(*base.Module, int32, int32) int32)(m, l0, pl)
	a = m.M
	ag = BG
kN:
	da = 268
	if ag != 0 {
		goto kO
	}
	f = c
	g = d
	h = da
	i = e
	j = b
	k = w
	goto a
kM:
	BH = m.Env.PyObject_GetAttr(m, l0, pl)
	a = m.M
	ag = BH
	goto kN
kO:
	BI = m.G9
	if ag == BI {
		goto cB
	}
	BJ = m.G10
	if ag == BJ {
		goto cB
	}
	BK = m.G5
	if ag != BK {
		goto kP
	}
cB:
	BL = m.G9
	po = base.B2i32(ag == BL)
kQ:
	pp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < pp {
		goto cC
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = pq
	if pq != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cC:
	if po != 0 {
		goto kR
	}
	r = w
t:
	B3 = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[5])))
	B4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	py = *(*int32)(unsafe.Add(a, uint32(B4)+72))
	if py == 0 {
		goto kS
	}
	B5 = m.T0[py].(func(*base.Module, int32, int32) int32)(m, l0, px)
	a = m.M
	z = B5
kT:
	if z != 0 {
		goto kU
	}
	f = c
	g = d
	h = 270
	i = e
	j = b
	k = r
	goto a
kP:
	pn = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if 0 <= pn {
		po = pn
		goto kQ
	}
	cC = ag
	cD = 268
	cE = w
	goto Q
kR:
	if af != 0 {
		r = w
		goto t
	}
	BM = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[17])))
	BN = m.G5
	if bM != BN {
		goto kV
	}
	BO = m.G5
	if w != BO {
		goto K
	}
ae:
	BY = m.G5
	pu = *(*int32)(unsafe.Add(a, uint32(BY)))
	if 1073741823 < pu {
		goto kW
	}
	BZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(BZ))) = pu + 1
kW:
	pv = *(*int32)(unsafe.Add(a, uint32(w)))
	B0 = m.G5
	if 1073741823 < pv {
		r = B0
		goto t
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pw
	B1 = m.G5
	if pw != 0 {
		r = B1
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	B2 = m.G5
	r = B2
	goto t
cD:
	if pt != 0 {
		goto ae
	}
	r = w
	goto t
K:
	aj = m.Env.PyObject_RichCompare(m, w, bM, int32(2))
	a = m.M
	if aj != 0 {
		goto kX
	}
	f = c
	g = d
	h = da
	i = e
	j = b
	k = w
	goto a
kV:
	db = *(*int32)(unsafe.Add(a, uint32(w)+4))
	BP = m.G34
	if db == BP {
		goto K
	}
	BQ = m.G12
	if db != BQ {
		goto kY
	}
	if w == bM {
		goto ae
	}
	goto K
kY:
	BR = m.G14
	if db != BR {
		goto K
	}
	if w == bM {
		goto ae
	}
	BS = m.Env.PyUnicode_Equal(m, w, bM)
	a = m.M
	pt = base.B2i32(BS != 0)
	goto cD
kX:
	BT = m.G9
	if aj == BT {
		goto cE
	}
	BU = m.G10
	if aj == BU {
		goto cE
	}
	BV = m.G5
	if aj != BV {
		goto kZ
	}
cE:
	BW = m.G9
	dc = base.B2i32(aj == BW)
k0:
	pr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pr {
		goto cF
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ps
	if ps != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cF:
	if 0 <= dc {
		pt = dc
		goto cD
	}
	f = c
	g = d
	h = da
	i = e
	j = b
	k = w
	goto a
kZ:
	BX = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	dc = BX
	goto k0
kS:
	B6 = m.Env.PyObject_GetAttr(m, l0, px)
	a = m.M
	z = B6
	goto kT
kU:
	B7 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[7])))
	B8 = m.G5
	if ak == B8 {
		goto cG
	}
	dd = 0
	if z == ak {
		ah = dd
		goto f
	}
	pz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B9 = m.G34
	if pz != B9 {
		goto k1
	}
	bv = *(*float64)(unsafe.Add(a, uint32(z)+8))
	de = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if 15 < uint32(de) {
		goto k2
	}
	pA = 1
	Ca = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if base.F64_gt(bv, base.F64_convert_i32_s(Ca*(pA-de&3))) != 0 {
		ah = pA
		goto f
	}
af:
	ah = 0
f:
	pN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pN {
		goto cH
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = pO
	if pO != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cH:
	if ah == 0 {
		goto l
	}
	Cn = m.G9
	if r == Cn {
		goto cI
	}
	Co = m.G10
	if r == Co {
		goto cI
	}
	Cp = m.G5
	if r != Cp {
		goto k3
	}
cI:
	Cq = m.G9
	pQ = base.B2i32(r == Cq)
k4:
	if pQ == 0 {
		goto k5
	}
	av = m.Env.PyObject_Repr(m, r)
	a = m.M
	if av != 0 {
		goto k6
	}
	f = c
	g = d
	h = 272
	i = e
	j = b
	k = r
	goto a
L:
	if 0 <= bQ {
		ah = bQ
		goto f
	}
	s = z
	t = 270
	u = r
	goto d
cJ:
	al = m.Env.PyObject_RichCompare(m, z, ak, int32(4))
	a = m.M
	if al != 0 {
		goto k7
	}
	s = z
	t = 270
	u = r
	goto d
M:
	ah = base.B2i32(0 < cy)
	goto f
ag:
	if bP == 0 {
		ah = dd
		goto f
	}
	if bN&2 != 0 {
		goto k8
	}
	pK = bP
k9:
	cy = pK
	goto M
la:
	Cg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Ch = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bP = Cg - Ch
	goto ag
cG:
	Ce = m.Env.PyObject_RichCompare(m, z, ak, int32(4))
	a = m.M
	Cf = Fn3998(m, Ce)
	a = m.M
	bQ = Cf
	goto L
k1:
	Cb = m.G12
	if pz != Cb {
		goto cG
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	df = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if bN != df {
		goto lb
	}
	bO = int32(uint32(bN) >> 3)
lc:
	if bO == 0 {
		ah = dd
		goto f
	}
	if bO == 1 {
		goto la
	}
	pI = bO<<2 + 8
	dh = bO
	di = z + pI
	dj = ak + pI
ld:
	Cc = *(*int32)(unsafe.Add(a, uint32(di)))
	Cd = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = Cc - Cd
	if uint32(dh) < 2 {
		bP = dk
		goto ag
	}
	pJ = -4
	if dk == 0 {
		dh = dh + -1
		di = di + pJ
		dj = dj + pJ
		goto ld
	}
	bP = dk
	goto ag
k2:
	if uint64(base.I64_reinterpret_f64(bv)<<1) < 18437736874454810624 {
		goto le
	}
	if base.F64_gt(bv, float64(0)) == 0 {
		goto af
	}
	ah = 1
	goto f
le:
	pB = de & 3
	if base.F64_ge(bv, float64(0)) == 0 {
		goto lf
	}
	pC = 1
	if uint32(pC) < uint32(pB) {
		ah = pC
		goto f
	}
	if base.F64_lt(bv, float64(1.073741824e+09)) != 0 {
		goto af
	}
	goto cJ
lf:
	if pB == 0 {
		goto af
	}
	if base.F64_gt(bv, float64(-1.073741824e+09)) == 0 {
		goto cJ
	}
	ah = 1
	goto f
lb:
	pD = 3
	dg = bN & pD
	pE = df & pD
	if !(uint32(dg) <= uint32(pE)) {
		cy = -1
		goto M
	}
	if !(uint32(pE) <= uint32(dg)) {
		cy = 1
		goto M
	}
	pF = 3
	pG = int32(uint32(bN) >> (uint(pF) % 32))
	pH = (pG - int32(uint32(df)>>(uint(pF)%32))) * (1 - dg)
	if pH != 0 {
		cy = pH
		goto M
	}
	bO = pG
	goto lc
k8:
	pK = 0 - bP
	goto k9
k7:
	Ci = m.G9
	if al == Ci {
		goto cK
	}
	Cj = m.G10
	if al == Cj {
		goto cK
	}
	Ck = m.G5
	if al != Ck {
		goto lg
	}
cK:
	Cl = m.G9
	cz = base.B2i32(al == Cl)
lh:
	pL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < pL {
		bQ = cz
		goto L
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = pM
	if pM != 0 {
		bQ = cz
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bQ = cz
	goto L
lg:
	Cm = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	cz = Cm
	goto lh
l:
	p1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if p1 <= 1073741823 {
		goto li
	}
	dm = c
	bs = d
	dn = r
	bt = b
	bu = r
	goto am
k3:
	pP = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= pP {
		pQ = pP
		goto k4
	}
	f = c
	g = d
	h = 271
	i = e
	j = b
	k = r
	goto a
cL:
	m.Env.X_Py_Dealloc(m, p0)
	a = m.M
	goto l
k5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	pX = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Cy
	Cz = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[16])))
	cB = Fn3903(m, Cz, c+12, -2147483647)
	a = m.M
	if cB != 0 {
		goto lj
	}
	f = c
	g = d
	h = 274
	i = e
	j = b
	k = r
	goto a
k6:
	Cr = m.G5
	Cs = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[39])))
	if av == Cr {
		goto lk
	}
	Ct = m.G5
	if dl != Ct {
		goto ll
	}
lk:
	Cu = m.Env.PyNumber_Add(m, dl, av)
	a = m.M
	bn = Cu
lm:
	if bn != 0 {
		goto ln
	}
	bo = 0
	bp = r
	aw = av
	bq = 272
	goto i
ll:
	Cv = m.Env.PyUnicode_Concat(m, dl, av)
	a = m.M
	bn = Cv
	goto lm
ln:
	pR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pR {
		goto cM
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = pS
	if pS != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Cw = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	cA = Fn3903(m, Cx, c+12, -2147483647)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < pT {
		goto cN
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = pU
	if pU != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cN:
	if cA == 0 {
		f = c
		g = d
		h = 272
		i = e
		j = b
		k = r
		goto a
	}
	pV = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < pV {
		goto l
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = pW
	if pW == 0 {
		p0 = cA
		goto cL
	}
	goto l
lj:
	pY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < pY {
		goto l
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = pZ
	if pZ != 0 {
		goto l
	}
	p0 = cB
	goto cL
li:
	*(*int32)(unsafe.Add(a, uint32(r))) = p1 + 1
	dm = c
	bs = d
	dn = r
	bt = b
	bu = r
	goto am
c0:
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = qf
	qg = 0
	if qf != 0 {
		f = c
		g = d
		h = cG
		i = e
		j = cH
		k = qg
		goto a
	}
	bU = cF
	bV = cG
	bW = cH
	bX = qg
	goto m
}
func Fn5771(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, s2, b, s3, hA, s4, s5, s6, hB, hC, b3, aT, hD, hE, hF, hG int32
	var hH, hI, c2, s7, s8, s9, ta, c3, hJ, c4, hK, tb, c5, tc, b4, c6 int32
	var td, hL, c7, hM, hN, c8, hO, hP, c9, I, bb, hQ, hR, da, te, tf int32
	var aU, b5, az, tg, th, hS, hT, ti, hU, hV, db, bc, tj, tk, dc, dd int32
	var b6, de, b7, b8, df, dg, b9, dh, tl, tm, hW, hX, ca, tn, cb, hY int32
	var hZ, to, h0, h1, di, cc, h2, h3, h4, dj, h5, h6, h7, h8, h9, dk int32
	var tp, tq, tr, ia, ib, bd, dl, dm, ts, tt, tu, dn, ic, id, ie, tv int32
	var be, bf, ig, ih, ii, ij, ik, tw, il, tx, ty, im, tz, tA, in, bg int32
	var io, ip, iq, ir, tB, tC, do, tD, tE, tF, is, dp, it, iu, iv, iw int32
	var ix, tG, dq, tH, tI, tJ, tK, iy, dr, tL, tM, tN, tO, ds, tP, tQ int32
	var iz, iA, tR, tS, ab, dt, iB, tT, iC, tU, iD, tV, iE, tW, iF, du int32
	var tX, dv, cd, tY, tZ, ce, iG, bh, iH, t0, t1, t2, dw, iI, iJ, cf int32
	var iK, t3, ac, t4, cg, dx, t5, iL, dy, iM, t6, t7, t8, dz, iN, iO int32
	var dA, dB, iP, iQ, iR, dC, t9, ua, ub, ch, bi, iS, iT, iU, dD, iV int32
	var uc, ud, ue, dE, iW, iX, dF, uf, dG, bj, ug, uh, ui, dH, iY, iZ int32
	var dI, dJ, i0, i1, i2, i3, uj, ci, uk, cj, dK, ul, i4, dL, bk, um int32
	var un, uo, dM, i5, i6, dN, dO, i7, i8, i9, ja, up, ck, uq, cl, dP int32
	var ur, jb, dQ, bl, us, ut, uu, dR, jc, jd, dS, dT, je, jf, jg, jh int32
	var uv, cm, uw, cn, dU, ux, ji, dV, bm, uy, uz, uA, dW, jj, jk, dX int32
	var dY, jl, jm, jn, jo, uB, R, uC, co, dZ, uD, jp, d0, jq, uE, uF int32
	var uG, d1, jr, js, d2, d3, jt, ju, jv, cp, uH, uI, uJ, uK, cq, aA int32
	var d4, jw, jx, jy, d5, jz, uL, uM, uN, d6, jA, jB, d7, uO, d8, jC int32
	var uP, uQ, uR, d9, jD, jE, ea, uS, eb, bn, uT, uU, uV, ec, jF, jG int32
	var ed, ee, jH, jI, jJ, jK, uW, cr, uX, cs, ef, uY, jL, eg, bo, uZ int32
	var u0, u1, eh, jM, jN, jO, ei, jP, jQ, u2, u3, bp, u4, jR, u5, jS int32
	var u6, u7, ej, aq, jT, ek, jU, jV, el, u8, u9, va, vb, jW, em, jX int32
	var jY, ct, jZ, vc, vd, cu, ve, j0, en, j1, vf, vg, vh, eo, j2, j3 int32
	var ep, j4, j5, j6, vi, vj, cv, vk, j7, eq, j8, vl, vm, vn, er, j9 int32
	var ka, es, kb, kc, kd, et, vo, vp, ar, ke, vq, vr, vs, vt, kf, kg int32
	var vu, cw, kh, ki, kj, eu, vv, vw, ev, cx, kk, kl, km, vx, vy, vz int32
	var ew, kn, ko, ex, kp, vA, vB, cy, vC, kq, ey, kr, vD, vE, vF, ez int32
	var ks, kt, ku, eA, kv, kw, cz, vG, vH, vI, vJ, cA, eB, kx, ky, kz int32
	var eC, kA, vK, vL, vM, eD, kB, kC, eE, vN, eF, kD, vO, vP, vQ, eG int32
	var kE, kF, eH, vR, eI, kG, vS, vT, vU, eJ, kH, kI, eK, kJ, kK, bq int32
	var br, kL, cB, vV, vW, eL, kM, vX, vY, vZ, eM, kN, kO, kP, kQ, v0 int32
	var eN, v1, eO, v2, kR, eP, v3, v4, v5, eQ, kS, kT, eR, kU, kV, kW int32
	var kX, v6, eS, v7, eT, v8, kY, eU, v9, wa, wb, eV, kZ, k0, eW, k1 int32
	var k2, cC, wc, wd, we, ad, wf, k3, wg, wh, wi, wj, eX, k4, cD, wk int32
	var aV, k5, k6, wl, wm, wn, k7, k8, k9, wo, eY, eZ, wp, aB, wq, la int32
	var aW, wr, ws, wt, lb, lc, ld, le, lf, wu, e0, e1, wv, aC, ww, lg int32
	var aX, wx, wy, wz, lh, li, lj, lk, wA, e2, wB, wC, wD, wE, wF, wG int32
	var e3, wH, wI, e4, e5, aD, as, aE, wJ, wK, wL, wM, bs, wN, wO, wP int32
	var wQ, wR, cE, wS, wT, wU, wV, ll, wW, wX, wY, wZ, e6, w0, w1, w2 int32
	var w3, e7, w4, w5, w6, w7, w8, w9, xa, e8, lm, ln, e9, lo, lp, cF int32
	var lq, xb, lr, ls, ae, cG, fa, lt, lu, cH, xc, fb, lv, xd, lw, xe int32
	var k, xf, fc, lx, xg, xh, xi, cI, ly, lz, xj, xk, lA, lB, lC, xl int32
	var xm, lD, lE, xn, xo, lF, lG, lH, xp, xq, lI, lJ, xr, xs, lK, lL int32
	var lM, xt, xu, lN, lO, xv, xw, lP, lQ, lR, xx, xy, lS, lT, xz, xA int32
	var lU, lV, lW, xB, xC, lX, lY, xD, xE, xF, xG, fd, fe, xH, D, cJ int32
	var ff, xI, xJ, aF, xK, xL, aY, cK, fg, xM, xN, aG, lZ, bt, l1, l2 int32
	var l3, l4, l5, l6, l7, xO, aZ, l8, l9, ma, mb, xP, xQ, xR, mc, md int32
	var fh, me, mf, mg, mh, fi, mi, mj, fj, fk, mk, ml, mm, fl, xS, mn int32
	var xT, mo, mp, fm, mq, mr, xU, xV, xW, ms, mt, xX, xY, xZ, x0, mu int32
	var mv, x1, x2, x3, x4, mw, mx, x5, x6, x7, x8, my, mz, x9, ya, yb int32
	var yc, fn, yd, ye, yf, mA, mB, yg, yh, mC, mD, fo, mE, mF, fp, yi int32
	var yj, yk, mG, yl, ym, yn, yo, mH, mI, fq, yp, yq, mJ, mK, mL, yr int32
	var ys, mM, mN, yt, yu, fr, yv, fs, yw, aH, mO, yx, mP, yy, mQ, mR int32
	var ft, mS, mT, fu, fv, yz, yA, yB, mU, yC, yD, mV, mW, aI, fw, mX int32
	var mY, fx, yE, yF, yG, mZ, yH, yI, yJ, yK, m0, m1, cL, cM, yL, yM int32
	var a0, yN, yO, yP, aJ, m2, yQ, yR, m3, m4, m5, m6, fy, fz, yS, yT int32
	var yU, m7, yV, yW, m8, m9, fA, na, nb, fB, nc, yX, yY, yZ, y0, fC int32
	var y1, y2, y3, fD, nd, ne, fE, y4, a1, fF, nf, ng, bu, nh, a2, ni int32
	var y5, y6, y7, nj, nk, fG, nl, nm, nn, fH, no, np, nq, fI, bv, nr int32
	var ns, y8, y9, za, nt, nu, zb, zc, zd, ze, fJ, bw, zf, zg, zh, zi int32
	var fK, zj, zk, fL, nv, fM, nw, nx, a3, ny, zl, zm, zn, zo, fN, nz int32
	var nA, fO, zp, zq, cN, a4, fP, nB, zr, nC, y, fQ, fR, nD, nE, fS int32
	var fT, nF, nG, zs, fU, fV, nH, zt, zu, zv, cO, nI, nJ, fW, fX, S int32
	var bx, nK, nL, zw, zx, zy, nM, nN, zz, zA, zB, zC, fY, by, zD, zE int32
	var zF, zG, af, zH, fZ, nO, f0, nP, nQ, f1, zI, zJ, zK, nR, zL, zM int32
	var nS, nT, nU, nV, zN, nW, zO, zP, zQ, aK, zR, nX, nY, zS, zT, zU int32
	var nZ, n0, f2, n1, n2, f3, n3, n4, n5, n6, f4, f5, zV, n7, zW, d int32
	var f6, f7, n8, n9, zX, zY, zZ, oa, ob, z0, z1, z2, z3, f8, oc, ag int32
	var aL, od, z4, z5, z6, oe, of, z7, z8, z9, Aa, og, oh, Ab, Ac, Ad int32
	var Ae, oi, oj, Af, Ag, Ah, Ai, ok, ol, Aj, Ak, Al, Am, f9, bz, An int32
	var Ao, Ap, Aq, X, Ar, ga, om, gb, on, gc, oo, op, gd, oq, or, As int32
	var At, Au, os, Av, Aw, ot, ou, ov, ow, ox, ah, oy, oz, Ax, Ay, Az int32
	var oA, bA, AA, AB, AC, AD, ge, AE, AF, bB, AG, AH, AI, oB, oC, AJ int32
	var AK, oD, oE, gf, oF, oG, oH, gg, oI, T, a5, oJ, AL, AM, AN, oK int32
	var oL, AO, AP, AQ, AR, oM, oN, AS, AT, AU, AV, oO, oP, AW, AX, AY int32
	var AZ, gh, bC, A0, A1, A2, A3, ai, A4, gi, oQ, gj, oR, oS, A5, A6 int32
	var A7, oT, A8, A9, oU, oV, oW, oX, bD, G, oY, oZ, Ba, Bb, Bc, o0 int32
	var o1, Bd, Be, Bf, o2, o3, Bg, Bh, Bi, o4, o5, Bj, Bk, Bl, o6, bE int32
	var Bm, Bn, Bo, Bp, gk, Bq, Br, bF, Bs, Bt, Bu, o7, o8, Bv, Bw, o9 int32
	var pa, gl, pb, pc, pd, gm, pe, bG, gn, pf, Bx, By, Bz, gp, bH, BA int32
	var BB, BC, BD, aj, BE, gq, pg, gr, ph, pi, BF, BG, BH, pj, BI, BJ int32
	var pk, pl, pm, pn, po, ak, pp, pq, BK, BL, BM, bI, BN, BO, BP, BQ int32
	var gs, pr, BR, BS, bJ, BT, BU, BV, ps, pt, BW, BX, pu, pv, gt, pw int32
	var px, py, pz, BY, BZ, B0, gu, B1, pA, cP, pB, B2, B3, B4, B5, gv int32
	var pC, pD, pE, pF, pG, pH, gw, B6, pI, B7, c, B8, B9, pJ, pK, pL int32
	var Ca, Cb, pM, pN, Cc, Cd, pO, pP, pQ, Ce, Cf, pR, pS, gx, pT, l int32
	var a6, pU, Cg, Ch, Ci, pV, pW, Cj, Ck, Cl, Cm, pX, gy, Cn, Co, Cp int32
	var Cq, H, pY, pZ, Cr, Cs, Ct, p0, p1, Cu, Cv, Cw, p2, p3, Cx, Cy int32
	var Cz, p4, p5, CA, CB, CC, p6, p7, CD, CE, CF, p8, p9, CG, CH, CI int32
	var gz, bK, CJ, CK, CL, CM, gA, CN, qa, gB, qb, CO, qc, qd, gC, qe int32
	var qf, qg, qh, CP, CQ, CR, qi, qj, CS, CT, qk, ql, gD, qm, qn, gE int32
	var gF, cQ, qo, qp, CU, CV, CW, gG, bL, CX, CY, CZ, C0, al, C1, gH int32
	var qq, gI, qr, qs, C2, C3, C4, qt, C5, C6, qu, qv, qw, qx, gJ, U int32
	var qy, qz, C7, C8, C9, qA, qB, Da, Db, Dc, qC, qD, Dd, De, Df, qE int32
	var qF, Dg, Dh, Di, gK, bM, Dj, Dk, Dl, Dm, gL, Dn, Do, bN, Dp, Dq int32
	var Dr, qG, qH, Ds, Dt, qI, qJ, gM, qK, qL, gN, gO, cR, qM, qN, Du int32
	var Dv, Dw, gP, bO, Dx, Dy, Dz, DA, am, DB, gQ, qO, gR, qP, qQ, DC int32
	var DD, DE, qR, DF, DG, qS, qT, qU, qV, gS, V, qW, qX, DH, DI, DJ int32
	var qY, qZ, DK, DL, DM, q0, q1, DN, DO, DP, q2, q3, DQ, DR, DS, gT int32
	var bP, DT, DU, DV, DW, gU, DX, DY, bQ, DZ, D0, D1, q4, q5, D2, D3 int32
	var q6, q7, gV, q8, q9, gW, gX, aM, ra, rb, D4, D5, D6, rc, rd, D7 int32
	var D8, D9, Ea, re, rf, Eb, Ec, Ed, Ee, rg, rh, Ef, Eg, Eh, Ei, gY int32
	var bR, Ej, Ek, El, Em, an, En, gZ, ri, g0, rj, rk, Eo, Ep, Eq, rl int32
	var Er, Es, rm, rn, ro, rp, g1, at, rq, rr, Et, Eu, Ev, g2, bS, Ew int32
	var Ex, Ey, Ez, g3, EA, EB, bT, EC, ED, EE, rs, rt, EF, EG, ru, rv int32
	var g4, rw, rx, g5, g6, cS, ry, rz, EH, EI, EJ, g7, bU, EK, EL, EM int32
	var EN, ao, EO, g8, rA, g9, rB, rC, EP, EQ, ER, rD, ES, ET, rE, rF int32
	var rG, rH, ha, au, rI, rJ, EU, EV, EW, hb, bV, EX, EY, EZ, E0, hc int32
	var E1, E2, bW, E3, E4, E5, rK, rL, E6, E7, rM, rN, hd, rO, rP, he int32
	var hf, cT, hg, rQ, E8, E9, Fa, bX, Fb, Fc, Fd, Fe, ap, Ff, hh, rR int32
	var hi, rS, rT, Fg, Fh, Fi, rU, Fj, Fk, rV, rW, rX, rY, rZ, Fl, Fm int32
	var Fn, aN, r0, Fo, r1, r2, Fp, Fq, Fr, r3, r4, r5, r6, r7, r8, a7 int32
	var r9, sa, sb, Fs, Ft, Fu, sc, sd, se, sf, bY, E, F, sg, bZ, aO int32
	var b0, b1, b2, z, A, B, C, sh, a8, a9, ba, si, sj, sk, sl, u int32
	var v, w, x, sm, J, K, L, av, aw, sn, hj, hk, hl, hm, so, sp int32
	var sq, sr, ss, st, hn, su, sv, sw, sx, ho, sy, sz, sA, n, o, p int32
	var q, sB, aP, aQ, hp, hq, hr, hs, r, s, t, ht, Y, aR, aS, hu int32
	var hv, hw, sC, sD, sE, sF, Fv, Fw, Fx, hx, sG, sH, sI, cU, cV, cW int32
	var ax, ay, cX, e, f, g, h, i, j, cY, sJ, sK, N, O, P, Z int32
	var Q, aa, cZ, sL, sM, c0, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW int32
	var Fy, sX, Fz, FA, hy, sY, c1, FB, sZ, s0, FC, FD, FE, FF, FG, FH int32
	var s1, hz int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tb, xH, y1, zj, zH, zR, Ar, AE, A4, Bq, BE, BR, B1, CN, C1, Dn
	_, _, _, _, _, _, _, _ = DB, DX, En, EA, EO, E1, Ff, Fo
	W = 0
	s2 = m.G0
	b = s2 - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	s3 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[40])))
	if hA == W {
		goto b7
	}
	if hA == l0 {
		hz = W
		goto aa
	}
	s4 = m.G1
	s5 = m.G6
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	m.Env.PyErr_SetString(m, s6, s4+95532)
	a = m.M
	hz = -1
aa:
	m.G0 = b + 288
	return hz
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	hB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hB {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hB + 1
b8:
	hC = m.G1
	*(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[40]))) = l0
	b3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[41]))) = b3
	aT = 1
	if b3 == 0 {
		goto z
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hD {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = hD + 1
b9:
	hE = m.G1
	hF = m.Env.PyImport_AddModuleRef(m, hE+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[42]))) = hF
	if hF == 0 {
		goto z
	}
	hG = m.G1
	hH = m.Env.PyImport_AddModuleRef(m, hG+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[43]))) = hH
	if hH == 0 {
		goto z
	}
	hI = 0
	c2 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[40])))
	s8 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[42])))
	s9 = m.Env.PyObject_SetAttrString(m, s7, c2+80526, s8)
	a = m.M
	if s9 < hI {
		ax = hI
		ay = aT
		goto j
	}
	ta = m.G7
	c3 = *(*int32)(unsafe.Add(a, uint32(ta)))
	if c3&-65536 == 51314688 {
		goto ab
	}
	hJ = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(c3) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(c3)>>(uint(hJ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	c4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c4 + 14082
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4 + 43845
	hK = b + 80
	tb = m.Env.PyOS_snprintf(m, hK, int32(200), c4+65154, b+hJ)
	a = m.M
	c5 = 0
	tc = m.Env.PyErr_WarnEx(m, c5, hK, int32(1))
	a = m.M
	if c5 <= tc {
		goto ab
	}
	b4 = 0
	e = c5
	f = b4
	g = b4
	h = 1
	i = b4
	j = b4
a:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cY == 0 {
		N = e
		O = f
		P = g
		Z = h
		Q = i
		aa = j
		goto i
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < sJ {
		N = e
		O = f
		P = g
		Z = h
		Q = i
		aa = j
		goto i
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = sK
	if sK != 0 {
		N = e
		O = f
		P = g
		Z = h
		Q = i
		aa = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	N = e
	O = f
	P = g
	Z = h
	Q = i
	aa = j
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cZ == 0 {
		goto A
	}
	sL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < sL {
		goto A
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = sM
	if sM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
A:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c0 == 0 {
		goto B
	}
	sN = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < sN {
		goto B
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = sO
	if sO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
B:
	if N == 0 {
		goto C
	}
	sP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < sP {
		goto C
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = sQ
	if sQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	if O == 0 {
		goto D
	}
	sR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < sR {
		goto D
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = sS
	if sS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	if Q == 0 {
		goto E
	}
	sT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < sT {
		goto E
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = sU
	if sU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	if P == 0 {
		goto F
	}
	sV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < sV {
		goto F
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = sW
	if sW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	Fy = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[40])))
	if sX == 0 {
		goto ca
	}
	Fz = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[41])))
	if aa^1|base.B2i32(FA == 0) != 0 {
		c1 = sX
		goto cb
	}
	hy = m.G1
	Fn5784(m, hy+14077, Z, hy+1243)
	a = m.M
	sY = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[40])))
	if sY == 0 {
		goto k
	}
	c1 = sY
cb:
	FB = m.G1
	*(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[40]))) = 0
	sZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < sZ {
		goto k
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = s0
	if s0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
k:
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[40])))
	if FH != 0 {
		goto cc
	}
	s1 = -1
cd:
	hz = s1
	goto aa
j:
	cX = 0
	e = ax
	f = cX
	g = cX
	h = ay
	i = cX
	j = cX
	goto a
z:
	ax = 0
	ay = aT
	goto j
ab:
	c6 = 0
	td = m.G1
	hL = m.Env.PyTuple_New(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[44]))) = hL
	if hL == c6 {
		ax = c6
		ay = aT
		goto j
	}
	c7 = 0
	hM = m.G1
	hN = m.Env.PyBytes_FromStringAndSize(m, hM+100125, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[45]))) = hN
	if hN == c7 {
		ax = c7
		ay = aT
		goto j
	}
	c8 = 0
	hO = m.G1
	hP = m.Env.PyUnicode_FromStringAndSize(m, hO+100125, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[46]))) = hP
	if hP == c8 {
		ax = c8
		ay = aT
		goto j
	}
	c9 = 0
	I = m.Env.PyBytes_FromStringAndSize(m, c9, int32(3878))
	a = m.M
	if I == c9 {
		ax = c9
		ay = aT
		goto j
	}
	bb = I + 16
	hQ = 0
	hR = hQ
	da = hQ
ce:
	te = m.G1
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(te+418512+da))))
	aU = hR
	b5 = tf | 65280
	az = da + 1
cf:
	if b5&1 == 0 {
		goto cg
	}
	tg = m.G1
	th = int32(*(*uint8)(unsafe.Add(a, uint32(tg+418512+az))))
	*(*uint8)(unsafe.Add(a, uint32(bb+aU))) = uint8(th)
	hS = 1
	b7 = aU + hS
	b8 = az + hS
ch:
	if 3878 <= uint32(b7) {
		goto ci
	}
	if b5&512 == 0 {
		hR = b7
		da = b8
		goto ce
	}
	aU = b7
	b5 = int32(uint32(b5) >> 1)
	az = b8
	goto cf
ci:
	if b8 != 2482 {
		goto cj
	}
	df = 0
	dg = df
	b9 = df
	dh = df
ck:
	tl = m.G1
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(tl+417632+b9))))
	hW = tm & 127
	hX = 0
	ca = m.Env.PyUnicode_DecodeUTF8(m, bb+dg, hW, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	if ca == hX {
		cb = ca
		goto ac
	}
	if uint32(dh) < 27 {
		cb = ca
		goto ac
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	tn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cb = tn
ac:
	if cb != 0 {
		goto cl
	}
	hY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hY {
		goto w
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hZ
	if hZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	ax = 0
	ay = 1
	goto j
cg:
	hT = az + 2
	ti = m.G1
	hU = ti + 418512 + az
	hV = int32(*(*int8)(unsafe.Add(a, uint32(hU))))
	db = hV & 255
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(hU+1))))
	if hV <= -1 {
		goto cm
	}
	dc = hT
	dd = db
	b6 = bc
ad:
	de = b6 + 3
	if de == 0 {
		goto cn
	}
	base.MemoryCopy(m, bb+aU, bb+(aU-(dd+b6))+-3, de)
cn:
	b7 = de + aU
	b8 = dc
	goto ch
cm:
	if !(base.I32_extend8_s(bc) < 0) {
		dc = hT
		dd = bc<<2&384 + db
		b6 = bc & 31
		goto ad
	}
	tj = m.G1
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(tj+418512+az+2))))
	dc = az + 3
	dd = bc<<7&16256 + db
	b6 = tk
	goto ad
x:
	cW = 0
	e = cW
	f = cU
	g = cW
	h = cV
	i = cW
	j = cW
	goto a
ae:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	ax = 0
	ay = sI
	goto j
cj:
	Fv = m.G1
	Fw = m.G6
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)))
	m.Env.PyErr_SetString(m, Fx, Fv+64376)
	a = m.M
	hx = 1
	sG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < sG {
		cU = 0
		cV = hx
		goto x
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = sH
	if sH != 0 {
		cU = 0
		cV = hx
		goto x
	}
	sI = hx
	goto ae
co:
	di = h0
	cc = -88
cp:
	h2 = m.G1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2+418416+cc+88))))
	h4 = m.Env.PyBytes_FromStringAndSize(m, bb+di, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h2+886932+cc+1060))) = h4
	if h4 != 0 {
		goto cq
	}
	dj = 1
	h5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h5 {
		cU = 0
		cV = dj
		goto x
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h6
	if h6 != 0 {
		cU = 0
		cV = dj
		goto x
	}
	sI = dj
	goto ae
cl:
	to = m.G1
	*(*int32)(unsafe.Add(a, uint32(to+886932+b9+196))) = cb
	h0 = dg + hW
	h1 = dh + 1
	if h1 != 194 {
		dg = h0
		b9 = b9 + 4
		dh = h1
		goto ck
	}
	goto co
cr:
	h8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h8 {
		goto af
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h9
	if h9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	dk = 196
cs:
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp+886932+dk)))
	tr = m.Env.PyObject_Hash(m, tq)
	a = m.M
	if tr == -1 {
		goto w
	}
	ia = dk + 4
	if ia != 1060 {
		dk = ia
		goto cs
	}
	ib = m.G1
	bd = 0
	dl = ib + 887992
	dm = ib + 420988
ct:
	if 6 < uint32(bd) {
		goto cu
	}
	ts = m.G1
	tt = int32(*(*int8)(unsafe.Add(a, uint32(ts+420995+bd))))
	dn = tt
ag:
	ic = m.Env.PyLong_FromLong(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl))) = ic
	if ic == 0 {
		goto w
	}
	id = bd + 1
	if id != 10 {
		bd = id
		dl = dl + 4
		dm = dm + 2
		goto ct
	}
	ie = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ie == 0 {
		goto y
	}
	tv = m.G1
	be = m.Env.PyUnicode_FromStringAndSize(m, tv+90092, int32(9))
	a = m.M
	if be == 0 {
		goto y
	}
	bf = m.Env.PyObject_GetItem(m, ie, be)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ig {
		goto ah
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ih
	if ih != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ah:
	if bf == 0 {
		goto y
	}
	ii = m.Env.PyObject_IsTrue(m, bf)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ij {
		goto ai
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ik
	if ik != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ai:
	if ii == -1 {
		goto y
	}
	tw = m.G1
	*(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[47]))) = ii
cv:
	im = 0
	tz = m.Env.PyErr_Occurred(m)
	a = m.M
	if tz != 0 {
		Y = im
		goto h
	}
	tA = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = tA
	in = 1
	bg = m.Env.PyTuple_Pack(m, in, b)
	a = m.M
	if bg == 0 {
		goto cw
	}
	io = m.G1
	ip = Fn5772(m, 0, io+736720, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[48]))) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iq {
		do = ip
		goto cx
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ir
	if ir != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cy:
	tB = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[48])))
	do = tC
cx:
	if do != 0 {
		is = do
		goto cz
	}
cw:
	tD = m.Env.PyErr_Occurred(m)
	a = m.M
	if tD != 0 {
		aR = im
		aS = in
		goto n
	}
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[48])))
	is = tF
cz:
	dp = 0
	it = m.G1
	iu = Fn5772(m, is, it+736808, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[49]))) = iu
	if iu == dp {
		goto cA
	}
	iv = m.G1
	iw = 0
	ix = Fn5772(m, iw, iv+736828, iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[50]))) = ix
	if ix != 0 {
		goto cB
	}
cA:
	tG = m.Env.PyErr_Occurred(m)
	a = m.M
	if tG != 0 {
		Y = dp
		goto h
	}
cB:
	dq = 0
	tH = m.Env.PyErr_Occurred(m)
	a = m.M
	if tH != 0 {
		Y = dq
		goto h
	}
	tI = m.Env.PyErr_Occurred(m)
	a = m.M
	if tI != 0 {
		Y = dq
		goto h
	}
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[51])))
	if tK == 0 {
		goto aj
	}
	iy = 0
	dr = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[40])))
	tM = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[52])))
	tN = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[53])))
	tO = m.Env.PyObject_SetAttr(m, tL, tM, tN)
	a = m.M
	if iy <= tO {
		goto aj
	}
	hu = 0
	hv = iy
	hw = 1
ak:
	sC = hu
	sD = hv
	sE = hw
	sF = 0
cC:
	e = sC
	f = sD
	g = 0
	h = sE
	i = sF
	j = 1
	goto a
cq:
	h7 = cc + 4
	if h7 != 0 {
		di = di + h3
		cc = h7
		goto cp
	}
	goto cr
cu:
	if bd == 9 {
		dn = 1048576
		goto ag
	}
	tu = int32(*(*int16)(unsafe.Add(a, uint32(dm))))
	dn = tu
	goto ag
n:
	hu = aR
	hv = 0
	hw = aS
	goto ak
y:
	il = 1
	tx = m.G1
	*(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[47]))) = il
	ty = m.Env.PyErr_Occurred(m)
	a = m.M
	if ty == 0 {
		goto cv
	}
	aR = 0
	aS = il
	goto n
h:
	aR = Y
	aS = 1
	goto n
aj:
	ds = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ds == 0 {
		Y = dq
		goto h
	}
	tP = m.G1
	tQ = m.Env.PyDict_GetItemString(m, ds, tP+14082)
	a = m.M
	if tQ != 0 {
		goto cD
	}
	iz = 0
	iA = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[40])))
	tS = m.Env.PyDict_SetItemString(m, ds, iA+14082, tR)
	a = m.M
	if tS < iz {
		Y = iz
		goto h
	}
cD:
	ab = m.G1
	dt = m.G11
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[54]))) = dt
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[55]))) = dt
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[56]))) = dt
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[57]))) = ab + 887888
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[58]))) = ab + 887776
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[59]))) = ab + 887652
	iB = 0
	tT = Fn5773(m)
	a = m.M
	if tT < iB {
		Y = iB
		goto h
	}
	iC = 0
	tU = Fn5774(m)
	a = m.M
	if tU < iC {
		Y = iC
		goto h
	}
	iD = 0
	tV = Fn5775(m)
	a = m.M
	if tV < iD {
		Y = iD
		goto h
	}
	iE = 0
	tW = Fn5776(m)
	a = m.M
	if tW < iE {
		Y = iE
		goto h
	}
	iF = 0
	du = 1
	tX = Fn5777(m)
	a = m.M
	if !(iF <= tX) {
		dv = 0
		e = iF
		f = dv
		g = dv
		h = 1
		i = dv
		j = du
		goto a
	}
	cd = 0
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[60])))
	ce = Fn5778(m, tZ, cd, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ce
	iG = 3
	if ce == cd {
		r = cd
		s = iG
		t = du
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ce
	bh = 0
	iH = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[41])))
	t1 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[60])))
	t2 = m.Env.PyDict_SetItem(m, t0, t1, ce)
	a = m.M
	if t2 < bh {
		e = bh
		f = bh
		g = bh
		h = iG
		i = bh
		j = du
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iI = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iI {
		goto al
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = iJ
	if iJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
al:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
	iK = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t3
	ac = 1
	t4 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[62])))
	cg = Fn5778(m, t4, b+80, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cg
	dx = 4
	if cg == cf {
		J = cf
		K = dx
		L = ac
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	t5 = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[61])))
	dy = Fn5779(m, cg, iL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	if dy == 0 {
		r = cf
		s = dx
		t = ac
		goto b
	}
	iM = 0
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[41])))
	t8 = m.Env.PyDict_SetItem(m, t7, iL, dy)
	a = m.M
	if t8 < iM {
		r = iM
		s = dx
		t = ac
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iN = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < iN {
		goto am
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = iO
	if iO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
am:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iP = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < iP {
		goto an
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = iQ
	if iQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
an:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iR
	dC = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t9
	ua = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ua
	ub = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[65])))
	ch = Fn5778(m, ub, b+80, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	bi = 5
	if ch == iR {
		J = dA
		K = bi
		L = ac
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[64])))
	iU = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[63])))
	dD = Fn5779(m, ch, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	if dD == 0 {
		r = dA
		s = bi
		t = ac
		goto b
	}
	iV = 0
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[41])))
	ue = m.Env.PyDict_SetItem(m, ud, iU, dD)
	a = m.M
	if ue < iV {
		r = iV
		s = bi
		t = ac
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iW = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < iW {
		goto ao
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = iX
	if iX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ao:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	uf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dG = Fn5779(m, uf, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dG
	if dG == dF {
		r = dF
		s = bi
		t = ac
		goto b
	}
	bj = 0
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[41])))
	ui = m.Env.PyDict_SetItem(m, uh, iT, dG)
	a = m.M
	if ui < bj {
		e = bj
		f = bj
		g = bj
		h = bi
		i = bj
		j = ac
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iY = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iY {
		goto ap
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = iZ
	if iZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
ap:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < i0 {
		goto aq
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = i1
	if i1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aq:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i2
	i3 = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uj
	ci = 1
	uk = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[67])))
	cj = Fn5778(m, uk, b+80, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cj
	dK = 6
	if cj == i2 {
		J = dI
		K = dK
		L = ci
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cj
	ul = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[66])))
	dL = Fn5779(m, cj, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	if dL == 0 {
		r = dI
		s = dK
		t = ci
		goto b
	}
	bk = 0
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[41])))
	uo = m.Env.PyDict_SetItem(m, un, i4, dL)
	a = m.M
	if uo < bk {
		e = bk
		f = bk
		g = bk
		h = dK
		i = bk
		j = ci
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < i5 {
		goto ar
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = i6
	if i6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
ar:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i7 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < i7 {
		goto as
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = i8
	if i8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
as:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i9
	ja = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = up
	ck = 1
	uq = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[69])))
	cl = Fn5778(m, uq, b+80, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	dP = 7
	if cl == i9 {
		J = dN
		K = dP
		L = ck
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	ur = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[68])))
	dQ = Fn5779(m, cl, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dQ
	if dQ == 0 {
		r = dN
		s = dP
		t = ck
		goto b
	}
	bl = 0
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[41])))
	uu = m.Env.PyDict_SetItem(m, ut, jb, dQ)
	a = m.M
	if uu < bl {
		e = bl
		f = bl
		g = bl
		h = dP
		i = bl
		j = ck
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jc = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jc {
		goto at
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = jd
	if jd != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
at:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	je = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < je {
		goto au
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = jf
	if jf != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
au:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jg
	jh = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uv
	cm = 1
	uw = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[71])))
	cn = Fn5778(m, uw, b+80, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	dU = 8
	if cn == jg {
		J = dS
		K = dU
		L = cm
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	ux = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[70])))
	dV = Fn5779(m, cn, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	if dV == 0 {
		r = dS
		s = dU
		t = cm
		goto b
	}
	bm = 0
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[41])))
	uA = m.Env.PyDict_SetItem(m, uz, ji, dV)
	a = m.M
	if uA < bm {
		e = bm
		f = bm
		g = bm
		h = dU
		i = bm
		j = cm
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jj = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < jj {
		goto av
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = jk
	if jk != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
av:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jl = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < jl {
		goto aw
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = jm
	if jm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aw:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jn
	jo = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uB
	R = 1
	uC = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[73])))
	co = Fn5778(m, uC, b+80, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = co
	dZ = 9
	if co == jn {
		J = dX
		K = dZ
		L = R
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = co
	uD = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[72])))
	d0 = Fn5779(m, co, jp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	if d0 == 0 {
		r = dX
		s = dZ
		t = R
		goto b
	}
	jq = 0
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[41])))
	uG = m.Env.PyDict_SetItem(m, uF, jp, d0)
	a = m.M
	if uG < jq {
		r = jq
		s = dZ
		t = R
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jr = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jr {
		goto ax
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = js
	if js != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
ax:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jt = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < jt {
		goto ay
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = ju
	if ju != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
ay:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jv
	cp = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uH
	uI = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uI
	uJ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = uJ
	uK = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[77])))
	cq = Fn5778(m, uK, b+80, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	aA = 11
	if cq == jv {
		J = d2
		K = aA
		L = R
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	d4 = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[75])))
	jx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[76])))
	jy = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[74])))
	d5 = Fn5779(m, cq, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	if d5 == 0 {
		r = d2
		s = aA
		t = R
		goto b
	}
	jz = 0
	uL = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[41])))
	uN = m.Env.PyDict_SetItem(m, uM, jy, d5)
	a = m.M
	if uN < jz {
		r = jz
		s = aA
		t = R
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jA = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < jA {
		goto az
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = jB
	if jB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
az:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d7
	uO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d8 = Fn5779(m, uO, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8
	if d8 == d7 {
		r = d7
		s = aA
		t = R
		goto b
	}
	jC = 0
	uP = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[41])))
	uR = m.Env.PyDict_SetItem(m, uQ, jw, d8)
	a = m.M
	if uR < jC {
		r = jC
		s = aA
		t = R
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jD = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < jD {
		goto aA
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = jE
	if jE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
aA:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ea
	uS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eb = Fn5779(m, uS, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eb
	if eb == ea {
		r = ea
		s = aA
		t = R
		goto b
	}
	bn = 0
	uT = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[41])))
	uV = m.Env.PyDict_SetItem(m, uU, jx, eb)
	a = m.M
	if uV < bn {
		e = bn
		f = bn
		g = bn
		h = aA
		i = bn
		j = R
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jF = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jF {
		goto aB
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = jG
	if jG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aB:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jH = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < jH {
		goto aC
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = jI
	if jI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aC:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jJ
	jK = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uW
	cr = 1
	uX = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[79])))
	cs = Fn5778(m, uX, b+80, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	ef = 12
	if cs == jJ {
		J = ed
		K = ef
		L = cr
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	uY = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[78])))
	eg = Fn5779(m, cs, jL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	if eg == 0 {
		r = ed
		s = ef
		t = cr
		goto b
	}
	bo = 0
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[41])))
	u1 = m.Env.PyDict_SetItem(m, u0, jL, eg)
	a = m.M
	if u1 < bo {
		e = bo
		f = bo
		g = bo
		h = ef
		i = bo
		j = cr
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jM = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jM {
		goto aD
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = jN
	if jN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
aD:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jO
	ei = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jP = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < jP {
		goto aE
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = jQ
	if jQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[60])))
	bp = Fn5780(m, u3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	if bp != 0 {
		goto cE
	}
	aP = jO
	aQ = 14
q:
	hp = aP
	hq = aQ
	hr = 1
aF:
	hs = 0
	N = hs
	O = hs
	P = hp
	Z = hq
	Q = hs
	aa = hr
	goto i
b:
	ht = 0
	e = ht
	f = r
	g = ht
	h = s
	i = ht
	j = t
	goto a
c:
	sB = 0
	e = n
	f = o
	g = sB
	h = p
	i = sB
	j = q
	goto a
aG:
	sA = 0
	n = sA
	o = sA
	p = sy
	q = sz
	goto c
aH:
	ho = 0
	e = ho
	f = ho
	g = sv
	h = sw
	i = ho
	j = sx
	goto a
aI:
	aR = su
	aS = 21
	goto n
G:
	n = hn
	o = 0
	p = 22
	q = 1
	goto c
aJ:
	aP = st
	aQ = 22
	goto q
aK:
	ss = 0
	e = so
	f = ss
	g = ss
	h = sp
	i = sq
	j = sr
	goto a
H:
	e = hj
	f = hk
	g = 0
	h = 52
	i = hl
	j = hm
	goto a
l:
	sn = 0
	hj = sn
	hk = av
	hl = sn
	hm = aw
	goto H
g:
	n = 0
	o = J
	p = K
	q = L
	goto c
cE:
	u4 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[80])))
	u5 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(u5)+72))
	if jS == 0 {
		goto cF
	}
	u6 = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, bp, jR)
	a = m.M
	ej = u6
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	aq = 1
	jT = 14
	if ej == 0 {
		sy = jT
		sz = aq
		goto aG
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jU = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jU {
		goto aL
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = jV
	if jV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
aL:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = el
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	va = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[81])))
	vb = m.Env.PyObject_RichCompare(m, u9, va, int32(5))
	a = m.M
	jW = Fn5781(m, vb)
	a = m.M
	if jW < el {
		r = el
		s = jT
		t = aq
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jX = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jX {
		goto aM
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jY
	if jY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
aM:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ct
	if jW == ct {
		goto cH
	}
	jZ = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vc
	vd = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[83])))
	cu = Fn5778(m, vd, b+80, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cu
	if cu != 0 {
		goto cI
	}
	aR = ct
	aS = 15
	goto n
cF:
	u7 = m.Env.PyObject_GetAttr(m, bp, jR)
	a = m.M
	ej = u7
	goto cG
r:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	vo = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[70])))
	ar = Fn5780(m, vp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	ke = 19
	if ar == et {
		r = et
		s = ke
		t = aq
		goto b
	}
	vq = m.G9
	if ar == vq {
		goto aN
	}
	vr = m.G10
	if ar == vr {
		goto aN
	}
	vs = m.G5
	if ar != vs {
		goto cJ
	}
aN:
	vt = m.G9
	cw = ar
	kh = base.B2i32(ar != vt)
cK:
	ki = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ki {
		goto aO
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kj
	if kj != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aO:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eu
	if kh != 0 {
		goto cL
	}
	vv = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[84])))
	ev = 0
	cx = Fn5778(m, vw, ev, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cx
	kk = 20
	if cx == ev {
		J = eu
		K = kk
		L = aq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	kl = 0
	km = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[41])))
	vy = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[85])))
	vz = m.Env.PyDict_SetItem(m, vx, vy, cx)
	a = m.M
	if vz < kl {
		sv = kl
		sw = kk
		sx = aq
		goto aH
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kn = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < kn {
		goto aP
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ko
	if ko != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aP:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ex
	kp = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vA
	vB = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[87])))
	cy = Fn5778(m, vB, b+80, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cy
	if cy == ex {
		su = ex
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	vC = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[86])))
	ey = Fn5779(m, cy, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ey
	if ey != 0 {
		goto cM
	}
	aP = 0
	aQ = 21
	goto q
aQ:
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
	goto r
cH:
	j6 = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vi
	vj = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[88])))
	cv = Fn5778(m, vj, b+80, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	if cv != 0 {
		goto cN
	}
	aR = ct
	aS = 17
	goto n
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	ve = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[82])))
	en = Fn5779(m, cu, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = en
	if en == 0 {
		aP = 0
		aQ = 15
		goto q
	}
	j1 = 0
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[41])))
	vh = m.Env.PyDict_SetItem(m, vg, j0, en)
	a = m.M
	if !(j1 <= vh) {
		n = j1
		o = 0
		p = 15
		q = 1
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j2 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < j2 {
		goto aR
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = j3
	if j3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j4 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < j4 {
		goto r
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = j5
	if j5 == 0 {
		kd = ep
		goto aQ
	}
	goto r
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	vk = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[82])))
	eq = Fn5779(m, cv, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eq
	if eq == 0 {
		aP = 0
		aQ = 17
		goto q
	}
	j8 = 0
	vl = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[41])))
	vn = m.Env.PyDict_SetItem(m, vm, j7, eq)
	a = m.M
	if !(j8 <= vn) {
		n = j8
		o = 0
		p = 17
		q = 1
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j9 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < j9 {
		goto aS
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = ka
	if ka != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kb = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < kb {
		goto r
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = kc
	if kc != 0 {
		goto r
	}
	kd = es
	goto aQ
cJ:
	kf = 0
	kg = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	if kg < kf {
		r = kf
		s = ke
		t = aq
		goto b
	}
	vu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cw = vu
	kh = base.B2i32(kg == 0)
	goto cK
I:
	w9 = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[66])))
	e8 = Fn5780(m, xa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e8
	if e8 != 0 {
		goto cO
	}
	n = 0
	o = eu
	p = 43
	q = aq
	goto c
cL:
	bq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5782(m, bq, b+76, b+64, b+60)
	a = m.M
	br = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5782(m, br, b+56, b+52, b+48)
	a = m.M
	kL = 26
	cB = 0
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[84])))
	eL = Fn5778(m, vW, cB, cB)
	a = m.M
	if eL == cB {
		ad = kL
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eL
	kM = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[41])))
	vY = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[85])))
	vZ = m.Env.PyDict_SetItem(m, vX, vY, eL)
	a = m.M
	if vZ < 0 {
		ad = kL
		goto m
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kN = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kN {
		goto aT
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = kO
	if kO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
aT:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kP
	kQ = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v0
	eN = 27
	v1 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[87])))
	eO = Fn5778(m, v1, b+80, 1)
	a = m.M
	if eO == kP {
		ad = eN
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	v2 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[86])))
	eP = Fn5779(m, eO, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eP
	if eP == 0 {
		ad = eN
		goto m
	}
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[41])))
	v5 = m.Env.PyDict_SetItem(m, v4, kR, eP)
	a = m.M
	if v5 < 0 {
		ad = eN
		goto m
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kS = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < kS {
		goto aU
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = kT
	if kT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kU = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < kU {
		goto aV
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = kV
	if kV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
aV:
	kW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kW
	kX = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v6
	eS = 28
	v7 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[90])))
	eT = Fn5778(m, v7, b+80, 1)
	a = m.M
	if eT == kW {
		ad = eS
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eT
	v8 = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[89])))
	eU = Fn5779(m, eT, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eU
	if eU == 0 {
		ad = eS
		goto m
	}
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[41])))
	wb = m.Env.PyDict_SetItem(m, wa, kY, eU)
	a = m.M
	if wb < 0 {
		ad = eS
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kZ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < kZ {
		goto aW
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = k0
	if k0 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k1 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < k1 {
		goto aX
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = k2
	if k2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
aX:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	wc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5770(m, wc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	wd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5770(m, wd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cC
	we = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5770(m, we)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cC
cP:
	wG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5770(m, wG)
	a = m.M
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e3
	wH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn5770(m, wH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e3
	wI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5770(m, wI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e3
	goto I
cM:
	kr = 0
	vD = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[41])))
	vF = m.Env.PyDict_SetItem(m, vE, kq, ey)
	a = m.M
	if vF < kr {
		su = kr
		goto aI
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ks = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ks {
		goto aY
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = kt
	if kt != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aY:
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ku
	eA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kv = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < kv {
		goto aZ
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = kw
	if kw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cz = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vG
	vH = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = vH
	vI = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vI
	vJ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[90])))
	cA = Fn5778(m, vJ, b+80, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	if cA == 0 {
		aR = ku
		aS = 22
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	eB = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[92])))
	ky = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[89])))
	kz = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[91])))
	eC = Fn5779(m, cA, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eC
	if eC == 0 {
		aP = 0
		aQ = 22
		goto q
	}
	kA = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[41])))
	vM = m.Env.PyDict_SetItem(m, vL, kz, eC)
	a = m.M
	if vM < kA {
		hn = kA
		goto G
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kB = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kB {
		goto a0
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kC
	if kC != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
a0:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eE
	vN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eF = Fn5779(m, vN, kx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eF
	if eF == eE {
		st = eE
		goto aJ
	}
	kD = 0
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[41])))
	vQ = m.Env.PyDict_SetItem(m, vP, kx, eF)
	a = m.M
	if vQ < kD {
		hn = kD
		goto G
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kE = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kE {
		goto a1
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = kF
	if kF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
a1:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eH
	vR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eI = Fn5779(m, vR, ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eI
	if eI == eH {
		st = eH
		goto aJ
	}
	kG = 0
	vS = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[41])))
	vU = m.Env.PyDict_SetItem(m, vT, ky, eI)
	a = m.M
	if vU < kG {
		hn = kG
		goto G
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kH = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kH {
		goto a2
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kI
	if kI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kJ = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kJ {
		goto a3
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kK
	if kK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto I
o:
	wJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5786(m, br, wJ, wK, wL)
	a = m.M
	wM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5770(m, wM)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	Fn5770(m, aD)
	a = m.M
	Fn5770(m, aE)
	a = m.M
	wN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5770(m, wN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	wO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5770(m, wO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	wP = m.G75
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	wR = Fn5783(m, bq, wQ)
	a = m.M
	if wR == bs {
		e6 = as
		goto a4
	}
	cE = m.G1
	Fn5784(m, cE+14082, as, cE+1243)
	a = m.M
	Fn5785(m, bq, b+44, b+72, b+68)
	a = m.M
	wS = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[41])))
	wT = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[85])))
	wU = m.G5
	wV = m.Env.PyDict_SetItem(m, wS, wT, wU)
	a = m.M
	if 0 <= wV {
		goto cQ
	}
	e6 = 34
a4:
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	w2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5786(m, bq, w0, w1, w2)
	a = m.M
	n = bs
	o = 0
	p = e6
	q = aq
	goto c
J:
	aD = 0
	as = e4
	aE = e5
	goto o
m:
	wf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5770(m, wf)
	a = m.M
	k3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k3
	wg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5770(m, wg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k3
	wh = m.G75
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	wj = Fn5783(m, br, wi)
	a = m.M
	if wj == 0 {
		aD = cB
		as = ad
		aE = 0
		goto o
	}
	eX = m.G1
	Fn5784(m, eX+14082, ad, eX+1243)
	a = m.M
	Fn5785(m, br, b+68, b+72, b+44)
	a = m.M
	k4 = 30
	cD = 0
	wk = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[85])))
	aV = Fn5778(m, wk, cD, cD)
	a = m.M
	if aV == cD {
		e4 = k4
		e5 = cD
		goto J
	}
	k5 = 0
	k6 = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[41])))
	wm = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[85])))
	wn = m.Env.PyDict_SetItem(m, wl, wm, aV)
	a = m.M
	if wn < k5 {
		aD = aV
		as = k4
		aE = k5
		goto o
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < k7 {
		goto a5
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = k8
	if k8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a5:
	k9 = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = wo
	eY = 31
	eZ = 0
	wp = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[93])))
	aB = Fn5778(m, wp, b+80, 1)
	a = m.M
	if aB == eZ {
		e4 = eY
		e5 = eZ
		goto J
	}
	wq = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[86])))
	aW = Fn5779(m, aB, la)
	a = m.M
	if aW == 0 {
		aD = aB
		as = eY
		aE = eZ
		goto o
	}
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[41])))
	wt = m.Env.PyDict_SetItem(m, ws, la, aW)
	a = m.M
	if !(0 <= wt) {
		aD = aB
		as = eY
		aE = aW
		goto o
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lb {
		goto a6
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lc
	if lc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a6:
	ld = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ld {
		goto a7
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = le
	if le != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a7:
	lf = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = wu
	e0 = 32
	e1 = 0
	wv = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[94])))
	aC = Fn5778(m, wv, b+80, 1)
	a = m.M
	if aC == e1 {
		e4 = e0
		e5 = e1
		goto J
	}
	ww = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[89])))
	aX = Fn5779(m, aC, lg)
	a = m.M
	if aX == 0 {
		aD = aC
		as = e0
		aE = e1
		goto o
	}
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[41])))
	wz = m.Env.PyDict_SetItem(m, wy, lg, aX)
	a = m.M
	if !(0 <= wz) {
		aD = aC
		as = e0
		aE = aX
		goto o
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < lh {
		goto a8
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = li
	if li != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a8:
	lj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lj {
		goto a9
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lk
	if lk != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a9:
	wA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5770(m, wA)
	a = m.M
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e2
	wB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5770(m, wB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e2
	wC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5770(m, wC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e2
	wD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5786(m, br, wD, wE, wF)
	a = m.M
	goto cP
cR:
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5770(m, w3)
	a = m.M
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e7
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5770(m, w4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e7
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5770(m, w5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e7
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5786(m, bq, w6, w7, w8)
	a = m.M
	goto I
cQ:
	ll = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[41])))
	wX = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[89])))
	wY = m.G5
	wZ = m.Env.PyDict_SetItem(m, wW, wX, wY)
	a = m.M
	if 0 <= wZ {
		goto cR
	}
	e6 = 35
	goto a4
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	lm = 1
	ln = m.Env.PyTuple_FromArray(m, b+80, lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ln
	if ln == 0 {
		hp = 0
		hq = 43
		hr = lm
		goto aF
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lo = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < lo {
		goto ba
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = lp
	if lp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
ba:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	lq = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < lq {
		lr = cF
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = lq + 1
	xb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lr = xb
cS:
	ls = Fn5787(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ls
	ae = 1
	cG = 43
	if ls == 0 {
		sy = cG
		sz = ae
		goto aG
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lt = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lt {
		goto bb
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = lu
	if lu != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bb:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cH
	xc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fb = Fn5788(m, xc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fb
	if fb == cH {
		J = cH
		K = cG
		L = ae
		goto g
	}
	lv = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[95])))
	xe = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[96])))
	k = Fn5789(m, fb, xd, lw, lw, xe)
	a = m.M
	if k == 0 {
		r = cH
		s = cG
		t = ae
		goto b
	}
	xf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if xf == fc {
		cI = fc
		goto cT
	}
	lx = 0
	xg = m.G1
	xh = m.Env.PyDict_SetItemString(m, k, xg+80962, fc)
	a = m.M
	if xh < lx {
		n = k
		o = lx
		p = cG
		q = ae
		goto c
	}
	xi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cI = xi
cT:
	ly = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ly {
		goto bc
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lz
	if lz != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	xj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xk = m.G11
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[97])))
	lC = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[98])))
	if xj != xk {
		goto cU
	}
	xl = m.Env.PyDict_SetItem(m, k, lC, lB)
	a = m.M
	lD = xl
cV:
	lE = 0
	if lE <= lD {
		goto cW
	}
	n = k
	o = lE
	p = 44
	q = ae
	goto c
cU:
	xm = m.Env.PyObject_SetItem(m, k, lC, lB)
	a = m.M
	lD = xm
	goto cV
cW:
	xn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xo = m.G11
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[99])))
	lH = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[100])))
	if xn != xo {
		goto cX
	}
	xp = m.Env.PyDict_SetItem(m, k, lH, lG)
	a = m.M
	lI = xp
cY:
	lJ = 0
	if lJ <= lI {
		goto cZ
	}
	n = k
	o = lJ
	p = 45
	q = ae
	goto c
cX:
	xq = m.Env.PyObject_SetItem(m, k, lH, lG)
	a = m.M
	lI = xq
	goto cY
cZ:
	xr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xs = m.G11
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[101])))
	lM = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[102])))
	if xr != xs {
		goto c0
	}
	xt = m.Env.PyDict_SetItem(m, k, lM, lL)
	a = m.M
	lN = xt
c1:
	lO = 0
	if lO <= lN {
		goto c2
	}
	n = k
	o = lO
	p = 46
	q = ae
	goto c
c0:
	xu = m.Env.PyObject_SetItem(m, k, lM, lL)
	a = m.M
	lN = xu
	goto c1
c2:
	xv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xw = m.G11
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[103])))
	lR = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[104])))
	if xv != xw {
		goto c3
	}
	xx = m.Env.PyDict_SetItem(m, k, lR, lQ)
	a = m.M
	lS = xx
c4:
	lT = 0
	if lT <= lS {
		goto c5
	}
	n = k
	o = lT
	p = 47
	q = ae
	goto c
c3:
	xy = m.Env.PyObject_SetItem(m, k, lR, lQ)
	a = m.M
	lS = xy
	goto c4
c5:
	xz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xA = m.G11
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[105])))
	lW = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[106])))
	if xz != xA {
		goto c6
	}
	xB = m.Env.PyDict_SetItem(m, k, lW, lV)
	a = m.M
	lX = xB
c7:
	lY = 0
	if lY <= lX {
		goto c8
	}
	n = k
	o = lY
	p = 48
	q = ae
	goto c
c6:
	xC = m.Env.PyObject_SetItem(m, k, lW, lV)
	a = m.M
	lX = xC
	goto c7
c8:
	xD = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xF = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[95])))
	xG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fd = Fn5790(m, xE, xF, xG, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fd
	if fd == 0 {
		fe = 0
		N = k
		O = fe
		P = fe
		Z = 43
		Q = fe
		aa = 1
		goto i
	}
	xH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fd)
	a = m.M
	D = 1
	cJ = 38
	ff = 0
	xI = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[82])))
	aF = Fn5780(m, xJ)
	a = m.M
	if aF == ff {
		n = k
		o = ff
		p = cJ
		q = D
		goto c
	}
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[78])))
	aY = Fn5780(m, xL)
	a = m.M
	if aY == 0 {
		e = k
		f = ff
		g = 0
		h = 40
		i = aF
		j = D
		goto a
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	fg = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xM
	xN = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = xN
	aG = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[108])))
	if aG == cK {
		e = k
		f = cK
		g = aY
		h = cJ
		i = aF
		j = D
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lZ {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = lZ + 1
c9:
	bt = m.Env.PyObject_Vectorcall(m, aF, b+80|4, int32(-2147483647), aG)
	a = m.M
	l1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < l1 {
		goto bd
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = l2
	if l2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bd:
	l3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < l3 {
		goto be
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = l4
	if l4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
be:
	l5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < l5 {
		goto bf
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = l6
	if l6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bf:
	l7 = 0
	if bt == 0 {
		e = k
		f = cK
		g = 0
		h = cJ
		i = l7
		j = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	xO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xO
	aZ = Fn5791(m, bt, b+84, -2147483647)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < l8 {
		goto bg
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = l9
	if l9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bg:
	if aZ == 0 {
		so = k
		sp = cJ
		sq = l7
		sr = D
		goto aK
	}
	ma = 0
	mb = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[41])))
	xQ = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[95])))
	xR = m.Env.PyDict_SetItem(m, xP, xQ, aZ)
	a = m.M
	if !(ma <= xR) {
		e = k
		f = aZ
		g = 0
		h = 43
		i = ma
		j = D
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mc {
		goto bh
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = md
	if md != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bh:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	me = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < me {
		goto bi
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = mf
	if mf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mg {
		goto bj
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = mh
	if mh != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bj:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mi = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < mi {
		goto bk
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = mj
	if mj != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
bk:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mk = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < mk {
		goto bl
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = ml
	if ml != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
bl:
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mm
	fl = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[44])))
	mn = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[109])))
	xT = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[96])))
	mo = Fn5789(m, mm, xS, mn, mn, xT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mo
	if mo == 0 {
		mp = 0
		hj = mp
		hk = fj
		hl = mp
		hm = D
		goto H
	}
	fm = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fm
	if fm == 0 {
		av = fj
		aw = D
		goto l
	}
	mq = 0
	mr = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[110])))
	xV = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[111])))
	xW = m.Env.PyDict_SetItem(m, fm, xU, xV)
	a = m.M
	if xW < mq {
		av = mq
		aw = D
		goto l
	}
	ms = m.G1
	mt = 0
	xX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xY = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[112])))
	xZ = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[113])))
	x0 = m.Env.PyDict_SetItem(m, xX, xY, xZ)
	a = m.M
	if x0 < mt {
		av = mt
		aw = D
		goto l
	}
	mu = m.G1
	mv = 0
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	x2 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[114])))
	x3 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[115])))
	x4 = m.Env.PyDict_SetItem(m, x1, x2, x3)
	a = m.M
	if x4 < mv {
		av = mv
		aw = D
		goto l
	}
	mw = m.G1
	mx = 0
	x5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	x6 = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[116])))
	x7 = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[117])))
	x8 = m.Env.PyDict_SetItem(m, x5, x6, x7)
	a = m.M
	if x8 < mx {
		av = mx
		aw = D
		goto l
	}
	my = m.G1
	mz = 0
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ya = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[118])))
	yb = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[119])))
	yc = m.Env.PyDict_SetItem(m, x9, ya, yb)
	a = m.M
	if yc < mz {
		av = mz
		aw = D
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yd = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	ye = m.G11
	yf = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[120])))
	mB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if yd != ye {
		goto da
	}
	yg = m.Env.PyDict_SetItem(m, fn, mA, mB)
	a = m.M
	mC = yg
db:
	mD = 0
	if mC < mD {
		av = mD
		aw = D
		goto l
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mE = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mE {
		goto bm
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mF
	if mF != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yi = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	yj = m.G11
	yk = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[110])))
	if yi != yj {
		goto dc
	}
	yl = m.G5
	ym = m.Env.PyDict_SetItem(m, fp, mG, yl)
	a = m.M
	mH = ym
dd:
	mI = 0
	if mI <= mH {
		goto de
	}
	n = mI
	o = 0
	p = 53
	q = D
	goto c
da:
	yh = m.Env.PyObject_SetItem(m, fn, mA, mB)
	a = m.M
	mC = yh
	goto db
dc:
	yn = m.G5
	yo = m.Env.PyObject_SetItem(m, fp, mG, yn)
	a = m.M
	mH = yo
	goto dd
de:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yp = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	yq = m.G11
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[121])))
	mL = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[112])))
	if yp != yq {
		goto df
	}
	yr = m.Env.PyDict_SetItem(m, fq, mL, mK)
	a = m.M
	mM = yr
dg:
	mN = 0
	if mN <= mM {
		goto dh
	}
	n = mN
	o = 0
	p = 54
	q = D
	goto c
df:
	ys = m.Env.PyObject_SetItem(m, fq, mL, mK)
	a = m.M
	mM = ys
	goto dg
dh:
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[64])))
	fr = Fn5780(m, yu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	if fr == 0 {
		aP = 0
		aQ = 55
		goto q
	}
	yv = m.G36
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yv
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fs
	yw = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[122])))
	if aH == fs {
		goto di
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mO {
		mP = fr
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = mO + 1
	yx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mP = yx
dj:
	yy = m.Env.PyObject_Vectorcall(m, mP, b+84, int32(-2147483648), aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yy
	mQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mQ {
		goto bn
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = mR
	if mR != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bn:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mS = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mS {
		goto bo
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = mT
	if mT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fu != 0 {
		goto dk
	}
di:
	n = fs
	o = 0
	p = 55
	q = 1
	goto c
dk:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yz = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	yA = m.G11
	yB = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[114])))
	if yz != yA {
		goto dl
	}
	yC = m.Env.PyDict_SetItem(m, fv, mU, fu)
	a = m.M
	mV = yC
dm:
	mW = 0
	aI = 1
	if mW <= mV {
		goto dn
	}
	n = mW
	o = 0
	p = 55
	q = aI
	goto c
dl:
	yD = m.Env.PyObject_SetItem(m, fv, mU, fu)
	a = m.M
	mV = yD
	goto dm
dn:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mX = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < mX {
		goto bp
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = mY
	if mY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yE = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	yF = m.G11
	yG = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[116])))
	if yE != yF {
		goto do
	}
	yH = m.G5
	yI = m.Env.PyDict_SetItem(m, fx, mZ, yH)
	a = m.M
	m0 = yI
dp:
	m1 = 0
	if m1 <= m0 {
		goto dq
	}
	n = m1
	o = 0
	p = 56
	q = aI
	goto c
do:
	yJ = m.G5
	yK = m.Env.PyObject_SetItem(m, fx, mZ, yJ)
	a = m.M
	m0 = yK
	goto dp
dq:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = 57
	yL = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[64])))
	a0 = Fn5780(m, yM)
	a = m.M
	if a0 == 0 {
		n = cL
		o = 0
		p = cM
		q = aI
		goto c
	}
	yN = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yN
	yO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = yO
	yP = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[122])))
	if aJ == 0 {
		n = cL
		o = a0
		p = cM
		q = aI
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < m2 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = m2 + 1
dr:
	yQ = m.Env.PyObject_Vectorcall(m, a0, b+84, int32(-2147483648), aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yQ
	yR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5770(m, yR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < m3 {
		goto bq
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = m4
	if m4 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bq:
	m5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < m5 {
		goto br
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = m6
	if m6 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
br:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fy == 0 {
		n = cL
		o = 0
		p = cM
		q = aI
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yS = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	yT = m.G11
	yU = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[118])))
	if yS != yT {
		goto ds
	}
	yV = m.Env.PyDict_SetItem(m, fz, m7, fy)
	a = m.M
	m8 = yV
dt:
	m9 = 0
	if m8 < m9 {
		r = m9
		s = cM
		t = aI
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	na = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < na {
		goto bs
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = nb
	if nb != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
bs:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fB
	nc = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[109])))
	yY = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[44])))
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y0 = m.G8
	fC = Fn5790(m, y0, yX, yY, yZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fC
	if fC == fB {
		av = fB
		aw = aI
		goto l
	}
	y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	y2 = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[63])))
	fD = Fn5780(m, y3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fD
	nd = 51
	ne = 1
	fE = 0
	if fD == fE {
		hp = fE
		hq = nd
		hr = ne
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y4
	a1 = Fn5791(m, fD, b+84, -2147483647)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nf = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < nf {
		goto bt
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = ng
	if ng != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bt:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	if a1 == bu {
		N = bu
		O = bu
		P = fE
		Z = nd
		Q = bu
		aa = ne
		goto i
	}
	nh = 0
	a2 = 1
	ni = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[41])))
	y6 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[109])))
	y7 = m.Env.PyDict_SetItem(m, y5, y6, a1)
	a = m.M
	if nh <= y7 {
		goto du
	}
	hj = 0
	hk = a1
	hl = nh
	hm = a2
	goto H
ds:
	yW = m.Env.PyObject_SetItem(m, fz, m7, fy)
	a = m.M
	m8 = yW
	goto dt
du:
	nj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < nj {
		goto bu
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nk
	if nk != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bu:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nl = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < nl {
		goto bv
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = nm
	if nm != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
bv:
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nn
	fH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	no = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < no {
		goto bw
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = np
	if np != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
bw:
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nq
	fI = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fI
	bv = 60
	if fI == nq {
		r = nn
		s = bv
		t = a2
		goto b
	}
	nr = 0
	ns = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[123])))
	y9 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[124])))
	za = m.Env.PyDict_SetItem(m, fI, y8, y9)
	a = m.M
	if za < nr {
		r = nr
		s = bv
		t = a2
		goto b
	}
	nt = m.G1
	nu = 0
	zb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zc = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[125])))
	zd = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[113])))
	ze = m.Env.PyDict_SetItem(m, zb, zc, zd)
	a = m.M
	if ze < nu {
		r = nu
		s = bv
		t = a2
		goto b
	}
	fJ = 0
	bw = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[126])))
	zg = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[96])))
	zh = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[41])))
	zi = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[127])))
	fK = Fn5792(m, bw+736432, fJ, zf, zg, zh, zi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fK
	if fK == fJ {
		r = fJ
		s = bv
		t = a2
		goto b
	}
	zj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	zk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(zk)+76)) = fL
	nv = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < nv {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = nv + 1
	fM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nw = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < nw {
		goto K
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = nx
	if nx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
K:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	ny = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[41])))
	zm = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[126])))
	zn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zo = m.Env.PyDict_SetItem(m, zl, zm, zn)
	a = m.M
	if zo < a3 {
		e = a3
		f = a3
		g = a3
		h = bv
		i = a3
		j = a2
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nz = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < nz {
		goto bx
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = nA
	if nA != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bx:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fO
	zp = m.G18
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = zq
	cN = 1
	a4 = m.Env.PyTuple_FromArray(m, b+80, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	fP = 67
	if a4 == 0 {
		so = 0
		sp = fP
		sq = fO
		sr = cN
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	nB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nB {
		nC = a4
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = nB + 1
	zr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nC = zr
dv:
	y = Fn5787(m, nC)
	a = m.M
	if y == 0 {
		fQ = 0
		e = fQ
		f = fQ
		g = fQ
		h = fP
		i = fO
		j = cN
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nD = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < nD {
		goto by
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = nE
	if nE != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
by:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fS
	fT = Fn5788(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fT
	if fT == fS {
		z = y
		A = fP
		B = fS
		C = cN
		goto e
	}
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[128])))
	zs = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[96])))
	fU = Fn5789(m, fT, y, nG, nG, zs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fU
	if fU != 0 {
		goto dw
	}
	a8 = y
	a9 = 0
	ba = 67
s:
	si = 0
	N = si
	O = a8
	P = a9
	Z = ba
	Q = si
	aa = 1
	goto i
d:
	sm = 0
	e = sm
	f = u
	g = sm
	h = v
	i = w
	j = x
	goto a
bz:
	N = sj
	O = d
	P = sk
	Z = sl
	Q = 0
	aa = 1
	goto i
e:
	sh = 0
	e = sh
	f = z
	g = sh
	h = A
	i = B
	j = C
	goto a
dw:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == fV {
		cO = fV
		goto bA
	}
	nH = 0
	zt = m.G1
	zu = m.Env.PyDict_SetItemString(m, fU, zt+80962, fV)
	a = m.M
	if nH <= zu {
		goto dx
	}
	n = nH
	o = y
	p = 67
	q = 1
	goto c
bA:
	nI = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nI {
		goto bB
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nJ
	if nJ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bB:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fW
	fX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fX
	S = 1
	bx = 68
	if fX == fW {
		z = y
		A = bx
		B = fW
		C = S
		goto e
	}
	nK = 0
	nL = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[129])))
	zx = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[113])))
	zy = m.Env.PyDict_SetItem(m, fX, zw, zx)
	a = m.M
	if zy < nK {
		z = y
		A = bx
		B = nK
		C = S
		goto e
	}
	nM = m.G1
	nN = 0
	zz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zA = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[125])))
	zB = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[130])))
	zC = m.Env.PyDict_SetItem(m, zz, zA, zB)
	a = m.M
	if zC < nN {
		z = y
		A = bx
		B = nN
		C = S
		goto e
	}
	fY = 0
	by = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[131])))
	zE = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[96])))
	zF = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[41])))
	zG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[132])))
	af = Fn5792(m, by+736448, fY, zD, zE, zF, zG)
	a = m.M
	if af == fY {
		z = y
		A = bx
		B = fY
		C = S
		goto e
	}
	zH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = fZ
	nO = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < nO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nO + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nP = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < nP {
		goto L
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = nQ
	if nQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	zI = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	zJ = m.G11
	zK = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[133])))
	if zI != zJ {
		goto dy
	}
	zL = m.Env.PyDict_SetItem(m, f1, nR, af)
	a = m.M
	nS = zL
dz:
	nT = 0
	if nT <= nS {
		goto dA
	}
	e = af
	f = y
	g = 0
	h = bx
	i = nT
	j = S
	goto a
dx:
	zv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cO = zv
	goto bA
dy:
	zM = m.Env.PyObject_SetItem(m, f1, nR, af)
	a = m.M
	nS = zM
	goto dz
dA:
	nU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nU {
		goto bC
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = nV
	if nV != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bC:
	zN = m.G1
	nW = 67
	zO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zP = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[128])))
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = Fn5790(m, zO, zP, y, zQ)
	a = m.M
	if aK == 0 {
		J = y
		K = nW
		L = S
		goto g
	}
	zR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	nX = 0
	nY = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[41])))
	zT = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[128])))
	zU = m.Env.PyDict_SetItem(m, zS, zT, aK)
	a = m.M
	if !(nX <= zU) {
		e = aK
		f = y
		g = 0
		h = nW
		i = nX
		j = S
		goto a
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nZ {
		goto bD
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = n0
	if n0 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bD:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n1 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < n1 {
		goto bE
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = n2
	if n2 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n3 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < n3 {
		goto bF
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = n4
	if n4 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	n5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < n5 {
		goto bG
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = n6
	if n6 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bG:
	f4 = 0
	f5 = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[44])))
	n7 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[134])))
	zW = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[96])))
	d = Fn5789(m, f4, zV, n7, n7, zW)
	a = m.M
	if d == 0 {
		n = f4
		o = 0
		p = 72
		q = S
		goto c
	}
	f6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f6
	f7 = 73
	if f6 == 0 {
		n = f4
		o = d
		p = f7
		q = S
		goto c
	}
	n8 = 0
	n9 = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[135])))
	zY = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[136])))
	zZ = m.Env.PyDict_SetItem(m, f6, zX, zY)
	a = m.M
	if zZ < n8 {
		z = d
		A = f7
		B = n8
		C = S
		goto e
	}
	oa = m.G1
	ob = 0
	z0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z1 = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[137])))
	z2 = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[138])))
	z3 = m.Env.PyDict_SetItem(m, z0, z1, z2)
	a = m.M
	if z3 < ob {
		z = d
		A = f7
		B = ob
		C = S
		goto e
	}
	f8 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f8
	if f8 == 0 {
		a8 = d
		a9 = 0
		ba = 73
		goto s
	}
	oc = 0
	ag = 1
	aL = 73
	od = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[139])))
	z5 = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[75])))
	z6 = m.Env.PyDict_SetItem(m, f8, z4, z5)
	a = m.M
	if z6 < oc {
		z = d
		A = aL
		B = oc
		C = ag
		goto e
	}
	oe = m.G1
	of = 0
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z8 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[140])))
	z9 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[141])))
	Aa = m.Env.PyDict_SetItem(m, z7, z8, z9)
	a = m.M
	if Aa < of {
		z = d
		A = aL
		B = of
		C = ag
		goto e
	}
	og = m.G1
	oh = 0
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ac = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[135])))
	Ad = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[142])))
	Ae = m.Env.PyDict_SetItem(m, Ab, Ac, Ad)
	a = m.M
	if Ae < oh {
		u = d
		v = aL
		w = oh
		x = ag
		goto d
	}
	oi = m.G1
	oj = 0
	Af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ag = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[137])))
	Ah = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[143])))
	Ai = m.Env.PyDict_SetItem(m, Af, Ag, Ah)
	a = m.M
	if Ai < oj {
		u = d
		v = aL
		w = oj
		x = ag
		goto d
	}
	ok = m.G1
	ol = 0
	Aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ak = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[125])))
	Al = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[130])))
	Am = m.Env.PyDict_SetItem(m, Aj, Ak, Al)
	a = m.M
	if Am < ol {
		u = d
		v = aL
		w = ol
		x = ag
		goto d
	}
	f9 = 0
	bz = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[144])))
	Ao = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[96])))
	Ap = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[41])))
	Aq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[145])))
	X = Fn5792(m, bz+736464, f9, An, Ao, Ap, Aq)
	a = m.M
	if X == f9 {
		u = d
		v = aL
		w = f9
		x = ag
		goto d
	}
	Ar = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = ga
	om = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < om {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = om + 1
dB:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = gb
	on = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < on {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = on + 1
dC:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oo = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < oo {
		goto bH
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = op
	if op != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oq = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < oq {
		goto bI
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = or
	if or != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	As = *(*int32)(unsafe.Add(a, uint32(d)+4))
	At = m.G11
	Au = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[133])))
	if As != At {
		goto dD
	}
	Av = m.Env.PyDict_SetItem(m, d, os, X)
	a = m.M
	ot = Av
dE:
	ou = 0
	if ou <= ot {
		goto dF
	}
	e = X
	f = d
	g = 0
	h = aL
	i = ou
	j = ag
	goto a
dD:
	Aw = m.Env.PyObject_SetItem(m, d, os, X)
	a = m.M
	ot = Aw
	goto dE
dF:
	ov = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ov {
		goto bJ
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ow
	if ow != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bJ:
	ox = 92
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		J = d
		K = ox
		L = ag
		goto g
	}
	oy = 0
	oz = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[125])))
	Ay = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[130])))
	Az = m.Env.PyDict_SetItem(m, ah, Ax, Ay)
	a = m.M
	if !(oy <= Az) {
		e = ah
		f = d
		g = 0
		h = ox
		i = oy
		j = ag
		goto a
	}
	oA = 0
	bA = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[146])))
	AB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[96])))
	AC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[41])))
	AD = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[147])))
	ge = Fn5792(m, bA+736480, oA, AA, AB, AC, AD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ge
	if ge == 0 {
		sj = ah
		sk = oA
		sl = 92
		goto bz
	}
	AE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ge)
	a = m.M
	AF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(AF)+76)) = ah
	bB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bB {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB + 1
	if bB == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	AG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	AH = m.G11
	AI = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[148])))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if AG != AH {
		goto dG
	}
	AJ = m.Env.PyDict_SetItem(m, d, oB, oC)
	a = m.M
	oD = AJ
dH:
	oE = 0
	if oE <= oD {
		goto dI
	}
	n = oE
	o = d
	p = 92
	q = 1
	goto c
dG:
	AK = m.Env.PyObject_SetItem(m, d, oB, oC)
	a = m.M
	oD = AK
	goto dH
dI:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oF = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < oF {
		goto bK
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = oG
	if oG != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
bK:
	oH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oH
	gg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gg
	if gg == 0 {
		a8 = d
		a9 = oH
		ba = 97
		goto s
	}
	oI = 0
	T = 1
	a5 = 97
	oJ = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[114])))
	AM = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[149])))
	AN = m.Env.PyDict_SetItem(m, gg, AL, AM)
	a = m.M
	if AN < oI {
		u = d
		v = a5
		w = oI
		x = T
		goto d
	}
	oK = m.G1
	oL = 0
	AO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	AP = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[150])))
	AQ = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[143])))
	AR = m.Env.PyDict_SetItem(m, AO, AP, AQ)
	a = m.M
	if AR < oL {
		u = d
		v = a5
		w = oL
		x = T
		goto d
	}
	oM = m.G1
	oN = 0
	AS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	AT = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[151])))
	AU = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[143])))
	AV = m.Env.PyDict_SetItem(m, AS, AT, AU)
	a = m.M
	if AV < oN {
		u = d
		v = a5
		w = oN
		x = T
		goto d
	}
	oO = m.G1
	oP = 0
	AW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	AX = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[125])))
	AY = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[130])))
	AZ = m.Env.PyDict_SetItem(m, AW, AX, AY)
	a = m.M
	if AZ < oP {
		u = d
		v = a5
		w = oP
		x = T
		goto d
	}
	gh = 0
	bC = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[152])))
	A1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[96])))
	A2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[41])))
	A3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[153])))
	ai = Fn5792(m, bC+736496, gh, A0, A1, A2, A3)
	a = m.M
	if ai == gh {
		u = d
		v = a5
		w = gh
		x = T
		goto d
	}
	A4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = gi
	oQ = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < oQ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = oQ + 1
	gj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oR = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < oR {
		goto N
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = oS
	if oS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	A5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A6 = m.G11
	A7 = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[154])))
	if A5 != A6 {
		goto dJ
	}
	A8 = m.Env.PyDict_SetItem(m, d, oT, ai)
	a = m.M
	oU = A8
dK:
	oV = 0
	if oV <= oU {
		goto dL
	}
	e = ai
	f = d
	g = 0
	h = a5
	i = oV
	j = T
	goto a
dJ:
	A9 = m.Env.PyObject_SetItem(m, d, oT, ai)
	a = m.M
	oU = A9
	goto dK
dL:
	oW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < oW {
		goto bL
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oX
	if oX != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bL:
	bD = 103
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		J = d
		K = bD
		L = T
		goto g
	}
	oY = 0
	oZ = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[114])))
	Bb = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[149])))
	Bc = m.Env.PyDict_SetItem(m, G, Ba, Bb)
	a = m.M
	if !(oY <= Bc) {
		e = G
		f = d
		g = 0
		h = bD
		i = oY
		j = T
		goto a
	}
	o0 = 0
	o1 = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[150])))
	Be = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[143])))
	Bf = m.Env.PyDict_SetItem(m, G, Bd, Be)
	a = m.M
	if !(o0 <= Bf) {
		e = G
		f = d
		g = 0
		h = bD
		i = o0
		j = T
		goto a
	}
	o2 = 0
	o3 = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[151])))
	Bh = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[143])))
	Bi = m.Env.PyDict_SetItem(m, G, Bg, Bh)
	a = m.M
	if !(o2 <= Bi) {
		e = G
		f = d
		g = 0
		h = bD
		i = o2
		j = T
		goto a
	}
	o4 = 0
	o5 = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[125])))
	Bk = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[130])))
	Bl = m.Env.PyDict_SetItem(m, G, Bj, Bk)
	a = m.M
	if !(o4 <= Bl) {
		e = G
		f = d
		g = 0
		h = bD
		i = o4
		j = T
		goto a
	}
	o6 = 0
	bE = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[155])))
	Bn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[96])))
	Bo = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[41])))
	Bp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[156])))
	gk = Fn5792(m, bE+736512, o6, Bm, Bn, Bo, Bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gk
	if gk == 0 {
		sj = G
		sk = o6
		sl = 103
		goto bz
	}
	Bq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gk)
	a = m.M
	Br = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(Br)+76)) = G
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bF + 1
	if bF == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	Bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Bt = m.G11
	Bu = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[157])))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Bs != Bt {
		goto dM
	}
	Bv = m.Env.PyDict_SetItem(m, d, o7, o8)
	a = m.M
	o9 = Bv
dN:
	pa = 0
	if pa <= o9 {
		goto dO
	}
	z = d
	A = 103
	B = pa
	C = 1
	goto e
dM:
	Bw = m.Env.PyObject_SetItem(m, d, o7, o8)
	a = m.M
	o9 = Bw
	goto dN
dO:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pb = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < pb {
		goto bM
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = pc
	if pc != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
bM:
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pd
	gm = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gm
	if gm == 0 {
		a8 = d
		a9 = pd
		ba = 109
		goto s
	}
	pe = 0
	bG = 1
	gn = 109
	pf = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[125])))
	By = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[130])))
	Bz = m.Env.PyDict_SetItem(m, gm, Bx, By)
	a = m.M
	if Bz < pe {
		u = d
		v = gn
		w = pe
		x = bG
		goto d
	}
	gp = 0
	bH = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[158])))
	BB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[96])))
	BC = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[41])))
	BD = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[159])))
	aj = Fn5792(m, bH+736528, gp, BA, BB, BC, BD)
	a = m.M
	if aj == gp {
		u = d
		v = gn
		w = gp
		x = bG
		goto d
	}
	BE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = gq
	pg = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < pg {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = pg + 1
	gr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ph = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < ph {
		goto P
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = pi
	if pi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	BF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BG = m.G11
	BH = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[160])))
	if BF != BG {
		goto dP
	}
	BI = m.Env.PyDict_SetItem(m, d, pj, aj)
	a = m.M
	pk = BI
dQ:
	pl = 0
	if pl <= pk {
		goto dR
	}
	e = aj
	f = d
	g = 0
	h = gn
	i = pl
	j = bG
	goto a
dP:
	BJ = m.Env.PyObject_SetItem(m, d, pj, aj)
	a = m.M
	pk = BJ
	goto dQ
dR:
	pm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pm {
		goto bN
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = pn
	if pn != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bN:
	po = 117
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		b0 = d
		b1 = po
		b2 = bG
		goto t
	}
	pp = 0
	pq = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[125])))
	BL = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[74])))
	BM = m.Env.PyDict_SetItem(m, ak, BK, BL)
	a = m.M
	if pp <= BM {
		goto dS
	}
	e = ak
	f = d
	g = 0
	h = po
	i = pp
	j = bG
	goto a
t:
	z = b0
	A = b1
	B = 0
	C = b2
	goto e
dS:
	bI = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[161])))
	BO = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[96])))
	BP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[41])))
	BQ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[162])))
	gs = Fn5792(m, bI+736544, 8, BN, BO, BP, BQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gs
	if gs == 0 {
		pr = 0
		N = ak
		O = d
		P = pr
		Z = 117
		Q = pr
		aa = 1
		goto i
	}
	BR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gs)
	a = m.M
	BS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(BS)+76)) = ak
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bJ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ + 1
	if bJ == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Q:
	BT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BU = m.G11
	BV = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[163])))
	pt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if BT != BU {
		goto dT
	}
	BW = m.Env.PyDict_SetItem(m, d, ps, pt)
	a = m.M
	pu = BW
dU:
	pv = 0
	if pv <= pu {
		goto dV
	}
	z = d
	A = 117
	B = pv
	C = 1
	goto e
dT:
	BX = m.Env.PyObject_SetItem(m, d, ps, pt)
	a = m.M
	pu = BX
	goto dU
dV:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pw = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < pw {
		goto bO
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = px
	if px != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
bO:
	py = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = py
	pz = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[134])))
	BZ = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[44])))
	B0 = m.G8
	gu = Fn5790(m, B0, BY, BZ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gu
	if gu == 0 {
		a8 = d
		a9 = py
		ba = 72
		goto s
	}
	B1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gu)
	a = m.M
	pA = 0
	cP = 1
	pB = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[41])))
	B3 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[134])))
	B4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	B5 = m.Env.PyDict_SetItem(m, B2, B3, B4)
	a = m.M
	if !(pA <= B5) {
		z = d
		A = 72
		B = pA
		C = cP
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pC = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < pC {
		goto bP
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = pD
	if pD != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
bP:
	pE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < pF {
		goto bQ
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = pG
	if pG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bQ:
	pH = 0
	gw = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[44])))
	pI = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[164])))
	B7 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[96])))
	c = Fn5789(m, pH, B6, pI, pI, B7)
	a = m.M
	if c == pH {
		sv = pE
		sw = 133
		sx = cP
		goto aH
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B9 = m.G11
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[138])))
	pL = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[165])))
	if B8 != B9 {
		goto dW
	}
	Ca = m.Env.PyDict_SetItem(m, c, pL, pK)
	a = m.M
	pM = Ca
dX:
	pN = 0
	if pN <= pM {
		goto dY
	}
	z = c
	A = 134
	B = pN
	C = cP
	goto e
dW:
	Cb = m.Env.PyObject_SetItem(m, c, pL, pK)
	a = m.M
	pM = Cb
	goto dX
dY:
	Cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cd = m.G11
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[138])))
	pQ = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[137])))
	if Cc != Cd {
		goto dZ
	}
	Ce = m.Env.PyDict_SetItem(m, c, pQ, pP)
	a = m.M
	pR = Ce
d0:
	pS = 0
	if pS <= pR {
		goto d1
	}
	z = c
	A = 136
	B = pS
	C = cP
	goto e
dZ:
	Cf = m.Env.PyObject_SetItem(m, c, pQ, pP)
	a = m.M
	pR = Cf
	goto d0
d1:
	gx = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gx
	if gx == 0 {
		a8 = c
		a9 = 0
		ba = 139
		goto s
	}
	pT = 0
	l = 1
	a6 = 139
	pU = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[166])))
	Ch = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[136])))
	Ci = m.Env.PyDict_SetItem(m, gx, Cg, Ch)
	a = m.M
	if Ci < pT {
		u = c
		v = a6
		w = pT
		x = l
		goto d
	}
	pV = m.G1
	pW = 0
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ck = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[135])))
	Cl = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[136])))
	Cm = m.Env.PyDict_SetItem(m, Cj, Ck, Cl)
	a = m.M
	if Cm < pW {
		u = c
		v = a6
		w = pW
		x = l
		goto d
	}
	pX = m.G1
	gy = 0
	Cn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Co = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[137])))
	Cp = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[138])))
	Cq = m.Env.PyDict_SetItem(m, Cn, Co, Cp)
	a = m.M
	if Cq < gy {
		z = c
		A = a6
		B = gy
		C = l
		goto e
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		u = c
		v = a6
		w = gy
		x = l
		goto d
	}
	pY = 0
	pZ = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[139])))
	Cs = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[75])))
	Ct = m.Env.PyDict_SetItem(m, H, Cr, Cs)
	a = m.M
	if Ct < pY {
		aO = pY
		goto p
	}
	p0 = 0
	p1 = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[140])))
	Cv = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[141])))
	Cw = m.Env.PyDict_SetItem(m, H, Cu, Cv)
	a = m.M
	if Cw < p0 {
		aO = p0
		goto p
	}
	p2 = 0
	p3 = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[166])))
	Cy = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[142])))
	Cz = m.Env.PyDict_SetItem(m, H, Cx, Cy)
	a = m.M
	if Cz < p2 {
		aO = p2
		goto p
	}
	p4 = 0
	p5 = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[135])))
	CB = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[142])))
	CC = m.Env.PyDict_SetItem(m, H, CA, CB)
	a = m.M
	if CC < p4 {
		aO = p4
		goto p
	}
	p6 = 0
	p7 = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[137])))
	CE = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[143])))
	CF = m.Env.PyDict_SetItem(m, H, CD, CE)
	a = m.M
	if CF < p6 {
		aO = p6
		goto p
	}
	p8 = 0
	p9 = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[125])))
	CH = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[130])))
	CI = m.Env.PyDict_SetItem(m, H, CG, CH)
	a = m.M
	if CI < p8 {
		aO = p8
		goto p
	}
	gz = 0
	bK = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[167])))
	CK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[96])))
	CL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[41])))
	CM = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[168])))
	gA = Fn5792(m, bK+736560, gz, CJ, CK, CL, CM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gA
	if gA == gz {
		aO = gz
		goto p
	}
	CN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gA)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(qa)+68)) = gB
	qb = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < qb {
		qc = qa
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = qb + 1
	CO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qc = CO
d2:
	*(*int32)(unsafe.Add(a, uint32(qc)+76)) = H
	qd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qd {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = qd + 1
d3:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qe = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < qe {
		goto bR
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = qf
	if qf != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	qg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qg {
		goto bS
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = qh
	if qh != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bS:
	CP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CQ = m.G11
	CR = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[133])))
	qj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if CP != CQ {
		goto d4
	}
	CS = m.Env.PyDict_SetItem(m, c, qi, qj)
	a = m.M
	qk = CS
d5:
	ql = 0
	if qk < ql {
		u = c
		v = a6
		w = ql
		x = l
		goto d
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qm = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < qm {
		goto bT
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = qn
	if qn != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
bT:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gE
	gF = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gF
	cQ = 164
	if gF == gE {
		u = c
		v = cQ
		w = gE
		x = l
		goto d
	}
	qo = 0
	qp = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[125])))
	CV = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[130])))
	CW = m.Env.PyDict_SetItem(m, gF, CU, CV)
	a = m.M
	if CW < qo {
		u = c
		v = cQ
		w = qo
		x = l
		goto d
	}
	gG = 0
	bL = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[169])))
	CY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[96])))
	CZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[41])))
	C0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[170])))
	al = Fn5792(m, bL+736576, gG, CX, CY, CZ, C0)
	a = m.M
	if al == gG {
		u = c
		v = cQ
		w = gG
		x = l
		goto d
	}
	C1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = gH
	qq = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < qq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = qq + 1
	gI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qr = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < qr {
		goto R
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = qs
	if qs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	C2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C3 = m.G11
	C4 = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[171])))
	if C2 != C3 {
		goto d6
	}
	C5 = m.Env.PyDict_SetItem(m, c, qt, al)
	a = m.M
	qu = C5
d7:
	qv = 0
	if qv <= qu {
		goto d8
	}
	e = al
	f = c
	g = 0
	h = cQ
	i = qv
	j = l
	goto a
p:
	e = H
	f = c
	g = 0
	h = a6
	i = aO
	j = l
	goto a
d4:
	CT = m.Env.PyObject_SetItem(m, c, qi, qj)
	a = m.M
	qk = CT
	goto d5
d6:
	C6 = m.Env.PyObject_SetItem(m, c, qt, al)
	a = m.M
	qu = C6
	goto d7
d8:
	qw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < qw {
		goto bU
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = qx
	if qx != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bU:
	gJ = 167
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		b0 = c
		b1 = gJ
		b2 = l
		goto t
	}
	qy = 0
	qz = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[114])))
	C8 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[149])))
	C9 = m.Env.PyDict_SetItem(m, U, C7, C8)
	a = m.M
	if C9 < qy {
		bZ = qy
		goto u
	}
	qA = 0
	qB = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[150])))
	Db = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[143])))
	Dc = m.Env.PyDict_SetItem(m, U, Da, Db)
	a = m.M
	if Dc < qA {
		bZ = qA
		goto u
	}
	qC = 0
	qD = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[151])))
	De = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[143])))
	Df = m.Env.PyDict_SetItem(m, U, Dd, De)
	a = m.M
	if Df < qC {
		bZ = qC
		goto u
	}
	qE = 0
	qF = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[125])))
	Dh = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[130])))
	Di = m.Env.PyDict_SetItem(m, U, Dg, Dh)
	a = m.M
	if Di < qE {
		bZ = qE
		goto u
	}
	gK = 0
	bM = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[172])))
	Dk = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[96])))
	Dl = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[41])))
	Dm = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[173])))
	gL = Fn5792(m, bM+736592, gK, Dj, Dk, Dl, Dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gL
	if gL == gK {
		bZ = gK
		goto u
	}
	Dn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gL)
	a = m.M
	Do = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(Do)+76)) = U
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
	if bN == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	Dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dq = m.G11
	Dr = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[174])))
	qH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Dp != Dq {
		goto d9
	}
	Ds = m.Env.PyDict_SetItem(m, c, qG, qH)
	a = m.M
	qI = Ds
ea:
	qJ = 0
	if qI < qJ {
		u = c
		v = gJ
		w = qJ
		x = l
		goto d
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qK = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < qK {
		goto bV
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = qL
	if qL != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
bV:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gN
	gO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gO
	cR = 176
	if gO == gN {
		E = gN
		F = cR
		goto f
	}
	qM = 0
	qN = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[125])))
	Dv = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[130])))
	Dw = m.Env.PyDict_SetItem(m, gO, Du, Dv)
	a = m.M
	if Dw < qM {
		E = qM
		F = cR
		goto f
	}
	gP = 0
	bO = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[175])))
	Dy = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[96])))
	Dz = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[41])))
	DA = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[176])))
	am = Fn5792(m, bO+736608, gP, Dx, Dy, Dz, DA)
	a = m.M
	if am == gP {
		E = gP
		F = cR
		goto f
	}
	DB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = gQ
	qO = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < qO {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = qO + 1
	gR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qP = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < qP {
		goto T
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = qQ
	if qQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	DC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DD = m.G11
	DE = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[177])))
	if DC != DD {
		goto eb
	}
	DF = m.Env.PyDict_SetItem(m, c, qR, am)
	a = m.M
	qS = DF
ec:
	qT = 0
	if qT <= qS {
		goto ed
	}
	e = am
	f = c
	g = 0
	h = cR
	i = qT
	j = l
	goto a
u:
	e = U
	f = c
	g = 0
	h = gJ
	i = bZ
	j = l
	goto a
d9:
	Dt = m.Env.PyObject_SetItem(m, c, qG, qH)
	a = m.M
	qI = Dt
	goto ea
f:
	sg = 0
	e = sg
	f = c
	g = E
	h = F
	i = sg
	j = l
	goto a
eb:
	DG = m.Env.PyObject_SetItem(m, c, qR, am)
	a = m.M
	qS = DG
	goto ec
ed:
	qU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qU {
		goto bW
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qV
	if qV != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bW:
	gS = 191
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		b0 = c
		b1 = gS
		b2 = l
		goto t
	}
	qW = 0
	qX = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[114])))
	DI = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[149])))
	DJ = m.Env.PyDict_SetItem(m, V, DH, DI)
	a = m.M
	if DJ < qW {
		bY = qW
		goto v
	}
	qY = 0
	qZ = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[150])))
	DL = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[143])))
	DM = m.Env.PyDict_SetItem(m, V, DK, DL)
	a = m.M
	if DM < qY {
		bY = qY
		goto v
	}
	q0 = 0
	q1 = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[151])))
	DO = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[143])))
	DP = m.Env.PyDict_SetItem(m, V, DN, DO)
	a = m.M
	if DP < q0 {
		bY = q0
		goto v
	}
	q2 = 0
	q3 = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[125])))
	DR = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[130])))
	DS = m.Env.PyDict_SetItem(m, V, DQ, DR)
	a = m.M
	if DS < q2 {
		bY = q2
		goto v
	}
	gT = 0
	bP = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[178])))
	DU = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[96])))
	DV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[41])))
	DW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[179])))
	gU = Fn5792(m, bP+736624, gT, DT, DU, DV, DW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gU
	if gU == gT {
		bY = gT
		goto v
	}
	DX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gU)
	a = m.M
	DY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(DY)+76)) = V
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ + 1
	if bQ == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	DZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D0 = m.G11
	D1 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[180])))
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if DZ != D0 {
		goto ee
	}
	D2 = m.Env.PyDict_SetItem(m, c, q4, q5)
	a = m.M
	q6 = D2
ef:
	q7 = 0
	if q6 < q7 {
		E = q7
		F = gS
		goto f
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q8 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < q8 {
		goto bX
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = q9
	if q9 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
bX:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gW
	gX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gX
	aM = 194
	if gX == gW {
		E = gW
		F = aM
		goto f
	}
	ra = 0
	rb = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[114])))
	D5 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[149])))
	D6 = m.Env.PyDict_SetItem(m, gX, D4, D5)
	a = m.M
	if D6 < ra {
		E = ra
		F = aM
		goto f
	}
	rc = m.G1
	rd = 0
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D8 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[150])))
	D9 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[143])))
	Ea = m.Env.PyDict_SetItem(m, D7, D8, D9)
	a = m.M
	if Ea < rd {
		E = rd
		F = aM
		goto f
	}
	re = m.G1
	rf = 0
	Eb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ec = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[151])))
	Ed = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[143])))
	Ee = m.Env.PyDict_SetItem(m, Eb, Ec, Ed)
	a = m.M
	if Ee < rf {
		E = rf
		F = aM
		goto f
	}
	rg = m.G1
	rh = 0
	Ef = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Eg = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[125])))
	Eh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[130])))
	Ei = m.Env.PyDict_SetItem(m, Ef, Eg, Eh)
	a = m.M
	if Ei < rh {
		E = rh
		F = aM
		goto f
	}
	gY = 0
	bR = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[181])))
	Ek = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[96])))
	El = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[41])))
	Em = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[182])))
	an = Fn5792(m, bR+736640, gY, Ej, Ek, El, Em)
	a = m.M
	if an == gY {
		E = gY
		F = aM
		goto f
	}
	En = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = gZ
	ri = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < ri {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = ri + 1
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rj = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < rj {
		goto V
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = rk
	if rk != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ep = m.G11
	Eq = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[183])))
	if Eo != Ep {
		goto eg
	}
	Er = m.Env.PyDict_SetItem(m, c, rl, an)
	a = m.M
	rm = Er
eh:
	rn = 0
	if rn <= rm {
		goto ei
	}
	e = an
	f = c
	g = 0
	h = aM
	i = rn
	j = l
	goto a
v:
	e = V
	f = c
	g = 0
	h = gS
	i = bY
	j = l
	goto a
ee:
	D3 = m.Env.PyObject_SetItem(m, c, q4, q5)
	a = m.M
	q6 = D3
	goto ef
eg:
	Es = m.Env.PyObject_SetItem(m, c, rl, an)
	a = m.M
	rm = Es
	goto eh
ei:
	ro = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ro {
		goto bY
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rp
	if rp != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bY:
	g1 = 197
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		b0 = c
		b1 = g1
		b2 = l
		goto t
	}
	rq = 0
	rr = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[125])))
	Eu = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[130])))
	Ev = m.Env.PyDict_SetItem(m, at, Et, Eu)
	a = m.M
	if Ev < rq {
		sf = rq
		goto bZ
	}
	g2 = 0
	bS = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[184])))
	Ex = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[96])))
	Ey = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[41])))
	Ez = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[185])))
	g3 = Fn5792(m, bS+736656, g2, Ew, Ex, Ey, Ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g3
	if g3 == g2 {
		sf = g2
		goto bZ
	}
	EA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g3)
	a = m.M
	EB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(EB)+76)) = at
	bT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bT + 1
	if bT == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	EC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ED = m.G11
	EE = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[186])))
	rt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if EC != ED {
		goto ej
	}
	EF = m.Env.PyDict_SetItem(m, c, rs, rt)
	a = m.M
	ru = EF
ek:
	rv = 0
	if ru < rv {
		E = rv
		F = g1
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rw = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < rw {
		goto b0
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = rx
	if rx != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
b0:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g5
	g6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g6
	cS = 205
	if g6 == g5 {
		E = g5
		F = cS
		goto f
	}
	ry = 0
	rz = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[125])))
	EI = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[130])))
	EJ = m.Env.PyDict_SetItem(m, g6, EH, EI)
	a = m.M
	if EJ < ry {
		E = ry
		F = cS
		goto f
	}
	g7 = 0
	bU = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[187])))
	EL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[96])))
	EM = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[41])))
	EN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[188])))
	ao = Fn5792(m, bU+736672, g7, EK, EL, EM, EN)
	a = m.M
	if ao == g7 {
		E = g7
		F = cS
		goto f
	}
	EO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = g8
	rA = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < rA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = rA + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rB = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < rB {
		goto X
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = rC
	if rC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	EP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EQ = m.G11
	ER = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[189])))
	if EP != EQ {
		goto el
	}
	ES = m.Env.PyDict_SetItem(m, c, rD, ao)
	a = m.M
	rE = ES
em:
	rF = 0
	if rF <= rE {
		goto en
	}
	e = ao
	f = c
	g = 0
	h = cS
	i = rF
	j = l
	goto a
bZ:
	e = at
	f = c
	g = 0
	h = g1
	i = sf
	j = l
	goto a
ej:
	EG = m.Env.PyObject_SetItem(m, c, rs, rt)
	a = m.M
	ru = EG
	goto ek
el:
	ET = m.Env.PyObject_SetItem(m, c, rD, ao)
	a = m.M
	rE = ET
	goto em
en:
	rG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < rG {
		goto b1
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = rH
	if rH != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
b1:
	ha = 230
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		b0 = c
		b1 = ha
		b2 = l
		goto t
	}
	rI = 0
	rJ = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[125])))
	EV = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[130])))
	EW = m.Env.PyDict_SetItem(m, au, EU, EV)
	a = m.M
	if EW < rI {
		se = rI
		goto b2
	}
	hb = 0
	bV = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[190])))
	EY = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[96])))
	EZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[41])))
	E0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[191])))
	hc = Fn5792(m, bV+736688, hb, EX, EY, EZ, E0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hc
	if hc == hb {
		se = hb
		goto b2
	}
	E1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hc)
	a = m.M
	E2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(E2)+76)) = au
	bW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bW {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bW + 1
	if bW == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	E3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E4 = m.G11
	E5 = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[192])))
	rL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if E3 != E4 {
		goto eo
	}
	E6 = m.Env.PyDict_SetItem(m, c, rK, rL)
	a = m.M
	rM = E6
ep:
	rN = 0
	if rM < rN {
		E = rN
		F = ha
		goto f
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rO = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < rO {
		goto b3
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = rP
	if rP != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
b3:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = he
	hf = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hf
	cT = 233
	if hf == he {
		E = he
		F = cT
		goto f
	}
	hg = 0
	rQ = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[125])))
	E9 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[74])))
	Fa = m.Env.PyDict_SetItem(m, hf, E8, E9)
	a = m.M
	if Fa < hg {
		z = c
		A = cT
		B = hg
		C = l
		goto e
	}
	bX = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[193])))
	Fc = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[96])))
	Fd = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[41])))
	Fe = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[194])))
	ap = Fn5792(m, bX+736704, 8, Fb, Fc, Fd, Fe)
	a = m.M
	if ap == 0 {
		u = c
		v = cT
		w = hg
		x = l
		goto d
	}
	Ff = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = hh
	rR = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < rR {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = rR + 1
	hi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rS = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < rS {
		goto Z
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = rT
	if rT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fh = m.G11
	Fi = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[163])))
	if Fg != Fh {
		goto eq
	}
	Fj = m.Env.PyDict_SetItem(m, c, rU, ap)
	a = m.M
	rV = Fj
er:
	rW = 0
	if rW <= rV {
		goto es
	}
	e = ap
	f = c
	g = 0
	h = cT
	i = rW
	j = l
	goto a
b2:
	e = au
	f = c
	g = 0
	h = ha
	i = se
	j = l
	goto a
eo:
	E7 = m.Env.PyObject_SetItem(m, c, rK, rL)
	a = m.M
	rM = E7
	goto ep
eq:
	Fk = m.Env.PyObject_SetItem(m, c, rU, ap)
	a = m.M
	rV = Fk
	goto er
es:
	rX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < rX {
		goto b4
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = rY
	if rY != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
b4:
	rZ = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[44])))
	Fm = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[164])))
	Fn = m.G8
	aN = Fn5790(m, Fn, Fm, Fl, c)
	a = m.M
	if aN != 0 {
		goto et
	}
	r0 = 0
	r3 = r0
	r4 = r0
eu:
	e = r3
	f = c
	g = 0
	h = 133
	i = r4
	j = l
	goto a
ev:
	r5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < r5 {
		goto b5
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = r6
	if r6 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b5:
	r7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r7 {
		goto b6
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r8
	if r8 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b6:
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 != 0 {
		goto ew
	}
	r9 = 0
	hu = r9
	hv = r9
	hw = 1
	goto ak
et:
	Fo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	r1 = 0
	r2 = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[41])))
	Fq = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[164])))
	Fr = m.Env.PyDict_SetItem(m, Fp, Fq, aN)
	a = m.M
	if r1 <= Fr {
		goto ev
	}
	r3 = aN
	r4 = r1
	goto eu
ew:
	sa = 0
	sb = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[41])))
	Ft = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[195])))
	Fu = m.Env.PyDict_SetItem(m, Fs, Ft, a7)
	a = m.M
	if !(sa <= Fu) {
		sC = 0
		sD = a7
		sE = 1
		sF = sa
		goto cC
	}
	sc = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < sc {
		goto k
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = sd
	if sd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto k
ca:
	FC = m.Env.PyErr_Occurred(m)
	a = m.M
	if FC != 0 {
		goto k
	}
	FD = m.G1
	FE = m.G3
	FF = *(*int32)(unsafe.Add(a, uint32(FE)))
	m.Env.PyErr_SetString(m, FF, FD+14077)
	a = m.M
	goto k
cc:
	s1 = 0
	goto cd
}
func Fn7974(m *base.Module, l0 int32) int32 {
	a := m.M
	var qY, b, im, in, qZ, q0, ao, io, ip, iq, q1, q2, q3, q4, ir, is int32
	var B, fU, it, iu, q5, fV, iv, q6, q7, aS, q8, fW, iw, q9, ra, aT int32
	var d8, h, E, rb, fX, ix, rc, rd, br, i, G, re, iy, rf, iz, rg int32
	var fY, rh, d9, iA, iB, ri, rj, rk, rl, rm, iC, ay, rn, iD, ro, iE int32
	var rp, rq, az, rr, H, iF, iG, rs, rt, fZ, f0, iH, iI, iJ, iK, iL int32
	var bX, ea, iM, iN, I, iO, iP, iQ, iR, ru, iS, rv, rw, iT, iU, iV int32
	var iW, iX, rx, fe, O, ry, iY, rz, ap, rA, f1, ff, fg, fh, iZ, x int32
	var fi, eb, fj, rB, aU, d, c, e, u, j, g, f, q, v, y, fk int32
	var k, aA, rC, rD, i0, rE, f2, i1, f3, i2, i3, f4, f5, i4, i5, rF int32
	var rG, rH, i6, i7, rI, aV, i8, f6, i9, rJ, rK, rL, bs, ja, jb, jc int32
	var f7, jd, f8, je, jf, f9, jg, jh, ji, jj, rM, bt, rN, rO, rP, P int32
	var jk, rQ, rR, rS, Q, jl, ga, rT, jm, rU, rV, rW, rX, rY, rZ, r0 int32
	var r1, r2, r3, r4, fl, jn, jo, gb, r5, jp, jq, ec, r6, A, jr, js int32
	var jt, ju, r7, r8, fm, aq, jv, jw, r9, sa, sb, sc, jx, jy, jz, jA int32
	var sd, gc, se, ed, jB, jC, sf, sg, sh, jD, aB, si, jE, sj, jF, sk int32
	var sl, J, jG, jH, jI, gd, sm, ge, jJ, jK, ee, sn, ef, jL, jM, so int32
	var sp, eg, eh, jN, jO, gf, gg, jP, jQ, aW, bu, fn, fo, jR, bY, jS int32
	var jT, jU, jV, jW, jX, sq, sr, bZ, fp, jY, jZ, fq, j0, j1, j2, j3 int32
	var j4, ss, st, su, sv, sw, j5, sx, sy, sz, sA, sB, j6, j7, j8, j9 int32
	var ka, sC, kb, sD, kc, sE, sF, bv, kd, sG, sH, b0, ke, kf, kg, kh int32
	var fr, fs, ft, gh, ki, kj, kk, kl, km, ar, sI, sJ, aX, sK, kn, sL int32
	var ko, sM, sN, aC, kp, kq, kr, sO, sP, ei, ej, ks, kt, gi, gj, ku int32
	var kv, bw, ek, fu, fv, b1, kw, kx, sQ, sR, b2, ky, kz, fw, el, kA int32
	var kB, kC, kD, kE, kF, as, R, kG, gk, sS, gl, kH, kI, em, sT, b3 int32
	var kJ, kK, kL, at, kM, kN, kO, kP, sU, sV, aY, sW, kQ, sX, kR, sY int32
	var sZ, en, kS, kT, s0, gm, kU, s1, s2, aD, kV, s3, gn, s4, eo, kW int32
	var kX, s5, s6, s7, kY, aE, s8, kZ, s9, k0, ta, tb, aF, k1, k2, tc int32
	var td, ep, eq, k3, k4, gp, gq, k5, k6, aZ, bx, fx, fy, k7, gr, k8 int32
	var k9, la, lb, er, gs, lc, ld, le, lf, te, tf, tg, th, ti, es, et int32
	var eu, lg, gt, lh, li, lj, lk, gu, gv, gw, gx, gy, gz, ll, S, T int32
	var U, lm, aG, gA, tj, tk, tl, ln, tm, tn, to, fz, gB, gC, gD, lo int32
	var lp, ev, lq, lr, ls, lt, lu, lv, gE, tp, tq, ew, lw, lx, ex, ly int32
	var lz, fA, b4, b5, b6, lA, lB, lC, lD, lE, lF, lG, o, fB, lH, lI int32
	var lJ, lK, tr, ts, C, lL, lM, ey, lN, tt, tu, lO, lP, fC, lQ, tv int32
	var lR, gF, lS, lT, ez, tw, tx, ty, tz, gG, lU, lV, lW, tA, tB, tC int32
	var fD, lX, gH, lY, gI, lZ, l1, eA, eB, l2, l3, K, l4, l5, tD, gJ int32
	var by, eC, l6, tE, tF, l7, l8, l9, ma, mb, mc, F, l, md, me, mf int32
	var mg, mh, mi, tG, tH, n, mj, mk, gK, ml, mm, tI, tJ, tK, tL, b7 int32
	var mn, mo, mp, mq, gL, tM, mr, tN, tO, tP, tQ, tR, tS, tT, tU, tV int32
	var tW, tX, fE, ms, tY, gM, tZ, eD, mt, mu, t0, t1, t2, mv, au, mw int32
	var mx, my, mz, t3, t4, t5, t6, r, mA, mB, mC, mD, mE, mF, t7, t8 int32
	var bz, mG, mH, mI, gN, t9, mJ, ua, eE, ub, t, mK, mL, mM, mN, mO int32
	var mP, fF, uc, ud, mQ, mR, ue, gO, uf, eF, mS, mT, ug, uh, ui, mU int32
	var aH, uj, mV, uk, mW, ul, um, aI, eG, mX, mY, un, uo, gP, gQ, mZ int32
	var m0, m1, m2, b8, eH, m3, m4, m5, s, m6, m7, m8, m9, bA, na, nb int32
	var up, nc, uq, nd, ur, us, w, ne, nf, ut, eI, uu, uv, gR, uw, ux int32
	var uy, uz, uA, uB, uC, uD, uE, ng, nh, aJ, uF, uG, uH, uI, uJ, gS int32
	var ni, nj, nk, nl, uK, uL, uM, uN, nm, nn, no, uO, eJ, uP, uQ, gT int32
	var uR, uS, uT, uU, np, aK, uV, uW, uX, uY, uZ, gU, nq, nr, ns, nt int32
	var u0, u1, u2, u3, nu, nv, nw, gV, u4, nx, u5, u6, u7, u8, u9, va int32
	var vb, vc, vd, ve, vf, fG, vg, gW, ny, vh, vi, aL, nz, vj, vk, vl int32
	var nA, fH, nB, nC, nD, bB, nE, nF, vm, vn, vo, vp, nG, nH, eK, eL int32
	var nI, gX, vq, nJ, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, fI int32
	var vC, gY, nK, vD, vE, fJ, aM, nL, vF, vG, vH, nM, fK, nN, nO, bC int32
	var nP, nQ, nR, p, aN, nS, nT, gZ, vI, nU, vJ, vK, vL, vM, vN, vO int32
	var vP, vQ, vR, vS, vT, fL, av, g0, vU, nV, vV, vW, vX, vY, vZ, v0 int32
	var v1, v2, v3, v4, v5, fM, aO, g1, v6, v7, v8, nW, v9, wa, nX, nY int32
	var nZ, n0, n1, b9, g2, n2, n3, n4, n5, D, n6, n7, n8, n9, g3, bD int32
	var oa, ob, wb, g4, wc, oc, wd, we, wf, wg, bE, od, L, oe, of, og int32
	var oh, oi, oj, ok, ol, om, on, oo, g5, op, wh, eM, wi, wj, oq, wk int32
	var or, wl, wm, z, wn, eN, wo, wp, g6, wq, wr, ws, os, aP, wt, wu int32
	var wv, ww, wx, g7, ot, ou, ov, wy, g8, wz, eO, wA, wB, g9, wC, wD int32
	var wE, ow, aQ, wF, wG, wH, wI, wJ, ha, ox, oy, oz, wK, V, oA, oB int32
	var wL, oC, wM, oD, wN, wO, N, wP, eP, wQ, wR, wS, hb, wT, wU, wV int32
	var wW, wX, wY, wZ, w0, oE, oF, a0, oG, oH, oI, oJ, oK, oL, w1, w2 int32
	var fN, oM, oN, oO, oP, oQ, oR, hc, hd, oS, oT, oU, oV, oW, a1, a2 int32
	var a3, a4, a5, fO, fP, fQ, fR, fS, fT, he, oX, oY, oZ, o0, o1, o2 int32
	var o3, o4, o5, o6, hf, aR, o7, w3, w4, w5, o8, o9, eQ, pa, pb, pc int32
	var w6, w7, pd, pe, pf, a6, pg, ph, pi, pj, pk, pl, pm, pn, po, pp int32
	var pq, hg, hh, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, pr, ps, pt int32
	var pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ int32
	var pK, pL, pM, pN, pO, pP, pQ, w8, pR, pS, w9, xa, xb, pT, hi, hj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, pU, hk, hl, aw int32
	var cw, a7, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, pV, pW, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, eR, eS, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, pX int32
	var pY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, pZ, p0, p1, p2, p3, p4, p5 int32
	var p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, ik, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, ql, qm, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, qn, qo, W, X, ax, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, qp, il, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, qq, qr, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH int32
	var qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX int32
	var fc, fd int32
	_, _, _, _, _, _, _ = sw, sB, ti, tz, tC, uE, xb
	qY = m.G0
	b = qY - 176
	m.G0 = b
	im = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < im {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = im + 1
cL:
	in = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qZ
	q0 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	ao = m.Env.PyObject_VectorcallMethod(m, q0, b+112, int32(-2147483646), int32(0))
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < io {
		goto aB
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ip
	if ip != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aB:
	if ao != 0 {
		goto cM
	}
	iq = m.G1
	Fn7746(m, iq+43608, 128, iq+2212)
	a = m.M
	fc = b
	fd = 0
r:
	m.G0 = fc + 176
	return fd
cM:
	q1 = m.G9
	if ao == q1 {
		goto aC
	}
	q2 = m.G10
	if ao == q2 {
		goto aC
	}
	q3 = m.G5
	if ao != q3 {
		goto cN
	}
aC:
	q4 = m.G9
	fU = base.B2i32(ao == q4)
cO:
	it = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < it {
		goto aD
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iu
	if iu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	q5 = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[198])))
	iv = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < iv {
		aS = fV
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = iv + 1
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[198])))
	aS = q7
cP:
	q8 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[199])))
	iw = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < iw {
		aT = fW
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = iw + 1
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[199])))
	aT = ra
cQ:
	d8 = 0
	h = m.Env.PySet_New(m, d8)
	a = m.M
	if h != 0 {
		goto cR
	}
	E = 0
	W = b
	X = d8
	ax = 132
	Y = aT
	Z = E
	aa = E
	ab = E
	ac = E
	ad = E
	ae = E
	af = E
	ag = E
	ah = E
	ai = E
	aj = E
	ak = E
	al = E
	am = E
	an = aS
b:
	qp = m.G1
	Fn7746(m, qp+43608, ax, qp+2212)
	a = m.M
	il = 0
	if an == il {
		bF = W
		bG = X
		bH = il
		bI = Y
		bJ = Z
		bK = aa
		bL = ab
		bM = ac
		bN = ad
		bO = ae
		bP = af
		bQ = ag
		bR = ah
		bS = ai
		bT = aj
		bU = ak
		bV = al
		bW = am
		goto G
	}
	eT = W
	eU = X
	eV = il
	eW = Y
	eX = Z
	eY = aa
	eZ = ab
	e0 = ac
	e1 = ad
	e2 = ae
	e3 = af
	e4 = ag
	e5 = ah
	e6 = ai
	e7 = aj
	e8 = ak
	e9 = al
	fa = am
	fb = an
aE:
	qq = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < qq {
		bF = eT
		bG = eU
		bH = eV
		bI = eW
		bJ = eX
		bK = eY
		bL = eZ
		bM = e0
		bN = e1
		bO = e2
		bP = e3
		bQ = e4
		bR = e5
		bS = e6
		bT = e7
		bU = e8
		bV = e9
		bW = fa
		goto G
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = qr
	if qr != 0 {
		bF = eT
		bG = eU
		bH = eV
		bI = eW
		bJ = eX
		bK = eY
		bL = eZ
		bM = e0
		bN = e1
		bO = e2
		bP = e3
		bQ = e4
		bR = e5
		bS = e6
		bT = e7
		bU = e8
		bV = e9
		bW = fa
		goto G
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	bF = eT
	bG = eU
	bH = eV
	bI = eW
	bJ = eX
	bK = eY
	bL = eZ
	bM = e0
	bN = e1
	bO = e2
	bP = e3
	bQ = e4
	bR = e5
	bS = e6
	bT = e7
	bU = e8
	bV = e9
	bW = fa
G:
	if bI == 0 {
		goto H
	}
	qs = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qs {
		goto H
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = qt
	if qt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
H:
	if bJ == 0 {
		goto I
	}
	qu = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < qu {
		goto I
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = qv
	if qv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
I:
	if bT == 0 {
		goto J
	}
	qw = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qw {
		goto J
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = qx
	if qx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
J:
	if bK == 0 {
		goto K
	}
	qy = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < qy {
		goto K
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = qz
	if qz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
K:
	if bL == 0 {
		goto L
	}
	qA = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < qA {
		goto L
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qB
	if qB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
L:
	if bW == 0 {
		goto M
	}
	qC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < qC {
		goto M
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = qD
	if qD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
M:
	if bV == 0 {
		goto N
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < qE {
		goto N
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = qF
	if qF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
N:
	if bM == 0 {
		goto O
	}
	qG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qG {
		goto O
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qH
	if qH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
O:
	if bU == 0 {
		goto P
	}
	qI = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < qI {
		goto P
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = qJ
	if qJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
P:
	if bO == 0 {
		goto Q
	}
	qK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qK {
		goto Q
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = qL
	if qL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
Q:
	if bP == 0 {
		goto R
	}
	qM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < qM {
		goto R
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qN
	if qN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
R:
	if bQ == 0 {
		goto S
	}
	qO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qO {
		goto S
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qP
	if qP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
S:
	if bR == 0 {
		goto T
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qQ {
		goto T
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qR
	if qR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
T:
	if bS == 0 {
		goto U
	}
	qS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qS {
		goto U
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = qT
	if qT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
U:
	if bN == 0 {
		goto V
	}
	qU = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < qU {
		goto V
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = qV
	if qV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
V:
	if bG == 0 {
		fc = bF
		fd = bH
		goto r
	}
	qW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qW {
		fc = bF
		fd = bH
		goto r
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qX
	if qX != 0 {
		fc = bF
		fd = bH
		goto r
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	fc = bF
	fd = bH
	goto r
s:
	qn = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < qn {
		W = dO
		X = dP
		ax = dQ
		Y = dR
		Z = dS
		aa = dT
		ab = dU
		ac = dV
		ad = dW
		ae = dX
		af = dY
		ag = dZ
		ah = d0
		ai = d1
		aj = d2
		ak = d3
		al = d4
		am = d5
		an = d6
		goto b
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = qo
	if qo != 0 {
		W = dO
		X = dP
		ax = dQ
		Y = dR
		Z = dS
		aa = dT
		ab = dU
		ac = dV
		ad = dW
		ae = dX
		af = dY
		ag = dZ
		ah = d0
		ai = d1
		aj = d2
		ak = d3
		al = d4
		am = d5
		an = d6
		goto b
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	W = dO
	X = dP
	ax = dQ
	Y = dR
	Z = dS
	aa = dT
	ab = dU
	ac = dV
	ad = dW
	ae = dX
	af = dY
	ag = dZ
	ah = d0
	ai = d1
	aj = d2
	ak = d3
	al = d4
	am = d5
	an = d6
	goto b
k:
	if dN == 0 {
		W = du
		X = dv
		ax = dw
		Y = dx
		Z = dy
		aa = dz
		ab = dA
		ac = dB
		ad = dC
		ae = dD
		af = dE
		ag = dF
		ah = dG
		ai = dH
		aj = dI
		ak = dJ
		al = dK
		am = dL
		an = dM
		goto b
	}
	dO = du
	dP = dv
	dQ = dw
	dR = dx
	dS = dy
	dT = dz
	dU = dA
	dV = dB
	dW = dC
	dX = dD
	dY = dE
	dZ = dF
	d0 = dG
	d1 = dH
	d2 = dI
	d3 = dJ
	d4 = dK
	d5 = dL
	d6 = dM
	d7 = dN
	goto s
t:
	ql = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ql {
		du = c9
		dv = da
		dw = db
		dx = dc
		dy = dd
		dz = de
		dA = df
		dB = dg
		dC = dh
		dD = di
		dE = dj
		dF = dk
		dG = dl
		dH = dm
		dI = do
		dJ = dp
		dK = dq
		dL = dr
		dM = ds
		dN = dt
		goto k
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = qm
	if qm != 0 {
		du = c9
		dv = da
		dw = db
		dx = dc
		dy = dd
		dz = de
		dA = df
		dB = dg
		dC = dh
		dD = di
		dE = dj
		dF = dk
		dG = dl
		dH = dm
		dI = do
		dJ = dp
		dK = dq
		dL = dr
		dM = ds
		dN = dt
		goto k
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	du = c9
	dv = da
	dw = db
	dx = dc
	dy = dd
	dz = de
	dA = df
	dB = dg
	dC = dh
	dD = di
	dE = dj
	dF = dk
	dG = dl
	dH = dm
	dI = do
	dJ = dp
	dK = dq
	dL = dr
	dM = ds
	dN = dt
	goto k
e:
	ik = 0
	if bk == ik {
		du = b
		dv = ik
		dw = a8
		dx = a9
		dy = ba
		dz = bb
		dA = bc
		dB = bd
		dC = be
		dD = bf
		dE = bg
		dF = bh
		dG = bi
		dH = bj
		dI = bl
		dJ = bm
		dK = bn
		dL = bo
		dM = bp
		dN = bq
		goto k
	}
	c9 = b
	da = ik
	db = a8
	dc = a9
	dd = ba
	de = bb
	df = bc
	dg = bd
	dh = be
	di = bf
	dj = bg
	dk = bh
	dl = bi
	dm = bj
	dn = bk
	do = bl
	dp = bm
	dq = bn
	dr = bo
	ds = bp
	dt = bq
	goto t
aF:
	m.Env.X_Py_Dealloc(m, p2)
	a = m.M
	a8 = p4
	a9 = p5
	ba = p6
	bb = p7
	bc = p8
	bd = qb
	be = qj
	bf = qc
	bg = qd
	bh = qe
	bi = qf
	bj = qk
	bk = qg
	bl = qh
	bm = qi
	bn = qa
	bo = p9
	bp = p3
	bq = p1
	goto e
u:
	pZ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < pZ {
		a8 = cQ
		a9 = cR
		ba = cS
		bb = cT
		bc = cU
		bd = cV
		be = cW
		bf = cX
		bg = cY
		bh = cZ
		bi = c0
		bj = c1
		bk = c2
		bl = c3
		bm = c4
		bn = c5
		bo = c6
		bp = c7
		bq = c8
		goto e
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = p0
	if p0 != 0 {
		a8 = cQ
		a9 = cR
		ba = cS
		bb = cT
		bc = cU
		bd = cV
		be = cW
		bf = cX
		bg = cY
		bh = cZ
		bi = c0
		bj = c1
		bk = c2
		bl = c3
		bm = c4
		bn = c5
		bo = c6
		bp = c7
		bq = c8
		goto e
	}
	p1 = c8
	p2 = cP
	p3 = c7
	p4 = cQ
	p5 = cR
	p6 = cS
	p7 = cT
	p8 = cU
	p9 = c6
	qa = c5
	qb = cV
	qc = cX
	qd = cY
	qe = cZ
	qf = c0
	qg = c2
	qh = c3
	qi = c4
	qj = cW
	qk = c1
	goto aF
aG:
	if hZ == 0 {
		a8 = h0
		a9 = h1
		ba = h2
		bb = h3
		bc = h4
		bd = h5
		be = h6
		bf = h7
		bg = h8
		bh = h9
		bi = ia
		bj = ib
		bk = ic
		bl = id
		bm = ie
		bn = ig
		bo = ih
		bp = ii
		bq = ij
		goto e
	}
	cP = hZ
	cQ = h0
	cR = h1
	cS = h2
	cT = h3
	cU = h4
	cV = h5
	cW = h6
	cX = h7
	cY = h8
	cZ = h9
	c0 = ia
	c1 = ib
	c2 = ic
	c3 = id
	c4 = ie
	c5 = ig
	c6 = ih
	c7 = ii
	c8 = ij
	goto u
W:
	pX = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < pX {
		goto aH
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = pY
	if pY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
aH:
	hZ = hF
	h0 = hG
	h1 = hH
	h2 = hI
	h3 = hJ
	h4 = hK
	h5 = hL
	h6 = hY
	h7 = hM
	h8 = hN
	h9 = hO
	ia = hP
	ib = hQ
	ic = hR
	id = hS
	ie = hT
	ig = hU
	ih = hV
	ii = hW
	ij = hX
	goto aG
aI:
	eR = 0
	if hm == eR {
		hZ = hn
		h0 = ho
		h1 = hp
		h2 = hq
		h3 = hr
		h4 = hs
		h5 = ht
		h6 = eR
		h7 = hu
		h8 = hv
		h9 = hw
		ia = hx
		ib = hy
		ic = hz
		id = hA
		ie = hB
		ig = hC
		ih = hD
		ii = hE
		ij = eR
		goto aG
	}
	eS = hm
	hF = hn
	hG = ho
	hH = hp
	hI = hq
	hJ = hr
	hK = hs
	hL = ht
	hM = hu
	hN = hv
	hO = hw
	hP = hx
	hQ = hy
	hR = hz
	hS = hA
	hT = hB
	hU = hC
	hV = hD
	hW = hE
	hX = eR
	hY = eR
	goto W
g:
	pV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < pV {
		goto aJ
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = pW
	if pW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aJ:
	hm = cw
	hn = cx
	ho = cz
	hp = cA
	hq = cB
	hr = cC
	hs = cD
	ht = cG
	hu = cI
	hv = cJ
	hw = cK
	hx = cL
	hy = cM
	hz = cN
	hA = cO
	hB = cH
	hC = cF
	hD = cE
	hE = cy
	goto aI
cN:
	ir = 0
	is = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if ir <= is {
		fU = is
		goto cO
	}
	B = 0
	cw = B
	a7 = ao
	cx = B
	cy = ir
	cz = 128
	cA = B
	cB = B
	cC = B
	cD = B
	cE = B
	cF = B
	cG = B
	cH = B
	cI = B
	cJ = B
	cK = B
	cL = B
	cM = B
	cN = B
	cO = B
	goto g
cR:
	rb = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[200])))
	ix = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < ix {
		br = fX
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = ix + 1
	rc = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[200])))
	br = rd
cS:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		G = 0
		W = b
		X = d8
		ax = 135
		Y = aT
		Z = h
		aa = G
		ab = G
		ac = G
		ad = G
		ae = G
		af = G
		ag = G
		ah = G
		ai = G
		aj = br
		ak = G
		al = G
		am = G
		an = aS
		goto b
	}
	re = m.G10
	iy = *(*int32)(unsafe.Add(a, uint32(re)))
	if 1073741823 < iy {
		goto cT
	}
	rf = m.G10
	*(*int32)(unsafe.Add(a, uint32(rf))) = iy + 1
cT:
	iz = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[201])))
	fY = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[202])))
	rh = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	d9 = m.Env.X_PyDict_GetItem_KnownHash(m, rg, fY, rh)
	a = m.M
	if d9 == 0 {
		goto cU
	}
	iA = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iA {
		ay = d9
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iA + 1
	ay = d9
aK:
	rn = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[203])))
	ro = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(ro)+72))
	if iE == 0 {
		goto cV
	}
	rp = m.T0[iE].(func(*base.Module, int32, int32) int32)(m, ay, iD)
	a = m.M
	az = rp
cW:
	rr = m.G10
	if az != 0 {
		goto cX
	}
	H = 0
	cP = ay
	cQ = 138
	cR = aT
	cS = h
	cT = i
	cU = rr
	cV = H
	cW = H
	cX = H
	cY = H
	cZ = H
	c0 = H
	c1 = H
	c2 = H
	c3 = br
	c4 = H
	c5 = H
	c6 = H
	c7 = aS
	c8 = H
	goto u
X:
	aw = 0
	W = b
	X = hk
	ax = 138
	Y = aT
	Z = h
	aa = i
	ab = hl
	ac = aw
	ad = aw
	ae = aw
	af = aw
	ag = aw
	ah = aw
	ai = aw
	aj = br
	ak = aw
	al = aw
	am = aw
	an = aS
	goto b
cU:
	iB = m.Env.PyErr_Occurred(m)
	a = m.M
	if iB == 0 {
		goto cY
	}
	ri = m.G18
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = m.G10
	rl = m.Env.PyErr_GivenExceptionMatches(m, iB, rj)
	a = m.M
	if rl == 0 {
		hk = d8
		hl = rk
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	rm = m.G10
	iC = Fn7753(m, fY)
	a = m.M
	if iC == 0 {
		hk = d8
		hl = rm
		goto X
	}
	ay = iC
	goto aK
cV:
	rq = m.Env.PyObject_GetAttr(m, ay, iD)
	a = m.M
	az = rq
	goto cW
cX:
	iF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iF {
		goto aL
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iG
	if iG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aL:
	rs = *(*int32)(unsafe.Add(a, uint32(az)+4))
	rt = m.G23
	if rs == rt {
		goto cZ
	}
	iL = b + 116
	bX = 0
	ea = az
	iM = -2147483647
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	iN = 0
	I = Fn7744(m, ea, iL, iM, iN)
	a = m.M
	if bX == iN {
		goto Y
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iO {
		goto Y
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iP
	if iP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
Y:
	iQ = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < iQ {
		goto aM
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = iR
	if iR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
aM:
	ru = m.G10
	if I != 0 {
		goto c1
	}
	hk = 0
	hl = ru
	goto X
cZ:
	fZ = *(*int32)(unsafe.Add(a, uint32(az)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < iH {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = iH + 1
c2:
	iI = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < iI {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = iI + 1
c3:
	iJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iJ {
		goto aN
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iK
	if iK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aN:
	iL = b + 112
	bX = f0
	ea = fZ
	iM = 2
	goto c0
c1:
	iS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	rv = m.G31
	if iS == rv {
		goto c4
	}
	rw = m.G32
	if iS != rw {
		goto c5
	}
c4:
	iT = *(*int32)(unsafe.Add(a, uint32(I)))
	if iT <= 1073741823 {
		goto c6
	}
	x = I
	fi = 0
	eb = 0
Z:
	fj = b + 116
	rB = m.G10
	aU = 0
	d = aS
	c = aT
	e = rB
	u = aU
	j = aU
	g = aU
	f = aU
	q = aU
	v = aU
	y = aU
	fk = aU
	k = br
	aA = fi
aa:
	if eb != 0 {
		goto c7
	}
	rC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	rD = m.G31
	i0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if rC != rD {
		goto c8
	}
	if i0 <= aA {
		goto v
	}
	rE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(rE+aA<<2)))
	i1 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if i1 < 1073741824 {
		i3 = i1
		f4 = f2
		goto aO
	}
	f5 = f2
aP:
	o = f5
	fB = aA + 1
c9:
	if y == 0 {
		goto ab
	}
	lH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lH {
		goto ab
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lI
	if lI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	lJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lJ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = lJ + 1
da:
	lK = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tr
	ts = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	C = m.Env.PyObject_VectorcallMethod(m, ts, b+112, int32(-2147483646), int32(0))
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lL {
		goto aQ
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lM
	if lM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aQ:
	if C != 0 {
		goto db
	}
	ey = 0
	c9 = b
	da = ey
	db = 139
	dc = c
	dd = h
	de = i
	df = e
	dg = u
	dh = ey
	di = j
	dj = g
	dk = f
	dl = ey
	dm = ey
	dn = x
	do = k
	dp = q
	dq = v
	dr = o
	ds = d
	dt = ey
	goto t
aR:
	if 1073741823 < f1 {
		x = ff
		fi = fg
		eb = fh
		goto Z
	}
	iZ = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iZ
	if iZ != 0 {
		x = ff
		fi = fg
		eb = fh
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = ff
	fi = fg
	eb = fh
	goto Z
c5:
	iW = 138
	iX = 0
	rx = m.G10
	fe = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if fe != 0 {
		goto dc
	}
	O = 0
	cw = O
	a7 = I
	cx = O
	cy = aS
	cz = iW
	cA = aT
	cB = h
	cC = i
	cD = rx
	cE = iX
	cF = O
	cG = O
	cH = O
	cI = O
	cJ = O
	cK = O
	cL = O
	cM = O
	cN = O
	cO = br
	goto g
c6:
	iU = iT + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = iU
	iV = 0
	f1 = iU
	ff = I
	fg = iV
	fh = iV
	goto aR
dc:
	ry = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(ry)+112))
	rz = m.G10
	if iY == 0 {
		ap = 0
		cw = ap
		a7 = I
		cx = ap
		cy = aS
		cz = iW
		cA = aT
		cB = h
		cC = i
		cD = rz
		cE = iX
		cF = ap
		cG = ap
		cH = ap
		cI = ap
		cJ = ap
		cK = ap
		cL = ap
		cM = ap
		cN = fe
		cO = br
		goto g
	}
	rA = *(*int32)(unsafe.Add(a, uint32(I)))
	f1 = rA
	ff = fe
	fg = -1
	fh = iY
	goto aR
h:
	pU = 0
	cw = pU
	a7 = ck
	cx = pU
	cy = cl
	cz = cm
	cA = cn
	cB = h
	cC = i
	cD = e
	cE = o
	cF = co
	cG = cp
	cH = cq
	cI = cr
	cJ = cs
	cK = ct
	cL = cu
	cM = cv
	cN = x
	cO = k
	goto g
ac:
	ck = C
	cl = d
	cm = hi
	cn = c
	co = v
	cp = u
	cq = q
	cr = j
	cs = g
	ct = f
	cu = hj
	cv = 0
	goto h
aS:
	pP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pP {
		goto aT
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pQ
	if pQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aT:
	w8 = Fn7977(m)
	a = m.M
	if w8 != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pO
	pR = m.G1
	if by != 0 {
		goto de
	}
	pS = 20997
df:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pR + pS
	w9 = m.G26
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = m.Env.PyErr_Format(m, xa, pR+42843, b+48)
	a = m.M
dd:
	pT = 0
	hm = by
	hn = pT
	ho = 139
	hp = c
	hq = h
	hr = i
	hs = e
	ht = u
	hu = j
	hv = g
	hw = f
	hx = 0
	hy = pT
	hz = x
	hA = k
	hB = q
	hC = v
	hD = o
	hE = d
	goto aI
aU:
	eS = pD
	hF = pE
	hG = pF
	hH = c
	hI = h
	hJ = i
	hK = e
	hL = pG
	hM = pH
	hN = g
	hO = f
	hP = pI
	hQ = pJ
	hR = x
	hS = k
	hT = pK
	hU = pL
	hV = o
	hW = d
	hX = pM
	hY = pN
	goto W
aV:
	pC = 0
	a8 = pr
	a9 = ps
	ba = h
	bb = i
	bc = pt
	bd = pu
	be = pC
	bf = pv
	bg = pw
	bh = px
	bi = py
	bj = pz
	bk = x
	bl = k
	bm = pA
	bn = l
	bo = o
	bp = pB
	bq = pC
	goto e
i:
	pr = ca
	ps = cb
	pt = cc
	pu = cd
	pv = ce
	pw = cf
	px = cg
	py = ch
	pz = 0
	pA = ci
	pB = cj
	goto aV
ad:
	ca = hg
	cb = c
	cc = e
	cd = n
	ce = j
	cf = g
	cg = f
	ch = hh
	ci = q
	cj = d
	goto i
aW:
	hg = 141
	hh = pq
	goto ad
aX:
	ck = ph
	cl = pi
	cm = pj
	cn = pk
	co = l
	cp = n
	cq = pl
	cr = pm
	cs = pn
	ct = po
	cu = 0
	cv = pp
	goto h
aY:
	ph = pg
	pi = d
	pj = 141
	pk = c
	pl = q
	pm = j
	pn = g
	po = f
	pp = mn
	goto aX
ae:
	o7 = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w3
	w4 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w4
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	w5 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	o8 = 25
	o9 = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	eQ = Fn7944(m, b+164, 3, w5+o8, o9<<(uint(o8)%32)>>31+int32(uint32(o9)>>2)&7)
	a = m.M
	if eQ == 0 {
		pg = aR
		goto aY
	}
	pa = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < pa {
		goto aZ
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = pb
	if pb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aZ:
	pc = 0
	w6 = m.G37
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	Fn7781(m, w7, eQ, pc)
	a = m.M
	pd = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < pd {
		pq = pc
		goto aW
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = pe
	pf = 141
	a6 = 0
	if pe != 0 {
		a8 = pf
		a9 = c
		ba = h
		bb = i
		bc = e
		bd = n
		be = a6
		bf = j
		bg = g
		bh = f
		bi = a6
		bj = a6
		bk = x
		bl = k
		bm = q
		bn = l
		bo = o
		bp = d
		bq = a6
		goto e
	}
	p1 = a6
	p2 = eQ
	p3 = d
	p4 = pf
	p5 = c
	p6 = h
	p7 = i
	p8 = e
	p9 = o
	qa = l
	qb = n
	qc = j
	qd = g
	qe = f
	qf = a6
	qg = x
	qh = k
	qi = q
	qj = a6
	qk = a6
	goto aF
a0:
	hg = 142
	hh = gK
	goto ad
a1:
	hf = 0
	cP = oZ
	cQ = o0
	cR = c
	cS = h
	cT = i
	cU = e
	cV = n
	cW = hf
	cX = o1
	cY = o2
	cZ = o3
	c0 = o4
	c1 = hf
	c2 = x
	c3 = k
	c4 = o5
	c5 = l
	c6 = o
	c7 = o6
	c8 = hf
	goto u
a2:
	ck = bz
	cl = d
	cm = 144
	cn = c
	co = l
	cp = n
	cq = r
	cr = j
	cs = g
	ct = f
	cu = mJ
	cv = 0
	goto h
a3:
	ca = oX
	cb = c
	cc = e
	cd = n
	ce = t
	cf = g
	cg = f
	ch = oY
	ci = r
	cj = d
	goto i
af:
	oX = 147
	oY = he
	goto a3
w:
	ca = fO
	cb = fP
	cc = fQ
	cd = n
	ce = t
	cf = s
	cg = fR
	ch = fS
	ci = r
	cj = fT
	goto i
c:
	fO = a2
	fP = a3
	fQ = e
	fR = a4
	fS = a5
	fT = a1
	goto w
a4:
	ck = oS
	cl = oT
	cm = oU
	cn = oV
	co = l
	cp = n
	cq = r
	cr = t
	cs = s
	ct = p
	cu = oW
	cv = 0
	goto h
ag:
	oS = hc
	oT = D
	oU = hd
	oV = L
	oW = 0
	goto a4
dg:
	ph = z
	pi = D
	pj = oQ
	pk = L
	pl = r
	pm = t
	pn = s
	po = p
	pp = oR
	goto aX
a5:
	lG = 0
	c9 = b
	da = lB
	db = lC
	dc = c
	dd = h
	de = i
	df = e
	dg = u
	dh = lD
	di = j
	dj = g
	dk = f
	dl = lG
	dm = lG
	dn = lE
	do = k
	dp = q
	dq = v
	dr = y
	ds = d
	dt = lF
	goto t
j:
	lA = 0
	lB = lA
	lC = b4
	lD = lA
	lE = b5
	lF = b6
	goto a5
v:
	i6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < i6 {
		goto a6
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = i7
	if i7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a6:
	rI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if rI == 0 {
		goto dh
	}
	aV = m.Env.PySequence_List(m, h)
	a = m.M
	if aV != 0 {
		goto di
	}
	i8 = 0
	S = i8
	T = 170
	U = i8
a:
	lm = 0
	W = b
	X = S
	ax = T
	Y = c
	Z = h
	aa = i
	ab = e
	ac = u
	ad = U
	ae = j
	af = g
	ag = f
	ah = lm
	ai = lm
	aj = k
	ak = q
	al = v
	am = y
	an = d
	goto b
c7:
	i4 = m.T0[eb].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if i4 != 0 {
		o = i4
		fB = aA
		goto c9
	}
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 == 0 {
		goto v
	}
	rF = m.G27
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = Fn7782(m, i5, rG)
	a = m.M
	if rH != 0 {
		goto dj
	}
	b4 = 138
	b5 = x
	b6 = 0
	goto j
aO:
	*(*int32)(unsafe.Add(a, uint32(f4))) = i3 + 1
	f5 = f4
	goto aP
c8:
	if i0 <= aA {
		goto v
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(x+16+aA<<2)))
	i2 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < i2 {
		f5 = f3
		goto aP
	}
	i3 = i2
	f4 = f3
	goto aO
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ah:
	gA = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = tk
	tl = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = tl
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	ln = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	tm = *(*int32)(unsafe.Add(a, uint32(P)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	to = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fz = 31
	gB = 25
	gC = 2
	gD = 7
	lo = *(*int32)(unsafe.Add(a, uint32(P)+16))
	lp = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	ev = Fn7944(m, b+112, 6, tm+tn+to+fz, ln<<(uint(gB)%32)>>(uint(fz)%32)+int32(uint32(ln)>>(uint(gC)%32))&gD|(lo<<(uint(gB)%32)>>(uint(fz)%32)+int32(uint32(lo)>>(uint(gC)%32))&gD)|(lp<<(uint(gB)%32)>>(uint(fz)%32)+int32(uint32(lp)>>(uint(gC)%32))&gD))
	a = m.M
	if ev != 0 {
		goto dk
	}
	cw = aG
	a7 = P
	cx = Q
	cy = d
	cz = 172
	cA = c
	cB = h
	cC = i
	cD = e
	cE = y
	cF = v
	cG = u
	cH = q
	cI = j
	cJ = g
	cK = f
	cL = bs
	cM = bt
	cN = 0
	cO = k
	goto g
dh:
	if fU != 0 {
		goto dl
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(jo)+56))
	if gb == 0 {
		goto a7
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if r5 == 0 {
		goto a7
	}
	jp = 0
	jq = m.G5
	ec = m.Env.PySlice_New(m, k, jq, jq)
	a = m.M
	if ec == jp {
		goto a8
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	A = m.T0[r6].(func(*base.Module, int32, int32) int32)(m, l0, ec)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jr {
		goto a9
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = js
	if js != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
a9:
	if A == 0 {
		goto a8
	}
	jt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jt {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jt + 1
dm:
	ju = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	fm = 0
	aq = m.Env.PyObject_VectorcallMethod(m, r8, b+112, int32(-2147483646), fm)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jv {
		goto ba
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jw
	if jw != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ba:
	if aq != 0 {
		goto dn
	}
	S = fm
	T = 177
	U = A
	goto a
di:
	f6 = 0
	i9 = 170
	rJ = m.Env.PyList_Sort(m, aV)
	a = m.M
	if rJ < f6 {
		b4 = i9
		b5 = aV
		b6 = f6
		goto j
	}
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[213])))
	bs = m.Env.PyUnicode_Join(m, rL, aV)
	a = m.M
	if bs == 0 {
		b4 = i9
		b5 = aV
		b6 = f6
		goto j
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ja {
		goto bb
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jb
	if jb != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bb:
	jc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if jc == -1 {
		f7 = 0
		W = b
		X = f7
		ax = 171
		Y = c
		Z = h
		aa = i
		ab = e
		ac = u
		ad = f7
		ae = j
		af = g
		ag = f
		ah = bs
		ai = f7
		aj = k
		ak = q
		al = v
		am = y
		an = d
		goto b
	}
	if jc < 2 {
		goto do
	}
	jd = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[214])))
	je = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741824 <= je {
		bt = f8
		goto bc
	}
	jh = je
	ji = jd + 903192
	jj = f8
dp:
	*(*int32)(unsafe.Add(a, uint32(jj))) = jh + 1
	rM = *(*int32)(unsafe.Add(a, uint32(ji)))
	bt = rM
bc:
	rN = m.G5
	if bt != rN {
		P = bt
		goto dq
	}
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[215])))
	P = rP
dq:
	jk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jk {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = jk + 1
dr:
	rQ = m.G5
	if bs != rQ {
		Q = bs
		goto ds
	}
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[215])))
	Q = rS
ds:
	jl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jl {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = jl + 1
dt:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rT = m.G14
	if ga != rT {
		goto du
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jm {
		aG = l0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jm + 1
	aG = l0
	goto ah
do:
	jf = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[199])))
	jg = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < jg {
		bt = f9
		goto bc
	}
	jh = jg
	ji = jf + 901788
	jj = f9
	goto dp
du:
	rU = m.G12
	if ga != rU {
		goto dv
	}
	rV = m.G12
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+44))
	rX = m.T0[rW].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fl = rX
bd:
	if fl != 0 {
		aG = fl
		goto ah
	}
	jn = 0
	cw = jn
	a7 = P
	cx = Q
	cy = d
	cz = 172
	cA = c
	cB = h
	cC = i
	cD = e
	cE = y
	cF = v
	cG = u
	cH = q
	cI = j
	cJ = g
	cK = f
	cL = bs
	cM = bt
	cN = jn
	cO = k
	goto g
dv:
	rY = m.G34
	if ga == rY {
		rZ = m.G34
		r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+44))
		r1 = m.T0[r0].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		fl = r1
		goto bd
	}
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[216])))
	r4 = m.Env.PyObject_Format(m, l0, r3)
	a = m.M
	fl = r4
	goto bd
a8:
	S = jp
	T = 176
	U = 0
	goto a
ai:
	ll = 0
	dO = b
	dP = ll
	dQ = gu
	dR = gv
	dS = h
	dT = i
	dU = e
	dV = u
	dW = gw
	dX = j
	dY = g
	dZ = f
	d0 = gx
	d1 = ll
	d2 = k
	d3 = q
	d4 = v
	d5 = y
	d6 = gy
	d7 = gz
	goto s
be:
	gu = lh
	gv = c
	gw = li
	gx = lj
	gy = d
	gz = lk
	goto ai
l:
	lg = m.G1
	Fn7746(m, lg+43608, eu, lg+2212)
	a = m.M
	gt = 0
	eT = b
	eU = es
	eV = gt
	eW = et
	eX = h
	eY = i
	eZ = e
	e0 = u
	e1 = as
	e2 = j
	e3 = g
	e4 = f
	e5 = gt
	e6 = gt
	e7 = k
	e8 = q
	e9 = v
	fa = y
	fb = R
	goto aE
aj:
	es = aD
	et = at
	eu = 187
	goto l
bf:
	te = *(*int32)(unsafe.Add(a, uint32(kG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = te
	tf = m.G1
	tg = m.G15
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = m.Env.PyErr_Format(m, th, tf+58385, b+80)
	a = m.M
	es = 0
	et = c
	eu = 183
	goto l
dw:
	lf = ki + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = lf
	if lf != 0 {
		S = gh
		T = fs
		U = ft
		goto a
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
	S = gh
	T = fs
	U = ft
	goto a
m:
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(kG)+56))
	if gk == 0 {
		goto bf
	}
	sS = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	if sS == 0 {
		goto bf
	}
	gl = 0
	kH = 183
	kI = m.G5
	em = m.Env.PySlice_New(m, k, kI, kI)
	a = m.M
	if em == gl {
		es = gl
		et = c
		eu = kH
		goto l
	}
	sT = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	b3 = m.T0[sT].(func(*base.Module, int32, int32) int32)(m, l0, em)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < kJ {
		goto bg
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = kK
	if kK != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bg:
	if b3 == 0 {
		es = gl
		et = c
		eu = kH
		goto l
	}
	kL = 0
	at = Fn7975(m, c, b3, 1)
	a = m.M
	if at != 0 {
		goto dx
	}
	gu = 183
	gv = c
	gw = as
	gx = kL
	gy = R
	gz = b3
	goto ai
bh:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	as = kE
	R = kF
	goto m
bi:
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[217])))
	aX = Fn7743(m, sJ)
	a = m.M
	if aX != 0 {
		goto dy
	}
	S = fm
	T = 179
	U = ar
	goto a
dz:
	kj = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < kj {
		goto bj
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = kk
	if kk != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bj:
	kl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kl {
		goto bk
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = km
	if km != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bk:
	ar = kh
	goto bi
bl:
	gh = 0
	ki = *(*int32)(unsafe.Add(a, uint32(fr)))
	if ki <= 1073741823 {
		goto dw
	}
	S = gh
	T = fs
	U = ft
	goto a
bm:
	j9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < j9 {
		goto bn
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ka
	if ka != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bn:
	if j8 != 0 {
		ar = A
		goto bi
	}
	sC = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[218])))
	sD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if kc == 0 {
		goto dA
	}
	sE = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, A, kb)
	a = m.M
	bv = sE
dB:
	if bv != 0 {
		goto dC
	}
	S = fm
	T = 178
	U = A
	goto a
ak:
	j7 = 0
	S = j7
	T = 181
	U = j7
	goto a
bo:
	b4 = 181
	b5 = j6
	b6 = 0
	goto j
bp:
	sx = *(*int32)(unsafe.Add(a, uint32(jI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = sx
	sy = m.G1
	sz = m.G15
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = m.Env.PyErr_Format(m, sA, sy+58385, b+96)
	a = m.M
	j6 = J
	goto bo
a7:
	ss = *(*int32)(unsafe.Add(a, uint32(jo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ss
	st = m.G1
	su = m.G15
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = m.Env.PyErr_Format(m, sv, st+58385, b+64)
	a = m.M
	j5 = 0
	S = j5
	T = 176
	U = j5
	goto a
dl:
	jA = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[201])))
	gc = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[217])))
	se = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	ed = m.Env.X_PyDict_GetItem_KnownHash(m, sd, gc, se)
	a = m.M
	if ed == 0 {
		goto dD
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < jB {
		aB = ed
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = jB + 1
	aB = ed
bq:
	si = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[219])))
	sj = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(sj)+72))
	if jF == 0 {
		goto dE
	}
	sk = m.T0[jF].(func(*base.Module, int32, int32) int32)(m, aB, jE)
	a = m.M
	J = sk
dF:
	if J != 0 {
		goto dG
	}
	fr = aB
	fs = 181
	ft = 0
	goto bl
dn:
	r9 = m.G9
	if aq == r9 {
		goto br
	}
	sa = m.G10
	if aq == sa {
		goto br
	}
	sb = m.G5
	if aq != sb {
		goto dH
	}
br:
	sc = m.G9
	j8 = base.B2i32(aq == sc)
	goto bm
dH:
	jx = 0
	jy = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if jx <= jy {
		j8 = jy
		goto bm
	}
	jz = 0
	du = b
	dv = jz
	dw = 177
	dx = c
	dy = h
	dz = i
	dA = e
	dB = u
	dC = A
	dD = j
	dE = g
	dF = f
	dG = jz
	dH = jx
	dI = k
	dJ = q
	dK = v
	dL = y
	dM = d
	dN = aq
	goto k
dD:
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC == 0 {
		goto dI
	}
	sf = m.G18
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = m.Env.PyErr_GivenExceptionMatches(m, jC, sg)
	a = m.M
	if sh == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	jD = Fn7753(m, gc)
	a = m.M
	if jD == 0 {
		goto ak
	}
	aB = jD
	goto bq
dE:
	sl = m.Env.PyObject_GetAttr(m, aB, jE)
	a = m.M
	J = sl
	goto dF
dG:
	jG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jG {
		goto bs
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jH
	if jH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bs:
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(jI)+56))
	if gd == 0 {
		goto bp
	}
	sm = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	if sm == 0 {
		goto bp
	}
	ge = 0
	jJ = 181
	jK = m.G5
	ee = m.Env.PySlice_New(m, k, jK, jK)
	a = m.M
	if ee == ge {
		b4 = jJ
		b5 = J
		b6 = ge
		goto j
	}
	sn = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	ef = m.T0[sn].(func(*base.Module, int32, int32) int32)(m, l0, ee)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < jL {
		goto bt
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = jM
	if jM != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
bt:
	if ef == 0 {
		b4 = jJ
		b5 = J
		b6 = ge
		goto j
	}
	so = *(*int32)(unsafe.Add(a, uint32(J)+4))
	sp = m.G23
	if so == sp {
		goto dJ
	}
	aW = 0
	bu = J
	fn = -2147483647
	fo = fj
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aW
	jR = 0
	bY = Fn7744(m, bu, fo, fn, jR)
	a = m.M
	if aW == jR {
		goto am
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jS {
		goto am
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jT
	if jT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
am:
	jU = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < jU {
		goto bu
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = jV
	if jV != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bu:
	jW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jW {
		goto bv
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jX
	if jX != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bv:
	if bY == 0 {
		goto ak
	}
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[220])))
	bZ = m.Env.PyNumber_Add(m, bY, sr)
	a = m.M
	if bZ != 0 {
		goto dK
	}
	fp = 0
	dO = b
	dP = fp
	dQ = 181
	dR = c
	dS = h
	dT = i
	dU = e
	dV = u
	dW = fp
	dX = j
	dY = g
	dZ = f
	d0 = fp
	d1 = fp
	d2 = k
	d3 = q
	d4 = v
	d5 = y
	d6 = d
	d7 = bY
	goto s
dJ:
	eg = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(J)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jN {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = jN + 1
dL:
	jO = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < jO {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = jO + 1
dM:
	gf = 2
	gg = b + 112
	jP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jP {
		aW = eh
		bu = eg
		fn = gf
		fo = gg
		goto al
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jQ
	if jQ != 0 {
		aW = eh
		bu = eg
		fn = gf
		fo = gg
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aW = eh
	bu = eg
	fn = gf
	fo = gg
	goto al
dK:
	jY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jY {
		goto bw
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jZ
	if jZ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bw:
	fq = Fn7975(m, d, bZ, 1)
	a = m.M
	if fq == 0 {
		j6 = bZ
		goto bo
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < j0 {
		goto bx
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j1
	if j1 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bx:
	j2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j2 {
		as = 0
		R = fq
		goto m
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j3
	j4 = 0
	if j3 != 0 {
		as = j4
		R = fq
		goto m
	}
	kE = j4
	kF = fq
	goto bh
dA:
	sF = m.Env.PyObject_GetAttr(m, A, kb)
	a = m.M
	bv = sF
	goto dB
dC:
	kd = 0
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[221])))
	b0 = Fn7783(m, bv, sH, kd)
	a = m.M
	if b0 == 0 {
		lh = 178
		li = A
		lj = kd
		lk = bv
		goto be
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ke {
		goto by
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kf
	if kf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
by:
	kg = 0
	kh = Fn7967(m, b0, kg, kg)
	a = m.M
	if kh != 0 {
		goto dz
	}
	fr = b0
	fs = 178
	ft = A
	goto bl
dy:
	sK = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[219])))
	sL = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(sL)+72))
	if ko == 0 {
		goto dN
	}
	sM = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, aX, kn)
	a = m.M
	aC = sM
dO:
	if aC != 0 {
		goto dP
	}
	kp = 0
	lB = kp
	lC = 179
	lD = ar
	lE = aX
	lF = kp
	goto a5
dN:
	sN = m.Env.PyObject_GetAttr(m, aX, kn)
	a = m.M
	aC = sN
	goto dO
dP:
	kq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kq {
		goto bz
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kr
	if kr != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bz:
	sO = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	sP = m.G23
	if sO == sP {
		goto dQ
	}
	bw = aC
	ek = 0
	fu = -2147483647
	fv = fj
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ek
	b1 = Fn7744(m, bw, fv, fu, 0)
	a = m.M
	Fn7707(m, ek)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kw {
		goto bA
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kx
	if kx != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bA:
	if b1 != 0 {
		goto dR
	}
	S = 0
	T = 179
	U = ar
	goto a
dQ:
	ei = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	ks = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ks {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = ks + 1
dS:
	kt = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < kt {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = kt + 1
dT:
	gi = 2
	gj = b + 112
	ku = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ku {
		bw = ei
		ek = ej
		fu = gi
		fv = gj
		goto an
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kv
	if kv != 0 {
		bw = ei
		ek = ej
		fu = gi
		fv = gj
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	bw = ei
	ek = ej
	fu = gi
	fv = gj
	goto an
dR:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[220])))
	b2 = m.Env.PyNumber_Add(m, b1, sR)
	a = m.M
	if b2 == 0 {
		lh = 179
		li = ar
		lj = 0
		lk = b1
		goto be
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ky {
		goto bB
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = kz
	if kz != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bB:
	fw = Fn7975(m, d, b2, 1)
	a = m.M
	if fw == 0 {
		el = 0
		eS = b2
		hF = el
		hG = 179
		hH = c
		hI = h
		hJ = i
		hK = e
		hL = u
		hM = j
		hN = g
		hO = f
		hP = el
		hQ = el
		hR = el
		hS = k
		hT = q
		hU = v
		hV = y
		hW = d
		hX = el
		hY = ar
		goto W
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kA {
		goto bC
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kB
	if kB != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bC:
	kC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kC {
		as = ar
		R = fw
		goto m
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kD
	if kD != 0 {
		as = ar
		R = fw
		goto m
	}
	kE = ar
	kF = fw
	goto bh
dx:
	kM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kM {
		goto bD
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kN
	if kN != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bD:
	kO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kO {
		goto bE
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kP
	if kP != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bE:
	if fU != 0 {
		goto dU
	}
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[217])))
	aY = Fn7743(m, sV)
	a = m.M
	if aY != 0 {
		goto dV
	}
	es = 0
	et = at
	eu = 186
	goto l
n:
	kV = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[201])))
	gn = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[217])))
	s4 = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	eo = m.Env.X_PyDict_GetItem_KnownHash(m, s3, gn, s4)
	a = m.M
	if eo == 0 {
		goto dW
	}
	kW = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < kW {
		aE = eo
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = kW + 1
	aE = eo
bF:
	s8 = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[222])))
	s9 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if k0 == 0 {
		goto dX
	}
	ta = m.T0[k0].(func(*base.Module, int32, int32) int32)(m, aE, kZ)
	a = m.M
	aF = ta
dY:
	if aF != 0 {
		goto dZ
	}
	dO = b
	dP = aD
	dQ = 187
	dR = at
	dS = h
	dT = i
	dU = e
	dV = u
	dW = as
	dX = j
	dY = g
	dZ = f
	d0 = kL
	d1 = 0
	d2 = k
	d3 = q
	d4 = v
	d5 = y
	d6 = R
	d7 = aE
	goto s
dU:
	s0 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[200])))
	kU = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < kU {
		aD = gm
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = kU + 1
	s1 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[200])))
	aD = s2
	goto n
dV:
	sW = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[223])))
	sX = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if kR == 0 {
		goto d0
	}
	sY = m.T0[kR].(func(*base.Module, int32, int32) int32)(m, aY, kQ)
	a = m.M
	en = sY
d1:
	if en != 0 {
		goto d2
	}
	gu = 186
	gv = at
	gw = as
	gx = 0
	gy = R
	gz = aY
	goto ai
d0:
	sZ = m.Env.PyObject_GetAttr(m, aY, kQ)
	a = m.M
	en = sZ
	goto d1
d2:
	kS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kS {
		aD = en
		goto n
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kT
	if kT != 0 {
		aD = en
		goto n
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aD = en
	goto n
dW:
	kX = m.Env.PyErr_Occurred(m)
	a = m.M
	if kX == 0 {
		goto d3
	}
	s5 = m.G18
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_GivenExceptionMatches(m, kX, s6)
	a = m.M
	if s7 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	kY = Fn7753(m, gn)
	a = m.M
	if kY == 0 {
		goto aj
	}
	aE = kY
	goto bF
dX:
	tb = m.Env.PyObject_GetAttr(m, aE, kZ)
	a = m.M
	aF = tb
	goto dY
dZ:
	k1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < k1 {
		goto bG
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = k2
	if k2 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bG:
	tc = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	td = m.G23
	if tc == td {
		goto d4
	}
	aZ = 0
	bx = aF
	fx = fj
	fy = -2147483646
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	k7 = 0
	gr = Fn7744(m, bx, fx, fy, k7)
	a = m.M
	if aZ == k7 {
		goto ap
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < k8 {
		goto ap
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = k9
	if k9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ap:
	la = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < la {
		goto bH
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = lb
	if lb != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bH:
	if gr == 0 {
		goto aj
	}
	er = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if er != 0 {
		goto d5
	}
	gs = 0
	c9 = b
	da = aD
	db = 187
	dc = at
	dd = h
	de = i
	df = e
	dg = u
	dh = as
	di = j
	dj = g
	dk = f
	dl = gs
	dm = gs
	dn = gr
	do = k
	dp = q
	dq = v
	dr = y
	ds = R
	dt = gs
	goto t
d4:
	ep = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	k3 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < k3 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = k3 + 1
d6:
	k4 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < k4 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = k4 + 1
d7:
	gp = 3
	gq = b + 112
	k5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k5 {
		aZ = eq
		bx = ep
		fx = gq
		fy = gp
		goto ao
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = k6
	if k6 != 0 {
		aZ = eq
		bx = ep
		fx = gq
		fy = gp
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aZ = eq
	bx = ep
	fx = gq
	fy = gp
	goto ao
d5:
	*(*int32)(unsafe.Add(a, uint32(er)+16)) = gr
	lc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lc {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = lc + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(er)+20)) = at
	ld = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ld {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ld + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(er)+24)) = i
	le = 0
	eT = b
	eU = aD
	eV = er
	eW = at
	eX = h
	eY = i
	eZ = e
	e0 = u
	e1 = as
	e2 = j
	e3 = g
	e4 = f
	e5 = le
	e6 = le
	e7 = k
	e8 = q
	e9 = v
	fa = y
	fb = R
	goto aE
dk:
	lq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lq {
		goto bI
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lr
	if lr != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bI:
	ls = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ls {
		goto bJ
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lt
	if lt != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bJ:
	lu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lu {
		goto bK
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lv
	if lv != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bK:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ev
	tp = m.G26
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	ew = Fn7744(m, tq, b+108, -2147483647, gE)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < lw {
		goto bL
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = lx
	if lx != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
bL:
	if ew == 0 {
		fA = gE
		goto aq
	}
	ex = 0
	Fn7781(m, ew, ex, ex)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ly {
		fA = ex
		goto aq
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = lz
	if lz != 0 {
		fA = ex
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	fA = ex
aq:
	W = b
	X = fA
	ax = 172
	Y = c
	Z = h
	aa = i
	ab = e
	ac = u
	ad = 0
	ae = j
	af = g
	ag = f
	ah = bs
	ai = bt
	aj = k
	ak = q
	al = v
	am = y
	an = d
	goto b
db:
	lN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	tt = m.G32
	if lN == tt {
		goto ea
	}
	tu = m.G31
	if lN != tu {
		goto eb
	}
	lO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if lO != 2 {
		ez = lO
		goto bM
	}
	lP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(lP)))
	lQ = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lQ {
		lR = lP
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = lQ + 1
	tv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	lR = tv
ec:
	gF = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(gF)))
	if lS <= 1073741823 {
		gI = gF
		lZ = fC
		l1 = lS
		goto bN
	}
	eA = gF
	eB = fC
bO:
	l2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < l2 {
		F = eA
		l = eB
		goto x
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = l3
	if l3 == 0 {
		ma = C
		mb = eA
		mc = eB
		goto bP
	}
	F = eA
	l = eB
x:
	if v == 0 {
		goto ar
	}
	md = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < md {
		goto ar
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = me
	if me != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	if u == 0 {
		goto as
	}
	mf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < mf {
		goto as
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = mg
	if mg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	mh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mh {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = mh + 1
ed:
	mi = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tG
	tH = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	n = m.Env.PyObject_VectorcallMethod(m, tH, b+112, int32(-2147483646), int32(0))
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mj {
		goto bQ
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mk
	if mk != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bQ:
	gK = 0
	if n != 0 {
		goto ee
	}
	ca = 140
	cb = c
	cc = e
	cd = F
	ce = j
	cf = g
	cg = f
	ch = gK
	ci = q
	cj = d
	goto i
bP:
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
	F = mb
	l = mc
	goto x
ef:
	l4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < l4 {
		goto bR
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = l5
	if l5 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bR:
	tD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(tD)+112))
	by = m.T0[gJ].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if by != 0 {
		goto eg
	}
	pO = 0
	goto aS
bS:
	hi = 139
	hj = 0
	goto ac
eb:
	K = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if K != 0 {
		goto ef
	}
	goto bS
bN:
	*(*int32)(unsafe.Add(a, uint32(gI))) = l1 + 1
	eA = gI
	eB = lZ
	goto bO
eh:
	fD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	lX = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < lX {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lX + 1
ei:
	gH = *(*int32)(unsafe.Add(a, uint32(C)+20))
	lY = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741824 <= lY {
		eA = gH
		eB = fD
		goto bO
	}
	gI = gH
	lZ = fD
	l1 = lY
	goto bN
bM:
	if ez < 3 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	tw = m.G1
	tx = m.G26
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = m.Env.PyErr_Format(m, ty, tw+99663, b+16)
	a = m.M
	goto bS
ea:
	lT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if lT == 2 {
		goto eh
	}
	ez = lT
	goto bM
ej:
	gG = 0
	lU = 139
	if ez < gG {
		hi = lU
		hj = gG
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ez
	lV = m.G1
	if ez == 1 {
		goto ek
	}
	lW = 20997
el:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lV + lW
	tA = m.G26
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = m.Env.PyErr_Format(m, tB, lV+42843, b+32)
	a = m.M
	hi = lU
	hj = gG
	goto ac
ek:
	lW = 100125
	goto el
eg:
	eC = m.T0[gJ].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if eC == 0 {
		pO = 1
		goto aS
	}
	l6 = 0
	tE = m.T0[gJ].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	tF = Fn7976(m, tE, 2)
	a = m.M
	if !(l6 <= tF) {
		l7 = 0
		pD = by
		pE = eC
		pF = 139
		pG = u
		pH = j
		pI = l7
		pJ = l7
		pK = q
		pL = v
		pM = K
		pN = l6
		goto aU
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < l8 {
		F = eC
		l = by
		goto x
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = l9
	if l9 != 0 {
		F = eC
		l = by
		goto x
	}
	ma = K
	mb = eC
	mc = by
	goto bP
ee:
	ml = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ml {
		goto bT
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mm
	if mm != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bT:
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[226])))
	if tJ == 0 {
		goto bU
	}
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[227])))
	b7 = Fn7743(m, tL)
	a = m.M
	if b7 == 0 {
		pq = gK
		goto aW
	}
	mn = 0
	mo = m.Env.PySequence_Contains(m, b7, n)
	a = m.M
	if mo < mn {
		pg = b7
		goto aY
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mp {
		goto bV
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mq
	if mq != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bV:
	if mo == 1 {
		goto bU
	}
	gL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	tM = m.G14
	if gL != tM {
		goto em
	}
	mr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mr {
		aR = n
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = mr + 1
	aR = n
	goto ae
bU:
	ms = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[201])))
	gM = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[227])))
	tZ = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	eD = m.Env.X_PyDict_GetItem_KnownHash(m, tY, gM, tZ)
	a = m.M
	if eD == 0 {
		goto en
	}
	mt = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < mt {
		au = eD
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = mt + 1
	au = eD
bW:
	mw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+52))
	my = *(*int32)(unsafe.Add(a, uint32(mw)+56))
	if my == 0 {
		goto bX
	}
	mz = *(*int32)(unsafe.Add(a, uint32(my)+4))
	if mz == 0 {
		goto bX
	}
	t3 = m.T0[mz].(func(*base.Module, int32, int32) int32)(m, au, n)
	a = m.M
	r = t3
bY:
	if r != 0 {
		goto eo
	}
	oZ = au
	o0 = 142
	o1 = j
	o2 = g
	o3 = f
	o4 = 0
	o5 = q
	o6 = d
	goto a1
em:
	tN = m.G12
	if gL != tN {
		goto ep
	}
	tO = m.G12
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+44))
	tQ = m.T0[tP].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fE = tQ
bZ:
	if fE != 0 {
		aR = fE
		goto ae
	}
	hg = 141
	hh = 0
	goto ad
ep:
	tR = m.G34
	if gL == tR {
		tS = m.G34
		tT = *(*int32)(unsafe.Add(a, uint32(tS)+44))
		tU = m.T0[tT].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		fE = tU
		goto bZ
	}
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[216])))
	tX = m.Env.PyObject_Format(m, n, tW)
	a = m.M
	fE = tX
	goto bZ
en:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto eq
	}
	t0 = m.G18
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	t2 = m.Env.PyErr_GivenExceptionMatches(m, mu, t1)
	a = m.M
	if t2 == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eq:
	mv = Fn7753(m, gM)
	a = m.M
	if mv == 0 {
		goto a0
	}
	au = mv
	goto bW
bX:
	if mx == 0 {
		goto er
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(mx)+12))
	if t4 != 0 {
		t5 = Fn7754(m, au, n)
		a = m.M
		r = t5
		goto bY
	}
er:
	t6 = Fn7755(m, au, n)
	a = m.M
	r = t6
	goto bY
eo:
	mA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mA {
		goto b0
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mB
	if mB != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
b0:
	if q == 0 {
		goto at
	}
	mC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mC {
		goto at
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mD
	if mD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	mE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mE {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = mE + 1
es:
	mF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mF
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	bz = m.Env.PyObject_VectorcallMethod(m, t8, b+112, int32(-2147483647), mF)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mG {
		goto b1
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mH
	if mH != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b1:
	if bz == 0 {
		ca = 144
		cb = c
		cc = e
		cd = n
		ce = j
		cf = g
		cg = f
		ch = 0
		ci = r
		cj = d
		goto i
	}
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(mI)+56))
	if gN == 0 {
		goto b2
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	if t9 == 0 {
		goto b2
	}
	mJ = 0
	ua = m.G5
	eE = m.Env.PySlice_New(m, k, bz, ua)
	a = m.M
	if eE == mJ {
		goto a2
	}
	ub = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	t = m.T0[ub].(func(*base.Module, int32, int32) int32)(m, l0, eE)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < mK {
		goto b3
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = mL
	if mL != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
b3:
	if t == 0 {
		goto a2
	}
	mM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < mM {
		goto b4
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = mN
	if mN != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
b4:
	if j == 0 {
		goto au
	}
	mO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mO {
		goto au
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mP
	if mP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	fF = 0
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[196])))
	mQ = m.Env.PySequence_Contains(m, t, ud)
	a = m.M
	if fF <= mQ {
		goto et
	}
	oX = 145
	oY = fF
	goto a3
eu:
	ol = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ol {
		goto b5
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = om
	if om != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
b5:
	on = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < on {
		goto b6
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = oo
	if oo != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
b6:
	g5 = 0
	op = m.Env.PyDict_Contains(m, i, l)
	a = m.M
	if g5 <= op {
		goto ev
	}
	a1 = D
	a2 = 160
	a3 = L
	a4 = p
	a5 = g5
	goto c
b7:
	ok = 0
	a8 = oe
	a9 = of
	ba = h
	bb = i
	bc = e
	bd = n
	be = ok
	bf = t
	bg = s
	bh = og
	bi = oh
	bj = ok
	bk = x
	bl = k
	bm = r
	bn = l
	bo = o
	bp = oi
	bq = oj
	goto e
f:
	aN = Fn7975(m, d, s, 1)
	a = m.M
	if aN != 0 {
		goto ew
	}
	a1 = d
	a2 = 154
	a3 = c
	a4 = p
	a5 = bA
	goto c
b8:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = nR
	goto f
o:
	nP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nP {
		p = bC
		goto f
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = nQ
	if nQ != 0 {
		p = bC
		goto f
	}
	nR = bC
	goto b8
av:
	nL = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = vF
	vG = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	vH = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	nM = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	fK = Fn7944(m, b+164, 3, vH+13, nM<<25>>31+int32(uint32(nM)>>2)&7)
	a = m.M
	if fK != 0 {
		goto ex
	}
	oe = 150
	of = c
	og = w
	oh = bA
	oi = d
	oj = aM
	goto b7
y:
	ca = fJ
	cb = c
	cc = e
	cd = n
	ce = t
	cf = s
	cg = w
	ch = bA
	ci = r
	cj = d
	goto i
b9:
	if nI == 0 {
		goto ey
	}
	gX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	vq = m.G14
	if gX != vq {
		goto ez
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nJ {
		aM = s
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = nJ + 1
	aM = s
	goto av
p:
	pr = eK
	ps = c
	pt = e
	pu = n
	pv = t
	pw = s
	px = w
	py = 0
	pz = eL
	pA = r
	pB = d
	goto aV
z:
	vm = m.G9
	if t == vm {
		goto ca
	}
	vn = m.G10
	if t == vn {
		goto ca
	}
	vo = m.G5
	if t != vo {
		goto eA
	}
ca:
	vp = m.G9
	nI = base.B2i32(t == vp)
	goto b9
aw:
	uK = m.G9
	if e == uK {
		goto cb
	}
	uL = m.G10
	if e == uL {
		goto cb
	}
	uM = m.G5
	if e != uM {
		goto eB
	}
cb:
	uN = m.G9
	no = base.B2i32(e == uN)
eC:
	if no != 0 {
		goto eD
	}
	p = w
	goto f
cc:
	if nl != 0 {
		goto z
	}
	goto aw
A:
	nh = 149
	aJ = m.Env.PyObject_RichCompare(m, w, eI, int32(2))
	a = m.M
	if aJ == 0 {
		fJ = nh
		goto y
	}
	uF = m.G9
	if aJ == uF {
		goto cd
	}
	uG = m.G10
	if aJ == uG {
		goto cd
	}
	uH = m.G5
	if aJ != uH {
		goto eE
	}
cd:
	uI = m.G9
	gS = base.B2i32(aJ == uI)
eF:
	ni = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ni {
		goto ce
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = nj
	if nj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ce:
	nk = 0
	if gS < nk {
		eK = nh
		eL = nk
		goto p
	}
	nl = gS
	goto cc
b2:
	uA = *(*int32)(unsafe.Add(a, uint32(mI)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = uA
	uB = m.G1
	uC = m.G15
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = m.Env.PyErr_Format(m, uD, uB+58385, b)
	a = m.M
	ng = 0
	ck = bz
	cl = d
	cm = 144
	cn = c
	co = l
	cp = n
	cq = r
	cr = j
	cs = g
	ct = f
	cu = ng
	cv = ng
	goto h
et:
	mR = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[201])))
	gO = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[217])))
	uf = *(*int32)(unsafe.Add(a, uint32(gO)+12))
	eF = m.Env.X_PyDict_GetItem_KnownHash(m, ue, gO, uf)
	a = m.M
	if eF == 0 {
		goto eG
	}
	mS = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < mS {
		aH = eF
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = mS + 1
	aH = eF
cf:
	uj = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[219])))
	uk = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	mW = *(*int32)(unsafe.Add(a, uint32(uk)+72))
	if mW == 0 {
		goto eH
	}
	ul = m.T0[mW].(func(*base.Module, int32, int32) int32)(m, aH, mV)
	a = m.M
	aI = ul
eI:
	if aI != 0 {
		goto eJ
	}
	eG = 0
	pD = aH
	pE = eG
	pF = 147
	pG = n
	pH = t
	pI = eG
	pJ = eG
	pK = r
	pL = l
	pM = eG
	pN = eG
	goto aU
eG:
	mT = m.Env.PyErr_Occurred(m)
	a = m.M
	if mT == 0 {
		goto eK
	}
	ug = m.G18
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	ui = m.Env.PyErr_GivenExceptionMatches(m, mT, uh)
	a = m.M
	if ui == 0 {
		he = fF
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eK:
	mU = Fn7753(m, gO)
	a = m.M
	if mU == 0 {
		he = fF
		goto af
	}
	aH = mU
	goto cf
eH:
	um = m.Env.PyObject_GetAttr(m, aH, mV)
	a = m.M
	aI = um
	goto eI
eJ:
	mX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mX {
		goto cg
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = mY
	if mY != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cg:
	un = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	uo = m.G23
	if un == uo {
		goto eL
	}
	b8 = 0
	eH = aI
	m3 = fj
	m4 = -2147483647
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	m5 = 0
	s = Fn7744(m, eH, m3, m4, m5)
	a = m.M
	if b8 == m5 {
		goto ax
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < m6 {
		goto ax
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = m7
	if m7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ax:
	m8 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < m8 {
		goto ch
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = m9
	if m9 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
ch:
	bA = 0
	if s == bA {
		he = bA
		goto af
	}
	if g == 0 {
		goto ay
	}
	na = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < na {
		goto ay
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nb
	if nb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	up = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[231])))
	uq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(uq)+72))
	if nd == 0 {
		goto eN
	}
	ur = m.T0[nd].(func(*base.Module, int32, int32) int32)(m, r, nc)
	a = m.M
	w = ur
eO:
	if w != 0 {
		goto eP
	}
	a1 = d
	a2 = 148
	a3 = c
	a4 = f
	a5 = bA
	goto c
eL:
	gP = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	mZ = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < mZ {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = mZ + 1
eQ:
	m0 = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < m0 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = m0 + 1
eR:
	m1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < m1 {
		goto ci
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = m2
	if m2 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ci:
	b8 = gQ
	eH = gP
	m3 = b + 112
	m4 = 2
	goto eM
eN:
	us = m.Env.PyObject_GetAttr(m, r, nc)
	a = m.M
	w = us
	goto eO
eP:
	if f == 0 {
		goto az
	}
	ne = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ne {
		goto az
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = nf
	if nf != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	if mQ == 1 {
		goto aw
	}
	if fk == 0 {
		goto aw
	}
	ut = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[232])))
	uu = m.G5
	if eI != uu {
		goto eS
	}
	uv = m.G5
	if w != uv {
		goto A
	}
	goto z
eS:
	gR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	uw = m.G34
	if gR == uw {
		goto A
	}
	ux = m.G12
	if gR != ux {
		goto eT
	}
	if w == eI {
		goto z
	}
	goto A
eT:
	uy = m.G14
	if gR != uy {
		goto A
	}
	if w == eI {
		goto z
	}
	uz = m.Env.PyUnicode_Equal(m, w, eI)
	a = m.M
	nl = base.B2i32(uz != 0)
	goto cc
eE:
	uJ = m.Env.PyObject_IsTrue(m, aJ)
	a = m.M
	gS = uJ
	goto eF
eB:
	nm = 0
	nn = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if nm <= nn {
		no = nn
		goto eC
	}
	eK = 151
	eL = nm
	goto p
eD:
	uO = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[233])))
	uP = m.G5
	if eJ != uP {
		goto eU
	}
	uQ = m.G5
	if w != uQ {
		goto B
	}
aA:
	u0 = m.G9
	if t == u0 {
		goto cj
	}
	u1 = m.G10
	if t == u1 {
		goto cj
	}
	u2 = m.G5
	if t != u2 {
		goto eV
	}
cj:
	u3 = m.G9
	nw = base.B2i32(t == u3)
eW:
	if nw == 0 {
		goto eX
	}
	gV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u4 = m.G14
	if gV != u4 {
		goto eY
	}
	nx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nx {
		aL = s
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = nx + 1
	aL = s
ck:
	nz = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = vj
	vk = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vk
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aL
	vl = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	nA = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	fH = Fn7944(m, b+164, 3, vl+10, nA<<25>>31+int32(uint32(nA)>>2)&7)
	a = m.M
	if fH != 0 {
		goto eZ
	}
	nB = 0
	ck = aL
	cl = d
	cm = 152
	cn = c
	co = l
	cp = n
	cq = r
	cr = t
	cs = s
	ct = w
	cu = nB
	cv = nB
	goto h
cl:
	if nt != 0 {
		goto aA
	}
	p = w
	goto f
B:
	np = 151
	aK = m.Env.PyObject_RichCompare(m, w, eJ, int32(2))
	a = m.M
	if aK == 0 {
		fJ = np
		goto y
	}
	uV = m.G9
	if aK == uV {
		goto cm
	}
	uW = m.G10
	if aK == uW {
		goto cm
	}
	uX = m.G5
	if aK != uX {
		goto e0
	}
cm:
	uY = m.G9
	gU = base.B2i32(aK == uY)
e1:
	nq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nq {
		goto cn
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nr
	if nr != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cn:
	ns = 0
	if gU < ns {
		eK = np
		eL = ns
		goto p
	}
	nt = gU
	goto cl
eU:
	gT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	uR = m.G34
	if gT == uR {
		goto B
	}
	uS = m.G12
	if gT != uS {
		goto e2
	}
	if w == eJ {
		goto aA
	}
	goto B
e2:
	uT = m.G14
	if gT != uT {
		goto B
	}
	if w == eJ {
		goto aA
	}
	uU = m.Env.PyUnicode_Equal(m, w, eJ)
	a = m.M
	nt = base.B2i32(uU != 0)
	goto cl
e0:
	uZ = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	gU = uZ
	goto e1
eV:
	nu = 0
	nv = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if nu <= nv {
		nw = nv
		goto eW
	}
	eK = 152
	eL = nu
	goto p
q:
	nE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nE {
		p = bB
		goto f
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = nF
	if nF != 0 {
		p = bB
		goto f
	}
	nR = bB
	goto b8
eX:
	vg = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[199])))
	ny = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < ny {
		bB = gW
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = ny + 1
	vh = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[199])))
	bB = vi
	goto q
eY:
	u5 = m.G12
	if gV != u5 {
		goto e3
	}
	u6 = m.G12
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+44))
	u8 = m.T0[u7].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	fG = u8
co:
	if fG != 0 {
		aL = fG
		goto ck
	}
	fJ = 152
	goto y
e3:
	u9 = m.G34
	if gV == u9 {
		va = m.G34
		vb = *(*int32)(unsafe.Add(a, uint32(va)+44))
		vc = m.T0[vb].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		fG = vc
		goto co
	}
	vd = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[216])))
	vf = m.Env.PyObject_Format(m, s, ve)
	a = m.M
	fG = vf
	goto co
eZ:
	nC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nC {
		bB = fH
		goto q
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nD
	if nD != 0 {
		bB = fH
		goto q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	bB = fH
	goto q
eA:
	nG = 0
	nH = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if nG <= nH {
		nI = nH
		goto b9
	}
	eK = 150
	eL = nG
	goto p
ey:
	vC = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[235])))
	nK = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < nK {
		bC = gY
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = nK + 1
	vD = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[235])))
	bC = vE
	goto o
ez:
	vr = m.G12
	if gX != vr {
		goto e4
	}
	vs = m.G12
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+44))
	vu = m.T0[vt].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	fI = vu
cp:
	if fI != 0 {
		aM = fI
		goto av
	}
	fJ = 150
	goto y
e4:
	vv = m.G34
	if gX == vv {
		vw = m.G34
		vx = *(*int32)(unsafe.Add(a, uint32(vw)+44))
		vy = m.T0[vx].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		fI = vy
		goto cp
	}
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[216])))
	vB = m.Env.PyObject_Format(m, s, vA)
	a = m.M
	fI = vB
	goto cp
ex:
	nN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nN {
		bC = fK
		goto o
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nO
	if nO != 0 {
		bC = fK
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	bC = fK
	goto o
ew:
	nS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nS {
		goto cq
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nT
	if nT != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cq:
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vI = m.G14
	if gZ != vI {
		goto e5
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nU {
		av = l
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = nU + 1
	av = l
cr:
	g0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	vU = m.G14
	if g0 != vU {
		goto e6
	}
	nV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nV {
		aO = p
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = nV + 1
	aO = p
cs:
	g1 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = v6
	v7 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v7
	v8 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = av
	nW = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	v9 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	wa = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	nX = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	nY = 25
	nZ = 31
	n0 = 2
	n1 = 7
	b9 = Fn7944(m, b+144, 5, v9+wa+6, nX<<(uint(nY)%32)>>(uint(nZ)%32)+int32(uint32(nX)>>(uint(n0)%32))&n1|(nW<<(uint(nY)%32)>>(uint(nZ)%32)+int32(uint32(nW)>>(uint(n0)%32))&n1))
	a = m.M
	if b9 != 0 {
		goto e7
	}
	g2 = 0
	cP = av
	cQ = 155
	cR = c
	cS = h
	cT = i
	cU = e
	cV = n
	cW = g2
	cX = t
	cY = s
	cZ = p
	c0 = g2
	c1 = g2
	c2 = x
	c3 = k
	c4 = r
	c5 = l
	c6 = o
	c7 = aN
	c8 = aO
	goto u
e5:
	vJ = m.G12
	if gZ != vJ {
		goto e8
	}
	vK = m.G12
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+44))
	vM = m.T0[vL].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	fL = vM
ct:
	if fL != 0 {
		av = fL
		goto cr
	}
	fO = 155
	fP = c
	fQ = e
	fR = p
	fS = bA
	fT = aN
	goto w
e8:
	vN = m.G34
	if gZ == vN {
		vO = m.G34
		vP = *(*int32)(unsafe.Add(a, uint32(vO)+44))
		vQ = m.T0[vP].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		fL = vQ
		goto ct
	}
	vR = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[216])))
	vT = m.Env.PyObject_Format(m, l, vS)
	a = m.M
	fL = vT
	goto ct
e6:
	vV = m.G12
	if g0 != vV {
		goto e9
	}
	vW = m.G12
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+44))
	vY = m.T0[vX].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	fM = vY
cu:
	if fM != 0 {
		aO = fM
		goto cs
	}
	oZ = av
	o0 = 155
	o1 = t
	o2 = s
	o3 = p
	o4 = 0
	o5 = r
	o6 = aN
	goto a1
e9:
	vZ = m.G34
	if g0 == vZ {
		v0 = m.G34
		v1 = *(*int32)(unsafe.Add(a, uint32(v0)+44))
		v2 = m.T0[v1].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		fM = v2
		goto cu
	}
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[216])))
	v5 = m.Env.PyObject_Format(m, p, v4)
	a = m.M
	fM = v5
	goto cu
e7:
	n2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < n2 {
		goto cv
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = n3
	if n3 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cv:
	n4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < n4 {
		goto cw
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = n5
	if n5 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cw:
	D = m.Env.PyNumber_InPlaceAdd(m, aN, b9)
	a = m.M
	if D == 0 {
		oS = b9
		oT = aN
		oU = 155
		oV = c
		oW = 0
		goto a4
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < n6 {
		goto cx
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = n7
	if n7 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cx:
	n8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < n8 {
		goto cy
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = n9
	if n9 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cy:
	g3 = 0
	bD = Fn7975(m, c, t, 1)
	a = m.M
	if bD == 0 {
		a1 = D
		a2 = 157
		a3 = c
		a4 = p
		a5 = g3
		goto c
	}
	oa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oa {
		goto cz
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ob
	if ob != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cz:
	wb = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[239])))
	wc = m.G5
	if g4 == wc {
		goto fa
	}
	oc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	wd = *(*int32)(unsafe.Add(a, uint32(oc)+84))
	we = m.G14
	if oc == we {
		goto cA
	}
	if wd&268435456 == 0 {
		goto cA
	}
fa:
	wf = m.Env.PyNumber_Remainder(m, g4, l)
	a = m.M
	bE = wf
fb:
	od = 158
	if bE != 0 {
		goto fc
	}
	fO = od
	fP = bD
	fQ = e
	fR = p
	fS = g3
	fT = D
	goto w
cA:
	wg = m.Env.PyUnicode_Format(m, g4, l)
	a = m.M
	bE = wg
	goto fb
fc:
	L = m.Env.PyNumber_InPlaceAdd(m, bD, bE)
	a = m.M
	if L != 0 {
		goto eu
	}
	oe = od
	of = bD
	og = p
	oh = g3
	oi = D
	oj = bE
	goto b7
ev:
	if op != 1 {
		goto fd
	}
	wh = m.Env.PySet_Add(m, h, l)
	a = m.M
	if wh == -1 {
		a1 = D
		a2 = 161
		a3 = L
		a4 = p
		a5 = g5
		goto c
	}
fd:
	eM = 0
	wi = m.Env.PyDict_SetItem(m, i, l, r)
	a = m.M
	if !(eM <= wi) {
		a1 = D
		a2 = 163
		a3 = L
		a4 = p
		a5 = eM
		goto c
	}
	wj = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[231])))
	wk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	or = *(*int32)(unsafe.Add(a, uint32(wk)+72))
	if or == 0 {
		goto fe
	}
	wl = m.T0[or].(func(*base.Module, int32, int32) int32)(m, r, oq)
	a = m.M
	z = wl
ff:
	if z != 0 {
		goto fg
	}
	a1 = D
	a2 = 164
	a3 = L
	a4 = p
	a5 = eM
	goto c
fe:
	wm = m.Env.PyObject_GetAttr(m, r, oq)
	a = m.M
	z = wm
	goto ff
fg:
	wn = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[232])))
	wo = m.G5
	if eN != wo {
		goto fh
	}
	wp = m.G5
	if z != wp {
		goto C
	}
	V = 1
d:
	oA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < oA {
		goto cB
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = oB
	if oB != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cB:
	wL = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[231])))
	wM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(wM)+72))
	if oD == 0 {
		goto fi
	}
	wN = m.T0[oD].(func(*base.Module, int32, int32) int32)(m, r, oC)
	a = m.M
	N = wN
fj:
	if N != 0 {
		goto fk
	}
	a1 = D
	a2 = 165
	a3 = L
	a4 = p
	a5 = eM
	goto c
cC:
	goto dg
cD:
	if g8 != 0 {
		V = g8
		goto d
	}
	wz = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[233])))
	wA = m.G5
	if eO != wA {
		goto fl
	}
	wB = m.G5
	if z != wB {
		goto D
	}
	V = 1
	goto d
fm:
	wy = m.Env.PyUnicode_Equal(m, z, eN)
	a = m.M
	g8 = base.B2i32(wy != 0)
	goto cD
C:
	os = 164
	aP = m.Env.PyObject_RichCompare(m, z, eN, int32(2))
	a = m.M
	if aP == 0 {
		hc = z
		hd = os
		goto ag
	}
	wt = m.G9
	if aP == wt {
		goto cE
	}
	wu = m.G10
	if aP == wu {
		goto cE
	}
	wv = m.G5
	if aP != wv {
		goto fn
	}
cE:
	ww = m.G9
	g7 = base.B2i32(aP == ww)
fo:
	ot = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ot {
		goto cF
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ou
	if ou != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cF:
	ov = 0
	if ov <= g7 {
		g8 = g7
		goto cD
	}
	oQ = os
	oR = ov
	goto cC
fh:
	g6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	wq = m.G34
	if g6 == wq {
		goto C
	}
	wr = m.G12
	if g6 != wr {
		goto fp
	}
	if z != eN {
		goto C
	}
	V = 1
	goto d
fp:
	ws = m.G14
	if g6 != ws {
		goto C
	}
	if z != eN {
		goto fm
	}
	V = 1
	goto d
fn:
	wx = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	g7 = wx
	goto fo
fq:
	wK = m.Env.PyUnicode_Equal(m, z, eO)
	a = m.M
	V = base.B2i32(wK != 0)
	goto d
D:
	ow = 164
	aQ = m.Env.PyObject_RichCompare(m, z, eO, int32(2))
	a = m.M
	if aQ == 0 {
		hc = z
		hd = ow
		goto ag
	}
	wF = m.G9
	if aQ == wF {
		goto cG
	}
	wG = m.G10
	if aQ == wG {
		goto cG
	}
	wH = m.G5
	if aQ != wH {
		goto fr
	}
cG:
	wI = m.G9
	ha = base.B2i32(aQ == wI)
fs:
	ox = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ox {
		goto cH
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = oy
	if oy != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cH:
	oz = 0
	if ha < oz {
		oQ = ow
		oR = oz
		goto cC
	}
	V = ha
	goto d
fl:
	g9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	wC = m.G34
	if g9 == wC {
		goto D
	}
	wD = m.G12
	if g9 != wD {
		goto ft
	}
	if z != eO {
		goto D
	}
	V = 1
	goto d
ft:
	wE = m.G14
	if g9 != wE {
		goto D
	}
	if z != eO {
		goto fq
	}
	V = 1
	goto d
fr:
	wJ = m.Env.PyObject_IsTrue(m, aQ)
	a = m.M
	ha = wJ
	goto fs
fi:
	wO = m.Env.PyObject_GetAttr(m, r, oC)
	a = m.M
	N = wO
	goto fj
fk:
	wP = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[233])))
	wQ = m.G5
	if eP != wQ {
		goto fu
	}
	wR = m.G5
	wS = m.G9
	if N != wR {
		goto E
	}
	a0 = wS
F:
	oG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oG {
		goto cI
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = oH
	if oH != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cI:
	oI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < oI {
		goto cJ
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = oJ
	if oJ != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cJ:
	oK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < oK {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = oK + 1
fv:
	oL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oL
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	fN = m.Env.PyObject_VectorcallMethod(m, w2, b+112, int32(-2147483647), oL)
	a = m.M
	oM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < oM {
		goto cK
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = oN
	if oN != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
cK:
	if fN != 0 {
		goto fw
	}
	fO = 167
	fP = L
	fQ = a0
	fR = p
	fS = eM
	fT = D
	goto w
E:
	oF = m.Env.PyObject_RichCompare(m, N, eP, int32(2))
	a = m.M
	if oF != 0 {
		a0 = oF
		goto F
	}
	hc = N
	hd = 165
	goto ag
fu:
	hb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	wT = m.G34
	if hb == wT {
		goto E
	}
	wU = m.G12
	if hb != wU {
		goto fx
	}
	wV = m.G9
	if N == eP {
		a0 = wV
		goto F
	}
	goto E
fx:
	wW = m.G14
	if hb != wW {
		goto E
	}
	wX = m.G9
	if N == eP {
		a0 = wX
		goto F
	}
	wY = m.G10
	wZ = m.G9
	w0 = m.Env.PyUnicode_Equal(m, N, eP)
	a = m.M
	if w0 != 0 {
		goto fy
	}
	oE = wY
fz:
	a0 = oE
	goto F
fy:
	oE = wZ
	goto fz
fw:
	oO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oO {
		d = D
		c = L
		e = a0
		u = n
		j = t
		g = s
		f = p
		q = r
		v = l
		y = o
		fk = V
		k = fN
		aA = fB
		goto aa
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oP
	if oP != 0 {
		d = D
		c = L
		e = a0
		u = n
		j = t
		g = s
		f = p
		q = r
		v = l
		y = o
		fk = V
		k = fN
		aA = fB
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = D
	c = L
	e = a0
	u = n
	j = t
	g = s
	f = p
	q = r
	v = l
	y = o
	fk = V
	k = fN
	aA = fB
	goto aa
de:
	pS = 100125
	goto df
}
func Fn8885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, b, k, d, e, l, n, o, p, q, r, s, t, f, g int32
	var u int32
	var v, w, h, i int64
	var x float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G12
	if c != j {
		r = m.G34
		if c != r {
			t = m.Env.PyNumber_Subtract(m, l0, l1)
			a = m.M
			return t
		}
		x = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		s = m.Env.PyFloat_FromDouble(m, base.F64_add(x, float64(-3)))
		a = m.M
		return s
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		d = b & 2
		e = int32(uint32(b) >> 3)
		if e == 1 {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if d != 0 {
				g = 0 - f
			} else {
				g = f
			}
			u = m.Env.PyLong_FromLong(m, g+-3)
			a = m.M
			return u
		}
		if e != 2 {
			n = m.G12
			o = *(*int32)(unsafe.Add(a, uint32(n)+48))
			p = *(*int32)(unsafe.Add(a, uint32(o)+4))
			q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
			a = m.M
			return q
		}
		v = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
		w = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
		h = v<<30 | w
		if d != 0 {
			i = 0 - h
		} else {
			i = h
		}
		l = m.Env.PyLong_FromLongLong(m, i+-3)
		a = m.M
		return l
	}
	k = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	return k
}
