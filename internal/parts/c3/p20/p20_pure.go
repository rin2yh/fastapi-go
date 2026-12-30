//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p19"
	"unsafe"
)

func Fn288(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn289(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn3439(m *base.Module, l0 int32) int32 {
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
	qC = m.G11
	if E == qC {
		goto ah
	}
	qD = m.G12
	if E == qD {
		goto ah
	}
	qE = m.G5
	if E != qE {
		goto cR
	}
ah:
	qF = m.G11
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
	qK = m.G11
	if F == qK {
		goto ak
	}
	qL = m.G12
	if F == qL {
		goto ak
	}
	qM = m.G5
	if F != qM {
		goto cV
	}
ak:
	qN = m.G11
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
	Fn3332(m, qh+35163, h, qh+682)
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
	q8 = m.G10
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
	qT = m.G20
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
	qY = Fn3441(m, D)
	a = m.M
	az = qY
	goto aw
dj:
	qX = Fn3440(m, D)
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
	d7 = Fn3419(m, ri)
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
	rn = m.G26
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
	ru = m.G27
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
	rq = m.G26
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
	er = Fn3418(m, aA, rH)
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
	rP = m.G10
	if rO == rP {
		ai = b0
		goto dO
	}
	ew = Fn3421(m, b0, rN)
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
	rT = m.G10
	if rS == rT {
		ao = b1
		goto dP
	}
	ez = Fn3421(m, b1, rR)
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
	bz = Fn3425(m, c+16, 4, rW+rX+34, eC<<(uint(eD)%32)>>(uint(eE)%32)+int32(uint32(eC)>>(uint(eF)%32))&eG|(eB<<(uint(eD)%32)>>(uint(eE)%32)+int32(uint32(eB)>>(uint(eF)%32))&eG))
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
	b2 = Fn3324(m, rZ, bZ, -2147483647)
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
	sf = m.G10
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
	sq = m.G11
	if b == sq {
		goto aK
	}
	sr = m.G12
	if b == sr {
		goto aK
	}
	ss = m.G5
	if b != ss {
		goto d7
	}
aK:
	st = m.G11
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
	e7 = Fn3419(m, sp)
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
	sC = m.G11
	if b == sC {
		goto aN
	}
	sD = m.G12
	if b == sD {
		goto aN
	}
	sE = m.G5
	if b != sE {
		goto ep
	}
aN:
	sF = m.G11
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
	sO = m.G11
	if b == sO {
		goto aQ
	}
	sP = m.G12
	if b == sP {
		goto aQ
	}
	sQ = m.G5
	if b != sQ {
		goto eB
	}
aQ:
	sR = m.G11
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
	sZ = m.G10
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
	tq = m.G11
	if b == tq {
		goto aS
	}
	tr = m.G12
	if b == tr {
		goto aS
	}
	ts = m.G5
	if b != ts {
		goto eR
	}
aS:
	tt = m.G11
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
	tc = m.G10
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
	fJ = Fn3419(m, s9)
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
	fS = Fn3419(m, tm)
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
	gc = Fn3418(m, aE, tH)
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
	b5 = Fn3324(m, tJ, bZ, -2147483647)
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
	tR = m.G11
	if H == tR {
		goto a0
	}
	tS = m.G12
	if H == tS {
		goto a0
	}
	tT = m.G5
	if H != tT {
		goto fB
	}
a0:
	tU = m.G11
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
	t8 = m.G26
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
	uf = m.G27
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
	ub = m.G26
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
	uo = m.G10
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
	gW = Fn3419(m, uy)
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
	aI = Fn3443(m, aH, b)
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
	uT = Fn3444(m, aK, b)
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
	u0 = m.G11
	if J == u0 {
		goto a8
	}
	u1 = m.G12
	if J == u1 {
		goto a8
	}
	u2 = m.G5
	if J != u2 {
		goto gC
	}
a8:
	u3 = m.G11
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
	vg = m.G11
	if K == vg {
		goto bd
	}
	vh = m.G12
	if K == vh {
		goto bd
	}
	vi = m.G5
	if K != vi {
		goto gM
	}
bd:
	vj = m.G11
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
	vH = m.G11
	if L == vH {
		goto bo
	}
	vI = m.G12
	if L == vI {
		goto bo
	}
	vJ = m.G5
	if L != vJ {
		goto g7
	}
bo:
	vK = m.G11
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
	aR = Fn3443(m, aQ, b)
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
	v1 = m.G11
	if N == v1 {
		goto bs
	}
	v2 = m.G12
	if N == v2 {
		goto bs
	}
	v3 = m.G5
	if N != v3 {
		goto hf
	}
bs:
	v4 = m.G11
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
	v9 = Fn3444(m, aS, b)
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
	iZ = Fn3418(m, aT, wk)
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
	cd = Fn3324(m, wm, bZ, -2147483647)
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
	wu = m.G11
	if P == wu {
		goto bw
	}
	wv = m.G12
	if P == wv {
		goto bw
	}
	ww = m.G5
	if P != ww {
		goto hA
	}
bw:
	wx = m.G11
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
	wC = m.G11
	if Q == wC {
		goto bz
	}
	wD = m.G12
	if Q == wD {
		goto bz
	}
	wE = m.G5
	if Q != wE {
		goto hF
	}
bz:
	wF = m.G11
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
	wO = m.G11
	if R == wO {
		goto bC
	}
	wP = m.G12
	if R == wP {
		goto bC
	}
	wQ = m.G5
	if R != wQ {
		goto hK
	}
bC:
	wR = m.G11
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
	wZ = m.G11
	if S == wZ {
		goto bE
	}
	w0 = m.G12
	if S == w0 {
		goto bE
	}
	w1 = m.G5
	if S != w1 {
		goto hS
	}
bE:
	w2 = m.G11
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
	w7 = m.G11
	if T == w7 {
		goto bH
	}
	w8 = m.G12
	if T == w8 {
		goto bH
	}
	w9 = m.G5
	if T != w9 {
		goto hX
	}
bH:
	xa = m.G11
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
	xf = m.G11
	if U == xf {
		goto bJ
	}
	xg = m.G12
	if U == xg {
		goto bJ
	}
	xh = m.G5
	if U != xh {
		goto hZ
	}
bJ:
	xi = m.G11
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
	kf = Fn3418(m, aU, xo)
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
	cf = Fn3324(m, xq, c+12, -2147483647)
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
	xt = m.G38
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	bK = Fn3324(m, xu, c+12, -2147483647)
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
	Fn3368(m, bK, cY, cY)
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
	ky = Fn3429(m, b, aW)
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
	kB = Fn3429(m, b, d)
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
	aY = Fn3443(m, as, aX)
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
	a0 = Fn3443(m, aZ, b)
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
	k9 = Fn3418(m, a1, x5)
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
	cj = Fn3324(m, x7, c+12, -2147483647)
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
	ya = m.G38
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	bL = Fn3324(m, yb, c+12, -2147483647)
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
	Fn3368(m, bL, c2, c2)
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
	ll = Fn3428(m, b, a2)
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
	yp = m.G11
	if W == yp {
		goto bX
	}
	yq = m.G12
	if W == yq {
		goto bX
	}
	yr = m.G5
	if W != yr {
		goto iF
	}
bX:
	ys = m.G11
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
	yj = m.G11
	if V == yj {
		goto b1
	}
	yk = m.G12
	if V == yk {
		goto b1
	}
	yl = m.G5
	if V != yl {
		goto iM
	}
b1:
	ym = m.G11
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
	a6 = Fn3443(m, a5, b)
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
	a8 = Fn3443(m, a7, b)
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
	mH = Fn3418(m, ba, zm)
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
	cp = Fn3324(m, zo, bZ, -2147483647)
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
	zt = m.G11
	if X == zt {
		goto ca
	}
	zu = m.G12
	if X == zu {
		goto ca
	}
	zv = m.G5
	if X != zv {
		goto jl
	}
ca:
	zw = m.G11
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
	zK = m.G26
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
	zR = m.G27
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
	zN = m.G26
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
	zX = m.G11
	if Z == zX {
		goto ci
	}
	zY = m.G12
	if Z == zY {
		goto ci
	}
	zZ = m.G5
	if Z != zZ {
		goto jL
	}
ci:
	z0 = m.G11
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
	AD = m.G11
	if aa == AD {
		goto cr
	}
	AE = m.G12
	if aa == AE {
		goto cr
	}
	AF = m.G5
	if aa != AF {
		goto kj
	}
cr:
	AG = m.G11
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
	AK = m.G11
	if ab == AK {
		goto cs
	}
	AL = m.G12
	if ab == AL {
		goto cs
	}
	AM = m.G5
	if ab != AM {
		goto kk
	}
cs:
	AN = m.G11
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
	A1 = m.G11
	if ac == A1 {
		goto cu
	}
	A2 = m.G12
	if ac == A2 {
		goto cu
	}
	A3 = m.G5
	if ac != A3 {
		goto ky
	}
cu:
	A4 = m.G11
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
	A9 = m.G11
	if ad == A9 {
		goto cx
	}
	Ba = m.G12
	if ad == Ba {
		goto cx
	}
	Bb = m.G5
	if ad != Bb {
		goto kD
	}
cx:
	Bc = m.G11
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
	Bt = m.G11
	if ae == Bt {
		goto cz
	}
	Bu = m.G12
	if ae == Bu {
		goto cz
	}
	Bv = m.G5
	if ae != Bv {
		goto kH
	}
cz:
	Bw = m.G11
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
	BI = m.G11
	if ag == BI {
		goto cB
	}
	BJ = m.G12
	if ag == BJ {
		goto cB
	}
	BK = m.G5
	if ag != BK {
		goto kP
	}
cB:
	BL = m.G11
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
	BP = m.G27
	if db == BP {
		goto K
	}
	BQ = m.G26
	if db != BQ {
		goto kY
	}
	if w == bM {
		goto ae
	}
	goto K
kY:
	BR = m.G10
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
	BT = m.G11
	if aj == BT {
		goto cE
	}
	BU = m.G12
	if aj == BU {
		goto cE
	}
	BV = m.G5
	if aj != BV {
		goto kZ
	}
cE:
	BW = m.G11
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
	B9 = m.G27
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
	Cn = m.G11
	if r == Cn {
		goto cI
	}
	Co = m.G12
	if r == Co {
		goto cI
	}
	Cp = m.G5
	if r != Cp {
		goto k3
	}
cI:
	Cq = m.G11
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
	Cf = Fn3419(m, Ce)
	a = m.M
	bQ = Cf
	goto L
k1:
	Cb = m.G26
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
	Ci = m.G11
	if al == Ci {
		goto cK
	}
	Cj = m.G12
	if al == Cj {
		goto cK
	}
	Ck = m.G5
	if al != Ck {
		goto lg
	}
cK:
	Cl = m.G11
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
	cB = Fn3324(m, Cz, c+12, -2147483647)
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
	cA = Fn3324(m, Cx, c+12, -2147483647)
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
func Fn8433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l7, c, d1, l8, d2, l9, d3, ma, mb, v, d4, d5, h, d6, d7, cA int32
	var cB, cC, d8, t, d9, g, j, i, k, ea, mc, cD, md, aZ, eb, ec int32
	var me, mf, mg, ed, x, mh, mi, cb, a0, ee, ef, eg, eh, mj, ei, cE int32
	var mk, ej, ek, el, aj, a1, a2, em, u, en, eo, ep, eq, er, es, et int32
	var ml, mm, eu, ev, cc, ew, mn, ex, cF, ey, ez, a3, mo, mp, mq, mr int32
	var cG, eA, eB, eC, ms, mt, mu, cd, eD, cH, eE, eF, cI, eG, a4, a5 int32
	var eH, eI, w, eJ, eK, mv, cJ, Y, a6, mw, mx, eL, eM, eN, eO, eP int32
	var b, d, eQ, eR, eS, eT, my, mz, mA, mB, eU, eV, eW, mC, ce, mD int32
	var mE, mF, eX, mG, eY, eZ, mH, mI, mJ, mK, e0, e1, mL, e2, e3, mM int32
	var e4, mN, e5, mO, e6, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, cK int32
	var mZ, e7, m0, e8, e9, fa, m1, fb, fc, m2, m3, fd, m4, fe, ff, m5 int32
	var m6, fg, m7, fh, fi, m8, m9, fj, fk, na, fl, nb, fm, nc, fn, nd int32
	var ne, nf, ng, nh, ni, nj, nk, nl, nm, y, fo, nn, cL, no, a7, fp int32
	var fq, np, nq, nr, fr, J, ns, nt, cM, cN, fs, ft, fu, fv, a8, aG int32
	var fw, fx, l, fy, fz, fA, fB, fC, fD, nu, nv, fE, nw, cO, nx, a9 int32
	var fF, fG, ny, nz, nA, fH, K, nB, fI, nC, fJ, nD, nE, L, fK, fL int32
	var nF, nG, cP, cQ, fM, fN, fO, fP, fQ, ba, aH, fR, z, fS, fT, fU int32
	var fV, nH, nI, nJ, nK, fW, fX, nL, cR, nM, bb, fY, fZ, nN, nO, nP int32
	var nQ, nR, f0, ak, f1, nS, f2, f3, nT, nU, f4, nV, nW, nX, bc, nY int32
	var Z, nZ, n0, cS, cT, f5, f6, f7, f8, bd, f9, ga, cU, n1, n2, be int32
	var gb, gc, n3, gd, ge, n4, gf, n5, n6, n7, n8, n9, oa, gg, ob, cV int32
	var oc, bf, gh, gi, od, oe, of, og, oh, gj, A, gk, oi, cW, oj, bg int32
	var gl, gm, ok, ol, om, on, oo, gn, al, op, gp, oq, gq, or, os, aI int32
	var ot, ou, ov, cX, cY, gr, gs, gt, gu, bh, gv, aJ, gw, cf, gx, gy int32
	var gz, gA, gB, gC, gD, gE, ow, gF, ox, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, oy, oz, gP, bi, oA, oB, aa, oC, oD, cZ, c0, gQ, gR, gS int32
	var gT, bj, gU, gV, c1, oE, oF, bk, gW, gX, gY, gZ, g0, oG, oH, oI int32
	var oJ, g1, oK, g2, oL, oM, am, c2, cg, g3, g4, g5, g6, g7, oN, c3 int32
	var oO, bl, g8, g9, oP, oQ, oR, ha, N, oS, hb, oT, hc, oU, oV, O int32
	var hd, he, oW, oX, c4, c5, hf, hg, hh, hi, hj, bm, aK, hk, B, hl int32
	var hm, hn, ho, oY, oZ, o0, o1, hp, hq, hr, hs, ht, o2, o3, hu, bn int32
	var o4, o5, ab, o6, o7, c6, c7, hv, hw, hx, hy, bo, hz, hA, c8, o8 int32
	var o9, bp, hB, hC, hD, hE, hF, pa, pb, pc, pd, hG, pe, hH, pf, pg int32
	var an, c9, ch, hI, hJ, hK, hL, hM, ph, da, pi, bq, hN, hO, pj, pk int32
	var pl, hP, P, pm, hQ, pn, hR, po, pp, Q, hS, hT, pq, pr, db, dc int32
	var hU, hV, hW, hX, hY, br, aL, hZ, C, h0, h1, h2, h3, ps, pt, pu int32
	var pv, h4, h5, h6, h7, h8, pw, px, h9, bs, py, pz, ac, pA, pB, dd int32
	var de, ia, ib, ic, id, bt, ie, ig, df, pC, pD, bu, ih, ii, ij, ik int32
	var il, pE, pF, pG, pH, im, pI, in, pJ, pK, ao, dg, ci, io, ip, iq int32
	var ir, is, pL, dh, pM, bv, it, iu, pN, pO, pP, iv, R, pQ, iw, pR int32
	var ix, pS, pT, S, iy, iz, pU, pV, di, dj, iA, iB, iC, iD, iE, bw int32
	var aM, iF, D, iG, iH, iI, iJ, pW, pX, pY, pZ, iK, iL, iM, iN, iO int32
	var p0, p1, iP, bx, p2, p3, ad, p4, p5, dk, dl, iQ, iR, iS, iT, by int32
	var iU, iV, dm, p6, p7, bz, iW, iX, iY, iZ, i0, p8, p9, qa, qb, i1 int32
	var qc, i2, qd, qe, ap, dn, cj, i3, i4, i5, i6, i7, qf, do, qg, bA int32
	var i8, i9, qh, qi, qj, ja, T, qk, jb, ql, jc, qm, qn, U, jd, je int32
	var qo, qp, dp, dq, jf, jg, jh, ji, jj, bB, aN, jk, E, jl, jm, jn int32
	var jo, qq, qr, qs, qt, jp, jq, jr, js, jt, qu, qv, ju, bC, qw, qx int32
	var ae, qy, qz, dr, ds, jv, jw, jx, jy, bD, jz, jA, dt, qA, qB, bE int32
	var jB, jC, jD, jE, jF, qC, qD, qE, qF, jG, qG, jH, qH, qI, aq, du int32
	var ck, jI, jJ, jK, jL, jM, qJ, dv, qK, bF, jN, jO, qL, qM, qN, jP int32
	var F, qO, jQ, qP, jR, qQ, qR, V, cl, jS, qS, qT, dw, dx, jT, jU int32
	var jV, jW, jX, bG, jY, aO, G, jZ, j0, j1, j2, qU, qV, qW, qX, j3 int32
	var j4, dy, j5, j6, j7, j8, qY, qZ, j9, bH, q0, q1, af, q2, q3, dz int32
	var dA, ka, kb, kc, kd, bI, ke, kf, dB, q4, q5, bJ, kg, kh, ki, kj int32
	var kk, q6, q7, q8, q9, ra, cm, kl, km, rb, rc, ag, rd, kn, re, ko int32
	var rf, rg, W, kp, kq, rh, ri, dC, dD, kr, ks, kt, ku, kv, bK, kw int32
	var dE, H, kx, ky, rj, rk, rl, rm, kz, kA, kB, kC, kD, rn, ro, kE int32
	var bL, rp, rq, ah, rr, rs, dF, dG, kF, kG, kH, kI, bM, kJ, kK, dH int32
	var rt, ru, bN, kL, kM, kN, kO, kP, rv, rw, rx, ry, rz, cn, kQ, kR int32
	var rA, rB, bO, kS, kT, rC, rD, kU, bP, rE, rF, ai, rG, rH, dI, dJ int32
	var kV, kW, kX, kY, bQ, kZ, k0, dK, rI, rJ, bR, k1, k2, k3, k4, k5 int32
	var rK, rL, rM, rN, rO, co, k6, k7, dL, I, k8, rP, dM, rQ, bS, k9 int32
	var la, rR, rS, rT, lb, X, rU, rV, dN, dO, lc, ld, le, lf, aP, bT int32
	var lg, lh, li, lj, lk, ll, lm, ln, lo, lp, cp, cq, cr, lq, lr, ls int32
	var dP, dQ, dR, dS, dT, bU, dU, lt, lu, aQ, aR, aS, cs, ct, e, f int32
	var dV, bV, rW, dW, cu, dX, lv, ar, as, at, au, lw, lx, ly, dY, lz int32
	var rX, lA, lB, rY, rZ, r0, bW, bX, bY, bZ, b0, b1, aT, aU, aV, aW int32
	var aX, aY, lC, lD, av, aw, ax, ay, az, aA, lE, lF, lG, lH, lI, lJ int32
	var lK, lL, aB, aC, aD, aE, aF, cv, cw, cx, cy, cz, lM, lN, b2, b3 int32
	var b4, b5, n, o, p, q, r, s, lO, b6, b7, lP, b8, b9, ca, lQ int32
	var lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4 int32
	var r1, r2, l5, dZ, r3, l6, d0, r4 float64
	_, _, _, _, _ = mr, mu, mX, nl, r0
	l7 = m.G0
	c = l7 - 96
	m.G0 = c
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d1 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d1 + 1
bU:
	l8 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[40])))
	l9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if d3 == 0 {
		goto bV
	}
	ma = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, l1, d2)
	a = m.M
	v = ma
bW:
	if v != 0 {
		goto bX
	}
	d4 = 0
	cA = 460
	cB = d4
	cC = d4
Z:
	d8 = 0
	n = l0
	o = cA
	p = d8
	q = cB
	r = cC
	s = d8
b:
	lO = m.G1
	Fn8293(m, lO+33327, o, lO+1768)
	a = m.M
	b6 = n
	b7 = p
	lP = 0
	b8 = q
	b9 = r
	ca = s
bY:
	if v == 0 {
		goto s
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lQ {
		goto s
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lR
	if lR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if b8 == 0 {
		goto t
	}
	lS = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lS {
		goto t
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lT
	if lT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
t:
	if b9 == 0 {
		goto u
	}
	lU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lU {
		goto u
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lV
	if lV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
u:
	if b7 == 0 {
		goto v
	}
	lW = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lW {
		goto v
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lX
	if lX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
v:
	if ca == 0 {
		goto w
	}
	lY = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lY {
		goto w
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = lZ
	if lZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
w:
	if b6 == 0 {
		goto x
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < l3 {
		goto x
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = l4
	if l4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
x:
	m.G0 = c + 96
	return lP
bV:
	mb = m.Env.PyObject_GetAttr(m, l1, d2)
	a = m.M
	v = mb
	goto bW
bZ:
	t = c + 84
	d9 = 0
	g = d7
	j = l0
	i = d9
	k = d9
c:
	ea = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[41])))
	cD = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[42])))
	md = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, mc, cD, md)
	a = m.M
	if aZ == 0 {
		goto b0
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eb {
		x = aZ
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eb + 1
	x = aZ
aa:
	mh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mi = m.G28
	if mh != mi {
		goto b1
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ee {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ee + 1
b2:
	ef = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ef {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ef + 1
b3:
	eg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eg {
		goto ab
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eh
	if eh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a0
	mj = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[43])))
	if ei == 0 {
		goto b4
	}
	ek = 2
	el = c + 80
	aj = ei
	a1 = cb
	a2 = a0
b5:
	em = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < em {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = em + 1
b6:
	u = m.Env.PyObject_Vectorcall(m, a1, el, ek, aj)
	a = m.M
	if a2 == 0 {
		goto y
	}
	en = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < en {
		goto y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eo
	if eo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
y:
	ep = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ep {
		goto ac
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eq
	if eq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ac:
	er = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < er {
		goto ad
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = es
	if es != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ad:
	if u == 0 {
		goto z
	}
	et = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ml = m.G21
	if et == ml {
		goto b7
	}
	mm = m.G20
	if et != mm {
		goto b8
	}
	eu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if eu != 2 {
		a3 = eu
		goto ae
	}
	ev = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ew {
		ex = ev
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ew + 1
	mn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ex = mn
b9:
	cF = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(cF)))
	if ey <= 1073741823 {
		eF = cc
		cI = cF
		eG = ey
		goto af
	}
	a4 = cc
	a5 = cF
ag:
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eH {
		b = a4
		d = a5
		goto l
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI
	if eI == 0 {
		eN = a4
		eO = u
		eP = a5
		goto ah
	}
	b = a4
	d = a5
l:
	eQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eQ {
		goto ai
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eR
	if eR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if k == 0 {
		goto A
	}
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eS {
		goto A
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eT
	if eT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	my = m.G11
	if d == my {
		goto aj
	}
	mz = m.G12
	if d == mz {
		goto aj
	}
	mA = m.G5
	if d != mA {
		goto ca
	}
aj:
	mB = m.G11
	eV = base.B2i32(d == mB)
cb:
	if eV == 0 {
		goto cc
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mC = m.G27
	if eW != mC {
		goto cd
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mD = m.G27
	if ce != mD {
		goto ce
	}
	r1 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	r2 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	mE = m.Env.PyFloat_FromDouble(m, base.F64_add(r1, r2))
	a = m.M
	y = mE
d:
	if y != 0 {
		bV = y
		goto i
	}
	n = b
	o = 467
	p = d
	q = h
	r = g
	s = i
	goto b
bX:
	d5 = 0
	h = m.Env.PySet_New(m, d5)
	a = m.M
	if h == 0 {
		cA = 461
		cB = 0
		cC = d5
		goto Z
	}
	d6 = 0
	d7 = m.Env.PyList_New(m, d6)
	a = m.M
	if d7 != 0 {
		goto bZ
	}
	cA = 462
	cB = h
	cC = d6
	goto Z
j:
	n = b3
	o = b2
	p = b5
	q = h
	r = g
	s = b4
	goto b
z:
	b2 = 465
	b3 = j
	b4 = i
	b5 = k
	goto j
ak:
	lM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lM {
		b2 = cv
		b3 = cw
		b4 = cx
		b5 = cy
		goto j
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lN
	if lN != 0 {
		b2 = cv
		b3 = cw
		b4 = cx
		b5 = cy
		goto j
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	b2 = cv
	b3 = cw
	b4 = cx
	b5 = cy
	goto j
g:
	if aF == 0 {
		b2 = aB
		b3 = aC
		b4 = aD
		b5 = aE
		goto j
	}
	cv = aB
	cw = aC
	cx = aD
	cy = aE
	cz = aF
	goto ak
al:
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
	aB = lH
	aC = lI
	aD = lJ
	aE = lK
	aF = lL
	goto g
k:
	lE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lE {
		aB = aw
		aC = ax
		aD = ay
		aE = az
		aF = aA
		goto g
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lF
	if lF != 0 {
		aB = aw
		aC = ax
		aD = ay
		aE = az
		aF = aA
		goto g
	}
	lG = av
	lH = aw
	lI = ax
	lJ = ay
	lK = az
	lL = aA
	goto al
m:
	lC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lC {
		aB = aU
		aC = aV
		aD = aW
		aE = aX
		aF = aY
		goto g
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lD
	if lD != 0 {
		aB = aU
		aC = aV
		aD = aW
		aE = aX
		aF = aY
		goto g
	}
	lG = aT
	lH = aU
	lI = aV
	lJ = aW
	lK = aX
	lL = aY
	goto al
n:
	if bW == 0 {
		aB = bX
		aC = bY
		aD = bZ
		aE = b0
		aF = b1
		goto g
	}
	aT = bW
	aU = bX
	aV = bY
	aW = bZ
	aX = b0
	aY = b1
	goto m
cf:
	lx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lx {
		goto am
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ly
	if ly != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	dY = 0
	lz = 465
	rX = Fn8417(m)
	a = m.M
	if rX == dY {
		goto cg
	}
	bW = Y
	bX = lz
	bY = j
	bZ = i
	b0 = k
	b1 = dY
	goto n
b0:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto ch
	}
	me = m.G15
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = m.Env.PyErr_GivenExceptionMatches(m, ec, mf)
	a = m.M
	if mg == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	ed = Fn8296(m, cD)
	a = m.M
	if ed == 0 {
		goto z
	}
	x = ed
	goto aa
an:
	goto cf
f:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	g = ar
	j = as
	i = au
	k = d
	goto c
ao:
	if 1073741823 < dX {
		g = cu
		j = b
		k = d
		goto c
	}
	lv = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lv
	if lv != 0 {
		g = cu
		j = b
		k = d
		goto c
	}
	ar = cu
	as = b
	at = g
	au = i
	goto f
ap:
	*(*int32)(unsafe.Add(a, uint32(g))) = dW
	cu = g
	dX = dW
	goto ao
i:
	rW = *(*int32)(unsafe.Add(a, uint32(g)))
	cu = bV
	dX = rW
	goto ao
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = dV + 1
	bV = d
	goto i
a:
	n = e
	o = f
	p = d
	q = h
	r = g
	s = l
	goto b
C:
	e = b
	f = 472
	goto a
o:
	cv = cs
	cw = b
	cx = l
	cy = d
	cz = ct
	goto ak
h:
	av = aQ
	aw = aR
	ax = b
	ay = l
	az = d
	aA = aS
	goto k
D:
	e = b
	f = 477
	goto a
E:
	lt = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lt {
		goto aq
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lu
	if lu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aq:
	bW = dT
	bX = dP
	bY = dQ
	bZ = dR
	b0 = dS
	b1 = dU
	goto n
ci:
	aT = x
	aU = 465
	aV = j
	aW = i
	aX = k
	aY = 0
	goto m
b4:
	dP = 465
	dQ = j
	dR = i
	dS = k
	dT = cb
	bU = a0
	dU = 0
	goto E
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = j
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cE
	mk = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[43])))
	if ej == cE {
		goto ci
	}
	ek = -2147483647
	el = t
	aj = ej
	a1 = x
	a2 = cE
	goto b5
ah:
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	b = eN
	d = eP
	goto l
cj:
	eJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eJ {
		goto ar
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eK
	if eK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	mv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(mv)+112))
	Y = m.T0[cJ].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if Y != 0 {
		goto ck
	}
	lw = 0
	goto an
as:
	av = u
	aw = 465
	ax = j
	ay = i
	az = k
	aA = 0
	goto k
b8:
	w = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if w != 0 {
		goto cj
	}
	goto as
af:
	*(*int32)(unsafe.Add(a, uint32(cI))) = eG + 1
	a4 = eF
	a5 = cI
	goto ag
cl:
	cd = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eD {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eD + 1
cm:
	cH = *(*int32)(unsafe.Add(a, uint32(u)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741824 <= eE {
		a4 = cd
		a5 = cH
		goto ag
	}
	eF = cd
	cI = cH
	eG = eE
	goto af
ae:
	if a3 < 3 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	mo = m.G1
	mp = m.G38
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_Format(m, mq, mo+88972, c+32)
	a = m.M
	goto as
b7:
	ez = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ez == 2 {
		goto cl
	}
	a3 = ez
	goto ae
cn:
	cG = 0
	eA = 465
	if a3 < cG {
		av = u
		aw = eA
		ax = j
		ay = i
		az = k
		aA = cG
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	eB = m.G1
	if a3 != 0 {
		goto co
	}
	eC = 18628
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eB + eC
	ms = m.G38
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.Env.PyErr_Format(m, mt, eB+37992, c+48)
	a = m.M
	av = u
	aw = eA
	ax = j
	ay = i
	az = k
	aA = cG
	goto k
co:
	eC = 89434
	goto cp
ck:
	a6 = m.T0[cJ].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if a6 == 0 {
		lw = 1
		goto an
	}
	mw = m.T0[cJ].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	mx = Fn8416(m, mw)
	a = m.M
	if !(0 <= mx) {
		dP = 465
		dQ = j
		dR = i
		dS = k
		dT = Y
		bU = w
		dU = a6
		goto E
	}
	eL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eL {
		b = Y
		d = a6
		goto l
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eM
	if eM != 0 {
		b = Y
		d = a6
		goto l
	}
	eN = Y
	eO = w
	eP = a6
	goto ah
ca:
	eU = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= eU {
		eV = eU
		goto cb
	}
	n = b
	o = 466
	p = d
	q = h
	r = g
	s = i
	goto b
cc:
	fo = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[41])))
	cL = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[44])))
	no = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, nn, cL, no)
	a = m.M
	if a7 == 0 {
		goto cq
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fp {
		J = a7
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fp + 1
	J = a7
at:
	ns = *(*int32)(unsafe.Add(a, uint32(J)+4))
	nt = m.G28
	if ns == nt {
		goto cr
	}
	a8 = J
	aG = 0
	fw = -2147483647
	fx = t
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aG
	l = Fn8288(m, a8, fx, fw)
	a = m.M
	if aG == 0 {
		goto F
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fy {
		goto F
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fz
	if fz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
F:
	fA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fA {
		goto au
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fB
	if fB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
au:
	if l != 0 {
		goto ct
	}
	n = b
	o = 470
	p = d
	q = h
	r = g
	s = i
	goto b
cd:
	mY = m.G26
	if eW != mY {
		goto cu
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mZ = m.G26
	if cK != mZ {
		goto cv
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(e7) {
		goto cw
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e8 = m0 * (1 - e7&3)
	if e8 != 0 {
		goto cx
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e9 {
		j = b
		k = d
		goto c
	}
	dW = e9 + 1
	goto ap
ce:
	mF = m.G26
	if ce != mF {
		goto cy
	}
	eX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(eX) {
		goto cz
	}
	mG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eY = mG * (1 - eX&3)
	if eY != 0 {
		goto cA
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if eZ < 1073741824 {
		dV = eZ
		goto B
	}
	bV = d
	goto i
cy:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+87)))
	if mJ&1 == 0 {
		goto G
	}
	mK = m.G27
	e0 = *(*int32)(unsafe.Add(a, uint32(mK)+48))
	if e0 == 0 {
		goto G
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if e1 == 0 {
		goto G
	}
	mL = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	y = mL
	goto d
H:
	r3 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	mI = m.Env.PyFloat_FromDouble(m, base.F64_add(dZ, r3))
	a = m.M
	y = mI
	goto d
cA:
	dZ = base.F64_convert_i32_s(eY)
	goto H
cz:
	l5 = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(l5, float64(-1)) != 0 {
		dZ = l5
		goto H
	}
	mH = m.Env.PyErr_Occurred(m)
	a = m.M
	if mH == 0 {
		dZ = float64(-1)
		goto H
	}
	n = b
	o = 467
	p = d
	q = h
	r = g
	s = i
	goto b
G:
	e2 = *(*int32)(unsafe.Add(a, uint32(ce)+48))
	if e2 == 0 {
		goto p
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if e3 == 0 {
		goto p
	}
	mM = m.G43
	e4 = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	if mM != e4 {
		y = e4
		goto d
	}
	mN = m.G43
	e5 = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < e5 {
		goto p
	}
	mO = m.G43
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = e6
	if e6 != 0 {
		goto p
	}
	mP = m.G43
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 43
	mQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+12))
	mS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = mT
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = mR
	mU = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 80
	mV = m.G13
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+89279, c)
	a = m.M
	n = b
	o = 467
	p = d
	q = h
	r = g
	s = i
	goto b
cu:
	nm = m.Env.PyNumber_Add(m, d, g)
	a = m.M
	y = nm
	goto d
I:
	fj = *(*int32)(unsafe.Add(a, uint32(cK)+48))
	if fj == 0 {
		goto q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	if fk == 0 {
		goto q
	}
	na = m.G43
	fl = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	if na != fl {
		y = fl
		goto d
	}
	nb = m.G43
	fm = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < fm {
		goto q
	}
	nc = m.G43
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = fn
	if fn != 0 {
		goto q
	}
	nd = m.G43
	m.Env.X_Py_Dealloc(m, nd)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 43
	ne = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+12))
	ng = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = nh
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = nf
	ni = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 80
	nj = m.G13
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_Format(m, nk, ni+89279, c+16)
	a = m.M
	n = b
	o = 467
	p = d
	q = h
	r = g
	s = i
	goto b
cv:
	m6 = m.G27
	if cK != m6 {
		goto I
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(fg) {
		goto cB
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fh = m7 * (1 - fg&3)
	if fh != 0 {
		goto cC
	}
	fi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fi {
		j = b
		k = d
		goto c
	}
	dW = fi + 1
	goto ap
av:
	m4 = m.G26
	fe = *(*int32)(unsafe.Add(a, uint32(m4)+48))
	if fe == 0 {
		goto I
	}
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	if ff == 0 {
		goto I
	}
	m5 = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	y = m5
	goto d
cw:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if m3&1 == 0 {
		goto av
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)))
	if fd < 1073741824 {
		dV = fd
		goto B
	}
	bV = d
	goto i
cx:
	fa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fa) {
		goto av
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fb = m1 * (1 - fa&3)
	if fb != 0 {
		goto cD
	}
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= fc {
		bV = d
		goto i
	}
	dV = fc
	goto B
cD:
	m2 = m.Env.PyLong_FromSsize_t(m, fb+e8)
	a = m.M
	y = m2
	goto d
J:
	r4 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	m9 = m.Env.PyFloat_FromDouble(m, base.F64_add(d0, r4))
	a = m.M
	y = m9
	goto d
cC:
	d0 = base.F64_convert_i32_s(fh)
	goto J
cB:
	l6 = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(l6, float64(-1)) != 0 {
		d0 = l6
		goto J
	}
	m8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m8 == 0 {
		d0 = float64(-1)
		goto J
	}
	n = b
	o = 467
	p = d
	q = h
	r = g
	s = i
	goto b
cq:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto aw
	}
	np = m.G15
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_GivenExceptionMatches(m, fq, nq)
	a = m.M
	if nr != 0 {
		goto cE
	}
	n = b
	o = 470
	p = d
	q = h
	r = g
	s = i
	goto b
aw:
	fr = Fn8296(m, cL)
	a = m.M
	if fr != 0 {
		J = fr
		goto at
	}
	n = b
	o = 470
	p = d
	q = h
	r = g
	s = i
	goto b
cE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
cr:
	cM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fs {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fs + 1
cF:
	ft = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ft {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ft + 1
cG:
	fu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fu {
		goto ax
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fv
	if fv != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	a8 = cM
	aG = cN
	fw = 2
	fx = c + 80
	goto cs
ct:
	if i == 0 {
		goto K
	}
	fC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fC {
		goto K
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fD
	if fD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	nu = m.G5
	nv = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[41])))
	if l == nu {
		goto cH
	}
	nw = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[45])))
	nx = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, fE, cO, nx)
	a = m.M
	if a9 == 0 {
		goto cI
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fF {
		K = a9
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fF + 1
	K = a9
ay:
	nB = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[46])))
	nC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if fJ == 0 {
		goto cJ
	}
	nD = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, K, fI)
	a = m.M
	L = nD
cK:
	if L != 0 {
		goto cL
	}
	cs = 472
	ct = K
	goto o
az:
	dP = lq
	dQ = b
	dR = l
	dS = d
	dT = 0
	bU = lr
	dU = ls
	goto E
r:
	bW = cp
	bX = cq
	bY = b
	bZ = l
	b0 = d
	b1 = cr
	goto n
aA:
	aT = ln
	aU = lo
	aV = b
	aW = l
	aX = d
	aY = lp
	goto m
L:
	e = b
	f = 482
	goto a
M:
	e = b
	f = 487
	goto a
N:
	e = b
	f = 492
	goto a
aB:
	jM = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[41])))
	dv = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[45])))
	qK = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, qJ, dv, qK)
	a = m.M
	if bF == 0 {
		goto cM
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jN {
		F = bF
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = jN + 1
	F = bF
aC:
	qO = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[47])))
	qP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(qP)+72))
	if jR == 0 {
		goto cN
	}
	qQ = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, F, jQ)
	a = m.M
	V = qQ
cO:
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if V == 0 {
		goto cP
	}
	if 1073741823 < cl {
		goto aD
	}
	jS = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jS
	if jS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aD:
	qS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	qT = m.G28
	if qS == qT {
		goto cQ
	}
	jX = -2147483647
	bG = V
	jY = t
	aO = 0
cR:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aO
	G = Fn8288(m, bG, jY, jX)
	a = m.M
	if aO == 0 {
		goto O
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jZ {
		goto O
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = j0
	if j0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	j1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < j1 {
		goto aE
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = j2
	if j2 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aE:
	if G == 0 {
		goto P
	}
	qU = m.G11
	if G == qU {
		goto aF
	}
	qV = m.G12
	if G == qV {
		goto aF
	}
	qW = m.G5
	if G != qW {
		goto cS
	}
aF:
	qX = m.G11
	j6 = base.B2i32(G == qX)
cT:
	j7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j7 {
		goto aG
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j8
	if j8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aG:
	if j6 == 0 {
		goto cU
	}
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[48])))
	j9 = m.Env.PySequence_Contains(m, v, qZ)
	a = m.M
	if 0 <= j9 {
		goto cV
	}
	e = b
	f = 510
	goto a
aH:
	gN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gN {
		goto aI
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gO
	if gO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	if gM == 0 {
		goto cW
	}
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[49])))
	gP = m.Env.PySequence_Contains(m, v, oz)
	a = m.M
	if 0 <= gP {
		goto cX
	}
	e = b
	f = 473
	goto a
cH:
	nL = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[50])))
	nM = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, fE, cR, nM)
	a = m.M
	if bb == 0 {
		goto cY
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fY {
		ak = bb
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fY + 1
	ak = bb
aJ:
	f1 = m.Env.PyObject_IsInstance(m, b, ak)
	a = m.M
	nS = m.G5
	if f1 != -1 {
		goto cZ
	}
	aT = ak
	aU = 500
	aV = b
	aW = nS
	aX = d
	aY = 0
	goto m
cI:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto c0
	}
	ny = m.G15
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = m.Env.PyErr_GivenExceptionMatches(m, fG, nz)
	a = m.M
	if nA == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fH = Fn8296(m, cO)
	a = m.M
	if fH == 0 {
		goto C
	}
	K = fH
	goto ay
cJ:
	nE = m.Env.PyObject_GetAttr(m, K, fI)
	a = m.M
	L = nE
	goto cK
cL:
	fK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fK {
		goto aK
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fL
	if fL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aK:
	nF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	nG = m.G28
	if nF == nG {
		goto c1
	}
	fQ = -2147483647
	ba = L
	aH = 0
	fR = t
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aH
	z = Fn8288(m, ba, fR, fQ)
	a = m.M
	if aH == 0 {
		goto Q
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fS {
		goto Q
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fT
	if fT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Q:
	fU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fU {
		goto aL
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fV
	if fV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aL:
	if z == 0 {
		goto C
	}
	nH = m.G11
	if z == nH {
		goto aM
	}
	nI = m.G12
	if z == nI {
		goto aM
	}
	nJ = m.G5
	if z != nJ {
		goto c3
	}
aM:
	nK = m.G11
	gM = base.B2i32(z == nK)
	goto aH
c1:
	cP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fM {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fM + 1
c4:
	fN = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fN {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fN + 1
c5:
	fO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fO {
		goto aN
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fP
	if fP != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aN:
	fQ = 2
	ba = cP
	aH = cQ
	fR = c + 80
	goto c2
c3:
	fW = 0
	fX = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if fW <= fX {
		gM = fX
		goto aH
	}
	aQ = z
	aR = 472
	aS = fW
	goto h
cY:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto aO
	}
	nN = m.G15
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.G5
	nQ = m.Env.PyErr_GivenExceptionMatches(m, fZ, nO)
	a = m.M
	if nQ != 0 {
		goto c6
	}
	n = b
	o = 500
	p = d
	q = h
	r = g
	s = nP
	goto b
aO:
	nR = m.G5
	f0 = Fn8296(m, cR)
	a = m.M
	if f0 != 0 {
		ak = f0
		goto aJ
	}
	n = b
	o = 500
	p = d
	q = h
	r = g
	s = nR
	goto b
c6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cZ:
	f2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f2 {
		goto aP
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f3
	if f3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	if f1 == 0 {
		goto aB
	}
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[51])))
	f4 = m.Env.PySequence_Contains(m, v, nU)
	a = m.M
	nV = m.G5
	if !(0 <= f4) {
		n = b
		o = 501
		p = d
		q = h
		r = g
		s = nV
		goto b
	}
	if f4 != 0 {
		goto c7
	}
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[52])))
	bc = 502
	nY = m.G5
	Z = Fn8283(m, nX)
	a = m.M
	if Z == 0 {
		n = b
		o = bc
		p = d
		q = h
		r = g
		s = nY
		goto b
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	n0 = m.G28
	if nZ == n0 {
		goto c8
	}
	bd = Z
	f9 = -2147483647
	ga = t
	cU = 0
c9:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cU
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = n2
	be = Fn8288(m, bd, ga, f9)
	a = m.M
	Fn8270(m, cU)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gb {
		goto aQ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gc
	if gc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aQ:
	n3 = m.G5
	if be == 0 {
		n = b
		o = bc
		p = d
		q = h
		r = g
		s = n3
		goto b
	}
	gd = 0
	Fn8330(m, be, gd, gd)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(be)))
	n4 = m.G5
	if 1073741823 < ge {
		n = b
		o = bc
		p = d
		q = h
		r = g
		s = n4
		goto b
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gf
	n5 = m.G5
	if gf != 0 {
		n = b
		o = bc
		p = d
		q = h
		r = g
		s = n5
		goto b
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	n6 = m.G5
	n = b
	o = bc
	p = d
	q = h
	r = g
	s = n6
	goto b
c7:
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[51])))
	n9 = m.Env.PySet_Add(m, h, n8)
	a = m.M
	oa = m.G5
	if n9 != -1 {
		goto da
	}
	n = b
	o = 503
	p = d
	q = h
	r = g
	s = oa
	goto b
c8:
	cS = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < f5 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = f5 + 1
db:
	f6 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < f6 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = f6 + 1
dc:
	f7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f7 {
		goto aR
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f8
	if f8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	bd = cS
	f9 = 2
	ga = c + 80
	cU = cT
	goto c9
da:
	gg = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[41])))
	cV = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[53])))
	oc = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, ob, cV, oc)
	a = m.M
	if bf == 0 {
		goto dd
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gh {
		A = bf
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gh + 1
	A = bf
aS:
	gk = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[41])))
	cW = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[54])))
	oj = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, oi, cW, oj)
	a = m.M
	if bg == 0 {
		goto de
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gl {
		al = bg
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gl + 1
	al = bg
aT:
	op = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[55])))
	oq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if gq == 0 {
		goto df
	}
	or = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, b, gp)
	a = m.M
	aI = or
dg:
	ot = m.G5
	if aI != 0 {
		goto dh
	}
	gJ = 504
	gK = ot
	gL = al
di:
	av = A
	aw = gJ
	ax = b
	ay = gK
	az = d
	aA = gL
	goto k
dd:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto aU
	}
	od = m.G15
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.G5
	og = m.Env.PyErr_GivenExceptionMatches(m, gi, oe)
	a = m.M
	if og != 0 {
		goto dj
	}
	n = b
	o = 504
	p = d
	q = h
	r = g
	s = of
	goto b
aU:
	oh = m.G5
	gj = Fn8296(m, cV)
	a = m.M
	if gj != 0 {
		A = gj
		goto aS
	}
	n = b
	o = 504
	p = d
	q = h
	r = g
	s = oh
	goto b
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
aV:
	gJ = 504
	gK = gI
	gL = 0
	goto di
de:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto dk
	}
	ok = m.G15
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.G5
	on = m.Env.PyErr_GivenExceptionMatches(m, gm, ol)
	a = m.M
	if on == 0 {
		gI = om
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	oo = m.G5
	gn = Fn8296(m, cW)
	a = m.M
	if gn == 0 {
		gI = oo
		goto aV
	}
	al = gn
	goto aT
df:
	os = m.Env.PyObject_GetAttr(m, b, gp)
	a = m.M
	aI = os
	goto dg
dh:
	ou = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ov = m.G28
	if ou == ov {
		goto dl
	}
	bh = A
	gv = -2147483646
	aJ = 0
	gw = t
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aJ
	cf = Fn8288(m, bh, gw, gv)
	a = m.M
	if aJ == 0 {
		goto R
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gx {
		goto R
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gy
	if gy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	gz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gz {
		goto aW
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gA
	if gA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aW:
	gB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gB {
		goto aX
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gC
	if gC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aX:
	gD = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gD {
		goto aY
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gE
	if gE != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aY:
	ow = m.G5
	if cf != 0 {
		goto dn
	}
	n = b
	o = 504
	p = d
	q = h
	r = g
	s = ow
	goto b
dl:
	cX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gr {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gr + 1
do:
	gs = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gs {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gs + 1
dp:
	gt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gt {
		goto aZ
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gu
	if gu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aZ:
	bh = cX
	gv = 3
	aJ = cY
	gw = c + 80
	goto dm
dn:
	gF = *(*int32)(unsafe.Add(a, uint32(b)))
	ox = m.G5
	if 1073741823 < gF {
		j = cf
		i = ox
		k = d
		goto c
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gG
	gH = m.G5
	if gG != 0 {
		j = cf
		i = gH
		k = d
		goto c
	}
	ar = g
	as = cf
	at = b
	au = gH
	goto f
cW:
	g7 = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[41])))
	c3 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[45])))
	oO = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, oN, c3, oO)
	a = m.M
	if bl == 0 {
		goto dq
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < g8 {
		N = bl
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = g8 + 1
	N = bl
a0:
	oS = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[47])))
	oT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(oT)+72))
	if hc == 0 {
		goto dr
	}
	oU = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, N, hb)
	a = m.M
	O = oU
ds:
	if O != 0 {
		goto dt
	}
	lq = 477
	lr = N
	ls = 0
	goto az
cX:
	if gP != 0 {
		goto du
	}
	bi = 474
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[52])))
	aa = Fn8283(m, oB)
	a = m.M
	if aa == 0 {
		e = b
		f = bi
		goto a
	}
	oC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oD = m.G28
	if oC == oD {
		goto dv
	}
	bj = aa
	gU = -2147483647
	gV = t
	c1 = 0
dw:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c1
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = oF
	bk = Fn8288(m, bj, gV, gU)
	a = m.M
	Fn8270(m, c1)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gW {
		goto a1
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gX
	if gX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a1:
	if bk == 0 {
		e = b
		f = bi
		goto a
	}
	gY = 0
	Fn8330(m, bk, gY, gY)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gZ {
		e = b
		f = bi
		goto a
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g0
	if g0 != 0 {
		e = b
		f = bi
		goto a
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	e = b
	f = bi
	goto a
du:
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[49])))
	oI = m.Env.PySet_Add(m, h, oH)
	a = m.M
	if oI != -1 {
		goto dx
	}
	e = b
	f = 475
	goto a
dv:
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gQ {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gQ + 1
dy:
	gR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gR {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gR + 1
dz:
	gS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gS {
		goto a2
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gT
	if gT != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a2:
	bj = cZ
	gU = 2
	gV = c + 80
	c1 = c0
	goto dw
dx:
	oJ = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[56])))
	oK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(oK)+72))
	if g2 == 0 {
		goto dA
	}
	oL = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, b, g1)
	a = m.M
	am = oL
dB:
	if am != 0 {
		goto dC
	}
	e = b
	f = 476
	goto a
dA:
	oM = m.Env.PyObject_GetAttr(m, b, g1)
	a = m.M
	am = oM
	goto dB
dC:
	c2 = 0
	cg = Fn8419(m, am, c2, c2)
	a = m.M
	if cg == 0 {
		aQ = am
		aR = 476
		aS = c2
		goto h
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g3 {
		goto a3
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g4
	if g4 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a3:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g5 {
		j = cg
		i = l
		k = d
		goto c
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g6
	if g6 != 0 {
		j = cg
		i = l
		k = d
		goto c
	}
	ar = g
	as = cg
	at = b
	au = l
	goto f
dq:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dD
	}
	oP = m.G15
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_GivenExceptionMatches(m, g9, oQ)
	a = m.M
	if oR == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	ha = Fn8296(m, c3)
	a = m.M
	if ha == 0 {
		goto D
	}
	N = ha
	goto a0
dr:
	oV = m.Env.PyObject_GetAttr(m, N, hb)
	a = m.M
	O = oV
	goto ds
dt:
	hd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hd {
		goto a4
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = he
	if he != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a4:
	oW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	oX = m.G28
	if oW == oX {
		goto dE
	}
	hj = -2147483647
	bm = O
	aK = 0
	hk = t
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aK
	B = Fn8288(m, bm, hk, hj)
	a = m.M
	if aK == 0 {
		goto S
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hl {
		goto S
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hm
	if hm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	hn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hn {
		goto a5
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ho
	if ho != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a5:
	if B == 0 {
		goto D
	}
	oY = m.G11
	if B == oY {
		goto a6
	}
	oZ = m.G12
	if B == oZ {
		goto a6
	}
	o0 = m.G5
	if B != o0 {
		goto dG
	}
a6:
	o1 = m.G11
	hr = base.B2i32(B == o1)
dH:
	hs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hs {
		goto a7
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ht
	if ht != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a7:
	if hr == 0 {
		goto dI
	}
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[48])))
	hu = m.Env.PySequence_Contains(m, v, o3)
	a = m.M
	if 0 <= hu {
		goto dJ
	}
	e = b
	f = 478
	goto a
dE:
	c4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hf {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hf + 1
dK:
	hg = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hg {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hg + 1
dL:
	hh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hh {
		goto a8
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hi
	if hi != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a8:
	hj = 2
	bm = c4
	aK = c5
	hk = c + 80
	goto dF
dG:
	hp = 0
	hq = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if hp <= hq {
		hr = hq
		goto dH
	}
	cp = B
	cq = 477
	cr = hp
	goto r
dI:
	hM = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[41])))
	da = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[45])))
	pi = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, ph, da, pi)
	a = m.M
	if bq == 0 {
		goto dM
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hN {
		P = bq
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = hN + 1
	P = bq
a9:
	pm = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[57])))
	pn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(pn)+72))
	if hR == 0 {
		goto dN
	}
	po = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, P, hQ)
	a = m.M
	Q = po
dO:
	if Q != 0 {
		goto dP
	}
	cs = 482
	ct = P
	goto o
dJ:
	if hu != 0 {
		goto dQ
	}
	bn = 479
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[52])))
	ab = Fn8283(m, o5)
	a = m.M
	if ab == 0 {
		e = b
		f = bn
		goto a
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	o7 = m.G28
	if o6 == o7 {
		goto dR
	}
	bo = ab
	hz = -2147483647
	hA = t
	c8 = 0
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c8
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = o9
	bp = Fn8288(m, bo, hA, hz)
	a = m.M
	Fn8270(m, c8)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hB {
		goto ba
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hC
	if hC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ba:
	if bp == 0 {
		e = b
		f = bn
		goto a
	}
	hD = 0
	Fn8330(m, bp, hD, hD)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hE {
		e = b
		f = bn
		goto a
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hF
	if hF != 0 {
		e = b
		f = bn
		goto a
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	e = b
	f = bn
	goto a
dQ:
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[48])))
	pc = m.Env.PySet_Add(m, h, pb)
	a = m.M
	if pc != -1 {
		goto dT
	}
	e = b
	f = 480
	goto a
dR:
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hv {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = hv + 1
dU:
	hw = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hw {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = hw + 1
dV:
	hx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hx {
		goto bb
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hy
	if hy != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bb:
	bo = c6
	hz = 2
	hA = c + 80
	c8 = c7
	goto dS
dT:
	pd = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[56])))
	pe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(pe)+72))
	if hH == 0 {
		goto dW
	}
	pf = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, b, hG)
	a = m.M
	an = pf
dX:
	if an != 0 {
		goto dY
	}
	e = b
	f = 481
	goto a
dW:
	pg = m.Env.PyObject_GetAttr(m, b, hG)
	a = m.M
	an = pg
	goto dX
dY:
	c9 = 0
	ch = Fn8419(m, an, c9, c9)
	a = m.M
	if ch == 0 {
		ln = an
		lo = 481
		lp = c9
		goto aA
	}
	hI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hI {
		goto bc
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hJ
	if hJ != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bc:
	hK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hK {
		j = ch
		i = l
		k = d
		goto c
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hL
	if hL != 0 {
		j = ch
		i = l
		k = d
		goto c
	}
	ar = g
	as = ch
	at = b
	au = l
	goto f
dM:
	hO = m.Env.PyErr_Occurred(m)
	a = m.M
	if hO == 0 {
		goto dZ
	}
	pj = m.G15
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = m.Env.PyErr_GivenExceptionMatches(m, hO, pk)
	a = m.M
	if pl == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	hP = Fn8296(m, da)
	a = m.M
	if hP == 0 {
		goto L
	}
	P = hP
	goto a9
dN:
	pp = m.Env.PyObject_GetAttr(m, P, hQ)
	a = m.M
	Q = pp
	goto dO
dP:
	hS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hS {
		goto bd
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hT
	if hT != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bd:
	pq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	pr = m.G28
	if pq == pr {
		goto d0
	}
	hY = -2147483647
	br = Q
	aL = 0
	hZ = t
d1:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aL
	C = Fn8288(m, br, hZ, hY)
	a = m.M
	if aL == 0 {
		goto T
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h0 {
		goto T
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h1
	if h1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
T:
	h2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h2 {
		goto be
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h3
	if h3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
be:
	if C == 0 {
		goto L
	}
	ps = m.G11
	if C == ps {
		goto bf
	}
	pt = m.G12
	if C == pt {
		goto bf
	}
	pu = m.G5
	if C != pu {
		goto d2
	}
bf:
	pv = m.G11
	h6 = base.B2i32(C == pv)
d3:
	h7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h7 {
		goto bg
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h8
	if h8 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bg:
	if h6 == 0 {
		goto d4
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[58])))
	h9 = m.Env.PySequence_Contains(m, v, px)
	a = m.M
	if 0 <= h9 {
		goto d5
	}
	e = b
	f = 483
	goto a
d0:
	db = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hU {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = hU + 1
d6:
	hV = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hV {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hV + 1
d7:
	hW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hW {
		goto bh
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hX
	if hX != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bh:
	hY = 2
	br = db
	aL = dc
	hZ = c + 80
	goto d1
d2:
	h4 = 0
	h5 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if h4 <= h5 {
		h6 = h5
		goto d3
	}
	aQ = C
	aR = 482
	aS = h4
	goto h
d4:
	is = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[41])))
	dh = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[45])))
	pM = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, pL, dh, pM)
	a = m.M
	if bv == 0 {
		goto d8
	}
	it = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < it {
		R = bv
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = it + 1
	R = bv
bi:
	pQ = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[59])))
	pR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(pR)+72))
	if ix == 0 {
		goto d9
	}
	pS = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, R, iw)
	a = m.M
	S = pS
ea:
	if S != 0 {
		goto eb
	}
	lq = 487
	lr = R
	ls = 0
	goto az
d5:
	if h9 != 0 {
		goto ec
	}
	bs = 484
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[52])))
	ac = Fn8283(m, pz)
	a = m.M
	if ac == 0 {
		e = b
		f = bs
		goto a
	}
	pA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	pB = m.G28
	if pA == pB {
		goto ed
	}
	bt = ac
	ie = -2147483647
	ig = t
	df = 0
ee:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = df
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = pD
	bu = Fn8288(m, bt, ig, ie)
	a = m.M
	Fn8270(m, df)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ih {
		goto bj
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ii
	if ii != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bj:
	if bu == 0 {
		e = b
		f = bs
		goto a
	}
	ij = 0
	Fn8330(m, bu, ij, ij)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ik {
		e = b
		f = bs
		goto a
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = il
	if il != 0 {
		e = b
		f = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	e = b
	f = bs
	goto a
ec:
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[58])))
	pG = m.Env.PySet_Add(m, h, pF)
	a = m.M
	if pG != -1 {
		goto ef
	}
	e = b
	f = 485
	goto a
ed:
	dd = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	de = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ia {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ia + 1
eg:
	ib = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ib {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = ib + 1
eh:
	ic = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ic {
		goto bk
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = id
	if id != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bk:
	bt = dd
	ie = 2
	ig = c + 80
	df = de
	goto ee
ef:
	pH = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[56])))
	pI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	in = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if in == 0 {
		goto ei
	}
	pJ = m.T0[in].(func(*base.Module, int32, int32) int32)(m, b, im)
	a = m.M
	ao = pJ
ej:
	if ao != 0 {
		goto ek
	}
	e = b
	f = 486
	goto a
ei:
	pK = m.Env.PyObject_GetAttr(m, b, im)
	a = m.M
	ao = pK
	goto ej
ek:
	dg = 0
	ci = Fn8419(m, ao, dg, dg)
	a = m.M
	if ci == 0 {
		aQ = ao
		aR = 486
		aS = dg
		goto h
	}
	io = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < io {
		goto bl
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ip
	if ip != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bl:
	iq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iq {
		j = ci
		i = l
		k = d
		goto c
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ir
	if ir != 0 {
		j = ci
		i = l
		k = d
		goto c
	}
	ar = g
	as = ci
	at = b
	au = l
	goto f
d8:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto el
	}
	pN = m.G15
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = m.Env.PyErr_GivenExceptionMatches(m, iu, pO)
	a = m.M
	if pP == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
el:
	iv = Fn8296(m, dh)
	a = m.M
	if iv == 0 {
		goto M
	}
	R = iv
	goto bi
d9:
	pT = m.Env.PyObject_GetAttr(m, R, iw)
	a = m.M
	S = pT
	goto ea
eb:
	iy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iy {
		goto bm
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iz
	if iz != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bm:
	pU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	pV = m.G28
	if pU == pV {
		goto em
	}
	iE = -2147483647
	bw = S
	aM = 0
	iF = t
en:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aM
	D = Fn8288(m, bw, iF, iE)
	a = m.M
	if aM == 0 {
		goto U
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iG {
		goto U
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iH
	if iH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
U:
	iI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iI {
		goto bn
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iJ
	if iJ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bn:
	if D == 0 {
		goto M
	}
	pW = m.G11
	if D == pW {
		goto bo
	}
	pX = m.G12
	if D == pX {
		goto bo
	}
	pY = m.G5
	if D != pY {
		goto eo
	}
bo:
	pZ = m.G11
	iM = base.B2i32(D == pZ)
ep:
	iN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iN {
		goto bp
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iO
	if iO != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bp:
	if iM == 0 {
		goto eq
	}
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[60])))
	iP = m.Env.PySequence_Contains(m, v, p1)
	a = m.M
	if 0 <= iP {
		goto er
	}
	e = b
	f = 488
	goto a
em:
	di = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(S)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iA {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = iA + 1
es:
	iB = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < iB {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = iB + 1
et:
	iC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iC {
		goto bq
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iD
	if iD != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bq:
	iE = 2
	bw = di
	aM = dj
	iF = c + 80
	goto en
eo:
	iK = 0
	iL = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if iK <= iL {
		iM = iL
		goto ep
	}
	cp = D
	cq = 487
	cr = iK
	goto r
eq:
	i7 = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[41])))
	do = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[45])))
	qg = *(*int32)(unsafe.Add(a, uint32(do)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, qf, do, qg)
	a = m.M
	if bA == 0 {
		goto eu
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < i8 {
		T = bA
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = i8 + 1
	T = bA
br:
	qk = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[61])))
	ql = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(ql)+72))
	if jc == 0 {
		goto ev
	}
	qm = m.T0[jc].(func(*base.Module, int32, int32) int32)(m, T, jb)
	a = m.M
	U = qm
ew:
	if U != 0 {
		goto ex
	}
	cs = 492
	ct = T
	goto o
er:
	if iP != 0 {
		goto ey
	}
	bx = 489
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[52])))
	ad = Fn8283(m, p3)
	a = m.M
	if ad == 0 {
		e = b
		f = bx
		goto a
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	p5 = m.G28
	if p4 == p5 {
		goto ez
	}
	by = ad
	iU = -2147483647
	iV = t
	dm = 0
eA:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dm
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p7
	bz = Fn8288(m, by, iV, iU)
	a = m.M
	Fn8270(m, dm)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iW {
		goto bs
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iX
	if iX != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bs:
	if bz == 0 {
		e = b
		f = bx
		goto a
	}
	iY = 0
	Fn8330(m, bz, iY, iY)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iZ {
		e = b
		f = bx
		goto a
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = i0
	if i0 != 0 {
		e = b
		f = bx
		goto a
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	e = b
	f = bx
	goto a
ey:
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[60])))
	qa = m.Env.PySet_Add(m, h, p9)
	a = m.M
	if qa != -1 {
		goto eB
	}
	e = b
	f = 490
	goto a
ez:
	dk = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < iQ {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = iQ + 1
eC:
	iR = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < iR {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = iR + 1
eD:
	iS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iS {
		goto bt
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iT
	if iT != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bt:
	by = dk
	iU = 2
	iV = c + 80
	dm = dl
	goto eA
eB:
	qb = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[56])))
	qc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(qc)+72))
	if i2 == 0 {
		goto eE
	}
	qd = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, b, i1)
	a = m.M
	ap = qd
eF:
	if ap != 0 {
		goto eG
	}
	e = b
	f = 491
	goto a
eE:
	qe = m.Env.PyObject_GetAttr(m, b, i1)
	a = m.M
	ap = qe
	goto eF
eG:
	dn = 0
	cj = Fn8419(m, ap, dn, dn)
	a = m.M
	if cj == 0 {
		ln = ap
		lo = 491
		lp = dn
		goto aA
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < i3 {
		goto bu
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = i4
	if i4 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bu:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i5 {
		j = cj
		i = l
		k = d
		goto c
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i6
	if i6 != 0 {
		j = cj
		i = l
		k = d
		goto c
	}
	ar = g
	as = cj
	at = b
	au = l
	goto f
eu:
	i9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i9 == 0 {
		goto eH
	}
	qh = m.G15
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_GivenExceptionMatches(m, i9, qi)
	a = m.M
	if qj == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eH:
	ja = Fn8296(m, do)
	a = m.M
	if ja == 0 {
		goto N
	}
	T = ja
	goto br
ev:
	qn = m.Env.PyObject_GetAttr(m, T, jb)
	a = m.M
	U = qn
	goto ew
ex:
	jd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jd {
		goto bv
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = je
	if je != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bv:
	qo = *(*int32)(unsafe.Add(a, uint32(U)+4))
	qp = m.G28
	if qo == qp {
		goto eI
	}
	jj = -2147483647
	bB = U
	aN = 0
	jk = t
eJ:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aN
	E = Fn8288(m, bB, jk, jj)
	a = m.M
	if aN == 0 {
		goto V
	}
	jl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jl {
		goto V
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jm
	if jm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
V:
	jn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jn {
		goto bw
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = jo
	if jo != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bw:
	if E == 0 {
		goto N
	}
	qq = m.G11
	if E == qq {
		goto bx
	}
	qr = m.G12
	if E == qr {
		goto bx
	}
	qs = m.G5
	if E != qs {
		goto eK
	}
bx:
	qt = m.G11
	jr = base.B2i32(E == qt)
eL:
	js = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < js {
		goto by
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jt
	if jt != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
by:
	if jr == 0 {
		goto aB
	}
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[62])))
	ju = m.Env.PySequence_Contains(m, v, qv)
	a = m.M
	if 0 <= ju {
		goto eM
	}
	e = b
	f = 493
	goto a
eI:
	dp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < jf {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = jf + 1
eN:
	jg = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < jg {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = jg + 1
eO:
	jh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jh {
		goto bz
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ji
	if ji != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bz:
	jj = 2
	bB = dp
	aN = dq
	jk = c + 80
	goto eJ
eK:
	jp = 0
	jq = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if jp <= jq {
		jr = jq
		goto eL
	}
	aQ = E
	aR = 492
	aS = jp
	goto h
eM:
	if ju != 0 {
		goto eP
	}
	bC = 494
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[52])))
	ae = Fn8283(m, qx)
	a = m.M
	if ae == 0 {
		e = b
		f = bC
		goto a
	}
	qy = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	qz = m.G28
	if qy == qz {
		goto eQ
	}
	bD = ae
	jz = -2147483647
	jA = t
	dt = 0
eR:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dt
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = qB
	bE = Fn8288(m, bD, jA, jz)
	a = m.M
	Fn8270(m, dt)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jB {
		goto bA
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jC
	if jC != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bA:
	if bE == 0 {
		e = b
		f = bC
		goto a
	}
	jD = 0
	Fn8330(m, bE, jD, jD)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jE {
		e = b
		f = bC
		goto a
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jF
	if jF != 0 {
		e = b
		f = bC
		goto a
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	e = b
	f = bC
	goto a
eP:
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[62])))
	qE = m.Env.PySet_Add(m, h, qD)
	a = m.M
	if qE != -1 {
		goto eS
	}
	e = b
	f = 495
	goto a
eQ:
	dr = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < jv {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = jv + 1
eT:
	jw = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < jw {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = jw + 1
eU:
	jx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jx {
		goto bB
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jy
	if jy != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bB:
	bD = dr
	jz = 2
	jA = c + 80
	dt = ds
	goto eR
eS:
	qF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[56])))
	qG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(qG)+72))
	if jH == 0 {
		goto eV
	}
	qH = m.T0[jH].(func(*base.Module, int32, int32) int32)(m, b, jG)
	a = m.M
	aq = qH
eW:
	if aq != 0 {
		goto eX
	}
	e = b
	f = 496
	goto a
eV:
	qI = m.Env.PyObject_GetAttr(m, b, jG)
	a = m.M
	aq = qI
	goto eW
eX:
	du = 0
	ck = Fn8419(m, aq, du, du)
	a = m.M
	if ck == 0 {
		aQ = aq
		aR = 496
		aS = du
		goto h
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jI {
		goto bC
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jJ
	if jJ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bC:
	jK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jK {
		j = ck
		i = l
		k = d
		goto c
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = jL
	if jL != 0 {
		j = ck
		i = l
		k = d
		goto c
	}
	ar = g
	as = ck
	at = b
	au = l
	goto f
P:
	e = b
	f = 509
	goto a
cM:
	jO = m.Env.PyErr_Occurred(m)
	a = m.M
	if jO == 0 {
		goto eY
	}
	qL = m.G15
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = m.Env.PyErr_GivenExceptionMatches(m, jO, qM)
	a = m.M
	if qN == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	jP = Fn8296(m, dv)
	a = m.M
	if jP == 0 {
		goto P
	}
	F = jP
	goto aC
cN:
	qR = m.Env.PyObject_GetAttr(m, F, jQ)
	a = m.M
	V = qR
	goto cO
cP:
	dy = 509
	if 1073741823 < cl {
		e = b
		f = dy
		goto a
	}
	j5 = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = j5
	if j5 != 0 {
		e = b
		f = dy
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = b
	f = dy
	goto a
cQ:
	dw = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < jT {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = jT + 1
eZ:
	jU = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < jU {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = jU + 1
e0:
	jV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jV {
		goto bD
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jW
	if jW != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bD:
	jX = 2
	bG = dw
	jY = c + 80
	aO = dx
	goto cR
cS:
	j3 = 0
	j4 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if j3 <= j4 {
		j6 = j4
		goto cT
	}
	cp = G
	cq = 509
	cr = j3
	goto r
bE:
	e = b
	f = 514
	goto a
e:
	k8 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[41])))
	dM = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[63])))
	rQ = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, rP, dM, rQ)
	a = m.M
	if bS == 0 {
		goto e1
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < k9 {
		X = bS
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = k9 + 1
	X = bS
bF:
	rU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	rV = m.G28
	if rU == rV {
		goto e2
	}
	aP = 0
	bT = X
	lg = c + 80 | 4
	lh = -2147483645
e3:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aP
	li = Fn8288(m, bT, lg, lh)
	a = m.M
	if aP == 0 {
		goto W
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lj {
		goto W
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lk
	if lk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
W:
	ll = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ll {
		goto bG
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lm
	if lm != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bG:
	if li == 0 {
		goto X
	}
	b6 = I
	b7 = d
	lP = li
	b8 = h
	b9 = g
	ca = l
	goto bY
Y:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	I = dL
	goto e
cU:
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[45])))
	ag = Fn8283(m, rc)
	a = m.M
	if ag == 0 {
		goto bE
	}
	rd = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[46])))
	re = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if ko == 0 {
		goto e4
	}
	rf = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, ag, kn)
	a = m.M
	W = rf
e5:
	if W != 0 {
		goto e6
	}
	cs = 514
	ct = ag
	goto o
cV:
	if j9 != 0 {
		goto e7
	}
	bH = 511
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[52])))
	af = Fn8283(m, q1)
	a = m.M
	if af == 0 {
		e = b
		f = bH
		goto a
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	q3 = m.G28
	if q2 == q3 {
		goto e8
	}
	bI = af
	ke = -2147483647
	kf = t
	dB = 0
e9:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dB
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = q5
	bJ = Fn8288(m, bI, kf, ke)
	a = m.M
	Fn8270(m, dB)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kg {
		goto bH
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = kh
	if kh != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bH:
	if bJ == 0 {
		e = b
		f = bH
		goto a
	}
	ki = 0
	Fn8330(m, bJ, ki, ki)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kj {
		e = b
		f = bH
		goto a
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kk
	if kk != 0 {
		e = b
		f = bH
		goto a
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	e = b
	f = bH
	goto a
e7:
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[48])))
	q8 = m.Env.PySet_Add(m, h, q7)
	a = m.M
	if q8 != -1 {
		goto fa
	}
	e = b
	f = 512
	goto a
e8:
	dz = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ka = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ka {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = ka + 1
fb:
	kb = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < kb {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = kb + 1
fc:
	kc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kc {
		goto bI
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kd
	if kd != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bI:
	bI = dz
	ke = 2
	kf = c + 80
	dB = dA
	goto e9
fa:
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[64])))
	cm = Fn8283(m, ra)
	a = m.M
	if cm == 0 {
		e = b
		f = 513
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kl {
		I = cm
		goto e
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = km
	if km == 0 {
		dL = cm
		goto Y
	}
	I = cm
	goto e
e4:
	rg = m.Env.PyObject_GetAttr(m, ag, kn)
	a = m.M
	W = rg
	goto e5
e6:
	kp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kp {
		goto bJ
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kq
	if kq != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bJ:
	rh = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ri = m.G28
	if rh == ri {
		goto fd
	}
	kv = -2147483647
	bK = W
	kw = t
	dE = 0
fe:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dE
	H = Fn8288(m, bK, kw, kv)
	a = m.M
	Fn8270(m, dE)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kx {
		goto bK
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ky
	if ky != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bK:
	if H == 0 {
		goto bE
	}
	rj = m.G11
	if H == rj {
		goto bL
	}
	rk = m.G12
	if H == rk {
		goto bL
	}
	rl = m.G5
	if H != rl {
		goto ff
	}
bL:
	rm = m.G11
	kB = base.B2i32(H == rm)
fg:
	kC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kC {
		goto bM
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kD
	if kD != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bM:
	if kB == 0 {
		goto fh
	}
	rn = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[49])))
	kE = m.Env.PySequence_Contains(m, v, ro)
	a = m.M
	if 0 <= kE {
		goto fi
	}
	e = b
	f = 515
	goto a
fd:
	dC = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < kr {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = kr + 1
fj:
	ks = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ks {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = ks + 1
fk:
	kt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kt {
		goto bN
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ku
	if ku != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bN:
	kv = 2
	bK = dC
	kw = c + 80
	dE = dD
	goto fe
ff:
	kz = 0
	kA = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if kz <= kA {
		kB = kA
		goto fg
	}
	cp = H
	cq = 514
	cr = kz
	goto r
fh:
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[50])))
	bO = Fn8283(m, rB)
	a = m.M
	if bO != 0 {
		goto fl
	}
	e = b
	f = 519
	goto a
fi:
	if kE != 0 {
		goto fm
	}
	bL = 516
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[52])))
	ah = Fn8283(m, rq)
	a = m.M
	if ah == 0 {
		e = b
		f = bL
		goto a
	}
	rr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	rs = m.G28
	if rr == rs {
		goto fn
	}
	bM = ah
	kJ = -2147483647
	kK = t
	dH = 0
fo:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dH
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ru
	bN = Fn8288(m, bM, kK, kJ)
	a = m.M
	Fn8270(m, dH)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kL {
		goto bO
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kM
	if kM != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bO:
	if bN == 0 {
		e = b
		f = bL
		goto a
	}
	kN = 0
	Fn8330(m, bN, kN, kN)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kO {
		e = b
		f = bL
		goto a
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kP
	if kP != 0 {
		e = b
		f = bL
		goto a
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	e = b
	f = bL
	goto a
fm:
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[49])))
	rx = m.Env.PySet_Add(m, h, rw)
	a = m.M
	if rx != -1 {
		goto fp
	}
	e = b
	f = 517
	goto a
fn:
	dF = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	kF = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < kF {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = kF + 1
fq:
	kG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < kG {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = kG + 1
fr:
	kH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kH {
		goto bP
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kI
	if kI != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bP:
	bM = dF
	kJ = 2
	kK = c + 80
	dH = dG
	goto fo
fp:
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[64])))
	cn = Fn8283(m, rz)
	a = m.M
	if cn == 0 {
		e = b
		f = 518
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kQ {
		I = cn
		goto e
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kR
	if kR == 0 {
		dL = cn
		goto Y
	}
	I = cn
	goto e
fl:
	kS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kS {
		goto bQ
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kT
	if kT != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bQ:
	if b != bO {
		I = b
		goto e
	}
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[51])))
	kU = m.Env.PySequence_Contains(m, v, rD)
	a = m.M
	if !(0 <= kU) {
		e = b
		f = 520
		goto a
	}
	if kU != 0 {
		goto fs
	}
	bP = 521
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[52])))
	ai = Fn8283(m, rF)
	a = m.M
	if ai == 0 {
		e = b
		f = bP
		goto a
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	rH = m.G28
	if rG == rH {
		goto ft
	}
	bQ = ai
	kZ = -2147483647
	k0 = t
	dK = 0
fu:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dK
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = rJ
	bR = Fn8288(m, bQ, k0, kZ)
	a = m.M
	Fn8270(m, dK)
	a = m.M
	k1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < k1 {
		goto bR
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = k2
	if k2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bR:
	if bR == 0 {
		e = b
		f = bP
		goto a
	}
	k3 = 0
	Fn8330(m, bR, k3, k3)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < k4 {
		e = b
		f = bP
		goto a
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = k5
	if k5 != 0 {
		e = b
		f = bP
		goto a
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	e = b
	f = bP
	goto a
fs:
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[51])))
	rM = m.Env.PySet_Add(m, h, rL)
	a = m.M
	if rM != -1 {
		goto fv
	}
	e = b
	f = 522
	goto a
ft:
	dI = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	kV = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < kV {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = kV + 1
fw:
	kW = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < kW {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = kW + 1
fx:
	kX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kX {
		goto bS
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kY
	if kY != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bS:
	bQ = dI
	kZ = 2
	k0 = c + 80
	dK = dJ
	goto fu
fv:
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[64])))
	co = Fn8283(m, rO)
	a = m.M
	if co == 0 {
		e = b
		f = 523
		goto a
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k6 {
		I = co
		goto e
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k7
	if k7 != 0 {
		I = co
		goto e
	}
	dL = co
	goto Y
X:
	e = I
	f = 525
	goto a
e1:
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la == 0 {
		goto fy
	}
	rR = m.G15
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	rT = m.Env.PyErr_GivenExceptionMatches(m, la, rS)
	a = m.M
	if rT == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fy:
	lb = Fn8296(m, dM)
	a = m.M
	if lb == 0 {
		goto X
	}
	X = lb
	goto bF
e2:
	dN = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < lc {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = lc + 1
fz:
	ld = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ld {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = ld + 1
fA:
	le = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < le {
		goto bT
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lf
	if lf != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bT:
	aP = dO
	bT = dN
	lg = c + 80
	lh = 4
	goto e3
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lw
	lA = m.G1
	if Y != 0 {
		goto fB
	}
	lB = 18628
fC:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = lA + lB
	rY = m.G38
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	r0 = m.Env.PyErr_Format(m, rZ, lA+37992, c+64)
	a = m.M
	bW = Y
	bX = lz
	bY = j
	bZ = i
	b0 = k
	b1 = dY
	goto n
fB:
	lB = 89434
	goto fC
}
func Fn9718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, v3, b, v4, iQ, v5, iR, v6, v7, a8, iS, aq, iT, v8, fZ, v9 int32
	var cU, iU, iV, wa, wb, wc, iW, ar, wd, iX, we, iY, wf, wg, c, as int32
	var iZ, i0, i1, i2, aM, aN, i3, aO, i, i4, h, e, f, g, k, l int32
	var at, au, i5, i6, i7, i8, wh, wi, wj, wk, wl, wm, wn, co, f0, wo int32
	var wp, f1, cV, i9, ja, f2, f3, f4, jb, jc, eh, aP, ei, wq, wr, ws int32
	var J, jd, je, jf, jg, f5, jh, ji, jj, jk, wt, wu, jl, jm, f6, jn int32
	var wv, jo, ej, jp, jq, cW, ww, wx, wy, wz, jr, js, jt, wA, wB, wC int32
	var f7, ju, cX, jv, cY, jw, jx, S, jy, jz, wD, f8, f9, cZ, jA, wE int32
	var wF, jB, jC, jD, jE, d, j, jF, jG, jH, jI, jJ, jK, wG, wH, cp int32
	var ga, jL, jM, jN, wI, wJ, wK, wL, wM, wN, wO, wP, jO, jP, jQ, jR int32
	var jS, wQ, jT, cq, av, jU, gb, jV, jW, jX, gc, jY, jZ, j0, wR, wS int32
	var j1, j2, wT, wU, aw, wV, wW, wX, aQ, j3, gd, ge, wY, wZ, w0, j4 int32
	var w1, w2, j5, j6, j7, j8, j9, cr, ka, kb, kc, kd, ke, gf, w3, w4 int32
	var gg, c0, kf, kg, gh, gi, gj, kh, ki, ek, c1, el, w5, cs, kj, kk int32
	var gk, kl, km, kn, ko, gl, kp, kq, w6, kr, ks, w7, w8, w9, xa, xb int32
	var kt, gm, xc, ku, kv, xd, xe, xf, kw, xg, xh, ct, gn, kx, ky, kz int32
	var xi, xj, xk, xl, xm, xn, xo, xp, kA, kB, xq, a9, xr, xs, kC, gp int32
	var kD, xt, xu, c2, gq, kE, kF, kG, xv, xw, xx, xy, xz, xA, xB, xC int32
	var kH, kI, xD, cu, kJ, gr, xE, c3, xF, xG, c4, kK, kL, xH, al, kM int32
	var kN, xI, xJ, xK, xL, xM, gs, kO, kP, kQ, kR, kS, N, xN, gt, ba int32
	var xO, kT, gu, kU, gv, kV, xP, cv, ax, ay, kW, kX, kY, kZ, xQ, xR int32
	var xS, xT, xU, xV, xW, cw, em, xX, xY, gw, cx, k0, k1, gx, gy, k2 int32
	var k3, bb, en, eo, xZ, x0, x1, x2, ep, k4, k5, k6, k7, k8, k9, la int32
	var K, lb, x3, x4, lc, ld, eq, le, x5, lf, gz, lg, lh, c5, gA, x6 int32
	var x7, x8, x9, li, lj, lk, ya, yb, yc, c6, ll, gB, lm, c7, ln, lo int32
	var lp, lq, gC, lr, yd, gD, aR, ye, ls, lt, gE, lu, lv, lw, yf, lx int32
	var ly, yg, yh, yi, yj, yk, yl, gF, lz, lA, lB, lC, lD, lE, lF, lG int32
	var D, c8, lH, lI, lJ, lK, aS, lL, lM, ym, lN, lO, yn, yo, yp, yq int32
	var lP, yr, gG, lQ, lR, lS, lT, ys, yt, yu, yv, yw, yx, yy, af, lU int32
	var lV, lW, yz, yA, L, lX, gH, lY, lZ, l2, l3, l4, l5, yB, yC, yD int32
	var yE, l6, l7, l8, l9, yF, gI, yG, c9, ma, mb, yH, yI, yJ, gJ, yK int32
	var yL, er, O, mc, md, me, gK, yM, yN, aT, mf, yO, yP, da, mg, mh int32
	var mi, mj, mk, ml, aU, yQ, yR, es, et, mm, mn, mo, mp, mq, db, cy int32
	var mr, bc, ms, mt, mu, mv, mw, yS, mx, yT, my, yU, yV, mz, mA, mB int32
	var mC, mD, dc, cz, cA, mE, mF, mG, mH, mI, mJ, bd, be, dd, de, df int32
	var dg, yW, eu, ev, ew, ex, ey, mK, ez, eA, eB, eC, eD, eE, mL, mM int32
	var bf, bg, bh, bi, bj, eF, eG, eH, eI, eJ, az, mN, eK, mO, mP, mQ int32
	var eL, mR, mS, eM, mT, mU, aV, gL, mV, cB, mW, cC, mX, aA, B, mY int32
	var yX, gM, yY, dh, mZ, m0, yZ, y0, y1, gN, eN, y2, m1, y3, m2, y4 int32
	var y5, E, gO, m3, m4, y6, y7, y8, y9, m5, za, m6, gP, m7, gQ, gR int32
	var m8, m9, gS, na, zb, di, nb, gT, gU, nc, zc, nd, gV, cD, zd, ze int32
	var zf, eO, gW, ne, gX, nf, zg, ng, gY, nh, zh, ni, dj, gZ, zi, eP int32
	var nj, nk, zj, zk, eQ, nl, nm, nn, no, np, nq, eR, nr, cE, ns, nt int32
	var nu, zl, g0, zm, dk, nv, nw, zn, zo, zp, nx, aB, zq, zr, g1, dl int32
	var ny, nz, g2, g3, nA, nB, bk, eS, eT, zs, zt, zu, dm, eU, nC, nD int32
	var nE, nF, nG, nH, nI, dn, eV, eW, nJ, nK, g4, nL, aC, zv, nM, nN int32
	var nO, g5, nP, do, nQ, g6, nR, zw, bl, aW, zx, nS, zy, zz, zA, zB int32
	var zC, g7, nT, nU, g8, zD, nV, g9, nW, zE, zF, ha, nX, cF, nY, nZ int32
	var zG, hb, zH, dp, n0, n1, zI, zJ, zK, hc, eX, zL, zM, hd, dq, n2 int32
	var n3, he, hf, hg, n4, n5, eY, aX, eZ, zN, zO, zP, dr, n6, n7, hh int32
	var n8, n9, oa, ob, oc, od, ds, e0, e1, oe, of, hi, og, aD, zQ, oh int32
	var oi, oj, hj, ok, dt, ol, hk, om, cG, hl, cH, on, oo, op, e2, oq int32
	var or, os, ot, ou, ov, cI, e3, e4, zR, zS, e5, ow, ox, oy, oz, oA int32
	var oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ int32
	var cJ, hm, cK, oR, oS, oT, e6, oU, oV, oW, oX, oY, oZ, cL, e7, e8 int32
	var zT, zU, e9, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc int32
	var pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, bm int32
	var bn, bo, bp, bq, br, bs, du, ps, pt, bt, pu, fa, pv, pw, px, py int32
	var pz, pA, pB, pC, hn, zV, dv, zW, dw, pD, pE, zX, pF, pG, pH, zY int32
	var zZ, z0, z1, z2, ho, pI, pJ, pK, z, pL, pM, A, z3, hp, bu, z4 int32
	var pN, hq, pO, hr, pP, z5, cM, aE, aF, z6, pQ, z7, pR, z8, z9, F int32
	var fb, pS, Aa, bv, Ab, pT, pU, Ac, Ad, Ae, fc, hs, pV, pW, pX, pY int32
	var dx, pZ, p0, ht, hu, hv, Af, Ag, hw, p1, Ah, Ai, hx, Aj, Ak, hy int32
	var p2, bw, p3, p4, G, Al, bx, Am, p5, p6, p7, An, Ao, Ap, fd, hz int32
	var p8, p9, qa, qb, qc, Aq, Ar, hA, As, dy, qd, qe, hB, hC, hD, At int32
	var Au, qf, qg, Av, Aw, am, aY, qh, qi, qj, Ax, hE, qk, Ay, Az, P int32
	var ql, qm, qn, qo, qp, qq, AA, AB, AC, AD, AE, AF, AG, dz, AH, AI int32
	var cN, cO, qr, qs, hF, hG, qt, qu, aZ, fe, by, ff, AJ, AK, AL, qv int32
	var qw, qx, qy, qz, qA, bz, qB, AM, AN, qC, AO, fg, qD, qE, hH, hI int32
	var AP, AQ, AR, AS, qF, qG, qH, qI, qJ, AT, AU, AV, dA, qK, hJ, hK int32
	var qL, qM, qN, ag, hL, qO, qP, qQ, AW, qR, dB, AX, AY, qS, qT, a0 int32
	var AZ, qU, A0, qV, A1, qW, qX, qY, qZ, A2, q0, q1, A3, A4, A5, A6 int32
	var q2, q3, q4, q5, q6, q7, q8, A7, A8, A9, Ba, Bb, q9, Bc, Bd, hM int32
	var ra, rb, R, a1, Be, rc, Bf, rd, Bg, Bh, H, re, Bi, bA, Bj, rf int32
	var rg, rh, Bk, Bl, Bm, fh, hN, ri, rj, rk, rl, rm, Bn, Bo, hO, Bp int32
	var dC, rn, ro, hP, hQ, hR, Bq, Br, rp, rq, Bs, Bt, an, a2, rr, rs int32
	var rt, Bu, hS, ru, Bv, Bw, fi, rv, rw, rx, ry, rz, rA, Bx, By, Bz int32
	var BA, BB, BC, BD, hT, hU, BE, BF, cP, dD, rB, rC, hV, hW, rD, rE int32
	var bB, fj, fk, fl, BG, BH, BI, fm, rF, rG, hX, rH, rI, rJ, rK, bC int32
	var rL, BJ, BK, rM, BL, hY, rN, rO, hZ, h0, BM, BN, BO, BP, rP, rQ int32
	var rR, rS, BQ, BR, BS, h1, rT, h2, rU, dE, h3, rV, ah, h4, rW, rX int32
	var rY, BT, rZ, dF, BU, BV, r0, r1, r2, r3, r4, r5, r6, r7, BW, r8 int32
	var r9, BX, BY, BZ, sa, sb, sc, sd, se, ao, dG, sf, B0, sg, B1, sh int32
	var B2, B3, si, sj, sk, sl, sm, sn, B4, B5, B6, B7, B8, so, B9, Ca int32
	var h5, sp, sq, Q, bD, Cb, sr, Cc, ss, Cd, Ce, I, Cf, bE, Cg, st int32
	var su, sv, Ch, Ci, Cj, fn, h6, sw, sx, sy, sz, sA, Ck, Cl, h7, sB int32
	var Cm, dH, sC, sD, h8, h9, ia, Cn, Co, sE, sF, Cp, Cq, ap, a3, sG int32
	var sH, sI, Cr, ib, sJ, Cs, Ct, a4, sK, sL, sM, sN, sO, sP, Cu, Cv int32
	var Cw, Cx, Cy, Cz, CA, dI, bF, CB, CC, fo, ic, sQ, sR, sS, sT, cQ int32
	var sU, dJ, sV, CD, CE, CF, sW, sX, sY, sZ, s0, s1, id, s2, bG, s3 int32
	var CG, CH, s4, CI, fp, s5, s6, ie, ig, CJ, CK, CL, CM, s7, s8, s9 int32
	var ta, CN, CO, CP, dK, tb, dL, ih, tc, ai, ii, td, te, tf, CQ, tg int32
	var dM, th, CR, CS, ti, tj, tk, tl, tm, tn, to, CT, tp, CU, CV, CW int32
	var tq, tr, ts, tt, tu, aG, dN, tv, CX, tw, CY, tx, CZ, C0, ty, tz int32
	var tA, tB, dO, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO int32
	var T, U, V, W, X, Y, tP, C1, C2, cR, ij, tQ, tR, tS, C3, C4 int32
	var C5, C6, C7, C8, C9, Da, tT, tU, Db, bH, tV, tW, ik, Dc, tX, dP int32
	var Dd, dQ, tY, tZ, De, Df, Dg, Dh, Di, il, t0, t1, t2, t3, t4, fq int32
	var fr, fs, im, in, t5, bI, bJ, bK, t6, ft, fu, io, ip, iq, ir, is int32
	var it, iu, Z, aa, ab, ac, aH, aI, aJ, ad, aK, fv, t7, t8, t9, ua int32
	var ub, bL, iv, uc, iw, fw, ud, ue, uf, fx, ug, uh, fy, ui, uj, a5 int32
	var bM, ix, uk, dR, ul, a6, um, Dj, iy, Dk, dS, un, uo, Dl, Dm, Dn int32
	var up, aL, Do, uq, Dp, ur, Dq, Dr, C, us, ut, aj, Ds, Dt, Du, Dv int32
	var uu, Dw, uv, iz, uw, iA, iB, ux, uy, iC, uz, Dx, dT, uA, iD, iE int32
	var uB, Dy, uC, iF, cS, Dz, DA, DB, fz, iG, uD, iH, uE, DC, uF, iI int32
	var uG, DD, uH, dU, iJ, DE, fA, uI, uJ, uK, fB, DF, DG, fC, uL, uM int32
	var uN, uO, uP, uQ, bN, fD, DH, iK, DI, dV, uR, uS, DJ, DK, DL, uT int32
	var ak, uU, DM, DN, DO, uV, DP, DQ, iL, DR, uW, dW, DS, DT, iM, iN int32
	var uX, uY, uZ, u0, cT, dX, u1, u2, DU, u3, u4, u5, u6, u7, u8, dY int32
	var iO, DV, u9, va, dZ, d0, d1, d2, d3, vb, fE, vc, vd, ve, vf, vg int32
	var vh, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, vi int32
	var vj, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, vk, vl int32
	var vm, vn, DW, vo, vp, DX, DY, DZ, fF, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, vq, vr, fG, a7, n, o, p, y, q, r int32
	var s, t, u, v, w, x, fH, vs, vt, fI, vu, vv, fJ, vw, vx, fK int32
	var vy, vz, vA, iP, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var vB, vC, fX, fY, cf, cg, ch, ci, cj, ck, cl, cm, cn, vD, vE, vF int32
	var vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU int32
	var D0, D1, vV, vW, D2, D3, vX, vY, D4, D5, vZ, v0, D6, D7, v1, v2 int64
	var D8, D9, Ea, Eb, Ec, Ed, Ee float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wl, wz, wC, xM, xU, x9, yc, yi, yw, zk, zS, zU, z2, AE, AS, AV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = A5, Bb, BB, BP, BS, BZ, B8, Cy, CM, CP, CW, Di, DG, DO, DZ
	ae = 0
	v3 = m.G0
	b = v3 - 496
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ae
	v4 = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[65])))
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(v5)+72))
	if iR == ae {
		goto dL
	}
	v6 = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, l0, iQ)
	a = m.M
	a8 = v6
dM:
	iS = 0
	if a8 != 0 {
		goto dN
	}
	aq = 0
	n = b
	o = aq
	p = iS
	y = 580
	q = aq
	r = aq
	s = aq
	t = aq
	u = aq
	v = aq
	w = aq
	x = aq
a:
	fH = *(*int32)(unsafe.Add(a, uint32(n)+492))
	if fH == 0 {
		goto P
	}
	vs = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < vs {
		goto P
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = vt
	if vt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
P:
	fI = *(*int32)(unsafe.Add(a, uint32(n)+488))
	if fI == 0 {
		goto Q
	}
	vu = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < vu {
		goto Q
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = vv
	if vv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
Q:
	fJ = *(*int32)(unsafe.Add(a, uint32(n)+484))
	if fJ == 0 {
		goto R
	}
	vw = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < vw {
		goto R
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = vx
	if vx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
R:
	fK = *(*int32)(unsafe.Add(a, uint32(n)+460))
	if fK == 0 {
		goto S
	}
	vy = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < vy {
		goto S
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = vz
	if vz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
S:
	vA = m.G1
	Fn9467(m, vA+59347, y, vA+2593)
	a = m.M
	iP = 0
	if o == iP {
		fX = n
		fY = iP
		cf = p
		cg = q
		ch = r
		ci = s
		cj = t
		ck = u
		cl = v
		cm = w
		cn = x
		goto T
	}
	fL = n
	fM = iP
	fN = o
	fO = p
	fP = q
	fQ = r
	fR = s
	fS = t
	fT = u
	fU = v
	fV = w
	fW = x
dO:
	vB = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < vB {
		fX = fL
		fY = fM
		cf = fO
		cg = fP
		ch = fQ
		ci = fR
		cj = fS
		ck = fT
		cl = fU
		cm = fV
		cn = fW
		goto T
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = vC
	if vC != 0 {
		fX = fL
		fY = fM
		cf = fO
		cg = fP
		ch = fQ
		ci = fR
		cj = fS
		ck = fT
		cl = fU
		cm = fV
		cn = fW
		goto T
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	fX = fL
	fY = fM
	cf = fO
	cg = fP
	ch = fQ
	ci = fR
	cj = fS
	ck = fT
	cl = fU
	cm = fV
	cn = fW
T:
	if cn == 0 {
		goto U
	}
	vD = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < vD {
		goto U
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = vE
	if vE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
U:
	if cm == 0 {
		goto V
	}
	vF = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < vF {
		goto V
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = vG
	if vG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
V:
	if cl == 0 {
		goto W
	}
	vH = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < vH {
		goto W
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = vI
	if vI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
W:
	if ck == 0 {
		goto X
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < vJ {
		goto X
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = vK
	if vK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
X:
	if cj == 0 {
		goto Y
	}
	vL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < vL {
		goto Y
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = vM
	if vM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
Y:
	if ci == 0 {
		goto Z
	}
	vN = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < vN {
		goto Z
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = vO
	if vO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
Z:
	if ch == 0 {
		goto aa
	}
	vP = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < vP {
		goto aa
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = vQ
	if vQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aa:
	if cg == 0 {
		goto ab
	}
	vR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < vR {
		goto ab
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = vS
	if vS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ab:
	if cf == 0 {
		goto ac
	}
	vT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < vT {
		goto ac
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = vU
	if vU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ac:
	m.G0 = fX + 496
	return fY
dL:
	v7 = m.Env.PyObject_GetAttr(m, l0, iQ)
	a = m.M
	a8 = v7
	goto dM
dN:
	iT = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[66])))
	fZ = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[67])))
	v9 = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, v8, fZ, v9)
	a = m.M
	if cU == 0 {
		goto dP
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < iU {
		ar = cU
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = iU + 1
	ar = cU
bA:
	wd = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[68])))
	we = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(we)+72))
	if iY == 0 {
		goto dQ
	}
	wf = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, ar, iX)
	a = m.M
	c = wf
dR:
	if c != 0 {
		goto dS
	}
	as = 0
	bO = b
	bP = as
	bQ = a8
	bR = as
	bS = 581
	bT = as
	bU = as
	bV = as
	bW = as
	bX = as
	bY = as
	bZ = as
	b0 = c
	b1 = ar
A:
	vi = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < vi {
		d4 = bO
		d5 = bP
		d6 = bQ
		d7 = bR
		d8 = bS
		d9 = bT
		ea = bU
		eb = bV
		ec = bW
		ed = bX
		ee = bY
		ef = bZ
		eg = b0
		goto ad
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = vj
	if vj != 0 {
		d4 = bO
		d5 = bP
		d6 = bQ
		d7 = bR
		d8 = bS
		d9 = bT
		ea = bU
		eb = bV
		ec = bW
		ed = bX
		ee = bY
		ef = bZ
		eg = b0
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	d4 = bO
	d5 = bP
	d6 = bQ
	d7 = bR
	d8 = bS
	d9 = bT
	ea = bU
	eb = bV
	ec = bW
	ed = bX
	ee = bY
	ef = bZ
	eg = b0
ad:
	if d5 == 0 {
		n = d4
		o = d6
		p = d7
		y = d8
		q = d9
		r = ea
		s = eb
		t = ec
		u = ed
		v = ee
		w = ef
		x = eg
		goto a
	}
	b2 = d4
	b3 = d5
	b4 = d6
	b5 = d7
	b6 = d8
	b7 = d9
	b8 = ea
	b9 = eb
	ca = ec
	cb = ed
	cc = ee
	cd = ef
	ce = eg
B:
	vq = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < vq {
		n = b2
		o = b4
		p = b5
		y = b6
		q = b7
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		goto a
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = vr
	if vr != 0 {
		n = b2
		o = b4
		p = b5
		y = b6
		q = b7
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	n = b2
	o = b4
	p = b5
	y = b6
	q = b7
	r = b8
	s = b9
	t = ca
	u = cb
	v = cc
	w = cd
	x = ce
	goto a
bB:
	a7 = 0
	n = b
	o = a8
	p = iS
	y = 581
	q = a7
	r = a7
	s = a7
	t = a7
	u = a7
	v = a7
	w = a7
	x = a7
	goto a
dP:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto dT
	}
	wa = m.G15
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	wc = m.Env.PyErr_GivenExceptionMatches(m, iV, wb)
	a = m.M
	if wc == 0 {
		goto bB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dT:
	iW = Fn9486(m, fZ)
	a = m.M
	if iW == 0 {
		goto bB
	}
	ar = iW
	goto bA
dQ:
	wg = m.Env.PyObject_GetAttr(m, ar, iX)
	a = m.M
	c = wg
	goto dR
C:
	n = b
	o = i
	p = h
	y = fG
	q = e
	r = f
	s = g
	t = k
	u = l
	v = at
	w = au
	x = c
	goto a
bC:
	fG = 583
	goto C
D:
	b2 = b
	b3 = J
	b4 = i
	b5 = h
	b6 = fF
	b7 = e
	b8 = f
	b9 = g
	ca = k
	cb = l
	cc = at
	cd = au
	ce = c
	goto B
bD:
	vl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vl {
		goto bE
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = vm
	if vm != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bE:
	vn = 583
	DW = Fn9628(m)
	a = m.M
	if DW != 0 {
		fG = vn
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = vk
	vo = m.G1
	if f9 != 0 {
		goto dU
	}
	vp = 18628
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = vo + vp
	DX = m.G38
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	DZ = m.Env.PyErr_Format(m, DY, vo+37992, b+416)
	a = m.M
	fG = vn
	goto C
dS:
	iZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iZ {
		goto bF
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = i0
	if i0 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bF:
	i1 = 582
	i2 = m.Env.PyObject_Size(m, a8)
	a = m.M
	if i2 == -1 {
		aM = 0
		n = b
		o = a8
		p = aM
		y = i1
		q = aM
		r = aM
		s = aM
		t = aM
		u = aM
		v = aM
		w = aM
		x = c
		goto a
	}
	aN = b + 468
	i3 = b + 432
	aO = 0
	i = a8
	i4 = i2
	h = aO
	e = aO
	f = aO
	g = aO
	k = aO
	l = aO
	at = aO
	au = aO
dW:
	if i4 < 4 {
		goto dX
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i5 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i5 + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c
	i6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+56))
	if i7 == 0 {
		goto dZ
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	if i8 != 0 {
		goto d0
	}
dZ:
	wh = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = wh
	wi = m.G1
	wj = m.G13
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	wl = m.Env.PyErr_Format(m, wk, wi+52105, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	fG = 583
	goto C
bG:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if fw == 0 {
		goto ae
	}
	ud = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < ud {
		goto ae
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = ue
	if ue != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
ae:
	uf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = uf
	fx = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if fx == uf {
		goto af
	}
	ug = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < ug {
		goto af
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = uh
	if uh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
af:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if fy == 0 {
		goto ag
	}
	ui = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < ui {
		goto ag
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = uj
	if uj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
ag:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = a5
	if a5 == bM {
		a6 = bM
		goto bH
	}
	ix = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ix
	uk = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < uk {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = uk + 1
d1:
	dR = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dR
	if dR == 0 {
		a6 = bM
		goto bH
	}
	ul = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ul {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = ul + 1
d2:
	a6 = dR
bH:
	um = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[66])))
	iy = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[67])))
	Dk = *(*int32)(unsafe.Add(a, uint32(iy)+12))
	dS = m.Env.X_PyDict_GetItem_KnownHash(m, Dj, iy, Dk)
	a = m.M
	if dS == 0 {
		goto d3
	}
	un = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < un {
		aL = dS
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = un + 1
	aL = dS
bI:
	Do = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[69])))
	Dp = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ur = *(*int32)(unsafe.Add(a, uint32(Dp)+72))
	if ur == 0 {
		goto d4
	}
	Dq = m.T0[ur].(func(*base.Module, int32, int32) int32)(m, aL, uq)
	a = m.M
	C = Dq
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = C
	if C != 0 {
		goto d6
	}
	d1 = aL
	d2 = 601
	d3 = 0
ah:
	vb = *(*int32)(unsafe.Add(a, uint32(uc)))
	fE = *(*int32)(unsafe.Add(a, uint32(vb)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = cM
	if fE == 0 {
		goto ai
	}
	vc = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < vc {
		goto ai
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = vd
	if vd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
ai:
	if aF == 0 {
		goto aj
	}
	ve = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ve {
		goto aj
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = vf
	if vf != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aj:
	if aE == 0 {
		goto ak
	}
	vg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < vg {
		goto ak
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = vh
	if vh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ak:
	if d3 == 0 {
		d4 = b
		d5 = d1
		d6 = i
		d7 = h
		d8 = d2
		d9 = e
		ea = f
		eb = g
		ec = bL
		ed = iv
		ee = d
		ef = j
		eg = c
		goto ad
	}
	bO = b
	bP = d1
	bQ = i
	bR = h
	bS = d2
	bT = e
	bU = f
	bV = g
	bW = bL
	bX = iv
	bY = d
	bZ = j
	b0 = c
	b1 = d3
	goto A
c:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if fv == 0 {
		goto al
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < t7 {
		goto al
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = t8
	if t8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
al:
	t9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = t9
	if ad == t9 {
		goto am
	}
	ua = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ua {
		goto am
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ub
	if ub != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
am:
	bL = aJ
	iv = aH
	uc = aI
	iw = aK
	goto bG
b:
	aH = Z
	aI = A + 92
	aJ = aa
	ad = ab
	aK = ac
	goto c
bJ:
	Z = z
	aa = k
	ab = 0
	ac = pS
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	bL = ir
	iv = is
	uc = it
	iw = iu
	goto bG
ao:
	ir = io
	is = ip
	it = A + 92
	iu = iq
	goto an
E:
	Z = R
	aa = fi
	ab = ft
	ac = fu
	goto b
bK:
	ft = 0
	fu = hU
	goto E
bL:
	ft = t6
	fu = hU
	goto E
e:
	aH = R
	aI = bI
	aJ = fi
	ad = bJ
	aK = bK
	goto c
bM:
	Z = Q
	aa = bD
	ab = t5
	ac = 598
	goto b
ap:
	Z = Q
	aa = a4
	ab = im
	ac = in
	goto b
F:
	aH = Q
	aI = fq
	aJ = a4
	ad = fr
	aK = fs
	goto c
d7:
	n = b
	o = dQ
	p = T
	y = i1
	q = U
	r = V
	s = W
	t = X
	u = Y
	v = d
	w = j
	x = c
	goto a
aq:
	jU = m.Env.PyObject_Size(m, i)
	a = m.M
	if jU != -1 {
		goto d8
	}
	b2 = b
	b3 = av
	b4 = i
	b5 = h
	b6 = 584
	b7 = e
	b8 = f
	b9 = g
	ca = k
	cb = l
	cc = d
	cd = j
	ce = c
	goto B
m:
	if cq != 0 {
		av = cq
		goto aq
	}
	n = b
	o = i
	p = h
	y = 584
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
bN:
	fL = b
	fM = jT
	fN = i
	fO = h
	fP = e
	fQ = f
	fR = g
	fS = k
	fT = l
	fU = at
	fV = au
	fW = c
	goto dO
d9:
	jR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if jM != 0 {
		goto ea
	}
	jS = jR
eb:
	wQ = m.Env.PyLong_FromLong(m, jS+4)
	a = m.M
	cq = wQ
	goto m
dX:
	jO = m.G5
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < jP {
		jT = jO
		goto bN
	}
	jQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jP + 1
	jT = jQ
	goto bN
d0:
	wm = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[70])))
	co = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, i, wn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = co
	if co == 0 {
		goto bC
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	wo = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	wp = m.G28
	if wo == wp {
		goto ec
	}
	eh = -2147483646
	aP = 0
	ei = aN
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = co
	wq = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(b)+492))
	J = Fn9476(m, ws, ei, eh)
	a = m.M
	if aP == 0 {
		goto as
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jd {
		goto as
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = je
	if je != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
as:
	jf = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jf {
		goto bO
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jg
	if jg != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	jh = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < jh {
		goto bP
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = ji
	if ji != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
bP:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = jj
	if J == jj {
		goto bC
	}
	jk = *(*int32)(unsafe.Add(a, uint32(J)+4))
	wt = m.G21
	if jk == wt {
		goto ed
	}
	wu = m.G20
	if jk != wu {
		goto ee
	}
	jl = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if jl != 2 {
		cW = jl
		goto bQ
	}
	jm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < jn {
		jo = jm
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = jn + 1
	wv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	jo = wv
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f6
	ej = *(*int32)(unsafe.Add(a, uint32(jo)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < jp {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = jp + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ej
	cY = ej
bR:
	jw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jw {
		d = cY
		goto G
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jx
	if jx == 0 {
		jD = J
		jE = cY
		goto bS
	}
	d = cY
G:
	j = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if au == 0 {
		goto at
	}
	jF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jF {
		goto at
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jG
	if jG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
at:
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = jH
	if at == jH {
		goto au
	}
	jI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jI {
		goto au
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jJ
	if jJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wG = m.G26
	wH = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[72])))
	if jK != wG {
		goto eh
	}
	ga = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ga&1 == 0 {
		goto ei
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jL {
		av = cp
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = jL + 1
	av = cp
	goto aq
ec:
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < i9 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = i9 + 1
ej:
	ja = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < ja {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = ja + 1
ek:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f1
	f3 = 3
	f4 = b + 464
	jb = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < jb {
		eh = f3
		aP = cV
		ei = f4
		goto ar
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = jc
	if jc != 0 {
		eh = f3
		aP = cV
		ei = f4
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
	eh = f3
	aP = cV
	ei = f4
	goto ar
bS:
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
	d = jE
	goto G
ee:
	S = m.Env.PyObject_GetIter(m, J)
	a = m.M
	if S != 0 {
		goto el
	}
	fF = 583
	goto D
em:
	f7 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f7
	ju = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < ju {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = ju + 1
en:
	cX = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cX
	jv = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jv {
		cY = cX
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = jv + 1
	cY = cX
	goto bR
bQ:
	if cW < 3 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 2
	ww = m.G1
	wx = m.G38
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	wz = m.Env.PyErr_Format(m, wy, ww+88972, b+384)
	a = m.M
	fF = 583
	goto D
ed:
	jq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if jq == 2 {
		goto em
	}
	cW = jq
	goto bQ
eo:
	jr = 583
	if cW < 0 {
		fF = jr
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cW
	js = m.G1
	if cW == 1 {
		goto ep
	}
	jt = 18628
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = js + jt
	wA = m.G38
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = m.Env.PyErr_Format(m, wB, js+37992, b+400)
	a = m.M
	fF = jr
	goto D
ep:
	jt = 89434
	goto eq
el:
	jy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jy {
		goto bT
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jz
	if jz != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bT:
	wD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(wD)+112))
	f9 = m.T0[f8].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f9
	if f9 == 0 {
		vk = 0
		goto bD
	}
	cZ = m.T0[f8].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cZ
	if cZ == 0 {
		vk = 1
		goto bD
	}
	jA = 0
	wE = m.T0[f8].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	wF = Fn9627(m, wE, 2)
	a = m.M
	if !(jA <= wF) {
		bO = b
		bP = jA
		bQ = i
		bR = h
		bS = 583
		bT = e
		bU = f
		bV = g
		bW = k
		bX = l
		bY = at
		bZ = au
		b0 = c
		b1 = S
		goto A
	}
	jB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jB {
		d = cZ
		goto G
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jC
	if jC != 0 {
		d = cZ
		goto G
	}
	jD = S
	jE = cZ
	goto bS
eh:
	wN = m.G27
	if jK != wN {
		goto er
	}
	D8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	wO = m.Env.PyFloat_FromDouble(m, base.F64_add(D8, float64(4)))
	a = m.M
	cq = wO
	goto m
ei:
	jM = ga & 2
	jN = int32(uint32(ga) >> 3)
	if jN == 1 {
		goto d9
	}
	if jN != 2 {
		goto es
	}
	D0 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	D1 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	vV = D0<<30 | D1
	if jM != 0 {
		goto et
	}
	vW = vV
eu:
	wI = m.Env.PyLong_FromLongLong(m, vW+4)
	a = m.M
	cq = wI
	goto m
es:
	wJ = m.G26
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+48))
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	wM = m.T0[wL].(func(*base.Module, int32, int32) int32)(m, d, cp)
	a = m.M
	cq = wM
	goto m
et:
	vW = 0 - vV
	goto eu
er:
	wP = m.Env.PyNumber_Add(m, d, cp)
	a = m.M
	cq = wP
	goto m
ea:
	jS = 0 - jR
	goto eb
d8:
	gb = m.Env.PyLong_FromSsize_t(m, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gb
	if gb == 0 {
		b2 = b
		b3 = av
		b4 = i
		b5 = h
		b6 = 584
		b7 = e
		b8 = f
		b9 = g
		ca = k
		cb = l
		cc = d
		cd = j
		ce = c
		goto B
	}
	jV = Fn9666(m, av, gb)
	a = m.M
	if !(0 <= jV) {
		b2 = b
		b3 = av
		b4 = i
		b5 = h
		b6 = 584
		b7 = e
		b8 = f
		b9 = g
		ca = k
		cb = l
		cc = d
		cd = j
		ce = c
		goto B
	}
	jW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jW {
		goto bU
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jX
	if jX != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bU:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+488))
	jY = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < jY {
		goto bV
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = jZ
	if jZ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
bV:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = j0
	if jV == j0 {
		goto ev
	}
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[73])))
	j1 = Fn9465(m, wS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = j1
	j2 = 585
	if j1 == 0 {
		n = b
		o = i
		p = h
		y = j2
		q = e
		r = f
		s = g
		t = k
		u = l
		v = d
		w = j
		x = c
		goto a
	}
	wT = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[74])))
	aw = m.Env.PyObject_Format(m, j, wU)
	a = m.M
	if aw == 0 {
		n = b
		o = i
		p = h
		y = j2
		q = e
		r = f
		s = g
		t = k
		u = l
		v = d
		w = j
		x = c
		goto a
	}
	wV = m.G1
	wW = Fn9719(m, d)
	a = m.M
	wX = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[75])))
	aQ = Fn9702(m, wW, wX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = aQ
	j3 = 585
	gd = 0
	if aQ == gd {
		bO = b
		bP = gd
		bQ = i
		bR = h
		bS = j3
		bT = e
		bU = f
		bV = g
		bW = k
		bX = l
		bY = d
		bZ = j
		b0 = c
		b1 = aw
		goto A
	}
	ge = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = wY
	wZ = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = wZ
	w0 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = w0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = aw
	j4 = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = aQ
	w1 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	w2 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	j5 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	j6 = 25
	j7 = 31
	j8 = 2
	j9 = 7
	cr = Fn9703(m, b+464, 5, w1+w2+28, j5<<(uint(j6)%32)>>(uint(j7)%32)+int32(uint32(j5)>>(uint(j8)%32))&j9|(j4<<(uint(j6)%32)>>(uint(j7)%32)+int32(uint32(j4)>>(uint(j8)%32))&j9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cr
	if cr == 0 {
		bO = b
		bP = gd
		bQ = i
		bR = h
		bS = j3
		bT = e
		bU = f
		bV = g
		bW = k
		bX = l
		bY = d
		bZ = j
		b0 = c
		b1 = aw
		goto A
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ka {
		goto bW
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kb
	if kb != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bW:
	kc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kc {
		goto bX
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kd
	if kd != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bX:
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ke
	gf = *(*int32)(unsafe.Add(a, uint32(b)+492))
	w3 = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	w4 = m.G28
	if w3 != w4 {
		ek = -2147483647
		c1 = ke
		el = i3
		goto av
	}
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < kf {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = kf + 1
ew:
	kg = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < kg {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = kg + 1
ex:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gg
	gi = 2
	gj = b + 428
	kh = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < kh {
		ek = gi
		c1 = c0
		el = gj
		goto av
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = ki
	if ki != 0 {
		ek = gi
		c1 = c0
		el = gj
		goto av
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
	ek = gi
	c1 = c0
	el = gj
av:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cr
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	cs = Fn9476(m, w5, el, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cs
	Fn9445(m, c1)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kj {
		goto bY
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kk
	if kk != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(b)+492))
	kl = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < kl {
		goto bZ
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = km
	if km != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
bZ:
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = kn
	ko = 585
	if cs == kn {
		n = b
		o = i
		p = h
		y = ko
		q = e
		r = f
		s = g
		t = k
		u = l
		v = d
		w = j
		x = c
		goto a
	}
	gl = 0
	Fn9517(m, cs, gl, gl, gl)
	a = m.M
	kp = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kp {
		goto b0
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kq
	if kq != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	n = b
	o = i
	p = h
	y = ko
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
ev:
	w6 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[79])))
	if j == kr {
		goto b1
	}
	ks = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w7 = m.G26
	if ks != w7 {
		goto ey
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if w8&-6 != 8 {
		goto ez
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gm = base.B2i32(w9 == 1)
b2:
	if gm != 0 {
		goto b1
	}
ez:
	xc = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[80])))
	if j == ku {
		goto eA
	}
	kv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	xd = m.G26
	if kv != xd {
		goto eB
	}
	xe = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if xe&-6 != 8 {
		T = h
		U = e
		V = f
		W = g
		X = k
		Y = l
		goto d
	}
	xf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gp = base.B2i32(xf == 28789)
b3:
	if gp == 0 {
		T = h
		U = e
		V = f
		W = g
		X = k
		Y = l
		goto d
	}
eA:
	kD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xt = m.G26
	xu = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[72])))
	if kD != xt {
		goto eC
	}
	gq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gq&1 == 0 {
		goto eD
	}
	kE = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < kE {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = kE + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c2
eF:
	kJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(kJ)+56))
	if gr == 0 {
		goto b4
	}
	xE = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	if xE == 0 {
		goto b4
	}
	c3 = m.Env.PyLong_FromSsize_t(m, int32(4))
	a = m.M
	if c3 == 0 {
		goto aw
	}
	xF = *(*int32)(unsafe.Add(a, uint32(b)+492))
	xG = m.G5
	c4 = m.Env.PySlice_New(m, c3, xF, xG)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < kK {
		goto b5
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = kL
	if kL != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
b5:
	if c4 == 0 {
		goto aw
	}
	xH = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	al = m.T0[xH].(func(*base.Module, int32, int32) int32)(m, i, c4)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < kM {
		goto b6
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = kN
	if kN != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = al
	if al != 0 {
		goto eG
	}
	n = b
	o = i
	p = h
	y = 605
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
d:
	tP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C1 = m.G26
	C2 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[72])))
	if tP != C1 {
		goto eH
	}
	ij = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ij&1 == 0 {
		goto eI
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < tQ {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = tQ + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cR
	tV = cR
eK:
	tW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(tW)+56))
	if ik == 0 {
		goto b7
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	if Dc == 0 {
		goto b7
	}
	tX = m.G5
	dP = m.Env.PySlice_New(m, tV, tX, tX)
	a = m.M
	if dP == 0 {
		goto b8
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	dQ = m.T0[Dd].(func(*base.Module, int32, int32) int32)(m, i, dP)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < tY {
		goto b9
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = tZ
	if tZ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dQ
	if dQ != 0 {
		goto eL
	}
	n = b
	o = i
	p = T
	y = 621
	q = U
	r = V
	s = W
	t = X
	u = Y
	v = d
	w = j
	x = c
	goto a
ca:
	m.Env.X_Py_Dealloc(m, tO)
	a = m.M
	T = tI
	U = tJ
	V = tK
	W = tL
	X = tM
	Y = tN
	goto d
cb:
	pC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(pC)+56))
	if hn == 0 {
		goto cc
	}
	zV = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	if zV == 0 {
		goto cc
	}
	dv = m.Env.PyLong_FromSsize_t(m, int32(4))
	a = m.M
	if dv == 0 {
		goto ax
	}
	zW = m.G5
	dw = m.Env.PySlice_New(m, dv, pB, zW)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pD {
		goto cd
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = pE
	if pE != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
cd:
	if dw == 0 {
		goto ax
	}
	zX = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	pF = m.T0[zX].(func(*base.Module, int32, int32) int32)(m, i, dw)
	a = m.M
	pG = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < pG {
		goto ce
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = pH
	if pH != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = pF
	if pF != 0 {
		goto eM
	}
	n = b
	o = i
	p = h
	y = 587
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
eB:
	xr = m.G27
	if kv != xr {
		goto eN
	}
	Eb = *(*float64)(unsafe.Add(a, uint32(j)+8))
	gp = base.F64_eq(Eb, float64(28789))
	goto b3
b1:
	kw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xg = m.G26
	xh = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[72])))
	if kw != xg {
		goto eO
	}
	gn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gn&1 == 0 {
		goto eP
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kx {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = kx + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ct
	pB = ct
	goto cb
ey:
	xa = m.G27
	if ks == xa {
		D9 = *(*float64)(unsafe.Add(a, uint32(j)+8))
		gm = base.F64_eq(D9, float64(1))
		goto b2
	}
	xb = m.Env.PyObject_RichCompare(m, j, kr, int32(2))
	a = m.M
	kt = Fn9640(m, xb)
	a = m.M
	if 0 <= kt {
		gm = kt
		goto b2
	}
	n = b
	o = i
	p = h
	y = 586
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = a9
	if a9 != 0 {
		pB = a9
		goto cb
	}
	n = b
	o = i
	p = h
	y = 587
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
eR:
	kA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ky != 0 {
		goto eS
	}
	kB = kA
eT:
	xq = m.Env.PyLong_FromLong(m, kB+4)
	a = m.M
	a9 = xq
	goto n
eO:
	xn = m.G27
	if kw != xn {
		goto eU
	}
	Ea = *(*float64)(unsafe.Add(a, uint32(d)+8))
	xo = m.Env.PyFloat_FromDouble(m, base.F64_add(Ea, float64(4)))
	a = m.M
	a9 = xo
	goto n
eP:
	ky = gn & 2
	kz = int32(uint32(gn) >> 3)
	if kz == 1 {
		goto eR
	}
	if kz != 2 {
		goto eV
	}
	D2 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	D3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	vX = D2<<30 | D3
	if ky != 0 {
		goto eW
	}
	vY = vX
eX:
	xi = m.Env.PyLong_FromLongLong(m, vY+4)
	a = m.M
	a9 = xi
	goto n
eV:
	xj = m.G26
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+48))
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = m.T0[xl].(func(*base.Module, int32, int32) int32)(m, d, ct)
	a = m.M
	a9 = xm
	goto n
eW:
	vY = 0 - vX
	goto eX
eU:
	xp = m.Env.PyNumber_Add(m, d, ct)
	a = m.M
	a9 = xp
	goto n
eS:
	kB = 0 - kA
	goto eT
eN:
	xs = m.Env.PyObject_RichCompare(m, j, ku, int32(2))
	a = m.M
	kC = Fn9640(m, xs)
	a = m.M
	if 0 <= kC {
		gp = kC
		goto b3
	}
	n = b
	o = i
	p = h
	y = 604
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cu
	if cu != 0 {
		goto eF
	}
	n = b
	o = i
	p = h
	y = 605
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
eY:
	kH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if kF != 0 {
		goto eZ
	}
	kI = kH
e0:
	xD = m.Env.PyLong_FromLong(m, kI+4)
	a = m.M
	cu = xD
	goto o
eC:
	xA = m.G27
	if kD != xA {
		goto e1
	}
	Ec = *(*float64)(unsafe.Add(a, uint32(d)+8))
	xB = m.Env.PyFloat_FromDouble(m, base.F64_add(Ec, float64(4)))
	a = m.M
	cu = xB
	goto o
eD:
	kF = gq & 2
	kG = int32(uint32(gq) >> 3)
	if kG == 1 {
		goto eY
	}
	if kG != 2 {
		goto e2
	}
	D4 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	D5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	vZ = D4<<30 | D5
	if kF != 0 {
		goto e3
	}
	v0 = vZ
e4:
	xv = m.Env.PyLong_FromLongLong(m, v0+4)
	a = m.M
	cu = xv
	goto o
e2:
	xw = m.G26
	xx = *(*int32)(unsafe.Add(a, uint32(xw)+48))
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	xz = m.T0[xy].(func(*base.Module, int32, int32) int32)(m, d, c2)
	a = m.M
	cu = xz
	goto o
e3:
	v0 = 0 - vZ
	goto e4
e1:
	xC = m.Env.PyNumber_Add(m, d, c2)
	a = m.M
	cu = xC
	goto o
eZ:
	kI = 0 - kH
	goto e0
eG:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+492))
	kO = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < kO {
		goto cf
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = kP
	if kP != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cf:
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = kQ
	if l == kQ {
		goto ay
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kR {
		goto ay
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kS
	if kS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	xN = *(*int32)(unsafe.Add(a, uint32(N)+92))
	gt = xN
e5:
	ba = *(*int32)(unsafe.Add(a, uint32(gt)))
	if ba == 0 {
		goto e6
	}
	xO = m.G5
	if ba != xO {
		goto e7
	}
e6:
	kT = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	if kT != 0 {
		gt = kT
		goto e5
	}
	gu = 0
	cv = gu
	ax = gu
	ay = gu
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	kW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kW {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kW + 1
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	kX = *(*int32)(unsafe.Add(a, uint32(al)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+56))
	if kY == 0 {
		goto fa
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	if kZ != 0 {
		goto fb
	}
fa:
	xQ = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = xQ
	xR = m.G1
	xS = m.G13
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	xU = m.Env.PyErr_Format(m, xT, xR+52105, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	ez = e
	eA = f
	eB = g
	eC = c
	eD = N + 92
	eE = 608
fc:
	mL = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < mL {
		bf = ez
		bg = eA
		bh = eB
		bi = eD
		bj = eE
		goto j
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = mM
	if mM != 0 {
		bf = ez
		bg = eA
		bh = eB
		bi = eD
		bj = eE
		goto j
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
	bf = ez
	bg = eA
	bh = eB
	bi = eD
	bj = eE
j:
	eF = h
	eG = bf
	eH = bh
	eI = bg
	eJ = bi
	az = bj
az:
	mN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = mN
	eK = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if eK == mN {
		goto aA
	}
	mO = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < mO {
		goto aA
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = mP
	if mP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
aA:
	mQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = mQ
	eL = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if eL == mQ {
		goto aB
	}
	mR = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < mR {
		goto aB
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = mS
	if mS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
aB:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if eM == 0 {
		goto aC
	}
	mT = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < mT {
		goto aC
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = mU
	if mU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
aC:
	aV = *(*int32)(unsafe.Add(a, uint32(N)+88))
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aV
	if aV != 0 {
		goto fd
	}
	mV = 0
	aA = mV
	B = mV
aD:
	mY = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[66])))
	gM = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[67])))
	yY = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	dh = m.Env.X_PyDict_GetItem_KnownHash(m, yX, gM, yY)
	a = m.M
	if dh == 0 {
		goto fe
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mZ {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = mZ + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dh
	eN = dh
fg:
	y2 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[69])))
	y3 = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(y3)+72))
	if m2 == 0 {
		goto fh
	}
	y4 = m.T0[m2].(func(*base.Module, int32, int32) int32)(m, eN, m1)
	a = m.M
	E = y4
fi:
	if E != 0 {
		goto fj
	}
	bt = 616
k:
	pu = *(*int32)(unsafe.Add(a, uint32(eJ)))
	fa = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = cv
	if fa == 0 {
		goto aE
	}
	pv = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < pv {
		goto aE
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = pw
	if pw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
aE:
	if ax == 0 {
		goto aF
	}
	px = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < px {
		goto aF
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = py
	if py != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	if ay == 0 {
		goto aG
	}
	pz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < pz {
		goto aG
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = pA
	if pA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	n = b
	o = i
	p = eF
	y = bt
	q = eG
	r = eI
	s = eH
	t = k
	u = al
	v = d
	w = j
	x = c
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	n = b
	o = i
	p = h
	y = 605
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
b4:
	xI = *(*int32)(unsafe.Add(a, uint32(kJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = xI
	xJ = m.G1
	xK = m.G13
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = m.Env.PyErr_Format(m, xL, xJ+52105, b+288)
	a = m.M
	goto aw
e7:
	kU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kU {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = kU + 1
fk:
	gv = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < kV {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = kV + 1
fl:
	xP = m.Env.PyException_GetTraceback(m, ba)
	a = m.M
	cv = ba
	ax = gv
	ay = xP
	goto e8
fb:
	xV = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[81])))
	cw = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, al, xW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cw
	em = 608
	if cw == 0 {
		dd = e
		de = f
		df = g
		dg = em
		goto p
	}
	xX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xY = m.G28
	if xX != xY {
		bb = c
		en = -2147483646
		eo = aN
		goto aH
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gw
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k0 = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < k0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = k0 + 1
fm:
	k1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < k1 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = k1 + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cx
	gx = 3
	gy = b + 464
	k2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k2 {
		bb = cx
		en = gx
		eo = gy
		goto aH
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k3
	if k3 != 0 {
		bb = cx
		en = gx
		eo = gy
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bb = cx
	en = gx
	eo = gy
aH:
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = xZ
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cw
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = x1
	x2 = Fn9476(m, bb, eo, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = x2
	ep = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if ep == 0 {
		goto aI
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < k4 {
		goto aI
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = k5
	if k5 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < k6 {
		goto cg
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = k7
	if k7 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k8 {
		goto ch
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k9
	if k9 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ch:
	la = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = la
	K = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if K == la {
		dd = e
		de = f
		df = g
		dg = em
		goto p
	}
	lb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	x3 = m.G21
	if lb == x3 {
		goto fo
	}
	x4 = m.G20
	if lb != x4 {
		goto fp
	}
	lc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if lc != 2 {
		c5 = lc
		goto ci
	}
	ld = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(ld)))
	le = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < le {
		lf = ld
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = le + 1
	x5 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	lf = x5
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = eq
	gz = *(*int32)(unsafe.Add(a, uint32(lf)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < lg {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = lg + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gz
	c7 = eq
cj:
	ln = *(*int32)(unsafe.Add(a, uint32(K)))
	if ln <= 1073741823 {
		goto fs
	}
	D = c7
	c8 = b + 488
H:
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(c8))) = lH
	if g == lH {
		goto aJ
	}
	lI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lI {
		goto aJ
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lJ
	if lJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aJ:
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = lK
	aS = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if f == lK {
		goto aK
	}
	lL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lL {
		goto aK
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lM
	if lM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	ym = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[79])))
	if D == lN {
		goto ck
	}
	lO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	yn = m.G26
	if lO != yn {
		goto ft
	}
	yo = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if yo&-6 == 8 {
		goto fu
	}
	cz = e
	cA = h
aL:
	if ax == 0 {
		goto aM
	}
	mE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mE {
		goto aM
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mF
	if mF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aM:
	if cv == 0 {
		goto aN
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < mG {
		goto aN
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = mH
	if mH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aN:
	if ay == 0 {
		goto cl
	}
	mI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mI {
		goto cl
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mJ
	if mJ != 0 {
		T = cA
		U = cz
		V = aS
		W = D
		X = k
		Y = al
		goto d
	}
	tI = cA
	tJ = cz
	tK = aS
	tL = D
	tM = k
	tN = al
	tO = ay
	goto ca
aO:
	mK = N + 92
	if ex == 0 {
		bf = eu
		bg = ev
		bh = ew
		bi = mK
		bj = ey
		goto j
	}
	ez = eu
	eA = ev
	eB = ew
	eC = ex
	eD = mK
	eE = ey
	goto fc
p:
	yW = *(*int32)(unsafe.Add(a, uint32(b)+460))
	eu = dd
	ev = de
	ew = df
	ex = yW
	ey = dg
	goto aO
cm:
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
	D = lF
	c8 = lG
	goto H
fs:
	lC = ln + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lC
	lD = b + 488
	if lC != 0 {
		D = c7
		c8 = lD
		goto H
	}
	lE = K
	lF = c7
	lG = lD
	goto cm
fp:
	lo = m.Env.PyObject_GetIter(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = lo
	if lo == 0 {
		dd = e
		de = f
		df = g
		dg = em
		goto p
	}
	lp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lp {
		goto cn
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lq
	if lq != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cn:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gC
	lr = *(*int32)(unsafe.Add(a, uint32(b)+492))
	yd = *(*int32)(unsafe.Add(a, uint32(lr)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(yd)+112))
	aR = m.T0[gD].(func(*base.Module, int32) int32)(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aR
	if aR == gC {
		lt = gC
		goto fv
	}
	ye = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ls = m.T0[gD].(func(*base.Module, int32) int32)(m, ye)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ls
	if ls != 0 {
		goto fw
	}
	lt = 1
fv:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+492))
	lu = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < lu {
		goto co
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = lv
	if lv != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	lw = 608
	yf = Fn9628(m)
	a = m.M
	if yf != 0 {
		eu = e
		ev = f
		ew = g
		ex = aR
		ey = lw
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = lt
	lx = m.G1
	if aR != 0 {
		goto fx
	}
	ly = 18628
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = lx + ly
	yg = m.G38
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	yi = m.Env.PyErr_Format(m, yh, lx+37992, b+368)
	a = m.M
	eu = e
	ev = f
	ew = g
	ex = aR
	ey = lw
	goto aO
fz:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c6
	ll = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ll {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = ll + 1
fA:
	gB = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gB
	lm = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < lm {
		c7 = c6
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = lm + 1
	c7 = c6
	goto cj
ci:
	gA = N + 92
	if c5 < 3 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 2
	x6 = m.G1
	x7 = m.G38
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = m.Env.PyErr_Format(m, x8, x6+88972, b+336)
	a = m.M
	bf = e
	bg = f
	bh = g
	bi = gA
	bj = 608
	goto j
fo:
	lh = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if lh == 2 {
		goto fz
	}
	c5 = lh
	goto ci
fB:
	li = 608
	if c5 < 0 {
		bf = e
		bg = f
		bh = g
		bi = gA
		bj = li
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c5
	lj = m.G1
	if c5 == 1 {
		goto fC
	}
	lk = 18628
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = lj + lk
	ya = m.G38
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	yc = m.Env.PyErr_Format(m, yb, lj+37992, b+352)
	a = m.M
	bf = e
	bg = f
	bh = g
	bi = gA
	bj = li
	goto j
fC:
	lk = 89434
	goto fD
fw:
	yj = *(*int32)(unsafe.Add(a, uint32(b)+492))
	yk = m.T0[gD].(func(*base.Module, int32) int32)(m, yj)
	a = m.M
	yl = Fn9627(m, yk, 2)
	a = m.M
	if yl < 0 {
		dd = e
		de = f
		df = g
		dg = em
		goto p
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+492))
	lz = *(*int32)(unsafe.Add(a, uint32(gF)))
	if lz <= 1073741823 {
		goto fE
	}
	D = aR
	c8 = b + 492
	goto H
fx:
	ly = 89434
	goto fy
fE:
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = lA
	lB = b + 492
	if lA == 0 {
		lE = gF
		lF = aR
		lG = lB
		goto cm
	}
	D = aR
	c8 = lB
	goto H
f:
	dd = bd
	de = aS
	df = D
	dg = be
	goto p
cp:
	bd = e
	be = 609
	goto f
cq:
	bd = L
	be = 612
	goto f
ck:
	lQ = Fn9641(m, aS, l1)
	a = m.M
	if lQ < 0 {
		goto cp
	}
	if lQ != 0 {
		goto fF
	}
	cz = e
	cA = h
	goto aL
aP:
	if gG != 0 {
		goto ck
	}
	cz = e
	cA = h
	goto aL
fu:
	yr = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gG = base.B2i32(yr == 1)
	goto aP
ft:
	yp = m.G27
	if lO == yp {
		Ed = *(*float64)(unsafe.Add(a, uint32(D)+8))
		gG = base.F64_eq(Ed, float64(1))
		goto aP
	}
	yq = m.Env.PyObject_RichCompare(m, D, lN, int32(2))
	a = m.M
	lP = Fn9640(m, yq)
	a = m.M
	if 0 <= lP {
		gG = lP
		goto aP
	}
	goto cp
fF:
	lR = *(*int32)(unsafe.Add(a, uint32(al)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+56))
	if lS == 0 {
		goto fG
	}
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+4))
	if lT != 0 {
		goto fH
	}
fG:
	ys = *(*int32)(unsafe.Add(a, uint32(lR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ys
	yt = m.G1
	yu = m.G13
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	yw = m.Env.PyErr_Format(m, yv, yt+52105, b+320)
	a = m.M
	eF = h
	eG = e
	eH = D
	eI = aS
	eJ = N + 92
	az = 610
	goto az
fH:
	yx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[83])))
	af = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, al, yy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = af
	lU = 610
	if af == 0 {
		bd = e
		be = lU
		goto f
	}
	lV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lV {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = lV + 1
fI:
	lW = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = yz
	yA = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = af
	L = m.Env.PyObject_VectorcallMethod(m, yA, b+464, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = L
	lX = *(*int32)(unsafe.Add(a, uint32(af)))
	if lX < 1073741824 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
aQ:
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = l3
	if L == l3 {
		bd = e
		be = lU
		goto f
	}
	if e == 0 {
		goto aR
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l4 {
		goto aR
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l5
	if l5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	yB = m.G11
	if L == yB {
		goto cr
	}
	yC = m.G12
	if L == yC {
		goto cr
	}
	yD = m.G5
	if L != yD {
		goto fK
	}
cr:
	yE = m.G11
	l7 = base.B2i32(L == yE)
fL:
	if l7 == 0 {
		goto fM
	}
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = l8
	l9 = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[66])))
	gI = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[86])))
	yG = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	c9 = m.Env.X_PyDict_GetItem_KnownHash(m, yF, gI, yG)
	a = m.M
	if c9 == l8 {
		goto fN
	}
	ma = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ma {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ma + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c9
	aU = c9
fP:
	yQ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	yR = m.G28
	if yQ == yR {
		goto fQ
	}
	mq = aN
	db = aU
	cy = 0
	mr = -2147483647
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cy
	bc = Fn9476(m, db, mq, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bc
	if cy == 0 {
		goto aS
	}
	ms = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ms {
		goto aS
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = mt
	if mt != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	mu = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mu {
		goto cs
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mv
	if mv != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
cs:
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = mw
	if bc == mw {
		goto cq
	}
	yS = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[87])))
	yT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	my = *(*int32)(unsafe.Add(a, uint32(yT)+76))
	if my == 0 {
		goto fS
	}
	yU = m.T0[my].(func(*base.Module, int32, int32, int32) int32)(m, l0, mx, bc)
	a = m.M
	mz = yU
fT:
	if mz < 0 {
		goto cq
	}
	mA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mA {
		dc = h
		goto I
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mB
	if mB != 0 {
		dc = h
		goto I
	}
	mC = h
	mD = bc
fU:
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
	dc = mC
I:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	cz = L
	cA = dc
	goto aL
fJ:
	gH = lX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gH
	if gH == 0 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	lZ = gH
fW:
	l2 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = l2
	if l2 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto aQ
fV:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lY {
		goto aQ
	}
	lZ = lY
	goto fW
fK:
	l6 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= l6 {
		l7 = l6
		goto fL
	}
	bd = L
	be = 611
	goto f
fM:
	yK = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[88])))
	er = 0
	O = Fn9463(m, yL, er, er, er, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = O
	if O != 0 {
		goto fX
	}
	bd = L
	be = 614
	goto f
fN:
	mb = m.Env.PyErr_Occurred(m)
	a = m.M
	if mb == 0 {
		goto ct
	}
	yH = m.G15
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	yJ = m.Env.PyErr_GivenExceptionMatches(m, mb, yI)
	a = m.M
	if yJ != 0 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	eF = h
	eG = L
	eH = D
	eI = aS
	eJ = N + 92
	az = 612
	goto az
ct:
	gJ = Fn9486(m, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gJ
	if gJ != 0 {
		aU = gJ
		goto fP
	}
	bd = L
	be = 612
	goto f
fY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ct
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = O
	if h == 0 {
		goto aT
	}
	mc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mc {
		goto aT
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = md
	if md != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = O
	me = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < me {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = me + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = O
	gK = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = yM
	yN = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = yN
	aT = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aT
	if aT == 0 {
		goto f0
	}
	mf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mf {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = mf + 1
f1:
	yO = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[92])))
	da = m.Env.PyObject_VectorcallMethod(m, yP, b+464, int32(-2147483646), aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = da
	mg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mg {
		goto cu
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mh
	if mh != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	mi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mi {
		goto cv
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mj
	if mj != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	if da != 0 {
		goto f2
	}
f0:
	eF = O
	eG = L
	eH = D
	eI = aS
	eJ = N + 92
	az = 615
	goto az
f2:
	mk = *(*int32)(unsafe.Add(a, uint32(da)))
	if !(mk <= 1073741823) {
		dc = O
		goto I
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = ml
	if ml != 0 {
		dc = O
		goto I
	}
	mC = O
	mD = da
	goto fU
fQ:
	es = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = es
	et = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < mm {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = mm + 1
f3:
	mn = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < mn {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = mn + 1
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = et
	mo = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mo {
		goto cw
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mp
	if mp != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cw:
	mq = b + 464
	db = et
	cy = es
	mr = 2
	goto fR
fS:
	yV = m.Env.PyObject_SetAttr(m, l0, mx, bc)
	a = m.M
	mz = yV
	goto fT
cl:
	T = cA
	U = cz
	V = aS
	W = D
	X = k
	Y = al
	goto d
fd:
	cB = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cB
	mW = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < mW {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = mW + 1
f5:
	cC = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cC
	if cC == 0 {
		aA = 0
		B = cB
		goto aD
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mX {
		aA = cC
		B = cB
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = mX + 1
	aA = cC
	B = cB
	goto aD
cx:
	*(*int32)(unsafe.Add(a, uint32(ps))) = 0
	bt = pt
	goto k
fe:
	m0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m0 == 0 {
		goto cy
	}
	yZ = m.G15
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	y1 = m.Env.PyErr_GivenExceptionMatches(m, m0, y0)
	a = m.M
	if y1 != 0 {
		goto f6
	}
	ps = b + 492
	pt = 616
	goto cx
cy:
	gN = Fn9486(m, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gN
	if gN != 0 {
		eN = gN
		goto fg
	}
	bt = 616
	goto k
f6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cy
fh:
	y5 = m.Env.PyObject_GetAttr(m, eN, m1)
	a = m.M
	E = y5
	goto fi
fj:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+492))
	m3 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < m3 {
		goto cz
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = m4
	if m4 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	if B == E {
		eP = 1
		goto aU
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+84))
	if -1 < y7 {
		goto aV
	}
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if y8&64 == 0 {
		goto aV
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(y9)+84))
	if -1 < m5 {
		goto cA
	}
	za = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if za&64 == 0 {
		goto cA
	}
	m6 = 1
	if B == E {
		di = m6
		goto q
	}
	gP = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if gP == 0 {
		goto f7
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	if 1 <= m7 {
		goto f8
	}
	nb = 0
f9:
	eP = nb
aU:
	nj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < nj {
		goto cB
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = nk
	if nk != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cB:
	if aV == 0 {
		goto cC
	}
	zj = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if zj == aA {
		goto cC
	}
	zk = m.Env.PyException_SetTraceback(m, aV, aA)
	a = m.M
cC:
	eQ = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = aV
	if eQ == 0 {
		goto aW
	}
	nl = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < nl {
		goto aW
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = nm
	if nm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
aW:
	if B == 0 {
		goto aX
	}
	nn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < nn {
		goto aX
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = no
	if no != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aX:
	if aA == 0 {
		goto aY
	}
	np = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < np {
		goto aY
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nq
	if nq != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aY:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eR
	if eP == eR {
		goto ga
	}
	nr = m.G1
	Fn9467(m, nr+59347, az, nr+2593)
	a = m.M
	Fn9468(m, N, b+484, b+460, b+488)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(b)+460))
	ns = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ns {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ns + 1
gb:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = nt
	nu = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[66])))
	g0 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[73])))
	zm = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	dk = m.Env.X_PyDict_GetItem_KnownHash(m, zl, g0, zm)
	a = m.M
	if dk == nt {
		goto gc
	}
	nv = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < nv {
		aB = dk
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = nv + 1
	aB = dk
cD:
	zq = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	zr = m.G28
	if zq == zr {
		goto gd
	}
	bk = aB
	eS = aN
	eT = -2147483647
aZ:
	zs = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = zs
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = zu
	dm = Fn9476(m, bk, eS, eT)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if eU == 0 {
		goto a0
	}
	nC = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < nC {
		goto a0
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = nD
	if nD != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	nE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < nE {
		goto cE
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = nF
	if nF != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cE:
	if dm == 0 {
		goto r
	}
	nG = 0
	Fn9517(m, dm, nG, nG, cE)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < nH {
		goto r
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = nI
	if nI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
r:
	dn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if eW == eV {
		goto a1
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < nJ {
		goto a1
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = nK
	if nK != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
a1:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g4
	nL = *(*int32)(unsafe.Add(a, uint32(dn)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = g4
	if aC == g4 {
		goto ge
	}
	zv = m.G5
	if aC != zv {
		goto gf
	}
ge:
	nM = 0
	if aC == nM {
		goto a2
	}
	nN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nN {
		goto a2
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nO
	if nO != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a2:
	oQ = 0
	cJ = oQ
	hm = nM
	cK = oQ
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cJ
	Fn9468(m, dn, b+456, b+452, b+448)
	a = m.M
	oR = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < oR {
		goto cF
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = oS
	if oS != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cF:
	oT = *(*int32)(unsafe.Add(a, uint32(dn)+92))
	e6 = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = hm
	if e6 == 0 {
		goto a3
	}
	oU = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < oU {
		goto a3
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = oV
	if oV != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
a3:
	if cK == 0 {
		goto a4
	}
	oW = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < oW {
		goto a4
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = oX
	if oX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
a4:
	if cJ == 0 {
		goto a5
	}
	oY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < oY {
		goto a5
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = oZ
	if oZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
a5:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+448))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if e8 == 0 {
		goto cG
	}
	zT = *(*int32)(unsafe.Add(a, uint32(e8)+20))
	if zT == cL {
		goto cG
	}
	zU = m.Env.PyException_SetTraceback(m, e8, cL)
	a = m.M
cG:
	e9 = *(*int32)(unsafe.Add(a, uint32(dn)+88))
	*(*int32)(unsafe.Add(a, uint32(dn)+88)) = e8
	if e9 == 0 {
		goto a6
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < o0 {
		goto a6
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = o1
	if o1 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
a6:
	if e7 == 0 {
		goto a7
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < o2 {
		goto a7
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = o3
	if o3 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
a7:
	o4 = 617
	o5 = b + 436
	o6 = b + 440
	o7 = b + 444
	o8 = b + 448
	o9 = b + 452
	pa = b + 456
	if cL == 0 {
		bm = o5
		bn = o4
		bo = pa
		bp = o6
		bq = o9
		br = o7
		bs = o8
		goto l
	}
	pb = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < pb {
		bm = o5
		bn = o4
		bo = pa
		bp = o6
		bq = o9
		br = o7
		bs = o8
		goto l
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = pc
	pd = b + 436
	pe = b + 440
	pf = b + 444
	pg = b + 448
	ph = b + 452
	pi = b + 456
	pj = 617
	if pc != 0 {
		bm = pd
		bn = pj
		bo = pi
		bp = pe
		bq = ph
		br = pf
		bs = pg
		goto l
	}
	pk = cL
	pl = pd
	pm = pj
	pn = pi
	po = pe
	pp = ph
	pq = pf
	pr = pg
gh:
	m.Env.X_Py_Dealloc(m, pk)
	a = m.M
	bm = pl
	bn = pm
	bo = pn
	bp = po
	bq = pp
	br = pq
	bs = pr
l:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(bq))) = du
	*(*int32)(unsafe.Add(a, uint32(bo))) = du
	*(*int32)(unsafe.Add(a, uint32(bs))) = du
	*(*int32)(unsafe.Add(a, uint32(br))) = du
	*(*int32)(unsafe.Add(a, uint32(bp))) = du
	ps = bm
	pt = bn
	goto cx
aV:
	zi = m.Env.PyErr_GivenExceptionMatches(m, B, E)
	a = m.M
	eP = zi
	goto aU
cA:
	if m5&67108864 == 0 {
		goto aV
	}
	gT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if 1 <= gT {
		goto gi
	}
	gZ = 0
cH:
	eP = gZ
	goto aU
q:
	nb = di
	goto f9
f7:
	gS = B
gj:
	if gS == 0 {
		goto gk
	}
	na = *(*int32)(unsafe.Add(a, uint32(gS)+128))
	if na != E {
		gS = na
		goto gj
	}
	di = m6
	goto q
f8:
	gQ = gP + 16
	gR = m7 + -1
gl:
	m8 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	m9 = base.B2i32(m8 == E)
	if m8 == E {
		di = m9
		goto q
	}
	if gR != 0 {
		gQ = gQ + 4
		gR = gR + -1
		goto gl
	}
	di = m9
	goto q
gk:
	zb = m.G18
	di = base.B2i32(E == zb)
	goto q
gi:
	gU = E + 16
	nc = gT
gm:
	zc = *(*int32)(unsafe.Add(a, uint32(gU)))
	if B == zc {
		goto gn
	}
	nd = nc + -1
	if nd != 0 {
		gU = gU + 4
		nc = nd
		goto gm
	}
	gV = 0
gp:
	cD = *(*int32)(unsafe.Add(a, uint32(E+16+gV<<2)))
	zd = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	ze = *(*int32)(unsafe.Add(a, uint32(zd)+84))
	if -1 < ze {
		goto s
	}
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+87)))
	if zf&64 == 0 {
		goto s
	}
	eO = 1
	if B == cD {
		dj = eO
		goto t
	}
	gW = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if gW == 0 {
		goto gq
	}
	ne = *(*int32)(unsafe.Add(a, uint32(gW)+8))
	if ne < 1 {
		goto s
	}
	gX = gW + 16
	nf = ne
gr:
	zg = *(*int32)(unsafe.Add(a, uint32(gX)))
	if zg == cD {
		dj = eO
		goto t
	}
	ng = nf + -1
	if ng == 0 {
		goto s
	}
	gX = gX + 4
	nf = ng
	goto gr
gn:
	gZ = 1
	goto cH
t:
	gZ = dj
	goto cH
gs:
	dj = 0
	goto t
s:
	ni = gV + 1
	if ni != gT {
		gV = ni
		goto gp
	}
	goto gs
gq:
	gY = B
gt:
	if gY == 0 {
		goto gu
	}
	nh = *(*int32)(unsafe.Add(a, uint32(gY)+128))
	if nh != cD {
		gY = nh
		goto gt
	}
	dj = eO
	goto t
gu:
	zh = m.G18
	if cD == zh {
		dj = eO
		goto t
	}
	goto s
ga:
	nR = *(*int32)(unsafe.Add(a, uint32(N)+88))
	zw = m.G75
	if nR != 0 {
		goto gv
	}
	bt = az
	goto k
gc:
	nw = m.Env.PyErr_Occurred(m)
	a = m.M
	if nw == 0 {
		goto gw
	}
	zn = m.G15
	zo = *(*int32)(unsafe.Add(a, uint32(zn)))
	zp = m.Env.PyErr_GivenExceptionMatches(m, nw, zo)
	a = m.M
	if zp == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gw:
	nx = Fn9486(m, g0)
	a = m.M
	if nx == 0 {
		goto r
	}
	aB = nx
	goto cD
gd:
	g1 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g1
	dl = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ny = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < ny {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = ny + 1
gx:
	nz = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < nz {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = nz + 1
gy:
	g2 = 2
	g3 = b + 464
	nA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < nA {
		bk = dl
		eS = g3
		eT = g2
		goto aZ
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = nB
	if nB != 0 {
		bk = dl
		eS = g3
		eT = g2
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	bk = dl
	eS = g3
	eT = g2
	goto aZ
gf:
	g5 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < nP {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = nP + 1
gz:
	do = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if do != 0 {
		goto gA
	}
	g6 = 0
cI:
	cJ = g6
	hm = aC
	cK = g5
	goto gg
gA:
	nQ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nQ {
		g6 = do
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = nQ + 1
	g6 = do
	goto cI
gv:
	bl = *(*int32)(unsafe.Add(a, uint32(nR)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(zw)))
	if bl == aW {
		goto a8
	}
	zx = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(zx)+84))
	if nS&67108864 == 0 {
		goto gB
	}
	zy = Fn9487(m, bl, aW)
	a = m.M
	ha = zy
cJ:
	if ha == 0 {
		bt = az
		goto k
	}
a8:
	nX = m.G1
	Fn9467(m, nX+59347, az, nX+2593)
	a = m.M
	Fn9468(m, N, b+488, b+460, b+484)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(b)+460))
	nY = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < nY {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = nY + 1
gC:
	nZ = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[66])))
	hb = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[73])))
	zH = *(*int32)(unsafe.Add(a, uint32(hb)+12))
	dp = m.Env.X_PyDict_GetItem_KnownHash(m, zG, hb, zH)
	a = m.M
	if dp == 0 {
		goto gD
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < n0 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = n0 + 1
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dp
	eX = dp
gF:
	zL = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	zM = m.G28
	if zL == zM {
		goto gG
	}
	eY = -2147483647
	aX = 0
	eZ = aN
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aX
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = zO
	zP = *(*int32)(unsafe.Add(a, uint32(b)+492))
	dr = Fn9476(m, zP, eZ, eY)
	a = m.M
	if aX == 0 {
		goto ba
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < n6 {
		goto ba
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = n7
	if n7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ba:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+492))
	n8 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < n8 {
		goto cK
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = n9
	if n9 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
cK:
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = oa
	if dr == oa {
		goto u
	}
	ob = 0
	Fn9517(m, dr, ob, ob, cF)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < oc {
		goto u
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = od
	if od != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
u:
	ds = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if e1 == e0 {
		goto bb
	}
	oe = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < oe {
		goto bb
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = of
	if of != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
bb:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hi
	og = *(*int32)(unsafe.Add(a, uint32(ds)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(og))) = hi
	if aD == hi {
		goto gH
	}
	zQ = m.G5
	if aD != zQ {
		goto gI
	}
gH:
	oh = 0
	if aD == oh {
		goto bc
	}
	oi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < oi {
		goto bc
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = oj
	if oj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bc:
	om = 0
	cG = om
	hl = oh
	cH = om
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cG
	Fn9468(m, ds, b+436, b+440, b+444)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < on {
		goto cL
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = oo
	if oo != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cL:
	op = *(*int32)(unsafe.Add(a, uint32(ds)+92))
	e2 = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(op))) = hl
	if e2 == 0 {
		goto bd
	}
	oq = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < oq {
		goto bd
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = or
	if or != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
bd:
	if cH == 0 {
		goto be
	}
	os = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < os {
		goto be
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ot
	if ot != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
be:
	if cG == 0 {
		goto bf
	}
	ou = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ou {
		goto bf
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = ov
	if ov != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bf:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+444))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if e4 == 0 {
		goto cM
	}
	zR = *(*int32)(unsafe.Add(a, uint32(e4)+20))
	if zR == cI {
		goto cM
	}
	zS = m.Env.PyException_SetTraceback(m, e4, cI)
	a = m.M
cM:
	e5 = *(*int32)(unsafe.Add(a, uint32(ds)+88))
	*(*int32)(unsafe.Add(a, uint32(ds)+88)) = e4
	if e5 == 0 {
		goto bg
	}
	ow = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < ow {
		goto bg
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = ox
	if ox != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bg:
	if e3 == 0 {
		goto bh
	}
	oy = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < oy {
		goto bh
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = oz
	if oz != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
bh:
	oA = 619
	oB = b + 456
	oC = b + 452
	oD = b + 448
	oE = b + 444
	oF = b + 440
	oG = b + 436
	if cI == 0 {
		bm = oB
		bn = oA
		bo = oG
		bp = oC
		bq = oF
		br = oD
		bs = oE
		goto l
	}
	oH = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oH {
		bm = oB
		bn = oA
		bo = oG
		bp = oC
		bq = oF
		br = oD
		bs = oE
		goto l
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = oI
	oJ = b + 456
	oK = b + 452
	oL = b + 448
	oM = b + 444
	oN = b + 440
	oO = b + 436
	oP = 619
	if oI != 0 {
		bm = oJ
		bn = oP
		bo = oO
		bp = oK
		bq = oN
		br = oL
		bs = oM
		goto l
	}
	pk = cI
	pl = oJ
	pm = oP
	pn = oO
	po = oK
	pp = oN
	pq = oL
	pr = oM
	goto gh
gB:
	zz = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	zA = *(*int32)(unsafe.Add(a, uint32(zz)+84))
	if -1 < zA {
		goto J
	}
	if -1 < nS {
		goto J
	}
	zB = *(*int32)(unsafe.Add(a, uint32(bl)+84))
	if zB&1073741824 == 0 {
		goto J
	}
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+87)))
	if zC&64 == 0 {
		goto J
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bl)+172))
	if g7 == 0 {
		goto gK
	}
	nT = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	if 1 <= nT {
		goto gL
	}
	bt = az
	goto k
J:
	zF = m.Env.PyErr_GivenExceptionMatches(m, bl, aW)
	a = m.M
	ha = zF
	goto cJ
gK:
	g9 = bl
gM:
	if g9 == 0 {
		goto gN
	}
	nW = *(*int32)(unsafe.Add(a, uint32(g9)+128))
	if nW == aW {
		goto a8
	}
	g9 = nW
	goto gM
gL:
	nU = nT
	g8 = g7 + 16
gO:
	zD = *(*int32)(unsafe.Add(a, uint32(g8)))
	if zD == aW {
		goto a8
	}
	nV = nU + -1
	if nV != 0 {
		nU = nV
		g8 = g8 + 4
		goto gO
	}
	bt = az
	goto k
gN:
	zE = m.G18
	ha = base.B2i32(aW == zE)
	goto cJ
gD:
	n1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n1 == 0 {
		goto cN
	}
	zI = m.G15
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	zK = m.Env.PyErr_GivenExceptionMatches(m, n1, zJ)
	a = m.M
	if zK != 0 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	goto u
cN:
	hc = Fn9486(m, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hc
	if hc == 0 {
		goto u
	}
	eX = hc
	goto gF
gP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cN
gG:
	hd = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	n2 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < n2 {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = n2 + 1
gQ:
	n3 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < n3 {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = n3 + 1
gR:
	he = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hd
	hf = 2
	hg = b + 464
	n4 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < n4 {
		eY = hf
		aX = dq
		eZ = hg
		goto a9
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = n5
	if n5 != 0 {
		eY = hf
		aX = dq
		eZ = hg
		goto a9
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
	eY = hf
	aX = dq
	eZ = hg
	goto a9
gI:
	hj = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ok = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < ok {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = ok + 1
gS:
	dt = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if dt != 0 {
		goto gT
	}
	hk = 0
cO:
	cG = hk
	hl = aD
	cH = hj
	goto gJ
gT:
	ol = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ol {
		hk = dt
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = ol + 1
	hk = dt
	goto cO
eM:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+488))
	pI = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < pI {
		goto cP
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = pJ
	if pJ != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
cP:
	pK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = pK
	z = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if l == pK {
		goto bi
	}
	pL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pL {
		goto bi
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pM
	if pM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	z3 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	hp = z3
gU:
	bu = *(*int32)(unsafe.Add(a, uint32(hp)))
	if bu == 0 {
		goto gV
	}
	z4 = m.G5
	if bu != z4 {
		goto gW
	}
gV:
	pN = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	if pN != 0 {
		hp = pN
		goto gU
	}
	hq = 0
	cM = hq
	aE = hq
	aF = hq
gX:
	z6 = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[95])))
	z7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(z7)+72))
	if pR == 0 {
		goto gY
	}
	z8 = m.T0[pR].(func(*base.Module, int32, int32) int32)(m, l0, pQ)
	a = m.M
	F = z8
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = F
	fb = 0
	pS = 590
	if F != 0 {
		goto g0
	}
	Z = z
	aa = k
	ab = fb
	ac = pS
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	n = b
	o = i
	p = h
	y = 587
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
cc:
	zY = *(*int32)(unsafe.Add(a, uint32(pC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zY
	zZ = m.G1
	z0 = m.G13
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	z2 = m.Env.PyErr_Format(m, z1, zZ+52105, b+16)
	a = m.M
	goto ax
gW:
	pO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < pO {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = pO + 1
g1:
	hr = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	pP = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < pP {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = pP + 1
g2:
	z5 = m.Env.PyException_GetTraceback(m, bu)
	a = m.M
	cM = bu
	aE = z5
	aF = hr
	goto gX
gY:
	z9 = m.Env.PyObject_GetAttr(m, l0, pQ)
	a = m.M
	F = z9
	goto gZ
g0:
	Aa = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[96])))
	Ab = m.G5
	if bv != Ab {
		goto g3
	}
	pT = m.G5
	if F == pT {
		bw = pT
		goto K
	}
g4:
	Aj = m.Env.PyObject_RichCompare(m, F, bv, int32(2))
	a = m.M
	Ak = Fn9640(m, Aj)
	a = m.M
	hy = Ak
g5:
	if hy < 0 {
		goto bJ
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if hy == 0 {
		G = p2
		goto L
	}
	bw = p2
K:
	p3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < p3 {
		goto cQ
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = p4
	if p4 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
g6:
	Ax = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[97])))
	qk = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < qk {
		P = hE
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = qk + 1
	Ay = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[97])))
	P = Az
g7:
	if k == 0 {
		goto bj
	}
	ql = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ql {
		goto bj
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qm
	if qm != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	qn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qn {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = qn + 1
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	qo = *(*int32)(unsafe.Add(a, uint32(z)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+56))
	if qp == 0 {
		goto g9
	}
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+4))
	if qq != 0 {
		goto ha
	}
g9:
	AA = *(*int32)(unsafe.Add(a, uint32(qo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AA
	AB = m.G1
	AC = m.G13
	AD = *(*int32)(unsafe.Add(a, uint32(AC)))
	AE = m.Env.PyErr_Format(m, AD, AB+52105, b+48)
	a = m.M
	qF = A + 92
hb:
	aH = z
	aI = qF
	aJ = P
	ad = 0
	aK = 592
	goto c
cR:
	Be = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[98])))
	Bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rd = *(*int32)(unsafe.Add(a, uint32(Bf)+72))
	if rd == 0 {
		goto hc
	}
	Bg = m.T0[rd].(func(*base.Module, int32, int32) int32)(m, l0, rc)
	a = m.M
	H = Bg
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = H
	re = 594
	if H != 0 {
		goto he
	}
	Z = R
	aa = a1
	ab = fb
	ac = re
	goto b
L:
	Al = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[99])))
	Am = m.G5
	if bx != Am {
		goto hf
	}
	p5 = m.G5
	if G != p5 {
		goto cS
	}
	am = p5
	aY = 0
g:
	qh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qh {
		goto cT
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qi
	if qi != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cT:
	qj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = qj
	if aY == qj {
		goto g6
	}
	R = z
	a1 = k
	goto cR
g3:
	if F == bv {
		bw = F
		goto K
	}
	pU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Ac = m.G27
	if pU == Ac {
		Ad = Fn9650(m, F, bv)
		a = m.M
		hy = Ad
		goto g5
	}
	Ae = m.G26
	if pU != Ae {
		goto g4
	}
	fc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if fc != hs {
		goto hg
	}
	dx = int32(uint32(fc) >> 3)
hh:
	if dx != 0 {
		goto hi
	}
	bw = F
	goto K
hg:
	pV = 3
	pW = fc & pV
	if pW != hs&pV {
		G = F
		goto L
	}
	pX = 3
	pY = int32(uint32(fc) >> (uint(pX) % 32))
	if base.B2i32(pY-int32(uint32(hs)>>(uint(pX)%32)) != 0)&base.B2i32(pW != 1) != 0 {
		G = F
		goto L
	}
	dx = pY
	goto hh
hi:
	if dx == 1 {
		goto hj
	}
	pZ = dx << 2
	p0 = 8
	ht = dx
	hu = F + pZ + p0
	hv = bv + pZ + p0
hk:
	Af = *(*int32)(unsafe.Add(a, uint32(hu)))
	Ag = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = Af - Ag
	if uint32(ht) < 2 {
		hx = hw
		goto cU
	}
	p1 = -4
	if hw == 0 {
		ht = ht + -1
		hu = hu + p1
		hv = hv + p1
		goto hk
	}
	hx = hw
cU:
	if hx == 0 {
		bw = F
		goto K
	}
	G = F
	goto L
hj:
	Ah = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Ai = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	hx = Ah - Ai
	goto cU
cV:
	if dy == 0 {
		am = G
		aY = p6
		goto g
	}
	if dy == 1 {
		goto hl
	}
	qd = dy << 2
	qe = 8
	hB = dy
	hC = G + qd + qe
	hD = bx + qd + qe
hm:
	At = *(*int32)(unsafe.Add(a, uint32(hC)))
	Au = *(*int32)(unsafe.Add(a, uint32(hD)))
	qf = At - Au
	if uint32(hB) < 2 {
		goto hn
	}
	qg = -4
	if qf == 0 {
		hB = hB + -1
		hC = hC + qg
		hD = hD + qg
		goto hm
	}
hn:
	am = G
	aY = base.B2i32(qf != 0)
	goto g
cW:
	if hA < 0 {
		goto bJ
	}
	As = *(*int32)(unsafe.Add(a, uint32(b)+492))
	am = As
	aY = base.B2i32(hA == 0)
	goto g
cS:
	Aq = m.Env.PyObject_RichCompare(m, G, bx, int32(2))
	a = m.M
	Ar = Fn9640(m, Aq)
	a = m.M
	hA = Ar
	goto cW
hf:
	p6 = 0
	if G == bx {
		am = G
		aY = p6
		goto g
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	An = m.G27
	if p7 == An {
		Ao = Fn9650(m, G, bx)
		a = m.M
		hA = Ao
		goto cW
	}
	Ap = m.G26
	if p7 != Ap {
		goto cS
	}
	fd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if fd == hz {
		dy = int32(uint32(fd) >> 3)
		goto cV
	}
	p8 = 3
	p9 = fd & p8
	if p9 != hz&p8 {
		am = G
		aY = 1
		goto g
	}
	qa = 3
	qb = int32(uint32(fd) >> (uint(qa) % 32))
	qc = 0
	if base.B2i32(qb-int32(uint32(hz)>>(uint(qa)%32)) != qc)&base.B2i32(p9 != 1) == qc {
		dy = qb
		goto cV
	}
	am = G
	aY = 1
	goto g
hl:
	Av = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Aw = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	am = G
	aY = base.B2i32(Av-Aw != 0)
	goto g
cX:
	if 0 <= q2 {
		goto ho
	}
	Z = z
	aa = P
	ab = 0
	ac = 592
	goto b
hp:
	A6 = m.Env.PyObject_SetAttr(m, l0, qU, a0)
	a = m.M
	q2 = A6
	goto cX
hq:
	qW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < qW {
		goto cY
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = qX
	if qX != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cY:
	qY = A + 92
	qZ = 592
	A2 = Fn9628(m)
	a = m.M
	if A2 != 0 {
		aH = z
		aI = qY
		aJ = P
		ad = 0
		aK = qZ
		goto c
	}
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = q0
	q1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = q1 + 18628
	A3 = m.G38
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	A5 = m.Env.PyErr_Format(m, A4, q1+37992, b+272)
	a = m.M
	aH = z
	aI = qY
	aJ = P
	ad = q0
	aK = qZ
	goto c
M:
	AZ = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[95])))
	A0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(A0)+76))
	if qV == 0 {
		goto hp
	}
	A1 = m.T0[qV].(func(*base.Module, int32, int32, int32) int32)(m, l0, qU, a0)
	a = m.M
	q2 = A1
	goto cX
hr:
	qN = 592
	ag = m.Env.PyObject_GetIter(m, bz)
	a = m.M
	if ag != 0 {
		goto hs
	}
	Z = z
	aa = P
	ab = 0
	ac = qN
	goto b
bk:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+492))
	qL = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < qL {
		goto cZ
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = qM
	if qM != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	a0 = hJ
	goto M
ht:
	dA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dA
	qK = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < qK {
		hJ = dA
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = qK + 1
	hJ = dA
	goto bk
hu:
	qG = 0
	qH = 592
	if hH < qG {
		aH = z
		aI = hI
		aJ = P
		ad = qG
		aK = qH
		goto c
	}
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = qI
	qJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = qJ + 18628
	AT = m.G38
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	AV = m.Env.PyErr_Format(m, AU, qJ+37992, b+256)
	a = m.M
	aH = z
	aI = hI
	aJ = P
	ad = qI
	aK = qH
	goto c
ha:
	AF = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[100])))
	dz = m.T0[qq].(func(*base.Module, int32, int32) int32)(m, z, AG)
	a = m.M
	if dz == 0 {
		Z = z
		aa = P
		ab = fb
		ac = 592
		goto b
	}
	AH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AI = m.G28
	if AH == AI {
		goto hv
	}
	aZ = 0
	fe = aN
	by = c
	ff = -2147483646
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dz
	AJ = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = AK
	AL = Fn9476(m, by, fe, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = AL
	if aZ == 0 {
		goto bm
	}
	qv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < qv {
		goto bm
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qw
	if qw != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	qx = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < qx {
		goto c0
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = qy
	if qy != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
c0:
	qz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < qz {
		goto c1
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = qA
	if qA != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if bz != 0 {
		goto hw
	}
	io = P
	ip = z
	iq = 592
	goto ao
hv:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qr = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < qr {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = qr + 1
hx:
	qs = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < qs {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = qs + 1
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cO
	hF = 3
	hG = b + 464
	qt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qt {
		aZ = cN
		fe = hG
		by = cO
		ff = hF
		goto bl
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = qu
	if qu != 0 {
		aZ = cN
		fe = hG
		by = cO
		ff = hF
		goto bl
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aZ = cN
	fe = hG
	by = cO
	ff = hF
	goto bl
hw:
	qB = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	AM = m.G21
	if qB == AM {
		goto hz
	}
	AN = m.G20
	if qB != AN {
		goto hr
	}
	qC = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if qC != 1 {
		hH = qC
		goto c2
	}
	AO = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(AO)))
	qD = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < qD {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = qD + 1
hA:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fg
	hJ = fg
	goto bk
c2:
	hI = A + 92
	if hH < 2 {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	AP = m.G1
	AQ = m.G38
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	AS = m.Env.PyErr_Format(m, AR, AP+88972, b+240)
	a = m.M
	qF = hI
	goto hb
hz:
	qE = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if qE == 1 {
		goto ht
	}
	hH = qE
	goto c2
hs:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+492))
	qO = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < qO {
		goto c3
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = qP
	if qP != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
c3:
	qQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = qQ
	AW = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(AW)+112))
	dB = m.T0[qR].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dB
	if dB == qQ {
		goto hq
	}
	AX = m.T0[qR].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	AY = Fn9627(m, AX, 1)
	a = m.M
	if !(0 <= AY) {
		Z = z
		aa = P
		ab = ag
		ac = qN
		goto b
	}
	qS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < qS {
		a0 = dB
		goto M
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = qT
	if qT != 0 {
		a0 = dB
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	a0 = dB
	goto M
ho:
	q3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < q3 {
		goto c4
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = q4
	if q4 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
c4:
	q5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = q5
	q6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+56))
	if q7 == q5 {
		goto hB
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+4))
	if q8 != 0 {
		goto hC
	}
hB:
	A7 = *(*int32)(unsafe.Add(a, uint32(q6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A7
	A8 = m.G1
	A9 = m.G13
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	Bb = m.Env.PyErr_Format(m, Ba, A8+52105, b+64)
	a = m.M
	q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = q9
	aH = z
	aI = A + 92
	aJ = P
	ad = q9
	aK = 593
	goto c
hC:
	Bc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[102])))
	hM = m.T0[q8].(func(*base.Module, int32, int32) int32)(m, z, Bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hM
	if hM == 0 {
		Z = z
		aa = P
		ab = 0
		ac = 593
		goto b
	}
	ra = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ra {
		goto c5
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = rb
	if rb != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	R = hM
	a1 = P
	goto cR
hc:
	Bh = m.Env.PyObject_GetAttr(m, l0, rc)
	a = m.M
	H = Bh
	goto hd
he:
	Bi = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[99])))
	Bj = m.G5
	if bA != Bj {
		goto hD
	}
	rf = m.G5
	if H != rf {
		goto c6
	}
	an = rf
	a2 = 0
h:
	rr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rr {
		goto c7
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rs
	if rs != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
c7:
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = rt
	if a2 == rt {
		goto hE
	}
	Q = R
	bD = a1
hF:
	Cb = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[103])))
	Cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ss = *(*int32)(unsafe.Add(a, uint32(Cc)+72))
	if ss == 0 {
		goto hG
	}
	Cd = m.T0[ss].(func(*base.Module, int32, int32) int32)(m, l0, sr)
	a = m.M
	I = Cd
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = I
	if I == 0 {
		t5 = fb
		goto bM
	}
	Cf = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[99])))
	Cg = m.G5
	if bE != Cg {
		goto hI
	}
	st = m.G5
	if I != st {
		goto c8
	}
	ap = st
	a3 = 0
i:
	sG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sG {
		goto c9
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sH
	if sH != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c9:
	sI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = sI
	if a3 == sI {
		goto hJ
	}
	dO = bD
hK:
	if aF == 0 {
		goto bn
	}
	tC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < tC {
		goto bn
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = tD
	if tD != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bn:
	if cM == 0 {
		goto bo
	}
	tE = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < tE {
		goto bo
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = tF
	if tF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bo:
	if aE == 0 {
		T = h
		U = e
		V = f
		W = g
		X = dO
		Y = Q
		goto d
	}
	tG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < tG {
		T = h
		U = e
		V = f
		W = g
		X = dO
		Y = Q
		goto d
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = tH
	if tH != 0 {
		T = h
		U = e
		V = f
		W = g
		X = dO
		Y = Q
		goto d
	}
	tI = h
	tJ = e
	tK = f
	tL = g
	tM = dO
	tN = Q
	tO = aE
	goto ca
da:
	if dC == 0 {
		an = H
		a2 = rg
		goto h
	}
	if dC == 1 {
		goto hL
	}
	rn = dC << 2
	ro = 8
	hP = dC
	hQ = H + rn + ro
	hR = bA + rn + ro
hM:
	Bq = *(*int32)(unsafe.Add(a, uint32(hQ)))
	Br = *(*int32)(unsafe.Add(a, uint32(hR)))
	rp = Bq - Br
	if uint32(hP) < 2 {
		goto hN
	}
	rq = -4
	if rp == 0 {
		hP = hP + -1
		hQ = hQ + rq
		hR = hR + rq
		goto hM
	}
hN:
	an = H
	a2 = base.B2i32(rp != 0)
	goto h
db:
	if 0 <= hO {
		goto hO
	}
	Z = R
	aa = a1
	ab = 0
	ac = re
	goto b
c6:
	Bn = m.Env.PyObject_RichCompare(m, H, bA, int32(2))
	a = m.M
	Bo = Fn9640(m, Bn)
	a = m.M
	hO = Bo
	goto db
hD:
	rg = 0
	if H == bA {
		an = H
		a2 = rg
		goto h
	}
	rh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	Bk = m.G27
	if rh == Bk {
		Bl = Fn9650(m, H, bA)
		a = m.M
		hO = Bl
		goto db
	}
	Bm = m.G26
	if rh != Bm {
		goto c6
	}
	fh = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if fh == hN {
		dC = int32(uint32(fh) >> 3)
		goto da
	}
	ri = 3
	rj = fh & ri
	if rj != hN&ri {
		an = H
		a2 = 1
		goto h
	}
	rk = 3
	rl = int32(uint32(fh) >> (uint(rk) % 32))
	rm = 0
	if base.B2i32(rl-int32(uint32(hN)>>(uint(rk)%32)) != rm)&base.B2i32(rj != 1) == rm {
		dC = rl
		goto da
	}
	an = H
	a2 = 1
	goto h
hO:
	Bp = *(*int32)(unsafe.Add(a, uint32(b)+492))
	an = Bp
	a2 = base.B2i32(hO == 0)
	goto h
hL:
	Bs = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Bt = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	an = H
	a2 = base.B2i32(Bs-Bt != 0)
	goto h
hE:
	Bu = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[104])))
	ru = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < ru {
		fi = hS
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = ru + 1
	Bv = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[104])))
	fi = Bw
hP:
	if a1 == 0 {
		goto bp
	}
	rv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < rv {
		goto bp
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = rw
	if rw != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	rx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rx {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = rx + 1
hQ:
	ry = *(*int32)(unsafe.Add(a, uint32(R)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+56))
	if rz == 0 {
		goto hR
	}
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+4))
	if rA != 0 {
		goto hS
	}
hR:
	Bx = *(*int32)(unsafe.Add(a, uint32(ry)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Bx
	By = m.G1
	Bz = m.G13
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	BB = m.Env.PyErr_Format(m, BA, By+52105, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	bI = A + 92
	bJ = c
	bK = 596
	goto e
hS:
	BC = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[100])))
	hT = m.T0[rA].(func(*base.Module, int32, int32) int32)(m, R, BD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hT
	hU = 596
	if hT == 0 {
		ft = c
		fu = hU
		goto E
	}
	BE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BF = m.G28
	if BE == BF {
		goto hT
	}
	bB = c
	fj = aN
	fk = 0
	fl = -2147483646
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = hT
	BG = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = BH
	BI = Fn9476(m, bB, fj, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = BI
	fm = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if fm == 0 {
		goto br
	}
	rF = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < rF {
		goto br
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = rG
	if rG != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(b)+488))
	rH = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < rH {
		goto dc
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = rI
	if rI != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	rJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < rJ {
		goto dd
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = rK
	if rK != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dd:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if bC == 0 {
		goto bK
	}
	rL = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	BJ = m.G21
	if rL == BJ {
		goto hU
	}
	BK = m.G20
	if rL != BK {
		goto hV
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if rM != 1 {
		hZ = rM
		goto de
	}
	BL = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(BL)))
	rN = *(*int32)(unsafe.Add(a, uint32(hY)))
	if rN <= 1073741823 {
		h2 = hY
		rU = rN
		goto df
	}
	dE = hY
dg:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	rV = *(*int32)(unsafe.Add(a, uint32(h3)))
	if rV <= 1073741823 {
		goto hW
	}
	ao = dE
	dG = b + 492
N:
	sf = 0
	*(*int32)(unsafe.Add(a, uint32(dG))) = sf
	B0 = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[98])))
	B1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(B1)+76))
	if sh == sf {
		goto hX
	}
	B2 = m.T0[sh].(func(*base.Module, int32, int32, int32) int32)(m, l0, sg, ao)
	a = m.M
	si = B2
hY:
	if si < 0 {
		t6 = ao
		goto bL
	}
	sj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < sj {
		goto dh
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = sk
	if sk != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
dh:
	sl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+56))
	if sm == 0 {
		goto hZ
	}
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+4))
	if sn != 0 {
		goto h0
	}
hZ:
	B4 = *(*int32)(unsafe.Add(a, uint32(sl)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = B4
	B5 = m.G1
	B6 = m.G13
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	B8 = m.Env.PyErr_Format(m, B7, B5+52105, b+176)
	a = m.M
	so = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = so
	bI = A + 92
	bJ = so
	bK = 597
	goto e
hT:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cP
	dD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	rB = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < rB {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = rB + 1
h1:
	rC = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < rC {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = rC + 1
h2:
	hV = 3
	hW = b + 464
	rD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rD {
		bB = dD
		fj = hW
		fk = cP
		fl = hV
		goto bq
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = rE
	if rE != 0 {
		bB = dD
		fj = hW
		fk = cP
		fl = hV
		goto bq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bB = dD
	fj = hW
	fk = cP
	fl = hV
	goto bq
di:
	m.Env.X_Py_Dealloc(m, se)
	a = m.M
	ao = sc
	dG = sd
	goto N
hW:
	sa = rV + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = sa
	sb = b + 492
	if sa != 0 {
		ao = dE
		dG = sb
		goto N
	}
	sc = dE
	sd = sb
	se = h3
	goto di
hV:
	ah = m.Env.PyObject_GetIter(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ah
	if ah == 0 {
		goto bK
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	rW = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < rW {
		goto dj
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = rX
	if rX != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
dj:
	rY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = rY
	BT = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	rZ = *(*int32)(unsafe.Add(a, uint32(BT)+112))
	dF = m.T0[rZ].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	if dF == rY {
		goto h3
	}
	BU = m.T0[rZ].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	BV = Fn9627(m, BU, 1)
	a = m.M
	if BV < 0 {
		t6 = dF
		goto bL
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if r0 <= 1073741823 {
		goto h4
	}
	ao = dF
	dG = b + 488
	goto N
df:
	*(*int32)(unsafe.Add(a, uint32(h2))) = rU + 1
	dE = h2
	goto dg
h5:
	h1 = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	rT = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741824 <= rT {
		dE = h1
		goto dg
	}
	h2 = h1
	rU = rT
	goto df
de:
	h0 = A + 92
	if hZ < 2 {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 1
	BM = m.G1
	BN = m.G38
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	BP = m.Env.PyErr_Format(m, BO, BM+88972, b+192)
	a = m.M
	bI = h0
	bJ = 0
	bK = 596
	goto e
hU:
	rO = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if rO == 1 {
		goto h5
	}
	hZ = rO
	goto de
h6:
	rP = 0
	rQ = 596
	if hZ < rP {
		bI = h0
		bJ = rP
		bK = rQ
		goto e
	}
	rR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = rR
	rS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = rS + 18628
	BQ = m.G38
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)))
	BS = m.Env.PyErr_Format(m, BR, rS+37992, b+208)
	a = m.M
	bI = h0
	bJ = rR
	bK = rQ
	goto e
h3:
	r3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < r3 {
		goto dk
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = r4
	if r4 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dk:
	r5 = A + 92
	r6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = r6
	r7 = 596
	BW = Fn9628(m)
	a = m.M
	if BW != 0 {
		bI = r5
		bJ = r6
		bK = r7
		goto e
	}
	r8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = r8
	r9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = r9 + 18628
	BX = m.G38
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	BZ = m.Env.PyErr_Format(m, BY, r9+37992, b+224)
	a = m.M
	bI = r5
	bJ = r8
	bK = r7
	goto e
h4:
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = r1
	r2 = b + 488
	if r1 == 0 {
		sc = dF
		sd = r2
		se = ah
		goto di
	}
	ao = dF
	dG = r2
	goto N
hX:
	B3 = m.Env.PyObject_SetAttr(m, l0, sg, ao)
	a = m.M
	si = B3
	goto hY
h0:
	B9 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[102])))
	h5 = m.T0[sn].(func(*base.Module, int32, int32) int32)(m, R, Ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = h5
	if h5 == 0 {
		ft = 0
		fu = 597
		goto E
	}
	sp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sp {
		goto dl
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = sq
	if sq != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	Q = h5
	bD = fi
	goto hF
hG:
	Ce = m.Env.PyObject_GetAttr(m, l0, sr)
	a = m.M
	I = Ce
	goto hH
dm:
	if dH == 0 {
		ap = I
		a3 = su
		goto i
	}
	if dH == 1 {
		goto h7
	}
	sC = dH << 2
	sD = 8
	h8 = dH
	h9 = bE + sC + sD
	ia = I + sC + sD
h8:
	Cn = *(*int32)(unsafe.Add(a, uint32(ia)))
	Co = *(*int32)(unsafe.Add(a, uint32(h9)))
	sE = Cn - Co
	if uint32(h8) < 2 {
		goto h9
	}
	sF = -4
	if sE == 0 {
		h8 = h8 + -1
		h9 = h9 + sF
		ia = ia + sF
		goto h8
	}
h9:
	ap = I
	a3 = base.B2i32(sE != 0)
	goto i
dn:
	sB = 0
	if h7 < sB {
		t5 = sB
		goto bM
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ap = Cm
	a3 = base.B2i32(h7 == 0)
	goto i
c8:
	Ck = m.Env.PyObject_RichCompare(m, I, bE, int32(2))
	a = m.M
	Cl = Fn9640(m, Ck)
	a = m.M
	h7 = Cl
	goto dn
hI:
	su = 0
	if I == bE {
		ap = I
		a3 = su
		goto i
	}
	sv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Ch = m.G27
	if sv == Ch {
		Ci = Fn9650(m, I, bE)
		a = m.M
		h7 = Ci
		goto dn
	}
	Cj = m.G26
	if sv != Cj {
		goto c8
	}
	fn = *(*int32)(unsafe.Add(a, uint32(I)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if fn == h6 {
		dH = int32(uint32(fn) >> 3)
		goto dm
	}
	sw = 3
	sx = fn & sw
	if sx != h6&sw {
		ap = I
		a3 = 1
		goto i
	}
	sy = 3
	sz = int32(uint32(fn) >> (uint(sy) % 32))
	sA = 0
	if base.B2i32(sz-int32(uint32(h6)>>(uint(sy)%32)) != sA)&base.B2i32(sx != 1) == sA {
		dH = sz
		goto dm
	}
	ap = I
	a3 = 1
	goto i
h7:
	Cp = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Cq = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ap = I
	a3 = base.B2i32(Cp-Cq != 0)
	goto i
hJ:
	Cr = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[105])))
	sJ = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < sJ {
		a4 = ib
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = sJ + 1
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[105])))
	a4 = Ct
ia:
	if bD == 0 {
		goto bs
	}
	sK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < sK {
		goto bs
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = sL
	if sL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bs:
	sM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < sM {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = sM + 1
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c
	sN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+56))
	if sO == 0 {
		goto ic
	}
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+4))
	if sP != 0 {
		goto id
	}
ic:
	Cu = *(*int32)(unsafe.Add(a, uint32(sN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Cu
	Cv = m.G1
	Cw = m.G13
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	Cy = m.Env.PyErr_Format(m, Cx, Cv+52105, b+96)
	a = m.M
	ir = a4
	is = Q
	it = A + 92
	iu = 600
	goto an
id:
	Cz = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[100])))
	dI = m.T0[sP].(func(*base.Module, int32, int32) int32)(m, Q, CA)
	a = m.M
	if dI == 0 {
		io = a4
		ip = Q
		iq = 600
		goto ao
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+488))
	CB = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	CC = m.G28
	if CB == CC {
		goto ie
	}
	cQ = 0
	sU = -2147483646
	dJ = bF
	sV = aN
ig:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dI
	CD = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = CE
	CF = Fn9476(m, dJ, sV, sU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = CF
	if cQ == 0 {
		goto bt
	}
	sW = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < sW {
		goto bt
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = sX
	if sX != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bt:
	sY = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < sY {
		goto do
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = sZ
	if sZ != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	s0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < s0 {
		goto dp
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = s1
	if s1 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
dp:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = id
	s2 = 600
	bG = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if bG == id {
		im = id
		in = s2
		goto ap
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	CG = m.G21
	if s3 == CG {
		goto ih
	}
	CH = m.G20
	if s3 != CH {
		goto ii
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if s4 != 1 {
		ie = s4
		goto dq
	}
	CI = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(CI)))
	s5 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < s5 {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = s5 + 1
ij:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fp
	dL = fp
dr:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+492))
	tc = *(*int32)(unsafe.Add(a, uint32(ih)))
	if tc <= 1073741823 {
		goto ik
	}
	aG = dL
	dN = b + 492
O:
	tv = 0
	*(*int32)(unsafe.Add(a, uint32(dN))) = tv
	CX = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[103])))
	CY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tx = *(*int32)(unsafe.Add(a, uint32(CY)+76))
	if tx == tv {
		goto il
	}
	CZ = m.T0[tx].(func(*base.Module, int32, int32, int32) int32)(m, l0, tw, aG)
	a = m.M
	ty = CZ
im:
	tz = 0
	if ty < tz {
		im = tz
		in = s2
		goto ap
	}
	tA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < tA {
		goto ds
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = tB
	if tB != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	dO = a4
	goto hK
ie:
	fo = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	sQ = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < sQ {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(ic))) = sQ + 1
in:
	sR = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < sR {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = sR + 1
io:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fo
	sS = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < sS {
		goto dt
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = sT
	if sT != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
dt:
	cQ = ic
	sU = 3
	dJ = fo
	sV = b + 464
	goto ig
du:
	m.Env.X_Py_Dealloc(m, tu)
	a = m.M
	aG = ts
	dN = tt
	goto O
ik:
	tq = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = tq
	tr = b + 492
	if tq != 0 {
		aG = dL
		dN = tr
		goto O
	}
	ts = dL
	tt = tr
	tu = ih
	goto du
ii:
	ai = m.Env.PyObject_GetIter(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ai
	if ai != 0 {
		goto ip
	}
	io = a4
	ip = Q
	iq = 600
	goto ao
iq:
	dK = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dK
	tb = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < tb {
		dL = dK
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = tb + 1
	dL = dK
	goto dr
dq:
	ig = A + 92
	if ie < 2 {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	CJ = m.G1
	CK = m.G38
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	CM = m.Env.PyErr_Format(m, CL, CJ+88972, b+112)
	a = m.M
	fq = ig
	fr = 0
	fs = 600
	goto F
ih:
	s6 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if s6 == 1 {
		goto iq
	}
	ie = s6
	goto dq
ir:
	s7 = 0
	s8 = 600
	if ie < s7 {
		fq = ig
		fr = s7
		fs = s8
		goto F
	}
	s9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s9
	ta = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ta + 18628
	CN = m.G38
	CO = *(*int32)(unsafe.Add(a, uint32(CN)))
	CP = m.Env.PyErr_Format(m, CO, ta+37992, b+128)
	a = m.M
	fq = ig
	fr = s9
	fs = s8
	goto F
ip:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+492))
	td = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < td {
		goto dv
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = te
	if te != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
dv:
	tf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = tf
	CQ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	tg = *(*int32)(unsafe.Add(a, uint32(CQ)+112))
	dM = m.T0[tg].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dM
	if dM == tf {
		goto is
	}
	th = 0
	CR = m.T0[tg].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	CS = Fn9627(m, CR, 1)
	a = m.M
	if th <= CS {
		goto it
	}
	im = th
	in = 600
	goto ap
is:
	tl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < tl {
		goto dw
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = tm
	if tm != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dw:
	tn = A + 92
	to = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = to
	CT = Fn9628(m)
	a = m.M
	if CT != 0 {
		ir = a4
		is = Q
		it = tn
		iu = 600
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	tp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tp + 18628
	CU = m.G38
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	CW = m.Env.PyErr_Format(m, CV, tp+37992, b+144)
	a = m.M
	fq = tn
	fr = to
	fs = 600
	goto F
it:
	ti = *(*int32)(unsafe.Add(a, uint32(ai)))
	if !(ti <= 1073741823) {
		aG = dM
		dN = b + 460
		goto O
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = tj
	tk = b + 460
	if tj == 0 {
		ts = dM
		tt = tk
		tu = ai
		goto du
	}
	aG = dM
	dN = tk
	goto O
il:
	C0 = m.Env.PyObject_SetAttr(m, l0, tw, aG)
	a = m.M
	ty = C0
	goto im
v:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bH
	if bH != 0 {
		tV = bH
		goto eK
	}
	n = b
	o = i
	p = T
	y = 621
	q = U
	r = V
	s = W
	t = X
	u = Y
	v = d
	w = j
	x = c
	goto a
iu:
	tT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if tR != 0 {
		goto iv
	}
	tU = tT
iw:
	Db = m.Env.PyLong_FromLong(m, tU+4)
	a = m.M
	bH = Db
	goto v
eH:
	C8 = m.G27
	if tP != C8 {
		goto ix
	}
	Ee = *(*float64)(unsafe.Add(a, uint32(d)+8))
	C9 = m.Env.PyFloat_FromDouble(m, base.F64_add(Ee, float64(4)))
	a = m.M
	bH = C9
	goto v
eI:
	tR = ij & 2
	tS = int32(uint32(ij) >> 3)
	if tS == 1 {
		goto iu
	}
	if tS != 2 {
		goto iy
	}
	D6 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	D7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	v1 = D6<<30 | D7
	if tR != 0 {
		goto iz
	}
	v2 = v1
iA:
	C3 = m.Env.PyLong_FromLongLong(m, v2+4)
	a = m.M
	bH = C3
	goto v
iy:
	C4 = m.G26
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)+48))
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	C7 = m.T0[C6].(func(*base.Module, int32, int32) int32)(m, d, cR)
	a = m.M
	bH = C7
	goto v
iz:
	v2 = 0 - v1
	goto iA
ix:
	Da = m.Env.PyNumber_Add(m, d, cR)
	a = m.M
	bH = Da
	goto v
iv:
	tU = 0 - tT
	goto iw
eL:
	il = *(*int32)(unsafe.Add(a, uint32(b)+484))
	t0 = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < t0 {
		goto dx
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = t1
	if t1 != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	t2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t2 {
		goto dy
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t3
	if t3 != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	t4 = m.Env.PyObject_Size(m, dQ)
	a = m.M
	if t4 != -1 {
		i = dQ
		i4 = t4
		h = T
		e = U
		f = V
		g = W
		k = X
		l = Y
		at = d
		au = j
		goto dW
	}
	goto d7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	n = b
	o = i
	p = T
	y = 621
	q = U
	r = V
	s = W
	t = X
	u = Y
	v = d
	w = j
	x = c
	goto a
b7:
	De = *(*int32)(unsafe.Add(a, uint32(tW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = De
	Df = m.G1
	Dg = m.G13
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)))
	Di = m.Env.PyErr_Format(m, Dh, Df+52105, b+80)
	a = m.M
	goto b8
w:
	d1 = dZ
	d2 = d0
	d3 = 0
	goto ah
dz:
	dZ = 0
	d0 = 601
	goto w
d3:
	uo = m.Env.PyErr_Occurred(m)
	a = m.M
	if uo == 0 {
		goto iB
	}
	Dl = m.G15
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)))
	Dn = m.Env.PyErr_GivenExceptionMatches(m, uo, Dm)
	a = m.M
	if Dn == 0 {
		goto dz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iB:
	up = Fn9486(m, iy)
	a = m.M
	if up == 0 {
		goto dz
	}
	aL = up
	goto bI
d4:
	Dr = m.Env.PyObject_GetAttr(m, aL, uq)
	a = m.M
	C = Dr
	goto d5
d6:
	us = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < us {
		goto dA
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ut
	if ut != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
dA:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if aj == C {
		fA = 1
		goto bu
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)+84))
	if -1 < Dt {
		goto bv
	}
	Du = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if Du&64 == 0 {
		goto bv
	}
	Dv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	uu = *(*int32)(unsafe.Add(a, uint32(Dv)+84))
	if -1 < uu {
		goto dB
	}
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if Dw&64 == 0 {
		goto dB
	}
	uv = 1
	if aj == C {
		dT = uv
		goto x
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aj)+172))
	if iz == 0 {
		goto iC
	}
	uw = *(*int32)(unsafe.Add(a, uint32(iz)+8))
	if 1 <= uw {
		goto iD
	}
	uA = 0
iE:
	fA = uA
bu:
	uI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < uI {
		goto dC
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = uJ
	if uJ != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
dC:
	uK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = uK
	fB = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if a5 == uK {
		goto dD
	}
	DF = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if DF == a6 {
		goto dD
	}
	DG = m.Env.PyException_SetTraceback(m, a5, a6)
	a = m.M
dD:
	fC = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = a5
	if fC == 0 {
		goto bw
	}
	uL = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < uL {
		goto bw
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = uM
	if uM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
bw:
	if fB == 0 {
		goto bx
	}
	uN = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < uN {
		goto bx
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = uO
	if uO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bx:
	if a6 == 0 {
		goto by
	}
	uP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < uP {
		goto by
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = uQ
	if uQ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
by:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bN
	if fA != 0 {
		goto iF
	}
	dZ = bN
	d0 = iw
	goto w
bv:
	DE = m.Env.PyErr_GivenExceptionMatches(m, aj, C)
	a = m.M
	fA = DE
	goto bu
dB:
	if uu&67108864 == 0 {
		goto bv
	}
	iD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 1 <= iD {
		goto iG
	}
	iJ = 0
dE:
	fA = iJ
	goto bu
x:
	uA = dT
	goto iE
iC:
	iC = aj
iH:
	if iC == 0 {
		goto iI
	}
	uz = *(*int32)(unsafe.Add(a, uint32(iC)+128))
	if uz != C {
		iC = uz
		goto iH
	}
	dT = uv
	goto x
iD:
	iA = iz + 16
	iB = uw + -1
iJ:
	ux = *(*int32)(unsafe.Add(a, uint32(iA)))
	uy = base.B2i32(ux == C)
	if ux == C {
		dT = uy
		goto x
	}
	if iB != 0 {
		iA = iA + 4
		iB = iB + -1
		goto iJ
	}
	dT = uy
	goto x
iI:
	Dx = m.G18
	dT = base.B2i32(C == Dx)
	goto x
iG:
	iE = C + 16
	uB = iD
iK:
	Dy = *(*int32)(unsafe.Add(a, uint32(iE)))
	if aj == Dy {
		goto iL
	}
	uC = uB + -1
	if uC != 0 {
		iE = iE + 4
		uB = uC
		goto iK
	}
	iF = 0
iM:
	cS = *(*int32)(unsafe.Add(a, uint32(C+16+iF<<2)))
	Dz = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+84))
	if -1 < DA {
		goto y
	}
	DB = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+87)))
	if DB&64 == 0 {
		goto y
	}
	fz = 1
	if aj == cS {
		dU = fz
		goto z
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aj)+172))
	if iG == 0 {
		goto iN
	}
	uD = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	if uD < 1 {
		goto y
	}
	iH = iG + 16
	uE = uD
iO:
	DC = *(*int32)(unsafe.Add(a, uint32(iH)))
	if DC == cS {
		dU = fz
		goto z
	}
	uF = uE + -1
	if uF == 0 {
		goto y
	}
	iH = iH + 4
	uE = uF
	goto iO
iL:
	iJ = 1
	goto dE
z:
	iJ = dU
	goto dE
iP:
	dU = 0
	goto z
y:
	uH = iF + 1
	if uH != iD {
		iF = uH
		goto iM
	}
	goto iP
iN:
	iI = aj
iQ:
	if iI == 0 {
		goto iR
	}
	uG = *(*int32)(unsafe.Add(a, uint32(iI)+128))
	if uG != cS {
		iI = uG
		goto iQ
	}
	dU = fz
	goto z
iR:
	DD = m.G18
	if cS == DD {
		dU = fz
		goto z
	}
	goto y
iF:
	fD = m.G1
	Fn9467(m, fD+59347, iw, fD+2593)
	a = m.M
	Fn9468(m, A, b+460, b+488, b+492)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[66])))
	iK = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[73])))
	DI = *(*int32)(unsafe.Add(a, uint32(iK)+12))
	dV = m.Env.X_PyDict_GetItem_KnownHash(m, DH, iK, DI)
	a = m.M
	if dV == 0 {
		goto iS
	}
	uR = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < uR {
		ak = dV
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = uR + 1
	ak = dV
dF:
	if bL != 0 {
		goto iT
	}
	uU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = uU + 56539
	DM = m.G42
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	DO = m.Env.PyErr_Format(m, DN, uU+6390, b+32)
	a = m.M
	d1 = bN
	d2 = 603
	d3 = ak
	goto ah
dG:
	dZ = bN
	d0 = 602
	goto w
iS:
	uS = m.Env.PyErr_Occurred(m)
	a = m.M
	if uS == 0 {
		goto iU
	}
	DJ = m.G15
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)))
	DL = m.Env.PyErr_GivenExceptionMatches(m, uS, DK)
	a = m.M
	if DL == 0 {
		goto dG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iU:
	uT = Fn9486(m, iK)
	a = m.M
	if uT == 0 {
		goto dG
	}
	ak = uT
	goto dF
iT:
	uV = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = DP
	DQ = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = DQ
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bL
	iL = 602
	DR = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	uW = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	dW = Fn9703(m, b+464, 3, DR+38, uW<<25>>31+int32(uint32(uW)>>2)&7)
	a = m.M
	if dW == 0 {
		d1 = bN
		d2 = iL
		d3 = ak
		goto ah
	}
	DS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	DT = m.G28
	if DS == DT {
		goto iV
	}
	cT = 0
	dX = ak
	u1 = i3
	u2 = -2147483647
iW:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cT
	DU = Fn9476(m, dX, u1, u2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = DU
	if cT == 0 {
		goto bz
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < u3 {
		goto bz
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = u4
	if u4 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bz:
	u5 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < u5 {
		goto dH
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = u6
	if u6 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
dH:
	u7 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < u7 {
		goto dI
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = u8
	if u8 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
dI:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if dY != 0 {
		goto iX
	}
	dZ = 0
	d0 = iL
	goto w
iV:
	iM = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	uX = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < uX {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = uX + 1
iY:
	uY = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < uY {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(iM))) = uY + 1
iZ:
	uZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < uZ {
		goto dJ
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = u0
	if u0 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
dJ:
	cT = iN
	dX = iM
	u1 = b + 428
	u2 = 2
	goto iW
iX:
	iO = 0
	DV = m.G5
	Fn9517(m, dY, iO, iO, DV)
	a = m.M
	u9 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < u9 {
		goto dK
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = va
	if va != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	dZ = iO
	d0 = iL
	goto w
dU:
	vp = 89434
	goto dV
}
