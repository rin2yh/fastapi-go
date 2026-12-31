//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p27"
	"unsafe"
)

func Fn2162(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, sX, b, sY, sZ, s0, i3, w, s1, i4, s2, i5, s3, s4, ab, fP int32
	var ej, i6, s5, s6, i7, ek, s7, i8, t, i9, s8, el, em, en, eo, ja int32
	var jb, cM, ep, A, fQ, S, T, bH, s9, ta, jc, tb, fR, jd, fS, je int32
	var fT, jf, eq, fU, jg, tc, td, te, jh, ji, jj, jk, jl, jm, an, jn int32
	var jo, tf, tg, jp, jq, cN, jr, th, js, fV, jt, ju, cO, ti, tj, tk int32
	var tl, fW, jv, jw, tm, tn, to, cP, jx, fX, jy, jz, fY, jA, cQ, cR int32
	var fZ, jB, jC, f0, jD, jE, f1, jF, tp, f2, b9, tq, cS, jG, f3, jH int32
	var jI, f4, tr, jJ, jK, ts, tt, tu, tv, tw, tx, f5, jL, jM, jN, jO int32
	var jP, jQ, jR, jS, jT, bI, x, cT, jU, jV, jW, jX, jY, jZ, j0, ty int32
	var f6, tz, cU, j1, j2, tA, tB, tC, j3, f7, bJ, tD, j4, tE, j5, tF int32
	var tG, f8, ca, f9, j6, j7, tH, tI, j8, ga, cV, gb, tJ, tK, gc, cW int32
	var j9, ka, gd, ge, gf, kb, kc, aS, er, es, tL, tM, kd, ke, kf, kg int32
	var gg, kh, ki, cb, tN, tO, tP, kj, kk, ao, tQ, tR, kl, tS, gh, tT int32
	var tU, km, kn, ko, tV, gi, tW, cX, kp, kq, tX, tY, tZ, gj, gk, bK int32
	var t0, kr, t1, ks, t2, t3, gl, kt, ku, kv, gm, t4, t5, gn, cY, kw int32
	var kx, gp, gq, gr, ky, kz, aT, et, eu, t6, ac, kA, kB, gs, kC, kD int32
	var gt, kE, t7, t8, t9, ua, kF, kG, kH, kI, kJ, kK, cZ, kL, ub, kM int32
	var uc, ud, gu, ue, uf, kN, c, kO, kP, ug, uh, gv, kQ, kR, ui, aU int32
	var kS, gw, kT, uj, uk, kU, kV, ev, ul, kW, kX, gx, B, gy, kY, kZ int32
	var k0, bL, n, h, k, C, D, l, bM, um, un, k1, uo, gz, k2, gA int32
	var k3, k4, gB, ew, gC, k5, up, uq, ur, k6, k7, k8, e, us, gD, k9 int32
	var ut, uu, gE, la, uv, ex, uw, lb, ey, c0, gF, c1, gG, gH, gI, lc int32
	var gJ, ld, gK, d, gL, ux, aV, le, lf, lg, lh, li, lj, lk, uy, uz int32
	var c2, gM, ll, lm, ln, uA, uB, uC, uD, uE, uF, uG, uH, lo, lp, uI int32
	var cc, aW, lq, lr, gN, gO, U, uJ, uK, ls, c3, aX, uL, uM, uN, uO int32
	var lt, lu, uP, ez, lv, lw, lx, ly, uQ, uR, lz, gP, uS, lA, lB, uT int32
	var uU, uV, uW, uX, uY, uZ, u0, lC, lD, u1, ad, lE, lF, lG, lH, u2 int32
	var u3, u4, u5, aY, gQ, lI, lJ, eA, lK, lL, lM, u6, cd, u7, u8, u9 int32
	var lN, lO, va, eB, lP, lQ, lR, lS, vb, vc, lT, gR, vd, lU, lV, ve int32
	var vf, vg, vh, vi, vj, vk, vl, lW, lX, vm, E, gS, lY, lZ, l1, l2 int32
	var vn, vo, vp, vq, aZ, l3, l4, gT, V, l5, l6, l7, l8, vr, vs, l9 int32
	var ma, gU, mb, mc, md, vt, a0, c4, vu, vv, vw, vx, me, mf, vy, eC int32
	var mg, mh, mi, mj, vz, vA, mk, gV, vB, ml, mm, vC, vD, vE, vF, vG int32
	var vH, vI, vJ, mn, mo, vK, W, mp, mq, eD, mr, vL, vM, gW, ms, mt int32
	var mu, gX, vN, F, G, eE, eF, mv, mw, mx, my, mz, gY, eG, ce, gZ int32
	var vO, vP, bN, mA, mB, mC, g0, vQ, cf, H, mD, mE, mF, i, g1, mG int32
	var mH, vR, g2, c5, bO, bP, bQ, p, mI, g3, bR, vS, I, mJ, mK, vT int32
	var vU, mL, mM, g4, mN, vV, g5, g6, mO, vW, mP, g7, mQ, mR, c6, vX int32
	var vY, vZ, v0, g8, mS, mT, mU, v1, v2, v3, g9, mV, ha, mW, hb, mX int32
	var hc, mY, hd, he, mZ, m0, eH, J, hf, m1, m2, m3, v4, eI, m4, v5 int32
	var m5, v6, v7, c7, m6, v8, v9, m7, m8, m9, q, u, na, nb, nc, f int32
	var nd, ne, nf, ng, nh, wa, hg, ni, nj, wb, nk, wc, hh, nl, wd, hi int32
	var we, wf, hj, nm, nn, wg, no, wh, wi, wj, c8, hk, np, nq, wk, nr int32
	var wl, wm, wn, wo, wp, ns, wq, nt, wr, c9, nu, nv, ws, nw, nx, wt int32
	var wu, a1, hl, hm, wv, ny, ww, nz, wx, wy, hn, nA, nB, eJ, nC, wz int32
	var wA, wB, ho, nD, nE, hp, cg, hq, hr, nF, wC, hs, nG, wD, ht, wE int32
	var hu, nH, nI, wF, nJ, wG, wH, wI, da, hv, nK, nL, wJ, nM, wK, wL int32
	var wM, wN, wO, nN, wP, nO, wQ, db, nP, nQ, wR, nR, nS, hw, nT, eK int32
	var wS, wT, nU, wU, wV, ch, nV, wW, wX, wY, eL, wZ, nW, w0, hx, hy int32
	var nX, nY, hz, w1, w2, hA, nZ, hB, n0, n1, w3, n2, n3, eM, ci, w4 int32
	var w5, a2, w6, w7, n4, w8, n5, w9, xa, ap, n6, n7, n8, xb, n9, xc int32
	var xd, oa, xe, xf, ob, oc, eN, bS, hC, hD, od, oe, xg, hE, of, xh int32
	var hF, xi, hG, og, oh, hH, xj, xk, xl, hI, xm, xn, hJ, hK, eO, xo int32
	var xp, xq, hL, oi, oj, ok, ol, hM, hN, om, on, a3, a4, hO, hP, xr int32
	var bT, xs, dc, hQ, oo, eP, op, oq, xt, xu, a5, xv, or, xw, os, xx int32
	var xy, cj, ot, ou, xz, xA, ov, ow, xB, xC, dd, hR, de, xD, a6, xE int32
	var xF, hS, hT, ox, oy, oz, oA, oB, oC, hU, df, xG, xH, dg, oD, oE int32
	var dh, oF, oG, oH, ae, af, ag, xI, xJ, xK, hV, oI, oJ, hW, oK, oL int32
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, eQ, eR, h7, eS, oM, xL int32
	var xM, eT, a7, a8, eU, h8, a9, oN, h9, L, eV, xN, eW, xO, xP, ia int32
	var oO, oP, xQ, oQ, oR, oS, v, eX, eY, oT, r, ib, xR, X, oU, oV int32
	var xS, xT, oW, oX, ic, oY, xU, oZ, id, o0, o1, di, xV, xW, xX, xY int32
	var ie, o2, o3, o4, xZ, x0, x1, ig, o5, ih, o6, ii, o7, o8, eZ, N int32
	var ij, o9, pa, ik, x2, il, im, pb, pc, pd, pe, in, x3, x4, x5, pf int32
	var pg, bU, ph, s, x6, x7, e0, x8, x9, ya, yb, pi, pj, pk, o, yc int32
	var pl, yd, pm, ye, pn, yf, po, pp, pq, e1, pr, io, ps, pt, yg, ip int32
	var pu, yh, iq, yi, ir, pv, pw, px, py, pz, pA, pB, pC, yj, yk, yl int32
	var is, it, ym, iu, iv, yn, iw, pD, pE, ix, pF, yo, iy, pG, pH, yp int32
	var pI, pJ, yq, iz, pK, pL, pM, pN, yr, ys, yt, bV, bW, bX, bY, bZ int32
	var ba, bb, pO, yu, yv, b0, e2, e3, b1, iA, pP, bc, pQ, pR, yw, pS int32
	var pT, pU, pV, ck, cl, iB, iC, pW, pX, pY, yx, yy, yz, yA, yB, cm int32
	var cn, dj, dk, dl, dm, dn, do, pZ, p0, ah, ai, e4, e5, e6, bd, p1 int32
	var be, p2, p3, p4, p5, yC, iD, yD, dp, p6, p7, yE, yF, yG, p8, iE int32
	var b2, yH, p9, yI, qa, yJ, yK, iF, qb, qc, qd, qe, iG, yL, yM, iH int32
	var dq, qf, qg, iI, iJ, iK, qh, qi, bf, e7, e8, yN, yO, qj, qk, iL int32
	var ql, qm, qn, j, qo, qp, qq, yP, yQ, yR, iM, qr, qs, bg, aq, aj int32
	var qt, bh, qu, qv, qw, qx, yS, yT, yU, iN, yV, yW, yX, yY, yZ, y0 int32
	var y1, K, iO, qy, qz, qA, qB, y2, qC, iP, y3, y4, qD, e9, qE, qF int32
	var y5, iQ, qG, O, qH, qI, z, y6, y7, y8, y9, qJ, qK, qL, iR, qM int32
	var qN, za, ar, zb, fa, zc, qO, zd, ze, qP, fb, qQ, zf, zg, iS, qR int32
	var qS, qT, qU, qV, zh, zi, zj, iT, zk, zl, zm, zn, zo, zp, zq, ak int32
	var qW, qX, zr, qY, iU, zs, zt, zu, fc, qZ, q0, q1, q2, bi, q3, q4 int32
	var zv, zw, zx, iV, zy, zz, zA, zB, zC, zD, zE, al, q5, q6, zF, zG int32
	var zH, q7, q8, iW, q9, ra, fd, b3, rb, rc, zI, zJ, zK, iX, zL, zM int32
	var zN, zO, zP, zQ, zR, as, P, rd, re, iY, iZ, rf, zS, i0, rg, zT int32
	var i1, rh, zU, co, ri, fe, rj, zV, zW, i2, rk, rl, Q, rm, R, rn int32
	var ro, ff, fg, fh, fi, fj, Y, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, bj, bk, bl, b4, rp, rq, rr int32
	var rs, rt, ru, rv, rw, rx, ry, fk, rz, rA, rB, rC, rD, rE, rF, rG int32
	var rH, rI, rJ, rK, rL, rM, b5, bm, bn, at, rN, fl, fm, fn, fo, rO int32
	var rP, b6, b7, b8, dJ, rQ, rR, dK, dL, dM, dN, dO, y, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, fp, fq, fr, cL, rS, rT, rU, rV, rW, rX, rY, rZ, r0 int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, am, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, r1 int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, r2, r3, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, Z, aa, fM, r4, r5 int32
	var r6, r7, fN, r8, r9, sa, sb, fO, sc, sd, se, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, sf int32
	var sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv int32
	var sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL int32
	var sM, sN, sO, aQ, aR int32
	var zX, zY, sP, sQ, zZ, z0, sR, sS, z1, z2, sT, sU, z3, z4, sV, sW int64
	var z5, z6, z7, z8 float64
	_, _, _, _, _, _, _, _, _ = tl, to, tu, v0, v3, xY, x1, yt, yB
	g = 0
	sX = m.G0
	b = sX - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[0])))
	s0 = m.Env.PyObject_HasAttrWithError(m, l0, sZ)
	a = m.M
	switch s0 + 1 {
	case 0:
		bo = g
		bp = 80
		bq = g
		br = g
		bs = g
		bt = g
		bu = g
		bv = g
		bw = g
		bx = g
		by = g
		bz = g
		bA = g
		bB = g
		bC = g
		bD = g
		bE = g
		bF = g
		bG = g
		Z = g
		aa = g
		goto g
	case 1:
		goto cG
	default:
	}
	i3 = 0
	w = m.Env.PyList_New(m, i3)
	a = m.M
	if w != 0 {
		goto cH
	}
	bj = i3
	bk = 81
	bl = 0
h:
	b4 = 0
	rp = bj
	rq = bk
	rr = bl
	rs = b4
	rt = b4
	ru = b4
	rv = b4
	rw = b4
	rx = b4
	ry = b4
cI:
	fk = 0
	rz = rp
	rA = rq
	rB = rr
	rC = rs
	rD = rt
	rE = ru
	rF = rv
	rG = rw
	rH = rx
	rI = ry
	rJ = fk
	rK = fk
	rL = fk
	rM = fk
cJ:
	b5 = 0
	bo = rz
	bp = rA
	bq = rB
	br = rC
	bs = rD
	bt = rE
	bu = rF
	bv = rG
	bw = rH
	bx = rI
	by = rJ
	bz = rK
	bA = rL
	bB = rM
	bC = b5
	bD = b5
	bE = b5
	bF = b5
	bG = b5
	Z = b5
	aa = b5
g:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fM == 0 {
		goto I
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < r4 {
		goto I
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = r5
	if r5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
I:
	if Z == 0 {
		goto J
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r6 {
		goto J
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = r7
	if r7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fN == 0 {
		goto K
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < r8 {
		goto K
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = r9
	if r9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
K:
	if aa == 0 {
		goto L
	}
	sa = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < sa {
		goto L
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = sb
	if sb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fO == 0 {
		goto M
	}
	sc = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < sc {
		goto M
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = sd
	if sd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
M:
	se = m.G1
	Fn2071(m, se+44384, bp, se+2406)
	a = m.M
	dZ = b
	d0 = bo
	d1 = bq
	d2 = br
	d3 = bs
	d4 = bt
	d5 = bu
	d6 = bv
	d7 = bw
	d8 = bx
	d9 = by
	ea = bz
	eb = bA
	ec = bB
	ed = bC
	ee = bD
	ef = bE
	eg = bF
	eh = bG
	ei = 0
cK:
	if d0 == 0 {
		goto N
	}
	sf = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < sf {
		goto N
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = sg
	if sg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
N:
	if d1 == 0 {
		goto O
	}
	sh = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < sh {
		goto O
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = si
	if si != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
O:
	if d2 == 0 {
		goto P
	}
	sj = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < sj {
		goto P
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = sk
	if sk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
P:
	if d3 == 0 {
		goto Q
	}
	sl = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < sl {
		goto Q
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = sm
	if sm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
Q:
	if d4 == 0 {
		goto R
	}
	sn = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < sn {
		goto R
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = so
	if so != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
R:
	if d5 == 0 {
		goto S
	}
	sp = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < sp {
		goto S
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = sq
	if sq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
S:
	if d6 == 0 {
		goto T
	}
	sr = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < sr {
		goto T
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ss
	if ss != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
T:
	if d7 == 0 {
		goto U
	}
	st = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < st {
		goto U
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = su
	if su != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
U:
	if d8 == 0 {
		goto V
	}
	sv = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < sv {
		goto V
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = sw
	if sw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
V:
	if d9 == 0 {
		goto W
	}
	sx = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < sx {
		goto W
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = sy
	if sy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
W:
	if ea == 0 {
		goto X
	}
	sz = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < sz {
		goto X
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = sA
	if sA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
X:
	if eb == 0 {
		goto Y
	}
	sB = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < sB {
		goto Y
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = sC
	if sC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
Y:
	if ec == 0 {
		goto Z
	}
	sD = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < sD {
		goto Z
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = sE
	if sE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
Z:
	if ed == 0 {
		goto aa
	}
	sF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < sF {
		goto aa
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = sG
	if sG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
aa:
	if ee == 0 {
		goto ab
	}
	sH = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < sH {
		goto ab
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = sI
	if sI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
ab:
	if ef == 0 {
		goto ac
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < sJ {
		goto ac
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = sK
	if sK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
ac:
	if eg == 0 {
		goto ad
	}
	sL = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < sL {
		goto ad
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = sM
	if sM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ad:
	if eh == 0 {
		aQ = dZ
		aR = ei
		goto c
	}
	sN = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < sN {
		aQ = dZ
		aR = ei
		goto c
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = sO
	if sO != 0 {
		aQ = dZ
		aR = ei
		goto c
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	aQ = dZ
	aR = ei
c:
	m.G0 = aQ + 176
	return aR
i:
	r2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < r2 {
		bo = au
		bp = av
		bq = aw
		br = ax
		bs = ay
		bt = az
		bu = aA
		bv = aB
		bw = aC
		bx = aD
		by = aE
		bz = aF
		bA = aG
		bB = aH
		bC = aI
		bD = aJ
		bE = aK
		bF = aL
		bG = aM
		Z = aN
		aa = aO
		goto g
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = r3
	if r3 != 0 {
		bo = au
		bp = av
		bq = aw
		br = ax
		bs = ay
		bt = az
		bu = aA
		bv = aB
		bw = aC
		bx = aD
		by = aE
		bz = aF
		bA = aG
		bB = aH
		bC = aI
		bD = aJ
		bE = aK
		bF = aL
		bG = aM
		Z = aN
		aa = aO
		goto g
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	bo = au
	bp = av
	bq = aw
	br = ax
	bs = ay
	bt = az
	bu = aA
	bv = aB
	bw = aC
	bx = aD
	by = aE
	bz = aF
	bA = aG
	bB = aH
	bC = aI
	bD = aJ
	bE = aK
	bF = aL
	bG = aM
	Z = aN
	aa = aO
	goto g
x:
	r1 = 0
	au = fs
	av = ft
	aw = fu
	ax = fv
	ay = fw
	az = fx
	aA = fy
	aB = fz
	aC = fA
	aD = fB
	aE = fC
	aF = fD
	aG = fE
	aH = fF
	aI = fG
	aJ = fH
	aK = fI
	aL = fJ
	aM = fK
	aN = r1
	aO = r1
	aP = fL
	goto i
n:
	am = 0
	fs = dP
	ft = dQ
	fu = dR
	fv = dS
	fw = dT
	fx = dU
	fy = dV
	fz = dW
	fA = dX
	fB = am
	fC = am
	fD = am
	fE = am
	fF = am
	fG = am
	fH = am
	fI = am
	fJ = am
	fK = am
	fL = dY
	goto x
aI:
	dP = rS
	dQ = rT
	dR = rU
	dS = rV
	dT = rW
	dU = rX
	dV = rY
	dW = rZ
	dX = 0
	dY = r0
	goto n
y:
	cL = 0
	rS = fp
	rT = fq
	rU = cL
	rV = cL
	rW = cL
	rX = cL
	rY = cL
	rZ = cL
	r0 = fr
	goto aI
o:
	if cK == 0 {
		bo = cp
		bp = cq
		bq = cr
		br = cs
		bs = ct
		bt = cu
		bu = cv
		bv = cw
		bw = cx
		bx = cy
		by = cz
		bz = cA
		bA = cB
		bB = cC
		bC = cD
		bD = cE
		bE = cF
		bF = cG
		bG = cH
		Z = cI
		aa = cJ
		goto g
	}
	au = cp
	av = cq
	aw = cr
	ax = cs
	ay = ct
	az = cu
	aA = cv
	aB = cw
	aC = cx
	aD = cy
	aE = cz
	aF = cA
	aG = cB
	aH = cC
	aI = cD
	aJ = cE
	aK = cF
	aL = cG
	aM = cH
	aN = cI
	aO = cJ
	aP = cK
	goto i
p:
	y = 0
	cp = y
	cq = dK
	cr = y
	cs = y
	ct = y
	cu = y
	cv = y
	cw = y
	cx = y
	cy = y
	cz = y
	cA = y
	cB = y
	cC = y
	cD = y
	cE = y
	cF = y
	cG = y
	cH = dL
	cI = dM
	cJ = dN
	cK = dO
	goto o
z:
	dJ = 0
	if b6 == dJ {
		dK = b7
		dL = dJ
		dM = A
		dN = b8
		dO = w
		goto p
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < rQ {
		dK = b7
		dL = dJ
		dM = A
		dN = b8
		dO = w
		goto p
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = rR
	if rR != 0 {
		dK = b7
		dL = dJ
		dM = A
		dN = b8
		dO = w
		goto p
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	dK = b7
	dL = dJ
	dM = A
	dN = b8
	dO = w
	goto p
aJ:
	rO = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < rO {
		b6 = fl
		b7 = fn
		b8 = fo
		goto z
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = rP
	if rP != 0 {
		b6 = fl
		b7 = fn
		b8 = fo
		goto z
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	b6 = fl
	b7 = fn
	b8 = fo
	goto z
d:
	rN = 82
	if T == 0 {
		b6 = S
		b7 = rN
		b8 = at
		goto z
	}
	fl = S
	fm = T
	fn = rN
	fo = at
	goto aJ
e:
	fl = bI
	fm = x
	fn = bm
	fo = bn
	goto aJ
cG:
	ko = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[1])))
	gi = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[2])))
	tW = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	cX = m.Env.X_PyDict_GetItem_KnownHash(m, tV, gi, tW)
	a = m.M
	if cX == 0 {
		goto cL
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kp {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = kp + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	bK = cX
cN:
	t0 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[3])))
	t1 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(t1)+72))
	if ks == 0 {
		goto cO
	}
	t2 = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, bK, kr)
	a = m.M
	gl = t2
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gl
	if gl == 0 {
		kE = g
		goto cQ
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kt {
		goto aK
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ku
	if ku != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aK:
	kv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kv
	gm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	t4 = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	t5 = m.G32
	if t4 == t5 {
		goto cR
	}
	aT = kv
	et = b + 144
	eu = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aT
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ac = Fn2063(m, t6, et, eu)
	a = m.M
	if aT == 0 {
		goto af
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kA {
		goto af
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kB
	if kB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
af:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kC = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < kC {
		goto aL
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = kD
	if kD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
aL:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gt
	if ac != 0 {
		goto cS
	}
	kE = gt
cQ:
	bj = kE
	bk = 84
	bl = 0
	goto h
cH:
	s1 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[0])))
	s2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(s2)+72))
	if i5 == 0 {
		goto cT
	}
	s3 = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, l0, i4)
	a = m.M
	ab = s3
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ab
	fP = 82
	ej = 0
	if ab == ej {
		fp = ej
		fq = fP
		fr = w
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	s5 = m.G11
	if i6 == s5 {
		goto cV
	}
	s6 = m.G13
	if i6 != s6 {
		goto cW
	}
cV:
	i7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if i7 <= 1073741823 {
		goto cX
	}
	cM = 0
	ep = 0
	A = ab
ag:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fQ
	S = fQ
	T = fQ
	bH = ep
cY:
	if cM != 0 {
		goto cZ
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ta = m.G11
	jc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if s9 != ta {
		goto c0
	}
	if jc <= bH {
		goto A
	}
	tb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(tb+bH<<2)))
	jd = *(*int32)(unsafe.Add(a, uint32(fR)))
	if jd < 1073741824 {
		fT = fR
		jf = jd
		goto aM
	}
	eq = fR
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eq
	an = eq
	jn = bH + 1
c1:
	jo = *(*int32)(unsafe.Add(a, uint32(an)+4))
	tf = m.G13
	if jo == tf {
		goto c2
	}
	tg = m.G11
	if jo != tg {
		goto c3
	}
	jp = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if jp != 2 {
		cO = jp
		goto aO
	}
	jq = *(*int32)(unsafe.Add(a, uint32(an)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jr {
		js = jq
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = jr + 1
	th = *(*int32)(unsafe.Add(a, uint32(an)+12))
	js = th
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	fV = *(*int32)(unsafe.Add(a, uint32(js)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(fV)))
	if jt <= 1073741823 {
		jz = cN
		fY = fV
		jA = jt
		goto aP
	}
	cQ = cN
	cR = fV
aQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jB = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if jB <= 1073741823 {
		goto c5
	}
	bI = cQ
	x = cR
	cT = b + 172
B:
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(cT))) = jU
	if S == jU {
		goto ah
	}
	jV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jV {
		goto ah
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jW
	if jW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jX
	if T == jX {
		goto ai
	}
	jY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jY {
		goto ai
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jZ
	if jZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	j0 = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[1])))
	f6 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[4])))
	tz = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, ty, f6, tz)
	a = m.M
	if cU == 0 {
		goto c6
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < j1 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = j1 + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	bJ = cU
c8:
	tD = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[5])))
	tE = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(tE)+72))
	if j5 == 0 {
		goto c9
	}
	tF = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, bJ, j4)
	a = m.M
	f8 = tF
da:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f8
	ca = 81
	f9 = 0
	if f8 == f9 {
		bm = ca
		bn = f9
		goto e
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < j6 {
		goto aR
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = j7
	if j7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	tH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tI = m.G33
	if tH != tI {
		goto db
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < j8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = j8 + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = x
	cV = x
dd:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tJ = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	tK = m.G32
	if tJ == tK {
		goto de
	}
	aS = 0
	er = b + 144
	es = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	tL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tM = Fn2063(m, tL, er, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = tM
	if aS == 0 {
		goto ak
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kd {
		goto ak
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ke
	if ke != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ak:
	kf = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kf {
		goto aS
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kg
	if kg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < kh {
		goto aT
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = ki
	if ki != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
aT:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	tN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if tN == cb {
		bm = ca
		bn = cb
		goto e
	}
	tO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tP = m.G33
	if tO != tP {
		goto df
	}
	kj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kj {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = kj + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x
dh:
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ao
	if ao == 0 {
		bm = ca
		bn = cb
		goto e
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = tQ
	tR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = tR
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kl
	tS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if tS <= gh {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = gh + 1
	tT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(tT+gh<<2))) = ao
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	S = bI
	T = x
	bH = jn
	goto cY
cT:
	s4 = m.Env.PyObject_GetAttr(m, l0, i4)
	a = m.M
	ab = s4
	goto cU
aU:
	ja = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ja {
		cM = em
		ep = en
		A = eo
		goto ag
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = jb
	if jb != 0 {
		cM = em
		ep = en
		A = eo
		goto ag
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	cM = em
	ep = en
	A = eo
	goto ag
cX:
	*(*int32)(unsafe.Add(a, uint32(ab))) = i7 + 1
	i9 = 0
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	el = s8
	em = i9
	en = i9
	eo = ab
	goto aU
cW:
	ek = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	if ek == 0 {
		fp = ej
		fq = fP
		fr = w
		goto y
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(s7)+112))
	if i8 != 0 {
		el = ab
		em = i8
		en = -1
		eo = ek
		goto aU
	}
	t = 0
	au = ej
	av = fP
	aw = t
	ax = t
	ay = t
	az = t
	aA = t
	aB = t
	aC = t
	aD = t
	aE = t
	aF = t
	aG = t
	aH = t
	aI = t
	aJ = t
	aK = t
	aL = t
	aM = t
	aN = ek
	aO = t
	aP = w
	goto i
A:
	jh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jh {
		goto aV
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ji
	if ji != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aV:
	if T == 0 {
		goto al
	}
	jj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jj {
		goto al
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jk
	if jk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	if S == 0 {
		aQ = b
		aR = w
		goto c
	}
	jl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jl {
		aQ = b
		aR = w
		goto c
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jm
	if jm != 0 {
		aQ = b
		aR = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aQ = b
	aR = w
	goto c
cZ:
	fU = m.T0[cM].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fU
	if fU != 0 {
		an = fU
		jn = bH
		goto c1
	}
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg == 0 {
		goto A
	}
	tc = m.G15
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = Fn2093(m, jg, td)
	a = m.M
	if te != 0 {
		goto dk
	}
	at = 0
	goto d
aM:
	*(*int32)(unsafe.Add(a, uint32(fT))) = jf + 1
	eq = fT
	goto aN
c0:
	if jc <= bH {
		goto A
	}
	fS = *(*int32)(unsafe.Add(a, uint32(A+16+bH<<2)))
	je = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < je {
		eq = fS
		goto aN
	}
	fT = fS
	jf = je
	goto aM
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aW:
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
	bI = jQ
	x = jS
	cT = jT
	goto B
c5:
	jO = jB + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = jO
	jP = b + 172
	if jO != 0 {
		bI = cQ
		x = cR
		cT = jP
		goto B
	}
	jQ = cQ
	jR = fZ
	jS = cR
	jT = jP
	goto aW
c3:
	jC = m.Env.PyObject_GetIter(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jC
	if jC != 0 {
		goto dl
	}
	at = 0
	goto d
aP:
	*(*int32)(unsafe.Add(a, uint32(fY))) = jA + 1
	cQ = jz
	cR = fY
	goto aQ
dm:
	cP = *(*int32)(unsafe.Add(a, uint32(an)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cP
	jx = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jx {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = jx + 1
dn:
	fX = *(*int32)(unsafe.Add(a, uint32(an)+20))
	jy = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741824 <= jy {
		cQ = cP
		cR = fX
		goto aQ
	}
	jz = cP
	fY = fX
	jA = jy
	goto aP
aO:
	if cO < 3 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ti = m.G1
	tj = m.G34
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	tl = m.Env.PyErr_Format(m, tk, ti+107363, b)
	a = m.M
	at = 0
	goto d
c2:
	ju = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if ju == 2 {
		goto dm
	}
	cO = ju
	goto aO
do:
	fW = 0
	if cO < fW {
		at = fW
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	jv = m.G1
	if cO == 1 {
		goto dp
	}
	jw = 29282
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jv + jw
	tm = m.G34
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = m.Env.PyErr_Format(m, tn, jv+56102, b+16)
	a = m.M
	at = fW
	goto d
dp:
	jw = 107899
	goto dq
dl:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jD = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < jD {
		goto aX
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = jE
	if jE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
aX:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f1
	jF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tp = *(*int32)(unsafe.Add(a, uint32(jF)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(tp)+112))
	b9 = m.T0[f2].(func(*base.Module, int32) int32)(m, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b9
	if b9 == f1 {
		jG = f1
		goto dr
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cS = m.T0[f2].(func(*base.Module, int32) int32)(m, tq)
	a = m.M
	if cS != 0 {
		goto ds
	}
	jG = 1
dr:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jH = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < jH {
		goto aY
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = jI
	if jI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
aY:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f4
	tr = Fn2165(m)
	a = m.M
	if tr != 0 {
		at = f4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jG
	jJ = m.G1
	if b9 != 0 {
		goto dt
	}
	jK = 29282
du:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jJ + jK
	ts = m.G34
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = m.Env.PyErr_Format(m, tt, jJ+56102, b+32)
	a = m.M
	at = f4
	goto d
ds:
	tv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tw = m.T0[f2].(func(*base.Module, int32) int32)(m, tv)
	a = m.M
	tx = Fn2166(m, tw, 2)
	a = m.M
	if 0 <= tx {
		goto dv
	}
	at = cS
	goto d
dt:
	jK = 107899
	goto du
dv:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jL = *(*int32)(unsafe.Add(a, uint32(f5)))
	if !(jL <= 1073741823) {
		bI = b9
		x = cS
		cT = b + 164
		goto B
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = jM
	jN = b + 164
	if jM == 0 {
		jQ = b9
		jR = f5
		jS = cS
		jT = jN
		goto aW
	}
	bI = b9
	x = cS
	cT = jN
	goto B
c6:
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 == 0 {
		goto aZ
	}
	tA = m.G20
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = m.Env.PyErr_GivenExceptionMatches(m, j2, tB)
	a = m.M
	if tC != 0 {
		goto dw
	}
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j3
	bm = 81
	bn = j3
	goto e
aZ:
	f7 = Fn2074(m, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f7
	if f7 != 0 {
		bJ = f7
		goto c8
	}
	bm = 81
	bn = 0
	goto e
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
c9:
	tG = m.Env.PyObject_GetAttr(m, bJ, j4)
	a = m.M
	f8 = tG
	goto da
db:
	ga = m.Env.PyObject_Str(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ga
	if ga == 0 {
		bm = ca
		bn = f9
		goto e
	}
	cV = ga
	goto dd
de:
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	j9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < j9 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = j9 + 1
dx:
	ka = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < ka {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = ka + 1
dy:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gc
	ge = 3
	gf = b + 140
	kb = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < kb {
		aS = cW
		er = gf
		es = ge
		goto aj
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = kc
	if kc != 0 {
		aS = cW
		er = gf
		es = ge
		goto aj
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	aS = cW
	er = gf
	es = ge
	goto aj
df:
	kk = m.Env.PyObject_Str(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kk
	if kk == 0 {
		bm = ca
		bn = cb
		goto e
	}
	goto dh
di:
	tU = m.Env.PyList_Append(m, w, ao)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < km {
		goto a0
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kn
	if kn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a0:
	if tU != 0 {
		bm = ca
		bn = cb
		goto e
	}
	goto dj
cL:
	kq = m.Env.PyErr_Occurred(m)
	a = m.M
	if kq == 0 {
		goto a1
	}
	tX = m.G20
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = m.Env.PyErr_GivenExceptionMatches(m, kq, tY)
	a = m.M
	if tZ != 0 {
		goto dz
	}
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gj
	bj = gj
	bk = 84
	bl = gj
	goto h
a1:
	gk = Fn2074(m, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gk
	if gk != 0 {
		bK = gk
		goto cN
	}
	bj = g
	bk = 84
	bl = 0
	goto h
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cO:
	t3 = m.Env.PyObject_GetAttr(m, bK, kr)
	a = m.M
	gl = t3
	goto cP
cS:
	t7 = m.G26
	if ac == t7 {
		goto a2
	}
	t8 = m.G14
	if ac == t8 {
		goto a2
	}
	t9 = m.G5
	if ac != t9 {
		goto dA
	}
a2:
	ua = m.G26
	kI = base.B2i32(ac == ua)
dB:
	kJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kJ {
		goto a3
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kK
	if kK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a3:
	if kI != 0 {
		goto dC
	}
	cZ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cZ != 0 {
		goto dD
	}
	bj = gt
	bk = 85
	bl = 0
	goto h
cR:
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kw {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = kw + 1
dE:
	kx = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < kx {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = kx + 1
dF:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gn
	gq = 2
	gr = b + 140
	ky = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ky {
		aT = cY
		et = gr
		eu = gq
		goto ae
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = kz
	if kz != 0 {
		aT = cY
		et = gr
		eu = gq
		goto ae
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
	aT = cY
	et = gr
	eu = gq
	goto ae
dA:
	kF = 0
	kG = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if kF <= kG {
		kI = kG
		goto dB
	}
	kH = 0
	dK = 84
	dL = kH
	dM = kH
	dN = kF
	dO = ac
	goto p
dC:
	kN = 0
	c = m.Env.PyList_New(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	if c != 0 {
		goto dG
	}
	bj = 0
	bk = 89
	bl = kN
	goto h
dD:
	kL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kL {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kL + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(cZ)+16)) = l0
	ub = m.G5
	kM = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < kM {
		goto dI
	}
	uc = m.G5
	*(*int32)(unsafe.Add(a, uint32(uc))) = kM + 1
dI:
	ud = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ)+20)) = ud
	gu = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gu
	if gu == 0 {
		fp = 0
		fq = 85
		fr = cZ
		goto y
	}
	ue = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	*(*int32)(unsafe.Add(a, uint32(ue))) = cZ
	uf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aQ = b
	aR = uf
	goto c
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	kO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kO {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kO + 1
dJ:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kP
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	gv = m.Env.PyObject_VectorcallMethod(m, uh, b+140, int32(-2147483647), kP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gv
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kQ {
		aU = gv
		goto a4
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kR
	if kR != 0 {
		aU = gv
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aU = ui
a4:
	kS = 90
	gw = 0
	if aU == gw {
		bj = c
		bk = kS
		bl = gw
		goto h
	}
	kT = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	uj = m.G11
	if kT == uj {
		goto dK
	}
	uk = m.G13
	if kT != uk {
		goto dL
	}
dK:
	kU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kU {
		kV = 0
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = kU + 1
	kV = 0
dM:
	kX = 0
	gx = kV
	B = aU
dN:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kY = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < kY {
		goto a5
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = kZ
	if kZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
a5:
	k0 = b + 144
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bL
	n = bL
	h = bL
	k = bL
	C = bL
	D = bL
	l = bL
	bM = kX
dO:
	if gx != 0 {
		goto dP
	}
	um = *(*int32)(unsafe.Add(a, uint32(B)+4))
	un = m.G11
	k1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if um != un {
		goto dQ
	}
	if k1 <= bM {
		goto C
	}
	uo = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(uo+bM<<2)))
	k2 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if k2 < 1073741824 {
		k4 = k2
		gB = gz
		goto a6
	}
	ew = gz
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ew
	p1 = bM + 1
	be = ew
dR:
	if n == 0 {
		goto am
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p2 {
		goto am
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = p3
	if p3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	p4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p4
	p5 = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[1])))
	iD = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[2])))
	yD = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	dp = m.Env.X_PyDict_GetItem_KnownHash(m, yC, iD, yD)
	a = m.M
	if dp == p4 {
		goto dS
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < p6 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = p6 + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dp
	b2 = dp
dU:
	yH = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[7])))
	yI = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(yI)+72))
	if qa == 0 {
		goto dV
	}
	yJ = m.T0[qa].(func(*base.Module, int32, int32) int32)(m, b2, p9)
	a = m.M
	iF = yJ
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iF
	qb = 91
	if iF != 0 {
		goto dX
	}
	dP = c
	dQ = qb
	dR = be
	dS = h
	dT = k
	dU = C
	dV = D
	dW = l
	dX = 0
	dY = B
	goto n
dL:
	ev = m.Env.PyObject_GetIter(m, aU)
	a = m.M
	if ev == 0 {
		bj = c
		bk = kS
		bl = gw
		goto h
	}
	ul = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(ul)+112))
	if kW != 0 {
		kX = -1
		gx = kW
		B = ev
		goto dN
	}
	fp = c
	fq = 90
	fr = ev
	goto y
q:
	cp = c
	cq = dr
	cr = be
	cs = j
	ct = ds
	cu = dt
	cv = du
	cw = dv
	cx = dw
	cy = dx
	cz = dy
	cA = dz
	cB = dA
	cC = dB
	cD = dC
	cE = dD
	cF = dE
	cG = dF
	cH = dG
	cI = dH
	cJ = dI
	cK = B
	goto o
D:
	Y = 0
	dr = fg
	ds = fh
	dt = bg
	du = aq
	dv = aj
	dw = Y
	dx = Y
	dy = Y
	dz = Y
	dA = Y
	dB = Y
	dC = Y
	dD = Y
	dE = Y
	dF = Y
	dG = Y
	dH = fi
	dI = fj
	goto q
E:
	fg = ff
	fh = z
	fi = 0
	fj = iO
	goto D
a8:
	fg = rn
	fh = z
	fi = ro
	fj = 0
	goto D
a9:
	R = 0
	dr = 102
	ds = z
	dt = bi
	du = aq
	dv = aj
	dw = R
	dx = R
	dy = R
	dz = R
	dA = R
	dB = R
	dC = R
	dD = R
	dE = R
	dF = R
	dG = R
	dH = R
	dI = rm
	goto q
dY:
	Q = 0
	dr = 104
	ds = z
	dt = bi
	du = b3
	dv = as
	dw = Q
	dx = Q
	dy = Q
	dz = Q
	dA = Q
	dB = Q
	dC = Q
	dD = Q
	dE = Q
	dF = Q
	dG = Q
	dH = Q
	dI = iY
	goto q
C:
	k6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < k6 {
		goto ba
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = k7
	if k7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ba:
	k8 = 0
	e = m.Env.PyList_New(m, k8)
	a = m.M
	if e != 0 {
		goto dZ
	}
	rp = c
	rq = 107
	rr = n
	rs = h
	rt = k
	ru = C
	rv = D
	rw = l
	rx = 0
	ry = k8
	goto cI
dP:
	gC = m.T0[gx].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gC
	if gC != 0 {
		p1 = bM
		be = gC
		goto dR
	}
	k5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k5 == 0 {
		goto C
	}
	up = m.G15
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	ur = Fn2093(m, k5, uq)
	a = m.M
	if ur != 0 {
		goto d0
	}
	rS = c
	rT = 90
	rU = n
	rV = h
	rW = k
	rX = C
	rY = D
	rZ = l
	r0 = B
	goto aI
a6:
	*(*int32)(unsafe.Add(a, uint32(gB))) = k4 + 1
	ew = gB
	goto a7
dQ:
	if k1 <= bM {
		goto C
	}
	gA = *(*int32)(unsafe.Add(a, uint32(B+16+bM<<2)))
	k3 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < k3 {
		ew = gA
		goto a7
	}
	k4 = k3
	gB = gA
	goto a6
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
dZ:
	us = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[8])))
	k9 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < k9 {
		gE = gD
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = k9 + 1
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[8])))
	gE = uu
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	la = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < la {
		ex = c
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = la + 1
	uv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ex = uv
d2:
	uw = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	if 1 <= uw {
		goto d3
	}
	lb = 0
	F = lb
	G = lb
	eE = ex
	eF = gE
d4:
	mv = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < mv {
		goto bb
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = mw
	if mw != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	mx = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < mx {
		goto bc
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = my
	if my != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bc:
	mz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mz {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mz + 1
d5:
	gY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= gY {
		goto d6
	}
	H = 0
bd:
	mD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mD {
		goto be
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mE
	if mE != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
be:
	mF = 0
	i = m.Env.PyList_New(m, mF)
	a = m.M
	if i != 0 {
		goto d7
	}
	rz = c
	rA = 117
	rB = n
	rC = h
	rD = k
	rE = C
	rF = D
	rG = l
	rH = e
	rI = F
	rJ = G
	rK = H
	rL = 0
	rM = mF
	goto cJ
F:
	bd = 0
	cp = c
	cq = e4
	cr = n
	cs = h
	ct = k
	cu = C
	cv = D
	cw = l
	cx = e
	cy = d
	cz = aV
	cA = bd
	cB = bd
	cC = bd
	cD = bd
	cE = bd
	cF = bd
	cG = bd
	cH = bd
	cI = e5
	cJ = e6
	cK = gN
	goto o
a:
	e4 = ah
	e5 = 0
	e6 = ai
	goto F
bf:
	e4 = U
	e5 = p0
	e6 = 0
	goto F
d3:
	ey = 0
	gF = ey
	gG = ey
	gI = ey
	gJ = ey
	gK = ex
	gL = gE
	c0 = gF
	c1 = gG
	gH = gI
	lc = gJ
	ld = gK
	d = gL
d8:
	ux = *(*int32)(unsafe.Add(a, uint32(ld)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ux+gH)))
	le = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < le {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = le + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aV
	if c1 == 0 {
		goto an
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < lf {
		goto an
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = lg
	if lg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lh {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lh + 1
ea:
	if c0 == 0 {
		goto ao
	}
	li = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < li {
		goto ao
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = lj
	if lj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ao:
	lk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uy = m.G27
	uz = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[9])))
	if lk != uy {
		goto eb
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gM&1 == 0 {
		goto ec
	}
	ll = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ll {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ll + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c2
ee:
	lq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lq {
		goto bg
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lr
	if lr != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bg:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gO
	U = 109
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[9])))
	ls = Fn2167(m, d, uK)
	a = m.M
	if ls < gO {
		ah = U
		ai = gO
		goto a
	}
	if ls == 0 {
		goto r
	}
	c3 = 0
	aX = Fn2168(m, aV, 1, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	if aX == c3 {
		ah = U
		ai = c3
		goto a
	}
	uL = m.G26
	if aX == uL {
		goto bh
	}
	uM = m.G14
	if aX == uM {
		goto bh
	}
	uN = m.G5
	if aX != uN {
		goto ef
	}
bh:
	uO = m.G26
	ez = aX
	lv = base.B2i32(aX != uO)
eg:
	lw = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < lw {
		goto bi
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = lx
	if lx != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if lv != 0 {
		goto r
	}
	ly = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uQ = m.G27
	uR = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[10])))
	if ly != uQ {
		goto eh
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gP&1 == 0 {
		goto ei
	}
	uS = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	ad = uS
s:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ad
	if ad == 0 {
		ah = U
		ai = c3
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+52))
	lG = *(*int32)(unsafe.Add(a, uint32(lE)+56))
	if lG == 0 {
		goto bj
	}
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+4))
	if lH == 0 {
		goto bj
	}
	u2 = m.T0[lH].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	aY = u2
bk:
	if aY == 0 {
		ah = U
		ai = c3
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lI = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < lI {
		goto bl
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = lJ
	if lJ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
bl:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eA
	lK = Fn2168(m, aY, 1, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lK
	if lK == eA {
		e4 = U
		e5 = aY
		e6 = eA
		goto F
	}
	lL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lL {
		goto bm
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lM
	if lM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bm:
	u6 = m.G26
	cd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u6 == cd {
		goto bn
	}
	u7 = m.G14
	if cd == u7 {
		goto bn
	}
	u8 = m.G5
	if cd != u8 {
		goto ej
	}
bn:
	u9 = m.G26
	eB = cd
	lP = base.B2i32(cd != u9)
ek:
	lQ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < lQ {
		goto bo
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = lR
	if lR != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if lP != 0 {
		goto r
	}
	lS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vb = m.G27
	vc = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[9])))
	if lS != vb {
		goto el
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gR&1 == 0 {
		goto em
	}
	vd = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	E = vd
t:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = E
	gS = 0
	if E == gS {
		ah = U
		ai = gS
		goto a
	}
	lY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+52))
	l1 = *(*int32)(unsafe.Add(a, uint32(lY)+56))
	if l1 == 0 {
		goto bp
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == 0 {
		goto bp
	}
	vn = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	aZ = vn
bq:
	if aZ == 0 {
		ah = U
		ai = gS
		goto a
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < l3 {
		goto br
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = l4
	if l4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
br:
	gT = 0
	V = Fn2168(m, aZ, gT, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	if V != 0 {
		goto en
	}
	e4 = U
	e5 = gT
	e6 = aZ
	goto F
eo:
	F = d
	G = aV
	eE = gX
	eF = gN
	goto d4
u:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cc
	if cc != 0 {
		goto ee
	}
	aW = 0
	fs = c
	ft = 108
	fu = n
	fv = h
	fw = k
	fx = C
	fy = D
	fz = l
	fA = e
	fB = d
	fC = aV
	fD = aW
	fE = aW
	fF = aW
	fG = aW
	fH = aW
	fI = aW
	fJ = aW
	fK = aW
	fL = d
	goto x
ep:
	lo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if lm != 0 {
		goto eq
	}
	lp = lo
er:
	uI = m.Env.PyLong_FromLong(m, lp+1)
	a = m.M
	cc = uI
	goto u
eb:
	uF = m.G25
	if lk != uF {
		goto es
	}
	z5 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	uG = m.Env.PyFloat_FromDouble(m, base.F64_add(z5, float64(1)))
	a = m.M
	cc = uG
	goto u
ec:
	lm = gM & 2
	ln = int32(uint32(gM) >> 3)
	if ln == 1 {
		goto ep
	}
	if ln != 2 {
		goto et
	}
	zX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	zY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	sP = zX<<30 | zY
	if lm != 0 {
		goto eu
	}
	sQ = sP
ev:
	uA = m.Env.PyLong_FromLongLong(m, sQ+1)
	a = m.M
	cc = uA
	goto u
et:
	uB = m.G27
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+48))
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = m.T0[uD].(func(*base.Module, int32, int32) int32)(m, d, c2)
	a = m.M
	cc = uE
	goto u
eu:
	sQ = 0 - sP
	goto ev
es:
	uH = m.Env.PyNumber_Add(m, d, c2)
	a = m.M
	cc = uH
	goto u
eq:
	lp = 0 - lo
	goto er
r:
	mu = lc + 1
	gX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vN = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	if mu < vN {
		gF = d
		gG = aV
		gI = gH + 4
		gJ = mu
		gK = gX
		gL = gN
		c0 = gF
		c1 = gG
		gH = gI
		lc = gJ
		ld = gK
		d = gL
		goto d8
	}
	goto eo
ef:
	lt = 0
	lu = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if lu < lt {
		p0 = lt
		goto bf
	}
	uP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ez = uP
	lv = base.B2i32(lu == 0)
	goto eg
ew:
	lC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if lA != 0 {
		goto ex
	}
	lD = lC
ey:
	u1 = m.Env.PyLong_FromLong(m, lD+-2)
	a = m.M
	ad = u1
	goto s
eh:
	uY = m.G25
	if ly != uY {
		goto ez
	}
	z6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	uZ = m.Env.PyFloat_FromDouble(m, base.F64_add(z6, float64(-2)))
	a = m.M
	ad = uZ
	goto s
ei:
	lA = gP & 2
	lB = int32(uint32(gP) >> 3)
	if lB == 1 {
		goto ew
	}
	if lB != 2 {
		goto eA
	}
	zZ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	z0 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	sR = zZ<<30 | z0
	if lA != 0 {
		goto eB
	}
	sS = sR
eC:
	uT = m.Env.PyLong_FromLongLong(m, sS+-2)
	a = m.M
	ad = uT
	goto s
eA:
	uU = m.G27
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+48))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+4))
	uX = m.T0[uW].(func(*base.Module, int32, int32) int32)(m, d, lz)
	a = m.M
	ad = uX
	goto s
eB:
	sS = 0 - sR
	goto eC
ez:
	u0 = m.Env.PyNumber_Subtract(m, d, lz)
	a = m.M
	ad = u0
	goto s
ex:
	lD = 0 - lC
	goto ey
bj:
	if lF == 0 {
		goto eD
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(lF)+12))
	if u3 != 0 {
		u4 = Fn2169(m, c, ad)
		a = m.M
		aY = u4
		goto bk
	}
eD:
	u5 = Fn2170(m, c, ad)
	a = m.M
	aY = u5
	goto bk
ej:
	lN = 0
	lO = m.Env.PyObject_IsTrue(m, cd)
	a = m.M
	if lO < lN {
		ah = U
		ai = lN
		goto a
	}
	va = *(*int32)(unsafe.Add(a, uint32(b)+172))
	eB = va
	lP = base.B2i32(lO == 0)
	goto ek
eE:
	lW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if lU != 0 {
		goto eF
	}
	lX = lW
eG:
	vm = m.Env.PyLong_FromLong(m, lX+-1)
	a = m.M
	E = vm
	goto t
el:
	vj = m.G25
	if lS != vj {
		goto eH
	}
	z7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	vk = m.Env.PyFloat_FromDouble(m, base.F64_add(z7, float64(-1)))
	a = m.M
	E = vk
	goto t
em:
	lU = gR & 2
	lV = int32(uint32(gR) >> 3)
	if lV == 1 {
		goto eE
	}
	if lV != 2 {
		goto eI
	}
	z1 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	z2 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	sT = z1<<30 | z2
	if lU != 0 {
		goto eJ
	}
	sU = sT
eK:
	ve = m.Env.PyLong_FromLongLong(m, sU+-1)
	a = m.M
	E = ve
	goto t
eI:
	vf = m.G27
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+48))
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+4))
	vi = m.T0[vh].(func(*base.Module, int32, int32) int32)(m, d, lT)
	a = m.M
	E = vi
	goto t
eJ:
	sU = 0 - sT
	goto eK
eH:
	vl = m.Env.PyNumber_Subtract(m, d, lT)
	a = m.M
	E = vl
	goto t
eF:
	lX = 0 - lW
	goto eG
bp:
	if lZ == 0 {
		goto eL
	}
	vo = *(*int32)(unsafe.Add(a, uint32(lZ)+12))
	if vo != 0 {
		vp = Fn2169(m, c, E)
		a = m.M
		aZ = vp
		goto bq
	}
eL:
	vq = Fn2170(m, c, E)
	a = m.M
	aZ = vq
	goto bq
en:
	l5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < l5 {
		goto bs
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l6
	if l6 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bs:
	l7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l7 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = l7 + 1
eM:
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l8
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	l9 = m.Env.PyObject_VectorcallMethod(m, vs, b+140, int32(-2147483647), l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ma {
		a0 = l9
		goto eN
	}
	gU = ma + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gU
	if gU != 0 {
		mc = gU
		goto eO
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mb {
		goto bt
	}
	mc = mb
eO:
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = md
	if md != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bt:
	vt = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a0 = vt
eN:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c4
	if a0 == c4 {
		ah = U
		ai = c4
		goto a
	}
	vu = m.G26
	if a0 == vu {
		goto bu
	}
	vv = m.G14
	if a0 == vv {
		goto bu
	}
	vw = m.G5
	if a0 != vw {
		goto eP
	}
bu:
	vx = m.G26
	eC = a0
	mg = base.B2i32(a0 != vx)
eQ:
	mh = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < mh {
		goto bv
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = mi
	if mi != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if mg != 0 {
		goto r
	}
	mj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vz = m.G27
	vA = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[9])))
	if mj != vz {
		goto eR
	}
	gV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gV&1 == 0 {
		goto eS
	}
	vB = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	W = vB
v:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
	mp = 110
	if W == 0 {
		ah = mp
		ai = c4
		goto a
	}
	mq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if mq <= eD {
		goto bw
	}
	if eD <= mq>>1 {
		goto bw
	}
	mr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mr {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = mr + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eD + 1
	vL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(vL+eD<<2))) = W
eU:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ms = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < ms {
		goto bx
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = mt
	if mt != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto r
eP:
	me = 0
	mf = m.Env.PyObject_IsTrue(m, a0)
	a = m.M
	if mf < me {
		p0 = me
		goto bf
	}
	vy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	eC = vy
	mg = base.B2i32(mf == 0)
	goto eQ
eV:
	mn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ml != 0 {
		goto eW
	}
	mo = mn
eX:
	vK = m.Env.PyLong_FromLong(m, mo+-1)
	a = m.M
	W = vK
	goto v
eR:
	vH = m.G25
	if mj != vH {
		goto eY
	}
	z8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	vI = m.Env.PyFloat_FromDouble(m, base.F64_add(z8, float64(-1)))
	a = m.M
	W = vI
	goto v
eS:
	ml = gV & 2
	mm = int32(uint32(gV) >> 3)
	if mm == 1 {
		goto eV
	}
	if mm != 2 {
		goto eZ
	}
	z3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	z4 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	sV = z3<<30 | z4
	if ml != 0 {
		goto e0
	}
	sW = sV
e1:
	vC = m.Env.PyLong_FromLongLong(m, sW+-1)
	a = m.M
	W = vC
	goto v
eZ:
	vD = m.G27
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+48))
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+4))
	vG = m.T0[vF].(func(*base.Module, int32, int32) int32)(m, d, mk)
	a = m.M
	W = vG
	goto v
e0:
	sW = 0 - sV
	goto e1
eY:
	vJ = m.Env.PyNumber_Subtract(m, d, mk)
	a = m.M
	W = vJ
	goto v
eW:
	mo = 0 - mn
	goto eX
bw:
	vM = m.Env.PyList_Append(m, e, W)
	a = m.M
	if vM == -1 {
		ah = mp
		ai = c4
		goto a
	}
	goto eU
d6:
	eG = gY
	ce = 0
	gZ = gY<<2 + -4
e2:
	vO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eG <= vO {
		goto e3
	}
	H = ce
	goto bd
e4:
	cf = 0
	fs = c
	ft = 112
	fu = n
	fv = h
	fw = k
	fx = C
	fy = D
	fz = l
	fA = e
	fB = F
	fC = G
	fD = bN
	fE = g0
	fF = cf
	fG = cf
	fH = cf
	fI = cf
	fJ = cf
	fK = cf
	fL = e
	goto x
e3:
	vP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(vP+gZ)))
	mA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < mA {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = mA + 1
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	if ce == 0 {
		goto ap
	}
	mB = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < mB {
		goto ap
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = mC
	if mC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ap:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g0
	vQ = m.Env.PyObject_DelItem(m, c, bN)
	a = m.M
	if vQ < g0 {
		goto e4
	}
	if eG < 2 {
		H = bN
		goto bd
	}
	eG = eG + -1
	ce = bN
	gZ = gZ + -4
	goto e2
d7:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g1 {
		mH = g1
		goto e6
	}
	mG = g1 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = mG
	mH = mG
e6:
	vR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= vR {
		goto e7
	}
	g2 = 0
	eT = C
	a7 = D
	a8 = g2
	eU = g2
	h8 = mH
	a9 = g2
e8:
	if 1073741823 < h8 {
		goto by
	}
	oN = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oN
	if oN != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
by:
	h9 = 0
	L = m.Env.PyList_New(m, h9)
	a = m.M
	if L != 0 {
		goto e9
	}
	eV = 0
	bo = c
	bp = 139
	bq = n
	br = h
	bs = k
	bt = eT
	bu = a7
	bv = l
	bw = e
	bx = F
	by = G
	bz = H
	bA = i
	bB = a8
	bC = eU
	bD = a9
	bE = eV
	bF = eV
	bG = eV
	Z = h9
	aa = eV
	goto g
w:
	pZ = 0
	fs = c
	ft = dj
	fu = n
	fv = h
	fw = k
	fx = dk
	fy = dl
	fz = l
	fA = e
	fB = F
	fC = G
	fD = H
	fE = i
	fF = dm
	fG = dn
	fH = bR
	fI = do
	fJ = pZ
	fK = pZ
	fL = c
	goto x
k:
	dj = cm
	dk = bO
	dl = bP
	dm = bQ
	dn = p
	do = cn
	goto w
aq:
	pW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pW {
		goto bz
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pX
	if pX != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bz:
	pY = 0
	yx = Fn2165(m)
	a = m.M
	if yx != 0 {
		cm = eH
		cn = pY
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iC
	yy = m.G1
	yz = m.G34
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = m.Env.PyErr_Format(m, yA, yy+56102, b+128)
	a = m.M
	cm = eH
	cn = pY
	goto k
bA:
	dj = 124
	dk = q
	dl = f
	dm = u
	dn = cg
	do = hq
	goto w
e7:
	c5 = 0
	bO = C
	bP = D
	bQ = c5
	p = c5
	mI = c5
	g3 = c5
	bR = c5
fa:
	vS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(vS+g3)))
	mJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mJ {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = mJ + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	mK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	vT = m.G13
	if mK == vT {
		goto fc
	}
	vU = m.G11
	if mK != vU {
		goto fd
	}
	mL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if mL != 3 {
		c6 = mL
		goto bB
	}
	mM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(mM)))
	mN = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < mN {
		g5 = mM
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = mN + 1
	vV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	g5 = vV
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g4
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < mO {
		mP = g5
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = mO + 1
	vW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	mP = vW
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(mP)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(g7)))
	if mQ <= 1073741823 {
		hc = g7
		mY = mQ
		goto bC
	}
	hd = g7
bD:
	he = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mZ = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < mZ {
		goto bE
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = m0
	if m0 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	q = hd
ar:
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bQ == 0 {
		goto as
	}
	na = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < na {
		goto as
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = nb
	if nb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
as:
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nc
	f = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bP == nc {
		goto at
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < nd {
		goto at
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ne
	if ne != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
at:
	nf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nf
	if bO == nf {
		goto au
	}
	ng = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ng {
		goto au
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = nh
	if nh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
au:
	wa = m.G5
	if f != wa {
		goto fg
	}
	hg = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hg
	ni = 121
	nj = 0
	wb = m.G5
	if hg != 0 {
		goto fh
	}
	dj = ni
	dk = q
	dl = wb
	dm = u
	dn = p
	do = nj
	goto w
fi:
	xM = *(*int32)(unsafe.Add(a, uint32(c)))
	eT = q
	a7 = f
	a8 = eQ
	eU = eR
	h8 = xM
	a9 = eS
	goto e8
fd:
	eH = 118
	J = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if J != 0 {
		goto fj
	}
	cm = eH
	cn = 0
	goto k
bC:
	*(*int32)(unsafe.Add(a, uint32(hc))) = mY + 1
	hd = hc
	goto bD
fk:
	g9 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g9
	mV = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < mV {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = mV + 1
fl:
	ha = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ha
	mW = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < mW {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = mW + 1
fm:
	hb = *(*int32)(unsafe.Add(a, uint32(I)+24))
	mX = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741824 <= mX {
		hd = hb
		goto bD
	}
	hc = hb
	mY = mX
	goto bC
bB:
	if c6 < 4 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	vX = m.G1
	vY = m.G34
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	v0 = m.Env.PyErr_Format(m, vZ, vX+107363, b+96)
	a = m.M
	cm = 118
	cn = 0
	goto k
fc:
	mR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if mR == 3 {
		goto fk
	}
	c6 = mR
	goto bB
fn:
	g8 = 0
	mS = 118
	if c6 < g8 {
		cm = mS
		cn = g8
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c6
	mT = m.G1
	if c6 == 1 {
		goto fo
	}
	mU = 29282
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mT + mU
	v1 = m.G34
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	v3 = m.Env.PyErr_Format(m, v2, mT+56102, b+112)
	a = m.M
	cm = mS
	cn = g8
	goto k
fo:
	mU = 107899
	goto fp
fj:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	m1 = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < m1 {
		goto bF
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = m2
	if m2 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
bF:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = m3
	v4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(v4)+112))
	m4 = m.T0[eI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = m4
	v5 = m.G1
	if m4 == 0 {
		iB = m3
		iC = v5 + 29282
		goto aq
	}
	m5 = m.T0[eI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = m5
	v6 = m.G1
	if m5 == 0 {
		iB = 1
		iC = v6 + 107899
		goto aq
	}
	v7 = m.G1
	c7 = m.T0[eI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if c7 == 0 {
		iB = 2
		iC = v7 + 29282
		goto aq
	}
	m6 = 0
	v8 = m.T0[eI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	v9 = Fn2166(m, v8, 3)
	a = m.M
	if !(m6 <= v9) {
		m7 = 0
		au = c
		av = eH
		aw = n
		ax = h
		ay = k
		az = bO
		aA = bP
		aB = l
		aC = e
		aD = F
		aE = G
		aF = H
		aG = i
		aH = bQ
		aI = p
		aJ = bR
		aK = m6
		aL = m7
		aM = m7
		aN = c7
		aO = J
		aP = c
		goto i
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < m8 {
		q = c7
		goto ar
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = m9
	if m9 != 0 {
		q = c7
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = c7
	goto ar
av:
	*(*int32)(unsafe.Add(a, uint32(h7))) = 0
	oM = mI + 1
	xL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oM < xL {
		bO = q
		bP = f
		bQ = eQ
		p = eR
		mI = oM
		g3 = g3 + 4
		bR = eS
		goto fa
	}
	goto fi
fg:
	wg = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[12])))
	if f == no {
		goto fq
	}
	wh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wi = m.G33
	if wh != wi {
		goto fr
	}
	wj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if wj != 1 {
		goto fs
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hk = c8 & 32
	np = int32(uint32(c8)>>2) & 7
	if np == 1 {
		goto ft
	}
	if np != 2 {
		goto fu
	}
	if hk == 0 {
		goto fv
	}
	if c8&64 != 0 {
		goto fw
	}
	nq = 28
fx:
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(f+nq))))
	c9 = wk
G:
	if c9 == 113 {
		nu = 1
		goto fy
	}
fs:
	nu = 0
fy:
	nx = nu
fz:
	if nx == 0 {
		goto fA
	}
fq:
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[13])))
	a1 = Fn2062(m, wu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a1
	hl = 123
	hm = 0
	if a1 == hm {
		a3 = hl
		a4 = hm
		goto f
	}
	wv = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[14])))
	ww = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(ww)+72))
	if nz == 0 {
		goto fB
	}
	wx = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, a1, ny)
	a = m.M
	hn = wx
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hn
	if hn == 0 {
		a3 = hl
		a4 = hm
		goto f
	}
	nA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < nA {
		goto bG
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nB
	if nB != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nC = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < nC {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = nC + 1
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eJ
	wz = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[15])))
	wB = m.Env.PyObject_VectorcallMethod(m, wA, b+140, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = wB
	Fn2049(m, eJ)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nD = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < nD {
		goto bH
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = nE
	if nE != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
bH:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hp
	cg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cg == hp {
		a3 = hl
		a4 = hp
		goto f
	}
	Fn2049(m, p)
	a = m.M
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hq
	hr = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hr
	if hr == hq {
		goto bA
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < nF {
		hs = hr
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = nF + 1
	wC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hs = wC
fE:
	*(*int32)(unsafe.Add(a, uint32(hs)+16)) = cg
	nG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nG {
		ht = hs
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = nG + 1
	wD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ht = wD
fF:
	*(*int32)(unsafe.Add(a, uint32(ht)+20)) = q
	wE = Fn2171(m, i, ht)
	a = m.M
	if wE == -1 {
		goto bA
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	nH = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < nH {
		goto bI
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = nI
	if nI != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
bI:
	eQ = u
	eR = cg
	h7 = b + 164
	eS = bR
	goto av
fh:
	nk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nk {
		hh = hg
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = nk + 1
	wc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hh = wc
fG:
	*(*int32)(unsafe.Add(a, uint32(hh)+16)) = u
	nl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nl {
		hi = hh
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = nl + 1
	wd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hi = wd
fH:
	*(*int32)(unsafe.Add(a, uint32(hi)+20)) = q
	we = Fn2171(m, i, hi)
	a = m.M
	wf = m.G5
	if we == -1 {
		dj = ni
		dk = q
		dl = wf
		dm = u
		dn = p
		do = nj
		goto w
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	nm = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < nm {
		goto bJ
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = nn
	if nn != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
bJ:
	eQ = u
	eR = p
	h7 = b + 164
	eS = bR
	goto av
aw:
	cp = c
	cq = hY
	cr = n
	cs = h
	ct = k
	cu = q
	cv = f
	cw = l
	cx = e
	cy = F
	cz = G
	cA = H
	cB = i
	cC = hZ
	cD = h0
	cE = h1
	cF = h2
	cG = h3
	cH = h4
	cI = h5
	cJ = h6
	cK = c
	goto o
bK:
	hX = 0
	hY = 126
	hZ = u
	h0 = p
	h1 = bR
	h2 = hX
	h3 = hX
	h4 = hX
	h5 = oK
	h6 = oL
	goto aw
bL:
	oK = 0
	oL = hw
	goto bK
bM:
	hW = 0
	hY = 128
	hZ = u
	h0 = p
	h1 = ch
	h2 = hW
	h3 = hW
	h4 = hW
	h5 = oI
	h6 = oJ
	goto aw
bN:
	oI = 0
	oJ = hw
	goto bM
bO:
	oI = hz
	oJ = 0
	goto bM
b:
	xI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	xK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn2180(m, ci, xI, xJ, xK)
	a = m.M
	hV = 0
	hY = ae
	hZ = eM
	h0 = af
	h1 = ch
	h2 = hV
	h3 = hV
	h4 = hV
	h5 = ag
	h6 = hw
	goto aw
ax:
	xr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2049(m, xr)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	Fn2049(m, hO)
	a = m.M
	Fn2049(m, hP)
	a = m.M
	Fn2049(m, bT)
	a = m.M
	xs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2049(m, xs)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(ci)+88))
	*(*int32)(unsafe.Add(a, uint32(ci)+88)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	if dc == bT {
		goto ay
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hQ
	oo = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < oo {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = oo + 1
fI:
	eP = *(*int32)(unsafe.Add(a, uint32(dc)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eP
	if eP == 0 {
		goto ay
	}
	op = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < op {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = op + 1
ay:
	oq = 131
	xt = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[16])))
	a5 = Fn2062(m, xu)
	a = m.M
	if a5 == 0 {
		ae = oq
		af = p
		ag = bT
		goto b
	}
	xv = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[17])))
	xw = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	os = *(*int32)(unsafe.Add(a, uint32(xw)+72))
	if os == 0 {
		goto fJ
	}
	xx = m.T0[os].(func(*base.Module, int32, int32) int32)(m, a5, or)
	a = m.M
	cj = xx
fK:
	if cj != 0 {
		goto fL
	}
	ae = oq
	af = p
	ag = a5
	goto b
f:
	dj = a3
	dk = q
	dl = f
	dm = u
	dn = p
	do = a4
	goto w
fA:
	wF = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[18])))
	if f == nJ {
		goto fM
	}
	wG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wH = m.G33
	if wG != wH {
		goto fN
	}
	wI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if wI != 1 {
		goto fO
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hv = da & 32
	nK = int32(uint32(da)>>2) & 7
	if nK == 1 {
		goto fP
	}
	if nK != 2 {
		goto fQ
	}
	if hv == 0 {
		goto fR
	}
	if da&64 != 0 {
		goto fS
	}
	nL = 28
fT:
	wJ = int32(*(*uint16)(unsafe.Add(a, uint32(f+nL))))
	db = wJ
H:
	if db == 98 {
		nP = 1
		goto fU
	}
fO:
	nP = 0
fU:
	nS = nP
fV:
	if nS == 0 {
		goto fW
	}
fM:
	hw = 0
	nT = m.Env.PyObject_Size(m, u)
	a = m.M
	if nT == -1 {
		goto bL
	}
	eK = m.Env.PyLong_FromSsize_t(m, nT&3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eK
	if eK == 0 {
		goto bL
	}
	wS = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	wT = m.G27
	if wS == wT {
		ch = eK
		goto bP
	}
	nU = 0
	wU = Fn2174(m, b+164)
	a = m.M
	if nU <= wU {
		goto fX
	}
	oK = nU
	oL = 0
	goto bK
fr:
	nv = 0
	ws = m.Env.PyObject_RichCompare(m, f, no, int32(2))
	a = m.M
	nw = Fn2173(m, ws)
	a = m.M
	if nv <= nw {
		nx = nw
		goto fz
	}
	a3 = 122
	a4 = nv
	goto f
fu:
	if hk == 0 {
		goto fY
	}
	if c8&64 != 0 {
		goto fZ
	}
	ns = 28
f0:
	nt = f + ns
f1:
	wr = *(*int32)(unsafe.Add(a, uint32(nt)))
	c9 = wr
	goto G
fv:
	wo = *(*int32)(unsafe.Add(a, uint32(f)+28))
	wp = int32(*(*uint16)(unsafe.Add(a, uint32(wo))))
	c9 = wp
	goto G
ft:
	if hk == 0 {
		goto f2
	}
	if c8&64 != 0 {
		goto f3
	}
	nr = 28
f4:
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(f+nr))))
	c9 = wl
	goto G
fw:
	nq = 20
	goto fx
f2:
	wm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(wm))))
	c9 = wn
	goto G
f3:
	nr = 20
	goto f4
fY:
	wq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	nt = wq
	goto f1
fZ:
	ns = 20
	goto f0
fB:
	wy = m.Env.PyObject_GetAttr(m, a1, ny)
	a = m.M
	hn = wy
	goto fC
fW:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hI
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[19])))
	hJ = m.Env.PyNumber_Add(m, xn, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hJ
	hK = 136
	if hJ == hI {
		a3 = hK
		a4 = hI
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hJ
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eO
	xo = m.G12
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = Fn2063(m, xp, b+144, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = xq
	Fn2049(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eO
	hL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oi = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < oi {
		goto bQ
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = oj
	if oj != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
bQ:
	ok = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ol == ok {
		a3 = hK
		a4 = eO
		goto f
	}
	hM = 0
	Fn2104(m, ol, hM, hM)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	om = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < om {
		goto bR
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = on
	if on != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	a3 = hK
	a4 = hM
	goto f
fN:
	nQ = 0
	wR = m.Env.PyObject_RichCompare(m, f, nJ, int32(2))
	a = m.M
	nR = Fn2173(m, wR)
	a = m.M
	if nQ <= nR {
		nS = nR
		goto fV
	}
	a3 = 125
	a4 = nQ
	goto f
fQ:
	if hv == 0 {
		goto f5
	}
	if da&64 != 0 {
		goto f6
	}
	nN = 28
f7:
	nO = f + nN
f8:
	wQ = *(*int32)(unsafe.Add(a, uint32(nO)))
	db = wQ
	goto H
fR:
	wN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(wN))))
	db = wO
	goto H
fP:
	if hv == 0 {
		goto f9
	}
	if da&64 != 0 {
		goto ga
	}
	nM = 28
gb:
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(f+nM))))
	db = wK
	goto H
fS:
	nL = 20
	goto fT
f9:
	wL = *(*int32)(unsafe.Add(a, uint32(f)+28))
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(wL))))
	db = wM
	goto H
ga:
	nM = 20
	goto gb
f5:
	wP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	nO = wP
	goto f8
f6:
	nN = 20
	goto f7
bP:
	Fn2049(m, bR)
	a = m.M
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nV
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+8)))
	if wW&1 == nV {
		goto gc
	}
	eM = u
gd:
	ci = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2178(m, ci, b+160, b+156, b+152)
	a = m.M
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[13])))
	a2 = Fn2062(m, w5)
	a = m.M
	if a2 != 0 {
		goto ge
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	hO = 0
	hP = w6
	goto ax
fX:
	wV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ch = wV
	goto bP
gc:
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[20])))
	eL = Fn2175(m, wY, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eL
	if eL == 0 {
		goto bN
	}
	wZ = m.G5
	if eL != wZ {
		goto gf
	}
	hx = 2147483647
bS:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+164))
	nX = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < nX {
		goto bT
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = nY
	if nY != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
bT:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hz
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[21])))
	hA = Fn2177(m, w2, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hA
	if hA == hz {
		goto bO
	}
	nZ = m.Env.PyNumber_InPlaceAdd(m, u, hA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nZ
	if nZ == 0 {
		goto bO
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	n0 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < n0 {
		goto bU
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = n1
	if n1 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	n2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < n2 {
		goto bV
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = n3
	if n3 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eM = w3
	goto gd
gf:
	nW = Fn2176(m, eL)
	a = m.M
	if nW != -1 {
		hx = nW
		goto bS
	}
	w0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if w0 != 0 {
		goto bN
	}
	hx = -1
	goto bS
ge:
	w7 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[22])))
	w8 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(w8)+72))
	if n5 == 0 {
		goto gg
	}
	w9 = m.T0[n5].(func(*base.Module, int32, int32) int32)(m, a2, n4)
	a = m.M
	ap = w9
gh:
	if ap != 0 {
		goto gi
	}
	hO = a2
	hP = 0
	goto ax
gg:
	xa = m.Env.PyObject_GetAttr(m, a2, n4)
	a = m.M
	ap = xa
	goto gh
gi:
	n6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < n6 {
		goto bW
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = n7
	if n7 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ap
	n8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < n8 {
		n9 = ap
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = n8 + 1
	xb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	n9 = xb
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n9
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[23])))
	oa = 0
	xe = m.Env.PyObject_VectorcallMethod(m, xd, b+140, int32(-2147483646), oa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = xe
	xf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2049(m, xf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ob {
		goto bX
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = oc
	if oc != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bX:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eN
	bS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bS == eN {
		hO = eN
		hP = eN
		goto ax
	}
	Fn2049(m, p)
	a = m.M
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hC
	hD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hD
	od = 134
	if hD == 0 {
		ae = od
		af = bS
		ag = hC
		goto b
	}
	oe = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < oe {
		hE = hD
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = oe + 1
	xg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hE = xg
gk:
	*(*int32)(unsafe.Add(a, uint32(hE)+16)) = bS
	of = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < of {
		hF = hE
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = of + 1
	xh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hF = xh
gl:
	*(*int32)(unsafe.Add(a, uint32(hF)+20)) = q
	xi = Fn2171(m, i, hF)
	a = m.M
	if xi == -1 {
		ae = od
		af = bS
		ag = hC
		goto b
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	og = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < og {
		goto bY
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = oh
	if oh != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
bY:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hH
	xj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn2049(m, xj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hH
	xk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn2049(m, xk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hH
	xl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn2049(m, xl)
	a = m.M
	eQ = eM
	eR = bS
	h7 = b + 152
	eS = ch
	goto av
fJ:
	xy = m.Env.PyObject_GetAttr(m, a5, or)
	a = m.M
	cj = xy
	goto fK
fL:
	ot = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ot {
		goto bZ
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ou
	if ou != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bZ:
	xz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	xA = Fn2093(m, xz, cj)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ov {
		goto b0
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ow
	if ow != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b0:
	xB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	xC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2094(m, ci, xB, dc, xC)
	a = m.M
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dd
	if xA == 0 {
		ae = 130
		af = p
		ag = dd
		goto b
	}
	hR = m.G1
	Fn2071(m, hR+44384, 130, hR+2406)
	a = m.M
	Fn2179(m, ci, b+164, b+168, b+172)
	a = m.M
	de = 132
	xD = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[24])))
	a6 = Fn2062(m, xD)
	a = m.M
	if a6 == 0 {
		ae = de
		af = p
		ag = dd
		goto b
	}
	xE = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	xF = m.G32
	if xE == xF {
		goto gm
	}
	oB = -2147483647
	oC = k0
	hU = 0
	df = a6
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hU
	xG = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = xH
	dg = Fn2063(m, df, oC, oB)
	a = m.M
	Fn2049(m, hU)
	a = m.M
	oD = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < oD {
		goto b1
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = oE
	if oE != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
b1:
	dh = 0
	if dg == dh {
		ae = de
		af = p
		ag = dh
		goto b
	}
	oF = 0
	Fn2104(m, dg, oF, oF)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < oG {
		ae = de
		af = p
		ag = dh
		goto b
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = oH
	if oH != 0 {
		ae = de
		af = p
		ag = dh
		goto b
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	ae = de
	af = p
	ag = dh
	goto b
gm:
	hS = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ox = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < ox {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = ox + 1
gp:
	oy = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < oy {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = oy + 1
gq:
	oz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < oz {
		goto b2
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oA
	if oA != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b2:
	oB = 2
	oC = b + 140
	hU = hT
	df = hS
	goto gn
e9:
	xN = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(xN)))
	if 1073741823 < eW {
		goto b3
	}
	xO = m.G5
	*(*int32)(unsafe.Add(a, uint32(xO))) = eW + 1
	if eW == 1073741823 {
		goto b3
	}
	xP = m.G5
	*(*int32)(unsafe.Add(a, uint32(xP))) = eW + 2
b3:
	ia = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ia {
		oP = ia
		goto gr
	}
	oO = ia + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = oO
	oP = oO
gr:
	xQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	oQ = m.G5
	if 1 <= xQ {
		goto gs
	}
	b0 = oQ
	e2 = eT
	e3 = eU
	b1 = oQ
	iA = oP
gt:
	if 1073741823 < iA {
		goto b4
	}
	pP = iA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = pP
	if pP != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b4:
	bc = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bc != 0 {
		goto gu
	}
	bo = c
	bp = 155
	bq = n
	br = h
	bs = k
	bt = e2
	bu = a7
	bv = l
	bw = e
	bx = F
	by = G
	bz = H
	bA = i
	bB = a8
	bC = e3
	bD = a9
	bE = L
	bF = b1
	bG = b0
	Z = h9
	aa = 0
	goto g
l:
	au = c
	av = ck
	aw = n
	ax = h
	ay = k
	az = eX
	aA = a7
	aB = l
	aC = e
	aD = F
	aE = G
	aF = H
	aG = i
	aH = a8
	aI = eY
	aJ = a9
	aK = L
	aL = r
	aM = v
	aN = cl
	aO = 0
	aP = i
	goto i
gs:
	oR = 0
	oS = m.G5
	v = oS
	eX = eT
	eY = eU
	oT = oR
	r = oS
	ib = oR
gv:
	xR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(xR+ib)))
	oU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < oU {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = oU + 1
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = X
	oV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	xS = m.G13
	if oV == xS {
		goto gx
	}
	xT = m.G11
	if oV != xT {
		goto gy
	}
	oW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if oW != 2 {
		di = oW
		goto b5
	}
	oX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(oX)))
	oY = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < oY {
		oZ = oX
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(ic))) = oY + 1
	xU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	oZ = xU
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(oZ)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < o0 {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = o0 + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = id
b6:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+172))
	o7 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < o7 {
		goto b7
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = o8
	if o8 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
az:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2049(m, eY)
	a = m.M
	ph = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ph
	s = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2049(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ph
	x6 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(x6)+87)))
	if x7&16 != 0 {
		goto gB
	}
	o = bU
gC:
	yc = m.G5
	if r != yc {
		goto gD
	}
	pl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < pl {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = pl + 1
gE:
	yd = m.G5
	pm = *(*int32)(unsafe.Add(a, uint32(yd)))
	if 1073741823 < pm {
		goto b8
	}
	ye = m.G5
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(ye))) = pn
	if pn != 0 {
		goto b8
	}
	yf = m.G5
	m.Env.X_Py_Dealloc(m, yf)
	a = m.M
b8:
	po = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < po {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = po + 1
gF:
	pp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pp {
		ba = s
		bb = o
		goto m
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = pq
	if pq != 0 {
		ba = s
		bb = o
		goto m
	}
gG:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ba = s
	bb = o
m:
	pO = oT + 1
	yu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if pO < yu {
		v = ba
		eX = s
		eY = o
		oT = pO
		r = bb
		ib = ib + 4
		goto gv
	}
	yv = *(*int32)(unsafe.Add(a, uint32(i)))
	b0 = ba
	e2 = s
	e3 = o
	b1 = bb
	iA = yv
	goto gt
b9:
	cp = c
	cq = 148
	cr = n
	cs = h
	ct = k
	cu = s
	cv = a7
	cw = l
	cx = e
	cy = F
	cz = G
	cA = H
	cB = i
	cC = a8
	cD = o
	cE = a9
	cF = L
	cG = r
	cH = v
	cI = 0
	cJ = ps
	cK = i
	goto o
j:
	au = c
	av = bV
	aw = n
	ax = h
	ay = k
	az = bW
	aA = a7
	aB = l
	aC = e
	aD = F
	aE = G
	aF = H
	aG = i
	aH = a8
	aI = bX
	aJ = a9
	aK = L
	aL = r
	aM = bY
	aN = 0
	aO = bZ
	aP = i
	goto i
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pc
	pM = m.G1
	if im != 0 {
		goto gI
	}
	pN = 29282
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pM + pN
	yr = m.G34
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	yt = m.Env.PyErr_Format(m, ys, pM+56102, b+80)
	a = m.M
	ck = eZ
	cl = in
	goto l
gy:
	eZ = 141
	N = m.Env.PyObject_GetIter(m, X)
	a = m.M
	if N != 0 {
		goto gK
	}
	ck = eZ
	cl = 0
	goto l
gL:
	ig = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ig
	o5 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < o5 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = o5 + 1
gM:
	ih = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ih
	o6 = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < o6 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = o6 + 1
	goto b6
b5:
	if di < 3 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	xV = m.G1
	xW = m.G34
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	xY = m.Env.PyErr_Format(m, xX, xV+107363, b+48)
	a = m.M
	ck = 141
	cl = 0
	goto l
gx:
	o1 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if o1 == 2 {
		goto gL
	}
	di = o1
	goto b5
gN:
	ie = 0
	o2 = 141
	if di < ie {
		ck = o2
		cl = ie
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = di
	o3 = m.G1
	if di == 1 {
		goto gO
	}
	o4 = 29282
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o3 + o4
	xZ = m.G34
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x1 = m.Env.PyErr_Format(m, x0, o3+56102, b+64)
	a = m.M
	ck = o2
	cl = ie
	goto l
gO:
	o4 = 107899
	goto gP
gK:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+172))
	o9 = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < o9 {
		goto ca
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = pa
	if pa != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
ca:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ik
	x2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	il = *(*int32)(unsafe.Add(a, uint32(x2)+112))
	im = m.T0[il].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = im
	if im == ik {
		pc = ik
		goto gQ
	}
	pb = m.T0[il].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = pb
	if pb != 0 {
		goto gR
	}
	pc = 1
gQ:
	pd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pd {
		goto cb
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pe
	if pe != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cb:
	in = 0
	x3 = Fn2165(m)
	a = m.M
	if x3 == in {
		goto gH
	}
	ck = eZ
	cl = in
	goto l
gR:
	x4 = m.T0[il].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	x5 = Fn2166(m, x4, 2)
	a = m.M
	if !(0 <= x5) {
		bV = eZ
		bW = eX
		bX = eY
		bY = v
		bZ = N
		goto j
	}
	pf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pf {
		goto az
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pg
	if pg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto az
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e0
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x9
	ya = m.G42
	yb = Fn2063(m, ya, b+144, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = yb
	Fn2049(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e0
	pi = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if pi == 0 {
		bV = 143
		bW = s
		bX = bU
		bY = v
		bZ = e0
		goto j
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < pj {
		goto cc
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = pk
	if pk != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	o = pi
	goto gC
gD:
	e1 = 0
	pr = Fn2181(m, s, v)
	a = m.M
	if !(e1 <= pr) {
		bV = 147
		bW = s
		bX = o
		bY = v
		bZ = e1
		goto j
	}
	if pr == 0 {
		goto gS
	}
	io = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = io
	ps = 0
	if io == ps {
		goto b9
	}
	pt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pt {
		ip = io
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = pt + 1
	yg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ip = yg
gT:
	*(*int32)(unsafe.Add(a, uint32(ip)+16)) = r
	pu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pu {
		iq = ip
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = pu + 1
	yh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	iq = yh
gU:
	*(*int32)(unsafe.Add(a, uint32(iq)+20)) = v
	yi = Fn2171(m, L, iq)
	a = m.M
	if yi == -1 {
		goto b9
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pv = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < pv {
		goto cd
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = pw
	if pw != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	px = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < px {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = px + 1
gV:
	py = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < py {
		goto ce
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pz
	if pz != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ce:
	pA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pA {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = pA + 1
gW:
	pB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pB {
		ba = s
		bb = o
		goto m
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = pC
	if pC == 0 {
		goto gG
	}
	ba = s
	bb = o
	goto m
gS:
	yj = m.G5
	if v != yj {
		goto gX
	}
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[27])))
	is = Fn2062(m, yl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = is
	it = 152
	ym = m.G5
	if is == 0 {
		bV = it
		bW = s
		bX = o
		bY = ym
		bZ = e1
		goto j
	}
	iu = 0
	iv = Fn2182(m, is, o, iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iv
	yn = m.G5
	if iv == iu {
		bV = it
		bW = s
		bX = o
		bY = yn
		bZ = iu
		goto j
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pD = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < pD {
		goto cf
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = pE
	if pE != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
cf:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ix
	pF = Fn2182(m, r, iv, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = pF
	yo = m.G5
	if pF == ix {
		bV = it
		bW = s
		bX = o
		bY = yo
		bZ = ix
		goto j
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	pG = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < pG {
		goto cg
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = pH
	if pH != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	yp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pI {
		goto ch
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pJ
	if pJ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	yq = m.G5
	ba = yq
	bb = yp
	goto m
gX:
	iz = Fn2182(m, r, o, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iz
	if iz == 0 {
		bV = 154
		bW = s
		bX = o
		bY = v
		bZ = e1
		goto j
	}
	pK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pK {
		goto ci
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pL
	if pL != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ba = v
	bb = iz
	goto m
gI:
	pN = 107899
	goto gJ
gu:
	pQ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pQ {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = pQ + 1
gY:
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = b1
	pR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < pR {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = pR + 1
gZ:
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = b0
	yw = Fn2171(m, L, bc)
	a = m.M
	if yw == -1 {
		pS = 0
		au = c
		av = 155
		aw = n
		ax = h
		ay = k
		az = e2
		aA = a7
		aB = l
		aC = e
		aD = F
		aE = G
		aF = H
		aG = i
		aH = a8
		aI = e3
		aJ = a9
		aK = L
		aL = b1
		aM = b0
		aN = pS
		aO = pS
		aP = bc
		goto i
	}
	pT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pT {
		goto cj
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pU
	if pU != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cj:
	pV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < pV {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = pV + 1
g0:
	dZ = b
	d0 = c
	d1 = n
	d2 = h
	d3 = k
	d4 = e2
	d5 = a7
	d6 = l
	d7 = e
	d8 = F
	d9 = G
	ea = H
	eb = i
	ec = a8
	ed = e3
	ee = a9
	ef = L
	eg = b1
	eh = b0
	ei = L
	goto cK
dS:
	p7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p7 == 0 {
		goto ck
	}
	yE = m.G20
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = m.Env.PyErr_GivenExceptionMatches(m, p7, yF)
	a = m.M
	if yG != 0 {
		goto g1
	}
	p8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p8
	dP = c
	dQ = 91
	dR = be
	dS = h
	dT = k
	dU = C
	dV = D
	dW = l
	dX = p8
	dY = B
	goto n
ck:
	iE = Fn2074(m, iD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iE
	if iE != 0 {
		b2 = iE
		goto dU
	}
	dP = c
	dQ = 91
	dR = be
	dS = h
	dT = k
	dU = C
	dV = D
	dW = l
	dX = 0
	dY = B
	goto n
g1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ck
dV:
	yK = m.Env.PyObject_GetAttr(m, b2, p9)
	a = m.M
	iF = yK
	goto dW
dX:
	qc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < qc {
		goto cl
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = qd
	if qd != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cl:
	qe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qe
	iG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	yL = *(*int32)(unsafe.Add(a, uint32(iG)+4))
	yM = m.G32
	if yL != yM {
		bf = qe
		e7 = -2147483647
		e8 = k0
		goto aA
	}
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(iG)+12))
	qf = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < qf {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = qf + 1
g2:
	qg = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < qg {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = qg + 1
g3:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iH
	iJ = 2
	iK = b + 140
	qh = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < qh {
		bf = dq
		e7 = iJ
		e8 = iK
		goto aA
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = qi
	if qi != 0 {
		bf = dq
		e7 = iJ
		e8 = iK
		goto aA
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
	bf = dq
	e7 = iJ
	e8 = iK
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf
	yN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	yO = Fn2063(m, yN, e8, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = yO
	if bf == 0 {
		goto aB
	}
	qj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < qj {
		goto aB
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = qk
	if qk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aB:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ql = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < ql {
		goto cm
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = qm
	if qm != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
cm:
	qn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qn
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if j == 0 {
		dP = c
		dQ = qb
		dR = be
		dS = h
		dT = k
		dU = C
		dV = D
		dW = l
		dX = qn
		dY = B
		goto n
	}
	if h == 0 {
		goto aC
	}
	qo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qo {
		goto aC
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qp
	if qp != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aC:
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qq
	yP = m.G5
	yQ = m.G14
	yR = m.G26
	iM = base.B2i32(j == yR)
	qr = iM | (base.B2i32(j == yQ) | base.B2i32(j == yP))
	qs = k
	bg = C
	aq = D
	aj = l
	qt = qq
g4:
	bh = qs
	qu = qt
g5:
	if qr != 0 {
		qx = iM
		goto cn
	}
	qv = 0
	qw = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if qv <= qw {
		qx = qw
		goto cn
	}
	fg = 93
	fh = bh
	fi = 0
	fj = qv
	goto D
g6:
	zh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	zi = m.G11
	zj = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[8])))
	if zh != zi {
		goto g7
	}
	zk = Fn2183(m, j, iT)
	a = m.M
	ak = zk
co:
	qW = 101
	if ak == 0 {
		ff = qW
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	qX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < qX {
		qY = ak
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = qX + 1
	zr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	qY = zr
g8:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qY
	zs = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[28])))
	zu = m.Env.PyObject_VectorcallMethod(m, zt, b+140, int32(-2147483647), iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = zu
	fc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fc == iU {
		goto aD
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < qZ {
		goto aD
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = q0
	if q0 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	q1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < q1 {
		goto cp
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = q2
	if q2 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cp:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bi == 0 {
		ff = qW
		goto E
	}
	if bg == 0 {
		goto aE
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < q3 {
		goto aE
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = q4
	if q4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	zv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	zw = m.G11
	zx = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[8])))
	if zv != zw {
		goto g9
	}
	zy = Fn2183(m, j, iV)
	a = m.M
	al = zy
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = al
	if al == 0 {
		rm = iO
		goto a9
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < q5 {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = q5 + 1
ha:
	q6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q6
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = al
	zH = m.Env.PyObject_VectorcallMethod(m, zG, b+140, int32(-2147483647), q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = zH
	q7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < q7 {
		goto cr
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = q8
	if q8 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cr:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	q9 = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < q9 {
		goto cs
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = ra
	if ra != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
cs:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fd
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b3 == fd {
		rm = fd
		goto a9
	}
	if aq == 0 {
		goto aF
	}
	rb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < rb {
		goto aF
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = rc
	if rc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	zI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	zJ = m.G11
	zK = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[8])))
	if zI != zJ {
		goto hb
	}
	zL = Fn2183(m, j, iX)
	a = m.M
	as = zL
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = as
	if as != 0 {
		goto hc
	}
	P = 0
	dr = 103
	ds = z
	dt = bi
	du = b3
	dv = aj
	dw = P
	dx = P
	dy = P
	dz = P
	dA = P
	dB = P
	dC = P
	dD = P
	dE = P
	dF = P
	dG = P
	dH = P
	dI = fd
	goto q
cn:
	if qx == 0 {
		n = be
		h = j
		k = bh
		C = bg
		D = aq
		l = aj
		bM = p1
		goto dO
	}
	yS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	yT = m.G11
	yU = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[8])))
	if yS != yT {
		goto hd
	}
	yV = Fn2183(m, j, iN)
	a = m.M
	K = yV
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = K
	iO = 0
	if K != 0 {
		goto he
	}
	fg = 94
	fh = bh
	fi = 0
	fj = iO
	goto D
hd:
	yW = m.G5
	if iN == yW {
		yX = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		yY = Fn2184(m, j, yX)
		a = m.M
		K = yY
		goto cu
	}
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	y1 = m.Env.PyObject_VectorcallMethod(m, y0, b+140, int32(-2147483646), int32(0))
	a = m.M
	K = y1
	goto cu
he:
	if bh == 0 {
		goto aG
	}
	qy = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qy {
		goto aG
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qz
	if qz != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aG:
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qA
	if qu&1 == qA {
		goto hf
	}
	z = K
hg:
	y6 = m.G26
	if z == y6 {
		goto cv
	}
	y7 = m.G14
	if z == y7 {
		goto cv
	}
	y8 = m.G5
	if z != y8 {
		goto hh
	}
cv:
	y9 = m.G26
	qL = base.B2i32(z == y9)
hi:
	if qL == 0 {
		goto hj
	}
	iR = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iR
	qM = 99
	if iR == 0 {
		ff = qM
		goto E
	}
	qN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qN {
		ar = iR
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = qN + 1
	za = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ar = za
hk:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = z
	zb = m.G5
	fa = *(*int32)(unsafe.Add(a, uint32(zb)))
	if fa < 1073741824 {
		goto hl
	}
	zc = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = zc
cw:
	ze = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = ze
	qP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qP <= fb {
		goto cx
	}
	if fb <= qP>>1 {
		goto cx
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qQ {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = qQ + 1
hm:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fb + 1
	zf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(zf+fb<<2))) = ar
hn:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	qR = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < qR {
		goto cy
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = qS
	if qS != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
hj:
	if qr != 0 {
		qV = iM
		goto cz
	}
	qT = 0
	qU = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if qT <= qU {
		qV = qU
		goto cz
	}
	rn = 100
	ro = qT
	goto a8
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	qB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qB {
		qC = K
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = qB + 1
	y2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	qC = y2
ho:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qC
	y3 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[30])))
	qD = m.Env.PyObject_VectorcallMethod(m, y4, b+140, int32(-2147483647), iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qD
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if e9 == iP {
		iQ = qD
		goto hp
	}
	qE = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < qE {
		goto cA
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = qF
	if qF != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
cA:
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iQ = y5
hp:
	qG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qG
	if iQ == 0 {
		O = 0
		dr = 96
		ds = K
		dt = bg
		du = aq
		dv = aj
		dw = O
		dx = O
		dy = O
		dz = O
		dA = O
		dB = O
		dC = O
		dD = O
		dE = O
		dF = O
		dG = O
		dH = qG
		dI = O
		goto q
	}
	qH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qH {
		goto cB
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qI
	if qI != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	z = iQ
	goto hg
hh:
	qJ = 0
	qK = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if qJ <= qK {
		qL = qK
		goto hi
	}
	rn = 98
	ro = qJ
	goto a8
hl:
	qO = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = qO
	*(*int32)(unsafe.Add(a, uint32(qO))) = fa + 1
	if fa == 1073741823 {
		goto cw
	}
	zd = m.G5
	*(*int32)(unsafe.Add(a, uint32(zd))) = fa + 2
	goto cw
cx:
	zg = m.Env.PyList_Append(m, c, ar)
	a = m.M
	if zg == -1 {
		ff = qM
		goto E
	}
	goto hn
cz:
	if qV == 0 {
		bh = z
		qu = 1
		goto g5
	}
	goto g6
g7:
	zl = m.G5
	if iT == zl {
		zm = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		zn = Fn2184(m, j, zm)
		a = m.M
		ak = zn
		goto co
	}
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iT
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	zq = m.Env.PyObject_VectorcallMethod(m, zp, b+140, int32(-2147483646), int32(0))
	a = m.M
	ak = zq
	goto co
g9:
	zz = m.G5
	if iV == zz {
		zA = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		zB = Fn2184(m, j, zA)
		a = m.M
		al = zB
		goto cq
	}
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iV
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	zE = m.Env.PyObject_VectorcallMethod(m, zD, b+140, int32(-2147483646), int32(0))
	a = m.M
	al = zE
	goto cq
hb:
	zM = m.G5
	if iX == zM {
		zN = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		zO = Fn2184(m, j, zN)
		a = m.M
		as = zO
		goto ct
	}
	zP = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iX
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	zR = m.Env.PyObject_VectorcallMethod(m, zQ, b+140, int32(-2147483646), int32(0))
	a = m.M
	as = zR
	goto ct
hc:
	if aj == 0 {
		goto aH
	}
	rd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < rd {
		goto aH
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = re
	if re != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aH:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iY
	iZ = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iZ
	if iZ == iY {
		goto cC
	}
	rf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < rf {
		i0 = iZ
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = rf + 1
	zS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	i0 = zS
hq:
	*(*int32)(unsafe.Add(a, uint32(i0)+16)) = as
	rg = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < rg {
		i1 = i0
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = rg + 1
	zT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	i1 = zT
hr:
	*(*int32)(unsafe.Add(a, uint32(i1)+20)) = b3
	rh = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < rh {
		co = i1
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = rh + 1
	zU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	co = zU
hs:
	*(*int32)(unsafe.Add(a, uint32(co)+24)) = bi
	ri = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ri <= fe {
		goto cD
	}
	if fe <= ri>>1 {
		goto cD
	}
	rj = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < rj {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = rj + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fe + 1
	zV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(zV+fe<<2))) = co
cE:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rk = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < rk {
		goto cF
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = rl
	if rl != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	qs = z
	bg = bi
	aq = b3
	aj = as
	qt = 1
	goto g4
cC:
	goto dY
cD:
	zW = m.Env.PyList_Append(m, c, co)
	a = m.M
	if zW == -1 {
		goto cC
	}
	goto cE
	goto cE
}
func Fn2405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bg, b, bh, F, G, S, H, bi, bj, l, z, bk, bl, bm, A int32
	var T, h, U, V, bn, I, bo, s, W, B, bp, bq, br, X, Y, Z int32
	var bs, bt, bu, aa, i, bv, ab, bw, ac, bx, by, j, ad, ae, bz, bA int32
	var J, K, af, ag, ah, ai, t, o, aj, ak, al, c, am, an, ao, ap int32
	var aq, bB, bC, ar, as, C, at, bD, au, L, av, aw, u, bE, bF, bG int32
	var bH, ax, ay, bI, bJ, bK, D, az, N, aA, aB, aC, O, v, w, aD int32
	var aE, d, aF, aG, bL, P, g, n, bM, bN, aH, aI, aJ, aK, aL, e int32
	var f, aM, aN, bO, bP, bQ, bR, bS, bT, aO, aP, bU, bV, bW, bX, aQ int32
	var bY, aR, aS, aT, aU, p, q, aV, aW, aX, aY, Q, aZ, a0, a1, a2 int32
	var bZ, a3, a4, b0, b1, b2, k, a5, a6, a7, a8, a9, ba, r, x, bb int32
	var bc, E, bd, be, bf, y int32
	var b3 int64
	_, _, _, _, _ = bm, br, bH, bK, b2
	R = 0
	bg = m.G0
	b = bg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	bh = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b3
	if l3 == R {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 41467
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 107899
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, B+107279, b+48)
	a = m.M
a:
	bf = m.G1
	Fn2266(m, bf+41432, 329, bf+777)
	a = m.M
	y = 0
c:
	m.G0 = b + 112
	return y
f:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		y = r
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		y = r
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		y = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	y = r
	goto c
g:
	r = 0
	x = h
	goto f
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ba = m.G1
	Fn2266(m, ba+41432, 331, ba+777)
	a = m.M
	goto g
b:
	if k == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	a7 = m.G1
	Fn2266(m, a7+41432, 331, a7+777)
	a = m.M
	goto g
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bZ = Fn2359(m)
	a = m.M
	if bZ != 0 {
		k = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	a3 = m.G1
	if g != 0 {
		goto I
	}
	a4 = 29282
J:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3 + a4
	b0 = m.G34
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, a3+56102, b+32)
	a = m.M
	k = g
	goto b
t:
	if 1073741823 < Q {
		goto u
	}
	aZ = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	r = aY
	x = f
	goto f
i:
	aX = m.G1
	Fn2266(m, aX+41432, 331, aX+777)
	a = m.M
	goto g
j:
	bv = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[34])))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ac == 0 {
		goto K
	}
	bx = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, i, ab)
	a = m.M
	j = bx
L:
	if j != 0 {
		goto M
	}
	p = 0
	q = i
k:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		k = p
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		k = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = p
	goto b
N:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto O
	}
	bs = m.G20
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, Z, bt)
	a = m.M
	if bu == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	aa = Fn2273(m, I)
	a = m.M
	if aa == 0 {
		goto i
	}
	i = aa
	goto j
P:
	if l == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
l:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
Q:
	V = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[32])))
	I = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[33])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, I, bo)
	a = m.M
	if s == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		i = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
	i = s
	goto j
n:
	if l2 != 1 {
		goto H
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	h = A
	goto l
o:
	H = 0
	bi = m.G1
	bj = Fn2356(m, l3, l1+l2<<2, b+104, H, b+100, l2, F, bi+41467, H)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj < H {
		goto P
	}
	if l2 != 0 {
		h = l
		goto l
	}
	if l != 0 {
		h = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z + 41467
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z + 107899
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, z+107279, b+80)
	a = m.M
	goto a
G:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto o
K:
	by = m.Env.PyObject_GetAttr(m, i, ab)
	a = m.M
	j = by
	goto L
M:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bA = m.G32
	if bz == bA {
		goto T
	}
	t = j
	o = 0
	aj = b + 108
	ak = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	al = 0
	c = Fn2257(m, t, aj, ak, al)
	a = m.M
	if o == al {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if c == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G13
	if aq == bB {
		goto V
	}
	bC = m.G11
	if aq != bC {
		goto W
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != 2 {
		u = ar
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		au = as
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = at + 1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = bD
X:
	L = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if av <= 1073741823 {
		aB = C
		aC = av
		O = L
		goto y
	}
	v = C
	w = L
z:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		e = v
		f = w
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE == 0 {
		aJ = v
		aK = c
		aL = w
		goto A
	}
	e = v
	f = w
e:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[35])))
	if bP == 0 {
		goto C
	}
	bQ = m.G26
	if f == bQ {
		goto D
	}
	bR = m.G14
	if f == bR {
		goto D
	}
	bS = m.G5
	if f != bS {
		goto Y
	}
D:
	bT = m.G26
	aP = base.B2i32(f == bT)
Z:
	if aP == 0 {
		goto C
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[36])))
	bW = m.G12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	Fn2299(m, bX, bV, 0)
	a = m.M
aa:
	aQ = m.G1
	Fn2266(m, aQ+41432, 332, aQ+777)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = 0
	Q = bY
	goto t
T:
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto E
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	t = J
	o = K
	aj = b + 104
	ak = 2
	goto U
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		p = g
		q = d
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		p = g
		q = d
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = g
	q = d
	goto k
A:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	e = aJ
	f = aL
	goto e
W:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto F
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(bL)+112))
	g = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if g != 0 {
		goto ae
	}
	a0 = 0
	goto r
y:
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + 1
	v = aB
	w = O
	goto z
af:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = az + 1
ag:
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= aA {
		v = D
		w = N
		goto z
	}
	aB = D
	aC = aA
	O = N
	goto y
x:
	if u < 3 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bE = m.G1
	bF = m.G34
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, bE+107363, b)
	a = m.M
	goto d
V:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw == 2 {
		goto af
	}
	u = aw
	goto x
ah:
	if u < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	ax = m.G1
	if u != 0 {
		goto ai
	}
	ay = 29282
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax + ay
	bI = m.G34
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, ax+56102, b+16)
	a = m.M
	goto d
ai:
	ay = 107899
	goto aj
ae:
	n = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if n == 0 {
		a0 = 1
		goto r
	}
	bM = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bN = Fn2357(m, bM)
	a = m.M
	if bN < 0 {
		goto ad
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		e = g
		f = n
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		e = g
		f = n
		goto e
	}
	aJ = g
	aK = d
	aL = n
	goto A
C:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 1073741823 {
		goto ak
	}
	r = e
	x = f
	goto f
Y:
	aO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aO < 0 {
		goto aa
	}
	aP = aO
	goto Z
ak:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aY = e
	Q = aS
	goto t
I:
	a4 = 107899
	goto J
}
func Fn4978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ep, sn, b, g2, so, eq, sp, ct, g3, g4, sq, sr, ss, g5, er, g6 int32
	var cu, dg, st, su, es, cv, g7, g8, et, eu, ev, g9, ha, am, dh, di int32
	var sv, bi, hb, sw, f, hc, hd, he, hf, ew, hg, hh, hi, hj, cw, sx int32
	var sy, sz, sA, hk, hl, hm, hn, ex, b0, ho, bj, hp, hq, dj, hr, sB int32
	var sC, sD, sE, hs, ht, hu, hv, ey, bk, hw, hx, hy, sF, S, ez, hz int32
	var hA, eA, hB, hC, hD, hE, sG, eB, sH, cx, hF, hG, sI, sJ, sK, hH int32
	var eC, aW, sL, sM, eD, dk, hI, hJ, hK, hL, hM, hN, hO, sN, hP, an int32
	var dl, hQ, hR, eE, hS, hT, hU, eF, s, hV, hW, sO, eG, sP, cy, hX int32
	var hY, sQ, sR, sS, hZ, eH, dm, sT, sU, b1, eI, h0, h1, eJ, eK, eL int32
	var h2, h3, dn, aX, do, sV, h4, T, h5, h6, eM, eN, h7, h8, eO, t int32
	var sW, h9, sX, ia, sY, sZ, o, w, ib, s0, ic, s1, s2, s3, s4, id int32
	var s5, s6, ie, s7, ig, ih, ii, ij, bl, ik, il, s8, s9, eP, eQ, im int32
	var in, ta, dp, dq, cz, eR, eS, eT, eU, z, bm, io, ip, dr, iq, ds int32
	var bn, k, c, d, eV, eW, eX, U, ao, ap, bo, tb, n, ir, is, it int32
	var u, iu, iv, eY, iw, tc, eZ, td, cA, ix, iy, te, tf, tg, iz, E int32
	var th, iA, ti, iB, tj, tk, aY, e0, tl, iC, tm, iD, tn, to, bp, iE int32
	var tp, tq, e1, cB, iF, iG, e2, e3, iH, iI, aZ, dt, du, tr, ts, bq int32
	var iJ, tt, dv, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, e, e4, iU int32
	var iV, iW, iX, iY, tu, cC, tv, tw, e5, tx, ty, tz, tA, iZ, i0, i1 int32
	var i2, i3, aq, tB, tC, tD, tE, tF, e6, i4, i5, i6, i7, tG, i8, tH int32
	var i9, tI, tJ, br, bs, cD, ja, jb, tK, tL, jc, tM, jd, tN, tO, ar int32
	var tP, je, tQ, jf, tR, tS, x, jg, jh, tT, cE, tU, tV, e7, tW, tX int32
	var tY, as, tZ, t0, t1, t2, t3, e8, ji, jj, jk, e9, t4, cF, jl, jm int32
	var t5, jn, fa, t6, jo, t7, t8, bt, jp, t9, ua, p, jq, jr, b2, fb int32
	var ub, uc, F, fc, ud, js, ue, uf, ug, uh, ui, uj, uk, ul, um, un int32
	var uo, dw, up, jt, uq, ju, ur, us, bu, a0, jv, jw, ut, uu, uv, uw int32
	var jx, ux, jy, uy, uz, at, dx, uA, jz, uB, jA, uC, uD, G, jB, jC int32
	var uE, uF, uG, uH, jD, jE, jF, jG, jH, uI, fd, uJ, cG, jI, jJ, uK int32
	var uL, uM, jK, V, uN, jL, uO, jM, uP, uQ, bv, uR, uS, dy, fe, jN int32
	var jO, jP, jQ, b3, jR, jS, jT, uT, bw, jU, uU, dz, jV, jW, jX, jY int32
	var jZ, j0, j1, j2, bx, j3, j4, j5, j6, uV, uW, uX, uY, j7, j8, uZ int32
	var j9, dA, ka, kb, u0, kc, u1, kd, u2, ke, u3, u4, by, ff, dB, kf int32
	var kg, u5, u6, cH, kh, u7, u8, u9, fg, va, ki, vb, kj, vc, vd, b4 int32
	var kk, kl, km, ve, dC, vf, vg, vh, kn, vi, ko, vj, vk, au, H, b5 int32
	var vl, kp, vm, kq, vn, vo, fh, kr, ks, kt, vp, fi, vq, cI, ku, kv int32
	var vr, vs, vt, kw, av, vu, kx, vv, ky, vw, vx, bz, kz, kA, vy, kB int32
	var fj, kC, kD, kE, kF, vz, kG, vA, kH, vB, vC, v, fk, vD, kI, vE int32
	var kJ, vF, vG, a1, vH, vI, kK, dD, kL, vJ, kM, vK, vL, vM, kN, dE int32
	var kO, kP, kQ, kR, kS, fl, kT, kU, kV, vN, fm, vO, cJ, kW, kX, vP int32
	var vQ, vR, kY, W, vS, kZ, vT, k0, vU, vV, bA, fn, vW, vX, fo, fp int32
	var k1, k2, k3, k4, bB, b6, k5, k6, vY, cK, k7, vZ, k8, k9, la, lb int32
	var fq, lc, ld, le, lf, dF, fr, fs, ft, fu, fv, lg, lh, dG, dH, dI int32
	var li, lj, v0, v1, cL, fw, lk, ll, b7, v2, v3, lm, ln, fx, lo, lp int32
	var lq, dJ, v4, v5, lr, ls, v6, fy, v7, dK, lt, lu, v8, v9, wa, lv int32
	var lw, wb, lx, wc, ly, wd, we, b8, fz, fA, wf, wg, b9, fB, lz, lA int32
	var fC, fD, fE, lB, lC, a2, dL, dM, wh, lD, X, lE, lF, lG, lH, fF int32
	var lI, lJ, bC, wi, wj, wk, wl, lK, lL, lM, lN, lO, lP, lQ, lR, wm int32
	var fG, wn, cM, lS, lT, wo, wp, wq, lU, Y, wr, lV, ws, lW, wt, wu int32
	var dN, fH, wv, ww, fI, cN, lX, lY, fJ, fK, lZ, l8, bD, dO, dP, wx int32
	var l9, Z, dQ, ma, mb, fL, mc, md, me, mf, wy, wz, wA, wB, mg, mh int32
	var mi, mj, mk, ml, mm, wC, fM, wD, cO, mn, mo, wE, wF, wG, mp, fN int32
	var a3, wH, wI, dR, fO, mq, mr, ms, mt, mu, mv, bE, mw, wJ, cP, mx int32
	var wK, my, A, mz, mA, fP, mB, mC, fQ, mD, mE, mF, mG, mH, wL, cQ int32
	var wM, wN, fR, wO, wP, wQ, mI, aw, wR, wS, wT, wU, wV, fS, mJ, mK int32
	var mL, wW, cR, mM, mN, wX, mO, wY, mP, wZ, w0, ax, bF, dS, w1, mQ int32
	var w2, mR, w3, w4, B, cS, cT, cU, mS, mT, mU, w5, cV, w6, w7, fT int32
	var w8, w9, xa, ay, xb, xc, xd, xe, xf, fU, mV, mW, mX, fV, xg, cW int32
	var mY, mZ, m0, xh, xi, xj, m1, xk, m2, xl, xm, I, fW, xn, xo, xp int32
	var xq, m3, m4, m5, m6, m7, m8, xr, xs, fX, xt, m9, xu, na, xv, xw int32
	var bG, nb, nc, xx, xy, C, nd, ne, cX, xz, xA, nf, cY, fY, xB, ng int32
	var xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, dT, az, nh, xN, xO int32
	var xP, ni, cZ, nj, nk, fZ, xQ, xR, xS, ca, f0, nl, nm, f1, f2, f3 int32
	var nn, no, c0, dU, dV, xT, np, c1, nq, nr, f4, ns, nt, f5, cb, nu int32
	var nv, c2, c3, c4, bH, bI, bJ, f6, nw, nx, xU, ny, xV, nz, xW, xX int32
	var a4, f7, nA, xY, f8, xZ, c5, nB, nC, x0, x1, x2, nD, f9, dW, x3 int32
	var nE, x4, nF, x5, x6, bK, ga, nG, nH, nI, nJ, nK, nL, nM, nN, x7 int32
	var nO, x8, nP, x9, ya, aA, c6, gb, yb, nQ, yc, nR, yd, ye, J, nS int32
	var nT, yf, yg, yh, yi, nU, nV, nW, nX, nY, nZ, yj, n0, yk, n1, yl int32
	var ym, aB, gc, yn, n2, yo, n3, yp, yq, y, n4, n5, yr, ys, yt, n6 int32
	var n7, n8, yu, gd, dX, n9, cc, oa, ob, l, yv, oc, yw, od, yx, yy int32
	var aC, aD, oe, yz, of, yA, og, yB, yC, aa, oh, oi, oj, ok, ol, yD int32
	var om, yE, on, yF, yG, bL, oo, op, yH, ge, yI, c7, oq, or, yJ, yK int32
	var yL, os, aE, yM, ot, yN, ou, yO, yP, gf, ov, ow, yQ, ox, oy, oz int32
	var gg, oA, oB, oC, oD, yR, gh, yS, c8, oE, oF, yT, yU, yV, oG, aF int32
	var yW, yX, gi, gj, oH, oI, oJ, oK, oL, bM, oM, cd, yY, c9, oN, yZ int32
	var oO, oP, gk, oQ, oR, oS, oT, oU, oV, oW, oX, gl, oY, oZ, q, o0 int32
	var y0, gm, y1, da, o1, o2, y2, y3, y4, o3, gn, a5, y5, o4, y6, o5 int32
	var y7, y8, aG, o6, y9, o7, za, o8, zb, zc, K, gp, o9, pa, zd, pb int32
	var ze, pc, zf, zg, aH, pd, pe, pf, pg, ph, pi, pj, zh, pk, zi, pl int32
	var zj, zk, aI, gq, pm, pn, zl, po, zm, pp, zn, zo, aJ, pq, pr, zp int32
	var ps, zq, pt, zr, zs, bN, pu, pv, pw, zt, zu, dY, gr, px, py, pz int32
	var pA, pB, bO, pC, pD, zv, bP, pE, zw, pF, pG, pH, pI, pJ, pK, pL int32
	var pM, pN, pO, gs, pP, pQ, db, ab, pR, pS, pT, pU, pV, pW, pX, zx int32
	var pY, zy, pZ, zz, zA, ac, gt, zB, zC, p0, dZ, p1, zD, p2, zE, zF int32
	var zG, p3, d0, p4, p5, p6, p7, p8, p9, qa, qb, gu, qc, qd, gv, gw int32
	var gx, gy, ce, cf, cg, qe, qf, qg, qh, d1, qi, qj, qk, ql, qm, gz int32
	var gA, qn, qo, qp, qq, gB, gC, gD, qr, gE, gF, gG, gH, d2, d3, d4 int32
	var d5, d6, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, ad, gI, zH int32
	var qD, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR, zS, d7, gJ, gK, gL int32
	var gM, gN, gO, gP, gQ, aK, gR, zT, zU, zV, qE, zW, zX, qF, qG, qH int32
	var qI, qJ, qK, qL, qM, qN, qO, zY, zZ, dc, dd, qP, qQ, gS, gT, qR int32
	var qS, de, d8, bQ, d9, z0, ch, gU, qT, qU, qV, qW, qX, ea, qY, qZ int32
	var q0, eb, ec, ed, ee, ef, eg, q1, q2, q3, q4, q5, q6, q7, q8, q9 int32
	var ra, rb, rc, rd, re, rf, rg, rh, ri, rj, gV, gW, gX, rk, rl, rm int32
	var rn, ro, rp, g, h, i, j, gY, ae, af, ag, ah, ai, aj, ak, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, eh, ei, ej, ek, el, em, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, df, r, rq, rr, rs, rt, ru int32
	var rv, rw, D, aL, L, N, aM, O, P, al, bh, Q, R, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, en, rx, ry, rz, rA, eo, rB, rC, rD, rE int32
	var rF, rG, rH, rI, rJ, rK, rL, rM, rN, z1, rO, rP, rQ, gZ, g0, rR int32
	var rS, rT, rU, rV, rW, rX, rY, rZ, r0, ci, cj, g1, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb int32
	var sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm int32
	_ = s3
	ep = 0
	sn = m.G0
	b = sn - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ep
	g2 = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[37])))
	eq = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[38])))
	sp = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, so, eq, sp)
	a = m.M
	if ct == ep {
		goto de
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < g3 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = g3 + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct
	dg = ct
dg:
	st = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	su = m.G32
	if st == su {
		goto dh
	}
	am = 0
	dh = b + 16 | 4
	di = -2147483648
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	sv = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[39])))
	if bi == 0 {
		hj = am
		goto di
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hb {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hb + 1
dj:
	sw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = m.Env.PyObject_Vectorcall(m, sw, dh, di, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	if am == 0 {
		goto A
	}
	hc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hc {
		goto A
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hd
	if hd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	he = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < he {
		goto aI
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hf
	if hf != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aI:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hg = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < hg {
		goto aJ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = hh
	if hh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aJ:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hi
	if f != 0 {
		goto dk
	}
	hj = hi
di:
	cw = 0
	rq = cw
	rr = cw
	rs = cw
	rt = hj
	ru = 400
	rv = cw
	rw = cw
dl:
	D = 0
	aL = D
	L = rq
	N = rr
	aM = D
	O = rs
	P = rt
	al = D
	bh = ru
	Q = rv
	R = rw
	aN = D
	aO = D
	aP = D
	aQ = D
	aR = D
	aS = D
	aT = D
	aU = D
	aV = D
c:
	en = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if en == 0 {
		goto B
	}
	rx = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < rx {
		goto B
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ry
	if ry != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	rz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rz {
		goto C
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rA
	if rA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eo == 0 {
		goto D
	}
	rB = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < rB {
		goto D
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = rC
	if rC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
D:
	if R == 0 {
		goto E
	}
	rD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < rD {
		goto E
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = rE
	if rE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
E:
	if N == 0 {
		goto F
	}
	rF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < rF {
		goto F
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = rG
	if rG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	if L == 0 {
		goto G
	}
	rH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < rH {
		goto G
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = rI
	if rI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if Q == 0 {
		goto H
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < rJ {
		goto H
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = rK
	if rK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	if O == 0 {
		goto I
	}
	rL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < rL {
		goto I
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = rM
	if rM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	rN = m.G1
	Fn4659(m, rN+11058, bh, rN+1823)
	a = m.M
	if al != 0 {
		goto dm
	}
	ci = aL
	cj = aM
	g1 = 0
	ck = aN
	cl = aO
	cm = aP
	cn = aQ
	co = aR
	cp = aS
	cq = aT
	cr = aU
	cs = aV
aK:
	if cl == 0 {
		goto J
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < r1 {
		goto J
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = r2
	if r2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
J:
	if ci == 0 {
		goto K
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < r3 {
		goto K
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = r4
	if r4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
K:
	if ck == 0 {
		goto L
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < r5 {
		goto L
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = r6
	if r6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
L:
	if cj == 0 {
		goto M
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < r7 {
		goto M
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = r8
	if r8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
M:
	if cs == 0 {
		goto N
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < r9 {
		goto N
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = sa
	if sa != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
N:
	if cr == 0 {
		goto O
	}
	sb = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < sb {
		goto O
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = sc
	if sc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
O:
	if cq == 0 {
		goto P
	}
	sd = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < sd {
		goto P
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = se
	if se != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
P:
	if cp == 0 {
		goto Q
	}
	sf = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < sf {
		goto Q
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = sg
	if sg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
Q:
	if co == 0 {
		goto R
	}
	sh = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < sh {
		goto R
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = si
	if si != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
R:
	if cn == 0 {
		goto S
	}
	sj = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sj {
		goto S
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = sk
	if sk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
S:
	if cm == 0 {
		goto T
	}
	sl = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < sl {
		goto T
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = sm
	if sm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
T:
	m.G0 = b + 64
	return g1
aL:
	if 1073741823 < gZ {
		goto aM
	}
	r0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = r0
	if r0 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
aM:
	ci = rO
	cj = rQ
	g1 = rP
	ck = rR
	cl = rS
	cm = rT
	cn = rU
	co = rV
	cp = rW
	cq = rX
	cr = rY
	cs = rZ
	goto aK
de:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto aN
	}
	sq = m.G20
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = m.Env.PyErr_GivenExceptionMatches(m, g4, sr)
	a = m.M
	if ss != 0 {
		goto dn
	}
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g5
	g6 = g5
do:
	cu = 0
	rq = cu
	rr = cu
	rs = g6
	rt = cu
	ru = 400
	rv = cu
	rw = cu
	goto dl
aN:
	er = Fn4666(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	if er != 0 {
		dg = er
		goto dg
	}
	g6 = 0
	goto do
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
dh:
	es = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < g7 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = g7 + 1
dp:
	g8 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < g8 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = g8 + 1
dq:
	et = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = es
	eu = 1
	ev = b + 16
	g9 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < g9 {
		am = cv
		dh = ev
		di = eu
		goto z
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ha
	if ha != 0 {
		am = cv
		dh = ev
		di = eu
		goto z
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	am = cv
	dh = ev
	di = eu
	goto z
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	sx = m.G26
	if l4 == sx {
		goto aO
	}
	sy = m.G14
	if l4 == sy {
		goto aO
	}
	sz = m.G5
	if l4 != sz {
		goto dr
	}
aO:
	sA = m.G26
	hm = base.B2i32(l4 == sA)
ds:
	if hm == 0 {
		goto dt
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < hn {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = hn + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	hr = l4
dv:
	sB = m.G26
	if l3 == sB {
		goto aP
	}
	sC = m.G14
	if l3 == sC {
		goto aP
	}
	sD = m.G5
	if l3 != sD {
		goto dw
	}
aP:
	sE = m.G26
	hu = base.B2i32(l3 == sE)
dx:
	if hu == 0 {
		goto dy
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < hv {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hv + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
U:
	sF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = Fn4954(m, hr, sF)
	a = m.M
	if S != 0 {
		goto dA
	}
	df = 0
k:
	r = 0
	aL = r
	L = r
	N = r
	aM = r
	O = df
	P = r
	al = f
	bh = 410
	Q = r
	R = r
	aN = r
	aO = r
	aP = r
	aQ = r
	aR = r
	aS = r
	aT = r
	aU = r
	aV = r
	goto c
dr:
	hk = 0
	hl = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if hl < hk {
		df = hk
		goto k
	}
	hm = hl
	goto ds
dt:
	ex = 0
	b0 = m.Env.PyList_New(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	if b0 == ex {
		df = ex
		goto k
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b0)))
	if ho < 1073741824 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b0
	dj = b0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hr = dj
	goto dv
dB:
	*(*int32)(unsafe.Add(a, uint32(b0))) = ho + 1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	hp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hp {
		dj = bj
		goto V
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hq
	if hq != 0 {
		dj = bj
		goto V
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	dj = bj
	goto V
dw:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if ht < hs {
		df = hs
		goto k
	}
	hu = ht
	goto dx
dy:
	ey = 0
	bk = m.Env.PyList_New(m, ey)
	a = m.M
	if bk == ey {
		df = ey
		goto k
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hw {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = hw + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	hx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hx {
		goto U
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hy
	if hy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto U
dA:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hz = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < hz {
		goto aQ
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = hA
	if hA != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aQ:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < hB {
		goto aR
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = hC
	if hC != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aR:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hD
	hE = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[37])))
	eB = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[40])))
	sH = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, sG, eB, sH)
	a = m.M
	if cx == hD {
		goto dD
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hF {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = hF + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	aW = cx
dF:
	sL = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	sM = m.G32
	if sL == sM {
		goto dG
	}
	hM = -2147483647
	hN = b + 20
	hO = aW
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	sN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = sN
	hP = 0
	an = Fn4655(m, hO, hN, hM, hP)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dl == hP {
		goto W
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hQ {
		goto W
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = hR
	if hR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hS = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < hS {
		goto aS
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = hT
	if hT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
aS:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hU
	if an != 0 {
		goto dI
	}
	eF = hU
aT:
	s = 0
	aL = s
	L = s
	N = s
	aM = s
	O = eF
	P = s
	al = f
	bh = 411
	Q = s
	R = s
	aN = s
	aO = S
	aP = s
	aQ = s
	aR = s
	aS = s
	aT = s
	aU = s
	aV = s
	goto c
dI:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hV
	hW = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[37])))
	eG = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[41])))
	sP = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, sO, eG, sP)
	a = m.M
	if cy == hV {
		goto dJ
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hX {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = hX + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cy
	dm = cy
dL:
	sT = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	sU = m.G32
	if sT == sU {
		goto dM
	}
	dn = -2147483647
	aX = 0
	do = b + 20
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	sV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h4 = 0
	T = Fn4655(m, sV, do, dn, h4)
	a = m.M
	if aX == h4 {
		goto Y
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < h5 {
		goto Y
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = h6
	if h6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Y:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h7 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < h7 {
		goto aU
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = h8
	if h8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if T != 0 {
		goto dN
	}
	eO = eM
aV:
	t = 0
	aL = an
	L = t
	N = t
	aM = t
	O = eO
	P = t
	al = f
	bh = 412
	Q = t
	R = t
	aN = t
	aO = S
	aP = t
	aQ = t
	aR = t
	aS = t
	aT = t
	aU = t
	aV = t
	goto c
dD:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto aW
	}
	sI = m.G20
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_GivenExceptionMatches(m, hG, sJ)
	a = m.M
	if sK != 0 {
		goto dO
	}
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hH
	eF = hH
	goto aT
aW:
	eC = Fn4666(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eC
	if eC != 0 {
		aW = eC
		goto dF
	}
	eF = 0
	goto aT
dO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
dG:
	eD = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eD
	dk = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < hI {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = hI + 1
dP:
	hJ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hJ {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hJ + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dk
	hK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hK {
		goto aX
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hL
	if hL != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aX:
	hM = 2
	hN = b + 16
	hO = dk
	goto dH
dN:
	sW = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[42])))
	sX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if ia == 0 {
		goto dR
	}
	sY = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, T, h9)
	a = m.M
	o = sY
dS:
	if o != 0 {
		goto dT
	}
	w = 0
	aL = an
	L = w
	N = w
	aM = w
	O = eM
	P = w
	al = f
	bh = 413
	Q = w
	R = w
	aN = T
	aO = S
	aP = w
	aQ = w
	aR = w
	aS = w
	aT = w
	aU = w
	aV = w
	goto c
dJ:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto aY
	}
	sQ = m.G20
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = m.Env.PyErr_GivenExceptionMatches(m, hY, sR)
	a = m.M
	if sS != 0 {
		goto dU
	}
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ
	eO = hZ
	goto aV
aY:
	eH = Fn4666(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eH
	if eH != 0 {
		dm = eH
		goto dL
	}
	eO = 0
	goto aV
dU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
dM:
	b1 = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	eI = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < h0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = h0 + 1
dV:
	h1 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < h1 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = h1 + 1
dW:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eI
	eK = 2
	eL = b + 16
	h2 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < h2 {
		dn = eK
		aX = b1
		do = eL
		goto X
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = h3
	if h3 != 0 {
		dn = eK
		aX = b1
		do = eL
		goto X
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	dn = eK
	aX = b1
	do = eL
	goto X
dR:
	sZ = m.Env.PyObject_GetAttr(m, T, h9)
	a = m.M
	o = sZ
	goto dS
dT:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ib
	s0 = m.G5
	if o != s0 {
		goto dX
	}
	ic = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ic + 21364
	s1 = m.G4
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = m.Env.PyErr_Format(m, s2, ic+107539, b)
	a = m.M
	s4 = m.G5
	eT = s4
	eU = ib
aZ:
	z = 0
	aL = an
	L = z
	N = z
	aM = eT
	O = z
	P = z
	al = f
	bh = 414
	Q = eU
	R = z
	aN = T
	aO = S
	aP = z
	aQ = z
	aR = z
	aS = z
	aT = z
	aU = z
	aV = z
	goto c
a0:
	dr = b + 16 | 4
	iq = b + 12
	ds = b + 20
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	k = bn
	c = bn
	d = bn
	eV = bn
	eW = bn
	eX = bn
a1:
	U = eV
	ao = eW
	ap = eX
a2:
	bo = 0
	tb = Fn4957(m, bm, io, b+52, b+56, b+60, ip)
	a = m.M
	switch tb + 1 {
	case 0:
		aL = an
		L = bo
		N = bo
		aM = o
		O = bo
		P = bo
		al = f
		bh = 414
		Q = bo
		R = bm
		aN = T
		aO = S
		aP = k
		aQ = c
		aR = d
		aS = bo
		aT = U
		aU = ao
		aV = ap
		goto c
	case 1:
		goto dY
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		goto Z
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ir {
		goto Z
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = is
	if is != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == it {
		goto aa
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iu {
		goto aa
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iv
	if iv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eY
	iw = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[37])))
	eZ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[43])))
	td = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, tc, eZ, td)
	a = m.M
	if cA == eY {
		goto dZ
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ix {
		E = cA
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ix + 1
	E = cA
a3:
	th = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[44])))
	ti = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if iB == 0 {
		goto d0
	}
	tj = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, u, iA)
	a = m.M
	aY = tj
d1:
	if aY != 0 {
		goto d2
	}
	e0 = 0
	ei = e0
	ej = e0
	ek = E
	el = 417
	em = e0
ab:
	a6 = ei
	a7 = ej
	a8 = bo
	a9 = ek
	ba = el
	bb = em
	bc = k
	bd = c
	be = d
	bf = 0
	bg = U
d:
	aL = an
	L = a6
	N = a7
	aM = o
	O = a8
	P = a9
	al = f
	bh = ba
	Q = bb
	R = bm
	aN = T
	aO = S
	aP = bc
	aQ = bd
	aR = be
	aS = bf
	aT = bg
	aU = u
	aV = n
	goto c
a4:
	bm = bl
	io = 0
	ip = ij
	goto a0
dX:
	id = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s5 = m.G9
	s6 = m.G1
	if id == s5 {
		goto d3
	}
	ie = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[45])))
	s7 = m.G10
	if id != s7 {
		goto d4
	}
d3:
	ig = m.Env.PyDict_Size(m, o)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(o)))
	if ih <= 1073741823 {
		goto d5
	}
	cz = o
	eR = ig
	eS = 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cz
	if cz != 0 {
		bm = cz
		io = eR
		ip = eS
		goto a0
	}
	eT = o
	eU = 0
	goto aZ
d4:
	if ie == 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	ij = 0
	bl = m.Env.PyObject_VectorcallMethod(m, ie, b+16, int32(-2147483647), ij)
	a = m.M
	if bl != 0 {
		goto d7
	}
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	eT = o
	eU = ik
	goto aZ
d5:
	ii = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ih + ii
	cz = o
	eR = ig
	eS = ii
	goto a5
l:
	cz = dp
	eR = dq
	eS = 0
	goto a5
d6:
	ta = m.Env.PyObject_GetIter(m, o)
	a = m.M
	dp = ta
	dq = 0
	goto l
d7:
	il = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	s8 = m.G13
	if il == s8 {
		goto a4
	}
	s9 = m.G11
	if il == s9 {
		goto a4
	}
	eP = m.Env.PyObject_GetIter(m, bl)
	a = m.M
	eQ = 0
	im = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < im {
		dp = eP
		dq = eQ
		goto l
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = in
	if in != 0 {
		dp = eP
		dq = eQ
		goto l
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	dp = eP
	dq = eQ
	goto l
a6:
	eh = 0
	ei = eh
	ej = eh
	ek = eh
	el = 415
	em = eh
	goto ab
e:
	a6 = bR
	a7 = bS
	a8 = bT
	a9 = bU
	ba = bV
	bb = bW
	bc = bX
	bd = bY
	be = bZ
	bf = 0
	bg = e
	goto d
b:
	bR = ae
	bS = af
	bT = ag
	bU = 0
	bV = ah
	bW = ai
	bX = k
	bY = aj
	bZ = ak
	goto e
a:
	gY = 0
	ae = gY
	af = gY
	ag = gY
	ah = g
	ai = h
	aj = i
	ak = j
	goto b
a7:
	g = rp
	h = 0
	i = c
	j = d
	goto a
a8:
	ro = 0
	bR = ro
	bS = ro
	bT = rk
	bU = rl
	bV = rm
	bW = rn
	bX = k
	bY = c
	bZ = d
	goto e
ac:
	rk = 0
	rl = gV
	rm = gW
	rn = gX
	goto a8
a9:
	a6 = rc
	a7 = rd
	a8 = re
	a9 = 0
	ba = rf
	bb = rg
	bc = k
	bd = rh
	be = ri
	bf = rj
	bg = e
	goto d
ba:
	rc = q5
	rd = 0
	re = q6
	rf = q7
	rg = q8
	rh = q9
	ri = ra
	rj = rb
	goto a9
bb:
	q4 = 0
	q5 = q1
	q6 = q4
	q7 = q2
	q8 = q4
	q9 = c
	ra = d
	rb = q3
	goto ba
m:
	q5 = 0
	q6 = eb
	q7 = ec
	q8 = ed
	q9 = ee
	ra = ef
	rb = eg
	goto ba
ad:
	gR = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = zT
	zU = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zU
	zV = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = zV
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	qE = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	zW = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	zX = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	qG = 25
	qH = 31
	qI = 2
	qJ = 7
	qK = Fn4980(m, b+16, 5, zW+zX+76, qF<<(uint(qG)%32)>>(uint(qH)%32)+int32(uint32(qF)>>(uint(qI)%32))&qJ|(qE<<(uint(qG)%32)>>(uint(qH)%32)+int32(uint32(qE)>>(uint(qI)%32))&qJ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qK
	if qK != 0 {
		goto d8
	}
	a6 = ad
	a7 = aK
	a8 = 0
	a9 = b2
	ba = 426
	bb = F
	bc = k
	bd = c
	be = d
	bf = p
	bg = e
	goto d
ae:
	a6 = gJ
	a7 = 0
	a8 = gK
	a9 = gL
	ba = gM
	bb = gN
	bc = k
	bd = gO
	be = gP
	bf = gQ
	bg = e
	goto d
af:
	gI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	zH = m.G33
	if gI != zH {
		goto d9
	}
	qD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qD {
		aK = n
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = qD + 1
	aK = n
	goto ad
bc:
	gJ = 0
	gK = qw
	gL = qx
	gM = qy
	gN = qz
	gO = qA
	gP = qB
	gQ = qC
	goto ae
bd:
	qw = 0
	qx = qs
	qy = qt
	qz = qu
	qA = c
	qB = d
	qC = qv
	goto bc
be:
	g = 434
	h = bC
	i = c
	j = d
	goto a
n:
	bR = d2
	bS = d3
	bT = d4
	bU = 0
	bV = d5
	bW = d6
	bX = k
	bY = c
	bZ = bH
	goto e
ag:
	d2 = gE
	d3 = 0
	d4 = gF
	d5 = gG
	d6 = gH
	goto n
ah:
	qr = 0
	gE = gC
	gF = qr
	gG = gD
	gH = qr
	goto ag
ai:
	gE = gB
	gF = 0
	gG = f7
	gH = a4
	goto ag
bf:
	qq = 0
	d2 = c6
	d3 = qo
	d4 = qq
	d5 = qp
	d6 = qq
	goto n
aj:
	qn = 0
	eb = qn
	ec = gz
	ed = qn
	ee = gA
	ef = l
	eg = aD
	goto m
bg:
	a6 = qi
	a7 = qj
	a8 = qk
	a9 = 0
	ba = ql
	bb = qm
	bc = k
	bd = aa
	be = l
	bf = aD
	bg = e
	goto d
bh:
	d1 = 0
	qi = d1
	qj = d1
	qk = d1
	ql = qh
	qm = d1
	goto bg
bi:
	qi = 0
	qj = bL
	qk = qf
	ql = oo
	qm = qg
	goto bg
ak:
	qe = 0
	qf = qe
	qg = qe
	goto bi
ea:
	qh = 451
	goto bh
bj:
	goto ea
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	k = ce
	c = cf
	d = cg
	eV = e
	eW = u
	eX = n
	goto a1
al:
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
	ce = gw
	cf = gx
	cg = gy
	goto g
eb:
	zh = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[49])))
	zi = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(zi)+72))
	if pl == 0 {
		goto ec
	}
	zj = m.T0[pl].(func(*base.Module, int32, int32) int32)(m, aH, pk)
	a = m.M
	aI = zj
ed:
	if aI != 0 {
		goto ee
	}
	gq = 0
	a6 = gq
	a7 = aH
	a8 = gq
	a9 = K
	ba = pd
	bb = gq
	bc = k
	bd = q
	be = l
	bf = aD
	bg = e
	goto d
bk:
	pj = 0
	qw = pj
	qx = pe
	qy = pf
	qz = pj
	qA = pg
	qB = ph
	qC = pi
	goto bc
ef:
	if d == 0 {
		goto am
	}
	nw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nw {
		goto am
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nx
	if nx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	xU = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[50])))
	xV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(xV)+72))
	if nz == 0 {
		goto eg
	}
	xW = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, e, ny)
	a = m.M
	a4 = xW
eh:
	f7 = 446
	if a4 == 0 {
		gC = c4
		gD = f7
		goto ah
	}
	nA = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[37])))
	f8 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[51])))
	xZ = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, xY, f8, xZ)
	a = m.M
	if c5 == 0 {
		goto ei
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < nB {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = nB + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c5
	dW = c5
ek:
	x3 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[52])))
	x4 = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(x4)+72))
	if nF == 0 {
		goto el
	}
	x5 = m.T0[nF].(func(*base.Module, int32, int32) int32)(m, dW, nE)
	a = m.M
	bK = x5
em:
	if bK == 0 {
		gB = c4
		goto ai
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nG = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < nG {
		goto bl
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = nH
	if nH != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bl:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nI
	nJ = m.Env.PyObject_IsInstance(m, a4, bK)
	a = m.M
	if nJ != -1 {
		goto en
	}
	d2 = nI
	d3 = bK
	d4 = 0
	d5 = f7
	d6 = a4
	goto n
f:
	f6 = 0
	ae = bI
	af = f6
	ag = f6
	ah = bJ
	ai = f6
	aj = c
	ak = d
	goto b
an:
	c4 = 0
	bH = m.Env.PyList_New(m, c4)
	a = m.M
	if bH != 0 {
		goto ef
	}
	bI = c4
	bJ = 445
	goto f
eo:
	mT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mT {
		goto bm
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mU
	if mU != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bm:
	w5 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[53])))
	w6 = m.G5
	if cV != w6 {
		goto ep
	}
	w7 = m.G5
	if B != w7 {
		goto o
	}
	cW = 1
p:
	mY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mY {
		goto bn
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mZ
	if mZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bn:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m0
	if cW == m0 {
		goto an
	}
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[54])))
	if xi == 0 {
		goto bo
	}
	xj = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[55])))
	xk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(xk)+72))
	if m2 == 0 {
		goto eq
	}
	xl = m.T0[m2].(func(*base.Module, int32, int32) int32)(m, f, m1)
	a = m.M
	I = xl
er:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	fW = 439
	if I == 0 {
		bI = bF
		bJ = fW
		goto f
	}
	xn = m.G26
	if I == xn {
		goto bp
	}
	xo = m.G14
	if I == xo {
		goto bp
	}
	xp = m.G5
	if I != xp {
		goto es
	}
bp:
	xq = m.G26
	m5 = base.B2i32(I == xq)
et:
	m6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < m6 {
		goto bq
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = m7
	if m7 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bq:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m8
	if m5 != 0 {
		goto bo
	}
	xr = m.G12
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	fX = 0
	Fn4693(m, xs, fX, fX, fX)
	a = m.M
	g = fW
	h = m8
	i = c
	j = d
	goto a
h:
	mS = 0
	ae = cS
	af = mS
	ag = mS
	ah = cT
	ai = cU
	aj = c
	ak = d
	goto b
br:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lr
	ls = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[37])))
	fy = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[56])))
	v7 = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	dK = m.Env.X_PyDict_GetItem_KnownHash(m, v6, fy, v7)
	a = m.M
	if dK == lr {
		goto eu
	}
	lt = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < lt {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = lt + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dK
ew:
	wb = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[55])))
	wc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(wc)+72))
	if ly == 0 {
		goto ex
	}
	wd = m.T0[ly].(func(*base.Module, int32, int32) int32)(m, f, lx)
	a = m.M
	b8 = wd
ey:
	fz = 433
	if b8 == 0 {
		g = fz
		h = a0
		i = c
		j = d
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wf = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	wg = m.G32
	if wf == wg {
		goto ez
	}
	a2 = 0
	dL = ds
	dM = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	wh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lD = 0
	X = Fn4655(m, wh, dL, dM, lD)
	a = m.M
	if a2 == lD {
		goto ap
	}
	lE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lE {
		goto ap
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lF
	if lF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	lG = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lG {
		goto bs
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lH
	if lH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bs:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lI = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < lI {
		goto bt
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = lJ
	if lJ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bt:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	if X == bC {
		g = fz
		h = bC
		i = c
		j = d
		goto a
	}
	wi = m.G26
	if X == wi {
		goto bu
	}
	wj = m.G14
	if X == wj {
		goto bu
	}
	wk = m.G5
	if X != wk {
		goto eA
	}
bu:
	wl = m.G26
	lN = base.B2i32(X == wl)
eB:
	lO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lO {
		goto bv
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lP
	if lP != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bv:
	if lN != 0 {
		goto eC
	}
	lQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lQ
	lR = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[37])))
	fG = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[57])))
	wn = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, wm, fG, wn)
	a = m.M
	if cM == lQ {
		goto eD
	}
	lS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lS {
		Y = cM
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = lS + 1
	Y = cM
bw:
	wr = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[55])))
	ws = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(ws)+72))
	if lW == 0 {
		goto eE
	}
	wt = m.T0[lW].(func(*base.Module, int32, int32) int32)(m, f, lV)
	a = m.M
	dN = wt
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dN
	fH = 434
	if dN == 0 {
		gV = Y
		gW = fH
		gX = bC
		goto ac
	}
	wv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ww = m.G32
	if wv == ww {
		goto eG
	}
	bD = Y
	dO = -2147483647
	dP = ds
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN
	wx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = wx
	l9 = 0
	Z = Fn4655(m, bD, dP, dO, l9)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dQ == l9 {
		goto ar
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ma {
		goto ar
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = mb
	if mb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mc = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < mc {
		goto bx
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = md
	if md != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	me = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < me {
		goto by
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mf
	if mf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
by:
	if Z == 0 {
		g = fH
		h = bC
		i = c
		j = d
		goto a
	}
	wy = m.G26
	if Z == wy {
		goto bz
	}
	wz = m.G14
	if Z == wz {
		goto bz
	}
	wA = m.G5
	if Z != wA {
		goto eH
	}
bz:
	wB = m.G26
	mj = base.B2i32(Z == wB)
eI:
	mk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mk {
		goto bA
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ml
	if ml != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bA:
	if mj == 0 {
		goto an
	}
eC:
	mm = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[37])))
	fM = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[58])))
	wD = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	cO = m.Env.X_PyDict_GetItem_KnownHash(m, wC, fM, wD)
	a = m.M
	if cO == 0 {
		goto eJ
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < mn {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = mn + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	a3 = cO
eL:
	wH = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	wI = m.G32
	if wH == wI {
		goto eM
	}
	mu = a3
	mv = -2147483648
	bE = 0
	mw = ds
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	wJ = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	if cP == 0 {
		mG = bE
		goto eO
	}
	mx = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mx {
		my = cP
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = mx + 1
	wK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	my = wK
eP:
	A = m.Env.PyObject_Vectorcall(m, mu, mw, mv, my)
	a = m.M
	if bE == 0 {
		goto as
	}
	mz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mz {
		goto as
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mA
	if mA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
as:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mB = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < mB {
		goto bB
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = mC
	if mC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mD = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < mD {
		goto bC
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = mE
	if mE != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
bC:
	mF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mF
	if A != 0 {
		goto eQ
	}
	mG = mF
eO:
	mH = 0
	rk = mH
	rl = mG
	rm = 436
	rn = mH
	goto a8
bD:
	lp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lp {
		goto bE
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lq
	if lq != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bE:
	if lo != 0 {
		goto br
	}
	dJ = 0
	v4 = m.G12
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	Fn4693(m, v5, dJ, dJ, dJ)
	a = m.M
	g = dx
	h = dJ
	i = c
	j = d
	goto a
at:
	g = 464
	h = fx
	i = c
	j = d
	goto a
bF:
	g = 470
	h = ff
	i = c
	j = d
	goto a
bG:
	v0 = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[60])))
	cL = m.Env.PyUnicode_Concat(m, v1, lj)
	a = m.M
	if cL == 0 {
		goto bF
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lk = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < lk {
		goto bH
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = ll
	if ll != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
bH:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	v2 = m.G12
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	Fn4693(m, v3, cL, b7, b7)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lm {
		g = dB
		h = b7
		i = c
		j = d
		goto a
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ln
	if ln != 0 {
		g = dB
		h = b7
		i = c
		j = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	g = dB
	h = b7
	i = c
	j = d
	goto a
q:
	li = 0
	ae = li
	af = dG
	ag = li
	ah = dH
	ai = dI
	aj = c
	ak = d
	goto b
eR:
	if kc == 0 {
		goto bI
	}
	va = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[61])))
	vb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(vb)+72))
	if kj == 0 {
		goto eS
	}
	vc = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, e, ki)
	a = m.M
	b4 = vc
eT:
	kk = 473
	if b4 == 0 {
		rp = kk
		goto a7
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < kl {
		goto bJ
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = km
	if km != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bJ:
	ve = m.G5
	if b4 != ve {
		goto bI
	}
	dC = 0
	vf = m.G12
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	Fn4693(m, vg, dC, dC, dC)
	a = m.M
	g = kk
	h = dC
	i = c
	j = d
	goto a
eU:
	u6 = m.G1
	cH = m.Env.PyObject_Repr(m, n)
	a = m.M
	if cH != 0 {
		goto eV
	}
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kh
	g = 470
	h = kh
	i = c
	j = d
	goto a
bK:
	up = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[50])))
	uq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(uq)+72))
	if ju == 0 {
		goto eW
	}
	ur = m.T0[ju].(func(*base.Module, int32, int32) int32)(m, e, jt)
	a = m.M
	bu = ur
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	a0 = 0
	if bu != 0 {
		goto eY
	}
	g = 429
	h = a0
	i = c
	j = d
	goto a
r:
	tG = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[50])))
	tH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(tH)+72))
	if i9 == 0 {
		goto eZ
	}
	tI = m.T0[i9].(func(*base.Module, int32, int32) int32)(m, e, i8)
	a = m.M
	br = tI
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	bs = 0
	cD = 422
	if br == bs {
		g = cD
		h = bs
		i = c
		j = d
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ja {
		goto bL
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jb
	if jb != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	tK = m.G5
	if br == tK {
		goto e1
	}
	tL = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[50])))
	tM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(tM)+72))
	if jd == 0 {
		goto e2
	}
	tN = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, e, jc)
	a = m.M
	ar = tN
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	if ar == 0 {
		g = cD
		h = bs
		i = c
		j = d
		goto a
	}
	tP = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[62])))
	tQ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(tQ)+72))
	if jf == 0 {
		goto e4
	}
	tR = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, ar, je)
	a = m.M
	x = tR
e5:
	if x == 0 {
		g = cD
		h = bs
		i = c
		j = d
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jg {
		goto bM
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jh
	if jh != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	tT = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[63])))
	tU = m.G5
	if cE != tU {
		goto e6
	}
	tV = m.G5
	if x != tV {
		goto s
	}
	cF = 0
t:
	jl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jl {
		goto bN
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jm
	if jm != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bN:
	if cF == 0 {
		goto bK
	}
e1:
	t5 = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[64])))
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t6 = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(t6)+72))
	if jo == 0 {
		goto e7
	}
	t7 = m.T0[jo].(func(*base.Module, int32, int32) int32)(m, fa, jn)
	a = m.M
	bt = t7
e8:
	jp = 424
	if bt == 0 {
		g = jp
		h = bs
		i = c
		j = d
		goto a
	}
	t9 = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[64])))
	p = Fn4958(m, l1, ua, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	if p == 0 {
		gV = bt
		gW = jp
		gX = bs
		goto ac
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jq {
		goto bO
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jr
	if jr != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bO:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	fb = 425
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[65])))
	F = Fn4654(m, uc)
	a = m.M
	if F == b2 {
		pe = b2
		pf = fb
		pg = c
		ph = d
		pi = p
		goto bk
	}
	fc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ud = m.G33
	if fc != ud {
		goto e9
	}
	js = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < js {
		ad = p
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = js + 1
	ad = p
	goto af
bP:
	if i7 == 0 {
		goto bK
	}
	goto r
u:
	i3 = 421
	aq = m.Env.PyObject_RichCompare(m, l6, cC, int32(2))
	a = m.M
	if aq == 0 {
		rp = i3
		goto a7
	}
	tB = m.G26
	if aq == tB {
		goto bQ
	}
	tC = m.G14
	if aq == tC {
		goto bQ
	}
	tD = m.G5
	if aq != tD {
		goto fa
	}
bQ:
	tE = m.G26
	e6 = base.B2i32(aq == tE)
fb:
	i4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < i4 {
		goto bR
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = i5
	if i5 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bR:
	i6 = 0
	if e6 < i6 {
		bI = i6
		bJ = i3
		goto f
	}
	i7 = e6
	goto bP
dY:
	iZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iZ {
		goto bS
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i0
	if i0 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bS:
	i1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if i1 <= 1073741823 {
		goto fc
	}
	ci = an
	cj = o
	g1 = f
	ck = T
	cl = S
	cm = k
	cn = c
	co = d
	cp = 0
	cq = U
	cr = ao
	cs = ap
	goto aK
dZ:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto fd
	}
	te = m.G20
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = m.Env.PyErr_GivenExceptionMatches(m, iy, tf)
	a = m.M
	if tg == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fd:
	iz = Fn4666(m, eZ)
	a = m.M
	if iz == 0 {
		goto a6
	}
	E = iz
	goto a3
d0:
	tk = m.Env.PyObject_GetAttr(m, u, iA)
	a = m.M
	aY = tk
	goto d1
d2:
	tl = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[66])))
	tm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(tm)+72))
	if iD == 0 {
		goto fe
	}
	tn = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, u, iC)
	a = m.M
	bp = tn
ff:
	if bp != 0 {
		goto fg
	}
	iE = 0
	ei = iE
	ej = aY
	ek = E
	el = 418
	em = iE
	goto ab
fe:
	to = m.Env.PyObject_GetAttr(m, u, iC)
	a = m.M
	bp = to
	goto ff
fg:
	tp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	tq = m.G32
	if tp == tq {
		goto fh
	}
	aZ = E
	dt = -2147483648
	du = dr
au:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	tr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tr
	ts = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[67])))
	if bq != 0 {
		goto fi
	}
	iU = bp
	iV = aY
	iW = aZ
fj:
	ei = iU
	ej = iV
	ek = iW
	el = 415
	em = 0
	goto ab
fh:
	e1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e1
	cB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < iF {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = iF + 1
fk:
	iG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iG {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = iG + 1
fl:
	e2 = 1
	e3 = b + 16
	iH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iH {
		aZ = cB
		dt = e2
		du = e3
		goto au
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iI
	if iI != 0 {
		aZ = cB
		dt = e2
		du = e3
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aZ = cB
	dt = e2
	du = e3
	goto au
fm:
	if U == 0 {
		goto av
	}
	iX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iX {
		goto av
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iY
	if iY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	tu = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[63])))
	tv = m.G5
	if cC != tv {
		goto fn
	}
	tw = m.G5
	if l6 != tw {
		goto u
	}
	goto r
fi:
	iJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iJ {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = iJ + 1
fo:
	tt = m.Env.PyObject_Vectorcall(m, aZ, du, dt, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = tt
	dv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dv == 0 {
		goto aw
	}
	iK = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < iK {
		goto aw
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = iL
	if iL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	iM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iM {
		goto bT
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iN
	if iN != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bT:
	iO = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iO {
		goto bU
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iP
	if iP != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bU:
	iQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iQ {
		goto bV
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iR
	if iR != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bV:
	iS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iS {
		goto bW
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iT
	if iT != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bW:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e != 0 {
		goto fm
	}
	e4 = 0
	iU = e4
	iV = e4
	iW = e4
	goto fj
fn:
	e5 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	tx = m.G25
	if e5 == tx {
		goto u
	}
	ty = m.G27
	if e5 != ty {
		goto fp
	}
	if l6 == cC {
		goto r
	}
	goto u
fp:
	tz = m.G33
	if e5 != tz {
		goto u
	}
	if l6 == cC {
		goto r
	}
	tA = m.Env.PyUnicode_Equal(m, l6, cC)
	a = m.M
	i7 = base.B2i32(tA != 0)
	goto bP
fc:
	i2 = i1 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = i2
	rO = an
	rP = f
	rQ = o
	gZ = i2
	g0 = f
	rR = T
	rS = S
	rT = k
	rU = c
	rV = d
	rW = 0
	rX = U
	rY = ao
	rZ = ap
	goto aL
fa:
	tF = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	e6 = tF
	goto fb
eZ:
	tJ = m.Env.PyObject_GetAttr(m, e, i8)
	a = m.M
	br = tJ
	goto e0
e2:
	tO = m.Env.PyObject_GetAttr(m, e, jc)
	a = m.M
	ar = tO
	goto e3
e4:
	tS = m.Env.PyObject_GetAttr(m, ar, je)
	a = m.M
	x = tS
	goto e5
fq:
	t4 = m.Env.PyUnicode_Equal(m, x, cE)
	a = m.M
	cF = base.B2i32(t4 == 0)
	goto t
s:
	as = m.Env.PyObject_RichCompare(m, x, cE, int32(3))
	a = m.M
	if as == 0 {
		gV = x
		gW = cD
		gX = bs
		goto ac
	}
	tZ = m.G26
	if as == tZ {
		goto bX
	}
	t0 = m.G14
	if as == t0 {
		goto bX
	}
	t1 = m.G5
	if as != t1 {
		goto fr
	}
bX:
	t2 = m.G26
	e8 = base.B2i32(as == t2)
fs:
	ji = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ji {
		goto bY
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jj
	if jj != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bY:
	jk = 0
	if jk <= e8 {
		cF = e8
		goto t
	}
	e9 = 0
	bR = jk
	bS = e9
	bT = e9
	bU = x
	bV = cD
	bW = e9
	bX = k
	bY = c
	bZ = d
	goto e
e6:
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tW = m.G25
	if e7 == tW {
		goto s
	}
	tX = m.G27
	if e7 != tX {
		goto ft
	}
	if x != cE {
		goto s
	}
	cF = 0
	goto t
ft:
	tY = m.G33
	if e7 != tY {
		goto s
	}
	if x != cE {
		goto fq
	}
	cF = 0
	goto t
fr:
	t3 = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	e8 = t3
	goto fs
e7:
	t8 = m.Env.PyObject_GetAttr(m, fa, jn)
	a = m.M
	bt = t8
	goto e8
e9:
	ue = m.G27
	if fc != ue {
		goto fu
	}
	uf = m.G27
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+44))
	uh = m.T0[ug].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	dw = uh
bZ:
	if dw != 0 {
		ad = dw
		goto af
	}
	qs = b2
	qt = 426
	qu = F
	qv = p
	goto bd
fu:
	ui = m.G25
	if fc == ui {
		uj = m.G25
		uk = *(*int32)(unsafe.Add(a, uint32(uj)+44))
		ul = m.T0[uk].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		dw = ul
		goto bZ
	}
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[68])))
	uo = m.Env.PyObject_Format(m, p, un)
	a = m.M
	dw = uo
	goto bZ
eW:
	us = m.Env.PyObject_GetAttr(m, e, jt)
	a = m.M
	bu = us
	goto eX
eY:
	jv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jv {
		goto b0
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jw
	if jw != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
b0:
	ut = m.G5
	if bu == ut {
		goto fv
	}
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[54])))
	if uv == 0 {
		goto br
	}
	uw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[50])))
	ux = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(ux)+72))
	if jy == 0 {
		goto fw
	}
	uy = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, e, jx)
	a = m.M
	at = uy
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	dx = 430
	if at == 0 {
		g = dx
		h = a0
		i = c
		j = d
		goto a
	}
	uA = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[69])))
	uB = *(*int32)(unsafe.Add(a, uint32(at)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if jA == 0 {
		goto fy
	}
	uC = m.T0[jA].(func(*base.Module, int32, int32) int32)(m, at, jz)
	a = m.M
	G = uC
fz:
	if G == 0 {
		g = dx
		h = a0
		i = c
		j = d
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jB {
		goto b1
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jC
	if jC != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	uE = m.G26
	if G == uE {
		goto b2
	}
	uF = m.G14
	if G == uF {
		goto b2
	}
	uG = m.G5
	if G != uG {
		goto fA
	}
b2:
	uH = m.G26
	lo = base.B2i32(G == uH)
	goto bD
fv:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jG
	jH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[37])))
	fd = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[70])))
	uJ = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, uI, fd, uJ)
	a = m.M
	if cG == jG {
		goto fB
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jI {
		V = cG
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = jI + 1
	V = cG
b3:
	uN = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[71])))
	uO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(uO)+72))
	if jM == 0 {
		goto fC
	}
	uP = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, e, jL)
	a = m.M
	bv = uP
fD:
	if bv != 0 {
		goto fE
	}
	dG = V
	dH = 466
	dI = a0
	goto q
fw:
	uz = m.Env.PyObject_GetAttr(m, e, jx)
	a = m.M
	at = uz
	goto fx
fy:
	uD = m.Env.PyObject_GetAttr(m, at, jz)
	a = m.M
	G = uD
	goto fz
fA:
	jD = 0
	jE = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if jD <= jE {
		lo = jE
		goto bD
	}
	jF = 0
	ae = jD
	af = jF
	ag = jF
	ah = dx
	ai = G
	aj = c
	ak = d
	goto b
fB:
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ == 0 {
		goto fF
	}
	uK = m.G20
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	uM = m.Env.PyErr_GivenExceptionMatches(m, jJ, uL)
	a = m.M
	if uM == 0 {
		fx = a0
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fF:
	jK = Fn4666(m, fd)
	a = m.M
	if jK == 0 {
		fx = a0
		goto at
	}
	V = jK
	goto b3
fC:
	uQ = m.Env.PyObject_GetAttr(m, e, jL)
	a = m.M
	bv = uQ
	goto fD
fE:
	uR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	uS = m.G32
	if uR == uS {
		goto fG
	}
	b3 = V
	jR = -2147483648
	jS = 0
	jT = dr
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jS
	uT = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[72])))
	if bw != 0 {
		goto fI
	}
	j4 = b3
	j5 = bv
fJ:
	j6 = 0
	ae = j6
	af = j4
	ag = j5
	ah = 464
	ai = j6
	aj = c
	ak = d
	goto b
fG:
	dy = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dy
	fe = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jN = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < jN {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = jN + 1
fK:
	jO = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < jO {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = jO + 1
fL:
	jP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jP {
		goto b4
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jQ
	if jQ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b4:
	b3 = fe
	jR = 1
	jS = dy
	jT = b + 16
	goto fH
fM:
	uV = m.G26
	if bx == uV {
		goto b5
	}
	uW = m.G14
	if bx == uW {
		goto b5
	}
	uX = m.G5
	if bx != uX {
		goto fN
	}
b5:
	uY = m.G26
	j9 = base.B2i32(bx != uY)
	dA = bx
fO:
	ka = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ka {
		goto b6
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = kb
	if kb != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	u0 = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[54])))
	if j9 != 0 {
		goto eR
	}
	if kc == 0 {
		U = e
		ao = u
		ap = n
		goto a2
	}
	u1 = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[61])))
	u2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(u2)+72))
	if ke == 0 {
		goto fP
	}
	u3 = m.T0[ke].(func(*base.Module, int32, int32) int32)(m, e, kd)
	a = m.M
	by = u3
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	ff = 0
	dB = 469
	if by == ff {
		g = dB
		h = ff
		i = c
		j = d
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kf {
		goto b7
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kg
	if kg != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	u5 = m.G5
	if by == u5 {
		U = e
		ao = u
		ap = n
		goto a2
	}
	goto eU
fI:
	jU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jU {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = jU + 1
fR:
	uU = m.Env.PyObject_Vectorcall(m, b3, jT, jR, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uU
	dz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dz == 0 {
		goto ax
	}
	jV = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < jV {
		goto ax
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = jW
	if jW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	jX = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jX {
		goto b8
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jY
	if jY != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
b8:
	jZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jZ {
		goto b9
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = j0
	if j0 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
b9:
	j1 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < j1 {
		goto ca
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = j2
	if j2 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ca:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bx != 0 {
		goto fM
	}
	j3 = 0
	j4 = j3
	j5 = j3
	goto fJ
fN:
	j7 = 0
	j8 = m.Env.PyObject_IsTrue(m, bx)
	a = m.M
	if j8 < j7 {
		fx = j7
		goto at
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j9 = base.B2i32(j8 == 0)
	dA = uZ
	goto fO
fP:
	u4 = m.Env.PyObject_GetAttr(m, e, kd)
	a = m.M
	by = u4
	goto fQ
eV:
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[68])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	u9 = m.G33
	if u8 == u9 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cH
		lj = cH
		goto bG
	}
	fg = Fn4979(m, cH, u7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fg
	if fg != 0 {
		lj = fg
		goto bG
	}
	goto bF
bI:
	vh = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[61])))
	vi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(vi)+72))
	if ko == 0 {
		goto fS
	}
	vj = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, e, kn)
	a = m.M
	au = vj
fT:
	H = 0
	b5 = 474
	if au == H {
		g = b5
		h = H
		i = c
		j = d
		goto a
	}
	vl = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[73])))
	vm = *(*int32)(unsafe.Add(a, uint32(au)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(vm)+72))
	if kq == 0 {
		goto fU
	}
	vn = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, au, kp)
	a = m.M
	fh = vn
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fh
	if fh == 0 {
		dG = au
		dH = b5
		dI = H
		goto q
	}
	kr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kr {
		goto cb
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ks
	if ks != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cb:
	kt = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[37])))
	fi = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[51])))
	vq = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, vp, fi, vq)
	a = m.M
	if cI == 0 {
		goto fW
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ku {
		av = cI
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ku + 1
	av = cI
cc:
	vu = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[74])))
	vv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(vv)+72))
	if ky == 0 {
		goto fX
	}
	vw = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, av, kx)
	a = m.M
	bz = vw
fY:
	if bz == 0 {
		dG = av
		dH = b5
		dI = H
		goto q
	}
	kz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kz {
		goto cd
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kA
	if kA != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cd:
	vy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kB = m.Env.PyObject_IsInstance(m, vy, bz)
	a = m.M
	if kB == -1 {
		cS = bz
		cT = b5
		cU = H
		goto h
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kC = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < kC {
		goto ce
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = kD
	if kD != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kE {
		goto cf
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kF
	if kF != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cf:
	if kB == 0 {
		goto fZ
	}
	vz = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[75])))
	vA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(vA)+72))
	if kH == 0 {
		goto f0
	}
	vB = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, f, kG)
	a = m.M
	v = vB
f1:
	fk = 475
	if v == 0 {
		g = fk
		h = H
		i = c
		j = d
		goto a
	}
	vD = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[61])))
	vE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(vE)+72))
	if kJ == 0 {
		goto f2
	}
	vF = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, e, kI)
	a = m.M
	a1 = vF
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	if a1 == 0 {
		cS = v
		cT = fk
		cU = H
		goto h
	}
	vH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	vI = m.G11
	if vH != vI {
		goto f4
	}
	kK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if kK <= dD {
		goto cg
	}
	if dD <= kK>>1 {
		goto cg
	}
	kL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kL {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = kL + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dD + 1
	vJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(vJ+dD<<2))) = a1
v:
	kR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kR {
		goto ch
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kS
	if kS != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ch:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kT = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < kT {
		ce = k
		cf = c
		cg = d
		goto g
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = kU
	if kU == 0 {
		gv = fl
		gw = k
		gx = c
		gy = d
		goto al
	}
	ce = k
	cf = c
	cg = d
	goto g
eS:
	vd = m.Env.PyObject_GetAttr(m, e, ki)
	a = m.M
	b4 = vd
	goto eT
fS:
	vk = m.Env.PyObject_GetAttr(m, e, kn)
	a = m.M
	au = vk
	goto fT
fU:
	vo = m.Env.PyObject_GetAttr(m, au, kp)
	a = m.M
	fh = vo
	goto fV
fW:
	kv = m.Env.PyErr_Occurred(m)
	a = m.M
	if kv == 0 {
		goto f6
	}
	vr = m.G20
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = m.Env.PyErr_GivenExceptionMatches(m, kv, vs)
	a = m.M
	if vt == 0 {
		g = b5
		h = H
		i = c
		j = d
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f6:
	kw = Fn4666(m, fi)
	a = m.M
	if kw == 0 {
		g = b5
		h = H
		i = c
		j = d
		goto a
	}
	av = kw
	goto cc
fX:
	vx = m.Env.PyObject_GetAttr(m, av, kx)
	a = m.M
	bz = vx
	goto fY
ci:
	g = 477
	h = H
	i = c
	j = d
	goto a
f7:
	lg = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < lg {
		ce = k
		cf = c
		cg = d
		goto g
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = lh
	if lh != 0 {
		ce = k
		cf = c
		cg = d
		goto g
	}
	gv = dF
	gw = k
	gx = c
	gy = d
	goto al
ay:
	ae = fs
	af = ft
	ag = fu
	ah = fv
	ai = 0
	aj = c
	ak = d
	goto b
fZ:
	kV = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[37])))
	fm = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[76])))
	vO = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cJ = m.Env.X_PyDict_GetItem_KnownHash(m, vN, fm, vO)
	a = m.M
	if cJ == 0 {
		goto f8
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kW {
		W = cJ
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kW + 1
	W = cJ
cj:
	vS = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[61])))
	vT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(vT)+72))
	if k0 == 0 {
		goto f9
	}
	vU = m.T0[k0].(func(*base.Module, int32, int32) int32)(m, e, kZ)
	a = m.M
	bA = vU
ga:
	fn = 477
	if bA == 0 {
		dG = W
		dH = fn
		dI = H
		goto q
	}
	vW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	vX = m.G32
	if vW == vX {
		goto gb
	}
	bB = 0
	b6 = W
	k5 = -2147483648
	k6 = ds
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	vY = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	if cK != 0 {
		goto gd
	}
	fs = bB
	ft = b6
	fu = bA
	fv = fn
	goto ay
f0:
	vC = m.Env.PyObject_GetAttr(m, f, kG)
	a = m.M
	v = vC
	goto f1
f2:
	vG = m.Env.PyObject_GetAttr(m, e, kI)
	a = m.M
	a1 = vG
	goto f3
ge:
	kP = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < kP {
		goto v
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = kQ
	if kQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	goto v
ck:
	fs = v
	ft = kO
	fu = 0
	fv = fk
	goto ay
f4:
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	kN = 0
	dE = m.Env.PyObject_VectorcallMethod(m, vM, b+16, int32(-2147483646), kN)
	a = m.M
	if dE != 0 {
		goto ge
	}
	kO = kN
	goto ck
cg:
	kM = 0
	vK = m.Env.PyList_Append(m, v, a1)
	a = m.M
	if vK < kM {
		kO = kM
		goto ck
	}
	goto v
f8:
	kX = m.Env.PyErr_Occurred(m)
	a = m.M
	if kX == 0 {
		goto gf
	}
	vP = m.G20
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	vR = m.Env.PyErr_GivenExceptionMatches(m, kX, vQ)
	a = m.M
	if vR == 0 {
		goto ci
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gf:
	kY = Fn4666(m, fm)
	a = m.M
	if kY == 0 {
		goto ci
	}
	W = kY
	goto cj
f9:
	vV = m.Env.PyObject_GetAttr(m, e, kZ)
	a = m.M
	bA = vV
	goto ga
gb:
	fo = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < k1 {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = k1 + 1
gg:
	k2 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < k2 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = k2 + 1
gh:
	k3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k3 {
		goto cl
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k4
	if k4 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cl:
	bB = fp
	b6 = fo
	k5 = 1
	k6 = b + 16
	goto gc
gd:
	k7 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < k7 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = k7 + 1
gi:
	vZ = m.Env.PyObject_Vectorcall(m, b6, k6, k5, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vZ
	if bB == 0 {
		goto az
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < k8 {
		goto az
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = k9
	if k9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
az:
	la = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < la {
		goto cm
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = lb
	if lb != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cm:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lc = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < lc {
		goto cn
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = ld
	if ld != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	le = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < le {
		goto co
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = lf
	if lf != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
co:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dF != 0 {
		goto f7
	}
	fr = 0
	fs = fr
	ft = fr
	fu = fr
	fv = fn
	goto ay
eu:
	lu = m.Env.PyErr_Occurred(m)
	a = m.M
	if lu == 0 {
		goto cp
	}
	v8 = m.G20
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = m.Env.PyErr_GivenExceptionMatches(m, lu, v9)
	a = m.M
	if wa != 0 {
		goto gj
	}
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lv
	g = 433
	h = lv
	i = c
	j = d
	goto a
cp:
	lw = Fn4666(m, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lw
	if lw != 0 {
		goto ew
	}
	g = 433
	h = a0
	i = c
	j = d
	goto a
gj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cp
ex:
	we = m.Env.PyObject_GetAttr(m, f, lx)
	a = m.M
	b8 = we
	goto ey
ez:
	b9 = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lz {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = lz + 1
gk:
	lA = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < lA {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = lA + 1
gl:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fB
	fD = 2
	fE = b + 16
	lB = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lB {
		a2 = b9
		dL = fE
		dM = fD
		goto ao
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = lC
	if lC != 0 {
		a2 = b9
		dL = fE
		dM = fD
		goto ao
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	a2 = b9
	dL = fE
	dM = fD
	goto ao
eA:
	lK = 0
	lL = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if lK <= lL {
		lN = lL
		goto eB
	}
	lM = 0
	ae = lK
	af = lM
	ag = lM
	ah = fz
	ai = X
	aj = c
	ak = d
	goto b
eD:
	lT = m.Env.PyErr_Occurred(m)
	a = m.M
	if lT == 0 {
		goto gm
	}
	wo = m.G20
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	wq = m.Env.PyErr_GivenExceptionMatches(m, lT, wp)
	a = m.M
	if wq == 0 {
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gm:
	lU = Fn4666(m, fG)
	a = m.M
	if lU == 0 {
		goto be
	}
	Y = lU
	goto bw
eE:
	wu = m.Env.PyObject_GetAttr(m, f, lV)
	a = m.M
	dN = wu
	goto eF
eG:
	fI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fI
	cN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < lX {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = lX + 1
gn:
	lY = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lY {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = lY + 1
gp:
	fJ = 2
	fK = b + 16
	lZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lZ {
		bD = cN
		dO = fJ
		dP = fK
		goto aq
	}
	l8 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = l8
	if l8 != 0 {
		bD = cN
		dO = fJ
		dP = fK
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	bD = cN
	dO = fJ
	dP = fK
	goto aq
eH:
	mg = 0
	mh = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if mg <= mh {
		mj = mh
		goto eI
	}
	mi = 0
	ae = mg
	af = mi
	ag = mi
	ah = fH
	ai = Z
	aj = c
	ak = d
	goto b
eJ:
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo == 0 {
		goto cq
	}
	wE = m.G20
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	wG = m.Env.PyErr_GivenExceptionMatches(m, mo, wF)
	a = m.M
	if wG != 0 {
		goto gq
	}
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mp
	g = 436
	h = mp
	i = c
	j = d
	goto a
cq:
	fN = Fn4666(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fN
	if fN != 0 {
		a3 = fN
		goto eL
	}
	g = 436
	h = bC
	i = c
	j = d
	goto a
gq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cq
eM:
	dR = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < mq {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = mq + 1
gr:
	mr = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < mr {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = mr + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dR
	ms = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ms {
		goto cr
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mt
	if mt != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cr:
	mu = dR
	mv = 1
	bE = fO
	mw = b + 16
	goto eN
eQ:
	wL = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[79])))
	wM = m.G5
	if cQ != wM {
		goto gt
	}
	wN = m.G5
	if A != wN {
		goto w
	}
	cR = 1
x:
	mM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mM {
		goto cs
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = mN
	if mN != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cs:
	if cR == 0 {
		goto an
	}
	wX = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[50])))
	wY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(wY)+72))
	if mP == 0 {
		goto gu
	}
	wZ = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, e, mO)
	a = m.M
	ax = wZ
gv:
	bF = 0
	dS = 437
	if ax == bF {
		bI = bF
		bJ = dS
		goto f
	}
	w1 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[62])))
	w2 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(w2)+72))
	if mR == 0 {
		goto gw
	}
	w3 = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, ax, mQ)
	a = m.M
	B = w3
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	if B != 0 {
		goto eo
	}
	cS = bF
	cT = dS
	cU = ax
	goto h
gy:
	wW = m.Env.PyUnicode_Equal(m, A, cQ)
	a = m.M
	cR = base.B2i32(wW != 0)
	goto x
w:
	mI = 436
	aw = m.Env.PyObject_RichCompare(m, A, cQ, int32(2))
	a = m.M
	if aw != 0 {
		goto gz
	}
	cS = 0
	cT = mI
	cU = A
	goto h
gt:
	fR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	wO = m.G25
	if fR == wO {
		goto w
	}
	wP = m.G27
	if fR != wP {
		goto gA
	}
	if A != cQ {
		goto w
	}
	cR = 1
	goto x
gA:
	wQ = m.G33
	if fR != wQ {
		goto w
	}
	if A != cQ {
		goto gy
	}
	cR = 1
	goto x
gz:
	wR = m.G26
	if aw == wR {
		goto ct
	}
	wS = m.G14
	if aw == wS {
		goto ct
	}
	wT = m.G5
	if aw != wT {
		goto gB
	}
ct:
	wU = m.G26
	fS = base.B2i32(aw == wU)
gC:
	mJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mJ {
		goto cu
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mK
	if mK != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cu:
	mL = 0
	if mL <= fS {
		cR = fS
		goto x
	}
	cS = mL
	cT = mI
	cU = A
	goto h
gB:
	wV = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	fS = wV
	goto gC
gu:
	w0 = m.Env.PyObject_GetAttr(m, e, mO)
	a = m.M
	ax = w0
	goto gv
gw:
	w4 = m.Env.PyObject_GetAttr(m, ax, mQ)
	a = m.M
	B = w4
	goto gx
gD:
	xg = m.Env.PyUnicode_Equal(m, B, cV)
	a = m.M
	cW = base.B2i32(xg != 0)
	goto p
o:
	ay = m.Env.PyObject_RichCompare(m, B, cV, int32(2))
	a = m.M
	if ay == 0 {
		bI = bF
		bJ = dS
		goto f
	}
	xb = m.G26
	if ay == xb {
		goto cv
	}
	xc = m.G14
	if ay == xc {
		goto cv
	}
	xd = m.G5
	if ay != xd {
		goto gE
	}
cv:
	xe = m.G26
	fU = base.B2i32(ay == xe)
gF:
	mV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mV {
		goto cw
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mW
	if mW != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cw:
	mX = 0
	if mX <= fU {
		cW = fU
		goto p
	}
	fV = 0
	ae = fV
	af = mX
	ag = fV
	ah = dS
	ai = fV
	aj = c
	ak = d
	goto b
ep:
	fT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	w8 = m.G25
	if fT == w8 {
		goto o
	}
	w9 = m.G27
	if fT != w9 {
		goto gG
	}
	if B != cV {
		goto o
	}
	cW = 1
	goto p
gG:
	xa = m.G33
	if fT != xa {
		goto o
	}
	if B != cV {
		goto gD
	}
	cW = 1
	goto p
gE:
	xf = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	fU = xf
	goto gF
bo:
	xt = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[55])))
	xu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	na = *(*int32)(unsafe.Add(a, uint32(xu)+72))
	if na == 0 {
		goto gH
	}
	xv = m.T0[na].(func(*base.Module, int32, int32) int32)(m, f, m9)
	a = m.M
	bG = xv
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	nb = 440
	if bG == 0 {
		bI = bF
		bJ = nb
		goto f
	}
	nc = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[64])))
	xy = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[80])))
	C = Fn4958(m, bG, xx, xy)
	a = m.M
	if C == 0 {
		bI = bF
		bJ = nb
		goto f
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nd {
		goto cx
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ne
	if ne != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cx:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cX
	xz = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[65])))
	nf = Fn4654(m, xA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nf
	cY = 441
	if nf == cX {
		c2 = cY
		c3 = cX
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	xB = m.G33
	if fY != xB {
		goto gJ
	}
	ng = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ng {
		az = C
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ng + 1
	az = C
cy:
	nh = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xN
	xO = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = xO
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	xP = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(az)+16))
	cZ = Fn4980(m, b+16, 3, xP+99, ni<<25>>31+int32(uint32(ni)>>2)&7)
	a = m.M
	if cZ != 0 {
		goto gK
	}
	qs = az
	qt = 442
	qu = cX
	qv = C
	goto bd
eq:
	xm = m.Env.PyObject_GetAttr(m, f, m1)
	a = m.M
	I = xm
	goto er
es:
	m3 = 0
	m4 = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if m4 < m3 {
		g = fW
		h = m3
		i = c
		j = d
		goto a
	}
	m5 = m4
	goto et
gH:
	xw = m.Env.PyObject_GetAttr(m, f, m9)
	a = m.M
	bG = xw
	goto gI
i:
	eb = 0
	ec = c2
	ed = c3
	ee = c
	ef = d
	eg = C
	goto m
gJ:
	xC = m.G27
	if fY != xC {
		goto gL
	}
	xD = m.G27
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+44))
	xF = m.T0[xE].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	dT = xF
cz:
	if dT != 0 {
		az = dT
		goto cy
	}
	c2 = 442
	c3 = cX
	goto i
gL:
	xG = m.G25
	if fY == xG {
		xH = m.G25
		xI = *(*int32)(unsafe.Add(a, uint32(xH)+44))
		xJ = m.T0[xI].(func(*base.Module, int32) int32)(m, C)
		a = m.M
		dT = xJ
		goto cz
	}
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[68])))
	xM = m.Env.PyObject_Format(m, C, xL)
	a = m.M
	dT = xM
	goto cz
gK:
	nj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nj {
		goto cA
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nk
	if nk != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cA:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xQ = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	xR = m.G32
	if xQ == xR {
		goto gM
	}
	xS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c0 = xS
	dU = -2147483647
	dV = iq
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cZ
	xT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	np = 0
	c1 = Fn4655(m, xT, dV, dU, np)
	a = m.M
	Fn4616(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nq {
		goto cB
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nr
	if nr != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
cB:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ns = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ns {
		goto cC
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = nt
	if nt != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
cC:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f5
	if c1 == f5 {
		q1 = f5
		q2 = cY
		q3 = C
		goto bb
	}
	cb = 0
	Fn4693(m, c1, cb, cb, cb)
	a = m.M
	nu = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < nu {
		c2 = cY
		c3 = cb
		goto i
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = nv
	if nv != 0 {
		c2 = cY
		c3 = cb
		goto i
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	c2 = cY
	c3 = cb
	goto i
gM:
	ca = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	nl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nl {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = nl + 1
gN:
	nm = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < nm {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = nm + 1
gO:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f0
	f2 = 2
	f3 = b + 8
	nn = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < nn {
		c0 = ca
		dU = f2
		dV = f3
		goto aA
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = no
	if no != 0 {
		c0 = ca
		dU = f2
		dV = f3
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
	c0 = ca
	dU = f2
	dV = f3
	goto aA
eg:
	xX = m.Env.PyObject_GetAttr(m, e, ny)
	a = m.M
	a4 = xX
	goto eh
ei:
	nC = m.Env.PyErr_Occurred(m)
	a = m.M
	if nC == 0 {
		goto cD
	}
	x0 = m.G20
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	x2 = m.Env.PyErr_GivenExceptionMatches(m, nC, x1)
	a = m.M
	if x2 != 0 {
		goto gP
	}
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nD
	gB = nD
	goto ai
cD:
	f9 = Fn4666(m, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f9
	if f9 == 0 {
		gB = c4
		goto ai
	}
	dW = f9
	goto ek
gP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cD
el:
	x6 = m.Env.PyObject_GetAttr(m, dW, nE)
	a = m.M
	bK = x6
	goto em
en:
	nK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nK {
		goto cE
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = nL
	if nL != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cE:
	nM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < nM {
		goto cF
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = nN
	if nN != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cF:
	if nJ != 0 {
		goto gQ
	}
	l = bH
y:
	yv = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[50])))
	yw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	od = *(*int32)(unsafe.Add(a, uint32(yw)+72))
	if od == 0 {
		goto gR
	}
	yx = m.T0[od].(func(*base.Module, int32, int32) int32)(m, e, oc)
	a = m.M
	aC = yx
gS:
	aD = 0
	oe = 449
	if aC == aD {
		gz = oe
		gA = c
		goto aj
	}
	yz = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[83])))
	yA = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	og = *(*int32)(unsafe.Add(a, uint32(yA)+72))
	if og == 0 {
		goto gT
	}
	yB = m.T0[og].(func(*base.Module, int32, int32) int32)(m, aC, of)
	a = m.M
	aa = yB
gU:
	if aa != 0 {
		goto gV
	}
	eb = 0
	ec = oe
	ed = aC
	ee = c
	ef = l
	eg = aD
	goto m
gQ:
	x7 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[50])))
	x8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(x8)+72))
	if nP == 0 {
		goto gW
	}
	x9 = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, e, nO)
	a = m.M
	aA = x9
gX:
	c6 = 0
	gb = 447
	if aA == c6 {
		gC = c6
		gD = gb
		goto ah
	}
	yb = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[84])))
	yc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(yc)+72))
	if nR == 0 {
		goto gY
	}
	yd = m.T0[nR].(func(*base.Module, int32, int32) int32)(m, aA, nQ)
	a = m.M
	J = yd
gZ:
	if J == 0 {
		qo = aA
		qp = gb
		goto bf
	}
	nS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < nS {
		goto cG
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nT
	if nT != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cG:
	yf = m.G26
	if J == yf {
		goto cH
	}
	yg = m.G14
	if J == yg {
		goto cH
	}
	yh = m.G5
	if J != yh {
		goto g0
	}
cH:
	yi = m.G26
	nX = base.B2i32(J == yi)
g1:
	nY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < nY {
		goto cI
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = nZ
	if nZ != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cI:
	if nX != 0 {
		goto g2
	}
	l = bH
	goto y
gW:
	ya = m.Env.PyObject_GetAttr(m, e, nO)
	a = m.M
	aA = ya
	goto gX
gY:
	ye = m.Env.PyObject_GetAttr(m, aA, nQ)
	a = m.M
	J = ye
	goto gZ
g0:
	nU = 0
	nV = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if nU <= nV {
		nX = nV
		goto g1
	}
	nW = 0
	d2 = nW
	d3 = nU
	d4 = nW
	d5 = gb
	d6 = J
	goto n
g2:
	yj = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[50])))
	yk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(yk)+72))
	if n1 == 0 {
		goto g3
	}
	yl = m.T0[n1].(func(*base.Module, int32, int32) int32)(m, e, n0)
	a = m.M
	aB = yl
g4:
	gc = 448
	if aB == 0 {
		gC = c6
		gD = gc
		goto ah
	}
	yn = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[84])))
	yo = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(yo)+72))
	if n3 == 0 {
		goto g5
	}
	yp = m.T0[n3].(func(*base.Module, int32, int32) int32)(m, aB, n2)
	a = m.M
	y = yp
g6:
	if y != 0 {
		goto g7
	}
	gE = c6
	gF = 0
	gG = gc
	gH = aB
	goto ag
g3:
	ym = m.Env.PyObject_GetAttr(m, e, n0)
	a = m.M
	aB = ym
	goto g4
g5:
	yq = m.Env.PyObject_GetAttr(m, aB, n2)
	a = m.M
	y = yq
	goto g6
g7:
	n4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < n4 {
		goto cJ
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = n5
	if n5 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cJ:
	yr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ys = m.G11
	if yr != ys {
		goto cK
	}
	yt = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, y)
	a = m.M
	if yt == 0 {
		goto cK
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if n6 <= 1073741823 {
		goto g8
	}
	cc = y
aB:
	oa = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < oa {
		l = cc
		goto y
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ob
	if ob != 0 {
		l = cc
		goto y
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	l = cc
	goto y
cL:
	if 1073741823 < gd {
		cc = dX
		goto aB
	}
	n9 = gd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = n9
	if n9 != 0 {
		cc = dX
		goto aB
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	cc = dX
	goto aB
cK:
	n8 = m.Env.PySequence_List(m, y)
	a = m.M
	if n8 == 0 {
		qo = y
		qp = gc
		goto bf
	}
	yu = *(*int32)(unsafe.Add(a, uint32(y)))
	gd = yu
	dX = n8
	goto cL
g8:
	n7 = n6 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = n7
	gd = n7
	dX = y
	goto cL
gR:
	yy = m.Env.PyObject_GetAttr(m, e, oc)
	a = m.M
	aC = yy
	goto gS
gT:
	yC = m.Env.PyObject_GetAttr(m, aC, of)
	a = m.M
	aa = yC
	goto gU
gV:
	oh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < oh {
		goto cM
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oi
	if oi != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cM:
	if c == 0 {
		goto aC
	}
	oj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oj {
		goto aC
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ok
	if ok != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	ol = m.G5
	if aa == ol {
		q = ol
		goto aD
	}
	yD = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[66])))
	yE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	on = *(*int32)(unsafe.Add(a, uint32(yE)+72))
	if on == 0 {
		goto g9
	}
	yF = m.T0[on].(func(*base.Module, int32, int32) int32)(m, u, om)
	a = m.M
	bL = yF
ha:
	oo = 450
	if bL == 0 {
		qh = oo
		goto bh
	}
	op = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[37])))
	ge = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[51])))
	yI = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	c7 = m.Env.X_PyDict_GetItem_KnownHash(m, yH, ge, yI)
	a = m.M
	if c7 == 0 {
		goto hb
	}
	oq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < oq {
		aE = c7
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = oq + 1
	aE = c7
cN:
	yM = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[85])))
	yN = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(yN)+72))
	if ou == 0 {
		goto hc
	}
	yO = m.T0[ou].(func(*base.Module, int32, int32) int32)(m, aE, ot)
	a = m.M
	gf = yO
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gf
	if gf != 0 {
		goto he
	}
	qf = 0
	qg = aE
	goto bi
aD:
	o0 = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[37])))
	gm = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[86])))
	y1 = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	da = m.Env.X_PyDict_GetItem_KnownHash(m, y0, gm, y1)
	a = m.M
	if da == 0 {
		goto hf
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < o1 {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = o1 + 1
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = da
	a5 = da
hh:
	y5 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[50])))
	y6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(y6)+72))
	if o5 == 0 {
		goto hi
	}
	y7 = m.T0[o5].(func(*base.Module, int32, int32) int32)(m, e, o4)
	a = m.M
	aG = y7
hj:
	o6 = 454
	if aG == 0 {
		gz = o6
		gA = q
		goto aj
	}
	y9 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[69])))
	za = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	o8 = *(*int32)(unsafe.Add(a, uint32(za)+72))
	if o8 == 0 {
		goto hk
	}
	zb = m.T0[o8].(func(*base.Module, int32, int32) int32)(m, aG, o7)
	a = m.M
	K = zb
hl:
	if K != 0 {
		goto hm
	}
	gp = 0
	rc = gp
	rd = aG
	re = gp
	rf = o6
	rg = gp
	rh = q
	ri = l
	rj = aD
	goto a9
g9:
	yG = m.Env.PyObject_GetAttr(m, u, om)
	a = m.M
	bL = yG
	goto ha
hb:
	or = m.Env.PyErr_Occurred(m)
	a = m.M
	if or == 0 {
		goto hn
	}
	yJ = m.G20
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	yL = m.Env.PyErr_GivenExceptionMatches(m, or, yK)
	a = m.M
	if yL == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hn:
	os = Fn4666(m, ge)
	a = m.M
	if os == 0 {
		goto ak
	}
	aE = os
	goto cN
hc:
	yP = m.Env.PyObject_GetAttr(m, aE, ot)
	a = m.M
	gf = yP
	goto hd
he:
	ov = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ov {
		goto cO
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ow
	if ow != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cO:
	yQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ox = m.Env.PyObject_IsInstance(m, bL, yQ)
	a = m.M
	if ox == -1 {
		goto ak
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oy {
		goto cP
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = oz
	if oz != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cP:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oA = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < oA {
		goto cQ
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = oB
	if oB != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cQ:
	oC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oC
	if ox != oC {
		q = aa
		goto aD
	}
	oD = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[37])))
	gh = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[87])))
	yS = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	c8 = m.Env.X_PyDict_GetItem_KnownHash(m, yR, gh, yS)
	a = m.M
	if c8 == 0 {
		goto ho
	}
	oE = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < oE {
		aF = c8
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = oE + 1
	aF = c8
cR:
	yW = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	yX = m.G32
	if yW == yX {
		goto hp
	}
	oL = -2147483648
	bM = 0
	oM = dr
	cd = aF
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bM
	yY = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c9
	if c9 == 0 {
		oW = bM
		oX = cd
		goto hr
	}
	oN = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < oN {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = oN + 1
hs:
	yZ = m.Env.PyObject_Vectorcall(m, cd, oM, oL, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yZ
	if bM == 0 {
		goto aE
	}
	oO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oO {
		goto aE
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oP
	if oP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aE:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oQ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < oQ {
		goto cS
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = oR
	if oR != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	oS = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < oS {
		goto cT
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = oT
	if oT != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cT:
	oU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if oU != 0 {
		goto ht
	}
	oV = 0
	oW = oV
	oX = oV
hr:
	gl = 0
	bR = gl
	bS = oW
	bT = gl
	bU = gl
	bV = 451
	bW = oX
	bX = k
	bY = aa
	bZ = l
	goto e
ho:
	oF = m.Env.PyErr_Occurred(m)
	a = m.M
	if oF == 0 {
		goto hu
	}
	yT = m.G20
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	yV = m.Env.PyErr_GivenExceptionMatches(m, oF, yU)
	a = m.M
	if yV == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hu:
	oG = Fn4666(m, gh)
	a = m.M
	if oG == 0 {
		goto bj
	}
	aF = oG
	goto cR
hp:
	gi = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	oH = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < oH {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = oH + 1
hv:
	oI = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < oI {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = oI + 1
hw:
	oJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < oJ {
		goto cU
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = oK
	if oK != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cU:
	oL = 1
	bM = gj
	oM = b + 16
	cd = gi
	goto hq
ht:
	oY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < oY {
		goto cV
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = oZ
	if oZ != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	q = oU
	goto aD
hf:
	o2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o2 == 0 {
		goto cW
	}
	y2 = m.G20
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	y4 = m.Env.PyErr_GivenExceptionMatches(m, o2, y3)
	a = m.M
	if y4 != 0 {
		goto hx
	}
	o3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o3
	g = 452
	h = o3
	i = q
	j = l
	goto a
cW:
	gn = Fn4666(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gn
	if gn != 0 {
		a5 = gn
		goto hh
	}
	gz = 452
	gA = q
	goto aj
hx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cW
hi:
	y8 = m.Env.PyObject_GetAttr(m, e, o4)
	a = m.M
	aG = y8
	goto hj
hk:
	zc = m.Env.PyObject_GetAttr(m, aG, o7)
	a = m.M
	K = zc
	goto hl
hm:
	o9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < o9 {
		goto cX
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = pa
	if pa != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cX:
	zd = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[50])))
	ze = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pc = *(*int32)(unsafe.Add(a, uint32(ze)+72))
	if pc == 0 {
		goto hy
	}
	zf = m.T0[pc].(func(*base.Module, int32, int32) int32)(m, e, pb)
	a = m.M
	aH = zf
hz:
	pd = 458
	if aH != 0 {
		goto eb
	}
	pe = K
	pf = pd
	pg = q
	ph = l
	pi = aD
	goto bk
hy:
	zg = m.Env.PyObject_GetAttr(m, e, pb)
	a = m.M
	aH = zg
	goto hz
ec:
	zk = m.Env.PyObject_GetAttr(m, aH, pk)
	a = m.M
	aI = zk
	goto ed
ee:
	pm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pm {
		goto cY
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pn
	if pn != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cY:
	zl = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[50])))
	zm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(zm)+72))
	if pp == 0 {
		goto hA
	}
	zn = m.T0[pp].(func(*base.Module, int32, int32) int32)(m, e, po)
	a = m.M
	aJ = zn
hB:
	pq = 459
	if aJ != 0 {
		goto hC
	}
	pr = 0
	gJ = aI
	gK = pr
	gL = K
	gM = pq
	gN = pr
	gO = q
	gP = l
	gQ = aD
	goto ae
hA:
	zo = m.Env.PyObject_GetAttr(m, e, po)
	a = m.M
	aJ = zo
	goto hB
hC:
	zp = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[62])))
	zq = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(zq)+72))
	if pt == 0 {
		goto hD
	}
	zr = m.T0[pt].(func(*base.Module, int32, int32) int32)(m, aJ, ps)
	a = m.M
	bN = zr
hE:
	if bN != 0 {
		goto hF
	}
	pu = 0
	a6 = aI
	a7 = aJ
	a8 = pu
	a9 = K
	ba = pq
	bb = pu
	bc = k
	bd = q
	be = l
	bf = aD
	bg = e
	goto d
hD:
	zs = m.Env.PyObject_GetAttr(m, aJ, ps)
	a = m.M
	bN = zs
	goto hE
hF:
	pv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pv {
		goto cZ
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pw
	if pw != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cZ:
	zt = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	zu = m.G32
	if zt == zu {
		goto hG
	}
	pB = a5
	bO = 0
	pC = dr
	pD = -2147483648
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO
	zv = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[89])))
	if bP != 0 {
		goto hI
	}
	pR = aI
	pS = bN
	pT = K
	pU = bO
hJ:
	bR = pR
	bS = 0
	bT = pS
	bU = pT
	bV = 452
	bW = pU
	bX = k
	bY = q
	bZ = l
	goto e
hG:
	dY = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	px = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < px {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = px + 1
hK:
	py = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < py {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = py + 1
hL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dY
	pz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pz {
		goto c0
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pA
	if pA != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
c0:
	pB = dY
	bO = gr
	pC = b + 16
	pD = 1
	goto hH
hM:
	if k == 0 {
		goto aF
	}
	pV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pV {
		goto aF
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = pW
	if pW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aF:
	pX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pX
	zx = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[90])))
	zy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pZ = *(*int32)(unsafe.Add(a, uint32(zy)+72))
	if pZ == pX {
		goto hN
	}
	zz = m.T0[pZ].(func(*base.Module, int32, int32) int32)(m, f, pY)
	a = m.M
	ac = zz
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ac != 0 {
		goto hP
	}
	gt = 0
	p6 = gt
	p7 = gt
	p8 = gt
hQ:
	p9 = 0
	bR = p6
	bS = p9
	bT = p7
	bU = p9
	bV = 462
	bW = p8
	bX = ab
	bY = q
	bZ = l
	goto e
hI:
	pE = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pE {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = pE + 1
hR:
	zw = m.Env.PyObject_Vectorcall(m, pB, pC, pD, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zw
	if bO == 0 {
		goto aG
	}
	pF = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < pF {
		goto aG
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = pG
	if pG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aG:
	pH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pH {
		goto c1
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pI
	if pI != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
c1:
	pJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pJ {
		goto c2
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pK
	if pK != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
c2:
	pL = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < pL {
		goto c3
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = pM
	if pM != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
c3:
	pN = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pN {
		goto c4
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = pO
	if pO != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
c4:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pP = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < pP {
		goto c5
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = pQ
	if pQ != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
c5:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = db
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab != 0 {
		goto hM
	}
	pR = db
	pS = db
	pT = db
	pU = db
	goto hJ
hN:
	zA = m.Env.PyObject_GetAttr(m, f, pY)
	a = m.M
	ac = zA
	goto hO
j:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qc = *(*int32)(unsafe.Add(a, uint32(gu)))
	if qc <= 1073741823 {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	k = ab
	c = q
	d = l
	eV = e
	eW = u
	eX = n
	goto a1
hT:
	qa = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < qa {
		goto j
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = qb
	if qb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	goto j
hP:
	zB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	zC = m.G11
	if zB != zC {
		goto hU
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if p0 <= dZ {
		goto c6
	}
	if dZ <= p0>>1 {
		goto c6
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < p1 {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = p1 + 1
hV:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = dZ + 1
	zD = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(zD+dZ<<2))) = ab
	goto j
c7:
	p5 = 0
	p6 = p4
	p7 = p5
	p8 = p5
	goto hQ
hU:
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	p3 = 0
	d0 = m.Env.PyObject_VectorcallMethod(m, zG, b+16, int32(-2147483646), p3)
	a = m.M
	if d0 != 0 {
		goto hT
	}
	p4 = p3
	goto c7
c6:
	p2 = 0
	zE = m.Env.PyList_Append(m, ac, ab)
	a = m.M
	if zE < p2 {
		p4 = p2
		goto c7
	}
	goto j
hS:
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = qd
	if qd != 0 {
		ce = ab
		cf = q
		cg = l
		goto g
	}
	gv = gu
	gw = ab
	gx = q
	gy = l
	goto al
d9:
	zI = m.G27
	if gI != zI {
		goto hW
	}
	zJ = m.G27
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+44))
	zL = m.T0[zK].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	d7 = zL
c8:
	if d7 != 0 {
		aK = d7
		goto ad
	}
	gJ = ad
	gK = 0
	gL = b2
	gM = 426
	gN = F
	gO = c
	gP = d
	gQ = p
	goto ae
hW:
	zM = m.G25
	if gI == zM {
		zN = m.G25
		zO = *(*int32)(unsafe.Add(a, uint32(zN)+44))
		zP = m.T0[zO].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		d7 = zP
		goto c8
	}
	zQ = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[68])))
	zS = m.Env.PyObject_Format(m, n, zR)
	a = m.M
	d7 = zS
	goto c8
d8:
	qL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qL {
		goto c9
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qM
	if qM != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
c9:
	qN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < qN {
		goto da
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = qO
	if qO != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
da:
	zY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	zZ = m.G32
	if zY == zZ {
		goto hX
	}
	de = 0
	d8 = -2147483647
	bQ = F
	d9 = iq
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = de
	z0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z0
	ch = Fn4655(m, bQ, d9, d8, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	Fn4616(m, de)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qT = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < qT {
		goto db
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = qU
	if qU != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
db:
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qV
	qW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qW {
		goto dc
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qX
	if qX != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dc:
	if ch == 0 {
		q1 = qV
		q2 = fb
		q3 = p
		goto bb
	}
	ea = 0
	Fn4693(m, ch, ea, ea, ea)
	a = m.M
	qY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < qY {
		goto dd
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = qZ
	if qZ != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
dd:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q0
	eb = ea
	ec = fb
	ed = q0
	ee = c
	ef = d
	eg = p
	goto m
hX:
	dc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	qP = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < qP {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = qP + 1
hY:
	qQ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < qQ {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = qQ + 1
hZ:
	gS = 2
	gT = b + 8
	qR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < qR {
		de = dd
		d8 = gS
		bQ = dc
		d9 = gT
		goto aH
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = qS
	if qS != 0 {
		de = dd
		d8 = gS
		bQ = dc
		d9 = gT
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	de = dd
	d8 = gS
	bQ = dc
	d9 = gT
	goto aH
dm:
	z1 = *(*int32)(unsafe.Add(a, uint32(al)))
	rO = aL
	rP = 0
	rQ = aM
	gZ = z1
	g0 = al
	rR = aN
	rS = aO
	rT = aP
	rU = aQ
	rV = aR
	rW = aS
	rX = aT
	rY = aU
	rZ = aV
	goto aL
}
func Fn5040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, rA, b, c, dH, g2, rB, rC, g3, dI, rD, rE, rF, g4, dJ, g5 int32
	var rG, rH, a2, rI, rJ, rK, rL, g6, g7, g8, g9, aF, a3, ha, a4, rM int32
	var hb, rN, rO, rP, rQ, dK, rR, hc, hd, dL, rS, rT, he, hf, rU, rV int32
	var dM, rW, rX, hg, rY, rZ, dN, hh, a5, r0, r1, r2, r3, hi, hj, hk int32
	var dO, hl, hm, hn, r4, dP, r5, a6, ho, hp, r6, r7, r8, hq, H, r9 int32
	var sa, dQ, dR, hr, hs, ht, hu, a7, hv, hw, sb, sc, hx, sd, ce, hy int32
	var hz, hA, hB, an, dS, se, sf, sg, sh, hC, hD, si, cf, hE, hF, hG int32
	var hH, dT, hI, sj, sk, hJ, hK, aG, sl, aH, dU, sm, sn, dV, a8, hL int32
	var hM, dW, dX, dY, hN, hO, cg, ch, a9, so, sp, hP, hQ, hR, dZ, hS int32
	var hT, ao, sq, sr, ss, st, hU, hV, su, ci, hW, hX, hY, sv, sw, cj int32
	var hZ, ba, ck, bb, aI, sx, h0, d0, h1, sy, h2, h3, h4, sz, d1, sA int32
	var bc, h5, h6, sB, sC, sD, h7, S, sE, h8, h9, ia, ib, v, bd, ic int32
	var sF, sG, id, ie, ig, d2, ih, d3, sH, ii, d4, cl, ij, I, be, sI int32
	var sJ, ik, sK, d5, il, d6, im, d7, in, cm, d8, io, sL, sM, sN, d9 int32
	var ip, iq, ir, is, ea, it, iu, sO, sP, iv, iw, sQ, eb, sR, bf, ix int32
	var iy, sS, sT, sU, iz, ec, cn, sV, sW, ed, ee, iA, iB, ef, eg, eh int32
	var iC, iD, co, cp, sX, sY, sZ, s0, iE, x, cq, iF, iG, ei, iH, iI int32
	var iJ, s1, ej, s2, iK, iL, iM, s3, s4, s5, s6, s7, iN, iO, iP, iQ int32
	var iR, cr, cs, iS, iT, ek, iU, s8, el, s9, bg, iV, iW, ta, tb, tc int32
	var iX, J, td, te, ct, em, iY, iZ, i0, i1, bh, i2, i3, i4, tf, i5 int32
	var tg, cu, i6, i7, i8, i9, ja, ap, th, ti, tj, tk, jb, jc, tl, cv int32
	var jd, je, jf, jg, cw, tm, en, jh, tn, to, eo, ep, k, cx, aJ, aq int32
	var tp, bi, ji, jj, jk, tq, tr, cy, jl, jm, jn, ts, tt, jo, jp, eq int32
	var jq, tu, er, es, jr, tv, js, cz, jt, ju, bj, tw, jv, tx, ty, tz int32
	var tA, et, tB, tC, jw, bk, tD, tE, tF, tG, eu, jx, jy, jz, tH, tI int32
	var tJ, ev, jA, cA, jB, bl, jC, bm, bn, jD, jE, w, jF, jG, tK, cB int32
	var jH, tL, jI, tM, aK, bo, tN, jJ, tO, tP, jK, jL, ew, jM, jN, bp int32
	var bq, br, cC, tQ, jO, jP, cD, jQ, jR, jS, cE, jT, jU, cF, tR, tS int32
	var tT, tU, tV, tW, A, ex, jV, tX, jW, ey, jX, tY, jY, tZ, jZ, ez int32
	var t0, j0, t1, t2, ar, j1, j2, t3, t4, j3, j4, j5, j6, cG, eA, cH int32
	var eB, j7, j8, j9, eC, t5, t6, t7, t8, t9, ka, cI, kb, kc, eD, bs int32
	var ua, ub, uc, ud, kd, ke, kf, ue, eE, kg, uf, ug, kh, ki, uh, eF int32
	var ui, bt, kj, kk, uj, uk, ul, kl, eG, aL, km, um, un, kn, ko, kp int32
	var kq, cJ, kr, ks, uo, kt, eH, eI, eJ, ku, kv, d, kw, cK, as, eK int32
	var aM, kx, at, up, uq, ky, ur, eL, kz, eM, kA, eN, kB, cL, eO, kC int32
	var us, ut, uu, kD, kE, cM, eP, kF, uv, kG, eQ, kH, uw, kI, ux, kJ int32
	var E, cN, kK, kL, eR, kM, kN, uy, eS, uz, bu, kO, kP, uA, uB, uC int32
	var kQ, eT, kR, cO, uD, uE, eU, bv, kS, kT, eV, eW, eX, kU, kV, cP int32
	var cQ, T, uF, uG, kW, F, kX, kY, eY, kZ, k0, aN, k1, k2, uH, uI int32
	var k3, k4, k5, k6, eZ, uJ, k7, uK, e0, cR, cS, k8, cT, bw, K, U int32
	var bx, uL, uM, k9, uN, e1, la, e2, lb, e3, lc, e4, ld, le, lf, uO int32
	var uP, uQ, e5, lg, lh, cU, uR, li, lj, lk, ll, e6, uS, uT, e7, lm int32
	var ln, lo, e8, uU, e9, lp, uV, uW, uX, cV, lq, uY, cW, lr, ls, lt int32
	var lu, lv, uZ, fa, u0, by, lw, lx, u1, u2, u3, ly, fb, lz, lA, cX int32
	var lB, lC, lD, lE, u4, fc, u5, bz, lF, lG, u6, u7, u8, lH, fd, lI int32
	var fe, cY, u9, lJ, ff, lK, lL, lM, lN, lO, va, fg, vb, bA, lP, lQ int32
	var vc, vd, ve, fh, fi, V, vf, vg, fj, aO, lR, lS, fk, fl, lT, lU int32
	var cZ, c0, au, vh, vi, lV, vj, c1, lW, lX, lY, lZ, fm, c2, l3, vk int32
	var l4, c3, l5, l6, vl, aP, vm, vn, vo, l7, l8, vp, c4, l9, ma, mb int32
	var mc, md, vq, fn, vr, bB, me, mf, vs, vt, vu, mg, fo, c5, vv, mh int32
	var vw, vx, vy, vz, vA, aQ, fp, mi, mj, fq, fr, fs, mk, ml, c6, c7 int32
	var W, vB, vC, mm, vD, mn, mo, mp, ft, mq, mr, ms, mt, fu, mu, mv int32
	var mw, c8, mx, my, mz, mA, vE, fv, vF, bC, mB, mC, vG, vH, vI, mD int32
	var fw, mE, mF, vJ, mG, fx, mH, mI, mJ, vK, mK, fy, vL, mL, vM, vN int32
	var fz, mM, fA, vO, vP, fB, mN, fC, mO, mP, vQ, fD, vR, bD, mQ, mR int32
	var vS, vT, vU, mS, fE, mT, L, X, vV, vW, vX, mU, vY, l, mV, fF int32
	var mW, mX, mY, mZ, m0, vZ, v0, m1, m2, fG, m3, v1, m4, fH, m5, m6 int32
	var m7, bE, v2, v3, v4, v5, fI, m8, m9, v6, v7, v8, c9, na, fJ, nb int32
	var bF, nc, nd, ne, nf, ng, nh, fK, ni, v9, fL, Y, wa, nj, nk, fM int32
	var nl, nm, fN, wb, nn, no, wc, wd, we, np, wf, wg, wh, fO, nq, nr int32
	var ns, nt, nu, nv, bG, bH, nw, da, nx, ny, fP, wi, nz, nA, nB, bI int32
	var wj, fQ, nC, wk, wl, nD, fR, nE, wm, nF, fS, nG, nH, nI, wn, fT int32
	var wo, bJ, fU, nJ, nK, wp, wq, wr, fV, db, ws, bK, dc, wt, nL, wu int32
	var wv, ww, G, nM, nN, fW, nO, wx, wy, dd, nP, de, nQ, nR, Z, nS int32
	var nT, wz, fX, wA, bL, nU, nV, wB, wC, wD, fY, nW, nX, nY, wE, wF int32
	var wG, wH, nZ, n0, fZ, n1, n2, df, n3, f0, n4, n5, n6, n7, wI, f1 int32
	var wJ, bM, n8, n9, wK, wL, wM, f2, bN, wN, oa, ob, f3, wO, f4, oc int32
	var wP, wQ, wR, f5, od, f6, oe, wS, wT, f7, of, f8, og, oh, oi, oj int32
	var wU, f9, wV, wW, ok, ol, om, aR, bO, aS, wX, wY, wZ, w0, w1, w2 int32
	var ga, gb, w3, aa, w4, w5, gc, gd, on, oo, op, oq, bP, or, ge, os int32
	var w6, aT, ot, ou, gf, w7, w8, ov, ow, gg, ox, oy, gh, oz, oA, oB int32
	var w9, xa, xb, xc, oC, oD, xd, xe, xf, oE, gi, n, gj, oF, xg, xh int32
	var oG, oH, dg, oI, xi, oJ, gk, oK, oL, bQ, xj, xk, xl, xm, gl, oM int32
	var oN, oO, xn, xo, xp, dh, oP, gm, oQ, oR, gn, oS, bR, bS, oT, oU int32
	var y, oV, oW, xq, gp, ab, bT, oX, oY, oZ, o0, xr, o1, o2, xs, xt int32
	var xu, xv, xw, o3, o4, o5, o6, o7, av, bU, di, o8, o9, dj, pa, pb int32
	var dk, bV, xx, gq, pc, xy, xz, pd, gr, pe, pf, xA, gs, pg, xB, xC int32
	var ph, gt, pi, pj, N, O, pk, pl, xD, gu, xE, bW, pm, pn, xF, xG int32
	var xH, gv, gw, ac, xI, xJ, gx, aU, po, pp, gy, gz, pq, pr, dl, dm int32
	var aw, xK, xL, xM, xN, ax, ps, xO, dn, pt, pu, pv, pw, px, py, pz int32
	var P, pA, xP, xQ, pB, pC, bX, pD, xR, pE, gA, pF, pG, bY, xS, xT int32
	var xU, xV, gB, pH, pI, pJ, xW, xX, xY, bZ, pK, gC, pL, pM, gD, pN int32
	var b0, b1, gE, pO, pP, pQ, pR, pS, gF, pT, pU, gG, pV, xZ, gH, aV int32
	var x0, b2, pW, gI, pX, pY, gJ, pZ, x1, p0, p1, x2, x3, x4, p2, x5 int32
	var x6, x7, gK, p3, p4, p5, p6, p7, p8, p9, b3, b4, b5, qa, do, qb int32
	var qc, dp, qd, qe, qf, b6, x8, x9, ya, yb, qg, qh, qi, yc, yd, ye int32
	var yf, qj, gL, yg, qk, yh, yi, dq, ql, qm, yj, yk, yl, gM, qn, qo int32
	var qp, qq, ad, ym, yn, dr, gN, qr, qs, qt, qu, ay, qv, qw, qx, yo int32
	var yp, yq, yr, ys, az, qy, yt, qz, qA, qB, qC, gO, qD, qE, qF, Q int32
	var qG, qH, yu, yv, qI, qJ, b7, qK, yw, qL, gP, qM, qN, b8, yx, yy int32
	var yz, yA, gQ, qO, qP, qQ, yB, yC, yD, b9, qR, gR, qS, qT, gS, qU int32
	var gT, gU, gV, qV, qW, gW, z, gX, qX, qY, gY, yE, gZ, aW, ca, qZ int32
	var q0, q1, q2, yF, q3, q4, yG, yH, yI, q5, yJ, yK, q6, q7, ds, dt int32
	var du, q8, dv, yL, q9, g0, yM, ra, yN, yO, aA, rb, yP, yQ, yR, rc int32
	var rd, dw, yS, g1, re, yT, rf, yU, rg, rh, aB, aC, aD, dx, B, C int32
	var D, ri, aX, dy, dz, dA, dB, rj, rk, e, f, aY, aZ, a0, g, h int32
	var i, j, dC, rl, rm, p, q, o, r, s, t, u, dD, rn, ro, ae int32
	var af, ag, ah, ai, aj, ak, rp, rq, a1, cb, aE, cc, al, am, dE, rr int32
	var rs, rt, ru, rv, rw, yV, rx, cd, dF, dG, yW, ry, rz int32
	var yX, yY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s7, tG, tJ, t9, vy, v5, v8, we, xm, xp, xu, xV, xY, x4, yA, yD
	_ = yI
	R = 0
	rA = m.G0
	b = rA - 320
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = R
	dH = b + 276
	g2 = b + 272 | 4
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch rB {
	case 0:
		goto cy
	case 1:
		goto cz
	case 2:
		goto cA
	default:
		ry = b
		rz = R
	}
cB:
	m.G0 = ry + 320
	return rz
x:
	yW = *(*int32)(unsafe.Add(a, uint32(dG)+316))
	ry = dG
	rz = yW
	goto cB
k:
	*(*int32)(unsafe.Add(a, uint32(cd)+56)) = -1
	Fn4670(m, cd)
	a = m.M
	dG = dF
	goto x
h:
	dE = *(*int32)(unsafe.Add(a, uint32(aE)+304))
	if dE == 0 {
		goto y
	}
	rr = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < rr {
		goto y
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = rs
	if rs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
y:
	if al == 0 {
		goto z
	}
	rt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < rt {
		goto z
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ru
	if ru != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
z:
	if am == 0 {
		goto A
	}
	rv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < rv {
		goto A
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = rw
	if rw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	yV = *(*int32)(unsafe.Add(a, uint32(cb)+88))
	if yV == 0 {
		cd = a1
		dF = aE
		goto k
	}
	Fn4949(m, 0)
	a = m.M
	rx = m.G1
	Fn4659(m, rx+23169, cc, rx+1823)
	a = m.M
	cd = a1
	dF = aE
	goto k
i:
	if ai == 0 {
		a1 = ae
		cb = af
		aE = ag
		cc = ah
		al = aj
		am = ak
		goto h
	}
	rp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < rp {
		a1 = ae
		cb = af
		aE = ag
		cc = ah
		al = aj
		am = ak
		goto h
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = rq
	if rq != 0 {
		a1 = ae
		cb = af
		aE = ag
		cc = ah
		al = aj
		am = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	a1 = ae
	cb = af
	aE = ag
	cc = ah
	al = aj
	am = ak
	goto h
c:
	dD = *(*int32)(unsafe.Add(a, uint32(o)+308))
	if dD == 0 {
		ae = p
		af = q
		ag = o
		ah = r
		ai = s
		aj = t
		ak = u
		goto i
	}
	rn = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < rn {
		ae = p
		af = q
		ag = o
		ah = r
		ai = s
		aj = t
		ak = u
		goto i
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = ro
	if ro != 0 {
		ae = p
		af = q
		ag = o
		ah = r
		ai = s
		aj = t
		ak = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	ae = p
	af = q
	ag = o
	ah = r
	ai = s
	aj = t
	ak = u
	goto i
b:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dC == 0 {
		goto B
	}
	rl = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < rl {
		goto B
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = rm
	if rm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
B:
	p = l0
	q = l1
	o = b
	r = g
	s = h
	t = i
	u = j
	goto c
f:
	g = aY
	h = aZ
	i = a0
	j = 0
	goto b
a:
	aY = e
	aZ = f
	a0 = 0
	goto f
as:
	e = 1311
	f = 0
	goto a
at:
	e = 1318
	f = aI
	goto a
l:
	rj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < rj {
		goto au
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = rk
	if rk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
au:
	g = dy
	h = dz
	i = dA
	j = dB
	goto b
d:
	ri = 0
	aX = B
	dy = C
	dz = D
	dA = ri
	dB = ri
	goto l
g:
	dx = 0
	if aB != 0 {
		aX = aB
		dy = aC
		dz = aD
		dA = dx
		dB = dx
		goto l
	}
	g = aC
	h = aD
	i = dx
	j = dx
	goto b
C:
	aB = v
	aC = 1320
	aD = 0
	goto g
av:
	B = rh
	C = 1324
	D = 0
	goto d
aw:
	ym = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	yn = m.G32
	if ym == yn {
		goto cC
	}
	ay = 0
	qv = ad
	qw = b + 272 | 4
	qx = -2147483648
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ay
	yo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = yo
	yp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = yp
	yq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = yq
	yr = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = yr
	ys = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[91])))
	if az == 0 {
		qG = ay
		goto cE
	}
	qy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qy {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = qy + 1
cF:
	yt = m.Env.PyObject_Vectorcall(m, qv, qw, qx, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = yt
	if ay == 0 {
		goto D
	}
	qz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qz {
		goto D
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qA
	if qA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	qB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qB {
		goto ax
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = qC
	if qC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ax:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+304))
	qD = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < qD {
		goto ay
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = qE
	if qE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
ay:
	qF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = qF
	Q = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if Q != 0 {
		goto cG
	}
	qG = qF
cE:
	aB = qG
	aC = 1335
	aD = 0
	goto g
az:
	g = 1348
	h = qp
	i = qq
	j = 0
	goto b
aA:
	as = ku
	eK = kv
	aM = kw
aB:
	switch eK {
	case 0:
		goto cH
	default:
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = as
	pe = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < pe {
		goto aC
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = pf
	if pf != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	xA = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[92])))
	pg = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < pg {
		ph = gs
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = pg + 1
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[92])))
	ph = xC
cI:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < pi {
		N = as
		O = aM
		goto e
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = pj
	if pj != 0 {
		N = as
		O = aM
		goto e
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
	N = as
	O = aM
e:
	pk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = pk
	pl = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[37])))
	gu = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[93])))
	xE = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, xD, gu, xE)
	a = m.M
	if bW == pk {
		goto cJ
	}
	pm = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < pm {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = pm + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bW
	ac = bW
cL:
	xI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	xJ = m.G32
	if xI == xJ {
		goto cM
	}
	dl = -2147483648
	dm = g2
	aw = ac
E:
	xK = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = xK
	xL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = xL
	yY = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = yY
	xM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = xM
	xN = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[91])))
	if ax == 0 {
		goto F
	}
	ps = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ps {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ps + 1
cN:
	xO = m.Env.PyObject_Vectorcall(m, aw, dm, dl, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = xO
	dn = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dn == 0 {
		goto G
	}
	pt = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < pt {
		goto G
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = pu
	if pu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	pv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < pv {
		goto aD
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = pw
	if pw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aD:
	px = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < px {
		goto aE
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = py
	if py != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aE:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = pz
	P = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if P == pz {
		goto F
	}
	pA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	xP = m.G13
	if pA == xP {
		goto cO
	}
	xQ = m.G11
	if pA != xQ {
		goto cP
	}
	pB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if pB != 2 {
		bY = pB
		goto aF
	}
	pC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(pC)))
	pD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < pD {
		pE = pC
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = pD + 1
	xR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	pE = xR
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bX
	gA = *(*int32)(unsafe.Add(a, uint32(pE)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(gA)))
	if pF <= 1073741823 {
		pM = pF
		gD = gA
		pN = bX
		goto aG
	}
	b0 = gA
	b1 = bX
aH:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+308))
	pO = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < pO {
		b3 = b + 308
		b4 = b0
		b5 = b1
		goto m
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = pP
	pQ = b + 308
	if pP == 0 {
		p6 = pQ
		p7 = b0
		p8 = gE
		p9 = b1
		goto aI
	}
	b3 = pQ
	b4 = b0
	b5 = b1
m:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b3))) = qa
	do = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b5
	if do == qa {
		goto H
	}
	qb = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < qb {
		goto H
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = qc
	if qc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
H:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b4
	qd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = qd
	if dp == qd {
		goto I
	}
	qe = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < qe {
		goto I
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = qf
	if qf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
I:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	x8 = m.G26
	if b6 == x8 {
		goto aJ
	}
	x9 = m.G14
	if b6 == x9 {
		goto aJ
	}
	ya = m.G5
	if b6 != ya {
		goto cR
	}
aJ:
	yb = m.G26
	qi = base.B2i32(b6 == yb)
cS:
	if qi == 0 {
		goto cT
	}
	yc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	yd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ye = m.Env.PyList_Extend(m, yc, yd)
	a = m.M
	if ye != -1 {
		goto aK
	}
	e = 1370
	f = d
	goto a
J:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ua = m.G26
	if bs == ua {
		goto aL
	}
	ub = m.G14
	if bs == ub {
		goto aL
	}
	uc = m.G5
	if bs != uc {
		goto cU
	}
aL:
	ud = m.G26
	kf = base.B2i32(bs == ud)
cV:
	if kf == 0 {
		goto cW
	}
	ue = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[92])))
	kg = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kg {
		kh = eE
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = kg + 1
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[92])))
	kh = ug
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kh
	ki = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[37])))
	eF = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[93])))
	ui = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, uh, eF, ui)
	a = m.M
	if bt == 0 {
		goto cY
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kj {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = kj + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bt
	ad = bt
	goto aw
aM:
	kb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kb {
		goto aN
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kc
	if kc != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	eD = ka
	goto J
K:
	k = eo
	cx = ep
L:
	switch cx {
	case 0:
		goto c0
	case 1:
		goto c1
	default:
	}
	jn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ts = m.G13
	if jn == ts {
		goto c2
	}
	tt = m.G11
	if jn != tt {
		goto c3
	}
	jo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jo != 3 {
		bk = jo
		goto aO
	}
	jp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jq {
		er = jp
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = jq + 1
	tu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	er = tu
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eq
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < jr {
		js = er
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = jr + 1
	tv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	js = tv
c5:
	cz = *(*int32)(unsafe.Add(a, uint32(js)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jt {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = jt + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cz
	bm = cz
	bn = es
aP:
	jD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jD {
		bp = k
		bq = bm
		br = bn
		goto n
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jE
	if jE == 0 {
		ew = k
		jM = bm
		jN = bn
		goto aQ
	}
	bp = k
	bq = bm
	br = bn
n:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = tQ
	if cC == 0 {
		goto M
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jO {
		goto M
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jP
	if jP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
M:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = br
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jQ
	if cD == jQ {
		goto N
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jR {
		goto N
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jS
	if jS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
N:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bq
	if cE == 0 {
		goto O
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jT {
		goto O
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jU
	if jU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
O:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cF
	tR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	tS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tT = *(*int32)(unsafe.Add(a, uint32(c)+84))
	tU = m.Env.PyObject_SetItem(m, tR, tS, tT)
	a = m.M
	if cF <= tU {
		goto c7
	}
	e = 1328
	f = cF
	goto a
aR:
	hg = 0
	rY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rZ = m.Env.PyObject_Size(m, rY)
	a = m.M
	switch rZ + 1 {
	case 0:
		g = 1309
		h = dJ
		i = hg
		j = hg
		goto b
	default:
	case 2:
		goto c8
	}
	dN = m.G14
	hh = *(*int32)(unsafe.Add(a, uint32(dN)))
	if hh < 1073741824 {
		ba = dN
		ck = hh
		goto o
	}
	bb = dN
p:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bb
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aI
	sx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h0 = Fn4965(m, sx, aI, aI)
	a = m.M
	if h0 != 0 {
		goto c9
	}
	e = 1314
	f = aI
	goto a
aS:
	if hf != 0 {
		goto aR
	}
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[94])))
	dM = 0
	rW = m.G12
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	Fn4693(m, rX, rV, dM, dM)
	a = m.M
	e = 1307
	f = dM
	goto a
cA:
	hd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dL
	if l2 == dL {
		qp = hd
		qq = dL
		goto az
	}
	rS = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l2
	rT = *(*int32)(unsafe.Add(a, uint32(c)+100))
	he = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < he {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = he + 1
da:
	ku = l2
	kv = 1
	d = hd
	kw = rS
	cK = rT
	goto aA
cz:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g9
	if l2 != 0 {
		goto db
	}
	a3 = 1324
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ha == 0 {
		e = a3
		f = aF
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	if a4 == 0 {
		e = a3
		f = aF
		goto a
	}
	rM = m.G63
	hb = *(*int32)(unsafe.Add(a, uint32(rM)))
	if a4 == hb {
		goto dc
	}
	rN = m.G15
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = m.G35
	if a4 == rO {
		e = a3
		f = aF
		goto a
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	if a4 == rQ {
		e = a3
		f = aF
		goto a
	}
	dK = 0
	rR = Fn4694(m, a4, hb)
	a = m.M
	if rR == dK {
		g = a3
		h = aF
		i = dK
		j = dK
		goto b
	}
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	ka = l2
	cI = g9
	goto aM
cy:
	rC = m.G5
	if l2 == rC {
		goto dd
	}
	g3 = 1300
	dI = 0
	if l2 == dI {
		e = g3
		f = dI
		goto a
	}
	rD = m.G1
	rE = m.G16
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	m.Env.PyErr_SetString(m, rF, rD+68829)
	a = m.M
	e = g3
	f = dI
	goto a
dd:
	g4 = m.Env.PyDict_New(m)
	a = m.M
	if g4 == 0 {
		e = 1305
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g4
	dJ = 0
	g5 = m.Env.PyList_New(m, dJ)
	a = m.M
	if g5 == 0 {
		e = 1306
		f = dJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g5
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[54])))
	if rH == 0 {
		goto aR
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rI = m.G26
	if a2 == rI {
		goto aT
	}
	rJ = m.G14
	if a2 == rJ {
		goto aT
	}
	rK = m.G5
	if a2 != rK {
		goto de
	}
aT:
	rL = m.G26
	hf = base.B2i32(a2 == rL)
	goto aS
de:
	g6 = 0
	g7 = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if g6 <= g7 {
		hf = g7
		goto aS
	}
	g8 = 0
	g = 1307
	h = g8
	i = g6
	j = g8
	goto b
db:
	hc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hc {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hc + 1
df:
	eo = l2
	ep = 2
	goto K
o:
	*(*int32)(unsafe.Add(a, uint32(ba))) = ck + 1
	bb = ba
	goto p
c8:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	r0 = m.G26
	if a5 == r0 {
		goto aU
	}
	r1 = m.G14
	if a5 == r1 {
		goto aU
	}
	r2 = m.G5
	if a5 != r2 {
		goto dg
	}
aU:
	r3 = m.G26
	hk = base.B2i32(a5 == r3)
dh:
	if hk == 0 {
		goto di
	}
	dO = m.G14
	hl = *(*int32)(unsafe.Add(a, uint32(dO)))
	if hl < 1073741824 {
		ba = dO
		ck = hl
		goto o
	}
	bb = dO
	goto p
dg:
	hi = 0
	hj = m.Env.PyObject_IsTrue(m, a5)
	a = m.M
	if hi <= hj {
		hk = hj
		goto dh
	}
	e = 1310
	f = hi
	goto a
di:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hm
	hn = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[37])))
	dP = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[95])))
	r5 = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, r4, dP, r5)
	a = m.M
	if a6 == hm {
		goto dj
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ho {
		H = a6
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ho + 1
	H = a6
aV:
	r9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	sa = m.G32
	if r9 == sa {
		goto dk
	}
	a7 = H
	hv = -2147483647
	hw = b + 276
dl:
	sb = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = sb
	sc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = sc
	hx = 0
	sd = Fn4655(m, a7, hw, hv, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = sd
	ce = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if ce == hx {
		goto P
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hy {
		goto P
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hz
	if hz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hA {
		goto aW
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hB
	if hB != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aW:
	an = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if an != 0 {
		goto dm
	}
	dS = 0
	p = l0
	q = l1
	o = b
	r = 1311
	s = dS
	t = dS
	u = dS
	goto c
dj:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto dn
	}
	r6 = m.G20
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	r8 = m.Env.PyErr_GivenExceptionMatches(m, hp, r7)
	a = m.M
	if r8 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	hq = Fn4666(m, dP)
	a = m.M
	if hq == 0 {
		goto as
	}
	H = hq
	goto aV
dk:
	dQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < hr {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hr + 1
do:
	hs = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < hs {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = hs + 1
dp:
	ht = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ht {
		goto aX
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hu
	if hu != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	a7 = dR
	hv = 2
	hw = b + 272
	goto dl
dm:
	se = m.G26
	if an == se {
		goto aY
	}
	sf = m.G14
	if an == sf {
		goto aY
	}
	sg = m.G5
	if an != sg {
		goto dq
	}
aY:
	sh = m.G26
	cf = an
	hE = base.B2i32(an != sh)
dr:
	hF = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hF {
		goto aZ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hG
	if hG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aZ:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hH
	if hE != 0 {
		goto ds
	}
	dT = m.G14
	hI = *(*int32)(unsafe.Add(a, uint32(dT)))
	if hI < 1073741824 {
		ba = dT
		ck = hI
		goto o
	}
	bb = dT
	goto p
dq:
	hC = 0
	hD = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if !(hC <= hD) {
		e = 1311
		f = hC
		goto a
	}
	si = *(*int32)(unsafe.Add(a, uint32(b)+312))
	cf = si
	hE = base.B2i32(hD == 0)
	goto dr
ds:
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[96])))
	hJ = Fn4654(m, sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hJ
	hK = 1312
	if hJ == 0 {
		e = hK
		f = hH
		goto a
	}
	aG = 0
	sl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = Fn4965(m, sl, aG, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aH
	if aH == aG {
		g = hK
		h = aG
		i = aG
		j = aG
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+308))
	sm = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	sn = m.G32
	if sm == sn {
		goto dt
	}
	cg = b + 276
	ch = -2147483647
	a9 = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aH
	so = *(*int32)(unsafe.Add(a, uint32(b)+308))
	sp = Fn4655(m, so, cg, ch, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = sp
	Fn4616(m, a9)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hP {
		goto a0
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hQ
	if hQ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a0:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hR
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	hS = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < hS {
		goto a1
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hT
	if hT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ao != 0 {
		goto du
	}
	a1 = l0
	cb = l1
	aE = b
	cc = 1312
	al = 0
	am = hR
	goto h
dt:
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hL {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = hL + 1
dv:
	hM = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < hM {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = hM + 1
dw:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dV
	dX = 2
	dY = b + 272
	hN = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < hN {
		cg = dY
		ch = dX
		a9 = a8
		goto Q
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = hO
	if hO != 0 {
		cg = dY
		ch = dX
		a9 = a8
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	cg = dY
	ch = dX
	a9 = a8
	goto Q
du:
	sq = m.G26
	if ao == sq {
		goto a2
	}
	sr = m.G14
	if ao == sr {
		goto a2
	}
	ss = m.G5
	if ao != ss {
		goto dx
	}
a2:
	st = m.G26
	ci = ao
	hW = base.B2i32(ao != st)
dy:
	hX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hX {
		goto a3
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = hY
	if hY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a3:
	sv = m.G14
	sw = m.G26
	if hW != 0 {
		goto dz
	}
	cj = sv
dA:
	hZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hZ {
		bb = cj
		goto p
	}
	ba = cj
	ck = hZ
	goto o
dx:
	hU = 0
	hV = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if !(hU <= hV) {
		e = 1312
		f = hU
		goto a
	}
	su = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ci = su
	hW = base.B2i32(hV == 0)
	goto dy
dz:
	cj = sw
	goto dA
c9:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h0
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < h1 {
		h2 = d0
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = h1 + 1
	sy = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h2 = sy
dB:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h2
	h3 = m.Env.PyDict_New(m)
	a = m.M
	if h3 == 0 {
		e = 1316
		f = aI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h3
	h4 = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[37])))
	d1 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[97])))
	sA = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, sz, d1, sA)
	a = m.M
	if bc == 0 {
		goto dC
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h5 {
		S = bc
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = h5 + 1
	S = bc
a4:
	sE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h8 = m.Env.PyObject_IsInstance(m, sE, S)
	a = m.M
	if h8 != -1 {
		goto dD
	}
	B = S
	C = 1318
	D = 0
	goto d
dC:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto dE
	}
	sB = m.G20
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = m.Env.PyErr_GivenExceptionMatches(m, h6, sC)
	a = m.M
	if sD == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dE:
	h7 = Fn4666(m, d1)
	a = m.M
	if h7 == 0 {
		goto at
	}
	S = h7
	goto a4
dD:
	h9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h9 {
		goto a5
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ia
	if ia != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a5:
	if h8 == 0 {
		eD = S
		goto J
	}
	ib = 0
	v = m.Env.PyList_New(m, ib)
	a = m.M
	if v == 0 {
		e = 1319
		f = ib
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ic = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	sF = m.G11
	if ic == sF {
		goto dF
	}
	sG = m.G13
	if ic != sG {
		goto dG
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bd
	id = 0
	ie = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ie {
		d4 = id
		cl = id
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ie + 1
	ig = 0
	d4 = ig
	cl = ig
a6:
	ij = b + 276
	I = d4
R:
	be = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cl != 0 {
		goto dH
	}
	sI = *(*int32)(unsafe.Add(a, uint32(be)+4))
	sJ = m.G11
	ik = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if sI != sJ {
		goto dI
	}
	if ik <= I {
		goto q
	}
	sK = *(*int32)(unsafe.Add(a, uint32(be)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(sK+I<<2)))
	il = *(*int32)(unsafe.Add(a, uint32(d5)))
	if il < 1073741824 {
		d7 = d5
		in = il
		goto a7
	}
	cm = d5
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cm
	iR = cm
	cr = I + 1
dJ:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iR
	if cs == 0 {
		goto S
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iS {
		goto S
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iT
	if iT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
S:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ek
	iU = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[37])))
	el = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[96])))
	s9 = *(*int32)(unsafe.Add(a, uint32(el)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, s8, el, s9)
	a = m.M
	if bg == ek {
		goto dK
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iV {
		J = bg
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = iV + 1
	J = bg
a9:
	td = *(*int32)(unsafe.Add(a, uint32(J)+4))
	te = m.G32
	if td == te {
		goto dL
	}
	bh = J
	i2 = ij
	i3 = 0
	i4 = -2147483647
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i3
	tf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = tf
	i5 = 0
	tg = Fn4655(m, bh, i2, i4, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = tg
	cu = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cu == i5 {
		goto T
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < i6 {
		goto T
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = i7
	if i7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < i8 {
		goto ba
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = i9
	if i9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ba:
	ja = 1320
	ap = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if ap != 0 {
		goto dN
	}
	aB = v
	aC = ja
	aD = 0
	goto g
dG:
	d2 = m.Env.PyObject_GetIter(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d2
	ih = 1320
	d3 = 0
	if d2 == d3 {
		B = v
		C = ih
		D = d3
		goto d
	}
	sH = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(sH)+112))
	if ii == 0 {
		B = v
		C = ih
		D = d3
		goto d
	}
	d4 = -1
	cl = ii
	goto a6
dO:
	B = v
	C = 1319
	D = 0
	goto d
q:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ip = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ip {
		goto bb
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = iq
	if iq != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ir
	is = m.Env.PyDict_New(m)
	a = m.M
	if is != 0 {
		goto dP
	}
	e = 1322
	f = ir
	goto a
dH:
	d8 = m.T0[cl].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d8
	if d8 != 0 {
		iR = d8
		cr = I
		goto dJ
	}
	io = m.Env.PyErr_Occurred(m)
	a = m.M
	if io == 0 {
		goto q
	}
	sL = m.G15
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = Fn4694(m, io, sM)
	a = m.M
	if sN == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
a7:
	*(*int32)(unsafe.Add(a, uint32(d7))) = in + 1
	cm = d7
	goto a8
dI:
	if ik <= I {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(be+I<<2+16)))
	im = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < im {
		cm = d6
		goto a8
	}
	d7 = d6
	in = im
	goto a7
dP:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = is
	it = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < it {
		goto bc
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = iu
	if iu != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bc:
	sO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+8))
	if sP == 0 {
		eD = v
		goto J
	}
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = iv
	iw = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[37])))
	eb = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[98])))
	sR = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, sQ, eb, sR)
	a = m.M
	if bf == iv {
		goto dQ
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ix {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ix + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bf
	cn = bf
dS:
	sV = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	sW = m.G32
	if sV != sW {
		co = -2147483646
		cp = ij
		goto U
	}
	ed = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < iA {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = iA + 1
dT:
	iB = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < iB {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = iB + 1
dU:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ee
	eg = 3
	eh = b + 272
	iC = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < iC {
		co = eg
		cp = eh
		goto U
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = iD
	if iD != 0 {
		co = eg
		cp = eh
		goto U
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	co = eg
	cp = eh
U:
	sX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = sX
	sY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = sY
	sZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = sZ
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	iE = 0
	x = Fn4655(m, s0, cp, co, iE)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cq == iE {
		goto V
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iF {
		goto V
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = iG
	if iG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(b)+308))
	iH = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < iH {
		goto bd
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = iI
	if iI != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bd:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iJ
	if x != 0 {
		goto dV
	}
	e = 1324
	f = iJ
	goto a
dQ:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto be
	}
	sS = m.G20
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	sU = m.Env.PyErr_GivenExceptionMatches(m, iy, sT)
	a = m.M
	if sU != 0 {
		goto dW
	}
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iz
	e = 1324
	f = iz
	goto a
be:
	ec = Fn4666(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ec
	if ec != 0 {
		cn = ec
		goto dS
	}
	e = 1324
	f = 0
	goto a
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
dV:
	s1 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(x)+4))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[99])))
	if ej != s2 {
		goto dX
	}
	iK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iK {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = iK + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = x
dZ:
	iP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iP {
		goto bf
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iQ
	if iQ != 0 {
		goto bf
	}
	eo = x
	ep = 0
	goto K
dX:
	iL = *(*int32)(unsafe.Add(a, uint32(ej)+40))
	if iL == 0 {
		goto d0
	}
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	if iM != 0 {
		goto d1
	}
d0:
	s3 = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = s3
	s4 = m.G1
	s5 = m.G16
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_Format(m, s6, s4+29139, b+256)
	a = m.M
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iN
	B = x
	C = 1324
	D = iN
	goto d
d1:
	iO = m.T0[iM].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iO
	if iO == 0 {
		rh = x
		goto av
	}
	goto dZ
bf:
	eo = x
	ep = 1
	goto K
dK:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW == 0 {
		goto d2
	}
	ta = m.G20
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_GivenExceptionMatches(m, iW, tb)
	a = m.M
	if tc == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	iX = Fn4666(m, el)
	a = m.M
	if iX == 0 {
		goto C
	}
	J = iX
	goto a9
dL:
	ct = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ct
	em = *(*int32)(unsafe.Add(a, uint32(J)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iY {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = iY + 1
d3:
	iZ = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < iZ {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = iZ + 1
d4:
	i0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i0 {
		goto bg
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = i1
	if i1 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bg:
	bh = em
	i2 = b + 272
	i3 = ct
	i4 = 2
	goto dM
dN:
	th = m.G26
	if ap == th {
		goto bh
	}
	ti = m.G14
	if ap == ti {
		goto bh
	}
	tj = m.G5
	if ap != tj {
		goto d5
	}
bh:
	tk = m.G26
	cv = ap
	jd = base.B2i32(ap != tk)
d6:
	je = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < je {
		goto bi
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jf
	if jf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bi:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jg
	if jd == jg {
		I = cr
		goto R
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tm = *(*int32)(unsafe.Add(a, uint32(v)+16))
	en = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if tm <= en {
		goto d7
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jh {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = jh + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = en + 1
	tn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(tn+en<<2))) = cw
	I = cr
	goto R
d5:
	jb = 0
	jc = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if jc < jb {
		aB = v
		aC = ja
		aD = jb
		goto g
	}
	tl = *(*int32)(unsafe.Add(a, uint32(b)+308))
	cv = tl
	jd = base.B2i32(jc == 0)
	goto d6
d7:
	to = m.Env.PyList_Append(m, v, cw)
	a = m.M
	if to == 0 {
		I = cr
		goto R
	}
	goto dO
W:
	j7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < j7 {
		goto bj
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = j8
	if j8 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bj:
	j9 = 1324
	eC = 0
	t5 = Fn4931(m)
	a = m.M
	if t5 == eC {
		goto d9
	}
	g = j9
	h = cH
	i = eC
	j = 0
	goto b
ea:
	k = tq
	cx = 2
	goto L
eb:
	k = A
	cx = 0
	goto L
r:
	k = cG
	cx = 1
	goto L
aQ:
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	bp = ew
	bq = jM
	br = jN
	goto n
c3:
	w = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if w == 0 {
		rh = k
		goto av
	}
	jF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jF {
		goto bk
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jG
	if jG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bk:
	tK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(tK)+112))
	jH = m.T0[cB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jH
	tL = m.G1
	jI = 0
	if jH != 0 {
		goto ec
	}
	eA = tL + 29282
	cH = jI
	eB = 0
	goto W
ed:
	ev = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ev
	jA = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < jA {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = jA + 1
ee:
	cA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	jB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jB {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jB + 1
ef:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bl
	jC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jC {
		bm = bl
		bn = cA
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = jC + 1
	bm = bl
	bn = cA
	goto aP
aO:
	if bk < 4 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 3
	tD = m.G1
	tE = m.G34
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = m.Env.PyErr_Format(m, tF, tD+107363, b+208)
	a = m.M
	B = k
	C = 1324
	D = 0
	goto d
c2:
	jw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jw == 3 {
		goto ed
	}
	bk = jw
	goto aO
eh:
	ju = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ju == 0 {
		e = aJ
		f = aq
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	if bj == 0 {
		e = aJ
		f = aq
		goto a
	}
	tw = m.G63
	jv = *(*int32)(unsafe.Add(a, uint32(tw)))
	if bj == jv {
		goto ei
	}
	tx = m.G15
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = m.G35
	if bj == ty {
		e = aJ
		f = aq
		goto a
	}
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	if bj == tA {
		e = aJ
		f = aq
		goto a
	}
	et = 0
	tB = Fn4694(m, bj, jv)
	a = m.M
	if tB == et {
		g = aJ
		h = aq
		i = et
		j = et
		goto b
	}
ei:
	m.Env.PyErr_Clear(m)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(b)+308))
	ka = k
	cI = tC
	goto aM
c1:
	aJ = 1324
	aq = 0
	tp = *(*int32)(unsafe.Add(a, uint32(b)+308))
	bi = Fn5038(m, tp)
	a = m.M
	if bi == aq {
		e = aJ
		f = aq
		goto a
	}
	ji = Fn4994(m, l0, bi, b+316)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jj {
		goto bl
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jk
	if jk != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bl:
	if ji == 1 {
		goto ej
	}
	if ji != 0 {
		goto eh
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	goto ea
c0:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cG = k
	goto r
ej:
	tr = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = tr
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cy == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jl = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jl {
		goto X
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jm
	if jm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	dG = b
	goto x
eg:
	eu = 0
	jx = 1324
	if bk < eu {
		B = k
		C = jx
		D = eu
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bk
	jy = m.G1
	if bk == 1 {
		goto ek
	}
	jz = 29282
el:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jy + jz
	tH = m.G34
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = m.Env.PyErr_Format(m, tI, jy+56102, b+224)
	a = m.M
	B = k
	C = jx
	D = eu
	goto d
ek:
	jz = 107899
	goto el
ec:
	tM = m.G1
	aK = m.T0[cB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aK == 0 {
		eA = tM + 107899
		cH = jI
		eB = 1
		goto W
	}
	bo = m.T0[cB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bo
	tN = m.G1
	if bo == 0 {
		eA = tN + 29282
		cH = aK
		eB = 2
		goto W
	}
	jJ = 0
	tO = m.T0[cB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	tP = Fn4934(m, tO, 3)
	a = m.M
	if !(jJ <= tP) {
		g = 1324
		h = aK
		i = w
		j = jJ
		goto b
	}
	jK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jK {
		bp = k
		bq = bo
		br = aK
		goto n
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jL
	if jL != 0 {
		bp = w
		bq = bo
		br = aK
		goto n
	}
	ew = w
	jM = bo
	jN = aK
	goto aQ
c7:
	tV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	tW = m.G5
	if tV == tW {
		cG = bp
		goto r
	}
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		e = 1331
		f = cF
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jV = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < jV {
		jW = ex
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = jV + 1
	tX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jW = tX
em:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = jW
	ey = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jX = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < jX {
		jY = ey
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = jX + 1
	tY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jY = tY
en:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = jY
	tZ = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[100])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+48))
	t0 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(t0)+72))
	if j0 == 0 {
		goto eo
	}
	t1 = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, ez, jZ)
	a = m.M
	ar = t1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ar
	j1 = 1331
	if ar != 0 {
		goto eq
	}
	B = A
	C = j1
	D = 0
	goto d
eo:
	t2 = m.Env.PyObject_GetAttr(m, ez, jZ)
	a = m.M
	ar = t2
	goto ep
eq:
	j2 = 0
	t3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	t4 = m.Env.PyDict_SetItem(m, t3, ar, A)
	a = m.M
	if t4 < j2 {
		B = A
		C = j1
		D = j2
		goto d
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < j3 {
		goto bm
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = j4
	if j4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < j5 {
		cG = A
		goto r
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = j6
	if j6 == 0 {
		goto eb
	}
	cG = A
	goto r
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eA
	t6 = m.G1
	t7 = m.G34
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	t9 = m.Env.PyErr_Format(m, t8, t6+56102, b+240)
	a = m.M
	g = j9
	h = cH
	i = eC
	j = 0
	goto b
cU:
	kd = 0
	ke = m.Env.PyObject_IsTrue(m, bs)
	a = m.M
	if kd <= ke {
		kf = ke
		goto cV
	}
	e = 1333
	f = kd
	goto a
cW:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	km = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	um = m.G11
	if km == um {
		goto er
	}
	un = m.G13
	if km != un {
		goto es
	}
er:
	kn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if kn <= 1073741823 {
		goto et
	}
	eH = aL
	eI = 0
	eJ = 0
bn:
	ku = eD
	kv = 0
	d = eH
	kw = eI
	cK = eJ
	goto aA
cY:
	kk = m.Env.PyErr_Occurred(m)
	a = m.M
	if kk == 0 {
		goto bo
	}
	uj = m.G20
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	ul = m.Env.PyErr_GivenExceptionMatches(m, kk, uk)
	a = m.M
	if ul != 0 {
		goto eu
	}
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kl
	e = 1335
	f = kl
	goto a
bo:
	eG = Fn4666(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eG
	if eG != 0 {
		ad = eG
		goto aw
	}
	e = 1335
	f = 0
	goto a
eu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
es:
	kp = 1342
	kq = 0
	cJ = m.Env.PyObject_GetIter(m, aL)
	a = m.M
	if cJ != 0 {
		goto ev
	}
	kr = 0
	g = kp
	h = kr
	i = kq
	j = kr
	goto b
et:
	*(*int32)(unsafe.Add(a, uint32(aL))) = kn + 1
	ko = 0
	eH = aL
	eI = ko
	eJ = ko
	goto bn
ev:
	ks = 0
	uo = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(uo)+112))
	if kt == ks {
		g = kp
		h = cJ
		i = kq
		j = ks
		goto b
	}
	eH = cJ
	eI = -1
	eJ = kt
	goto bn
ew:
	e = 1366
	f = d
	goto a
cH:
	kx = as
	at = aM
ex:
	if cK != 0 {
		goto ey
	}
	up = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uq = m.G11
	ky = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if up != uq {
		goto ez
	}
	if ky <= at {
		goto s
	}
	ur = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(ur+at<<2)))
	kz = *(*int32)(unsafe.Add(a, uint32(eL)))
	if kz < 1073741824 {
		eN = eL
		kB = kz
		goto bp
	}
	cL = eL
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cL
	kJ = cL
	E = at + 1
eA:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kJ
	if cN == 0 {
		goto Y
	}
	kK = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kK {
		goto Y
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kL
	if kL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
Y:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eR
	kM = m.Env.PyList_New(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kM
	if kM != 0 {
		goto eB
	}
	g = 1343
	h = d
	i = eR
	j = 0
	goto b
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	aX = ab
	dy = 1343
	dz = d
	dA = bT
	dB = y
	goto l
t:
	e = 1343
	f = d
	goto a
br:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = pd
	goto t
eD:
	pd = 0
	goto br
s:
	kD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kD {
		goto bs
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kE
	if kE != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bs:
	cM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cM != 0 {
		goto eE
	}
	e = 1373
	f = 0
	goto a
ey:
	eO = m.T0[cK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eO
	if eO != 0 {
		kJ = eO
		E = at
		goto eA
	}
	kC = m.Env.PyErr_Occurred(m)
	a = m.M
	if kC == 0 {
		goto s
	}
	us = m.G15
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	uu = Fn4694(m, kC, ut)
	a = m.M
	if uu != 0 {
		goto eF
	}
	e = 1342
	f = d
	goto a
bp:
	*(*int32)(unsafe.Add(a, uint32(eN))) = kB + 1
	cL = eN
	goto bq
ez:
	if ky <= at {
		goto s
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d+16+at<<2)))
	kA = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kA {
		cL = eM
		goto bq
	}
	eN = eM
	kB = kA
	goto bp
eF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
eE:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+88))
	kF = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < kF {
		kG = eP
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = kF + 1
	uv = *(*int32)(unsafe.Add(a, uint32(c)+88))
	kG = uv
eG:
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = kG
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kH = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < kH {
		kI = eQ
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = kH + 1
	uw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kI = uw
eH:
	*(*int32)(unsafe.Add(a, uint32(cM)+20)) = kI
	ux = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cM
	Fn4616(m, ux)
	a = m.M
	cd = l0
	dF = b
	goto k
eB:
	kN = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[37])))
	eS = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[101])))
	uz = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, uy, eS, uz)
	a = m.M
	if bu == 0 {
		goto eI
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kO {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = kO + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bu
	cO = bu
eK:
	uD = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	uE = m.G32
	if uD == uE {
		goto eL
	}
	cP = -2147483647
	cQ = dH
	T = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = T
	uF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(b)+312))
	kW = 0
	F = Fn4655(m, uG, cQ, cP, kW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = F
	if T == kW {
		goto aa
	}
	kX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kX {
		goto aa
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kY
	if kY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+312))
	kZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kZ {
		goto bt
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = k0
	if k0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bt:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aN
	k1 = 1343
	if F != 0 {
		goto eM
	}
	p = l0
	q = l1
	o = b
	r = k1
	s = d
	t = 0
	u = aN
	goto c
eI:
	kP = m.Env.PyErr_Occurred(m)
	a = m.M
	if kP == 0 {
		goto bu
	}
	uA = m.G20
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_GivenExceptionMatches(m, kP, uB)
	a = m.M
	if uC != 0 {
		goto eN
	}
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = kQ
	kR = kQ
eO:
	p = l0
	q = l1
	o = b
	r = 1343
	s = d
	t = 0
	u = kR
	goto c
bu:
	eT = Fn4666(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eT
	if eT != 0 {
		cO = eT
		goto eK
	}
	kR = 0
	goto eO
eN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
eL:
	eU = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	kS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kS {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = kS + 1
eP:
	kT = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < kT {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = kT + 1
eQ:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eU
	eW = 2
	eX = b + 272
	kU = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < kU {
		cP = eW
		cQ = eX
		T = bv
		goto Z
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = kV
	if kV != 0 {
		cP = eW
		cQ = eX
		T = bv
		goto Z
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	cP = eW
	cQ = eX
	T = bv
	goto Z
eM:
	k2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	uH = m.G11
	if k2 == uH {
		goto eR
	}
	uI = m.G13
	if k2 != uI {
		goto eS
	}
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = F
	k3 = 0
	k4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < k4 {
		cT = k3
		bw = k3
		goto ab
	}
	k5 = k4 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = k5
	k6 = 0
	e0 = k5
	cR = k6
	cS = k6
eT:
	if 1073741823 < e0 {
		cT = cR
		bw = cS
		goto ab
	}
	k8 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = k8
	if k8 != 0 {
		cT = cR
		bw = cS
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	cT = cR
	bw = cS
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	K = kx
	U = cT
bv:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bw != 0 {
		goto eU
	}
	uL = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	uM = m.G11
	k9 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if uL != uM {
		goto eV
	}
	if k9 <= U {
		goto bw
	}
	uN = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(uN+U<<2)))
	la = *(*int32)(unsafe.Add(a, uint32(e1)))
	if la < 1073741824 {
		e3 = e1
		lc = la
		goto bx
	}
	e4 = e1
by:
	n = e4
	gj = U + 1
eW:
	oF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	xg = m.G13
	if oF == xg {
		goto eX
	}
	xh = m.G11
	if oF != xh {
		goto eY
	}
	oG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if oG != 2 {
		bQ = oG
		goto bz
	}
	oH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < oI {
		oJ = oH
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = oI + 1
	xi = *(*int32)(unsafe.Add(a, uint32(n)+12))
	oJ = xi
eZ:
	gk = *(*int32)(unsafe.Add(a, uint32(oJ)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(gk)))
	if oK <= 1073741823 {
		oR = dg
		gn = gk
		oS = oK
		goto bA
	}
	bR = dg
	bS = gk
bB:
	oT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oT {
		av = bR
		bU = bS
		goto u
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = oU
	if oU == 0 {
		o5 = bR
		o6 = n
		o7 = bS
		goto bC
	}
	av = bR
	bU = bS
u:
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	if di == 0 {
		goto ac
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < o8 {
		goto ac
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = o9
	if o9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ac:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bU
	if dj == 0 {
		goto ad
	}
	pa = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < pa {
		goto ad
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = pb
	if pb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ad:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+308))
	xx = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if xx <= gq {
		goto e0
	}
	pc = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < pc {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = pc + 1
e1:
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = gq + 1
	xy = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	*(*int32)(unsafe.Add(a, uint32(xy+gq<<2))) = dk
	K = av
	U = gj
	goto bv
eS:
	eZ = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eZ
	if eZ == 0 {
		p = l0
		q = l1
		o = b
		r = k1
		s = d
		t = 0
		u = aN
		goto c
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(uJ)+112))
	if k7 == 0 {
		goto t
	}
	uK = *(*int32)(unsafe.Add(a, uint32(F)))
	e0 = uK
	cR = -1
	cS = k7
	goto eT
ae:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	lg = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < lg {
		goto bD
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = lh
	if lh != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bD:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uR = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uR
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = li
	if cU == li {
		goto af
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lj {
		goto af
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lk
	if lk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
af:
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ll
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uS = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if uS == ll {
		goto e2
	}
	uT = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(uT)))
	lm = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < lm {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = lm + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e7
e4:
	e8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = e8
	if e8 != 0 {
		goto e5
	}
	p = l0
	q = l1
	o = b
	r = 1344
	s = d
	t = 0
	u = aN
	goto c
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	goto ae
eU:
	ld = m.T0[bw].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	if ld != 0 {
		n = ld
		gj = U
		goto eW
	}
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = le
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf == le {
		goto ae
	}
	uO = m.G15
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = Fn4694(m, lf, uP)
	a = m.M
	if uQ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bx:
	*(*int32)(unsafe.Add(a, uint32(e3))) = lc + 1
	e4 = e3
	goto by
eV:
	if k9 <= U {
		goto bw
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bx+U<<2+16)))
	lb = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lb {
		e4 = e2
		goto by
	}
	e3 = e2
	lc = lb
	goto bx
e2:
	ln = 0
	lo = Fn4968(m, e6, ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = lo
	if lo != 0 {
		goto e4
	}
	g = 1344
	h = d
	i = ln
	j = 0
	goto b
e5:
	uU = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[102])))
	lp = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < lp {
		cV = e8
		lq = e9
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = lp + 1
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[102])))
	uX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	cV = uX
	lq = uW
e6:
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = lq
	uY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(cV)+20)) = uY
	cW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cV
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = lr
	if cW == lr {
		goto ag
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ls {
		goto ag
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lt
	if lt != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ag:
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lu
	lv = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[37])))
	fa = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[103])))
	u0 = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, uZ, fa, u0)
	a = m.M
	if by == lu {
		goto e7
	}
	lw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lw {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = lw + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = by
	lA = by
e9:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = lA
	if cX == 0 {
		goto ah
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lB {
		goto ah
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lC
	if lC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ah:
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lD
	lE = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[37])))
	fc = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[97])))
	u5 = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, u4, fc, u5)
	a = m.M
	if bz == lD {
		goto fa
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lF {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = lF + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bz
	lI = bz
fc:
	fe = 1346
	cY = 0
	u9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lJ = m.Env.PyObject_IsInstance(m, u9, lI)
	a = m.M
	if lJ != -1 {
		goto fd
	}
	g = fe
	h = d
	i = 0
	j = cY
	goto b
e7:
	lx = m.Env.PyErr_Occurred(m)
	a = m.M
	if lx == 0 {
		goto bE
	}
	u1 = m.G20
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	u3 = m.Env.PyErr_GivenExceptionMatches(m, lx, u2)
	a = m.M
	if u3 != 0 {
		goto fe
	}
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ly
	lz = ly
ff:
	p = l0
	q = l1
	o = b
	r = 1345
	s = d
	t = 0
	u = lz
	goto c
bE:
	fb = Fn4666(m, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fb
	if fb != 0 {
		lA = fb
		goto e9
	}
	lz = aN
	goto ff
fe:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
ai:
	p = l0
	q = l1
	o = b
	r = 1346
	s = d
	t = 0
	u = gi
	goto c
fa:
	lG = m.Env.PyErr_Occurred(m)
	a = m.M
	if lG == 0 {
		goto bF
	}
	u6 = m.G20
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	u8 = m.Env.PyErr_GivenExceptionMatches(m, lG, u7)
	a = m.M
	if u8 != 0 {
		goto fg
	}
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lH
	gi = lH
	goto ai
bF:
	fd = Fn4666(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fd
	if fd == 0 {
		gi = aN
		goto ai
	}
	lI = fd
	goto fc
fg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bF
fd:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+312))
	lK = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < lK {
		goto bG
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = lL
	if lL != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
bG:
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lM
	if lJ == lM {
		goto bH
	}
	lN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = lN
	lO = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[37])))
	fg = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[96])))
	vb = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, va, fg, vb)
	a = m.M
	if bA == lN {
		goto fh
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lP {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = lP + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bA
	V = bA
fj:
	vf = *(*int32)(unsafe.Add(a, uint32(V)+4))
	vg = m.G32
	if vf == vg {
		goto fk
	}
	cZ = dH
	c0 = -2147483647
	au = V
aj:
	vh = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = vh
	vi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = vi
	lV = 0
	vj = Fn4655(m, au, cZ, c0, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = vj
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if c1 == lV {
		goto ak
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < lW {
		goto ak
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = lX
	if lX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lY {
		goto bI
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lZ
	if lZ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bI:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fm
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if c2 == fm {
		gi = fm
		goto ai
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < l3 {
		l4 = c2
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = l3 + 1
	vk = *(*int32)(unsafe.Add(a, uint32(b)+312))
	l4 = vk
fl:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l4
	if c3 == 0 {
		goto al
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < l5 {
		goto al
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = l6
	if l6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
al:
	vl = m.G26
	aP = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if vl == aP {
		goto bJ
	}
	vm = m.G14
	if aP == vm {
		goto bJ
	}
	vn = m.G5
	if aP != vn {
		goto fm
	}
bJ:
	vo = m.G26
	c4 = aP
	l9 = base.B2i32(aP != vo)
fn:
	ma = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ma {
		goto bK
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = mb
	if mb != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	if l9 != 0 {
		goto bH
	}
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = mc
	md = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[37])))
	fn = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[104])))
	vr = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, vq, fn, vr)
	a = m.M
	if bB == mc {
		goto fo
	}
	me = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < me {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = me + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bB
	c5 = bB
fq:
	vv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if vv != 0 {
		goto fr
	}
	mh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mh + 22427
	vw = m.G43
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	vy = m.Env.PyErr_Format(m, vx, mh+10711, b+144)
	a = m.M
	e = 1348
	f = d
	goto a
bH:
	mA = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[37])))
	fv = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[97])))
	vF = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, vE, fv, vF)
	a = m.M
	if bC == 0 {
		goto fs
	}
	mB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < mB {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = mB + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bC
	mF = bC
fu:
	vJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mG = m.Env.PyObject_IsInstance(m, vJ, mF)
	a = m.M
	if mG != -1 {
		goto fv
	}
	g = 1350
	h = d
	i = 0
	j = cY
	goto b
fh:
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ == 0 {
		goto bL
	}
	vc = m.G20
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	ve = m.Env.PyErr_GivenExceptionMatches(m, lQ, vd)
	a = m.M
	if ve != 0 {
		goto fw
	}
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fh
	g = fe
	h = d
	i = fh
	j = fh
	goto b
bL:
	fi = Fn4666(m, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fi
	if fi != 0 {
		V = fi
		goto fj
	}
	g = fe
	h = d
	i = 0
	j = cY
	goto b
fw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bL
fk:
	fj = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fj
	aO = *(*int32)(unsafe.Add(a, uint32(V)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < lR {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = lR + 1
fx:
	lS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lS {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = lS + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aO
	fk = 2
	fl = b + 272
	lT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lT {
		cZ = fl
		c0 = fk
		au = aO
		goto aj
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lU
	if lU != 0 {
		cZ = fl
		c0 = fk
		au = aO
		goto aj
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	cZ = fl
	c0 = fk
	au = aO
	goto aj
fm:
	l7 = 0
	l8 = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if !(l7 <= l8) {
		g = 1346
		h = d
		i = l7
		j = 0
		goto b
	}
	vp = *(*int32)(unsafe.Add(a, uint32(b)+312))
	c4 = vp
	l9 = base.B2i32(l8 == 0)
	goto fn
fr:
	vz = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	vA = m.G32
	if vz != vA {
		c6 = -2147483645
		c7 = g2
		W = 0
		goto am
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aQ
	fp = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mi {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mi + 1
fz:
	mj = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mj {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = mj + 1
fA:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fp
	fr = 4
	fs = b + 272
	mk = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < mk {
		c6 = fr
		c7 = fs
		W = aQ
		goto am
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = ml
	if ml != 0 {
		c6 = fr
		c7 = fs
		W = aQ
		goto am
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	c6 = fr
	c7 = fs
	W = aQ
am:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = W
	vB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = vB
	yX = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = yX
	vC = *(*int32)(unsafe.Add(a, uint32(b)+308))
	mm = 0
	vD = Fn4655(m, vC, c7, c6, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = vD
	if W == mm {
		goto an
	}
	mn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mn {
		goto an
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = mo
	if mo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
an:
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = mp
	ft = *(*int32)(unsafe.Add(a, uint32(b)+308))
	mq = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mq {
		goto bM
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = mr
	if mr != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	ms = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ms != 0 {
		goto fB
	}
	ae = l0
	af = l1
	ag = b
	ah = 1348
	ai = d
	aj = mp
	ak = 0
	goto i
fC:
	e = 1348
	f = d
	goto a
fo:
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf == 0 {
		goto bN
	}
	vs = m.G20
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = m.Env.PyErr_GivenExceptionMatches(m, mf, vt)
	a = m.M
	if vu != 0 {
		goto fD
	}
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = mg
	qp = d
	qq = mg
	goto az
bN:
	fo = Fn4666(m, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fo
	if fo == 0 {
		goto fC
	}
	c5 = fo
	goto fq
fD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bN
fB:
	mt = Fn4994(m, l0, ms, b+316)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mu = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < mu {
		goto bO
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = mv
	if mv != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bO:
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mw
	if mt == 1 {
		goto fE
	}
	if mt != 0 {
		p = l0
		q = l1
		o = b
		r = 1348
		s = d
		t = 0
		u = mw
		goto c
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	as = mz
	eK = 1
	aM = E
	goto aB
fE:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cK
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c8 == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	mx = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mx {
		goto ao
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = my
	if my != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	dG = b
	goto x
fs:
	mC = m.Env.PyErr_Occurred(m)
	a = m.M
	if mC == 0 {
		goto bP
	}
	vG = m.G20
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	vI = m.Env.PyErr_GivenExceptionMatches(m, mC, vH)
	a = m.M
	if vI != 0 {
		goto fF
	}
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mD
	mE = mD
fG:
	p = l0
	q = l1
	o = b
	r = 1350
	s = d
	t = 0
	u = mE
	goto c
bP:
	fw = Fn4666(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fw
	if fw != 0 {
		mF = fw
		goto fu
	}
	mE = 0
	goto fG
fF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bP
fv:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mH = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mH {
		goto bQ
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = mI
	if mI != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bQ:
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mJ
	if mG == mJ {
		goto fH
	}
	vK = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[100])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	vL = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(vL)+72))
	if mL == 0 {
		goto fI
	}
	vM = m.T0[mL].(func(*base.Module, int32, int32) int32)(m, fy, mK)
	a = m.M
	fz = vM
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fz
	if fz != 0 {
		goto fK
	}
	mM = 0
	p = l0
	q = l1
	o = b
	r = 1351
	s = d
	t = mM
	u = mM
	goto c
bR:
	g = 1351
	h = d
	i = oE
	j = 0
	goto b
fH:
	nI = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[37])))
	fT = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[103])))
	wo = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, wn, fT, wo)
	a = m.M
	if bJ == 0 {
		goto fL
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fU {
		bK = bJ
		dc = fU
		goto bS
	}
	nJ = fU + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = nJ
	bK = bJ
	dc = nJ
bS:
	wt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 1073741823 < dc {
		goto bT
	}
	nL = dc + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = nL
	if nL != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bT:
	if wt == bK {
		N = K
		O = E
		goto e
	}
	wu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+4))
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(wv)+87)))
	if ww&8 != 0 {
		N = K
		O = E
		goto e
	}
	Fn4922(m, l1, b+300, b+296, b+292)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = G
	nM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nM {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = nM + 1
fM:
	nN = -1
	fW = 0
fN:
	nO = nN + 1
	wx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if wx <= nO {
		goto fO
	}
	wy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(wy+fW)))
	nP = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nP {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = nP + 1
fP:
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dd
	if de == 0 {
		goto ap
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < nQ {
		goto ap
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = nR
	if nR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nS {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = nS + 1
fQ:
	nT = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[37])))
	fX = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[103])))
	wA = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, wz, fX, wA)
	a = m.M
	if bL == 0 {
		goto fR
	}
	nU = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < nU {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = nU + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bL
	nY = bL
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = nY
	wE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = wE
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Z
	wH = m.Env.PyObject_VectorcallMethod(m, wG, b+272, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = wH
	nZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nZ {
		goto bU
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = n0
	if n0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bU:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	n1 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < n1 {
		goto bV
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = n2
	if n2 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
bV:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = df
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if n3 != 0 {
		goto fU
	}
	aR = 1358
	bO = df
v:
	Fn4616(m, bO)
	a = m.M
	aS = 0
	Fn4616(m, aS)
	a = m.M
	wX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn4616(m, wX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aS
	wY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn4616(m, wY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aS
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4616(m, wZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aS
	w0 = m.G4
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	w2 = Fn4923(m, l1, w1)
	a = m.M
	if w2 == aS {
		gf = aR
		goto bW
	}
	ga = m.G1
	Fn4659(m, ga+23142, aR, ga+1823)
	a = m.M
	Fn4920(m, l1, b+304, b+312, b+308)
	a = m.M
	gb = 1364
	w3 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[106])))
	aa = Fn4654(m, w3)
	a = m.M
	if aa == 0 {
		gf = gb
		goto bW
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	w5 = m.G32
	if w4 == w5 {
		goto fV
	}
	bP = aa
	or = -2147483647
	ge = 0
	os = dH
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ge
	w6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = w6
	aT = Fn4655(m, bP, os, or, 0)
	a = m.M
	Fn4616(m, ge)
	a = m.M
	ot = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ot {
		goto bX
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ou
	if ou != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bX:
	if aT != 0 {
		goto fX
	}
	gf = gb
bW:
	oC = gf
	oD = 0
fY:
	xd = *(*int32)(unsafe.Add(a, uint32(b)+300))
	xe = *(*int32)(unsafe.Add(a, uint32(b)+296))
	xf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn4924(m, l1, xd, xe, xf)
	a = m.M
	g = oC
	h = d
	i = oD
	j = aS
	goto b
fI:
	vN = m.Env.PyObject_GetAttr(m, fy, mK)
	a = m.M
	fz = vN
	goto fJ
fK:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vO = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	if vO == 0 {
		goto fZ
	}
	vP = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(vP)))
	mN = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < mN {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = mN + 1
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fB
f1:
	mP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[37])))
	fD = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[103])))
	vR = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, vQ, fD, vR)
	a = m.M
	if bD == 0 {
		goto f2
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mQ {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = mQ + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bD
	mT = bD
f4:
	L = 1351
	X = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if X == 0 {
		e = L
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = mT
	vV = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = vV
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	vW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	vX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mU = m.Env.PyDict_GetItemWithError(m, vW, vX)
	a = m.M
	if mU != 0 {
		l = mU
		goto f5
	}
	vY = m.Env.PyErr_Occurred(m)
	a = m.M
	if vY != 0 {
		goto f6
	}
	l = X
f5:
	mV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mV {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = mV + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = l
	fF = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mW = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < mW {
		goto bY
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = mX
	if mX != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	mY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < mY {
		goto bZ
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = mZ
	if mZ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bZ:
	m0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vZ = m.G13
	if m0 == vZ {
		goto f8
	}
	v0 = m.G11
	if m0 != v0 {
		goto f9
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if m1 != 2 {
		bE = m1
		goto b0
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < m3 {
		m4 = m2
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = m3 + 1
	v1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m4 = v1
ga:
	fH = *(*int32)(unsafe.Add(a, uint32(m4)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < m5 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = m5 + 1
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fH
	bF = fG
b1:
	nc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nc {
		bG = bF
		bH = b + 304
		goto w
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nd
	ne = b + 304
	if nd == 0 {
		nt = l
		nu = bF
		nv = ne
		goto b2
	}
	bG = bF
	bH = ne
w:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = nw
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bG
	if da == nw {
		goto aq
	}
	nx = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nx {
		goto aq
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = ny
	if ny != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aq:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	wi = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = wi
	nz = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < nz {
		goto b3
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = nA
	if nA != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
b3:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = nB
	bI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bI
	if bI != 0 {
		goto gc
	}
	g = 1352
	h = d
	i = nB
	j = 0
	goto b
fZ:
	fC = 0
	mO = Fn4968(m, fA, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = mO
	if mO == fC {
		oE = fC
		goto bR
	}
	goto f1
b2:
	m.Env.X_Py_Dealloc(m, nt)
	a = m.M
	bG = nu
	bH = nv
	goto w
f9:
	nf = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = nf
	if nf == 0 {
		e = L
		f = d
		goto a
	}
	ng = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ng {
		goto b4
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nh
	if nh != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b4:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fK
	ni = *(*int32)(unsafe.Add(a, uint32(b)+308))
	v9 = *(*int32)(unsafe.Add(a, uint32(ni)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(v9)+112))
	Y = m.T0[fL].(func(*base.Module, int32) int32)(m, ni)
	a = m.M
	if Y == fK {
		nk = fK
		goto gd
	}
	wa = *(*int32)(unsafe.Add(a, uint32(b)+308))
	nj = m.T0[fL].(func(*base.Module, int32) int32)(m, wa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = nj
	if nj != 0 {
		goto ge
	}
	nk = 1
gd:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+308))
	nl = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < nl {
		goto b5
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = nm
	if nm != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
b5:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fN
	wb = Fn4931(m)
	a = m.M
	if wb != 0 {
		g = L
		h = d
		i = Y
		j = fN
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nk
	nn = m.G1
	if Y != 0 {
		goto gf
	}
	no = 29282
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = nn + no
	wc = m.G34
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = m.Env.PyErr_Format(m, wd, nn+56102, b+128)
	a = m.M
	g = L
	h = d
	i = Y
	j = fN
	goto b
gh:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	na = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < na {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = na + 1
gi:
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fJ
	nb = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < nb {
		bF = c9
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = nb + 1
	bF = c9
	goto b1
b0:
	if bE < 3 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	v2 = m.G1
	v3 = m.G34
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_Format(m, v4, v2+107363, b+96)
	a = m.M
	e = L
	f = d
	goto a
f8:
	m7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if m7 == 2 {
		goto gh
	}
	bE = m7
	goto b0
f6:
	m6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = m6
	g = L
	h = d
	i = X
	j = m6
	goto b
gk:
	e = 1351
	f = d
	goto a
f2:
	mR = m.Env.PyErr_Occurred(m)
	a = m.M
	if mR == 0 {
		goto b6
	}
	vS = m.G20
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	vU = m.Env.PyErr_GivenExceptionMatches(m, mR, vT)
	a = m.M
	if vU != 0 {
		goto gl
	}
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = mS
	oE = mS
	goto bR
b6:
	fE = Fn4666(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fE
	if fE == 0 {
		goto gk
	}
	mT = fE
	goto f4
gl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b6
gj:
	fI = 0
	if bE < fI {
		aY = L
		aZ = d
		a0 = fI
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	m8 = m.G1
	if bE == 1 {
		goto gm
	}
	m9 = 29282
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = m8 + m9
	v6 = m.G34
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = m.Env.PyErr_Format(m, v7, m8+56102, b+112)
	a = m.M
	g = L
	h = d
	i = fI
	j = 0
	goto b
gm:
	m9 = 107899
	goto gn
ge:
	np = 0
	wf = *(*int32)(unsafe.Add(a, uint32(b)+308))
	wg = m.T0[fL].(func(*base.Module, int32) int32)(m, wf)
	a = m.M
	wh = Fn4934(m, wg, 2)
	a = m.M
	if wh < np {
		g = L
		h = d
		i = Y
		j = np
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+308))
	nq = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < nq {
		bG = Y
		bH = b + 308
		goto w
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = nr
	ns = b + 308
	if nr != 0 {
		bG = Y
		bH = ns
		goto w
	}
	nt = fO
	nu = Y
	nv = ns
	goto b2
gf:
	no = 107899
	goto gg
gc:
	wj = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[102])))
	nC = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < nC {
		nD = fQ
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = nC + 1
	wk = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[102])))
	nD = wl
gp:
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = nD
	fR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nE = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < nE {
		nF = fR
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = nE + 1
	wm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nF = wm
gq:
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = nF
	fS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bI
	nG = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < nG {
		N = K
		O = E
		goto e
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = nH
	if nH != 0 {
		N = K
		O = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	N = K
	O = E
	goto e
fL:
	nK = m.Env.PyErr_Occurred(m)
	a = m.M
	if nK == 0 {
		goto b7
	}
	wp = m.G20
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	wr = m.Env.PyErr_GivenExceptionMatches(m, nK, wq)
	a = m.M
	if wr != 0 {
		goto gr
	}
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fV
	g = 1353
	h = d
	i = fV
	j = fV
	goto b
b7:
	db = Fn4666(m, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = db
	if db != 0 {
		goto gs
	}
	g = 1353
	h = d
	i = 0
	j = cY
	goto b
gr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b7
gs:
	ws = *(*int32)(unsafe.Add(a, uint32(db)))
	bK = db
	dc = ws
	goto bS
b8:
	*(*int32)(unsafe.Add(a, uint32(ok))) = 0
	aR = ol
	bO = om
	goto v
j:
	wU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn4616(m, wU)
	a = m.M
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f9
	wV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn4616(m, wV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f9
	wW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn4616(m, wW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f9
	N = K
	O = E
	goto e
b9:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto j
gt:
	f3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f3
	if f3 != 0 {
		goto gu
	}
	aR = 1360
	bO = df
	goto v
fO:
	nW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nW {
		goto j
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nX
	if nX != 0 {
		goto j
	}
	goto b9
fR:
	nV = m.Env.PyErr_Occurred(m)
	a = m.M
	if nV == 0 {
		goto ca
	}
	wB = m.G20
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = m.Env.PyErr_GivenExceptionMatches(m, nV, wC)
	a = m.M
	if wD != 0 {
		goto gv
	}
	ok = b + 308
	ol = 1358
	om = Z
	goto b8
ca:
	fY = Fn4666(m, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fY
	if fY != 0 {
		nY = fY
		goto fT
	}
	aR = 1358
	bO = Z
	goto v
gv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ca
fU:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < n4 {
		goto cb
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = n5
	if n5 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
cb:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = n6
	n7 = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[37])))
	f1 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[103])))
	wJ = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, wI, f1, wJ)
	a = m.M
	if bM == n6 {
		goto gw
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < n8 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = n8 + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bM
	bN = bM
gy:
	wN = *(*int32)(unsafe.Add(a, uint32(c)+84))
	oa = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < oa {
		goto cc
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ob
	if ob != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	if wN == bN {
		nN = nO
		fW = fW + 4
		goto fN
	}
	goto gt
gw:
	n9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n9 == 0 {
		goto cd
	}
	wK = m.G20
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	wM = m.Env.PyErr_GivenExceptionMatches(m, n9, wL)
	a = m.M
	if wM != 0 {
		goto gz
	}
	ok = b + 312
	ol = 1359
	om = 0
	goto b8
cd:
	f2 = Fn4666(m, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f2
	if f2 != 0 {
		bN = f2
		goto gy
	}
	aR = 1359
	bO = df
	goto v
gz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cd
gu:
	wO = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[102])))
	oc = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < oc {
		f5 = f3
		od = f4
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = oc + 1
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[102])))
	wR = *(*int32)(unsafe.Add(a, uint32(b)+312))
	f5 = wR
	od = wQ
gA:
	*(*int32)(unsafe.Add(a, uint32(f5)+16)) = od
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	oe = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < oe {
		f7 = f5
		of = f6
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = oe + 1
	wS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	wT = *(*int32)(unsafe.Add(a, uint32(b)+312))
	f7 = wT
	of = wS
gB:
	*(*int32)(unsafe.Add(a, uint32(f7)+20)) = of
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f7
	og = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < og {
		goto ce
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = oh
	if oh != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oi {
		goto j
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oj
	if oj != 0 {
		goto j
	}
	goto b9
fX:
	w7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	w8 = Fn4952(m, w7, aT)
	a = m.M
	if w8 == -1 {
		oC = gb
		oD = aT
		goto fY
	}
	ov = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ov {
		goto cf
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ow
	if ow != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cf:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+304))
	ox = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < ox {
		goto cg
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = oy
	if oy != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(b)+312))
	oz = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < oz {
		goto ch
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = oA
	if oA != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
ch:
	oB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = oB
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn4616(m, w9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = oB
	xa = *(*int32)(unsafe.Add(a, uint32(b)+300))
	xb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	xc = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn4924(m, l1, xa, xb, xc)
	a = m.M
	kx = K
	at = E
	goto ex
fV:
	gc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	on = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < on {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = on + 1
gC:
	oo = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < oo {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = oo + 1
gD:
	op = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < op {
		goto ci
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = oq
	if oq != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ci:
	bP = gc
	or = 2
	ge = gd
	os = b + 272
	goto fW
bC:
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
	av = o5
	bU = o7
	goto u
eY:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y == 0 {
		pd = n
		goto br
	}
	oV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oV {
		goto cj
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = oW
	if oW != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cj:
	xq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(xq)+112))
	ab = m.T0[gp].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ab != 0 {
		goto gE
	}
	oX = 0
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	oY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < oY {
		goto ck
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = oZ
	if oZ != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ck:
	o0 = 1343
	xr = Fn4931(m)
	a = m.M
	if xr != 0 {
		aB = ab
		aC = o0
		aD = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oX
	o1 = m.G1
	if ab != 0 {
		goto gG
	}
	o2 = 29282
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o1 + o2
	xs = m.G34
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	xu = m.Env.PyErr_Format(m, xt, o1+56102, b+32)
	a = m.M
	aB = ab
	aC = o0
	aD = d
	goto g
bA:
	*(*int32)(unsafe.Add(a, uint32(gn))) = oS + 1
	bR = oR
	bS = gn
	goto bB
gI:
	dh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	oP = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < oP {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = oP + 1
gJ:
	gm = *(*int32)(unsafe.Add(a, uint32(n)+20))
	oQ = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741824 <= oQ {
		bR = dh
		bS = gm
		goto bB
	}
	oR = dh
	gn = gm
	oS = oQ
	goto bA
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = n
	if bQ < 3 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	xj = m.G1
	xk = m.G34
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = m.Env.PyErr_Format(m, xl, xj+107363, b)
	a = m.M
	goto t
eX:
	oL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if oL == 2 {
		goto gI
	}
	bQ = oL
	goto bz
gK:
	gl = 0
	oM = 1343
	if bQ < gl {
		aY = oM
		aZ = d
		a0 = gl
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bQ
	oN = m.G1
	if bQ == 1 {
		goto gL
	}
	oO = 29282
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oN + oO
	xn = m.G34
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	xp = m.Env.PyErr_Format(m, xo, oN+56102, b+16)
	a = m.M
	g = oM
	h = d
	i = gl
	j = 0
	goto b
gL:
	oO = 107899
	goto gM
gN:
	xv = m.T0[gp].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	xw = Fn4934(m, xv, 2)
	a = m.M
	if xw < 0 {
		goto eC
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < o3 {
		av = ab
		bU = bT
		goto u
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = o4
	if o4 != 0 {
		av = ab
		bU = bT
		goto u
	}
	o5 = ab
	o6 = y
	o7 = bT
	goto bC
gE:
	bT = m.T0[gp].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bT != 0 {
		goto gN
	}
	oX = 1
	goto gF
gG:
	o2 = 107899
	goto gH
e0:
	xz = m.Env.PyList_Append(m, bV, dk)
	a = m.M
	if xz == 0 {
		K = av
		U = gj
		goto bv
	}
	goto eD
F:
	goto ew
cJ:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn == 0 {
		goto cl
	}
	xF = m.G20
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	xH = m.Env.PyErr_GivenExceptionMatches(m, pn, xG)
	a = m.M
	if xH != 0 {
		goto gO
	}
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gv
	g = 1366
	h = d
	i = gv
	j = gv
	goto b
cl:
	gw = Fn4666(m, gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gw
	if gw == 0 {
		goto F
	}
	ac = gw
	goto cL
gO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cl
cM:
	gx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gx
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	po = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < po {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = po + 1
gP:
	pp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < pp {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = pp + 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aU
	gy = 1
	gz = b + 272
	pq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < pq {
		dl = gy
		dm = gz
		aw = aU
		goto E
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = pr
	if pr != 0 {
		dl = gy
		dm = gz
		aw = aU
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	dl = gy
	dm = gz
	aw = aU
	goto E
aI:
	m.Env.X_Py_Dealloc(m, p8)
	a = m.M
	b3 = p6
	b4 = p7
	b5 = p9
	goto m
cP:
	pR = m.Env.PyObject_GetIter(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = pR
	if pR != 0 {
		goto gR
	}
	pS = 0
	p = l0
	q = l1
	o = b
	r = 1366
	s = d
	t = pS
	u = pS
	goto c
aG:
	*(*int32)(unsafe.Add(a, uint32(gD))) = pM + 1
	b0 = gD
	b1 = pN
	goto aH
gS:
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bZ
	pK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < pK {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pK + 1
gT:
	gC = *(*int32)(unsafe.Add(a, uint32(P)+20))
	pL = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741824 <= pL {
		b0 = gC
		b1 = bZ
		goto aH
	}
	pM = pL
	gD = gC
	pN = bZ
	goto aG
aF:
	if bY < 3 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	xS = m.G1
	xT = m.G34
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	xV = m.Env.PyErr_Format(m, xU, xS+107363, b+48)
	a = m.M
	e = 1366
	f = d
	goto a
cO:
	pG = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if pG == 2 {
		goto gS
	}
	bY = pG
	goto aF
gU:
	gB = 0
	pH = 1366
	if bY < gB {
		aY = pH
		aZ = d
		a0 = gB
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	pI = m.G1
	if bY == 1 {
		goto gV
	}
	pJ = 29282
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pI + pJ
	xW = m.G34
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	xY = m.Env.PyErr_Format(m, xX, pI+56102, b+64)
	a = m.M
	g = pH
	h = d
	i = gB
	j = 0
	goto b
gV:
	pJ = 107899
	goto gW
gR:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+308))
	pT = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < pT {
		goto cm
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = pU
	if pU != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
cm:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gG
	pV = *(*int32)(unsafe.Add(a, uint32(b)+312))
	xZ = *(*int32)(unsafe.Add(a, uint32(pV)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(xZ)+112))
	aV = m.T0[gH].(func(*base.Module, int32) int32)(m, pV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aV
	if aV == gG {
		pW = gG
		goto gX
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	b2 = m.T0[gH].(func(*base.Module, int32) int32)(m, x0)
	a = m.M
	if b2 != 0 {
		goto gY
	}
	pW = 1
gX:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+312))
	pX = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < pX {
		goto cn
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = pY
	if pY != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
cn:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gJ
	pZ = 1366
	x1 = Fn4931(m)
	a = m.M
	if x1 != 0 {
		aY = pZ
		aZ = d
		a0 = gJ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pW
	p0 = m.G1
	if aV != 0 {
		goto gZ
	}
	p1 = 29282
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p0 + p1
	x2 = m.G34
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	x4 = m.Env.PyErr_Format(m, x3, p0+56102, b+80)
	a = m.M
	g = pZ
	h = d
	i = gJ
	j = 0
	goto b
gY:
	p2 = 0
	x5 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	x6 = m.T0[gH].(func(*base.Module, int32) int32)(m, x5)
	a = m.M
	x7 = Fn4934(m, x6, 2)
	a = m.M
	if p2 <= x7 {
		goto g1
	}
	g = 1366
	h = d
	i = b2
	j = p2
	goto b
gZ:
	p1 = 107899
	goto g0
g1:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+312))
	p3 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < p3 {
		b3 = b + 312
		b4 = b2
		b5 = aV
		goto m
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = p4
	p5 = b + 312
	if p4 != 0 {
		b3 = p5
		b4 = b2
		b5 = aV
		goto m
	}
	p6 = p5
	p7 = b2
	p8 = gK
	p9 = aV
	goto aI
aK:
	as = N
	eK = 0
	aM = O
	goto aB
cT:
	yf = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[100])))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	yg = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	qk = *(*int32)(unsafe.Add(a, uint32(yg)+72))
	if qk == 0 {
		goto g2
	}
	yh = m.T0[qk].(func(*base.Module, int32, int32) int32)(m, gL, qj)
	a = m.M
	dq = yh
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dq
	ql = 1372
	if dq == 0 {
		e = ql
		f = d
		goto a
	}
	qm = 0
	yj = *(*int32)(unsafe.Add(a, uint32(c)+88))
	yk = *(*int32)(unsafe.Add(a, uint32(c)+80))
	yl = m.Env.PyDict_SetItem(m, yj, dq, yk)
	a = m.M
	if yl < qm {
		aY = ql
		aZ = d
		a0 = qm
		goto f
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+308))
	qn = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < qn {
		goto co
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = qo
	if qo != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	goto aK
g4:
	g = 1369
	h = d
	i = qg
	j = 0
	goto b
cR:
	qg = 0
	qh = m.Env.PyObject_IsTrue(m, b6)
	a = m.M
	if qh < qg {
		goto g4
	}
	qi = qh
	goto cS
g2:
	yi = m.Env.PyObject_GetAttr(m, gL, qj)
	a = m.M
	dq = yi
	goto g3
cC:
	dr = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	qr = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < qr {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = qr + 1
g5:
	qs = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < qs {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = qs + 1
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dr
	qt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qt {
		goto cp
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qu
	if qu != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cp:
	ay = gN
	qv = dr
	qw = b + 272
	qx = 1
	goto cD
cG:
	qH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	yu = m.G13
	if qH == yu {
		goto g7
	}
	yv = m.G11
	if qH != yv {
		goto g8
	}
	qI = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if qI != 2 {
		b8 = qI
		goto cq
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qK = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < qK {
		qL = qJ
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = qK + 1
	yw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	qL = yw
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b7
	gP = *(*int32)(unsafe.Add(a, uint32(qL)+4))
	qM = *(*int32)(unsafe.Add(a, uint32(gP)))
	if qM <= 1073741823 {
		qT = qM
		gS = gP
		qU = b7
		goto cr
	}
	gT = gP
	gU = b7
cs:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+308))
	qV = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < qV {
		goto ct
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = qW
	if qW != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	ds = gT
	dt = gU
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dt
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ds
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = du
	q8 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = q8
	dv = 1341
	if q8 == du {
		e = dv
		f = du
		goto a
	}
	yL = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[100])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	yM = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(yM)+72))
	if ra == 0 {
		goto ha
	}
	yN = m.T0[ra].(func(*base.Module, int32, int32) int32)(m, g0, q9)
	a = m.M
	aA = yN
hb:
	if aA == 0 {
		e = dv
		f = du
		goto a
	}
	rb = 0
	yP = *(*int32)(unsafe.Add(a, uint32(b)+308))
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	yR = m.Env.PyDict_SetItem(m, yP, aA, yQ)
	a = m.M
	if rb <= yR {
		goto hc
	}
	g = dv
	h = aA
	i = rb
	j = 0
	goto b
cu:
	e = rg
	f = 0
	goto a
g8:
	gW = 1335
	z = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	if z == 0 {
		rg = gW
		goto cu
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+308))
	qX = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < qX {
		goto cv
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = qY
	if qY != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
cv:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gY
	yE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(yE)+112))
	aW = m.T0[gZ].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aW
	if aW == gY {
		qZ = gY
		goto hd
	}
	ca = m.T0[gZ].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if ca != 0 {
		goto he
	}
	qZ = 1
hd:
	q0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < q0 {
		goto cw
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = q1
	if q1 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cw:
	q2 = 0
	yF = Fn4931(m)
	a = m.M
	if yF != 0 {
		e = gW
		f = q2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qZ
	q3 = m.G1
	if aW != 0 {
		goto hf
	}
	q4 = 29282
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q3 + q4
	yG = m.G34
	yH = *(*int32)(unsafe.Add(a, uint32(yG)))
	yI = m.Env.PyErr_Format(m, yH, q3+56102, b+192)
	a = m.M
	e = gW
	f = q2
	goto a
cr:
	*(*int32)(unsafe.Add(a, uint32(gS))) = qT + 1
	gT = gS
	gU = qU
	goto cs
hh:
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b9
	qR = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < qR {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = qR + 1
hi:
	gR = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	qS = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741824 <= qS {
		gT = gR
		gU = b9
		goto cs
	}
	qT = qS
	gS = gR
	qU = b9
	goto cr
cq:
	if b8 < 3 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	yx = m.G1
	yy = m.G34
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	yA = m.Env.PyErr_Format(m, yz, yx+107363, b+160)
	a = m.M
	e = 1335
	f = 0
	goto a
g7:
	qN = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if qN == 2 {
		goto hh
	}
	b8 = qN
	goto cq
hj:
	gQ = 0
	qO = 1335
	if b8 < gQ {
		e = qO
		f = gQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b8
	qP = m.G1
	if b8 == 1 {
		goto hk
	}
	qQ = 29282
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qP + qQ
	yB = m.G34
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	yD = m.Env.PyErr_Format(m, yC, qP+56102, b+176)
	a = m.M
	e = qO
	f = gQ
	goto a
hk:
	qQ = 107899
	goto hl
he:
	q5 = 0
	yJ = m.T0[gZ].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	yK = Fn4934(m, yJ, 2)
	a = m.M
	if q5 <= yK {
		goto hm
	}
	aX = z
	dy = 1335
	dz = ca
	dA = q5
	dB = 0
	goto l
hf:
	q4 = 107899
	goto hg
hm:
	q6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < q6 {
		ds = ca
		dt = aW
		goto ar
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = q7
	if q7 != 0 {
		ds = ca
		dt = aW
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ds = ca
	dt = aW
	goto ar
ha:
	yO = m.Env.PyObject_GetAttr(m, g0, q9)
	a = m.M
	aA = yO
	goto hb
hc:
	rc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < rc {
		goto cx
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = rd
	if rd != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cx:
	dw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dw == 0 {
		rg = dv
		goto cu
	}
	yS = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(dw)+16)) = yS
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	re = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < re {
		rf = g1
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = re + 1
	yT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	rf = yT
hn:
	*(*int32)(unsafe.Add(a, uint32(dw)+20)) = rf
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	yU = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dw
	Fn4616(m, yU)
	a = m.M
	cd = l0
	dF = b
	goto k
}
func Fn6780(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn6753(m, l0)
	return a
}
