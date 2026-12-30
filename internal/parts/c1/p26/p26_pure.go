//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p25"
	"unsafe"
)

func Fn1123(m *base.Module, l0 int32) int32 {
	a := m.M
	var sF, b, gQ, gR, gS, sG, eO, sH, ca, gT, gU, sI, sJ, sK, gV, eP int32
	var aZ, sL, sM, dt, du, gW, gX, gY, gZ, cb, by, g0, g1, g2, c, g3 int32
	var g4, g5, g6, g7, eQ, bd, I, eR, e, F, t, sN, sO, sP, sQ, g8 int32
	var g9, ha, a0, sR, eS, be, sS, hb, eT, hc, eU, hd, sT, bf, J, N int32
	var he, hf, sU, eV, sV, cc, hg, hh, sW, sX, sY, hi, eW, dv, hj, hk int32
	var sZ, eX, a1, s0, s1, dw, dx, hl, hm, hn, ho, cd, hp, bz, hq, u int32
	var hr, hs, ht, hu, ce, dy, hv, s2, s3, hw, hx, dz, hy, s4, hz, eY int32
	var hA, hB, cf, s5, s6, s7, s8, eZ, hC, hD, s9, ta, tb, cg, hE, e0 int32
	var hF, e1, hG, hH, O, hI, hJ, e2, tc, e3, bA, hK, hL, hM, hN, hO int32
	var td, hP, hQ, te, tf, tg, th, ti, hR, hS, K, hT, hU, ch, hV, hW int32
	var tj, tk, hX, dA, hY, tl, hZ, tm, tn, to, e4, dB, h0, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, ci, h, ak, a2, g, dC, h9, ia, dD, ib, ic int32
	var dE, id, ie, ig, ih, a3, e5, ii, bB, ij, bC, ik, aB, k, il, tp int32
	var e6, tq, cj, im, in, tr, ts, tt, io, aC, tu, ip, tv, iq, tw, tx int32
	var p, ir, is, ty, tz, tA, tB, it, tC, iu, e7, iv, e8, e9, iw, ix int32
	var fa, iy, tD, ck, iz, fb, fc, iA, tE, iB, fd, bD, tF, tG, tH, dF int32
	var fe, iC, ff, iD, tI, iE, fg, iF, tJ, iG, cl, fh, tK, dG, iH, iI int32
	var tL, tM, dH, iJ, iK, iL, iM, iN, iO, cm, iP, tN, iQ, tO, iR, iS int32
	var tP, bE, dI, a4, iT, tQ, fi, tR, cn, iU, iV, tS, tT, tU, tV, tW int32
	var iW, bg, iX, iY, tX, iZ, i0, i1, i2, i3, i4, tY, fj, tZ, co, i5 int32
	var i6, t0, t1, t2, t3, t4, i7, aD, t5, t6, fk, fl, i8, i9, ja, jb int32
	var jc, cp, bF, jd, i, je, jf, jg, jh, t7, bh, a5, ji, t8, t9, jj int32
	var jk, dJ, jl, ua, jm, fm, jn, jo, cq, ub, uc, ud, ue, uf, fn, ug int32
	var jp, jq, uh, ui, uj, uk, dK, jr, fo, js, fp, jt, ju, cr, cs, jv int32
	var jw, ul, P, ct, cu, cv, cw, fq, jx, jy, um, fr, a6, cx, jz, un int32
	var uo, up, jA, jB, jC, jD, jE, l, f, uq, jF, ur, jG, us, jH, jI int32
	var ut, uu, uv, uw, jJ, jK, ux, bi, jL, q, jM, uy, jN, uz, uA, uB int32
	var uC, cy, fs, jO, jP, uD, jQ, uE, uF, uG, uH, uI, jR, uJ, jS, uK int32
	var cz, jT, uL, jU, uM, dL, jV, jW, uN, jX, uO, jY, uP, uQ, v, uR int32
	var cA, jZ, uS, ft, uT, cB, j0, j1, uU, uV, uW, uX, uY, j2, aE, uZ int32
	var j3, u0, j4, u1, u2, aF, u3, j5, j6, u4, u5, fu, fv, j7, j8, j9 int32
	var ka, cC, bG, kb, kc, u6, u7, al, kd, ke, kf, kg, u8, u9, va, kh int32
	var dM, ki, vb, kj, vc, vd, ve, vf, kk, dN, vg, kl, km, kn, ko, kp int32
	var kq, kr, ks, vh, kt, ku, kv, vi, fw, vj, cD, kw, kx, vk, vl, vm int32
	var vn, vo, ky, aG, vp, vq, fx, fy, kz, kA, kB, kC, cE, bH, kD, kE int32
	var vr, vs, j, kF, kG, kH, kI, vt, bI, bJ, kJ, vu, vv, kK, kL, dO int32
	var kM, vw, kN, fz, kO, kP, cF, vx, vy, vz, vA, vB, fA, vC, kQ, kR int32
	var vD, vE, vF, vG, dP, kS, fB, kT, kU, fC, kV, cG, cH, kW, kX, vH int32
	var Q, kY, kZ, vI, fD, bK, cI, k0, vJ, vK, vL, k1, k2, k3, k4, k5 int32
	var am, L, k6, k7, k8, k9, la, vM, fE, vN, cJ, lb, lc, vO, vP, vQ int32
	var vR, vS, ld, an, vT, fF, bL, fG, le, vU, vV, vW, fH, fI, lf, lg int32
	var lh, li, cK, bM, lj, lk, ao, ll, lm, ln, lo, lp, lq, vX, dQ, vY int32
	var vZ, lr, dR, ls, v0, lt, v1, v2, v3, v4, lu, dS, v5, lv, lw, lx int32
	var ly, lz, lA, v6, lB, v7, lC, v8, v9, w, wa, cL, lD, wb, fJ, wc int32
	var cM, lE, lF, wd, we, wf, wg, wh, lG, aH, wi, lH, wj, lI, wk, wl int32
	var aI, wm, lJ, lK, wn, wo, fK, fL, lL, lM, lN, lO, bN, cN, lP, lQ int32
	var wp, wq, ap, lR, lS, lT, lU, wr, lV, ws, wt, lW, dT, lX, wu, lY int32
	var wv, ww, wx, wy, lZ, dU, wz, l1, l2, l3, l4, l5, l6, l7, l8, wA int32
	var l9, ma, mb, dV, dW, dX, dY, dZ, mc, md, me, mf, mg, mh, mi, mj int32
	var mk, ml, mm, mn, mo, mp, mq, mr, ms, wB, wC, mt, mu, wD, wE, wF int32
	var wG, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, cO, mI int32
	var r, mJ, wH, mK, wI, wJ, wK, wL, cP, fM, mL, mM, wM, mN, wN, wO int32
	var wP, wQ, wR, mO, wS, mP, wT, cQ, mQ, wU, mR, fN, d0, mS, mT, wV int32
	var wW, mU, d1, mV, wX, mW, wY, wZ, w0, fO, d2, mX, mY, w1, mZ, w2 int32
	var m0, w3, w4, H, fP, m1, w5, fQ, w6, cR, m2, m3, w7, w8, w9, m4 int32
	var aJ, xa, m5, xb, m6, xc, xd, aK, m7, m8, xe, xf, fR, fS, m9, na int32
	var nb, nc, cS, bO, nd, ne, xg, xh, aq, nf, ng, nh, ni, nj, xi, xj int32
	var nk, d3, nl, xk, nm, xl, xm, xn, nn, d4, no, np, nq, nr, ns, nt int32
	var nu, nv, nw, xo, fT, xp, cT, nx, ny, xq, xr, xs, nz, aL, xt, xu int32
	var fU, fV, nA, nB, nC, nD, bP, cU, nE, nF, xv, xw, x, nG, nH, nI int32
	var nJ, bj, cV, nK, xx, xy, nL, nM, d5, nN, xz, nO, fW, nP, nQ, cW int32
	var xA, xB, xC, xD, fX, nR, nS, xE, xF, xG, d6, nT, fY, nU, fZ, nV int32
	var nW, cX, cY, nX, nY, R, f0, f1, nZ, n0, xH, f2, a7, cZ, n1, xI int32
	var xJ, n2, n3, n4, n5, n6, ar, G, n7, n8, n9, oa, xK, f3, a8, ob int32
	var xL, oc, od, oe, xM, xN, xO, xP, xQ, of, xR, xS, xT, og, oh, oi int32
	var xU, f4, xV, c0, oj, ok, xW, xX, xY, ol, as, d7, bQ, om, xZ, x0 int32
	var x1, f5, f6, on, oo, op, oq, c1, bR, or, os, Z, ot, ou, ov, ow int32
	var ox, oy, c2, x2, x3, oz, d8, oA, x4, oB, x5, x6, x7, f7, d9, oC int32
	var oD, oE, oF, x8, oG, x9, oH, ya, yb, aa, bS, oI, yc, f8, yd, c3 int32
	var oJ, oK, ye, yf, yg, oL, aM, yh, oM, yi, oN, yj, yk, aN, oO, oP int32
	var oQ, yl, ym, f9, ga, oR, oS, oT, oU, bT, oV, c4, oW, yn, yo, bU int32
	var oX, oY, oZ, o0, o1, gb, gc, gd, yp, o2, o3, o4, o5, ea, eb, ec int32
	var ed, S, T, U, ee, o6, o7, o8, ef, o9, pa, pb, eg, pc, pd, pe int32
	var eh, pf, pg, ph, pi, pj, pk, pl, ge, gf, gg, ei, ej, ek, el, pm int32
	var pn, em, en, eo, gh, po, pp, pq, gi, yq, pr, ps, yr, ys, yt, gj int32
	var gk, pt, pu, c5, c6, ep, eq, er, pv, pw, px, py, pz, pA, c7, c8 int32
	var c9, da, db, dc, pB, pC, pD, yu, gl, yv, gm, pE, pF, yw, yx, yy int32
	var gn, yz, pG, bV, bW, bX, bY, gp, bk, bl, bm, pH, bZ, b0, b1, b2 int32
	var b3, pI, aO, aP, aQ, aR, aS, aT, aU, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, pJ, es, pK, pL, pM, pN, pO, pP, pQ, pR, pS, n, d, V int32
	var yA, yB, yC, yD, pT, pU, pV, et, s, pW, pX, yE, pY, yF, yG, yH int32
	var yI, dd, gq, pZ, p0, yJ, p1, yK, yL, yM, yN, yO, p2, yP, p3, yQ int32
	var de, p4, yR, p5, df, p6, p7, p8, p9, qa, yS, gr, yT, dg, qb, qc int32
	var yU, yV, yW, qd, gs, a9, yX, yY, eu, ev, qe, qf, qg, qh, b4, dh int32
	var qi, qj, yZ, y0, y, qk, ql, qm, qn, bn, ba, qo, y1, y2, qp, qq int32
	var ew, qr, y3, qs, gt, qt, qu, di, y4, y5, y6, y7, gu, qv, qw, y8 int32
	var y9, za, dj, qx, gv, qy, gw, qz, qA, W, qB, qC, gx, zb, gy, b5 int32
	var qD, qE, qF, qG, qH, zc, qI, qJ, zd, ze, zf, qK, zg, zh, gz, qL int32
	var qM, z, qN, qO, at, qP, qQ, qR, qS, zi, gA, zj, dk, qT, qU, zk int32
	var zl, zm, qV, gB, qW, bo, ex, b6, qX, zn, zo, zp, zq, zr, b7, b8 int32
	var qY, qZ, gC, gD, q0, q1, bb, bp, ey, ez, au, q2, q3, q4, q5, q6 int32
	var q7, b9, zs, zt, q8, eA, q9, zu, ra, zv, zw, zx, gE, eB, rb, rc int32
	var rd, re, zy, rf, zz, rg, zA, zB, gF, bq, rh, zC, gG, zD, dl, ri int32
	var rj, zE, zF, zG, rk, gH, br, zH, rl, zI, rm, zJ, zK, aV, rn, ro int32
	var rp, zL, zM, dm, dn, rq, rr, gI, gJ, rs, rt, bc, bs, eC, eD, zN int32
	var zO, zP, ru, rv, rw, rx, aW, av, zQ, zR, ry, eE, rz, zS, rA, zT int32
	var zU, zV, gK, eF, rB, rC, rD, rE, rF, rG, eG, eH, X, Y, eI, rH int32
	var rI, rJ, rK, rL, rM, o, aX, zW, zX, zY, zZ, rN, rO, rP, rQ, z0 int32
	var gL, z1, do, rR, rS, z2, z3, z4, rT, gM, aY, z5, z6, rU, eJ, rV int32
	var z7, rW, z8, z9, Aa, gN, eK, rX, rY, rZ, r0, r1, r2, r3, r4, Ab int32
	var Ac, Ad, Ae, Af, r5, Ag, Ah, gO, r6, r7, r8, A, B, C, D, E int32
	var r9, sa, sb, sc, sd, se, gP, bt, aw, ax, bu, bv, bw, ay, az, aA int32
	var bx, eL, sf, sg, eM, sh, si, eN, sj, sk, sl, sm, sn, so, sp, sq int32
	var sr, ss, st, su, sv, dp, sw, dq, dr, ds, sx, sy, sz, sA, sB, sC int32
	var sD, sE int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s8, tb, tg, tM, ue, uj, vA, vF, wF, xD, xG, xQ, yt, yy, y7, za
	_, _ = zf, Af
	sF = m.G0
	b = sF - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gQ {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gQ + 1
dt:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gR
	gS = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[0])))
	eO = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[1])))
	sH = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, sG, eO, sH)
	a = m.M
	if ca == gR {
		goto du
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gT {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gT + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ca
	aZ = ca
dw:
	sL = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	sM = m.G32
	if sL == sM {
		goto dx
	}
	cb = aZ
	by = 0
	g0 = -2147483648
	g1 = b + 268
dy:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = by
	c = Fn772(m, cb, g1, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c
	if by == g2 {
		goto P
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g3 {
		goto P
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = g4
	if g4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
P:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < g6 {
		goto aY
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = g7
	if g7 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	if c != 0 {
		goto dz
	}
	eQ = g5
aZ:
	bd = 0
	bt = l0
	aw = bd
	ax = eQ
	bu = bd
	bv = bd
	bw = 2044
	ay = bd
	az = bd
	aA = bd
	bx = bd
h:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if eL == 0 {
		goto Q
	}
	sf = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < sf {
		goto Q
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = sg
	if sg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
Q:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if eM == 0 {
		goto R
	}
	sh = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < sh {
		goto R
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = si
	if si != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
R:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if eN == 0 {
		goto S
	}
	sj = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < sj {
		goto S
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = sk
	if sk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
S:
	if aw == 0 {
		goto T
	}
	sl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < sl {
		goto T
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = sm
	if sm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	if aA == 0 {
		goto U
	}
	sn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < sn {
		goto U
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = so
	if so != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	if az == 0 {
		goto V
	}
	sp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < sp {
		goto V
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = sq
	if sq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
V:
	if ay == 0 {
		goto W
	}
	sr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < sr {
		goto W
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ss
	if ss != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
W:
	if ax == 0 {
		goto X
	}
	st = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < st {
		goto X
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = su
	if su != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
X:
	sv = m.G1
	Fn780(m, sv+7914, bw, sv+2244)
	a = m.M
	dp = bt
	sw = 0
	dq = bu
	dr = bv
	ds = bx
dA:
	if dq == 0 {
		goto Y
	}
	sx = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < sx {
		goto Y
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = sy
	if sy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
Y:
	if dr == 0 {
		goto Z
	}
	sz = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < sz {
		goto Z
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = sA
	if sA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
Z:
	if ds == 0 {
		goto aa
	}
	sB = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < sB {
		goto aa
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = sC
	if sC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aa:
	if dp == 0 {
		goto ab
	}
	sD = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < sD {
		goto ab
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = sE
	if sE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ab:
	m.G0 = b + 288
	return sw
dz:
	I = b + 268
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eR
	e = l0
	F = eR
	t = eR
a0:
	sN = m.G26
	if e == sN {
		goto a1
	}
	sO = m.G14
	if e == sO {
		goto a1
	}
	sP = m.G5
	if e != sP {
		goto dB
	}
a1:
	sQ = m.G26
	ha = base.B2i32(e == sQ)
dC:
	if ha == 0 {
		goto dD
	}
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	sR = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	eS = sR
dE:
	be = *(*int32)(unsafe.Add(a, uint32(eS)))
	if be == 0 {
		goto dF
	}
	sS = m.G5
	if be != sS {
		goto dG
	}
dF:
	hb = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if hb != 0 {
		eS = hb
		goto dE
	}
	eT = 0
	bf = eT
	J = eT
	N = eT
dH:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = he
	hf = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[0])))
	eV = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[2])))
	sV = *(*int32)(unsafe.Add(a, uint32(eV)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, sU, eV, sV)
	a = m.M
	if cc == he {
		goto dI
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hg {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hg + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cc
	a1 = cc
dK:
	s0 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	s1 = m.G32
	if s0 == s1 {
		goto dL
	}
	cd = a1
	hp = -2147483647
	bz = 0
	hq = I
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bz
	u = Fn772(m, cd, hq, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = u
	if bz == 0 {
		goto ac
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hr {
		goto ac
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hs
	if hs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ht {
		goto a2
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hu
	if hu != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
a2:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ce
	dy = 2047
	if u == ce {
		ci = ce
		goto l
	}
	hv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	s2 = m.G13
	if hv == s2 {
		goto dN
	}
	s3 = m.G11
	if hv != s3 {
		goto dO
	}
	hw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hw != 2 {
		cf = hw
		goto a3
	}
	hx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hy {
		hz = hx
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hy + 1
	s4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hz = s4
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dz
	eY = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < hA {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = hA + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eY
	e1 = dz
a4:
	hG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hG {
		goto a5
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hH
	if hH != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	K = e1
ad:
	if F == 0 {
		goto ae
	}
	hT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hT {
		goto ae
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hU
	if hU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(b)+276))
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hV {
		goto a6
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hW
	if hW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	tj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tk = m.G11
	if tj != tk {
		goto dR
	}
	hX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hX <= dA {
		goto a7
	}
	if dA <= hX>>1 {
		goto a7
	}
	hY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hY {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = hY + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dA + 1
	tl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tl+dA<<2))) = K
s:
	if J == 0 {
		goto af
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h2 {
		goto af
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h3
	if h3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	if bf == 0 {
		goto ag
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < h4 {
		goto ag
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = h5
	if h5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ag:
	if N == 0 {
		n = ch
		d = t
		V = K
		goto i
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < h6 {
		n = ch
		d = t
		V = K
		goto i
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = h7
	if h7 != 0 {
		n = ch
		d = t
		V = K
		goto i
	}
	pQ = ch
	pR = t
	pS = K
dT:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	n = pQ
	d = pR
	V = pS
i:
	yA = m.G26
	if n == yA {
		goto a8
	}
	yB = m.G14
	if n == yB {
		goto a8
	}
	yC = m.G5
	if n != yC {
		goto dU
	}
a8:
	yD = m.G26
	pV = base.B2i32(n == yD)
dV:
	if pV == 0 {
		goto a9
	}
	et = 0
	s = Fn948(m, n, et, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = s
	pW = 2074
	if s == et {
		X = et
		Y = pW
		goto b
	}
	pX = 0
	yE = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[3])))
	if s == pY {
		df = pX
		goto t
	}
	yF = m.G5
	if s != yF {
		goto dW
	}
	df = 1
t:
	p6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < p6 {
		goto ba
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = p7
	if p7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ba:
	p8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = p8
	if df == p8 {
		goto a9
	}
	p9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p9
	qa = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[0])))
	gr = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[4])))
	yT = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	dg = m.Env.X_PyDict_GetItem_KnownHash(m, yS, gr, yT)
	a = m.M
	if dg == p9 {
		goto dX
	}
	qb = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < qb {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = qb + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dg
	a9 = dg
dZ:
	yX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	yY = m.G32
	if yX == yY {
		goto d0
	}
	b4 = 0
	dh = a9
	qi = -2147483646
	qj = I
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b4
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = y0
	y = Fn772(m, dh, qj, qi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = y
	if b4 == 0 {
		goto ah
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < qk {
		goto ah
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ql
	if ql != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	qm = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < qm {
		goto bb
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = qn
	if qn != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bb:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bn
	ba = 2077
	if y == bn {
		X = bn
		Y = ba
		goto b
	}
	qo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	y1 = m.G13
	if qo == y1 {
		goto d2
	}
	y2 = m.G11
	if qo != y2 {
		goto d3
	}
	qp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if qp != 2 {
		di = qp
		goto bc
	}
	qq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(qq)))
	qr = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < qr {
		qs = qq
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = qr + 1
	y3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	qs = y3
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ew
	gt = *(*int32)(unsafe.Add(a, uint32(qs)+4))
	qt = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < qt {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = qt + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gt
	gw = ew
bd:
	qz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qz {
		goto be
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qA
	if qA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	z = gw
ai:
	if V == 0 {
		goto aj
	}
	qN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < qN {
		goto aj
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = qO
	if qO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+276))
	qP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qP {
		goto bf
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qQ
	if qQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bf:
	qR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = qR
	qS = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[0])))
	gA = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[5])))
	zj = *(*int32)(unsafe.Add(a, uint32(gA)+12))
	dk = m.Env.X_PyDict_GetItem_KnownHash(m, zi, gA, zj)
	a = m.M
	if dk == qR {
		goto d6
	}
	qT = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < qT {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = qT + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dk
	bo = dk
d8:
	ex = 2078
	b6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b6 == 0 {
		A = at
		B = bn
		C = z
		D = ex
		E = d
		goto a
	}
	qX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qX {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = qX + 1
d9:
	zn = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	*(*int32)(unsafe.Add(a, uint32(zn))) = z
	zo = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	zp = m.G32
	if zo == zp {
		goto ea
	}
	zq = *(*int32)(unsafe.Add(a, uint32(b)+280))
	zr = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bb = zr
	bp = zq
	ey = I
	ez = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bb
	au = Fn772(m, bp, ey, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = au
	if bb == 0 {
		goto al
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < q2 {
		goto al
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = q3
	if q3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	q4 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < q4 {
		goto bg
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = q5
	if q5 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bg:
	q6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < q6 {
		goto bh
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = q7
	if q7 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bh:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b9
	if au == b9 {
		A = at
		B = b9
		C = z
		D = ex
		E = d
		goto a
	}
	zs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zt = m.G11
	if zs != zt {
		goto eb
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q8 <= eA {
		goto bi
	}
	if eA <= q8>>1 {
		goto bi
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < q9 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = q9 + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eA + 1
	zu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(zu+eA<<2))) = au
u:
	rd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < rd {
		goto bj
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = re
	if re != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bj:
	zy = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[6])))
	zz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rg = *(*int32)(unsafe.Add(a, uint32(zz)+72))
	if rg == 0 {
		goto ed
	}
	zA = m.T0[rg].(func(*base.Module, int32, int32) int32)(m, c, rf)
	a = m.M
	gF = zA
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gF
	bq = 2079
	if gF == 0 {
		A = at
		B = b9
		C = z
		D = bq
		E = d
		goto a
	}
	rh = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[0])))
	gG = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[7])))
	zD = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	dl = m.Env.X_PyDict_GetItem_KnownHash(m, zC, gG, zD)
	a = m.M
	if dl == 0 {
		goto ef
	}
	ri = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ri {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = ri + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dl
	br = dl
eh:
	zH = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[8])))
	zI = *(*int32)(unsafe.Add(a, uint32(br)+4))
	rm = *(*int32)(unsafe.Add(a, uint32(zI)+72))
	if rm == 0 {
		goto ei
	}
	zJ = m.T0[rm].(func(*base.Module, int32, int32) int32)(m, br, rl)
	a = m.M
	aV = zJ
ej:
	if aV == 0 {
		A = at
		B = b9
		C = z
		D = bq
		E = d
		goto a
	}
	rn = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < rn {
		goto bk
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ro
	if ro != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bk:
	rp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rp
	zL = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	zM = m.G32
	if zL == zM {
		goto ek
	}
	bc = rp
	bs = aV
	eC = -2147483647
	eD = I
am:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bc
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = zO
	zP = Fn772(m, bs, eD, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = zP
	if bc == 0 {
		goto an
	}
	ru = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ru {
		goto an
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = rv
	if rv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
an:
	rw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < rw {
		goto bl
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = rx
	if rx != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bl:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aW != 0 {
		goto el
	}
	A = at
	B = 0
	C = z
	D = bq
	E = d
a:
	r9 = A
	sa = B
	sb = C
	sc = D
	sd = 0
	se = E
em:
	gP = 0
	bt = r9
	aw = gP
	ax = sa
	bu = c
	bv = sb
	bw = sc
	ay = sd
	az = gP
	aA = gP
	bx = se
	goto h
du:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto bm
	}
	sI = m.G20
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_GivenExceptionMatches(m, gU, sJ)
	a = m.M
	if sK != 0 {
		goto en
	}
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gV
	eQ = gV
	goto aZ
bm:
	eP = Fn783(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eP
	if eP != 0 {
		aZ = eP
		goto dw
	}
	eQ = 0
	goto aZ
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dx:
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gW {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = gW + 1
eo:
	gX = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < gX {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = gX + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = du
	gY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gY {
		goto bn
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gZ
	if gZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bn:
	cb = du
	by = dt
	g0 = 1
	g1 = b + 264
	goto dy
eq:
	A = o
	B = r8
	C = aX
	D = 2082
	E = d
	goto a
dB:
	g8 = 0
	g9 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if g8 <= g9 {
		ha = g9
		goto dC
	}
	A = e
	B = g8
	C = F
	D = 2045
	E = t
	goto a
e:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dC == 0 {
		goto ao
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < h9 {
		goto ao
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = ia
	if ia != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
ao:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dD == 0 {
		goto ap
	}
	ib = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < ib {
		goto ap
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = ic
	if ic != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dE == 0 {
		goto aq
	}
	id = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < id {
		goto aq
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = ie
	if ie != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aq:
	if ak == 0 {
		goto ar
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ig {
		goto ar
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ih
	if ih != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+88)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a3
	if a3 != 0 {
		goto er
	}
	ii = 0
	aB = ii
	k = ii
as:
	il = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[0])))
	e6 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[7])))
	tq = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, tp, e6, tq)
	a = m.M
	if cj == 0 {
		goto es
	}
	im = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < im {
		aC = cj
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = im + 1
	aC = cj
bo:
	tu = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[10])))
	tv = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(tv)+72))
	if iq == 0 {
		goto et
	}
	tw = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, aC, ip)
	a = m.M
	p = tw
eu:
	if p != 0 {
		goto ev
	}
	ct = aC
	cu = 0
	cv = 2049
	cw = t
v:
	fq = 0
	aO = ct
	aP = cu
	aQ = cv
	aR = fq
	aS = fq
	aT = fq
	aU = cw
d:
	ab = h
	ac = aO
	ad = aP
	ae = g
	af = aQ
	ag = aR
	ah = aS
	ai = aT
	aj = aU
f:
	pJ = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	es = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = bf
	if es == 0 {
		goto at
	}
	pK = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < pK {
		goto at
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = pL
	if pL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
at:
	if J == 0 {
		goto au
	}
	pM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pM {
		goto au
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pN
	if pN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	if N == 0 {
		bt = ab
		aw = ac
		ax = ad
		bu = c
		bv = ae
		bw = af
		ay = ag
		az = ah
		aA = ai
		bx = aj
		goto h
	}
	pO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pO {
		bt = ab
		aw = ac
		ax = ad
		bu = c
		bv = ae
		bw = af
		ay = ag
		az = ah
		aA = ai
		bx = aj
		goto h
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pP
	if pP != 0 {
		bt = ab
		aw = ac
		ax = ad
		bu = c
		bv = ae
		bw = af
		ay = ag
		az = ah
		aA = ai
		bx = aj
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	bt = ab
	aw = ac
	ax = ad
	bu = c
	bv = ae
	bw = af
	ay = ag
	az = ah
	aA = ai
	bx = aj
	goto h
dD:
	dv = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dv
	if dv != 0 {
		goto ew
	}
	A = e
	B = 0
	C = F
	D = 2084
	E = t
	goto a
dG:
	hc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hc {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hc + 1
ex:
	eU = *(*int32)(unsafe.Add(a, uint32(be)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < hd {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = hd + 1
ey:
	sT = m.Env.PyException_GetTraceback(m, be)
	a = m.M
	bf = be
	J = eU
	N = sT
	goto dH
dI:
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh == 0 {
		goto bp
	}
	sW = m.G20
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_GivenExceptionMatches(m, hh, sX)
	a = m.M
	if sY != 0 {
		goto ez
	}
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hi
	h = e
	ak = hi
	a2 = 2047
	g = F
	goto e
bp:
	eW = Fn783(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eW
	if eW != 0 {
		a1 = eW
		goto dK
	}
	h = e
	ak = 0
	a2 = 2047
	g = F
	goto e
ez:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
ew:
	hj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hj {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hj + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(dv)+16)) = c
	hk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hk {
		eX = dv
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hk + 1
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eX = sZ
eB:
	*(*int32)(unsafe.Add(a, uint32(eX)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	dp = e
	sw = eX
	dq = c
	dr = F
	ds = t
	goto dA
dL:
	dw = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hl {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hl + 1
eC:
	hm = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hm {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hm + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dx
	hn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hn {
		goto bq
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ho
	if ho != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bq:
	cd = dx
	hp = 2
	bz = dw
	hq = b + 264
	goto dM
l:
	h = e
	ak = ci
	a2 = dy
	g = F
	goto e
dO:
	O = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if O == 0 {
		ci = ce
		goto l
	}
	hI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hI {
		goto br
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hJ
	if hJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
br:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e2
	tc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(tc)+112))
	bA = m.T0[e3].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bA
	if bA == e2 {
		hL = e2
		goto eE
	}
	hK = m.T0[e3].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hK
	if hK != 0 {
		goto eF
	}
	hL = 1
eE:
	hM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hM {
		goto bs
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hN
	if hN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bs:
	hO = 0
	td = Fn1035(m)
	a = m.M
	if td != 0 {
		ci = hO
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hL
	hP = m.G1
	if bA != 0 {
		goto eG
	}
	hQ = 29040
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hP + hQ
	te = m.G34
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = m.Env.PyErr_Format(m, tf, hP+55209, b+256)
	a = m.M
	h = e
	ak = hO
	a2 = dy
	g = F
	goto e
eI:
	cg = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cg
	hE = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hE {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hE + 1
eJ:
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e0
	hF = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < hF {
		e1 = cg
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = hF + 1
	e1 = cg
	goto a4
a3:
	if cf < 3 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
	s5 = m.G1
	s6 = m.G34
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = m.Env.PyErr_Format(m, s7, s5+106128, b+224)
	a = m.M
	h = e
	ak = ce
	a2 = dy
	g = F
	goto e
dN:
	hB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hB == 2 {
		goto eI
	}
	cf = hB
	goto a3
eK:
	eZ = 0
	if cf < eZ {
		ci = eZ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cf
	hC = m.G1
	if cf == 1 {
		goto eL
	}
	hD = 29040
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hC + hD
	s9 = m.G34
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.Env.PyErr_Format(m, ta, hC+55209, b+240)
	a = m.M
	ci = eZ
	goto l
eL:
	hD = 106664
	goto eM
eF:
	th = m.T0[e3].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	ti = Fn1038(m, th, 2)
	a = m.M
	if 0 <= ti {
		goto eN
	}
	h = e
	ak = O
	a2 = dy
	g = F
	goto e
eG:
	hQ = 106664
	goto eH
eN:
	hR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hR {
		K = bA
		goto ad
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hS
	if hS != 0 {
		K = bA
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	K = bA
	goto ad
bt:
	h = ch
	ak = h8
	a2 = 2048
	g = K
	goto e
dR:
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	e4 = 0
	dB = m.Env.PyObject_VectorcallMethod(m, to, b+264, int32(-2147483646), e4)
	a = m.M
	if dB == e4 {
		h8 = e4
		goto bt
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < h0 {
		goto s
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = h1
	if h1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	goto s
a7:
	hZ = 0
	tm = m.Env.PyList_Append(m, c, K)
	a = m.M
	if hZ <= tm {
		goto s
	}
	h8 = hZ
	goto bt
er:
	bB = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bB
	ij = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ij {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ij + 1
eO:
	bC = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bC
	if bC == 0 {
		aB = 0
		k = bB
		goto as
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ik {
		aB = bC
		k = bB
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ik + 1
	aB = bC
	k = bB
	goto as
j:
	pI = 0
	aO = pI
	aP = bZ
	aQ = b0
	aR = b1
	aS = b2
	aT = pI
	aU = b3
	goto d
g:
	pH = 0
	bZ = bk
	b0 = bl
	b1 = pH
	b2 = pH
	b3 = bm
	goto j
bu:
	bk = 0
	bl = 2049
	bm = t
	goto g
es:
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in == 0 {
		goto eP
	}
	tr = m.G20
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = m.Env.PyErr_GivenExceptionMatches(m, in, ts)
	a = m.M
	if tt == 0 {
		goto bu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eP:
	io = Fn783(m, e6)
	a = m.M
	if io == 0 {
		goto bu
	}
	aC = io
	goto bo
et:
	tx = m.Env.PyObject_GetAttr(m, aC, ip)
	a = m.M
	p = tx
	goto eu
k:
	gp = 0
	aO = gp
	aP = bV
	aQ = bW
	aR = gp
	aS = gp
	aT = bX
	aU = bY
	goto d
bv:
	bk = 0
	bl = 2052
	bm = pG
	goto g
bw:
	pC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pC {
		goto bx
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pD
	if pD != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bx:
	yu = m.G5
	gl = 0
	yv = Fn1035(m)
	a = m.M
	if yv == gl {
		goto eQ
	}
	gm = 0
	aO = gm
	aP = gl
	aQ = a5
	aR = gm
	aS = a6
	aT = gm
	aU = yu
	goto d
m:
	ab = l
	ac = c7
	ad = c8
	ae = g
	af = c9
	ag = da
	ah = db
	ai = dc
	aj = f
	goto f
by:
	c7 = 0
	c8 = pw
	c9 = px
	da = py
	db = pz
	dc = pA
	goto m
w:
	pv = 0
	pw = ep
	px = eq
	py = er
	pz = pv
	pA = pv
	goto by
n:
	ep = 0
	eq = c5
	er = c6
	goto w
bz:
	c5 = 2054
	c6 = pu
	goto n
av:
	pt = 0
	c7 = H
	c8 = gj
	c9 = fP
	da = gk
	db = pt
	dc = pt
	goto m
bA:
	gj = bh
	gk = 0
	goto av
bB:
	c5 = 2058
	c6 = cO
	goto n
bC:
	pp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pp {
		goto bD
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pq
	if pq != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bD:
	gi = 0
	yq = Fn1035(m)
	a = m.M
	if yq == gi {
		goto eR
	}
	ep = a7
	eq = cV
	er = gi
	goto w
x:
	gh = 0
	ab = ar
	ac = gh
	ad = em
	ae = G
	af = en
	ag = eo
	ah = gh
	ai = gh
	aj = f
	goto f
bE:
	em = 0
	en = 2061
	eo = bj
	goto x
bF:
	em = c2
	en = pn
	eo = 0
	goto x
y:
	pm = 0
	ab = ar
	ac = pm
	ad = ei
	ae = G
	af = ej
	ag = ek
	ah = pm
	ai = el
	aj = f
	goto f
aw:
	ei = ge
	ej = gf
	ek = 0
	el = gg
	goto y
c:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ee == 0 {
		goto ax
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < o6 {
		goto ax
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = o7
	if o7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
ax:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = o8
	ef = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ef == o8 {
		goto ay
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < o9 {
		goto ay
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = pa
	if pa != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
ay:
	pb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = pb
	eg = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if eg == pb {
		goto az
	}
	pc = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < pc {
		goto az
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = pd
	if pd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
az:
	pe = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	eh = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = bf
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = pf
	if eh == pf {
		goto aA
	}
	pg = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < pg {
		goto aA
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ph
	if ph != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
aA:
	if J == 0 {
		goto aB
	}
	pi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pi {
		goto aB
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pj
	if pj != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	if N == 0 {
		n = S
		d = T
		V = U
		goto i
	}
	pk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pk {
		n = S
		d = T
		V = U
		goto i
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pl
	if pl == 0 {
		pQ = S
		pR = T
		pS = U
		goto dT
	}
	n = S
	d = T
	V = U
	goto i
z:
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	S = ea
	T = eb
	U = ec
	goto c
bG:
	if mH == 0 {
		goto eS
	}
	cO = 0
	mI = 2053
	r = Fn948(m, l, cO, cO)
	a = m.M
	if r == cO {
		c5 = mI
		c6 = cO
		goto n
	}
	mJ = 1
	wH = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[3])))
	if r == mK {
		d0 = mJ
		goto aC
	}
	wI = m.G5
	if r == wI {
		goto bH
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	wK = m.G33
	if wJ != wK {
		goto eT
	}
	wL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if wL != 1 {
		goto bH
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fM = cP & 32
	mL = int32(uint32(cP)>>2) & 7
	if mL == 1 {
		goto eU
	}
	if mL != 2 {
		goto eV
	}
	if fM == 0 {
		goto eW
	}
	if cP&64 != 0 {
		goto eX
	}
	mM = 28
eY:
	wM = int32(*(*uint16)(unsafe.Add(a, uint32(r+mM))))
	cQ = wM
A:
	if cQ == 44 {
		d0 = mJ
		goto aC
	}
bH:
	d0 = 0
aC:
	mS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < mS {
		goto bI
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = mT
	if mT != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bI:
	if d0 == 0 {
		goto eZ
	}
eS:
	wV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wW = m.G11
	if wV != wW {
		goto e0
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mU <= d1 {
		goto bJ
	}
	if d1 <= mU>>1 {
		goto bJ
	}
	mV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mV {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = mV + 1
e1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d1 + 1
	wX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(wX+d1<<2))) = f
B:
	w1 = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[6])))
	w2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(w2)+72))
	if m0 == 0 {
		goto e2
	}
	w3 = m.T0[m0].(func(*base.Module, int32, int32) int32)(m, c, mZ)
	a = m.M
	H = w3
e3:
	fP = 2055
	if H != 0 {
		goto e4
	}
	ep = bh
	eq = fP
	er = 0
	goto w
e5:
	ux = m.G5
	bi = 0
	jL = 2064
	q = Fn948(m, h, bi, bi)
	a = m.M
	if q == bi {
		mE = jL
		mF = ux
		goto bK
	}
	jM = 1
	uy = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[3])))
	if q == jN {
		dL = jM
		goto aD
	}
	uz = m.G5
	if q == uz {
		goto bL
	}
	uA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	uB = m.G33
	if uA != uB {
		goto e6
	}
	uC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uC != 1 {
		goto bL
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q)+16))
	fs = cy & 32
	jO = int32(uint32(cy)>>2) & 7
	if jO == 1 {
		goto e7
	}
	if jO != 2 {
		goto e8
	}
	if fs == 0 {
		goto e9
	}
	if cy&64 != 0 {
		goto fa
	}
	jP = 28
fb:
	uD = int32(*(*uint16)(unsafe.Add(a, uint32(q+jP))))
	cz = uD
C:
	if cz == 44 {
		dL = jM
		goto aD
	}
bL:
	dL = 0
aD:
	jV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jV {
		goto bM
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jW
	if jW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bM:
	if dL == 0 {
		goto fc
	}
	uN = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[6])))
	uO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(uO)+72))
	if jY == 0 {
		goto fd
	}
	uP = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, c, jX)
	a = m.M
	v = uP
fe:
	uR = m.G5
	cA = 2065
	if v == 0 {
		mE = cA
		mF = uR
		goto bK
	}
	jZ = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[0])))
	ft = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[7])))
	uT = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	cB = m.Env.X_PyDict_GetItem_KnownHash(m, uS, ft, uT)
	a = m.M
	if cB == 0 {
		goto ff
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j0 {
		aE = cB
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = j0 + 1
	aE = cB
bN:
	uZ = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[12])))
	u0 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(u0)+72))
	if j4 == 0 {
		goto fg
	}
	u1 = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, aE, j3)
	a = m.M
	aF = u1
fh:
	u3 = m.G5
	if aF == 0 {
		bZ = v
		b0 = cA
		b1 = bi
		b2 = aE
		b3 = u3
		goto j
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < j5 {
		goto bO
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = j6
	if j6 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bO:
	u4 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	u5 = m.G32
	if u4 == u5 {
		goto fi
	}
	cC = aF
	bG = 0
	kb = -2147483647
	kc = I
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bG
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = u7
	al = Fn772(m, cC, kc, kb)
	a = m.M
	if bG == 0 {
		goto aE
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kd {
		goto aE
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ke
	if ke != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aE:
	kf = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kf {
		goto bP
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kg
	if kg != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bP:
	u8 = m.G5
	if al == 0 {
		bk = v
		bl = cA
		bm = u8
		goto g
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	va = m.G11
	if u9 != va {
		goto fk
	}
	kh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if kh <= dM {
		goto bQ
	}
	if dM <= kh>>1 {
		goto bQ
	}
	ki = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ki {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ki + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dM + 1
	vb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(vb+dM<<2))) = al
D:
	kq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kq {
		goto bR
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kr
	if kr != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bR:
	ks = *(*int32)(unsafe.Add(a, uint32(al)))
	vh = m.G5
	if ks <= 1073741823 {
		goto fm
	}
	S = h
	T = vh
	U = g
	goto c
o:
	uq = m.G5
	jF = *(*int32)(unsafe.Add(a, uint32(uq)))
	if 1073741823 < jF {
		goto bS
	}
	ur = m.G5
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ur))) = jG
	if jG != 0 {
		goto bS
	}
	us = m.G5
	m.Env.X_Py_Dealloc(m, us)
	a = m.M
bS:
	jH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jH {
		goto bT
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jI
	if jI != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bT:
	ut = m.G26
	if l == ut {
		goto bU
	}
	uu = m.G14
	if l == uu {
		goto bU
	}
	uv = m.G5
	if l != uv {
		goto fn
	}
bU:
	uw = m.G26
	mH = base.B2i32(l == uw)
	goto bG
bV:
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
	l = jD
	f = jE
	goto o
fo:
	jx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jx {
		goto bW
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jy
	if jy != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bW:
	um = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(um)+112))
	a6 = m.T0[fr].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if a6 != 0 {
		goto fp
	}
	pB = 0
	goto bw
ev:
	ir = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ir {
		goto bX
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = is
	if is != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bX:
	if k == p {
		dG = 1
		goto aF
	}
	ty = *(*int32)(unsafe.Add(a, uint32(k)+4))
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+84))
	if -1 < tz {
		goto aG
	}
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if tA&64 == 0 {
		goto aG
	}
	tB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	it = *(*int32)(unsafe.Add(a, uint32(tB)+84))
	if -1 < it {
		goto bY
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if tC&64 == 0 {
		goto bY
	}
	iu = 1
	if k == p {
		ck = iu
		goto p
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if e7 == 0 {
		goto fq
	}
	iv = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	if 1 <= iv {
		goto fr
	}
	iz = 0
fs:
	dG = iz
aF:
	iH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iH {
		goto bZ
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iI
	if iI != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bZ:
	if a3 == 0 {
		goto b0
	}
	tL = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if tL == aB {
		goto b0
	}
	tM = m.Env.PyException_SetTraceback(m, a3, aB)
	a = m.M
b0:
	dH = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	*(*int32)(unsafe.Add(a, uint32(a0)+88)) = a3
	if dH == 0 {
		goto aH
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iJ {
		goto aH
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = iK
	if iK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
aH:
	if k == 0 {
		goto aI
	}
	iL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iL {
		goto aI
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iM
	if iM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	if aB == 0 {
		goto aJ
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iN {
		goto aJ
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iO
	if iO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aJ:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cm
	if dG == cm {
		bk = cm
		bl = a2
		bm = t
		goto g
	}
	iP = m.G1
	Fn780(m, iP+7914, a2, iP+2244)
	a = m.M
	Fn941(m, a0, b+280, b+276, b+284)
	a = m.M
	tN = m.G5
	iQ = *(*int32)(unsafe.Add(a, uint32(tN)))
	if 1073741823 < iQ {
		goto ft
	}
	tO = m.G5
	*(*int32)(unsafe.Add(a, uint32(tO))) = iQ + 1
ft:
	if t == 0 {
		goto aK
	}
	iR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iR {
		goto aK
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iS
	if iS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	tP = m.G5
	bE = 0
	dI = 2051
	a4 = Fn948(m, h, bE, bE)
	a = m.M
	if a4 == bE {
		bk = bE
		bl = dI
		bm = tP
		goto g
	}
	iT = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[0])))
	fi = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[14])))
	tR = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, tQ, fi, tR)
	a = m.M
	if cn == 0 {
		goto fu
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iU {
		bg = cn
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = iU + 1
	bg = cn
b1:
	iX = 0
	iY = m.Env.PySequence_Contains(m, bg, a4)
	a = m.M
	tX = m.G5
	if iX <= iY {
		goto fv
	}
	iZ = 0
	aO = bg
	aP = iX
	aQ = dI
	aR = iZ
	aS = iZ
	aT = a4
	aU = tX
	goto d
aG:
	tK = m.Env.PyErr_GivenExceptionMatches(m, k, p)
	a = m.M
	dG = tK
	goto aF
bY:
	if it&67108864 == 0 {
		goto aG
	}
	fb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= fb {
		goto fw
	}
	fh = 0
b2:
	dG = fh
	goto aF
p:
	iz = ck
	goto fs
fq:
	fa = k
fx:
	if fa == 0 {
		goto fy
	}
	iy = *(*int32)(unsafe.Add(a, uint32(fa)+128))
	if iy != p {
		fa = iy
		goto fx
	}
	ck = iu
	goto p
fr:
	e8 = e7 + 16
	e9 = iv + -1
fz:
	iw = *(*int32)(unsafe.Add(a, uint32(e8)))
	ix = base.B2i32(iw == p)
	if iw == p {
		ck = ix
		goto p
	}
	if e9 != 0 {
		e8 = e8 + 4
		e9 = e9 + -1
		goto fz
	}
	ck = ix
	goto p
fy:
	tD = m.G23
	ck = base.B2i32(p == tD)
	goto p
fw:
	fc = p + 16
	iA = fb
fA:
	tE = *(*int32)(unsafe.Add(a, uint32(fc)))
	if k == tE {
		goto fB
	}
	iB = iA + -1
	if iB != 0 {
		fc = fc + 4
		iA = iB
		goto fA
	}
	fd = 0
fC:
	bD = *(*int32)(unsafe.Add(a, uint32(p+16+fd<<2)))
	tF = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+84))
	if -1 < tG {
		goto q
	}
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+87)))
	if tH&64 == 0 {
		goto q
	}
	dF = 1
	if k == bD {
		cl = dF
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if fe == 0 {
		goto fD
	}
	iC = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	if iC < 1 {
		goto q
	}
	ff = fe + 16
	iD = iC
fE:
	tI = *(*int32)(unsafe.Add(a, uint32(ff)))
	if tI == bD {
		cl = dF
		goto r
	}
	iE = iD + -1
	if iE == 0 {
		goto q
	}
	ff = ff + 4
	iD = iE
	goto fE
fB:
	fh = 1
	goto b2
r:
	fh = cl
	goto b2
fF:
	cl = 0
	goto r
q:
	iG = fd + 1
	if iG != fb {
		fd = iG
		goto fC
	}
	goto fF
fD:
	fg = k
fG:
	if fg == 0 {
		goto fH
	}
	iF = *(*int32)(unsafe.Add(a, uint32(fg)+128))
	if iF != bD {
		fg = iF
		goto fG
	}
	cl = dF
	goto r
fH:
	tJ = m.G23
	if bD == tJ {
		cl = dF
		goto r
	}
	goto q
fu:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto fI
	}
	tS = m.G20
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = m.G5
	tV = m.Env.PyErr_GivenExceptionMatches(m, iV, tT)
	a = m.M
	if tV == 0 {
		bV = bE
		bW = dI
		bX = a4
		bY = tU
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fI:
	tW = m.G5
	iW = Fn783(m, fi)
	a = m.M
	if iW == 0 {
		bV = bE
		bW = dI
		bX = a4
		bY = tW
		goto k
	}
	bg = iW
	goto b1
fv:
	i0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i0 {
		goto b3
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i1
	if i1 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
b3:
	i2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < i2 {
		goto b4
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = i3
	if i3 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
b4:
	if iY != 1 {
		goto e5
	}
	i4 = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[0])))
	fj = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[15])))
	tZ = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, tY, fj, tZ)
	a = m.M
	if co == 0 {
		goto fJ
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < i5 {
		aD = co
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = i5 + 1
	aD = co
b5:
	t5 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	t6 = m.G32
	if t5 == t6 {
		goto fK
	}
	jc = -2147483647
	cp = aD
	bF = 0
	jd = I
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bF
	i = Fn772(m, cp, jd, jc)
	a = m.M
	if bF == 0 {
		goto aL
	}
	je = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < je {
		goto aL
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jf
	if jf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aL:
	jg = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jg {
		goto b6
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jh
	if jh != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
b6:
	t7 = m.G5
	bh = 0
	a5 = 2052
	if i == bh {
		bk = bh
		bl = a5
		bm = t7
		goto g
	}
	ji = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t8 = m.G13
	if ji == t8 {
		goto fM
	}
	t9 = m.G11
	if ji != t9 {
		goto fN
	}
	jj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jj != 2 {
		cq = jj
		goto b7
	}
	jk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jl {
		jm = jk
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jl + 1
	ua = *(*int32)(unsafe.Add(a, uint32(i)+12))
	jm = ua
fO:
	fm = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if jn <= 1073741823 {
		fp = fm
		jt = jn
		ju = dJ
		goto b8
	}
	cr = fm
	cs = dJ
b9:
	jv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jv {
		l = cr
		f = cs
		goto o
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jw
	if jw == 0 {
		jC = i
		jD = cr
		jE = cs
		goto bV
	}
	l = cr
	f = cs
	goto o
fJ:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto fP
	}
	t0 = m.G20
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	t2 = m.G5
	t3 = m.Env.PyErr_GivenExceptionMatches(m, i6, t1)
	a = m.M
	if t3 == 0 {
		pG = t2
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fP:
	t4 = m.G5
	i7 = Fn783(m, fj)
	a = m.M
	if i7 == 0 {
		pG = t4
		goto bv
	}
	aD = i7
	goto b5
fK:
	fk = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < i8 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = i8 + 1
fQ:
	i9 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < i9 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = i9 + 1
fR:
	ja = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ja {
		goto ca
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jb
	if jb != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ca:
	jc = 2
	cp = fk
	bF = fl
	jd = b + 264
	goto fL
fN:
	ul = m.G5
	P = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if P != 0 {
		goto fo
	}
	ct = i
	cu = bh
	cv = a5
	cw = ul
	goto v
b8:
	*(*int32)(unsafe.Add(a, uint32(fp))) = jt + 1
	cr = fp
	cs = ju
	goto b9
fS:
	dK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jr {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jr + 1
fT:
	fo = *(*int32)(unsafe.Add(a, uint32(i)+20))
	js = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741824 <= js {
		cr = fo
		cs = dK
		goto b9
	}
	fp = fo
	jt = js
	ju = dK
	goto b8
b7:
	if cq < 3 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	ub = m.G1
	uc = m.G34
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = m.Env.PyErr_Format(m, ud, ub+106128, b+128)
	a = m.M
	uf = m.G5
	ct = i
	cu = bh
	cv = a5
	cw = uf
	goto v
fM:
	jo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jo == 2 {
		goto fS
	}
	cq = jo
	goto b7
fU:
	fn = 0
	ug = m.G5
	if cq < fn {
		ct = i
		cu = fn
		cv = a5
		cw = ug
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq
	jp = m.G1
	if cq == 1 {
		goto fV
	}
	jq = 29040
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jp + jq
	uh = m.G34
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	uj = m.Env.PyErr_Format(m, ui, jp+55209, b+144)
	a = m.M
	uk = m.G5
	ct = i
	cu = fn
	cv = a5
	cw = uk
	goto v
fV:
	jq = 106664
	goto fW
fp:
	cx = m.T0[fr].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if cx == 0 {
		pB = 1
		goto bw
	}
	jz = 0
	un = m.T0[fr].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	uo = Fn1038(m, un, 2)
	a = m.M
	up = m.G5
	if !(jz <= uo) {
		aO = jz
		aP = 0
		aQ = a5
		aR = P
		aS = a6
		aT = cx
		aU = up
		goto d
	}
	jA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jA {
		l = cx
		f = a6
		goto o
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jB
	if jB != 0 {
		l = cx
		f = a6
		goto o
	}
	jC = P
	jD = cx
	jE = a6
	goto bV
fn:
	jJ = 0
	jK = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if jJ <= jK {
		mH = jK
		goto bG
	}
	c5 = 2053
	c6 = jJ
	goto n
bK:
	mG = 0
	bZ = mG
	b0 = mE
	b1 = bi
	b2 = mG
	b3 = mF
	goto j
e6:
	jT = 0
	uL = m.Env.PyObject_RichCompare(m, q, jN, int32(2))
	a = m.M
	jU = Fn963(m, uL)
	a = m.M
	uM = m.G5
	if jT <= jU {
		dL = jU
		goto aD
	}
	bZ = q
	b0 = jL
	b1 = 0
	b2 = jT
	b3 = uM
	goto j
e8:
	if fs == 0 {
		goto fX
	}
	if cy&64 != 0 {
		goto fY
	}
	jR = 28
fZ:
	jS = q + jR
f0:
	uK = *(*int32)(unsafe.Add(a, uint32(jS)))
	cz = uK
	goto C
e9:
	uH = *(*int32)(unsafe.Add(a, uint32(q)+28))
	uI = int32(*(*uint16)(unsafe.Add(a, uint32(uH))))
	cz = uI
	goto C
e7:
	if fs == 0 {
		goto f1
	}
	if cy&64 != 0 {
		goto f2
	}
	jQ = 28
f3:
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(q+jQ))))
	cz = uE
	goto C
fa:
	jP = 20
	goto fb
f1:
	uF = *(*int32)(unsafe.Add(a, uint32(q)+28))
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(uF))))
	cz = uG
	goto C
f2:
	jQ = 20
	goto f3
fX:
	uJ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	jS = uJ
	goto f0
fY:
	jR = 20
	goto fZ
cb:
	bZ = v
	b0 = cA
	b1 = bi
	b2 = 0
	b3 = mD
	goto j
fc:
	kv = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[0])))
	fw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[4])))
	vj = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, vi, fw, vj)
	a = m.M
	if cD == 0 {
		goto f4
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kw {
		aG = cD
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kw + 1
	aG = cD
cc:
	vp = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	vq = m.G32
	if vp == vq {
		goto f5
	}
	cE = aG
	bH = 0
	kD = -2147483646
	kE = I
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bH
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = vs
	j = Fn772(m, cE, kE, kD)
	a = m.M
	if bH == 0 {
		goto aM
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kF {
		goto aM
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = kG
	if kG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aM:
	kH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kH {
		goto cd
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kI
	if kI != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cd:
	vt = m.G5
	bI = 0
	bJ = 2068
	if j == bI {
		bk = bI
		bl = bJ
		bm = vt
		goto g
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	vu = m.G13
	if kJ == vu {
		goto f7
	}
	vv = m.G11
	if kJ != vv {
		goto f8
	}
	kK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kK != 2 {
		cF = kK
		goto ce
	}
	kL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < kM {
		kN = kL
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = kM + 1
	vw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	kN = vw
f9:
	fz = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(fz)))
	if kO <= 1073741823 {
		kU = kO
		fC = fz
		kV = dO
		goto cf
	}
	cG = fz
	cH = dO
cg:
	kW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kW {
		am = cG
		L = cH
		goto E
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kX
	if kX == 0 {
		k3 = cG
		k4 = cH
		k5 = j
		goto ch
	}
	am = cG
	L = cH
E:
	if g == 0 {
		goto aN
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k6 {
		goto aN
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = k7
	if k7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	k8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k8 {
		goto ci
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = k9
	if k9 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ci:
	la = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[0])))
	fE = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[5])))
	vN = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	cJ = m.Env.X_PyDict_GetItem_KnownHash(m, vM, fE, vN)
	a = m.M
	if cJ == 0 {
		goto ga
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lb {
		an = cJ
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lb + 1
	an = cJ
cj:
	vT = m.G5
	fF = 2071
	bL = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bL != 0 {
		goto gb
	}
	fG = 0
	ab = am
	ac = an
	ad = bI
	ae = L
	af = fF
	ag = fG
	ah = fG
	ai = fG
	aj = vT
	goto f
fd:
	uQ = m.Env.PyObject_GetAttr(m, c, jX)
	a = m.M
	v = uQ
	goto fe
ff:
	j1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j1 == 0 {
		goto gc
	}
	uU = m.G20
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = m.G5
	uX = m.Env.PyErr_GivenExceptionMatches(m, j1, uV)
	a = m.M
	if uX == 0 {
		mD = uW
		goto cb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gc:
	uY = m.G5
	j2 = Fn783(m, ft)
	a = m.M
	if j2 == 0 {
		mD = uY
		goto cb
	}
	aE = j2
	goto bN
fg:
	u2 = m.Env.PyObject_GetAttr(m, aE, j3)
	a = m.M
	aF = u2
	goto fh
fi:
	fu = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < j7 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = j7 + 1
gd:
	j8 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < j8 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = j8 + 1
ge:
	j9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j9 {
		goto ck
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ka
	if ka != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ck:
	cC = fu
	bG = fv
	kb = 2
	kc = b + 264
	goto fj
gf:
	ko = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ko {
		goto D
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = kp
	if kp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	goto D
cl:
	kn = 0
	aO = kn
	aP = v
	aQ = cA
	aR = kl
	aS = kn
	aT = al
	aU = km
	goto d
fk:
	ve = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = v
	kk = 0
	dN = m.Env.PyObject_VectorcallMethod(m, vf, b+264, int32(-2147483646), kk)
	a = m.M
	vg = m.G5
	if dN != 0 {
		goto gf
	}
	kl = kk
	km = vg
	goto cl
bQ:
	kj = 0
	vc = m.Env.PyList_Append(m, v, al)
	a = m.M
	vd = m.G5
	if vc < kj {
		kl = kj
		km = vd
		goto cl
	}
	goto D
fm:
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kt
	ku = m.G5
	if kt == 0 {
		ea = h
		eb = ku
		ec = g
		ed = al
		goto z
	}
	S = h
	T = ku
	U = g
	goto c
cm:
	mC = 0
	bZ = mC
	b0 = 2068
	b1 = bi
	b2 = mC
	b3 = mB
	goto j
f4:
	kx = m.Env.PyErr_Occurred(m)
	a = m.M
	if kx == 0 {
		goto gg
	}
	vk = m.G20
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	vm = m.G5
	vn = m.Env.PyErr_GivenExceptionMatches(m, kx, vl)
	a = m.M
	if vn == 0 {
		mB = vm
		goto cm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gg:
	vo = m.G5
	ky = Fn783(m, fw)
	a = m.M
	if ky == 0 {
		mB = vo
		goto cm
	}
	aG = ky
	goto cc
f5:
	fx = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < kz {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = kz + 1
gh:
	kA = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < kA {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = kA + 1
gi:
	kB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kB {
		goto cn
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kC
	if kC != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cn:
	cE = fx
	bH = fy
	kD = 3
	kE = b + 264
	goto f6
co:
	aO = bK
	aP = mx
	aQ = bJ
	aR = my
	aS = mz
	aT = 0
	aU = mA
	goto d
cp:
	mr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mr {
		goto cq
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ms
	if ms != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cq:
	wB = m.G5
	wC = Fn1035(m)
	a = m.M
	if wC != 0 {
		mv = wB
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = mq
	mt = m.G1
	if bK != 0 {
		goto gk
	}
	mu = 29040
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mt + mu
	wD = m.G34
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	wF = m.Env.PyErr_Format(m, wE, mt+55209, b+208)
	a = m.M
	wG = m.G5
	mv = wG
gj:
	mw = 0
	mx = 0
	my = mw
	mz = mw
	mA = mv
	goto co
ch:
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
	am = k3
	L = k4
	goto E
f8:
	vH = m.G5
	Q = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if Q == 0 {
		bV = bI
		bW = bJ
		bX = j
		bY = vH
		goto k
	}
	kY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kY {
		goto cr
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kZ
	if kZ != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cr:
	vI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(vI)+112))
	bK = m.T0[fD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if bK != 0 {
		goto gm
	}
	mq = 0
	goto cp
cf:
	*(*int32)(unsafe.Add(a, uint32(fC))) = kU + 1
	cG = fC
	cH = kV
	goto cg
gn:
	dP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	kS = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kS {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = kS + 1
gp:
	fB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	kT = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741824 <= kT {
		cG = fB
		cH = dP
		goto cg
	}
	kU = kT
	fC = fB
	kV = dP
	goto cf
ce:
	if cF < 3 {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	vx = m.G1
	vy = m.G34
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = m.Env.PyErr_Format(m, vz, vx+106128, b+176)
	a = m.M
	vB = m.G5
	bV = bI
	bW = bJ
	bX = j
	bY = vB
	goto k
f7:
	kP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kP == 2 {
		goto gn
	}
	cF = kP
	goto ce
gq:
	fA = 0
	vC = m.G5
	if cF < fA {
		bV = fA
		bW = bJ
		bX = j
		bY = vC
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cF
	kQ = m.G1
	if cF == 1 {
		goto gr
	}
	kR = 29040
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kQ + kR
	vD = m.G34
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	vF = m.Env.PyErr_Format(m, vE, kQ+55209, b+192)
	a = m.M
	vG = m.G5
	bV = fA
	bW = bJ
	bX = j
	bY = vG
	goto k
gr:
	kR = 106664
	goto gs
gm:
	cI = m.T0[fD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if cI == 0 {
		mq = 1
		goto cp
	}
	k0 = 0
	vJ = m.T0[fD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	vK = Fn1038(m, vJ, 2)
	a = m.M
	vL = m.G5
	if !(k0 <= vK) {
		mx = cI
		my = Q
		mz = k0
		mA = vL
		goto co
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k1 {
		am = cI
		L = bK
		goto E
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = k2
	if k2 != 0 {
		am = cI
		L = bK
		goto E
	}
	k3 = cI
	k4 = bK
	k5 = Q
	goto ch
cs:
	ab = am
	ac = 0
	ad = mk
	ae = L
	af = ml
	ag = mm
	ah = mn
	ai = mo
	aj = mp
	goto f
ct:
	mj = 0
	mk = mf
	ml = mg
	mm = mh
	mn = mj
	mo = mj
	mp = mi
	goto cs
cu:
	mf = bI
	mg = 2071
	mh = 0
	mi = me
	goto ct
ga:
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto gt
	}
	vO = m.G20
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	vQ = m.G5
	vR = m.Env.PyErr_GivenExceptionMatches(m, lc, vP)
	a = m.M
	if vR == 0 {
		me = vQ
		goto cu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gt:
	vS = m.G5
	ld = Fn783(m, fE)
	a = m.M
	if ld == 0 {
		me = vS
		goto cu
	}
	an = ld
	goto cj
gb:
	le = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < le {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = le + 1
gu:
	vU = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(vU))) = L
	vV = *(*int32)(unsafe.Add(a, uint32(an)+4))
	vW = m.G32
	if vV == vW {
		goto gv
	}
	cK = an
	bM = 0
	lj = I
	lk = -2147483647
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bM
	ao = Fn772(m, cK, lj, lk)
	a = m.M
	if bM == 0 {
		goto aO
	}
	ll = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ll {
		goto aO
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lm
	if lm != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aO:
	ln = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ln {
		goto cv
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lo
	if lo != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cv:
	lp = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lp {
		goto cw
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lq
	if lq != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cw:
	vX = m.G5
	dQ = 0
	if ao == dQ {
		mc = fF
		md = vX
		goto cx
	}
	vY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vZ = m.G11
	if vY != vZ {
		goto gx
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lr <= dR {
		goto cy
	}
	if dR <= lr>>1 {
		goto cy
	}
	ls = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ls {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ls + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dR + 1
	v0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(v0+dR<<2))) = ao
F:
	lz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lz {
		goto cz
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lA
	if lA != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cz:
	v6 = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[6])))
	v7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(v7)+72))
	if lC == 0 {
		goto gz
	}
	v8 = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, c, lB)
	a = m.M
	w = v8
gA:
	wa = m.G5
	cL = 2072
	if w == 0 {
		mc = cL
		md = wa
		goto cx
	}
	lD = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[0])))
	fJ = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[7])))
	wc = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, wb, fJ, wc)
	a = m.M
	if cM == 0 {
		goto gB
	}
	lE = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lE {
		aH = cM
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = lE + 1
	aH = cM
cA:
	wi = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[8])))
	wj = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(wj)+72))
	if lI == 0 {
		goto gC
	}
	wk = m.T0[lI].(func(*base.Module, int32, int32) int32)(m, aH, lH)
	a = m.M
	aI = wk
gD:
	wm = m.G5
	if aI == 0 {
		dV = aH
		dW = cL
		dX = dQ
		dY = w
		dZ = wm
		goto aP
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lJ {
		goto cB
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lK
	if lK != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cB:
	wn = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	wo = m.G32
	if wn == wo {
		goto gE
	}
	bN = 0
	cN = aI
	lP = -2147483647
	lQ = I
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bN
	wp = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = wq
	ap = Fn772(m, cN, lQ, lP)
	a = m.M
	if bN == 0 {
		goto aQ
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < lR {
		goto aQ
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lS
	if lS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aQ:
	lT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lT {
		goto cC
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lU
	if lU != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cC:
	wr = m.G5
	if ap != 0 {
		goto gG
	}
	lV = 0
	dV = lV
	dW = cL
	dX = lV
	dY = w
	dZ = wr
aP:
	mk = dV
	ml = dW
	mm = dX
	mn = 0
	mo = dY
	mp = dZ
	goto cs
gv:
	fH = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(an)+12))
	lf = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < lf {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = lf + 1
gH:
	lg = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < lg {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = lg + 1
gI:
	lh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lh {
		goto cD
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = li
	if li != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cD:
	cK = fH
	bM = fI
	lj = b + 264
	lk = 2
	goto gw
cx:
	mf = 0
	mg = mc
	mh = dQ
	mi = md
	goto ct
gJ:
	lx = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lx {
		goto F
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = ly
	if ly != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	goto F
cE:
	dV = lv
	dW = fF
	dX = 0
	dY = ao
	dZ = lw
	goto aP
gx:
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	lu = 0
	dS = m.Env.PyObject_VectorcallMethod(m, v4, b+264, int32(-2147483646), lu)
	a = m.M
	v5 = m.G5
	if dS != 0 {
		goto gJ
	}
	lv = lu
	lw = v5
	goto cE
cy:
	lt = 0
	v1 = m.Env.PyList_Append(m, c, ao)
	a = m.M
	v2 = m.G5
	if v1 < lt {
		lv = lt
		lw = v2
		goto cE
	}
	goto F
gz:
	v9 = m.Env.PyObject_GetAttr(m, c, lB)
	a = m.M
	w = v9
	goto gA
cF:
	dV = 0
	dW = cL
	dX = dQ
	dY = w
	dZ = mb
	goto aP
gB:
	lF = m.Env.PyErr_Occurred(m)
	a = m.M
	if lF == 0 {
		goto gK
	}
	wd = m.G20
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	wf = m.G5
	wg = m.Env.PyErr_GivenExceptionMatches(m, lF, we)
	a = m.M
	if wg == 0 {
		mb = wf
		goto cF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gK:
	wh = m.G5
	lG = Fn783(m, fJ)
	a = m.M
	if lG == 0 {
		mb = wh
		goto cF
	}
	aH = lG
	goto cA
gC:
	wl = m.Env.PyObject_GetAttr(m, aH, lH)
	a = m.M
	aI = wl
	goto gD
gE:
	fK = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	lL = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < lL {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = lL + 1
gL:
	lM = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < lM {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = lM + 1
gM:
	lN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lN {
		goto cG
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lO
	if lO != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cG:
	bN = fL
	cN = fK
	lP = 2
	lQ = b + 264
	goto gF
gG:
	ws = *(*int32)(unsafe.Add(a, uint32(w)+4))
	wt = m.G11
	if ws != wt {
		goto gN
	}
	lW = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if lW <= dT {
		goto cH
	}
	if dT <= lW>>1 {
		goto cH
	}
	lX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lX {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = lX + 1
gO:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dT + 1
	wu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(wu+dT<<2))) = ap
G:
	l6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < l6 {
		goto cI
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = l7
	if l7 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cI:
	l8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	wA = m.G5
	if l8 <= 1073741823 {
		goto gP
	}
	S = am
	T = wA
	U = L
	goto c
gQ:
	l4 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < l4 {
		goto G
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = l5
	if l5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	goto G
cJ:
	l3 = 0
	ab = am
	ac = ap
	ad = l1
	ae = L
	af = cL
	ag = l3
	ah = l3
	ai = w
	aj = l2
	goto f
gN:
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = w
	lZ = 0
	dU = m.Env.PyObject_VectorcallMethod(m, wy, b+264, int32(-2147483646), lZ)
	a = m.M
	wz = m.G5
	if dU != 0 {
		goto gQ
	}
	l1 = lZ
	l2 = wz
	goto cJ
cH:
	lY = 0
	wv = m.Env.PyList_Append(m, w, ap)
	a = m.M
	ww = m.G5
	if wv < lY {
		l1 = lY
		l2 = ww
		goto cJ
	}
	goto G
gP:
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = l9
	ma = m.G5
	if l9 != 0 {
		S = am
		T = ma
		U = L
		goto c
	}
	ea = am
	eb = ma
	ec = L
	ed = ap
	goto z
gk:
	mu = 106664
	goto gl
eZ:
	nw = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[0])))
	fT = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[4])))
	xp = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, xo, fT, xp)
	a = m.M
	if cT == 0 {
		goto gR
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nx {
		aL = cT
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = nx + 1
	aL = cT
cK:
	xt = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	xu = m.G32
	if xt == xu {
		goto gS
	}
	bP = 0
	cU = aL
	nE = -2147483646
	nF = I
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bP
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = xw
	x = Fn772(m, cU, nF, nE)
	a = m.M
	if bP == 0 {
		goto aR
	}
	nG = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < nG {
		goto aR
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = nH
	if nH != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aR:
	nI = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < nI {
		goto cL
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = nJ
	if nJ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
cL:
	bj = 0
	cV = 2058
	if x == bj {
		c5 = cV
		c6 = bj
		goto n
	}
	nK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	xx = m.G13
	if nK == xx {
		goto gU
	}
	xy = m.G11
	if nK != xy {
		goto gV
	}
	nL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if nL != 2 {
		cW = nL
		goto cM
	}
	nM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(nM)))
	nN = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < nN {
		nO = nM
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = nN + 1
	xz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	nO = xz
gW:
	fW = *(*int32)(unsafe.Add(a, uint32(nO)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(fW)))
	if nP <= 1073741823 {
		fZ = fW
		nV = nP
		nW = d5
		goto cN
	}
	cX = fW
	cY = d5
cO:
	nX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nX {
		ar = cX
		G = cY
		goto H
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nY
	if nY == 0 {
		n4 = cX
		n5 = cY
		n6 = x
		goto cP
	}
	ar = cX
	G = cY
H:
	if g == 0 {
		goto aS
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < n7 {
		goto aS
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = n8
	if n8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aS:
	n9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n9 {
		goto cQ
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = oa
	if oa != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cQ:
	xK = m.G5
	if f == xK {
		goto I
	}
	f3 = 2060
	a8 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if a8 != 0 {
		goto gX
	}
	em = 0
	en = f3
	eo = bj
	goto x
eT:
	mQ = 0
	wU = m.Env.PyObject_RichCompare(m, r, mK, int32(2))
	a = m.M
	mR = Fn963(m, wU)
	a = m.M
	if mQ <= mR {
		d0 = mR
		goto aC
	}
	fN = 0
	c7 = r
	c8 = fN
	c9 = mI
	da = fN
	db = mQ
	dc = fN
	goto m
eV:
	if fM == 0 {
		goto gY
	}
	if cP&64 != 0 {
		goto gZ
	}
	mO = 28
g0:
	mP = r + mO
g1:
	wT = *(*int32)(unsafe.Add(a, uint32(mP)))
	cQ = wT
	goto A
eW:
	wQ = *(*int32)(unsafe.Add(a, uint32(r)+28))
	wR = int32(*(*uint16)(unsafe.Add(a, uint32(wQ))))
	cQ = wR
	goto A
eU:
	if fM == 0 {
		goto g2
	}
	if cP&64 != 0 {
		goto g3
	}
	mN = 28
g4:
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(r+mN))))
	cQ = wN
	goto A
eX:
	mM = 20
	goto eY
g2:
	wO = *(*int32)(unsafe.Add(a, uint32(r)+28))
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(wO))))
	cQ = wP
	goto A
g3:
	mN = 20
	goto g4
gY:
	wS = *(*int32)(unsafe.Add(a, uint32(r)+28))
	mP = wS
	goto g1
gZ:
	mO = 20
	goto g0
e0:
	wZ = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fO = 0
	d2 = m.Env.PyObject_VectorcallMethod(m, w0, b+264, int32(-2147483646), fO)
	a = m.M
	if d2 == fO {
		pu = fO
		goto bz
	}
	mX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mX {
		goto B
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = mY
	if mY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	goto B
bJ:
	mW = 0
	wY = m.Env.PyList_Append(m, c, f)
	a = m.M
	if mW <= wY {
		goto B
	}
	pu = mW
	goto bz
e2:
	w4 = m.Env.PyObject_GetAttr(m, c, mZ)
	a = m.M
	H = w4
	goto e3
e4:
	m1 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[0])))
	fQ = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[7])))
	w6 = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	cR = m.Env.X_PyDict_GetItem_KnownHash(m, w5, fQ, w6)
	a = m.M
	if cR == 0 {
		goto g5
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < m2 {
		aJ = cR
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = m2 + 1
	aJ = cR
cR:
	xa = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[12])))
	xb = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(xb)+72))
	if m6 == 0 {
		goto g6
	}
	xc = m.T0[m6].(func(*base.Module, int32, int32) int32)(m, aJ, m5)
	a = m.M
	aK = xc
g7:
	if aK == 0 {
		gj = bh
		gk = aJ
		goto av
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < m7 {
		goto cS
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = m8
	if m8 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cS:
	xe = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	xf = m.G32
	if xe == xf {
		goto g8
	}
	cS = aK
	bO = 0
	nd = -2147483647
	ne = I
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bO
	xg = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = xh
	aq = Fn772(m, cS, ne, nd)
	a = m.M
	if bO == 0 {
		goto aT
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nf {
		goto aT
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ng
	if ng != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aT:
	nh = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < nh {
		goto cT
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = ni
	if ni != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cT:
	if aq != 0 {
		goto ha
	}
	nj = 0
	gj = nj
	gk = nj
	goto av
g5:
	m3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m3 == 0 {
		goto hb
	}
	w7 = m.G20
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	w9 = m.Env.PyErr_GivenExceptionMatches(m, m3, w8)
	a = m.M
	if w9 == 0 {
		goto bA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hb:
	m4 = Fn783(m, fQ)
	a = m.M
	if m4 == 0 {
		goto bA
	}
	aJ = m4
	goto cR
g6:
	xd = m.Env.PyObject_GetAttr(m, aJ, m5)
	a = m.M
	aK = xd
	goto g7
g8:
	fR = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	m9 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < m9 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = m9 + 1
hc:
	na = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < na {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = na + 1
hd:
	nb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nb {
		goto cU
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nc
	if nc != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cU:
	cS = fR
	bO = fS
	nd = 2
	ne = b + 264
	goto g9
ha:
	xi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	xj = m.G11
	if xi != xj {
		goto he
	}
	nk = *(*int32)(unsafe.Add(a, uint32(H)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if nk <= d3 {
		goto cV
	}
	if d3 <= nk>>1 {
		goto cV
	}
	nl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nl {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = nl + 1
hf:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = d3 + 1
	xk = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(xk+d3<<2))) = aq
J:
	ns = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ns {
		goto cW
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nt
	if nt != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cW:
	nu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nu {
		S = l
		T = f
		U = g
		goto c
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nv
	if nv == 0 {
		ea = l
		eb = f
		ec = g
		ed = aq
		goto z
	}
	S = l
	T = f
	U = g
	goto c
hg:
	nq = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < nq {
		goto J
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = nr
	if nr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	goto J
cX:
	np = 0
	c7 = H
	c8 = no
	c9 = fP
	da = np
	db = np
	dc = aq
	goto m
he:
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = H
	nn = 0
	d4 = m.Env.PyObject_VectorcallMethod(m, xn, b+264, int32(-2147483646), nn)
	a = m.M
	if d4 != 0 {
		goto hg
	}
	no = nn
	goto cX
cV:
	nm = 0
	xl = m.Env.PyList_Append(m, H, aq)
	a = m.M
	if xl < nm {
		no = nm
		goto cX
	}
	goto J
gR:
	ny = m.Env.PyErr_Occurred(m)
	a = m.M
	if ny == 0 {
		goto hh
	}
	xq = m.G20
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	xs = m.Env.PyErr_GivenExceptionMatches(m, ny, xr)
	a = m.M
	if xs == 0 {
		goto bB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hh:
	nz = Fn783(m, fT)
	a = m.M
	if nz == 0 {
		goto bB
	}
	aL = nz
	goto cK
gS:
	fU = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	nA = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nA {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = nA + 1
hi:
	nB = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nB {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = nB + 1
hj:
	nC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nC {
		goto cY
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nD
	if nD != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cY:
	bP = fV
	cU = fU
	nE = 3
	nF = b + 264
	goto gT
cP:
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
	ar = n4
	G = n5
	goto H
hk:
	nZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nZ {
		goto cZ
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = n0
	if n0 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cZ:
	xH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(xH)+112))
	a7 = m.T0[f2].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if a7 != 0 {
		goto hl
	}
	po = 0
	goto bC
aU:
	pw = f0
	px = cV
	py = f1
	pz = 0
	pA = x
	goto by
c0:
	f0 = 0
	f1 = bj
	goto aU
gV:
	R = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if R != 0 {
		goto hk
	}
	goto c0
cN:
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nV + 1
	cX = fZ
	cY = nW
	goto cO
hm:
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	nT = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < nT {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = nT + 1
hn:
	fY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	nU = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741824 <= nU {
		cX = fY
		cY = d6
		goto cO
	}
	fZ = fY
	nV = nU
	nW = d6
	goto cN
cM:
	if cW < 3 {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	xA = m.G1
	xB = m.G34
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	xD = m.Env.PyErr_Format(m, xC, xA+106128, b+80)
	a = m.M
	goto c0
gU:
	nQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if nQ == 2 {
		goto hm
	}
	cW = nQ
	goto cM
ho:
	fX = 0
	if !(fX <= cW) {
		f0 = fX
		f1 = 0
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cW
	nR = m.G1
	if cW == 1 {
		goto hp
	}
	nS = 29040
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nR + nS
	xE = m.G34
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	xG = m.Env.PyErr_Format(m, xF, nR+55209, b+96)
	a = m.M
	f0 = fX
	f1 = 0
	goto aU
hp:
	nS = 106664
	goto hq
hl:
	cZ = m.T0[f2].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if cZ == 0 {
		po = 1
		goto bC
	}
	n1 = 0
	xI = m.T0[f2].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	xJ = Fn1038(m, xI, 2)
	a = m.M
	if !(n1 <= xJ) {
		c7 = cZ
		c8 = a7
		c9 = cV
		da = 0
		db = R
		dc = n1
		goto m
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < n2 {
		ar = cZ
		G = a7
		goto H
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = n3
	if n3 != 0 {
		ar = cZ
		G = a7
		goto H
	}
	n4 = cZ
	n5 = a7
	n6 = R
	goto cP
I:
	oi = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[0])))
	f4 = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[5])))
	xV = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, xU, f4, xV)
	a = m.M
	if c0 == 0 {
		goto hr
	}
	oj = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < oj {
		as = c0
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = oj + 1
	as = c0
c1:
	d7 = 2061
	bQ = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bQ == 0 {
		em = as
		en = d7
		eo = bj
		goto x
	}
	om = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < om {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = om + 1
hs:
	xZ = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = G
	x0 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	x1 = m.G32
	if x0 == x1 {
		goto ht
	}
	c1 = as
	bR = 0
	or = I
	os = -2147483647
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bR
	Z = Fn772(m, c1, or, os)
	a = m.M
	if bR == 0 {
		goto aV
	}
	ot = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ot {
		goto aV
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ou
	if ou != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aV:
	ov = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ov {
		goto c2
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ow
	if ow != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
c2:
	ox = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ox {
		goto c3
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = oy
	if oy != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
c3:
	c2 = 0
	if Z == c2 {
		pn = d7
		goto bF
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x3 = m.G11
	if x2 != x3 {
		goto hv
	}
	oz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oz <= d8 {
		goto c4
	}
	if d8 <= oz>>1 {
		goto c4
	}
	oA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oA {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = oA + 1
hw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d8 + 1
	x4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(x4+d8<<2))) = Z
K:
	oE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oE {
		goto c5
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oF
	if oF != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
c5:
	x8 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[6])))
	x9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(x9)+72))
	if oH == 0 {
		goto hx
	}
	ya = m.T0[oH].(func(*base.Module, int32, int32) int32)(m, c, oG)
	a = m.M
	aa = ya
hy:
	bS = 2062
	if aa == 0 {
		pn = bS
		goto bF
	}
	oI = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[0])))
	f8 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[7])))
	yd = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	c3 = m.Env.X_PyDict_GetItem_KnownHash(m, yc, f8, yd)
	a = m.M
	if c3 == 0 {
		goto hz
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < oJ {
		aM = c3
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = oJ + 1
	aM = c3
c6:
	yh = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[8])))
	yi = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(yi)+72))
	if oN == 0 {
		goto hA
	}
	yj = m.T0[oN].(func(*base.Module, int32, int32) int32)(m, aM, oM)
	a = m.M
	aN = yj
hB:
	if aN != 0 {
		goto hC
	}
	oO = 0
	ab = ar
	ac = aM
	ad = c2
	ae = G
	af = bS
	ag = oO
	ah = oO
	ai = aa
	aj = f
	goto f
gX:
	ob = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ob {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ob + 1
hD:
	xL = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(xL))) = f
	oc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+56))
	if od == 0 {
		goto hE
	}
	oe = *(*int32)(unsafe.Add(a, uint32(od)+8))
	if oe != 0 {
		goto hF
	}
hE:
	xM = *(*int32)(unsafe.Add(a, uint32(oc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xM
	xN = m.G1
	xO = m.G16
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	xQ = m.Env.PyErr_Format(m, xP, xN+10588, b+64)
	a = m.M
	ei = 0
	ej = f3
	ek = bj
	el = a8
	goto y
hF:
	of = 0
	xR = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[17])))
	xT = m.T0[oe].(func(*base.Module, int32, int32, int32) int32)(m, G, xS, a8)
	a = m.M
	if xT < of {
		ge = of
		gf = f3
		gg = a8
		goto aw
	}
	og = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < og {
		goto I
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = oh
	if oh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto I
hr:
	ok = m.Env.PyErr_Occurred(m)
	a = m.M
	if ok == 0 {
		goto hG
	}
	xW = m.G20
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	xY = m.Env.PyErr_GivenExceptionMatches(m, ok, xX)
	a = m.M
	if xY == 0 {
		goto bE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hG:
	ol = Fn783(m, f4)
	a = m.M
	if ol == 0 {
		goto bE
	}
	as = ol
	goto c1
ht:
	f5 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	on = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < on {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = on + 1
hH:
	oo = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < oo {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = oo + 1
hI:
	op = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < op {
		goto c7
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = oq
	if oq != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
c7:
	c1 = f5
	bR = f6
	or = b + 264
	os = 2
	goto hu
hJ:
	yp = Fn1026(m, aa, bU)
	a = m.M
	if yp != -1 {
		goto hK
	}
	ei = bU
	ej = bS
	ek = o1
	el = aa
	goto y
aW:
	ei = 0
	ej = gb
	ek = gc
	el = gd
	goto y
hv:
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	f7 = 0
	d9 = m.Env.PyObject_VectorcallMethod(m, x7, b+264, int32(-2147483646), f7)
	a = m.M
	if d9 == f7 {
		gb = d7
		gc = f7
		gd = Z
		goto aW
	}
	oC = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < oC {
		goto K
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = oD
	if oD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	goto K
c4:
	oB = 0
	x5 = m.Env.PyList_Append(m, c, Z)
	a = m.M
	if oB <= x5 {
		goto K
	}
	gb = d7
	gc = oB
	gd = Z
	goto aW
hx:
	yb = m.Env.PyObject_GetAttr(m, c, oG)
	a = m.M
	aa = yb
	goto hy
hz:
	oK = m.Env.PyErr_Occurred(m)
	a = m.M
	if oK == 0 {
		goto hL
	}
	ye = m.G20
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_GivenExceptionMatches(m, oK, yf)
	a = m.M
	if yg == 0 {
		ge = c2
		gf = bS
		gg = aa
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hL:
	oL = Fn783(m, f8)
	a = m.M
	if oL == 0 {
		ge = c2
		gf = bS
		gg = aa
		goto aw
	}
	aM = oL
	goto c6
hA:
	yk = m.Env.PyObject_GetAttr(m, aM, oM)
	a = m.M
	aN = yk
	goto hB
hC:
	oP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < oP {
		goto c8
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = oQ
	if oQ != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
c8:
	yl = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ym = m.G32
	if yl == ym {
		goto hM
	}
	bT = 0
	oV = -2147483647
	c4 = aN
	oW = I
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bT
	yn = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = yo
	bU = Fn772(m, c4, oW, oV)
	a = m.M
	if bT == 0 {
		goto aX
	}
	oX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < oX {
		goto aX
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = oY
	if oY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aX:
	oZ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < oZ {
		goto c9
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = o0
	if o0 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
c9:
	o1 = 0
	if bU != 0 {
		goto hJ
	}
	gb = bS
	gc = o1
	gd = aa
	goto aW
hM:
	f9 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	oR = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < oR {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = oR + 1
hO:
	oS = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < oS {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = oS + 1
hP:
	oT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < oT {
		goto da
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = oU
	if oU != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
da:
	bT = ga
	oV = 2
	c4 = f9
	oW = b + 264
	goto hN
hK:
	o2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < o2 {
		goto db
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = o3
	if o3 != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
db:
	o4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if !(o4 <= 1073741823) {
		S = ar
		T = f
		U = G
		goto c
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = o5
	if o5 != 0 {
		S = ar
		T = f
		U = G
		goto c
	}
	ea = ar
	eb = f
	ec = G
	ed = bU
	goto z
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = po
	pr = m.G1
	if a7 != 0 {
		goto hQ
	}
	ps = 29040
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pr + ps
	yr = m.G34
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	yt = m.Env.PyErr_Format(m, ys, pr+55209, b+112)
	a = m.M
	ep = a7
	eq = cV
	er = gi
	goto w
hQ:
	ps = 106664
	goto hR
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = pB
	pE = m.G1
	if a6 != 0 {
		goto hS
	}
	pF = 29040
hT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pE + pF
	yw = m.G34
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	yy = m.Env.PyErr_Format(m, yx, pE+55209, b+160)
	a = m.M
	gn = 0
	yz = m.G5
	aO = gn
	aP = gl
	aQ = a5
	aR = gn
	aS = a6
	aT = gn
	aU = yz
	goto d
hS:
	pF = 106664
	goto hT
dc:
	zW = m.G26
	if o == zW {
		goto dd
	}
	zX = m.G14
	if o == zX {
		goto dd
	}
	zY = m.G5
	if o != zY {
		goto hU
	}
dd:
	zZ = m.G26
	rP = base.B2i32(o == zZ)
hV:
	if rP == 0 {
		e = o
		F = aX
		t = d
		goto a0
	}
	rQ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[0])))
	gL = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[18])))
	z1 = *(*int32)(unsafe.Add(a, uint32(gL)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, z0, gL, z1)
	a = m.M
	if do == 0 {
		goto hW
	}
	rR = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < rR {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = rR + 1
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = do
	aY = do
hY:
	z5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z6 = m.G11
	if z5 != z6 {
		goto hZ
	}
	rU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if rU <= eJ {
		goto de
	}
	if eJ <= rU>>1 {
		goto de
	}
	rV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < rV {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = rV + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eJ + 1
	z7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(z7+eJ<<2))) = aY
L:
	rZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < rZ {
		goto df
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = r0
	if r0 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
df:
	r1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+56))
	if r3 == r1 {
		goto h1
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+4))
	if r4 != 0 {
		goto h2
	}
h1:
	Ab = *(*int32)(unsafe.Add(a, uint32(r2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = Ab
	Ac = m.G1
	Ad = m.G16
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	Af = m.Env.PyErr_Format(m, Ae, Ac+71107, b)
	a = m.M
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = r5
	A = o
	B = r5
	C = aX
	D = 2083
	E = d
	goto a
a9:
	o = n
	aX = V
	goto dc
dg:
	bt = n
	aw = rH
	ax = rI
	bu = c
	bv = V
	bw = rJ
	ay = rK
	az = rL
	aA = rM
	bx = d
	goto h
b:
	eI = 0
	rH = eI
	rI = X
	rJ = Y
	rK = eI
	rL = eI
	rM = eI
	goto dg
dU:
	pT = 0
	pU = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if pT <= pU {
		pV = pU
		goto dV
	}
	X = pT
	Y = 2074
	goto b
dW:
	yG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	yH = m.G33
	if yG != yH {
		goto h3
	}
	yI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if yI != 1 {
		goto h4
	}
	dd = *(*int32)(unsafe.Add(a, uint32(s)+16))
	gq = dd & 32
	pZ = int32(uint32(dd)>>2) & 7
	if pZ == 1 {
		goto h5
	}
	if pZ != 2 {
		goto h6
	}
	if gq == 0 {
		goto h7
	}
	if dd&64 != 0 {
		goto h8
	}
	p0 = 28
h9:
	yJ = int32(*(*uint16)(unsafe.Add(a, uint32(s+p0))))
	de = yJ
M:
	if de == 44 {
		df = pX
		goto t
	}
h4:
	df = 1
	goto t
h3:
	p4 = 0
	yR = m.Env.PyObject_RichCompare(m, s, pY, int32(3))
	a = m.M
	p5 = Fn963(m, yR)
	a = m.M
	if p5 < p4 {
		X = p4
		Y = pW
		goto b
	}
	df = p5
	goto t
h6:
	if gq == 0 {
		goto ia
	}
	if dd&64 != 0 {
		goto ib
	}
	p2 = 28
ic:
	p3 = s + p2
id:
	yQ = *(*int32)(unsafe.Add(a, uint32(p3)))
	de = yQ
	goto M
h7:
	yN = *(*int32)(unsafe.Add(a, uint32(s)+28))
	yO = int32(*(*uint16)(unsafe.Add(a, uint32(yN))))
	de = yO
	goto M
h5:
	if gq == 0 {
		goto ie
	}
	if dd&64 != 0 {
		goto ig
	}
	p1 = 28
ih:
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(s+p1))))
	de = yK
	goto M
h8:
	p0 = 20
	goto h9
ie:
	yL = *(*int32)(unsafe.Add(a, uint32(s)+28))
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(yL))))
	de = yM
	goto M
ig:
	p1 = 20
	goto ih
ia:
	yP = *(*int32)(unsafe.Add(a, uint32(s)+28))
	p3 = yP
	goto id
ib:
	p2 = 20
	goto ic
dX:
	qc = m.Env.PyErr_Occurred(m)
	a = m.M
	if qc == 0 {
		goto dh
	}
	yU = m.G20
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	yW = m.Env.PyErr_GivenExceptionMatches(m, qc, yV)
	a = m.M
	if yW != 0 {
		goto ii
	}
	qd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = qd
	X = qd
	Y = 2077
	goto b
dh:
	gs = Fn783(m, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gs
	if gs != 0 {
		a9 = gs
		goto dZ
	}
	X = 0
	Y = 2077
	goto b
ii:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dh
d0:
	eu = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	qe = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < qe {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = qe + 1
ij:
	qf = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < qf {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = qf + 1
ik:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ev
	qg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < qg {
		goto di
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = qh
	if qh != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
di:
	b4 = eu
	dh = ev
	qi = 3
	qj = b + 264
	goto d1
d3:
	W = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if W == 0 {
		X = bn
		Y = ba
		goto b
	}
	qB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qB {
		goto dj
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qC
	if qC != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
dj:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gx
	zb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(zb)+112))
	b5 = m.T0[gy].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b5
	if b5 == gx {
		qE = gx
		goto il
	}
	qD = m.T0[gy].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = qD
	if qD != 0 {
		goto im
	}
	qE = 1
il:
	qF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qF {
		goto dk
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = qG
	if qG != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dk:
	qH = 0
	zc = Fn1035(m)
	a = m.M
	if zc != 0 {
		X = qH
		Y = ba
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qE
	qI = m.G1
	if b5 != 0 {
		goto in
	}
	qJ = 29040
io:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qI + qJ
	zd = m.G34
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	zf = m.Env.PyErr_Format(m, ze, qI+55209, b+48)
	a = m.M
	X = qH
	Y = ba
	goto b
ip:
	dj = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dj
	qx = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < qx {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = qx + 1
iq:
	gv = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gv
	qy = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < qy {
		gw = dj
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = qy + 1
	gw = dj
	goto bd
bc:
	if di < 3 {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	y4 = m.G1
	y5 = m.G34
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y7 = m.Env.PyErr_Format(m, y6, y4+106128, b+16)
	a = m.M
	X = bn
	Y = ba
	goto b
d2:
	qu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if qu == 2 {
		goto ip
	}
	di = qu
	goto bc
ir:
	gu = 0
	if di < gu {
		X = gu
		Y = ba
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = di
	qv = m.G1
	if di == 1 {
		goto is
	}
	qw = 29040
it:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qv + qw
	y8 = m.G34
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	za = m.Env.PyErr_Format(m, y9, qv+55209, b+32)
	a = m.M
	X = gu
	Y = ba
	goto b
is:
	qw = 106664
	goto it
im:
	qK = 0
	zg = m.T0[gy].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	zh = Fn1038(m, zg, 2)
	a = m.M
	if qK <= zh {
		goto iu
	}
	gz = 0
	rH = W
	rI = gz
	rJ = ba
	rK = qK
	rL = gz
	rM = gz
	goto dg
in:
	qJ = 106664
	goto io
iu:
	qL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qL {
		z = b5
		goto ai
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = qM
	if qM != 0 {
		z = b5
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	z = b5
	goto ai
d6:
	qU = m.Env.PyErr_Occurred(m)
	a = m.M
	if qU == 0 {
		goto dl
	}
	zk = m.G20
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	zm = m.Env.PyErr_GivenExceptionMatches(m, qU, zl)
	a = m.M
	if zm != 0 {
		goto iv
	}
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = qV
	qW = qV
iw:
	A = at
	B = qW
	C = z
	D = 2078
	E = d
	goto a
dl:
	gB = Fn783(m, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gB
	if gB != 0 {
		bo = gB
		goto d8
	}
	qW = bn
	goto iw
iv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dl
ea:
	b7 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	qY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < qY {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = qY + 1
ix:
	qZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < qZ {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = qZ + 1
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b8
	gC = 2
	gD = b + 264
	q0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < q0 {
		bb = b7
		bp = b8
		ey = gD
		ez = gC
		goto ak
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = q1
	if q1 != 0 {
		bb = b7
		bp = b8
		ey = gD
		ez = gC
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bb = b7
	bp = b8
	ey = gD
	ez = gC
	goto ak
N:
	r9 = at
	sa = 0
	sb = z
	sc = eG
	sd = eH
	se = d
	goto em
eb:
	zw = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	gE = 0
	eB = m.Env.PyObject_VectorcallMethod(m, zx, b+264, int32(-2147483646), gE)
	a = m.M
	if eB == gE {
		eG = ex
		eH = gE
		goto N
	}
	rb = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < rb {
		goto u
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = rc
	if rc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	goto u
bi:
	ra = 0
	zv = m.Env.PyList_Append(m, c, au)
	a = m.M
	if zv < ra {
		eG = ex
		eH = ra
		goto N
	}
	goto u
ed:
	zB = m.Env.PyObject_GetAttr(m, c, rf)
	a = m.M
	gF = zB
	goto ee
ef:
	rj = m.Env.PyErr_Occurred(m)
	a = m.M
	if rj == 0 {
		goto dm
	}
	zE = m.G20
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	zG = m.Env.PyErr_GivenExceptionMatches(m, rj, zF)
	a = m.M
	if zG != 0 {
		goto iz
	}
	rk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rk
	A = at
	B = rk
	C = z
	D = bq
	E = d
	goto a
dm:
	gH = Fn783(m, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gH
	if gH == 0 {
		A = at
		B = b9
		C = z
		D = bq
		E = d
		goto a
	}
	br = gH
	goto eh
iz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dm
ei:
	zK = m.Env.PyObject_GetAttr(m, br, rl)
	a = m.M
	aV = zK
	goto ej
ek:
	dm = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	rq = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < rq {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = rq + 1
iA:
	rr = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < rr {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = rr + 1
iB:
	gI = 2
	gJ = b + 264
	rs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < rs {
		bc = dn
		bs = dm
		eC = gI
		eD = gJ
		goto am
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = rt
	if rt != 0 {
		bc = dn
		bs = dm
		eC = gI
		eD = gJ
		goto am
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	bc = dn
	bs = dm
	eC = gI
	eD = gJ
	goto am
el:
	av = *(*int32)(unsafe.Add(a, uint32(b)+284))
	zQ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	zR = m.G11
	if zQ != zR {
		goto iC
	}
	ry = *(*int32)(unsafe.Add(a, uint32(av)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if ry <= eE {
		goto dn
	}
	if eE <= ry>>1 {
		goto dn
	}
	rz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rz {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = rz + 1
iD:
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = eE + 1
	zS = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(zS+eE<<2))) = aW
O:
	rD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rD {
		goto do
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rE
	if rE != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	rF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rF {
		goto dp
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = rG
	if rG != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	o = at
	aX = z
	goto dc
iC:
	zU = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = av
	gK = 0
	eF = m.Env.PyObject_VectorcallMethod(m, zV, b+264, int32(-2147483646), gK)
	a = m.M
	if eF == gK {
		eG = bq
		eH = gK
		goto N
	}
	rB = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < rB {
		goto O
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = rC
	if rC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	goto O
dn:
	rA = 0
	zT = m.Env.PyList_Append(m, av, aW)
	a = m.M
	if zT < rA {
		eG = bq
		eH = rA
		goto N
	}
	goto O
hU:
	rN = 0
	rO = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if rN <= rO {
		rP = rO
		goto hV
	}
	A = o
	B = rN
	C = aX
	D = 2081
	E = d
	goto a
hW:
	rS = m.Env.PyErr_Occurred(m)
	a = m.M
	if rS == 0 {
		goto dq
	}
	z2 = m.G20
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)))
	z4 = m.Env.PyErr_GivenExceptionMatches(m, rS, z3)
	a = m.M
	if z4 != 0 {
		goto iE
	}
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = rT
	A = o
	B = rT
	C = aX
	D = 2082
	E = d
	goto a
dq:
	gM = Fn783(m, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gM
	if gM != 0 {
		aY = gM
		goto hY
	}
	A = o
	B = 0
	C = aX
	D = 2082
	E = d
	goto a
iE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dq
dr:
	goto eq
hZ:
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	gN = 0
	eK = m.Env.PyObject_VectorcallMethod(m, Aa, b+264, int32(-2147483646), gN)
	a = m.M
	if eK == gN {
		r8 = gN
		goto dr
	}
	rX = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < rX {
		goto L
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = rY
	if rY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
	goto L
de:
	rW = 0
	z8 = m.Env.PyList_Append(m, c, aY)
	a = m.M
	if rW <= z8 {
		goto L
	}
	r8 = rW
	goto dr
h2:
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[19])))
	gO = m.T0[r4].(func(*base.Module, int32, int32) int32)(m, o, Ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gO
	if gO == 0 {
		A = o
		B = 0
		C = aX
		D = 2083
		E = d
		goto a
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r6 {
		goto ds
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = r7
	if r7 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	e = gO
	F = aX
	t = d
	goto a0
}
func Fn5022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, k, c, an, ao, r, ap, aq, ar, d, D, as, at, au, E, F int32
	var av, aw, G, H, s, l, ax, I, J, t, ay, az, n, b, g, e int32
	var aA, aB, K, aC, u, L, v, N, O, w, x, P, Q, aD, aE, aF int32
	var R, S, T, U, V, y, W, o, X, Y, Z, aG, z, aH, j, aa int32
	var ab, aI, aJ, aK, ac, f, aL, ad, ae, af, A, ag, aM, ah, p, ai int32
	var aj, B, h, i, aN, ak, al, q, C int32
	_ = au
	am = m.G0
	k = am - 16
	m.G0 = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch an {
	case 0:
		goto o
	case 1:
		goto p
	default:
		C = 0
	}
i:
	m.G0 = k + 16
	return C
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	C = q
	goto i
a:
	Fn4616(m, i)
	a = m.M
	Fn4616(m, h)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aN != 0 {
		goto q
	}
	q = 0
	goto b
e:
	h = B
	i = 0
	goto a
c:
	e = n
r:
	if g != 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aA != aB {
		goto t
	}
	if K <= e {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aC+e<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L < 1073741824 {
		O = L
		w = u
		goto j
	}
	x = u
k:
	y = e + 1
	W = x
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	if o == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Z = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[20])))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[21])))
	aH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aG, z, aH)
	a = m.M
	if j == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		f = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	f = j
l:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = m.Env.PyObject_IsInstance(m, aL, f)
	a = m.M
	if ad == -1 {
		h = f
		i = b
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if ad == 0 {
		e = y
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		ah = A
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ag + 1
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = aM
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	C = ah
	goto i
p:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	if l2 == t {
		h = t
		i = J
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = az
	b = J
	g = ay
	goto c
o:
	ao = m.G5
	if l2 == ao {
		goto x
	}
	r = 0
	if l2 == r {
		B = r
		goto e
	}
	ap = m.G1
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.Env.PyErr_SetString(m, ar, ap+38697)
	a = m.M
	B = r
	goto e
x:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		D = m.G1
		*(*int32)(unsafe.Add(a, uint32(k))) = D + 97854
		as = m.G43
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		au = m.Env.PyErr_Format(m, at, D+10539, k)
		a = m.M
		E = 0
		h = E
		i = E
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = m.G11
	if F == av {
		goto y
	}
	aw = m.G13
	if F != aw {
		goto z
	}
y:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G <= 1073741823 {
		goto A
	}
	n = 0
	b = d
	g = 0
	goto c
z:
	s = 0
	l = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if l == s {
		B = s
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	if I == 0 {
		h = s
		i = l
		goto a
	}
	n = -1
	b = l
	g = I
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	H = 0
	n = H
	b = d
	g = H
	goto c
h:
	h = 0
	i = b
	goto a
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		q = T
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	q = V
	goto b
s:
	P = m.T0[g].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		y = e
		W = P
		goto u
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto d
	}
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = Fn4694(m, Q, aE)
	a = m.M
	if aF == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	x = w
	goto k
t:
	if K <= e {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		x = v
		goto k
	}
	O = N
	w = v
	goto j
v:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto B
	}
	aI = m.G20
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_GivenExceptionMatches(m, ab, aJ)
	a = m.M
	if aK == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	ac = Fn4666(m, z)
	a = m.M
	if ac != 0 {
		f = ac
		goto l
	}
	goto h
q:
	ak = 0
	Fn4949(m, ak)
	a = m.M
	al = m.G1
	Fn4659(m, al+37055, 1136, al+1823)
	a = m.M
	q = ak
	goto b
}
func Fn5047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var zn, b, zo, zp, zq, zr, lU, lV, lW, lX, lY, lZ, f5, e, l3, f6 int32
	var l4, zs, l5, l6, dB, zt, zu, l7, l8, l9, ma, bJ, mb, zv, dC, zw int32
	var zx, zy, zz, zA, au, mc, md, zB, zC, ja, dD, me, mf, mg, mh, jb int32
	var zD, zE, d, mi, mj, mk, S, ml, mm, zF, zG, zH, mn, zI, mo, mp int32
	var mq, zJ, zK, zL, zM, mr, ms, mt, mu, O, mv, I, f7, zN, zO, f int32
	var mw, zP, mx, zQ, my, f8, mz, zR, mA, mB, dE, zS, zT, mC, mD, mE int32
	var mF, bK, mG, zU, dF, zV, zW, zX, zY, zZ, av, mH, mI, z0, z1, jc int32
	var z2, dG, f9, mJ, mK, z3, mL, z4, z5, jd, mM, z6, aw, mN, mO, G int32
	var mP, mQ, z7, z8, z9, Aa, mR, mS, Ab, W, mT, mU, mV, Ac, dH, Ad int32
	var mW, w, mX, mY, Ae, je, mZ, Af, Ag, jf, m0, Ah, Ai, m1, m2, m3 int32
	var Aj, ga, m4, Ak, m5, Al, m6, m7, m8, aK, jg, k, gb, bL, dI, P int32
	var bM, c, bN, Q, bO, B, bP, D, bQ, aL, bR, H, bS, Am, An, m9 int32
	var Ao, jh, na, ji, nb, nc, jj, jk, nd, ne, Ap, Aq, Ar, As, cp, nf int32
	var ng, nh, ni, At, cq, dJ, nj, Au, jl, Av, dK, nk, nl, Aw, Ax, Ay int32
	var Az, AA, nm, ax, nn, AB, jm, AC, dL, no, np, AD, AE, AF, AG, AH int32
	var nq, cr, AI, AJ, dM, dN, nr, ns, jn, jo, nt, nu, bT, aX, gc, gd int32
	var nv, cs, nw, nx, ny, nz, nA, nB, nC, AK, nD, AL, AM, AN, AO, nE int32
	var nF, AP, nG, AQ, nH, AR, nI, ct, nJ, nK, nL, dO, l, ge, nM, nN int32
	var nO, nP, nQ, nR, AS, AT, cu, jp, nS, nT, nU, AU, AV, AW, AX, AY int32
	var AZ, A0, A1, nV, nW, A2, cv, A3, dP, z, nX, nY, nZ, A4, jq, A5 int32
	var dQ, n0, n1, A6, A7, A8, A9, Ba, n2, ay, Bb, n3, Bc, n4, Bd, Be int32
	var cw, n5, Bf, bU, Bg, Bh, jr, js, n6, n7, n8, n9, cx, oa, ob, dR int32
	var oc, g, od, oe, of, og, oh, oi, oj, Bi, ok, ol, om, Bj, jt, Bk int32
	var dS, on, oo, Bl, Bm, Bn, Bo, Bp, op, aM, Bq, Br, ju, jv, oq, or int32
	var os, ot, cy, dT, ou, ov, ow, h, ox, oy, oz, oA, cz, Bs, oB, oC int32
	var oD, oE, oF, Bt, oG, oH, oI, oJ, Bu, jw, Bv, dU, oK, oL, Bw, Bx int32
	var By, Bz, BA, oM, J, oN, BB, jx, BC, dV, oO, oP, BD, BE, BF, BG int32
	var BH, oQ, T, oR, BI, jy, BJ, dW, oS, oT, BK, BL, BM, BN, BO, oU int32
	var az, oV, BP, jz, BQ, dX, oW, oX, BR, BS, BT, BU, BV, oY, cA, BW int32
	var BX, jA, jB, oZ, o0, o1, o2, cB, dY, o3, o4, o5, cC, o6, o7, o8 int32
	var o9, pa, pb, BY, BZ, B0, jC, jD, pc, pd, pe, pf, pg, ph, bV, cD int32
	var B1, bW, pi, jE, pj, pk, pl, pm, pn, po, pp, pq, jF, pr, ps, pt int32
	var cE, B2, pu, B3, aA, dZ, pv, pw, px, py, pz, B4, B5, B6, B7, r int32
	var B8, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, B9, jG, Ca, d0 int32
	var pL, pM, Cb, Cc, Cd, Ce, Cf, pN, X, pO, Cg, jH, Ch, d1, pP, pQ int32
	var Ci, Cj, Ck, Cl, Cm, pR, bX, Cn, pS, Co, pT, Cp, Cq, cF, Cr, pU int32
	var pV, pW, Cs, Ct, Cu, pX, Cv, pY, Cw, pZ, jI, p0, Cx, p1, Cy, Cz int32
	var p2, p3, CA, CB, CC, p4, CD, p5, p6, CE, CF, p7, p8, CG, CH, p9 int32
	var CI, qa, CJ, qb, CK, CL, CM, qc, CN, CO, CP, CQ, CR, CS, CT, CU int32
	var d2, CV, gf, d3, aN, CW, CX, jJ, jK, qd, qe, qf, qg, cG, qh, d4 int32
	var qi, qj, bY, qk, ql, qm, qn, qo, qp, qq, qr, qs, CY, qt, CZ, qu int32
	var C0, qv, C1, C2, qw, qx, C3, qy, qz, y, jL, C4, qA, C5, C6, C7 int32
	var C8, C9, Da, Db, Dc, Dd, De, Df, gg, Dg, bZ, Dh, Di, jM, Dj, aB int32
	var qB, qC, Dk, qD, Dl, qE, Dm, Dn, qF, qG, Do, Dp, qH, Dq, qI, Dr int32
	var Ds, qJ, jN, Dt, qK, qL, jO, Du, qM, Dv, Dw, Dx, Dy, Dz, DA, DB int32
	var DC, DD, DE, DF, gh, DG, qN, b0, DH, DI, qO, DJ, b1, qP, qQ, DK int32
	var qR, DL, qS, DM, DN, qT, qU, DO, qV, qW, DP, qX, DQ, qY, DR, DS int32
	var C, d5, gi, DT, DU, DV, DW, DX, qZ, q0, DY, gj, q1, b2, q2, DZ int32
	var q3, D0, q4, D1, D2, aO, D3, D4, q5, D5, q6, D6, D7, aP, D8, q7 int32
	var q8, D9, q9, Ea, ra, Eb, Ec, Ed, rb, Ee, Ef, Eg, Eh, Ei, Ej, rc int32
	var Ek, rd, aC, re, rf, rg, rh, El, Em, aY, ri, jP, rj, rk, rl, En int32
	var d6, jQ, U, Eo, rm, Ep, rn, Eq, Er, ro, rp, Es, rq, rr, rs, Et int32
	var jR, Eu, d7, rt, ru, Ev, Ew, Ex, Ey, Ez, rv, Y, jS, EA, rw, EB int32
	var EC, ED, EE, EF, EG, EH, EI, EJ, EK, EL, gk, EM, b3, EN, EO, gl int32
	var EP, cH, aQ, rx, ry, EQ, ER, jT, jU, rz, rA, rB, rC, rD, b4, cI int32
	var rE, ES, b5, rF, Z, rG, rH, rI, rJ, rK, rL, rM, rN, jV, rO, rP int32
	var rQ, rR, ET, EU, EV, rS, gm, rT, EW, rU, EX, EY, EZ, E0, jW, gn int32
	var E1, rV, rW, rX, rY, n, s, o, t, i, u, v, rZ, E2, jX, E3 int32
	var d8, r0, r1, E4, E5, E6, r2, aR, E7, E8, jY, jZ, r3, r4, r5, r6 int32
	var r7, cJ, r8, b6, E9, b7, r9, j, sa, sb, sc, sd, se, sf, sg, sh int32
	var si, aD, Fa, sj, sk, sl, sm, Fb, j0, Fc, d9, sn, so, Fd, Fe, Ff int32
	var sp, aE, Fg, sq, Fh, sr, Fi, Fj, cK, ea, Fk, Fl, j1, j2, ss, st int32
	var su, sv, sw, cL, sx, eb, sy, E, sz, sA, sB, sC, sD, sE, Fm, sF int32
	var Fn, sG, Fo, Fp, sH, sI, sJ, b8, Fq, sK, Fr, sL, Fs, Ft, sM, sN int32
	var sO, sP, Fu, sQ, Fv, sR, Fw, Fx, Fy, Fz, sS, j3, FA, FB, aS, FC int32
	var sT, FD, sU, FE, FF, b9, aF, FG, FH, j4, j5, sV, sW, sX, sY, sZ int32
	var s0, cM, gp, FI, ca, s1, s2, s3, s4, s5, s6, s7, s8, j6, s9, ta int32
	var tb, gq, ec, tc, gr, td, FJ, te, tf, ed, FK, FL, tg, th, ti, tj int32
	var cb, tk, FM, ee, FN, FO, FP, FQ, FR, aa, tl, tm, FS, FT, j7, ef int32
	var gs, tn, j8, to, tp, j9, FU, FV, p, tq, tr, q, ka, ts, FW, FX int32
	var FY, tt, tu, FZ, F0, F1, F2, F3, F4, F5, tv, tw, tx, ty, F6, F7 int32
	var F8, F9, aG, kb, Ga, eg, Gb, Gc, Gd, tz, Ge, Gf, ab, tA, tB, Gg int32
	var Gh, Gi, Gj, tC, tD, tE, tF, tG, Gk, Gl, aZ, Gm, tH, Gn, tI, Go int32
	var Gp, eh, tJ, tK, aH, kc, Gq, ei, Gr, Gs, Gt, tL, Gu, Gv, ac, tM int32
	var tN, Gw, Gx, Gy, Gz, tO, tP, tQ, tR, tS, GA, GB, F, GC, tT, GD int32
	var tU, GE, GF, ej, tV, tW, GG, tX, GH, tY, GI, GJ, ek, cN, tZ, t0 int32
	var kd, ke, x, GK, GL, a0, GM, t1, GN, t2, GO, GP, cO, t3, t4, t5 int32
	var t6, kf, A, t7, GQ, GR, t8, t9, gt, ua, kg, kh, GS, ub, uc, K int32
	var ki, ud, aT, aU, GT, GU, ue, GV, kj, uf, kk, ug, uh, kl, km, ui int32
	var uj, GW, GX, GY, uk, ul, um, GZ, G3, a1, G4, un, G6, uo, G7, G8 int32
	var cP, cQ, up, uq, ur, us, G9, Ha, ut, uu, Hb, Hc, Hd, cR, uv, uw int32
	var ux, He, Hf, gu, uy, uz, cc, uA, Hg, Hh, Hi, uB, uC, uD, uE, uF int32
	var L, gv, uG, uH, Hj, uI, Hk, uJ, Hl, Hm, cd, kn, uK, uL, uM, uN int32
	var Hn, uO, Ho, uP, Hp, Hq, aV, uQ, Hr, uR, Hs, uS, Ht, Hu, a2, uT int32
	var uU, Hv, ko, Hw, Hx, uV, uW, cS, Hy, Hz, aI, cT, HA, HB, cU, uX int32
	var uY, HC, HD, kp, kq, uZ, u0, u1, u2, cV, u3, u4, gw, u5, u6, ce int32
	var u7, el, u8, u9, va, vb, vc, vd, kr, ve, vf, vg, vh, vi, vj, vk int32
	var vl, vm, vn, vo, vp, gx, vq, vr, vs, vt, vu, vv, vw, vx, vy, cf int32
	var cg, ch, ci, cj, vz, vA, vB, ks, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, aJ, vC, vD, vE, em, vF, vG, vH int32
	var vI, vJ, vK, vL, vM, vN, ck, cl, vO, a3, vP, vQ, vR, vS, gy, gz int32
	var gA, gB, gC, vT, vU, vV, vW, vX, vY, kt, ku, kv, kw, kx, ky, kz int32
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, gD, gE, kJ, en, eo, kK, ep int32
	var vZ, v0, kL, v1, v2, v3, gF, v4, v5, v6, v7, gG, v8, v9, wa, wb int32
	var wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, kM, eq, er, es, et int32
	var eu, wn, wo, wp, wq, wr, ws, gH, wt, wu, wv, ww, wx, wy, wz, wA int32
	var wB, wC, kN, kO, kP, gI, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM int32
	var wN, wO, wP, wQ, wR, wS, wT, gJ, gK, gL, gM, gN, wU, wV, wW, wX int32
	var wY, wZ, w0, w1, w2, w3, w4, kQ, w5, w6, w7, w8, w9, xa, xb, xc int32
	var xd, xe, xf, xg, xh, xi, xj, xk, xl, kR, xm, xn, xo, xp, xq, xr int32
	var kS, xs, xt, xu, xv, xw, xx, xy, kT, xz, xA, xB, xC, dc, dd, de int32
	var df, dg, kU, xD, xE, gO, gP, gQ, gR, gS, gT, gU, gV, xF, xG, xH int32
	var xI, xJ, xK, xL, xM, xN, kV, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, kW, kX, kY, kZ, k0, k1 int32
	var k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, xO, xP, xQ int32
	var xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6 int32
	var x7, x8, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls int32
	var lt, lu, lv, lw, lx, ly, lz, lA, hv, hw, hx, hy, hz, hA, hB, hC int32
	var hD, dh, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int32
	var hS, x9, ya, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, yb, yc, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, cm, cn, co, yd, ye, yf, yg int32
	var yh, yi, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, yj, yk, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, id, ie, ig, ih, ii int32
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, yl, ym int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, iO, yn, yo, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, yp, yq, yr, ys, yt, yu, yv, yw int32
	var yx, yy, yz, yA, yB, yC, yD, yE, yF, iP, iQ, iR, aW, yG, yH, yI int32
	var V, R, yJ, yK, N, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, yL, yM, lB, lC, lD, lE, lF, lG, iS, lH int32
	var lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, HE, iT, iU, iV, iW, iX int32
	var iY, lS, lT, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, yN, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3 int32
	var y4, y5, y6, y7, y8, y9, za, zb, zc, zd, ze, zf, zg, zh, dz, dA int32
	var zi, zj, HF, HG, zk, zl, zm int64
	var HH float64
	_, _, _, _, _, _, _, _, _ = zt, zE, zS, z6, CS, FK, FV, Ge, Gu
	zn = m.G0
	b = zn - 48
	m.G0 = b
	zo = m.G26
	if l0 == zo {
		goto aE
	}
	zp = m.G14
	if l0 == zp {
		goto aE
	}
	zq = m.G5
	if l0 != zq {
		goto dm
	}
aE:
	zr = m.G26
	lW = base.B2i32(l0 == zr)
dn:
	if lW != 0 {
		goto do
	}
	lX = m.G5
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < lY {
		dz = b
		dA = lX
		goto h
	}
	lZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(lZ))) = lY + 1
	dz = b
	dA = lZ
h:
	m.G0 = dz + 48
	return dA
i:
	if bz == 0 {
		goto C
	}
	yO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < yO {
		goto C
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = yP
	if yP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
C:
	if bA == 0 {
		goto D
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < yQ {
		goto D
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = yR
	if yR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
D:
	if bs == 0 {
		goto E
	}
	yS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < yS {
		goto E
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = yT
	if yT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
E:
	if bt == 0 {
		goto F
	}
	yU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < yU {
		goto F
	}
	yV = yU + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = yV
	if yV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
F:
	if bF == 0 {
		goto G
	}
	yW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < yW {
		goto G
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = yX
	if yX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
G:
	if bG == 0 {
		goto H
	}
	yY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < yY {
		goto H
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = yZ
	if yZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
H:
	if bH == 0 {
		goto I
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < y0 {
		goto I
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = y1
	if y1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
I:
	if bB == 0 {
		goto J
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < y2 {
		goto J
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = y3
	if y3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
J:
	if bC == 0 {
		goto K
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < y4 {
		goto K
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = y5
	if y5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
K:
	if bD == 0 {
		goto L
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < y6 {
		goto L
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = y7
	if y7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
L:
	if bu == 0 {
		goto M
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < y8 {
		goto M
	}
	y9 = y8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = y9
	if y9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
M:
	if bE == 0 {
		goto N
	}
	za = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < za {
		goto N
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = zb
	if zb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
N:
	if bI == 0 {
		goto O
	}
	zc = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < zc {
		goto O
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = zd
	if zd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
O:
	if by == 0 {
		goto P
	}
	ze = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ze {
		goto P
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = zf
	if zf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
P:
	if bx == 0 {
		dz = bv
		dA = bw
		goto h
	}
	zg = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < zg {
		dz = bv
		dA = bw
		goto h
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = zh
	if zh != 0 {
		dz = bv
		dA = bw
		goto h
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	dz = bv
	dA = bw
	goto h
aF:
	if 1073741823 < lS {
		bs = iT
		bt = iU
		bu = iV
		bv = iW
		bw = iX
		bx = iY
		by = iZ
		bz = i0
		bA = i1
		bB = i2
		bC = i3
		bD = i4
		bE = i5
		bF = i6
		bG = i7
		bH = i8
		bI = i9
		goto i
	}
	yN = lS + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = yN
	if yN != 0 {
		bs = iT
		bt = iU
		bu = iV
		bv = iW
		bw = iX
		bx = iY
		by = iZ
		bz = i0
		bA = i1
		bB = i2
		bC = i3
		bD = i4
		bE = i5
		bF = i6
		bG = i7
		bH = i8
		bI = i9
		goto i
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
	bs = iT
	bt = iU
	bu = iV
	bv = iW
	bw = iX
	bx = iY
	by = iZ
	bz = i0
	bA = i1
	bB = i2
	bC = i3
	bD = i4
	bE = i5
	bF = i6
	bG = i7
	bH = i8
	bI = i9
	goto i
aG:
	if iS == 0 {
		bs = lB
		bt = lC
		bu = lD
		bv = lE
		bw = lF
		bx = lG
		by = lH
		bz = lI
		bA = lJ
		bB = lK
		bC = lL
		bD = lM
		bE = lN
		bF = lO
		bG = lP
		bH = lQ
		bI = lR
		goto i
	}
	HE = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = lB
	iU = lC
	iV = lD
	iW = lE
	iX = lF
	iY = lG
	lS = HE
	lT = iS
	iZ = lH
	i0 = lI
	i1 = lJ
	i2 = lK
	i3 = lL
	i4 = lM
	i5 = lN
	i6 = lO
	i7 = lP
	i8 = lQ
	i9 = lR
	goto aF
f:
	yL = m.G1
	Fn4659(m, yL+75438, dn, yL+1823)
	a = m.M
	yM = 0
	lB = di
	lC = dj
	lD = dk
	lE = dl
	lF = yM
	lG = dm
	iS = do
	lH = yM
	lI = dp
	lJ = dq
	lK = dr
	lL = ds
	lM = dt
	lN = du
	lO = dv
	lP = dw
	lQ = dx
	lR = dy
	goto aG
aH:
	N = 0
	di = N
	dj = N
	dk = N
	dl = b
	dm = yJ
	dn = yK
	do = N
	dp = N
	dq = N
	dr = N
	ds = N
	dt = N
	du = N
	dv = N
	dw = N
	dx = N
	dy = N
	goto f
dm:
	lU = 0
	lV = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if lU <= lV {
		lW = lV
		goto dn
	}
	yJ = lU
	yK = 1493
	goto aH
do:
	f5 = 0
	e = Fn4965(m, l0, f5, f5)
	a = m.M
	if e == 0 {
		yJ = f5
		yK = 1495
		goto aH
	}
	l3 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[22])))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[23])))
	if l4 < 1 {
		goto aI
	}
	zs = *(*int32)(unsafe.Add(a, uint32(f6)+16))
	if zs != 16 {
		goto aI
	}
	l5 = m.G1
	l6 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[23]))) = l6
	dB = *(*int32)(unsafe.Add(a, uint32(l5+941812+l6<<2)+uint32(_consts[24])))
	zi = 0
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = zi
	*(*int64)(unsafe.Add(a, uint32(dB))) = zi
	zt = m.Env.PyObject_Init(m, dB, f6)
	a = m.M
	m.Env.PyObject_GC_Track(m, dB)
	a = m.M
	bJ = dB
dp:
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = l0
	mb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mb {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mb + 1
dq:
	zv = m.G2
	dC = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[25])))
	zx = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[26])))
	zy = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[27])))
	zz = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[28])))
	zA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[29])))
	au = Fn4943(m, zw, zv+2569, zx, bJ, zy, zz, zA)
	a = m.M
	if au == 0 {
		dD = bJ
		goto Q
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < mc {
		goto aJ
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = md
	if md != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aJ:
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(au)+60)))
	zC = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+60)) = uint8(zC)
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ja
	if zB == ja {
		goto dr
	}
	Fn4676(m, au)
	a = m.M
	mi = 1497
	mj = ja
	mk = 0
ds:
	S = 0
	kt = S
	ku = S
	kv = mi
	kw = S
	kx = au
	ky = mj
	kz = mk
	kA = S
	kB = S
	kC = S
	kD = S
	kE = S
	kF = S
	kG = S
	kH = S
	kI = S
aK:
	gW = kt
	gX = ku
	gY = kv
	gZ = kw
	g0 = kx
	g1 = ky
	g2 = kz
	g3 = kA
	g4 = kB
	g5 = kC
	g6 = kD
	g7 = kE
	g8 = kF
	g9 = kG
	ha = kH
	hb = kI
	hc = 0
R:
	hd = gW
	he = gX
	hf = 0
	hg = gY
	hh = gZ
	hi = g0
	hj = g1
	hk = g2
	hl = g3
	hm = g4
	hn = g5
	ho = g6
	hp = g7
	hq = g8
	hr = g9
	hs = ha
	ht = hb
	hu = hc
S:
	kW = hd
	kX = he
	kY = hf
	kZ = hg
	k0 = hh
	k1 = hi
	k2 = hj
	k3 = hk
	k4 = hl
	k5 = hm
	k6 = hn
	k7 = ho
	k8 = hp
	k9 = hq
	la = hr
	lb = hs
	lc = ht
	ld = 0
	le = hu
aL:
	xO = kW
	xP = kX
	xQ = kY
	xR = kZ
	xS = k0
	xT = k1
	xU = k2
	xV = k3
	xW = k4
	xX = k5
	xY = k6
	xZ = k7
	x0 = k8
	x1 = k9
	x2 = la
	x3 = lb
	x4 = lc
	x5 = 0
	x6 = ld
	x7 = le
dt:
	x8 = 0
	lf = xO
	lg = xP
	lh = x8
	li = xQ
	lj = xR
	lk = xS
	ll = xT
	lm = xU
	ln = xV
	lo = xW
	lp = xX
	lq = xY
	lr = xZ
	ls = x0
	lt = x1
	lu = x2
	lv = x3
	lw = x4
	lx = x8
	ly = x5
	lz = x6
	lA = x7
aM:
	hv = lf
	hw = lg
	hx = b
	hy = lh
	hz = li
	hA = lj
	hB = lk
	hC = e
	hD = 0
	dh = ll
	hE = lm
	hF = ln
	hG = lo
	hH = lp
	hI = lq
	hJ = lr
	hK = ls
	hL = lt
	hM = lu
	hN = lv
	hO = lw
	hP = lx
	hQ = ly
	hR = lz
	hS = lA
T:
	x9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < x9 {
		goto aN
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ya
	if ya != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aN:
	ev = hv
	ew = hw
	ex = hx
	ey = hy
	ez = hA
	eA = hB
	eB = hC
	eC = hD
	eD = hE
	eE = hF
	eF = hG
	eG = hH
	eH = hI
	eI = hJ
	eJ = hK
	eK = hL
	eL = hM
	eM = hN
	eN = hO
	eO = hS
	eP = hP
	eQ = hQ
	eR = hR
	eS = hz
U:
	if eO == 0 {
		eT = ev
		eU = ew
		eV = ex
		eW = ey
		eX = ez
		eY = eA
		eZ = eB
		e0 = eC
		e1 = eD
		e2 = eE
		e3 = eF
		e4 = eG
		e5 = eH
		e6 = eI
		e7 = eJ
		e8 = eK
		e9 = eL
		fa = eM
		fb = eN
		fc = eP
		cm = eQ
		cn = eR
		co = eS
		goto V
	}
	a4 = ev
	a5 = ew
	a6 = ex
	a7 = ey
	a8 = ez
	a9 = eA
	ba = eB
	bb = eC
	bc = eD
	bd = eE
	be = eF
	bf = eG
	bg = eH
	bh = eI
	bi = eJ
	bj = eK
	bk = eL
	bl = eM
	bm = eN
	bn = eO
	bo = eP
	bp = eQ
	bq = eR
	br = eS
j:
	yb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < yb {
		eT = a4
		eU = a5
		eV = a6
		eW = a7
		eX = a8
		eY = a9
		eZ = ba
		e0 = bb
		e1 = bc
		e2 = bd
		e3 = be
		e4 = bf
		e5 = bg
		e6 = bh
		e7 = bi
		e8 = bj
		e9 = bk
		fa = bl
		fb = bm
		fc = bo
		cm = bp
		cn = bq
		co = br
		goto V
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = yc
	if yc != 0 {
		eT = a4
		eU = a5
		eV = a6
		eW = a7
		eX = a8
		eY = a9
		eZ = ba
		e0 = bb
		e1 = bc
		e2 = bd
		e3 = be
		e4 = bf
		e5 = bg
		e6 = bh
		e7 = bi
		e8 = bj
		e9 = bk
		fa = bl
		fb = bm
		fc = bo
		cm = bp
		cn = bq
		co = br
		goto V
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	eT = a4
	eU = a5
	eV = a6
	eW = a7
	eX = a8
	eY = a9
	eZ = ba
	e0 = bb
	e1 = bc
	e2 = bd
	e3 = be
	e4 = bf
	e5 = bg
	e6 = bh
	e7 = bi
	e8 = bj
	e9 = bk
	fa = bl
	fb = bm
	fc = bo
	cm = bp
	cn = bq
	co = br
V:
	if co == 0 {
		goto W
	}
	yd = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < yd {
		goto W
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ye
	if ye != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
W:
	if cn == 0 {
		goto X
	}
	yf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < yf {
		goto X
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = yg
	if yg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
X:
	if cm == 0 {
		goto Y
	}
	yh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < yh {
		goto Y
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = yi
	if yi != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
Y:
	if eW == 0 {
		fd = eT
		fe = eU
		ff = eV
		fg = eX
		fh = eY
		fi = eZ
		fj = e0
		fk = e1
		fl = e2
		fm = e3
		fn = e4
		fo = e5
		fp = e6
		fq = e7
		fr = e8
		fs = e9
		ft = fa
		fu = fb
		fv = fc
		goto Z
	}
	hT = eT
	hU = eU
	hV = eV
	hW = eW
	hX = eX
	hY = eY
	hZ = eZ
	h0 = e0
	h1 = e1
	h2 = e2
	h3 = e3
	h4 = e4
	h5 = e5
	h6 = e6
	h7 = e7
	h8 = e8
	h9 = e9
	ia = fa
	ib = fb
	ic = fc
du:
	yj = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < yj {
		fd = hT
		fe = hU
		ff = hV
		fg = hX
		fh = hY
		fi = hZ
		fj = h0
		fk = h1
		fl = h2
		fm = h3
		fn = h4
		fo = h5
		fp = h6
		fq = h7
		fr = h8
		fs = h9
		ft = ia
		fu = ib
		fv = ic
		goto Z
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = yk
	if yk != 0 {
		fd = hT
		fe = hU
		ff = hV
		fg = hX
		fh = hY
		fi = hZ
		fj = h0
		fk = h1
		fl = h2
		fm = h3
		fn = h4
		fo = h5
		fp = h6
		fq = h7
		fr = h8
		fs = h9
		ft = ia
		fu = ib
		fv = ic
		goto Z
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
	fd = hT
	fe = hU
	ff = hV
	fg = hX
	fh = hY
	fi = hZ
	fj = h0
	fk = h1
	fl = h2
	fm = h3
	fn = h4
	fo = h5
	fp = h6
	fq = h7
	fr = h8
	fs = h9
	ft = ia
	fu = ib
	fv = ic
Z:
	if fv == 0 {
		fw = fd
		fx = fe
		fy = ff
		fz = fg
		fA = fh
		fB = fi
		fC = fj
		fD = fk
		fE = fl
		fF = fm
		fG = fn
		fH = fo
		fI = fp
		fJ = fq
		fK = fr
		fL = fs
		fM = ft
		fN = fu
		goto aa
	}
	id = fd
	ie = fe
	ig = ff
	ih = fg
	ii = fh
	ij = fi
	ik = fj
	il = fk
	im = fl
	in = fm
	io = fn
	ip = fo
	iq = fp
	ir = fq
	is = fr
	it = fs
	iu = ft
	iv = fu
	iw = fv
dv:
	yl = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < yl {
		fw = id
		fx = ie
		fy = ig
		fz = ih
		fA = ii
		fB = ij
		fC = ik
		fD = il
		fE = im
		fF = in
		fG = io
		fH = ip
		fI = iq
		fJ = ir
		fK = is
		fL = it
		fM = iu
		fN = iv
		goto aa
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = ym
	if ym != 0 {
		fw = id
		fx = ie
		fy = ig
		fz = ih
		fA = ii
		fB = ij
		fC = ik
		fD = il
		fE = im
		fF = in
		fG = io
		fH = ip
		fI = iq
		fJ = ir
		fK = is
		fL = it
		fM = iu
		fN = iv
		goto aa
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
	fw = id
	fx = ie
	fy = ig
	fz = ih
	fA = ii
	fB = ij
	fC = ik
	fD = il
	fE = im
	fF = in
	fG = io
	fH = ip
	fI = iq
	fJ = ir
	fK = is
	fL = it
	fM = iu
	fN = iv
aa:
	if fC == 0 {
		fO = fw
		fP = fx
		fQ = fy
		fR = fz
		fS = fA
		fT = fB
		fU = fD
		fV = fE
		fW = fF
		fX = fG
		fY = fH
		fZ = fI
		f0 = fJ
		f1 = fK
		f2 = fL
		f3 = fM
		f4 = fN
		goto q
	}
	ix = fw
	iy = fx
	iz = fy
	iA = fz
	iB = fA
	iC = fB
	iD = fC
	iE = fD
	iF = fE
	iG = fF
	iH = fG
	iI = fH
	iJ = fI
	iK = fJ
	iL = fK
	iM = fL
	iN = fM
	iO = fN
dw:
	yn = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < yn {
		fO = ix
		fP = iy
		fQ = iz
		fR = iA
		fS = iB
		fT = iC
		fU = iE
		fV = iF
		fW = iG
		fX = iH
		fY = iI
		fZ = iJ
		f0 = iK
		f1 = iL
		f2 = iM
		f3 = iN
		f4 = iO
		goto q
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = yo
	if yo != 0 {
		fO = ix
		fP = iy
		fQ = iz
		fR = iA
		fS = iB
		fT = iC
		fU = iE
		fV = iF
		fW = iG
		fX = iH
		fY = iI
		fZ = iJ
		f0 = iK
		f1 = iL
		f2 = iM
		f3 = iN
		f4 = iO
		goto q
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
	fO = ix
	fP = iy
	fQ = iz
	fR = iA
	fS = iB
	fT = iC
	fU = iE
	fV = iF
	fW = iG
	fX = iH
	fY = iI
	fZ = iJ
	f0 = iK
	f1 = iL
	f2 = iM
	f3 = iN
	f4 = iO
q:
	ad = fO
	ae = fP
	af = fQ
	ag = f4
	ah = fR
	ai = fS
	aj = fT
	ak = fU
	al = fV
	am = fW
	an = fX
	ao = fY
	ap = fZ
	aq = f0
	ar = f1
	as = f2
	at = f3
a:
	yp = ad
	yq = ae
	yr = af
	ys = ag
	yt = ah
	yu = ai
	yv = aj
	yw = ak
	yx = al
	yy = am
	yz = an
	yA = ap
	yB = aq
	yC = ar
	yD = as
	yE = ao
	yF = at
dx:
	di = yy
	dj = yp
	dk = yq
	dl = yr
	dm = ys
	dn = yt
	do = yv
	dp = yw
	dq = yx
	dr = yA
	ds = yB
	dt = yC
	du = yD
	dv = yu
	dw = yz
	dx = yE
	dy = yF
	goto f
ab:
	R = 0
	di = R
	dj = R
	dk = R
	dl = b
	dm = f5
	dn = me
	do = e
	dp = R
	dq = R
	dr = R
	ds = R
	dt = R
	du = R
	dv = R
	dw = R
	dx = R
	dy = R
	goto f
aO:
	V = 0
	di = V
	dj = V
	dk = V
	dl = b
	dm = yH
	dn = yI
	do = e
	dp = d
	dq = V
	dr = V
	ds = V
	dt = V
	du = V
	dv = V
	dw = V
	dx = V
	dy = V
	goto f
aP:
	yH = yG
	yI = 1500
	goto aO
r:
	aW = 0
	di = l0
	dj = iP
	dk = aW
	dl = b
	dm = iQ
	dn = iR
	do = e
	dp = d
	dq = f
	dr = aW
	ds = aW
	dt = aW
	du = aW
	dv = aW
	dw = aW
	dx = aW
	dy = aW
	goto f
aQ:
	kV = 0
	gW = xF
	gX = kV
	gY = xG
	gZ = xH
	g0 = xI
	g1 = d
	g2 = f
	g3 = w
	g4 = xJ
	g5 = xK
	g6 = D
	g7 = xL
	g8 = xM
	g9 = kV
	ha = kV
	hb = H
	hc = xN
	goto R
s:
	xF = gO
	xG = gP
	xH = gQ
	xI = gR
	xJ = gS
	xK = gT
	xL = gU
	xM = 0
	xN = gV
	goto aQ
aR:
	gO = xE
	gP = 1508
	gQ = c
	gR = z
	gS = l
	gT = B
	gU = 0
	gV = k
	goto s
aS:
	gO = xD
	gP = 1509
	gQ = c
	gR = z
	gS = l
	gT = g
	gU = oj
	gV = k
	goto s
g:
	kU = 0
	gW = dc
	gX = kU
	gY = dd
	gZ = c
	g0 = z
	g1 = d
	g2 = f
	g3 = w
	g4 = l
	g5 = g
	g6 = de
	g7 = df
	g8 = dg
	g9 = kU
	ha = kU
	hb = h
	hc = k
	goto R
aT:
	dc = xA
	dd = xB
	de = xC
	df = 0
	dg = cz
	goto g
aU:
	xA = xz
	xB = 1511
	xC = h
	goto aT
aV:
	kT = 0
	hd = xt
	he = kT
	hf = xu
	hg = xv
	hh = c
	hi = z
	hj = d
	hk = f
	hl = w
	hm = l
	hn = g
	ho = xw
	hp = xx
	hq = xy
	hr = kT
	hs = kT
	ht = h
	hu = k
	goto S
aW:
	xt = xs
	xu = J
	xv = 1513
	xw = h
	xx = 0
	xy = cz
	goto aV
aX:
	kS = 0
	kW = xn
	kX = kS
	kY = J
	kZ = xo
	k0 = c
	k1 = z
	k2 = d
	k3 = f
	k4 = w
	k5 = l
	k6 = g
	k7 = h
	k8 = xp
	k9 = xq
	la = kS
	lb = kS
	lc = h
	ld = xr
	le = k
	goto aL
aY:
	xn = xm
	xo = 1514
	xp = 0
	xq = cz
	xr = T
	goto aX
aZ:
	kR = 0
	hv = w5
	hw = w6
	hx = b
	hy = kR
	hz = w7
	hA = w8
	hB = w9
	hC = e
	hD = xa
	dh = xb
	hE = d
	hF = f
	hG = w
	hH = xc
	hI = xd
	hJ = xe
	hK = xf
	hL = xg
	hM = xh
	hN = xi
	hO = xj
	hP = kR
	hQ = kR
	hR = xk
	hS = xl
	goto T
a0:
	kQ = 0
	w5 = wX
	w6 = kQ
	w7 = wY
	w8 = wZ
	w9 = c
	xa = w0
	xb = z
	xc = l
	xd = g
	xe = w1
	xf = w2
	xg = w3
	xh = kQ
	xi = kQ
	xj = h
	xk = w4
	xl = k
	goto aZ
a1:
	wX = wW
	wY = J
	wZ = 1514
	w0 = az
	w1 = h
	w2 = 0
	w3 = cz
	w4 = T
	goto a0
a2:
	wV = 0
	dc = wU
	dd = 1517
	de = r
	df = wV
	dg = wV
	goto g
t:
	xt = gJ
	xu = gK
	xv = gL
	xw = gM
	xx = gN
	xy = 0
	goto aV
a3:
	gJ = wT
	gK = X
	gL = 1518
	gM = r
	gN = 0
	goto t
a4:
	w5 = wD
	w6 = wE
	w7 = wF
	w8 = wG
	w9 = wH
	xa = wI
	xb = wJ
	xc = wK
	xd = wL
	xe = wM
	xf = wN
	xg = wO
	xh = wP
	xi = wQ
	xj = wR
	xk = 0
	xl = wS
	goto aZ
ac:
	gI = 0
	wD = kO
	wE = gI
	wF = X
	wG = kP
	wH = c
	wI = bX
	wJ = z
	wK = l
	wL = g
	wM = r
	wN = 0
	wO = gI
	wP = gI
	wQ = gI
	wR = h
	wS = k
	goto a4
a5:
	kN = 0
	lf = wt
	lg = wu
	lh = wv
	li = ww
	lj = wx
	lk = c
	ll = z
	lm = d
	ln = f
	lo = w
	lp = l
	lq = g
	lr = wy
	ls = wz
	lt = wA
	lu = wB
	lv = wC
	lw = h
	lx = kN
	ly = kN
	lz = kN
	lA = k
	goto aM
a6:
	gH = 0
	wt = wn
	wu = gH
	wv = wo
	ww = gH
	wx = wp
	wy = wq
	wz = wr
	wA = ws
	wB = gH
	wC = gH
	goto a5
k:
	wn = eq
	wo = er
	wp = es
	wq = et
	wr = eu
	ws = 0
	goto a6
ad:
	dc = kM
	dd = d5
	de = y
	df = gi
	dg = 0
	goto g
a7:
	wD = v8
	wE = v9
	wF = 0
	wG = wa
	wH = wb
	wI = wc
	wJ = wd
	wK = we
	wL = wf
	wM = wg
	wN = wh
	wO = wi
	wP = wj
	wQ = wk
	wR = wl
	wS = wm
	goto a4
a8:
	gG = 0
	v8 = v4
	v9 = gG
	wa = v5
	wb = c
	wc = v6
	wd = z
	we = l
	wf = g
	wg = y
	wh = v7
	wi = gG
	wj = gG
	wk = gG
	wl = h
	wm = k
	goto a7
a9:
	gF = 0
	kW = v1
	kX = gF
	kY = gF
	kZ = d5
	k0 = c
	k1 = z
	k2 = d
	k3 = f
	k4 = w
	k5 = l
	k6 = g
	k7 = y
	k8 = v2
	k9 = v3
	la = gF
	lb = gF
	lc = h
	ld = aP
	le = k
	goto aL
ae:
	v1 = kL
	v2 = gi
	v3 = 0
	goto a9
ba:
	v0 = 0
	dc = vZ
	dd = 1526
	de = y
	df = v0
	dg = v0
	goto g
bb:
	ep = 0
	ad = n
	ae = ep
	af = b
	ag = v
	ah = 1528
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = ep
	ar = ep
	as = ep
	at = ep
	goto a
l:
	kK = 0
	ad = n
	ae = kK
	af = b
	ag = v
	ah = en
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = kK
	as = kK
	at = eo
	goto a
af:
	en = 1530
	eo = 0
	goto l
u:
	kJ = 0
	yp = n
	yq = kJ
	yr = b
	ys = v
	yt = gD
	yu = s
	yv = e
	yw = d
	yx = f
	yy = o
	yz = t
	yA = u
	yB = j
	yC = kJ
	yD = kJ
	yE = E
	yF = gE
	goto dx
dy:
	ml = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ml {
		goto bc
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mm
	if mm != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bc:
	zF = m.G5
	zG = m.G14
	zH = m.G26
	mn = base.B2i32(l2 == zH) | (base.B2i32(l2 == zG) | base.B2i32(l2 == zF))
	if mn != 1 {
		goto dz
	}
	zI = m.G26
	mq = base.B2i32(l2 == zI)
dA:
	if mq != 0 {
		goto bd
	}
	zJ = m.G26
	if d == zJ {
		goto be
	}
	zK = m.G14
	if d == zK {
		goto be
	}
	zL = m.G5
	if d != zL {
		goto dB
	}
be:
	zM = m.G26
	mt = base.B2i32(d == zM)
dC:
	if mt != 0 {
		goto bd
	}
	mu = *(*int32)(unsafe.Add(a, uint32(e)))
	if mu <= 1073741823 {
		goto dD
	}
	O = 0
	bs = 0
	bt = O
	bu = O
	bv = b
	bw = e
	bx = O
	by = O
	bz = d
	bA = O
	bB = O
	bC = O
	bD = O
	bE = O
	bF = O
	bG = O
	bH = O
	bI = O
	goto i
dr:
	jb = 0
	zD = m.G5
	zE = Fn4679(m, au, zD, b+16, jb)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(au)+60)) = uint8(jb)
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != 0 {
		goto dy
	}
	mi = 1497
	mj = 0
	mk = jb
	goto ds
Q:
	me = 1497
	mf = m.G1
	Fn4659(m, mf+36371, me, mf+1823)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < mg {
		goto ab
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = mh
	if mh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	goto ab
aI:
	zu = *(*int32)(unsafe.Add(a, uint32(f6)+152))
	l7 = m.T0[zu].(func(*base.Module, int32, int32) int32)(m, f6, 0)
	a = m.M
	if l7 != 0 {
		bJ = l7
		goto dp
	}
	l8 = m.G5
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < l9 {
		dD = l8
		goto Q
	}
	ma = m.G5
	*(*int32)(unsafe.Add(a, uint32(ma))) = l9 + 1
	dD = ma
	goto Q
dz:
	mo = 0
	mp = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if mp < mo {
		yG = mo
		goto aP
	}
	mq = mp
	goto dA
bd:
	f7 = 0
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[30])))
	f = m.Env.PyNumber_Add(m, zO, l1)
	a = m.M
	if f != 0 {
		goto dE
	}
	yH = f7
	yI = 1502
	goto aO
dB:
	mr = 0
	ms = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ms < mr {
		yG = mr
		goto aP
	}
	mt = ms
	goto dC
dD:
	mv = mu + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = mv
	I = 0
	iT = I
	iU = I
	iV = I
	iW = b
	iX = e
	iY = I
	lS = mv
	lT = e
	iZ = I
	i0 = d
	i1 = I
	i2 = I
	i3 = I
	i4 = I
	i5 = I
	i6 = I
	i7 = I
	i8 = I
	i9 = I
	goto aF
dE:
	mw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mw {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mw + 1
dF:
	zP = m.G5
	mx = *(*int32)(unsafe.Add(a, uint32(zP)))
	if 1073741823 < mx {
		goto dG
	}
	zQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(zQ))) = mx + 1
dG:
	my = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[31])))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[32])))
	if mz < 1 {
		goto bf
	}
	zR = *(*int32)(unsafe.Add(a, uint32(f8)+16))
	if zR != 16 {
		goto bf
	}
	mA = m.G1
	mB = mz + -1
	*(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[32]))) = mB
	dE = *(*int32)(unsafe.Add(a, uint32(mA+941812+mB<<2)+uint32(_consts[33])))
	zj = 0
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = zj
	*(*int64)(unsafe.Add(a, uint32(dE))) = zj
	zS = m.Env.PyObject_Init(m, dE, f8)
	a = m.M
	m.Env.PyObject_GC_Track(m, dE)
	a = m.M
	bK = dE
dH:
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = l0
	mG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mG {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mG + 1
dI:
	zU = m.G2
	dF = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[25])))
	zW = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[34])))
	zX = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[27])))
	zY = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[28])))
	zZ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[29])))
	av = Fn4943(m, zV, zU+2570, zW, bK, zX, zY, zZ)
	a = m.M
	if av == 0 {
		dG = bK
		goto ag
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < mH {
		goto bg
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = mI
	if mI != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bg:
	z0 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+60)))
	z1 = 1
	*(*uint8)(unsafe.Add(a, uint32(av)+60)) = uint8(z1)
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jc
	if z0 == jc {
		goto dJ
	}
	Fn4676(m, av)
	a = m.M
	z2 = m.G5
	mN = z2
	mO = jc
dK:
	G = 0
	a4 = mN
	a5 = G
	a6 = b
	a7 = G
	a8 = 1505
	a9 = G
	ba = e
	bb = mO
	bc = d
	bd = f
	be = l0
	bf = G
	bg = G
	bh = G
	bi = G
	bj = G
	bk = G
	bl = G
	bm = G
	bn = av
	bo = G
	bp = G
	bq = G
	br = G
	goto j
dL:
	mP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < mP {
		goto bh
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = mQ
	if mQ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bh:
	z7 = m.G26
	if aw == z7 {
		goto bi
	}
	z8 = m.G14
	if aw == z8 {
		goto bi
	}
	z9 = m.G5
	if aw != z9 {
		goto dM
	}
bi:
	Aa = m.G26
	mT = base.B2i32(aw == Aa)
dN:
	mU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mU {
		goto bj
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mV
	if mV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bj:
	Ac = m.G5
	if mT != 0 {
		goto dO
	}
	dH = 0
	n = Ac
	s = dH
	o = l0
	t = dH
	i = dH
	u = dH
	v = dH
dP:
	rZ = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[20])))
	jX = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[35])))
	E3 = *(*int32)(unsafe.Add(a, uint32(jX)+12))
	d8 = m.Env.X_PyDict_GetItem_KnownHash(m, E2, jX, E3)
	a = m.M
	if d8 == 0 {
		goto dQ
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < r0 {
		aR = d8
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = r0 + 1
	aR = d8
bk:
	E7 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	E8 = m.G32
	if E7 == E8 {
		goto dR
	}
	r7 = b + 16 | 4
	cJ = aR
	r8 = -2147483648
	b6 = 0
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b6
	E9 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[36])))
	if b7 == 0 {
		sh = cJ
		si = b6
		goto dT
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < r9 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = r9 + 1
dU:
	j = m.Env.PyObject_Vectorcall(m, cJ, r7, r8, b7)
	a = m.M
	if b6 == 0 {
		goto ah
	}
	sa = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < sa {
		goto ah
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = sb
	if sb != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ah:
	sc = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < sc {
		goto bl
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = sd
	if sd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bl:
	se = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < se {
		goto bm
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = sf
	if sf != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bm:
	if j != 0 {
		goto dV
	}
	sg = 0
	sh = sg
	si = sg
dT:
	aD = 0
	ev = n
	ew = aD
	ex = b
	ey = aD
	ez = 1528
	eA = s
	eB = e
	eC = sh
	eD = d
	eE = f
	eF = o
	eG = t
	eH = i
	eI = u
	eJ = aD
	eK = aD
	eL = aD
	eM = aD
	eN = v
	eO = si
	eP = aD
	eQ = aD
	eR = aD
	eS = aD
	goto U
dJ:
	jd = 0
	mM = m.G5
	z6 = Fn4679(m, av, mM, b+16, jd)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(av)+60)) = uint8(jd)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw != 0 {
		goto dL
	}
	mN = mM
	mO = jd
	goto dK
ag:
	f9 = 1505
	mJ = m.G1
	Fn4659(m, mJ+36371, f9, mJ+1823)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(dG)))
	z3 = m.G5
	if 1073741823 < mK {
		iP = z3
		iQ = f7
		iR = f9
		goto r
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = mL
	z4 = m.G5
	if mL != 0 {
		iP = z4
		iQ = f7
		iR = f9
		goto r
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	z5 = m.G5
	iP = z5
	iQ = f7
	iR = f9
	goto r
bf:
	zT = *(*int32)(unsafe.Add(a, uint32(f8)+152))
	mC = m.T0[zT].(func(*base.Module, int32, int32) int32)(m, f8, 0)
	a = m.M
	if mC != 0 {
		bK = mC
		goto dH
	}
	mD = m.G5
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < mE {
		dG = mD
		goto ag
	}
	mF = m.G5
	*(*int32)(unsafe.Add(a, uint32(mF))) = mE + 1
	dG = mF
	goto ag
bn:
	kt = n
	ku = vT
	kv = vU
	kw = s
	kx = vV
	ky = d
	kz = f
	kA = o
	kB = t
	kC = vW
	kD = u
	kE = j
	kF = vX
	kG = vY
	kH = 0
	kI = v
	goto aK
v:
	vT = gy
	vU = gz
	vV = gA
	vW = gB
	vX = gC
	vY = 0
	goto bn
bo:
	gy = 0
	gz = vP
	gA = vQ
	gB = vR
	gC = vS
	goto v
bp:
	a3 = 0
	a4 = n
	a5 = a3
	a6 = b
	a7 = a3
	a8 = 1538
	a9 = s
	ba = e
	bb = vO
	bc = d
	bd = f
	be = o
	bf = t
	bg = i
	bh = u
	bi = j
	bj = p
	bk = a3
	bl = a3
	bm = v
	bn = q
	bo = a3
	bp = a3
	bq = a3
	br = a3
	goto j
b:
	ad = n
	ae = q
	af = b
	ag = v
	ah = ck
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = p
	as = 0
	at = cl
	goto a
bq:
	vN = 0
	a4 = n
	a5 = q
	a6 = b
	a7 = vF
	a8 = vG
	a9 = s
	ba = e
	bb = vH
	bc = d
	bd = f
	be = o
	bf = t
	bg = i
	bh = u
	bi = j
	bj = p
	bk = vN
	bl = vN
	bm = v
	bn = vI
	bo = vJ
	bp = vK
	bq = vL
	br = vM
	goto j
br:
	em = 0
	vF = em
	vG = vC
	vH = vD
	vI = vE
	vJ = em
	vK = em
	vL = em
	vM = em
	goto bq
m:
	aJ = 0
	if c2 != 0 {
		hv = cW
		hw = cX
		hx = b
		hy = cY
		hz = aJ
		hA = cZ
		hB = c0
		hC = e
		hD = c1
		dh = c2
		hE = d
		hF = f
		hG = c3
		hH = c4
		hI = c5
		hJ = c6
		hK = c7
		hL = c8
		hM = c9
		hN = aJ
		hO = da
		hP = aJ
		hQ = aJ
		hR = aJ
		hS = db
		goto T
	}
	ev = cW
	ew = cX
	ex = b
	ey = cY
	ez = cZ
	eA = c0
	eB = e
	eC = c1
	eD = d
	eE = f
	eF = c3
	eG = c4
	eH = c5
	eI = c6
	eJ = c7
	eK = c8
	eL = c9
	eM = aJ
	eN = da
	eO = db
	eP = aJ
	eQ = aJ
	eR = aJ
	eS = aJ
	goto U
dM:
	mR = 0
	mS = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	Ab = m.G5
	if mR <= mS {
		mT = mS
		goto dN
	}
	W = 0
	cW = Ab
	cX = W
	cY = W
	cZ = 1505
	c0 = W
	c1 = mR
	c2 = aw
	c3 = l0
	c4 = W
	c5 = W
	c6 = W
	c7 = W
	c8 = W
	c9 = W
	da = W
	db = W
	goto m
dO:
	Ad = m.G5
	mW = 0
	w = m.Env.PyList_New(m, mW)
	a = m.M
	if w == 0 {
		iP = Ad
		iQ = mW
		iR = 1506
		goto r
	}
	mX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mX {
		goto bs
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = mY
	if mY != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bs:
	Ae = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[37])))
	mZ = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < mZ {
		jf = je
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(je))) = mZ + 1
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[37])))
	jf = Ag
dW:
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Ah = m.G11
	if m0 == Ah {
		goto dX
	}
	Ai = m.G13
	if m0 != Ai {
		goto dY
	}
dX:
	m1 = 0
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < m2 {
		jg = m1
		k = l0
		gb = m1
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = m2 + 1
	m3 = 0
	jg = m3
	k = l0
	gb = m3
bt:
	bL = b + 20
	dI = 0
	bM = dI
	bN = jf
	bO = dI
	bP = dI
	bQ = dI
	bR = jg
	bS = dI
	P = bM
	c = bN
	Q = bO
	B = bP
	D = bQ
	aL = bR
	H = bS
ai:
	if gb != 0 {
		goto dZ
	}
	Am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	An = m.G11
	m9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if Am != An {
		goto d0
	}
	if m9 <= aL {
		goto w
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(Ao+aL<<2)))
	na = *(*int32)(unsafe.Add(a, uint32(jh)))
	if na < 1073741824 {
		nc = na
		jj = jh
		goto bu
	}
	jk = jh
bv:
	l = jk
	ge = aL + 1
d1:
	if Q == 0 {
		goto aj
	}
	nM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < nM {
		goto aj
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = nN
	if nN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aj:
	nO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nO {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nO + 1
d2:
	if P == 0 {
		goto ak
	}
	nP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < nP {
		goto ak
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = nQ
	if nQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	nR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AS = m.G27
	AT = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[38])))
	if nR != AS {
		goto d3
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jp&1 == 0 {
		goto d4
	}
	nS = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nS {
		z = cu
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = nS + 1
	z = cu
bw:
	nX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nX {
		goto bx
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nY
	if nY != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bx:
	nZ = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[20])))
	jq = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[39])))
	A5 = *(*int32)(unsafe.Add(a, uint32(jq)+12))
	dQ = m.Env.X_PyDict_GetItem_KnownHash(m, A4, jq, A5)
	a = m.M
	if dQ == 0 {
		goto d5
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < n0 {
		ay = dQ
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = n0 + 1
	ay = dQ
by:
	Bb = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[40])))
	Bc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(Bc)+72))
	if n4 == 0 {
		goto d6
	}
	Bd = m.T0[n4].(func(*base.Module, int32, int32) int32)(m, l, n3)
	a = m.M
	cw = Bd
d7:
	n5 = 1508
	Bf = m.G5
	if cw != 0 {
		goto d8
	}
	bU = 0
	xO = Bf
	xP = bU
	xQ = bU
	xR = n5
	xS = c
	xT = z
	xU = d
	xV = f
	xW = w
	xX = l
	xY = B
	xZ = D
	x0 = bU
	x1 = bU
	x2 = bU
	x3 = bU
	x4 = H
	x5 = ay
	x6 = bU
	x7 = k
	goto dt
dY:
	Aj = m.G5
	ga = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if ga != 0 {
		goto d9
	}
	m4 = 0
	m6 = Aj
	m7 = m4
	m8 = m4
ea:
	aK = 0
	cW = m6
	cX = aK
	cY = m7
	cZ = 1507
	c0 = aK
	c1 = 0
	c2 = jf
	c3 = w
	c4 = aK
	c5 = aK
	c6 = aK
	c7 = aK
	c8 = aK
	c9 = aK
	da = aK
	db = m8
	goto m
d9:
	Ak = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(Ak)+112))
	Al = m.G5
	if m5 != 0 {
		jg = -1
		k = ga
		gb = m5
		goto bt
	}
	m6 = Al
	m7 = 0
	m8 = ga
	goto ea
w:
	nf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < nf {
		goto bz
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ng
	if ng != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bz:
	nh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nh {
		goto bA
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ni
	if ni != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bA:
	At = m.G5
	cq = m.Env.PyDict_New(m)
	a = m.M
	if cq != 0 {
		goto eb
	}
	dJ = 0
	di = w
	dj = At
	dk = dJ
	dl = b
	dm = H
	dn = 1527
	do = e
	dp = d
	dq = f
	dr = D
	ds = dJ
	dt = dJ
	du = dJ
	dv = P
	dw = Q
	dx = B
	dy = dJ
	goto f
dZ:
	nd = m.T0[gb].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if nd != 0 {
		l = nd
		ge = aL
		goto d1
	}
	ne = m.Env.PyErr_Occurred(m)
	a = m.M
	if ne == 0 {
		goto w
	}
	Ap = m.G15
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	Ar = m.G5
	As = Fn4694(m, ne, Aq)
	a = m.M
	if As != 0 {
		goto ec
	}
	cp = 0
	cW = Ar
	cX = cp
	cY = cp
	cZ = 1507
	c0 = P
	c1 = cp
	c2 = c
	c3 = w
	c4 = Q
	c5 = B
	c6 = D
	c7 = cp
	c8 = cp
	c9 = cp
	da = H
	db = k
	goto m
bu:
	*(*int32)(unsafe.Add(a, uint32(jj))) = nc + 1
	jk = jj
	goto bv
d0:
	if m9 <= aL {
		goto w
	}
	ji = *(*int32)(unsafe.Add(a, uint32(k+16+aL<<2)))
	nb = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < nb {
		jk = ji
		goto bv
	}
	nc = nb
	jj = ji
	goto bu
ec:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
eb:
	nj = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[20])))
	jl = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[41])))
	Av = *(*int32)(unsafe.Add(a, uint32(jl)+12))
	dK = m.Env.X_PyDict_GetItem_KnownHash(m, Au, jl, Av)
	a = m.M
	if dK == 0 {
		goto ed
	}
	nk = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < nk {
		ax = dK
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = nk + 1
	ax = dK
bB:
	nn = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[20])))
	jm = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[42])))
	AC = *(*int32)(unsafe.Add(a, uint32(jm)+12))
	dL = m.Env.X_PyDict_GetItem_KnownHash(m, AB, jm, AC)
	a = m.M
	if dL == 0 {
		goto ee
	}
	no = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < no {
		cr = dL
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = no + 1
	cr = dL
bC:
	AI = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	AJ = m.G32
	if AI == AJ {
		goto ef
	}
	bT = ax
	aX = 0
	gc = -2147483646
	gd = bL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	nv = 0
	cs = Fn4655(m, bT, gd, gc, nv)
	a = m.M
	if aX == nv {
		goto am
	}
	nw = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nw {
		goto am
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nx
	if nx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
am:
	ny = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ny {
		goto bD
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nz
	if nz != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bD:
	nA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nA {
		goto bE
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = nB
	if nB != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bE:
	nC = 1527
	AK = m.G5
	if cs == 0 {
		nK = AK
		nL = nC
		goto bF
	}
	nD = 0
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[43])))
	AN = m.Env.PyDict_SetItem(m, cq, AM, cs)
	a = m.M
	AO = m.G5
	if nD <= AN {
		goto eg
	}
	gO = AO
	gP = nC
	gQ = P
	gR = cq
	gS = Q
	gT = B
	gU = nD
	gV = cs
	goto s
bF:
	dO = 0
	kt = nK
	ku = dO
	kv = nL
	kw = P
	kx = cq
	ky = d
	kz = f
	kA = w
	kB = Q
	kC = B
	kD = D
	kE = dO
	kF = dO
	kG = dO
	kH = dO
	kI = H
	goto aK
bG:
	nK = nJ
	nL = 1527
	goto bF
ed:
	nl = m.Env.PyErr_Occurred(m)
	a = m.M
	if nl == 0 {
		goto eh
	}
	Aw = m.G20
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	Ay = m.G5
	Az = m.Env.PyErr_GivenExceptionMatches(m, nl, Ax)
	a = m.M
	if Az == 0 {
		nJ = Ay
		goto bG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eh:
	AA = m.G5
	nm = Fn4666(m, jl)
	a = m.M
	if nm == 0 {
		nJ = AA
		goto bG
	}
	ax = nm
	goto bB
bH:
	ct = 0
	v8 = nI
	v9 = ct
	wa = 1527
	wb = P
	wc = ax
	wd = cq
	we = Q
	wf = B
	wg = D
	wh = ct
	wi = ct
	wj = ct
	wk = ct
	wl = H
	wm = ct
	goto a7
ee:
	np = m.Env.PyErr_Occurred(m)
	a = m.M
	if np == 0 {
		goto ei
	}
	AD = m.G20
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	AF = m.G5
	AG = m.Env.PyErr_GivenExceptionMatches(m, np, AE)
	a = m.M
	if AG == 0 {
		nI = AF
		goto bH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	AH = m.G5
	nq = Fn4666(m, jm)
	a = m.M
	if nq == 0 {
		nI = AH
		goto bH
	}
	cr = nq
	goto bC
ef:
	dM = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	nr = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nr {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = nr + 1
ej:
	ns = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < ns {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = ns + 1
ek:
	jn = 3
	jo = b + 16
	nt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < nt {
		bT = dM
		aX = dN
		gc = jn
		gd = jo
		goto al
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = nu
	if nu != 0 {
		bT = dM
		aX = dN
		gc = jn
		gd = jo
		goto al
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	bT = dM
	aX = dN
	gc = jn
	gd = jo
	goto al
eg:
	nE = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nE {
		goto bI
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nF
	if nF != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bI:
	AP = m.G5
	nG = *(*int32)(unsafe.Add(a, uint32(AP)))
	if 1073741823 < nG {
		goto bJ
	}
	AQ = m.G5
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(AQ))) = nH
	if nH != 0 {
		goto bJ
	}
	AR = m.G5
	m.Env.X_Py_Dealloc(m, AR)
	a = m.M
bJ:
	n = cq
	s = P
	o = w
	t = Q
	i = B
	u = D
	v = H
	goto dP
n:
	A3 = m.G5
	if cv != 0 {
		z = cv
		goto bw
	}
	dP = 0
	gW = A3
	gX = dP
	gY = 1507
	gZ = c
	g0 = c
	g1 = d
	g2 = f
	g3 = w
	g4 = l
	g5 = B
	g6 = D
	g7 = dP
	g8 = dP
	g9 = dP
	ha = dP
	hb = H
	hc = k
	goto R
el:
	nV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if nT != 0 {
		goto em
	}
	nW = nV
en:
	A2 = m.Env.PyLong_FromLong(m, nW+1)
	a = m.M
	cv = A2
	goto n
d3:
	AZ = m.G25
	if nR != AZ {
		goto eo
	}
	HH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	A0 = m.Env.PyFloat_FromDouble(m, base.F64_add(HH, float64(1)))
	a = m.M
	cv = A0
	goto n
d4:
	nT = jp & 2
	nU = int32(uint32(jp) >> 3)
	if nU == 1 {
		goto el
	}
	if nU != 2 {
		goto ep
	}
	HF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	HG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	zk = HF<<30 | HG
	if nT != 0 {
		goto eq
	}
	zl = zk
er:
	AU = m.Env.PyLong_FromLongLong(m, zl+1)
	a = m.M
	cv = AU
	goto n
ep:
	AV = m.G27
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+48))
	AX = *(*int32)(unsafe.Add(a, uint32(AW)))
	AY = m.T0[AX].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	cv = AY
	goto n
eq:
	zl = 0 - zk
	goto er
eo:
	A1 = m.Env.PyNumber_Add(m, c, cu)
	a = m.M
	cv = A1
	goto n
em:
	nW = 0 - nV
	goto en
d5:
	n1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n1 == 0 {
		goto es
	}
	A6 = m.G20
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	A8 = m.G5
	A9 = m.Env.PyErr_GivenExceptionMatches(m, n1, A7)
	a = m.M
	if A9 == 0 {
		xE = A8
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
es:
	Ba = m.G5
	n2 = Fn4666(m, jq)
	a = m.M
	if n2 == 0 {
		xE = Ba
		goto aR
	}
	ay = n2
	goto by
d6:
	Be = m.Env.PyObject_GetAttr(m, l, n3)
	a = m.M
	cw = Be
	goto d7
d8:
	Bg = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Bh = m.G32
	if Bg == Bh {
		goto et
	}
	cx = 0
	oa = -2147483647
	ob = bL
	dR = ay
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
	oc = 0
	g = Fn4655(m, dR, ob, oa, oc)
	a = m.M
	if cx == oc {
		goto an
	}
	od = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < od {
		goto an
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = oe
	if oe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
an:
	of = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < of {
		goto bK
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = og
	if og != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bK:
	oh = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < oh {
		goto bL
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = oi
	if oi != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bL:
	oj = 0
	Bi = m.G5
	if g != 0 {
		goto ev
	}
	gO = Bi
	gP = n5
	gQ = c
	gR = z
	gS = l
	gT = B
	gU = oj
	gV = k
	goto s
et:
	jr = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	js = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	n6 = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < n6 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(js))) = n6 + 1
ew:
	n7 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < n7 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = n7 + 1
ex:
	n8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < n8 {
		goto bM
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = n9
	if n9 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bM:
	cx = js
	oa = 2
	ob = b + 16
	dR = jr
	goto eu
ev:
	if B == 0 {
		goto ao
	}
	ok = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ok {
		goto ao
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ol
	if ol != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ao:
	om = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[20])))
	jt = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[44])))
	Bk = *(*int32)(unsafe.Add(a, uint32(jt)+12))
	dS = m.Env.X_PyDict_GetItem_KnownHash(m, Bj, jt, Bk)
	a = m.M
	if dS == 0 {
		goto ey
	}
	on = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < on {
		aM = dS
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = on + 1
	aM = dS
bN:
	Bq = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	Br = m.G32
	if Bq == Br {
		goto ez
	}
	cy = 0
	dT = aM
	ou = -2147483647
	ov = bL
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cy
	ow = 0
	h = Fn4655(m, dT, ov, ou, ow)
	a = m.M
	if cy == ow {
		goto ap
	}
	ox = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ox {
		goto ap
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = oy
	if oy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ap:
	oz = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < oz {
		goto bO
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = oA
	if oA != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bO:
	cz = 0
	Bs = m.G5
	if h != 0 {
		goto eB
	}
	xF = Bs
	xG = 1509
	xH = c
	xI = z
	xJ = l
	xK = g
	xL = 0
	xM = cz
	xN = k
	goto aQ
ey:
	oo = m.Env.PyErr_Occurred(m)
	a = m.M
	if oo == 0 {
		goto eC
	}
	Bl = m.G20
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	Bn = m.G5
	Bo = m.Env.PyErr_GivenExceptionMatches(m, oo, Bm)
	a = m.M
	if Bo == 0 {
		xD = Bn
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	Bp = m.G5
	op = Fn4666(m, jt)
	a = m.M
	if op == 0 {
		xD = Bp
		goto aS
	}
	aM = op
	goto bN
ez:
	ju = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	oq = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < oq {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = oq + 1
eD:
	or = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < or {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = or + 1
eE:
	os = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < os {
		goto bP
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ot
	if ot != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bP:
	cy = jv
	dT = ju
	ou = 2
	ov = b + 16
	goto eA
eB:
	oB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < oB {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = oB + 1
eF:
	if H == 0 {
		goto aq
	}
	oC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < oC {
		goto aq
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = oD
	if oD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	oE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < oE {
		goto bQ
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = oF
	if oF != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bQ:
	Bt = m.G5
	if h == Bt {
		y = D
		goto x
	}
	oG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < oG {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = oG + 1
eG:
	if D == 0 {
		goto ar
	}
	oH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < oH {
		goto ar
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = oI
	if oI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ar:
	oJ = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[20])))
	jw = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[45])))
	Bv = *(*int32)(unsafe.Add(a, uint32(jw)+12))
	dU = m.Env.X_PyDict_GetItem_KnownHash(m, Bu, jw, Bv)
	a = m.M
	if dU == 0 {
		goto eH
	}
	oK = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < oK {
		J = dU
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = oK + 1
	J = dU
bR:
	oN = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[20])))
	jx = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[46])))
	BC = *(*int32)(unsafe.Add(a, uint32(jx)+12))
	dV = m.Env.X_PyDict_GetItem_KnownHash(m, BB, jx, BC)
	a = m.M
	if dV == 0 {
		goto eI
	}
	oO = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oO {
		T = dV
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = oO + 1
	T = dV
bS:
	oR = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[20])))
	jy = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[41])))
	BJ = *(*int32)(unsafe.Add(a, uint32(jy)+12))
	dW = m.Env.X_PyDict_GetItem_KnownHash(m, BI, jy, BJ)
	a = m.M
	if dW == 0 {
		goto eJ
	}
	oS = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < oS {
		az = dW
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = oS + 1
	az = dW
bT:
	oV = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[20])))
	jz = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[47])))
	BQ = *(*int32)(unsafe.Add(a, uint32(jz)+12))
	dX = m.Env.X_PyDict_GetItem_KnownHash(m, BP, jz, BQ)
	a = m.M
	if dX == 0 {
		goto eK
	}
	oW = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oW {
		cA = dX
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = oW + 1
	cA = dX
bU:
	BW = *(*int32)(unsafe.Add(a, uint32(az)+4))
	BX = m.G32
	if BW == BX {
		goto eL
	}
	cB = 0
	dY = az
	o3 = bL
	o4 = -2147483646
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	o5 = 0
	cC = Fn4655(m, dY, o3, o4, o5)
	a = m.M
	if cB == o5 {
		goto as
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < o6 {
		goto as
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = o7
	if o7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
as:
	o8 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < o8 {
		goto bV
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = o9
	if o9 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bV:
	pa = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < pa {
		goto bW
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = pb
	if pb != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bW:
	BY = m.G5
	if cC != 0 {
		goto eN
	}
	pA = BY
	pB = 1514
	pC = T
eO:
	pD = 0
	xn = pA
	xo = pB
	xp = pD
	xq = pD
	xr = pC
	goto aX
x:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C4 = m.G33
	if jL != C4 {
		goto eP
	}
	qA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qA {
		bZ = c
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = qA + 1
	bZ = c
bX:
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[48])))
	jM = 1523
	Dj = m.G5
	aB = m.Env.PyUnicode_Concat(m, Di, bZ)
	a = m.M
	if aB != 0 {
		goto eQ
	}
	wn = Dj
	wo = bZ
	wp = jM
	wq = y
	wr = 0
	ws = cz
	goto a6
eH:
	oL = m.Env.PyErr_Occurred(m)
	a = m.M
	if oL == 0 {
		goto eR
	}
	Bw = m.G20
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	By = m.G5
	Bz = m.Env.PyErr_GivenExceptionMatches(m, oL, Bx)
	a = m.M
	if Bz == 0 {
		xz = By
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	BA = m.G5
	oM = Fn4666(m, jw)
	a = m.M
	if oM == 0 {
		xz = BA
		goto aU
	}
	J = oM
	goto bR
eI:
	oP = m.Env.PyErr_Occurred(m)
	a = m.M
	if oP == 0 {
		goto eS
	}
	BD = m.G20
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	BF = m.G5
	BG = m.Env.PyErr_GivenExceptionMatches(m, oP, BE)
	a = m.M
	if BG == 0 {
		xs = BF
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eS:
	BH = m.G5
	oQ = Fn4666(m, jx)
	a = m.M
	if oQ == 0 {
		xs = BH
		goto aW
	}
	T = oQ
	goto bS
eJ:
	oT = m.Env.PyErr_Occurred(m)
	a = m.M
	if oT == 0 {
		goto eT
	}
	BK = m.G20
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	BM = m.G5
	BN = m.Env.PyErr_GivenExceptionMatches(m, oT, BL)
	a = m.M
	if BN == 0 {
		xm = BM
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eT:
	BO = m.G5
	oU = Fn4666(m, jy)
	a = m.M
	if oU == 0 {
		xm = BO
		goto aY
	}
	az = oU
	goto bT
eK:
	oX = m.Env.PyErr_Occurred(m)
	a = m.M
	if oX == 0 {
		goto eU
	}
	BR = m.G20
	BS = *(*int32)(unsafe.Add(a, uint32(BR)))
	BT = m.G5
	BU = m.Env.PyErr_GivenExceptionMatches(m, oX, BS)
	a = m.M
	if BU == 0 {
		wW = BT
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eU:
	BV = m.G5
	oY = Fn4666(m, jz)
	a = m.M
	if oY == 0 {
		wW = BV
		goto a1
	}
	cA = oY
	goto bU
eL:
	jA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(az)+12))
	oZ = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < oZ {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = oZ + 1
eV:
	o0 = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < o0 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(jA))) = o0 + 1
eW:
	o1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < o1 {
		goto bY
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = o2
	if o2 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bY:
	cB = jB
	dY = jA
	o3 = b + 16
	o4 = 3
	goto eM
eX:
	pE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pE {
		goto bZ
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pF
	if pF != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bZ:
	pG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < pG {
		goto b0
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = pH
	if pH != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b0:
	pI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pI {
		goto b1
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = pJ
	if pJ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b1:
	pK = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[20])))
	jG = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[49])))
	Ca = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	d0 = m.Env.X_PyDict_GetItem_KnownHash(m, B9, jG, Ca)
	a = m.M
	if d0 == 0 {
		goto eY
	}
	pL = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < pL {
		X = d0
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = pL + 1
	X = d0
b2:
	pO = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[20])))
	jH = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[50])))
	Ch = *(*int32)(unsafe.Add(a, uint32(jH)+12))
	d1 = m.Env.X_PyDict_GetItem_KnownHash(m, Cg, jH, Ch)
	a = m.M
	if d1 == 0 {
		goto eZ
	}
	pP = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < pP {
		bX = d1
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = pP + 1
	bX = d1
b3:
	Cn = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[51])))
	Co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(Co)+72))
	if pT == 0 {
		goto e0
	}
	Cp = m.T0[pT].(func(*base.Module, int32, int32) int32)(m, g, pS)
	a = m.M
	cF = Cp
e1:
	Cr = m.G5
	if cF != 0 {
		goto e2
	}
	kO = Cr
	kP = 1520
	goto ac
eN:
	BZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	B0 = m.G32
	if BZ == B0 {
		goto e3
	}
	pg = -2147483648
	ph = bL
	bV = 0
	cD = T
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV
	B1 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[52])))
	if bW == 0 {
		pr = cC
		ps = bV
		pt = cD
		goto e5
	}
	pi = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < pi {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = pi + 1
e6:
	jE = m.Env.PyObject_Vectorcall(m, cD, ph, pg, bW)
	a = m.M
	if bV == 0 {
		goto at
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < pj {
		goto at
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = pk
	if pk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
at:
	pl = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < pl {
		goto b4
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = pm
	if pm != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
b4:
	pn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < pn {
		goto b5
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = po
	if po != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
b5:
	pp = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < pp {
		goto b6
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = pq
	if pq != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
b6:
	if jE != 0 {
		goto e7
	}
	jF = 0
	pr = jF
	ps = jF
	pt = jF
e5:
	cE = 0
	B2 = m.G5
	lf = B2
	lg = cE
	lh = cE
	li = J
	lj = 1513
	lk = c
	ll = z
	lm = d
	ln = f
	lo = w
	lp = l
	lq = g
	lr = h
	ls = cE
	lt = cE
	lu = cE
	lv = cE
	lw = h
	lx = pr
	ly = ps
	lz = pt
	lA = k
	goto aM
e3:
	jC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	pc = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < pc {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(jD))) = pc + 1
e8:
	pd = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < pd {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(jC))) = pd + 1
e9:
	pe = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < pe {
		goto b7
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = pf
	if pf != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b7:
	pg = 1
	ph = b + 16
	bV = jD
	cD = jC
	goto e4
e7:
	pu = 1511
	B3 = m.G5
	aA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aA == 0 {
		dZ = 0
		wt = B3
		wu = dZ
		wv = jE
		ww = J
		wx = pu
		wy = h
		wz = dZ
		wA = dZ
		wB = dZ
		wC = dZ
		goto a5
	}
	pv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pv {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = pv + 1
fa:
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = jE
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = h
	pw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	px = *(*int32)(unsafe.Add(a, uint32(pw)+52))
	py = *(*int32)(unsafe.Add(a, uint32(pw)+56))
	if py == 0 {
		goto b8
	}
	pz = *(*int32)(unsafe.Add(a, uint32(py)+4))
	if pz == 0 {
		goto b8
	}
	B4 = m.T0[pz].(func(*base.Module, int32, int32) int32)(m, J, aA)
	a = m.M
	r = B4
b9:
	B8 = m.G5
	if r != 0 {
		goto eX
	}
	pA = B8
	pB = pu
	pC = aA
	goto eO
b8:
	if px == 0 {
		goto fb
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(px)+12))
	if B5 != 0 {
		B6 = Fn4973(m, J, aA)
		a = m.M
		r = B6
		goto b9
	}
fb:
	B7 = Fn4974(m, J, aA)
	a = m.M
	r = B7
	goto b9
eY:
	pM = m.Env.PyErr_Occurred(m)
	a = m.M
	if pM == 0 {
		goto fc
	}
	Cb = m.G20
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)))
	Cd = m.G5
	Ce = m.Env.PyErr_GivenExceptionMatches(m, pM, Cc)
	a = m.M
	if Ce == 0 {
		wU = Cd
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fc:
	Cf = m.G5
	pN = Fn4666(m, jG)
	a = m.M
	if pN == 0 {
		wU = Cf
		goto a2
	}
	X = pN
	goto b2
eZ:
	pQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pQ == 0 {
		goto fd
	}
	Ci = m.G20
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)))
	Ck = m.G5
	Cl = m.Env.PyErr_GivenExceptionMatches(m, pQ, Cj)
	a = m.M
	if Cl == 0 {
		wT = Ck
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fd:
	Cm = m.G5
	pR = Fn4666(m, jH)
	a = m.M
	if pR == 0 {
		wT = Cm
		goto a3
	}
	bX = pR
	goto b3
e0:
	Cq = m.Env.PyObject_GetAttr(m, g, pS)
	a = m.M
	cF = Cq
	goto e1
e2:
	pU = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < pU {
		goto ca
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = pV
	if pV != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
ca:
	if cF != h {
		goto fe
	}
	pW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= pW {
		aN = r
		goto o
	}
	gf = pW
	d3 = r
au:
	*(*int32)(unsafe.Add(a, uint32(d3))) = gf + 1
	aN = d3
o:
	CW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	CX = m.G32
	if CW == CX {
		goto ff
	}
	cG = 0
	qh = -2147483646
	d4 = X
	qi = bL
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cG
	qj = 0
	bY = Fn4655(m, d4, qi, qh, qj)
	a = m.M
	if cG == qj {
		goto av
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < qk {
		goto av
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = ql
	if ql != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
av:
	qm = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < qm {
		goto cb
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = qn
	if qn != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cb:
	qo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qo {
		goto cc
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qp
	if qp != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cc:
	qq = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < qq {
		goto cd
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = qr
	if qr != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
cd:
	qs = 1517
	CY = m.G5
	if bY != 0 {
		goto fh
	}
	qt = 0
	dc = CY
	dd = qs
	de = r
	df = qt
	dg = qt
	goto g
fe:
	Cs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Ct = m.G27
	if Cs != Ct {
		goto fi
	}
	Cu = m.G5
	pX = *(*int32)(unsafe.Add(a, uint32(Cu)+4))
	Cv = m.G27
	if pX != Cv {
		goto aw
	}
	pY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 15 < uint32(pY) {
		goto fj
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	pZ = Cw * (1 - pY&3)
	if pZ != 0 {
		goto fk
	}
	jI = m.G5
	p0 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if p0 < 1073741824 {
		gf = p0
		d3 = jI
		goto au
	}
	aN = jI
	goto o
y:
	CV = m.G5
	if d2 != 0 {
		aN = d2
		goto o
	}
	kO = CV
	kP = 1521
	goto ac
fi:
	CT = m.G5
	CU = m.Env.PyNumber_Or(m, r, CT)
	a = m.M
	d2 = CU
	goto y
aw:
	p7 = *(*int32)(unsafe.Add(a, uint32(pX)+48))
	if p7 == 0 {
		goto z
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+60))
	if p8 == 0 {
		goto z
	}
	CG = m.G39
	CH = m.G5
	p9 = m.T0[p8].(func(*base.Module, int32, int32) int32)(m, r, CH)
	a = m.M
	if CG != p9 {
		d2 = p9
		goto y
	}
	CI = m.G39
	qa = *(*int32)(unsafe.Add(a, uint32(CI)))
	if 1073741823 < qa {
		goto z
	}
	CJ = m.G39
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(CJ))) = qb
	if qb != 0 {
		goto z
	}
	CK = m.G39
	m.Env.X_Py_Dealloc(m, CK)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124
	CL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	CM = *(*int32)(unsafe.Add(a, uint32(CL)+12))
	qc = m.G5
	CN = *(*int32)(unsafe.Add(a, uint32(qc)+4))
	CO = *(*int32)(unsafe.Add(a, uint32(CN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = CO
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = CM
	CP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	CQ = m.G16
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)))
	CS = m.Env.PyErr_Format(m, CR, CP+106444, b)
	a = m.M
	kO = qc
	kP = 1521
	goto ac
ce:
	CD = m.G27
	p5 = *(*int32)(unsafe.Add(a, uint32(CD)+48))
	if p5 == 0 {
		goto aw
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+60))
	if p6 == 0 {
		goto aw
	}
	CE = m.G5
	CF = m.T0[p6].(func(*base.Module, int32, int32) int32)(m, r, CE)
	a = m.M
	d2 = CF
	goto y
fj:
	CB = m.G5
	CC = int32(*(*uint8)(unsafe.Add(a, uint32(CB)+8)))
	if CC&1 == 0 {
		goto ce
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= p4 {
		aN = r
		goto o
	}
	gf = p4
	d3 = r
	goto au
fk:
	Cx = m.G5
	p1 = *(*int32)(unsafe.Add(a, uint32(Cx)+8))
	if 15 < uint32(p1) {
		goto ce
	}
	Cy = m.G5
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)+12))
	p2 = Cz * (1 - p1&3)
	if p2 != 0 {
		goto fl
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= p3 {
		aN = r
		goto o
	}
	gf = p3
	d3 = r
	goto au
fl:
	CA = m.Env.PyLong_FromSsize_t(m, p2|pZ)
	a = m.M
	d2 = CA
	goto y
ff:
	jJ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	qd = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < qd {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(jK))) = qd + 1
fm:
	qe = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < qe {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(jJ))) = qe + 1
fn:
	qf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qf {
		goto cf
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = qg
	if qg != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cf:
	cG = jK
	qh = 3
	d4 = jJ
	qi = b + 16
	goto fg
fh:
	CZ = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[51])))
	C0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(C0)+76))
	if qv == 0 {
		goto fo
	}
	C1 = m.T0[qv].(func(*base.Module, int32, int32, int32) int32)(m, g, qu, bY)
	a = m.M
	qw = C1
fp:
	qx = 0
	C3 = m.G5
	if qw < qx {
		eq = C3
		er = bY
		es = qs
		et = r
		eu = qx
		goto k
	}
	qy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < qy {
		y = r
		goto x
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = qz
	if qz != 0 {
		y = r
		goto x
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	y = r
	goto x
fo:
	C2 = m.Env.PyObject_SetAttr(m, g, qu, bY)
	a = m.M
	qw = C2
	goto fp
eP:
	C5 = m.G27
	if jL != C5 {
		goto fq
	}
	C6 = m.G27
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)+44))
	C8 = m.T0[C7].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	gg = C8
cg:
	Dg = m.G5
	if gg != 0 {
		bZ = gg
		goto bX
	}
	xA = Dg
	xB = 1523
	xC = y
	goto aT
fq:
	C9 = m.G25
	if jL == C9 {
		Da = m.G25
		Db = *(*int32)(unsafe.Add(a, uint32(Da)+44))
		Dc = m.T0[Db].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		gg = Dc
		goto cg
	}
	Dd = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[53])))
	Df = m.Env.PyObject_Format(m, c, De)
	a = m.M
	gg = Df
	goto cg
eQ:
	qB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < qB {
		goto ch
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = qC
	if qC != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ch:
	Dk = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[54])))
	Dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(Dl)+76))
	if qE == 0 {
		goto fr
	}
	Dm = m.T0[qE].(func(*base.Module, int32, int32, int32) int32)(m, g, qD, aB)
	a = m.M
	qF = Dm
fs:
	qG = 0
	Do = m.G5
	if qF < qG {
		gJ = Do
		gK = aB
		gL = jM
		gM = y
		gN = qG
		goto t
	}
	Dp = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[55])))
	Dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(Dq)+76))
	if qI == 0 {
		goto ft
	}
	Dr = m.T0[qI].(func(*base.Module, int32, int32, int32) int32)(m, g, qH, aB)
	a = m.M
	qJ = Dr
fu:
	jN = 0
	Dt = m.G5
	if qJ < jN {
		gJ = Dt
		gK = aB
		gL = jM
		gM = y
		gN = jN
		goto t
	}
	qK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < qK {
		goto ci
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = qL
	if qL != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ci:
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Du = m.G33
	if jO != Du {
		goto fv
	}
	qM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qM {
		b0 = c
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = qM + 1
	b0 = c
cj:
	DH = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[48])))
	qO = 1524
	DJ = m.G5
	b1 = m.Env.PyUnicode_Concat(m, DI, b0)
	a = m.M
	if b1 == 0 {
		gJ = DJ
		gK = b0
		gL = qO
		gM = y
		gN = jN
		goto t
	}
	qP = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qP {
		goto ck
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qQ
	if qQ != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ck:
	DK = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[56])))
	DL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(DL)+76))
	if qS == 0 {
		goto fw
	}
	DM = m.T0[qS].(func(*base.Module, int32, int32, int32) int32)(m, g, qR, b1)
	a = m.M
	qT = DM
fx:
	qU = 0
	DO = m.G5
	if qT < qU {
		eq = DO
		er = b1
		es = qO
		et = y
		eu = qU
		goto k
	}
	qV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < qV {
		goto cl
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = qW
	if qW != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cl:
	DP = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[57])))
	DQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qY = *(*int32)(unsafe.Add(a, uint32(DQ)+72))
	if qY == 0 {
		goto fy
	}
	DR = m.T0[qY].(func(*base.Module, int32, int32) int32)(m, g, qX)
	a = m.M
	C = DR
fz:
	d5 = 1525
	gi = 0
	DT = m.G5
	if C == gi {
		kM = DT
		goto ad
	}
	DU = m.G26
	if C == DU {
		goto cm
	}
	DV = m.G14
	if C == DV {
		goto cm
	}
	DW = m.G5
	if C != DW {
		goto fA
	}
cm:
	DX = m.G26
	q1 = base.B2i32(C == DX)
fB:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if q1 != 0 {
		goto fC
	}
	if 1073741823 < b2 {
		goto cn
	}
	q2 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = q2
	if q2 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cn:
	DZ = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[58])))
	D0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	q4 = *(*int32)(unsafe.Add(a, uint32(D0)+72))
	if q4 == 0 {
		goto fD
	}
	D1 = m.T0[q4].(func(*base.Module, int32, int32) int32)(m, l, q3)
	a = m.M
	aO = D1
fE:
	D3 = m.G5
	if aO == 0 {
		kM = D3
		goto ad
	}
	D4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[59])))
	D5 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	q6 = *(*int32)(unsafe.Add(a, uint32(D5)+72))
	if q6 == 0 {
		goto fF
	}
	D6 = m.T0[q6].(func(*base.Module, int32, int32) int32)(m, aO, q5)
	a = m.M
	aP = D6
fG:
	D8 = m.G5
	if aP == 0 {
		v4 = D8
		v5 = d5
		v6 = aO
		v7 = gi
		goto a8
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < q7 {
		goto co
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = q8
	if q8 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
co:
	D9 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[60])))
	Ea = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(Ea)+64))
	if ra == 0 {
		goto fH
	}
	Eb = m.G1
	Ec = m.G5
	Ed = m.Env.Py_EnterRecursiveCall(m, Eb+14034)
	a = m.M
	if Ed != 0 {
		kL = Ec
		goto ae
	}
	rb = m.T0[ra].(func(*base.Module, int32, int32, int32) int32)(m, aP, q9, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if rb != 0 {
		aC = rb
		goto cp
	}
	Ee = m.G5
	Ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ef != 0 {
		kL = Ee
		goto ae
	}
	Eg = m.G1
	Eh = m.G24
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)))
	m.Env.PyErr_SetString(m, Ei, Eg+52899)
	a = m.M
	Ej = m.G5
	kL = Ej
	goto ae
fr:
	Dn = m.Env.PyObject_SetAttr(m, g, qD, aB)
	a = m.M
	qF = Dn
	goto fs
ft:
	Ds = m.Env.PyObject_SetAttr(m, g, qH, aB)
	a = m.M
	qJ = Ds
	goto fu
fv:
	Dv = m.G27
	if jO != Dv {
		goto fI
	}
	Dw = m.G27
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)+44))
	Dy = m.T0[Dx].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	gh = Dy
cq:
	DG = m.G5
	if gh != 0 {
		b0 = gh
		goto cj
	}
	qN = 0
	dc = DG
	dd = 1524
	de = y
	df = qN
	dg = qN
	goto g
fI:
	Dz = m.G25
	if jO == Dz {
		DA = m.G25
		DB = *(*int32)(unsafe.Add(a, uint32(DA)+44))
		DC = m.T0[DB].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		gh = DC
		goto cq
	}
	DD = m.G1
	DE = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[53])))
	DF = m.Env.PyObject_Format(m, c, DE)
	a = m.M
	gh = DF
	goto cq
fw:
	DN = m.Env.PyObject_SetAttr(m, g, qR, b1)
	a = m.M
	qT = DN
	goto fx
fy:
	DS = m.Env.PyObject_GetAttr(m, g, qX)
	a = m.M
	C = DS
	goto fz
fA:
	qZ = 0
	q0 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	DY = m.G5
	if qZ <= q0 {
		q1 = q0
		goto fB
	}
	gj = 0
	hd = DY
	he = gj
	hf = C
	hg = d5
	hh = c
	hi = z
	hj = d
	hk = f
	hl = w
	hm = l
	hn = g
	ho = y
	hp = gj
	hq = qZ
	hr = gj
	hs = gj
	ht = h
	hu = k
	goto S
c:
	Eo = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[57])))
	Ep = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(Ep)+76))
	if rn == 0 {
		goto fJ
	}
	Eq = m.T0[rn].(func(*base.Module, int32, int32, int32) int32)(m, g, rm, U)
	a = m.M
	ro = Eq
fK:
	rp = 0
	Es = m.G5
	if ro < rp {
		eq = Es
		er = U
		es = d5
		et = y
		eu = rp
		goto k
	}
	rq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < rq {
		goto cr
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = rr
	if rr != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cr:
	rs = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[20])))
	jR = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[61])))
	Eu = *(*int32)(unsafe.Add(a, uint32(jR)+12))
	d7 = m.Env.X_PyDict_GetItem_KnownHash(m, Et, jR, Eu)
	a = m.M
	if d7 == 0 {
		goto fL
	}
	rt = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < rt {
		Y = d7
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = rt + 1
	Y = d7
cs:
	jS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EA = m.G33
	if jS != EA {
		goto fM
	}
	rw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rw {
		b3 = c
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = rw + 1
	b3 = c
ct:
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[48])))
	gl = 1526
	EP = m.G5
	cH = m.Env.PyUnicode_Concat(m, EO, b3)
	a = m.M
	if cH != 0 {
		goto fN
	}
	aQ = 0
	hv = EP
	hw = aQ
	hx = b
	hy = aQ
	hz = aQ
	hA = gl
	hB = c
	hC = e
	hD = Y
	dh = z
	hE = d
	hF = f
	hG = w
	hH = l
	hI = g
	hJ = y
	hK = aQ
	hL = aQ
	hM = aQ
	hN = aQ
	hO = h
	hP = b3
	hQ = aQ
	hR = aQ
	hS = k
	goto T
cu:
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
	U = jQ
	goto c
fF:
	D7 = m.Env.PyObject_GetAttr(m, aO, q5)
	a = m.M
	aP = D7
	goto fG
fC:
	if 1073741823 < b2 {
		U = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b2 + 1
	if b2 == 1073741823 {
		U = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b2
	if b2 == 0 {
		jQ = C
		goto cu
	}
	U = C
	goto c
fD:
	D2 = m.Env.PyObject_GetAttr(m, l, q3)
	a = m.M
	aO = D2
	goto fE
cp:
	re = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < re {
		goto cv
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = rf
	if rf != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cv:
	rg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < rg {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = rg + 1
fO:
	rh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rh
	El = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aY = m.Env.PyObject_VectorcallMethod(m, Em, b+16, int32(-2147483647), rh)
	a = m.M
	ri = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ri {
		goto ax
	}
	jP = ri + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jP
	if jP != 0 {
		rk = jP
		goto fP
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < rj {
		goto ax
	}
	rk = rj
fP:
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = rl
	if rl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	En = m.G5
	if aY == 0 {
		kM = En
		goto ad
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d6 {
		U = aY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = d6 + 1
	if d6 == 1073741823 {
		U = aY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = d6
	if d6 != 0 {
		U = aY
		goto c
	}
	jQ = aY
	goto cu
fH:
	rc = 0
	Ek = m.G5
	rd = m.Env.PyObject_Call(m, aP, q9, rc)
	a = m.M
	if rd != 0 {
		aC = rd
		goto cp
	}
	v1 = Ek
	v2 = 0
	v3 = rc
	goto a9
fJ:
	Er = m.Env.PyObject_SetAttr(m, g, rm, U)
	a = m.M
	ro = Er
	goto fK
fL:
	ru = m.Env.PyErr_Occurred(m)
	a = m.M
	if ru == 0 {
		goto fQ
	}
	Ev = m.G20
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)))
	Ex = m.G5
	Ey = m.Env.PyErr_GivenExceptionMatches(m, ru, Ew)
	a = m.M
	if Ey == 0 {
		vZ = Ex
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fQ:
	Ez = m.G5
	rv = Fn4666(m, jR)
	a = m.M
	if rv == 0 {
		vZ = Ez
		goto ba
	}
	Y = rv
	goto cs
fM:
	EB = m.G27
	if jS != EB {
		goto fR
	}
	EC = m.G27
	ED = *(*int32)(unsafe.Add(a, uint32(EC)+44))
	EE = m.T0[ED].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	gk = EE
cw:
	EM = m.G5
	if gk != 0 {
		b3 = gk
		goto ct
	}
	v4 = EM
	v5 = 1526
	v6 = Y
	v7 = 0
	goto a8
fR:
	EF = m.G25
	if jS == EF {
		EG = m.G25
		EH = *(*int32)(unsafe.Add(a, uint32(EG)+44))
		EI = m.T0[EH].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		gk = EI
		goto cw
	}
	EJ = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[53])))
	EL = m.Env.PyObject_Format(m, c, EK)
	a = m.M
	gk = EL
	goto cw
fN:
	rx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < rx {
		goto cx
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ry
	if ry != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cx:
	EQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ER = m.G32
	if EQ == ER {
		goto fS
	}
	rD = -2147483648
	b4 = 0
	cI = Y
	rE = bL
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4
	ES = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[62])))
	if b5 == 0 {
		rO = b4
		rP = cI
		rQ = cH
		goto fU
	}
	rF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < rF {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = rF + 1
fV:
	Z = m.Env.PyObject_Vectorcall(m, cI, rE, rD, b5)
	a = m.M
	if b4 == 0 {
		goto ay
	}
	rG = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < rG {
		goto ay
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = rH
	if rH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ay:
	rI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < rI {
		goto cy
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = rJ
	if rJ != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cy:
	rK = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < rK {
		goto cz
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = rL
	if rL != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cz:
	rM = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < rM {
		goto cA
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = rN
	if rN != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cA:
	if Z != 0 {
		goto fW
	}
	jV = 0
	rO = jV
	rP = jV
	rQ = jV
fU:
	rR = 0
	ET = m.G5
	wX = ET
	wY = rO
	wZ = gl
	w0 = rP
	w1 = y
	w2 = rR
	w3 = rR
	w4 = rQ
	goto a0
fS:
	jT = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	rz = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < rz {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(jU))) = rz + 1
fX:
	rA = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < rA {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(jT))) = rA + 1
fY:
	rB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < rB {
		goto cB
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = rC
	if rC != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cB:
	rD = 1
	b4 = jU
	cI = jT
	rE = b + 16
	goto fT
fW:
	EU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	EV = m.G11
	if EU != EV {
		goto fZ
	}
	rS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	gm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if rS <= gm {
		goto cC
	}
	if gm <= rS>>1 {
		goto cC
	}
	rT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rT {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = rT + 1
f0:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = gm + 1
	EW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(EW+gm<<2))) = Z
A:
	rX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rX {
		bM = c
		bN = z
		bO = l
		bP = g
		bQ = y
		bR = ge
		bS = h
		P = bM
		c = bN
		Q = bO
		B = bP
		D = bQ
		aL = bR
		H = bS
		goto ai
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = rY
	if rY != 0 {
		bM = c
		bN = z
		bO = l
		bP = g
		bQ = y
		bR = ge
		bS = h
		P = bM
		c = bN
		Q = bO
		B = bP
		D = bQ
		aL = bR
		H = bS
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bM = c
	bN = z
	bO = l
	bP = g
	bQ = y
	bR = ge
	bS = h
	P = bM
	c = bN
	Q = bO
	B = bP
	D = bQ
	aL = bR
	H = bS
	goto ai
fZ:
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	jW = 0
	gn = m.Env.PyObject_VectorcallMethod(m, E0, b+16, int32(-2147483646), jW)
	a = m.M
	E1 = m.G5
	if gn == jW {
		eq = E1
		er = Z
		es = gl
		et = y
		eu = jW
		goto k
	}
	rV = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < rV {
		goto A
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = rW
	if rW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
	goto A
cC:
	rU = 0
	EX = m.Env.PyList_Append(m, w, Z)
	a = m.M
	EY = m.G5
	if EX < rU {
		eq = EY
		er = Z
		es = gl
		et = y
		eu = rU
		goto k
	}
	goto A
dQ:
	r1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if r1 == 0 {
		goto f1
	}
	E4 = m.G20
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)))
	E6 = m.Env.PyErr_GivenExceptionMatches(m, r1, E5)
	a = m.M
	if E6 == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f1:
	r2 = Fn4666(m, jX)
	a = m.M
	if r2 == 0 {
		goto bb
	}
	aR = r2
	goto bk
dR:
	jY = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	r3 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < r3 {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = r3 + 1
f2:
	r4 = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < r4 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(jY))) = r4 + 1
f3:
	r5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < r5 {
		goto cD
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = r6
	if r6 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cD:
	r7 = b + 16
	cJ = jY
	r8 = 1
	b6 = jZ
	goto dS
dV:
	if mn == 0 {
		goto f4
	}
	Fa = m.G26
	sl = base.B2i32(l2 == Fa)
f5:
	if sl != 0 {
		goto f6
	}
	sm = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[20])))
	j0 = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[39])))
	Fc = *(*int32)(unsafe.Add(a, uint32(j0)+12))
	d9 = m.Env.X_PyDict_GetItem_KnownHash(m, Fb, j0, Fc)
	a = m.M
	if d9 == 0 {
		goto f7
	}
	sn = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < sn {
		aE = d9
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = sn + 1
	aE = d9
cE:
	Fg = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[40])))
	Fh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sr = *(*int32)(unsafe.Add(a, uint32(Fh)+72))
	if sr == 0 {
		goto f8
	}
	Fi = m.T0[sr].(func(*base.Module, int32, int32) int32)(m, e, sq)
	a = m.M
	cK = Fi
f9:
	if cK != 0 {
		goto ga
	}
	ea = 0
	id = n
	ie = ea
	ig = b
	ih = 1530
	ii = s
	ij = e
	ik = ea
	il = d
	im = f
	in = o
	io = t
	ip = i
	iq = u
	ir = j
	is = ea
	it = ea
	iu = ea
	iv = v
	iw = aE
	goto dv
f4:
	sj = 0
	sk = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if sj <= sk {
		sl = sk
		goto f5
	}
	en = 1529
	eo = sj
	goto l
cF:
	ks = 0
	cW = n
	cX = q
	cY = ks
	cZ = vz
	c0 = s
	c1 = vA
	c2 = vB
	c3 = o
	c4 = t
	c5 = i
	c6 = u
	c7 = j
	c8 = p
	c9 = ks
	da = v
	db = ks
	goto m
d:
	Fn4616(m, cj)
	a = m.M
	cW = n
	cX = q
	cY = cf
	cZ = cg
	c0 = s
	c1 = ch
	c2 = ci
	c3 = o
	c4 = t
	c5 = i
	c6 = u
	c7 = j
	c8 = p
	c9 = x
	da = v
	db = A
	goto m
cG:
	cf = kn
	cg = vy
	ch = 0
	ci = K
	cj = L
	goto d
cH:
	lB = o
	lC = n
	lD = vr
	lE = b
	lF = vs
	lG = v
	iS = e
	lH = vt
	lI = d
	lJ = f
	lK = u
	lL = j
	lM = vu
	lN = vv
	lO = s
	lP = t
	lQ = vw
	lR = vx
	goto aG
gb:
	vq = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < vq {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = vq + 1
gc:
	vr = q
	vs = el
	vt = el
	vu = p
	vv = x
	vw = i
	vx = cS
	goto cH
cI:
	gx = 0
	ev = n
	ew = vh
	ex = b
	ey = gx
	ez = vi
	eA = s
	eB = e
	eC = vj
	eD = d
	eE = f
	eF = o
	eG = t
	eH = vk
	eI = u
	eJ = j
	eK = vl
	eL = vm
	eM = vn
	eN = v
	eO = vo
	eP = vp
	eQ = gx
	eR = gx
	eS = gx
	goto U
f6:
	tc = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[64])))
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[65])))
	if td < 1 {
		goto cJ
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(gr)+16))
	if FJ != 16 {
		goto cJ
	}
	te = m.G1
	tf = td + -1
	*(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[65]))) = tf
	ed = *(*int32)(unsafe.Add(a, uint32(te+941812+tf<<2)+uint32(_consts[66])))
	zm = 0
	*(*int64)(unsafe.Add(a, uint32(ed)+8)) = zm
	*(*int64)(unsafe.Add(a, uint32(ed))) = zm
	FK = m.Env.PyObject_Init(m, ed, gr)
	a = m.M
	m.Env.PyObject_GC_Track(m, ed)
	a = m.M
	cb = ed
gd:
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = l0
	tk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < tk {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = tk + 1
ge:
	FM = m.G2
	ee = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[25])))
	FO = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[67])))
	FP = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[27])))
	FQ = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[28])))
	FR = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[29])))
	aa = Fn4943(m, FN, FM+2571, FO, cb, FP, FQ, FR)
	a = m.M
	if aa == 0 {
		ef = cb
		goto az
	}
	tl = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < tl {
		goto cK
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = tm
	if tm != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cK:
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+60)))
	FT = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+60)) = uint8(FT)
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j7
	if FS == j7 {
		goto gf
	}
	Fn4676(m, aa)
	a = m.M
	vP = 1536
	vQ = aa
	vR = i
	vS = j7
	goto bo
f7:
	so = m.Env.PyErr_Occurred(m)
	a = m.M
	if so == 0 {
		goto gg
	}
	Fd = m.G20
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)))
	Ff = m.Env.PyErr_GivenExceptionMatches(m, so, Fe)
	a = m.M
	if Ff == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gg:
	sp = Fn4666(m, j0)
	a = m.M
	if sp == 0 {
		goto af
	}
	aE = sp
	goto cE
f8:
	Fj = m.Env.PyObject_GetAttr(m, e, sq)
	a = m.M
	cK = Fj
	goto f9
ga:
	Fk = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	Fl = m.G32
	if Fk == Fl {
		goto gh
	}
	sw = b + 20
	cL = 0
	sx = -2147483647
	eb = aE
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cL
	sy = 0
	E = Fn4655(m, eb, sw, sx, sy)
	a = m.M
	if cL == sy {
		goto aA
	}
	sz = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < sz {
		goto aA
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = sA
	if sA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aA:
	sB = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < sB {
		goto cL
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = sC
	if sC != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cL:
	sD = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < sD {
		goto cM
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = sE
	if sE != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cM:
	if E == 0 {
		goto af
	}
	Fn4616(m, i)
	a = m.M
	Fm = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[51])))
	Fn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	sG = *(*int32)(unsafe.Add(a, uint32(Fn)+76))
	if sG == 0 {
		goto gj
	}
	Fo = m.T0[sG].(func(*base.Module, int32, int32, int32) int32)(m, E, sF, j)
	a = m.M
	sH = Fo
gk:
	sI = 0
	if sI <= sH {
		goto gl
	}
	gD = 1531
	gE = sI
	goto u
gh:
	j1 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	ss = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < ss {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(j2))) = ss + 1
gm:
	st = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < st {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(j1))) = st + 1
gn:
	su = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < su {
		goto cN
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = sv
	if sv != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cN:
	sw = b + 16
	cL = j2
	sx = 2
	eb = j1
	goto gi
gj:
	Fp = m.Env.PyObject_SetAttr(m, E, sF, j)
	a = m.M
	sH = Fp
	goto gk
gl:
	sJ = 0
	b8 = m.Env.PyList_New(m, sJ)
	a = m.M
	if b8 == 0 {
		gD = 1533
		gE = sJ
		goto u
	}
	Fq = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[68])))
	Fr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	sL = *(*int32)(unsafe.Add(a, uint32(Fr)+76))
	if sL == 0 {
		goto gp
	}
	Fs = m.T0[sL].(func(*base.Module, int32, int32, int32) int32)(m, E, sK, b8)
	a = m.M
	sM = Fs
gq:
	sN = 0
	if sN <= sM {
		goto gr
	}
	vP = 1533
	vQ = b8
	vR = E
	vS = sN
	goto bo
gp:
	Ft = m.Env.PyObject_SetAttr(m, E, sK, b8)
	a = m.M
	sM = Ft
	goto gq
gr:
	sO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < sO {
		goto cO
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = sP
	if sP != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cO:
	Fu = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[69])))
	Fv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(Fv)+76))
	if sR == 0 {
		goto gs
	}
	Fw = m.G5
	Fx = m.T0[sR].(func(*base.Module, int32, int32, int32) int32)(m, E, sQ, Fw)
	a = m.M
	sS = Fx
gt:
	j3 = 0
	if j3 <= sS {
		goto gu
	}
	gD = 1534
	gE = j3
	goto u
gs:
	Fy = m.G5
	Fz = m.Env.PyObject_SetAttr(m, E, sQ, Fy)
	a = m.M
	sS = Fz
	goto gt
gu:
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[61])))
	aS = Fn4654(m, FB)
	a = m.M
	if aS == 0 {
		gD = 1535
		gE = j3
		goto u
	}
	FC = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[58])))
	FD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(FD)+72))
	if sU == 0 {
		goto gv
	}
	FE = m.T0[sU].(func(*base.Module, int32, int32) int32)(m, e, sT)
	a = m.M
	b9 = FE
gw:
	if b9 != 0 {
		goto gx
	}
	aF = 0
	a4 = n
	a5 = aF
	a6 = b
	a7 = aF
	a8 = 1535
	a9 = s
	ba = e
	bb = aF
	bc = d
	bd = f
	be = o
	bf = t
	bg = E
	bh = u
	bi = j
	bj = aF
	bk = aF
	bl = aF
	bm = v
	bn = aS
	bo = aF
	bp = aF
	bq = aF
	br = aF
	goto j
gv:
	FF = m.Env.PyObject_GetAttr(m, e, sT)
	a = m.M
	b9 = FF
	goto gw
gx:
	FG = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	FH = m.G32
	if FG == FH {
		goto gy
	}
	sZ = b + 20
	s0 = -2147483648
	cM = aS
	gp = 0
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gp
	FI = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[62])))
	if ca != 0 {
		goto gA
	}
	s9 = b9
	ta = cM
	tb = gp
gB:
	gq = 0
	vh = gq
	vi = 1535
	vj = s9
	vk = E
	vl = gq
	vm = gq
	vn = gq
	vo = ta
	vp = tb
	goto cI
gy:
	j4 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	j5 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	sV = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < sV {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(j5))) = sV + 1
gC:
	sW = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < sW {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(j4))) = sW + 1
gD:
	sX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < sX {
		goto cP
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = sY
	if sY != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cP:
	sZ = b + 16
	s0 = 1
	cM = j4
	gp = j5
	goto gz
gE:
	ec = 0
	vr = ec
	vs = s2
	vt = ec
	vu = ec
	vv = ec
	vw = E
	vx = ec
	goto cH
gA:
	s1 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < s1 {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = s1 + 1
gF:
	s2 = m.Env.PyObject_Vectorcall(m, cM, sZ, s0, ca)
	a = m.M
	Fn4616(m, gp)
	a = m.M
	s3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < s3 {
		goto cQ
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = s4
	if s4 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cQ:
	s5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < s5 {
		goto cR
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = s6
	if s6 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cR:
	s7 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < s7 {
		goto cS
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = s8
	if s8 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cS:
	if s2 != 0 {
		goto gE
	}
	j6 = 0
	s9 = j6
	ta = j6
	tb = j6
	goto gB
gf:
	j9 = 0
	FU = m.G5
	FV = Fn4679(m, aa, FU, b+16, j9)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(aa)+60)) = uint8(j9)
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p != 0 {
		goto gG
	}
	gy = j9
	gz = 1536
	gA = aa
	gB = i
	gC = 0
	goto v
az:
	gs = 1536
	tn = m.G1
	Fn4659(m, tn+36371, gs, tn+1823)
	a = m.M
	j8 = 0
	to = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < to {
		en = gs
		eo = j8
		goto l
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = tp
	if tp != 0 {
		en = gs
		eo = j8
		goto l
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	en = gs
	eo = j8
	goto l
cJ:
	FL = *(*int32)(unsafe.Add(a, uint32(gr)+152))
	tg = m.T0[FL].(func(*base.Module, int32, int32) int32)(m, gr, 0)
	a = m.M
	if tg != 0 {
		cb = tg
		goto gd
	}
	th = m.G5
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < ti {
		ef = th
		goto az
	}
	tj = m.G5
	*(*int32)(unsafe.Add(a, uint32(tj))) = ti + 1
	ef = tj
	goto az
gG:
	tq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < tq {
		goto cT
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = tr
	if tr != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cT:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		ka = 0
		ad = n
		ae = ka
		af = b
		ag = v
		ah = 1538
		ai = s
		aj = e
		ak = d
		al = f
		am = o
		an = t
		ao = i
		ap = u
		aq = j
		ar = p
		as = ka
		at = ka
		goto a
	}
	ts = 0
	FW = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[51])))
	FY = m.Env.PyDict_SetItem(m, q, FX, j)
	a = m.M
	if FY < ts {
		vO = ts
		goto bp
	}
	tt = 0
	tu = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[54])))
	F0 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[70])))
	F1 = m.Env.PyDict_SetItem(m, q, FZ, F0)
	a = m.M
	if F1 < tt {
		vO = tt
		goto bp
	}
	F2 = m.G26
	if p == F2 {
		goto cU
	}
	F3 = m.G14
	if p == F3 {
		goto cU
	}
	F4 = m.G5
	if p != F4 {
		goto gH
	}
cU:
	F5 = m.G26
	tx = base.B2i32(p == F5)
gI:
	if tx != 0 {
		goto cV
	}
	ty = 0
	F6 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[71])))
	F8 = m.G5
	F9 = m.Env.PyDict_SetItem(m, q, F7, F8)
	a = m.M
	if ty <= F9 {
		goto cV
	}
	ck = 1542
	cl = ty
	goto b
gH:
	tv = 0
	tw = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if tv <= tw {
		tx = tw
		goto gI
	}
	ck = 1541
	cl = tv
	goto b
cV:
	aG = Fn5051(m, l0)
	a = m.M
	if aG == 0 {
		ck = 1543
		cl = 0
		goto b
	}
	kb = 0
	Ga = m.G0
	eg = Ga - 16
	m.G0 = eg
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+60)))
	Gc = 1
	*(*uint8)(unsafe.Add(a, uint32(aG)+60)) = uint8(Gc)
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = kb
	if Gb == kb {
		goto gJ
	}
	Fn4676(m, aG)
	a = m.M
	ab = kb
gK:
	m.G0 = eg + 16
	if ab == 0 {
		vC = 1543
		vD = 0
		vE = aG
		goto br
	}
	tA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < tA {
		goto cW
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = tB
	if tB != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cW:
	Gg = m.G26
	if ab == Gg {
		goto cX
	}
	Gh = m.G14
	if ab == Gh {
		goto cX
	}
	Gi = m.G5
	if ab != Gi {
		goto gL
	}
cX:
	Gj = m.G26
	tE = base.B2i32(ab == Gj)
gM:
	tF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < tF {
		goto cY
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = tG
	if tG != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cY:
	if tE == 0 {
		goto gN
	}
	Gk = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[72])))
	aZ = Fn4654(m, Gl)
	a = m.M
	if aZ != 0 {
		goto gO
	}
	ck = 1544
	cl = 0
	goto b
gJ:
	Gd = m.G5
	tz = 0
	Ge = Fn4679(m, aG, Gd, eg+12, tz)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(aG)+60)) = uint8(tz)
	Gf = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	ab = Gf
	goto gK
gL:
	tC = 0
	tD = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if tC <= tD {
		tE = tD
		goto gM
	}
	vz = 1543
	vA = tC
	vB = ab
	goto cF
e:
	GK = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[72])))
	a0 = Fn4654(m, GL)
	a = m.M
	if a0 != 0 {
		goto gP
	}
	ad = n
	ae = q
	af = b
	ag = v
	ah = 1550
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = p
	as = x
	at = 0
	goto a
aB:
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
	x = ke
	goto e
gN:
	aH = Fn5052(m, l0)
	a = m.M
	if aH != 0 {
		goto gQ
	}
	ck = 1545
	cl = 0
	goto b
gO:
	Gm = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[73])))
	Gn = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	tI = *(*int32)(unsafe.Add(a, uint32(Gn)+72))
	if tI == 0 {
		goto gR
	}
	Go = m.T0[tI].(func(*base.Module, int32, int32) int32)(m, aZ, tH)
	a = m.M
	eh = Go
gS:
	if eh != 0 {
		goto gT
	}
	gy = q
	gz = 1544
	gA = aZ
	gB = i
	gC = p
	goto v
gR:
	Gp = m.Env.PyObject_GetAttr(m, aZ, tH)
	a = m.M
	eh = Gp
	goto gS
gT:
	tJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < tJ {
		x = eh
		goto e
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = tK
	if tK == 0 {
		kd = aZ
		ke = eh
		goto aB
	}
	x = eh
	goto e
gQ:
	kc = 0
	Gq = m.G0
	ei = Gq - 16
	m.G0 = ei
	Gr = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+60)))
	Gs = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+60)) = uint8(Gs)
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = kc
	if Gr == kc {
		goto gU
	}
	Fn4676(m, aH)
	a = m.M
	ac = kc
gV:
	m.G0 = ei + 16
	if ac == 0 {
		vC = 1545
		vD = 0
		vE = aH
		goto br
	}
	tM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < tM {
		goto cZ
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = tN
	if tN != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cZ:
	Gw = m.G26
	if ac == Gw {
		goto c0
	}
	Gx = m.G14
	if ac == Gx {
		goto c0
	}
	Gy = m.G5
	if ac != Gy {
		goto gW
	}
c0:
	Gz = m.G26
	tQ = base.B2i32(ac == Gz)
gX:
	tR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < tR {
		goto c1
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = tS
	if tS != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
c1:
	GA = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[72])))
	F = Fn4654(m, GB)
	a = m.M
	if tQ == 0 {
		goto gY
	}
	if F != 0 {
		goto gZ
	}
	ck = 1546
	cl = 0
	goto b
gU:
	Gt = m.G5
	tL = 0
	Gu = Fn4679(m, aH, Gt, ei+12, tL)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(aH)+60)) = uint8(tL)
	Gv = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	ac = Gv
	goto gV
gW:
	tO = 0
	tP = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if tO <= tP {
		tQ = tP
		goto gX
	}
	vz = 1545
	vA = tO
	vB = ac
	goto cF
gY:
	if F != 0 {
		goto g0
	}
	ck = 1548
	cl = 0
	goto b
gZ:
	GC = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[74])))
	GD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	tU = *(*int32)(unsafe.Add(a, uint32(GD)+72))
	if tU == 0 {
		goto g1
	}
	GE = m.T0[tU].(func(*base.Module, int32, int32) int32)(m, F, tT)
	a = m.M
	ej = GE
g2:
	if ej != 0 {
		goto g3
	}
	gy = q
	gz = 1546
	gA = F
	gB = i
	gC = p
	goto v
g1:
	GF = m.Env.PyObject_GetAttr(m, F, tT)
	a = m.M
	ej = GF
	goto g2
g3:
	tV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < tV {
		x = ej
		goto e
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = tW
	if tW == 0 {
		kd = F
		ke = ej
		goto aB
	}
	x = ej
	goto e
g0:
	GG = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[75])))
	GH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	tY = *(*int32)(unsafe.Add(a, uint32(GH)+72))
	if tY == 0 {
		goto g4
	}
	GI = m.T0[tY].(func(*base.Module, int32, int32) int32)(m, F, tX)
	a = m.M
	ek = GI
g5:
	if ek != 0 {
		goto g6
	}
	cN = 0
	vF = cN
	vG = 1548
	vH = cN
	vI = F
	vJ = cN
	vK = cN
	vL = cN
	vM = cN
	goto bq
g4:
	GJ = m.Env.PyObject_GetAttr(m, F, tX)
	a = m.M
	ek = GJ
	goto g5
g6:
	tZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < tZ {
		x = ek
		goto e
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = t0
	if t0 != 0 {
		x = ek
		goto e
	}
	kd = F
	ke = ek
	goto aB
gP:
	GM = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[73])))
	GN = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	t2 = *(*int32)(unsafe.Add(a, uint32(GN)+72))
	if t2 == 0 {
		goto g7
	}
	GO = m.T0[t2].(func(*base.Module, int32, int32) int32)(m, a0, t1)
	a = m.M
	cO = GO
g8:
	if cO != 0 {
		goto g9
	}
	vT = q
	vU = 1550
	vV = a0
	vW = i
	vX = p
	vY = x
	goto bn
g7:
	GP = m.Env.PyObject_GetAttr(m, a0, t1)
	a = m.M
	cO = GP
	goto g8
g9:
	t3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < t3 {
		goto c2
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = t4
	if t4 != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
c2:
	t5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < t5 {
		goto c3
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = t6
	if t6 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
c3:
	if x != cO {
		goto ha
	}
	cS = 0
hb:
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[76])))
	aI = Fn4654(m, Hz)
	a = m.M
	if aI != 0 {
		goto hc
	}
	fO = n
	fP = q
	fQ = b
	fR = 1563
	fS = s
	fT = e
	fU = d
	fV = f
	fW = o
	fX = t
	fY = i
	fZ = u
	f0 = j
	f1 = p
	f2 = x
	f3 = cS
	f4 = v
	goto q
ha:
	kf = 0
	A = m.Env.PyList_New(m, kf)
	a = m.M
	if A != 0 {
		goto hd
	}
	ua = 1551
he:
	kg = 0
	cf = kg
	cg = ua
	ch = kf
	ci = kg
	cj = kg
	goto d
c4:
	aT = ud
	aU = 0
aC:
	if ki != 0 {
		goto hf
	}
	GT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	GU = m.G11
	ue = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if GT != GU {
		goto hg
	}
	if ue <= aT {
		goto B
	}
	GV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	kj = *(*int32)(unsafe.Add(a, uint32(GV+aT<<2)))
	uf = *(*int32)(unsafe.Add(a, uint32(kj)))
	if uf < 1073741824 {
		uh = uf
		kl = kj
		goto c5
	}
	km = kj
c6:
	L = km
	gv = aT + 1
hh:
	if aU == 0 {
		goto aD
	}
	uG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < uG {
		goto aD
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = uH
	if uH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aD:
	Hj = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[40])))
	Hk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	uJ = *(*int32)(unsafe.Add(a, uint32(Hk)+72))
	if uJ == 0 {
		goto hi
	}
	Hl = m.T0[uJ].(func(*base.Module, int32, int32) int32)(m, L, uI)
	a = m.M
	cd = Hl
hj:
	kn = 0
	uK = 1554
	if cd == kn {
		vy = uK
		goto cG
	}
	uL = m.Env.PyObject_IsInstance(m, cd, x)
	a = m.M
	if uL != -1 {
		goto hk
	}
	cf = cd
	cg = uK
	ch = 0
	ci = K
	cj = L
	goto d
c7:
	K = l0
	ki = uc
	ud = 0
	goto c4
hl:
	kh = 0
	GS = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	ub = *(*int32)(unsafe.Add(a, uint32(GS)+112))
	if ub == kh {
		cf = kh
		cg = t9
		ch = kf
		ci = gt
		cj = kh
		goto d
	}
	K = gt
	ki = ub
	ud = -1
	goto c4
hd:
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	GQ = m.G11
	if t7 == GQ {
		goto hm
	}
	GR = m.G13
	if t7 != GR {
		goto hn
	}
hm:
	t8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < t8 {
		uc = 0
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t8 + 1
	uc = 0
	goto c7
hn:
	t9 = 1553
	gt = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if gt != 0 {
		goto hl
	}
	ua = t9
	goto he
ho:
	cf = kn
	cg = 1551
	ch = a2
	ci = K
	cj = L
	goto d
B:
	ul = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ul {
		goto c8
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = um
	if um != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
c8:
	Fn4616(m, aU)
	a = m.M
	GZ = m.G1
	G3 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[72])))
	a1 = Fn4654(m, G3)
	a = m.M
	if a1 != 0 {
		goto hp
	}
	ad = n
	ae = q
	af = b
	ag = v
	ah = 1557
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = p
	as = x
	at = A
	goto a
hf:
	ui = m.T0[ki].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if ui != 0 {
		L = ui
		gv = aT
		goto hh
	}
	uj = m.Env.PyErr_Occurred(m)
	a = m.M
	if uj == 0 {
		goto B
	}
	GW = m.G15
	GX = *(*int32)(unsafe.Add(a, uint32(GW)))
	GY = Fn4694(m, uj, GX)
	a = m.M
	if GY != 0 {
		goto hq
	}
	uk = 0
	cf = uk
	cg = 1553
	ch = uk
	ci = K
	cj = aU
	goto d
c5:
	*(*int32)(unsafe.Add(a, uint32(kl))) = uh + 1
	km = kl
	goto c6
hg:
	if ue <= aT {
		goto B
	}
	kk = *(*int32)(unsafe.Add(a, uint32(K+16+aT<<2)))
	ug = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < ug {
		km = kk
		goto c6
	}
	uh = ug
	kl = kk
	goto c5
hq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
hp:
	G4 = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[74])))
	G6 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	uo = *(*int32)(unsafe.Add(a, uint32(G6)+72))
	if uo == 0 {
		goto hr
	}
	G7 = m.T0[uo].(func(*base.Module, int32, int32) int32)(m, a1, un)
	a = m.M
	cP = G7
hs:
	if cP != 0 {
		goto ht
	}
	cQ = 0
	a4 = n
	a5 = q
	a6 = b
	a7 = cQ
	a8 = 1557
	a9 = s
	ba = e
	bb = cQ
	bc = d
	bd = f
	be = o
	bf = t
	bg = i
	bh = u
	bi = j
	bj = p
	bk = x
	bl = A
	bm = v
	bn = a1
	bo = cQ
	bp = cQ
	bq = cQ
	br = cQ
	goto j
hr:
	G8 = m.Env.PyObject_GetAttr(m, a1, un)
	a = m.M
	cP = G8
	goto hs
ht:
	up = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < up {
		goto c9
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = uq
	if uq != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
c9:
	ur = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ur {
		goto da
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = us
	if us != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
da:
	if x != cP {
		goto db
	}
	G9 = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[77])))
	ut = m.Env.PySequence_Contains(m, A, Ha)
	a = m.M
	if 0 <= ut {
		goto hu
	}
	ad = n
	ae = q
	af = b
	ag = v
	ah = 1558
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = p
	as = x
	at = A
	goto a
p:
	cS = A
	goto hb
db:
	cR = m.Env.PySet_New(m, A)
	a = m.M
	if cR != 0 {
		goto hv
	}
	ad = n
	ae = q
	af = b
	ag = v
	ah = 1561
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = p
	as = x
	at = A
	goto a
hu:
	if ut != 1 {
		goto db
	}
	uu = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[78])))
	Hc = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[77])))
	Hd = m.Env.PyDict_SetItem(m, q, Hb, Hc)
	a = m.M
	if 0 <= Hd {
		goto p
	}
	ad = n
	ae = q
	af = b
	ag = v
	ah = 1560
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = p
	as = x
	at = A
	goto a
hv:
	uv = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if uv != -1 {
		goto hw
	}
	uB = 0
	uC = 1561
	uD = cR
hx:
	hd = n
	he = q
	hf = uB
	hg = uC
	hh = s
	hi = uD
	hj = d
	hk = f
	hl = o
	hm = t
	hn = i
	ho = u
	hp = j
	hq = p
	hr = x
	hs = A
	ht = v
	hu = 0
	goto S
hy:
	uE = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < uE {
		goto p
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = uF
	if uF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto p
hw:
	uw = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < uw {
		goto dc
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ux
	if ux != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dc:
	if uv != 1 {
		goto p
	}
	He = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if He == 0 {
		goto hz
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(Hf)))
	uy = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < uy {
		cc = gu
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = uy + 1
	cc = gu
dd:
	uA = 0
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[78])))
	Hi = m.Env.PyDict_SetItem(m, q, Hh, cc)
	a = m.M
	if uA <= Hi {
		goto hy
	}
	uB = uA
	uC = 1562
	uD = cc
	goto hx
hz:
	uz = Fn4968(m, A, 0)
	a = m.M
	if uz != 0 {
		cc = uz
		goto dd
	}
	ad = n
	ae = q
	af = b
	ag = v
	ah = 1562
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = p
	as = x
	at = A
	goto a
hi:
	Hm = m.Env.PyObject_GetAttr(m, L, uI)
	a = m.M
	cd = Hm
	goto hj
hk:
	uM = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < uM {
		goto de
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = uN
	if uN != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
de:
	if uL == 0 {
		aT = gv
		aU = L
		goto aC
	}
	Hn = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[40])))
	Ho = *(*int32)(unsafe.Add(a, uint32(L)+4))
	uP = *(*int32)(unsafe.Add(a, uint32(Ho)+72))
	if uP == 0 {
		goto hA
	}
	Hp = m.T0[uP].(func(*base.Module, int32, int32) int32)(m, L, uO)
	a = m.M
	aV = Hp
hB:
	uQ = 1552
	if aV == 0 {
		vy = uQ
		goto cG
	}
	Hr = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[78])))
	Hs = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	uS = *(*int32)(unsafe.Add(a, uint32(Hs)+72))
	if uS == 0 {
		goto hC
	}
	Ht = m.T0[uS].(func(*base.Module, int32, int32) int32)(m, aV, uR)
	a = m.M
	a2 = Ht
hD:
	if a2 != 0 {
		goto hE
	}
	cf = aV
	cg = uQ
	ch = 0
	ci = K
	cj = L
	goto d
hA:
	Hq = m.Env.PyObject_GetAttr(m, L, uO)
	a = m.M
	aV = Hq
	goto hB
hC:
	Hu = m.Env.PyObject_GetAttr(m, aV, uR)
	a = m.M
	a2 = Hu
	goto hD
hE:
	uT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < uT {
		goto df
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = uU
	if uU != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
df:
	Hv = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if !(Hv <= ko) {
		*(*int32)(unsafe.Add(a, uint32(A)+8)) = ko + 1
		Hw = *(*int32)(unsafe.Add(a, uint32(A)+12))
		*(*int32)(unsafe.Add(a, uint32(Hw+ko<<2))) = a2
		aT = gv
		aU = L
		goto aC
	}
	Hx = m.Env.PyList_Append(m, A, a2)
	a = m.M
	uV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < uV {
		goto dg
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = uW
	if uW != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dg:
	if Hx == 0 {
		aT = gv
		aU = L
		goto aC
	}
	goto ho
hc:
	cT = m.Env.PyDict_Copy(m, q)
	a = m.M
	if cT == 0 {
		ix = n
		iy = q
		iz = b
		iA = 1567
		iB = s
		iC = e
		iD = aI
		iE = d
		iF = f
		iG = o
		iH = t
		iI = i
		iJ = u
		iK = j
		iL = p
		iM = x
		iN = cS
		iO = v
		goto dw
	}
	HA = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[79])))
	cU = Fn4697(m, x, HB, cT)
	a = m.M
	if cU == 0 {
		hT = n
		hU = q
		hV = b
		hW = cT
		hX = 1567
		hY = s
		hZ = e
		h0 = aI
		h1 = d
		h2 = f
		h3 = o
		h4 = t
		h5 = i
		h6 = u
		h7 = j
		h8 = p
		h9 = x
		ia = cS
		ib = v
		ic = 0
		goto du
	}
	uX = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < uX {
		goto dh
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = uY
	if uY != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dh:
	HC = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	HD = m.G32
	if HC == HD {
		goto hF
	}
	cV = aI
	u3 = b + 16 | 4
	u4 = -2147483648
	gw = 0
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u6
	ce = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[80])))
	if ce == 0 {
		ve = cV
		vf = gw
		vg = cU
		goto hH
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < u7 {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = u7 + 1
hI:
	el = m.Env.PyObject_Vectorcall(m, cV, u3, u4, ce)
	a = m.M
	Fn4616(m, gw)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < u8 {
		goto di
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = u9
	if u9 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
di:
	va = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < va {
		goto dj
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = vb
	if vb != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
dj:
	vc = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < vc {
		goto dk
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = vd
	if vd != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dk:
	if el != 0 {
		goto gb
	}
	kr = 0
	ve = kr
	vf = kr
	vg = kr
hH:
	vh = q
	vi = 1563
	vj = ve
	vk = i
	vl = p
	vm = x
	vn = cS
	vo = vf
	vp = vg
	goto cI
hF:
	kp = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	uZ = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < uZ {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(kq))) = uZ + 1
hJ:
	u0 = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < u0 {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(kp))) = u0 + 1
hK:
	u1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < u1 {
		goto dl
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = u2
	if u2 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dl:
	cV = kp
	u3 = b + 16
	u4 = 1
	gw = kq
	goto hG
}
func Fn7688(m *base.Module, l0 int32) int32 {
	a := m.M
	var qf, b, qg, fv, qh, qi, qj, fw, fx, dl, dW, fy, fz, fA, fB, fC int32
	var fD, dX, qk, ql, qm, qn, dY, fE, dZ, fF, qo, fG, d0, qp, fH, qq int32
	var fI, fJ, fK, fL, fM, fN, fO, d1, V, cv, fP, fQ, d2, qr, qs, bA int32
	var dm, a9, qt, qu, fR, fS, qv, fT, fU, d3, cw, qw, qx, d4, dn, d5 int32
	var d6, do, dp, d7, dq, d8, d9, qy, qz, fV, fW, dr, qA, ds, fX, fY int32
	var qB, fZ, f0, qC, ar, f1, qD, f2, qE, f3, qF, f4, qG, f5, qH, f6 int32
	var qI, f7, qJ, f8, qK, f9, qL, ga, gb, gc, ea, eb, ec, qM, qN, qO int32
	var gd, qP, ge, qQ, gf, gg, qR, cx, cy, gh, gi, gj, gk, gl, qS, gm int32
	var qT, qU, qV, qW, gn, cz, gp, gq, gr, gs, qX, qY, gt, qZ, q0, ed int32
	var q1, gu, q2, q3, q4, ee, q5, q6, q7, q8, ef, q9, ra, gv, rb, rc int32
	var aE, eg, rd, re, rf, rg, cA, rh, ri, rj, rk, rl, B, dt, gw, gx int32
	var gy, aR, gz, bB, gA, rm, rn, ro, gB, gC, bC, gD, rp, rq, rr, gE int32
	var gF, bD, gG, rs, rt, ru, gH, gI, bE, gJ, rv, rw, rx, gK, gL, gM int32
	var gN, du, ry, rz, rA, gO, rB, W, eh, gP, gQ, bF, gR, bG, gS, rC int32
	var rD, rE, gT, gU, bH, gV, rF, rG, rH, gW, gX, bI, gY, rI, rJ, rK int32
	var gZ, g0, g1, g2, ei, rL, rM, rN, as, g3, g4, dv, g5, bJ, g6, rO int32
	var rP, rQ, g7, g8, bK, g9, rR, rS, rT, ha, hb, hc, hd, he, rU, hf int32
	var rV, ba, hg, rW, hh, bL, hi, rX, rY, rZ, hj, hk, hl, hm, hn, r0 int32
	var ej, r1, bb, ho, r2, hp, bM, hq, r3, r4, r5, hr, hs, ht, hu, ek int32
	var r6, r7, X, el, hv, hw, bN, hx, bO, hy, r8, r9, sa, hz, hA, bP int32
	var hB, sb, sc, sd, hC, hD, bQ, hE, se, sf, sg, hF, hG, hH, hI, hJ int32
	var sh, em, si, bc, hK, sj, hL, bR, hM, sk, sl, sm, hN, hO, hP, hQ int32
	var en, sn, so, sp, at, hR, hS, dw, hT, bS, hU, sq, sr, ss, hV, hW int32
	var bT, hX, st, su, sv, hY, hZ, h0, h1, h2, sw, h3, sx, bd, h4, sy int32
	var sz, bU, h5, h6, sA, sB, sC, h7, h8, h9, ia, ib, sD, ic, sE, be int32
	var id, sF, ie, bV, ig, sG, sH, sI, ih, ii, ij, ik, il, sJ, dx, sK int32
	var bf, im, sL, in, bW, io, sM, sN, sO, ip, iq, ir, is, eo, sP, C int32
	var dy, it, iu, iv, aS, iw, bX, ix, sQ, sR, sS, iy, iz, bY, iA, sT int32
	var sU, sV, iB, iC, bZ, iD, sW, sX, sY, iE, iF, b0, iG, sZ, s0, s1 int32
	var iH, iI, iJ, iK, ep, s2, s3, s4, au, iL, iM, dz, iN, b1, iO, s5 int32
	var s6, s7, iP, iQ, b2, iR, s8, s9, ta, iS, iT, iU, iV, iW, tb, eq int32
	var tc, bg, iX, td, iY, b3, iZ, te, tf, tg, i0, i1, i2, i3, i4, th int32
	var av, i5, i6, dA, i7, b4, i8, ti, tj, tk, i9, ja, b5, jb, tl, tm int32
	var tn, jc, jd, je, jf, jg, to, aw, tp, bh, jh, tq, ji, b6, jj, tr int32
	var ts, tt, jk, jl, jm, jn, jo, tu, tv, cB, jp, tw, tx, cC, jq, jr int32
	var js, jt, ty, tz, tA, aT, ju, dB, jv, tB, tC, tD, jw, jx, jy, tE int32
	var tF, ax, tG, tH, tI, tJ, jz, jA, jB, jC, jD, tK, tL, ay, tM, tN int32
	var tO, tP, jE, jF, jG, jH, jI, er, tQ, tR, ae, es, jJ, jK, cD, jL int32
	var b7, jM, tS, tT, tU, jN, jO, b8, jP, tV, tW, tX, jQ, jR, b9, jS int32
	var tY, tZ, t0, jT, jU, jV, jW, et, t1, t2, Y, eu, jX, jY, ca, jZ int32
	var cb, j0, t3, t4, t5, j1, j2, cc, j3, t6, t7, t8, j4, j5, cd, j6 int32
	var t9, ua, ub, j7, j8, j9, ka, kb, kc, i, az, uc, ud, ue, kd, uf int32
	var ug, uh, ke, ui, uj, uk, kf, ul, um, un, kg, uo, up, uq, kh, ur int32
	var us, ut, ki, uu, uv, uw, kj, ux, uy, uz, kk, uA, uB, uC, ev, uD int32
	var uE, uF, uG, uH, kl, km, kn, uI, ew, dC, ko, aU, ex, kp, uJ, uK int32
	var uL, kq, kr, uM, uN, ce, z, ks, kt, ku, cE, k, ey, kv, kw, l int32
	var uO, uP, uQ, uR, u, ez, kx, uS, uT, o, uU, uV, ky, kz, j, aA int32
	var kA, uW, uX, uY, kB, uZ, u0, u1, kC, u2, u3, u4, kD, u5, u6, u7 int32
	var kE, u8, u9, va, kF, vb, vc, vd, kG, ve, vf, vg, kH, vh, vi, vj int32
	var kI, vk, vl, vm, vn, vo, vp, kJ, vq, vr, kK, kL, kM, vs, vt, bi int32
	var vu, kN, vv, vw, vx, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, A int32
	var eA, dD, vy, kY, vz, vA, h, af, kZ, k0, vB, vC, vD, k1, k2, vE int32
	var vF, vG, k3, k4, vH, vI, vJ, k5, k6, vK, vL, vM, k7, k8, vN, vO int32
	var vP, vQ, vR, vS, k9, vT, vU, la, lb, lc, ld, vV, vW, vX, le, vY int32
	var vZ, v0, v1, lf, lg, v2, v3, v4, lh, v5, v6, v7, v8, li, lj, v9 int32
	var wa, wb, lk, wc, wd, we, wf, ll, lm, wg, wh, wi, ln, wj, wk, wl int32
	var wm, lo, lp, wn, wo, wp, lq, wq, wr, ws, wt, lr, ls, lt, wu, wv int32
	var eB, ww, aB, wx, eC, wy, wz, cf, wA, dE, wB, bj, lu, cF, lv, lw int32
	var lx, ly, eD, cg, lz, lA, lB, lC, wC, wD, wE, lD, lE, lF, lG, lH int32
	var lI, dF, eE, wF, lJ, wG, e, D, lK, lL, wH, wI, wJ, lM, lN, wK int32
	var wL, wM, lO, lP, wN, wO, wP, lQ, lR, wQ, wR, wS, lS, lT, wT, wU int32
	var wV, lU, lV, wW, wX, wY, lW, lX, wZ, w0, w1, lY, lZ, w2, w3, w4 int32
	var l1, l2, w5, w6, w7, w8, w9, xa, l3, xb, xc, l4, l5, l6, l7, xd int32
	var xe, xf, l8, xg, xh, xi, xj, l9, ma, xk, xl, xm, mb, xn, xo, xp int32
	var xq, mc, md, xr, xs, xt, me, xu, xv, xw, xx, mf, mg, xy, xz, xA int32
	var mh, xB, xC, xD, xE, mi, eF, xF, xG, bk, xH, xI, ch, mj, xJ, bl int32
	var mk, bm, ml, mm, mn, mo, mp, mq, mr, ms, mt, xK, xL, xM, mu, xN int32
	var xO, mv, mw, mx, my, xP, xQ, mz, mA, mB, xR, xS, mC, eG, dG, xT int32
	var xU, ci, xV, xW, dH, xX, bn, mD, bo, mE, mF, mG, mH, xY, xZ, x0 int32
	var mI, x1, x2, mJ, mK, mL, mM, mN, x3, x4, eH, x5, aC, eI, x6, eJ int32
	var x7, x8, cj, x9, eK, ya, bp, mO, cG, mP, mQ, mR, mS, mT, mU, eL int32
	var ck, mV, mW, mX, mY, yb, yc, yd, mZ, m0, m1, m2, m3, m4, m5, ye int32
	var yf, aV, yg, m6, yh, m7, yi, yj, cl, m8, m9, na, yk, yl, cm, nb int32
	var nc, nd, ne, ym, yn, yo, nf, ng, nh, yp, yq, cH, cn, ni, nj, nk int32
	var nl, yr, ys, yt, nm, nn, ag, no, eM, np, yu, yv, yw, eN, nq, yx int32
	var yy, yz, cI, yA, yB, yC, yD, aF, yE, yF, eO, nr, cJ, ns, nt, yG int32
	var yH, yI, nu, nv, ah, nw, eP, nx, yJ, yK, yL, eQ, ny, yM, yN, yO int32
	var cK, yP, yQ, yR, yS, aG, yT, yU, eR, nz, cL, nA, nB, yV, yW, yX int32
	var nC, nD, ai, nE, eS, nF, yY, yZ, y0, eT, nG, y1, y2, y3, cM, y4 int32
	var y5, y6, y7, aW, y8, cN, nH, nI, y9, za, zb, nJ, nK, aj, nL, eU int32
	var nM, zc, zd, ze, eV, nN, zf, zg, zh, cO, zi, zj, zk, zl, aX, zm int32
	var cP, nO, nP, zn, zo, zp, nQ, nR, ak, nS, eW, nT, zq, zr, zs, eX int32
	var nU, zt, zu, zv, cQ, zw, zx, zy, zz, aY, zA, cR, nV, nW, zB, zC int32
	var zD, nX, nY, S, eY, nZ, zE, zF, zG, zH, T, n0, dI, n1, zI, zJ int32
	var zK, n2, n3, zL, zM, zN, eZ, n4, zO, zP, zQ, cS, zR, zS, zT, zU int32
	var aH, zV, n5, n6, n7, n8, n9, oa, ob, oc, zW, zX, zY, od, oe, zZ int32
	var z0, al, co, R, of, og, oh, z1, z2, z3, oi, oj, z4, z5, z6, ok int32
	var ol, z7, z8, z9, e0, om, Aa, Ab, Ac, cT, Ad, Ae, Af, Ag, bq, Ah int32
	var cU, on, cp, oo, op, oq, or, os, ot, Ai, Aj, Ak, ou, ov, Z, ow int32
	var dJ, ox, Al, Am, An, oy, oz, Ao, Ap, Aq, e1, oA, Ar, As, At, cV int32
	var Au, Av, Aw, Ax, aZ, Ay, cW, oB, oC, Az, AA, AB, oD, oE, U, oF int32
	var AC, AD, AE, AF, E, oG, cX, oH, AG, AH, AI, oI, oJ, AJ, AK, AL int32
	var oK, oL, AM, AN, AO, e2, oM, AP, AQ, AR, cY, AS, AT, AU, AV, aI int32
	var AW, oN, oO, oP, oQ, oR, oS, oT, oU, AX, AY, AZ, oV, oW, oX, v int32
	var dK, A0, A1, A2, oY, A3, A4, A5, oZ, A6, A7, A8, e3, A9, Ba, Bb int32
	var Bc, Bd, o0, o1, o2, Be, e4, dL, o3, a0, o4, o5, Bf, Bg, Bh, o6 int32
	var o7, am, o8, e5, o9, Bi, Bj, Bk, e6, pa, Bl, Bm, Bn, cZ, Bo, Bp int32
	var Bq, Br, a1, Bs, c0, pb, pc, Bt, Bu, Bv, pd, pe, cq, pf, pg, Bw int32
	var Bx, By, ph, pi, e7, a2, a3, a4, aa, ab, ac, ad, pj, cr, cs, ct int32
	var pk, a5, a6, a7, a8, w, x, y, pl, aD, pm, pn, po, pp, pq, pr int32
	var ps, dM, dN, dO, dP, dQ, pt, pu, cu, e8, e9, pv, pw, px, py, pz int32
	var c1, c2, c3, c4, c5, pA, pB, F, G, H, aJ, aK, aL, aM, pC, pD int32
	var pE, pF, pG, pH, fa, fb, fc, fd, c6, I, J, K, L, pI, N, O int32
	var P, Q, pJ, f, g, aN, aO, aP, pK, pL, pM, pN, pO, p, q, r int32
	var n, s, t, pP, pQ, fe, ff, fg, fh, fi, c7, aQ, br, bs, bt, bu int32
	var bv, bw, pR, pS, fj, fk, fl, fm, fn, fo, c8, c9, da, db, dc, dd int32
	var pT, pU, de, df, dg, dh, bx, pV, pW, an, ao, ap, aq, pX, pY, di int32
	var dj, dk, dR, dS, dT, pZ, p0, by, bz, dU, p1, p2, p3, fp, fq, p4 int32
	var p5, Bz, BA, BB, fr, fs, p6, p7, p8, p9, c, d, BC, qa, BD, BE int32
	var ft, qb, dV, BF, qc, qd, BG, BH, BI, BJ, BK, BL, qe, fu int32
	var BM, BN, BO, BP, BQ, BR int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = qo, vu, wx, x6, yE, yT, y8, zm, zA, zV, Ah, Ay, AW, Bs
	qf = m.G0
	b = qf - 256
	m.G0 = b
	qg = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[81])))
	if fv == 0 {
		goto ce
	}
	if fv != l0 {
		goto cf
	}
	fu = 0
O:
	m.G0 = b + 256
	return fu
ce:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fw {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fw + 1
cg:
	fx = m.G1
	*(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[81]))) = l0
	dl = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[82]))) = dl
	dW = 0
	if dl != 0 {
		goto ch
	}
	c = dW
	d = 1
a:
	BC = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[81])))
	if qa == 0 {
		goto ci
	}
	BD = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[82])))
	if c^1|base.B2i32(BE == 0) != 0 {
		dV = qa
		goto cj
	}
	ft = m.G1
	Fn7703(m, ft+55734, d, ft+2629)
	a = m.M
	qb = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[81])))
	if qb == 0 {
		goto o
	}
	dV = qb
cj:
	BF = m.G1
	*(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[81]))) = 0
	qc = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < qc {
		goto o
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = qd
	if qd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
o:
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[81])))
	if BL != 0 {
		goto ck
	}
	qe = -1
cl:
	fu = qe
	goto O
cf:
	qh = m.G1
	qi = m.G6
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	m.Env.PyErr_SetString(m, qj, qh+104054)
	a = m.M
	fu = -1
	goto O
ch:
	fy = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < fy {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = fy + 1
cm:
	fz = m.G1
	fA = m.Env.PyImport_AddModuleRef(m, fz+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[83]))) = fA
	if fA == 0 {
		c = dW
		d = 1
		goto a
	}
	fB = m.G1
	fC = m.Env.PyImport_AddModuleRef(m, fB+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[84]))) = fC
	if fC == 0 {
		c = dW
		d = 1
		goto a
	}
	fD = 0
	dX = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[81])))
	ql = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[83])))
	qm = m.Env.PyObject_SetAttrString(m, qk, dX+87812, ql)
	a = m.M
	if !(fD <= qm) {
		c = fD
		d = 1
		goto a
	}
	qn = m.G7
	dY = *(*int32)(unsafe.Add(a, uint32(qn)))
	if dY&-65536 == 51314688 {
		goto cn
	}
	fE = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dY) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dY)>>(uint(fE)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dZ + 55739
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dZ + 57452
	fF = b + 48
	qo = m.Env.PyOS_snprintf(m, fF, int32(200), dZ+78831, b+fE)
	a = m.M
	fG = 1
	d0 = 0
	qp = m.Env.PyErr_WarnEx(m, d0, fF, fG)
	a = m.M
	if qp < d0 {
		c = d0
		d = fG
		goto a
	}
cn:
	fH = 0
	qq = m.G1
	fI = m.Env.PyTuple_New(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[85]))) = fI
	if fI == 0 {
		c = fH
		d = 1
		goto a
	}
	fJ = 0
	fK = m.G1
	fL = m.Env.PyBytes_FromStringAndSize(m, fK+106664, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[86]))) = fL
	if fL == 0 {
		c = fJ
		d = 1
		goto a
	}
	fM = 0
	fN = m.G1
	fO = m.Env.PyUnicode_FromStringAndSize(m, fN+106664, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[87]))) = fO
	if fO == 0 {
		c = fM
		d = 1
		goto a
	}
	d1 = 0
	V = m.Env.PyBytes_FromStringAndSize(m, d1, int32(5376))
	a = m.M
	if V == d1 {
		c = d1
		d = 1
		goto a
	}
	cv = V + 16
	fP = 0
	fQ = fP
	d2 = fP
co:
	qr = m.G1
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(qr+437504+d2))))
	bA = fQ
	dm = qs | 65280
	a9 = d2 + 1
cp:
	if dm&1 == 0 {
		goto cq
	}
	qt = m.G1
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(qt+437504+a9))))
	*(*uint8)(unsafe.Add(a, uint32(cv+bA))) = uint8(qu)
	fR = 1
	do = bA + fR
	dp = a9 + fR
cr:
	if 5376 <= uint32(do) {
		goto cs
	}
	if dm&512 == 0 {
		fQ = do
		d2 = dp
		goto co
	}
	bA = do
	dm = int32(uint32(dm) >> 1)
	a9 = dp
	goto cp
cs:
	if dp != 3291 {
		goto ct
	}
	d7 = 0
	dq = d7
	d8 = d7
	d9 = d7
cu:
	qy = m.G1
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(qy+436560+dq))))
	fV = qz & 511
	fW = 0
	dr = m.Env.PyUnicode_DecodeUTF8(m, cv+d8, fV, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dr
	if dr == fW {
		ds = dr
		goto P
	}
	if uint32(d9) < 56 {
		ds = dr
		goto P
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	qA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ds = qA
P:
	if ds != 0 {
		goto cv
	}
	fX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fX {
		goto Q
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fY
	if fY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	c = 0
	d = 1
	goto a
cq:
	fS = a9 + 2
	qv = m.G1
	fT = qv + 437504 + a9
	fU = int32(*(*int8)(unsafe.Add(a, uint32(fT))))
	d3 = fU & 255
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(fT+1))))
	if fU <= -1 {
		goto cw
	}
	d4 = fS
	dn = cw
	d5 = d3
R:
	d6 = dn + 3
	if d6 == 0 {
		goto cx
	}
	base.MemoryCopy(m, cv+bA, cv+(bA-(d5+dn))+-3, d6)
cx:
	do = d6 + bA
	dp = d4
	goto cr
cw:
	if !(base.I32_extend8_s(cw) < 0) {
		d4 = fS
		dn = cw & 31
		d5 = cw<<2&384 + d3
		goto R
	}
	qw = m.G1
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(qw+437504+a9+2))))
	d4 = a9 + 3
	dn = qx
	d5 = cw<<7&16256 + d3
	goto R
S:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = p8
	d = p9
	goto a
ct:
	Bz = m.G1
	BA = m.G6
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	m.Env.PyErr_SetString(m, BB, Bz+77335)
	a = m.M
	fr = 1
	fs = 0
	p6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < p6 {
		c = fs
		d = fr
		goto a
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = p7
	if p7 != 0 {
		c = fs
		d = fr
		goto a
	}
	p8 = fs
	p9 = fr
	goto S
cy:
	qC = m.G1
	ar = cv + fZ
	f1 = m.Env.PyBytes_FromStringAndSize(m, ar, int32(172))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[88]))) = f1
	if f1 == 0 {
		goto j
	}
	qD = m.G1
	f2 = m.Env.PyBytes_FromStringAndSize(m, ar+172, int32(68))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[89]))) = f2
	if f2 == 0 {
		goto j
	}
	qE = m.G1
	f3 = m.Env.PyBytes_FromStringAndSize(m, ar+240, int32(157))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[90]))) = f3
	if f3 == 0 {
		goto j
	}
	qF = m.G1
	f4 = m.Env.PyBytes_FromStringAndSize(m, ar+397, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[91]))) = f4
	if f4 == 0 {
		goto j
	}
	qG = m.G1
	f5 = m.Env.PyBytes_FromStringAndSize(m, ar+429, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[92]))) = f5
	if f5 == 0 {
		goto j
	}
	qH = m.G1
	f6 = m.Env.PyBytes_FromStringAndSize(m, ar+445, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[93]))) = f6
	if f6 == 0 {
		goto j
	}
	qI = m.G1
	f7 = m.Env.PyBytes_FromStringAndSize(m, ar+484, int32(49))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[94]))) = f7
	if f7 == 0 {
		goto j
	}
	qJ = m.G1
	f8 = m.Env.PyBytes_FromStringAndSize(m, ar+533, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[95]))) = f8
	if f8 == 0 {
		goto j
	}
	qK = m.G1
	f9 = m.Env.PyBytes_FromStringAndSize(m, ar+573, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[96]))) = f9
	if f9 == 0 {
		goto j
	}
	qL = m.G1
	ga = m.Env.PyBytes_FromStringAndSize(m, ar+606, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[97]))) = ga
	if ga == 0 {
		goto j
	}
	gb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gb {
		goto T
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gc
	if gc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	ea = 184
cz:
	eb = 1
	ec = 0
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM+971300+ea)))
	qO = m.Env.PyObject_Hash(m, qN)
	a = m.M
	if qO == -1 {
		c = ec
		d = eb
		goto a
	}
	gd = ea + 4
	if gd != 1156 {
		ea = gd
		goto cz
	}
	qP = m.G1
	ge = m.Env.PyLong_FromLong(m, int32(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[98]))) = ge
	if ge == 0 {
		c = ec
		d = eb
		goto a
	}
	qQ = m.G1
	gf = m.Env.PyLong_FromLong(m, int32(1001))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[99]))) = gf
	if gf == 0 {
		c = ec
		d = eb
		goto a
	}
	gg = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gg == 0 {
		goto w
	}
	qR = m.G1
	cx = m.Env.PyUnicode_FromStringAndSize(m, qR+94613, int32(9))
	a = m.M
	if cx == 0 {
		goto w
	}
	cy = m.Env.PyObject_GetItem(m, gg, cx)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gh {
		goto U
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = gi
	if gi != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
U:
	if cy == 0 {
		goto w
	}
	gj = m.Env.PyObject_IsTrue(m, cy)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < gk {
		goto V
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = gl
	if gl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
V:
	if gj == -1 {
		goto w
	}
	qS = m.G1
	*(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[100]))) = gj
cA:
	qV = m.Env.PyErr_Occurred(m)
	a = m.M
	if qV != 0 {
		goto h
	}
	qW = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = qW
	gn = 1
	cz = m.Env.PyTuple_Pack(m, gn, b)
	a = m.M
	if cz == 0 {
		goto cB
	}
	gp = m.G1
	gq = Fn7689(m, 0, gp+829104, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[101]))) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gr {
		gt = gq
		goto cC
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gs
	if gs != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cD:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[101])))
	gt = qY
cC:
	if gt != 0 {
		goto W
	}
cB:
	qZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qZ == 0 {
		goto W
	}
	c = gn
	d = 1
	goto a
cv:
	qB = m.G1
	*(*int32)(unsafe.Add(a, uint32(qB+971300+dq+184))) = ds
	fZ = d8 + fV
	f0 = d9 + 1
	if f0 != 233 {
		dq = dq + 4
		d8 = fZ
		d9 = f0
		goto cu
	}
	goto cy
j:
	fp = 1
	fq = 0
	p4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < p4 {
		c = fq
		d = fp
		goto a
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = p5
	if p5 == 0 {
		p8 = fq
		p9 = fp
		goto S
	}
	c = fq
	d = fp
	goto a
w:
	gm = 1
	qT = m.G1
	*(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[100]))) = gm
	qU = m.Env.PyErr_Occurred(m)
	a = m.M
	if qU == 0 {
		goto cA
	}
	c = gm
	d = 1
	goto a
h:
	p3 = 1
	c = p3
	d = p3
	goto a
W:
	q0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q0 != 0 {
		goto h
	}
	ed = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[101])))
	gu = Fn7689(m, q1, ed+829192, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[102]))) = gu
	if gu != 0 {
		goto cE
	}
	q2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q2 != 0 {
		goto h
	}
cE:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[103])))
	if q4 == 0 {
		goto cF
	}
	ee = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[81])))
	q6 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[104])))
	q7 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[105])))
	q8 = m.Env.PyObject_SetAttr(m, q5, q6, q7)
	a = m.M
	if q8 < 0 {
		goto h
	}
cF:
	ef = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ef == 0 {
		goto h
	}
	q9 = m.G1
	ra = m.Env.PyDict_GetItemString(m, ef, q9+55739)
	a = m.M
	if ra != 0 {
		goto cG
	}
	gv = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[81])))
	rc = m.Env.PyDict_SetItemString(m, ef, gv+55739, rb)
	a = m.M
	if rc < 0 {
		goto h
	}
cG:
	aE = m.G1
	eg = m.G9
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[106]))) = eg
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[107]))) = eg
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[108]))) = eg
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[109]))) = aE + 972408
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[110]))) = aE + 972256
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[111]))) = aE + 972168
	rd = Fn7690(m)
	a = m.M
	if rd < 0 {
		goto h
	}
	re = Fn7691(m)
	a = m.M
	if re < 0 {
		goto h
	}
	rf = Fn7692(m)
	a = m.M
	if rf < 0 {
		goto h
	}
	rg = Fn7693(m)
	a = m.M
	if rg < 0 {
		goto h
	}
	cA = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rh
	ri = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rj
	rk = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rk
	rl = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[116])))
	B = Fn7694(m, rl, b+48, 4)
	a = m.M
	if B == 0 {
		goto h
	}
	dt = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[115])))
	gx = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[114])))
	gy = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[113])))
	aR = 1
	gz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[112])))
	bB = Fn7695(m, B, gz)
	a = m.M
	if bB == 0 {
		f = aR
		g = B
		goto b
	}
	gA = 0
	rm = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[82])))
	ro = m.Env.PyDict_SetItem(m, rn, gz, bB)
	a = m.M
	if ro < gA {
		N = bB
		O = aR
		P = gA
		Q = B
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gB {
		goto X
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gC
	if gC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
X:
	bC = Fn7695(m, B, gy)
	a = m.M
	if bC == 0 {
		f = aR
		g = B
		goto b
	}
	gD = 0
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[82])))
	rr = m.Env.PyDict_SetItem(m, rq, gy, bC)
	a = m.M
	if rr < gD {
		N = bC
		O = aR
		P = gD
		Q = B
		goto e
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gE {
		goto Y
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gF
	if gF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Y:
	bD = Fn7695(m, B, gx)
	a = m.M
	if bD == 0 {
		f = aR
		g = B
		goto b
	}
	gG = 0
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[82])))
	ru = m.Env.PyDict_SetItem(m, rt, gx, bD)
	a = m.M
	if ru < gG {
		N = bD
		O = aR
		P = gG
		Q = B
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gH {
		goto Z
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gI
	if gI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
Z:
	bE = Fn7695(m, B, gw)
	a = m.M
	if bE == 0 {
		f = aR
		g = B
		goto b
	}
	gJ = 0
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[82])))
	rx = m.Env.PyDict_SetItem(m, rw, gw, bE)
	a = m.M
	if rx < gJ {
		I = bE
		J = aR
		K = B
		L = gJ
		goto f
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gK {
		goto aa
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gL
	if gL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aa:
	gM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gM {
		goto ab
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gN
	if gN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	du = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rz
	rA = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rA
	gO = 1
	rB = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[120])))
	W = Fn7694(m, rB, b+48, 3)
	a = m.M
	if W != 0 {
		goto cH
	}
	c = gO
	d = 2
	goto a
x:
	dU = 1
	if bz == 0 {
		c = dU
		d = by
		goto a
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < p1 {
		c = dU
		d = by
		goto a
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = p2
	if p2 != 0 {
		c = dU
		d = by
		goto a
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	c = dU
	d = by
	goto a
ac:
	pZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < pZ {
		by = dR
		bz = dT
		goto x
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = p0
	if p0 != 0 {
		by = dR
		bz = dT
		goto x
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	by = dR
	bz = dT
	goto x
y:
	if dj == 0 {
		by = di
		bz = dk
		goto x
	}
	dR = di
	dS = dj
	dT = dk
	goto ac
l:
	pX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < pX {
		di = an
		dj = ao
		dk = aq
		goto y
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = pY
	if pY != 0 {
		di = an
		dj = ao
		dk = aq
		goto y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	di = an
	dj = ao
	dk = aq
	goto y
z:
	if bx == 0 {
		goto B
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pV {
		goto B
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pW
	if pW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
B:
	if dg == 0 {
		di = de
		dj = df
		dk = dh
		goto y
	}
	an = de
	ao = df
	ap = dg
	aq = dh
	goto l
C:
	pT = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < pT {
		de = c8
		df = c9
		dg = da
		dh = dc
		bx = dd
		goto z
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = pU
	if pU != 0 {
		de = c8
		df = c9
		dg = da
		dh = dc
		bx = dd
		goto z
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	de = c8
	df = c9
	dg = da
	dh = dc
	bx = dd
	goto z
ad:
	if fm == 0 {
		de = fj
		df = fk
		dg = fl
		dh = fn
		bx = fo
		goto z
	}
	c8 = fj
	c9 = fk
	da = fl
	db = fm
	dc = fn
	dd = fo
	goto C
r:
	pR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < pR {
		goto ae
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = pS
	if pS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ae:
	fj = br
	fk = bs
	fl = bt
	fm = bu
	fn = bv
	fo = bw
	goto ad
af:
	c7 = 0
	if fe == c7 {
		fj = ff
		fk = c7
		fl = fg
		fm = fh
		fn = c7
		fo = fi
		goto ad
	}
	aQ = fe
	br = ff
	bs = c7
	bt = fg
	bu = fh
	bv = c7
	bw = fi
	goto r
c:
	pP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < pP {
		goto ag
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = pQ
	if pQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	fe = p
	ff = q
	fg = r
	fh = t
	fi = s
	goto af
ah:
	pO = 0
	p = pO
	q = pK
	r = pL
	n = pM
	s = pN
	t = pO
	goto c
m:
	pK = aN
	pL = aO
	pM = aP
	pN = 0
	goto ah
b:
	aN = f
	aO = 0
	aP = g
	goto m
e:
	pJ = 0
	p = N
	q = O
	r = P
	n = Q
	s = pJ
	t = pJ
	goto c
f:
	pI = 0
	p = I
	q = J
	r = pI
	n = K
	s = L
	t = pI
	goto c
cH:
	eh = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[119])))
	gQ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[118])))
	bF = 2
	gR = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[117])))
	bG = Fn7695(m, W, gR)
	a = m.M
	if bG == 0 {
		f = bF
		g = W
		goto b
	}
	gS = 0
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[82])))
	rE = m.Env.PyDict_SetItem(m, rD, gR, bG)
	a = m.M
	if rE < gS {
		N = bG
		O = bF
		P = gS
		Q = W
		goto e
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gT {
		goto ai
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gU
	if gU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ai:
	bH = Fn7695(m, W, gQ)
	a = m.M
	if bH == 0 {
		f = bF
		g = W
		goto b
	}
	gV = 0
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[82])))
	rH = m.Env.PyDict_SetItem(m, rG, gQ, bH)
	a = m.M
	if rH < gV {
		N = bH
		O = bF
		P = gV
		Q = W
		goto e
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gW {
		goto aj
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gX
	if gX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aj:
	bI = Fn7695(m, W, gP)
	a = m.M
	if bI == 0 {
		f = bF
		g = W
		goto b
	}
	gY = 0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[82])))
	rK = m.Env.PyDict_SetItem(m, rJ, gP, bI)
	a = m.M
	if rK < gY {
		I = bI
		J = bF
		K = W
		L = gY
		goto f
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gZ {
		goto ak
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = g0
	if g0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ak:
	g1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g1 {
		goto al
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g2
	if g2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	ei = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rL
	rM = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rM
	rN = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[123])))
	as = Fn7694(m, rN, b+48, 2)
	a = m.M
	if as == 0 {
		c = gO
		d = 3
		goto a
	}
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[122])))
	dv = 3
	g5 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[121])))
	bJ = Fn7695(m, as, g5)
	a = m.M
	if bJ == 0 {
		f = dv
		g = as
		goto b
	}
	g6 = 0
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[82])))
	rQ = m.Env.PyDict_SetItem(m, rP, g5, bJ)
	a = m.M
	if rQ < g6 {
		N = bJ
		O = dv
		P = g6
		Q = as
		goto e
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g7 {
		goto am
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g8
	if g8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
am:
	bK = Fn7695(m, as, g4)
	a = m.M
	if bK == 0 {
		f = dv
		g = as
		goto b
	}
	g9 = 0
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[82])))
	rT = m.Env.PyDict_SetItem(m, rS, g4, bK)
	a = m.M
	if rT < g9 {
		I = bK
		J = dv
		K = as
		L = g9
		goto f
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ha {
		goto an
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hb
	if hb != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
an:
	hc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hc {
		goto ao
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hd
	if hd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ao:
	he = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rU
	hf = 1
	rV = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[125])))
	ba = Fn7694(m, rV, b+48, hf)
	a = m.M
	if ba == 0 {
		c = hf
		d = 4
		goto a
	}
	hg = 4
	rW = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[124])))
	bL = Fn7695(m, ba, hh)
	a = m.M
	if bL == 0 {
		f = hg
		g = ba
		goto b
	}
	hi = 0
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[82])))
	rZ = m.Env.PyDict_SetItem(m, rY, hh, bL)
	a = m.M
	if rZ < hi {
		I = bL
		J = hg
		K = ba
		L = hi
		goto f
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hj {
		goto ap
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hk
	if hk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ap:
	hl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hl {
		goto aq
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hm
	if hm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aq:
	hn = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r0
	ej = 1
	r1 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[127])))
	bb = Fn7694(m, r1, b+48, ej)
	a = m.M
	if bb == 0 {
		c = ej
		d = 5
		goto a
	}
	ho = 5
	r2 = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[126])))
	bM = Fn7695(m, bb, hp)
	a = m.M
	if bM == 0 {
		f = ho
		g = bb
		goto b
	}
	hq = 0
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[82])))
	r5 = m.Env.PyDict_SetItem(m, r4, hp, bM)
	a = m.M
	if r5 < hq {
		I = bM
		J = ho
		K = bb
		L = hq
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hr {
		goto ar
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hs
	if hs != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ar:
	ht = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ht {
		goto as
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hu
	if hu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
as:
	ek = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r6
	BM = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = BM
	r7 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[130])))
	X = Fn7694(m, r7, b+48, 3)
	a = m.M
	if X == 0 {
		c = ej
		d = 6
		goto a
	}
	el = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[131])))
	hw = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[129])))
	bN = 6
	hx = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[128])))
	bO = Fn7695(m, X, hx)
	a = m.M
	if bO == 0 {
		f = bN
		g = X
		goto b
	}
	hy = 0
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[82])))
	sa = m.Env.PyDict_SetItem(m, r9, hx, bO)
	a = m.M
	if sa < hy {
		N = bO
		O = bN
		P = hy
		Q = X
		goto e
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hz {
		goto at
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hA
	if hA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
at:
	bP = Fn7695(m, X, hw)
	a = m.M
	if bP == 0 {
		f = bN
		g = X
		goto b
	}
	hB = 0
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[82])))
	sd = m.Env.PyDict_SetItem(m, sc, hw, bP)
	a = m.M
	if sd < hB {
		N = bP
		O = bN
		P = hB
		Q = X
		goto e
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hC {
		goto au
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hD
	if hD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
au:
	bQ = Fn7695(m, X, hv)
	a = m.M
	if bQ == 0 {
		f = bN
		g = X
		goto b
	}
	hE = 0
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[82])))
	sg = m.Env.PyDict_SetItem(m, sf, hv, bQ)
	a = m.M
	if sg < hE {
		I = bQ
		J = bN
		K = X
		L = hE
		goto f
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hF {
		goto av
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hG
	if hG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
av:
	hH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hH {
		goto aw
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hI
	if hI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	hJ = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sh
	em = 1
	si = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[133])))
	bc = Fn7694(m, si, b+48, em)
	a = m.M
	if bc == 0 {
		c = em
		d = 8
		goto a
	}
	hK = 8
	sj = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[132])))
	bR = Fn7695(m, bc, hL)
	a = m.M
	if bR == 0 {
		f = hK
		g = bc
		goto b
	}
	hM = 0
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[82])))
	sm = m.Env.PyDict_SetItem(m, sl, hL, bR)
	a = m.M
	if sm < hM {
		I = bR
		J = hK
		K = bc
		L = hM
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hN {
		goto ax
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hO
	if hO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ax:
	hP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hP {
		goto ay
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hQ
	if hQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ay:
	en = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sn
	so = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = so
	sp = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[136])))
	at = Fn7694(m, sp, b+48, 2)
	a = m.M
	if at == 0 {
		c = em
		d = 9
		goto a
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[135])))
	dw = 9
	hT = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[134])))
	bS = Fn7695(m, at, hT)
	a = m.M
	if bS == 0 {
		f = dw
		g = at
		goto b
	}
	hU = 0
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[82])))
	ss = m.Env.PyDict_SetItem(m, sr, hT, bS)
	a = m.M
	if ss < hU {
		N = bS
		O = dw
		P = hU
		Q = at
		goto e
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hV {
		goto az
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hW
	if hW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
az:
	bT = Fn7695(m, at, hS)
	a = m.M
	if bT == 0 {
		f = dw
		g = at
		goto b
	}
	hX = 0
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[82])))
	sv = m.Env.PyDict_SetItem(m, su, hS, bT)
	a = m.M
	if sv < hX {
		I = bT
		J = dw
		K = at
		L = hX
		goto f
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hY {
		goto aA
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hZ
	if hZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aA:
	h0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < h0 {
		goto aB
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h1
	if h1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aB:
	h2 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sw
	h3 = 1
	sx = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[138])))
	bd = Fn7694(m, sx, b+48, h3)
	a = m.M
	if bd == 0 {
		c = h3
		d = 10
		goto a
	}
	h4 = 10
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[137])))
	bU = Fn7695(m, bd, sz)
	a = m.M
	if bU == 0 {
		f = h4
		g = bd
		goto b
	}
	h5 = 0
	h6 = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[82])))
	sB = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[139])))
	sC = m.Env.PyDict_SetItem(m, sA, sB, bU)
	a = m.M
	if sC < h5 {
		I = bU
		J = h4
		K = bd
		L = h5
		goto f
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < h7 {
		goto aC
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = h8
	if h8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aC:
	h9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h9 {
		goto aD
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ia
	if ia != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aD:
	ib = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sD
	ic = 1
	sE = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[141])))
	be = Fn7694(m, sE, b+48, ic)
	a = m.M
	if be == 0 {
		c = ic
		d = 11
		goto a
	}
	id = 11
	sF = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[140])))
	bV = Fn7695(m, be, ie)
	a = m.M
	if bV == 0 {
		f = id
		g = be
		goto b
	}
	ig = 0
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[82])))
	sI = m.Env.PyDict_SetItem(m, sH, ie, bV)
	a = m.M
	if sI < ig {
		I = bV
		J = id
		K = be
		L = ig
		goto f
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ih {
		goto aE
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ii
	if ii != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aE:
	ij = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ij {
		goto aF
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ik
	if ik != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aF:
	il = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sJ
	dx = 1
	sK = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[143])))
	bf = Fn7694(m, sK, b+48, dx)
	a = m.M
	if bf == 0 {
		c = dx
		d = 12
		goto a
	}
	im = 12
	sL = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[142])))
	bW = Fn7695(m, bf, in)
	a = m.M
	if bW == 0 {
		f = im
		g = bf
		goto b
	}
	io = 0
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[82])))
	sO = m.Env.PyDict_SetItem(m, sN, in, bW)
	a = m.M
	if sO < io {
		I = bW
		J = im
		K = bf
		L = io
		goto f
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ip {
		goto aG
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iq
	if iq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aG:
	ir = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ir {
		goto aH
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = is
	if is != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aH:
	eo = m.G1
	BN = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = BN
	BO = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = BO
	sP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[146])))
	C = Fn7694(m, sP, b+48, 4)
	a = m.M
	if C == 0 {
		c = dx
		d = 13
		goto a
	}
	dy = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[147])))
	iu = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[145])))
	iv = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[148])))
	aS = 13
	iw = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[144])))
	bX = Fn7695(m, C, iw)
	a = m.M
	if bX == 0 {
		f = aS
		g = C
		goto b
	}
	ix = 0
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[82])))
	sS = m.Env.PyDict_SetItem(m, sR, iw, bX)
	a = m.M
	if sS < ix {
		N = bX
		O = aS
		P = ix
		Q = C
		goto e
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iy {
		goto aI
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iz
	if iz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aI:
	bY = Fn7695(m, C, iv)
	a = m.M
	if bY == 0 {
		f = aS
		g = C
		goto b
	}
	iA = 0
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[82])))
	sV = m.Env.PyDict_SetItem(m, sU, iv, bY)
	a = m.M
	if sV < iA {
		N = bY
		O = aS
		P = iA
		Q = C
		goto e
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iB {
		goto aJ
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iC
	if iC != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aJ:
	bZ = Fn7695(m, C, iu)
	a = m.M
	if bZ == 0 {
		f = aS
		g = C
		goto b
	}
	iD = 0
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[82])))
	sY = m.Env.PyDict_SetItem(m, sX, iu, bZ)
	a = m.M
	if sY < iD {
		N = bZ
		O = aS
		P = iD
		Q = C
		goto e
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iE {
		goto aK
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iF
	if iF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aK:
	b0 = Fn7695(m, C, it)
	a = m.M
	if b0 == 0 {
		f = aS
		g = C
		goto b
	}
	iG = 0
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[82])))
	s1 = m.Env.PyDict_SetItem(m, s0, it, b0)
	a = m.M
	if s1 < iG {
		I = b0
		J = aS
		K = C
		L = iG
		goto f
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iH {
		goto aL
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iI
	if iI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aL:
	iJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iJ {
		goto aM
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iK
	if iK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	ep = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s3
	s4 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[151])))
	au = Fn7694(m, s4, b+48, 2)
	a = m.M
	if au == 0 {
		c = dx
		d = 14
		goto a
	}
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[150])))
	dz = 14
	iN = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[149])))
	b1 = Fn7695(m, au, iN)
	a = m.M
	if b1 == 0 {
		f = dz
		g = au
		goto b
	}
	iO = 0
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[82])))
	s7 = m.Env.PyDict_SetItem(m, s6, iN, b1)
	a = m.M
	if s7 < iO {
		N = b1
		O = dz
		P = iO
		Q = au
		goto e
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iP {
		goto aN
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iQ
	if iQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aN:
	b2 = Fn7695(m, au, iM)
	a = m.M
	if b2 == 0 {
		f = dz
		g = au
		goto b
	}
	iR = 0
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[82])))
	ta = m.Env.PyDict_SetItem(m, s9, iM, b2)
	a = m.M
	if ta < iR {
		I = b2
		J = dz
		K = au
		L = iR
		goto f
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iS {
		goto aO
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iT
	if iT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aO:
	iU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iU {
		goto aP
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iV
	if iV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aP:
	iW = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tb
	eq = 1
	tc = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[153])))
	bg = Fn7694(m, tc, b+48, eq)
	a = m.M
	if bg == 0 {
		c = eq
		d = 15
		goto a
	}
	iX = 15
	td = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[152])))
	b3 = Fn7695(m, bg, iY)
	a = m.M
	if b3 == 0 {
		f = iX
		g = bg
		goto b
	}
	iZ = 0
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[82])))
	tg = m.Env.PyDict_SetItem(m, tf, iY, b3)
	a = m.M
	if tg < iZ {
		I = b3
		J = iX
		K = bg
		L = iZ
		goto f
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i0 {
		goto aQ
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i1
	if i1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aQ:
	i2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < i2 {
		goto aR
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = i3
	if i3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aR:
	i4 = m.G1
	BP = *(*int64)(unsafe.Add(a, uint32(i4)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = BP
	th = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[155])))
	av = Fn7694(m, th, b+48, 2)
	a = m.M
	if av == 0 {
		c = eq
		d = 16
		goto a
	}
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[156])))
	dA = 16
	i7 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[154])))
	b4 = Fn7695(m, av, i7)
	a = m.M
	if b4 == 0 {
		f = dA
		g = av
		goto b
	}
	i8 = 0
	ti = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[82])))
	tk = m.Env.PyDict_SetItem(m, tj, i7, b4)
	a = m.M
	if tk < i8 {
		N = b4
		O = dA
		P = i8
		Q = av
		goto e
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i9 {
		goto aS
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ja
	if ja != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aS:
	b5 = Fn7695(m, av, i6)
	a = m.M
	if b5 == 0 {
		f = dA
		g = av
		goto b
	}
	jb = 0
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[82])))
	tn = m.Env.PyDict_SetItem(m, tm, i6, b5)
	a = m.M
	if tn < jb {
		I = b5
		J = dA
		K = av
		L = jb
		goto f
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jc {
		goto aT
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jd
	if jd != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aT:
	je = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < je {
		goto aU
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jf
	if jf != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aU:
	jg = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = to
	aw = 1
	tp = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[158])))
	bh = Fn7694(m, tp, b+48, aw)
	a = m.M
	if bh == 0 {
		c = aw
		d = 17
		goto a
	}
	jh = 17
	tq = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[157])))
	b6 = Fn7695(m, bh, ji)
	a = m.M
	if b6 == 0 {
		f = jh
		g = bh
		goto b
	}
	jj = 0
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[82])))
	tt = m.Env.PyDict_SetItem(m, ts, ji, b6)
	a = m.M
	if tt < jj {
		I = b6
		J = jh
		K = bh
		L = jj
		goto f
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jk {
		goto aV
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jl
	if jl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aV:
	jm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jm {
		goto aW
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jn
	if jn != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aW:
	jo = 20
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[124])))
	cB = Fn7696(m, tv)
	a = m.M
	if cB == 0 {
		c = aw
		d = jo
		goto a
	}
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jp
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tx
	cC = Fn7697(m, cB, b+52, -2147483647, jp)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jq {
		goto aX
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jr
	if jr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aX:
	if cC == 0 {
		c = aw
		d = jo
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < js {
		goto aY
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jt
	if jt != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aY:
	ty = m.G5
	tz = m.G14
	tA = m.G26
	if cC == ty {
		goto cI
	}
	aT = tz
cJ:
	ju = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ju {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ju + 1
cK:
	dB = 0
	jv = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[82])))
	tC = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[160])))
	tD = m.Env.PyDict_SetItem(m, tB, tC, aT)
	a = m.M
	if dB <= tD {
		goto cL
	}
	aN = 20
	aO = dB
	aP = aT
	goto m
cI:
	aT = tA
	goto cJ
cL:
	jw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jw {
		goto aZ
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jx
	if jx != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aZ:
	jy = 21
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[128])))
	ax = Fn7696(m, tF)
	a = m.M
	if ax == 0 {
		c = aw
		d = jy
		goto a
	}
	tG = m.G26
	if ax == tG {
		goto a0
	}
	tH = m.G14
	if ax == tH {
		goto a0
	}
	tI = m.G5
	if ax != tI {
		goto cM
	}
a0:
	tJ = m.G26
	jB = base.B2i32(ax == tJ)
cN:
	jC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jC {
		goto a1
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jD
	if jD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a1:
	if jB != 0 {
		goto cO
	}
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[160])))
	ay = Fn7696(m, tL)
	a = m.M
	if ay == 0 {
		c = aw
		d = jy
		goto a
	}
	tM = m.G26
	if ay == tM {
		goto a2
	}
	tN = m.G14
	if ay == tN {
		goto a2
	}
	tO = m.G5
	if ay != tO {
		goto cP
	}
a2:
	tP = m.G26
	jG = base.B2i32(ay == tP)
cQ:
	jH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jH {
		goto a3
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jI
	if jI != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a3:
	if jG == 0 {
		goto cR
	}
cO:
	er = m.G1
	BQ = *(*int64)(unsafe.Add(a, uint32(er)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = BQ
	tQ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tQ
	tR = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[163])))
	ae = Fn7694(m, tR, b+48, 3)
	a = m.M
	if ae != 0 {
		goto cS
	}
	c = aw
	d = 22
	goto a
a4:
	c6 = 0
	if fd == c6 {
		fe = fa
		ff = fb
		fg = fc
		fh = c6
		fi = c6
		goto af
	}
	p = fa
	q = fb
	r = fc
	n = fd
	s = c6
	t = c6
	goto c
a5:
	fa = pG
	fb = 21
	fc = 0
	fd = pH
	goto a4
cM:
	jz = 0
	jA = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	if jA < jz {
		pG = jz
		pH = ax
		goto a5
	}
	jB = jA
	goto cN
a6:
	pF = 0
	p = pF
	q = cD
	r = pD
	n = ae
	s = pF
	t = pE
	goto c
n:
	pC = 0
	p = pC
	q = aJ
	r = pC
	n = aK
	s = aL
	t = aM
	goto c
u:
	kc = 0
	i = m.Env.PySet_New(m, kc)
	a = m.M
	if i != 0 {
		goto cT
	}
	c = aw
	d = 28
	goto a
a7:
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
	goto u
cR:
	et = m.G1
	BR = *(*int64)(unsafe.Add(a, uint32(et)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = BR
	t1 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t1
	t2 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[164])))
	Y = Fn7694(m, t2, b+48, 3)
	a = m.M
	if Y != 0 {
		goto cU
	}
	c = aw
	d = 24
	goto a
cP:
	jE = 0
	jF = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if jF < jE {
		pG = jE
		pH = ay
		goto a5
	}
	jG = jF
	goto cQ
cS:
	es = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[162])))
	jK = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[165])))
	cD = 22
	jL = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[161])))
	b7 = Fn7695(m, ae, jL)
	a = m.M
	if b7 == 0 {
		aN = cD
		aO = dB
		aP = ae
		goto m
	}
	jM = 0
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[82])))
	tU = m.Env.PyDict_SetItem(m, tT, jL, b7)
	a = m.M
	if tU < jM {
		pD = jM
		pE = b7
		goto a6
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jN {
		goto a8
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jO
	if jO != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a8:
	b8 = Fn7695(m, ae, jK)
	a = m.M
	if b8 == 0 {
		f = cD
		g = ae
		goto b
	}
	jP = 0
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[82])))
	tX = m.Env.PyDict_SetItem(m, tW, jK, b8)
	a = m.M
	if tX < jP {
		pD = jP
		pE = b8
		goto a6
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jQ {
		goto a9
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jR
	if jR != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
a9:
	b9 = Fn7695(m, ae, jJ)
	a = m.M
	if b9 == 0 {
		f = cD
		g = ae
		goto b
	}
	jS = 0
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[82])))
	t0 = m.Env.PyDict_SetItem(m, tZ, jJ, b9)
	a = m.M
	if t0 < jS {
		aJ = cD
		aK = ae
		aL = jS
		aM = b9
		goto n
	}
	jT = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jT {
		goto ba
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jU
	if jU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ba:
	jV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jV {
		goto u
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jW
	if jW == 0 {
		kb = ae
		goto a7
	}
	goto u
cU:
	eu = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[162])))
	jY = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[165])))
	ca = 24
	jZ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[161])))
	cb = Fn7695(m, Y, jZ)
	a = m.M
	if cb == 0 {
		aN = ca
		aO = dB
		aP = Y
		goto m
	}
	j0 = 0
	t3 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[82])))
	t5 = m.Env.PyDict_SetItem(m, t4, jZ, cb)
	a = m.M
	if t5 < j0 {
		aJ = ca
		aK = Y
		aL = j0
		aM = cb
		goto n
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < j1 {
		goto bb
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = j2
	if j2 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bb:
	cc = Fn7695(m, Y, jY)
	a = m.M
	if cc == 0 {
		f = ca
		g = Y
		goto b
	}
	j3 = 0
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[82])))
	t8 = m.Env.PyDict_SetItem(m, t7, jY, cc)
	a = m.M
	if t8 < j3 {
		aJ = ca
		aK = Y
		aL = j3
		aM = cc
		goto n
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < j4 {
		goto bc
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = j5
	if j5 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bc:
	cd = Fn7695(m, Y, jX)
	a = m.M
	if cd == 0 {
		f = ca
		g = Y
		goto b
	}
	j6 = 0
	t9 = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[82])))
	ub = m.Env.PyDict_SetItem(m, ua, jX, cd)
	a = m.M
	if ub < j6 {
		aJ = ca
		aK = Y
		aL = j6
		aM = cd
		goto n
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < j7 {
		goto bd
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = j8
	if j8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bd:
	j9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < j9 {
		goto u
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ka
	if ka != 0 {
		goto u
	}
	kb = Y
	goto a7
cT:
	az = 28
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[166])))
	ue = m.Env.PySet_Add(m, i, ud)
	a = m.M
	if ue < 0 {
		F = az
		G = i
		H = kc
		goto g
	}
	kd = 0
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[167])))
	uh = m.Env.PySet_Add(m, i, ug)
	a = m.M
	if uh < kd {
		F = az
		G = i
		H = kd
		goto g
	}
	ke = 0
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[168])))
	uk = m.Env.PySet_Add(m, i, uj)
	a = m.M
	if uk < ke {
		F = az
		G = i
		H = ke
		goto g
	}
	kf = 0
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[169])))
	un = m.Env.PySet_Add(m, i, um)
	a = m.M
	if un < kf {
		F = az
		G = i
		H = kf
		goto g
	}
	kg = 0
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[170])))
	uq = m.Env.PySet_Add(m, i, up)
	a = m.M
	if uq < kg {
		F = az
		G = i
		H = kg
		goto g
	}
	kh = 0
	ur = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[171])))
	ut = m.Env.PySet_Add(m, i, us)
	a = m.M
	if ut < kh {
		F = az
		G = i
		H = kh
		goto g
	}
	ki = 0
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[172])))
	uw = m.Env.PySet_Add(m, i, uv)
	a = m.M
	if uw < ki {
		F = az
		G = i
		H = ki
		goto g
	}
	kj = 0
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[173])))
	uz = m.Env.PySet_Add(m, i, uy)
	a = m.M
	if uz < kj {
		F = az
		G = i
		H = kj
		goto g
	}
	kk = 0
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[174])))
	uC = m.Env.PySet_Add(m, i, uB)
	a = m.M
	if uC < kk {
		F = az
		G = i
		H = kk
		goto g
	}
	ev = 0
	uD = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[175])))
	uF = m.Env.PySet_Add(m, i, uE)
	a = m.M
	if uF < ev {
		aN = az
		aO = ev
		aP = i
		goto m
	}
	uG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	uH = m.G45
	if uG != uH {
		goto cV
	}
	kl = *(*int32)(unsafe.Add(a, uint32(i)))
	if kl <= 1073741823 {
		goto cW
	}
	aU = i
D:
	ex = 0
	kp = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[82])))
	uK = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[176])))
	uL = m.Env.PyDict_SetItem(m, uJ, uK, aU)
	a = m.M
	if ex <= uL {
		goto cX
	}
	aa = 26
	ab = 0
	ac = aU
	ad = ex
i:
	pj = 0
	c8 = aa
	c9 = ab
	da = pj
	db = ac
	dc = ad
	dd = pj
	goto C
g:
	pK = F
	pL = 0
	pM = G
	pN = H
	goto ah
be:
	if 1073741823 < ew {
		aU = dC
		goto D
	}
	ko = ew + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ko
	if ko != 0 {
		aU = dC
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aU = dC
	goto D
cV:
	kn = m.Env.PyFrozenSet_New(m, i)
	a = m.M
	if kn != 0 {
		goto cY
	}
	aN = 26
	aO = ev
	aP = i
	goto m
cW:
	km = kl + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = km
	ew = km
	dC = i
	goto be
cY:
	uI = *(*int32)(unsafe.Add(a, uint32(i)))
	ew = uI
	dC = kn
	goto be
bf:
	pB = 0
	p = k
	q = cE
	r = pB
	n = z
	s = pB
	t = l
	goto c
v:
	pA = 0
	aQ = c1
	br = c2
	bs = pA
	bt = c3
	bu = c4
	bv = pA
	bw = c5
	goto r
bg:
	c1 = k
	c2 = 42
	c3 = o
	c4 = l
	c5 = u
	goto v
bh:
	aQ = h
	br = 96
	bs = pw
	bt = px
	bu = py
	bv = 0
	bw = pz
	goto r
E:
	pv = 0
	pw = pv
	px = pv
	py = e8
	pz = e9
	goto bh
s:
	e8 = af
	e9 = cu
	goto E
bi:
	c1 = h
	c2 = eC
	c3 = 0
	c4 = aB
	c5 = pu
	goto v
A:
	pt = 0
	aQ = dM
	br = dN
	bs = dO
	bt = pt
	bu = dP
	bv = pt
	bw = dQ
	goto r
bj:
	aQ = e
	br = 125
	bs = pp
	bt = pq
	bu = pr
	bv = 0
	bw = ps
	goto r
bk:
	po = 0
	pp = po
	pq = po
	pr = pm
	ps = pn
	goto bj
k:
	pm = D
	pn = aD
	goto bk
d:
	pl = 0
	c1 = w
	c2 = x
	c3 = pl
	c4 = y
	c5 = pl
	goto v
p:
	dM = a5
	dN = a6
	dO = a7
	dP = a8
	dQ = 0
	goto A
t:
	pk = 0
	dM = cr
	dN = cs
	dO = ct
	dP = pk
	dQ = pk
	goto A
cX:
	kq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kq {
		goto bl
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kr
	if kr != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bl:
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[157])))
	ce = Fn7696(m, uN)
	a = m.M
	if ce == 0 {
		c = aw
		d = 42
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ce
	z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if z == 0 {
		aa = 42
		ab = 0
		ac = ce
		ad = ex
		goto i
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ks {
		goto bm
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kt
	if kt != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bm:
	ku = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ku {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ku + 1
cZ:
	cE = 42
	k = Fn7698(m, z)
	a = m.M
	if k == 0 {
		ey = 0
		p = ey
		q = cE
		r = ey
		n = z
		s = ey
		t = z
		goto c
	}
	kv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kv {
		goto bn
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kw
	if kw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bn:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		N = k
		O = cE
		P = 0
		Q = z
		goto e
	}
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[177])))
	uQ = m.G14
	uR = m.Env.PyDict_SetItem(m, l, uP, uQ)
	a = m.M
	if uR < 0 {
		goto bf
	}
	u = Fn7699(m, k, l)
	a = m.M
	if u == 0 {
		goto bf
	}
	ez = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[178])))
	uS = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[179])))
	uT = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[180])))
	o = Fn7700(m, u, k, kx, kx, l, uS, uT)
	a = m.M
	if o == 0 {
		p = k
		q = cE
		r = 0
		n = z
		s = u
		t = l
		goto c
	}
	if k == z {
		goto c0
	}
	uU = m.G1
	uV = m.Env.PyDict_SetItemString(m, o, uU+88144, z)
	a = m.M
	if !(0 <= uV) {
		p = k
		q = cE
		r = o
		n = z
		s = u
		t = l
		goto c
	}
c0:
	ky = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ky {
		goto bo
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kz
	if kz != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bo:
	j = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if j == 0 {
		goto bg
	}
	aA = 42
	kA = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[181])))
	uX = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[182])))
	uY = m.Env.PyDict_SetItem(m, j, uW, uX)
	a = m.M
	if !(0 <= uY) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kB = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[183])))
	u0 = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[184])))
	u1 = m.Env.PyDict_SetItem(m, j, uZ, u0)
	a = m.M
	if !(0 <= u1) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kC = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[185])))
	u3 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[186])))
	u4 = m.Env.PyDict_SetItem(m, j, u2, u3)
	a = m.M
	if !(0 <= u4) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kD = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[187])))
	u6 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[188])))
	u7 = m.Env.PyDict_SetItem(m, j, u5, u6)
	a = m.M
	if !(0 <= u7) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kE = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[189])))
	u9 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[190])))
	va = m.Env.PyDict_SetItem(m, j, u8, u9)
	a = m.M
	if !(0 <= va) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kF = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[191])))
	vc = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[192])))
	vd = m.Env.PyDict_SetItem(m, j, vb, vc)
	a = m.M
	if !(0 <= vd) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kG = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[193])))
	vf = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[194])))
	vg = m.Env.PyDict_SetItem(m, j, ve, vf)
	a = m.M
	if !(0 <= vg) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kH = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[195])))
	vi = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[196])))
	vj = m.Env.PyDict_SetItem(m, j, vh, vi)
	a = m.M
	if !(0 <= vj) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kI = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[197])))
	vl = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[198])))
	vm = m.Env.PyDict_SetItem(m, j, vk, vl)
	a = m.M
	if !(0 <= vm) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	vn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	vo = m.G9
	vp = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[199])))
	if vn != vo {
		goto c1
	}
	vq = m.Env.PyDict_SetItem(m, o, kJ, j)
	a = m.M
	kK = vq
c2:
	if 0 <= kK {
		goto c3
	}
	p = k
	q = aA
	r = o
	n = j
	s = u
	t = l
	goto c
c1:
	vr = m.Env.PyObject_SetItem(m, o, kJ, j)
	a = m.M
	kK = vr
	goto c2
c3:
	kL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kL {
		goto bp
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kM
	if kM != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bp:
	vs = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[178])))
	bi = Fn7701(m, u, vt, k, o, l)
	a = m.M
	if bi == 0 {
		goto bg
	}
	vu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	kN = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[82])))
	vw = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[178])))
	vx = m.Env.PyDict_SetItem(m, vv, vw, bi)
	a = m.M
	if !(0 <= vx) {
		p = k
		q = 42
		r = o
		n = bi
		s = u
		t = l
		goto c
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kO {
		goto bq
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kP
	if kP != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bq:
	kQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kQ {
		goto br
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kR
	if kR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
br:
	kS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kS {
		goto bs
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kT
	if kT != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bs:
	kU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kU {
		goto bt
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kV
	if kV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bt:
	kW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kW {
		goto bu
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kX
	if kX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bu:
	A = 1
	eA = 0
	dD = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[85])))
	kY = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[200])))
	vz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[179])))
	vA = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[201])))
	h = Fn7700(m, eA, vy, kY, kY, eA, vz, vA)
	a = m.M
	if h == 0 {
		c = A
		d = 96
		goto a
	}
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		e8 = eA
		e9 = 0
		goto E
	}
	kZ = 0
	k0 = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[202])))
	vC = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[203])))
	vD = m.Env.PyDict_SetItem(m, af, vB, vC)
	a = m.M
	if vD < kZ {
		cu = kZ
		goto s
	}
	k1 = 0
	k2 = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[204])))
	vF = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[205])))
	vG = m.Env.PyDict_SetItem(m, af, vE, vF)
	a = m.M
	if vG < k1 {
		cu = k1
		goto s
	}
	k3 = 0
	k4 = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[206])))
	vI = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[207])))
	vJ = m.Env.PyDict_SetItem(m, af, vH, vI)
	a = m.M
	if vJ < k3 {
		cu = k3
		goto s
	}
	k5 = 0
	k6 = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[208])))
	vL = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[209])))
	vM = m.Env.PyDict_SetItem(m, af, vK, vL)
	a = m.M
	if vM < k5 {
		cu = k5
		goto s
	}
	k7 = 0
	k8 = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[210])))
	vO = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[211])))
	vP = m.Env.PyDict_SetItem(m, af, vN, vO)
	a = m.M
	if vP < k7 {
		cu = k7
		goto s
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	vR = m.G9
	vS = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[199])))
	if vQ != vR {
		goto c4
	}
	vT = m.Env.PyDict_SetItem(m, h, k9, af)
	a = m.M
	la = vT
c5:
	lb = 0
	if la < lb {
		cu = lb
		goto s
	}
	lc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lc {
		goto bv
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ld
	if ld != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bv:
	vV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	vW = m.G9
	vX = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[202])))
	if vV != vW {
		goto c6
	}
	vY = m.G5
	vZ = m.Env.PyDict_SetItem(m, h, le, vY)
	a = m.M
	lf = vZ
c7:
	lg = 0
	if lg <= lf {
		goto c8
	}
	w = h
	x = 104
	y = lg
	goto d
c4:
	vU = m.Env.PyObject_SetItem(m, h, k9, af)
	a = m.M
	la = vU
	goto c5
c6:
	v0 = m.G5
	v1 = m.Env.PyObject_SetItem(m, h, le, v0)
	a = m.M
	lf = v1
	goto c7
c8:
	v2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v3 = m.G9
	v4 = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[204])))
	if v2 != v3 {
		goto c9
	}
	v5 = m.G5
	v6 = m.Env.PyDict_SetItem(m, h, lh, v5)
	a = m.M
	li = v6
da:
	lj = 0
	if lj <= li {
		goto db
	}
	w = h
	x = 107
	y = lj
	goto d
c9:
	v7 = m.G5
	v8 = m.Env.PyObject_SetItem(m, h, lh, v7)
	a = m.M
	li = v8
	goto da
db:
	v9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wa = m.G9
	wb = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[206])))
	if v9 != wa {
		goto dc
	}
	wc = m.G5
	wd = m.Env.PyDict_SetItem(m, h, lk, wc)
	a = m.M
	ll = wd
dd:
	lm = 0
	if lm <= ll {
		goto de
	}
	w = h
	x = 111
	y = lm
	goto d
dc:
	we = m.G5
	wf = m.Env.PyObject_SetItem(m, h, lk, we)
	a = m.M
	ll = wf
	goto dd
de:
	wg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wh = m.G9
	wi = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[208])))
	if wg != wh {
		goto df
	}
	wj = m.G5
	wk = m.Env.PyDict_SetItem(m, h, ln, wj)
	a = m.M
	lo = wk
dg:
	lp = 0
	if lp <= lo {
		goto dh
	}
	w = h
	x = 114
	y = lp
	goto d
df:
	wl = m.G5
	wm = m.Env.PyObject_SetItem(m, h, ln, wl)
	a = m.M
	lo = wm
	goto dg
dh:
	wn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wo = m.G9
	wp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[210])))
	if wn != wo {
		goto di
	}
	wq = m.G5
	wr = m.Env.PyDict_SetItem(m, h, lq, wq)
	a = m.M
	lr = wr
dj:
	ls = 0
	if ls <= lr {
		goto dk
	}
	w = h
	x = 118
	y = ls
	goto d
di:
	ws = m.G5
	wt = m.Env.PyObject_SetItem(m, h, lq, ws)
	a = m.M
	lr = wt
	goto dj
dk:
	lt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[85])))
	wv = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[200])))
	eB = 0
	ww = m.G8
	aB = Fn7701(m, ww, wv, wu, h, eB)
	a = m.M
	if aB == 0 {
		e8 = 0
		e9 = eB
		goto E
	}
	wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	eC = 95
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[121])))
	cf = Fn7696(m, wz)
	a = m.M
	if cf == 0 {
		pu = eB
		goto bi
	}
	wA = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wA
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	wB = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[212])))
	if bj == dE {
		dM = h
		dN = eC
		dO = cf
		dP = aB
		dQ = dE
		goto A
	}
	lu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lu {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = lu + 1
dl:
	cF = m.Env.PyObject_Vectorcall(m, cf, b+52, int32(-2147483648), bj)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lv {
		goto bw
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lw
	if lw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bw:
	lx = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lx {
		goto bx
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ly
	if ly != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bx:
	if cF == 0 {
		dM = h
		dN = eC
		dO = 0
		dP = aB
		dQ = dE
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eD
	cg = Fn7697(m, cF, b+52, -2147483647, eD)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < lz {
		goto by
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = lA
	if lA != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
by:
	if cg == 0 {
		pu = eD
		goto bi
	}
	lB = 0
	lC = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[82])))
	wD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[200])))
	wE = m.Env.PyDict_SetItem(m, wC, wD, cg)
	a = m.M
	if !(lB <= wE) {
		pw = lB
		px = 0
		py = aB
		pz = cg
		goto bh
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < lD {
		goto bz
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = lE
	if lE != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bz:
	lF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lF {
		goto bA
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lG
	if lG != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bA:
	lH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lH {
		goto bB
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lI
	if lI != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bB:
	dF = 0
	eE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[85])))
	lJ = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[213])))
	wG = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[179])))
	e = Fn7700(m, dF, wF, lJ, lJ, dF, wG, dF)
	a = m.M
	if e == 0 {
		c = A
		d = 125
		goto a
	}
	D = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if D == 0 {
		pm = dF
		pn = 0
		goto bk
	}
	lK = 0
	lL = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[214])))
	wI = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[215])))
	wJ = m.Env.PyDict_SetItem(m, D, wH, wI)
	a = m.M
	if wJ < lK {
		aD = lK
		goto k
	}
	lM = 0
	lN = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[216])))
	wL = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[217])))
	wM = m.Env.PyDict_SetItem(m, D, wK, wL)
	a = m.M
	if wM < lM {
		aD = lM
		goto k
	}
	lO = 0
	lP = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[218])))
	wO = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[219])))
	wP = m.Env.PyDict_SetItem(m, D, wN, wO)
	a = m.M
	if wP < lO {
		aD = lO
		goto k
	}
	lQ = 0
	lR = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[220])))
	wR = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[221])))
	wS = m.Env.PyDict_SetItem(m, D, wQ, wR)
	a = m.M
	if wS < lQ {
		aD = lQ
		goto k
	}
	lS = 0
	lT = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[222])))
	wU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[223])))
	wV = m.Env.PyDict_SetItem(m, D, wT, wU)
	a = m.M
	if wV < lS {
		aD = lS
		goto k
	}
	lU = 0
	lV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[224])))
	wX = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[225])))
	wY = m.Env.PyDict_SetItem(m, D, wW, wX)
	a = m.M
	if wY < lU {
		aD = lU
		goto k
	}
	lW = 0
	lX = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[226])))
	w0 = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[227])))
	w1 = m.Env.PyDict_SetItem(m, D, wZ, w0)
	a = m.M
	if w1 < lW {
		aD = lW
		goto k
	}
	lY = 0
	lZ = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[228])))
	w3 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[217])))
	w4 = m.Env.PyDict_SetItem(m, D, w2, w3)
	a = m.M
	if w4 < lY {
		aD = lY
		goto k
	}
	l1 = 0
	l2 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[229])))
	w6 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[230])))
	w7 = m.Env.PyDict_SetItem(m, D, w5, w6)
	a = m.M
	if w7 < l1 {
		aD = l1
		goto k
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w9 = m.G9
	xa = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[199])))
	if w8 != w9 {
		goto dm
	}
	xb = m.Env.PyDict_SetItem(m, e, l3, D)
	a = m.M
	l4 = xb
dn:
	l5 = 0
	if l4 < l5 {
		aD = l5
		goto k
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < l6 {
		goto bC
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = l7
	if l7 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bC:
	xd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xe = m.G9
	xf = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[218])))
	if xd != xe {
		goto do
	}
	xg = m.G5
	xh = m.Env.PyDict_SetItem(m, e, l8, xg)
	a = m.M
	l9 = xh
dp:
	ma = 0
	if ma <= l9 {
		goto dq
	}
	w = e
	x = 128
	y = ma
	goto d
dm:
	xc = m.Env.PyObject_SetItem(m, e, l3, D)
	a = m.M
	l4 = xc
	goto dn
do:
	xi = m.G5
	xj = m.Env.PyObject_SetItem(m, e, l8, xi)
	a = m.M
	l9 = xj
	goto dp
dq:
	xk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xl = m.G9
	xm = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[220])))
	if xk != xl {
		goto dr
	}
	xn = m.G5
	xo = m.Env.PyDict_SetItem(m, e, mb, xn)
	a = m.M
	mc = xo
ds:
	md = 0
	if md <= mc {
		goto dt
	}
	w = e
	x = 129
	y = md
	goto d
dr:
	xp = m.G5
	xq = m.Env.PyObject_SetItem(m, e, mb, xp)
	a = m.M
	mc = xq
	goto ds
dt:
	xr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xs = m.G9
	xt = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[222])))
	if xr != xs {
		goto du
	}
	xu = m.G5
	xv = m.Env.PyDict_SetItem(m, e, me, xu)
	a = m.M
	mf = xv
dv:
	mg = 0
	if mg <= mf {
		goto dw
	}
	w = e
	x = 130
	y = mg
	goto d
du:
	xw = m.G5
	xx = m.Env.PyObject_SetItem(m, e, me, xw)
	a = m.M
	mf = xx
	goto dv
dw:
	xy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xz = m.G9
	xA = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[224])))
	if xy != xz {
		goto dx
	}
	xB = m.G5
	xC = m.Env.PyDict_SetItem(m, e, mh, xB)
	a = m.M
	mi = xC
dy:
	eF = 0
	if eF <= mi {
		goto dz
	}
	w = e
	x = 131
	y = eF
	goto d
dx:
	xD = m.G5
	xE = m.Env.PyObject_SetItem(m, e, mh, xD)
	a = m.M
	mi = xE
	goto dy
dz:
	xF = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[122])))
	bk = Fn7696(m, xG)
	a = m.M
	if bk == 0 {
		w = e
		x = 132
		y = eF
		goto d
	}
	xH = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[200])))
	ch = Fn7696(m, xI)
	a = m.M
	if ch == 0 {
		N = e
		O = 132
		P = 0
		Q = bk
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mj
	xJ = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[231])))
	if bl == mj {
		ms = ch
		mt = bk
		goto dA
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mk {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = mk + 1
dB:
	bm = m.Env.PyObject_Vectorcall(m, bk, b+52, int32(-2147483648), bl)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ml {
		goto bD
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mm
	if mm != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bD:
	mn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mn {
		goto bE
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = mo
	if mo != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bE:
	mp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mp {
		goto bF
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mq
	if mq != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bF:
	if bm != 0 {
		goto dC
	}
	mr = 0
	ms = mr
	mt = mr
dA:
	fa = e
	fb = 132
	fc = ms
	fd = mt
	goto a4
dC:
	xK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xL = m.G9
	xM = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[226])))
	if xK != xL {
		goto dD
	}
	xN = m.Env.PyDict_SetItem(m, e, mu, bm)
	a = m.M
	mv = xN
dE:
	mw = 0
	if mw <= mv {
		goto dF
	}
	c1 = e
	c2 = 132
	c3 = 0
	c4 = bm
	c5 = mw
	goto v
dD:
	xO = m.Env.PyObject_SetItem(m, e, mu, bm)
	a = m.M
	mv = xO
	goto dE
dF:
	mx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < mx {
		goto bG
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = my
	if my != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bG:
	xP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xQ = m.G9
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[232])))
	mB = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[228])))
	if xP != xQ {
		goto dG
	}
	xR = m.Env.PyDict_SetItem(m, e, mB, mA)
	a = m.M
	mC = xR
dH:
	eG = 0
	if eG <= mC {
		goto dI
	}
	w = e
	x = 133
	y = eG
	goto d
dG:
	xS = m.Env.PyObject_SetItem(m, e, mB, mA)
	a = m.M
	mC = xS
	goto dH
dI:
	dG = 134
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[122])))
	ci = Fn7696(m, xU)
	a = m.M
	if ci == 0 {
		w = e
		x = dG
		y = eG
		goto d
	}
	xV = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xV
	xW = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xW
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dH
	xX = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[233])))
	if bn == dH {
		a5 = e
		a6 = dG
		a7 = ci
		a8 = dH
		goto p
	}
	mD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mD {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = mD + 1
dJ:
	bo = m.Env.PyObject_Vectorcall(m, ci, b+52, int32(-2147483648), bn)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mE {
		goto bH
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = mF
	if mF != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bH:
	mG = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mG {
		goto bI
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = mH
	if mH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bI:
	if bo == 0 {
		a5 = e
		a6 = dG
		a7 = 0
		a8 = dH
		goto p
	}
	xY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xZ = m.G9
	x0 = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[229])))
	if xY != xZ {
		goto dK
	}
	x1 = m.Env.PyDict_SetItem(m, e, mI, bo)
	a = m.M
	mJ = x1
dL:
	mK = 0
	if mK <= mJ {
		goto dM
	}
	c1 = e
	c2 = dG
	c3 = 0
	c4 = bo
	c5 = mK
	goto v
dK:
	x2 = m.Env.PyObject_SetItem(m, e, mI, bo)
	a = m.M
	mJ = x2
	goto dL
dM:
	mL = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mL {
		goto bJ
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = mM
	if mM != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bJ:
	mN = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[85])))
	x4 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[213])))
	eH = 0
	x5 = m.G8
	aC = Fn7701(m, x5, x4, x3, e, eH)
	a = m.M
	if aC == 0 {
		eI = 0
		pp = eH
		pq = eI
		pr = eI
		ps = eI
		goto bj
	}
	x6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	eJ = 124
	x7 = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[121])))
	cj = Fn7696(m, x8)
	a = m.M
	if cj == 0 {
		a5 = e
		a6 = eJ
		a7 = eH
		a8 = aC
		goto p
	}
	x9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x9
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	ya = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[212])))
	if bp == eK {
		mT = cj
		goto dN
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mO {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = mO + 1
dO:
	cG = m.Env.PyObject_Vectorcall(m, cj, b+52, int32(-2147483648), bp)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mP {
		goto bK
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mQ
	if mQ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bK:
	mR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mR {
		goto bL
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = mS
	if mS != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bL:
	if cG != 0 {
		goto dP
	}
	mT = 0
dN:
	mU = 0
	aQ = e
	br = eJ
	bs = mU
	bt = mU
	bu = aC
	bv = mT
	bw = eK
	goto r
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eL
	ck = Fn7697(m, cG, b+52, -2147483647, eL)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mV {
		goto bM
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mW
	if mW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bM:
	if ck == 0 {
		a5 = e
		a6 = eJ
		a7 = eL
		a8 = aC
		goto p
	}
	mX = 0
	mY = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[82])))
	yc = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[213])))
	yd = m.Env.PyDict_SetItem(m, yb, yc, ck)
	a = m.M
	if !(mX <= yd) {
		mZ = 0
		aQ = e
		br = 125
		bs = ck
		bt = mZ
		bu = aC
		bv = mX
		bw = mZ
		goto r
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < m0 {
		goto bN
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = m1
	if m1 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bN:
	m2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < m2 {
		goto bO
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = m3
	if m3 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bO:
	m4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < m4 {
		goto bP
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = m5
	if m5 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bP:
	ye = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[139])))
	aV = Fn7696(m, yf)
	a = m.M
	if aV == 0 {
		c = A
		d = 137
		goto a
	}
	yg = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[234])))
	yh = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(yh)+72))
	if m7 == 0 {
		goto dQ
	}
	yi = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, aV, m6)
	a = m.M
	cl = yi
dR:
	if cl != 0 {
		goto dS
	}
	dR = 137
	dS = aV
	dT = 0
	goto ac
dQ:
	yj = m.Env.PyObject_GetAttr(m, aV, m6)
	a = m.M
	cl = yj
	goto dR
dS:
	m8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < m8 {
		goto bQ
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = m9
	if m9 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bQ:
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = na
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yl
	cm = Fn7697(m, cl, b+52, -2147483647, na)
	a = m.M
	nb = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nb {
		goto bR
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = nc
	if nc != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bR:
	if cm == 0 {
		c = A
		d = 137
		goto a
	}
	nd = 0
	ne = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[82])))
	yn = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[236])))
	yo = m.Env.PyDict_SetItem(m, ym, yn, cm)
	a = m.M
	if !(nd <= yo) {
		w = cm
		x = 137
		y = nd
		goto d
	}
	nf = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < nf {
		goto bS
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ng
	if ng != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bS:
	nh = 138
	yp = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[119])))
	cH = Fn7696(m, yq)
	a = m.M
	if cH == 0 {
		c = A
		d = nh
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cn = Fn7697(m, cH, b+52, -2147483648, 0)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ni {
		goto bT
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = nj
	if nj != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bT:
	if cn == 0 {
		c = A
		d = nh
		goto a
	}
	nk = 0
	nl = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[82])))
	ys = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[237])))
	yt = m.Env.PyDict_SetItem(m, yr, ys, cn)
	a = m.M
	if !(nk <= yt) {
		w = cn
		x = 138
		y = nk
		goto d
	}
	nm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nm {
		goto bU
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nn
	if nn != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bU:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		c = A
		d = 141
		goto a
	}
	no = 0
	eM = 141
	np = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[137])))
	yv = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[238])))
	yw = m.Env.PyDict_SetItem(m, ag, yu, yv)
	a = m.M
	if yw < no {
		w = ag
		x = eM
		y = no
		goto d
	}
	eN = 0
	nq = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[239])))
	yy = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[240])))
	yz = m.Env.PyDict_SetItem(m, ag, yx, yy)
	a = m.M
	if yz < eN {
		cr = ag
		cs = eM
		ct = eN
		goto t
	}
	cI = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[241])))
	yB = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[179])))
	yC = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[82])))
	yD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[242])))
	aF = Fn7702(m, cI+828944, yA, yB, yC, yD)
	a = m.M
	if aF == 0 {
		cr = ag
		cs = eM
		ct = eN
		goto t
	}
	yE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	yF = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(aF)+64)) = eO
	nr = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < nr {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = nr + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = ag
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cJ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ + 1
	if cJ == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
F:
	ns = 0
	nt = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[82])))
	yH = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[241])))
	yI = m.Env.PyDict_SetItem(m, yG, yH, aF)
	a = m.M
	if !(ns <= yI) {
		aa = 141
		ab = 0
		ac = aF
		ad = ns
		goto i
	}
	nu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < nu {
		goto bV
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = nv
	if nv != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bV:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		c = A
		d = 146
		goto a
	}
	nw = 0
	eP = 146
	nx = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[137])))
	yK = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[238])))
	yL = m.Env.PyDict_SetItem(m, ah, yJ, yK)
	a = m.M
	if yL < nw {
		a2 = eP
		a3 = ah
		a4 = nw
		goto q
	}
	eQ = 0
	ny = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[239])))
	yN = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[227])))
	yO = m.Env.PyDict_SetItem(m, ah, yM, yN)
	a = m.M
	if yO < eQ {
		a2 = eP
		a3 = ah
		a4 = eQ
		goto q
	}
	cK = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[244])))
	yQ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[179])))
	yR = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[82])))
	yS = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[245])))
	aG = Fn7702(m, cK+828960, yP, yQ, yR, yS)
	a = m.M
	if aG == 0 {
		a2 = eP
		a3 = ah
		a4 = eQ
		goto q
	}
	yT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	yU = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(aG)+64)) = eR
	nz = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < nz {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = nz + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = ah
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cL + 1
	if cL == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	nA = 0
	nB = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[82])))
	yW = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[244])))
	yX = m.Env.PyDict_SetItem(m, yV, yW, aG)
	a = m.M
	if nA <= yX {
		goto dV
	}
	w = aG
	x = 146
	y = nA
	goto d
q:
	aa = a2
	ab = 0
	ac = a3
	ad = a4
	goto i
dV:
	nC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nC {
		goto bW
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nD
	if nD != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bW:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		c = A
		d = 158
		goto a
	}
	nE = 0
	eS = 158
	nF = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[246])))
	yZ = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[247])))
	y0 = m.Env.PyDict_SetItem(m, ai, yY, yZ)
	a = m.M
	if y0 < nE {
		w = ai
		x = eS
		y = nE
		goto d
	}
	eT = 0
	nG = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[239])))
	y2 = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[248])))
	y3 = m.Env.PyDict_SetItem(m, ai, y1, y2)
	a = m.M
	if y3 < eT {
		cr = ai
		cs = eS
		ct = eT
		goto t
	}
	cM = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[249])))
	y5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[179])))
	y6 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[82])))
	y7 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[250])))
	aW = Fn7702(m, cM+828976, y4, y5, y6, y7)
	a = m.M
	if aW == 0 {
		cr = ai
		cs = eS
		ct = eT
		goto t
	}
	y8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = ai
	cN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cN {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN + 1
	if cN == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	nH = 0
	nI = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[82])))
	za = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[249])))
	zb = m.Env.PyDict_SetItem(m, y9, za, aW)
	a = m.M
	if !(nH <= zb) {
		aa = 158
		ab = 0
		ac = aW
		ad = nH
		goto i
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nJ {
		goto bX
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nK
	if nK != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bX:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		c = A
		d = 184
		goto a
	}
	nL = 0
	eU = 184
	nM = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[246])))
	zd = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[251])))
	ze = m.Env.PyDict_SetItem(m, aj, zc, zd)
	a = m.M
	if ze < nL {
		a2 = eU
		a3 = aj
		a4 = nL
		goto q
	}
	eV = 0
	nN = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[239])))
	zg = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[217])))
	zh = m.Env.PyDict_SetItem(m, aj, zf, zg)
	a = m.M
	if zh < eV {
		a2 = eU
		a3 = aj
		a4 = eV
		goto q
	}
	cO = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[252])))
	zj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[179])))
	zk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[82])))
	zl = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[253])))
	aX = Fn7702(m, cO+828992, zi, zj, zk, zl)
	a = m.M
	if aX == 0 {
		a2 = eU
		a3 = aj
		a4 = eV
		goto q
	}
	zm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = aj
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cP + 1
	if cP == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cP
	if cP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
I:
	nO = 0
	nP = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[82])))
	zo = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[252])))
	zp = m.Env.PyDict_SetItem(m, zn, zo, aX)
	a = m.M
	if !(nO <= zp) {
		w = aX
		x = 184
		y = nO
		goto d
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nQ {
		goto bY
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nR
	if nR != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bY:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		c = A
		d = 193
		goto a
	}
	nS = 0
	eW = 193
	nT = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[246])))
	zr = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[251])))
	zs = m.Env.PyDict_SetItem(m, ak, zq, zr)
	a = m.M
	if zs < nS {
		w = ak
		x = eW
		y = nS
		goto d
	}
	eX = 0
	nU = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[239])))
	zu = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[254])))
	zv = m.Env.PyDict_SetItem(m, ak, zt, zu)
	a = m.M
	if zv < eX {
		cr = ak
		cs = eW
		ct = eX
		goto t
	}
	cQ = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[255])))
	zx = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[179])))
	zy = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[82])))
	zz = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[256])))
	aY = Fn7702(m, cQ+829008, zw, zx, zy, zz)
	a = m.M
	if aY == 0 {
		cr = ak
		cs = eW
		ct = eX
		goto t
	}
	zA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = ak
	cR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cR {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR + 1
	if cR == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	if cR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	nV = 0
	nW = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[82])))
	zC = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[255])))
	zD = m.Env.PyDict_SetItem(m, zB, zC, aY)
	a = m.M
	if !(nV <= zD) {
		aa = 193
		ab = 0
		ac = aY
		ad = nV
		goto i
	}
	nX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nX {
		goto bZ
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nY
	if nY != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bZ:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		c = A
		d = 197
		goto a
	}
	eY = 0
	nZ = 197
	zE = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[257])))
	zG = m.G5
	zH = m.Env.PyDict_SetItem(m, S, zF, zG)
	a = m.M
	if zH < eY {
		a2 = nZ
		a3 = S
		a4 = eY
		goto q
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		a2 = nZ
		a3 = S
		a4 = eY
		goto q
	}
	n0 = 0
	dI = 197
	n1 = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[258])))
	zJ = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[217])))
	zK = m.Env.PyDict_SetItem(m, T, zI, zJ)
	a = m.M
	if zK < n0 {
		a5 = T
		a6 = dI
		a7 = n0
		a8 = S
		goto p
	}
	n2 = 0
	n3 = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[257])))
	zM = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[259])))
	zN = m.Env.PyDict_SetItem(m, T, zL, zM)
	a = m.M
	if zN < n2 {
		a5 = T
		a6 = dI
		a7 = n2
		a8 = S
		goto p
	}
	eZ = 0
	n4 = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[239])))
	zP = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[260])))
	zQ = m.Env.PyDict_SetItem(m, T, zO, zP)
	a = m.M
	if zQ < eZ {
		a5 = T
		a6 = dI
		a7 = eZ
		a8 = S
		goto p
	}
	cS = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[261])))
	zS = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[179])))
	zT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[82])))
	zU = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[262])))
	aH = Fn7702(m, cS+829024, zR, zS, zT, zU)
	a = m.M
	if aH == 0 {
		a5 = T
		a6 = dI
		a7 = eZ
		a8 = S
		goto p
	}
	zV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+68)) = S
	n5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < n5 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = n5 + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = T
	n6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < n6 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = n6 + 1
dX:
	n7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < n7 {
		goto b0
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = n8
	if n8 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
b0:
	n9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < n9 {
		goto b1
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = oa
	if oa != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b1:
	ob = 0
	oc = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[82])))
	zX = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[261])))
	zY = m.Env.PyDict_SetItem(m, zW, zX, aH)
	a = m.M
	if !(ob <= zY) {
		aN = 197
		aO = ob
		aP = aH
		goto m
	}
	od = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < od {
		goto b2
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = oe
	if oe != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b2:
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[118])))
	al = Fn7696(m, z0)
	a = m.M
	if al == 0 {
		c = A
		d = 208
		goto a
	}
	co = 208
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		of = 0
		aa = co
		ab = of
		ac = al
		ad = of
		goto i
	}
	og = 0
	oh = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[263])))
	z2 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[213])))
	z3 = m.Env.PyDict_SetItem(m, R, z1, z2)
	a = m.M
	if z3 < og {
		aa = co
		ab = R
		ac = al
		ad = og
		goto i
	}
	oi = 0
	oj = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[258])))
	z5 = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[217])))
	z6 = m.Env.PyDict_SetItem(m, R, z4, z5)
	a = m.M
	if z6 < oi {
		aa = co
		ab = R
		ac = al
		ad = oi
		goto i
	}
	ok = 0
	ol = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[257])))
	z8 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[259])))
	z9 = m.Env.PyDict_SetItem(m, R, z7, z8)
	a = m.M
	if z9 < ok {
		aa = co
		ab = R
		ac = al
		ad = ok
		goto i
	}
	e0 = 0
	om = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[239])))
	Ab = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[264])))
	Ac = m.Env.PyDict_SetItem(m, R, Aa, Ab)
	a = m.M
	if Ac < e0 {
		aa = co
		ab = R
		ac = al
		ad = e0
		goto i
	}
	cT = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[265])))
	Ae = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[179])))
	Af = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[82])))
	Ag = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[266])))
	bq = Fn7702(m, cT+829040, Ad, Ae, Af, Ag)
	a = m.M
	if bq == 0 {
		aa = co
		ab = R
		ac = al
		ad = e0
		goto i
	}
	Ah = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = R
	cU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cU {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cU + 1
	if cU == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cU
	if cU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	on = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = on
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	cp = Fn7697(m, al, b+52, -2147483647, on)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < oo {
		goto b3
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = op
	if op != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
b3:
	oq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oq {
		goto b4
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = or
	if or != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b4:
	if cp == 0 {
		c = A
		d = 208
		goto a
	}
	os = 0
	ot = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[82])))
	Aj = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[265])))
	Ak = m.Env.PyDict_SetItem(m, Ai, Aj, cp)
	a = m.M
	if !(os <= Ak) {
		aN = 208
		aO = os
		aP = cp
		goto m
	}
	ou = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ou {
		goto b5
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ov
	if ov != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
b5:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		c = A
		d = 247
		goto a
	}
	ow = 0
	dJ = 247
	ox = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[257])))
	Am = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[267])))
	An = m.Env.PyDict_SetItem(m, Z, Al, Am)
	a = m.M
	if An < ow {
		F = dJ
		G = Z
		H = ow
		goto g
	}
	oy = 0
	oz = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[268])))
	Ap = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[269])))
	Aq = m.Env.PyDict_SetItem(m, Z, Ao, Ap)
	a = m.M
	if Aq < oy {
		F = dJ
		G = Z
		H = oy
		goto g
	}
	e1 = 0
	oA = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[239])))
	As = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[131])))
	At = m.Env.PyDict_SetItem(m, Z, Ar, As)
	a = m.M
	if At < e1 {
		F = dJ
		G = Z
		H = e1
		goto g
	}
	cV = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[270])))
	Av = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[179])))
	Aw = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[82])))
	Ax = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[271])))
	aZ = Fn7702(m, cV+829056, Au, Av, Aw, Ax)
	a = m.M
	if aZ == 0 {
		F = dJ
		G = Z
		H = e1
		goto g
	}
	Ay = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = Z
	cW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cW {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW + 1
	if cW == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW
	if cW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	oB = 0
	oC = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[82])))
	AA = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[270])))
	AB = m.Env.PyDict_SetItem(m, Az, AA, aZ)
	a = m.M
	if !(oB <= AB) {
		aa = 247
		ab = 0
		ac = aZ
		ad = oB
		goto i
	}
	oD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < oD {
		goto b6
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = oE
	if oE != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
b6:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		c = A
		d = 254
		goto a
	}
	oF = 0
	AC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[272])))
	AE = m.G14
	AF = m.Env.PyDict_SetItem(m, U, AD, AE)
	a = m.M
	if AF < oF {
		goto b7
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		goto b7
	}
	oG = 0
	cX = 254
	oH = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[273])))
	AH = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[274])))
	AI = m.Env.PyDict_SetItem(m, E, AG, AH)
	a = m.M
	if AI < oG {
		aJ = cX
		aK = E
		aL = oG
		aM = U
		goto n
	}
	oI = 0
	oJ = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[275])))
	AK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[223])))
	AL = m.Env.PyDict_SetItem(m, E, AJ, AK)
	a = m.M
	if AL < oI {
		aJ = cX
		aK = E
		aL = oI
		aM = U
		goto n
	}
	oK = 0
	oL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[272])))
	AN = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[254])))
	AO = m.Env.PyDict_SetItem(m, E, AM, AN)
	a = m.M
	if AO < oK {
		aJ = cX
		aK = E
		aL = oK
		aM = U
		goto n
	}
	e2 = 0
	oM = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[239])))
	AQ = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[248])))
	AR = m.Env.PyDict_SetItem(m, E, AP, AQ)
	a = m.M
	if AR < e2 {
		aJ = cX
		aK = E
		aL = e2
		aM = U
		goto n
	}
	cY = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[276])))
	AT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[179])))
	AU = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[82])))
	AV = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[277])))
	aI = Fn7702(m, cY+829072, AS, AT, AU, AV)
	a = m.M
	if aI == 0 {
		aJ = cX
		aK = E
		aL = e2
		aM = U
		goto n
	}
	AW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+68)) = U
	oN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oN {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = oN + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = E
	oO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < oO {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = oO + 1
dZ:
	oP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oP {
		goto b8
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oQ
	if oQ != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b8:
	oR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < oR {
		goto b9
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = oS
	if oS != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
b9:
	oT = 0
	oU = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[82])))
	AY = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[276])))
	AZ = m.Env.PyDict_SetItem(m, AX, AY, aI)
	a = m.M
	if oT <= AZ {
		goto d0
	}
	an = 254
	ao = 0
	ap = aI
	aq = oT
	goto l
b7:
	e7 = 0
	c8 = 254
	c9 = e7
	da = e7
	db = U
	dc = oF
	dd = e7
	goto C
d0:
	oV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < oV {
		goto ca
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = oW
	if oW != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ca:
	oX = 0
	v = m.Env.PySet_New(m, oX)
	a = m.M
	if v == 0 {
		c = A
		d = 276
		goto a
	}
	dK = 276
	A0 = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[278])))
	A2 = m.Env.PySet_Add(m, v, A1)
	a = m.M
	if !(0 <= A2) {
		an = dK
		ao = 0
		ap = v
		aq = oX
		goto l
	}
	oY = 0
	A3 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[279])))
	A5 = m.Env.PySet_Add(m, v, A4)
	a = m.M
	if !(oY <= A5) {
		an = dK
		ao = 0
		ap = v
		aq = oY
		goto l
	}
	oZ = 0
	A6 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[280])))
	A8 = m.Env.PySet_Add(m, v, A7)
	a = m.M
	if !(oZ <= A8) {
		an = dK
		ao = 0
		ap = v
		aq = oZ
		goto l
	}
	e3 = 0
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[281])))
	Bb = m.Env.PySet_Add(m, v, Ba)
	a = m.M
	if !(e3 <= Bb) {
		an = dK
		ao = 0
		ap = v
		aq = e3
		goto l
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Bd = m.G45
	if Bc != Bd {
		goto d1
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if o0 <= 1073741823 {
		goto d2
	}
	a0 = v
M:
	o4 = 0
	o5 = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[82])))
	Bg = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[282])))
	Bh = m.Env.PyDict_SetItem(m, Bf, Bg, a0)
	a = m.M
	if o4 <= Bh {
		goto d3
	}
	aN = 274
	aO = o4
	aP = a0
	goto m
cb:
	if 1073741823 < e4 {
		a0 = dL
		goto M
	}
	o3 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = o3
	if o3 != 0 {
		a0 = dL
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	a0 = dL
	goto M
d1:
	o2 = m.Env.PyFrozenSet_New(m, v)
	a = m.M
	if o2 != 0 {
		goto d4
	}
	an = 274
	ao = 0
	ap = v
	aq = e3
	goto l
d2:
	o1 = o0 + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = o1
	e4 = o1
	dL = v
	goto cb
d4:
	Be = *(*int32)(unsafe.Add(a, uint32(v)))
	e4 = Be
	dL = o2
	goto cb
d3:
	o6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < o6 {
		goto cc
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = o7
	if o7 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cc:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		c = A
		d = 284
		goto a
	}
	o8 = 0
	e5 = 284
	o9 = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[283])))
	Bj = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[131])))
	Bk = m.Env.PyDict_SetItem(m, am, Bi, Bj)
	a = m.M
	if Bk < o8 {
		F = e5
		G = am
		H = o8
		goto g
	}
	e6 = 0
	pa = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[239])))
	Bm = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[254])))
	Bn = m.Env.PyDict_SetItem(m, am, Bl, Bm)
	a = m.M
	if Bn < e6 {
		F = e5
		G = am
		H = e6
		goto g
	}
	cZ = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[284])))
	Bp = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[179])))
	Bq = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[82])))
	Br = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[285])))
	a1 = Fn7702(m, cZ+829088, Bo, Bp, Bq, Br)
	a = m.M
	if a1 == 0 {
		F = e5
		G = am
		H = e6
		goto g
	}
	Bs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+76)) = am
	c0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c0 + 1
	if c0 == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	pb = 0
	pc = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[82])))
	Bu = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[284])))
	Bv = m.Env.PyDict_SetItem(m, Bt, Bu, a1)
	a = m.M
	if !(pb <= Bv) {
		an = 284
		ao = 0
		ap = a1
		aq = pb
		goto l
	}
	pd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pd {
		goto cd
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = pe
	if pe != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cd:
	cq = m.Env.PyDict_New(m)
	a = m.M
	if cq == 0 {
		goto h
	}
	pf = 0
	pg = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[82])))
	Bx = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[286])))
	By = m.Env.PyDict_SetItem(m, Bw, Bx, cq)
	a = m.M
	if !(pf <= By) {
		an = 1
		ao = 0
		ap = cq
		aq = pf
		goto l
	}
	ph = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ph {
		goto o
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = pi
	if pi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	goto o
ci:
	BG = m.Env.PyErr_Occurred(m)
	a = m.M
	if BG != 0 {
		goto o
	}
	BH = m.G1
	BI = m.G3
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	m.Env.PyErr_SetString(m, BJ, BH+55734)
	a = m.M
	goto o
ck:
	qe = 0
	goto cl
}
