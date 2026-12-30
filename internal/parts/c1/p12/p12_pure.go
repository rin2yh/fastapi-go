//go:build !arm64 && !amd64

package p12

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p11"
	"unsafe"
)

func Fn1339(m *base.Module, l0 int32) int32 {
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
	c = Fn1001(m, bW, gQ, gR)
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
	Fn1009(m, sm+40538, bU, sm+2354)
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
	sB = m.G33
	if l0 == sB {
		goto a0
	}
	sC = m.G34
	if l0 == sC {
		goto a0
	}
	sD = m.G5
	if l0 != sD {
		goto dp
	}
a0:
	sE = m.G33
	g0 = base.B2i32(l0 == sE)
dq:
	if g0 != 0 {
		goto dr
	}
	i = l0
	d = 0
g:
	te = m.G33
	if i == te {
		goto a1
	}
	tf = m.G34
	if i == tf {
		goto a1
	}
	tg = m.G5
	if i != tg {
		goto ds
	}
a1:
	th = m.G33
	h5 = base.B2i32(i == th)
dt:
	if h5 == 0 {
		goto du
	}
	dh = 0
	q = Fn1176(m, i, dh, dh)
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
	sw = m.G8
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
	en = Fn1012(m, em)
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
	bi = Fn1176(m, l0, bY, bY)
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
	sH = m.G8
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
	eq = Fn1012(m, ep)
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
	u = Fn1001(m, b2, hl, hm)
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
	sR = m.G16
	if hs == sR {
		goto dQ
	}
	sS = m.G22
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
	s9 = m.G22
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
	sM = m.G8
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
	es = Fn1012(m, er)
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
	s2 = Fn1263(m)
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
	hK = 26280
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hJ + hK
	s3 = m.G39
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = m.Env.PyErr_Format(m, s4, hJ+49410, b+304)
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
	sV = m.G39
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = m.Env.PyErr_Format(m, sW, sU+98481, b+272)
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
	hA = 26280
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hz + hA
	sY = m.G39
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = m.Env.PyErr_Format(m, sZ, hz+49410, b+288)
	a = m.M
	A = et
	B = av
	goto b
d7:
	hA = 99017
	goto d8
d1:
	hL = 0
	s6 = m.T0[ev].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	s7 = Fn1266(m, s6, 2)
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
	hK = 99017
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
	tJ = m.Env.Py_EnterRecursiveCall(m, tI+12836)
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
	tP = m.G22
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
	tW = m.G26
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.Env.PyErr_Format(m, tX, tV+62991, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	e = i
	f = eG
	g = d
	h = 1758
	goto a
dv:
	tk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	tl = m.G15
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
	ig = Fn1191(m, tv)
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
	ty = m.G8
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
	eA = Fn1012(m, ez)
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
	tD = m.G8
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
	eC = Fn1012(m, eB)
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
	tM = m.G28
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	m.Env.PyErr_SetString(m, tN, tL+47128)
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
	t1 = m.G33
	if l == t1 {
		goto bp
	}
	t2 = m.G34
	if l == t2 {
		goto bp
	}
	t3 = m.G5
	if l != t3 {
		goto eA
	}
bp:
	t4 = m.G33
	iP = base.B2i32(l == t4)
eB:
	if iP == 0 {
		goto bq
	}
	dk = 0
	r = Fn1176(m, l, dk, dk)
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
	yV = m.Env.Py_EnterRecursiveCall(m, yU+12836)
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
	y1 = m.G22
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
	v = Fn1001(m, cj, jk, jj)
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
	uy = m.G16
	if jp == uy {
		goto eX
	}
	uz = m.G22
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
	wu = m.G22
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
	wz = m.G33
	if D == wz {
		goto bB
	}
	wA = m.G34
	if D == wA {
		goto bB
	}
	wB = m.G5
	if D != wB {
		goto e5
	}
bB:
	wC = m.G33
	mP = base.B2i32(D == wC)
e6:
	if mP == 0 {
		goto bC
	}
	cA = 0
	s = Fn1176(m, D, cA, cA)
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
	wT = m.G26
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = m.Env.PyErr_Format(m, wU, wS+62991, b+96)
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
	t8 = m.G15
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
	iY = Fn1191(m, ui)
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
	ul = m.G8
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
	eK = Fn1012(m, eJ)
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
	ut = m.G8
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
	eP = Fn1012(m, eO)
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
	uJ = Fn1263(m)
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
	jI = 26280
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jH + jI
	uK = m.G39
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	uM = m.Env.PyErr_Format(m, uL, jH+49410, b+240)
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
	uC = m.G39
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = m.Env.PyErr_Format(m, uD, uB+98481, b+208)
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
	jx = 26280
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jw + jx
	uF = m.G39
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	uH = m.Env.PyErr_Format(m, uG, jw+49410, b+224)
	a = m.M
	G = eR
	goto d
fQ:
	jx = 99017
	goto fR
fK:
	uN = m.T0[eU].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	uO = Fn1266(m, uN, 2)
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
	jI = 99017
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
	uS = m.G8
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
	eX = Fn1012(m, eW)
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
	u4 = m.G30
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
	va = m.G30
	if bp == va {
		cr = dt
		goto p
	}
	goto o
fF:
	kN = m.G1
	Fn1009(m, kN+40538, 1768, kN+2354)
	a = m.M
	Fn1169(m, aw, b+324, b+332, b+328)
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
	vo = Fn1001(m, ct, k2, k1)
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
	vj = m.G8
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	vl = m.Env.PyErr_GivenExceptionMatches(m, kU, vk)
	a = m.M
	if vl == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gh:
	kV = Fn1012(m, fd)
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
	vp = m.G16
	if k7 == vp {
		goto gk
	}
	vq = m.G22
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
	Fn975(m, d)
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
	w = Fn1001(m, cx, l9, l8)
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
	v8 = m.G16
	if mf == v8 {
		goto gu
	}
	v9 = m.G22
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
	Fn975(m, wq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dI
	wr = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn975(m, wr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dI
	ws = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn975(m, ws)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dI
	Fn1268(m, aw, P, aU, Q)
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
	l3 = 26280
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l2 + l3
	v3 = m.G39
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_Format(m, v4, l2+49410, b+192)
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
	vt = m.G39
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	vv = m.Env.PyErr_Format(m, vu, vs+98481, b+160)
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
	lg = 26280
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lf + lg
	vw = m.G39
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	vy = m.Env.PyErr_Format(m, vx, lf+49410, b+176)
	a = m.M
gF:
	aD = le
	aE = d
	aF = 1771
	aG = l
	aH = 0
	goto m
gG:
	lg = 99017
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
	vA = Fn1263(m)
	a = m.M
	if vA == fl {
		goto gy
	}
	f2 = fl
	goto ar
gJ:
	vB = m.T0[fk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	vC = Fn1266(m, vB, 2)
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
	az = Fn998(m, vI)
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
	bt = Fn1001(m, cv, lK, lJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bt
	Fn975(m, fn)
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
	vR = Fn1254(m, aZ, bt)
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
	Fn975(m, bq)
	a = m.M
	Fn975(m, fc)
	a = m.M
	Fn975(m, br)
	a = m.M
	vS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vT = m.G22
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
	v0 = m.G8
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
	fr = Fn1012(m, fq)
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
	l3 = 99017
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
	wj = Fn1263(m)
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
	mA = 26280
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mz + mA
	wk = m.G39
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	wm = m.Env.PyErr_Format(m, wl, mz+49410, b+144)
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
	wc = m.G39
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = m.Env.PyErr_Format(m, wd, wb+98481, b+112)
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
	mn = 26280
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mm + mn
	wf = m.G39
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	wh = m.Env.PyErr_Format(m, wg, mm+49410, b+128)
	a = m.M
	X = ft
	Y = aB
	goto e
g4:
	mn = 99017
	goto g5
gY:
	mB = 0
	wn = m.T0[fx].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	wo = Fn1266(m, wn, 2)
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
	mA = 99017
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
	xt = m.Env.Py_EnterRecursiveCall(m, xs+12836)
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
	xz = m.G22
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
	xE = m.G33
	if j == xE {
		goto ct
	}
	xF = m.G34
	if j == xF {
		goto ct
	}
	xG = m.G5
	if j != xG {
		goto hf
	}
ct:
	xH = m.G33
	nY = base.B2i32(j == xH)
hg:
	if nY == 0 {
		a5 = j
		dW = k
		goto cu
	}
	cG = 0
	by = Fn1176(m, j, cG, cG)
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
	ai = Fn998(m, xO)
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
	x = Fn1001(m, a3, dU, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	Fn975(m, cK)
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
	xR = m.G16
	if of == xR {
		goto hl
	}
	xS = m.G22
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
	x8 = Fn1254(m, c, a4)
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
	U = Fn1001(m, a1, dN, dM)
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
	xg = m.G22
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
	wG = m.G15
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
	mZ = Fn1191(m, wQ)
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
	w4 = m.G8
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
	fC = Fn1012(m, fB)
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
	xn = m.G8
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
	fI = Fn1012(m, fH)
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
	xw = m.G28
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	m.Env.PyErr_SetString(m, xx, xv+47128)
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
	xK = m.G8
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
	fN = Fn1012(m, fM)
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
	x2 = Fn1263(m)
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
	oy = 26280
h1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ox + oy
	x3 = m.G39
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x5 = m.Env.PyErr_Format(m, x4, ox+49410, b+80)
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
	xV = m.G39
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_Format(m, xW, xU+98481, b+48)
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
	on = 26280
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = om + on
	xY = m.G39
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	x0 = m.Env.PyErr_Format(m, xZ, om+49410, b+64)
	a = m.M
	e = j
	f = fS
	g = k
	h = aj
	goto a
h5:
	on = 99017
	goto h6
hZ:
	oz = 0
	x6 = m.T0[fV].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	x7 = Fn1266(m, x6, 2)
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
	oy = 99017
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
	yc = m.G8
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = m.Env.PyErr_GivenExceptionMatches(m, pn, yd)
	a = m.M
	if ye == 0 {
		goto cP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ib:
	po = Fn1012(m, f4)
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
	Fn1009(m, d4+40538, bB, d4+2354)
	a = m.M
	Fn1169(m, aW, b+320, b+340, b+336)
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
	yo = m.G30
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
	yu = m.G30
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
	yA = m.G8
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
	pS = Fn1012(m, gg)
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
	yK = m.G15
	if p1 == yK {
		goto iy
	}
	yL = m.G5
	if aM != yL {
		p2 = m.G1
		yM = *(*int32)(unsafe.Add(a, uint32(p1)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = p2 + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = yM
		yN = m.G26
		yO = *(*int32)(unsafe.Add(a, uint32(yN)))
		yP = m.Env.PyErr_Format(m, yO, p2+26051, b+32)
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
	cV = Fn1001(m, cU, p8, p7)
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
	Fn1044(m, cV, qf, qf)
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
	yY = m.G28
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)))
	m.Env.PyErr_SetString(m, yZ, yX+47128)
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
	ab = Fn1001(m, cZ, q5, q6)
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
	zo = m.G22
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
	zv = m.G26
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	zx = m.Env.PyErr_Format(m, zw, zu+62991, b+256)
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
	zc = m.G8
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
	gt = Fn1012(m, gs)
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
	zH = m.G15
	if rE == zH {
		goto iV
	}
	zI = m.G5
	if aO != zI {
		rF = m.G1
		zJ = *(*int32)(unsafe.Add(a, uint32(rE)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = rF + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = zJ
		zK = m.G26
		zL = *(*int32)(unsafe.Add(a, uint32(zK)))
		zM = m.Env.PyErr_Format(m, zL, rF+26051, b)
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
	bT = Fn1001(m, c0, rK, rL)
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
	Fn1044(m, bT, gD, gD)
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
func Fn7095(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9067(m *base.Module, l0 int32) int32 {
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
	var GU, GV, GW, GX, GY, GZ, G9, Ha, Hb, Hc, Hd, He, Hf, dr, mk, ml int32
	var Hg, Hh, Hi, mm, mn, mo, gP, Hj, Hk, Hl, Hm, mp, gQ, Hn, Ho, Hp int32
	var Hq, mq, gR, Hr, Hs, Ht, Hu, mr, gS, Hv, Hw, Hx, Hy, ms, gT, Hz int32
	var HA, HB, HC, fz, gU, HD, HE, HF, HG, HH, aC, mt, mu, fA, HI, HJ int32
	var bs, mv, mw, mx, HK, my, HL, mz, HM, HN, aU, mA, mB, HO, mC, HP int32
	var mD, HQ, HR, ds, mE, mF, HS, HT, HU, mG, fB, HV, mH, mI, mJ, mK int32
	var mL, mM, fC, bt, fD, HW, HX, bu, HY, mN, HZ, mO, H0, H1, gV, mP int32
	var mQ, H2, mR, gW, H3, mS, H4, H5, bv, mT, gX, mU, mV, gY, H6, mW int32
	var H7, H8, H9, Ia, Ib, Ic, mX, mY, mZ, Id, Ie, cF, gZ, m0, If, m1 int32
	var g0, g1, m2, m3, Ig, Ih, dU, m4, Ii, m5, Ij, m6, Ik, Il, fE, Im int32
	var In, Io, g2, m7, m8, m9, na, nb, g3, Ip, nc, nd, ne, nf, Iq, Ir int32
	var Is, ng, nh, ni, fF, g4, It, Iu, Iv, Iw, nj, g5, Ix, Iy, Iz, IA int32
	var nk, g6, IB, IC, ID, IE, g7, g8, IF, IG, IH, II, IJ, IK, dV, IL int32
	var nl, IM, nm, IN, IO, dt, g9, ha, nn, no, fG, IP, IQ, bw, np, nq int32
	var IR, nr, IS, ns, IT, IU, cG, nt, nu, nv, nw, IV, IW, IX, nx, ny int32
	var IY, IZ, bx, I0, nz, I1, nA, I2, I3, hb, nB, nC, nD, I4, I5, I6 int32
	var by, hc, nE, nF, I7, nG, I8, nH, I9, Ja, hd, nI, nJ, nK, cH, nL int32
	var Jb, Jc, Jd, Je, he, nM, nN, nO, Jf, Jg, bz, Jh, nP, Ji, nQ, Jj int32
	var Jk, du, nR, nS, hf, Jl, Jm, nT, nU, nV, Jn, hg, nW, nX, Jo, Jp int32
	var Jq, hh, nY, nZ, n0, fH, Jr, Js, bA, Jt, n1, Ju, n2, Jv, Jw, dv int32
	var n3, n4, hi, Jx, Jy, n5, n6, n7, Jz, hj, dW, n8, JA, JB, JC, hk int32
	var n9, oa, hl, hm, fI, fJ, JD, JE, JF, JG, ob, JH, JI, JJ, JK, oc int32
	var JL, JM, JN, dX, od, JO, JP, JQ, JR, hn, oe, of, og, dY, JS, JT int32
	var JU, JV, ho, JW, JX, oh, hp, oi, JY, oj, ok, ol, JZ, J0, J1, hq int32
	var om, on, oo, hr, hs, op, J2, J3, J4, oq, or, J5, J6, J7, J8, ht int32
	var dZ, J9, Ka, Kb, Kc, bB, Kd, hu, os, hv, ot, ou, hw, ov, Ke, Kf int32
	var Kg, ow, ox, Kh, Ki, bC, Kj, oy, Kk, oz, Kl, Km, hx, oA, oB, Kn int32
	var oC, hy, Ko, oD, Kp, Kq, cI, hz, oE, oF, fK, oG, oH, oI, oJ, cJ int32
	var oK, av, oL, oM, dw, aV, oN, oO, oP, oQ, Kr, aD, hA, oR, Ks, Kt int32
	var Ku, fL, oS, oT, fM, d0, Kv, Kw, Kx, Ky, hB, Kz, KA, KB, KC, oU int32
	var oV, KD, KE, oW, oX, hC, oY, oZ, hD, KF, KG, hE, KH, o0, o1, KI int32
	var KJ, KK, KL, hF, o2, o3, o4, o5, o6, o7, o8, o9, pa, d1, KM, KN int32
	var KO, KP, cK, KQ, pb, pc, KR, KS, KT, pd, pe, pf, d2, KU, KV, KW int32
	var KX, aK, KY, fN, KZ, K0, pg, K1, K2, ph, K3, K4, pi, pj, K5, K6 int32
	var K7, pk, pl, pm, d3, K8, K9, La, Lb, aL, Lc, fO, Ld, Le, pn, Lf int32
	var Lg, po, Lh, Li, pp, pq, Lj, Lk, Ll, pr, ps, pt, Lm, Ln, bD, hG int32
	var Lo, pu, Lp, pv, Lq, Lr, cL, pw, px, py, S, pz, pA, pB, q, pC int32
	var pD, aW, r, pE, hH, pF, pG, Ls, hI, pH, Lt, Lu, pI, pJ, pK, s int32
	var pL, hJ, d4, Lv, Lw, Lx, Ly, aX, Lz, LA, hK, pM, hL, LB, LC, LD int32
	var pN, LE, LF, pO, pP, pQ, pR, pS, hM, d5, LG, LH, LI, LJ, bE, LK int32
	var hN, LL, LM, LN, pT, LO, LP, pU, pV, pW, pX, hO, bF, pY, pZ, LQ int32
	var LR, LS, LT, hP, d6, LU, LV, LW, LX, aY, LY, d7, hQ, LZ, L0, L3 int32
	var p0, L4, L6, p1, p2, p3, p4, hR, d8, Ma, Mb, Mc, Md, bG, Me, hS int32
	var Mf, Mg, Mh, p5, Mi, Mj, p6, p7, p8, p9, hT, d9, Mk, Ml, Mm, Mn int32
	var bH, Mo, hU, Mp, Mq, Mr, qa, Ms, Mt, qb, qc, qd, qe, hV, ea, Mu int32
	var Mv, Mw, Mx, aZ, My, Mz, hW, MA, MB, MC, qf, MD, ME, qg, qh, qi int32
	var qj, hX, eb, MF, MG, MH, MI, a0, MJ, MK, hY, ML, MM, MN, qk, MO int32
	var MP, ql, qm, qn, qo, hZ, ec, MQ, MR, MS, MT, bI, MU, h0, MV, MW int32
	var MX, qp, MY, MZ, qq, qr, qs, qt, h1, ed, M0, M1, M2, M3, bJ, M4 int32
	var h2, M5, M6, M7, qu, M8, M9, qv, qw, qx, qy, h3, ee, Na, Nb, Nc int32
	var Nd, a1, Ne, Nf, h4, qz, h5, Ng, Nh, Ni, qA, Nj, Nk, qB, qC, qD int32
	var qE, ef, qF, Nl, Nm, Nn, No, bK, Np, h6, Nq, Nr, Ns, qG, Nt, Nu int32
	var qH, qI, qJ, qK, eg, qL, Nv, Nw, Nx, Ny, bL, Nz, h7, NA, NB, NC int32
	var qM, ND, NE, qN, qO, qP, qQ, eh, qR, NF, NG, NH, NI, bM, NJ, h8 int32
	var NK, NL, NM, qS, NN, NO, qT, qU, qV, qW, ei, qX, NP, NQ, NR, NS int32
	var bN, NT, h9, NU, NV, NW, qY, NX, NY, qZ, q0, q1, q2, ej, q3, NZ int32
	var N0, N1, N2, a2, N3, N4, ia, q4, ib, N5, N6, N7, q5, N8, N9, q6 int32
	var q7, q8, q9, ek, ra, Oa, Ob, Oc, Od, bO, Oe, ic, Of, Og, Oh, rb int32
	var Oi, Oj, rc, rd, re, rf, el, rg, Ok, Ol, Om, On, bP, Oo, id, Op int32
	var Oq, Or, rh, Os, Ot, ri, rj, rk, rl, em, rm, Ou, Ov, Ow, Ox, bQ int32
	var Oy, ie, Oz, OA, OB, rn, OC, OD, ro, rp, rq, rr, en, rs, OE, OF int32
	var OG, OH, a3, OI, OJ, ig, rt, ih, OK, OL, OM, ru, ON, OO, rv, rw int32
	var rx, ry, eo, rz, OP, OQ, OR, OS, a4, OT, OU, ii, rA, ij, OV, OW int32
	var OX, rB, OY, OZ, rC, rD, rE, rF, ep, rG, O0, O1, O2, O3, aM, O4 int32
	var O5, O6, ik, rH, il, O7, O8, O9, rI, Pa, Pb, rJ, rK, rL, rM, eq int32
	var rN, Pc, Pd, Pe, Pf, bR, Pg, im, Ph, Pi, Pj, rO, Pk, Pl, rP, rQ int32
	var rR, rS, er, rT, Pm, Pn, Po, Pp, bS, Pq, in, Pr, Ps, Pt, rU, Pu int32
	var Pv, rV, rW, rX, rY, es, rZ, Pw, Px, Py, Pz, bT, PA, io, PB, PC int32
	var PD, r0, PE, PF, r1, r2, r3, r4, et, r5, PG, PH, PI, PJ, a5, PK int32
	var PL, ip, r6, iq, PM, PN, PO, r7, PP, PQ, r8, r9, sa, sb, eu, sc int32
	var PR, PS, PT, PU, bU, PV, ir, PW, PX, PY, sd, PZ, P0, se, sf, sg int32
	var sh, ev, si, P1, P2, P3, P4, bV, P5, is, P6, P7, P8, sj, P9, Qa int32
	var sk, sl, sm, sn, ew, so, Qb, Qc, Qd, Qe, bW, Qf, it, Qg, Qh, Qi int32
	var sp, Qj, Qk, sq, sr, ss, st, ex, su, Ql, Qm, Qn, Qo, bX, Qp, iu int32
	var Qq, Qr, Qs, sv, Qt, Qu, sw, sx, sy, sz, ey, sA, Qv, Qw, Qx, Qy int32
	var bY, Qz, iv, QA, QB, QC, sB, QD, QE, sC, sD, sE, QF, QG, QH, bZ int32
	var sF, QI, sG, sH, sI, QJ, QK, QL, sJ, sK, sL, iw, sM, sN, sO, sP int32
	var sQ, sR, sS, ez, QM, QN, QO, QP, cM, QQ, sT, QR, QS, QT, sU, sV int32
	var sW, ix, QU, sX, QV, c, iy, QW, QX, sY, sZ, s0, QY, QZ, s1, s2 int32
	var Q0, Q1, s3, s4, s5, Q2, Q3, s6, iz, Q4, Q5, cN, Q6, Q7, Q8, s7 int32
	var Q9, Ra, s8, s9, ta, tb, Rb, Rc, cO, Rd, Re, Rf, tc, Rg, Rh, td int32
	var te, tf, tg, Ri, Rj, th, ti, tj, Rk, Rl, tk, tl, Rm, Rn, tm, tn int32
	var to, Ro, Rp, tp, tq, iA, eA, Rq, Rr, Rs, Rt, dx, iB, Ru, Rv, Rw int32
	var Rx, tr, cP, Ry, ts, tt, iC, Rz, RA, RB, tu, RC, RD, tv, tw, tx int32
	var ty, iD, eB, RE, RF, RG, RH, iE, tz, RI, tA, RJ, RK, RL, cQ, iF int32
	var tB, tC, tD, RM, RN, RO, tE, RP, RQ, tF, tG, tH, tI, tJ, t, eC int32
	var RR, RS, RT, RU, ab, RV, RW, RX, tK, tL, fP, RY, RZ, eD, R0, tM int32
	var R1, tN, R2, R3, iG, iH, tO, tP, R4, R5, R6, R7, R8, tQ, R9, Sa int32
	var tR, tS, tT, tU, eE, Sb, Sc, Sd, Se, a6, Sf, Sg, iI, tV, Sh, Si int32
	var Sj, tW, Sk, Sl, tX, tY, tZ, t0, t1, eF, Sm, Sn, So, Sp, b0, Sq int32
	var Sr, Ss, St, t2, Su, Sv, t3, t4, t5, t6, t7, eG, Sw, Sx, Sy, Sz int32
	var b1, SA, SB, SC, SD, t8, SE, SF, t9, ua, ub, uc, ud, eH, SG, SH int32
	var SI, SJ, b2, SK, SL, SM, SN, ue, SO, SP, uf, ug, uh, ui, uj, eI int32
	var SQ, SR, SS, ST, b3, SU, SV, SW, SX, uk, SY, SZ, ul, um, un, uo int32
	var up, eJ, S0, S1, S2, S3, b4, S4, S5, S6, S7, uq, S8, S9, ur, us int32
	var ut, uu, uv, eK, Ta, Tb, Tc, Td, b5, Te, Tf, Tg, Th, uw, Ti, Tj int32
	var ux, uy, uz, uA, uB, eL, Tk, Tl, Tm, Tn, b6, To, Tp, Tq, Tr, uC int32
	var Ts, Tt, uD, uE, uF, uG, uH, eM, Tu, Tv, Tw, Tx, b7, Ty, Tz, TA int32
	var TB, uI, TC, TD, uJ, uK, uL, uM, uN, eN, TE, TF, TG, TH, b8, TI int32
	var TJ, TK, TL, uO, TM, TN, uP, uQ, uR, uS, uT, eO, TO, TP, TQ, TR int32
	var b9, TS, TT, TU, TV, uU, TW, TX, uV, uW, uX, uY, uZ, eP, TY, TZ int32
	var T1, T2, a7, T3, T4, iJ, u0, T5, T6, T7, u1, T8, T9, u2, u3, u4 int32
	var u5, u6, eQ, Ua, Ub, Uc, Ud, a8, Ue, Uf, iK, u7, Ug, Uh, Ui, u8 int32
	var Uj, Uk, u9, va, vb, vc, vd, eR, Ul, Um, Un, Uo, ca, Up, Uq, Ur int32
	var Us, ve, Ut, Uu, vf, vg, vh, vi, vj, eS, Uv, Uw, Ux, Uy, cb, Uz int32
	var UA, UB, UC, vk, UD, UE, vl, vm, vn, vo, vp, eT, UF, UG, UH, UI int32
	var cc, UJ, UK, UL, UM, vq, UN, UO, vr, vs, vt, vu, vv, eU, UP, UQ int32
	var UR, US, cd, UT, UU, UV, UW, vw, UX, UY, vx, vy, vz, vA, vB, eV int32
	var UZ, U0, U1, U2, ce, U3, U4, U5, U6, vC, U7, U8, vD, vE, vF, vG int32
	var a9, vH, U9, Va, Vb, Vc, eW, vI, Vd, Ve, Vf, Vg, aN, Vh, Vi, iL int32
	var vJ, eX, Vj, Vk, Vl, vK, Vm, Vn, vL, vM, vN, vO, eY, Vo, Vp, Vq int32
	var Vr, aw, iM, Vs, Vt, Vu, vP, vQ, vR, Vv, Vw, Vx, Vy, Vz, vS, VA int32
	var VB, vT, vU, vV, vW, eZ, VC, VD, VE, VF, cf, iN, VG, VH, VI, VJ int32
	var vX, VK, VL, vY, vZ, v0, v1, e0, VM, VN, VO, VP, cg, iO, VQ, VR int32
	var VS, VT, v2, VU, VV, v3, v4, v5, v6, v7, VW, VX, VY, cR, v8, v9 int32
	var wa, wb, wc, VZ, wd, V0, V1, V2, we, wf, wg, wh, wi, dy, fQ, V3 int32
	var V4, dz, wj, V5, V6, V7, wk, wl, ba, V8, V9, dA, Q, wm, wn, wo int32
	var wp, Z, wq, wr, ax, iP, ws, Wa, Wb, iQ, Wc, Wd, wt, wu, ac, We int32
	var Wf, cS, iR, Wg, Wh, Wi, wv, Wj, Wk, ww, wx, wy, e1, Wl, Wm, Wn int32
	var Wo, ay, Wp, Wq, Wr, wz, wA, Ws, Wt, ch, Wu, wB, Wv, wC, Ww, Wx int32
	var iS, wD, wE, Wy, Wz, iT, WA, WB, WC, wF, WD, WE, wG, wH, wI, e2 int32
	var WF, WG, WH, WI, bb, WJ, WK, iU, WL, WM, WN, wJ, WO, WP, wK, wL int32
	var wM, WQ, WR, WS, ci, cT, cU, WT, wN, wO, wP, wQ, WU, WV, WW, wR int32
	var wS, iV, wT, wU, wV, wW, wX, wY, wZ, iW, WX, WY, dB, WZ, W0, W1 int32
	var w0, w1, W2, iX, W3, W4, W5, W6, W7, w2, fR, w3, w4, w5, W8, W9 int32
	var Xa, Xb, Xc, iY, T, w6, w7, fS, w8, w9, Xd, aO, xa, Xe, xb, Xf int32
	var xc, bc, Xg, Xh, Xi, xd, xe, Xj, Xk, Xl, cV, xf, Xm, xg, xh, Xn int32
	var Xo, Xp, xi, xj, xk, xl, xm, xn, iZ, xo, xp, Xq, Xr, i0, xq, ad int32
	var xr, i1, xs, xt, xu, Xs, xv, aj, xw, xx, xy, i2, xz, xA, xB, i3 int32
	var xC, xD, xE, xF, Xt, bd, xG, Xu, Xv, xH, xI, Xw, xJ, Xx, Xy, cW int32
	var Xz, xK, XA, XB, XC, xL, xM, xN, xO, i4, xP, xQ, xR, xS, xT, XD int32
	var XE, dC, xU, xV, xW, xX, cX, xY, xZ, aE, x0, x1, i5, cj, x2, x3 int32
	var x4, XF, cY, i6, XG, XH, XI, fT, x5, x6, x7, XJ, XK, i7, XL, x8 int32
	var XM, XN, XO, XP, i8, x9, ya, yb, yc, yd, ye, yf, yg, XQ, XR, dD int32
	var yh, U, yi, yj, yk, ak, yl, ym, yn, aP, yo, yp, yq, XS, yr, i9 int32
	var ja, XT, XU, ys, yt, e3, XV, XW, XX, XY, ck, XZ, jb, X0, X1, X2 int32
	var yu, X3, X4, yv, yw, yx, X5, X6, X7, cZ, X8, yy, X9, Ya, Yb, yz int32
	var yA, jc, yB, yC, yD, yE, yF, yG, Yc, Yd, dE, yH, jd, V, yI, yJ int32
	var yK, yL, yM, yN, yO, yP, fU, yQ, yR, Ye, aQ, yS, Yf, yT, Yg, yU int32
	var be, Yh, Yi, Yj, yV, yW, Yk, Yl, Ym, c0, yX, Yn, yY, yZ, Yo, Yp int32
	var Yq, y0, y1, y2, y3, y4, y5, je, y6, y7, Yr, Ys, jf, y8, ae, y9 int32
	var jg, za, zb, zc, Yt, zd, al, ze, zf, zg, jh, zh, zi, zj, ji, zk int32
	var zl, zm, zn, Yu, bf, zo, Yv, Yw, zp, zq, Yx, zr, Yy, Yz, c1, YA int32
	var zs, YB, YC, YD, zt, zu, zv, zw, jj, zx, zy, zz, zA, zB, YE, YF int32
	var dF, zC, zD, zE, zF, c2, zG, zH, aa, zI, zJ, jk, az, zK, zL, YG int32
	var I, jl, YH, YI, YJ, fV, zM, zN, jm, e4, YK, YL, YM, YN, jn, YO int32
	var YP, YQ, jo, zO, YR, YS, YT, zP, zQ, YU, YV, zR, jp, zS, zT, jq int32
	var e5, YW, YX, YY, YZ, jr, Y0, Y1, Y2, Y3, zU, zV, Y4, Y5, zW, js int32
	var zX, zY, zZ, z0, z1, jt, Y6, z2, Y7, Y8, e6, z3, Y9, Za, Zb, z4 int32
	var Zc, Zd, z5, z6, ju, z7, z8, z9, Ze, Zf, jv, Zg, Aa, Zh, Zi, Zj int32
	var Zk, jw, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Zl, Zm, dG, Aj, W, Ak int32
	var Al, Am, aA, An, Ao, Ap, bg, Aq, Ar, As, Zn, At, jx, jy, Zo, Zp int32
	var Au, Av, Zq, Zr, Zs, c3, Zt, Aw, Zu, Zv, Zw, Ax, Ay, jz, Az, AA int32
	var AB, AC, AD, AE, Zx, Zy, dH, AF, jA, X, AG, AH, AI, AJ, AK, AL int32
	var AM, AN, fW, AO, AP, Zz, aR, AQ, ZA, AR, ZB, AS, bh, ZC, ZD, ZE int32
	var AT, AU, ZF, ZG, ZH, c4, AV, ZI, AW, AX, ZJ, ZK, ZL, AY, AZ, A0 int32
	var A1, A2, A3, jB, A4, A5, ZM, ZN, jC, A6, af, A7, jD, A8, A9, Ba int32
	var ZO, Bb, am, Bc, Bd, Be, jE, Bf, Bg, Bh, jF, Bi, Bj, Bk, Bl, ZP int32
	var bi, Bm, ZQ, ZR, Bn, Bo, ZS, Bp, ZT, ZU, c5, ZV, Bq, ZW, ZX, ZY int32
	var Br, Bs, Bt, Bu, jG, Bv, Bw, Bx, By, Bz, ZZ, Z0, dI, BA, BB, BC int32
	var BD, c6, BE, BF, aF, BG, BH, jH, cl, BI, BJ, BK, Z1, c7, jI, Z2 int32
	var Z3, Z4, fX, BL, BM, BN, Z5, Z6, jJ, Z7, BO, Z8, Z9, aaa, aab, jK int32
	var BP, BQ, BR, BS, BT, BU, BV, BW, aac, aad, dJ, BX, Y, BY, BZ, B0 int32
	var an, B1, B2, B3, aS, B4, B5, B6, aae, B7, jL, jM, aaf, aag, B8, B9 int32
	var e7, aah, aai, aaj, aak, cm, aal, jN, aam, aan, aao, Ca, aap, aaq, Cb, Cc int32
	var Cd, aar, aas, aat, c8, jO, aau, Ce, aav, aaw, aax, Cf, Cg, jP, Ch, Ci int32
	var Cj, Ck, Cl, Cm, aay, aaz, dK, Cn, jQ, R, Co, Cp, Cq, Cr, fY, jR int32
	var Cs, Ct, aaA, aT, Cu, aaB, Cv, aaC, Cw, aB, aaD, aaE, aaF, Cx, Cy, Cz int32
	var e8, aaG, aaH, aaI, aaJ, cn, aaK, aaL, aaM, aaN, CA, aaO, aaP, CB, CC, CD int32
	var CE, aaQ, aaR, aaS, c9, aaT, CF, CG, aaU, aaV, aaW, CH, CI, CJ, CK, CL int32
	var CM, jS, CN, CO, aaX, aaY, jT, aaZ, aa0, ag, CP, jU, CQ, CR, CS, aa1 int32
	var CT, ah, CU, CV, CW, jV, CX, CY, CZ, jW, C0, C1, C2, C3, aa2, ao int32
	var C4, aa3, aa4, C5, C6, C7, e9, aa5, aa6, aa7, aa8, co, aa9, aba, abb, abc int32
	var C8, abd, abe, C9, Da, Db, abf, Dc, abg, abh, da, abi, Dd, abj, abk, abl int32
	var De, Df, Dg, Dh, jX, Di, Dj, Dk, Dl, abm, abn, dL, Dm, abo, abp, abq int32
	var Dn, Do, dM, Dp, Dq, Dr, abr, abs, abt, Ds, Dt, Du, jY, Dv, Dw, Dx int32
	var Dy, Dz, DA, DB, DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL, DM, DN int32
	var DO, jZ, j0, db, dc, DP, j1, fZ, j2, j3, j4, DQ, DR, DS, DT, DU int32
	var DV, DW, DX, DY, DZ, D0, j5, j6, j7, j8, D1, dd, de, df, dg, dh int32
	var di, abu, abv, abw, D2, fa, fb, fc, j9, ka, kb, D3, E, F, G, H int32
	var D4, y, z, A, D5, D6, D7, D8, J, D9, bj, bk, Ea, Eb, Ec, Ed int32
	var Ee, Ef, kc, Eg, Eh, Ei, kd, Ej, Ek, El, Em, En, Eo, Ep, ke, fd int32
	var fe, Eq, kf, kg, ff, fg, fh, Er, kh, f0, f1, f2, f3, Es, Et, Eu int32
	var Ev, bl, bm, Ew, ki, abx, Ex, Ey, kj, kk, kl, km, kn, ko, bn, bo int32
	var bp, K, L, N, u, v, w, x, Ez, d, e, f, g, h, i, EA int32
	var EB, ap, fi, fj, kp, kq, kr, EC, aby, abz, abA, ks, ED, EE, EF, f4 int32
	var f5, aq, ar, B, C, D, aG, aH, aI, aJ, EG, j, k, l, n, o int32
	var p, f6, EH, EI, cp, cq, cr, cs, ct, cu, EJ, EK, fk, fl, fm, fn int32
	var fo, f7, f8, f9, ga, gb, gc, EL, EM, dj, dk, dl, dm, dn, EN, EO int32
	var EP, EQ, as, P, at, abB, ER, abC, abD, kt, ES, gd, abE, ET, EU, abF int32
	var abG, abH, abI, bq, abJ, abK, EV, ku, kv int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = E5, H9, JW, Kd, Kz, KH, KQ, KY, Lc, Lz, LK, LY, Me, Mo, My, Mz
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = MJ, MK, MU, M4, Ne, Np, Nz, NJ, NT, N3, Oe, Oo, Oy, OI, OT, O4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = O5, Pg, Pq, PA, PK, PV, P5, Qf, Qp, Qz, QI, QQ, Ru, RI, RV, Sf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Sq, SA, SK, SU, S4, Te, To, Ty, TI, TS, T3, Ue, Up, Uz, UJ, UT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = U3, Vh, Vs, VG, VQ, VZ, Wp, WJ, WK, WT, Xm, Xz, XL, XZ, X8, Yn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = YA, YO, Y0, Zg, Zt, ZI, ZV, Z7, aal, aau, aaK, aaT, aa9, abi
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
	m.Env.PyErr_SetString(m, E0, EY+91509)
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
	kB = m.Env.PyImport_AddModuleRef(m, kA+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[26]))) = kB
	if kB == 0 {
		goto B
	}
	kC = m.G1
	kD = m.Env.PyImport_AddModuleRef(m, kC+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[27]))) = kD
	if kD == 0 {
		goto B
	}
	kE = 0
	ge = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[24])))
	E2 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[26])))
	E3 = m.Env.PyObject_SetAttrString(m, E1, ge+79331, E2)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gg + 9913
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gg + 50919
	kF = b + 96
	E5 = m.Env.PyOS_snprintf(m, kF, int32(200), gg+70480, b+32)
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
	abB = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(abB)+uint32(_consts[24])))
	if ER == 0 {
		goto eI
	}
	abC = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[25])))
	if as^1|base.B2i32(abD == 0) != 0 {
		gd = ER
		goto eJ
	}
	kt = m.G1
	Fn9099(m, kt+9908, at, kt+1117)
	a = m.M
	ES = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[24])))
	if ES == 0 {
		bq = P
		goto o
	}
	gd = ES
eJ:
	abE = m.G1
	*(*int32)(unsafe.Add(a, uint32(abE)+uint32(_consts[24]))) = 0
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
	abJ = m.G1
	abK = *(*int32)(unsafe.Add(a, uint32(abJ)+uint32(_consts[24])))
	if abK != 0 {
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
	aby = m.G1
	abz = m.G6
	abA = *(*int32)(unsafe.Add(a, uint32(abz)))
	m.Env.PyErr_SetString(m, abA, aby+69012)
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
	kI = m.Env.PyBytes_FromStringAndSize(m, kH+99017, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[29]))) = kI
	if kI == gj {
		aq = gj
		ar = do
		goto i
	}
	gk = 0
	kJ = m.G1
	kK = m.Env.PyUnicode_FromStringAndSize(m, kJ+99017, gk)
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
	E9 = int32(*(*uint8)(unsafe.Add(a, uint32(E8+501232+gm))))
	dp = kM
	fq = E9 | 65280
	cv = gm + 1
eO:
	if fq&1 == 0 {
		goto eP
	}
	Fa = m.G1
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(Fa+501232+cv))))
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
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(Ff+498976+fu))))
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
	kP = Fc + 501232 + cv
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
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(Fd+501232+cv+2))))
	gp = cv + 3
	gq = dP<<7&16256 + gn
	fr = Fe
	goto aa
eW:
	gv = kV
	fx = -344
eX:
	kX = m.G1
	Fj = int32(*(*uint16)(unsafe.Add(a, uint32(kX+500880+fx+344))))
	kY = Fj & 511
	kZ = m.Env.PyBytes_FromStringAndSize(m, dO+gv, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX+971332+fx+2720))) = kZ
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
	*(*int32)(unsafe.Add(a, uint32(Fi+971332+fu+484))) = fw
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
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk+971332+gx)))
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
	gy = Fn + 509912
e1:
	if 8 < uint32(dQ) {
		goto e2
	}
	Fo = m.G1
	Fp = int32(*(*int8)(unsafe.Add(a, uint32(Fo+509920+dQ))))
	gz = Fp
ac:
	Ft = m.G1
	k6 = m.Env.PyLong_FromLong(m, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ft+971332+fy+2780))) = k6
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
	dR = m.Env.PyUnicode_FromStringAndSize(m, Fu+86372, int32(9))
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
	Fz = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Fz
	lf = 1
	dT = m.Env.PyTuple_Pack(m, lf, b+16)
	a = m.M
	if dT == 0 {
		goto e6
	}
	lg = m.G1
	lh = Fn9068(m, 0, lg+829312, dT)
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
	lm = Fn9068(m, FE, gA+829400, ll)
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
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr+509940+fy+8)))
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
	FN = m.Env.PyDict_GetItemString(m, gC, FM+9913)
	a = m.M
	if FN != 0 {
		goto fd
	}
	lo = 0
	lp = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[24])))
	FP = m.Env.PyDict_SetItemString(m, gC, lp+9913, FO)
	a = m.M
	if FP < lo {
		ap = lo
		goto j
	}
fd:
	lq = 0
	FQ = Fn9069(m)
	a = m.M
	if FQ < lq {
		ap = lq
		goto j
	}
	lr = 0
	FR = Fn9070(m)
	a = m.M
	if FR < lr {
		ap = lr
		goto j
	}
	ls = 0
	FS = Fn9071(m)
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
	FV = Fn9072(m)
	a = m.M
	if FV < lv {
		ap = lv
		goto j
	}
	lw = 0
	FW = Fn9073(m)
	a = m.M
	if FW < lw {
		ap = lw
		goto j
	}
	lx = 0
	FX = Fn9074(m)
	a = m.M
	if FX < lx {
		ap = lx
		goto j
	}
	ly = 0
	FY = Fn9075(m)
	a = m.M
	if FY < ly {
		ap = ly
		goto j
	}
	lz = 0
	FZ = Fn9076(m)
	a = m.M
	if FZ < lz {
		ap = lz
		goto j
	}
	gD = 0
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[38])))
	cw = Fn9077(m, F1, gD, gD)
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
	cx = Fn9077(m, F6, gE, gE)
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
	cy = Fn9077(m, Gb, gF, gF)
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
	cz = Fn9077(m, Gg, gG, gG)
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
	cA = Fn9077(m, Gl, gH, gH)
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
	cB = Fn9077(m, Gq, gI, gI)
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
	cC = Fn9077(m, Gv, gJ, gJ)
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
	cD = Fn9077(m, GA, gK, gK)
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
	cE = Fn9077(m, GF, gL, gL)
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
	br = Fn9077(m, GK, b+96, au)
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
	gN = Fn9078(m, br, mc)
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
	G9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G9
	Ha = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Ha
	Hb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Hb
	Hc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Hc
	Hd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Hd
	He = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = He
	Hf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Hf
	dr = Fn9079(m, b+96, 18)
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
	Hg = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[25])))
	Hh = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[69])))
	Hi = m.Env.PyDict_SetItem(m, Hg, Hh, dr)
	a = m.M
	if !(mk <= Hi) {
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
	Hj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[25])))
	Hk = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[70])))
	Hl = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[71])))
	Hm = m.Env.PyDict_SetItem(m, Hj, Hk, Hl)
	a = m.M
	if !(mo <= Hm) {
		B = au
		C = 92
		D = mo
		goto e
	}
	mp = 0
	gQ = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[25])))
	Ho = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[72])))
	Hp = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[73])))
	Hq = m.Env.PyDict_SetItem(m, Hn, Ho, Hp)
	a = m.M
	if !(mp <= Hq) {
		B = au
		C = 93
		D = mp
		goto e
	}
	mq = 0
	gR = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[25])))
	Hs = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[74])))
	Ht = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[75])))
	Hu = m.Env.PyDict_SetItem(m, Hr, Hs, Ht)
	a = m.M
	if !(mq <= Hu) {
		B = au
		C = 95
		D = mq
		goto e
	}
	mr = 0
	gS = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[25])))
	Hw = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[76])))
	Hx = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[77])))
	Hy = m.Env.PyDict_SetItem(m, Hv, Hw, Hx)
	a = m.M
	if !(mr <= Hy) {
		B = au
		C = 98
		D = mr
		goto e
	}
	ms = 0
	gT = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[25])))
	HA = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[78])))
	HB = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[79])))
	HC = m.Env.PyDict_SetItem(m, Hz, HA, HB)
	a = m.M
	if !(ms <= HC) {
		B = au
		C = 99
		D = ms
		goto e
	}
	fz = 0
	gU = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[25])))
	HE = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[80])))
	HF = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[81])))
	HG = m.Env.PyDict_SetItem(m, HD, HE, HF)
	a = m.M
	if fz <= HG {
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
	HK = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[82])))
	HL = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(HL)+72))
	if mz == 0 {
		goto fl
	}
	HM = m.T0[mz].(func(*base.Module, int32, int32) int32)(m, bs, my)
	a = m.M
	aU = HM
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
	HH = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[25])))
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
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[42])))
	bs = Fn9080(m, HJ)
	a = m.M
	if bs != 0 {
		goto fk
	}
	mv = fA
	mw = aC
	goto fj
fl:
	HN = m.Env.PyObject_GetAttr(m, bs, my)
	a = m.M
	aU = HN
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
	HO = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[83])))
	HP = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(HP)+72))
	if mD == 0 {
		goto fq
	}
	HQ = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, aU, mC)
	a = m.M
	ds = HQ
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
	HR = m.Env.PyObject_GetAttr(m, aU, mC)
	a = m.M
	ds = HR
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
	HS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = HS
	HT = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
	mG = 0
	fB = m.Env.PyObject_VectorcallMethod(m, HU, b+96, int32(-2147483646), mG)
	a = m.M
	HV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9066(m, HV)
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
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[42])))
	bu = Fn9080(m, HX)
	a = m.M
	if bu != 0 {
		goto ft
	}
	bl = 0
	bm = fD
p:
	Ew = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[37])))
	abx = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[37]))) = abx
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
	HY = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[82])))
	HZ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(HZ)+72))
	if mO == 0 {
		goto fv
	}
	H0 = m.T0[mO].(func(*base.Module, int32, int32) int32)(m, bu, mN)
	a = m.M
	gV = H0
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
	H2 = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[83])))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H3 = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(H3)+72))
	if mS == 0 {
		goto fx
	}
	H4 = m.T0[mS].(func(*base.Module, int32, int32) int32)(m, gW, mR)
	a = m.M
	bv = H4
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
	H6 = m.G5
	if bv != H6 {
		goto fz
	}
	mW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = mW + 22052
	H7 = m.G4
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)))
	H9 = m.Env.PyErr_Format(m, H8, mW+98657, b)
	a = m.M
	Ia = m.G5
	bl = Ia
	bm = gY
	goto p
fv:
	H1 = m.Env.PyObject_GetAttr(m, bu, mN)
	a = m.M
	gV = H1
	goto fw
fx:
	H5 = m.Env.PyObject_GetAttr(m, gW, mR)
	a = m.M
	bv = H5
	goto fy
fz:
	Ib = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[85])))
	mX = Fn9081(m, bv, Ic, b+80, b+76)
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
	Id = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Ie = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gZ = 0
G:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m0
	If = Fn9082(m, cF, Ie, b+88, m0, b+84, Id)
	a = m.M
	switch If + 1 {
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
	Ig = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[37])))
	dU = Ih
aA:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m4
	Ii = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[86])))
	Ij = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(Ij)+72))
	if m6 == m4 {
		goto fB
	}
	Ik = m.T0[m6].(func(*base.Module, int32, int32) int32)(m, dU, m5)
	a = m.M
	fE = Ik
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fE
	if fE == 0 {
		bl = gZ
		bm = cF
		goto p
	}
	Im = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[37])))
	Io = m.Env.PyDict_SetItem(m, bt, In, fE)
	a = m.M
	if Io != 0 {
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
	Ip = m.G5
	*(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[37]))) = Ip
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
	Iq = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[25])))
	Ir = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[68])))
	Is = m.Env.PyDict_SetItem(m, Iq, Ir, bt)
	a = m.M
	if ne <= Is {
		goto fD
	}
	K = 108
	L = ne
	N = bt
	goto h
fB:
	Il = m.Env.PyObject_GetAttr(m, dU, m5)
	a = m.M
	fE = Il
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
	It = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[25])))
	Iu = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[87])))
	Iv = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[88])))
	Iw = m.Env.PyDict_SetItem(m, It, Iu, Iv)
	a = m.M
	if !(ni <= Iw) {
		B = fF
		C = 111
		D = ni
		goto e
	}
	nj = 0
	g5 = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[25])))
	Iy = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[89])))
	Iz = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[90])))
	IA = m.Env.PyDict_SetItem(m, Ix, Iy, Iz)
	a = m.M
	if !(nj <= IA) {
		B = fF
		C = 112
		D = nj
		goto e
	}
	nk = 0
	g6 = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[25])))
	IC = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[91])))
	ID = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[90])))
	IE = m.Env.PyDict_SetItem(m, IB, IC, ID)
	a = m.M
	if !(nk <= IE) {
		B = fF
		C = 119
		D = nk
		goto e
	}
	g7 = 0
	g8 = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[25])))
	IG = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[92])))
	IH = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[93])))
	II = m.Env.PyDict_SetItem(m, IF, IG, IH)
	a = m.M
	if !(g7 <= II) {
		B = fF
		C = 123
		D = g7
		goto e
	}
	IJ = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[44])))
	dV = Fn9080(m, IK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dV
	if dV == 0 {
		as = 1
		P = b
		at = 151
		goto k
	}
	IL = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[94])))
	IM = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(IM)+72))
	if nm == 0 {
		goto fE
	}
	IN = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, dV, nl)
	a = m.M
	dt = IN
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
	IO = m.Env.PyObject_GetAttr(m, dV, nl)
	a = m.M
	dt = IO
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
	IP = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = IQ
	bw = Fn9083(m, dt, b+100, -2147483647, fG)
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
	IR = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[96])))
	IS = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(IS)+72))
	if ns == 0 {
		goto fI
	}
	IT = m.T0[ns].(func(*base.Module, int32, int32) int32)(m, bw, nr)
	a = m.M
	cG = IT
fJ:
	if cG != 0 {
		goto fK
	}
	K = 151
	L = 0
	N = bw
	goto h
fI:
	IU = m.Env.PyObject_GetAttr(m, bw, nr)
	a = m.M
	cG = IU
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
	IV = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[25])))
	IW = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[97])))
	IX = m.Env.PyDict_SetItem(m, IV, IW, cG)
	a = m.M
	if !(nv <= IX) {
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
	IY = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[44])))
	bx = Fn9080(m, IZ)
	a = m.M
	if bx == 0 {
		aq = g9
		ar = 152
		goto i
	}
	I0 = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[94])))
	I1 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(I1)+72))
	if nA == 0 {
		goto fL
	}
	I2 = m.T0[nA].(func(*base.Module, int32, int32) int32)(m, bx, nz)
	a = m.M
	hb = I2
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
	I3 = m.Env.PyObject_GetAttr(m, bx, nz)
	a = m.M
	hb = I3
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
	I4 = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I5
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	by = Fn9083(m, I6, b+100, -2147483647, nD)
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
	I7 = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[99])))
	I8 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(I8)+72))
	if nH == 0 {
		goto fO
	}
	I9 = m.T0[nH].(func(*base.Module, int32, int32) int32)(m, by, nG)
	a = m.M
	hd = I9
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
	Ja = m.Env.PyObject_GetAttr(m, by, nG)
	a = m.M
	hd = Ja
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
	Jb = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[25])))
	Jc = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[100])))
	Jd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Je = m.Env.PyDict_SetItem(m, Jb, Jc, Jd)
	a = m.M
	if !(nK <= Je) {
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
	Jf = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[44])))
	bz = Fn9080(m, Jg)
	a = m.M
	if bz == 0 {
		B = cH
		C = 159
		D = nO
		goto e
	}
	Jh = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[94])))
	Ji = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(Ji)+72))
	if nQ == 0 {
		goto fR
	}
	Jj = m.T0[nQ].(func(*base.Module, int32, int32) int32)(m, bz, nP)
	a = m.M
	du = Jj
fS:
	if du != 0 {
		goto fT
	}
	K = 159
	L = 0
	N = bz
	goto h
fR:
	Jk = m.Env.PyObject_GetAttr(m, bz, nP)
	a = m.M
	du = Jk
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
	Jl = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Jm
	nT = Fn9083(m, du, b+100, -2147483647, hf)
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
	Jn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hg = Jn
fU:
	if hg == 0 {
		Er = hf
		goto aL
	}
	nW = 0
	nX = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[25])))
	Jp = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[102])))
	Jq = m.Env.PyDict_SetItem(m, Jo, Jp, hg)
	a = m.M
	if Jq < nW {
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
	Jr = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[44])))
	bA = Fn9080(m, Js)
	a = m.M
	if bA == n0 {
		aq = cH
		ar = fH
		goto i
	}
	Jt = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[94])))
	Ju = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(Ju)+72))
	if n2 == 0 {
		goto fW
	}
	Jv = m.T0[n2].(func(*base.Module, int32, int32) int32)(m, bA, n1)
	a = m.M
	dv = Jv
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
	Jx = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Jy
	n5 = Fn9083(m, dv, b+100, -2147483647, hi)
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
	Jz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hj = Jz
fY:
	if hj == 0 {
		ff = cH
		fg = hi
		fh = fH
		goto u
	}
	dW = 0
	n8 = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[25])))
	JB = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[104])))
	JC = m.Env.PyDict_SetItem(m, JA, JB, hj)
	a = m.M
	if JC < dW {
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
	Jw = m.Env.PyObject_GetAttr(m, bA, n1)
	a = m.M
	dv = Jw
	goto fX
f0:
	fI = 170
	fJ = 1
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[105])))
	JF = m.Env.PySet_Add(m, hm, JE)
	a = m.M
	if JF < 0 {
		ff = fJ
		fg = hl
		fh = fI
		goto u
	}
	JG = m.G1
	ob = 0
	JH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	JI = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[106])))
	JJ = m.Env.PySet_Add(m, JH, JI)
	a = m.M
	if JJ < ob {
		ff = fJ
		fg = ob
		fh = fI
		goto u
	}
	JK = m.G1
	oc = 0
	JL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	JM = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[107])))
	JN = m.Env.PySet_Add(m, JL, JM)
	a = m.M
	if JN < oc {
		ff = fJ
		fg = oc
		fh = fI
		goto u
	}
	dX = 0
	od = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[25])))
	JP = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[108])))
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	JR = m.Env.PyDict_SetItem(m, JO, JP, JQ)
	a = m.M
	if JR < dX {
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
	JS = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[109])))
	JT = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[110])))
	JU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[25])))
	JV = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[111])))
	ho = Fn9084(m, dY+828192, og, JS, JT, JU, JV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ho
	if ho == 0 {
		as = 1
		P = b
		at = 173
		goto k
	}
	JW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ho)
	a = m.M
	JX = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hp = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(oh)+64)) = hp
	oi = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < oi {
		oj = oh
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = oi + 1
	JY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oj = JY
f1:
	ok = 0
	ol = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[25])))
	J0 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[109])))
	J1 = m.Env.PyDict_SetItem(m, JZ, J0, oj)
	a = m.M
	if !(ok <= J1) {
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
	J2 = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[113])))
	J3 = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[114])))
	J4 = m.Env.PyDict_SetItem(m, hr, J2, J3)
	a = m.M
	if J4 < 0 {
		kf = oo
		goto I
	}
	oq = m.G1
	or = 0
	J5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J6 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[115])))
	J7 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[114])))
	J8 = m.Env.PyDict_SetItem(m, J5, J6, J7)
	a = m.M
	if J8 < or {
		kf = or
		goto I
	}
	ht = 0
	dZ = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[116])))
	Ka = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[110])))
	Kb = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[25])))
	Kc = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[117])))
	bB = Fn9084(m, dZ+828208, ht, J9, Ka, Kb, Kc)
	a = m.M
	if bB == ht {
		kf = ht
		goto I
	}
	Kd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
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
	Ke = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[25])))
	Kf = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[116])))
	Kg = m.Env.PyDict_SetItem(m, Ke, Kf, bB)
	a = m.M
	if !(hw <= Kg) {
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
	Kh = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[39])))
	bC = Fn9080(m, Ki)
	a = m.M
	if bC == 0 {
		aq = hs
		ar = 195
		goto i
	}
	Kj = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[118])))
	Kk = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(Kk)+72))
	if oz == 0 {
		goto f2
	}
	Kl = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, bC, oy)
	a = m.M
	hx = Kl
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
	Km = m.Env.PyObject_GetAttr(m, bC, oy)
	a = m.M
	hx = Km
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
	Kn = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[119])))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ko = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(Ko)+72))
	if oD == 0 {
		goto f5
	}
	Kp = m.T0[oD].(func(*base.Module, int32, int32) int32)(m, hy, oC)
	a = m.M
	cI = Kp
f6:
	if cI != 0 {
		goto f7
	}
	fd = hs
	fe = 195
	goto v
f5:
	Kq = m.Env.PyObject_GetAttr(m, hy, oC)
	a = m.M
	cI = Kq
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
	av = Fn9085(m, cJ)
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
	aV = Fn9086(m, av)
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
	Kr = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[110])))
	aD = Fn9087(m, aV, av, oQ, oQ, Kr, oO)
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
	Ks = m.G1
	Kt = m.Env.PyDict_SetItemString(m, aD, Ks+79663, hA)
	a = m.M
	if Kt < oR {
		ke = oR
		goto J
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fL = Ku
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
	Kv = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[121])))
	Kw = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[110])))
	Kx = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[25])))
	Ky = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[122])))
	hB = Fn9084(m, d0+828224, fM, Kv, Kw, Kx, Ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hB
	if hB == fM {
		Ep = fM
		goto aM
	}
	Kz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hB)
	a = m.M
	KA = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	KB = m.G23
	KC = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[123])))
	oV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if KA != KB {
		goto ga
	}
	KD = m.Env.PyDict_SetItem(m, aD, oU, oV)
	a = m.M
	oW = KD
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
	KF = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[120])))
	hE = Fn9088(m, aV, KG, av, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hE
	if hE == hD {
		ke = hD
		goto J
	}
	KH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hE)
	a = m.M
	o0 = 0
	o1 = m.G1
	KI = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[25])))
	KJ = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[120])))
	KK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	KL = m.Env.PyDict_SetItem(m, KI, KJ, KK)
	a = m.M
	if KL < o0 {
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
	KM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[124])))
	KN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[110])))
	KO = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[25])))
	KP = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[125])))
	cK = Fn9084(m, d1+828240, pa, KM, KN, KO, KP)
	a = m.M
	if cK != 0 {
		goto gc
	}
	Em = pa
	En = 0
	goto aN
ga:
	KE = m.Env.PyObject_SetItem(m, aD, oU, oV)
	a = m.M
	oW = KE
	goto gb
gc:
	KQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	pb = 0
	pc = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[25])))
	KS = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[124])))
	KT = m.Env.PyDict_SetItem(m, KR, KS, cK)
	a = m.M
	if !(pb <= KT) {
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
	KU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[126])))
	KV = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[110])))
	KW = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[25])))
	KX = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[127])))
	aK = Fn9084(m, d2+828256, pf, KU, KV, KW, KX)
	a = m.M
	if aK == 0 {
		Ej = pf
		Ek = 0
		goto aO
	}
	KY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	fN = 0
	KZ = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[128])))
	pg = m.Env.PyObject_CallObject(m, K0, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+56)) = pg
	if pg == fN {
		kd = fN
		goto K
	}
	K1 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[120])))
	ph = Fn9080(m, K2)
	a = m.M
	if ph == 0 {
		kd = fN
		goto K
	}
	K3 = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	*(*int32)(unsafe.Add(a, uint32(K3)+8)) = ph
	K4 = m.G2
	*(*int32)(unsafe.Add(a, uint32(aK)+72)) = K4 + 4911
	pi = 0
	pj = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[25])))
	K6 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[126])))
	K7 = m.Env.PyDict_SetItem(m, K5, K6, aK)
	a = m.M
	if K7 < pi {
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
	K8 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[129])))
	K9 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[110])))
	La = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[25])))
	Lb = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[130])))
	aL = Fn9084(m, d3+828272, pm, K8, K9, La, Lb)
	a = m.M
	if aL == 0 {
		Eg = pm
		Eh = 0
		goto aP
	}
	Lc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	fO = 0
	Ld = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[128])))
	pn = m.Env.PyObject_CallObject(m, Le, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+56)) = pn
	if pn == fO {
		kc = fO
		goto L
	}
	Lf = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[120])))
	po = Fn9080(m, Lg)
	a = m.M
	if po == 0 {
		kc = fO
		goto L
	}
	Lh = *(*int32)(unsafe.Add(a, uint32(aL)+56))
	*(*int32)(unsafe.Add(a, uint32(Lh)+8)) = po
	Li = m.G2
	*(*int32)(unsafe.Add(a, uint32(aL)+72)) = Li + 4912
	pp = 0
	pq = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[25])))
	Lk = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[129])))
	Ll = m.Env.PyDict_SetItem(m, Lj, Lk, aL)
	a = m.M
	if Ll < pp {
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
	Lm = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[43])))
	bD = Fn9080(m, Ln)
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
	Lo = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[131])))
	Lp = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(Lp)+72))
	if pv == 0 {
		goto gd
	}
	Lq = m.T0[pv].(func(*base.Module, int32, int32) int32)(m, bD, pu)
	a = m.M
	cL = Lq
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
	Lr = m.Env.PyObject_GetAttr(m, bD, pu)
	a = m.M
	cL = Lr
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
	q = Fn9085(m, S)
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
	r = Fn9086(m, q)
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
	Ls = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[110])))
	hI = Fn9087(m, r, q, pG, pG, Ls, hH)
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
	Lt = m.G1
	Lu = m.Env.PyDict_SetItemString(m, hI, Lt+79663, S)
	a = m.M
	if Lu < pH {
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
	Lv = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[132])))
	Lw = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[110])))
	Lx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[25])))
	Ly = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[133])))
	aX = Fn9084(m, d4+828288, hJ, Lv, Lw, Lx, Ly)
	a = m.M
	if aX == hJ {
		bj = hJ
		bk = pL
		goto n
	}
	Lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	LA = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(aX)+64)) = hK
	pM = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < pM {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = pM + 1
gi:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	LB = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	LC = m.G23
	LD = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[135])))
	if LB != LC {
		goto gj
	}
	LE = m.Env.PyDict_SetItem(m, hL, pN, aX)
	a = m.M
	pO = LE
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
	LF = m.Env.PyObject_SetItem(m, hL, pN, aX)
	a = m.M
	pO = LF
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
	LG = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[136])))
	LH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[110])))
	LI = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[25])))
	LJ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[137])))
	bE = Fn9084(m, d5+828304, hM, LG, LH, LI, LJ)
	a = m.M
	if bE == hM {
		bj = hM
		bk = pS
		goto n
	}
	LK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	LL = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	LM = m.G23
	LN = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[138])))
	if LL != LM {
		goto gm
	}
	LO = m.Env.PyDict_SetItem(m, hN, pT, bE)
	a = m.M
	pU = LO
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
	LP = m.Env.PyObject_SetItem(m, hN, pT, bE)
	a = m.M
	pU = LP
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
	LQ = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[139])))
	LS = m.G5
	LT = m.Env.PyDict_SetItem(m, bF, LR, LS)
	a = m.M
	if LT < pZ {
		D9 = pZ
		goto aT
	}
	hP = 0
	d6 = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[140])))
	LV = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[110])))
	LW = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[25])))
	LX = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[141])))
	aY = Fn9084(m, d6+828320, hP, LU, LV, LW, LX)
	a = m.M
	if aY == hP {
		D9 = hP
		goto aT
	}
	LY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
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
	LZ = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
	L0 = m.G23
	L3 = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[142])))
	if LZ != L0 {
		goto gq
	}
	L4 = m.Env.PyDict_SetItem(m, hQ, p0, aY)
	a = m.M
	p1 = L4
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
	L6 = m.Env.PyObject_SetItem(m, hQ, p0, aY)
	a = m.M
	p1 = L6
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
	Ma = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[143])))
	Mb = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[110])))
	Mc = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[25])))
	Md = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[144])))
	bG = Fn9084(m, d8+828336, hR, Ma, Mb, Mc, Md)
	a = m.M
	if bG == hR {
		bj = hR
		bk = p4
		goto n
	}
	Me = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Mf = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	Mg = m.G23
	Mh = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[145])))
	if Mf != Mg {
		goto gt
	}
	Mi = m.Env.PyDict_SetItem(m, hS, p5, bG)
	a = m.M
	p6 = Mi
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
	Mj = m.Env.PyObject_SetItem(m, hS, p5, bG)
	a = m.M
	p6 = Mj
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
	Mk = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[146])))
	Ml = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[110])))
	Mm = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[25])))
	Mn = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[147])))
	bH = Fn9084(m, d9+828352, hT, Mk, Ml, Mm, Mn)
	a = m.M
	if bH == hT {
		bj = hT
		bk = p9
		goto n
	}
	Mo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Mp = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	Mq = m.G23
	Mr = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[148])))
	if Mp != Mq {
		goto gw
	}
	Ms = m.Env.PyDict_SetItem(m, hU, qa, bH)
	a = m.M
	qb = Ms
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
	Mt = m.Env.PyObject_SetItem(m, hU, qa, bH)
	a = m.M
	qb = Mt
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
	Mu = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[149])))
	Mv = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[110])))
	Mw = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[25])))
	Mx = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[150])))
	aZ = Fn9084(m, ea+828368, hV, Mu, Mv, Mw, Mx)
	a = m.M
	if aZ == hV {
		bj = hV
		bk = qe
		goto n
	}
	My = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	Mz = m.Env.PyList_Append(m, s, aZ)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	MA = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	MB = m.G23
	MC = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[151])))
	if MA != MB {
		goto gz
	}
	MD = m.Env.PyDict_SetItem(m, hW, qf, aZ)
	a = m.M
	qg = MD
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
	ME = m.Env.PyObject_SetItem(m, hW, qf, aZ)
	a = m.M
	qg = ME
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
	MF = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[152])))
	MG = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[110])))
	MH = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[25])))
	MI = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[153])))
	a0 = Fn9084(m, eb+828384, hX, MF, MG, MH, MI)
	a = m.M
	if a0 == hX {
		bj = hX
		bk = qj
		goto n
	}
	MJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	MK = m.Env.PyList_Append(m, s, a0)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ML = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	MM = m.G23
	MN = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[154])))
	if ML != MM {
		goto gC
	}
	MO = m.Env.PyDict_SetItem(m, hY, qk, a0)
	a = m.M
	ql = MO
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
	MP = m.Env.PyObject_SetItem(m, hY, qk, a0)
	a = m.M
	ql = MP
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
	MQ = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[155])))
	MR = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[110])))
	MS = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[25])))
	MT = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[156])))
	bI = Fn9084(m, ec+828400, hZ, MQ, MR, MS, MT)
	a = m.M
	if bI == hZ {
		bj = hZ
		bk = qo
		goto n
	}
	MU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	MV = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	MW = m.G23
	MX = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[157])))
	if MV != MW {
		goto gF
	}
	MY = m.Env.PyDict_SetItem(m, h0, qp, bI)
	a = m.M
	qq = MY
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
	MZ = m.Env.PyObject_SetItem(m, h0, qp, bI)
	a = m.M
	qq = MZ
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
	M0 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[158])))
	M1 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[110])))
	M2 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[25])))
	M3 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[159])))
	bJ = Fn9084(m, ed+828416, h1, M0, M1, M2, M3)
	a = m.M
	if bJ == h1 {
		bj = h1
		bk = qt
		goto n
	}
	M4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	M5 = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	M6 = m.G23
	M7 = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(M7)+uint32(_consts[160])))
	if M5 != M6 {
		goto gI
	}
	M8 = m.Env.PyDict_SetItem(m, h2, qu, bJ)
	a = m.M
	qv = M8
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
	M9 = m.Env.PyObject_SetItem(m, h2, qu, bJ)
	a = m.M
	qv = M9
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
	Na = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[161])))
	Nb = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[110])))
	Nc = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[25])))
	Nd = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[162])))
	a1 = Fn9084(m, ee+828432, h3, Na, Nb, Nc, Nd)
	a = m.M
	if a1 == h3 {
		bj = h3
		bk = qy
		goto n
	}
	Ne = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	Nf = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(a1)+64)) = h4
	qz = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < qz {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = qz + 1
gL:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ng = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	Nh = m.G23
	Ni = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[164])))
	if Ng != Nh {
		goto gM
	}
	Nj = m.Env.PyDict_SetItem(m, h5, qA, a1)
	a = m.M
	qB = Nj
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
	Nk = m.Env.PyObject_SetItem(m, h5, qA, a1)
	a = m.M
	qB = Nk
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
	Nl = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[165])))
	Nm = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[110])))
	Nn = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[25])))
	No = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[166])))
	bK = Fn9084(m, ef+828448, qF, Nl, Nm, Nn, No)
	a = m.M
	if bK == qF {
		J = qE
		goto g
	}
	Np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Nq = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	Nr = m.G23
	Ns = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[167])))
	if Nq != Nr {
		goto gP
	}
	Nt = m.Env.PyDict_SetItem(m, h6, qG, bK)
	a = m.M
	qH = Nt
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
	Nu = m.Env.PyObject_SetItem(m, h6, qG, bK)
	a = m.M
	qH = Nu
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
	Nv = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[168])))
	Nw = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[110])))
	Nx = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[25])))
	Ny = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[169])))
	bL = Fn9084(m, eg+828464, qL, Nv, Nw, Nx, Ny)
	a = m.M
	if bL == qL {
		J = qK
		goto g
	}
	Nz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NA = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	NB = m.G23
	NC = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(NC)+uint32(_consts[170])))
	if NA != NB {
		goto gS
	}
	ND = m.Env.PyDict_SetItem(m, h7, qM, bL)
	a = m.M
	qN = ND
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
	NE = m.Env.PyObject_SetItem(m, h7, qM, bL)
	a = m.M
	qN = NE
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
	NF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[171])))
	NG = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[110])))
	NH = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[25])))
	NI = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[172])))
	bM = Fn9084(m, eh+828480, qR, NF, NG, NH, NI)
	a = m.M
	if bM == qR {
		J = qQ
		goto g
	}
	NJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NK = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	NL = m.G23
	NM = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[173])))
	if NK != NL {
		goto gV
	}
	NN = m.Env.PyDict_SetItem(m, h8, qS, bM)
	a = m.M
	qT = NN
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
	NO = m.Env.PyObject_SetItem(m, h8, qS, bM)
	a = m.M
	qT = NO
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
	NP = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[174])))
	NQ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[110])))
	NR = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[25])))
	NS = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[175])))
	bN = Fn9084(m, ei+828496, qX, NP, NQ, NR, NS)
	a = m.M
	if bN == qX {
		J = qW
		goto g
	}
	NT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NU = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	NV = m.G23
	NW = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(NW)+uint32(_consts[176])))
	if NU != NV {
		goto gY
	}
	NX = m.Env.PyDict_SetItem(m, h9, qY, bN)
	a = m.M
	qZ = NX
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
	NY = m.Env.PyObject_SetItem(m, h9, qY, bN)
	a = m.M
	qZ = NY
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
	NZ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[177])))
	N0 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[110])))
	N1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[25])))
	N2 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[178])))
	a2 = Fn9084(m, ej+828512, q3, NZ, N0, N1, N2)
	a = m.M
	if a2 == q3 {
		J = q2
		goto g
	}
	N3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	N4 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(a2)+64)) = ia
	q4 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < q4 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = q4 + 1
g1:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N5 = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	N6 = m.G23
	N7 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[179])))
	if N5 != N6 {
		goto g2
	}
	N8 = m.Env.PyDict_SetItem(m, ib, q5, a2)
	a = m.M
	q6 = N8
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
	N9 = m.Env.PyObject_SetItem(m, ib, q5, a2)
	a = m.M
	q6 = N9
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
	Oa = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[180])))
	Ob = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[110])))
	Oc = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[25])))
	Od = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[181])))
	bO = Fn9084(m, ek+828528, ra, Oa, Ob, Oc, Od)
	a = m.M
	if bO == ra {
		J = q9
		goto g
	}
	Oe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Of = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	Og = m.G23
	Oh = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[182])))
	if Of != Og {
		goto g5
	}
	Oi = m.Env.PyDict_SetItem(m, ic, rb, bO)
	a = m.M
	rc = Oi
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
	Oj = m.Env.PyObject_SetItem(m, ic, rb, bO)
	a = m.M
	rc = Oj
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
	Ok = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[183])))
	Ol = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[110])))
	Om = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[25])))
	On = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[184])))
	bP = Fn9084(m, el+828544, rg, Ok, Ol, Om, On)
	a = m.M
	if bP == rg {
		J = rf
		goto g
	}
	Oo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Op = *(*int32)(unsafe.Add(a, uint32(id)+4))
	Oq = m.G23
	Or = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(Or)+uint32(_consts[185])))
	if Op != Oq {
		goto g8
	}
	Os = m.Env.PyDict_SetItem(m, id, rh, bP)
	a = m.M
	ri = Os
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
	Ot = m.Env.PyObject_SetItem(m, id, rh, bP)
	a = m.M
	ri = Ot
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
	Ou = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[186])))
	Ov = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[110])))
	Ow = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[25])))
	Ox = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[187])))
	bQ = Fn9084(m, em+828560, rm, Ou, Ov, Ow, Ox)
	a = m.M
	if bQ == rm {
		J = rl
		goto g
	}
	Oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Oz = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	OA = m.G23
	OB = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[188])))
	if Oz != OA {
		goto hb
	}
	OC = m.Env.PyDict_SetItem(m, ie, rn, bQ)
	a = m.M
	ro = OC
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
	OD = m.Env.PyObject_SetItem(m, ie, rn, bQ)
	a = m.M
	ro = OD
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
	OE = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[189])))
	OF = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[110])))
	OG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[25])))
	OH = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[190])))
	a3 = Fn9084(m, en+828576, rs, OE, OF, OG, OH)
	a = m.M
	if a3 == rs {
		J = rr
		goto g
	}
	OI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	OJ = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(a3)+64)) = ig
	rt = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < rt {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = rt + 1
he:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+84))
	OK = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	OL = m.G23
	OM = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[192])))
	if OK != OL {
		goto hf
	}
	ON = m.Env.PyDict_SetItem(m, ih, ru, a3)
	a = m.M
	rv = ON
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
	OO = m.Env.PyObject_SetItem(m, ih, ru, a3)
	a = m.M
	rv = OO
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
	OP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[193])))
	OQ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[110])))
	OR = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[25])))
	OS = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[194])))
	a4 = Fn9084(m, eo+828592, rz, OP, OQ, OR, OS)
	a = m.M
	if a4 == rz {
		J = ry
		goto g
	}
	OT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	OU = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = ii
	rA = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < rA {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = rA + 1
hi:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+84))
	OV = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	OW = m.G23
	OX = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[195])))
	if OV != OW {
		goto hj
	}
	OY = m.Env.PyDict_SetItem(m, ij, rB, a4)
	a = m.M
	rC = OY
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
	OZ = m.Env.PyObject_SetItem(m, ij, rB, a4)
	a = m.M
	rC = OZ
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
	O0 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[196])))
	O1 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[110])))
	O2 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[25])))
	O3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[197])))
	aM = Fn9084(m, ep+828608, rG, O0, O1, O2, O3)
	a = m.M
	if aM == rG {
		J = rF
		goto g
	}
	O4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	O5 = m.Env.PyList_Append(m, s, aM)
	a = m.M
	O6 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(aM)+64)) = ik
	rH = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < rH {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(ik))) = rH + 1
hm:
	il = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O7 = *(*int32)(unsafe.Add(a, uint32(il)+4))
	O8 = m.G23
	O9 = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[198])))
	if O7 != O8 {
		goto hn
	}
	Pa = m.Env.PyDict_SetItem(m, il, rI, aM)
	a = m.M
	rJ = Pa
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
	Pb = m.Env.PyObject_SetItem(m, il, rI, aM)
	a = m.M
	rJ = Pb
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
	Pc = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[199])))
	Pd = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[110])))
	Pe = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[25])))
	Pf = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[200])))
	bR = Fn9084(m, eq+828624, rN, Pc, Pd, Pe, Pf)
	a = m.M
	if bR == rN {
		J = rM
		goto g
	}
	Pg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ph = *(*int32)(unsafe.Add(a, uint32(im)+4))
	Pi = m.G23
	Pj = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[201])))
	if Ph != Pi {
		goto hq
	}
	Pk = m.Env.PyDict_SetItem(m, im, rO, bR)
	a = m.M
	rP = Pk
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
	Pl = m.Env.PyObject_SetItem(m, im, rO, bR)
	a = m.M
	rP = Pl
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
	Pm = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[202])))
	Pn = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[110])))
	Po = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[25])))
	Pp = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[203])))
	bS = Fn9084(m, er+828640, rT, Pm, Pn, Po, Pp)
	a = m.M
	if bS == rT {
		J = rS
		goto g
	}
	Pq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Pr = *(*int32)(unsafe.Add(a, uint32(in)+4))
	Ps = m.G23
	Pt = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[204])))
	if Pr != Ps {
		goto ht
	}
	Pu = m.Env.PyDict_SetItem(m, in, rU, bS)
	a = m.M
	rV = Pu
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
	Pv = m.Env.PyObject_SetItem(m, in, rU, bS)
	a = m.M
	rV = Pv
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
	Pw = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[205])))
	Px = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[110])))
	Py = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[25])))
	Pz = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[206])))
	bT = Fn9084(m, es+828656, rZ, Pw, Px, Py, Pz)
	a = m.M
	if bT == rZ {
		J = rY
		goto g
	}
	PA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(b)+84))
	PB = *(*int32)(unsafe.Add(a, uint32(io)+4))
	PC = m.G23
	PD = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[207])))
	if PB != PC {
		goto hw
	}
	PE = m.Env.PyDict_SetItem(m, io, r0, bT)
	a = m.M
	r1 = PE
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
	PF = m.Env.PyObject_SetItem(m, io, r0, bT)
	a = m.M
	r1 = PF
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
	PG = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[208])))
	PH = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[110])))
	PI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[25])))
	PJ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[209])))
	a5 = Fn9084(m, et+828672, r5, PG, PH, PI, PJ)
	a = m.M
	if a5 == r5 {
		J = r4
		goto g
	}
	PK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	PL = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(PL)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(a5)+64)) = ip
	r6 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < r6 {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = r6 + 1
hz:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	PM = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	PN = m.G23
	PO = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[210])))
	if PM != PN {
		goto hA
	}
	PP = m.Env.PyDict_SetItem(m, iq, r7, a5)
	a = m.M
	r8 = PP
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
	PQ = m.Env.PyObject_SetItem(m, iq, r7, a5)
	a = m.M
	r8 = PQ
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
	PR = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[211])))
	PS = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[110])))
	PT = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[25])))
	PU = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[212])))
	bU = Fn9084(m, eu+828688, sc, PR, PS, PT, PU)
	a = m.M
	if bU == sc {
		J = sb
		goto g
	}
	PV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(b)+84))
	PW = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	PX = m.G23
	PY = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[213])))
	if PW != PX {
		goto hD
	}
	PZ = m.Env.PyDict_SetItem(m, ir, sd, bU)
	a = m.M
	se = PZ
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
	P0 = m.Env.PyObject_SetItem(m, ir, sd, bU)
	a = m.M
	se = P0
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
	P1 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[214])))
	P2 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[110])))
	P3 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[25])))
	P4 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[215])))
	bV = Fn9084(m, ev+828704, si, P1, P2, P3, P4)
	a = m.M
	if bV == si {
		J = sh
		goto g
	}
	P5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(b)+84))
	P6 = *(*int32)(unsafe.Add(a, uint32(is)+4))
	P7 = m.G23
	P8 = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[216])))
	if P6 != P7 {
		goto hG
	}
	P9 = m.Env.PyDict_SetItem(m, is, sj, bV)
	a = m.M
	sk = P9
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
	Qa = m.Env.PyObject_SetItem(m, is, sj, bV)
	a = m.M
	sk = Qa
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
	Qb = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[217])))
	Qc = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[110])))
	Qd = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[25])))
	Qe = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[218])))
	bW = Fn9084(m, ew+828720, so, Qb, Qc, Qd, Qe)
	a = m.M
	if bW == so {
		J = sn
		goto g
	}
	Qf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Qg = *(*int32)(unsafe.Add(a, uint32(it)+4))
	Qh = m.G23
	Qi = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(Qi)+uint32(_consts[219])))
	if Qg != Qh {
		goto hJ
	}
	Qj = m.Env.PyDict_SetItem(m, it, sp, bW)
	a = m.M
	sq = Qj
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
	Qk = m.Env.PyObject_SetItem(m, it, sp, bW)
	a = m.M
	sq = Qk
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
	Ql = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[220])))
	Qm = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[110])))
	Qn = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[25])))
	Qo = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[221])))
	bX = Fn9084(m, ex+828736, su, Ql, Qm, Qn, Qo)
	a = m.M
	if bX == su {
		J = st
		goto g
	}
	Qp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Qq = *(*int32)(unsafe.Add(a, uint32(iu)+4))
	Qr = m.G23
	Qs = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[222])))
	if Qq != Qr {
		goto hM
	}
	Qt = m.Env.PyDict_SetItem(m, iu, sv, bX)
	a = m.M
	sw = Qt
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
	Qu = m.Env.PyObject_SetItem(m, iu, sv, bX)
	a = m.M
	sw = Qu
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
	Qv = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[223])))
	Qw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[110])))
	Qx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[25])))
	Qy = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[224])))
	bY = Fn9084(m, ey+828752, sA, Qv, Qw, Qx, Qy)
	a = m.M
	if bY == sA {
		J = sz
		goto g
	}
	Qz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	QA = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	QB = m.G23
	QC = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(QC)+uint32(_consts[225])))
	if QA != QB {
		goto hP
	}
	QD = m.Env.PyDict_SetItem(m, iv, sB, bY)
	a = m.M
	sC = QD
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
	QE = m.Env.PyObject_SetItem(m, iv, sB, bY)
	a = m.M
	sC = QE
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
	QF = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[51])))
	QH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bZ = Fn9088(m, r, QG, q, QH)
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
	QI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	Fn9091(m, s, bZ)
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
	QJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[25])))
	QK = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[51])))
	QL = m.Env.PyDict_SetItem(m, QJ, QK, bZ)
	a = m.M
	if !(0 <= QL) {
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
	QM = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[226])))
	QN = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[110])))
	QO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[25])))
	QP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[227])))
	cM = Fn9084(m, ez+828768, sS, QM, QN, QO, QP)
	a = m.M
	if cM == 0 {
		D6 = sS
		D7 = 0
		goto aU
	}
	QQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cM)
	a = m.M
	sT = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[25])))
	QS = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[226])))
	QT = m.Env.PyDict_SetItem(m, QR, QS, cM)
	a = m.M
	if !(0 <= QT) {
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
	QU = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[28])))
	sX = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[52])))
	QV = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[110])))
	c = Fn9087(m, sW, QU, sX, sX, QV, sW)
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
	VZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	wd = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[25])))
	V1 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[52])))
	V2 = m.Env.PyDict_SetItem(m, V0, V1, cR)
	a = m.M
	if 0 <= V2 {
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
	QW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QX = m.G23
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[228])))
	s0 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[229])))
	if QW != QX {
		goto hW
	}
	QY = m.Env.PyDict_SetItem(m, c, s0, sZ)
	a = m.M
	s1 = QY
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
	QZ = m.Env.PyObject_SetItem(m, c, s0, sZ)
	a = m.M
	s1 = QZ
	goto hX
hY:
	Q0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q1 = m.G23
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[230])))
	s5 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[231])))
	if Q0 != Q1 {
		goto hZ
	}
	Q2 = m.Env.PyDict_SetItem(m, c, s5, s4)
	a = m.M
	s6 = Q2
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
	Q3 = m.Env.PyObject_SetItem(m, c, s5, s4)
	a = m.M
	s6 = Q3
	goto h0
h1:
	Q4 = m.G1
	Q5 = *(*int32)(unsafe.Add(a, uint32(Q4)+uint32(_consts[51])))
	cN = Fn9080(m, Q5)
	a = m.M
	if cN == 0 {
		y = aW
		z = 874
		A = iz
		goto d
	}
	Q6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q7 = m.G23
	Q8 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(Q8)+uint32(_consts[232])))
	if Q6 != Q7 {
		goto h2
	}
	Q9 = m.Env.PyDict_SetItem(m, c, s7, cN)
	a = m.M
	s8 = Q9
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
	Ra = m.Env.PyObject_SetItem(m, c, s7, cN)
	a = m.M
	s8 = Ra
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
	Rb = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[70])))
	cO = Fn9080(m, Rc)
	a = m.M
	if cO == 0 {
		y = aW
		z = 875
		A = 0
		goto d
	}
	Rd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Re = m.G23
	Rf = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[233])))
	if Rd != Re {
		goto h5
	}
	Rg = m.Env.PyDict_SetItem(m, c, tc, cO)
	a = m.M
	td = Rg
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
	Rh = m.Env.PyObject_SetItem(m, c, tc, cO)
	a = m.M
	td = Rh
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
	Ri = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Rj = m.G23
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[234])))
	tj = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[235])))
	if Ri != Rj {
		goto h8
	}
	Rk = m.Env.PyDict_SetItem(m, c, tj, ti)
	a = m.M
	tk = Rk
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
	Rl = m.Env.PyObject_SetItem(m, c, tj, ti)
	a = m.M
	tk = Rl
	goto h9
ia:
	Rm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Rn = m.G23
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[236])))
	to = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[237])))
	if Rm != Rn {
		goto ib
	}
	Ro = m.Env.PyDict_SetItem(m, c, to, tn)
	a = m.M
	tp = Ro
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
	Rp = m.Env.PyObject_SetItem(m, c, to, tn)
	a = m.M
	tp = Rp
	goto ic
id:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	iA = 1
	eA = m.G1
	Rq = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[238])))
	Rr = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[110])))
	Rs = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[25])))
	Rt = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[239])))
	dx = Fn9084(m, eA+828784, iA, Rq, Rr, Rs, Rt)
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
	Ru = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dx
	Rv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Rv
	Rw = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[240])))
	tr = 0
	cP = Fn9083(m, Rx, b+100, -2147483647, tr)
	a = m.M
	Ry = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9066(m, Ry)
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
	Rz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RA = m.G23
	RB = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[241])))
	if Rz != RA {
		goto ie
	}
	RC = m.Env.PyDict_SetItem(m, c, tu, cP)
	a = m.M
	tv = RC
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
	RD = m.Env.PyObject_SetItem(m, c, tu, cP)
	a = m.M
	tv = RD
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
	RE = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[242])))
	RF = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[110])))
	RG = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[25])))
	RH = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[243])))
	iE = Fn9084(m, eB+828800, iD, RE, RF, RG, RH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iE
	tz = 885
	if iE == 0 {
		j9 = iD
		ka = c
		kb = tz
		goto aK
	}
	RI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iE)
	a = m.M
	tA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = tA
	RJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = RJ
	RK = m.G1
	RL = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[240])))
	cQ = Fn9083(m, RL, b+100, -2147483647, tA)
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
	RM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RN = m.G23
	RO = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[244])))
	if RM != RN {
		goto ii
	}
	RP = m.Env.PyDict_SetItem(m, c, tE, cQ)
	a = m.M
	tF = RP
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
	RQ = m.Env.PyObject_SetItem(m, c, tE, cQ)
	a = m.M
	tF = RQ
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
	RR = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[245])))
	RS = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[110])))
	RT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[25])))
	RU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[246])))
	ab = Fn9084(m, eC+828816, tJ, RR, RS, RT, RU)
	a = m.M
	if ab == 0 {
		y = t
		z = 917
		A = tJ
		goto d
	}
	RV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	RW = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[128])))
	tK = 0
	tL = m.Env.PyObject_CallObject(m, RX, tK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = tL
	fP = 917
	if tL == tK {
		bn = c
		bo = fP
		bp = ab
		goto m
	}
	RY = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[45])))
	eD = Fn9080(m, RZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eD
	if eD == 0 {
		bn = c
		bo = fP
		bp = ab
		goto m
	}
	R0 = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[247])))
	R1 = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(R1)+72))
	if tN == 0 {
		goto il
	}
	R2 = m.T0[tN].(func(*base.Module, int32, int32) int32)(m, eD, tM)
	a = m.M
	iG = R2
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
	R4 = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	*(*int32)(unsafe.Add(a, uint32(R4)+8)) = iG
	R5 = m.G2
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = R5 + 4913
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	R6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R7 = m.G23
	R8 = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[135])))
	if R6 != R7 {
		goto in
	}
	R9 = m.Env.PyDict_SetItem(m, c, tQ, ab)
	a = m.M
	tR = R9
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
	Sb = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[248])))
	Sc = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[110])))
	Sd = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[25])))
	Se = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[249])))
	a6 = Fn9084(m, eE+828832, tU, Sb, Sc, Sd, Se)
	a = m.M
	if a6 != 0 {
		goto ip
	}
	y = t
	z = 941
	A = tU
	goto d
il:
	R3 = m.Env.PyObject_GetAttr(m, eD, tM)
	a = m.M
	iG = R3
	goto im
in:
	Sa = m.Env.PyObject_SetItem(m, c, tQ, ab)
	a = m.M
	tR = Sa
	goto io
ip:
	Sf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	Sg = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(a6)+64)) = iI
	tV = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < tV {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(iI))) = tV + 1
iq:
	Sh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Si = m.G23
	Sj = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(Sj)+uint32(_consts[251])))
	if Sh != Si {
		goto ir
	}
	Sk = m.Env.PyDict_SetItem(m, c, tW, a6)
	a = m.M
	tX = Sk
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
	Sl = m.Env.PyObject_SetItem(m, c, tW, a6)
	a = m.M
	tX = Sl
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
	Sm = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[252])))
	Sn = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[110])))
	So = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[25])))
	Sp = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[253])))
	b0 = Fn9084(m, eF+828848, t1, Sm, Sn, So, Sp)
	a = m.M
	if b0 == 0 {
		y = t
		z = 977
		A = t1
		goto d
	}
	Sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	Sr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ss = m.G23
	St = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(St)+uint32(_consts[254])))
	if Sr != Ss {
		goto iu
	}
	Su = m.Env.PyDict_SetItem(m, c, t2, b0)
	a = m.M
	t3 = Su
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
	Sv = m.Env.PyObject_SetItem(m, c, t2, b0)
	a = m.M
	t3 = Sv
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
	Sw = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[255])))
	Sx = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[110])))
	Sy = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[25])))
	Sz = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[256])))
	b1 = Fn9084(m, eG+828864, t7, Sw, Sx, Sy, Sz)
	a = m.M
	if b1 == 0 {
		y = t
		z = 997
		A = t7
		goto d
	}
	SA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	SB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SC = m.G23
	SD = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[257])))
	if SB != SC {
		goto ix
	}
	SE = m.Env.PyDict_SetItem(m, c, t8, b1)
	a = m.M
	t9 = SE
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
	SF = m.Env.PyObject_SetItem(m, c, t8, b1)
	a = m.M
	t9 = SF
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
	SG = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[258])))
	SH = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[110])))
	SI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[25])))
	SJ = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[259])))
	b2 = Fn9084(m, eH+828880, ud, SG, SH, SI, SJ)
	a = m.M
	if b2 == 0 {
		y = t
		z = 1000
		A = ud
		goto d
	}
	SK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	SL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SM = m.G23
	SN = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(SN)+uint32(_consts[260])))
	if SL != SM {
		goto iA
	}
	SO = m.Env.PyDict_SetItem(m, c, ue, b2)
	a = m.M
	uf = SO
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
	SP = m.Env.PyObject_SetItem(m, c, ue, b2)
	a = m.M
	uf = SP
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
	SQ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[261])))
	SR = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[110])))
	SS = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[25])))
	ST = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[262])))
	b3 = Fn9084(m, eI+828896, uj, SQ, SR, SS, ST)
	a = m.M
	if b3 == 0 {
		y = t
		z = 1005
		A = uj
		goto d
	}
	SU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	SV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SW = m.G23
	SX = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[263])))
	if SV != SW {
		goto iD
	}
	SY = m.Env.PyDict_SetItem(m, c, uk, b3)
	a = m.M
	ul = SY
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
	SZ = m.Env.PyObject_SetItem(m, c, uk, b3)
	a = m.M
	ul = SZ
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
	S0 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[264])))
	S1 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[110])))
	S2 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[25])))
	S3 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[265])))
	b4 = Fn9084(m, eJ+828912, up, S0, S1, S2, S3)
	a = m.M
	if b4 == 0 {
		y = t
		z = 1046
		A = up
		goto d
	}
	S4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	S5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S6 = m.G23
	S7 = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(S7)+uint32(_consts[266])))
	if S5 != S6 {
		goto iG
	}
	S8 = m.Env.PyDict_SetItem(m, c, uq, b4)
	a = m.M
	ur = S8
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
	S9 = m.Env.PyObject_SetItem(m, c, uq, b4)
	a = m.M
	ur = S9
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
	Ta = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[267])))
	Tb = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[110])))
	Tc = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[25])))
	Td = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[268])))
	b5 = Fn9084(m, eK+828928, uv, Ta, Tb, Tc, Td)
	a = m.M
	if b5 == 0 {
		y = t
		z = 1060
		A = uv
		goto d
	}
	Te = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	Tf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Tg = m.G23
	Th = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[269])))
	if Tf != Tg {
		goto iJ
	}
	Ti = m.Env.PyDict_SetItem(m, c, uw, b5)
	a = m.M
	ux = Ti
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
	Tj = m.Env.PyObject_SetItem(m, c, uw, b5)
	a = m.M
	ux = Tj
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
	Tk = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[270])))
	Tl = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[110])))
	Tm = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[25])))
	Tn = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[271])))
	b6 = Fn9084(m, eL+828944, uB, Tk, Tl, Tm, Tn)
	a = m.M
	if b6 == 0 {
		y = t
		z = 1075
		A = uB
		goto d
	}
	To = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	Tp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Tq = m.G23
	Tr = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[151])))
	if Tp != Tq {
		goto iM
	}
	Ts = m.Env.PyDict_SetItem(m, c, uC, b6)
	a = m.M
	uD = Ts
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
	Tt = m.Env.PyObject_SetItem(m, c, uC, b6)
	a = m.M
	uD = Tt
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
	Tu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[272])))
	Tv = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[110])))
	Tw = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[25])))
	Tx = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[273])))
	b7 = Fn9084(m, eM+828960, uH, Tu, Tv, Tw, Tx)
	a = m.M
	if b7 == 0 {
		y = t
		z = 1089
		A = uH
		goto d
	}
	Ty = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	Tz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TA = m.G23
	TB = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[274])))
	if Tz != TA {
		goto iP
	}
	TC = m.Env.PyDict_SetItem(m, c, uI, b7)
	a = m.M
	uJ = TC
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
	TD = m.Env.PyObject_SetItem(m, c, uI, b7)
	a = m.M
	uJ = TD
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
	TE = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[275])))
	TF = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[110])))
	TG = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[25])))
	TH = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[276])))
	b8 = Fn9084(m, eN+828976, uN, TE, TF, TG, TH)
	a = m.M
	if b8 == 0 {
		y = t
		z = 1126
		A = uN
		goto d
	}
	TI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	TJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TK = m.G23
	TL = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[277])))
	if TJ != TK {
		goto iS
	}
	TM = m.Env.PyDict_SetItem(m, c, uO, b8)
	a = m.M
	uP = TM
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
	TN = m.Env.PyObject_SetItem(m, c, uO, b8)
	a = m.M
	uP = TN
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
	TO = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[278])))
	TP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[110])))
	TQ = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[25])))
	TR = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[279])))
	b9 = Fn9084(m, eO+828992, uT, TO, TP, TQ, TR)
	a = m.M
	if b9 == 0 {
		y = t
		z = 1133
		A = uT
		goto d
	}
	TS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	TT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TU = m.G23
	TV = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[280])))
	if TT != TU {
		goto iV
	}
	TW = m.Env.PyDict_SetItem(m, c, uU, b9)
	a = m.M
	uV = TW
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
	TX = m.Env.PyObject_SetItem(m, c, uU, b9)
	a = m.M
	uV = TX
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
	TY = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[281])))
	TZ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[110])))
	T1 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[25])))
	T2 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[282])))
	a7 = Fn9084(m, eP+829008, uZ, TY, TZ, T1, T2)
	a = m.M
	if a7 == 0 {
		y = t
		z = 1144
		A = uZ
		goto d
	}
	T3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	T4 = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(a7)+64)) = iJ
	u0 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < u0 {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(iJ))) = u0 + 1
iY:
	T5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T6 = m.G23
	T7 = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[284])))
	if T5 != T6 {
		goto iZ
	}
	T8 = m.Env.PyDict_SetItem(m, c, u1, a7)
	a = m.M
	u2 = T8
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
	T9 = m.Env.PyObject_SetItem(m, c, u1, a7)
	a = m.M
	u2 = T9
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
	Ua = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[285])))
	Ub = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[110])))
	Uc = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[25])))
	Ud = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[286])))
	a8 = Fn9084(m, eQ+829024, u6, Ua, Ub, Uc, Ud)
	a = m.M
	if a8 == 0 {
		y = t
		z = 1198
		A = u6
		goto d
	}
	Ue = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	Uf = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(a8)+64)) = iK
	u7 = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < u7 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = u7 + 1
i2:
	Ug = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Uh = m.G23
	Ui = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(Ui)+uint32(_consts[288])))
	if Ug != Uh {
		goto i3
	}
	Uj = m.Env.PyDict_SetItem(m, c, u8, a8)
	a = m.M
	u9 = Uj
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
	Uk = m.Env.PyObject_SetItem(m, c, u8, a8)
	a = m.M
	u9 = Uk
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
	Ul = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[289])))
	Um = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[110])))
	Un = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[25])))
	Uo = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[290])))
	ca = Fn9084(m, eR+829040, vd, Ul, Um, Un, Uo)
	a = m.M
	if ca == 0 {
		y = t
		z = 1325
		A = vd
		goto d
	}
	Up = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	Uq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ur = m.G23
	Us = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[291])))
	if Uq != Ur {
		goto i6
	}
	Ut = m.Env.PyDict_SetItem(m, c, ve, ca)
	a = m.M
	vf = Ut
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
	Uu = m.Env.PyObject_SetItem(m, c, ve, ca)
	a = m.M
	vf = Uu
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
	Uv = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[292])))
	Uw = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[110])))
	Ux = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[25])))
	Uy = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[293])))
	cb = Fn9084(m, eS+829056, vj, Uv, Uw, Ux, Uy)
	a = m.M
	if cb == 0 {
		y = t
		z = 1329
		A = vj
		goto d
	}
	Uz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	UA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	UB = m.G23
	UC = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[294])))
	if UA != UB {
		goto i9
	}
	UD = m.Env.PyDict_SetItem(m, c, vk, cb)
	a = m.M
	vl = UD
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
	UE = m.Env.PyObject_SetItem(m, c, vk, cb)
	a = m.M
	vl = UE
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
	UF = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[295])))
	UG = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[110])))
	UH = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[25])))
	UI = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[296])))
	cc = Fn9084(m, eT+829072, vp, UF, UG, UH, UI)
	a = m.M
	if cc == 0 {
		y = t
		z = 1338
		A = vp
		goto d
	}
	UJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	UK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	UL = m.G23
	UM = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[297])))
	if UK != UL {
		goto jc
	}
	UN = m.Env.PyDict_SetItem(m, c, vq, cc)
	a = m.M
	vr = UN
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
	UO = m.Env.PyObject_SetItem(m, c, vq, cc)
	a = m.M
	vr = UO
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
	UP = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[298])))
	UQ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[110])))
	UR = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[25])))
	US = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[299])))
	cd = Fn9084(m, eU+829088, vv, UP, UQ, UR, US)
	a = m.M
	if cd == 0 {
		y = t
		z = 1346
		A = vv
		goto d
	}
	UT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	UU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	UV = m.G23
	UW = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[300])))
	if UU != UV {
		goto jf
	}
	UX = m.Env.PyDict_SetItem(m, c, vw, cd)
	a = m.M
	vx = UX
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
	UY = m.Env.PyObject_SetItem(m, c, vw, cd)
	a = m.M
	vx = UY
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
	UZ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[301])))
	U0 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[110])))
	U1 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[25])))
	U2 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[302])))
	ce = Fn9084(m, eV+829104, vB, UZ, U0, U1, U2)
	a = m.M
	if ce == 0 {
		y = t
		z = 1354
		A = vB
		goto d
	}
	U3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	U4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U5 = m.G23
	U6 = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[303])))
	if U4 != U5 {
		goto ji
	}
	U7 = m.Env.PyDict_SetItem(m, c, vC, ce)
	a = m.M
	vD = U7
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
	U8 = m.Env.PyObject_SetItem(m, c, vC, ce)
	a = m.M
	vD = U8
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
	U9 = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[304])))
	Vb = m.G34
	Vc = m.Env.PyDict_SetItem(m, a9, Va, Vb)
	a = m.M
	if Vc < 0 {
		bn = c
		bo = vH
		bp = a9
		goto m
	}
	eW = m.G1
	vI = 0
	Vd = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[305])))
	Ve = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[110])))
	Vf = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[25])))
	Vg = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[306])))
	aN = Fn9084(m, eW+829120, vI, Vd, Ve, Vf, Vg)
	a = m.M
	if aN == vI {
		fa = c
		fb = vH
		fc = a9
		goto w
	}
	Vh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	Vi = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(Vi)+uint32(_consts[163])))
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
	Vj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vk = m.G23
	Vl = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[307])))
	if Vj != Vk {
		goto jm
	}
	Vm = m.Env.PyDict_SetItem(m, c, vK, aN)
	a = m.M
	vL = Vm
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
	Vn = m.Env.PyObject_SetItem(m, c, vK, aN)
	a = m.M
	vL = Vn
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
	Vo = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[308])))
	Vp = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[110])))
	Vq = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[25])))
	Vr = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[309])))
	aw = Fn9084(m, eY+829136, 0, Vo, Vp, Vq, Vr)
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
	Vs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	Vt = m.G1
	Vu = *(*int32)(unsafe.Add(a, uint32(Vt)+uint32(_consts[128])))
	vP = 0
	vQ = m.Env.PyObject_CallObject(m, Vu, vP)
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
	Vv = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	*(*int32)(unsafe.Add(a, uint32(Vv)+8)) = vR
	Vw = m.G2
	*(*int32)(unsafe.Add(a, uint32(aw)+72)) = Vw + 4914
	Vx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vy = m.G23
	Vz = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(Vz)+uint32(_consts[310])))
	if Vx != Vy {
		goto jp
	}
	VA = m.Env.PyDict_SetItem(m, c, vS, aw)
	a = m.M
	vT = VA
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
	VB = m.Env.PyObject_SetItem(m, c, vS, aw)
	a = m.M
	vT = VB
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
	VC = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[311])))
	VD = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[110])))
	VE = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[25])))
	VF = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[312])))
	cf = Fn9084(m, eZ+829152, 0, VC, VD, VE, VF)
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
	VG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	VH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	VI = m.G23
	VJ = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[313])))
	if VH != VI {
		goto js
	}
	VK = m.Env.PyDict_SetItem(m, c, vX, cf)
	a = m.M
	vY = VK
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
	VL = m.Env.PyObject_SetItem(m, c, vX, cf)
	a = m.M
	vY = VL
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
	VM = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[314])))
	VN = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[110])))
	VO = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[25])))
	VP = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[315])))
	cg = Fn9084(m, e0+829168, 0, VM, VN, VO, VP)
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
	VQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	VR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	VS = m.G23
	VT = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(VT)+uint32(_consts[316])))
	if VR != VS {
		goto jv
	}
	VU = m.Env.PyDict_SetItem(m, c, v2, cg)
	a = m.M
	v3 = VU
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
	VV = m.Env.PyObject_SetItem(m, c, v2, cg)
	a = m.M
	v3 = VV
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
	VW = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[28])))
	VX = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[52])))
	VY = m.G10
	cR = Fn9088(m, VY, VX, VW, c)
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
	Fn9094(m, dy, b+92, b+72, b+68)
	a = m.M
	fQ = 0
	V3 = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[317])))
	dz = Fn9077(m, V4, fQ, fQ)
	a = m.M
	if dz == fQ {
		goto cs
	}
	wj = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[25])))
	V6 = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[317])))
	V7 = m.Env.PyDict_SetItem(m, V5, V6, dz)
	a = m.M
	if V7 < 0 {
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
	V8 = m.G1
	V9 = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[52])))
	dA = Fn9080(m, V9)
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
	abu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	abv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9098(m, dy, abu, abv, abw)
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
	Xb = m.G8
	Xc = *(*int32)(unsafe.Add(a, uint32(Xb)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Xc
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
	W5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9066(m, W5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Fn9066(m, dz)
	a = m.M
	W6 = m.G3
	W7 = *(*int32)(unsafe.Add(a, uint32(W6)))
	w2 = Fn9097(m, dy, W7)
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
	Z = Fn9085(m, Q)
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
	ax = Fn9086(m, Z)
	a = m.M
	if ax == 0 {
		DS = Q
		DT = ba
		DU = Z
		goto cx
	}
	iP = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[318])))
	Wa = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[110])))
	Wb = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[319])))
	iQ = Fn9087(m, ax, Z, ws, ws, Wa, Wb)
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
	Wc = m.G1
	Wd = m.Env.PyDict_SetItemString(m, iQ, Wc+79663, Q)
	a = m.M
	if Wd < 0 {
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
	WT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	Fn9091(m, ac, ci)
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
	WU = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[25])))
	WV = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[318])))
	WW = m.Env.PyDict_SetItem(m, WU, WV, ci)
	a = m.M
	if wP <= WW {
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
	We = m.G1
	Wf = *(*int32)(unsafe.Add(a, uint32(We)+uint32(_consts[72])))
	cS = Fn9080(m, Wf)
	a = m.M
	if cS == 0 {
		cT = ac
		cU = 1519
		goto s
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Wg = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	Wh = m.G23
	Wi = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[233])))
	if Wg != Wh {
		goto jG
	}
	Wj = m.Env.PyDict_SetItem(m, iR, wv, cS)
	a = m.M
	ww = Wj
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
	Wk = m.Env.PyObject_SetItem(m, iR, wv, cS)
	a = m.M
	ww = Wk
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
	Wl = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[320])))
	Wm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[110])))
	Wn = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[25])))
	Wo = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[321])))
	ay = Fn9084(m, e1+829184, 0, Wl, Wm, Wn, Wo)
	a = m.M
	if ay == 0 {
		cT = ac
		cU = 1521
		goto s
	}
	Wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	Wq = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[128])))
	wz = 0
	wA = m.Env.PyObject_CallObject(m, Wr, wz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+56)) = wA
	if wA == wz {
		goto cz
	}
	Ws = m.G1
	Wt = *(*int32)(unsafe.Add(a, uint32(Ws)+uint32(_consts[45])))
	ch = Fn9080(m, Wt)
	a = m.M
	if ch == 0 {
		DR = 1522
		goto cy
	}
	Wu = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[247])))
	Wv = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	wC = *(*int32)(unsafe.Add(a, uint32(Wv)+72))
	if wC == 0 {
		goto jJ
	}
	Ww = m.T0[wC].(func(*base.Module, int32, int32) int32)(m, ch, wB)
	a = m.M
	iS = Ww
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
	Wx = m.Env.PyObject_GetAttr(m, ch, wB)
	a = m.M
	iS = Wx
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
	Wy = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	*(*int32)(unsafe.Add(a, uint32(Wy)+8)) = iS
	Wz = m.G2
	*(*int32)(unsafe.Add(a, uint32(ay)+72)) = Wz + 4915
	iT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	WA = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	WB = m.G23
	WC = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[135])))
	if WA != WB {
		goto jM
	}
	WD = m.Env.PyDict_SetItem(m, iT, wF, ay)
	a = m.M
	wG = WD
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
	WF = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[322])))
	WG = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[110])))
	WH = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[25])))
	WI = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[323])))
	bb = Fn9084(m, e2+829200, 0, WF, WG, WH, WI)
	a = m.M
	if bb != 0 {
		goto jO
	}
	cT = ac
	cU = 1533
	goto s
jM:
	WE = m.Env.PyObject_SetItem(m, iT, wF, ay)
	a = m.M
	wG = WE
	goto jN
jO:
	WJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	WK = m.Env.PyList_Append(m, ac, bb)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	WL = *(*int32)(unsafe.Add(a, uint32(iU)+4))
	WM = m.G23
	WN = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[269])))
	if WL != WM {
		goto jP
	}
	WO = m.Env.PyDict_SetItem(m, iU, wJ, bb)
	a = m.M
	wK = WO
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
	WP = m.Env.PyObject_SetItem(m, iU, wJ, bb)
	a = m.M
	wK = WP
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
	WQ = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[318])))
	WS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ci = Fn9088(m, ax, WR, Z, WS)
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
	WX = m.G1
	WY = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[69])))
	dB = Fn9080(m, WY)
	a = m.M
	if dB == iW {
		j3 = iW
		j4 = wZ
		goto cu
	}
	WZ = m.G1
	W0 = *(*int32)(unsafe.Add(a, uint32(WZ)+uint32(_consts[318])))
	W1 = Fn9096(m, dB, W0)
	a = m.M
	if W1 == -1 {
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
	W2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9066(m, W2)
	a = m.M
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iX
	W3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9066(m, W3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iX
	W4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9066(m, W4)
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
	W8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	W9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Xa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9098(m, dy, W8, W9, Xa)
	a = m.M
	goto cA
jz:
	w6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < w6 {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = w6 + 1
jS:
	w7 = Fn9085(m, T)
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
	Xd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aO = Fn9086(m, Xd)
	a = m.M
	if aO == 0 {
		db = fS
		dc = T
		goto q
	}
	xa = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[53])))
	Xf = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[110])))
	xc = 0
	bc = Fn9087(m, aO, Xe, xb, xb, Xf, xc)
	a = m.M
	if bc == xc {
		fa = aO
		fb = fS
		fc = T
		goto w
	}
	Xg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Xg == T {
		goto cP
	}
	Xh = m.G1
	Xi = m.Env.PyDict_SetItemString(m, bc, Xh+79663, T)
	a = m.M
	if 0 <= Xi {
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
	Xj = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[53])))
	Xl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cV = Fn9088(m, aO, Xk, Xl, bc)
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
	Xm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	xg = 0
	xh = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[25])))
	Xo = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[53])))
	Xp = m.Env.PyDict_SetItem(m, Xn, Xo, cV)
	a = m.M
	if !(xg <= Xp) {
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
	Xq = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[53])))
	i0 = Fn9080(m, Xr)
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
	i3 = Fn9086(m, aj)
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
	Xs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xv = Xs
jX:
	aj = Fn9085(m, xv)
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
	Xt = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[110])))
	bd = Fn9087(m, i3, aj, xF, xF, Xt, xC)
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
	Xu = m.G1
	Xv = m.Env.PyDict_SetItemString(m, bd, Xu+79663, ad)
	a = m.M
	if !(xG <= Xv) {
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
	Xw = m.G1
	xJ = 1553
	Xx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Xy = *(*int32)(unsafe.Add(a, uint32(Xw)+uint32(_consts[54])))
	cW = Fn9088(m, Xx, Xy, aj, bd)
	a = m.M
	if cW == 0 {
		u = 0
		v = xJ
		w = aj
		x = bd
		goto c
	}
	Xz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	xK = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[25])))
	XB = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[54])))
	XC = m.Env.PyDict_SetItem(m, XA, XB, cW)
	a = m.M
	if !(0 <= XC) {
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
	XD = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[53])))
	dC = Fn9080(m, XE)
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
	aE = Fn9085(m, cX)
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
	cj = Fn9086(m, aE)
	a = m.M
	if cj == 0 {
		db = i5
		dc = aE
		goto q
	}
	x2 = 0
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[59])))
	XF = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[110])))
	cY = Fn9087(m, cj, aE, x4, x4, XF, x2)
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
	XG = m.G1
	XH = m.Env.PyDict_SetItemString(m, cY, XG+79663, i6)
	a = m.M
	if XH < 0 {
		goto R
	}
	XI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fT = XI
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
	XJ = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[59])))
	i7 = Fn9088(m, cj, XK, aE, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i7
	if i7 == x7 {
		goto R
	}
	XL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i7)
	a = m.M
	x8 = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[25])))
	XN = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[59])))
	XO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	XP = m.Env.PyDict_SetItem(m, XM, XN, XO)
	a = m.M
	if XP < 0 {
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
	XQ = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(XQ)+uint32(_consts[53])))
	dD = Fn9080(m, XR)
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
	ak = Fn9085(m, U)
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
	aP = Fn9086(m, ak)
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
	XS = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[110])))
	yr = 0
	i9 = Fn9087(m, aP, ak, yq, yq, XS, yr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i9
	ja = 1559
	if i9 == yr {
		goto db
	}
	if ak == U {
		goto j4
	}
	XT = m.G1
	XU = m.Env.PyDict_SetItemString(m, i9, XT+79663, U)
	a = m.M
	if XU < 0 {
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
	XV = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[324])))
	XW = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[110])))
	XX = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[25])))
	XY = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[325])))
	ck = Fn9084(m, e3+829216, 0, XV, XW, XX, XY)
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
	XZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X0 = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	X1 = m.G23
	X2 = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[135])))
	if X0 != X1 {
		goto j7
	}
	X3 = m.Env.PyDict_SetItem(m, jb, yu, ck)
	a = m.M
	yv = X3
j8:
	if 0 <= yv {
		goto j9
	}
	DN = ck
	goto j6
j7:
	X4 = m.Env.PyObject_SetItem(m, jb, yu, ck)
	a = m.M
	yv = X4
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
	X5 = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(X5)+uint32(_consts[55])))
	X7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cZ = Fn9088(m, aP, X6, ak, X7)
	a = m.M
	if cZ == 0 {
		DK = ak
		DL = ja
		DM = aP
		goto de
	}
	X8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cZ)
	a = m.M
	yy = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[25])))
	Ya = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[55])))
	Yb = m.Env.PyDict_SetItem(m, X9, Ya, cZ)
	a = m.M
	if 0 <= Yb {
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
	Yc = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[53])))
	dE = Fn9080(m, Yd)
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
	yP = Fn9085(m, V)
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
	Ye = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aQ = Fn9086(m, Ye)
	a = m.M
	if aQ == 0 {
		db = fU
		dc = V
		goto q
	}
	yS = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	yT = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[56])))
	Yg = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[110])))
	yU = 0
	be = Fn9087(m, aQ, Yf, yT, yT, Yg, yU)
	a = m.M
	if be == yU {
		fa = aQ
		fb = fU
		fc = V
		goto w
	}
	Yh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Yh == V {
		goto dl
	}
	Yi = m.G1
	Yj = m.Env.PyDict_SetItemString(m, be, Yi+79663, V)
	a = m.M
	if 0 <= Yj {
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
	Yk = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[56])))
	Ym = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c0 = Fn9088(m, aQ, Yl, Ym, be)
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
	Yn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	yY = 0
	yZ = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[25])))
	Yp = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[56])))
	Yq = m.Env.PyDict_SetItem(m, Yo, Yp, c0)
	a = m.M
	if !(yY <= Yq) {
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
	Yr = m.G1
	Ys = *(*int32)(unsafe.Add(a, uint32(Yr)+uint32(_consts[53])))
	jf = Fn9080(m, Ys)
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
	ji = Fn9086(m, al)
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
	Yt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	zd = Yt
kj:
	al = Fn9085(m, zd)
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
	Yu = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[110])))
	bf = Fn9087(m, ji, al, zn, zn, Yu, zk)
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
	Yv = m.G1
	Yw = m.Env.PyDict_SetItemString(m, bf, Yv+79663, ae)
	a = m.M
	if !(zo <= Yw) {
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
	Yx = m.G1
	zr = 1567
	Yy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Yz = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[57])))
	c1 = Fn9088(m, Yy, Yz, al, bf)
	a = m.M
	if c1 == 0 {
		u = 0
		v = zr
		w = al
		x = bf
		goto c
	}
	YA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	zs = m.G1
	YB = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[25])))
	YC = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[57])))
	YD = m.Env.PyDict_SetItem(m, YB, YC, c1)
	a = m.M
	if !(0 <= YD) {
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
	YE = m.G1
	YF = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[53])))
	dF = Fn9080(m, YF)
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
	aa = Fn9085(m, c2)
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
	az = Fn9086(m, aa)
	a = m.M
	if az == 0 {
		db = jk
		dc = aa
		goto q
	}
	zK = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[58])))
	YG = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[110])))
	I = Fn9087(m, az, aa, zL, zL, YG, 0)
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
	YH = m.G1
	YI = m.Env.PyDict_SetItemString(m, I, YH+79663, jl)
	a = m.M
	if YI < 0 {
		goto T
	}
	YJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fV = YJ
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
	YK = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[326])))
	YL = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[110])))
	YM = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[25])))
	YN = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[327])))
	jn = Fn9084(m, e4+829232, jm, YK, YL, YM, YN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jn
	if jn == jm {
		goto dB
	}
	YO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jn)
	a = m.M
	YP = m.G1
	YQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jo = *(*int32)(unsafe.Add(a, uint32(YP)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(YQ)+64)) = jo
	zO = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < zO {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(jo))) = zO + 1
kn:
	YR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	YS = m.G23
	YT = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(YT)+uint32(_consts[135])))
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if YR != YS {
		goto ko
	}
	YU = m.Env.PyDict_SetItem(m, I, zP, zQ)
	a = m.M
	zR = YU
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
	YW = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[328])))
	YX = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[110])))
	YY = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[25])))
	YZ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[329])))
	jr = Fn9084(m, e5+829248, jq, YW, YX, YY, YZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jr
	if jr == jq {
		goto dD
	}
	Y0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jr)
	a = m.M
	Y1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Y2 = m.G23
	Y3 = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(Y3)+uint32(_consts[330])))
	zV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y1 != Y2 {
		goto kq
	}
	Y4 = m.Env.PyDict_SetItem(m, I, zU, zV)
	a = m.M
	zW = Y4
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
	Y6 = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	z2 = *(*int32)(unsafe.Add(a, uint32(Y6)+72))
	if z2 == zZ {
		goto ks
	}
	Y7 = m.T0[z2].(func(*base.Module, int32, int32) int32)(m, jt, z1)
	a = m.M
	e6 = Y7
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
	YV = m.Env.PyObject_SetItem(m, I, zP, zQ)
	a = m.M
	zR = YV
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
	Y5 = m.Env.PyObject_SetItem(m, I, zU, zV)
	a = m.M
	zW = Y5
	goto kr
ks:
	Y8 = m.Env.PyObject_GetAttr(m, jt, z1)
	a = m.M
	e6 = Y8
	goto kt
ku:
	Y9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Za = m.G23
	Zb = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(Zb)+uint32(_consts[331])))
	if Y9 != Za {
		goto kv
	}
	Zc = m.Env.PyDict_SetItem(m, I, z4, e6)
	a = m.M
	z5 = Zc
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
	Zd = m.Env.PyObject_SetItem(m, I, z4, e6)
	a = m.M
	z5 = Zd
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
	Ze = m.G1
	Zf = *(*int32)(unsafe.Add(a, uint32(Ze)+uint32(_consts[58])))
	jv = Fn9088(m, az, Zf, aa, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jv
	if jv == z9 {
		goto T
	}
	Zg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jv)
	a = m.M
	Aa = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[25])))
	Zi = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[58])))
	Zj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Zk = m.Env.PyDict_SetItem(m, Zh, Zi, Zj)
	a = m.M
	if Zk < 0 {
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
	Zl = m.G1
	Zm = *(*int32)(unsafe.Add(a, uint32(Zl)+uint32(_consts[53])))
	dG = Fn9080(m, Zm)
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
	aA = Fn9085(m, W)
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
	bg = Fn9086(m, aA)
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
	Zn = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[110])))
	At = 0
	jx = Fn9087(m, bg, aA, As, As, Zn, At)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jx
	jy = 1584
	if jx == At {
		goto dM
	}
	if aA == W {
		goto kz
	}
	Zo = m.G1
	Zp = m.Env.PyDict_SetItemString(m, jx, Zo+79663, W)
	a = m.M
	if Zp < 0 {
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
	Zq = m.G1
	Zr = *(*int32)(unsafe.Add(a, uint32(Zq)+uint32(_consts[60])))
	Zs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c3 = Fn9088(m, bg, Zr, aA, Zs)
	a = m.M
	if c3 == 0 {
		DK = aA
		DL = jy
		DM = bg
		goto de
	}
	Zt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	Aw = m.G1
	Zu = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[25])))
	Zv = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[60])))
	Zw = m.Env.PyDict_SetItem(m, Zu, Zv, c3)
	a = m.M
	if 0 <= Zw {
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
	Zx = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[60])))
	dH = Fn9080(m, Zy)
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
	AN = Fn9085(m, X)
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
	Zz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aR = Fn9086(m, Zz)
	a = m.M
	if aR == 0 {
		db = fW
		dc = X
		goto q
	}
	AQ = m.G1
	ZA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[61])))
	ZB = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[110])))
	AS = 0
	bh = Fn9087(m, aR, ZA, AR, AR, ZB, AS)
	a = m.M
	if bh == AS {
		fa = aR
		fb = fW
		fc = X
		goto w
	}
	ZC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ZC == X {
		goto dU
	}
	ZD = m.G1
	ZE = m.Env.PyDict_SetItemString(m, bh, ZD+79663, X)
	a = m.M
	if 0 <= ZE {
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
	ZF = m.G1
	ZG = *(*int32)(unsafe.Add(a, uint32(ZF)+uint32(_consts[61])))
	ZH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c4 = Fn9088(m, aR, ZG, ZH, bh)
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
	ZI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	AW = 0
	AX = m.G1
	ZJ = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[25])))
	ZK = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[61])))
	ZL = m.Env.PyDict_SetItem(m, ZJ, ZK, c4)
	a = m.M
	if !(AW <= ZL) {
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
	ZM = m.G1
	ZN = *(*int32)(unsafe.Add(a, uint32(ZM)+uint32(_consts[60])))
	jC = Fn9080(m, ZN)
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
	jF = Fn9086(m, am)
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
	ZO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Bb = ZO
kJ:
	am = Fn9085(m, Bb)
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
	ZP = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[110])))
	bi = Fn9087(m, jF, am, Bl, Bl, ZP, Bi)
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
	ZQ = m.G1
	ZR = m.Env.PyDict_SetItemString(m, bi, ZQ+79663, af)
	a = m.M
	if !(Bm <= ZR) {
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
	ZS = m.G1
	Bp = 1590
	ZT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ZU = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[62])))
	c5 = Fn9088(m, ZT, ZU, am, bi)
	a = m.M
	if c5 == 0 {
		u = 0
		v = Bp
		w = am
		x = bi
		goto c
	}
	ZV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	Bq = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[25])))
	ZX = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[62])))
	ZY = m.Env.PyDict_SetItem(m, ZW, ZX, c5)
	a = m.M
	if !(0 <= ZY) {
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
	ZZ = m.G1
	Z0 = *(*int32)(unsafe.Add(a, uint32(ZZ)+uint32(_consts[60])))
	dI = Fn9080(m, Z0)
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
	aF = Fn9085(m, c6)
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
	cl = Fn9086(m, aF)
	a = m.M
	if cl == 0 {
		db = jH
		dc = aF
		goto q
	}
	BI = 0
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[63])))
	Z1 = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[110])))
	c7 = Fn9087(m, cl, aF, BK, BK, Z1, BI)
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
	Z2 = m.G1
	Z3 = m.Env.PyDict_SetItemString(m, c7, Z2+79663, jI)
	a = m.M
	if Z3 < 0 {
		goto U
	}
	Z4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fX = Z4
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
	Z5 = m.G1
	Z6 = *(*int32)(unsafe.Add(a, uint32(Z5)+uint32(_consts[63])))
	jJ = Fn9088(m, cl, Z6, aF, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jJ
	if jJ == BN {
		goto U
	}
	Z7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jJ)
	a = m.M
	BO = m.G1
	Z8 = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[25])))
	Z9 = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[63])))
	aaa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aab = m.Env.PyDict_SetItem(m, Z8, Z9, aaa)
	a = m.M
	if aab < 0 {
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
	aac = m.G1
	aad = *(*int32)(unsafe.Add(a, uint32(aac)+uint32(_consts[53])))
	dJ = Fn9080(m, aad)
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
	an = Fn9085(m, Y)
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
	aS = Fn9086(m, an)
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
	aae = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[110])))
	B7 = 0
	jL = Fn9087(m, aS, an, B6, B6, aae, B7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jL
	jM = 1596
	if jL == B7 {
		goto eg
	}
	if an == Y {
		goto kP
	}
	aaf = m.G1
	aag = m.Env.PyDict_SetItemString(m, jL, aaf+79663, Y)
	a = m.M
	if aag < 0 {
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
	aah = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[333])))
	aai = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[110])))
	aaj = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[25])))
	aak = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[334])))
	cm = Fn9084(m, e7+829264, 0, aah, aai, aaj, aak)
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
	aal = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aam = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	aan = m.G23
	aao = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(aao)+uint32(_consts[135])))
	if aam != aan {
		goto kS
	}
	aap = m.Env.PyDict_SetItem(m, jN, Ca, cm)
	a = m.M
	Cb = aap
kT:
	if 0 <= Cb {
		goto kU
	}
	DG = cm
	goto kR
kS:
	aaq = m.Env.PyObject_SetItem(m, jN, Ca, cm)
	a = m.M
	Cb = aaq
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
	aar = m.G1
	aas = *(*int32)(unsafe.Add(a, uint32(aar)+uint32(_consts[64])))
	aat = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c8 = Fn9088(m, aS, aas, an, aat)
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
	aau = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	Ce = m.G1
	aav = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[25])))
	aaw = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[64])))
	aax = m.Env.PyDict_SetItem(m, aav, aaw, c8)
	a = m.M
	if !(0 <= aax) {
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
	aay = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(aay)+uint32(_consts[53])))
	dK = Fn9080(m, aaz)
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
	Cr = Fn9085(m, R)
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
	aaA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aT = Fn9086(m, aaA)
	a = m.M
	if aT == 0 {
		db = fY
		dc = R
		goto q
	}
	Cu = m.G1
	aaB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[65])))
	aaC = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[110])))
	Cw = 0
	aB = Fn9087(m, aT, aaB, Cv, Cv, aaC, Cw)
	a = m.M
	if aB == Cw {
		fa = aT
		fb = fY
		fc = R
		goto w
	}
	aaD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aaD == R {
		goto kY
	}
	aaE = m.G1
	aaF = m.Env.PyDict_SetItemString(m, aB, aaE+79663, R)
	a = m.M
	if !(0 <= aaF) {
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
	aaG = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[335])))
	aaH = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[110])))
	aaI = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[25])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[336])))
	cn = Fn9084(m, e8+829280, Cz, aaG, aaH, aaI, aaJ)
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
	aaK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	aaL = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aaM = m.G23
	aaN = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(aaN)+uint32(_consts[135])))
	if aaL != aaM {
		goto k1
	}
	aaO = m.Env.PyDict_SetItem(m, aB, CA, cn)
	a = m.M
	CB = aaO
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
	aaP = m.Env.PyObject_SetItem(m, aB, CA, cn)
	a = m.M
	CB = aaP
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
	aaQ = m.G1
	aaR = *(*int32)(unsafe.Add(a, uint32(aaQ)+uint32(_consts[65])))
	aaS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c9 = Fn9088(m, aT, aaR, aaS, aB)
	a = m.M
	if c9 == 0 {
		DA = 0
		DB = 1603
		goto k0
	}
	aaT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
	a = m.M
	CF = 0
	CG = m.G1
	aaU = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[25])))
	aaV = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[65])))
	aaW = m.Env.PyDict_SetItem(m, aaU, aaV, c9)
	a = m.M
	if !(CF <= aaW) {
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
	aaX = m.G1
	aaY = *(*int32)(unsafe.Add(a, uint32(aaX)+uint32(_consts[64])))
	jT = Fn9080(m, aaY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jT
	if jT == 0 {
		as = 1
		P = b
		at = 1608
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jT
	aaZ = m.G77
	aa0 = *(*int32)(unsafe.Add(a, uint32(aaZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa0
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
	jW = Fn9086(m, ah)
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
	aa1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	CT = aa1
k9:
	ah = Fn9085(m, CT)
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
	aa2 = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[110])))
	ao = Fn9087(m, jW, ah, C3, C3, aa2, C0)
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
	aa3 = m.G1
	aa4 = m.Env.PyDict_SetItemString(m, ao, aa3+79663, ag)
	a = m.M
	if !(C4 <= aa4) {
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
	aa5 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[337])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[110])))
	aa7 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[25])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[338])))
	co = Fn9084(m, e9+829296, C7, aa5, aa6, aa7, aa8)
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
	aa9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	aba = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	abb = m.G23
	abc = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(abc)+uint32(_consts[135])))
	if aba != abb {
		goto ld
	}
	abd = m.Env.PyDict_SetItem(m, ao, C8, co)
	a = m.M
	C9 = abd
le:
	if 0 <= C9 {
		goto lf
	}
	Dv = co
	goto lc
ld:
	abe = m.Env.PyObject_SetItem(m, ao, C8, co)
	a = m.M
	C9 = abe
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
	abf = m.G1
	Dc = 1608
	abg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	abh = *(*int32)(unsafe.Add(a, uint32(abf)+uint32(_consts[66])))
	da = Fn9088(m, abg, abh, ah, ao)
	a = m.M
	if da == 0 {
		u = 0
		v = Dc
		w = ah
		x = ao
		goto c
	}
	abi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, da)
	a = m.M
	Dd = m.G1
	abj = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[25])))
	abk = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[66])))
	abl = m.Env.PyDict_SetItem(m, abj, abk, da)
	a = m.M
	if !(0 <= abl) {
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
	abm = m.G1
	abn = *(*int32)(unsafe.Add(a, uint32(abm)+uint32(_consts[53])))
	dL = Fn9080(m, abn)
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
	abo = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[25])))
	abp = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[67])))
	abq = m.Env.PyDict_SetItem(m, abo, abp, dL)
	a = m.M
	if !(0 <= abq) {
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
	abr = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[25])))
	abs = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[339])))
	abt = m.Env.PyDict_SetItem(m, abr, abs, dM)
	a = m.M
	if !(Dq <= abt) {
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
	abF = m.Env.PyErr_Occurred(m)
	a = m.M
	if abF != 0 {
		bq = P
		goto o
	}
	abG = m.G1
	abH = m.G3
	abI = *(*int32)(unsafe.Add(a, uint32(abH)))
	m.Env.PyErr_SetString(m, abI, abG+9908)
	a = m.M
	bq = P
	goto o
eK:
	EV = 0
	goto eL
}
