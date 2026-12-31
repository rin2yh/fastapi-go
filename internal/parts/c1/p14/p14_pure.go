//go:build !arm64 && !amd64

package p14

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p13"
	"unsafe"
)

func Fn1111(m *base.Module, l0 int32) int32 {
	a := m.M
	var c6, st, b, gG, gH, gI, su, em, sv, bV, gJ, gK, sw, sx, sy, gL int32
	var en, at, sz, sA, c7, c8, gM, gN, gO, gP, bW, gQ, bh, gR, gS, c int32
	var gT, gU, gV, gW, gX, eo, bX, sB, sC, sD, sE, gY, gZ, g0, bY, bi int32
	var c9, g1, sF, ep, sG, bZ, g2, g3, sH, sI, sJ, g4, eq, b0, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, sK, er, sL, b1, he, hf, sM, sN, sO int32
	var hg, es, au, sP, sQ, da, db, hh, hi, hj, hk, b2, bj, hl, hm, u int32
	var hn, ho, dc, hp, hq, hr, av, hs, sR, sS, ht, hu, dd, hv, sT, hw int32
	var de, hx, hy, b3, sU, sV, sW, sX, et, hz, hA, sY, sZ, s0, b4, hB int32
	var b5, hC, b6, b7, hD, H, hE, hF, eu, s1, ev, bk, b8, hG, hH, hI int32
	var ew, s2, hJ, hK, s3, s4, s5, hL, s6, s7, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, hU, O, b9, y, hV, hW, hX, s8, s9, hY, df, hZ, ta, h0 int32
	var tb, tc, td, ex, dg, h1, h2, i, d, te, tf, tg, th, h3, h4, h5 int32
	var dh, q, h6, h7, ti, h8, tj, tk, tl, tm, ca, ey, h9, ia, tn, ib int32
	var to, tp, tq, tr, ts, ic, tt, id, tu, cb, ie, tv, ig, cc, ih, ii int32
	var ij, ik, il, tw, ez, tx, cd, im, in, ty, tz, tA, io, eA, ip, tB int32
	var eB, tC, ce, iq, ir, tD, tE, tF, is, eC, aR, tG, it, tH, iu, tI int32
	var tJ, iv, eD, tK, tL, tM, tN, iw, eE, eF, ad, ix, iy, iz, tO, tP int32
	var iA, di, iB, tQ, iC, tR, tS, tT, iD, dj, iE, iF, iG, iH, eG, iI int32
	var iJ, iK, tU, tV, tW, tX, tY, tZ, t0, l, iL, iM, t1, t2, t3, t4 int32
	var iN, iO, iP, dk, r, iQ, t5, iR, eH, t6, t7, t8, t9, cf, eI, iS int32
	var iT, ua, iU, ub, uc, ud, ue, uf, iV, ug, iW, uh, cg, iX, ui, iY int32
	var bl, iZ, i0, i1, i2, uj, eJ, uk, ch, i3, i4, ul, um, un, i5, eK int32
	var aS, aw, uo, eL, aT, up, i6, eM, i7, eN, i8, uq, aU, P, Q, i9 int32
	var ja, ur, eO, us, ci, jb, jc, ut, uu, uv, jd, eP, je, ax, uw, ux int32
	var dl, dm, jf, jg, jh, ji, cj, jj, bm, jk, v, jl, jm, dn, jn, jo int32
	var jp, uy, uz, jq, jr, do, js, uA, jt, eQ, ju, jv, ck, uB, uC, uD int32
	var uE, eR, jw, jx, uF, uG, uH, cl, jy, eS, jz, cm, jA, I, jB, jC int32
	var eT, uI, eU, ae, jD, jE, jF, jG, uJ, jH, jI, uK, uL, uM, uN, uO int32
	var jJ, jK, jL, jM, jN, jO, jP, jQ, cn, co, jR, jS, jT, uP, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, G, dp, j3, j4, j5, j6, j7, dq, j8 int32
	var j9, ka, dr, kb, kc, ds, kd, ke, ay, eV, kf, bn, kg, bo, kh, af int32
	var n, ki, uQ, eW, uR, cp, kj, kk, uS, uT, uU, kl, eX, aV, uV, km int32
	var uW, kn, uX, uY, o, ko, kp, uZ, u0, u1, u2, kq, u3, kr, eY, ks int32
	var eZ, e0, kt, ku, e1, kv, u4, cq, kw, e2, e3, kx, u5, ky, e4, bp int32
	var u6, u7, u8, dt, e5, kz, e6, kA, u9, kB, e7, kC, va, kD, cr, e8 int32
	var vb, du, kE, kF, kG, vc, vd, dv, kH, kI, kJ, kK, kL, kM, dw, kN int32
	var aW, ve, e9, aX, vf, kO, fa, kP, fb, kQ, vg, fc, bq, br, kR, kS int32
	var vh, fd, vi, cs, kT, kU, vj, vk, vl, kV, ag, vm, vn, dx, fe, kW int32
	var kX, kY, kZ, ct, k0, k1, k2, vo, dy, k3, k4, k5, k6, z, k7, vp int32
	var vq, k8, k9, ff, la, vr, lb, fg, lc, ld, cu, vs, vt, vu, vv, le int32
	var lf, lg, vw, vx, vy, dz, lh, fh, li, fi, lj, lk, ll, J, lm, ln int32
	var lo, fj, vz, fk, bs, lp, lq, lr, ls, fl, vA, vB, vC, lt, lu, C int32
	var aY, lv, lw, lx, vD, ly, vE, lz, vF, vG, aZ, lA, vH, vI, az, vJ int32
	var lB, vK, lC, vL, vM, R, lD, lE, vN, vO, dA, fm, lF, lG, lH, lI int32
	var fn, cv, lJ, lK, vP, vQ, bt, lL, lM, fo, vR, lN, lO, lP, lQ, vS int32
	var vT, lR, dB, lS, vU, lT, vV, vW, vX, fp, dC, lU, lV, lW, lX, vY int32
	var fq, vZ, cw, lY, lZ, v0, v1, v2, l1, fr, l2, l3, v3, v4, v5, aA int32
	var v6, v7, dD, dE, l4, l5, l6, l7, cx, bu, l8, l9, w, ma, mb, dF int32
	var mc, md, me, aB, mf, v8, v9, mg, mh, dG, mi, wa, mj, fs, mk, ml int32
	var cy, wb, wc, wd, we, ft, mm, mn, wf, wg, wh, cz, mo, fu, mp, fv int32
	var mq, mr, K, ms, mt, fw, wi, fx, bv, mu, mv, mw, mx, my, wj, mz int32
	var mA, wk, wl, wm, mB, wn, wo, mC, mD, dH, mE, mF, wp, mG, mH, dI int32
	var wq, wr, ws, k, D, wt, wu, mI, dJ, mJ, wv, mK, ww, wx, wy, fy int32
	var dK, mL, mM, wz, wA, wB, wC, mN, mO, mP, cA, s, mQ, wD, mR, wE int32
	var wF, wG, wH, cB, fz, mS, mT, wI, mU, wJ, wK, wL, wM, wN, mV, wO int32
	var mW, wP, cC, mX, mY, wQ, mZ, dL, m0, m1, m2, m3, m4, wR, wS, wT int32
	var wU, wV, m5, wW, wX, fA, m6, m7, wY, m8, wZ, m9, w0, w1, S, cD int32
	var na, nb, w2, fB, w3, cE, nc, nd, w4, w5, w6, ne, fC, a0, w7, nf int32
	var w8, ng, w9, xa, T, nh, ni, nj, xb, xc, bw, bx, nk, nl, fD, fE int32
	var nm, nn, dM, aC, a1, dN, xd, xe, U, no, np, nq, nr, ns, nt, xf int32
	var xg, nu, dO, nv, xh, nw, xi, xj, xk, fF, dP, nx, ny, fG, nz, nA int32
	var nB, nC, j, nD, xl, fH, xm, cF, nE, nF, xn, xo, xp, nG, fI, a2 int32
	var xq, nH, xr, nI, xs, xt, nJ, fJ, xu, xv, xw, xx, nK, fK, fL, ah int32
	var nL, nM, nN, xy, xz, nO, dQ, nP, xA, nQ, xB, xC, xD, nR, dR, nS int32
	var nT, nU, nV, xE, xF, xG, xH, nW, nX, nY, cG, by, dS, nZ, xI, fM int32
	var xJ, cH, n0, n1, xK, xL, xM, n2, fN, cI, n3, n4, n5, n6, n7, n8 int32
	var fO, xN, xO, ai, aj, xP, xQ, bz, cJ, n9, oa, fP, fQ, ob, oc, a3 int32
	var cK, dT, dU, x, od, oe, cL, of, xR, xS, og, oh, dV, oi, xT, oj int32
	var fR, ok, ol, cM, xU, xV, xW, xX, fS, om, on, xY, xZ, x0, cN, oo int32
	var fT, op, cO, oq, L, or, os, fU, x1, fV, bA, ot, ou, ov, ow, fW int32
	var x2, ox, oy, x3, x4, x5, oz, x6, x7, oA, oB, oC, oD, oE, oF, oG int32
	var oH, cP, a4, oI, oJ, oK, oL, oM, oN, x8, a5, dW, dX, oO, oP, x9 int32
	var fX, fY, fZ, oQ, V, W, oR, oS, oT, oU, oV, X, Y, oW, oX, oY int32
	var oZ, o0, f0, f1, f2, o1, o2, o3, o4, o5, aD, aE, aF, aG, aH, dY int32
	var o6, o7, o8, o9, pa, aI, aJ, bB, ak, dZ, pb, pc, pd, pe, pf, d0 int32
	var pg, ph, aK, f3, pi, bC, pj, bD, pk, al, p, pl, ya, f4, yb, cQ int32
	var pm, pn, yc, yd, ye, po, am, yf, pp, yg, pq, yh, yi, t, pr, ps int32
	var pt, yj, yk, yl, ym, pu, yn, pv, f5, pw, f6, f7, px, py, f8, pz int32
	var yo, cR, pA, f9, ga, pB, yp, pC, gb, bE, yq, yr, ys, d1, gc, pD int32
	var gd, pE, yt, pF, ge, pG, yu, pH, cS, gf, yv, d2, pI, pJ, yw, yx int32
	var d3, pK, pL, pM, pN, pO, pP, aL, d4, yy, gg, yz, cT, pQ, pR, yA int32
	var yB, yC, pS, an, yD, pT, yE, pU, yF, yG, N, pV, pW, yH, bF, pX int32
	var yI, yJ, gh, aM, pY, pZ, p0, p1, yK, yL, p2, yM, yN, yO, yP, yQ int32
	var yR, gi, gj, p3, p4, p5, p6, cU, bG, p7, p8, cV, p9, qa, qb, qc int32
	var qd, qe, cW, qf, qg, qh, bH, gk, gl, qi, qj, qk, a6, a7, a8, a9 int32
	var ql, d5, qm, qn, qo, qp, cX, qq, qr, qs, qt, qu, gm, bI, bJ, bK int32
	var bL, bM, bN, bO, qv, d6, qw, qx, qy, qz, qA, qB, ba, yS, qC, yT int32
	var qD, yU, yV, qE, gn, yW, yX, yY, yZ, qF, gp, gq, ao, qG, qH, gr int32
	var y0, y1, qI, d7, qJ, y2, qK, y3, y4, y5, d8, qL, qM, qN, qO, y6 int32
	var qP, y7, qQ, y8, y9, Z, bP, qR, qS, za, gs, zb, cY, qT, qU, zc int32
	var zd, ze, qV, gt, bb, zf, qW, zg, qX, zh, zi, aa, qY, qZ, q0, zj int32
	var zk, d9, ea, q1, q2, q3, q4, cZ, q5, bQ, q6, zl, zm, ab, q7, q8 int32
	var q9, ra, rb, rc, zn, zo, rd, eb, re, zp, rf, zq, zr, zs, gu, ec int32
	var rg, rh, gv, ri, rj, rk, rl, rm, rn, ro, zt, zu, zv, zw, zx, rp int32
	var zy, zz, aN, rq, rr, rs, bR, rt, ru, rv, E, F, gw, gx, gy, rw int32
	var gz, bc, zA, rx, zB, ry, zC, zD, ac, gA, rz, rA, zE, bd, rB, zF int32
	var zG, gB, aO, rC, rD, rE, zH, zI, rF, zJ, zK, zL, zM, zN, zO, ed int32
	var ee, rG, rH, rI, rJ, c0, bS, rK, rL, bT, rM, rN, rO, rP, rQ, rR int32
	var gC, gD, rS, rT, rU, e, f, g, h, gE, A, B, ef, rV, rW, rX int32
	var rY, rZ, r0, r1, be, bf, ap, bg, bU, aq, ar, as, eg, r2, r3, eh int32
	var r4, r5, ei, r6, r7, ej, r8, r9, ek, sa, sb, sc, sd, se, sf, el int32
	var sg, sh, si, sj, sk, sl, sm, gF, c1, c2, c3, c4, sn, so, c5, aP int32
	var aQ, sp, sq, sr, ss int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sX, s0, s5, tY, uE, uH, uM, vd, vv, vy, v5, we, wh, wm, wV, xX
	_, _, _, _, _, _ = x0, x5, yx, yP, zx, zM
	c6 = 0
	st = m.G0
	b = st - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c6
	gG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gG {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gG + 1
dh:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gH
	gI = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[0])))
	em = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[1])))
	sv = *(*int32)(unsafe.Add(a, uint32(em)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, su, em, sv)
	a = m.M
	if bV == gH {
		goto di
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gJ {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gJ + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bV
	at = bV
dk:
	sz = *(*int32)(unsafe.Add(a, uint32(at)+4))
	sA = m.G32
	if sz == sA {
		goto dl
	}
	bW = at
	gQ = b + 348
	bh = 0
	gR = -2147483648
dm:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bh
	c = Fn772(m, bW, gQ, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c
	if bh == gS {
		goto I
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gT {
		goto I
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gU
	if gU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
I:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gW {
		goto aX
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gX
	if gX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	if c != 0 {
		goto dn
	}
	eo = gV
aY:
	bX = 0
	rV = bX
	rW = eo
	rX = bX
	rY = 1750
	rZ = bX
	r0 = bX
	r1 = bX
do:
	be = l0
	bf = rV
	ap = rW
	bg = rX
	bU = rY
	aq = rZ
	ar = r0
	as = r1
j:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if eg == 0 {
		goto J
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < r2 {
		goto J
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = r3
	if r3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
J:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if eh == 0 {
		goto K
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < r4 {
		goto K
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = r5
	if r5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
K:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if ei == 0 {
		goto L
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < r6 {
		goto L
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = r7
	if r7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
L:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ej == 0 {
		goto M
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < r8 {
		goto M
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = r9
	if r9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
M:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ek == 0 {
		goto N
	}
	sa = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < sa {
		goto N
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = sb
	if sb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
N:
	if as == 0 {
		goto O
	}
	sc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < sc {
		goto O
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = sd
	if sd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	if ar == 0 {
		goto P
	}
	se = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < se {
		goto P
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = sf
	if sf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
P:
	el = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if el == 0 {
		goto Q
	}
	sg = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < sg {
		goto Q
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = sh
	if sh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
Q:
	if aq == 0 {
		goto R
	}
	si = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < si {
		goto R
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = sj
	if sj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	if ap == 0 {
		goto S
	}
	sk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sk {
		goto S
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sl
	if sl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	sm = m.G1
	Fn780(m, sm+44945, bU, sm+2244)
	a = m.M
	gF = 0
	if bf == gF {
		c5 = gF
		aP = be
		aQ = bg
		goto t
	}
	c1 = gF
	c2 = be
	c3 = bf
	c4 = bg
aZ:
	sn = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < sn {
		c5 = c1
		aP = c2
		aQ = c4
		goto t
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = so
	if so != 0 {
		c5 = c1
		aP = c2
		aQ = c4
		goto t
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	c5 = c1
	aP = c2
	aQ = c4
t:
	if aQ == 0 {
		goto T
	}
	sp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < sp {
		goto T
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = sq
	if sq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
T:
	if aP == 0 {
		goto U
	}
	sr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < sr {
		goto U
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ss
	if ss != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
U:
	m.G0 = b + 352
	return c5
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	sB = m.G26
	if l0 == sB {
		goto a0
	}
	sC = m.G14
	if l0 == sC {
		goto a0
	}
	sD = m.G5
	if l0 != sD {
		goto dp
	}
a0:
	sE = m.G26
	g0 = base.B2i32(l0 == sE)
dq:
	if g0 != 0 {
		goto dr
	}
	i = l0
	d = 0
g:
	te = m.G26
	if i == te {
		goto a1
	}
	tf = m.G14
	if i == tf {
		goto a1
	}
	tg = m.G5
	if i != tg {
		goto ds
	}
a1:
	th = m.G26
	h5 = base.B2i32(i == th)
dt:
	if h5 == 0 {
		goto du
	}
	dh = 0
	q = Fn948(m, i, dh, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = q
	h6 = 1754
	if q == dh {
		e = i
		f = dh
		g = d
		h = h6
		goto a
	}
	h7 = 0
	ti = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[2])))
	if q == h8 {
		cc = h7
		goto u
	}
	tj = m.G5
	if q != tj {
		goto dv
	}
	cc = 1
u:
	ih = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ih {
		goto a2
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ii
	if ii != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a2:
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ij
	if cc == ij {
		goto dw
	}
du:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ik
	il = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[0])))
	ez = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[3])))
	tx = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, tw, ez, tx)
	a = m.M
	if cd == ik {
		goto dx
	}
	im = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < im {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = im + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cd
	bc = cd
dz:
	zA = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[4])))
	zB = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ry = *(*int32)(unsafe.Add(a, uint32(zB)+72))
	if ry == 0 {
		goto dA
	}
	zC = m.T0[ry].(func(*base.Module, int32, int32) int32)(m, bc, rx)
	a = m.M
	ac = zC
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ac
	gA = 1755
	if ac != 0 {
		goto dC
	}
	e = i
	f = 0
	g = d
	h = gA
a:
	gE = 0
	be = e
	bf = c
	ap = f
	bg = g
	bU = h
	aq = gE
	ar = gE
	as = gE
	goto j
di:
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK == 0 {
		goto a3
	}
	sw = m.G20
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.Env.PyErr_GivenExceptionMatches(m, gK, sx)
	a = m.M
	if sy != 0 {
		goto dD
	}
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gL
	eo = gL
	goto aY
a3:
	en = Fn783(m, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = en
	if en != 0 {
		at = en
		goto dk
	}
	eo = 0
	goto aY
dD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
dl:
	c7 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gM {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gM + 1
dE:
	gN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gN {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gN + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = c8
	gO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gO {
		goto a4
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gP
	if gP != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a4:
	bW = c8
	gQ = b + 344
	bh = c7
	gR = 1
	goto dm
b:
	ef = 0
	rV = c
	rW = A
	rX = ef
	rY = B
	rZ = ef
	r0 = ef
	r1 = ef
	goto do
dp:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if gY <= gZ {
		g0 = gZ
		goto dq
	}
	A = gY
	B = 1751
	goto b
a5:
	e = O
	f = rU
	g = y
	h = 1753
	goto a
dr:
	bY = 0
	bi = Fn948(m, l0, bY, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bi
	c9 = 1751
	if bi == bY {
		A = bY
		B = c9
		goto b
	}
	g1 = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[0])))
	ep = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[5])))
	sG = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, sF, ep, sG)
	a = m.M
	if bZ == 0 {
		goto dG
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < g2 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = g2 + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bZ
	b0 = bZ
dI:
	g5 = 0
	g6 = m.Env.PySequence_Contains(m, b0, bi)
	a = m.M
	if g6 < g5 {
		A = g5
		B = c9
		goto b
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < g7 {
		goto a6
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = g8
	if g8 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a6:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ha {
		goto a7
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hb
	if hb != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	if g6 == 1 {
		goto dJ
	}
	i = l0
	d = g9
	goto g
dG:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto a8
	}
	sH = m.G20
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = m.Env.PyErr_GivenExceptionMatches(m, g3, sI)
	a = m.M
	if sJ != 0 {
		goto dK
	}
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = g4
	A = g4
	B = c9
	goto b
a8:
	eq = Fn783(m, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eq
	if eq == 0 {
		A = bY
		B = c9
		goto b
	}
	b0 = eq
	goto dI
dK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
dJ:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hc
	hd = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[0])))
	er = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[6])))
	sL = *(*int32)(unsafe.Add(a, uint32(er)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, sK, er, sL)
	a = m.M
	if b1 == hc {
		goto dL
	}
	he = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < he {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = he + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b1
	au = b1
dN:
	sP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	sQ = m.G32
	if sP == sQ {
		goto dO
	}
	b2 = au
	bj = 0
	hl = b + 348
	hm = -2147483647
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bj
	u = Fn772(m, b2, hl, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = u
	if bj == 0 {
		goto V
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hn {
		goto V
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ho
	if ho != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
V:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dc
	hp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hp {
		goto a9
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hq
	if hq != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
a9:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hr
	av = 1752
	if u == hr {
		A = dc
		B = av
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	sR = m.G13
	if hs == sR {
		goto dQ
	}
	sS = m.G11
	if hs != sS {
		goto dR
	}
	ht = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ht != 2 {
		b3 = ht
		goto ba
	}
	hu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hv {
		hw = hu
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = hv + 1
	sT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hw = sT
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hx {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = hx + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = de
	b6 = de
	b7 = dd
bb:
	hD = *(*int32)(unsafe.Add(a, uint32(u)))
	if hD <= 1073741823 {
		goto dU
	}
	O = b6
	b9 = b + 332
	y = b7
v:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b9))) = hV
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hW {
		goto bc
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hX
	if hX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s9 = m.G11
	if s8 != s9 {
		goto dV
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hY <= df {
		goto bd
	}
	if df <= hY>>1 {
		goto bd
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hZ {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hZ + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = df + 1
	ta = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ta+df<<2))) = y
	i = O
	d = y
	goto g
dL:
	hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if hf == 0 {
		goto be
	}
	sM = m.G20
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = m.Env.PyErr_GivenExceptionMatches(m, hf, sN)
	a = m.M
	if sO != 0 {
		goto dX
	}
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hg
	A = hg
	B = 1752
	goto b
be:
	es = Fn783(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = es
	if es != 0 {
		au = es
		goto dN
	}
	A = 0
	B = 1752
	goto b
dX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
dO:
	da = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = da
	db = *(*int32)(unsafe.Add(a, uint32(au)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hh {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hh + 1
dY:
	hi = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hi {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hi + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = db
	hj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hj {
		goto bf
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hk
	if hk != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bf:
	b2 = db
	bj = da
	hl = b + 344
	hm = 2
	goto dP
bg:
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
	O = hR
	b9 = hS
	y = hT
	goto v
dU:
	hP = hD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hP
	hQ = b + 332
	if hP != 0 {
		O = b6
		b9 = hQ
		y = b7
		goto v
	}
	hR = b6
	hS = hQ
	hT = b7
	hU = u
	goto bg
dR:
	H = m.Env.PyObject_GetIter(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = H
	if H == 0 {
		A = dc
		B = av
		goto b
	}
	hE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hE {
		goto bh
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hF
	if hF != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bh:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eu
	s1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(s1)+112))
	bk = m.T0[ev].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bk
	if bk == eu {
		hG = eu
		goto d0
	}
	b8 = m.T0[ev].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = b8
	if b8 != 0 {
		goto d1
	}
	hG = 1
d0:
	hH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hH {
		goto bi
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hI
	if hI != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bi:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ew
	s2 = Fn1035(m)
	a = m.M
	if s2 != 0 {
		A = ew
		B = av
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hG
	hJ = m.G1
	if bk != 0 {
		goto d2
	}
	hK = 29282
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hJ + hK
	s3 = m.G34
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = m.Env.PyErr_Format(m, s4, hJ+56102, b+304)
	a = m.M
	A = ew
	B = av
	goto b
d4:
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b4
	hB = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hB {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = hB + 1
d5:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = b5
	hC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hC {
		b6 = b5
		b7 = b4
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = hC + 1
	b6 = b5
	b7 = b4
	goto bb
ba:
	if b3 < 3 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 2
	sU = m.G1
	sV = m.G34
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = m.Env.PyErr_Format(m, sW, sU+107363, b+272)
	a = m.M
	A = dc
	B = av
	goto b
dQ:
	hy = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hy == 2 {
		goto d4
	}
	b3 = hy
	goto ba
d6:
	et = 0
	if b3 < et {
		A = et
		B = av
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b3
	hz = m.G1
	if b3 == 1 {
		goto d7
	}
	hA = 29282
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hz + hA
	sY = m.G34
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = m.Env.PyErr_Format(m, sZ, hz+56102, b+288)
	a = m.M
	A = et
	B = av
	goto b
d7:
	hA = 107899
	goto d8
d1:
	hL = 0
	s6 = m.T0[ev].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	s7 = Fn1038(m, s6, 2)
	a = m.M
	if s7 < hL {
		A = hL
		B = av
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(H)))
	if hM <= 1073741823 {
		goto d9
	}
	O = b8
	b9 = b + 328
	y = bk
	goto v
d2:
	hK = 107899
	goto d3
d9:
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hN
	hO = b + 328
	if hN == 0 {
		hR = b8
		hS = hO
		hT = bk
		hU = H
		goto bg
	}
	O = b8
	b9 = hO
	y = bk
	goto v
dV:
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	ex = 0
	dg = m.Env.PyObject_VectorcallMethod(m, td, b+344, int32(-2147483646), ex)
	a = m.M
	if dg == ex {
		rU = ex
		goto a5
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < h1 {
		i = O
		d = y
		goto g
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = h2
	if h2 != 0 {
		i = O
		d = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	i = O
	d = y
	goto g
bd:
	h0 = 0
	tb = m.Env.PyList_Append(m, c, y)
	a = m.M
	if h0 <= tb {
		i = O
		d = y
		goto g
	}
	rU = h0
	goto a5
ds:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if h3 <= h4 {
		h5 = h4
		goto dt
	}
	e = i
	f = h3
	g = d
	h = 1754
	goto a
dw:
	ip = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[0])))
	eB = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[8])))
	tC = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, tB, eB, tC)
	a = m.M
	if ce == 0 {
		goto ea
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iq {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = iq + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ce
	aR = ce
ec:
	tG = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[9])))
	tH = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(tH)+64))
	if iu == 0 {
		goto ed
	}
	tI = m.G1
	tJ = m.Env.Py_EnterRecursiveCall(m, tI+14230)
	a = m.M
	if tJ != 0 {
		goto W
	}
	iv = 0
	eD = m.T0[iu].(func(*base.Module, int32, int32, int32) int32)(m, aR, it, iv)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eD == iv {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eD
	ad = eD
ef:
	ix = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ix {
		goto bj
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iy
	if iy != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bj:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iz
	tO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tP = m.G11
	if tO != tP {
		goto eg
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iA <= di {
		goto bk
	}
	if di <= iA>>1 {
		goto bk
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iB {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = iB + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = di + 1
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tQ+di<<2))) = ad
w:
	iG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iG {
		goto bl
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iH
	if iH != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bl:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eG
	iI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+56))
	if iJ == eG {
		goto ei
	}
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	if iK != 0 {
		goto ej
	}
ei:
	tU = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tU
	tV = m.G1
	tW = m.G16
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.Env.PyErr_Format(m, tX, tV+72199, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	e = i
	f = eG
	g = d
	h = 1758
	goto a
dv:
	tk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	tl = m.G33
	if tk != tl {
		goto ek
	}
	tm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if tm != 1 {
		goto el
	}
	ca = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ey = ca & 32
	h9 = int32(uint32(ca)>>2) & 7
	if h9 == 1 {
		goto em
	}
	if h9 != 2 {
		goto en
	}
	if ey == 0 {
		goto eo
	}
	if ca&64 != 0 {
		goto ep
	}
	ia = 28
eq:
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(q+ia))))
	cb = tn
x:
	if cb == 60 {
		cc = h7
		goto u
	}
el:
	cc = 1
	goto u
ek:
	ie = 0
	tv = m.Env.PyObject_RichCompare(m, q, h8, int32(3))
	a = m.M
	ig = Fn963(m, tv)
	a = m.M
	if ig < ie {
		e = i
		f = ie
		g = d
		h = h6
		goto a
	}
	cc = ig
	goto u
en:
	if ey == 0 {
		goto er
	}
	if ca&64 != 0 {
		goto es
	}
	ic = 28
et:
	id = q + ic
eu:
	tu = *(*int32)(unsafe.Add(a, uint32(id)))
	cb = tu
	goto x
eo:
	tr = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ts = int32(*(*uint16)(unsafe.Add(a, uint32(tr))))
	cb = ts
	goto x
em:
	if ey == 0 {
		goto ev
	}
	if ca&64 != 0 {
		goto ew
	}
	ib = 28
ex:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(q+ib))))
	cb = to
	goto x
ep:
	ia = 20
	goto eq
ev:
	tp = *(*int32)(unsafe.Add(a, uint32(q)+28))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(tp))))
	cb = tq
	goto x
ew:
	ib = 20
	goto ex
er:
	tt = *(*int32)(unsafe.Add(a, uint32(q)+28))
	id = tt
	goto eu
es:
	ic = 20
	goto et
dx:
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in == 0 {
		goto bm
	}
	ty = m.G20
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	tA = m.Env.PyErr_GivenExceptionMatches(m, in, tz)
	a = m.M
	if tA != 0 {
		goto ey
	}
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = io
	e = i
	f = io
	g = d
	h = 1755
	goto a
bm:
	eA = Fn783(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eA
	if eA != 0 {
		bc = eA
		goto dz
	}
	e = i
	f = 0
	g = d
	h = 1755
	goto a
ey:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
ea:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto bn
	}
	tD = m.G20
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = m.Env.PyErr_GivenExceptionMatches(m, ir, tE)
	a = m.M
	if tF != 0 {
		goto ez
	}
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = is
	e = i
	f = is
	g = d
	h = 1757
	goto a
bn:
	eC = Fn783(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eC
	if eC != 0 {
		aR = eC
		goto ec
	}
	e = i
	f = 0
	g = d
	h = 1757
	goto a
ez:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
X:
	e = i
	f = gz
	g = d
	h = 1757
	goto a
ed:
	eE = 0
	eF = m.Env.PyObject_Call(m, aR, it, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eF
	if eF == eE {
		gz = eE
		goto X
	}
	ad = eF
	goto ef
W:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = iw
	e = i
	f = iw
	g = d
	h = 1757
	goto a
ee:
	tK = m.Env.PyErr_Occurred(m)
	a = m.M
	if tK != 0 {
		goto W
	}
	tL = m.G1
	tM = m.G24
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	m.Env.PyErr_SetString(m, tN, tL+53532)
	a = m.M
	goto W
eg:
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	iD = 0
	dj = m.Env.PyObject_VectorcallMethod(m, tT, b+344, int32(-2147483646), iD)
	a = m.M
	if dj == iD {
		gz = iz
		goto X
	}
	iE = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iE {
		goto w
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = iF
	if iF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	goto w
bk:
	iC = 0
	tR = m.Env.PyList_Append(m, c, ad)
	a = m.M
	if tR < iC {
		gz = iC
		goto X
	}
	goto w
ej:
	tZ = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[10])))
	l = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, i, t0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l
	if l == 0 {
		e = i
		f = 0
		g = d
		h = 1758
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iL {
		goto bo
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iM
	if iM != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	t1 = m.G26
	if l == t1 {
		goto bp
	}
	t2 = m.G14
	if l == t2 {
		goto bp
	}
	t3 = m.G5
	if l != t3 {
		goto eA
	}
bp:
	t4 = m.G26
	iP = base.B2i32(l == t4)
eB:
	if iP == 0 {
		goto bq
	}
	dk = 0
	r = Fn948(m, l, dk, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	iQ = 1761
	if r == dk {
		E = dk
		F = iQ
		goto c
	}
	t5 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[11])))
	if r != iR {
		goto eC
	}
	bl = 1
k:
	iZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iZ {
		goto br
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i0
	if i0 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
br:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = i1
	if bl == i1 {
		goto bq
	}
	i2 = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[0])))
	eJ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[8])))
	uk = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, uj, eJ, uk)
	a = m.M
	if ch == 0 {
		goto eD
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < i3 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = i3 + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ch
	ba = ch
eF:
	yS = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[12])))
	yT = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(yT)+64))
	if qD == 0 {
		goto eG
	}
	yU = m.G1
	yV = m.Env.Py_EnterRecursiveCall(m, yU+14230)
	a = m.M
	if yV != 0 {
		goto Y
	}
	qE = 0
	gn = m.T0[qD].(func(*base.Module, int32, int32, int32) int32)(m, ba, qC, qE)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gn == qE {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gn
	ao = gn
eI:
	qG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < qG {
		goto bs
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = qH
	if qH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bs:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gr
	y0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y1 = m.G11
	if y0 != y1 {
		goto eJ
	}
	qI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qI <= d7 {
		goto bt
	}
	if d7 <= qI>>1 {
		goto bt
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qJ {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = qJ + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d7 + 1
	y2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(y2+d7<<2))) = ao
y:
	qN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qN {
		goto bu
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qO
	if qO != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bu:
	y6 = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[13])))
	y7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qQ = *(*int32)(unsafe.Add(a, uint32(y7)+72))
	if qQ == 0 {
		goto eL
	}
	y8 = m.T0[qQ].(func(*base.Module, int32, int32) int32)(m, c, qP)
	a = m.M
	Z = y8
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Z
	bP = 1763
	if Z != 0 {
		goto eN
	}
	gw = 0
	gx = bP
	gy = gr
bv:
	rw = 0
	be = l
	bf = c
	ap = gw
	bg = d
	bU = gx
	aq = gy
	ar = rw
	as = rw
	goto j
c:
	gw = E
	gx = F
	gy = 0
	goto bv
eA:
	iN = 0
	iO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if iN <= iO {
		iP = iO
		goto eB
	}
	E = iN
	F = 1761
	goto c
bq:
	aS = b + 348
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	eL = uo
eO:
	aT = *(*int32)(unsafe.Add(a, uint32(eL)))
	if aT == 0 {
		goto eP
	}
	up = m.G5
	if aT != up {
		goto eQ
	}
eP:
	i6 = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	if i6 != 0 {
		eL = i6
		goto eO
	}
	eM = 0
	aU = eM
	P = eM
	Q = eM
eR:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = i9
	ja = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[0])))
	eO = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[14])))
	us = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, ur, eO, us)
	a = m.M
	if ci == i9 {
		goto eS
	}
	jb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jb {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = jb + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ci
	ax = ci
eU:
	uw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ux = m.G32
	if uw == ux {
		goto eV
	}
	cj = ax
	jj = -2147483647
	bm = 0
	jk = aS
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bm
	v = Fn772(m, cj, jk, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	if bm == 0 {
		goto Z
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jl {
		goto Z
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jm
	if jm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Z:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dn
	jn = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jn {
		goto bw
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jo
	if jo != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bw:
	if v == 0 {
		G = dn
		goto d
	}
	jp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	uy = m.G13
	if jp == uy {
		goto eX
	}
	uz = m.G11
	if jp != uz {
		goto eY
	}
	jq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if jq != 2 {
		ck = jq
		goto bx
	}
	jr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	do = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < js {
		jt = jr
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = js + 1
	uA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	jt = uA
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = do
	eQ = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < ju {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = ju + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eQ
	cm = do
by:
	jA = *(*int32)(unsafe.Add(a, uint32(v)))
	if jA <= 1073741823 {
		goto e1
	}
	cn = b + 328
	co = cm
z:
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = jR
	if d == jR {
		goto aa
	}
	jS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jS {
		goto aa
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jT
	if jT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	uP = *(*int32)(unsafe.Add(a, uint32(b)+332))
	jU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jU {
		goto bz
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jV
	if jV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bz:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jW
	if P == jW {
		goto ab
	}
	jX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jX {
		goto ab
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jY
	if jY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	if aU == 0 {
		goto ac
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jZ {
		goto ac
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = j0
	if j0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ac:
	if Q == 0 {
		goto ad
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j1 {
		goto ad
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j2
	if j2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ad:
	k = co
	D = uP
e2:
	wt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wu = m.G11
	if wt != wu {
		goto e3
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mI <= dJ {
		goto bA
	}
	if dJ <= mI>>1 {
		goto bA
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mJ {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = mJ + 1
e4:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dJ + 1
	wv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(wv+dJ<<2))) = k
A:
	wz = m.G26
	if D == wz {
		goto bB
	}
	wA = m.G14
	if D == wA {
		goto bB
	}
	wB = m.G5
	if D != wB {
		goto e5
	}
bB:
	wC = m.G26
	mP = base.B2i32(D == wC)
e6:
	if mP == 0 {
		goto bC
	}
	cA = 0
	s = Fn948(m, D, cA, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = s
	mQ = 1780
	if s == cA {
		V = cA
		W = mQ
		goto f
	}
	wD = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[11])))
	if s != mR {
		goto e7
	}
	dL = 1
ae:
	m0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < m0 {
		goto bD
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = m1
	if m1 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bD:
	if dL == 0 {
		goto bC
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+56))
	if m3 == 0 {
		goto e8
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	if m4 != 0 {
		goto e9
	}
e8:
	wR = *(*int32)(unsafe.Add(a, uint32(m2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = wR
	wS = m.G1
	wT = m.G16
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = m.Env.PyErr_Format(m, wU, wS+72199, b+96)
	a = m.M
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = m5
	V = m5
	W = 1781
f:
	oR = V
	oS = W
	oT = 0
fa:
	oU = 0
	be = D
	bf = c
	ap = oR
	bg = k
	bU = oS
	aq = oT
	ar = oU
	as = oU
	goto j
eC:
	eH = 0
	t6 = m.G5
	if r == t6 {
		bl = eH
		goto k
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t8 = m.G33
	if t7 != t8 {
		goto fb
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if t9 != 1 {
		bl = eH
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	eI = cf & 32
	iS = int32(uint32(cf)>>2) & 7
	if iS == 1 {
		goto fc
	}
	if iS != 2 {
		goto fd
	}
	if eI == 0 {
		goto fe
	}
	if cf&64 != 0 {
		goto ff
	}
	iT = 28
fg:
	ua = int32(*(*uint16)(unsafe.Add(a, uint32(r+iT))))
	cg = ua
B:
	if cg != 62 {
		bl = eH
		goto k
	}
	bl = 1
	goto k
fb:
	iX = 0
	ui = m.Env.PyObject_RichCompare(m, r, iR, int32(2))
	a = m.M
	iY = Fn963(m, ui)
	a = m.M
	if iY < iX {
		E = iX
		F = iQ
		goto c
	}
	bl = iY
	goto k
fd:
	if eI == 0 {
		goto fh
	}
	if cf&64 != 0 {
		goto fi
	}
	iV = 28
fj:
	iW = r + iV
fk:
	uh = *(*int32)(unsafe.Add(a, uint32(iW)))
	cg = uh
	goto B
fe:
	ue = *(*int32)(unsafe.Add(a, uint32(r)+28))
	uf = int32(*(*uint16)(unsafe.Add(a, uint32(ue))))
	cg = uf
	goto B
fc:
	if eI == 0 {
		goto fl
	}
	if cf&64 != 0 {
		goto fm
	}
	iU = 28
fn:
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(r+iU))))
	cg = ub
	goto B
ff:
	iT = 20
	goto fg
fl:
	uc = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(uc))))
	cg = ud
	goto B
fm:
	iU = 20
	goto fn
fh:
	ug = *(*int32)(unsafe.Add(a, uint32(r)+28))
	iW = ug
	goto fk
fi:
	iV = 20
	goto fj
eD:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto bE
	}
	ul = m.G20
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	un = m.Env.PyErr_GivenExceptionMatches(m, i4, um)
	a = m.M
	if un != 0 {
		goto fo
	}
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = i5
	E = i5
	F = 1762
	goto c
bE:
	eK = Fn783(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eK
	if eK != 0 {
		ba = eK
		goto eF
	}
	E = 0
	F = 1762
	goto c
fo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
eQ:
	i7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < i7 {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = i7 + 1
fp:
	eN = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < i8 {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = i8 + 1
fq:
	uq = m.Env.PyException_GetTraceback(m, aT)
	a = m.M
	aU = aT
	P = eN
	Q = uq
	goto eR
h:
	qv = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	d6 = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = aU
	if d6 == 0 {
		goto af
	}
	qw = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < qw {
		goto af
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = qx
	if qx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
af:
	if P == 0 {
		goto ag
	}
	qy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < qy {
		goto ag
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = qz
	if qz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	if Q == 0 {
		goto ah
	}
	qA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < qA {
		goto ah
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = qB
	if qB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ah:
	be = bL
	bf = c
	ap = bI
	bg = bJ
	bU = bK
	aq = bM
	ar = bN
	as = bO
	goto j
bF:
	gm = 0
	bI = qt
	bJ = d
	bK = qu
	bL = l
	bM = gm
	bN = gm
	bO = gm
	goto h
bG:
	qt = qs
	qu = 1769
	goto bF
bH:
	qs = 0
	goto bG
l:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dZ == 0 {
		goto ai
	}
	pb = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pb {
		goto ai
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pc
	if pc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
ai:
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = pd
	if aI == pd {
		goto aj
	}
	pe = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pe {
		goto aj
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pf
	if pf != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aj:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if d0 == 0 {
		goto ak
	}
	pg = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < pg {
		goto ak
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = ph
	if ph != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+88)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aK
	if aK != 0 {
		goto fr
	}
	pi = 0
	al = pi
	p = pi
al:
	pl = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[0])))
	f4 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[3])))
	yb = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	cQ = m.Env.X_PyDict_GetItem_KnownHash(m, ya, f4, yb)
	a = m.M
	if cQ == 0 {
		goto fs
	}
	pm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < pm {
		am = cQ
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = pm + 1
	am = cQ
bI:
	yf = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[4])))
	yg = *(*int32)(unsafe.Add(a, uint32(am)+4))
	pq = *(*int32)(unsafe.Add(a, uint32(yg)+72))
	if pq == 0 {
		goto ft
	}
	yh = m.T0[pq].(func(*base.Module, int32, int32) int32)(m, am, pp)
	a = m.M
	t = yh
fu:
	if t != 0 {
		goto fv
	}
	pr = 0
	a6 = pr
	a7 = 1774
	a8 = pr
	a9 = am
am:
	ql = *(*int32)(unsafe.Add(a, uint32(aW)+92))
	d5 = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = fc
	if d5 == 0 {
		goto an
	}
	qm = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < qm {
		goto an
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qn
	if qn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
an:
	if bq == 0 {
		goto ao
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qo {
		goto ao
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = qp
	if qp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ao:
	cX = 0
	if br == cX {
		bI = a6
		bJ = aJ
		bK = a7
		bL = ak
		bM = a8
		bN = cX
		bO = a9
		goto h
	}
	qq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < qq {
		bI = a6
		bJ = aJ
		bK = a7
		bL = ak
		bM = a8
		bN = cX
		bO = a9
		goto h
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = qr
	if qr != 0 {
		bI = a6
		bJ = aJ
		bK = a7
		bL = ak
		bM = a8
		bN = cX
		bO = a9
		goto h
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	bI = a6
	bJ = aJ
	bK = a7
	bL = ak
	bM = a8
	bN = cX
	bO = a9
	goto h
m:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dY == 0 {
		goto ap
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < o6 {
		goto ap
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = o7
	if o7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
ap:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = o8
	if aH == o8 {
		aI = aD
		aJ = aE
		bB = aF
		ak = aG
		goto l
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < o9 {
		aI = aD
		aJ = aE
		bB = aF
		ak = aG
		goto l
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pa
	if pa != 0 {
		aI = aD
		aJ = aE
		bB = aF
		ak = aG
		goto l
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aI = aD
	aJ = aE
	bB = aF
	ak = aG
	goto l
aq:
	o5 = 0
	aD = o5
	aE = d
	aF = 1771
	aG = l
	aH = o5
	goto m
bJ:
	o4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = o4
	aI = o4
	aJ = o1
	bB = o2
	ak = o3
	goto l
ar:
	aD = f2
	aE = d
	aF = ll
	aG = l
	aH = bs
	goto m
as:
	aD = f0
	aE = C
	aF = 1772
	aG = aY
	aH = f1
	goto m
bK:
	f0 = fo
	f1 = 0
	goto as
bL:
	bI = oX
	bJ = C
	bK = oY
	bL = aY
	bM = oZ
	bN = o0
	bO = 0
	goto h
e:
	oW = 0
	oX = X
	oY = Y
	oZ = oW
	o0 = oW
	goto bL
bM:
	X = oV
	Y = 1777
	goto e
d:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dp == 0 {
		goto at
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < j3 {
		goto at
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = j4
	if j4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
at:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j5
	if G == j5 {
		goto au
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j6 {
		goto au
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j7
	if j7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
au:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dq == 0 {
		goto av
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < j8 {
		goto av
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = j9
	if j9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
av:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ka
	dr = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dr == ka {
		goto aw
	}
	kb = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < kb {
		goto aw
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = kc
	if kc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aw:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ds == 0 {
		goto ax
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kd {
		goto ax
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = ke
	if ke != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ax:
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+88)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ay
	if ay != 0 {
		goto fw
	}
	kf = 0
	af = kf
	n = kf
ay:
	ki = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[0])))
	eW = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[3])))
	uR = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	cp = m.Env.X_PyDict_GetItem_KnownHash(m, uQ, eW, uR)
	a = m.M
	if cp == 0 {
		goto fx
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kj {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = kj + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cp
	aV = cp
fz:
	uV = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[4])))
	uW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(uW)+72))
	if kn == 0 {
		goto fA
	}
	uX = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, aV, km)
	a = m.M
	o = uX
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = o
	if o == 0 {
		goto bH
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ko {
		goto bN
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kp
	if kp != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	if n == o {
		du = 1
		goto az
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+84))
	if -1 < u0 {
		goto aA
	}
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if u1&64 == 0 {
		goto aA
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(u2)+84))
	if -1 < kq {
		goto bO
	}
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if u3&64 == 0 {
		goto bO
	}
	kr = 1
	if n == o {
		cq = kr
		goto n
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if eY == 0 {
		goto fC
	}
	ks = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	if 1 <= ks {
		goto fD
	}
	kw = 0
fE:
	du = kw
az:
	kE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kE {
		goto bP
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kF
	if kF != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bP:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = kG
	if ay == kG {
		goto bQ
	}
	vc = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if vc == af {
		goto bQ
	}
	vd = m.Env.PyException_SetTraceback(m, ay, af)
	a = m.M
bQ:
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	*(*int32)(unsafe.Add(a, uint32(aw)+88)) = ay
	if dv == 0 {
		goto aB
	}
	kH = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < kH {
		goto aB
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = kI
	if kI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aB:
	if n == 0 {
		goto aC
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kJ {
		goto aC
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kK
	if kK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aC:
	if af == 0 {
		goto aD
	}
	kL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kL {
		goto aD
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kM
	if kM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aD:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dw
	if du != 0 {
		goto fF
	}
	qt = dw
	qu = 1768
	goto bF
eS:
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc == 0 {
		goto bR
	}
	ut = m.G20
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = m.Env.PyErr_GivenExceptionMatches(m, jc, uu)
	a = m.M
	if uv != 0 {
		goto fG
	}
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jd
	G = jd
	goto d
bR:
	eP = Fn783(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eP
	je = 0
	if eP == je {
		G = je
		goto d
	}
	ax = eP
	goto eU
fG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bR
eV:
	dl = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jf {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = jf + 1
fH:
	jg = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < jg {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = jg + 1
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dm
	jh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jh {
		goto bS
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ji
	if ji != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bS:
	cj = dm
	jj = 2
	bm = dl
	jk = b + 344
	goto eW
bT:
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
	cn = jO
	co = jQ
	goto z
e1:
	jM = jA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jM
	jN = b + 328
	if jM != 0 {
		cn = jN
		co = cm
		goto z
	}
	jO = jN
	jP = v
	jQ = cm
	goto bT
eY:
	I = m.Env.PyObject_GetIter(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = I
	if I == 0 {
		G = dn
		goto d
	}
	jB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jB {
		goto bU
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jC
	if jC != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bU:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eT
	uI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(uI)+112))
	ae = m.T0[eU].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ae
	if ae == eT {
		jE = eT
		goto fJ
	}
	jD = m.T0[eU].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jD
	if jD != 0 {
		goto fK
	}
	jE = 1
fJ:
	jF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jF {
		goto bV
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jG
	if jG != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	uJ = Fn1035(m)
	a = m.M
	if uJ != 0 {
		G = ae
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jE
	jH = m.G1
	if ae != 0 {
		goto fL
	}
	jI = 29282
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jH + jI
	uK = m.G34
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	uM = m.Env.PyErr_Format(m, uL, jH+56102, b+240)
	a = m.M
	G = ae
	goto d
fN:
	cl = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cl
	jy = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jy {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = jy + 1
fO:
	eS = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eS
	jz = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jz {
		cm = cl
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = jz + 1
	cm = cl
	goto by
bx:
	if ck < 3 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	uB = m.G1
	uC = m.G34
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = m.Env.PyErr_Format(m, uD, uB+107363, b+208)
	a = m.M
	G = dn
	goto d
eX:
	jv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if jv == 2 {
		goto fN
	}
	ck = jv
	goto bx
fP:
	eR = 0
	if ck < eR {
		G = eR
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ck
	jw = m.G1
	if ck == 1 {
		goto fQ
	}
	jx = 29282
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jw + jx
	uF = m.G34
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	uH = m.Env.PyErr_Format(m, uG, jw+56102, b+224)
	a = m.M
	G = eR
	goto d
fQ:
	jx = 107899
	goto fR
fK:
	uN = m.T0[eU].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	uO = Fn1038(m, uN, 2)
	a = m.M
	if uO < 0 {
		G = ae
		goto d
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if jJ <= 1073741823 {
		goto fS
	}
	cn = b + 336
	co = ae
	goto z
fL:
	jI = 107899
	goto fM
fS:
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jK
	jL = b + 336
	if jK == 0 {
		jO = jL
		jP = I
		jQ = ae
		goto bT
	}
	cn = jL
	co = ae
	goto z
fw:
	bn = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bn
	kg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kg {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = kg + 1
fT:
	bo = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bo
	if bo == 0 {
		af = 0
		n = bn
		goto ay
	}
	kh = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kh {
		af = bo
		n = bn
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = kh + 1
	af = bo
	n = bn
	goto ay
fx:
	kk = m.Env.PyErr_Occurred(m)
	a = m.M
	if kk == 0 {
		goto bW
	}
	uS = m.G20
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	uU = m.Env.PyErr_GivenExceptionMatches(m, kk, uT)
	a = m.M
	if uU != 0 {
		goto fU
	}
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kl
	qs = kl
	goto bG
bW:
	eX = Fn783(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eX
	if eX == 0 {
		goto bH
	}
	aV = eX
	goto fz
fU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bW
fA:
	uY = m.Env.PyObject_GetAttr(m, aV, km)
	a = m.M
	o = uY
	goto fB
aA:
	vb = m.Env.PyErr_GivenExceptionMatches(m, n, o)
	a = m.M
	du = vb
	goto az
bO:
	if kq&67108864 == 0 {
		goto aA
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= e2 {
		goto fV
	}
	e8 = 0
bX:
	du = e8
	goto az
n:
	kw = cq
	goto fE
fC:
	e1 = n
fW:
	if e1 == 0 {
		goto fX
	}
	kv = *(*int32)(unsafe.Add(a, uint32(e1)+128))
	if kv != o {
		e1 = kv
		goto fW
	}
	cq = kr
	goto n
fD:
	eZ = eY + 16
	e0 = ks + -1
fY:
	kt = *(*int32)(unsafe.Add(a, uint32(eZ)))
	ku = base.B2i32(kt == o)
	if kt == o {
		cq = ku
		goto n
	}
	if e0 != 0 {
		eZ = eZ + 4
		e0 = e0 + -1
		goto fY
	}
	cq = ku
	goto n
fX:
	u4 = m.G23
	cq = base.B2i32(o == u4)
	goto n
fV:
	e3 = o + 16
	kx = e2
fZ:
	u5 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if n == u5 {
		goto f0
	}
	ky = kx + -1
	if ky != 0 {
		e3 = e3 + 4
		kx = ky
		goto fZ
	}
	e4 = 0
f1:
	bp = *(*int32)(unsafe.Add(a, uint32(o+16+e4<<2)))
	u6 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+84))
	if -1 < u7 {
		goto o
	}
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+87)))
	if u8&64 == 0 {
		goto o
	}
	dt = 1
	if n == bp {
		cr = dt
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if e5 == 0 {
		goto f2
	}
	kz = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	if kz < 1 {
		goto o
	}
	e6 = e5 + 16
	kA = kz
f3:
	u9 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if u9 == bp {
		cr = dt
		goto p
	}
	kB = kA + -1
	if kB == 0 {
		goto o
	}
	e6 = e6 + 4
	kA = kB
	goto f3
f0:
	e8 = 1
	goto bX
p:
	e8 = cr
	goto bX
f4:
	cr = 0
	goto p
o:
	kD = e4 + 1
	if kD != e2 {
		e4 = kD
		goto f1
	}
	goto f4
f2:
	e7 = n
f5:
	if e7 == 0 {
		goto f6
	}
	kC = *(*int32)(unsafe.Add(a, uint32(e7)+128))
	if kC != bp {
		e7 = kC
		goto f5
	}
	cr = dt
	goto p
f6:
	va = m.G23
	if bp == va {
		cr = dt
		goto p
	}
	goto o
fF:
	kN = m.G1
	Fn780(m, kN+44945, 1768, kN+2244)
	a = m.M
	Fn941(m, aw, b+324, b+332, b+328)
	a = m.M
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ve = *(*int32)(unsafe.Add(a, uint32(aW)+92))
	e9 = ve
f7:
	aX = *(*int32)(unsafe.Add(a, uint32(e9)))
	if aX == 0 {
		goto f8
	}
	vf = m.G5
	if aX != vf {
		goto f9
	}
f8:
	kO = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	if kO != 0 {
		e9 = kO
		goto f7
	}
	fa = 0
	fc = fa
	bq = fa
	br = fa
ga:
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kR
	kS = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[0])))
	fd = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[15])))
	vi = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, vh, fd, vi)
	a = m.M
	if cs == kR {
		goto gb
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kT {
		ag = cs
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = kT + 1
	ag = cs
bY:
	vm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	vn = m.G32
	if vm == vn {
		goto gc
	}
	ct = ag
	k0 = 0
	k1 = -2147483647
	k2 = aS
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = k0
	vo = Fn772(m, ct, k2, k1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = vo
	dy = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dy == 0 {
		goto aE
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < k3 {
		goto aE
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = k4
	if k4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	k5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < k5 {
		goto bZ
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = k6
	if k6 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bZ:
	z = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if z != 0 {
		goto ge
	}
	o1 = d
	o2 = 1771
	o3 = l
	goto bJ
f9:
	kP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kP {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = kP + 1
gf:
	fb = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < kQ {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = kQ + 1
gg:
	vg = m.Env.PyException_GetTraceback(m, aX)
	a = m.M
	fc = aX
	bq = fb
	br = vg
	goto ga
gb:
	kU = m.Env.PyErr_Occurred(m)
	a = m.M
	if kU == 0 {
		goto gh
	}
	vj = m.G20
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	vl = m.Env.PyErr_GivenExceptionMatches(m, kU, vk)
	a = m.M
	if vl == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gh:
	kV = Fn783(m, fd)
	a = m.M
	if kV == 0 {
		goto aq
	}
	ag = kV
	goto bY
gc:
	dx = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dx
	fe = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	kW = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kW {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = kW + 1
gi:
	kX = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < kX {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = kX + 1
gj:
	kY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kY {
		goto b0
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kZ
	if kZ != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b0:
	ct = fe
	k0 = dx
	k1 = 2
	k2 = b + 344
	goto gd
ge:
	k7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	vp = m.G13
	if k7 == vp {
		goto gk
	}
	vq = m.G11
	if k7 != vq {
		goto gl
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if k8 != 2 {
		cu = k8
		goto b1
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < la {
		lb = k9
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = la + 1
	vr = *(*int32)(unsafe.Add(a, uint32(z)+12))
	lb = vr
gm:
	fg = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < lc {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = lc + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fg
	fi = ff
b2:
	lj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lj {
		goto b3
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lk
	if lk != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	C = fi
aF:
	Fn746(m, d)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+336))
	lv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lv {
		goto b4
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lw
	if lw != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b4:
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lx
	vD = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[13])))
	vE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(vE)+72))
	if lz == lx {
		goto gp
	}
	vF = m.T0[lz].(func(*base.Module, int32, int32) int32)(m, c, ly)
	a = m.M
	aZ = vF
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aZ
	if aZ != 0 {
		goto gr
	}
	o1 = C
	o2 = 1772
	o3 = aY
	goto bJ
b5:
	v6 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	v7 = m.G32
	if v6 == v7 {
		goto gs
	}
	cx = aA
	bu = 0
	l8 = -2147483647
	l9 = aS
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bu
	w = Fn772(m, cx, l9, l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = w
	if bu == 0 {
		goto aG
	}
	ma = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ma {
		goto aG
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mb
	if mb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aG:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dF
	mc = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < mc {
		goto b6
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = md
	if md != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
b6:
	me = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = me
	aB = 1778
	if w == me {
		X = dF
		Y = aB
		goto e
	}
	mf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	v8 = m.G13
	if mf == v8 {
		goto gu
	}
	v9 = m.G11
	if mf != v9 {
		goto gv
	}
	mg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if mg != 2 {
		cy = mg
		goto b7
	}
	mh = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(mh)))
	mi = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < mi {
		mj = mh
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = mi + 1
	wa = *(*int32)(unsafe.Add(a, uint32(w)+12))
	mj = wa
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dG
	fs = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	mk = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < mk {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = mk + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fs
	fv = dG
b8:
	mq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mq {
		goto b9
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mr
	if mr != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	dH = fv
aH:
	mE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mE {
		goto ca
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mF
	if mF != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	wp = *(*int32)(unsafe.Add(a, uint32(b)+340))
	mG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mG {
		goto cb
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mH
	if mH != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cb:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dI
	wq = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn746(m, wq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dI
	wr = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn746(m, wr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dI
	ws = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn746(m, ws)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dI
	Fn1040(m, aw, P, aU, Q)
	a = m.M
	k = dH
	D = wp
	goto e2
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lq
	l2 = m.G1
	if bs != 0 {
		goto gz
	}
	l3 = 29282
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l2 + l3
	v3 = m.G34
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_Format(m, v4, l2+56102, b+192)
	a = m.M
	f2 = fl
	goto ar
gl:
	ll = 1771
	J = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if J != 0 {
		goto gB
	}
	lm = 0
	aD = lm
	aE = d
	aF = ll
	aG = l
	aH = lm
	goto m
gC:
	dz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	lh = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lh {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = lh + 1
gD:
	fh = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fh
	li = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < li {
		fi = dz
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = li + 1
	fi = dz
	goto b2
b1:
	if cu < 3 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	vs = m.G1
	vt = m.G34
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	vv = m.Env.PyErr_Format(m, vu, vs+107363, b+160)
	a = m.M
	goto aq
gk:
	ld = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ld == 2 {
		goto gC
	}
	cu = ld
	goto b1
gE:
	le = 0
	if cu < le {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cu
	lf = m.G1
	if cu == 1 {
		goto gG
	}
	lg = 29282
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lf + lg
	vw = m.G34
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	vy = m.Env.PyErr_Format(m, vx, lf+56102, b+176)
	a = m.M
gF:
	aD = le
	aE = d
	aF = 1771
	aG = l
	aH = 0
	goto m
gG:
	lg = 107899
	goto gH
gB:
	ln = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ln {
		goto cc
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lo
	if lo != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cc:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fj
	vz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(vz)+112))
	bs = m.T0[fk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bs == fj {
		lq = fj
		goto gI
	}
	lp = m.T0[fk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lp
	if lp != 0 {
		goto gJ
	}
	lq = 1
gI:
	lr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lr {
		goto cd
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ls
	if ls != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cd:
	fl = 0
	vA = Fn1035(m)
	a = m.M
	if vA == fl {
		goto gy
	}
	f2 = fl
	goto ar
gJ:
	vB = m.T0[fk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	vC = Fn1038(m, vB, 2)
	a = m.M
	if vC < 0 {
		f2 = J
		goto ar
	}
	lt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lt {
		C = bs
		goto aF
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lu
	if lu != 0 {
		C = bs
		goto aF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = bs
	goto aF
gp:
	vG = m.Env.PyObject_GetAttr(m, c, ly)
	a = m.M
	aZ = vG
	goto gq
gr:
	lA = 0
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[3])))
	az = Fn769(m, vI)
	a = m.M
	if az == 0 {
		f0 = 0
		f1 = lA
		goto as
	}
	vJ = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[16])))
	vK = *(*int32)(unsafe.Add(a, uint32(az)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(vK)+72))
	if lC == 0 {
		goto gK
	}
	vL = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, az, lB)
	a = m.M
	R = vL
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = R
	if R == 0 {
		f0 = az
		f1 = lA
		goto as
	}
	lD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lD {
		goto ce
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lE
	if lE != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ce:
	vN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	vO = m.G32
	if vN == vO {
		goto gM
	}
	fn = 0
	cv = R
	lJ = -2147483647
	lK = aS
gN:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fn
	vP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = vQ
	bt = Fn772(m, cv, lK, lJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bt
	Fn746(m, fn)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lL {
		goto cf
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lM
	if lM != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cf:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fo
	if bt == fo {
		goto bK
	}
	vR = Fn1026(m, aZ, bt)
	a = m.M
	if vR == -1 {
		goto bK
	}
	lN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lN {
		goto cg
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lO
	if lO != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	lP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lP {
		goto ch
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lQ
	if lQ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	Fn746(m, bq)
	a = m.M
	Fn746(m, fc)
	a = m.M
	Fn746(m, br)
	a = m.M
	vS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vT = m.G11
	if vS != vT {
		goto gO
	}
	lR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lR <= dB {
		goto ci
	}
	if dB <= lR>>1 {
		goto ci
	}
	lS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lS {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = lS + 1
gP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dB + 1
	vU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(vU+dB<<2))) = C
C:
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = lW
	lX = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[0])))
	fq = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[14])))
	vZ = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, vY, fq, vZ)
	a = m.M
	if cw == lW {
		goto gQ
	}
	lY = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lY {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = lY + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cw
	aA = cw
	goto b5
gK:
	vM = m.Env.PyObject_GetAttr(m, az, lB)
	a = m.M
	R = vM
	goto gL
gM:
	dA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(R)+12))
	lF = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lF {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = lF + 1
gS:
	lG = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lG {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = lG + 1
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dA
	lH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lH {
		goto cj
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lI
	if lI != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cj:
	fn = fm
	cv = dA
	lJ = 2
	lK = b + 344
	goto gN
gO:
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	fp = 0
	dC = m.Env.PyObject_VectorcallMethod(m, vX, b+344, int32(-2147483646), fp)
	a = m.M
	if dC == fp {
		oV = fp
		goto bM
	}
	lU = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < lU {
		goto C
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = lV
	if lV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	goto C
ci:
	lT = 0
	vV = m.Env.PyList_Append(m, c, C)
	a = m.M
	if lT <= vV {
		goto C
	}
	oV = lT
	goto bM
gQ:
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ == 0 {
		goto ck
	}
	v0 = m.G20
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	v2 = m.Env.PyErr_GivenExceptionMatches(m, lZ, v1)
	a = m.M
	if v2 != 0 {
		goto gU
	}
	l1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = l1
	X = l1
	Y = 1778
	goto e
ck:
	fr = Fn783(m, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fr
	if fr != 0 {
		aA = fr
		goto b5
	}
	X = 0
	Y = 1778
	goto e
gU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ck
gz:
	l3 = 107899
	goto gA
gs:
	dD = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < l4 {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = l4 + 1
gV:
	l5 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < l5 {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = l5 + 1
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dE
	l6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < l6 {
		goto cl
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = l7
	if l7 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cl:
	cx = dE
	bu = dD
	l8 = 2
	l9 = b + 344
	goto gt
gv:
	K = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if K == 0 {
		X = dF
		Y = aB
		goto e
	}
	ms = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ms {
		goto cm
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mt
	if mt != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cm:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fw
	wi = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(wi)+112))
	bv = m.T0[fx].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bv
	if bv == fw {
		mv = fw
		goto gX
	}
	mu = m.T0[fx].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = mu
	if mu != 0 {
		goto gY
	}
	mv = 1
gX:
	mw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < mw {
		goto cn
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mx
	if mx != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cn:
	my = 0
	wj = Fn1035(m)
	a = m.M
	if wj != 0 {
		X = my
		Y = aB
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mv
	mz = m.G1
	if bv != 0 {
		goto gZ
	}
	mA = 29282
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mz + mA
	wk = m.G34
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	wm = m.Env.PyErr_Format(m, wl, mz+56102, b+144)
	a = m.M
	X = my
	Y = aB
	goto e
g1:
	cz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cz
	mo = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mo {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = mo + 1
g2:
	fu = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fu
	mp = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < mp {
		fv = cz
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = mp + 1
	fv = cz
	goto b8
b7:
	if cy < 3 {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	wb = m.G1
	wc = m.G34
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = m.Env.PyErr_Format(m, wd, wb+107363, b+112)
	a = m.M
	X = dF
	Y = aB
	goto e
gu:
	ml = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ml == 2 {
		goto g1
	}
	cy = ml
	goto b7
g3:
	ft = 0
	if cy < ft {
		X = ft
		Y = aB
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	mm = m.G1
	if cy == 1 {
		goto g4
	}
	mn = 29282
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mm + mn
	wf = m.G34
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	wh = m.Env.PyErr_Format(m, wg, mm+56102, b+128)
	a = m.M
	X = ft
	Y = aB
	goto e
g4:
	mn = 107899
	goto g5
gY:
	mB = 0
	wn = m.T0[fx].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	wo = Fn1038(m, wn, 2)
	a = m.M
	if mB <= wo {
		goto g6
	}
	oX = mB
	oY = aB
	oZ = 0
	o0 = K
	goto bL
gZ:
	mA = 107899
	goto g0
g6:
	mC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < mC {
		dH = bv
		goto aH
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mD
	if mD != 0 {
		dH = bv
		goto aH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	dH = bv
	goto aH
co:
	V = oQ
	W = 1779
	goto f
e3:
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	fy = 0
	dK = m.Env.PyObject_VectorcallMethod(m, wy, b+344, int32(-2147483646), fy)
	a = m.M
	if dK == fy {
		oQ = fy
		goto co
	}
	mL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < mL {
		goto A
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = mM
	if mM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	goto A
bA:
	mK = 0
	ww = m.Env.PyList_Append(m, c, k)
	a = m.M
	if mK <= ww {
		goto A
	}
	oQ = mK
	goto co
e5:
	mN = 0
	mO = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if mN <= mO {
		mP = mO
		goto e6
	}
	V = mN
	W = 1780
	goto f
aI:
	V = 0
	W = cD
	goto f
cp:
	nD = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[0])))
	fH = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[8])))
	xm = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, xl, fH, xm)
	a = m.M
	if cF == 0 {
		goto g7
	}
	nE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < nE {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = nE + 1
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cF
	a2 = cF
g9:
	xq = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[12])))
	xr = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(xr)+64))
	if nI == 0 {
		goto ha
	}
	xs = m.G1
	xt = m.Env.Py_EnterRecursiveCall(m, xs+14230)
	a = m.M
	if xt != 0 {
		goto aJ
	}
	nJ = 0
	fJ = m.T0[nI].(func(*base.Module, int32, int32, int32) int32)(m, a2, nH, nJ)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fJ == nJ {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fJ
	ah = fJ
hc:
	nL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nL {
		goto cq
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nM
	if nM != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cq:
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nN
	xy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xz = m.G11
	if xy != xz {
		goto hd
	}
	nO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nO <= dQ {
		goto cr
	}
	if dQ <= nO>>1 {
		goto cr
	}
	nP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nP {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = nP + 1
he:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dQ + 1
	xA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(xA+dQ<<2))) = ah
D:
	nU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nU {
		goto cs
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nV
	if nV != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	xE = m.G26
	if j == xE {
		goto ct
	}
	xF = m.G14
	if j == xF {
		goto ct
	}
	xG = m.G5
	if j != xG {
		goto hf
	}
ct:
	xH = m.G26
	nY = base.B2i32(j == xH)
hg:
	if nY == 0 {
		a5 = j
		dW = k
		goto cu
	}
	cG = 0
	by = Fn948(m, j, cG, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = by
	dS = 1786
	if by == cG {
		e = j
		f = cG
		g = k
		h = dS
		goto a
	}
	nZ = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[0])))
	fM = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[5])))
	xJ = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, xI, fM, xJ)
	a = m.M
	if cH == 0 {
		goto hh
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < n0 {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = n0 + 1
hi:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cH
	cI = cH
hj:
	n3 = 0
	n4 = m.Env.PySequence_Contains(m, cI, by)
	a = m.M
	if n4 < n3 {
		e = j
		f = n3
		g = k
		h = dS
		goto a
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < n5 {
		goto cv
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = n6
	if n6 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < n7 {
		goto cw
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = n8
	if n8 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	if n4 != 1 {
		a5 = j
		dW = k
		goto cu
	}
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fO
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[6])))
	ai = Fn769(m, xO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ai
	aj = 1787
	if ai == fO {
		e = j
		f = fO
		g = k
		h = aj
		goto a
	}
	xP = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	xQ = m.G32
	if xP == xQ {
		goto hk
	}
	a3 = ai
	cK = 0
	dT = -2147483647
	dU = aS
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = cK
	x = Fn772(m, a3, dU, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	Fn746(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	od = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < od {
		goto cx
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = oe
	if oe != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cx:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cL
	if x == cL {
		e = j
		f = cL
		g = k
		h = aj
		goto a
	}
	of = *(*int32)(unsafe.Add(a, uint32(x)+4))
	xR = m.G13
	if of == xR {
		goto hl
	}
	xS = m.G11
	if of != xS {
		goto hm
	}
	og = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if og != 2 {
		cM = og
		goto cy
	}
	oh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(oh)))
	oi = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oi {
		oj = oh
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = oi + 1
	xT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	oj = xT
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dV
	fR = *(*int32)(unsafe.Add(a, uint32(oj)+4))
	ok = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < ok {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = ok + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fR
	cO = dV
cz:
	oq = *(*int32)(unsafe.Add(a, uint32(x)))
	if oq <= 1073741823 {
		goto hp
	}
	cP = b + 332
	a4 = cO
E:
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	oI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oI {
		goto cA
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oJ
	if oJ != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	oK = *(*int32)(unsafe.Add(a, uint32(b)+328))
	oL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < oL {
		goto cB
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = oM
	if oM != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cB:
	oN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = oN
	x8 = Fn1026(m, c, a4)
	a = m.M
	if x8 == -1 {
		goto hq
	}
	a5 = oK
	dW = a4
cu:
	dX = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dX
	if dX != 0 {
		goto hr
	}
	e = a5
	f = 0
	g = dW
	h = 1789
	goto a
bC:
	wY = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[13])))
	wZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m9 = *(*int32)(unsafe.Add(a, uint32(wZ)+72))
	if m9 == 0 {
		goto hs
	}
	w0 = m.T0[m9].(func(*base.Module, int32, int32) int32)(m, c, m8)
	a = m.M
	S = w0
ht:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = S
	cD = 1783
	if S == 0 {
		goto aI
	}
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = na
	nb = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[0])))
	fB = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[3])))
	w3 = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, w2, fB, w3)
	a = m.M
	if cE == na {
		goto hu
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < nc {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = nc + 1
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cE
	a0 = cE
hw:
	w7 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[18])))
	w8 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(w8)+72))
	if ng == 0 {
		goto hx
	}
	w9 = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, a0, nf)
	a = m.M
	T = w9
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = T
	if T == 0 {
		goto aI
	}
	nh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < nh {
		goto cC
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ni
	if ni != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cC:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = nj
	xb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	xc = m.G32
	if xb == xc {
		goto hz
	}
	dM = -2147483647
	aC = nj
	a1 = T
	dN = aS
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aC
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = xe
	U = Fn772(m, a1, dN, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = U
	if aC == 0 {
		goto aM
	}
	no = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < no {
		goto aM
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = np
	if np != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aM:
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < nr {
		goto cD
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ns
	if ns != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cD:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = nt
	if U == nt {
		V = nq
		W = cD
		goto f
	}
	xf = *(*int32)(unsafe.Add(a, uint32(S)+4))
	xg = m.G11
	if xf != xg {
		goto hA
	}
	nu = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if nu <= dO {
		goto cE
	}
	if dO <= nu>>1 {
		goto cE
	}
	nv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < nv {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = nv + 1
hB:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dO + 1
	xh = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(xh+dO<<2))) = U
F:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+328))
	nz = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < nz {
		goto cF
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = nA
	if nA != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	nB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < nB {
		goto cG
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = nC
	if nC != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cG:
	j = D
	goto cp
e7:
	wE = m.G5
	if s == wE {
		dL = 0
		goto ae
	}
	wF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	wG = m.G33
	if wF != wG {
		goto hC
	}
	wH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if wH != 1 {
		goto hD
	}
	cB = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fz = cB & 32
	mS = int32(uint32(cB)>>2) & 7
	if mS == 1 {
		goto hE
	}
	if mS != 2 {
		goto hF
	}
	if fz == 0 {
		goto hG
	}
	if cB&64 != 0 {
		goto hH
	}
	mT = 28
hI:
	wI = int32(*(*uint16)(unsafe.Add(a, uint32(s+mT))))
	cC = wI
G:
	if cC == 62 {
		mX = 2
		goto hJ
	}
hD:
	mX = 3
hJ:
	dL = base.B2i32(2 == mX)
	goto ae
hC:
	mY = 0
	wQ = m.Env.PyObject_RichCompare(m, s, mR, int32(2))
	a = m.M
	mZ = Fn963(m, wQ)
	a = m.M
	if mY <= mZ {
		dL = mZ
		goto ae
	}
	oR = 0
	oS = mQ
	oT = mY
	goto fa
hF:
	if fz == 0 {
		goto hK
	}
	if cB&64 != 0 {
		goto hL
	}
	mV = 28
hM:
	mW = s + mV
hN:
	wP = *(*int32)(unsafe.Add(a, uint32(mW)))
	cC = wP
	goto G
hG:
	wM = *(*int32)(unsafe.Add(a, uint32(s)+28))
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(wM))))
	cC = wN
	goto G
hE:
	if fz == 0 {
		goto hO
	}
	if cB&64 != 0 {
		goto hP
	}
	mU = 28
hQ:
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(s+mU))))
	cC = wJ
	goto G
hH:
	mT = 20
	goto hI
hO:
	wK = *(*int32)(unsafe.Add(a, uint32(s)+28))
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(wK))))
	cC = wL
	goto G
hP:
	mU = 20
	goto hQ
hK:
	wO = *(*int32)(unsafe.Add(a, uint32(s)+28))
	mW = wO
	goto hN
hL:
	mV = 20
	goto hM
e9:
	wW = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[10])))
	fA = m.T0[m4].(func(*base.Module, int32, int32) int32)(m, D, wX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fA
	if fA == 0 {
		V = cA
		W = 1781
		goto f
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < m6 {
		goto cH
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = m7
	if m7 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	j = fA
	goto cp
hs:
	w1 = m.Env.PyObject_GetAttr(m, c, m8)
	a = m.M
	S = w1
	goto ht
hu:
	nd = m.Env.PyErr_Occurred(m)
	a = m.M
	if nd == 0 {
		goto cI
	}
	w4 = m.G20
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	w6 = m.Env.PyErr_GivenExceptionMatches(m, nd, w5)
	a = m.M
	if w6 != 0 {
		goto hR
	}
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ne
	V = ne
	W = cD
	goto f
cI:
	fC = Fn783(m, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fC
	if fC == 0 {
		goto aI
	}
	a0 = fC
	goto hw
hR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cI
hx:
	xa = m.Env.PyObject_GetAttr(m, a0, nf)
	a = m.M
	T = xa
	goto hy
hz:
	bw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(T)+8))
	nk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < nk {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = nk + 1
hS:
	nl = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < nl {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = nl + 1
hT:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bx
	fD = 2
	fE = b + 344
	nm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nm {
		dM = fD
		aC = bw
		a1 = bx
		dN = fE
		goto aL
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nn
	if nn != 0 {
		dM = fD
		aC = bw
		a1 = bx
		dN = fE
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	dM = fD
	aC = bw
	a1 = bx
	dN = fE
	goto aL
hA:
	xj = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = S
	fF = 0
	dP = m.Env.PyObject_VectorcallMethod(m, xk, b+344, int32(-2147483646), fF)
	a = m.M
	if dP == fF {
		V = fF
		W = cD
		goto f
	}
	nx = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < nx {
		goto F
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ny
	if ny != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	goto F
cE:
	nw = 0
	xi = m.Env.PyList_Append(m, S, U)
	a = m.M
	if xi < nw {
		V = nw
		W = cD
		goto f
	}
	goto F
g7:
	nF = m.Env.PyErr_Occurred(m)
	a = m.M
	if nF == 0 {
		goto cJ
	}
	xn = m.G20
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	xp = m.Env.PyErr_GivenExceptionMatches(m, nF, xo)
	a = m.M
	if xp != 0 {
		goto hU
	}
	nG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nG
	e = j
	f = nG
	g = k
	h = 1785
	goto a
cJ:
	fI = Fn783(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fI
	if fI != 0 {
		a2 = fI
		goto g9
	}
	e = j
	f = 0
	g = k
	h = 1785
	goto a
hU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cJ
aN:
	e = j
	f = fZ
	g = k
	h = 1785
	goto a
ha:
	fK = 0
	fL = m.Env.PyObject_Call(m, a2, nH, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fL
	if fL == fK {
		fZ = fK
		goto aN
	}
	ah = fL
	goto hc
aJ:
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nK
	e = j
	f = nK
	g = k
	h = 1785
	goto a
hb:
	xu = m.Env.PyErr_Occurred(m)
	a = m.M
	if xu != 0 {
		goto aJ
	}
	xv = m.G1
	xw = m.G24
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	m.Env.PyErr_SetString(m, xx, xv+53532)
	a = m.M
	goto aJ
hd:
	xC = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	nR = 0
	dR = m.Env.PyObject_VectorcallMethod(m, xD, b+344, int32(-2147483646), nR)
	a = m.M
	if dR == nR {
		fZ = nN
		goto aN
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nS {
		goto D
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = nT
	if nT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	goto D
cr:
	nQ = 0
	xB = m.Env.PyList_Append(m, c, ah)
	a = m.M
	if xB < nQ {
		fZ = nQ
		goto aN
	}
	goto D
hf:
	nW = 0
	nX = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if nW <= nX {
		nY = nX
		goto hg
	}
	e = j
	f = nW
	g = k
	h = 1786
	goto a
hq:
	fY = 0
	be = oK
	bf = c
	ap = oN
	bg = a4
	bU = 1788
	aq = fY
	ar = fY
	as = fY
	goto j
hh:
	n1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n1 == 0 {
		goto cK
	}
	xK = m.G20
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = m.Env.PyErr_GivenExceptionMatches(m, n1, xL)
	a = m.M
	if xM != 0 {
		goto hV
	}
	n2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n2
	e = j
	f = n2
	g = k
	h = dS
	goto a
cK:
	fN = Fn783(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fN
	if fN == 0 {
		e = j
		f = cG
		g = k
		h = dS
		goto a
	}
	cI = fN
	goto hj
hV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cK
hk:
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	n9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < n9 {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = n9 + 1
hW:
	oa = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < oa {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = oa + 1
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bz
	fP = 2
	fQ = b + 344
	ob = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ob {
		a3 = bz
		cK = cJ
		dT = fP
		dU = fQ
		goto aK
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oc
	if oc != 0 {
		a3 = bz
		cK = cJ
		dT = fP
		dU = fQ
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	a3 = bz
	cK = cJ
	dT = fP
	dU = fQ
	goto aK
cL:
	m.Env.X_Py_Dealloc(m, oF)
	a = m.M
	cP = oG
	a4 = oH
	goto E
hp:
	oD = oq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = oD
	oE = b + 332
	if oD != 0 {
		cP = oE
		a4 = cO
		goto E
	}
	oF = x
	oG = oE
	oH = cO
	goto cL
hm:
	L = m.Env.PyObject_GetIter(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = L
	if L == 0 {
		e = j
		f = cL
		g = k
		h = aj
		goto a
	}
	or = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < or {
		goto cM
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = os
	if os != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cM:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fU
	x1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(x1)+112))
	bA = m.T0[fV].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bA
	if bA == fU {
		ou = fU
		goto hY
	}
	ot = m.T0[fV].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ot
	if ot != 0 {
		goto hZ
	}
	ou = 1
hY:
	ov = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ov {
		goto cN
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ow
	if ow != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cN:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fW
	x2 = Fn1035(m)
	a = m.M
	if x2 != 0 {
		e = j
		f = fW
		g = k
		h = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ou
	ox = m.G1
	if bA != 0 {
		goto h0
	}
	oy = 29282
h1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ox + oy
	x3 = m.G34
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x5 = m.Env.PyErr_Format(m, x4, ox+56102, b+80)
	a = m.M
	e = j
	f = fW
	g = k
	h = aj
	goto a
h2:
	cN = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cN
	oo = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < oo {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = oo + 1
h3:
	fT = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fT
	op = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < op {
		cO = cN
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = op + 1
	cO = cN
	goto cz
cy:
	if cM < 3 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	xU = m.G1
	xV = m.G34
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_Format(m, xW, xU+107363, b+48)
	a = m.M
	e = j
	f = cL
	g = k
	h = aj
	goto a
hl:
	ol = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ol == 2 {
		goto h2
	}
	cM = ol
	goto cy
h4:
	fS = 0
	if cM < fS {
		e = j
		f = fS
		g = k
		h = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	om = m.G1
	if cM == 1 {
		goto h5
	}
	on = 29282
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = om + on
	xY = m.G34
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	x0 = m.Env.PyErr_Format(m, xZ, om+56102, b+64)
	a = m.M
	e = j
	f = fS
	g = k
	h = aj
	goto a
h5:
	on = 107899
	goto h6
hZ:
	oz = 0
	x6 = m.T0[fV].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	x7 = Fn1038(m, x6, 2)
	a = m.M
	if x7 < oz {
		e = j
		f = oz
		g = k
		h = aj
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(L)))
	if oA <= 1073741823 {
		goto h7
	}
	cP = b + 324
	a4 = bA
	goto E
h0:
	oy = 107899
	goto h1
h7:
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = oB
	oC = b + 324
	if oB == 0 {
		oF = L
		oG = oC
		oH = bA
		goto cL
	}
	cP = oC
	a4 = bA
	goto E
hr:
	oO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oO {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = oO + 1
h8:
	*(*int32)(unsafe.Add(a, uint32(dX)+16)) = c
	oP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < oP {
		fX = dX
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = oP + 1
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	fX = x9
h9:
	*(*int32)(unsafe.Add(a, uint32(fX)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	c1 = fX
	c2 = a5
	c3 = c
	c4 = dW
	goto aZ
fr:
	bC = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bC
	pj = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < pj {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = pj + 1
ia:
	bD = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bD
	if bD == 0 {
		al = 0
		p = bC
		goto al
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < pk {
		al = bD
		p = bC
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = pk + 1
	al = bD
	p = bC
	goto al
cO:
	a6 = qi
	a7 = qj
	a8 = qk
	a9 = 0
	goto am
aO:
	qi = gk
	qj = gl
	qk = 0
	goto cO
cP:
	gk = 0
	gl = 1774
	goto aO
fs:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn == 0 {
		goto ib
	}
	yc = m.G20
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = m.Env.PyErr_GivenExceptionMatches(m, pn, yd)
	a = m.M
	if ye == 0 {
		goto cP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ib:
	po = Fn783(m, f4)
	a = m.M
	if po == 0 {
		goto cP
	}
	am = po
	goto bI
ft:
	yi = m.Env.PyObject_GetAttr(m, am, pp)
	a = m.M
	t = yi
	goto fu
fv:
	ps = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ps {
		goto cQ
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = pt
	if pt != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cQ:
	if p == t {
		d2 = 1
		goto aP
	}
	yj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	yk = *(*int32)(unsafe.Add(a, uint32(yj)+84))
	if -1 < yk {
		goto aQ
	}
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if yl&64 == 0 {
		goto aQ
	}
	ym = *(*int32)(unsafe.Add(a, uint32(t)+4))
	pu = *(*int32)(unsafe.Add(a, uint32(ym)+84))
	if -1 < pu {
		goto cR
	}
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if yn&64 == 0 {
		goto cR
	}
	pv = 1
	if p == t {
		cR = pv
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if f5 == 0 {
		goto ic
	}
	pw = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	if 1 <= pw {
		goto id
	}
	pA = 0
ie:
	d2 = pA
aP:
	pI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < pI {
		goto cS
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = pJ
	if pJ != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cS:
	if aK == 0 {
		goto cT
	}
	yw = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if yw == al {
		goto cT
	}
	yx = m.Env.PyException_SetTraceback(m, aK, al)
	a = m.M
cT:
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	*(*int32)(unsafe.Add(a, uint32(aW)+88)) = aK
	if d3 == 0 {
		goto aR
	}
	pK = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < pK {
		goto aR
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = pL
	if pL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
aR:
	if p == 0 {
		goto aS
	}
	pM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pM {
		goto aS
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pN
	if pN != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	if al == 0 {
		goto aT
	}
	pO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < pO {
		goto aT
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = pP
	if pP != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aT:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aL
	if d2 == aL {
		gk = aL
		gl = bB
		goto aO
	}
	d4 = m.G1
	Fn780(m, d4+44945, bB, d4+2244)
	a = m.M
	Fn941(m, aW, b+320, b+340, b+336)
	a = m.M
	yy = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[0])))
	gg = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[3])))
	yz = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, yy, gg, yz)
	a = m.M
	if cT == 0 {
		goto ig
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < pQ {
		an = cT
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = pQ + 1
	an = cT
cU:
	yD = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[4])))
	yE = *(*int32)(unsafe.Add(a, uint32(an)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(yE)+72))
	if pU == 0 {
		goto ih
	}
	yF = m.T0[pU].(func(*base.Module, int32, int32) int32)(m, an, pT)
	a = m.M
	N = yF
ii:
	if N != 0 {
		goto ij
	}
	qi = aL
	qj = 1775
	qk = an
	goto cO
aQ:
	yv = m.Env.PyErr_GivenExceptionMatches(m, p, t)
	a = m.M
	d2 = yv
	goto aP
cR:
	if pu&67108864 == 0 {
		goto aQ
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 1 <= f9 {
		goto ik
	}
	gf = 0
cV:
	d2 = gf
	goto aP
q:
	pA = cR
	goto ie
ic:
	f8 = p
il:
	if f8 == 0 {
		goto im
	}
	pz = *(*int32)(unsafe.Add(a, uint32(f8)+128))
	if pz != t {
		f8 = pz
		goto il
	}
	cR = pv
	goto q
id:
	f6 = f5 + 16
	f7 = pw + -1
in:
	px = *(*int32)(unsafe.Add(a, uint32(f6)))
	py = base.B2i32(px == t)
	if px == t {
		cR = py
		goto q
	}
	if f7 != 0 {
		f6 = f6 + 4
		f7 = f7 + -1
		goto in
	}
	cR = py
	goto q
im:
	yo = m.G23
	cR = base.B2i32(t == yo)
	goto q
ik:
	ga = t + 16
	pB = f9
io:
	yp = *(*int32)(unsafe.Add(a, uint32(ga)))
	if p == yp {
		goto ip
	}
	pC = pB + -1
	if pC != 0 {
		ga = ga + 4
		pB = pC
		goto io
	}
	gb = 0
iq:
	bE = *(*int32)(unsafe.Add(a, uint32(t+16+gb<<2)))
	yq = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	yr = *(*int32)(unsafe.Add(a, uint32(yq)+84))
	if -1 < yr {
		goto r
	}
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if ys&64 == 0 {
		goto r
	}
	d1 = 1
	if p == bE {
		cS = d1
		goto s
	}
	gc = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if gc == 0 {
		goto ir
	}
	pD = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	if pD < 1 {
		goto r
	}
	gd = gc + 16
	pE = pD
is:
	yt = *(*int32)(unsafe.Add(a, uint32(gd)))
	if yt == bE {
		cS = d1
		goto s
	}
	pF = pE + -1
	if pF == 0 {
		goto r
	}
	gd = gd + 4
	pE = pF
	goto is
ip:
	gf = 1
	goto cV
s:
	gf = cS
	goto cV
it:
	cS = 0
	goto s
r:
	pH = gb + 1
	if pH != f9 {
		gb = pH
		goto iq
	}
	goto it
ir:
	ge = p
iu:
	if ge == 0 {
		goto iv
	}
	pG = *(*int32)(unsafe.Add(a, uint32(ge)+128))
	if pG != bE {
		ge = pG
		goto iu
	}
	cS = d1
	goto s
iv:
	yu = m.G23
	if bE == yu {
		cS = d1
		goto s
	}
	goto r
i:
	gk = bH
	gl = 1775
	goto aO
ig:
	pR = m.Env.PyErr_Occurred(m)
	a = m.M
	if pR == 0 {
		goto iw
	}
	yA = m.G20
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	yC = m.Env.PyErr_GivenExceptionMatches(m, pR, yB)
	a = m.M
	if yC == 0 {
		bH = aL
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iw:
	pS = Fn783(m, gg)
	a = m.M
	if pS == 0 {
		bH = aL
		goto i
	}
	an = pS
	goto cU
ih:
	yG = m.Env.PyObject_GetAttr(m, an, pT)
	a = m.M
	N = yG
	goto ii
ij:
	pV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pV {
		goto cW
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = pW
	if pW != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cW:
	yH = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[20])))
	pX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < pX {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = pX + 1
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ak
	yI = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bF
	gh = 0
	aM = m.Env.PyObject_VectorcallMethod(m, yJ, b+344, int32(-2147483646), gh)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < pY {
		goto cX
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = pZ
	if pZ != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cX:
	p0 = 1776
	if aM == 0 {
		a6 = N
		a7 = p0
		a8 = 0
		a9 = gh
		goto am
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	yK = m.G33
	if p1 == yK {
		goto iy
	}
	yL = m.G5
	if aM != yL {
		p2 = m.G1
		yM = *(*int32)(unsafe.Add(a, uint32(p1)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = p2 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = yM
		yN = m.G16
		yO = *(*int32)(unsafe.Add(a, uint32(yN)))
		yP = m.Env.PyErr_Format(m, yO, p2+29047, b+32)
		a = m.M
		a6 = N
		a7 = p0
		a8 = aM
		a9 = gh
		goto am
	}
iy:
	yQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	yR = m.G32
	if yQ == yR {
		goto iz
	}
	cU = N
	bG = 0
	p7 = -2147483647
	p8 = aS
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bG
	cV = Fn772(m, cU, p8, p7)
	a = m.M
	if bG == 0 {
		goto aU
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < p9 {
		goto aU
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qa
	if qa != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aU:
	qb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < qb {
		goto cY
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = qc
	if qc != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cY:
	qd = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < qd {
		goto cZ
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = qe
	if qe != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
cZ:
	cW = 0
	if cV == cW {
		bH = cW
		goto i
	}
	qf = 0
	Fn815(m, cV, qf, qf)
	a = m.M
	qg = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < qg {
		bH = cW
		goto i
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = qh
	if qh != 0 {
		bH = cW
		goto i
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	bH = cW
	goto i
iz:
	gi = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	p3 = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < p3 {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = p3 + 1
iB:
	p4 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < p4 {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = p4 + 1
iC:
	p5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < p5 {
		goto c0
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = p6
	if p6 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
c0:
	cU = gi
	bG = gj
	p7 = 2
	p8 = b + 344
	goto iA
c1:
	E = rv
	F = 1762
	goto c
eG:
	gp = 0
	gq = m.Env.PyObject_Call(m, ba, qC, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gq
	if gq == gp {
		rv = gp
		goto c1
	}
	ao = gq
	goto eI
Y:
	qF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = qF
	E = qF
	F = 1762
	goto c
eH:
	yW = m.Env.PyErr_Occurred(m)
	a = m.M
	if yW != 0 {
		goto Y
	}
	yX = m.G1
	yY = m.G24
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)))
	m.Env.PyErr_SetString(m, yZ, yX+53532)
	a = m.M
	goto Y
eJ:
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	d8 = m.Env.PyObject_VectorcallMethod(m, y5, b+344, int32(-2147483646), int32(0))
	a = m.M
	if d8 != 0 {
		goto iD
	}
	gw = 0
	gx = 1762
	gy = gr
	goto bv
bt:
	qK = 0
	y3 = m.Env.PyList_Append(m, c, ao)
	a = m.M
	if y3 < qK {
		rv = qK
		goto c1
	}
	goto y
iD:
	qL = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < qL {
		goto y
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = qM
	if qM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	goto y
eL:
	y9 = m.Env.PyObject_GetAttr(m, c, qP)
	a = m.M
	Z = y9
	goto eM
eN:
	qR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = qR
	qS = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[0])))
	gs = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[3])))
	zb = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, za, gs, zb)
	a = m.M
	if cY == qR {
		goto iE
	}
	qT = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < qT {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = qT + 1
iF:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cY
	bb = cY
iG:
	zf = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[18])))
	zg = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(zg)+72))
	if qX == 0 {
		goto iH
	}
	zh = m.T0[qX].(func(*base.Module, int32, int32) int32)(m, bb, qW)
	a = m.M
	aa = zh
iI:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aa
	if aa == 0 {
		goto c2
	}
	qY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < qY {
		goto c3
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = qZ
	if qZ != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
c3:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = q0
	zj = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	zk = m.G32
	if zj == zk {
		goto iJ
	}
	cZ = aa
	q5 = b + 348
	bQ = q0
	q6 = -2147483647
iK:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bQ
	zl = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = zm
	ab = Fn772(m, cZ, q5, q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ab
	if bQ == 0 {
		goto aV
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < q7 {
		goto aV
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = q8
	if q8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aV:
	q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = q9
	ra = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ra {
		goto c4
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = rb
	if rb != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
c4:
	rc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = rc
	if ab == rc {
		E = q9
		F = bP
		goto c
	}
	zn = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	zo = m.G11
	if zn != zo {
		goto iL
	}
	rd = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if rd <= eb {
		goto c5
	}
	if eb <= rd>>1 {
		goto c5
	}
	re = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < re {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = re + 1
iM:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = eb + 1
	zp = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(zp+eb<<2))) = ab
H:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ri = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < ri {
		goto c6
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = rj
	if rj != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	rk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < rk {
		goto c7
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = rl
	if rl != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
c7:
	rm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+56))
	if rn == 0 {
		goto iN
	}
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+4))
	if ro != 0 {
		goto iO
	}
iN:
	zt = *(*int32)(unsafe.Add(a, uint32(rm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = zt
	zu = m.G1
	zv = m.G16
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	zx = m.Env.PyErr_Format(m, zw, zu+72199, b+256)
	a = m.M
	rp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = rp
	E = rp
	F = 1765
	goto c
c2:
	E = 0
	F = bP
	goto c
iE:
	qU = m.Env.PyErr_Occurred(m)
	a = m.M
	if qU == 0 {
		goto c8
	}
	zc = m.G20
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	ze = m.Env.PyErr_GivenExceptionMatches(m, qU, zd)
	a = m.M
	if ze != 0 {
		goto iP
	}
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = qV
	E = qV
	F = bP
	goto c
c8:
	gt = Fn783(m, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gt
	if gt == 0 {
		goto c2
	}
	bb = gt
	goto iG
iP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c8
iH:
	zi = m.Env.PyObject_GetAttr(m, bb, qW)
	a = m.M
	aa = zi
	goto iI
iJ:
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	q1 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < q1 {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = q1 + 1
iQ:
	q2 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < q2 {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = q2 + 1
iR:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ea
	q3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < q3 {
		goto c9
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = q4
	if q4 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
c9:
	cZ = ea
	q5 = b + 344
	bQ = d9
	q6 = 2
	goto iK
iL:
	zr = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = Z
	gu = 0
	ec = m.Env.PyObject_VectorcallMethod(m, zs, b+344, int32(-2147483646), gu)
	a = m.M
	if ec == gu {
		E = gu
		F = bP
		goto c
	}
	rg = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < rg {
		goto H
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = rh
	if rh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	goto H
c5:
	rf = 0
	zq = m.Env.PyList_Append(m, Z, ab)
	a = m.M
	if zq < rf {
		E = rf
		F = bP
		goto c
	}
	goto H
iO:
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[10])))
	aN = m.T0[ro].(func(*base.Module, int32, int32) int32)(m, l, zz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aN
	rq = 0
	if aN == 0 {
		E = rq
		F = 1765
		goto c
	}
	rr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < rr {
		goto da
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = rs
	if rs != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
da:
	bR = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bR
	if bR == 0 {
		e = aN
		f = rq
		g = d
		h = 1766
		goto a
	}
	rt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rt {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = rt + 1
iS:
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = c
	ru = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ru {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ru + 1
iT:
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	if c != 0 {
		c1 = bR
		c2 = aN
		c3 = c
		c4 = d
		goto aZ
	}
	c5 = bR
	aP = aN
	aQ = d
	goto t
dA:
	zD = m.Env.PyObject_GetAttr(m, bc, rx)
	a = m.M
	ac = zD
	goto dB
dC:
	rz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < rz {
		goto db
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = rA
	if rA != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
db:
	zE = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bd
	rB = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < rB {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = rB + 1
iU:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = i
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bd
	gB = 0
	aO = m.Env.PyObject_VectorcallMethod(m, zG, b+344, int32(-2147483646), gB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aO
	rC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < rC {
		goto dc
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = rD
	if rD != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	if aO == 0 {
		e = i
		f = gB
		g = d
		h = 1756
		goto a
	}
	rE = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	zH = m.G33
	if rE == zH {
		goto iV
	}
	zI = m.G5
	if aO != zI {
		rF = m.G1
		zJ = *(*int32)(unsafe.Add(a, uint32(rE)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = rF + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = zJ
		zK = m.G16
		zL = *(*int32)(unsafe.Add(a, uint32(zK)))
		zM = m.Env.PyErr_Format(m, zL, rF+29047, b)
		a = m.M
		e = i
		f = gB
		g = d
		h = 1756
		goto a
	}
iV:
	zN = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	zO = m.G32
	if zN == zO {
		goto iW
	}
	c0 = ac
	bS = 0
	rK = b + 348
	rL = -2147483647
iX:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bS
	bT = Fn772(m, c0, rK, rL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bT
	if bS == 0 {
		goto aW
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < rM {
		goto aW
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = rN
	if rN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	rO = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < rO {
		goto dd
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = rP
	if rP != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	rQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < rQ {
		goto de
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = rR
	if rR != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
de:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gC
	if bT == gC {
		e = i
		f = gC
		g = d
		h = gA
		goto a
	}
	gD = 0
	Fn815(m, bT, gD, gD)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < rS {
		goto df
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = rT
	if rT != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	e = i
	f = gD
	g = d
	h = gA
	goto a
iW:
	ed = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	rG = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < rG {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = rG + 1
iY:
	rH = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < rH {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = rH + 1
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ee
	rI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < rI {
		goto dg
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = rJ
	if rJ != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dg:
	c0 = ee
	bS = ed
	rK = b + 344
	rL = 2
	goto iX
}
func Fn7981(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, f, a, d int32
	c = m.Env.PyDict_GetItemWithError(m, l0, l1)
	b = m.M
	if c != 0 {
		a = c
		goto a
	}
	e = m.G5
	f = m.Env.PyErr_Occurred(m)
	b = m.M
	if f == 0 {
		a = e
		goto a
	}
	return 0
a:
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
b:
	return a
}
func Fn10089(m *base.Module, l0 int32) int32 {
	a := m.M
	var dN, EW, b, EX, kw, EY, EZ, E0, kx, ky, fp, do, kz, kA, kB, kC int32
	var kD, kE, ge, E1, E2, E3, E4, gf, gg, kF, E5, gh, E6, gi, E7, kG int32
	var gj, kH, kI, gk, kJ, kK, gl, ai, dO, kL, kM, gm, E8, E9, dp, fq int32
	var cv, Fa, Fb, kN, kO, Fc, kP, kQ, gn, dP, Fd, Fe, gp, gq, fr, gr int32
	var fs, ft, gs, gt, fu, gu, Ff, Fg, kR, kS, fv, Fh, fw, kT, kU, Fi int32
	var kV, kW, gv, fx, kX, Fj, kY, kZ, gw, k0, k1, k2, k3, k4, gx, Fk int32
	var Fl, Fm, k5, Fn, dQ, fy, gy, Fo, Fp, Fq, Fr, Fs, gz, Ft, k6, dq int32
	var k7, k8, Fu, dR, dS, k9, la, lb, lc, ld, Fv, le, Fw, Fx, Fy, Fz int32
	var lf, dT, lg, lh, li, lj, FA, FB, lk, FC, FD, gA, ll, FE, lm, FF int32
	var FG, FH, ln, gB, FI, FJ, FK, FL, gC, FM, FN, lo, lp, FO, FP, lq int32
	var FQ, lr, FR, ls, FS, FT, lt, lu, FU, lv, FV, lw, FW, lx, FX, ly int32
	var FY, lz, FZ, gD, F0, F1, cw, lA, lB, F2, F3, F4, lC, lD, gE, F5 int32
	var F6, cx, lE, lF, F7, F8, F9, lG, lH, gF, Ga, Gb, cy, lI, lJ, Gc int32
	var Gd, Ge, lK, lL, gG, Gf, Gg, cz, lM, lN, Gh, Gi, Gj, lO, lP, gH int32
	var Gk, Gl, cA, lQ, lR, Gm, Gn, Go, lS, lT, gI, Gp, Gq, cB, lU, lV int32
	var Gr, Gs, Gt, lW, lX, gJ, Gu, Gv, cC, lY, lZ, Gw, Gx, Gy, l1, l2 int32
	var gK, Gz, GA, cD, l3, l4, GB, GC, GD, l5, l6, gL, GE, GF, cE, l7 int32
	var l8, GG, GH, GI, l9, ma, mb, GJ, au, GK, br, gM, GL, mc, gN, md int32
	var me, GM, GN, GO, gO, mf, mg, mh, mi, mj, O, GP, GQ, GR, GS, GT int32
	var GU, GV, GW, GX, GY, GZ, Ha, Hb, Hc, Hd, He, Hf, Hg, dr, mk, ml int32
	var Hh, Hi, Hj, mm, mn, mo, gP, Hk, Hl, Hm, Hn, mp, gQ, Ho, Hp, Hq int32
	var Hr, mq, gR, Hs, Ht, Hu, Hv, mr, gS, Hw, Hx, Hy, Hz, ms, gT, HA int32
	var HB, HC, HD, fz, gU, HE, HF, HG, HH, HI, aC, mt, mu, fA, HJ, HK int32
	var bs, mv, mw, mx, HL, my, HM, mz, HN, HO, aU, mA, mB, HP, mC, HQ int32
	var mD, HR, HS, ds, mE, mF, HT, HU, HV, mG, fB, HW, mH, mI, mJ, mK int32
	var mL, mM, fC, bt, fD, HX, HY, bu, HZ, mN, H0, mO, H1, H2, gV, mP int32
	var mQ, H3, mR, gW, H4, mS, H5, H6, bv, mT, gX, mU, mV, gY, H7, mW int32
	var H8, H9, Ia, Ib, Ic, Id, mX, mY, mZ, Ie, If, cF, gZ, m0, Ig, m1 int32
	var g0, g1, m2, m3, Ih, Ii, dU, m4, Ij, m5, Ik, m6, Il, Im, fE, In int32
	var Io, Ip, g2, m7, m8, m9, na, nb, g3, Iq, nc, nd, ne, nf, Ir, Is int32
	var It, ng, nh, ni, fF, g4, Iu, Iv, Iw, Ix, nj, g5, Iy, Iz, IA, IB int32
	var nk, g6, IC, ID, IE, IF, g7, g8, IG, IH, II, IJ, IK, IL, dV, IM int32
	var nl, IN, nm, IO, IP, dt, g9, ha, nn, no, fG, IQ, IR, bw, np, nq int32
	var IS, nr, IT, ns, IU, IV, cG, nt, nu, nv, nw, IW, IX, IY, nx, ny int32
	var IZ, I0, bx, I1, nz, I2, nA, I3, I4, hb, nB, nC, nD, I5, I6, I7 int32
	var by, hc, nE, nF, I8, nG, I9, nH, Ja, Jb, hd, nI, nJ, nK, cH, nL int32
	var Jc, Jd, Je, Jf, he, nM, nN, nO, Jg, Jh, bz, Ji, nP, Jj, nQ, Jk int32
	var Jl, du, nR, nS, hf, Jm, Jn, nT, nU, nV, Jo, hg, nW, nX, Jp, Jq int32
	var Jr, hh, nY, nZ, n0, fH, Js, Jt, bA, Ju, n1, Jv, n2, Jw, Jx, dv int32
	var n3, n4, hi, Jy, Jz, n5, n6, n7, JA, hj, dW, n8, JB, JC, JD, hk int32
	var n9, oa, hl, hm, fI, fJ, JE, JF, JG, JH, ob, JI, JJ, JK, JL, oc int32
	var JM, JN, JO, dX, od, JP, JQ, JR, JS, hn, oe, of, og, dY, JT, JU int32
	var JV, JW, ho, JX, JY, oh, hp, oi, JZ, oj, ok, ol, J0, J1, J2, hq int32
	var om, on, oo, hr, hs, op, J3, J4, J5, oq, or, J6, J7, J8, J9, ht int32
	var dZ, Ka, Kb, Kc, Kd, bB, Ke, hu, os, hv, ot, ou, hw, ov, Kf, Kg int32
	var Kh, ow, ox, Ki, Kj, bC, Kk, oy, Kl, oz, Km, Kn, hx, oA, oB, Ko int32
	var oC, hy, Kp, oD, Kq, Kr, cI, hz, oE, oF, fK, oG, oH, oI, oJ, cJ int32
	var oK, av, oL, oM, dw, aV, oN, oO, oP, oQ, Ks, aD, hA, oR, Kt, Ku int32
	var Kv, fL, oS, oT, fM, d0, Kw, Kx, Ky, Kz, hB, KA, KB, KC, KD, oU int32
	var oV, KE, KF, oW, oX, hC, oY, oZ, hD, KG, KH, hE, KI, o0, o1, KJ int32
	var KK, KL, KM, hF, o2, o3, o4, o5, o6, o7, o8, o9, pa, d1, KN, KO int32
	var KP, KQ, cK, KR, pb, pc, KS, KT, KU, pd, pe, pf, d2, KV, KW, KX int32
	var KY, aK, KZ, fN, K0, K1, pg, K2, K3, ph, K4, K5, pi, pj, K6, K7 int32
	var K8, pk, pl, pm, d3, K9, La, Lb, Lc, aL, Ld, fO, Le, Lf, pn, Lg int32
	var Lh, po, Li, Lj, pp, pq, Lk, Ll, Lm, pr, ps, pt, Ln, Lo, bD, hG int32
	var Lp, pu, Lq, pv, Lr, Ls, cL, pw, px, py, S, pz, pA, pB, q, pC int32
	var pD, aW, r, pE, hH, pF, pG, Lt, hI, pH, Lu, Lv, pI, pJ, pK, s int32
	var pL, hJ, d4, Lw, Lx, Ly, Lz, aX, LA, LB, hK, pM, hL, LC, LD, LE int32
	var pN, LF, LG, pO, pP, pQ, pR, pS, hM, d5, LH, LI, LJ, LK, bE, LL int32
	var hN, LM, LN, LO, pT, LP, LQ, pU, pV, pW, pX, hO, bF, pY, pZ, LR int32
	var LS, LT, LU, hP, d6, LV, LW, LX, LY, aY, LZ, d7, hQ, L0, L3, L4 int32
	var p0, L6, Ma, p1, p2, p3, p4, hR, d8, Mb, Mc, Md, Me, bG, Mf, hS int32
	var Mg, Mh, Mi, p5, Mj, Mk, p6, p7, p8, p9, hT, d9, Ml, Mm, Mn, Mo int32
	var bH, Mp, hU, Mq, Mr, Ms, qa, Mt, Mu, qb, qc, qd, qe, hV, ea, Mv int32
	var Mw, Mx, My, aZ, Mz, MA, hW, MB, MC, MD, qf, ME, MF, qg, qh, qi int32
	var qj, hX, eb, MG, MH, MI, MJ, a0, MK, ML, hY, MM, MN, MO, qk, MP int32
	var MQ, ql, qm, qn, qo, hZ, ec, MR, MS, MT, MU, bI, MV, h0, MW, MX int32
	var MY, qp, MZ, M0, qq, qr, qs, qt, h1, ed, M1, M2, M3, M4, bJ, M5 int32
	var h2, M6, M7, M8, qu, M9, Na, qv, qw, qx, qy, h3, ee, Nb, Nc, Nd int32
	var Ne, a1, Nf, Ng, h4, qz, h5, Nh, Ni, Nj, qA, Nk, Nl, qB, qC, qD int32
	var qE, ef, qF, Nm, Nn, No, Np, bK, Nq, h6, Nr, Ns, Nt, qG, Nu, Nv int32
	var qH, qI, qJ, qK, eg, qL, Nw, Nx, Ny, Nz, bL, NA, h7, NB, NC, ND int32
	var qM, NE, NF, qN, qO, qP, qQ, eh, qR, NG, NH, NI, NJ, bM, NK, h8 int32
	var NL, NM, NN, qS, NO, NP, qT, qU, qV, qW, ei, qX, NQ, NR, NS, NT int32
	var bN, NU, h9, NV, NW, NX, qY, NY, NZ, qZ, q0, q1, q2, ej, q3, N0 int32
	var N1, N2, N3, a2, N4, N5, ia, q4, ib, N6, N7, N8, q5, N9, Oa, q6 int32
	var q7, q8, q9, ek, ra, Ob, Oc, Od, Oe, bO, Of, ic, Og, Oh, Oi, rb int32
	var Oj, Ok, rc, rd, re, rf, el, rg, Ol, Om, On, Oo, bP, Op, id, Oq int32
	var Or, Os, rh, Ot, Ou, ri, rj, rk, rl, em, rm, Ov, Ow, Ox, Oy, bQ int32
	var Oz, ie, OA, OB, OC, rn, OD, OE, ro, rp, rq, rr, en, rs, OF, OG int32
	var OH, OI, a3, OJ, OK, ig, rt, ih, OL, OM, ON, ru, OO, OP, rv, rw int32
	var rx, ry, eo, rz, OQ, OR, OS, OT, a4, OU, OV, ii, rA, ij, OW, OX int32
	var OY, rB, OZ, O0, rC, rD, rE, rF, ep, rG, O1, O2, O3, O4, aM, O5 int32
	var O6, O7, ik, rH, il, O8, O9, Pa, rI, Pb, Pc, rJ, rK, rL, rM, eq int32
	var rN, Pd, Pe, Pf, Pg, bR, Ph, im, Pi, Pj, Pk, rO, Pl, Pm, rP, rQ int32
	var rR, rS, er, rT, Pn, Po, Pp, Pq, bS, Pr, in, Ps, Pt, Pu, rU, Pv int32
	var Pw, rV, rW, rX, rY, es, rZ, Px, Py, Pz, PA, bT, PB, io, PC, PD int32
	var PE, r0, PF, PG, r1, r2, r3, r4, et, r5, PH, PI, PJ, PK, a5, PL int32
	var PM, ip, r6, iq, PN, PO, PP, r7, PQ, PR, r8, r9, sa, sb, eu, sc int32
	var PS, PT, PU, PV, bU, PW, ir, PX, PY, PZ, sd, P0, P1, se, sf, sg int32
	var sh, ev, si, P2, P3, P4, P5, bV, P6, is, P7, P8, P9, sj, Qa, Qb int32
	var sk, sl, sm, sn, ew, so, Qc, Qd, Qe, Qf, bW, Qg, it, Qh, Qi, Qj int32
	var sp, Qk, Ql, sq, sr, ss, st, ex, su, Qm, Qn, Qo, Qp, bX, Qq, iu int32
	var Qr, Qs, Qt, sv, Qu, Qv, sw, sx, sy, sz, ey, sA, Qw, Qx, Qy, Qz int32
	var bY, QA, iv, QB, QC, QD, sB, QE, QF, sC, sD, sE, QG, QH, QI, bZ int32
	var sF, QJ, sG, sH, sI, QK, QL, QM, sJ, sK, sL, iw, sM, sN, sO, sP int32
	var sQ, sR, sS, ez, QN, QO, QP, QQ, cM, QR, sT, QS, QT, QU, sU, sV int32
	var sW, ix, QV, sX, QW, c, iy, QX, QY, sY, sZ, s0, QZ, Q0, s1, s2 int32
	var Q1, Q2, s3, s4, s5, Q3, Q4, s6, iz, Q5, Q6, cN, Q7, Q8, Q9, s7 int32
	var Ra, Rb, s8, s9, ta, tb, Rc, Rd, cO, Re, Rf, Rg, tc, Rh, Ri, td int32
	var te, tf, tg, Rj, Rk, th, ti, tj, Rl, Rm, tk, tl, Rn, Ro, tm, tn int32
	var to, Rp, Rq, tp, tq, iA, eA, Rr, Rs, Rt, Ru, dx, iB, Rv, Rw, Rx int32
	var Ry, tr, cP, Rz, ts, tt, iC, RA, RB, RC, tu, RD, RE, tv, tw, tx int32
	var ty, iD, eB, RF, RG, RH, RI, iE, tz, RJ, tA, RK, RL, RM, cQ, iF int32
	var tB, tC, tD, RN, RO, RP, tE, RQ, RR, tF, tG, tH, tI, tJ, t, eC int32
	var RS, RT, RU, RV, ab, RW, RX, RY, tK, tL, fP, RZ, R0, eD, R1, tM int32
	var R2, tN, R3, R4, iG, iH, tO, tP, R5, R6, R7, R8, R9, tQ, Sa, Sb int32
	var tR, tS, tT, tU, eE, Sc, Sd, Se, Sf, a6, Sg, Sh, iI, tV, Si, Sj int32
	var Sk, tW, Sl, Sm, tX, tY, tZ, t0, t1, eF, Sn, So, Sp, Sq, b0, Sr int32
	var Ss, St, Su, t2, Sv, Sw, t3, t4, t5, t6, t7, eG, Sx, Sy, Sz, SA int32
	var b1, SB, SC, SD, SE, t8, SF, SG, t9, ua, ub, uc, ud, eH, SH, SI int32
	var SJ, SK, b2, SL, SM, SN, SO, ue, SP, SQ, uf, ug, uh, ui, uj, eI int32
	var SR, SS, ST, SU, b3, SV, SW, SX, SY, uk, SZ, S0, ul, um, un, uo int32
	var up, eJ, S1, S2, S3, S4, b4, S5, S6, S7, S8, uq, S9, Ta, ur, us int32
	var ut, uu, uv, eK, Tb, Tc, Td, Te, b5, Tf, Tg, Th, Ti, uw, Tj, Tk int32
	var ux, uy, uz, uA, uB, eL, Tl, Tm, Tn, To, b6, Tp, Tq, Tr, Ts, uC int32
	var Tt, Tu, uD, uE, uF, uG, uH, eM, Tv, Tw, Tx, Ty, b7, Tz, TA, TB int32
	var TC, uI, TD, TE, uJ, uK, uL, uM, uN, eN, TF, TG, TH, TI, b8, TJ int32
	var TK, TL, TM, uO, TN, TO, uP, uQ, uR, uS, uT, eO, TP, TQ, TR, TS int32
	var b9, TT, TU, TV, TW, uU, TX, TY, uV, uW, uX, uY, uZ, eP, TZ, T1 int32
	var T2, T3, a7, T4, T5, iJ, u0, T6, T7, T8, u1, T9, Ua, u2, u3, u4 int32
	var u5, u6, eQ, Ub, Uc, Ud, Ue, a8, Uf, Ug, iK, u7, Uh, Ui, Uj, u8 int32
	var Uk, Ul, u9, va, vb, vc, vd, eR, Um, Un, Uo, Up, ca, Uq, Ur, Us int32
	var Ut, ve, Uu, Uv, vf, vg, vh, vi, vj, eS, Uw, Ux, Uy, Uz, cb, UA int32
	var UB, UC, UD, vk, UE, UF, vl, vm, vn, vo, vp, eT, UG, UH, UI, UJ int32
	var cc, UK, UL, UM, UN, vq, UO, UP, vr, vs, vt, vu, vv, eU, UQ, UR int32
	var US, UT, cd, UU, UV, UW, UX, vw, UY, UZ, vx, vy, vz, vA, vB, eV int32
	var U0, U1, U2, U3, ce, U4, U5, U6, U7, vC, U8, U9, vD, vE, vF, vG int32
	var a9, vH, Va, Vb, Vc, Vd, eW, vI, Ve, Vf, Vg, Vh, aN, Vi, Vj, iL int32
	var vJ, eX, Vk, Vl, Vm, vK, Vn, Vo, vL, vM, vN, vO, eY, Vp, Vq, Vr int32
	var Vs, aw, iM, Vt, Vu, Vv, vP, vQ, vR, Vw, Vx, Vy, Vz, VA, vS, VB int32
	var VC, vT, vU, vV, vW, eZ, VD, VE, VF, VG, cf, iN, VH, VI, VJ, VK int32
	var vX, VL, VM, vY, vZ, v0, v1, e0, VN, VO, VP, VQ, cg, iO, VR, VS int32
	var VT, VU, v2, VV, VW, v3, v4, v5, v6, v7, VX, VY, VZ, cR, v8, v9 int32
	var wa, wb, wc, V0, wd, V1, V2, V3, we, wf, wg, wh, wi, dy, fQ, V4 int32
	var V5, dz, wj, V6, V7, V8, wk, wl, ba, V9, Wa, dA, Q, wm, wn, wo int32
	var wp, Z, wq, wr, ax, iP, ws, Wb, Wc, iQ, Wd, We, wt, wu, ac, Wf int32
	var Wg, cS, iR, Wh, Wi, Wj, wv, Wk, Wl, ww, wx, wy, e1, Wm, Wn, Wo int32
	var Wp, ay, Wq, Wr, Ws, wz, wA, Wt, Wu, ch, Wv, wB, Ww, wC, Wx, Wy int32
	var iS, wD, wE, Wz, WA, iT, WB, WC, WD, wF, WE, WF, wG, wH, wI, e2 int32
	var WG, WH, WI, WJ, bb, WK, WL, iU, WM, WN, WO, wJ, WP, WQ, wK, wL int32
	var wM, WR, WS, WT, ci, cT, cU, WU, wN, wO, wP, wQ, WV, WW, WX, wR int32
	var wS, iV, wT, wU, wV, wW, wX, wY, wZ, iW, WY, WZ, dB, W0, W1, W2 int32
	var w0, w1, W3, iX, W4, W5, W6, W7, W8, w2, fR, w3, w4, w5, W9, Xa int32
	var Xb, Xc, Xd, iY, T, w6, w7, fS, w8, w9, Xe, aO, xa, Xf, xb, Xg int32
	var xc, bc, Xh, Xi, Xj, xd, xe, Xk, Xl, Xm, cV, xf, Xn, xg, xh, Xo int32
	var Xp, Xq, xi, xj, xk, xl, xm, xn, iZ, xo, xp, Xr, Xs, i0, xq, ad int32
	var xr, i1, xs, xt, xu, Xt, xv, aj, xw, xx, xy, i2, xz, xA, xB, i3 int32
	var xC, xD, xE, xF, Xu, bd, xG, Xv, Xw, xH, xI, Xx, xJ, Xy, Xz, cW int32
	var XA, xK, XB, XC, XD, xL, xM, xN, xO, i4, xP, xQ, xR, xS, xT, XE int32
	var XF, dC, xU, xV, xW, xX, cX, xY, xZ, aE, x0, x1, i5, cj, x2, x3 int32
	var x4, XG, cY, i6, XH, XI, XJ, fT, x5, x6, x7, XK, XL, i7, XM, x8 int32
	var XN, XO, XP, XQ, i8, x9, ya, yb, yc, yd, ye, yf, yg, XR, XS, dD int32
	var yh, U, yi, yj, yk, ak, yl, ym, yn, aP, yo, yp, yq, XT, yr, i9 int32
	var ja, XU, XV, ys, yt, e3, XW, XX, XY, XZ, ck, X0, jb, X1, X2, X3 int32
	var yu, X4, X5, yv, yw, yx, X6, X7, X8, cZ, X9, yy, Ya, Yb, Yc, yz int32
	var yA, jc, yB, yC, yD, yE, yF, yG, Yd, Ye, dE, yH, jd, V, yI, yJ int32
	var yK, yL, yM, yN, yO, yP, fU, yQ, yR, Yf, aQ, yS, Yg, yT, Yh, yU int32
	var be, Yi, Yj, Yk, yV, yW, Yl, Ym, Yn, c0, yX, Yo, yY, yZ, Yp, Yq int32
	var Yr, y0, y1, y2, y3, y4, y5, je, y6, y7, Ys, Yt, jf, y8, ae, y9 int32
	var jg, za, zb, zc, Yu, zd, al, ze, zf, zg, jh, zh, zi, zj, ji, zk int32
	var zl, zm, zn, Yv, bf, zo, Yw, Yx, zp, zq, Yy, zr, Yz, YA, c1, YB int32
	var zs, YC, YD, YE, zt, zu, zv, zw, jj, zx, zy, zz, zA, zB, YF, YG int32
	var dF, zC, zD, zE, zF, c2, zG, zH, aa, zI, zJ, jk, az, zK, zL, YH int32
	var I, jl, YI, YJ, YK, fV, zM, zN, jm, e4, YL, YM, YN, YO, jn, YP int32
	var YQ, YR, jo, zO, YS, YT, YU, zP, zQ, YV, YW, zR, jp, zS, zT, jq int32
	var e5, YX, YY, YZ, Y0, jr, Y1, Y2, Y3, Y4, zU, zV, Y5, Y6, zW, js int32
	var zX, zY, zZ, z0, z1, jt, Y7, z2, Y8, Y9, e6, z3, Za, Zb, Zc, z4 int32
	var Zd, Ze, z5, z6, ju, z7, z8, z9, Zf, Zg, jv, Zh, Aa, Zi, Zj, Zk int32
	var Zl, jw, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Zm, Zn, dG, Aj, W, Ak int32
	var Al, Am, aA, An, Ao, Ap, bg, Aq, Ar, As, Zo, At, jx, jy, Zp, Zq int32
	var Au, Av, Zr, Zs, Zt, c3, Zu, Aw, Zv, Zw, Zx, Ax, Ay, jz, Az, AA int32
	var AB, AC, AD, AE, Zy, Zz, dH, AF, jA, X, AG, AH, AI, AJ, AK, AL int32
	var AM, AN, fW, AO, AP, ZA, aR, AQ, ZB, AR, ZC, AS, bh, ZD, ZE, ZF int32
	var AT, AU, ZG, ZH, ZI, c4, AV, ZJ, AW, AX, ZK, ZL, ZM, AY, AZ, A0 int32
	var A1, A2, A3, jB, A4, A5, ZN, ZO, jC, A6, af, A7, jD, A8, A9, Ba int32
	var ZP, Bb, am, Bc, Bd, Be, jE, Bf, Bg, Bh, jF, Bi, Bj, Bk, Bl, ZQ int32
	var bi, Bm, ZR, ZS, Bn, Bo, ZT, Bp, ZU, ZV, c5, ZW, Bq, ZX, ZY, ZZ int32
	var Br, Bs, Bt, Bu, jG, Bv, Bw, Bx, By, Bz, Z0, Z1, dI, BA, BB, BC int32
	var BD, c6, BE, BF, aF, BG, BH, jH, cl, BI, BJ, BK, Z2, c7, jI, Z3 int32
	var Z4, Z5, fX, BL, BM, BN, Z6, Z7, jJ, Z8, BO, Z9, aaa, aab, aac, jK int32
	var BP, BQ, BR, BS, BT, BU, BV, BW, aad, aae, dJ, BX, Y, BY, BZ, B0 int32
	var an, B1, B2, B3, aS, B4, B5, B6, aaf, B7, jL, jM, aag, aah, B8, B9 int32
	var e7, aai, aaj, aak, aal, cm, aam, jN, aan, aao, aap, Ca, aaq, aar, Cb, Cc int32
	var Cd, aas, aat, aau, c8, jO, aav, Ce, aaw, aax, aay, Cf, Cg, jP, Ch, Ci int32
	var Cj, Ck, Cl, Cm, aaz, aaA, dK, Cn, jQ, R, Co, Cp, Cq, Cr, fY, jR int32
	var Cs, Ct, aaB, aT, Cu, aaC, Cv, aaD, Cw, aB, aaE, aaF, aaG, Cx, Cy, Cz int32
	var e8, aaH, aaI, aaJ, aaK, cn, aaL, aaM, aaN, aaO, CA, aaP, aaQ, CB, CC, CD int32
	var CE, aaR, aaS, aaT, c9, aaU, CF, CG, aaV, aaW, aaX, CH, CI, CJ, CK, CL int32
	var CM, jS, CN, CO, aaY, aaZ, jT, aa0, aa1, ag, CP, jU, CQ, CR, CS, aa2 int32
	var CT, ah, CU, CV, CW, jV, CX, CY, CZ, jW, C0, C1, C2, C3, aa3, ao int32
	var C4, aa4, aa5, C5, C6, C7, e9, aa6, aa7, aa8, aa9, co, aba, abb, abc, abd int32
	var C8, abe, abf, C9, Da, Db, abg, Dc, abh, abi, da, abj, Dd, abk, abl, abm int32
	var De, Df, Dg, Dh, jX, Di, Dj, Dk, Dl, abn, abo, dL, Dm, abp, abq, abr int32
	var Dn, Do, dM, Dp, Dq, Dr, abs, abt, abu, Ds, Dt, Du, jY, Dv, Dw, Dx int32
	var Dy, Dz, DA, DB, DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL, DM, DN int32
	var DO, jZ, j0, db, dc, DP, j1, fZ, j2, j3, j4, DQ, DR, DS, DT, DU int32
	var DV, DW, DX, DY, DZ, D0, j5, j6, j7, j8, D1, dd, de, df, dg, dh int32
	var di, abv, abw, abx, D2, fa, fb, fc, j9, ka, kb, D3, E, F, G, H int32
	var D4, y, z, A, D5, D6, D7, D8, J, D9, bj, bk, Ea, Eb, Ec, Ed int32
	var Ee, Ef, kc, Eg, Eh, Ei, kd, Ej, Ek, El, Em, En, Eo, Ep, ke, fd int32
	var fe, Eq, kf, kg, ff, fg, fh, Er, kh, f0, f1, f2, f3, Es, Et, Eu int32
	var Ev, bl, bm, Ew, ki, aby, Ex, Ey, kj, kk, kl, km, kn, ko, bn, bo int32
	var bp, K, L, N, u, v, w, x, Ez, d, e, f, g, h, i, EA int32
	var EB, ap, fi, fj, kp, kq, kr, EC, abz, abA, abB, ks, ED, EE, EF, f4 int32
	var f5, aq, ar, B, C, D, aG, aH, aI, aJ, EG, j, k, l, n, o int32
	var p, f6, EH, EI, cp, cq, cr, cs, ct, cu, EJ, EK, fk, fl, fm, fn int32
	var fo, f7, f8, f9, ga, gb, gc, EL, EM, dj, dk, dl, dm, dn, EN, EO int32
	var EP, EQ, as, P, at, abC, ER, abD, abE, kt, ES, gd, abF, ET, EU, abG int32
	var abH, abI, abJ, bq, abK, abL, EV, ku, kv int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = E5, Ia, JX, Ke, KA, KI, KR, KZ, Ld, LA, LL, LZ, Mf, Mp, Mz, MA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = MK, ML, MV, M5, Nf, Nq, NA, NK, NU, N4, Of, Op, Oz, OJ, OU, O5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = O6, Ph, Pr, PB, PL, PW, P6, Qg, Qq, QA, QJ, QR, Rv, RJ, RW, Sg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Sr, SB, SL, SV, S5, Tf, Tp, Tz, TJ, TT, T4, Uf, Uq, UA, UK, UU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = U4, Vi, Vt, VH, VR, V0, Wq, WK, WL, WU, Xn, XA, XM, X0, X9, Yo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = YB, YP, Y1, Zh, Zu, ZJ, ZW, Z8, aam, aav, aaL, aaU, aba, abj
	dN = 0
	EW = m.G0
	b = EW - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	EX = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[24])))
	if kw == dN {
		goto eE
	}
	if kw == l0 {
		ku = b
		kv = dN
		goto V
	}
	EY = m.G1
	EZ = m.G6
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)))
	m.Env.PyErr_SetString(m, E0, EY+100954)
	a = m.M
	ku = b
	kv = -1
V:
	m.G0 = ku + 304
	return kv
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0
	kx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kx {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kx + 1
eF:
	ky = m.G1
	*(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[24]))) = l0
	fp = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[25]))) = fp
	do = 1
	if fp == 0 {
		goto B
	}
	kz = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < kz {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = kz + 1
eG:
	kA = m.G1
	kB = m.Env.PyImport_AddModuleRef(m, kA+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[26]))) = kB
	if kB == 0 {
		goto B
	}
	kC = m.G1
	kD = m.Env.PyImport_AddModuleRef(m, kC+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[27]))) = kD
	if kD == 0 {
		goto B
	}
	kE = 0
	ge = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[24])))
	E2 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[26])))
	E3 = m.Env.PyObject_SetAttrString(m, E1, ge+89047, E2)
	a = m.M
	if E3 < kE {
		aq = kE
		ar = do
		goto i
	}
	E4 = m.G7
	gf = *(*int32)(unsafe.Add(a, uint32(E4)))
	if gf&-65536 == 51314688 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(gf) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(gf)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gg + 10971
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gg + 58501
	kF = b + 96
	E5 = m.Env.PyOS_snprintf(m, kF, int32(200), gg+80033, b+32)
	a = m.M
	gh = 0
	E6 = m.Env.PyErr_WarnEx(m, gh, kF, int32(1))
	a = m.M
	if gh <= E6 {
		goto W
	}
	fi = gh
	fj = 0
x:
	kp = fi
	kq = 0
	kr = fj
X:
	EC = 0
	j = kp
	k = kq
	l = EC
	n = 1
	o = kr
	p = EC
b:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if f6 == 0 {
		goto C
	}
	EH = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < EH {
		goto C
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = EI
	if EI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
C:
	if o == 0 {
		fk = j
		fl = k
		fm = l
		fn = n
		fo = p
		goto D
	}
	cp = j
	cq = k
	cr = l
	cs = n
	ct = o
	cu = p
t:
	EJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < EJ {
		fk = cp
		fl = cq
		fm = cr
		fn = cs
		fo = cu
		goto D
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = EK
	if EK != 0 {
		fk = cp
		fl = cq
		fm = cr
		fn = cs
		fo = cu
		goto D
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	fk = cp
	fl = cq
	fm = cr
	fn = cs
	fo = cu
D:
	if fl == 0 {
		dj = fk
		dk = b
		dl = fm
		dm = fn
		dn = fo
		goto E
	}
	f7 = fk
	f8 = b
	f9 = fl
	ga = fm
	gb = fn
	gc = fo
eH:
	EL = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < EL {
		dj = f7
		dk = f8
		dl = ga
		dm = gb
		dn = gc
		goto E
	}
	EM = EL + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = EM
	if EM != 0 {
		dj = f7
		dk = f8
		dl = ga
		dm = gb
		dn = gc
		goto E
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	dj = f7
	dk = f8
	dl = ga
	dm = gb
	dn = gc
E:
	if dn == 0 {
		goto F
	}
	EN = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < EN {
		goto F
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = EO
	if EO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
F:
	if dl == 0 {
		as = dj
		P = dk
		at = dm
		goto k
	}
	EP = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < EP {
		as = dj
		P = dk
		at = dm
		goto k
	}
	EQ = EP + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = EQ
	if EQ != 0 {
		as = dj
		P = dk
		at = dm
		goto k
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	as = dj
	P = dk
	at = dm
k:
	abC = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[24])))
	if ER == 0 {
		goto eI
	}
	abD = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(abD)+uint32(_consts[25])))
	if as^1|base.B2i32(abE == 0) != 0 {
		gd = ER
		goto eJ
	}
	kt = m.G1
	Fn10121(m, kt+10966, at, kt+1036)
	a = m.M
	ES = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[24])))
	if ES == 0 {
		bq = P
		goto o
	}
	gd = ES
eJ:
	abF = m.G1
	*(*int32)(unsafe.Add(a, uint32(abF)+uint32(_consts[24]))) = 0
	ET = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < ET {
		bq = P
		goto o
	}
	EU = ET + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = EU
	if EU != 0 {
		bq = P
		goto o
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	bq = P
o:
	abK = m.G1
	abL = *(*int32)(unsafe.Add(a, uint32(abK)+uint32(_consts[24])))
	if abL != 0 {
		goto eK
	}
	EV = -1
eL:
	ku = bq
	kv = EV
	goto V
l:
	EG = 0
	j = aG
	k = aH
	l = EG
	n = aI
	o = aJ
	p = EG
	goto b
e:
	aG = B
	aH = 0
	aI = C
	aJ = D
	goto l
i:
	B = aq
	C = ar
	D = 0
	goto e
B:
	aq = 0
	ar = do
	goto i
y:
	aq = 0
	ar = 1
	goto i
z:
	B = f4
	C = f5
	D = 0
	goto e
Y:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aq = 0
	ar = EF
	goto i
eM:
	abz = m.G1
	abA = m.G6
	abB = *(*int32)(unsafe.Add(a, uint32(abA)))
	m.Env.PyErr_SetString(m, abB, abz+78537)
	a = m.M
	ks = 1
	ED = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ED {
		f4 = 0
		f5 = ks
		goto z
	}
	EE = ED + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = EE
	if EE != 0 {
		f4 = 0
		f5 = ks
		goto z
	}
	EF = ks
	goto Y
W:
	gi = 0
	E7 = m.G1
	kG = m.Env.PyTuple_New(m, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[28]))) = kG
	if kG == gi {
		aq = gi
		ar = do
		goto i
	}
	gj = 0
	kH = m.G1
	kI = m.Env.PyBytes_FromStringAndSize(m, kH+107899, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[29]))) = kI
	if kI == gj {
		aq = gj
		ar = do
		goto i
	}
	gk = 0
	kJ = m.G1
	kK = m.Env.PyUnicode_FromStringAndSize(m, kJ+107899, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[30]))) = kK
	if kK == gk {
		aq = gk
		ar = do
		goto i
	}
	gl = 0
	ai = m.Env.PyBytes_FromStringAndSize(m, gl, int32(12908))
	a = m.M
	if ai == gl {
		aq = gl
		ar = do
		goto i
	}
	dO = ai + 16
	kL = 0
	kM = kL
	gm = kL
eN:
	E8 = m.G1
	E9 = int32(*(*uint8)(unsafe.Add(a, uint32(E8+570160+gm))))
	dp = kM
	fq = E9 | 65280
	cv = gm + 1
eO:
	if fq&1 == 0 {
		goto eP
	}
	Fa = m.G1
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(Fa+570160+cv))))
	*(*uint8)(unsafe.Add(a, uint32(dO+dp))) = uint8(Fb)
	kN = 1
	fs = dp + kN
	ft = cv + kN
eQ:
	if 12908 <= uint32(fs) {
		goto eR
	}
	if fq&512 == 0 {
		kM = fs
		gm = ft
		goto eN
	}
	dp = fs
	fq = int32(uint32(fq) >> 1)
	cv = ft
	goto eO
eR:
	if ft != 8687 {
		goto eM
	}
	gs = 0
	gt = gs
	fu = gs
	gu = gs
eS:
	Ff = m.G1
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(Ff+567904+fu))))
	kR = Fg & 127
	kS = 0
	fv = m.Env.PyUnicode_DecodeUTF8(m, dO+gt, kR, kS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fv
	if fv == kS {
		fw = fv
		goto Z
	}
	if uint32(gu) < 75 {
		fw = fv
		goto Z
	}
	m.Env.PyUnicode_InternInPlace(m, b+96)
	a = m.M
	Fh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fw = Fh
Z:
	if fw != 0 {
		goto eT
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kT {
		goto y
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kU
	if kU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto y
eP:
	kO = cv + 2
	Fc = m.G1
	kP = Fc + 570160 + cv
	kQ = int32(*(*int8)(unsafe.Add(a, uint32(kP))))
	gn = kQ & 255
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(kP+1))))
	if kQ <= -1 {
		goto eU
	}
	gp = kO
	gq = gn
	fr = dP
aa:
	gr = fr + 3
	if gr == 0 {
		goto eV
	}
	base.MemoryCopy(m, dO+dp, dO+(dp-(gq+fr))+-3, gr)
eV:
	fs = gr + dp
	ft = gp
	goto eQ
eU:
	if !(base.I32_extend8_s(dP) < 0) {
		gp = kO
		gq = dP<<2&384 + gn
		fr = dP & 31
		goto aa
	}
	Fd = m.G1
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(Fd+570160+cv+2))))
	gp = cv + 3
	gq = dP<<7&16256 + gn
	fr = Fe
	goto aa
eW:
	gv = kV
	fx = -344
eX:
	kX = m.G1
	Fj = int32(*(*uint16)(unsafe.Add(a, uint32(kX+569808+fx+344))))
	kY = Fj & 511
	kZ = m.Env.PyBytes_FromStringAndSize(m, dO+gv, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX+1018500+fx+2720))) = kZ
	if kZ != 0 {
		goto eY
	}
	gw = 1
	k0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < k0 {
		f4 = 0
		f5 = gw
		goto z
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = k1
	if k1 != 0 {
		f4 = 0
		f5 = gw
		goto z
	}
	EF = gw
	goto Y
eT:
	Fi = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fi+1018500+fu+484))) = fw
	kV = gt + kR
	kW = gu + 1
	if kW != 473 {
		gt = kV
		fu = fu + 4
		gu = kW
		goto eS
	}
	goto eW
eZ:
	k3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < k3 {
		goto ab
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = k4
	if k4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ab:
	gx = 484
e0:
	Fk = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk+1018500+gx)))
	Fm = m.Env.PyObject_Hash(m, Fl)
	a = m.M
	if Fm == -1 {
		goto y
	}
	k5 = gx + 4
	if k5 != 2720 {
		gx = k5
		goto e0
	}
	Fn = m.G1
	dQ = 0
	fy = -60
	gy = Fn + 578840
e1:
	if 8 < uint32(dQ) {
		goto e2
	}
	Fo = m.G1
	Fp = int32(*(*int8)(unsafe.Add(a, uint32(Fo+578848+dQ))))
	gz = Fp
ac:
	Ft = m.G1
	k6 = m.Env.PyLong_FromLong(m, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ft+1018500+fy+2780))) = k6
	dq = 0
	if k6 == dq {
		goto e3
	}
	k7 = fy + 4
	if k7 == 0 {
		goto e4
	}
	dQ = dQ + 1
	fy = k7
	gy = gy + 2
	goto e1
eY:
	k2 = fx + 4
	if k2 != 0 {
		gv = gv + kY
		fx = k2
		goto eX
	}
	goto eZ
e4:
	k8 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if k8 == 0 {
		goto A
	}
	Fu = m.G1
	dR = m.Env.PyUnicode_FromStringAndSize(m, Fu+95848, int32(9))
	a = m.M
	if dR == 0 {
		goto A
	}
	dS = m.Env.PyObject_GetItem(m, k8, dR)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < k9 {
		goto ad
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = la
	if la != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ad:
	if dS == 0 {
		goto A
	}
	lb = m.Env.PyObject_IsTrue(m, dS)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lc {
		goto ae
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = ld
	if ld != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
ae:
	if lb == -1 {
		goto A
	}
	Fv = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[31]))) = lb
e5:
	Fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fy != 0 {
		ap = dq
		goto j
	}
	Fz = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Fz
	lf = 1
	dT = m.Env.PyTuple_Pack(m, lf, b+16)
	a = m.M
	if dT == 0 {
		goto e6
	}
	lg = m.G1
	lh = Fn10090(m, 0, lg+874096, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[32]))) = lh
	li = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < li {
		lk = lh
		goto e7
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = lj
	if lj != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
e8:
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[32])))
	lk = FB
e7:
	if lk != 0 {
		goto e9
	}
e6:
	FC = m.Env.PyErr_Occurred(m)
	a = m.M
	if FC != 0 {
		fi = lf
		fj = dq
		goto x
	}
e9:
	FD = m.Env.PyErr_Occurred(m)
	a = m.M
	if FD != 0 {
		ap = dq
		goto j
	}
	gA = m.G1
	ll = 0
	FE = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[32])))
	lm = Fn10090(m, FE, gA+874184, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[33]))) = lm
	if lm != 0 {
		goto fa
	}
	FF = m.Env.PyErr_Occurred(m)
	a = m.M
	if FF != 0 {
		ap = ll
		goto j
	}
fa:
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[34])))
	if FH == 0 {
		goto fb
	}
	ln = 0
	gB = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[24])))
	FJ = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[35])))
	FK = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[36])))
	FL = m.Env.PyObject_SetAttr(m, FI, FJ, FK)
	a = m.M
	if FL < ln {
		ap = ln
		goto j
	}
fb:
	gC = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gC != 0 {
		goto fc
	}
	fi = 1
	fj = 0
	goto x
e3:
	B = 0
	C = 1
	D = dq
	goto e
e2:
	if !(12 < uint32(dQ)) {
		Fq = int32(*(*int16)(unsafe.Add(a, uint32(gy))))
		gz = Fq
		goto ac
	}
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr+578868+fy+8)))
	gz = Fs
	goto ac
A:
	le = 1
	Fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[31]))) = le
	Fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fx != 0 {
		fi = le
		fj = dq
		goto x
	}
	goto e5
j:
	fi = 1
	fj = ap
	goto x
fc:
	FM = m.G1
	FN = m.Env.PyDict_GetItemString(m, gC, FM+10971)
	a = m.M
	if FN != 0 {
		goto fd
	}
	lo = 0
	lp = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[24])))
	FP = m.Env.PyDict_SetItemString(m, gC, lp+10971, FO)
	a = m.M
	if FP < lo {
		ap = lo
		goto j
	}
fd:
	lq = 0
	FQ = Fn10091(m)
	a = m.M
	if FQ < lq {
		ap = lq
		goto j
	}
	lr = 0
	FR = Fn10092(m)
	a = m.M
	if FR < lr {
		ap = lr
		goto j
	}
	ls = 0
	FS = Fn10093(m)
	a = m.M
	if FS < ls {
		ap = ls
		goto j
	}
	FT = m.G1
	lt = m.G5
	*(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[37]))) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < lu {
		goto fe
	}
	FU = m.G5
	*(*int32)(unsafe.Add(a, uint32(FU))) = lu + 1
fe:
	lv = 0
	FV = Fn10094(m)
	a = m.M
	if FV < lv {
		ap = lv
		goto j
	}
	lw = 0
	FW = Fn10095(m)
	a = m.M
	if FW < lw {
		ap = lw
		goto j
	}
	lx = 0
	FX = Fn10096(m)
	a = m.M
	if FX < lx {
		ap = lx
		goto j
	}
	ly = 0
	FY = Fn10097(m)
	a = m.M
	if FY < ly {
		ap = ly
		goto j
	}
	lz = 0
	FZ = Fn10098(m)
	a = m.M
	if FZ < lz {
		ap = lz
		goto j
	}
	gD = 0
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[38])))
	cw = Fn10099(m, F1, gD, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cw
	if cw == 0 {
		B = 1
		C = 71
		D = gD
		goto e
	}
	lA = 0
	lB = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[25])))
	F3 = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[39])))
	F4 = m.Env.PyDict_SetItem(m, F2, F3, cw)
	a = m.M
	if lA <= F4 {
		goto ff
	}
	K = 71
	L = lA
	N = cw
h:
	u = 0
	v = K
	w = L
	x = N
c:
	Ez = 0
	d = u
	e = Ez
	f = v
	g = w
	h = Ez
	i = x
a:
	EA = *(*int32)(unsafe.Add(a, uint32(i)))
	if EA <= 1073741823 {
		goto fg
	}
	j = 1
	k = d
	l = e
	n = f
	o = g
	p = h
	goto b
ff:
	lC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lC {
		goto af
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lD
	if lD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
af:
	gE = 0
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[40])))
	cx = Fn10099(m, F6, gE, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	if cx == 0 {
		B = 1
		C = 72
		D = gE
		goto e
	}
	lE = 0
	lF = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[25])))
	F8 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[39])))
	F9 = m.Env.PyDict_SetItem(m, F7, F8, cx)
	a = m.M
	if !(lE <= F9) {
		K = 72
		L = lE
		N = cx
		goto h
	}
	lG = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lG {
		goto ag
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = lH
	if lH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ag:
	gF = 0
	Ga = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[41])))
	cy = Fn10099(m, Gb, gF, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cy
	if cy == 0 {
		B = 1
		C = 73
		D = gF
		goto e
	}
	lI = 0
	lJ = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[25])))
	Gd = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[41])))
	Ge = m.Env.PyDict_SetItem(m, Gc, Gd, cy)
	a = m.M
	if !(lI <= Ge) {
		K = 73
		L = lI
		N = cy
		goto h
	}
	lK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lK {
		goto ah
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lL
	if lL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ah:
	gG = 0
	Gf = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[42])))
	cz = Fn10099(m, Gg, gG, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cz
	if cz == 0 {
		B = 1
		C = 74
		D = gG
		goto e
	}
	lM = 0
	lN = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[25])))
	Gi = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[42])))
	Gj = m.Env.PyDict_SetItem(m, Gh, Gi, cz)
	a = m.M
	if !(lM <= Gj) {
		K = 74
		L = lM
		N = cz
		goto h
	}
	lO = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lO {
		goto ai
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lP
	if lP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ai:
	gH = 0
	Gk = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[43])))
	cA = Fn10099(m, Gl, gH, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cA
	if cA == 0 {
		B = 1
		C = 75
		D = gH
		goto e
	}
	lQ = 0
	lR = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[25])))
	Gn = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[43])))
	Go = m.Env.PyDict_SetItem(m, Gm, Gn, cA)
	a = m.M
	if !(lQ <= Go) {
		K = 75
		L = lQ
		N = cA
		goto h
	}
	lS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < lS {
		goto aj
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = lT
	if lT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aj:
	gI = 0
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[44])))
	cB = Fn10099(m, Gq, gI, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	if cB == 0 {
		B = 1
		C = 76
		D = gI
		goto e
	}
	lU = 0
	lV = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[25])))
	Gs = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[44])))
	Gt = m.Env.PyDict_SetItem(m, Gr, Gs, cB)
	a = m.M
	if !(lU <= Gt) {
		K = 76
		L = lU
		N = cB
		goto h
	}
	lW = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < lW {
		goto ak
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = lX
	if lX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ak:
	gJ = 0
	Gu = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[45])))
	cC = Fn10099(m, Gv, gJ, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cC
	if cC == 0 {
		B = 1
		C = 77
		D = gJ
		goto e
	}
	lY = 0
	lZ = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[25])))
	Gx = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[45])))
	Gy = m.Env.PyDict_SetItem(m, Gw, Gx, cC)
	a = m.M
	if !(lY <= Gy) {
		K = 77
		L = lY
		N = cC
		goto h
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < l1 {
		goto al
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = l2
	if l2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
al:
	gK = 0
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[46])))
	cD = Fn10099(m, GA, gK, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cD
	if cD == 0 {
		B = 1
		C = 78
		D = gK
		goto e
	}
	l3 = 0
	l4 = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[25])))
	GC = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[46])))
	GD = m.Env.PyDict_SetItem(m, GB, GC, cD)
	a = m.M
	if !(l3 <= GD) {
		K = 78
		L = l3
		N = cD
		goto h
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < l5 {
		goto am
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = l6
	if l6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
am:
	gL = 0
	GE = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[47])))
	cE = Fn10099(m, GF, gL, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cE
	if cE == 0 {
		B = 1
		C = 79
		D = gL
		goto e
	}
	l7 = 0
	l8 = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[25])))
	GH = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[48])))
	GI = m.Env.PyDict_SetItem(m, GG, GH, cE)
	a = m.M
	if !(l7 <= GI) {
		K = 79
		L = l7
		N = cE
		goto h
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < l9 {
		goto an
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ma
	if ma != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
an:
	mb = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = GJ
	au = 1
	GK = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[50])))
	br = Fn10099(m, GK, b+96, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br
	if br == 0 {
		aq = au
		ar = 80
		goto i
	}
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gM
	GL = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[49])))
	gN = Fn10100(m, br, mc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gN
	md = 80
	if gN == gM {
		bn = gM
		bo = md
		bp = br
		goto m
	}
	me = 0
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[25])))
	GO = m.Env.PyDict_SetItem(m, GN, mc, gN)
	a = m.M
	if GO < me {
		bn = me
		bo = md
		bp = br
		goto m
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mf = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < mf {
		goto ao
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = mg
	if mg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
ao:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mi {
		goto ap
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mj
	if mj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ap:
	O = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = GP
	GQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = GQ
	GR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = GR
	GS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = GS
	GT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = GT
	GU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = GU
	GV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = GW
	GX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = GX
	GY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = GY
	GZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = GZ
	Ha = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Ha
	Hb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Hb
	Hc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Hc
	Hd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Hd
	He = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = He
	Hf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Hf
	Hg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Hg
	dr = Fn10101(m, b+96, 18)
	a = m.M
	if dr != 0 {
		goto fh
	}
	B = au
	C = 84
	D = mh
	goto e
m:
	u = bn
	v = bo
	w = 0
	x = bp
	goto c
fh:
	mk = 0
	ml = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[25])))
	Hi = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[69])))
	Hj = m.Env.PyDict_SetItem(m, Hh, Hi, dr)
	a = m.M
	if !(mk <= Hj) {
		K = 84
		L = mk
		N = dr
		goto h
	}
	mm = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < mm {
		goto aq
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = mn
	if mn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aq:
	mo = 0
	gP = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[25])))
	Hl = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[70])))
	Hm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[71])))
	Hn = m.Env.PyDict_SetItem(m, Hk, Hl, Hm)
	a = m.M
	if !(mo <= Hn) {
		B = au
		C = 92
		D = mo
		goto e
	}
	mp = 0
	gQ = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[25])))
	Hp = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[72])))
	Hq = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[73])))
	Hr = m.Env.PyDict_SetItem(m, Ho, Hp, Hq)
	a = m.M
	if !(mp <= Hr) {
		B = au
		C = 93
		D = mp
		goto e
	}
	mq = 0
	gR = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[25])))
	Ht = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[74])))
	Hu = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[75])))
	Hv = m.Env.PyDict_SetItem(m, Hs, Ht, Hu)
	a = m.M
	if !(mq <= Hv) {
		B = au
		C = 95
		D = mq
		goto e
	}
	mr = 0
	gS = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[25])))
	Hx = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[76])))
	Hy = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[77])))
	Hz = m.Env.PyDict_SetItem(m, Hw, Hx, Hy)
	a = m.M
	if !(mr <= Hz) {
		B = au
		C = 98
		D = mr
		goto e
	}
	ms = 0
	gT = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[25])))
	HB = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[78])))
	HC = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[79])))
	HD = m.Env.PyDict_SetItem(m, HA, HB, HC)
	a = m.M
	if !(ms <= HD) {
		B = au
		C = 99
		D = ms
		goto e
	}
	fz = 0
	gU = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[25])))
	HF = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[80])))
	HG = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[81])))
	HH = m.Env.PyDict_SetItem(m, HE, HF, HG)
	a = m.M
	if fz <= HH {
		goto fi
	}
	mv = 100
	mw = 0
fj:
	mx = 0
	j = au
	k = mx
	l = fz
	n = mv
	o = mw
	p = mx
	goto b
fk:
	HL = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[82])))
	HM = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(HM)+72))
	if mz == 0 {
		goto fl
	}
	HN = m.T0[mz].(func(*base.Module, int32, int32) int32)(m, bs, my)
	a = m.M
	aU = HN
fm:
	if aU != 0 {
		goto fn
	}
	j = au
	k = bs
	l = fz
	n = fA
	o = aC
	p = 0
	goto b
fi:
	HI = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[25])))
	mt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mt {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = mt + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	mu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mu {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = mu + 1
fp:
	fA = 104
	HJ = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[42])))
	bs = Fn10102(m, HK)
	a = m.M
	if bs != 0 {
		goto fk
	}
	mv = fA
	mw = aC
	goto fj
fl:
	HO = m.Env.PyObject_GetAttr(m, bs, my)
	a = m.M
	aU = HO
	goto fm
fn:
	mA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mA {
		goto ar
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mB
	if mB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ar:
	HP = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[83])))
	HQ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(HQ)+72))
	if mD == 0 {
		goto fq
	}
	HR = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, aU, mC)
	a = m.M
	ds = HR
fr:
	if ds != 0 {
		goto fs
	}
	j = au
	k = 0
	l = fz
	n = fA
	o = aC
	p = aU
	goto b
fq:
	HS = m.Env.PyObject_GetAttr(m, aU, mC)
	a = m.M
	ds = HS
	goto fr
fs:
	mE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mE {
		goto as
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mF
	if mF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
as:
	HT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = HT
	HU = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
	mG = 0
	fB = m.Env.PyObject_VectorcallMethod(m, HV, b+96, int32(-2147483646), mG)
	a = m.M
	HW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10088(m, HW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < mH {
		goto at
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = mI
	if mI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
at:
	mJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mJ {
		goto au
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mK
	if mK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
au:
	if fB == 0 {
		aq = au
		ar = fA
		goto i
	}
	mL = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < mL {
		goto av
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = mM
	if mM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
av:
	fC = 0
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == fC {
		bl = fC
		bm = fC
		goto p
	}
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fD
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[42])))
	bu = Fn10102(m, HY)
	a = m.M
	if bu != 0 {
		goto ft
	}
	bl = 0
	bm = fD
p:
	Ew = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[37])))
	aby = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[37]))) = aby
	Ex = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < Ex {
		goto aw
	}
	Ey = Ex + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = Ey
	if Ey != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
aw:
	kj = bl
	kk = fC
	kl = 108
	km = bm
	kn = 0
	ko = bt
fu:
	if ko == 0 {
		j = 1
		k = kj
		l = kk
		n = kl
		o = km
		p = kn
		goto b
	}
	d = kj
	e = kk
	f = kl
	g = km
	h = kn
	i = ko
	goto a
ft:
	HZ = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[82])))
	H0 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(H0)+72))
	if mO == 0 {
		goto fv
	}
	H1 = m.T0[mO].(func(*base.Module, int32, int32) int32)(m, bu, mN)
	a = m.M
	gV = H1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gV
	if gV == 0 {
		bl = bu
		bm = fD
		goto p
	}
	mP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mP {
		goto ax
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mQ
	if mQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ax:
	H3 = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[83])))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H4 = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(H4)+72))
	if mS == 0 {
		goto fx
	}
	H5 = m.T0[mS].(func(*base.Module, int32, int32) int32)(m, gW, mR)
	a = m.M
	bv = H5
fy:
	mT = 0
	if bv == mT {
		bl = mT
		bm = fD
		goto p
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mU = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < mU {
		goto ay
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = mV
	if mV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
ay:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gY
	H7 = m.G5
	if bv != H7 {
		goto fz
	}
	mW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = mW + 24194
	H8 = m.G4
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)))
	Ia = m.Env.PyErr_Format(m, H9, mW+107539, b)
	a = m.M
	Ib = m.G5
	bl = Ib
	bm = gY
	goto p
fv:
	H2 = m.Env.PyObject_GetAttr(m, bu, mN)
	a = m.M
	gV = H2
	goto fw
fx:
	H6 = m.Env.PyObject_GetAttr(m, gW, mR)
	a = m.M
	bv = H6
	goto fy
fz:
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[85])))
	mX = Fn10103(m, bv, Id, b+80, b+76)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mX
	if mX == 0 {
		bl = bv
		bm = gY
		goto p
	}
	mY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mY {
		goto az
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mZ
	if mZ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
az:
	Ie = *(*int32)(unsafe.Add(a, uint32(b)+76))
	If = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gZ = 0
G:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m0
	Ig = Fn10104(m, cF, If, b+88, m0, b+84, Ie)
	a = m.M
	switch Ig + 1 {
	case 0:
		bl = gZ
		bm = cF
		goto p
	case 1:
		goto fA
	default:
	}
	m1 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[37])))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[37]))) = g1
	m2 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < m2 {
		dU = g1
		goto aA
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = m3
	if m3 != 0 {
		dU = g1
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[37])))
	dU = Ii
aA:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m4
	Ij = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[86])))
	Ik = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(Ik)+72))
	if m6 == m4 {
		goto fB
	}
	Il = m.T0[m6].(func(*base.Module, int32, int32) int32)(m, dU, m5)
	a = m.M
	fE = Il
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fE
	if fE == 0 {
		bl = gZ
		bm = cF
		goto p
	}
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[37])))
	Ip = m.Env.PyDict_SetItem(m, bt, Io, fE)
	a = m.M
	if Ip != 0 {
		bl = gZ
		bm = cF
		goto p
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m7 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < m7 {
		goto G
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = m8
	if m8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	goto G
fA:
	m9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < m9 {
		goto aB
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = na
	if na != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aB:
	nb = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[37])))
	Iq = m.G5
	*(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[37]))) = Iq
	nc = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < nc {
		goto aC
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = nd
	if nd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
aC:
	ne = 0
	nf = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[25])))
	Is = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[68])))
	It = m.Env.PyDict_SetItem(m, Ir, Is, bt)
	a = m.M
	if ne <= It {
		goto fD
	}
	K = 108
	L = ne
	N = bt
	goto h
fB:
	Im = m.Env.PyObject_GetAttr(m, dU, m5)
	a = m.M
	fE = Im
	goto fC
fD:
	ng = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ng {
		goto aD
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nh
	if nh != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aD:
	ni = 0
	fF = 1
	g4 = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[25])))
	Iv = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[87])))
	Iw = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[88])))
	Ix = m.Env.PyDict_SetItem(m, Iu, Iv, Iw)
	a = m.M
	if !(ni <= Ix) {
		B = fF
		C = 111
		D = ni
		goto e
	}
	nj = 0
	g5 = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[25])))
	Iz = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[89])))
	IA = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[90])))
	IB = m.Env.PyDict_SetItem(m, Iy, Iz, IA)
	a = m.M
	if !(nj <= IB) {
		B = fF
		C = 112
		D = nj
		goto e
	}
	nk = 0
	g6 = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[25])))
	ID = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[91])))
	IE = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[90])))
	IF = m.Env.PyDict_SetItem(m, IC, ID, IE)
	a = m.M
	if !(nk <= IF) {
		B = fF
		C = 119
		D = nk
		goto e
	}
	g7 = 0
	g8 = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[25])))
	IH = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[92])))
	II = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[93])))
	IJ = m.Env.PyDict_SetItem(m, IG, IH, II)
	a = m.M
	if !(g7 <= IJ) {
		B = fF
		C = 123
		D = g7
		goto e
	}
	IK = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[44])))
	dV = Fn10102(m, IL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dV
	if dV == 0 {
		as = 1
		P = b
		at = 151
		goto k
	}
	IM = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[94])))
	IN = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(IN)+72))
	if nm == 0 {
		goto fE
	}
	IO = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, dV, nl)
	a = m.M
	dt = IO
fF:
	g9 = 1
	if dt != 0 {
		goto fG
	}
	Et = 0
	Eu = g7
fH:
	Ev = 0
	j = g9
	k = Et
	l = Ev
	n = 151
	o = Eu
	p = Ev
	goto b
fE:
	IP = m.Env.PyObject_GetAttr(m, dV, nl)
	a = m.M
	dt = IP
	goto fF
fG:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nn = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < nn {
		goto aE
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = no
	if no != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
aE:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fG
	IQ = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = IR
	bw = Fn10105(m, dt, b+100, -2147483647, fG)
	a = m.M
	np = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < np {
		goto aF
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = nq
	if nq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
aF:
	if bw == 0 {
		Et = fG
		Eu = 0
		goto fH
	}
	IS = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[96])))
	IT = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(IT)+72))
	if ns == 0 {
		goto fI
	}
	IU = m.T0[ns].(func(*base.Module, int32, int32) int32)(m, bw, nr)
	a = m.M
	cG = IU
fJ:
	if cG != 0 {
		goto fK
	}
	K = 151
	L = 0
	N = bw
	goto h
fI:
	IV = m.Env.PyObject_GetAttr(m, bw, nr)
	a = m.M
	cG = IV
	goto fJ
fK:
	nt = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < nt {
		goto aG
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = nu
	if nu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aG:
	nv = 0
	nw = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[25])))
	IX = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[97])))
	IY = m.Env.PyDict_SetItem(m, IW, IX, cG)
	a = m.M
	if !(nv <= IY) {
		aG = g9
		aH = cG
		aI = 151
		aJ = nv
		goto l
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < nx {
		goto aH
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = ny
	if ny != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aH:
	IZ = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[44])))
	bx = Fn10102(m, I0)
	a = m.M
	if bx == 0 {
		aq = g9
		ar = 152
		goto i
	}
	I1 = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[94])))
	I2 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(I2)+72))
	if nA == 0 {
		goto fL
	}
	I3 = m.T0[nA].(func(*base.Module, int32, int32) int32)(m, bx, nz)
	a = m.M
	hb = I3
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hb
	if hb != 0 {
		goto fN
	}
	f0 = 1
	f1 = 0
	f2 = 152
	f3 = bx
H:
	Es = 0
	cp = f0
	cq = f1
	cr = Es
	cs = f2
	ct = f3
	cu = Es
	goto t
fL:
	I4 = m.Env.PyObject_GetAttr(m, bx, nz)
	a = m.M
	hb = I4
	goto fM
fN:
	nB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < nB {
		goto aI
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = nC
	if nC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aI:
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nD
	I5 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I6
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	by = Fn10105(m, I7, b+100, -2147483647, nD)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nE = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < nE {
		goto aJ
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = nF
	if nF != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if by == 0 {
		as = 1
		P = b
		at = 152
		goto k
	}
	I8 = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[99])))
	I9 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(I9)+72))
	if nH == 0 {
		goto fO
	}
	Ja = m.T0[nH].(func(*base.Module, int32, int32) int32)(m, by, nG)
	a = m.M
	hd = Ja
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hd
	if hd != 0 {
		goto fQ
	}
	j9 = 1
	ka = by
	kb = 152
aK:
	D3 = 0
	f7 = j9
	f8 = b
	f9 = ka
	ga = D3
	gb = kb
	gc = D3
	goto eH
fO:
	Jb = m.Env.PyObject_GetAttr(m, by, nG)
	a = m.M
	hd = Jb
	goto fP
aL:
	kh = 0
	j = cH
	k = Er
	l = kh
	n = 159
	o = kh
	p = kh
	goto b
u:
	aG = ff
	aH = fg
	aI = fh
	aJ = 0
	goto l
I:
	kg = 0
	j = hs
	k = kf
	l = kg
	n = 187
	o = kg
	p = kg
	goto b
v:
	Eq = 0
	aG = fd
	aH = Eq
	aI = fe
	aJ = Eq
	goto l
J:
	d = aD
	e = ke
	f = oN
	g = av
	h = 0
	i = aV
	goto a
aM:
	d = aD
	e = Ep
	f = 201
	g = av
	h = 0
	i = aV
	goto a
aN:
	Eo = 0
	j = dw
	k = Em
	l = Eo
	n = 224
	o = En
	p = Eo
	goto b
aO:
	El = 0
	j = dw
	k = Ej
	l = El
	n = 244
	o = Ek
	p = El
	goto b
K:
	Ej = kd
	Ek = aK
	goto aO
aP:
	Ei = 0
	j = dw
	k = Eg
	l = Ei
	n = 258
	o = Eh
	p = Ei
	goto b
L:
	Eg = kc
	Eh = aL
	goto aP
aQ:
	Ef = 0
	d = Ef
	e = 0
	f = 265
	g = Ed
	h = Ef
	i = Ee
	goto a
aR:
	d = q
	e = Eb
	f = 265
	g = Ec
	h = 0
	i = r
	goto a
aS:
	Eb = Ea
	Ec = S
	goto aR
n:
	d = q
	e = bj
	f = bk
	g = s
	h = 0
	i = r
	goto a
aT:
	d = q
	e = D9
	f = hO
	g = s
	h = bF
	i = r
	goto a
g:
	u = q
	v = J
	w = s
	x = r
	goto c
aU:
	D8 = 0
	j = aW
	k = D6
	l = D8
	n = 856
	o = D7
	p = D8
	goto b
d:
	D5 = 0
	j = y
	k = c
	l = D5
	n = z
	o = D5
	p = A
	goto b
f:
	D4 = 0
	d = E
	e = D4
	f = F
	g = D4
	h = G
	i = H
	goto a
fQ:
	nI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < nI {
		goto aV
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = nJ
	if nJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aV:
	nK = 0
	cH = 1
	nL = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[25])))
	Jd = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[100])))
	Je = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Jf = m.Env.PyDict_SetItem(m, Jc, Jd, Je)
	a = m.M
	if !(nK <= Jf) {
		B = cH
		C = 152
		D = nK
		goto e
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nM = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < nM {
		goto aW
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = nN
	if nN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
aW:
	nO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nO
	Jg = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[44])))
	bz = Fn10102(m, Jh)
	a = m.M
	if bz == 0 {
		B = cH
		C = 159
		D = nO
		goto e
	}
	Ji = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[94])))
	Jj = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(Jj)+72))
	if nQ == 0 {
		goto fR
	}
	Jk = m.T0[nQ].(func(*base.Module, int32, int32) int32)(m, bz, nP)
	a = m.M
	du = Jk
fS:
	if du != 0 {
		goto fT
	}
	K = 159
	L = 0
	N = bz
	goto h
fR:
	Jl = m.Env.PyObject_GetAttr(m, bz, nP)
	a = m.M
	du = Jl
	goto fS
fT:
	nR = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nR {
		goto aX
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = nS
	if nS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aX:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hf
	Jm = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Jn
	nT = Fn10105(m, du, b+100, -2147483647, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < nU {
		hg = nT
		goto fU
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = nV
	if nV != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
fV:
	Jo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hg = Jo
fU:
	if hg == 0 {
		Er = hf
		goto aL
	}
	nW = 0
	nX = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[25])))
	Jq = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[102])))
	Jr = m.Env.PyDict_SetItem(m, Jp, Jq, hg)
	a = m.M
	if Jr < nW {
		Er = nW
		goto aL
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nY = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < nY {
		goto aY
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = nZ
	if nZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
aY:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n0
	fH = 166
	Js = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[44])))
	bA = Fn10102(m, Jt)
	a = m.M
	if bA == n0 {
		aq = cH
		ar = fH
		goto i
	}
	Ju = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[94])))
	Jv = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(Jv)+72))
	if n2 == 0 {
		goto fW
	}
	Jw = m.T0[n2].(func(*base.Module, int32, int32) int32)(m, bA, n1)
	a = m.M
	dv = Jw
fX:
	if dv == 0 {
		ff = cH
		fg = bA
		fh = fH
		goto u
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < n3 {
		goto aZ
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = n4
	if n4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aZ:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hi
	Jy = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Jz
	n5 = Fn10105(m, dv, b+100, -2147483647, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < n6 {
		hj = n5
		goto fY
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = n7
	if n7 != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
fZ:
	JA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hj = JA
fY:
	if hj == 0 {
		ff = cH
		fg = hi
		fh = fH
		goto u
	}
	dW = 0
	n8 = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[25])))
	JC = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[104])))
	JD = m.Env.PyDict_SetItem(m, JB, JC, hj)
	a = m.M
	if JD < dW {
		j = cH
		k = dW
		l = dW
		n = fH
		o = dW
		p = dW
		goto b
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	n9 = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < n9 {
		goto a0
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = oa
	if oa != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
a0:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hl
	hm = m.Env.PySet_New(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hm
	if hm != 0 {
		goto f0
	}
	as = 1
	P = b
	at = 170
	goto k
fW:
	Jx = m.Env.PyObject_GetAttr(m, bA, n1)
	a = m.M
	dv = Jx
	goto fX
f0:
	fI = 170
	fJ = 1
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[105])))
	JG = m.Env.PySet_Add(m, hm, JF)
	a = m.M
	if JG < 0 {
		ff = fJ
		fg = hl
		fh = fI
		goto u
	}
	JH = m.G1
	ob = 0
	JI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	JJ = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[106])))
	JK = m.Env.PySet_Add(m, JI, JJ)
	a = m.M
	if JK < ob {
		ff = fJ
		fg = ob
		fh = fI
		goto u
	}
	JL = m.G1
	oc = 0
	JM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	JN = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[107])))
	JO = m.Env.PySet_Add(m, JM, JN)
	a = m.M
	if JO < oc {
		ff = fJ
		fg = oc
		fh = fI
		goto u
	}
	dX = 0
	od = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[25])))
	JQ = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[108])))
	JR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	JS = m.Env.PyDict_SetItem(m, JP, JQ, JR)
	a = m.M
	if JS < dX {
		j = fJ
		k = dX
		l = dX
		n = fI
		o = dX
		p = dX
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oe = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < oe {
		goto a1
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = of
	if of != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
a1:
	og = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = og
	dY = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[109])))
	JU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[110])))
	JV = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[25])))
	JW = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[111])))
	ho = Fn10106(m, dY+872976, og, JT, JU, JV, JW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ho
	if ho == 0 {
		as = 1
		P = b
		at = 173
		goto k
	}
	JX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ho)
	a = m.M
	JY = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hp = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(oh)+64)) = hp
	oi = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < oi {
		oj = oh
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = oi + 1
	JZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oj = JZ
f1:
	ok = 0
	ol = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[25])))
	J1 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[109])))
	J2 = m.Env.PyDict_SetItem(m, J0, J1, oj)
	a = m.M
	if !(ok <= J2) {
		B = 1
		C = 173
		D = ok
		goto e
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	om = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < om {
		goto a2
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = on
	if on != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
a2:
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oo
	hr = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hr
	if hr == 0 {
		as = 1
		P = b
		at = 187
		goto k
	}
	hs = 1
	op = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[113])))
	J4 = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[114])))
	J5 = m.Env.PyDict_SetItem(m, hr, J3, J4)
	a = m.M
	if J5 < 0 {
		kf = oo
		goto I
	}
	oq = m.G1
	or = 0
	J6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J7 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[115])))
	J8 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[114])))
	J9 = m.Env.PyDict_SetItem(m, J6, J7, J8)
	a = m.M
	if J9 < or {
		kf = or
		goto I
	}
	ht = 0
	dZ = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[116])))
	Kb = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[110])))
	Kc = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[25])))
	Kd = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[117])))
	bB = Fn10106(m, dZ+872992, ht, Ka, Kb, Kc, Kd)
	a = m.M
	if bB == ht {
		kf = ht
		goto I
	}
	Ke = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = hu
	os = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < os {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(hu))) = os + 1
	hv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ot = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < ot {
		goto M
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = ou
	if ou != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
M:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hw
	ov = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[25])))
	Kg = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[116])))
	Kh = m.Env.PyDict_SetItem(m, Kf, Kg, bB)
	a = m.M
	if !(hw <= Kh) {
		K = 187
		L = hw
		N = bB
		goto h
	}
	ow = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ow {
		goto a3
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ox
	if ox != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
a3:
	Ki = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[39])))
	bC = Fn10102(m, Kj)
	a = m.M
	if bC == 0 {
		aq = hs
		ar = 195
		goto i
	}
	Kk = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[118])))
	Kl = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(Kl)+72))
	if oz == 0 {
		goto f2
	}
	Km = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, bC, oy)
	a = m.M
	hx = Km
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hx
	if hx != 0 {
		goto f4
	}
	K = 195
	L = 0
	N = bC
	goto h
f2:
	Kn = m.Env.PyObject_GetAttr(m, bC, oy)
	a = m.M
	hx = Kn
	goto f3
f4:
	oA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < oA {
		goto a4
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = oB
	if oB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
a4:
	Ko = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[119])))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Kp = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(Kp)+72))
	if oD == 0 {
		goto f5
	}
	Kq = m.T0[oD].(func(*base.Module, int32, int32) int32)(m, hy, oC)
	a = m.M
	cI = Kq
f6:
	if cI != 0 {
		goto f7
	}
	fd = hs
	fe = 195
	goto v
f5:
	Kr = m.Env.PyObject_GetAttr(m, hy, oC)
	a = m.M
	cI = Kr
	goto f6
f7:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oE = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < oE {
		goto a5
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = oF
	if oF != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
a5:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	oG = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oG
	oH = 195
	if oG == fK {
		bn = fK
		bo = oH
		bp = cI
		goto m
	}
	oI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oI {
		goto a6
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = oJ
	if oJ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
a6:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < oK {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = oK + 1
f8:
	av = Fn10107(m, cJ)
	a = m.M
	if av == 0 {
		bn = fK
		bo = oH
		bp = cJ
		goto m
	}
	oL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < oL {
		goto a7
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = oM
	if oM != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
a7:
	dw = 1
	aV = Fn10108(m, av)
	a = m.M
	if aV == 0 {
		aG = dw
		aH = 0
		aI = 195
		aJ = av
		goto l
	}
	oN = 195
	oO = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[120])))
	Ks = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[110])))
	aD = Fn10109(m, aV, av, oQ, oQ, Ks, oO)
	a = m.M
	if aD == 0 {
		u = oO
		v = oN
		w = av
		x = aV
		goto c
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if av == hA {
		fL = hA
		goto f9
	}
	oR = 0
	Kt = m.G1
	Ku = m.Env.PyDict_SetItemString(m, aD, Kt+89379, hA)
	a = m.M
	if Ku < oR {
		ke = oR
		goto J
	}
	Kv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fL = Kv
f9:
	oS = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < oS {
		goto a8
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = oT
	if oT != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
a8:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fM
	d0 = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[121])))
	Kx = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[110])))
	Ky = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[25])))
	Kz = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[122])))
	hB = Fn10106(m, d0+873008, fM, Kw, Kx, Ky, Kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hB
	if hB == fM {
		Ep = fM
		goto aM
	}
	KA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hB)
	a = m.M
	KB = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	KC = m.G9
	KD = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[123])))
	oV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if KB != KC {
		goto ga
	}
	KE = m.Env.PyDict_SetItem(m, aD, oU, oV)
	a = m.M
	oW = KE
gb:
	oX = 0
	if oW < oX {
		Ep = oX
		goto aM
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oY = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < oY {
		goto a9
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = oZ
	if oZ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
a9:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hD
	KG = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[120])))
	hE = Fn10110(m, aV, KH, av, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hE
	if hE == hD {
		ke = hD
		goto J
	}
	KI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hE)
	a = m.M
	o0 = 0
	o1 = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[25])))
	KK = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[120])))
	KL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	KM = m.Env.PyDict_SetItem(m, KJ, KK, KL)
	a = m.M
	if KM < o0 {
		ke = o0
		goto J
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o2 = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < o2 {
		goto ba
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = o3
	if o3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	o4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < o4 {
		goto bb
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = o5
	if o5 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bb:
	o6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < o6 {
		goto bc
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = o7
	if o7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bc:
	o8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < o8 {
		goto bd
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = o9
	if o9 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bd:
	pa = 0
	d1 = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[124])))
	KO = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[110])))
	KP = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[25])))
	KQ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[125])))
	cK = Fn10106(m, d1+873024, pa, KN, KO, KP, KQ)
	a = m.M
	if cK != 0 {
		goto gc
	}
	Em = pa
	En = 0
	goto aN
ga:
	KF = m.Env.PyObject_SetItem(m, aD, oU, oV)
	a = m.M
	oW = KF
	goto gb
gc:
	KR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	pb = 0
	pc = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[25])))
	KT = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[124])))
	KU = m.Env.PyDict_SetItem(m, KS, KT, cK)
	a = m.M
	if !(pb <= KU) {
		Em = pb
		En = cK
		goto aN
	}
	pd = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < pd {
		goto be
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = pe
	if pe != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
be:
	pf = 0
	d2 = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[126])))
	KW = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[110])))
	KX = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[25])))
	KY = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[127])))
	aK = Fn10106(m, d2+873040, pf, KV, KW, KX, KY)
	a = m.M
	if aK == 0 {
		Ej = pf
		Ek = 0
		goto aO
	}
	KZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	fN = 0
	K0 = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[128])))
	pg = m.Env.PyObject_CallObject(m, K1, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+56)) = pg
	if pg == fN {
		kd = fN
		goto K
	}
	K2 = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[120])))
	ph = Fn10102(m, K3)
	a = m.M
	if ph == 0 {
		kd = fN
		goto K
	}
	K4 = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	*(*int32)(unsafe.Add(a, uint32(K4)+8)) = ph
	K5 = m.G2
	*(*int32)(unsafe.Add(a, uint32(aK)+72)) = K5 + 5753
	pi = 0
	pj = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[25])))
	K7 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[126])))
	K8 = m.Env.PyDict_SetItem(m, K6, K7, aK)
	a = m.M
	if K8 < pi {
		kd = pi
		goto K
	}
	pk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < pk {
		goto bf
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = pl
	if pl != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bf:
	pm = 0
	d3 = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[129])))
	La = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[110])))
	Lb = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[25])))
	Lc = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[130])))
	aL = Fn10106(m, d3+873056, pm, K9, La, Lb, Lc)
	a = m.M
	if aL == 0 {
		Eg = pm
		Eh = 0
		goto aP
	}
	Ld = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	fO = 0
	Le = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[128])))
	pn = m.Env.PyObject_CallObject(m, Lf, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+56)) = pn
	if pn == fO {
		kc = fO
		goto L
	}
	Lg = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[120])))
	po = Fn10102(m, Lh)
	a = m.M
	if po == 0 {
		kc = fO
		goto L
	}
	Li = *(*int32)(unsafe.Add(a, uint32(aL)+56))
	*(*int32)(unsafe.Add(a, uint32(Li)+8)) = po
	Lj = m.G2
	*(*int32)(unsafe.Add(a, uint32(aL)+72)) = Lj + 5754
	pp = 0
	pq = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[25])))
	Ll = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[129])))
	Lm = m.Env.PyDict_SetItem(m, Lk, Ll, aL)
	a = m.M
	if Lm < pp {
		kc = pp
		goto L
	}
	pr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < pr {
		goto bg
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ps
	if ps != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bg:
	pt = 0
	Ln = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[43])))
	bD = Fn10102(m, Lo)
	a = m.M
	if bD == 0 {
		hG = 0
		j = dw
		k = pt
		l = hG
		n = 265
		o = hG
		p = hG
		goto b
	}
	Lp = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[131])))
	Lq = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(Lq)+72))
	if pv == 0 {
		goto gd
	}
	Lr = m.T0[pv].(func(*base.Module, int32, int32) int32)(m, bD, pu)
	a = m.M
	cL = Lr
ge:
	if cL != 0 {
		goto gf
	}
	pw = 0
	j = dw
	k = pt
	l = pw
	n = 265
	o = bD
	p = pw
	goto b
gd:
	Ls = m.Env.PyObject_GetAttr(m, bD, pu)
	a = m.M
	cL = Ls
	goto ge
gf:
	px = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < px {
		goto bh
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = py
	if py != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL
	S = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if S == 0 {
		Ed = 0
		Ee = cL
		goto aQ
	}
	pz = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < pz {
		goto bi
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = pA
	if pA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bi:
	pB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < pB {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = pB + 1
gg:
	q = Fn10107(m, S)
	a = m.M
	if q == 0 {
		Ed = S
		Ee = S
		goto aQ
	}
	pC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < pC {
		goto bj
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = pD
	if pD != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bj:
	aW = 1
	r = Fn10108(m, q)
	a = m.M
	if r == 0 {
		pE = 0
		j = aW
		k = q
		l = pE
		n = 265
		o = S
		p = pE
		goto b
	}
	hH = 0
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[51])))
	Lt = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[110])))
	hI = Fn10109(m, r, q, pG, pG, Lt, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hI
	if hI == hH {
		Ea = hH
		goto aS
	}
	if q == S {
		goto gh
	}
	pH = 0
	Lu = m.G1
	Lv = m.Env.PyDict_SetItemString(m, hI, Lu+89379, S)
	a = m.M
	if Lv < pH {
		Ea = pH
		goto aS
	}
gh:
	pI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < pI {
		goto bk
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = pJ
	if pJ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bk:
	pK = 0
	s = m.Env.PyList_New(m, pK)
	a = m.M
	if s == 0 {
		Eb = pK
		Ec = 0
		goto aR
	}
	pL = 274
	hJ = 0
	d4 = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[132])))
	Lx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[110])))
	Ly = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[25])))
	Lz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[133])))
	aX = Fn10106(m, d4+873072, hJ, Lw, Lx, Ly, Lz)
	a = m.M
	if aX == hJ {
		bj = hJ
		bk = pL
		goto n
	}
	LA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	LB = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(aX)+64)) = hK
	pM = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < pM {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = pM + 1
gi:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	LC = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	LD = m.G9
	LE = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[135])))
	if LC != LD {
		goto gj
	}
	LF = m.Env.PyDict_SetItem(m, hL, pN, aX)
	a = m.M
	pO = LF
gk:
	pP = 0
	if pP <= pO {
		goto gl
	}
	d = q
	e = pP
	f = pL
	g = s
	h = aX
	i = r
	goto a
gj:
	LG = m.Env.PyObject_SetItem(m, hL, pN, aX)
	a = m.M
	pO = LG
	goto gk
gl:
	pQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < pQ {
		goto bl
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = pR
	if pR != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bl:
	pS = 305
	hM = 0
	d5 = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[136])))
	LI = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[110])))
	LJ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[25])))
	LK = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[137])))
	bE = Fn10106(m, d5+873088, hM, LH, LI, LJ, LK)
	a = m.M
	if bE == hM {
		bj = hM
		bk = pS
		goto n
	}
	LL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	LM = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	LN = m.G9
	LO = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[138])))
	if LM != LN {
		goto gm
	}
	LP = m.Env.PyDict_SetItem(m, hN, pT, bE)
	a = m.M
	pU = LP
gn:
	pV = 0
	if pV <= pU {
		goto gp
	}
	d = q
	e = pV
	f = pS
	g = s
	h = bE
	i = r
	goto a
gm:
	LQ = m.Env.PyObject_SetItem(m, hN, pT, bE)
	a = m.M
	pU = LQ
	goto gn
gp:
	pW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < pW {
		goto bm
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = pX
	if pX != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bm:
	hO = 338
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		pY = 0
		d = q
		e = pY
		f = hO
		g = s
		h = pY
		i = r
		goto a
	}
	pZ = 0
	LR = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[139])))
	LT = m.G5
	LU = m.Env.PyDict_SetItem(m, bF, LS, LT)
	a = m.M
	if LU < pZ {
		D9 = pZ
		goto aT
	}
	hP = 0
	d6 = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[140])))
	LW = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[110])))
	LX = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[25])))
	LY = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[141])))
	aY = Fn10106(m, d6+873104, hP, LV, LW, LX, LY)
	a = m.M
	if aY == hP {
		D9 = hP
		goto aT
	}
	LZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+68)) = bF
	d7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d7 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d7 + 1
	if d7 == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d7
	if d7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
N:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L0 = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
	L3 = m.G9
	L4 = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(L4)+uint32(_consts[142])))
	if L0 != L3 {
		goto gq
	}
	L6 = m.Env.PyDict_SetItem(m, hQ, p0, aY)
	a = m.M
	p1 = L6
gr:
	if 0 <= p1 {
		goto gs
	}
	d = q
	e = aY
	f = hO
	g = s
	h = 0
	i = r
	goto a
gq:
	Ma = m.Env.PyObject_SetItem(m, hQ, p0, aY)
	a = m.M
	p1 = Ma
	goto gr
gs:
	p2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < p2 {
		goto bn
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = p3
	if p3 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bn:
	p4 = 420
	hR = 0
	d8 = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[143])))
	Mc = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[110])))
	Md = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[25])))
	Me = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[144])))
	bG = Fn10106(m, d8+873120, hR, Mb, Mc, Md, Me)
	a = m.M
	if bG == hR {
		bj = hR
		bk = p4
		goto n
	}
	Mf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Mg = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	Mh = m.G9
	Mi = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[145])))
	if Mg != Mh {
		goto gt
	}
	Mj = m.Env.PyDict_SetItem(m, hS, p5, bG)
	a = m.M
	p6 = Mj
gu:
	if 0 <= p6 {
		goto gv
	}
	d = q
	e = bG
	f = p4
	g = s
	h = 0
	i = r
	goto a
gt:
	Mk = m.Env.PyObject_SetItem(m, hS, p5, bG)
	a = m.M
	p6 = Mk
	goto gu
gv:
	p7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < p7 {
		goto bo
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = p8
	if p8 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bo:
	p9 = 449
	hT = 0
	d9 = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[146])))
	Mm = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[110])))
	Mn = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[25])))
	Mo = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[147])))
	bH = Fn10106(m, d9+873136, hT, Ml, Mm, Mn, Mo)
	a = m.M
	if bH == hT {
		bj = hT
		bk = p9
		goto n
	}
	Mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Mq = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	Mr = m.G9
	Ms = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[148])))
	if Mq != Mr {
		goto gw
	}
	Mt = m.Env.PyDict_SetItem(m, hU, qa, bH)
	a = m.M
	qb = Mt
gx:
	if 0 <= qb {
		goto gy
	}
	d = q
	e = bH
	f = p9
	g = s
	h = 0
	i = r
	goto a
gw:
	Mu = m.Env.PyObject_SetItem(m, hU, qa, bH)
	a = m.M
	qb = Mu
	goto gx
gy:
	qc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qc {
		goto bp
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qd
	if qd != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bp:
	qe = 454
	hV = 0
	ea = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[149])))
	Mw = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[110])))
	Mx = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[25])))
	My = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[150])))
	aZ = Fn10106(m, ea+873152, hV, Mv, Mw, Mx, My)
	a = m.M
	if aZ == hV {
		bj = hV
		bk = qe
		goto n
	}
	Mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	MA = m.Env.PyList_Append(m, s, aZ)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	MB = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	MC = m.G9
	MD = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[151])))
	if MB != MC {
		goto gz
	}
	ME = m.Env.PyDict_SetItem(m, hW, qf, aZ)
	a = m.M
	qg = ME
gA:
	if 0 <= qg {
		goto gB
	}
	d = q
	e = aZ
	f = qe
	g = s
	h = 0
	i = r
	goto a
gz:
	MF = m.Env.PyObject_SetItem(m, hW, qf, aZ)
	a = m.M
	qg = MF
	goto gA
gB:
	qh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < qh {
		goto bq
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qi
	if qi != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bq:
	qj = 466
	hX = 0
	eb = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[152])))
	MH = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[110])))
	MI = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[25])))
	MJ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[153])))
	a0 = Fn10106(m, eb+873168, hX, MG, MH, MI, MJ)
	a = m.M
	if a0 == hX {
		bj = hX
		bk = qj
		goto n
	}
	MK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	ML = m.Env.PyList_Append(m, s, a0)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	MM = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	MN = m.G9
	MO = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[154])))
	if MM != MN {
		goto gC
	}
	MP = m.Env.PyDict_SetItem(m, hY, qk, a0)
	a = m.M
	ql = MP
gD:
	if 0 <= ql {
		goto gE
	}
	d = q
	e = a0
	f = qj
	g = s
	h = 0
	i = r
	goto a
gC:
	MQ = m.Env.PyObject_SetItem(m, hY, qk, a0)
	a = m.M
	ql = MQ
	goto gD
gE:
	qm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < qm {
		goto br
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = qn
	if qn != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
br:
	qo = 471
	hZ = 0
	ec = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[155])))
	MS = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[110])))
	MT = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[25])))
	MU = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[156])))
	bI = Fn10106(m, ec+873184, hZ, MR, MS, MT, MU)
	a = m.M
	if bI == hZ {
		bj = hZ
		bk = qo
		goto n
	}
	MV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	MW = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	MX = m.G9
	MY = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[157])))
	if MW != MX {
		goto gF
	}
	MZ = m.Env.PyDict_SetItem(m, h0, qp, bI)
	a = m.M
	qq = MZ
gG:
	if 0 <= qq {
		goto gH
	}
	d = q
	e = bI
	f = qo
	g = s
	h = 0
	i = r
	goto a
gF:
	M0 = m.Env.PyObject_SetItem(m, h0, qp, bI)
	a = m.M
	qq = M0
	goto gG
gH:
	qr = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qr {
		goto bs
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = qs
	if qs != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bs:
	qt = 477
	h1 = 0
	ed = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[158])))
	M2 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[110])))
	M3 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[25])))
	M4 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[159])))
	bJ = Fn10106(m, ed+873200, h1, M1, M2, M3, M4)
	a = m.M
	if bJ == h1 {
		bj = h1
		bk = qt
		goto n
	}
	M5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	M6 = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	M7 = m.G9
	M8 = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(M8)+uint32(_consts[160])))
	if M6 != M7 {
		goto gI
	}
	M9 = m.Env.PyDict_SetItem(m, h2, qu, bJ)
	a = m.M
	qv = M9
gJ:
	if 0 <= qv {
		goto gK
	}
	d = q
	e = bJ
	f = qt
	g = s
	h = 0
	i = r
	goto a
gI:
	Na = m.Env.PyObject_SetItem(m, h2, qu, bJ)
	a = m.M
	qv = Na
	goto gJ
gK:
	qw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < qw {
		goto bt
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = qx
	if qx != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bt:
	qy = 487
	h3 = 0
	ee = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[161])))
	Nc = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[110])))
	Nd = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[25])))
	Ne = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[162])))
	a1 = Fn10106(m, ee+873216, h3, Nb, Nc, Nd, Ne)
	a = m.M
	if a1 == h3 {
		bj = h3
		bk = qy
		goto n
	}
	Nf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	Ng = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(Ng)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(a1)+64)) = h4
	qz = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < qz {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = qz + 1
gL:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Nh = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	Ni = m.G9
	Nj = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[164])))
	if Nh != Ni {
		goto gM
	}
	Nk = m.Env.PyDict_SetItem(m, h5, qA, a1)
	a = m.M
	qB = Nk
gN:
	if 0 <= qB {
		goto gO
	}
	d = q
	e = a1
	f = qy
	g = s
	h = 0
	i = r
	goto a
gM:
	Nl = m.Env.PyObject_SetItem(m, h5, qA, a1)
	a = m.M
	qB = Nl
	goto gN
gO:
	qC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < qC {
		goto bu
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = qD
	if qD != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bu:
	qE = 527
	ef = m.G1
	qF = 0
	Nm = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[165])))
	Nn = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[110])))
	No = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[25])))
	Np = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[166])))
	bK = Fn10106(m, ef+873232, qF, Nm, Nn, No, Np)
	a = m.M
	if bK == qF {
		J = qE
		goto g
	}
	Nq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Nr = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	Ns = m.G9
	Nt = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[167])))
	if Nr != Ns {
		goto gP
	}
	Nu = m.Env.PyDict_SetItem(m, h6, qG, bK)
	a = m.M
	qH = Nu
gQ:
	if 0 <= qH {
		goto gR
	}
	d = q
	e = bK
	f = qE
	g = s
	h = 0
	i = r
	goto a
gP:
	Nv = m.Env.PyObject_SetItem(m, h6, qG, bK)
	a = m.M
	qH = Nv
	goto gQ
gR:
	qI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < qI {
		goto bv
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = qJ
	if qJ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bv:
	qK = 561
	eg = m.G1
	qL = 0
	Nw = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[168])))
	Nx = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[110])))
	Ny = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[25])))
	Nz = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[169])))
	bL = Fn10106(m, eg+873248, qL, Nw, Nx, Ny, Nz)
	a = m.M
	if bL == qL {
		J = qK
		goto g
	}
	NA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NB = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	NC = m.G9
	ND = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(ND)+uint32(_consts[170])))
	if NB != NC {
		goto gS
	}
	NE = m.Env.PyDict_SetItem(m, h7, qM, bL)
	a = m.M
	qN = NE
gT:
	if 0 <= qN {
		goto gU
	}
	d = q
	e = bL
	f = qK
	g = s
	h = 0
	i = r
	goto a
gS:
	NF = m.Env.PyObject_SetItem(m, h7, qM, bL)
	a = m.M
	qN = NF
	goto gT
gU:
	qO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < qO {
		goto bw
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qP
	if qP != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bw:
	qQ = 577
	eh = m.G1
	qR = 0
	NG = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[171])))
	NH = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[110])))
	NI = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[25])))
	NJ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[172])))
	bM = Fn10106(m, eh+873264, qR, NG, NH, NI, NJ)
	a = m.M
	if bM == qR {
		J = qQ
		goto g
	}
	NK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NL = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	NM = m.G9
	NN = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[173])))
	if NL != NM {
		goto gV
	}
	NO = m.Env.PyDict_SetItem(m, h8, qS, bM)
	a = m.M
	qT = NO
gW:
	if 0 <= qT {
		goto gX
	}
	d = q
	e = bM
	f = qQ
	g = s
	h = 0
	i = r
	goto a
gV:
	NP = m.Env.PyObject_SetItem(m, h8, qS, bM)
	a = m.M
	qT = NP
	goto gW
gX:
	qU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qU {
		goto bx
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qV
	if qV != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bx:
	qW = 602
	ei = m.G1
	qX = 0
	NQ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[174])))
	NR = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[110])))
	NS = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[25])))
	NT = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[175])))
	bN = Fn10106(m, ei+873280, qX, NQ, NR, NS, NT)
	a = m.M
	if bN == qX {
		J = qW
		goto g
	}
	NU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NV = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	NW = m.G9
	NX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[176])))
	if NV != NW {
		goto gY
	}
	NY = m.Env.PyDict_SetItem(m, h9, qY, bN)
	a = m.M
	qZ = NY
gZ:
	if 0 <= qZ {
		goto g0
	}
	d = q
	e = bN
	f = qW
	g = s
	h = 0
	i = r
	goto a
gY:
	NZ = m.Env.PyObject_SetItem(m, h9, qY, bN)
	a = m.M
	qZ = NZ
	goto gZ
g0:
	q0 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < q0 {
		goto by
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = q1
	if q1 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
by:
	q2 = 626
	ej = m.G1
	q3 = 0
	N0 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[177])))
	N1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[110])))
	N2 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[25])))
	N3 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[178])))
	a2 = Fn10106(m, ej+873296, q3, N0, N1, N2, N3)
	a = m.M
	if a2 == q3 {
		J = q2
		goto g
	}
	N4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	N5 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(a2)+64)) = ia
	q4 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < q4 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = q4 + 1
g1:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N6 = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	N7 = m.G9
	N8 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[179])))
	if N6 != N7 {
		goto g2
	}
	N9 = m.Env.PyDict_SetItem(m, ib, q5, a2)
	a = m.M
	q6 = N9
g3:
	if 0 <= q6 {
		goto g4
	}
	d = q
	e = a2
	f = q2
	g = s
	h = 0
	i = r
	goto a
g2:
	Oa = m.Env.PyObject_SetItem(m, ib, q5, a2)
	a = m.M
	q6 = Oa
	goto g3
g4:
	q7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < q7 {
		goto bz
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = q8
	if q8 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bz:
	q9 = 646
	ek = m.G1
	ra = 0
	Ob = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[180])))
	Oc = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[110])))
	Od = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[25])))
	Oe = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[181])))
	bO = Fn10106(m, ek+873312, ra, Ob, Oc, Od, Oe)
	a = m.M
	if bO == ra {
		J = q9
		goto g
	}
	Of = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Og = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	Oh = m.G9
	Oi = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[182])))
	if Og != Oh {
		goto g5
	}
	Oj = m.Env.PyDict_SetItem(m, ic, rb, bO)
	a = m.M
	rc = Oj
g6:
	if 0 <= rc {
		goto g7
	}
	d = q
	e = bO
	f = q9
	g = s
	h = 0
	i = r
	goto a
g5:
	Ok = m.Env.PyObject_SetItem(m, ic, rb, bO)
	a = m.M
	rc = Ok
	goto g6
g7:
	rd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < rd {
		goto bA
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = re
	if re != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bA:
	rf = 670
	el = m.G1
	rg = 0
	Ol = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[183])))
	Om = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[110])))
	On = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[25])))
	Oo = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[184])))
	bP = Fn10106(m, el+873328, rg, Ol, Om, On, Oo)
	a = m.M
	if bP == rg {
		J = rf
		goto g
	}
	Op = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Oq = *(*int32)(unsafe.Add(a, uint32(id)+4))
	Or = m.G9
	Os = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(Os)+uint32(_consts[185])))
	if Oq != Or {
		goto g8
	}
	Ot = m.Env.PyDict_SetItem(m, id, rh, bP)
	a = m.M
	ri = Ot
g9:
	if 0 <= ri {
		goto ha
	}
	d = q
	e = bP
	f = rf
	g = s
	h = 0
	i = r
	goto a
g8:
	Ou = m.Env.PyObject_SetItem(m, id, rh, bP)
	a = m.M
	ri = Ou
	goto g9
ha:
	rj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < rj {
		goto bB
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = rk
	if rk != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bB:
	rl = 697
	em = m.G1
	rm = 0
	Ov = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[186])))
	Ow = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[110])))
	Ox = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[25])))
	Oy = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[187])))
	bQ = Fn10106(m, em+873344, rm, Ov, Ow, Ox, Oy)
	a = m.M
	if bQ == rm {
		J = rl
		goto g
	}
	Oz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(b)+84))
	OA = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	OB = m.G9
	OC = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[188])))
	if OA != OB {
		goto hb
	}
	OD = m.Env.PyDict_SetItem(m, ie, rn, bQ)
	a = m.M
	ro = OD
hc:
	if 0 <= ro {
		goto hd
	}
	d = q
	e = bQ
	f = rl
	g = s
	h = 0
	i = r
	goto a
hb:
	OE = m.Env.PyObject_SetItem(m, ie, rn, bQ)
	a = m.M
	ro = OE
	goto hc
hd:
	rp = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < rp {
		goto bC
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = rq
	if rq != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bC:
	rr = 705
	en = m.G1
	rs = 0
	OF = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[189])))
	OG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[110])))
	OH = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[25])))
	OI = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[190])))
	a3 = Fn10106(m, en+873360, rs, OF, OG, OH, OI)
	a = m.M
	if a3 == rs {
		J = rr
		goto g
	}
	OJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	OK = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(a3)+64)) = ig
	rt = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < rt {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = rt + 1
he:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+84))
	OL = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	OM = m.G9
	ON = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[192])))
	if OL != OM {
		goto hf
	}
	OO = m.Env.PyDict_SetItem(m, ih, ru, a3)
	a = m.M
	rv = OO
hg:
	if 0 <= rv {
		goto hh
	}
	d = q
	e = a3
	f = rr
	g = s
	h = 0
	i = r
	goto a
hf:
	OP = m.Env.PyObject_SetItem(m, ih, ru, a3)
	a = m.M
	rv = OP
	goto hg
hh:
	rw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < rw {
		goto bD
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = rx
	if rx != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bD:
	ry = 724
	eo = m.G1
	rz = 0
	OQ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[193])))
	OR = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[110])))
	OS = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[25])))
	OT = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[194])))
	a4 = Fn10106(m, eo+873376, rz, OQ, OR, OS, OT)
	a = m.M
	if a4 == rz {
		J = ry
		goto g
	}
	OU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	OV = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(OV)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = ii
	rA = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < rA {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = rA + 1
hi:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+84))
	OW = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	OX = m.G9
	OY = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[195])))
	if OW != OX {
		goto hj
	}
	OZ = m.Env.PyDict_SetItem(m, ij, rB, a4)
	a = m.M
	rC = OZ
hk:
	if 0 <= rC {
		goto hl
	}
	d = q
	e = a4
	f = ry
	g = s
	h = 0
	i = r
	goto a
hj:
	O0 = m.Env.PyObject_SetItem(m, ij, rB, a4)
	a = m.M
	rC = O0
	goto hk
hl:
	rD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < rD {
		goto bE
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = rE
	if rE != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bE:
	rF = 733
	ep = m.G1
	rG = 0
	O1 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[196])))
	O2 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[110])))
	O3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[25])))
	O4 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[197])))
	aM = Fn10106(m, ep+873392, rG, O1, O2, O3, O4)
	a = m.M
	if aM == rG {
		J = rF
		goto g
	}
	O5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	O6 = m.Env.PyList_Append(m, s, aM)
	a = m.M
	O7 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(aM)+64)) = ik
	rH = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < rH {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(ik))) = rH + 1
hm:
	il = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O8 = *(*int32)(unsafe.Add(a, uint32(il)+4))
	O9 = m.G9
	Pa = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(Pa)+uint32(_consts[198])))
	if O8 != O9 {
		goto hn
	}
	Pb = m.Env.PyDict_SetItem(m, il, rI, aM)
	a = m.M
	rJ = Pb
ho:
	if 0 <= rJ {
		goto hp
	}
	d = q
	e = aM
	f = rF
	g = s
	h = 0
	i = r
	goto a
hn:
	Pc = m.Env.PyObject_SetItem(m, il, rI, aM)
	a = m.M
	rJ = Pc
	goto ho
hp:
	rK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < rK {
		goto bF
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = rL
	if rL != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bF:
	rM = 750
	eq = m.G1
	rN = 0
	Pd = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[199])))
	Pe = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[110])))
	Pf = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[25])))
	Pg = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[200])))
	bR = Fn10106(m, eq+873408, rN, Pd, Pe, Pf, Pg)
	a = m.M
	if bR == rN {
		J = rM
		goto g
	}
	Ph = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Pi = *(*int32)(unsafe.Add(a, uint32(im)+4))
	Pj = m.G9
	Pk = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[201])))
	if Pi != Pj {
		goto hq
	}
	Pl = m.Env.PyDict_SetItem(m, im, rO, bR)
	a = m.M
	rP = Pl
hr:
	if 0 <= rP {
		goto hs
	}
	d = q
	e = bR
	f = rM
	g = s
	h = 0
	i = r
	goto a
hq:
	Pm = m.Env.PyObject_SetItem(m, im, rO, bR)
	a = m.M
	rP = Pm
	goto hr
hs:
	rQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < rQ {
		goto bG
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = rR
	if rR != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bG:
	rS = 764
	er = m.G1
	rT = 0
	Pn = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[202])))
	Po = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[110])))
	Pp = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[25])))
	Pq = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[203])))
	bS = Fn10106(m, er+873424, rT, Pn, Po, Pp, Pq)
	a = m.M
	if bS == rT {
		J = rS
		goto g
	}
	Pr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ps = *(*int32)(unsafe.Add(a, uint32(in)+4))
	Pt = m.G9
	Pu = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[204])))
	if Ps != Pt {
		goto ht
	}
	Pv = m.Env.PyDict_SetItem(m, in, rU, bS)
	a = m.M
	rV = Pv
hu:
	if 0 <= rV {
		goto hv
	}
	d = q
	e = bS
	f = rS
	g = s
	h = 0
	i = r
	goto a
ht:
	Pw = m.Env.PyObject_SetItem(m, in, rU, bS)
	a = m.M
	rV = Pw
	goto hu
hv:
	rW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < rW {
		goto bH
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = rX
	if rX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bH:
	rY = 777
	es = m.G1
	rZ = 0
	Px = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[205])))
	Py = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[110])))
	Pz = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[25])))
	PA = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[206])))
	bT = Fn10106(m, es+873440, rZ, Px, Py, Pz, PA)
	a = m.M
	if bT == rZ {
		J = rY
		goto g
	}
	PB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(b)+84))
	PC = *(*int32)(unsafe.Add(a, uint32(io)+4))
	PD = m.G9
	PE = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(PE)+uint32(_consts[207])))
	if PC != PD {
		goto hw
	}
	PF = m.Env.PyDict_SetItem(m, io, r0, bT)
	a = m.M
	r1 = PF
hx:
	if 0 <= r1 {
		goto hy
	}
	d = q
	e = bT
	f = rY
	g = s
	h = 0
	i = r
	goto a
hw:
	PG = m.Env.PyObject_SetItem(m, io, r0, bT)
	a = m.M
	r1 = PG
	goto hx
hy:
	r2 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < r2 {
		goto bI
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = r3
	if r3 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bI:
	r4 = 780
	et = m.G1
	r5 = 0
	PH = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[208])))
	PI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[110])))
	PJ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[25])))
	PK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[209])))
	a5 = Fn10106(m, et+873456, r5, PH, PI, PJ, PK)
	a = m.M
	if a5 == r5 {
		J = r4
		goto g
	}
	PL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	PM = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(a5)+64)) = ip
	r6 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < r6 {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = r6 + 1
hz:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	PN = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	PO = m.G9
	PP = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(PP)+uint32(_consts[210])))
	if PN != PO {
		goto hA
	}
	PQ = m.Env.PyDict_SetItem(m, iq, r7, a5)
	a = m.M
	r8 = PQ
hB:
	if 0 <= r8 {
		goto hC
	}
	d = q
	e = a5
	f = r4
	g = s
	h = 0
	i = r
	goto a
hA:
	PR = m.Env.PyObject_SetItem(m, iq, r7, a5)
	a = m.M
	r8 = PR
	goto hB
hC:
	r9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < r9 {
		goto bJ
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = sa
	if sa != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bJ:
	sb = 800
	eu = m.G1
	sc = 0
	PS = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[211])))
	PT = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[110])))
	PU = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[25])))
	PV = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[212])))
	bU = Fn10106(m, eu+873472, sc, PS, PT, PU, PV)
	a = m.M
	if bU == sc {
		J = sb
		goto g
	}
	PW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(b)+84))
	PX = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	PY = m.G9
	PZ = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[213])))
	if PX != PY {
		goto hD
	}
	P0 = m.Env.PyDict_SetItem(m, ir, sd, bU)
	a = m.M
	se = P0
hE:
	if 0 <= se {
		goto hF
	}
	d = q
	e = bU
	f = sb
	g = s
	h = 0
	i = r
	goto a
hD:
	P1 = m.Env.PyObject_SetItem(m, ir, sd, bU)
	a = m.M
	se = P1
	goto hE
hF:
	sf = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < sf {
		goto bK
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = sg
	if sg != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bK:
	sh = 808
	ev = m.G1
	si = 0
	P2 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[214])))
	P3 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[110])))
	P4 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[25])))
	P5 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[215])))
	bV = Fn10106(m, ev+873488, si, P2, P3, P4, P5)
	a = m.M
	if bV == si {
		J = sh
		goto g
	}
	P6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(b)+84))
	P7 = *(*int32)(unsafe.Add(a, uint32(is)+4))
	P8 = m.G9
	P9 = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[216])))
	if P7 != P8 {
		goto hG
	}
	Qa = m.Env.PyDict_SetItem(m, is, sj, bV)
	a = m.M
	sk = Qa
hH:
	if 0 <= sk {
		goto hI
	}
	d = q
	e = bV
	f = sh
	g = s
	h = 0
	i = r
	goto a
hG:
	Qb = m.Env.PyObject_SetItem(m, is, sj, bV)
	a = m.M
	sk = Qb
	goto hH
hI:
	sl = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < sl {
		goto bL
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = sm
	if sm != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bL:
	sn = 813
	ew = m.G1
	so = 0
	Qc = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[217])))
	Qd = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[110])))
	Qe = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[25])))
	Qf = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[218])))
	bW = Fn10106(m, ew+873504, so, Qc, Qd, Qe, Qf)
	a = m.M
	if bW == so {
		J = sn
		goto g
	}
	Qg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Qh = *(*int32)(unsafe.Add(a, uint32(it)+4))
	Qi = m.G9
	Qj = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(Qj)+uint32(_consts[219])))
	if Qh != Qi {
		goto hJ
	}
	Qk = m.Env.PyDict_SetItem(m, it, sp, bW)
	a = m.M
	sq = Qk
hK:
	if 0 <= sq {
		goto hL
	}
	d = q
	e = bW
	f = sn
	g = s
	h = 0
	i = r
	goto a
hJ:
	Ql = m.Env.PyObject_SetItem(m, it, sp, bW)
	a = m.M
	sq = Ql
	goto hK
hL:
	sr = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < sr {
		goto bM
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ss
	if ss != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bM:
	st = 836
	ex = m.G1
	su = 0
	Qm = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[220])))
	Qn = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[110])))
	Qo = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[25])))
	Qp = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[221])))
	bX = Fn10106(m, ex+873520, su, Qm, Qn, Qo, Qp)
	a = m.M
	if bX == su {
		J = st
		goto g
	}
	Qq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Qr = *(*int32)(unsafe.Add(a, uint32(iu)+4))
	Qs = m.G9
	Qt = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[222])))
	if Qr != Qs {
		goto hM
	}
	Qu = m.Env.PyDict_SetItem(m, iu, sv, bX)
	a = m.M
	sw = Qu
hN:
	if 0 <= sw {
		goto hO
	}
	d = q
	e = bX
	f = st
	g = s
	h = 0
	i = r
	goto a
hM:
	Qv = m.Env.PyObject_SetItem(m, iu, sv, bX)
	a = m.M
	sw = Qv
	goto hN
hO:
	sx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < sx {
		goto bN
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = sy
	if sy != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bN:
	sz = 848
	ey = m.G1
	sA = 0
	Qw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[223])))
	Qx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[110])))
	Qy = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[25])))
	Qz = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[224])))
	bY = Fn10106(m, ey+873536, sA, Qw, Qx, Qy, Qz)
	a = m.M
	if bY == sA {
		J = sz
		goto g
	}
	QA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	QB = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	QC = m.G9
	QD = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[225])))
	if QB != QC {
		goto hP
	}
	QE = m.Env.PyDict_SetItem(m, iv, sB, bY)
	a = m.M
	sC = QE
hQ:
	if 0 <= sC {
		goto hR
	}
	d = q
	e = bY
	f = sz
	g = s
	h = 0
	i = r
	goto a
hP:
	QF = m.Env.PyObject_SetItem(m, iv, sB, bY)
	a = m.M
	sC = QF
	goto hQ
hR:
	sD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < sD {
		goto bO
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = sE
	if sE != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bO:
	QG = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[51])))
	QI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bZ = Fn10110(m, r, QH, q, QI)
	a = m.M
	if bZ == 0 {
		sF = 0
		d = q
		e = sF
		f = 265
		g = s
		h = sF
		i = r
		goto a
	}
	QJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	Fn10113(m, s, bZ)
	a = m.M
	sG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < sG {
		goto bP
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = sH
	if sH != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bP:
	sI = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[25])))
	QL = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[51])))
	QM = m.Env.PyDict_SetItem(m, QK, QL, bZ)
	a = m.M
	if !(0 <= QM) {
		sJ = 0
		d = q
		e = bZ
		f = 265
		g = sJ
		h = sJ
		i = r
		goto a
	}
	sK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < sK {
		goto bQ
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = sL
	if sL != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bQ:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	sM = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < sM {
		goto bR
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = sN
	if sN != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	sO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < sO {
		goto bS
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = sP
	if sP != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bS:
	sQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < sQ {
		goto bT
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = sR
	if sR != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bT:
	sS = 0
	ez = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[226])))
	QO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[110])))
	QP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[25])))
	QQ = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[227])))
	cM = Fn10106(m, ez+873552, sS, QN, QO, QP, QQ)
	a = m.M
	if cM == 0 {
		D6 = sS
		D7 = 0
		goto aU
	}
	QR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cM)
	a = m.M
	sT = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[25])))
	QT = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[226])))
	QU = m.Env.PyDict_SetItem(m, QS, QT, cM)
	a = m.M
	if !(0 <= QU) {
		D6 = cM
		D7 = 0
		goto aU
	}
	sU = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < sU {
		goto bU
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = sV
	if sV != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bU:
	sW = 0
	ix = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[28])))
	sX = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[52])))
	QW = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[110])))
	c = Fn10109(m, sW, QV, sX, sX, QW, sW)
	a = m.M
	if c != 0 {
		goto hS
	}
	iy = 0
	v9 = aW
	wa = iy
	wb = iy
	wc = iy
hT:
	j = v9
	k = wa
	l = 0
	n = 869
	o = wb
	p = wc
	goto b
w:
	u = fa
	v = fb
	w = 0
	x = fc
	goto c
bV:
	D2 = 0
	j = t
	k = c
	l = aw
	n = 1395
	o = D2
	p = D2
	goto b
hU:
	V0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	wd = m.G1
	V1 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[25])))
	V2 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[52])))
	V3 = m.Env.PyDict_SetItem(m, V1, V2, cR)
	a = m.M
	if 0 <= V3 {
		goto hV
	}
	we = 0
	j = t
	k = c
	l = cR
	n = 869
	o = we
	p = we
	goto b
hS:
	QX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QY = m.G9
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[228])))
	s0 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[229])))
	if QX != QY {
		goto hW
	}
	QZ = m.Env.PyDict_SetItem(m, c, s0, sZ)
	a = m.M
	s1 = QZ
hX:
	s2 = 0
	if s2 <= s1 {
		goto hY
	}
	y = aW
	z = 871
	A = s2
	goto d
hW:
	Q0 = m.Env.PyObject_SetItem(m, c, s0, sZ)
	a = m.M
	s1 = Q0
	goto hX
hY:
	Q1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q2 = m.G9
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[230])))
	s5 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[231])))
	if Q1 != Q2 {
		goto hZ
	}
	Q3 = m.Env.PyDict_SetItem(m, c, s5, s4)
	a = m.M
	s6 = Q3
h0:
	iz = 0
	if iz <= s6 {
		goto h1
	}
	y = aW
	z = 872
	A = iz
	goto d
hZ:
	Q4 = m.Env.PyObject_SetItem(m, c, s5, s4)
	a = m.M
	s6 = Q4
	goto h0
h1:
	Q5 = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[51])))
	cN = Fn10102(m, Q6)
	a = m.M
	if cN == 0 {
		y = aW
		z = 874
		A = iz
		goto d
	}
	Q7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q8 = m.G9
	Q9 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[232])))
	if Q7 != Q8 {
		goto h2
	}
	Ra = m.Env.PyDict_SetItem(m, c, s7, cN)
	a = m.M
	s8 = Ra
h3:
	s9 = 0
	if s9 <= s8 {
		goto h4
	}
	E = c
	F = 874
	G = s9
	H = cN
	goto f
h2:
	Rb = m.Env.PyObject_SetItem(m, c, s7, cN)
	a = m.M
	s8 = Rb
	goto h3
h4:
	ta = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ta {
		goto bW
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = tb
	if tb != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bW:
	Rc = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[70])))
	cO = Fn10102(m, Rd)
	a = m.M
	if cO == 0 {
		y = aW
		z = 875
		A = 0
		goto d
	}
	Re = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Rf = m.G9
	Rg = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[233])))
	if Re != Rf {
		goto h5
	}
	Rh = m.Env.PyDict_SetItem(m, c, tc, cO)
	a = m.M
	td = Rh
h6:
	te = 0
	if te <= td {
		goto h7
	}
	E = c
	F = 875
	G = te
	H = cO
	goto f
h5:
	Ri = m.Env.PyObject_SetItem(m, c, tc, cO)
	a = m.M
	td = Ri
	goto h6
h7:
	tf = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < tf {
		goto bX
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = tg
	if tg != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bX:
	Rj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Rk = m.G9
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[234])))
	tj = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[235])))
	if Rj != Rk {
		goto h8
	}
	Rl = m.Env.PyDict_SetItem(m, c, tj, ti)
	a = m.M
	tk = Rl
h9:
	tl = 0
	if tl <= tk {
		goto ia
	}
	y = aW
	z = 876
	A = tl
	goto d
h8:
	Rm = m.Env.PyObject_SetItem(m, c, tj, ti)
	a = m.M
	tk = Rm
	goto h9
ia:
	Rn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ro = m.G9
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[236])))
	to = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[237])))
	if Rn != Ro {
		goto ib
	}
	Rp = m.Env.PyDict_SetItem(m, c, to, tn)
	a = m.M
	tp = Rp
ic:
	tq = 0
	if tq <= tp {
		goto id
	}
	y = aW
	z = 877
	A = tq
	goto d
ib:
	Rq = m.Env.PyObject_SetItem(m, c, to, tn)
	a = m.M
	tp = Rq
	goto ic
id:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	iA = 1
	eA = m.G1
	Rr = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[238])))
	Rs = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[110])))
	Rt = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[25])))
	Ru = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[239])))
	dx = Fn10106(m, eA+873568, iA, Rr, Rs, Rt, Ru)
	a = m.M
	if dx == 0 {
		iB = 0
		j = iA
		k = c
		l = iB
		n = 879
		o = iB
		p = iB
		goto b
	}
	Rv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dx
	Rw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Rw
	Rx = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[240])))
	tr = 0
	cP = Fn10105(m, Ry, b+100, -2147483647, tr)
	a = m.M
	Rz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10088(m, Rz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tr
	ts = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ts {
		goto bY
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = tt
	if tt != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bY:
	if cP == 0 {
		iC = 0
		j = iA
		k = c
		l = iC
		n = 879
		o = iC
		p = iC
		goto b
	}
	RA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RB = m.G9
	RC = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[241])))
	if RA != RB {
		goto ie
	}
	RD = m.Env.PyDict_SetItem(m, c, tu, cP)
	a = m.M
	tv = RD
ig:
	tw = 0
	if tw <= tv {
		goto ih
	}
	E = c
	F = 879
	G = tw
	H = cP
	goto f
ie:
	RE = m.Env.PyObject_SetItem(m, c, tu, cP)
	a = m.M
	tv = RE
	goto ig
ih:
	tx = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < tx {
		goto bZ
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ty
	if ty != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bZ:
	iD = 1
	eB = m.G1
	RF = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[242])))
	RG = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[110])))
	RH = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[25])))
	RI = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[243])))
	iE = Fn10106(m, eB+873584, iD, RF, RG, RH, RI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iE
	tz = 885
	if iE == 0 {
		j9 = iD
		ka = c
		kb = tz
		goto aK
	}
	RJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iE)
	a = m.M
	tA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = tA
	RK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = RK
	RL = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(RL)+uint32(_consts[240])))
	cQ = Fn10105(m, RM, b+100, -2147483647, tA)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	tB = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < tB {
		goto b0
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = tC
	if tC != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
b0:
	tD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tD
	if cQ == tD {
		j9 = iD
		ka = c
		kb = tz
		goto aK
	}
	RN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RO = m.G9
	RP = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[244])))
	if RN != RO {
		goto ii
	}
	RQ = m.Env.PyDict_SetItem(m, c, tE, cQ)
	a = m.M
	tF = RQ
ij:
	tG = 0
	if tG <= tF {
		goto ik
	}
	E = c
	F = 885
	G = tG
	H = cQ
	goto f
ii:
	RR = m.Env.PyObject_SetItem(m, c, tE, cQ)
	a = m.M
	tF = RR
	goto ij
ik:
	tH = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < tH {
		goto b1
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = tI
	if tI != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
b1:
	tJ = 0
	t = 1
	eC = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[245])))
	RT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[110])))
	RU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[25])))
	RV = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[246])))
	ab = Fn10106(m, eC+873600, tJ, RS, RT, RU, RV)
	a = m.M
	if ab == 0 {
		y = t
		z = 917
		A = tJ
		goto d
	}
	RW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[128])))
	tK = 0
	tL = m.Env.PyObject_CallObject(m, RY, tK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = tL
	fP = 917
	if tL == tK {
		bn = c
		bo = fP
		bp = ab
		goto m
	}
	RZ = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[45])))
	eD = Fn10102(m, R0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eD
	if eD == 0 {
		bn = c
		bo = fP
		bp = ab
		goto m
	}
	R1 = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[247])))
	R2 = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(R2)+72))
	if tN == 0 {
		goto il
	}
	R3 = m.T0[tN].(func(*base.Module, int32, int32) int32)(m, eD, tM)
	a = m.M
	iG = R3
im:
	if iG == 0 {
		bn = c
		bo = fP
		bp = ab
		goto m
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	tO = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < tO {
		goto b2
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = tP
	if tP != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
b2:
	R5 = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	*(*int32)(unsafe.Add(a, uint32(R5)+8)) = iG
	R6 = m.G2
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = R6 + 5755
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	R7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R8 = m.G9
	R9 = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[135])))
	if R7 != R8 {
		goto in
	}
	Sa = m.Env.PyDict_SetItem(m, c, tQ, ab)
	a = m.M
	tR = Sa
io:
	if tR < 0 {
		bn = c
		bo = fP
		bp = ab
		goto m
	}
	tS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < tS {
		goto b3
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = tT
	if tT != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b3:
	tU = 0
	eE = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[248])))
	Sd = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[110])))
	Se = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[25])))
	Sf = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[249])))
	a6 = Fn10106(m, eE+873616, tU, Sc, Sd, Se, Sf)
	a = m.M
	if a6 != 0 {
		goto ip
	}
	y = t
	z = 941
	A = tU
	goto d
il:
	R4 = m.Env.PyObject_GetAttr(m, eD, tM)
	a = m.M
	iG = R4
	goto im
in:
	Sb = m.Env.PyObject_SetItem(m, c, tQ, ab)
	a = m.M
	tR = Sb
	goto io
ip:
	Sg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	Sh = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(a6)+64)) = iI
	tV = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < tV {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(iI))) = tV + 1
iq:
	Si = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Sj = m.G9
	Sk = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[251])))
	if Si != Sj {
		goto ir
	}
	Sl = m.Env.PyDict_SetItem(m, c, tW, a6)
	a = m.M
	tX = Sl
is:
	tY = 0
	if tY <= tX {
		goto it
	}
	E = c
	F = 941
	G = tY
	H = a6
	goto f
ir:
	Sm = m.Env.PyObject_SetItem(m, c, tW, a6)
	a = m.M
	tX = Sm
	goto is
it:
	tZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < tZ {
		goto b4
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = t0
	if t0 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b4:
	t1 = 0
	eF = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[252])))
	So = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[110])))
	Sp = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[25])))
	Sq = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[253])))
	b0 = Fn10106(m, eF+873632, t1, Sn, So, Sp, Sq)
	a = m.M
	if b0 == 0 {
		y = t
		z = 977
		A = t1
		goto d
	}
	Sr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	Ss = *(*int32)(unsafe.Add(a, uint32(c)+4))
	St = m.G9
	Su = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[254])))
	if Ss != St {
		goto iu
	}
	Sv = m.Env.PyDict_SetItem(m, c, t2, b0)
	a = m.M
	t3 = Sv
iv:
	t4 = 0
	if t4 <= t3 {
		goto iw
	}
	E = c
	F = 977
	G = t4
	H = b0
	goto f
iu:
	Sw = m.Env.PyObject_SetItem(m, c, t2, b0)
	a = m.M
	t3 = Sw
	goto iv
iw:
	t5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < t5 {
		goto b5
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = t6
	if t6 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
b5:
	t7 = 0
	eG = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[255])))
	Sy = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[110])))
	Sz = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[25])))
	SA = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[256])))
	b1 = Fn10106(m, eG+873648, t7, Sx, Sy, Sz, SA)
	a = m.M
	if b1 == 0 {
		y = t
		z = 997
		A = t7
		goto d
	}
	SB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	SC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SD = m.G9
	SE = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[257])))
	if SC != SD {
		goto ix
	}
	SF = m.Env.PyDict_SetItem(m, c, t8, b1)
	a = m.M
	t9 = SF
iy:
	ua = 0
	if ua <= t9 {
		goto iz
	}
	E = c
	F = 997
	G = ua
	H = b1
	goto f
ix:
	SG = m.Env.PyObject_SetItem(m, c, t8, b1)
	a = m.M
	t9 = SG
	goto iy
iz:
	ub = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ub {
		goto b6
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = uc
	if uc != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
b6:
	ud = 0
	eH = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[258])))
	SI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[110])))
	SJ = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[25])))
	SK = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[259])))
	b2 = Fn10106(m, eH+873664, ud, SH, SI, SJ, SK)
	a = m.M
	if b2 == 0 {
		y = t
		z = 1000
		A = ud
		goto d
	}
	SL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	SM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SN = m.G9
	SO = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[260])))
	if SM != SN {
		goto iA
	}
	SP = m.Env.PyDict_SetItem(m, c, ue, b2)
	a = m.M
	uf = SP
iB:
	ug = 0
	if ug <= uf {
		goto iC
	}
	E = c
	F = 1000
	G = ug
	H = b2
	goto f
iA:
	SQ = m.Env.PyObject_SetItem(m, c, ue, b2)
	a = m.M
	uf = SQ
	goto iB
iC:
	uh = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < uh {
		goto b7
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ui
	if ui != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
b7:
	uj = 0
	eI = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[261])))
	SS = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[110])))
	ST = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[25])))
	SU = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[262])))
	b3 = Fn10106(m, eI+873680, uj, SR, SS, ST, SU)
	a = m.M
	if b3 == 0 {
		y = t
		z = 1005
		A = uj
		goto d
	}
	SV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	SW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SX = m.G9
	SY = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[263])))
	if SW != SX {
		goto iD
	}
	SZ = m.Env.PyDict_SetItem(m, c, uk, b3)
	a = m.M
	ul = SZ
iE:
	um = 0
	if um <= ul {
		goto iF
	}
	E = c
	F = 1005
	G = um
	H = b3
	goto f
iD:
	S0 = m.Env.PyObject_SetItem(m, c, uk, b3)
	a = m.M
	ul = S0
	goto iE
iF:
	un = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < un {
		goto b8
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = uo
	if uo != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
b8:
	up = 0
	eJ = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[264])))
	S2 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[110])))
	S3 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[25])))
	S4 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[265])))
	b4 = Fn10106(m, eJ+873696, up, S1, S2, S3, S4)
	a = m.M
	if b4 == 0 {
		y = t
		z = 1046
		A = up
		goto d
	}
	S5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	S6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S7 = m.G9
	S8 = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(S8)+uint32(_consts[266])))
	if S6 != S7 {
		goto iG
	}
	S9 = m.Env.PyDict_SetItem(m, c, uq, b4)
	a = m.M
	ur = S9
iH:
	us = 0
	if us <= ur {
		goto iI
	}
	E = c
	F = 1046
	G = us
	H = b4
	goto f
iG:
	Ta = m.Env.PyObject_SetItem(m, c, uq, b4)
	a = m.M
	ur = Ta
	goto iH
iI:
	ut = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ut {
		goto b9
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = uu
	if uu != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
b9:
	uv = 0
	eK = m.G1
	Tb = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[267])))
	Tc = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[110])))
	Td = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[25])))
	Te = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[268])))
	b5 = Fn10106(m, eK+873712, uv, Tb, Tc, Td, Te)
	a = m.M
	if b5 == 0 {
		y = t
		z = 1060
		A = uv
		goto d
	}
	Tf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	Tg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Th = m.G9
	Ti = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(Ti)+uint32(_consts[269])))
	if Tg != Th {
		goto iJ
	}
	Tj = m.Env.PyDict_SetItem(m, c, uw, b5)
	a = m.M
	ux = Tj
iK:
	uy = 0
	if uy <= ux {
		goto iL
	}
	E = c
	F = 1060
	G = uy
	H = b5
	goto f
iJ:
	Tk = m.Env.PyObject_SetItem(m, c, uw, b5)
	a = m.M
	ux = Tk
	goto iK
iL:
	uz = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < uz {
		goto ca
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = uA
	if uA != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ca:
	uB = 0
	eL = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[270])))
	Tm = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[110])))
	Tn = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[25])))
	To = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[271])))
	b6 = Fn10106(m, eL+873728, uB, Tl, Tm, Tn, To)
	a = m.M
	if b6 == 0 {
		y = t
		z = 1075
		A = uB
		goto d
	}
	Tp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	Tq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Tr = m.G9
	Ts = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[151])))
	if Tq != Tr {
		goto iM
	}
	Tt = m.Env.PyDict_SetItem(m, c, uC, b6)
	a = m.M
	uD = Tt
iN:
	uE = 0
	if uE <= uD {
		goto iO
	}
	E = c
	F = 1075
	G = uE
	H = b6
	goto f
iM:
	Tu = m.Env.PyObject_SetItem(m, c, uC, b6)
	a = m.M
	uD = Tu
	goto iN
iO:
	uF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < uF {
		goto cb
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = uG
	if uG != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cb:
	uH = 0
	eM = m.G1
	Tv = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[272])))
	Tw = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[110])))
	Tx = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[25])))
	Ty = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[273])))
	b7 = Fn10106(m, eM+873744, uH, Tv, Tw, Tx, Ty)
	a = m.M
	if b7 == 0 {
		y = t
		z = 1089
		A = uH
		goto d
	}
	Tz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	TA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TB = m.G9
	TC = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[274])))
	if TA != TB {
		goto iP
	}
	TD = m.Env.PyDict_SetItem(m, c, uI, b7)
	a = m.M
	uJ = TD
iQ:
	uK = 0
	if uK <= uJ {
		goto iR
	}
	E = c
	F = 1089
	G = uK
	H = b7
	goto f
iP:
	TE = m.Env.PyObject_SetItem(m, c, uI, b7)
	a = m.M
	uJ = TE
	goto iQ
iR:
	uL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < uL {
		goto cc
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = uM
	if uM != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
cc:
	uN = 0
	eN = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[275])))
	TG = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[110])))
	TH = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[25])))
	TI = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[276])))
	b8 = Fn10106(m, eN+873760, uN, TF, TG, TH, TI)
	a = m.M
	if b8 == 0 {
		y = t
		z = 1126
		A = uN
		goto d
	}
	TJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	TK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TL = m.G9
	TM = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[277])))
	if TK != TL {
		goto iS
	}
	TN = m.Env.PyDict_SetItem(m, c, uO, b8)
	a = m.M
	uP = TN
iT:
	uQ = 0
	if uQ <= uP {
		goto iU
	}
	E = c
	F = 1126
	G = uQ
	H = b8
	goto f
iS:
	TO = m.Env.PyObject_SetItem(m, c, uO, b8)
	a = m.M
	uP = TO
	goto iT
iU:
	uR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < uR {
		goto cd
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = uS
	if uS != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cd:
	uT = 0
	eO = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[278])))
	TQ = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[110])))
	TR = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[25])))
	TS = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[279])))
	b9 = Fn10106(m, eO+873776, uT, TP, TQ, TR, TS)
	a = m.M
	if b9 == 0 {
		y = t
		z = 1133
		A = uT
		goto d
	}
	TT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	TU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TV = m.G9
	TW = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[280])))
	if TU != TV {
		goto iV
	}
	TX = m.Env.PyDict_SetItem(m, c, uU, b9)
	a = m.M
	uV = TX
iW:
	uW = 0
	if uW <= uV {
		goto iX
	}
	E = c
	F = 1133
	G = uW
	H = b9
	goto f
iV:
	TY = m.Env.PyObject_SetItem(m, c, uU, b9)
	a = m.M
	uV = TY
	goto iW
iX:
	uX = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < uX {
		goto ce
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = uY
	if uY != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ce:
	uZ = 0
	eP = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[281])))
	T1 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[110])))
	T2 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[25])))
	T3 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[282])))
	a7 = Fn10106(m, eP+873792, uZ, TZ, T1, T2, T3)
	a = m.M
	if a7 == 0 {
		y = t
		z = 1144
		A = uZ
		goto d
	}
	T4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	T5 = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(a7)+64)) = iJ
	u0 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < u0 {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(iJ))) = u0 + 1
iY:
	T6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T7 = m.G9
	T8 = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(T8)+uint32(_consts[284])))
	if T6 != T7 {
		goto iZ
	}
	T9 = m.Env.PyDict_SetItem(m, c, u1, a7)
	a = m.M
	u2 = T9
i0:
	u3 = 0
	if u3 <= u2 {
		goto i1
	}
	E = c
	F = 1144
	G = u3
	H = a7
	goto f
iZ:
	Ua = m.Env.PyObject_SetItem(m, c, u1, a7)
	a = m.M
	u2 = Ua
	goto i0
i1:
	u4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < u4 {
		goto cf
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = u5
	if u5 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cf:
	u6 = 0
	eQ = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[285])))
	Uc = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[110])))
	Ud = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[25])))
	Ue = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[286])))
	a8 = Fn10106(m, eQ+873808, u6, Ub, Uc, Ud, Ue)
	a = m.M
	if a8 == 0 {
		y = t
		z = 1198
		A = u6
		goto d
	}
	Uf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	Ug = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(Ug)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(a8)+64)) = iK
	u7 = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < u7 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = u7 + 1
i2:
	Uh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ui = m.G9
	Uj = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[288])))
	if Uh != Ui {
		goto i3
	}
	Uk = m.Env.PyDict_SetItem(m, c, u8, a8)
	a = m.M
	u9 = Uk
i4:
	va = 0
	if va <= u9 {
		goto i5
	}
	E = c
	F = 1198
	G = va
	H = a8
	goto f
i3:
	Ul = m.Env.PyObject_SetItem(m, c, u8, a8)
	a = m.M
	u9 = Ul
	goto i4
i5:
	vb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < vb {
		goto cg
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = vc
	if vc != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cg:
	vd = 0
	eR = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[289])))
	Un = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[110])))
	Uo = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[25])))
	Up = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[290])))
	ca = Fn10106(m, eR+873824, vd, Um, Un, Uo, Up)
	a = m.M
	if ca == 0 {
		y = t
		z = 1325
		A = vd
		goto d
	}
	Uq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	Ur = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Us = m.G9
	Ut = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[291])))
	if Ur != Us {
		goto i6
	}
	Uu = m.Env.PyDict_SetItem(m, c, ve, ca)
	a = m.M
	vf = Uu
i7:
	vg = 0
	if vg <= vf {
		goto i8
	}
	E = c
	F = 1325
	G = vg
	H = ca
	goto f
i6:
	Uv = m.Env.PyObject_SetItem(m, c, ve, ca)
	a = m.M
	vf = Uv
	goto i7
i8:
	vh = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < vh {
		goto ch
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = vi
	if vi != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ch:
	vj = 0
	eS = m.G1
	Uw = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[292])))
	Ux = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[110])))
	Uy = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[25])))
	Uz = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[293])))
	cb = Fn10106(m, eS+873840, vj, Uw, Ux, Uy, Uz)
	a = m.M
	if cb == 0 {
		y = t
		z = 1329
		A = vj
		goto d
	}
	UA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	UB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	UC = m.G9
	UD = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[294])))
	if UB != UC {
		goto i9
	}
	UE = m.Env.PyDict_SetItem(m, c, vk, cb)
	a = m.M
	vl = UE
ja:
	vm = 0
	if vm <= vl {
		goto jb
	}
	E = c
	F = 1329
	G = vm
	H = cb
	goto f
i9:
	UF = m.Env.PyObject_SetItem(m, c, vk, cb)
	a = m.M
	vl = UF
	goto ja
jb:
	vn = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < vn {
		goto ci
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = vo
	if vo != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ci:
	vp = 0
	eT = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[295])))
	UH = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[110])))
	UI = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[25])))
	UJ = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[296])))
	cc = Fn10106(m, eT+873856, vp, UG, UH, UI, UJ)
	a = m.M
	if cc == 0 {
		y = t
		z = 1338
		A = vp
		goto d
	}
	UK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	UL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	UM = m.G9
	UN = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[297])))
	if UL != UM {
		goto jc
	}
	UO = m.Env.PyDict_SetItem(m, c, vq, cc)
	a = m.M
	vr = UO
jd:
	vs = 0
	if vs <= vr {
		goto je
	}
	E = c
	F = 1338
	G = vs
	H = cc
	goto f
jc:
	UP = m.Env.PyObject_SetItem(m, c, vq, cc)
	a = m.M
	vr = UP
	goto jd
je:
	vt = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < vt {
		goto cj
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = vu
	if vu != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cj:
	vv = 0
	eU = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[298])))
	UR = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[110])))
	US = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[25])))
	UT = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[299])))
	cd = Fn10106(m, eU+873872, vv, UQ, UR, US, UT)
	a = m.M
	if cd == 0 {
		y = t
		z = 1346
		A = vv
		goto d
	}
	UU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	UV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	UW = m.G9
	UX = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[300])))
	if UV != UW {
		goto jf
	}
	UY = m.Env.PyDict_SetItem(m, c, vw, cd)
	a = m.M
	vx = UY
jg:
	vy = 0
	if vy <= vx {
		goto jh
	}
	E = c
	F = 1346
	G = vy
	H = cd
	goto f
jf:
	UZ = m.Env.PyObject_SetItem(m, c, vw, cd)
	a = m.M
	vx = UZ
	goto jg
jh:
	vz = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < vz {
		goto ck
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = vA
	if vA != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ck:
	vB = 0
	eV = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[301])))
	U1 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[110])))
	U2 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[25])))
	U3 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[302])))
	ce = Fn10106(m, eV+873888, vB, U0, U1, U2, U3)
	a = m.M
	if ce == 0 {
		y = t
		z = 1354
		A = vB
		goto d
	}
	U4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	U5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U6 = m.G9
	U7 = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[303])))
	if U5 != U6 {
		goto ji
	}
	U8 = m.Env.PyDict_SetItem(m, c, vC, ce)
	a = m.M
	vD = U8
jj:
	vE = 0
	if vE <= vD {
		goto jk
	}
	E = c
	F = 1354
	G = vE
	H = ce
	goto f
ji:
	U9 = m.Env.PyObject_SetItem(m, c, vC, ce)
	a = m.M
	vD = U9
	goto jj
jk:
	vF = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < vF {
		goto cl
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = vG
	if vG != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
cl:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		y = t
		z = 1382
		A = 0
		goto d
	}
	vH = 1382
	Va = m.G1
	Vb = *(*int32)(unsafe.Add(a, uint32(Va)+uint32(_consts[304])))
	Vc = m.G14
	Vd = m.Env.PyDict_SetItem(m, a9, Vb, Vc)
	a = m.M
	if Vd < 0 {
		bn = c
		bo = vH
		bp = a9
		goto m
	}
	eW = m.G1
	vI = 0
	Ve = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[305])))
	Vf = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[110])))
	Vg = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[25])))
	Vh = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[306])))
	aN = Fn10106(m, eW+873904, vI, Ve, Vf, Vg, Vh)
	a = m.M
	if aN == vI {
		fa = c
		fb = vH
		fc = a9
		goto w
	}
	Vi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	Vj = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(aN)+64)) = iL
	vJ = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < vJ {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = vJ + 1
jl:
	*(*int32)(unsafe.Add(a, uint32(aN)+68)) = a9
	eX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eX {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eX + 1
	if eX == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eX
	if eX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
O:
	Vk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vl = m.G9
	Vm = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[307])))
	if Vk != Vl {
		goto jm
	}
	Vn = m.Env.PyDict_SetItem(m, c, vK, aN)
	a = m.M
	vL = Vn
jn:
	vM = 0
	if vM <= vL {
		goto jo
	}
	j = t
	k = c
	l = aN
	n = 1382
	o = 0
	p = vM
	goto b
jm:
	Vo = m.Env.PyObject_SetItem(m, c, vK, aN)
	a = m.M
	vL = Vo
	goto jn
jo:
	vN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < vN {
		goto cm
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = vO
	if vO != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cm:
	eY = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[308])))
	Vq = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[110])))
	Vr = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[25])))
	Vs = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[309])))
	aw = Fn10106(m, eY+873920, 0, Vp, Vq, Vr, Vs)
	a = m.M
	if aw == 0 {
		iM = 0
		j = t
		k = c
		l = iM
		n = 1395
		o = iM
		p = iM
		goto b
	}
	Vt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	Vu = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(Vu)+uint32(_consts[128])))
	vP = 0
	vQ = m.Env.PyObject_CallObject(m, Vv, vP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+56)) = vQ
	if vQ == vP {
		goto bV
	}
	vR = m.Env.PyDict_New(m)
	a = m.M
	if vR == 0 {
		goto bV
	}
	Vw = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	*(*int32)(unsafe.Add(a, uint32(Vw)+8)) = vR
	Vx = m.G2
	*(*int32)(unsafe.Add(a, uint32(aw)+72)) = Vx + 5756
	Vy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vz = m.G9
	VA = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(VA)+uint32(_consts[310])))
	if Vy != Vz {
		goto jp
	}
	VB = m.Env.PyDict_SetItem(m, c, vS, aw)
	a = m.M
	vT = VB
jq:
	if 0 <= vT {
		goto jr
	}
	vU = 0
	j = t
	k = c
	l = aw
	n = 1395
	o = vU
	p = vU
	goto b
jp:
	VC = m.Env.PyObject_SetItem(m, c, vS, aw)
	a = m.M
	vT = VC
	goto jq
jr:
	vV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < vV {
		goto cn
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = vW
	if vW != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cn:
	eZ = m.G1
	VD = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[311])))
	VE = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[110])))
	VF = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[25])))
	VG = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[312])))
	cf = Fn10106(m, eZ+873936, 0, VD, VE, VF, VG)
	a = m.M
	if cf == 0 {
		iN = 0
		j = t
		k = c
		l = iN
		n = 1400
		o = iN
		p = iN
		goto b
	}
	VH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	VI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	VJ = m.G9
	VK = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[313])))
	if VI != VJ {
		goto js
	}
	VL = m.Env.PyDict_SetItem(m, c, vX, cf)
	a = m.M
	vY = VL
jt:
	if 0 <= vY {
		goto ju
	}
	vZ = 0
	j = t
	k = c
	l = cf
	n = 1400
	o = vZ
	p = vZ
	goto b
js:
	VM = m.Env.PyObject_SetItem(m, c, vX, cf)
	a = m.M
	vY = VM
	goto jt
ju:
	v0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < v0 {
		goto co
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = v1
	if v1 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
co:
	e0 = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[314])))
	VO = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[110])))
	VP = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[25])))
	VQ = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[315])))
	cg = Fn10106(m, e0+873952, 0, VN, VO, VP, VQ)
	a = m.M
	if cg == 0 {
		iO = 0
		j = t
		k = c
		l = iO
		n = 1446
		o = iO
		p = iO
		goto b
	}
	VR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	VS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	VT = m.G9
	VU = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[316])))
	if VS != VT {
		goto jv
	}
	VV = m.Env.PyDict_SetItem(m, c, v2, cg)
	a = m.M
	v3 = VV
jw:
	if 0 <= v3 {
		goto jx
	}
	v4 = 0
	j = t
	k = c
	l = cg
	n = 1446
	o = v4
	p = v4
	goto b
jv:
	VW = m.Env.PyObject_SetItem(m, c, v2, cg)
	a = m.M
	v3 = VW
	goto jw
jx:
	v5 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < v5 {
		goto cp
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = v6
	if v6 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
cp:
	v7 = m.G1
	VX = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[28])))
	VY = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[52])))
	VZ = m.G8
	cR = Fn10110(m, VZ, VY, VX, c)
	a = m.M
	if cR != 0 {
		goto hU
	}
	v8 = 0
	v9 = t
	wa = c
	wb = v8
	wc = v8
	goto hT
hV:
	wf = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < wf {
		goto cq
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = wg
	if wg != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
cq:
	wh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < wh {
		goto cr
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = wi
	if wi != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cr:
	dy = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10116(m, dy, b+92, b+72, b+68)
	a = m.M
	fQ = 0
	V4 = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[317])))
	dz = Fn10099(m, V5, fQ, fQ)
	a = m.M
	if dz == fQ {
		goto cs
	}
	wj = m.G1
	V6 = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[25])))
	V7 = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[317])))
	V8 = m.Env.PyDict_SetItem(m, V6, V7, dz)
	a = m.M
	if V8 < 0 {
		goto cs
	}
	wk = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < wk {
		goto ct
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = wl
	if wl != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
ct:
	ba = 1516
	V9 = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[52])))
	dA = Fn10102(m, Wa)
	a = m.M
	if dA != 0 {
		goto jy
	}
	j3 = 0
	j4 = ba
cu:
	DQ = 0
	j5 = DQ
	j6 = j3
	j7 = j4
	j8 = DQ
cv:
	D1 = 0
	dd = j5
	de = j6
	df = j7
	dg = D1
	dh = j8
	di = D1
r:
	abv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	abw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10120(m, dy, abv, abw, abx)
	a = m.M
	kj = dd
	kk = de
	kl = df
	km = dg
	kn = dh
	ko = di
	goto fu
cw:
	dd = DW
	de = DX
	df = DY
	dg = 0
	dh = DZ
	di = D0
	goto r
cx:
	DV = 0
	DW = DV
	DX = DS
	DY = DT
	DZ = DV
	D0 = DU
	goto cw
cy:
	dd = ax
	de = ac
	df = DR
	dg = ay
	dh = 0
	di = Z
	goto r
cz:
	DR = 1521
	goto cy
cA:
	Xc = m.G20
	Xd = *(*int32)(unsafe.Add(a, uint32(Xc)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Xd
	iY = 1
	T = m.Env.PyTuple_FromArray(m, b+96, iY)
	a = m.M
	if T != 0 {
		goto jz
	}
	fd = iY
	fe = 1548
	goto v
cs:
	W6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10088(m, W6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Fn10088(m, dz)
	a = m.M
	W7 = m.G3
	W8 = *(*int32)(unsafe.Add(a, uint32(W7)))
	w2 = Fn10119(m, dy, W8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w2
	if w2 != 0 {
		goto jA
	}
	j3 = fQ
	j4 = 1512
	goto cu
jy:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dA
	Q = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if Q == 0 {
		wm = 0
		j5 = dA
		j6 = wm
		j7 = ba
		j8 = wm
		goto cv
	}
	wn = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < wn {
		goto cB
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = wo
	if wo != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
cB:
	wp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < wp {
		goto jB
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = wp + 1
jB:
	Z = Fn10107(m, Q)
	a = m.M
	if Z == 0 {
		j5 = Q
		j6 = Q
		j7 = ba
		j8 = 0
		goto cv
	}
	wq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < wq {
		goto cC
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = wr
	if wr != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cC:
	ax = Fn10108(m, Z)
	a = m.M
	if ax == 0 {
		DS = Q
		DT = ba
		DU = Z
		goto cx
	}
	iP = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[318])))
	Wb = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[110])))
	Wc = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[319])))
	iQ = Fn10109(m, ax, Z, ws, ws, Wb, Wc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iQ
	if iQ == 0 {
		cT = Q
		cU = ba
		goto s
	}
	if Z == Q {
		goto jC
	}
	Wd = m.G1
	We = m.Env.PyDict_SetItemString(m, iQ, Wd+89379, Q)
	a = m.M
	if We < 0 {
		cT = Q
		cU = ba
		goto s
	}
jC:
	wt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < wt {
		goto cD
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = wu
	if wu != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cD:
	ac = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ac != 0 {
		goto jD
	}
	cT = 0
	cU = ba
s:
	DW = ax
	DX = cT
	DY = cU
	DZ = 0
	D0 = Z
	goto cw
jE:
	WU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	Fn10113(m, ac, ci)
	a = m.M
	wN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < wN {
		goto cE
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = wO
	if wO != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cE:
	wP = 0
	wQ = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[25])))
	WW = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[318])))
	WX = m.Env.PyDict_SetItem(m, WV, WW, ci)
	a = m.M
	if wP <= WX {
		goto jF
	}
	dd = ax
	de = wP
	df = ba
	dg = ci
	dh = 0
	di = Z
	goto r
jD:
	Wf = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[72])))
	cS = Fn10102(m, Wg)
	a = m.M
	if cS == 0 {
		cT = ac
		cU = 1519
		goto s
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Wh = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	Wi = m.G9
	Wj = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[233])))
	if Wh != Wi {
		goto jG
	}
	Wk = m.Env.PyDict_SetItem(m, iR, wv, cS)
	a = m.M
	ww = Wk
jH:
	if 0 <= ww {
		goto jI
	}
	dd = ax
	de = ac
	df = 1519
	dg = cS
	dh = 0
	di = Z
	goto r
jG:
	Wl = m.Env.PyObject_SetItem(m, iR, wv, cS)
	a = m.M
	ww = Wl
	goto jH
jI:
	wx = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < wx {
		goto cF
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = wy
	if wy != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cF:
	e1 = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[320])))
	Wn = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[110])))
	Wo = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[25])))
	Wp = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[321])))
	ay = Fn10106(m, e1+873968, 0, Wm, Wn, Wo, Wp)
	a = m.M
	if ay == 0 {
		cT = ac
		cU = 1521
		goto s
	}
	Wq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	Wr = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(Wr)+uint32(_consts[128])))
	wz = 0
	wA = m.Env.PyObject_CallObject(m, Ws, wz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+56)) = wA
	if wA == wz {
		goto cz
	}
	Wt = m.G1
	Wu = *(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[45])))
	ch = Fn10102(m, Wu)
	a = m.M
	if ch == 0 {
		DR = 1522
		goto cy
	}
	Wv = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[247])))
	Ww = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	wC = *(*int32)(unsafe.Add(a, uint32(Ww)+72))
	if wC == 0 {
		goto jJ
	}
	Wx = m.T0[wC].(func(*base.Module, int32, int32) int32)(m, ch, wB)
	a = m.M
	iS = Wx
jK:
	if iS != 0 {
		goto jL
	}
	dd = ax
	de = ac
	df = 1522
	dg = ay
	dh = ch
	di = Z
	goto r
jJ:
	Wy = m.Env.PyObject_GetAttr(m, ch, wB)
	a = m.M
	iS = Wy
	goto jK
jL:
	wD = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < wD {
		goto cG
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = wE
	if wE != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cG:
	Wz = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	*(*int32)(unsafe.Add(a, uint32(Wz)+8)) = iS
	WA = m.G2
	*(*int32)(unsafe.Add(a, uint32(ay)+72)) = WA + 5757
	iT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	WB = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	WC = m.G9
	WD = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[135])))
	if WB != WC {
		goto jM
	}
	WE = m.Env.PyDict_SetItem(m, iT, wF, ay)
	a = m.M
	wG = WE
jN:
	if wG < 0 {
		goto cz
	}
	wH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < wH {
		goto cH
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = wI
	if wI != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cH:
	e2 = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[322])))
	WH = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[110])))
	WI = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[25])))
	WJ = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[323])))
	bb = Fn10106(m, e2+873984, 0, WG, WH, WI, WJ)
	a = m.M
	if bb != 0 {
		goto jO
	}
	cT = ac
	cU = 1533
	goto s
jM:
	WF = m.Env.PyObject_SetItem(m, iT, wF, ay)
	a = m.M
	wG = WF
	goto jN
jO:
	WK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	WL = m.Env.PyList_Append(m, ac, bb)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	WM = *(*int32)(unsafe.Add(a, uint32(iU)+4))
	WN = m.G9
	WO = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[269])))
	if WM != WN {
		goto jP
	}
	WP = m.Env.PyDict_SetItem(m, iU, wJ, bb)
	a = m.M
	wK = WP
jQ:
	if 0 <= wK {
		goto jR
	}
	dd = ax
	de = ac
	df = 1533
	dg = bb
	dh = 0
	di = Z
	goto r
jP:
	WQ = m.Env.PyObject_SetItem(m, iU, wJ, bb)
	a = m.M
	wK = WQ
	goto jQ
jR:
	wL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < wL {
		goto cI
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = wM
	if wM != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cI:
	WR = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[318])))
	WT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ci = Fn10110(m, ax, WS, Z, WT)
	a = m.M
	if ci != 0 {
		goto jE
	}
	cT = ac
	cU = ba
	goto s
jF:
	wR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < wR {
		goto cJ
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = wS
	if wS != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
cJ:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	wT = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < wT {
		goto cK
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = wU
	if wU != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	wV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < wV {
		goto cL
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = wW
	if wW != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cL:
	wX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < wX {
		goto cM
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = wY
	if wY != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cM:
	wZ = 1546
	iW = 0
	WY = m.G1
	WZ = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[69])))
	dB = Fn10102(m, WZ)
	a = m.M
	if dB == iW {
		j3 = iW
		j4 = wZ
		goto cu
	}
	W0 = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[318])))
	W2 = Fn10118(m, dB, W1)
	a = m.M
	if W2 == -1 {
		DS = iW
		DT = wZ
		DU = dB
		goto cx
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < w0 {
		goto cN
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = w1
	if w1 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cN:
	W3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10088(m, W3)
	a = m.M
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iX
	W4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10088(m, W4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iX
	W5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10088(m, W5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iX
	goto cA
jA:
	fR = *(*int32)(unsafe.Add(a, uint32(dy)+88))
	w3 = 0
	*(*int32)(unsafe.Add(a, uint32(dy)+88)) = w3
	if fR == w3 {
		goto P
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < w4 {
		goto P
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = w5
	if w5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
P:
	W9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Xa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Xb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10120(m, dy, W9, Xa, Xb)
	a = m.M
	goto cA
jz:
	w6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < w6 {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = w6 + 1
jS:
	w7 = Fn10107(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w7
	fS = 1548
	if w7 == 0 {
		j1 = fS
		fZ = T
		goto Q
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < w8 {
		goto cO
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = w9
	if w9 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cO:
	Xe = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aO = Fn10108(m, Xe)
	a = m.M
	if aO == 0 {
		db = fS
		dc = T
		goto q
	}
	xa = m.G1
	Xf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[53])))
	Xg = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[110])))
	xc = 0
	bc = Fn10109(m, aO, Xf, xb, xb, Xg, xc)
	a = m.M
	if bc == xc {
		fa = aO
		fb = fS
		fc = T
		goto w
	}
	Xh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Xh == T {
		goto cP
	}
	Xi = m.G1
	Xj = m.Env.PyDict_SetItemString(m, bc, Xi+89379, T)
	a = m.M
	if 0 <= Xj {
		goto cP
	}
	u = aO
	v = fS
	w = bc
	x = T
	goto c
Q:
	j2 = 0
	d = fZ
	e = j2
	f = j1
	g = j2
	h = j2
	i = fZ
	goto a
q:
	DP = 0
	u = DP
	v = db
	w = DP
	x = dc
	goto c
cP:
	xd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < xd {
		goto cQ
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = xe
	if xe != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cQ:
	Xk = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[53])))
	Xm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cV = Fn10110(m, aO, Xl, Xm, bc)
	a = m.M
	if cV == 0 {
		xf = 0
		j = iY
		k = aO
		l = xf
		n = 1548
		o = bc
		p = xf
		goto b
	}
	Xn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	xg = 0
	xh = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[25])))
	Xp = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[53])))
	Xq = m.Env.PyDict_SetItem(m, Xo, Xp, cV)
	a = m.M
	if !(xg <= Xq) {
		d = aO
		e = 0
		f = 1548
		g = bc
		h = xg
		i = cV
		goto a
	}
	xi = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < xi {
		goto cR
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = xj
	if xj != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
cR:
	xk = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < xk {
		goto cS
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = xl
	if xl != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cS:
	xm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < xm {
		goto cT
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = xn
	if xn != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cT:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xo = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < xo {
		goto cU
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = xp
	if xp != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Xr = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[53])))
	i0 = Fn10102(m, Xs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i0
	if i0 == 0 {
		as = 1
		P = b
		at = 1553
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i0
	xq = 1
	ad = m.Env.PyTuple_FromArray(m, b+96, xq)
	a = m.M
	if ad != 0 {
		goto jT
	}
	xr = 0
	xw = xr
	xx = xr
jU:
	xy = 0
	j = xq
	k = xw
	l = xy
	n = 1553
	o = xx
	p = xy
	goto b
jV:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xz = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < xz {
		goto cV
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = xA
	if xA != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
cV:
	xB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xB
	i3 = Fn10108(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i3
	if i3 != 0 {
		goto jW
	}
	cp = 1
	cq = ad
	cr = 0
	cs = 1553
	ct = aj
	cu = xB
	goto t
jT:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xs = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < xs {
		goto cW
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = xt
	if xt != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	xu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < xu {
		xv = ad
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = xu + 1
	Xt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xv = Xt
jX:
	aj = Fn10107(m, xv)
	a = m.M
	if aj != 0 {
		goto jV
	}
	xw = ad
	xx = 0
	goto jU
jW:
	xC = 0
	xD = 1
	xE = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[54])))
	Xu = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[110])))
	bd = Fn10109(m, i3, aj, xF, xF, Xu, xC)
	a = m.M
	if bd == 0 {
		j = xD
		k = ad
		l = 0
		n = 1553
		o = aj
		p = xC
		goto b
	}
	if aj == ad {
		goto jY
	}
	xG = 0
	Xv = m.G1
	Xw = m.Env.PyDict_SetItemString(m, bd, Xv+89379, ad)
	a = m.M
	if !(xG <= Xw) {
		d = ad
		e = 0
		f = 1553
		g = aj
		h = xG
		i = bd
		goto a
	}
jY:
	xH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < xH {
		goto cX
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = xI
	if xI != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cX:
	Xx = m.G1
	xJ = 1553
	Xy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Xz = *(*int32)(unsafe.Add(a, uint32(Xx)+uint32(_consts[54])))
	cW = Fn10110(m, Xy, Xz, aj, bd)
	a = m.M
	if cW == 0 {
		u = 0
		v = xJ
		w = aj
		x = bd
		goto c
	}
	XA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	xK = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[25])))
	XC = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[54])))
	XD = m.Env.PyDict_SetItem(m, XB, XC, cW)
	a = m.M
	if !(0 <= XD) {
		u = cW
		v = xJ
		w = aj
		x = bd
		goto c
	}
	xL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < xL {
		goto cY
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = xM
	if xM != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
cY:
	xN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < xN {
		goto cZ
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = xO
	if xO != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cZ:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xP = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < xP {
		goto c0
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = xQ
	if xQ != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
c0:
	xR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xR
	xS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < xS {
		goto c1
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = xT
	if xT != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
c1:
	XE = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[53])))
	dC = Fn10102(m, XF)
	a = m.M
	if dC == 0 {
		aG = xD
		aH = xR
		aI = 1556
		aJ = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dC
	xU = 1
	xV = m.Env.PyTuple_FromArray(m, b+96, xU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xV
	if xV == 0 {
		f0 = xU
		f1 = 0
		f2 = 1556
		f3 = dC
		goto H
	}
	xW = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < xW {
		goto c2
	}
	xX = xW + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = xX
	if xX != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
c2:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < xY {
		goto jZ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = xY + 1
jZ:
	xZ = 1
	aE = Fn10107(m, cX)
	a = m.M
	if aE == 0 {
		aG = xZ
		aH = 0
		aI = 1556
		aJ = cX
		goto l
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < x0 {
		goto c3
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = x1
	if x1 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
c3:
	i5 = 1556
	cj = Fn10108(m, aE)
	a = m.M
	if cj == 0 {
		db = i5
		dc = aE
		goto q
	}
	x2 = 0
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[59])))
	XG = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[110])))
	cY = Fn10109(m, cj, aE, x4, x4, XG, x2)
	a = m.M
	if cY == 0 {
		u = x2
		v = i5
		w = cj
		x = aE
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aE == i6 {
		fT = i6
		goto j0
	}
	XH = m.G1
	XI = m.Env.PyDict_SetItemString(m, cY, XH+89379, i6)
	a = m.M
	if XI < 0 {
		goto R
	}
	XJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fT = XJ
j0:
	x5 = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < x5 {
		goto c4
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = x6
	if x6 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
c4:
	x7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x7
	XK = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[59])))
	i7 = Fn10110(m, cj, XL, aE, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i7
	if i7 == x7 {
		goto R
	}
	XM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i7)
	a = m.M
	x8 = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[25])))
	XO = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[59])))
	XP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	XQ = m.Env.PyDict_SetItem(m, XN, XO, XP)
	a = m.M
	if XQ < 0 {
		goto R
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	x9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < x9 {
		goto c5
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = ya
	if ya != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	yb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < yb {
		goto c6
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = yc
	if yc != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
c6:
	yd = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < yd {
		goto c7
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ye
	if ye != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
c7:
	yf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < yf {
		goto c8
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = yg
	if yg != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
c8:
	XR = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[53])))
	dD = Fn10102(m, XS)
	a = m.M
	if dD != 0 {
		goto j1
	}
	fd = xZ
	fe = 1559
	goto v
R:
	u = cY
	v = i5
	w = cj
	x = aE
	goto c
j1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dD
	yh = 1559
	U = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if U == 0 {
		jZ = yh
		j0 = dD
		goto S
	}
	yi = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < yi {
		goto c9
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = yj
	if yj != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
c9:
	yk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < yk {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = yk + 1
j2:
	ak = Fn10107(m, U)
	a = m.M
	if ak != 0 {
		goto j3
	}
	K = yh
	L = U
	N = U
	goto h
S:
	K = jZ
	L = 0
	N = j0
	goto h
j3:
	yl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < yl {
		goto da
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ym
	if ym != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
da:
	yn = 1
	aP = Fn10108(m, ak)
	a = m.M
	if aP == 0 {
		yo = 0
		j = yn
		k = ak
		l = yo
		n = 1559
		o = U
		p = yo
		goto b
	}
	yp = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[55])))
	XT = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[110])))
	yr = 0
	i9 = Fn10109(m, aP, ak, yq, yq, XT, yr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i9
	ja = 1559
	if i9 == yr {
		goto db
	}
	if ak == U {
		goto j4
	}
	XU = m.G1
	XV = m.Env.PyDict_SetItemString(m, i9, XU+89379, U)
	a = m.M
	if XV < 0 {
		goto db
	}
j4:
	ys = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ys {
		goto dc
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = yt
	if yt != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
dc:
	e3 = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[324])))
	XX = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[110])))
	XY = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[25])))
	XZ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[325])))
	ck = Fn10106(m, e3+874000, 0, XW, XX, XY, XZ)
	a = m.M
	if ck != 0 {
		goto j5
	}
	DN = 0
j6:
	DO = 0
	d = ak
	e = DO
	f = 1560
	g = DN
	h = DO
	i = aP
	goto a
db:
	u = ak
	v = ja
	w = U
	x = aP
	goto c
j5:
	X0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X1 = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	X2 = m.G9
	X3 = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[135])))
	if X1 != X2 {
		goto j7
	}
	X4 = m.Env.PyDict_SetItem(m, jb, yu, ck)
	a = m.M
	yv = X4
j8:
	if 0 <= yv {
		goto j9
	}
	DN = ck
	goto j6
j7:
	X5 = m.Env.PyObject_SetItem(m, jb, yu, ck)
	a = m.M
	yv = X5
	goto j8
j9:
	yw = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < yw {
		goto dd
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = yx
	if yx != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
dd:
	X6 = m.G1
	X7 = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[55])))
	X8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cZ = Fn10110(m, aP, X7, ak, X8)
	a = m.M
	if cZ == 0 {
		DK = ak
		DL = ja
		DM = aP
		goto de
	}
	X9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cZ)
	a = m.M
	yy = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[25])))
	Yb = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[55])))
	Yc = m.Env.PyDict_SetItem(m, Ya, Yb, cZ)
	a = m.M
	if 0 <= Yc {
		goto ka
	}
	u = ak
	v = ja
	w = cZ
	x = aP
	goto c
de:
	E = DK
	F = DL
	G = 0
	H = DM
	goto f
ka:
	yz = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < yz {
		goto df
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = yA
	if yA != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
df:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	yB = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < yB {
		goto dg
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = yC
	if yC != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	yD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < yD {
		goto dh
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = yE
	if yE != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dh:
	yF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < yF {
		goto di
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = yG
	if yG != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
di:
	Yd = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[53])))
	dE = Fn10102(m, Ye)
	a = m.M
	if dE != 0 {
		goto kb
	}
	yH = 0
	yI = yn
	yJ = yH
	yK = yH
kc:
	yL = 0
	j = yI
	k = yJ
	l = yL
	n = 1564
	o = yK
	p = yL
	goto b
kd:
	yM = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < yM {
		goto dj
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = yN
	if yN != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
dj:
	yO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < yO {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = yO + 1
ke:
	yP = Fn10107(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yP
	fU = 1564
	if yP == 0 {
		j1 = fU
		fZ = V
		goto Q
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < yQ {
		goto dk
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = yR
	if yR != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
dk:
	Yf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aQ = Fn10108(m, Yf)
	a = m.M
	if aQ == 0 {
		db = fU
		dc = V
		goto q
	}
	yS = m.G1
	Yg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	yT = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[56])))
	Yh = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[110])))
	yU = 0
	be = Fn10109(m, aQ, Yg, yT, yT, Yh, yU)
	a = m.M
	if be == yU {
		fa = aQ
		fb = fU
		fc = V
		goto w
	}
	Yi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Yi == V {
		goto dl
	}
	Yj = m.G1
	Yk = m.Env.PyDict_SetItemString(m, be, Yj+89379, V)
	a = m.M
	if 0 <= Yk {
		goto dl
	}
	u = aQ
	v = fU
	w = be
	x = V
	goto c
kb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dE
	jd = 1
	V = m.Env.PyTuple_FromArray(m, b+96, jd)
	a = m.M
	if V != 0 {
		goto kd
	}
	yI = jd
	yJ = dE
	yK = 0
	goto kc
dl:
	yV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < yV {
		goto dm
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = yW
	if yW != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
dm:
	Yl = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(Yl)+uint32(_consts[56])))
	Yn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c0 = Fn10110(m, aQ, Ym, Yn, be)
	a = m.M
	if c0 == 0 {
		yX = 0
		j = jd
		k = aQ
		l = yX
		n = 1564
		o = be
		p = yX
		goto b
	}
	Yo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	yY = 0
	yZ = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[25])))
	Yq = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[56])))
	Yr = m.Env.PyDict_SetItem(m, Yp, Yq, c0)
	a = m.M
	if !(yY <= Yr) {
		d = aQ
		e = 0
		f = 1564
		g = be
		h = yY
		i = c0
		goto a
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < y0 {
		goto dn
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = y1
	if y1 != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
dn:
	y2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < y2 {
		goto do
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = y3
	if y3 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
do:
	y4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < y4 {
		goto dp
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = y5
	if y5 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dp:
	je = *(*int32)(unsafe.Add(a, uint32(b)+84))
	y6 = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < y6 {
		goto dq
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = y7
	if y7 != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Ys = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[53])))
	jf = Fn10102(m, Yt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jf
	if jf == 0 {
		as = 1
		P = b
		at = 1567
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jf
	y8 = 1
	ae = m.Env.PyTuple_FromArray(m, b+96, y8)
	a = m.M
	if ae != 0 {
		goto kf
	}
	y9 = 0
	ze = y9
	zf = y9
kg:
	zg = 0
	j = y8
	k = ze
	l = zg
	n = 1567
	o = zf
	p = zg
	goto b
kh:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	zh = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < zh {
		goto dr
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = zi
	if zi != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
dr:
	zj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zj
	ji = Fn10108(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ji
	if ji != 0 {
		goto ki
	}
	cp = 1
	cq = ae
	cr = 0
	cs = 1567
	ct = al
	cu = zj
	goto t
kf:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	za = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < za {
		goto ds
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = zb
	if zb != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	zc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < zc {
		zd = ae
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = zc + 1
	Yu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	zd = Yu
kj:
	al = Fn10107(m, zd)
	a = m.M
	if al != 0 {
		goto kh
	}
	ze = ae
	zf = 0
	goto kg
ki:
	zk = 0
	zl = 1
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[57])))
	Yv = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[110])))
	bf = Fn10109(m, ji, al, zn, zn, Yv, zk)
	a = m.M
	if bf == 0 {
		j = zl
		k = ae
		l = 0
		n = 1567
		o = al
		p = zk
		goto b
	}
	if al == ae {
		goto kk
	}
	zo = 0
	Yw = m.G1
	Yx = m.Env.PyDict_SetItemString(m, bf, Yw+89379, ae)
	a = m.M
	if !(zo <= Yx) {
		d = ae
		e = 0
		f = 1567
		g = al
		h = zo
		i = bf
		goto a
	}
kk:
	zp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < zp {
		goto dt
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = zq
	if zq != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
dt:
	Yy = m.G1
	zr = 1567
	Yz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	YA = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[57])))
	c1 = Fn10110(m, Yz, YA, al, bf)
	a = m.M
	if c1 == 0 {
		u = 0
		v = zr
		w = al
		x = bf
		goto c
	}
	YB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	zs = m.G1
	YC = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[25])))
	YD = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[57])))
	YE = m.Env.PyDict_SetItem(m, YC, YD, c1)
	a = m.M
	if !(0 <= YE) {
		u = c1
		v = zr
		w = al
		x = bf
		goto c
	}
	zt = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < zt {
		goto du
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = zu
	if zu != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
du:
	zv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < zv {
		goto dv
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = zw
	if zw != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
dv:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	zx = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < zx {
		goto dw
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = zy
	if zy != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
dw:
	zz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zz
	zA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < zA {
		goto dx
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = zB
	if zB != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
dx:
	YF = m.G1
	YG = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[53])))
	dF = Fn10102(m, YG)
	a = m.M
	if dF == 0 {
		aG = zl
		aH = zz
		aI = 1570
		aJ = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dF
	zC = 1
	zD = m.Env.PyTuple_FromArray(m, b+96, zC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zD
	if zD == 0 {
		f0 = zC
		f1 = 0
		f2 = 1570
		f3 = dF
		goto H
	}
	zE = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < zE {
		goto dy
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = zF
	if zF != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
dy:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	zG = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < zG {
		goto kl
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = zG + 1
kl:
	zH = 1
	aa = Fn10107(m, c2)
	a = m.M
	if aa == 0 {
		aG = zH
		aH = 0
		aI = 1570
		aJ = c2
		goto l
	}
	zI = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < zI {
		goto dz
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = zJ
	if zJ != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
dz:
	jk = 1570
	az = Fn10108(m, aa)
	a = m.M
	if az == 0 {
		db = jk
		dc = aa
		goto q
	}
	zK = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[58])))
	YH = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[110])))
	I = Fn10109(m, az, aa, zL, zL, YH, 0)
	a = m.M
	if I == 0 {
		K = jk
		L = az
		N = aa
		goto h
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == jl {
		fV = jl
		goto km
	}
	YI = m.G1
	YJ = m.Env.PyDict_SetItemString(m, I, YI+89379, jl)
	a = m.M
	if YJ < 0 {
		goto T
	}
	YK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fV = YK
km:
	zM = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < zM {
		goto dA
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = zN
	if zN != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
dA:
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jm
	e4 = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[326])))
	YM = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[110])))
	YN = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[25])))
	YO = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[327])))
	jn = Fn10106(m, e4+874016, jm, YL, YM, YN, YO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jn
	if jn == jm {
		goto dB
	}
	YP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jn)
	a = m.M
	YQ = m.G1
	YR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jo = *(*int32)(unsafe.Add(a, uint32(YQ)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(YR)+64)) = jo
	zO = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < zO {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(jo))) = zO + 1
kn:
	YS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	YT = m.G9
	YU = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[135])))
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if YS != YT {
		goto ko
	}
	YV = m.Env.PyDict_SetItem(m, I, zP, zQ)
	a = m.M
	zR = YV
kp:
	if zR < 0 {
		goto dB
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	zS = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < zS {
		goto dC
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = zT
	if zT != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
dC:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jq
	e5 = m.G1
	YX = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[328])))
	YY = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[110])))
	YZ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[25])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[329])))
	jr = Fn10106(m, e5+874032, jq, YX, YY, YZ, Y0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jr
	if jr == jq {
		goto dD
	}
	Y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jr)
	a = m.M
	Y2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Y3 = m.G9
	Y4 = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(Y4)+uint32(_consts[330])))
	zV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y2 != Y3 {
		goto kq
	}
	Y5 = m.Env.PyDict_SetItem(m, I, zU, zV)
	a = m.M
	zW = Y5
kr:
	if zW < 0 {
		goto dD
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+84))
	zX = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < zX {
		goto dE
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = zY
	if zY != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
dE:
	zZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zZ
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[331])))
	jt = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[332])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	z2 = *(*int32)(unsafe.Add(a, uint32(Y7)+72))
	if z2 == zZ {
		goto ks
	}
	Y8 = m.T0[z2].(func(*base.Module, int32, int32) int32)(m, jt, z1)
	a = m.M
	e6 = Y8
kt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e6
	if e6 != 0 {
		goto ku
	}
	z3 = 0
	d = I
	e = z3
	f = 1582
	g = az
	h = z3
	i = aa
	goto a
T:
	u = I
	v = jk
	w = az
	x = aa
	goto c
dB:
	DJ = 0
	d = I
	e = DJ
	f = 1571
	g = az
	h = DJ
	i = aa
	goto a
ko:
	YW = m.Env.PyObject_SetItem(m, I, zP, zQ)
	a = m.M
	zR = YW
	goto kp
dD:
	DI = 0
	d = I
	e = DI
	f = 1575
	g = az
	h = DI
	i = aa
	goto a
kq:
	Y6 = m.Env.PyObject_SetItem(m, I, zU, zV)
	a = m.M
	zW = Y6
	goto kr
ks:
	Y9 = m.Env.PyObject_GetAttr(m, jt, z1)
	a = m.M
	e6 = Y9
	goto kt
ku:
	Za = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Zb = m.G9
	Zc = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(Zc)+uint32(_consts[331])))
	if Za != Zb {
		goto kv
	}
	Zd = m.Env.PyDict_SetItem(m, I, z4, e6)
	a = m.M
	z5 = Zd
kw:
	if 0 <= z5 {
		goto kx
	}
	z6 = 0
	d = I
	e = z6
	f = 1582
	g = az
	h = z6
	i = aa
	goto a
kv:
	Ze = m.Env.PyObject_SetItem(m, I, z4, e6)
	a = m.M
	z5 = Ze
	goto kw
kx:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+84))
	z7 = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < z7 {
		goto dF
	}
	z8 = z7 + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = z8
	if z8 != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
dF:
	z9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z9
	Zf = m.G1
	Zg = *(*int32)(unsafe.Add(a, uint32(Zf)+uint32(_consts[58])))
	jv = Fn10110(m, az, Zg, aa, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jv
	if jv == z9 {
		goto T
	}
	Zh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jv)
	a = m.M
	Aa = m.G1
	Zi = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[25])))
	Zj = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[58])))
	Zk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Zl = m.Env.PyDict_SetItem(m, Zi, Zj, Zk)
	a = m.M
	if Zl < 0 {
		goto T
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ab = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < Ab {
		goto dG
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = Ac
	if Ac != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Ad {
		goto dH
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = Ae
	if Ae != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
dH:
	Af = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Af {
		goto dI
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Ag
	if Ag != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
dI:
	Ah = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < Ah {
		goto dJ
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = Ai
	if Ai != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
dJ:
	Zm = m.G1
	Zn = *(*int32)(unsafe.Add(a, uint32(Zm)+uint32(_consts[53])))
	dG = Fn10102(m, Zn)
	a = m.M
	if dG == 0 {
		fd = zH
		fe = 1584
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dG
	Aj = 1584
	W = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if W == 0 {
		jZ = Aj
		j0 = dG
		goto S
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Ak {
		goto dK
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Al
	if Al != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
dK:
	Am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < Am {
		goto ky
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = Am + 1
ky:
	aA = Fn10107(m, W)
	a = m.M
	if aA == 0 {
		K = Aj
		L = W
		N = W
		goto h
	}
	An = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < An {
		goto dL
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = Ao
	if Ao != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dL:
	Ap = 1
	bg = Fn10108(m, aA)
	a = m.M
	if bg == 0 {
		Aq = 0
		j = Ap
		k = aA
		l = Aq
		n = 1584
		o = W
		p = Aq
		goto b
	}
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[60])))
	Zo = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[110])))
	At = 0
	jx = Fn10109(m, bg, aA, As, As, Zo, At)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jx
	jy = 1584
	if jx == At {
		goto dM
	}
	if aA == W {
		goto kz
	}
	Zp = m.G1
	Zq = m.Env.PyDict_SetItemString(m, jx, Zp+89379, W)
	a = m.M
	if Zq < 0 {
		goto dM
	}
kz:
	Au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < Au {
		goto dN
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = Av
	if Av != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dN:
	Zr = m.G1
	Zs = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[60])))
	Zt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c3 = Fn10110(m, bg, Zs, aA, Zt)
	a = m.M
	if c3 == 0 {
		DK = aA
		DL = jy
		DM = bg
		goto de
	}
	Zu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	Aw = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[25])))
	Zw = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[60])))
	Zx = m.Env.PyDict_SetItem(m, Zv, Zw, c3)
	a = m.M
	if 0 <= Zx {
		goto kA
	}
	u = aA
	v = jy
	w = c3
	x = bg
	goto c
dM:
	u = aA
	v = jy
	w = W
	x = bg
	goto c
kA:
	Ax = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Ax {
		goto dO
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Ay
	if Ay != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
dO:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Az = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < Az {
		goto dP
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = AA
	if AA != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	AB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < AB {
		goto dQ
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = AC
	if AC != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dQ:
	AD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < AD {
		goto dR
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = AE
	if AE != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
dR:
	Zy = m.G1
	Zz = *(*int32)(unsafe.Add(a, uint32(Zy)+uint32(_consts[60])))
	dH = Fn10102(m, Zz)
	a = m.M
	if dH != 0 {
		goto kB
	}
	AF = 0
	AG = Ap
	AH = AF
	AI = AF
kC:
	AJ = 0
	j = AG
	k = AH
	l = AJ
	n = 1587
	o = AI
	p = AJ
	goto b
kD:
	AK = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < AK {
		goto dS
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = AL
	if AL != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
dS:
	AM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < AM {
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = AM + 1
kE:
	AN = Fn10107(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AN
	fW = 1587
	if AN == 0 {
		j1 = fW
		fZ = X
		goto Q
	}
	AO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < AO {
		goto dT
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = AP
	if AP != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
dT:
	ZA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aR = Fn10108(m, ZA)
	a = m.M
	if aR == 0 {
		db = fW
		dc = X
		goto q
	}
	AQ = m.G1
	ZB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[61])))
	ZC = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[110])))
	AS = 0
	bh = Fn10109(m, aR, ZB, AR, AR, ZC, AS)
	a = m.M
	if bh == AS {
		fa = aR
		fb = fW
		fc = X
		goto w
	}
	ZD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ZD == X {
		goto dU
	}
	ZE = m.G1
	ZF = m.Env.PyDict_SetItemString(m, bh, ZE+89379, X)
	a = m.M
	if 0 <= ZF {
		goto dU
	}
	u = aR
	v = fW
	w = bh
	x = X
	goto c
kB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dH
	jA = 1
	X = m.Env.PyTuple_FromArray(m, b+96, jA)
	a = m.M
	if X != 0 {
		goto kD
	}
	AG = jA
	AH = dH
	AI = 0
	goto kC
dU:
	AT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < AT {
		goto dV
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = AU
	if AU != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
dV:
	ZG = m.G1
	ZH = *(*int32)(unsafe.Add(a, uint32(ZG)+uint32(_consts[61])))
	ZI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c4 = Fn10110(m, aR, ZH, ZI, bh)
	a = m.M
	if c4 == 0 {
		AV = 0
		j = jA
		k = aR
		l = AV
		n = 1587
		o = bh
		p = AV
		goto b
	}
	ZJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	AW = 0
	AX = m.G1
	ZK = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[25])))
	ZL = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[61])))
	ZM = m.Env.PyDict_SetItem(m, ZK, ZL, c4)
	a = m.M
	if !(AW <= ZM) {
		d = aR
		e = 0
		f = 1587
		g = bh
		h = AW
		i = c4
		goto a
	}
	AY = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < AY {
		goto dW
	}
	AZ = AY + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = AZ
	if AZ != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
dW:
	A0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < A0 {
		goto dX
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = A1
	if A1 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
dX:
	A2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < A2 {
		goto dY
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = A3
	if A3 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
dY:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	A4 = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < A4 {
		goto dZ
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = A5
	if A5 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ZN = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(ZN)+uint32(_consts[60])))
	jC = Fn10102(m, ZO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jC
	if jC == 0 {
		as = 1
		P = b
		at = 1590
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jC
	A6 = 1
	af = m.Env.PyTuple_FromArray(m, b+96, A6)
	a = m.M
	if af != 0 {
		goto kF
	}
	A7 = 0
	Bc = A7
	Bd = A7
kG:
	Be = 0
	j = A6
	k = Bc
	l = Be
	n = 1590
	o = Bd
	p = Be
	goto b
kH:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Bf = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < Bf {
		goto d0
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = Bg
	if Bg != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
d0:
	Bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Bh
	jF = Fn10108(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jF
	if jF != 0 {
		goto kI
	}
	cp = 1
	cq = af
	cr = 0
	cs = 1590
	ct = am
	cu = Bh
	goto t
kF:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	A8 = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < A8 {
		goto d1
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = A9
	if A9 != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	Ba = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Ba {
		Bb = af
		goto kJ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = Ba + 1
	ZP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Bb = ZP
kJ:
	am = Fn10107(m, Bb)
	a = m.M
	if am != 0 {
		goto kH
	}
	Bc = af
	Bd = 0
	goto kG
kI:
	Bi = 0
	Bj = 1
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[62])))
	ZQ = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[110])))
	bi = Fn10109(m, jF, am, Bl, Bl, ZQ, Bi)
	a = m.M
	if bi == 0 {
		j = Bj
		k = af
		l = Bi
		n = 1590
		o = am
		p = 0
		goto b
	}
	if am == af {
		goto kK
	}
	Bm = 0
	ZR = m.G1
	ZS = m.Env.PyDict_SetItemString(m, bi, ZR+89379, af)
	a = m.M
	if !(Bm <= ZS) {
		d = af
		e = Bm
		f = 1590
		g = am
		h = 0
		i = bi
		goto a
	}
kK:
	Bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Bn {
		goto d2
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = Bo
	if Bo != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
d2:
	ZT = m.G1
	Bp = 1590
	ZU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ZV = *(*int32)(unsafe.Add(a, uint32(ZT)+uint32(_consts[62])))
	c5 = Fn10110(m, ZU, ZV, am, bi)
	a = m.M
	if c5 == 0 {
		u = 0
		v = Bp
		w = am
		x = bi
		goto c
	}
	ZW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	Bq = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[25])))
	ZY = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[62])))
	ZZ = m.Env.PyDict_SetItem(m, ZX, ZY, c5)
	a = m.M
	if !(0 <= ZZ) {
		u = c5
		v = Bp
		w = am
		x = bi
		goto c
	}
	Br = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < Br {
		goto d3
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = Bs
	if Bs != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
d3:
	Bt = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Bt {
		goto d4
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Bu
	if Bu != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
d4:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Bv = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < Bv {
		goto d5
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = Bw
	if Bw != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
d5:
	Bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Bx
	By = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < By {
		goto d6
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = Bz
	if Bz != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
d6:
	Z0 = m.G1
	Z1 = *(*int32)(unsafe.Add(a, uint32(Z0)+uint32(_consts[60])))
	dI = Fn10102(m, Z1)
	a = m.M
	if dI == 0 {
		aG = Bj
		aH = Bx
		aI = 1593
		aJ = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dI
	BA = 1
	BB = m.Env.PyTuple_FromArray(m, b+96, BA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = BB
	if BB == 0 {
		f0 = BA
		f1 = 0
		f2 = 1593
		f3 = dI
		goto H
	}
	BC = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < BC {
		goto d7
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = BD
	if BD != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
d7:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	BE = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < BE {
		goto kL
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = BE + 1
kL:
	BF = 1
	aF = Fn10107(m, c6)
	a = m.M
	if aF == 0 {
		aG = BF
		aH = 0
		aI = 1593
		aJ = c6
		goto l
	}
	BG = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < BG {
		goto d8
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = BH
	if BH != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
d8:
	jH = 1593
	cl = Fn10108(m, aF)
	a = m.M
	if cl == 0 {
		db = jH
		dc = aF
		goto q
	}
	BI = 0
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[63])))
	Z2 = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[110])))
	c7 = Fn10109(m, cl, aF, BK, BK, Z2, BI)
	a = m.M
	if c7 == 0 {
		u = BI
		v = jH
		w = cl
		x = aF
		goto c
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == jI {
		fX = jI
		goto kM
	}
	Z3 = m.G1
	Z4 = m.Env.PyDict_SetItemString(m, c7, Z3+89379, jI)
	a = m.M
	if Z4 < 0 {
		goto U
	}
	Z5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fX = Z5
kM:
	BL = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < BL {
		goto d9
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = BM
	if BM != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
d9:
	BN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = BN
	Z6 = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(Z6)+uint32(_consts[63])))
	jJ = Fn10110(m, cl, Z7, aF, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jJ
	if jJ == BN {
		goto U
	}
	Z8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jJ)
	a = m.M
	BO = m.G1
	Z9 = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[25])))
	aaa = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[63])))
	aab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aac = m.Env.PyDict_SetItem(m, Z9, aaa, aab)
	a = m.M
	if aac < 0 {
		goto U
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	BP = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < BP {
		goto ea
	}
	BQ = BP + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = BQ
	if BQ != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	BR = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < BR {
		goto eb
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = BS
	if BS != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
eb:
	BT = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < BT {
		goto ec
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = BU
	if BU != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ec:
	BV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < BV {
		goto ed
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = BW
	if BW != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ed:
	aad = m.G1
	aae = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[53])))
	dJ = Fn10102(m, aae)
	a = m.M
	if dJ != 0 {
		goto kN
	}
	fd = BF
	fe = 1596
	goto v
U:
	u = c7
	v = jH
	w = cl
	x = aF
	goto c
kN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dJ
	BX = 1596
	Y = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if Y == 0 {
		jZ = BX
		j0 = dJ
		goto S
	}
	BY = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < BY {
		goto ee
	}
	BZ = BY + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = BZ
	if BZ != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
ee:
	B0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < B0 {
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = B0 + 1
kO:
	an = Fn10107(m, Y)
	a = m.M
	if an == 0 {
		K = BX
		L = Y
		N = Y
		goto h
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < B1 {
		goto ef
	}
	B2 = B1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = B2
	if B2 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ef:
	B3 = 1
	aS = Fn10108(m, an)
	a = m.M
	if aS == 0 {
		B4 = 0
		j = B3
		k = an
		l = B4
		n = 1596
		o = Y
		p = B4
		goto b
	}
	B5 = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[64])))
	aaf = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[110])))
	B7 = 0
	jL = Fn10109(m, aS, an, B6, B6, aaf, B7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jL
	jM = 1596
	if jL == B7 {
		goto eg
	}
	if an == Y {
		goto kP
	}
	aag = m.G1
	aah = m.Env.PyDict_SetItemString(m, jL, aag+89379, Y)
	a = m.M
	if aah < 0 {
		goto eg
	}
kP:
	B8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < B8 {
		goto eh
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = B9
	if B9 != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
eh:
	e7 = m.G1
	aai = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[333])))
	aaj = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[110])))
	aak = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[25])))
	aal = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[334])))
	cm = Fn10106(m, e7+874048, 0, aai, aaj, aak, aal)
	a = m.M
	if cm != 0 {
		goto kQ
	}
	DG = 0
kR:
	DH = 0
	d = an
	e = DH
	f = 1597
	g = DG
	h = DH
	i = aS
	goto a
eg:
	u = an
	v = jM
	w = Y
	x = aS
	goto c
kQ:
	aam = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aan = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	aao = m.G9
	aap = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(aap)+uint32(_consts[135])))
	if aan != aao {
		goto kS
	}
	aaq = m.Env.PyDict_SetItem(m, jN, Ca, cm)
	a = m.M
	Cb = aaq
kT:
	if 0 <= Cb {
		goto kU
	}
	DG = cm
	goto kR
kS:
	aar = m.Env.PyObject_SetItem(m, jN, Ca, cm)
	a = m.M
	Cb = aar
	goto kT
kU:
	Cc = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < Cc {
		goto ei
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = Cd
	if Cd != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ei:
	aas = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(aas)+uint32(_consts[64])))
	aau = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c8 = Fn10110(m, aS, aat, an, aau)
	a = m.M
	if c8 == 0 {
		jO = 0
		d = an
		e = jO
		f = jM
		g = jO
		h = jO
		i = aS
		goto a
	}
	aav = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	Ce = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[25])))
	aax = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[64])))
	aay = m.Env.PyDict_SetItem(m, aaw, aax, c8)
	a = m.M
	if !(0 <= aay) {
		u = an
		v = jM
		w = c8
		x = aS
		goto c
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < Cf {
		goto ej
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = Cg
	if Cg != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
ej:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ch = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < Ch {
		goto ek
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = Ci
	if Ci != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Cj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Cj {
		goto el
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = Ck
	if Ck != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
el:
	Cl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < Cl {
		goto em
	}
	Cm = Cl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = Cm
	if Cm != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
em:
	aaz = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(aaz)+uint32(_consts[53])))
	dK = Fn10102(m, aaA)
	a = m.M
	if dK != 0 {
		goto kV
	}
	Cn = 0
	DC = B3
	DD = Cn
	DE = Cn
kW:
	DF = 0
	j = DC
	k = DD
	l = DF
	n = 1603
	o = DE
	p = DF
	goto b
kV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dK
	jQ = 1
	R = m.Env.PyTuple_FromArray(m, b+96, jQ)
	a = m.M
	if R == 0 {
		DC = jQ
		DD = dK
		DE = 0
		goto kW
	}
	Co = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < Co {
		goto en
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Cp
	if Cp != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
en:
	Cq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Cq {
		goto kX
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Cq + 1
kX:
	Cr = Fn10107(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Cr
	fY = 1603
	if Cr == 0 {
		jR = 0
		d = R
		e = jR
		f = fY
		g = jR
		h = jR
		i = R
		goto a
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Cs {
		goto eo
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = Ct
	if Ct != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
eo:
	aaB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aT = Fn10108(m, aaB)
	a = m.M
	if aT == 0 {
		db = fY
		dc = R
		goto q
	}
	Cu = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[65])))
	aaD = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[110])))
	Cw = 0
	aB = Fn10109(m, aT, aaC, Cv, Cv, aaD, Cw)
	a = m.M
	if aB == Cw {
		fa = aT
		fb = fY
		fc = R
		goto w
	}
	aaE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aaE == R {
		goto kY
	}
	aaF = m.G1
	aaG = m.Env.PyDict_SetItemString(m, aB, aaF+89379, R)
	a = m.M
	if !(0 <= aaG) {
		u = aT
		v = fY
		w = aB
		x = R
		goto c
	}
kY:
	Cx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Cx {
		goto ep
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = Cy
	if Cy != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ep:
	Cz = 0
	e8 = m.G1
	aaH = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[335])))
	aaI = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[110])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[25])))
	aaK = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[336])))
	cn = Fn10106(m, e8+874064, Cz, aaH, aaI, aaJ, aaK)
	a = m.M
	if cn != 0 {
		goto kZ
	}
	DA = Cz
	DB = 1604
k0:
	j = jQ
	k = aT
	l = DA
	n = DB
	o = aB
	p = 0
	goto b
kZ:
	aaL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	aaM = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aaN = m.G9
	aaO = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(aaO)+uint32(_consts[135])))
	if aaM != aaN {
		goto k1
	}
	aaP = m.Env.PyDict_SetItem(m, aB, CA, cn)
	a = m.M
	CB = aaP
k2:
	CC = 0
	if CC <= CB {
		goto k3
	}
	Dx = CC
	Dy = 1604
	Dz = cn
k4:
	d = aT
	e = Dx
	f = Dy
	g = aB
	h = 0
	i = Dz
	goto a
k1:
	aaQ = m.Env.PyObject_SetItem(m, aB, CA, cn)
	a = m.M
	CB = aaQ
	goto k2
k3:
	CD = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < CD {
		goto eq
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = CE
	if CE != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
eq:
	aaR = m.G1
	aaS = *(*int32)(unsafe.Add(a, uint32(aaR)+uint32(_consts[65])))
	aaT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c9 = Fn10110(m, aT, aaS, aaT, aB)
	a = m.M
	if c9 == 0 {
		DA = 0
		DB = 1603
		goto k0
	}
	aaU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
	a = m.M
	CF = 0
	CG = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[25])))
	aaW = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[65])))
	aaX = m.Env.PyDict_SetItem(m, aaV, aaW, c9)
	a = m.M
	if !(CF <= aaX) {
		Dx = CF
		Dy = 1603
		Dz = c9
		goto k4
	}
	CH = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < CH {
		goto er
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = CI
	if CI != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
er:
	CJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < CJ {
		goto es
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = CK
	if CK != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
es:
	CL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < CL {
		goto et
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = CM
	if CM != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
et:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	CN = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < CN {
		goto eu
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = CO
	if CO != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aaY = m.G1
	aaZ = *(*int32)(unsafe.Add(a, uint32(aaY)+uint32(_consts[64])))
	jT = Fn10102(m, aaZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jT
	if jT == 0 {
		as = 1
		P = b
		at = 1608
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jT
	aa0 = m.G78
	aa1 = *(*int32)(unsafe.Add(a, uint32(aa0)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa1
	ag = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if ag != 0 {
		goto k5
	}
	CP = 0
	CU = CP
	CV = CP
k6:
	CW = 0
	j = 1
	k = CU
	l = CW
	n = 1608
	o = CV
	p = CW
	goto b
k7:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	CX = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < CX {
		goto ev
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = CY
	if CY != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
ev:
	CZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = CZ
	jW = Fn10108(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jW
	if jW != 0 {
		goto k8
	}
	cp = 1
	cq = ag
	cr = CZ
	cs = 1608
	ct = ah
	cu = 0
	goto t
k5:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	CQ = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < CQ {
		goto ew
	}
	CR = CQ + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = CR
	if CR != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	CS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < CS {
		CT = ag
		goto k9
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = CS + 1
	aa2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	CT = aa2
k9:
	ah = Fn10107(m, CT)
	a = m.M
	if ah != 0 {
		goto k7
	}
	CU = ag
	CV = 0
	goto k6
k8:
	C0 = 0
	C1 = 1
	C2 = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[66])))
	aa3 = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[110])))
	ao = Fn10109(m, jW, ah, C3, C3, aa3, C0)
	a = m.M
	if ao == 0 {
		j = C1
		k = ag
		l = C0
		n = 1608
		o = ah
		p = 0
		goto b
	}
	if ah == ag {
		goto la
	}
	C4 = 0
	aa4 = m.G1
	aa5 = m.Env.PyDict_SetItemString(m, ao, aa4+89379, ag)
	a = m.M
	if !(C4 <= aa5) {
		d = ag
		e = C4
		f = 1608
		g = ah
		h = 0
		i = ao
		goto a
	}
la:
	C5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < C5 {
		goto ex
	}
	C6 = C5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = C6
	if C6 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ex:
	C7 = 0
	e9 = m.G1
	aa6 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[337])))
	aa7 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[110])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[25])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[338])))
	co = Fn10106(m, e9+874080, C7, aa6, aa7, aa8, aa9)
	a = m.M
	if co != 0 {
		goto lb
	}
	Dv = C7
lc:
	Dw = 0
	d = Dv
	e = Dw
	f = 1609
	g = ah
	h = Dw
	i = ao
	goto a
lb:
	aba = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	abb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	abc = m.G9
	abd = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[135])))
	if abb != abc {
		goto ld
	}
	abe = m.Env.PyDict_SetItem(m, ao, C8, co)
	a = m.M
	C9 = abe
le:
	if 0 <= C9 {
		goto lf
	}
	Dv = co
	goto lc
ld:
	abf = m.Env.PyObject_SetItem(m, ao, C8, co)
	a = m.M
	C9 = abf
	goto le
lf:
	Da = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < Da {
		goto ey
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = Db
	if Db != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ey:
	abg = m.G1
	Dc = 1608
	abh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	abi = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[66])))
	da = Fn10110(m, abh, abi, ah, ao)
	a = m.M
	if da == 0 {
		u = 0
		v = Dc
		w = ah
		x = ao
		goto c
	}
	abj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, da)
	a = m.M
	Dd = m.G1
	abk = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[25])))
	abl = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[66])))
	abm = m.Env.PyDict_SetItem(m, abk, abl, da)
	a = m.M
	if !(0 <= abm) {
		u = da
		v = Dc
		w = ah
		x = ao
		goto c
	}
	De = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < De {
		goto ez
	}
	Df = De + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = Df
	if Df != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ez:
	Dg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < Dg {
		goto eA
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Dh
	if Dh != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
eA:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Di = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < Di {
		goto eB
	}
	Dj = Di + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = Dj
	if Dj != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Dk = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Dk {
		goto eC
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Dl
	if Dl != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
eC:
	abn = m.G1
	abo = *(*int32)(unsafe.Add(a, uint32(abn)+uint32(_consts[53])))
	dL = Fn10102(m, abo)
	a = m.M
	if dL != 0 {
		goto lg
	}
	Du = 0
lh:
	jY = 0
	j = C1
	k = jY
	l = jY
	n = 1614
	o = Du
	p = jY
	goto b
lg:
	Dm = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[25])))
	abq = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[67])))
	abr = m.Env.PyDict_SetItem(m, abp, abq, dL)
	a = m.M
	if !(0 <= abr) {
		Du = dL
		goto lh
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < Dn {
		goto eD
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = Do
	if Do != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
eD:
	dM = m.Env.PyDict_New(m)
	a = m.M
	if dM == 0 {
		Dp = 0
		kp = 1
		kq = Dp
		kr = Dp
		goto X
	}
	Dq = 0
	Dr = m.G1
	abs = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[25])))
	abt = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[339])))
	abu = m.Env.PyDict_SetItem(m, abs, abt, dM)
	a = m.M
	if !(Dq <= abu) {
		kp = 1
		kq = Dq
		kr = dM
		goto X
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < Ds {
		bq = b
		goto o
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = Dt
	if Dt != 0 {
		bq = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
	bq = b
	goto o
fg:
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = EB
	if EB != 0 {
		j = 1
		k = d
		l = e
		n = f
		o = g
		p = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = 1
	k = d
	l = e
	n = f
	o = g
	p = h
	goto b
eI:
	abG = m.Env.PyErr_Occurred(m)
	a = m.M
	if abG != 0 {
		bq = P
		goto o
	}
	abH = m.G1
	abI = m.G3
	abJ = *(*int32)(unsafe.Add(a, uint32(abI)))
	m.Env.PyErr_SetString(m, abJ, abH+10966)
	a = m.M
	bq = P
	goto o
eK:
	EV = 0
	goto eL
}
