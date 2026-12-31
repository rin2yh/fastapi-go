//go:build !arm64 && !amd64

package p32

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p31"
	"unsafe"
)

func Fn3280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+78950)
	a = m.M
	return 0
}
func Fn3687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j5, uK, b, j6, uL, gR, uM, cR, j7, j8, uN, uO, uP, j9, T, ka int32
	var uQ, gS, uR, cS, kb, kc, uS, uT, uU, kd, gT, ke, kf, A, kg, uV int32
	var uW, gU, gV, kh, ki, kj, kk, cw, kl, bx, km, uX, by, kn, j, ko int32
	var kp, gW, kq, kr, ks, kt, ku, kv, kw, kx, ky, v, kz, d, kA, uY int32
	var uZ, kB, kC, kD, kE, e7, x, u0, kF, y, N, gX, aV, kG, B, u1 int32
	var u2, kH, e8, u3, gY, kI, gZ, kJ, g0, kK, g1, u4, kL, kM, u5, u6 int32
	var u7, kN, kO, kP, kQ, cx, c, kR, u8, u9, kS, kT, kU, e9, fa, fb int32
	var g2, va, kV, O, g3, D, vb, vc, kW, fc, vd, g4, kX, g5, kY, g6 int32
	var kZ, g7, ve, k0, k1, vf, vg, vh, k2, k3, k4, k5, k6, vi, g8, vj int32
	var cT, k7, k8, vk, vl, vm, k9, U, la, g9, P, vn, vo, ha, hb, lb int32
	var lc, ld, le, bz, lf, lg, cy, vp, bA, lh, e, li, lj, hc, lk, ll int32
	var lm, ln, lo, lp, lq, lr, ls, s, lt, vq, hd, vr, cU, lu, lv, vs int32
	var vt, vu, lw, V, lx, he, t, vv, vw, hf, hg, ly, lz, lA, lB, lC int32
	var lD, cz, bB, vx, bC, lE, f, lF, lG, hh, lH, lI, lJ, lK, lL, lM int32
	var lN, lO, lP, E, lQ, g, lR, vy, vz, lS, lT, lU, lV, fd, W, vA int32
	var lW, ac, hi, Q, aW, vB, vC, lX, fe, vD, hj, lY, hk, lZ, l2, hl int32
	var hm, vE, l3, l4, vF, vG, vH, l5, l6, l7, k, l8, cA, X, l9, vI int32
	var vJ, ma, mb, mc, ff, bD, vK, md, hn, F, bE, vL, vM, me, fg, vN int32
	var ho, mf, hp, mg, mh, hq, hr, vO, mi, mj, vP, vQ, vR, cV, mk, ml int32
	var i, bF, n, mm, vS, vT, mn, mo, cW, fh, fi, vU, mp, R, hs, ad int32
	var vV, vW, mq, fj, vX, ht, mr, hu, ms, mt, hv, hw, vY, mu, mv, vZ int32
	var v0, v1, mw, mx, my, mz, o, fk, mA, mB, v2, mC, hx, cX, v3, S int32
	var mD, v4, mE, mF, mG, v5, mH, v6, mI, v7, v8, ae, hy, hz, v9, mJ int32
	var wa, mK, wb, wc, aX, mL, mM, mN, mO, mP, mQ, mR, mS, wd, mT, we int32
	var mU, mV, mW, mX, l, hA, bG, mY, fl, cB, hB, G, mZ, m0, m1, m2 int32
	var m3, m4, m5, m6, wf, wg, wh, m7, wi, cC, fm, hC, wj, wk, z, m8 int32
	var wl, m9, na, nb, nc, nd, ne, nf, wm, hD, wn, cY, ng, nh, wo, wp int32
	var wq, ni, af, wr, ws, hE, hF, nj, nk, nl, nm, cZ, nn, cD, no, np int32
	var Y, nq, nr, ns, nt, nu, wt, wu, wv, ww, nv, nw, nx, ny, nz, wx int32
	var bH, nA, wy, wz, u, nB, nC, nD, ag, nE, wA, wB, nF, nG, fn, nH int32
	var wC, nI, hG, nJ, nK, c0, wD, wE, wF, wG, hH, nL, nM, nN, wH, wI int32
	var wJ, fo, nO, hI, nP, nQ, hJ, nR, c1, c2, nS, nT, H, nU, nV, wK int32
	var hK, bI, c3, nW, wL, wM, aY, nX, nY, nZ, n0, n1, q, p, cE, wN int32
	var wO, ah, hL, wP, wQ, hM, aZ, wR, n2, wS, wT, wU, hN, n3, n4, a0 int32
	var wV, n5, wW, wX, wY, c4, n6, n7, wZ, w0, cF, c5, n8, n9, hO, hP int32
	var oa, ob, fp, bJ, c6, fq, bK, oc, od, oe, of, hQ, w1, og, w2, w3 int32
	var w4, w5, oh, w6, w7, ai, cG, oi, oj, fr, ok, a1, w8, w9, bL, xa int32
	var aj, c7, xb, xc, ol, c8, xd, xe, ak, om, xf, xg, on, xh, xi, xj int32
	var cH, xk, xl, hR, hS, oo, op, oq, or, os, hT, ot, c9, xm, a2, ou int32
	var ov, ow, ox, hU, oy, oz, xn, xo, cI, oA, oB, fs, ft, oC, oD, hV int32
	var xp, xq, xr, cJ, oE, oF, xs, xt, al, oG, hW, xu, xv, hX, a3, xw int32
	var oH, xx, xy, xz, hY, oI, oJ, a4, xA, oK, xB, xC, oL, xD, da, oM int32
	var oN, oO, oP, xE, xF, cK, db, oQ, oR, hZ, h0, oS, oT, fu, bM, dc int32
	var fv, h1, oU, oV, oW, oX, h2, h3, oY, xG, fw, oZ, o0, o1, h4, h5 int32
	var dd, de, o2, o3, o4, o5, o6, fx, o7, o8, o9, pa, pb, pc, pd, pe int32
	var df, h6, pf, pg, ph, pi, xH, pj, pk, xI, xJ, xK, fy, h7, h8, fz int32
	var pl, pm, pn, po, xL, h9, pp, xM, xN, ia, xO, pq, xP, pr, xQ, xR int32
	var ib, cL, ic, xS, ps, xT, pt, xU, xV, am, pu, xW, pv, xX, pw, xY int32
	var xZ, fA, px, py, Z, pz, x0, id, x1, ie, pA, pB, fB, ig, pC, pD int32
	var fC, fD, fE, dg, dh, di, dj, fF, fG, fH, fI, fJ, a5, fK, fL, fM int32
	var fN, fO, an, a6, pE, pF, x2, pG, x3, pH, x4, x5, ao, pI, x6, pJ int32
	var x7, pK, x8, x9, bN, pL, pM, ya, ih, ii, pN, pO, dk, dl, dm, dn int32
	var aa, a7, pP, pQ, pR, yb, ij, yc, do, pS, pT, yd, ye, yf, pU, I int32
	var pV, yg, ik, yh, dp, pW, pX, yi, yj, yk, pY, il, pZ, a8, yl, ym int32
	var fP, im, p0, p1, p2, p3, p4, p5, dq, bO, yn, bP, p6, bQ, p7, p8 int32
	var p9, qa, qb, qc, qd, qe, qf, yo, qg, yp, qh, yq, yr, fQ, qi, ys int32
	var yt, in, io, qj, qk, ql, qm, cM, qn, qo, bR, qp, yu, bS, qq, bT int32
	var qr, qs, qt, qu, ip, qv, qw, qx, qy, qz, qA, iq, qB, qC, qD, yv int32
	var ir, yw, is, qE, qF, fR, fS, qG, qH, qI, qJ, qK, fT, fU, fV, fW int32
	var fX, qL, bU, dr, ds, dt, du, dv, dw, dx, dy, ap, aq, qM, qN, qO int32
	var qP, yx, it, yy, dz, qQ, qR, yz, yA, yB, qS, J, qT, yC, iu, yD int32
	var dA, qU, qV, yE, yF, yG, qW, ar, yH, yI, iv, iw, qX, qY, qZ, q0 int32
	var cN, q1, q2, bV, yJ, bW, q3, bX, q4, q5, q6, q7, q8, q9, ra, rb int32
	var rc, rd, yK, re, yL, rf, yM, yN, bY, rg, yO, yP, yQ, fY, ix, rh int32
	var ri, rj, rk, rl, rm, cO, rn, ro, yR, bZ, rp, b0, fZ, rq, rr, rs int32
	var rt, ru, rv, rw, rx, ry, rz, iy, rA, rB, rC, yS, iz, yT, iA, rD int32
	var rE, f0, rF, iB, iC, iD, rG, rH, rI, rJ, rK, f1, f2, f3, cP, f4 int32
	var f5, f6, rL, rM, ab, K, rN, rO, yU, rP, yV, rQ, yW, yX, L, iE int32
	var yY, dB, yZ, y0, iF, y1, y2, y3, as, y4, y5, y6, y7, y8, iG, rR int32
	var rS, y9, dC, rT, rU, za, iH, rV, zb, zc, iI, dD, dE, dF, r, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, w, rW, rX, zd, rY, ze, rZ, zf, zg, C, iJ int32
	var zh, dG, zi, zj, iK, zk, zl, zm, aP, zn, zo, zp, zq, zr, iL, r0 int32
	var r1, zs, dH, r2, r3, zt, iM, r4, zu, zv, b1, dI, r5, r6, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3 int32
	var i4, d0, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk int32
	var sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA int32
	var sB, sC, sD, sE, sF, sG, sH, f7, i5, i6, i7, i8, i9, ja, jb, h int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, sI, sJ, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, jc int32
	var jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js int32
	var jt, ju, jv, jw, jx, jy, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, sK, sL, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV int32
	var sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, tb int32
	var tc, td, te, tf, tg, th, ti, tj, tk, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int32
	var gw, tl, tm, jz, jA, jB, jC, jD, tn, to, tp, tq, tr, jE, jF, jG int32
	var jH, jI, jJ, jK, jL, jM, b2, ts, tt, tu, tv, tw, tx, ty, tz, tA int32
	var tB, tC, tD, tE, tF, tG, tH, jN, jO, jP, jQ, jR, jS, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, tI, tJ, tK, tL, tM, tN, tO, tP int32
	var tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, b3, bw, aQ int32
	var aR, b4, cQ, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var aS, aT, aU, gx, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue int32
	var uf, j4, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, ug, uh, ci, gP, gQ, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, ui, uj, uk, ul, um, un, uo, up, uq, ur, us int32
	var ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, uI int32
	var uJ int32
	_, _, _, _ = wG, wJ, w4, xK
	j5 = 0
	uK = m.G0
	b = uK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j5
	j6 = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[0])))
	gR = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	uM = *(*int32)(unsafe.Add(a, uint32(gR)+12))
	cR = m.Env.X_PyDict_GetItem_KnownHash(m, uL, gR, uM)
	a = m.M
	if cR == j5 {
		goto cL
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < j7 {
		T = cR
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = j7 + 1
	T = cR
aG:
	ka = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[0])))
	gS = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[2])))
	uR = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, uQ, gS, uR)
	a = m.M
	if cS == 0 {
		goto cM
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < kb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = kb + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	kg = cS
cO:
	uV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	uW = m.G32
	if uV == uW {
		goto cP
	}
	cw = T
	kl = b + 68
	bx = 0
	km = -2147483648
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	uX = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[3])))
	if by == 0 {
		kx = cw
		ky = bx
		goto cR
	}
	kn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kn {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = kn + 1
cS:
	j = m.Env.PyObject_Vectorcall(m, cw, kl, km, by)
	a = m.M
	if bx == 0 {
		goto v
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ko {
		goto v
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = kp
	if kp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
v:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kq = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < kq {
		goto aH
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = kr
	if kr != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ks = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ks {
		goto aI
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kt
	if kt != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aI:
	ku = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ku {
		goto aJ
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kv
	if kv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aJ:
	if j != 0 {
		goto cT
	}
	kw = 0
	kx = kw
	ky = kw
cR:
	v = 0
	r7 = v
	r8 = kx
	r9 = v
	sa = 321
	sb = v
	sc = v
	sd = v
	se = v
	sf = v
	sg = v
	sh = v
	si = v
	sj = v
	sk = v
	sl = v
	sm = v
	sn = v
	so = ky
cU:
	sp = r7
	sq = r8
	sr = r9
	ss = sa
	st = sb
	su = sc
	sv = sd
	sw = se
	sx = sf
	sy = sg
	sz = sh
	sA = si
	sB = sj
	sC = sk
	sD = sl
	sE = sm
	sF = sn
	sG = so
	sH = 0
cV:
	f7 = 0
	jc = sp
	jd = f7
	je = sq
	jf = f7
	jg = sr
	jh = ss
	ji = st
	jj = su
	jk = sv
	jl = sw
	jm = sx
	jn = sy
	jo = sz
	jp = sA
	jq = sB
	jr = sC
	js = sD
	jt = sE
	ju = sF
	jv = sG
	jw = sH
	jx = f7
	jy = f7
cW:
	if jv == 0 {
		a9 = jc
		ba = b
		bb = jd
		bc = je
		bd = jf
		be = jg
		bf = jh
		bg = ji
		bh = jj
		bi = jk
		bj = jl
		bk = jm
		bl = jn
		bm = jo
		bn = jp
		bo = jq
		bp = jr
		bq = js
		br = jt
		bs = ju
		bt = jw
		bu = jx
		bv = jy
		goto b
	}
	eK = jc
	eL = jd
	eM = je
	eN = jf
	eO = jg
	eP = jh
	eQ = ji
	eR = jj
	eS = jk
	eT = jl
	eU = jm
	eV = jn
	eW = jo
	eX = jp
	eY = jq
	eZ = jr
	e0 = js
	e1 = jt
	e2 = ju
	e3 = jv
	e4 = jw
	e5 = jx
	e6 = jy
aK:
	sK = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < sK {
		a9 = eK
		ba = b
		bb = eL
		bc = eM
		bd = eN
		be = eO
		bf = eP
		bg = eQ
		bh = eR
		bi = eS
		bj = eT
		bk = eU
		bl = eV
		bm = eW
		bn = eX
		bo = eY
		bp = eZ
		bq = e0
		br = e1
		bs = e2
		bt = e4
		bu = e5
		bv = e6
		goto b
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = sL
	if sL != 0 {
		a9 = eK
		ba = b
		bb = eL
		bc = eM
		bd = eN
		be = eO
		bf = eP
		bg = eQ
		bh = eR
		bi = eS
		bj = eT
		bk = eU
		bl = eV
		bm = eW
		bn = eX
		bo = eY
		bp = eZ
		bq = e0
		br = e1
		bs = e2
		bt = e4
		bu = e5
		bv = e6
		goto b
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	a9 = eK
	ba = b
	bb = eL
	bc = eM
	bd = eN
	be = eO
	bf = eP
	bg = eQ
	bh = eR
	bi = eS
	bj = eT
	bk = eU
	bl = eV
	bm = eW
	bn = eX
	bo = eY
	bp = eZ
	bq = e0
	br = e1
	bs = e2
	bt = e4
	bu = e5
	bv = e6
b:
	if bc == 0 {
		b3 = a9
		bw = ba
		aQ = bb
		aR = bd
		b4 = be
		cQ = bf
		b5 = bg
		b6 = bh
		b7 = bi
		b8 = bj
		b9 = bk
		ca = bl
		cb = bm
		cc = bn
		cd = bo
		ce = bp
		cf = bq
		cg = br
		ch = bs
		aS = bt
		aT = bu
		aU = bv
		goto c
	}
	f9 = a9
	ga = ba
	gb = bb
	gc = bc
	gd = bd
	ge = be
	gf = bf
	gg = bg
	gh = bh
	gi = bi
	gj = bj
	gk = bk
	gl = bl
	gm = bm
	gn = bn
	gp = bo
	gq = bp
	gr = bq
	gs = br
	gt = bs
	gu = bt
	gv = bu
	gw = bv
cX:
	tl = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < tl {
		b3 = f9
		bw = ga
		aQ = gb
		aR = gd
		b4 = ge
		cQ = gf
		b5 = gg
		b6 = gh
		b7 = gi
		b8 = gj
		b9 = gk
		ca = gl
		cb = gm
		cc = gn
		cd = gp
		ce = gq
		cf = gr
		cg = gs
		ch = gt
		aS = gu
		aT = gv
		aU = gw
		goto c
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = tm
	if tm != 0 {
		b3 = f9
		bw = ga
		aQ = gb
		aR = gd
		b4 = ge
		cQ = gf
		b5 = gg
		b6 = gh
		b7 = gi
		b8 = gj
		b9 = gk
		ca = gl
		cb = gm
		cc = gn
		cd = gp
		ce = gq
		cf = gr
		cg = gs
		ch = gt
		aS = gu
		aT = gv
		aU = gw
		goto c
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	b3 = f9
	bw = ga
	aQ = gb
	aR = gd
	b4 = ge
	cQ = gf
	b5 = gg
	b6 = gh
	b7 = gi
	b8 = gj
	b9 = gk
	ca = gl
	cb = gm
	cc = gn
	cd = gp
	ce = gq
	cf = gr
	cg = gs
	ch = gt
	aS = gu
	aT = gv
	aU = gw
c:
	gx = *(*int32)(unsafe.Add(a, uint32(bw)+92))
	if gx == 0 {
		goto w
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < t3 {
		goto w
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = t4
	if t4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
w:
	if aS == 0 {
		goto x
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < t5 {
		goto x
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = t6
	if t6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	if aT == 0 {
		goto y
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < t7 {
		goto y
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = t8
	if t8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
y:
	if aU == 0 {
		goto z
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < t9 {
		goto z
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ua
	if ua != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
z:
	if aQ == 0 {
		goto A
	}
	ub = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ub {
		goto A
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = uc
	if uc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	if aR == 0 {
		goto B
	}
	ud = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ud {
		goto B
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ue
	if ue != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	uf = m.G1
	Fn3552(m, uf+20732, cQ, uf+3459)
	a = m.M
	j4 = 0
	if b4 == j4 {
		ci = b3
		gP = bw
		gQ = j4
		cj = b5
		ck = b6
		cl = b7
		cm = b8
		cn = b9
		co = ca
		cp = cb
		cq = cc
		cr = cd
		cs = ce
		ct = cf
		cu = cg
		cv = ch
		goto C
	}
	gy = b3
	gz = bw
	gA = j4
	gB = b4
	gC = b5
	gD = b6
	gE = b7
	gF = b8
	gG = b9
	gH = ca
	gI = cb
	gJ = cc
	gK = cd
	gL = ce
	gM = cf
	gN = cg
	gO = ch
cY:
	ug = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < ug {
		ci = gy
		gP = gz
		gQ = gA
		cj = gC
		ck = gD
		cl = gE
		cm = gF
		cn = gG
		co = gH
		cp = gI
		cq = gJ
		cr = gK
		cs = gL
		ct = gM
		cu = gN
		cv = gO
		goto C
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = uh
	if uh != 0 {
		ci = gy
		gP = gz
		gQ = gA
		cj = gC
		ck = gD
		cl = gE
		cm = gF
		cn = gG
		co = gH
		cp = gI
		cq = gJ
		cr = gK
		cs = gL
		ct = gM
		cu = gN
		cv = gO
		goto C
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	ci = gy
	gP = gz
	gQ = gA
	cj = gC
	ck = gD
	cl = gE
	cm = gF
	cn = gG
	co = gH
	cp = gI
	cq = gJ
	cr = gK
	cs = gL
	ct = gM
	cu = gN
	cv = gO
C:
	if cj == 0 {
		goto D
	}
	ui = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ui {
		goto D
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = uj
	if uj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
D:
	if ck == 0 {
		goto E
	}
	uk = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < uk {
		goto E
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ul
	if ul != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
E:
	if cl == 0 {
		goto F
	}
	um = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < um {
		goto F
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = un
	if un != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
F:
	if cm == 0 {
		goto G
	}
	uo = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < uo {
		goto G
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = up
	if up != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
G:
	if cn == 0 {
		goto H
	}
	uq = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < uq {
		goto H
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ur
	if ur != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
H:
	if co == 0 {
		goto I
	}
	us = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < us {
		goto I
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ut
	if ut != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
I:
	if cp == 0 {
		goto J
	}
	uu = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < uu {
		goto J
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = uv
	if uv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
J:
	if cq == 0 {
		goto K
	}
	uw = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < uw {
		goto K
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ux
	if ux != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
K:
	if cr == 0 {
		goto L
	}
	uy = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < uy {
		goto L
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = uz
	if uz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
L:
	if cs == 0 {
		goto M
	}
	uA = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < uA {
		goto M
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = uB
	if uB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
M:
	if ct == 0 {
		goto N
	}
	uC = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < uC {
		goto N
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = uD
	if uD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
N:
	if cu == 0 {
		goto O
	}
	uE = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < uE {
		goto O
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = uF
	if uF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
O:
	if cv == 0 {
		goto P
	}
	uG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < uG {
		goto P
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = uH
	if uH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
P:
	if ci == 0 {
		goto Q
	}
	uI = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < uI {
		goto Q
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = uJ
	if uJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
Q:
	m.G0 = gP + 96
	return gQ
aL:
	t2 = 0
	b3 = tJ
	bw = b
	aQ = t2
	aR = t2
	b4 = tK
	cQ = tL
	b5 = tM
	b6 = tN
	b7 = tO
	b8 = tP
	b9 = tQ
	ca = tR
	cb = tS
	cc = tT
	cd = tU
	ce = tV
	cf = tW
	cg = tX
	ch = tY
	aS = tZ
	aT = t0
	aU = t1
	goto c
R:
	tI = 0
	tJ = jN
	tK = jO
	tL = jP
	tM = jQ
	tN = jR
	tO = jS
	tP = jT
	tQ = jU
	tR = jV
	tS = jW
	tT = jX
	tU = jY
	tV = jZ
	tW = j0
	tX = j1
	tY = j2
	tZ = j3
	t0 = tI
	t1 = tI
	goto aL
aM:
	tH = 0
	jN = tH
	jO = ts
	jP = tt
	jQ = tu
	jR = tv
	jS = tw
	jT = tx
	jU = ty
	jV = tz
	jW = tA
	jX = tB
	jY = tC
	jZ = tD
	j0 = tE
	j1 = tF
	j2 = tG
	j3 = tH
	goto R
S:
	b2 = 0
	ts = jF
	tt = jG
	tu = jH
	tv = jI
	tw = jJ
	tx = jK
	ty = jL
	tz = jM
	tA = b2
	tB = b2
	tC = b2
	tD = b2
	tE = b2
	tF = b2
	tG = b2
	goto aM
aN:
	jE = 0
	jF = tn
	jG = to
	jH = tp
	jI = tq
	jJ = tr
	jK = jE
	jL = jE
	jM = jE
	goto S
T:
	tn = jA
	to = jB
	tp = jC
	tq = jD
	tr = 0
	goto aN
aO:
	jz = 0
	jA = jz
	jB = 321
	jC = jz
	jD = jz
	goto T
cL:
	j8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j8 == 0 {
		goto cZ
	}
	uN = m.G20
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uP = m.Env.PyErr_GivenExceptionMatches(m, j8, uO)
	a = m.M
	if uP == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	j9 = Fn3555(m, gR)
	a = m.M
	if j9 == 0 {
		goto aO
	}
	T = j9
	goto aG
aP:
	f8 = 0
	f9 = s3
	ga = b
	gb = f8
	gc = s4
	gd = f8
	ge = s5
	gf = s6
	gg = s7
	gh = s8
	gi = s9
	gj = ta
	gk = tb
	gl = tc
	gm = td
	gn = te
	gp = tf
	gq = tg
	gr = th
	gs = ti
	gt = tj
	gu = tk
	gv = f8
	gw = f8
	goto cX
aQ:
	s2 = 0
	s3 = s2
	s4 = sM
	s5 = sN
	s6 = sO
	s7 = sP
	s8 = sQ
	s9 = sR
	ta = sS
	tb = sT
	tc = sU
	td = sV
	te = sW
	tf = sX
	tg = sY
	th = sZ
	ti = s0
	tj = s1
	tk = s2
	goto aP
cM:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto aR
	}
	uS = m.G20
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	uU = m.Env.PyErr_GivenExceptionMatches(m, kc, uT)
	a = m.M
	if uU != 0 {
		goto c0
	}
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kd
	ke = kd
	kf = 321
c1:
	A = 0
	sM = T
	sN = ke
	sO = kf
	sP = A
	sQ = A
	sR = A
	sS = A
	sT = A
	sU = A
	sV = A
	sW = A
	sX = A
	sY = A
	sZ = A
	s0 = A
	s1 = A
	goto aQ
aR:
	gT = Fn3555(m, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gT
	if gT != 0 {
		kg = gT
		goto cO
	}
	ke = 0
	kf = 321
	goto c1
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
cP:
	gU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < kh {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = kh + 1
c2:
	ki = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < ki {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = ki + 1
c3:
	kj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kj {
		goto aS
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kk
	if kk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aS:
	cw = gU
	kl = b + 64
	bx = gV
	km = 1
	goto cQ
d:
	jc = eo
	jd = eq
	je = er
	jf = es
	jg = j
	jh = et
	ji = eH
	jj = eu
	jk = ev
	jl = ew
	jm = eI
	jn = ex
	jo = ey
	jp = ez
	jq = eA
	jr = eB
	js = eD
	jt = eC
	ju = ep
	jv = eE
	jw = eF
	jx = eG
	jy = eJ
	goto cW
U:
	sI = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < sI {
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
		ey = eb
		ez = ec
		eA = ed
		eB = ee
		eC = eg
		eD = eh
		eE = ei
		eF = ej
		eG = ek
		eH = el
		eI = em
		eJ = en
		goto d
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = sJ
	if sJ != 0 {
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
		ey = eb
		ez = ec
		eA = ed
		eB = ee
		eC = eg
		eD = eh
		eE = ei
		eF = ej
		eG = ek
		eH = el
		eI = em
		eJ = en
		goto d
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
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
	ey = eb
	ez = ec
	eA = ed
	eB = ee
	eC = eg
	eD = eh
	eE = ei
	eF = ej
	eG = ek
	eH = el
	eI = em
	eJ = en
	goto d
aT:
	h = 0
	if d == h {
		eo = h
		ep = h
		eq = i6
		er = N
		es = i7
		et = i8
		eu = h
		ev = h
		ew = h
		ex = h
		ey = h
		ez = h
		eA = h
		eB = h
		eC = h
		eD = h
		eE = h
		eF = i9
		eG = ja
		eH = h
		eI = h
		eJ = jb
		goto d
	}
	d1 = h
	d2 = h
	d3 = i6
	d4 = N
	d5 = i7
	d6 = i8
	d7 = h
	d8 = h
	d9 = h
	ea = h
	eb = h
	ec = h
	ed = h
	ee = h
	ef = d
	eg = h
	eh = h
	ei = h
	ej = i9
	ek = ja
	el = h
	em = h
	en = jb
	goto U
V:
	i5 = 0
	i6 = i5
	i7 = 0
	i8 = 322
	i9 = dI
	ja = i5
	jb = i5
	goto aT
cT:
	kz = 0
	d = m.Env.PyList_New(m, kz)
	a = m.M
	if d == 0 {
		jA = j
		jB = 322
		jC = 0
		jD = kz
		goto T
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uY = m.G11
	if kA == uY {
		goto c4
	}
	uZ = m.G13
	if kA != uZ {
		goto c5
	}
c4:
	kB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kB {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kB + 1
c6:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kC
	N = l0
	gX = kC
c7:
	aV = b + 68
	kG = b + 64 | 4
	B = 0
W:
	if gX != 0 {
		goto c8
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	u2 = m.G11
	kH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u1 != u2 {
		goto c9
	}
	if kH <= e8 {
		goto i
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(u3+e8<<2)))
	kI = *(*int32)(unsafe.Add(a, uint32(gY)))
	if kI < 1073741824 {
		g0 = gY
		kK = kI
		goto aU
	}
	g1 = gY
aV:
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u4 + 1
	w = g1
da:
	if B == 0 {
		goto X
	}
	rW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < rW {
		goto X
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = rX
	if rX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	zd = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[4])))
	ze = *(*int32)(unsafe.Add(a, uint32(w)+4))
	rZ = *(*int32)(unsafe.Add(a, uint32(ze)+72))
	if rZ == 0 {
		goto db
	}
	zf = m.T0[rZ].(func(*base.Module, int32, int32) int32)(m, w, rY)
	a = m.M
	C = zf
dc:
	iJ = 0
	if C == iJ {
		b1 = w
		dI = iJ
		goto e
	}
	zh = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[5])))
	zi = m.G5
	if dG != zi {
		goto dd
	}
	zj = m.G5
	if C != zj {
		goto j
	}
	dH = 1
k:
	r2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < r2 {
		goto aW
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = r3
	if r3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aW:
	if dH == 0 {
		B = w
		goto W
	}
	zt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if zt <= iM {
		goto de
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < r4 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = r4 + 1
df:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iM + 1
	zu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(zu+iM<<2))) = w
	B = w
	goto W
Y:
	d0 = 0
	d1 = iN
	d2 = iO
	d3 = d0
	d4 = iP
	d5 = d0
	d6 = iQ
	d7 = iR
	d8 = iS
	d9 = iT
	ea = iU
	eb = iV
	ec = iW
	ed = iX
	ee = iY
	ef = iZ
	eg = i0
	eh = i1
	ei = i2
	ej = d0
	ek = d0
	el = i3
	em = i4
	en = d0
	goto U
f:
	iN = dJ
	iO = dK
	iP = 0
	iQ = dL
	iR = dM
	iS = dN
	iT = dO
	iU = dP
	iV = dQ
	iW = dR
	iX = dS
	iY = dT
	iZ = dU
	i0 = dV
	i1 = dW
	i2 = dX
	i3 = dY
	i4 = dZ
	goto Y
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	kD = 322
	kE = 0
	e7 = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if e7 == 0 {
		x = 0
		dJ = x
		dK = x
		dL = kD
		dM = x
		dN = x
		dO = x
		dP = x
		dQ = x
		dR = x
		dS = x
		dT = x
		dU = d
		dV = x
		dW = x
		dX = x
		dY = kE
		dZ = x
		goto f
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(u0)+112))
	if kF != 0 {
		N = e7
		gX = kF
		goto c7
	}
	y = 0
	iN = y
	iO = y
	iP = e7
	iQ = kD
	iR = y
	iS = y
	iT = y
	iU = y
	iV = y
	iW = y
	iX = y
	iY = y
	iZ = d
	i0 = y
	i1 = y
	i2 = y
	i3 = kE
	i4 = y
	goto Y
e:
	r5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < r5 {
		goto V
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = r6
	if r6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto V
aX:
	b1 = w
	dI = iJ
	goto e
a:
	if aH != 0 {
		d1 = at
		d2 = au
		d3 = av
		d4 = aw
		d5 = ax
		d6 = ay
		d7 = az
		d8 = aA
		d9 = aB
		ea = aC
		eb = aD
		ec = aE
		ed = aF
		ee = aG
		ef = aH
		eg = aI
		eh = aJ
		ei = aK
		ej = aL
		ek = aM
		el = d
		em = aN
		en = aO
		goto U
	}
	eo = at
	ep = au
	eq = av
	er = aw
	es = ax
	et = ay
	eu = az
	ev = aA
	ew = aB
	ex = aC
	ey = aD
	ez = aE
	eA = aF
	eB = aG
	eC = aI
	eD = aJ
	eE = aK
	eF = aL
	eG = aM
	eH = d
	eI = aN
	eJ = aO
	goto d
g:
	Fn3529(m, dE)
	a = m.M
	r = 0
	at = r
	au = r
	av = r
	aw = dD
	ax = cx
	ay = 323
	az = r
	aA = r
	aB = r
	aC = r
	aD = r
	aE = r
	aF = r
	aG = r
	aH = c
	aI = r
	aJ = r
	aK = r
	aL = dF
	aM = r
	aN = r
	aO = r
	goto a
aY:
	D = 0
Z:
	if g3 != 0 {
		goto dg
	}
	vb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	vc = m.G11
	kW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if vb != vc {
		goto dh
	}
	if kW <= fc {
		goto l
	}
	vd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(vd+fc<<2)))
	kX = *(*int32)(unsafe.Add(a, uint32(g4)))
	if kX < 1073741824 {
		g6 = g4
		kZ = kX
		goto aZ
	}
	g7 = g4
a0:
	ve = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ve + 1
	K = g7
di:
	if D == 0 {
		goto aa
	}
	rN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < rN {
		goto aa
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = rO
	if rO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	yU = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[4])))
	yV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	rQ = *(*int32)(unsafe.Add(a, uint32(yV)+72))
	if rQ == 0 {
		goto dj
	}
	yW = m.T0[rQ].(func(*base.Module, int32, int32) int32)(m, K, rP)
	a = m.M
	L = yW
dk:
	iE = 0
	if L == iE {
		iI = iE
		goto ab
	}
	yY = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[6])))
	yZ = m.G5
	if dB != yZ {
		goto dl
	}
	y0 = m.G5
	if L != y0 {
		goto m
	}
	dC = 1
n:
	rT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < rT {
		goto a1
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = rU
	if rU != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a1:
	if dC == 0 {
		D = K
		goto Z
	}
	za = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if za <= iH {
		goto dm
	}
	rV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rV {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = rV + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iH + 1
	zb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(zb+iH<<2))) = K
	D = K
	goto Z
do:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	fa = 0
	fb = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if fb == fa {
		dD = fa
		dE = fa
		dF = fa
		goto g
	}
	g2 = 0
	va = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(va)+112))
	if kV == g2 {
		dD = fb
		dE = g2
		dF = g2
		goto g
	}
	O = fb
	g3 = kV
	goto aY
dp:
	kU = 0
	if B == kU {
		goto dq
	}
	b1 = B
	dI = 0
	goto e
i:
	kN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kN {
		goto a2
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kO
	if kO != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a2:
	if B == 0 {
		goto ac
	}
	kP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kP {
		goto ac
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kQ
	if kQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	cx = 0
	c = m.Env.PyList_New(m, cx)
	a = m.M
	if c == cx {
		dD = cx
		dE = cx
		dF = cx
		goto g
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u8 = m.G11
	if kR == u8 {
		goto dr
	}
	u9 = m.G13
	if kR != u9 {
		goto do
	}
dr:
	kS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kS {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kS + 1
ds:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kT
	O = l0
	g3 = kT
	goto aY
c8:
	kL = m.T0[gX].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if kL != 0 {
		w = kL
		goto da
	}
	kM = m.Env.PyErr_Occurred(m)
	a = m.M
	if kM == 0 {
		goto i
	}
	u5 = m.G15
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = Fn3576(m, kM, u6)
	a = m.M
	if u7 == 0 {
		goto dp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aU:
	*(*int32)(unsafe.Add(a, uint32(g0))) = kK + 1
	g1 = g0
	goto aV
c9:
	if kH <= e8 {
		goto i
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(N+16+e8<<2)))
	kJ = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < kJ {
		g1 = gZ
		goto aV
	}
	g0 = gZ
	kK = kJ
	goto aU
dq:
	e9 = 0
	i6 = e9
	i7 = kU
	i8 = 322
	i9 = e9
	ja = e9
	jb = e9
	goto aT
ab:
	dD = O
	dE = K
	dF = iI
	goto g
dt:
	iI = L
	goto ab
l:
	k2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < k2 {
		goto a3
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = k3
	if k3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a3:
	if D == 0 {
		goto ad
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < k4 {
		goto ad
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = k5
	if k5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	k6 = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[0])))
	g8 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[7])))
	vj = *(*int32)(unsafe.Add(a, uint32(g8)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, vi, g8, vj)
	a = m.M
	if cT == 0 {
		goto du
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < k7 {
		U = cT
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = k7 + 1
	U = cT
a4:
	la = 0
	g9 = m.Env.PySet_New(m, la)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g9
	if g9 != 0 {
		goto dv
	}
	P = 0
	jN = P
	jO = j
	jP = 325
	jQ = d
	jR = c
	jS = la
	jT = P
	jU = P
	jV = P
	jW = P
	jX = P
	jY = P
	jZ = P
	j0 = P
	j1 = P
	j2 = P
	j3 = U
	goto R
dg:
	k0 = m.T0[g3].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if k0 != 0 {
		K = k0
		goto di
	}
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 == 0 {
		goto l
	}
	vf = m.G15
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	vh = Fn3576(m, k1, vg)
	a = m.M
	if vh != 0 {
		goto dw
	}
	dD = O
	dE = D
	dF = 0
	goto g
aZ:
	*(*int32)(unsafe.Add(a, uint32(g6))) = kZ + 1
	g7 = g6
	goto a0
dh:
	if kW <= fc {
		goto l
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(O+16+fc<<2)))
	kY = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < kY {
		g7 = g5
		goto a0
	}
	g6 = g5
	kZ = kY
	goto aZ
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
a5:
	jA = j
	jB = 324
	jC = d
	jD = c
	goto T
du:
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 == 0 {
		goto dx
	}
	vk = m.G20
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	vm = m.Env.PyErr_GivenExceptionMatches(m, k8, vl)
	a = m.M
	if vm == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	k9 = Fn3555(m, g8)
	a = m.M
	if k9 == 0 {
		goto a5
	}
	U = k9
	goto a4
dv:
	vn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	vo = m.G32
	if vn == vo {
		goto dy
	}
	bz = 0
	lf = -2147483647
	lg = aV
	cy = U
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz
	vp = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[8])))
	if bA == 0 {
		lr = bz
		ls = cy
		goto dA
	}
	lh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lh {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = lh + 1
dB:
	e = m.Env.PyObject_Vectorcall(m, cy, lg, lf, bA)
	a = m.M
	if bz == 0 {
		goto ae
	}
	li = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < li {
		goto ae
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = lj
	if lj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ae:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lk = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < lk {
		goto a6
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = ll
	if ll != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	lm = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lm {
		goto a7
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ln
	if ln != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a7:
	lo = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lo {
		goto a8
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lp
	if lp != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
a8:
	if e != 0 {
		goto dC
	}
	lq = 0
	lr = lq
	ls = lq
dA:
	s = 0
	a9 = s
	ba = b
	bb = s
	bc = lr
	bd = s
	be = j
	bf = 324
	bg = d
	bh = c
	bi = s
	bj = s
	bk = s
	bl = s
	bm = s
	bn = s
	bo = s
	bp = s
	bq = s
	br = s
	bs = s
	bt = ls
	bu = s
	bv = s
	goto b
dy:
	ha = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(U)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < lb {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = lb + 1
dD:
	lc = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < lc {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = lc + 1
dE:
	ld = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ld {
		goto a9
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = le
	if le != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a9:
	bz = hb
	lf = 2
	lg = b + 64
	cy = ha
	goto dz
dC:
	lt = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[0])))
	hd = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[7])))
	vr = *(*int32)(unsafe.Add(a, uint32(hd)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, vq, hd, vr)
	a = m.M
	if cU == 0 {
		goto dF
	}
	lu = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lu {
		V = cU
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = lu + 1
	V = cU
ba:
	lx = 0
	he = m.Env.PySet_New(m, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = he
	if he != 0 {
		goto dG
	}
	t = 0
	eK = t
	eL = t
	eM = t
	eN = lx
	eO = j
	eP = 328
	eQ = d
	eR = c
	eS = e
	eT = t
	eU = t
	eV = t
	eW = t
	eX = t
	eY = t
	eZ = t
	e0 = t
	e1 = t
	e2 = t
	e3 = V
	e4 = t
	e5 = t
	e6 = t
	goto aK
bb:
	tn = j
	to = 327
	tp = d
	tq = c
	tr = e
	goto aN
dF:
	lv = m.Env.PyErr_Occurred(m)
	a = m.M
	if lv == 0 {
		goto dH
	}
	vs = m.G20
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = m.Env.PyErr_GivenExceptionMatches(m, lv, vt)
	a = m.M
	if vu == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	lw = Fn3555(m, hd)
	a = m.M
	if lw == 0 {
		goto bb
	}
	V = lw
	goto ba
dG:
	vv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	vw = m.G32
	if vv == vw {
		goto dI
	}
	lC = -2147483647
	lD = aV
	cz = V
	bB = 0
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = he
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	vx = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[8])))
	if bC == 0 {
		lO = cz
		lP = bB
		goto dK
	}
	lE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lE {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = lE + 1
dL:
	f = m.Env.PyObject_Vectorcall(m, cz, lD, lC, bC)
	a = m.M
	if bB == 0 {
		goto af
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < lF {
		goto af
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = lG
	if lG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
af:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lH = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < lH {
		goto bc
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = lI
	if lI != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	lJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lJ {
		goto bd
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = lK
	if lK != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bd:
	lL = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lL {
		goto be
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lM
	if lM != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
be:
	if f != 0 {
		goto dM
	}
	lN = 0
	lO = lN
	lP = lN
dK:
	E = 0
	sp = E
	sq = E
	sr = j
	ss = 327
	st = d
	su = c
	sv = e
	sw = E
	sx = E
	sy = E
	sz = E
	sA = E
	sB = E
	sC = E
	sD = E
	sE = E
	sF = E
	sG = lO
	sH = lP
	goto cV
dI:
	hf = *(*int32)(unsafe.Add(a, uint32(V)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ly = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < ly {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = ly + 1
dN:
	lz = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < lz {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = lz + 1
dO:
	lA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lA {
		goto bf
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lB
	if lB != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bf:
	lC = 2
	lD = b + 64
	cz = hf
	bB = hg
	goto dJ
dM:
	lQ = 0
	g = m.Env.PyList_New(m, lQ)
	a = m.M
	if g == 0 {
		jF = j
		jG = 330
		jH = d
		jI = c
		jJ = e
		jK = f
		jL = 0
		jM = lQ
		goto S
	}
	lR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vy = m.G11
	if lR == vy {
		goto dP
	}
	vz = m.G13
	if lR != vz {
		goto dQ
	}
dP:
	lS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lS {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lS + 1
dR:
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lT
	hi = lT
	Q = e
dS:
	aW = 0
dT:
	if hi != 0 {
		goto dU
	}
	vB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	vC = m.G11
	lX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if vB != vC {
		goto dV
	}
	if lX <= fe {
		goto o
	}
	vD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(vD+fe<<2)))
	lY = *(*int32)(unsafe.Add(a, uint32(hj)))
	if lY < 1073741824 {
		l2 = lY
		hl = hj
		goto bg
	}
	hm = hj
bh:
	vE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vE + 1
	aq = hm
dW:
	if aW == 0 {
		goto ag
	}
	qM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < qM {
		goto ag
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = qN
	if qN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	qO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = qO
	qP = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[0])))
	it = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[9])))
	yy = *(*int32)(unsafe.Add(a, uint32(it)+12))
	dz = m.Env.X_PyDict_GetItem_KnownHash(m, yx, it, yy)
	a = m.M
	if dz == qO {
		goto dX
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < qQ {
		J = dz
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = qQ + 1
	J = dz
bi:
	qT = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[0])))
	iu = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[10])))
	yD = *(*int32)(unsafe.Add(a, uint32(iu)+12))
	dA = m.Env.X_PyDict_GetItem_KnownHash(m, yC, iu, yD)
	a = m.M
	if dA == 0 {
		goto dY
	}
	qU = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < qU {
		ar = dA
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = qU + 1
	ar = dA
bj:
	yH = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	yI = m.G32
	if yH == yI {
		goto dZ
	}
	cN = ar
	q1 = -2147483648
	q2 = aV
	bV = 0
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	yJ = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[11])))
	if bW == 0 {
		rb = cN
		rc = bV
		goto d1
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < q3 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = q3 + 1
d2:
	bX = m.Env.PyObject_Vectorcall(m, cN, q2, q1, bW)
	a = m.M
	if bV == 0 {
		goto ah
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < q4 {
		goto ah
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = q5
	if q5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ah:
	q6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < q6 {
		goto bk
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = q7
	if q7 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bk:
	q8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < q8 {
		goto bl
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = q9
	if q9 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bl:
	if bX != 0 {
		goto d3
	}
	ra = 0
	rb = ra
	rc = ra
d1:
	rd = 0
	f1 = rb
	f2 = rd
	f3 = 332
	cP = aq
	f4 = J
	f5 = rd
	f6 = rc
ai:
	rL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < rL {
		goto bm
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = rM
	if rM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bm:
	ab = 0
	at = ab
	au = ab
	av = f1
	aw = f2
	ax = 0
	ay = f3
	az = c
	aA = e
	aB = f
	aC = ab
	aD = ab
	aE = ab
	aF = ab
	aG = ab
	aH = g
	aI = ab
	aJ = ab
	aK = Q
	aL = f4
	aM = f5
	aN = ab
	aO = f6
	goto a
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	lU = 336
	lV = 0
	fd = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if fd == 0 {
		W = 0
		dJ = W
		dK = W
		dL = lU
		dM = c
		dN = e
		dO = f
		dP = W
		dQ = W
		dR = W
		dS = W
		dT = W
		dU = g
		dV = W
		dW = W
		dX = W
		dY = d
		dZ = lV
		goto f
	}
	vA = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(vA)+112))
	if lW != 0 {
		hi = lW
		Q = fd
		goto dS
	}
	ac = 0
	dJ = ac
	dK = ac
	dL = lU
	dM = c
	dN = e
	dO = f
	dP = ac
	dQ = ac
	dR = ac
	dS = ac
	dT = ac
	dU = g
	dV = ac
	dW = ac
	dX = fd
	dY = d
	dZ = lV
	goto f
bn:
	rK = 0
	f1 = rK
	f2 = rG
	f3 = rH
	cP = aq
	f4 = rI
	f5 = rJ
	f6 = rK
	goto ai
aj:
	rG = iB
	rH = iC
	rI = iD
	rJ = 0
	goto bn
bo:
	rF = 0
	iB = rF
	iC = 331
	iD = rF
	goto aj
bp:
	iB = 0
	iC = 332
	iD = J
	goto aj
d4:
	iB = b0
	iC = 330
	iD = 0
	goto aj
h:
	Fn3529(m, dv)
	a = m.M
	ap = 0
	at = ap
	au = ap
	av = dr
	aw = ds
	ax = dt
	ay = du
	az = c
	aA = e
	aB = f
	aC = ap
	aD = ap
	aE = ap
	aF = ap
	aG = ap
	aH = k
	aI = ap
	aJ = ap
	aK = dw
	aL = dx
	aM = dy
	aN = g
	aO = l7
	goto a
bq:
	bU = 0
	dr = bU
	ds = bU
	dt = bU
	du = qL
	dv = bU
	dw = bU
	dx = bU
	dy = bU
	goto h
d5:
	l9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	vI = m.G11
	if l9 == vI {
		goto d6
	}
	vJ = m.G13
	if l9 != vJ {
		goto d7
	}
d6:
	ma = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ma {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ma + 1
d8:
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mb
	hn = mb
	F = f
d9:
	bE = 0
ea:
	if hn != 0 {
		goto eb
	}
	vL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	vM = m.G11
	me = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if vL != vM {
		goto ec
	}
	if me <= fg {
		goto p
	}
	vN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(vN+fg<<2)))
	mf = *(*int32)(unsafe.Add(a, uint32(ho)))
	if mf < 1073741824 {
		mh = mf
		hq = ho
		goto br
	}
	hr = ho
bs:
	vO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vO + 1
	a7 = hr
ed:
	if bE == 0 {
		goto ak
	}
	pP = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < pP {
		goto ak
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = pQ
	if pQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ak:
	pR = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[0])))
	ij = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[9])))
	yc = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, yb, ij, yc)
	a = m.M
	if do == 0 {
		goto ee
	}
	pS = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < pS {
		I = do
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = pS + 1
	I = do
bt:
	pV = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[0])))
	ik = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[10])))
	yh = *(*int32)(unsafe.Add(a, uint32(ik)+12))
	dp = m.Env.X_PyDict_GetItem_KnownHash(m, yg, ik, yh)
	a = m.M
	if dp == 0 {
		goto ef
	}
	pW = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < pW {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = pW + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dp
	a8 = dp
eh:
	yl = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ym = m.G32
	if yl == ym {
		goto ei
	}
	p4 = -2147483648
	p5 = aV
	dq = a8
	bO = 0
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	yn = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[11])))
	if bP == 0 {
		qe = bO
		goto ek
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < p6 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = p6 + 1
el:
	bQ = m.Env.PyObject_Vectorcall(m, dq, p5, p4, bP)
	a = m.M
	if bO == 0 {
		goto al
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < p7 {
		goto al
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = p8
	if p8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
al:
	p9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < p9 {
		goto bu
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qa
	if qa != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bu:
	qb = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < qb {
		goto bv
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = qc
	if qc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bv:
	qd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = qd
	if bQ != 0 {
		goto em
	}
	qe = qd
ek:
	qf = 0
	fT = qf
	fU = I
	fV = 340
	fW = qf
	fX = qe
am:
	dr = fT
	ds = 0
	dt = fU
	du = fV
	dv = a7
	dw = F
	dx = fW
	dy = fX
	goto h
en:
	l8 = 336
	cA = 0
	if aW != 0 {
		f1 = cA
		f2 = cA
		f3 = l8
		cP = aW
		f4 = cA
		f5 = cA
		f6 = cA
		goto ai
	}
	X = 0
	iN = X
	iO = X
	iP = cA
	iQ = l8
	iR = c
	iS = e
	iT = f
	iU = X
	iV = X
	iW = X
	iX = X
	iY = X
	iZ = g
	i0 = X
	i1 = X
	i2 = Q
	i3 = d
	i4 = X
	goto Y
o:
	l5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < l5 {
		goto bw
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = l6
	if l6 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bw:
	Fn3529(m, aW)
	a = m.M
	l7 = 0
	k = m.Env.PyList_New(m, l7)
	a = m.M
	if k != 0 {
		goto d5
	}
	qL = 338
	goto bq
dU:
	l3 = m.T0[hi].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if l3 != 0 {
		aq = l3
		goto dW
	}
	l4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l4 == 0 {
		goto o
	}
	vF = m.G15
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = Fn3576(m, l4, vG)
	a = m.M
	if vH == 0 {
		goto en
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bg:
	*(*int32)(unsafe.Add(a, uint32(hl))) = l2 + 1
	hm = hl
	goto bh
dV:
	if lX <= fe {
		goto o
	}
	hk = *(*int32)(unsafe.Add(a, uint32(Q+16+fe<<2)))
	lZ = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < lZ {
		hm = hk
		goto bh
	}
	l2 = lZ
	hl = hk
	goto bg
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	mc = 344
	ff = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ff == 0 {
		qL = mc
		goto bq
	}
	bD = 0
	vK = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	md = *(*int32)(unsafe.Add(a, uint32(vK)+112))
	if md == bD {
		dr = bD
		ds = bD
		dt = bD
		du = mc
		dv = bD
		dw = ff
		dx = bD
		dy = bD
		goto h
	}
	hn = md
	F = ff
	goto d9
bx:
	qK = 0
	fT = qH
	fU = qI
	fV = qJ
	fW = qK
	fX = qK
	goto am
by:
	qG = 0
	qH = qG
	qI = qG
	qJ = 339
	goto bx
eo:
	fS = 0
	dr = fS
	ds = bT
	dt = fS
	du = 338
	dv = a7
	dw = F
	dx = fS
	dy = fS
	goto h
p:
	mk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mk {
		goto bz
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ml
	if ml != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bz:
	Fn3529(m, bE)
	a = m.M
	i = m.Env.PyNumber_Add(m, g, k)
	a = m.M
	if i != 0 {
		goto ep
	}
	jF = j
	jG = 346
	jH = d
	jI = c
	jJ = e
	jK = f
	jL = g
	jM = k
	goto S
eb:
	mi = m.T0[hn].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if mi != 0 {
		a7 = mi
		goto ed
	}
	mj = m.Env.PyErr_Occurred(m)
	a = m.M
	if mj == 0 {
		goto p
	}
	vP = m.G15
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	vR = Fn3576(m, mj, vQ)
	a = m.M
	if vR != 0 {
		goto eq
	}
	cV = 0
	dr = cV
	ds = cV
	dt = cV
	du = 344
	dv = bE
	dw = F
	dx = cV
	dy = cV
	goto h
br:
	*(*int32)(unsafe.Add(a, uint32(hq))) = mh + 1
	hr = hq
	goto bs
ec:
	if me <= fg {
		goto p
	}
	hp = *(*int32)(unsafe.Add(a, uint32(F+16+fg<<2)))
	mg = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < mg {
		hr = hp
		goto bs
	}
	mh = mg
	hq = hp
	goto br
eq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
ep:
	bF = 0
	n = m.Env.PySet_New(m, bF)
	a = m.M
	if n == bF {
		dk = bF
		dl = bF
		dm = bF
		dn = bF
		goto q
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vS = m.G11
	if mm == vS {
		goto er
	}
	vT = m.G13
	if mm != vT {
		goto es
	}
er:
	mn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mn {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mn + 1
et:
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mo
	R = l0
	hs = mo
eu:
	ad = 0
an:
	if hs != 0 {
		goto ev
	}
	vV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	vW = m.G11
	mq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if vV != vW {
		goto ew
	}
	if mq <= fj {
		goto r
	}
	vX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(vX+fj<<2)))
	mr = *(*int32)(unsafe.Add(a, uint32(ht)))
	if mr < 1073741824 {
		mt = mr
		hv = ht
		goto bA
	}
	hw = ht
bB:
	vY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vY + 1
	a6 = hw
ex:
	if ad == 0 {
		goto ao
	}
	pE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pE {
		goto ao
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pF
	if pF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ao:
	x2 = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[12])))
	x3 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(x3)+72))
	if pH == 0 {
		goto ey
	}
	x4 = m.T0[pH].(func(*base.Module, int32, int32) int32)(m, a6, pG)
	a = m.M
	ao = x4
ez:
	pI = 0
	if ao != 0 {
		goto eA
	}
	ih = pI
	ii = 0
bC:
	dk = ih
	dl = ii
	dm = R
	dn = a6
q:
	Fn3529(m, dn)
	a = m.M
	aa = 0
	at = aa
	au = aa
	av = bF
	aw = dk
	ax = dl
	ay = 347
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = aa
	aF = aa
	aG = aa
	aH = n
	aI = aa
	aJ = aa
	aK = dm
	aL = aa
	aM = aa
	aN = g
	aO = aa
	goto a
es:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	cW = 0
	fh = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if fh == cW {
		dk = cW
		dl = cW
		dm = cW
		dn = cW
		goto q
	}
	fi = 0
	vU = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(vU)+112))
	if mp == fi {
		dk = fi
		dl = fi
		dm = fh
		dn = fi
		goto q
	}
	R = fh
	hs = mp
	goto eu
r:
	mx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < mx {
		goto bD
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = my
	if my != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bD:
	Fn3529(m, ad)
	a = m.M
	mz = 0
	o = m.Env.PySet_New(m, mz)
	a = m.M
	if o != 0 {
		goto eB
	}
	fk = 0
	fK = fk
	fL = fk
	fM = 348
	fN = fk
	fO = fk
ap:
	Fn3529(m, fO)
	a = m.M
	an = 0
	at = an
	au = an
	av = mz
	aw = fK
	ax = fL
	ay = fM
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = n
	aF = an
	aG = an
	aH = o
	aI = an
	aJ = an
	aK = fN
	aL = an
	aM = an
	aN = g
	aO = an
	goto a
ev:
	mu = m.T0[hs].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if mu != 0 {
		a6 = mu
		goto ex
	}
	mv = m.Env.PyErr_Occurred(m)
	a = m.M
	if mv == 0 {
		goto r
	}
	vZ = m.G15
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	v1 = Fn3576(m, mv, v0)
	a = m.M
	if v1 != 0 {
		goto eC
	}
	mw = 0
	dk = mw
	dl = mw
	dm = R
	dn = ad
	goto q
bA:
	*(*int32)(unsafe.Add(a, uint32(hv))) = mt + 1
	hw = hv
	goto bB
ew:
	if mq <= fj {
		goto r
	}
	hu = *(*int32)(unsafe.Add(a, uint32(R+16+fj<<2)))
	ms = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < ms {
		hw = hu
		goto bB
	}
	mt = ms
	hv = hu
	goto bA
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
eB:
	mA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mA {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = mA + 1
eD:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mB
	v2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if v2 < 1 {
		mU = mB
		goto bE
	}
	mC = 0
	hx = mC
	cX = mC
eE:
	v3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = *(*int32)(unsafe.Add(a, uint32(v3+hx<<2)))
	mD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mD {
		mE = hx
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = mD + 1
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	mE = v4
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mE + 1
	if cX == 0 {
		goto aq
	}
	mF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mF {
		goto aq
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = mG
	if mG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aq:
	v5 = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[12])))
	v6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(v6)+72))
	if mI == 0 {
		goto eG
	}
	v7 = m.T0[mI].(func(*base.Module, int32, int32) int32)(m, S, mH)
	a = m.M
	ae = v7
eH:
	hy = 0
	hz = 349
	if ae == hy {
		goto bF
	}
	v9 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[13])))
	wa = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(wa)+72))
	if mK == 0 {
		goto eI
	}
	wb = m.T0[mK].(func(*base.Module, int32, int32) int32)(m, ae, mJ)
	a = m.M
	aX = wb
eJ:
	if aX != 0 {
		goto eK
	}
	fK = hy
	fL = ae
	fM = hz
	fN = i
	fO = S
	goto ap
bF:
	fK = hy
	fL = 0
	fM = hz
	fN = i
	fO = S
	goto ap
bE:
	mV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mV {
		goto bG
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mW
	if mW != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bG:
	Fn3529(m, mU)
	a = m.M
	mX = 0
	l = m.Env.PyList_New(m, mX)
	a = m.M
	if l != 0 {
		goto eL
	}
	mY = 351
eM:
	fl = 0
	fF = fl
	fG = fl
	fH = mY
	fI = fl
	fJ = fl
ar:
	Fn3529(m, fJ)
	a = m.M
	a5 = 0
	at = a5
	au = a5
	av = mX
	aw = fF
	ax = fG
	ay = fH
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = n
	aF = o
	aG = a5
	aH = l
	aI = a5
	aJ = a5
	aK = fI
	aL = a5
	aM = a5
	aN = g
	aO = a5
	goto a
eN:
	mU = S
	goto bE
eG:
	v8 = m.Env.PyObject_GetAttr(m, S, mH)
	a = m.M
	ae = v8
	goto eH
eI:
	wc = m.Env.PyObject_GetAttr(m, ae, mJ)
	a = m.M
	aX = wc
	goto eJ
eK:
	mL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < mL {
		goto bH
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mM
	if mM != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bH:
	mN = m.Env.PySet_Contains(m, n, aX)
	a = m.M
	if -1 < mN {
		mQ = mN
		goto bI
	}
	mO = 0
	mP = Fn3688(m, n, aX)
	a = m.M
	if mO <= mP {
		mQ = mP
		goto bI
	}
	fK = aX
	fL = mO
	fM = hz
	fN = i
	fO = S
	goto ap
bI:
	mR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mR {
		goto bJ
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mS
	if mS != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bJ:
	if mQ != 0 {
		goto eO
	}
	wd = m.Env.PySet_Add(m, o, S)
	a = m.M
	if wd != 0 {
		goto bF
	}
eO:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	we = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if mT < we {
		hx = mT
		cX = S
		goto eE
	}
	goto eN
eP:
	cB = m.Env.PySequence_List(m, o)
	a = m.M
	if cB != 0 {
		goto eQ
	}
	hB = 0
	fF = hB
	fG = hB
	fH = hA
	fI = bG
	fJ = hB
	goto ar
eL:
	hA = 361
	bG = m.Env.PySequence_List(m, l0)
	a = m.M
	if bG != 0 {
		goto eP
	}
	mY = hA
	goto eM
eQ:
	G = m.Env.PyNumber_Add(m, bG, cB)
	a = m.M
	if G == 0 {
		mZ = 0
		fF = cB
		fG = mZ
		fH = hA
		fI = bG
		fJ = mZ
		goto ar
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < m0 {
		goto bK
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = m1
	if m1 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bK:
	m2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < m2 {
		goto bL
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = m3
	if m3 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bL:
	m4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < m4 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = m4 + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	m5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < m5 {
		goto bM
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = m6
	if m6 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bM:
	wf = m.G5
	wg = m.G14
	wh = m.G26
	m7 = base.B2i32(l1 == wh)
	wi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cC = 0
	fm = wi
eS:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	wj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if wj <= hC {
		goto eT
	}
	wk = *(*int32)(unsafe.Add(a, uint32(G)+12))
	z = *(*int32)(unsafe.Add(a, uint32(wk+hC<<2)))
	m8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < m8 {
		m9 = hC
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = m8 + 1
	wl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m9 = wl
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = m9 + 1
	if cC == 0 {
		goto as
	}
	na = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < na {
		goto as
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = nb
	if nb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
as:
	if m7|(base.B2i32(l1 == wg)|base.B2i32(l1 == wf)) != 0 {
		ne = m7
		goto bN
	}
	nc = 0
	nd = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if nc <= nd {
		ne = nd
		goto bN
	}
	fC = nc
	fD = 356
	fE = fm
at:
	dg = fC
	dh = fD
	di = 0
	dj = fE
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dj
	fF = G
	fG = dg
	fH = dh
	fI = di
	fJ = z
	goto ar
bO:
	pD = 0
	fC = pD
	fD = pC
	fE = pD
	goto at
bP:
	pC = 356
	goto bO
eV:
	dg = 0
	dh = 351
	di = Z
	dj = ig
	goto s
au:
	xS = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[14])))
	xT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(xT)+72))
	if pt == 0 {
		goto eW
	}
	xU = m.T0[pt].(func(*base.Module, int32, int32) int32)(m, z, ps)
	a = m.M
	am = xU
eX:
	pu = 359
	if am == 0 {
		fC = cL
		fD = pu
		fE = ic
		goto at
	}
	xW = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[15])))
	xX = *(*int32)(unsafe.Add(a, uint32(am)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(xX)+72))
	if pw == 0 {
		goto eY
	}
	xY = m.T0[pw].(func(*base.Module, int32, int32) int32)(m, am, pv)
	a = m.M
	fA = xY
eZ:
	if fA != 0 {
		goto e0
	}
	dg = cL
	dh = pu
	di = am
	dj = 0
	goto s
bQ:
	xO = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[4])))
	xP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(xP)+72))
	if pr == 0 {
		goto e1
	}
	xQ = m.T0[pr].(func(*base.Module, int32, int32) int32)(m, z, pq)
	a = m.M
	ib = xQ
e2:
	if ib != 0 {
		cL = ib
		ic = ia
		goto au
	}
	fC = 0
	fD = 355
	fE = ia
	goto at
bR:
	pm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < pm {
		goto bS
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = pn
	if pn != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bS:
	if pl != 0 {
		ia = 0
		goto bQ
	}
	po = 0
	xL = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[5])))
	pp = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < pp {
		cL = h9
		ic = po
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = pp + 1
	xM = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[5])))
	cL = xN
	ic = po
	goto au
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fm
	nx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nx {
		goto bT
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ny
	if ny != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bT:
	Fn3529(m, cC)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < nz {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = nz + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	wx = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[16])))
	if bH == 0 {
		nD = j
		goto e4
	}
	nA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nA {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = nA + 1
e5:
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[17])))
	u = m.Env.PyObject_VectorcallMethod(m, wz, b+64, int32(-2147483647), bH)
	a = m.M
	Fn3529(m, j)
	a = m.M
	nB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nB {
		goto bU
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = nC
	if nC != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bU:
	if u != 0 {
		goto e6
	}
	nD = 0
e4:
	ag = 0
	a9 = ag
	ba = b
	bb = ag
	bc = nD
	bd = ag
	be = j
	bf = 363
	bg = d
	bh = c
	bi = e
	bj = f
	bk = g
	bl = k
	bm = i
	bn = n
	bo = o
	bp = l
	bq = ag
	br = ag
	bs = ag
	bt = ag
	bu = ag
	bv = ag
	goto b
bN:
	if ne != 0 {
		ia = fm
		goto bQ
	}
	nf = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[0])))
	hD = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[18])))
	wn = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, wm, hD, wn)
	a = m.M
	if cY == 0 {
		goto e7
	}
	ng = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ng {
		af = cY
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ng + 1
	af = cY
bV:
	wr = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ws = m.G32
	if wr == ws {
		goto e8
	}
	cZ = af
	nn = -2147483647
	cD = 0
	no = aV
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD
	np = 0
	Y = Fn3548(m, cZ, no, nn, np)
	a = m.M
	if cD == np {
		goto av
	}
	nq = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nq {
		goto av
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = nr
	if nr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
av:
	ns = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ns {
		goto bW
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nt
	if nt != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bW:
	nu = 356
	if Y == 0 {
		pC = nu
		goto bO
	}
	wt = m.G26
	if Y == wt {
		goto bX
	}
	wu = m.G14
	if Y == wu {
		goto bX
	}
	wv = m.G5
	if Y != wv {
		goto fa
	}
bX:
	ww = m.G26
	pl = base.B2i32(Y == ww)
	goto bR
e7:
	nh = m.Env.PyErr_Occurred(m)
	a = m.M
	if nh == 0 {
		goto fb
	}
	wo = m.G20
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	wq = m.Env.PyErr_GivenExceptionMatches(m, nh, wp)
	a = m.M
	if wq == 0 {
		goto bP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fb:
	ni = Fn3555(m, hD)
	a = m.M
	if ni == 0 {
		goto bP
	}
	af = ni
	goto bV
e8:
	hE = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(af)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < nj {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = nj + 1
fc:
	nk = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < nk {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = nk + 1
fd:
	nl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nl {
		goto bY
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = nm
	if nm != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bY:
	cZ = hE
	nn = 2
	cD = hF
	no = b + 64
	goto e9
fa:
	nv = 0
	nw = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if nv <= nw {
		pl = nw
		goto bR
	}
	dg = nv
	dh = nu
	di = Y
	dj = 0
	goto s
e6:
	nE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	wA = m.G13
	if nE == wA {
		goto fe
	}
	wB = m.G11
	if nE != wB {
		goto ff
	}
	nF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if nF != 2 {
		c0 = nF
		goto bZ
	}
	nG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < nH {
		nI = nG
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = nH + 1
	wC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	nI = wC
fg:
	hG = *(*int32)(unsafe.Add(a, uint32(nI)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(hG)))
	if nJ <= 1073741823 {
		nQ = nJ
		hJ = hG
		nR = fn
		goto b0
	}
	c1 = hG
	c2 = fn
b1:
	nS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nS {
		q = c1
		p = c2
		goto t
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nT
	if nT == 0 {
		nZ = u
		n0 = c1
		n1 = c2
		goto b2
	}
	q = c1
	p = c2
t:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cE
	wN = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[19])))
	ah = Fn3542(m, wO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	hL = 364
	if ah == cE {
		h6 = cE
		goto aw
	}
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[20])))
	hM = Fn3542(m, wQ)
	a = m.M
	if hM == 0 {
		h6 = cE
		goto aw
	}
	aZ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aZ == 0 {
		pe = hM
		goto b3
	}
	wR = m.G33
	n2 = *(*int32)(unsafe.Add(a, uint32(wR)))
	if 1073741823 < n2 {
		goto fh
	}
	wS = m.G33
	*(*int32)(unsafe.Add(a, uint32(wS))) = n2 + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = hM
	wT = m.G33
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = wT
	wU = m.G9
	hN = Fn3550(m, wU, aZ)
	a = m.M
	if hN == 0 {
		o7 = aZ
		goto b4
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < n3 {
		goto b5
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n4
	if n4 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
b5:
	a0 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a0 == 0 {
		pe = hN
		goto b3
	}
	wV = m.G33
	n5 = *(*int32)(unsafe.Add(a, uint32(wV)))
	if 1073741823 < n5 {
		goto fi
	}
	wW = m.G33
	*(*int32)(unsafe.Add(a, uint32(wW))) = n5 + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = hN
	wX = m.G33
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = wX
	wY = m.G9
	c4 = Fn3550(m, wY, a0)
	a = m.M
	if c4 == 0 {
		o7 = a0
		goto b4
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < n6 {
		goto b6
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = n7
	if n7 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
b6:
	wZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	w0 = m.G32
	if wZ == w0 {
		goto fj
	}
	fp = -2147483646
	bJ = ah
	c6 = 0
	fq = aV
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c4
	bK = Fn3548(m, bJ, fq, fp, 0)
	a = m.M
	Fn3529(m, c6)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < oc {
		goto b7
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = od
	if od != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
b7:
	oe = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oe {
		goto b8
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = of
	if of != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
b8:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hQ
	if bK == hQ {
		h6 = hQ
		goto aw
	}
	w1 = m.G5
	if bK != w1 {
		goto fk
	}
	og = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = og + 23998
	w2 = m.G4
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = m.Env.PyErr_Format(m, w3, og+106776, b)
	a = m.M
	w5 = m.G5
	sM = w5
	sN = j
	sO = 364
	sP = d
	sQ = c
	sR = e
	sS = f
	sT = g
	sU = k
	sV = i
	sW = n
	sX = o
	sY = l
	sZ = p
	s0 = q
	s1 = 0
	goto aQ
ay:
	fz = 0
	dJ = fz
	dK = fz
	dL = h7
	dM = c
	dN = e
	dO = f
	dP = k
	dQ = i
	dR = n
	dS = o
	dT = l
	dU = u
	dV = fz
	dW = h8
	dX = fz
	dY = d
	dZ = g
	goto f
b9:
	pg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pg {
		goto ca
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ph
	if ph != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ca:
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = pi
	xH = Fn3680(m)
	a = m.M
	if xH != 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pf
	pj = m.G1
	if bI != 0 {
		goto fm
	}
	pk = 29060
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pj + pk
	xI = m.G34
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	xK = m.Env.PyErr_Format(m, xJ, pj+55638, b+48)
	a = m.M
fl:
	fy = 0
	r7 = fy
	r8 = fy
	r9 = j
	sa = 363
	sb = d
	sc = c
	sd = e
	se = f
	sf = g
	sg = k
	sh = i
	si = n
	sj = o
	sk = l
	sl = pi
	sm = fy
	sn = fy
	so = bI
	goto cU
b2:
	m.Env.X_Py_Dealloc(m, nZ)
	a = m.M
	q = n0
	p = n1
	goto t
fo:
	nU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nU {
		goto cb
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nV
	if nV != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cb:
	wK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(wK)+112))
	bI = m.T0[hK].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if bI != 0 {
		goto fp
	}
	pf = 0
	goto b9
cc:
	h7 = 363
	h8 = 0
	goto ay
ff:
	H = m.Env.PyObject_GetIter(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	if H != 0 {
		goto fo
	}
	goto cc
b0:
	*(*int32)(unsafe.Add(a, uint32(hJ))) = nQ + 1
	c1 = hJ
	c2 = nR
	goto b1
fq:
	fo = *(*int32)(unsafe.Add(a, uint32(u)+16))
	nO = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < nO {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = nO + 1
fr:
	hI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	nP = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741824 <= nP {
		c1 = hI
		c2 = fo
		goto b1
	}
	nQ = nP
	hJ = hI
	nR = fo
	goto b0
bZ:
	if c0 < 3 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	wD = m.G1
	wE = m.G34
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	wG = m.Env.PyErr_Format(m, wF, wD+106600, b+16)
	a = m.M
	goto cc
fe:
	nK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if nK == 2 {
		goto fq
	}
	c0 = nK
	goto bZ
fs:
	hH = 0
	nL = 363
	if c0 < hH {
		h7 = nL
		h8 = hH
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c0
	nM = m.G1
	if c0 == 1 {
		goto ft
	}
	nN = 29060
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nM + nN
	wH = m.G34
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	wJ = m.Env.PyErr_Format(m, wI, nM+55638, b+32)
	a = m.M
	h7 = nL
	h8 = hH
	goto ay
ft:
	nN = 107136
	goto fu
fp:
	c3 = m.T0[hK].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if c3 == 0 {
		pf = 1
		goto b9
	}
	nW = 0
	wL = m.T0[hK].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	wM = Fn3683(m, wL)
	a = m.M
	if !(nW <= wM) {
		aY = 0
		eK = aY
		eL = aY
		eM = c3
		eN = nW
		eO = j
		eP = 363
		eQ = d
		eR = c
		eS = e
		eT = f
		eU = g
		eV = k
		eW = i
		eX = n
		eY = o
		eZ = l
		e0 = aY
		e1 = aY
		e2 = aY
		e3 = bI
		e4 = aY
		e5 = aY
		e6 = aY
		goto aK
	}
	nX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nX {
		q = c3
		p = bI
		goto t
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nY
	if nY != 0 {
		q = c3
		p = bI
		goto t
	}
	nZ = H
	n0 = c3
	n1 = bI
	goto b2
aw:
	ts = j
	tt = hL
	tu = d
	tv = c
	tw = e
	tx = f
	ty = g
	tz = k
	tA = i
	tB = n
	tC = o
	tD = l
	tE = p
	tF = q
	tG = h6
	goto aM
b3:
	df = 0
	b3 = df
	bw = b
	aQ = df
	aR = pe
	b4 = j
	cQ = hL
	b5 = d
	b6 = c
	b7 = e
	b8 = f
	b9 = g
	ca = k
	cb = i
	cc = n
	cd = o
	ce = l
	cf = p
	cg = q
	ch = cE
	aS = df
	aT = df
	aU = df
	goto c
cd:
	tJ = o9
	tK = j
	tL = pa
	tM = d
	tN = c
	tO = e
	tP = f
	tQ = g
	tR = k
	tS = i
	tT = n
	tU = o
	tV = l
	tW = p
	tX = q
	tY = pb
	tZ = pc
	t0 = 0
	t1 = pd
	goto aL
b4:
	o8 = 0
	o9 = o8
	pa = hL
	pb = cE
	pc = o8
	pd = o7
	goto cd
fj:
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	n8 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < n8 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = n8 + 1
fv:
	n9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < n9 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = n9 + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cF
	hO = 3
	hP = b + 64
	oa = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oa {
		fp = hO
		bJ = cF
		c6 = c5
		fq = hP
		goto ax
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ob
	if ob != 0 {
		fp = hO
		bJ = cF
		c6 = c5
		fq = hP
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	fp = hO
	bJ = cF
	c6 = c5
	fq = hP
	goto ax
fk:
	oh = 0
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[21])))
	ai = Fn3679(m, bK, oh, w7, b+84, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	if ai == 0 {
		cG = 0
		a9 = cG
		ba = b
		bb = cG
		bc = bK
		bd = oh
		be = j
		bf = 364
		bg = d
		bh = c
		bi = e
		bj = f
		bk = g
		bl = k
		bm = i
		bn = n
		bo = o
		bp = l
		bq = p
		br = q
		bs = cG
		bt = cG
		bu = cG
		bv = cG
		goto b
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < oi {
		goto ce
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = oj
	if oj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ce:
	fr = 0
	Fn3529(m, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fr
	ok = fr
	a1 = fr
fx:
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bL = ok
fy:
	xa = Fn3677(m, ai, w9, b+88, 0, b+92, w8)
	a = m.M
	switch xa + 1 {
	case 0:
		goto fz
	case 1:
		goto fA
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3529(m, bL)
	a = m.M
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
	xb = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[22])))
	ol = m.Env.PySequence_Contains(m, aj, xc)
	a = m.M
	if c7 <= ol {
		goto fB
	}
	dd = c7
	de = 365
u:
	o2 = 0
	o3 = o2
	o4 = dd
	o5 = de
	o6 = o2
fC:
	fx = 0
	at = a1
	au = aj
	av = o3
	aw = fx
	ax = o4
	ay = o5
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = n
	aF = o
	aG = l
	aH = ai
	aI = q
	aJ = p
	aK = fx
	aL = fx
	aM = fx
	aN = g
	aO = o6
	goto a
az:
	jN = a1
	jO = j
	jP = h4
	jQ = d
	jR = c
	jS = e
	jT = f
	jU = g
	jV = k
	jW = i
	jX = n
	jY = o
	jZ = l
	j0 = p
	j1 = q
	j2 = bL
	j3 = h5
	goto R
cf:
	s3 = a1
	s4 = o1
	s5 = j
	s6 = 373
	s7 = d
	s8 = c
	s9 = e
	ta = f
	tb = g
	tc = k
	td = i
	te = n
	tf = o
	tg = l
	th = p
	ti = q
	tj = bL
	tk = 0
	goto aP
cg:
	dJ = a1
	dK = bL
	dL = oZ
	dM = c
	dN = e
	dO = f
	dP = k
	dQ = i
	dR = n
	dS = o
	dT = l
	dU = o0
	dV = q
	dW = p
	dX = 0
	dY = d
	dZ = g
	goto f
fz:
	oZ = 364
	o0 = ai
	goto cg
fA:
	oE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < oE {
		goto ch
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oF
	if oF != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ch:
	xs = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[19])))
	al = Fn3542(m, xt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	oG = 373
	hW = 0
	if al == hW {
		h4 = oG
		h5 = hW
		goto az
	}
	xu = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[20])))
	hX = Fn3542(m, xv)
	a = m.M
	if hX == 0 {
		h4 = oG
		h5 = hW
		goto az
	}
	a3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a3 == 0 {
		o1 = hX
		goto cf
	}
	xw = m.G33
	oH = *(*int32)(unsafe.Add(a, uint32(xw)))
	if 1073741823 < oH {
		goto fD
	}
	xx = m.G33
	*(*int32)(unsafe.Add(a, uint32(xx))) = oH + 1
fD:
	*(*int32)(unsafe.Add(a, uint32(a3)+20)) = hX
	xy = m.G33
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = xy
	xz = m.G9
	hY = Fn3550(m, xz, a3)
	a = m.M
	if hY != 0 {
		goto fE
	}
	oM = 373
	oN = a3
fF:
	o9 = a1
	pa = oM
	pb = bL
	pc = 0
	pd = oN
	goto cd
fG:
	cJ = 0
	at = ft
	au = aj
	av = cJ
	aw = cJ
	ax = hV
	ay = 367
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = n
	aF = o
	aG = l
	aH = ai
	aI = q
	aJ = p
	aK = cJ
	aL = cJ
	aM = cJ
	aN = g
	aO = cJ
	goto a
fH:
	c8 = 366
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[19])))
	ak = Fn3542(m, xe)
	a = m.M
	if ak == 0 {
		dd = c7
		de = c8
		goto u
	}
	om = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	xf = m.G9
	xg = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[22])))
	if om == xf {
		goto fI
	}
	xh = m.G10
	if om != xh {
		goto fJ
	}
fI:
	xi = Fn3666(m, aj, on)
	a = m.M
	cH = xi
fK:
	if cH != 0 {
		goto fL
	}
	o3 = 0
	o4 = c7
	o5 = c8
	o6 = ak
	goto fC
fB:
	if ol != 1 {
		bL = aj
		goto fy
	}
	goto fH
fJ:
	xj = m.Env.PyObject_GetItem(m, aj, on)
	a = m.M
	cH = xj
	goto fK
fL:
	xk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	xl = m.G32
	if xk == xl {
		goto fM
	}
	os = -2147483646
	hT = 0
	ot = aV
	c9 = ak
fN:
	xm = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	a2 = Fn3548(m, c9, ot, os, 0)
	a = m.M
	Fn3529(m, hT)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ou {
		goto ci
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ov
	if ov != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
ci:
	ow = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ow {
		goto cj
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ox
	if ox != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
cj:
	hU = 0
	if a2 == hU {
		dd = hU
		de = c8
		goto u
	}
	oy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oy {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = oy + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	oz = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xn
	xo = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[24])))
	cI = m.Env.PyObject_VectorcallMethod(m, xo, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cI
	Fn3529(m, a2)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oA {
		goto ck
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oB
	if oB != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ck:
	if cI == 0 {
		dd = hU
		de = c8
		goto u
	}
	fs = 0
	ft = Fn3651(m, cI, fs, fs)
	a = m.M
	if ft == fs {
		dd = fs
		de = c8
		goto u
	}
	oC = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oC {
		goto cl
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = oD
	if oD != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cl:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hV
	Fn3529(m, a1)
	a = m.M
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[22])))
	xr = m.Env.PyObject_SetItem(m, aj, xq, ft)
	a = m.M
	if hV <= xr {
		ok = aj
		a1 = ft
		goto fx
	}
	goto fG
fM:
	hR = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	oo = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < oo {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = oo + 1
fP:
	op = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < op {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = op + 1
fQ:
	oq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < oq {
		goto cm
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = or
	if or != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cm:
	os = 3
	hT = hS
	ot = b + 64
	c9 = hR
	goto fN
fR:
	oO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oO {
		goto cn
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oP
	if oP != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cn:
	xE = *(*int32)(unsafe.Add(a, uint32(al)+4))
	xF = m.G32
	if xE == xF {
		goto fS
	}
	fu = -2147483646
	bM = al
	dc = 0
	fv = aV
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	h1 = Fn3548(m, bM, fv, fu, 0)
	a = m.M
	Fn3529(m, dc)
	a = m.M
	oU = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < oU {
		goto co
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = oV
	if oV != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
co:
	oW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oW {
		goto cp
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oX
	if oX != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cp:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h2
	if h1 == h2 {
		h4 = oL
		h5 = h2
		goto az
	}
	h3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h3
	if h3 != 0 {
		goto fT
	}
	oZ = 373
	o0 = h1
	goto cg
fE:
	oI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < oI {
		goto cq
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = oJ
	if oJ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cq:
	a4 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a4 == 0 {
		o1 = hY
		goto cf
	}
	xA = m.G33
	oK = *(*int32)(unsafe.Add(a, uint32(xA)))
	if 1073741823 < oK {
		goto fU
	}
	xB = m.G33
	*(*int32)(unsafe.Add(a, uint32(xB))) = oK + 1
fU:
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = hY
	xC = m.G33
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = xC
	oL = 373
	xD = m.G9
	da = Fn3550(m, xD, a4)
	a = m.M
	if da != 0 {
		goto fR
	}
	oM = oL
	oN = a4
	goto fF
fS:
	cK = *(*int32)(unsafe.Add(a, uint32(al)+8))
	db = *(*int32)(unsafe.Add(a, uint32(al)+12))
	oQ = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < oQ {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = oQ + 1
fV:
	oR = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < oR {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = oR + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	hZ = 3
	h0 = b + 64
	oS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oS {
		fu = hZ
		bM = cK
		dc = db
		fv = h0
		goto aA
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oT
	if oT != 0 {
		fu = hZ
		bM = cK
		dc = db
		fv = h0
		goto aA
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	fu = hZ
	bM = cK
	dc = db
	fv = h0
	goto aA
fT:
	oY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < oY {
		fw = h3
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = oY + 1
	xG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fw = xG
fX:
	*(*int32)(unsafe.Add(a, uint32(fw)+20)) = h1
	*(*int32)(unsafe.Add(a, uint32(fw)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gy = a1
	gz = b
	gA = fw
	gB = j
	gC = d
	gD = c
	gE = e
	gF = f
	gG = g
	gH = k
	gI = i
	gJ = n
	gK = o
	gL = l
	gM = p
	gN = q
	gO = bL
	goto cY
fm:
	pk = 107136
	goto fn
e1:
	xR = m.Env.PyObject_GetAttr(m, z, pq)
	a = m.M
	ib = xR
	goto e2
eW:
	xV = m.Env.PyObject_GetAttr(m, z, ps)
	a = m.M
	am = xV
	goto eX
eY:
	xZ = m.Env.PyObject_GetAttr(m, am, pv)
	a = m.M
	fA = xZ
	goto eZ
e0:
	px = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < px {
		goto cr
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = py
	if py != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cr:
	Z = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Z == 0 {
		dg = cL
		dh = 353
		di = 0
		dj = fA
		goto s
	}
	pz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pz {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = pz + 1
fY:
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = fA
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = cL
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = z
	x0 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	id = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if x0 <= id {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = id + 1
	x1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(x1+id<<2))) = Z
	fB = 0
aB:
	ig = 0
	if fB == ig {
		cC = z
		fm = ig
		goto eS
	}
	goto eV
fZ:
	ie = m.Env.PyList_Append(m, l, Z)
	a = m.M
	pA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < pA {
		fB = ie
		goto aB
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = pB
	if pB != 0 {
		fB = ie
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	fB = ie
	goto aB
ey:
	x5 = m.Env.PyObject_GetAttr(m, a6, pG)
	a = m.M
	ao = x5
	goto ez
f0:
	pN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < pN {
		ad = a6
		goto an
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = pO
	if pO != 0 {
		ad = a6
		goto an
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	ad = a6
	goto an
eA:
	x6 = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[13])))
	x7 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(x7)+72))
	if pK == 0 {
		goto f1
	}
	x8 = m.T0[pK].(func(*base.Module, int32, int32) int32)(m, ao, pJ)
	a = m.M
	bN = x8
f2:
	if bN != 0 {
		goto f3
	}
	ih = ao
	ii = 0
	goto bC
f1:
	x9 = m.Env.PyObject_GetAttr(m, ao, pJ)
	a = m.M
	bN = x9
	goto f2
f3:
	pL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pL {
		goto cs
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pM
	if pM != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cs:
	ya = m.Env.PySet_Add(m, n, bN)
	a = m.M
	if ya == 0 {
		goto f0
	}
	ih = pI
	ii = bN
	goto bC
ee:
	pT = m.Env.PyErr_Occurred(m)
	a = m.M
	if pT == 0 {
		goto f4
	}
	yd = m.G20
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	yf = m.Env.PyErr_GivenExceptionMatches(m, pT, ye)
	a = m.M
	if yf == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f4:
	pU = Fn3555(m, ij)
	a = m.M
	if pU == 0 {
		goto by
	}
	I = pU
	goto bt
ef:
	pX = m.Env.PyErr_Occurred(m)
	a = m.M
	if pX == 0 {
		goto ct
	}
	yi = m.G20
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	yk = m.Env.PyErr_GivenExceptionMatches(m, pX, yj)
	a = m.M
	if yk != 0 {
		goto f5
	}
	pY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = pY
	pZ = pY
f6:
	qH = pZ
	qI = I
	qJ = 340
	goto bx
ct:
	il = Fn3555(m, ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = il
	if il != 0 {
		a8 = il
		goto eh
	}
	pZ = 0
	goto f6
f5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ct
ei:
	fP = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	im = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	p0 = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < p0 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = p0 + 1
f7:
	p1 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < p1 {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = p1 + 1
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fP
	p2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < p2 {
		goto cu
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = p3
	if p3 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cu:
	p4 = 1
	p5 = b + 64
	dq = fP
	bO = im
	goto ej
em:
	yo = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[25])))
	yp = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(yp)+72))
	if qh == 0 {
		goto f9
	}
	yq = m.T0[qh].(func(*base.Module, int32, int32) int32)(m, a7, qg)
	a = m.M
	fQ = yq
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fQ
	if fQ != 0 {
		goto gb
	}
	qi = 0
	fT = bQ
	fU = I
	fV = 341
	fW = qi
	fX = qi
	goto am
f9:
	yr = m.Env.PyObject_GetAttr(m, a7, qg)
	a = m.M
	fQ = yr
	goto ga
gb:
	ys = *(*int32)(unsafe.Add(a, uint32(I)+4))
	yt = m.G32
	if ys == yt {
		goto gc
	}
	cM = I
	qn = kG
	qo = -2147483648
	bR = 0
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	qp = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = yu
	bS = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[26])))
	if bS == 0 {
		qB = bQ
		qC = cM
		qD = bR
		goto ge
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qq {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = qq + 1
gf:
	bT = m.Env.PyObject_Vectorcall(m, cM, qn, qo, bS)
	a = m.M
	if bR == 0 {
		goto aC
	}
	qr = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qr {
		goto aC
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qs
	if qs != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aC:
	qt = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qt {
		goto cv
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qu
	if qu != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cv:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+92))
	qv = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < qv {
		goto cw
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = qw
	if qw != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	qx = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qx {
		goto cx
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = qy
	if qy != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cx:
	qz = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < qz {
		goto cy
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = qA
	if qA != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cy:
	if bT != 0 {
		goto gg
	}
	iq = 0
	qB = iq
	qC = iq
	qD = iq
ge:
	fT = qB
	fU = qC
	fV = 339
	fW = qD
	fX = 0
	goto am
gc:
	in = *(*int32)(unsafe.Add(a, uint32(I)+8))
	io = *(*int32)(unsafe.Add(a, uint32(I)+12))
	qj = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < qj {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = qj + 1
gh:
	qk = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < qk {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = qk + 1
gi:
	ql = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ql {
		goto cz
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = qm
	if qm != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cz:
	cM = in
	qn = b + 64
	qo = 1
	bR = io
	goto gd
gg:
	yv = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if yv <= ir {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ir + 1
	yw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(yw+ir<<2))) = bT
	fR = 0
aD:
	if fR == 0 {
		bE = a7
		goto ea
	}
	goto eo
gj:
	is = m.Env.PyList_Append(m, k, bT)
	a = m.M
	qE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qE {
		fR = is
		goto aD
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = qF
	if qF != 0 {
		fR = is
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	fR = is
	goto aD
dX:
	qR = m.Env.PyErr_Occurred(m)
	a = m.M
	if qR == 0 {
		goto gk
	}
	yz = m.G20
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = m.Env.PyErr_GivenExceptionMatches(m, qR, yA)
	a = m.M
	if yB == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gk:
	qS = Fn3555(m, it)
	a = m.M
	if qS == 0 {
		goto bo
	}
	J = qS
	goto bi
dY:
	qV = m.Env.PyErr_Occurred(m)
	a = m.M
	if qV == 0 {
		goto gl
	}
	yE = m.G20
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = m.Env.PyErr_GivenExceptionMatches(m, qV, yF)
	a = m.M
	if yG == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gl:
	qW = Fn3555(m, iu)
	a = m.M
	if qW == 0 {
		goto bp
	}
	ar = qW
	goto bj
dZ:
	iv = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	qX = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < qX {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = qX + 1
gm:
	qY = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < qY {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = qY + 1
gn:
	qZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qZ {
		goto cA
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = q0
	if q0 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cA:
	cN = iv
	q1 = 1
	q2 = b + 64
	bV = iw
	goto d0
d3:
	yK = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[25])))
	yL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(yL)+72))
	if rf == 0 {
		goto gp
	}
	yM = m.T0[rf].(func(*base.Module, int32, int32) int32)(m, aq, re)
	a = m.M
	bY = yM
gq:
	rg = 0
	if bY != 0 {
		goto gr
	}
	rG = rg
	rH = 333
	rI = J
	rJ = bX
	goto bn
gp:
	yN = m.Env.PyObject_GetAttr(m, aq, re)
	a = m.M
	bY = yN
	goto gq
gr:
	yO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	yP = m.G32
	if yO == yP {
		goto gs
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	rl = yQ
	rm = kG
	cO = J
	rn = -2147483648
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rl
	ro = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = yR
	bZ = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[26])))
	if bZ == 0 {
		rA = bY
		rB = cO
		rC = bX
		goto gu
	}
	rp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rp {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = rp + 1
gv:
	b0 = m.Env.PyObject_Vectorcall(m, cO, rm, rn, bZ)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fZ == 0 {
		goto aE
	}
	rq = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < rq {
		goto aE
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = rr
	if rr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	rs = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < rs {
		goto cB
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = rt
	if rt != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cB:
	ru = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ru {
		goto cC
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = rv
	if rv != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cC:
	rw = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rw {
		goto cD
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = rx
	if rx != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cD:
	ry = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ry {
		goto cE
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = rz
	if rz != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cE:
	if b0 != 0 {
		goto gw
	}
	iy = 0
	rA = iy
	rB = iy
	rC = iy
gu:
	f1 = rA
	f2 = rg
	f3 = 331
	cP = aq
	f4 = rB
	f5 = rC
	f6 = 0
	goto ai
gs:
	fY = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fY
	ix = *(*int32)(unsafe.Add(a, uint32(J)+8))
	rh = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < rh {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = rh + 1
gx:
	ri = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < ri {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = ri + 1
gy:
	rj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < rj {
		goto cF
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = rk
	if rk != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cF:
	rl = fY
	rm = b + 64
	cO = ix
	rn = 1
	goto gt
gw:
	yS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	iz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if yS <= iz {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = iz + 1
	yT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(yT+iz<<2))) = b0
	f0 = 0
aF:
	if f0 == 0 {
		aW = aq
		goto dT
	}
	goto d4
gz:
	iA = m.Env.PyList_Append(m, g, b0)
	a = m.M
	rD = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < rD {
		f0 = iA
		goto aF
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = rE
	if rE != 0 {
		f0 = iA
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	f0 = iA
	goto aF
dj:
	yX = m.Env.PyObject_GetAttr(m, K, rP)
	a = m.M
	L = yX
	goto dk
cG:
	goto dt
gA:
	y9 = m.Env.PyUnicode_Equal(m, L, dB)
	a = m.M
	dC = base.B2i32(y9 != 0)
	goto n
m:
	as = m.Env.PyObject_RichCompare(m, L, dB, int32(2))
	a = m.M
	if as == 0 {
		goto cG
	}
	y4 = m.G26
	if as == y4 {
		goto cH
	}
	y5 = m.G14
	if as == y5 {
		goto cH
	}
	y6 = m.G5
	if as != y6 {
		goto gB
	}
cH:
	y7 = m.G26
	iG = base.B2i32(as == y7)
gC:
	rR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < rR {
		goto cI
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = rS
	if rS != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cI:
	if iG < 0 {
		goto cG
	}
	dC = iG
	goto n
dl:
	iF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	y1 = m.G25
	if iF == y1 {
		goto m
	}
	y2 = m.G27
	if iF != y2 {
		goto gD
	}
	if L != dB {
		goto m
	}
	dC = 1
	goto n
gD:
	y3 = m.G33
	if iF != y3 {
		goto m
	}
	if L != dB {
		goto gA
	}
	dC = 1
	goto n
gB:
	y8 = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	iG = y8
	goto gC
dm:
	zc = m.Env.PyList_Append(m, c, K)
	a = m.M
	if zc == 0 {
		D = K
		goto Z
	}
	iI = iE
	goto ab
db:
	zg = m.Env.PyObject_GetAttr(m, w, rY)
	a = m.M
	C = zg
	goto dc
gE:
	zs = m.Env.PyUnicode_Equal(m, C, dG)
	a = m.M
	dH = base.B2i32(zs != 0)
	goto k
j:
	aP = m.Env.PyObject_RichCompare(m, C, dG, int32(2))
	a = m.M
	if aP != 0 {
		goto gF
	}
	b1 = w
	dI = C
	goto e
dd:
	iK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	zk = m.G25
	if iK == zk {
		goto j
	}
	zl = m.G27
	if iK != zl {
		goto gG
	}
	if C != dG {
		goto j
	}
	dH = 1
	goto k
gG:
	zm = m.G33
	if iK != zm {
		goto j
	}
	if C != dG {
		goto gE
	}
	dH = 1
	goto k
gF:
	zn = m.G26
	if aP == zn {
		goto cJ
	}
	zo = m.G14
	if aP == zo {
		goto cJ
	}
	zp = m.G5
	if aP != zp {
		goto gH
	}
cJ:
	zq = m.G26
	iL = base.B2i32(aP == zq)
gI:
	r0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < r0 {
		goto cK
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = r1
	if r1 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cK:
	if 0 <= iL {
		dH = iL
		goto k
	}
	b1 = w
	dI = C
	goto e
gH:
	zr = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	iL = zr
	goto gI
de:
	zv = m.Env.PyList_Append(m, d, w)
	a = m.M
	if zv == 0 {
		B = w
		goto W
	}
	goto aX
	goto aX
}
func Fn5290(m *base.Module, l0 int32) int32 {
	a := m.M
	var oh, b, oi, et, oj, ok, ol, eu, ev, cO, dg, ew, ex, ey, ez, eA int32
	var eB, dh, om, on, oo, op, di, eC, dj, eD, oq, eE, dk, or, eF, os int32
	var eG, eH, eI, eJ, eK, eL, eM, dl, aG, b2, eN, eO, dm, ot, ou, bF int32
	var cP, bu, ov, ow, eP, eQ, ox, eR, eS, dn, b3, oy, oz, do, cQ, dp int32
	var dq, cR, cS, dr, cT, ds, dt, oA, oB, eT, eU, cU, oC, cV, eV, eW int32
	var oD, eX, eY, oE, be, eZ, oF, e0, oG, e1, oH, e2, oI, e3, oJ, e4 int32
	var oK, e5, oL, e6, e7, e8, du, oM, oN, oO, e9, oP, fa, b4, fb, fc int32
	var fd, fe, oQ, oR, ff, oS, oT, oU, oV, dv, oW, oX, oY, oZ, dw, o0 int32
	var o1, fg, o2, o3, o4, o5, o6, o7, dx, o8, o9, pa, aW, fh, fi, cW int32
	var fj, bG, fk, pb, pc, pd, fl, fm, bH, fn, pe, pf, pg, fo, fp, fq int32
	var fr, dy, ph, pi, aH, dz, fs, ft, bI, fu, bJ, fv, pj, pk, pl, fw int32
	var fx, bK, fy, pm, pn, po, fz, fA, bL, fB, pp, pq, pr, fC, fD, fE int32
	var fF, fG, ps, dA, pt, bv, fH, pu, fI, bM, fJ, pv, pw, px, fK, fL int32
	var fM, fN, dB, py, pz, pA, aX, fO, fP, cX, fQ, bN, fR, pB, pC, pD int32
	var fS, fT, bO, fU, pE, pF, pG, fV, fW, fX, fY, fZ, pH, f0, pI, bw int32
	var f1, pJ, pK, bP, f2, f3, pL, pM, pN, f4, f5, f6, f7, f8, pO, dC int32
	var pP, bx, f9, pQ, pR, bQ, ga, gb, pS, pT, pU, gc, gd, ge, gf, pV int32
	var pW, bR, dD, gg, aa, gh, gi, gj, T, cY, gk, gl, W, gm, aO, pX int32
	var pY, pZ, p0, ao, gn, gp, gq, p1, ab, gr, gs, p2, p3, gt, gu, ay int32
	var gv, gw, p4, p5, p6, gx, gy, p7, p8, p9, gz, gA, qa, qb, qc, gB int32
	var gC, qd, qe, qf, qg, qh, qi, gD, qj, qk, gE, gF, gG, gH, ql, qm int32
	var dE, by, qn, gI, gJ, qo, qp, qq, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, qr, qs, bS, ad, gU, gV, gW, gX, cZ, H, c0, gY, gZ, g0 int32
	var ac, dF, g1, dG, g2, qt, qu, U, g3, g4, qv, qw, g5, g6, g7, aD int32
	var bz, az, g8, g9, qx, qy, qz, ha, hb, qA, qB, qC, hc, hd, qD, qE int32
	var qF, dH, he, qG, qH, qI, b5, qJ, qK, qL, qM, aP, qN, qO, qP, dI int32
	var hf, b6, qQ, qR, qS, hg, qT, qU, hh, hi, hj, hk, hl, qV, qW, bf int32
	var qX, hm, hn, ho, hp, qY, qZ, q0, hq, hr, hs, ht, hu, hv, hw, hx int32
	var q1, q2, bT, ae, dJ, hy, hz, hA, c1, V, dK, hB, hC, dL, af, dM int32
	var hD, q3, q4, X, hE, q5, q6, hF, hG, hH, aI, aJ, hI, c2, hJ, q7 int32
	var q8, q9, hK, hL, ra, rb, rc, dN, hM, rd, re, rf, b7, rg, rh, ri int32
	var rj, aQ, rk, rl, rm, dO, hN, b8, rn, ro, rp, hO, rq, rr, hP, hQ int32
	var hR, hS, hT, rs, rt, bg, ru, hU, hV, hW, hX, rv, rw, rx, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, c3, ry, rz, b9, h7, rA, rB, bU, h8 int32
	var h9, ia, ib, rC, rD, rE, ic, id, ie, rF, rG, ca, ig, rH, rI, bV int32
	var ih, ii, ij, ik, rJ, rK, rL, il, im, rM, rN, dP, ap, in, aK, io int32
	var ip, iq, aY, ir, dQ, is, rO, rP, a4, it, rQ, rR, iu, iv, iw, dR int32
	var rS, rT, bA, rU, ix, iy, rV, rW, rX, iz, iA, iB, iC, iD, iE, iF int32
	var iG, rY, rZ, bW, ag, iH, iI, iJ, aL, iK, iL, iM, cb, iN, aZ, iO int32
	var iP, iQ, iR, dS, dT, iS, r0, r1, a5, iT, r2, r3, iU, iV, dU, r4 int32
	var r5, bB, r6, iW, iX, r7, r8, r9, iY, iZ, i0, i1, i2, i3, i4, i5 int32
	var sa, sb, dV, ah, i6, c4, B, c5, i7, i8, i9, C, c6, ja, jb, sc int32
	var e, jc, sd, se, jd, je, aR, dW, dX, sf, sg, sh, si, aS, jf, sj int32
	var sk, sl, jg, sm, sn, so, jh, sp, sq, sr, cc, ss, st, su, sv, a0 int32
	var sw, ji, jj, jk, jl, jm, jn, sx, sy, sz, jo, sA, sB, jp, jq, jr int32
	var js, a6, dY, jt, ju, sC, sD, sE, cd, sF, sG, sH, sI, a7, sJ, ce int32
	var sK, sL, sM, jv, sN, sO, jw, jx, jy, jz, a8, jA, jB, sP, sQ, sR int32
	var cf, sS, sT, sU, sV, a9, sW, cg, sX, sY, sZ, jC, s0, s1, jD, jE int32
	var jF, jG, ba, dZ, jH, jI, s2, s3, s4, ch, s5, s6, s7, s8, bb, s9 int32
	var ci, ta, tb, tc, jJ, td, te, jK, jL, jM, jN, jO, tf, tg, bC, th int32
	var jP, jQ, ti, tj, tk, jR, jS, jT, jU, jV, jW, jX, jY, tl, tm, bX int32
	var jZ, ai, j0, j1, j2, j3, D, j4, j5, j6, j7, I, j8, j9, ka, tn int32
	var E, kb, to, tp, kc, kd, d0, aj, ak, ke, bh, tq, tr, ts, tt, d1 int32
	var tu, tv, tw, tx, aq, kf, kg, ty, tz, tA, kh, ki, tB, tC, tD, kj int32
	var kk, tE, tF, tG, kl, tH, tI, tJ, cj, tK, tL, tM, tN, aT, tO, tP int32
	var km, kn, ko, kp, kq, kr, tQ, tR, tS, ks, tT, tU, kt, ku, kv, tV int32
	var tW, bi, tX, kw, kx, ky, kz, tY, tZ, t0, kA, kB, kC, kD, kE, kF int32
	var kG, kH, t1, t2, bY, kI, d2, ar, kJ, kK, kL, F, kM, d3, kN, kO int32
	var kP, kQ, Y, d4, kR, kS, t3, J, kT, t4, t5, kU, kV, aA, kW, d5 int32
	var aE, t6, t7, t8, t9, aF, c7, kX, ua, ub, uc, kY, ud, ue, uf, kZ int32
	var ug, uh, ui, ck, uj, uk, ul, um, aU, un, uo, k0, k1, k2, k3, k4 int32
	var k5, up, uq, ur, k6, us, ut, k7, k8, k9, la, lb, uu, uv, bj, uw int32
	var lc, ld, le, lf, ux, uy, uz, lg, lh, li, lj, lk, ll, lm, ln, uA int32
	var uB, bZ, lo, lp, al, lq, lr, ls, G, lt, lu, lv, lw, Z, d6, lx int32
	var ly, uC, K, lz, uD, uE, lA, lB, d7, d8, aB, lC, aC, lD, uF, uG int32
	var uH, uI, d9, uJ, uK, uL, uM, as, lE, lF, uN, uO, uP, lG, lH, uQ int32
	var uR, uS, lI, lJ, uT, uU, uV, ea, lK, uW, uX, uY, cl, uZ, u0, u1 int32
	var u2, aV, u3, u4, lL, lM, lN, lO, lP, lQ, u5, u6, u7, lR, u8, u9 int32
	var lS, lT, lU, lV, lW, va, vb, bk, vc, lX, lY, lZ, l1, vd, ve, vf int32
	var l2, l3, l4, l5, l6, l7, l8, l9, vg, vh, b0, am, ma, mb, mc, aN int32
	var md, me, mf, c8, bc, eb, mg, ec, mh, vi, vj, bl, mi, mj, vk, vl int32
	var mk, ml, mm, vm, vn, bD, vo, mn, mo, vp, vq, vr, mp, mq, mr, ms int32
	var mt, mu, mv, mw, vs, vt, mx, an, my, c9, aM, mz, mA, mB, mC, a1 int32
	var ed, ee, mD, vu, vv, bd, mE, vw, vx, mF, mG, mH, vy, vz, bE, vA int32
	var mI, mJ, vB, vC, vD, mK, mL, mM, mN, mO, mP, mQ, mR, b1, mS, mT int32
	var vE, vF, vG, mU, mV, mW, mX, ef, eg, eh, ei, ej, mY, mZ, m0, m1 int32
	var m2, da, db, dc, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne int32
	var nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu int32
	var nv, nw, nx, ny, nz, nA, nB, ek, nC, nD, nE, nF, bm, bn, bo, bp int32
	var nG, nH, nI, nJ, nK, el, a2, a3, nL, nM, nN, nO, cm, cn, co, cp int32
	var cq, nP, l, n, o, p, q, r, s, u, v, w, x, y, t, z int32
	var A, nQ, nR, L, N, O, P, Q, R, S, nS, nT, cr, cs, ct, cu int32
	var cv, cw, f, g, h, i, j, k, nU, nV, cx, cy, cz, cA, cB, at int32
	var au, av, aw, ax, nW, nX, cC, cD, cE, cF, bq, br, bs, bt, nY, nZ int32
	var cG, cH, cI, cJ, cK, cL, n0, n1, cM, cN, n2, dd, de, em, n3, n4 int32
	var n5, en, eo, n6, n7, vH, vI, vJ, ep, eq, n8, n9, oa, ob, c, d int32
	var vK, oc, vL, vM, er, od, df, vN, oe, of, vO, vP, vQ, vR, vS, vT int32
	var og, es int32
	var vU int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oq, qn, qN, qO, qX, rk, rl, ru, rU, r6, sw, sJ, sW, s9, th, tO
	_, _, _, _, _, _, _, _, _, _ = tP, tX, un, uo, uw, u3, u4, vc, vo, vA
	oh = m.G0
	b = oh - 256
	m.G0 = b
	oi = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[27])))
	if et == 0 {
		goto b3
	}
	if et != l0 {
		goto b4
	}
	es = 0
D:
	m.G0 = b + 256
	return es
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eu {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eu + 1
b5:
	ev = m.G1
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[27]))) = l0
	cO = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[28]))) = cO
	dg = 0
	if cO != 0 {
		goto b6
	}
	c = dg
	d = 1
a:
	vK = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[27])))
	if oc == 0 {
		goto b7
	}
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[28])))
	if c^1|base.B2i32(vM == 0) != 0 {
		df = oc
		goto b8
	}
	er = m.G1
	Fn5307(m, er+20652, d, er+1509)
	a = m.M
	od = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[27])))
	if od == 0 {
		goto i
	}
	df = od
b8:
	vN = m.G1
	*(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[27]))) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < oe {
		goto i
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = of
	if of != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
i:
	vS = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[27])))
	if vT != 0 {
		goto b9
	}
	og = -1
ca:
	es = og
	goto D
b4:
	oj = m.G1
	ok = m.G6
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	m.Env.PyErr_SetString(m, ol, oj+101505)
	a = m.M
	es = -1
	goto D
b6:
	ew = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ew {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ew + 1
cb:
	ex = m.G1
	ey = m.Env.PyImport_AddModuleRef(m, ex+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[29]))) = ey
	if ey == 0 {
		c = dg
		d = 1
		goto a
	}
	ez = m.G1
	eA = m.Env.PyImport_AddModuleRef(m, ez+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[30]))) = eA
	if eA == 0 {
		c = dg
		d = 1
		goto a
	}
	eB = 0
	dh = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[27])))
	on = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[29])))
	oo = m.Env.PyObject_SetAttrString(m, om, dh+88284, on)
	a = m.M
	if !(eB <= oo) {
		c = eB
		d = 1
		goto a
	}
	op = m.G7
	di = *(*int32)(unsafe.Add(a, uint32(op)))
	if di&-65536 == 51314688 {
		goto cc
	}
	eC = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(di) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(di)>>(uint(eC)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dj + 20657
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dj + 57881
	eD = b + 48
	oq = m.Env.PyOS_snprintf(m, eD, int32(200), dj+79303, b+eC)
	a = m.M
	eE = 1
	dk = 0
	or = m.Env.PyErr_WarnEx(m, dk, eD, eE)
	a = m.M
	if or < dk {
		c = dk
		d = eE
		goto a
	}
cc:
	eF = 0
	os = m.G1
	eG = m.Env.PyTuple_New(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[31]))) = eG
	if eG == 0 {
		c = eF
		d = 1
		goto a
	}
	eH = 0
	eI = m.G1
	eJ = m.Env.PyBytes_FromStringAndSize(m, eI+107136, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[32]))) = eJ
	if eJ == 0 {
		c = eH
		d = 1
		goto a
	}
	eK = 0
	eL = m.G1
	eM = m.Env.PyUnicode_FromStringAndSize(m, eL+107136, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[33]))) = eM
	if eM == 0 {
		c = eK
		d = 1
		goto a
	}
	dl = 0
	aG = m.Env.PyBytes_FromStringAndSize(m, dl, int32(5483))
	a = m.M
	if aG == dl {
		c = dl
		d = 1
		goto a
	}
	b2 = aG + 16
	eN = 0
	eO = eN
	dm = eN
cd:
	ot = m.G1
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(ot+342624+dm))))
	bF = eO
	cP = ou | 65280
	bu = dm + 1
ce:
	if cP&1 == 0 {
		goto cf
	}
	ov = m.G1
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(ov+342624+bu))))
	*(*uint8)(unsafe.Add(a, uint32(b2+bF))) = uint8(ow)
	eP = 1
	cR = bF + eP
	cS = bu + eP
cg:
	if 5483 <= uint32(cR) {
		goto ch
	}
	if cP&512 == 0 {
		eO = cR
		dm = cS
		goto cd
	}
	bF = cR
	cP = int32(uint32(cP) >> 1)
	bu = cS
	goto ce
ch:
	if cS != 2755 {
		goto ci
	}
	dr = 0
	cT = dr
	ds = dr
	dt = dr
cj:
	oA = m.G1
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(oA+342128+cT))))
	eT = oB & 2047
	eU = 0
	cU = m.Env.PyUnicode_DecodeUTF8(m, b2+ds, eT, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cU
	if cU == eU {
		cV = cU
		goto E
	}
	if uint32(dt) < 27 {
		cV = cU
		goto E
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cV = oC
E:
	if cV != 0 {
		goto ck
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eV {
		goto u
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eW
	if eW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	c = 0
	d = 1
	goto a
cf:
	eQ = bu + 2
	ox = m.G1
	eR = ox + 342624 + bu
	eS = int32(*(*int8)(unsafe.Add(a, uint32(eR))))
	dn = eS & 255
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(eR+1))))
	if eS <= -1 {
		goto cl
	}
	do = eQ
	cQ = b3
	dp = dn
F:
	dq = cQ + 3
	if dq == 0 {
		goto cm
	}
	base.MemoryCopy(m, b2+bF, b2+(bF-(dp+cQ))+-3, dq)
cm:
	cR = dq + bF
	cS = do
	goto cg
cl:
	if !(base.I32_extend8_s(b3) < 0) {
		do = eQ
		cQ = b3 & 31
		dp = b3<<2&384 + dn
		goto F
	}
	oy = m.G1
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(oy+342624+bu+2))))
	do = bu + 3
	cQ = oz
	dp = b3<<7&16256 + dn
	goto F
G:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	c = oa
	d = ob
	goto a
ci:
	vH = m.G1
	vI = m.G6
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	m.Env.PyErr_SetString(m, vJ, vH+77807)
	a = m.M
	ep = 1
	eq = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < n8 {
		c = eq
		d = ep
		goto a
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = n9
	if n9 != 0 {
		c = eq
		d = ep
		goto a
	}
	oa = eq
	ob = ep
	goto G
cn:
	oE = m.G1
	be = b2 + eX
	eZ = m.Env.PyBytes_FromStringAndSize(m, be, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[34]))) = eZ
	if eZ == 0 {
		goto j
	}
	oF = m.G1
	e0 = m.Env.PyBytes_FromStringAndSize(m, be+34, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[35]))) = e0
	if e0 == 0 {
		goto j
	}
	oG = m.G1
	e1 = m.Env.PyBytes_FromStringAndSize(m, be+74, int32(93))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[36]))) = e1
	if e1 == 0 {
		goto j
	}
	oH = m.G1
	e2 = m.Env.PyBytes_FromStringAndSize(m, be+167, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[37]))) = e2
	if e2 == 0 {
		goto j
	}
	oI = m.G1
	e3 = m.Env.PyBytes_FromStringAndSize(m, be+195, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[38]))) = e3
	if e3 == 0 {
		goto j
	}
	oJ = m.G1
	e4 = m.Env.PyBytes_FromStringAndSize(m, be+240, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[39]))) = e4
	if e4 == 0 {
		goto j
	}
	oK = m.G1
	e5 = m.Env.PyBytes_FromStringAndSize(m, be+252, int32(79))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[40]))) = e5
	if e5 == 0 {
		goto j
	}
	oL = m.G1
	e6 = m.Env.PyBytes_FromStringAndSize(m, be+331, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[41]))) = e6
	if e6 == 0 {
		goto j
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e7 {
		goto H
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e8
	if e8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
H:
	du = 140
co:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM+951252+du)))
	oO = m.Env.PyObject_Hash(m, oN)
	a = m.M
	if oO == -1 {
		goto u
	}
	e9 = du + 4
	if e9 != 660 {
		du = e9
		goto co
	}
	oP = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = oP
	fa = 1
	b4 = m.Env.PyTuple_Pack(m, fa, b)
	a = m.M
	if b4 == 0 {
		goto cp
	}
	fb = m.G1
	fc = Fn5291(m, 0, fb+786352, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[42]))) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fd {
		ff = fc
		goto cq
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = fe
	if fe != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cr:
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[42])))
	ff = oR
cq:
	if ff != 0 {
		goto I
	}
cp:
	oS = m.Env.PyErr_Occurred(m)
	a = m.M
	if oS == 0 {
		goto I
	}
	c = fa
	d = 1
	goto a
ck:
	oD = m.G1
	*(*int32)(unsafe.Add(a, uint32(oD+951252+cT+140))) = cV
	eX = ds + eT
	eY = dt + 1
	if eY != 122 {
		cT = cT + 4
		ds = eX
		dt = eY
		goto cj
	}
	goto cn
j:
	en = 1
	eo = 0
	n6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < n6 {
		c = eo
		d = en
		goto a
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = n7
	if n7 == 0 {
		oa = eo
		ob = en
		goto G
	}
	c = eo
	d = en
	goto a
I:
	oT = m.Env.PyErr_Occurred(m)
	a = m.M
	if oT != 0 {
		goto g
	}
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[43])))
	if oV == 0 {
		goto cs
	}
	dv = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[27])))
	oX = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[44])))
	oY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[45])))
	oZ = m.Env.PyObject_SetAttr(m, oW, oX, oY)
	a = m.M
	if oZ < 0 {
		goto g
	}
cs:
	dw = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dw == 0 {
		goto g
	}
	o0 = m.G1
	o1 = m.Env.PyDict_GetItemString(m, dw, o0+20657)
	a = m.M
	if o1 != 0 {
		goto ct
	}
	fg = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[27])))
	o3 = m.Env.PyDict_SetItemString(m, dw, fg+20657, o2)
	a = m.M
	if o3 < 0 {
		goto g
	}
ct:
	o4 = Fn5292(m)
	a = m.M
	if o4 < 0 {
		goto g
	}
	o5 = Fn5293(m)
	a = m.M
	if o5 < 0 {
		goto g
	}
	o6 = Fn5294(m)
	a = m.M
	if o6 < 0 {
		goto g
	}
	o7 = Fn5295(m)
	a = m.M
	if o7 < 0 {
		goto g
	}
	dx = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[48])))
	aW = Fn5296(m, pa, b+48, 2)
	a = m.M
	if aW == 0 {
		goto g
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[47])))
	cW = 1
	fj = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[46])))
	bG = Fn5297(m, aW, fj)
	a = m.M
	if bG == 0 {
		a2 = cW
		a3 = aW
		goto h
	}
	fk = 0
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[28])))
	pd = m.Env.PyDict_SetItem(m, pc, fj, bG)
	a = m.M
	if pd < fk {
		bm = bG
		bn = cW
		bo = fk
		bp = aW
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fl {
		goto J
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fm
	if fm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	bH = Fn5297(m, aW, fi)
	a = m.M
	if bH == 0 {
		a2 = cW
		a3 = aW
		goto h
	}
	fn = 0
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[28])))
	pg = m.Env.PyDict_SetItem(m, pf, fi, bH)
	a = m.M
	if pg < fn {
		bm = bH
		bn = cW
		bo = fn
		bp = aW
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fo {
		goto K
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fp
	if fp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	fq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fq {
		goto L
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fr
	if fr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
L:
	dy = m.G1
	vU = *(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vU
	ph = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[51])))
	aH = Fn5296(m, pi, b+48, 3)
	a = m.M
	if aH != 0 {
		goto cu
	}
	c = 1
	d = 2
	goto a
g:
	n5 = 1
	c = n5
	d = n5
	goto a
M:
	em = 1
	n3 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < n3 {
		c = em
		d = de
		goto a
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = n4
	if n4 != 0 {
		c = em
		d = de
		goto a
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	c = em
	d = de
	goto a
N:
	c = 1
	d = n2
	goto a
n:
	if cN == 0 {
		n2 = cM
		goto N
	}
	dd = cN
	de = cM
	goto M
v:
	n0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < n0 {
		cM = cJ
		cN = cK
		goto n
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = n1
	if n1 != 0 {
		cM = cJ
		cN = cK
		goto n
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	cM = cJ
	cN = cK
	goto n
o:
	if cI == 0 {
		cM = cG
		cN = cH
		goto n
	}
	cJ = cG
	cK = cH
	cL = cI
	goto v
l:
	nY = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nY {
		cG = bq
		cH = bs
		cI = bt
		goto o
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nZ
	if nZ != 0 {
		cG = bq
		cH = bs
		cI = bt
		goto o
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	cG = bq
	cH = bs
	cI = bt
	goto o
p:
	if cD == 0 {
		cG = cC
		cH = cE
		cI = cF
		goto o
	}
	bq = cC
	br = cD
	bs = cE
	bt = cF
	goto l
f:
	nW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < nW {
		cC = at
		cD = au
		cE = av
		cF = ax
		goto p
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = nX
	if nX != 0 {
		cC = at
		cD = au
		cE = av
		cF = ax
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	cC = at
	cD = au
	cE = av
	cF = ax
	goto p
q:
	if cA == 0 {
		cC = cx
		cD = cy
		cE = cz
		cF = cB
		goto p
	}
	at = cx
	au = cy
	av = cz
	aw = cA
	ax = cB
	goto f
c:
	nU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < nU {
		cx = f
		cy = g
		cz = h
		cA = i
		cB = j
		goto q
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nV
	if nV != 0 {
		cx = f
		cy = g
		cz = h
		cA = i
		cB = j
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cx = f
	cy = g
	cz = h
	cA = i
	cB = j
	goto q
r:
	if cw == 0 {
		cx = cr
		cy = cs
		cz = ct
		cA = cu
		cB = cv
		goto q
	}
	f = cr
	g = cs
	h = ct
	i = cu
	j = cv
	k = cw
	goto c
e:
	nS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nS {
		cr = N
		cs = O
		ct = P
		cu = Q
		cv = R
		cw = S
		goto r
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nT
	if nT != 0 {
		cr = N
		cs = O
		ct = P
		cu = Q
		cv = R
		cw = S
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	cr = N
	cs = O
	ct = P
	cu = Q
	cv = R
	cw = S
	goto r
d:
	nQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nQ {
		goto O
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nR
	if nR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if u == 0 {
		cr = v
		cs = w
		ct = x
		cu = y
		cv = z
		cw = A
		goto r
	}
	L = u
	N = v
	O = w
	P = x
	Q = y
	R = z
	S = A
	goto e
b:
	u = 0
	v = l
	w = n
	x = o
	y = p
	t = q
	z = r
	A = s
	goto d
m:
	nP = 0
	l = cm
	n = cn
	o = co
	p = nP
	q = cp
	r = cq
	s = nP
	goto b
P:
	nO = 0
	cm = nL
	cn = nO
	co = nM
	cp = nN
	cq = nO
	goto m
h:
	nL = a2
	nM = 0
	nN = a3
	goto P
Q:
	el = 0
	u = nG
	v = nH
	w = el
	x = nI
	y = el
	t = nJ
	z = nK
	A = el
	goto d
k:
	nG = bm
	nH = bn
	nI = bo
	nJ = bp
	nK = 0
	goto Q
cu:
	dz = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[50])))
	ft = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[52])))
	bI = 2
	fu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[49])))
	bJ = Fn5297(m, aH, fu)
	a = m.M
	if bJ == 0 {
		a2 = bI
		a3 = aH
		goto h
	}
	fv = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[28])))
	pl = m.Env.PyDict_SetItem(m, pk, fu, bJ)
	a = m.M
	if pl < fv {
		bm = bJ
		bn = bI
		bo = fv
		bp = aH
		goto k
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fw {
		goto R
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fx
	if fx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	bK = Fn5297(m, aH, ft)
	a = m.M
	if bK == 0 {
		a2 = bI
		a3 = aH
		goto h
	}
	fy = 0
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[28])))
	po = m.Env.PyDict_SetItem(m, pn, ft, bK)
	a = m.M
	if po < fy {
		bm = bK
		bn = bI
		bo = fy
		bp = aH
		goto k
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fz {
		goto S
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fA
	if fA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
S:
	bL = Fn5297(m, aH, fs)
	a = m.M
	if bL == 0 {
		a2 = bI
		a3 = aH
		goto h
	}
	fB = 0
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[28])))
	pr = m.Env.PyDict_SetItem(m, pq, fs, bL)
	a = m.M
	if pr < fB {
		bm = bL
		bn = bI
		bo = fB
		bp = aH
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fC {
		goto T
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fD
	if fD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
T:
	fE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fE {
		goto U
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fF
	if fF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
U:
	fG = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ps
	dA = 1
	pt = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[54])))
	bv = Fn5296(m, pt, b+48, dA)
	a = m.M
	if bv == 0 {
		c = dA
		d = 4
		goto a
	}
	fH = 4
	pu = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[53])))
	bM = Fn5297(m, bv, fI)
	a = m.M
	if bM == 0 {
		a2 = fH
		a3 = bv
		goto h
	}
	fJ = 0
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[28])))
	px = m.Env.PyDict_SetItem(m, pw, fI, bM)
	a = m.M
	if px < fJ {
		bm = bM
		bn = fH
		bo = fJ
		bp = bv
		goto k
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fK {
		goto V
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fL
	if fL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
V:
	fM = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fM {
		goto W
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fN
	if fN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
W:
	dB = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[57])))
	aX = Fn5296(m, pA, b+48, 2)
	a = m.M
	if aX == 0 {
		c = dA
		d = 5
		goto a
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[56])))
	cX = 5
	fQ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[55])))
	bN = Fn5297(m, aX, fQ)
	a = m.M
	if bN == 0 {
		a2 = cX
		a3 = aX
		goto h
	}
	fR = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[28])))
	pD = m.Env.PyDict_SetItem(m, pC, fQ, bN)
	a = m.M
	if pD < fR {
		bm = bN
		bn = cX
		bo = fR
		bp = aX
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fS {
		goto X
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fT
	if fT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
X:
	bO = Fn5297(m, aX, fP)
	a = m.M
	if bO == 0 {
		a2 = cX
		a3 = aX
		goto h
	}
	fU = 0
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[28])))
	pG = m.Env.PyDict_SetItem(m, pF, fP, bO)
	a = m.M
	if pG < fU {
		bm = bO
		bn = cX
		bo = fU
		bp = aX
		goto k
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fV {
		goto Y
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fW
	if fW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
Y:
	fX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fX {
		goto Z
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fY
	if fY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Z:
	fZ = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pH
	f0 = 1
	pI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[59])))
	bw = Fn5296(m, pI, b+48, f0)
	a = m.M
	if bw == 0 {
		c = f0
		d = 6
		goto a
	}
	f1 = 6
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[58])))
	bP = Fn5297(m, bw, pK)
	a = m.M
	if bP == 0 {
		a2 = f1
		a3 = bw
		goto h
	}
	f2 = 0
	f3 = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[28])))
	pM = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[60])))
	pN = m.Env.PyDict_SetItem(m, pL, pM, bP)
	a = m.M
	if pN < f2 {
		nC = bP
		nD = f1
		nE = bw
		nF = f2
		goto aa
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f4 {
		goto ab
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f5
	if f5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ab:
	f6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f6 {
		goto ac
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f7
	if f7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ac:
	f8 = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pO
	dC = 1
	pP = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[59])))
	bx = Fn5296(m, pP, b+48, dC)
	a = m.M
	if bx != 0 {
		goto cv
	}
	c = dC
	d = 7
	goto a
aa:
	nG = nC
	nH = nD
	nI = 0
	nJ = nE
	nK = nF
	goto Q
cv:
	f9 = 7
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[61])))
	bQ = Fn5297(m, bx, pR)
	a = m.M
	if bQ == 0 {
		a2 = f9
		a3 = bx
		goto h
	}
	ga = 0
	gb = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[28])))
	pT = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[62])))
	pU = m.Env.PyDict_SetItem(m, pS, pT, bQ)
	a = m.M
	if pU < ga {
		nC = bQ
		nD = f9
		nE = bx
		nF = ga
		goto aa
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gc {
		goto ad
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gd
	if gd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ad:
	ge = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ge {
		goto ae
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gf
	if gf != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ae:
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[50])))
	bR = Fn5298(m, pW)
	a = m.M
	if bR == 0 {
		c = dC
		d = 10
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR
	dD = 0
	gg = 10
	aa = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aa == dD {
		nL = gg
		nM = dD
		nN = bR
		goto P
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gh {
		goto af
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gi
	if gi != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
af:
	gj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gj {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = gj + 1
cw:
	T = Fn5299(m, aa)
	a = m.M
	if T == 0 {
		cY = 0
		u = aa
		v = gg
		w = cY
		x = dD
		y = cY
		t = aa
		z = cY
		A = cY
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gk {
		goto ag
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gl
	if gl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ag:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W != 0 {
		goto cx
	}
	iO = aa
	iP = 10
	iQ = 0
	iR = T
cy:
	m9 = iO
	na = iP
	nb = 0
	nc = iQ
	nd = iR
cz:
	ne = 0
	L = m9
	N = na
	O = nb
	P = ne
	Q = nc
	R = ne
	S = nd
	goto e
ah:
	ek = 0
	u = aa
	v = aO
	w = ek
	x = gm
	y = ek
	t = W
	z = ek
	A = T
	goto d
ai:
	nB = 0
	l = nw
	n = nx
	o = nB
	p = ny
	q = nz
	r = nB
	s = nA
	goto b
aj:
	l = nq
	n = nr
	o = ns
	p = nt
	q = nu
	r = 0
	s = nv
	goto b
ak:
	np = 0
	f = nl
	g = nm
	h = np
	i = np
	j = nn
	k = no
	goto c
al:
	nk = 0
	L = nf
	N = ng
	O = nk
	P = nk
	Q = nh
	R = ni
	S = nj
	goto e
am:
	m8 = 0
	L = m3
	N = m4
	O = m5
	P = m8
	Q = m8
	R = m6
	S = m7
	goto e
s:
	L = aR
	N = dX
	O = B
	P = 0
	Q = e
	R = C
	S = aS
	goto e
t:
	l = da
	n = B
	o = db
	p = e
	q = dc
	r = C
	s = 0
	goto b
an:
	m2 = 0
	at = mZ
	au = m2
	av = m2
	aw = m0
	ax = m1
	goto f
w:
	mY = 0
	f = eg
	g = mY
	h = eh
	i = mY
	j = ei
	k = ej
	goto c
cA:
	kO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kO {
		goto ao
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kP
	if kP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	kQ = 0
	Y = Fn5302(m, kQ, F)
	a = m.M
	if Y != 0 {
		goto cB
	}
	nl = 224
	nm = ar
	nn = kQ
	no = F
	goto ak
ap:
	at = kM
	au = d3
	av = 0
	aw = d3
	ax = kN
	goto f
cC:
	dS = 0
	dT = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[63])))
	r0 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[64])))
	r1 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[65])))
	a5 = Fn5301(m, aZ, aL, iS, iS, dS, r0, r1)
	a = m.M
	if a5 == dS {
		nf = aL
		ng = cb
		nh = ag
		ni = aZ
		nj = dS
		goto al
	}
	if aL == ag {
		goto aq
	}
	iT = 0
	r2 = m.G1
	r3 = m.Env.PyDict_SetItemString(m, a5, r2+88616, ag)
	a = m.M
	if iT <= r3 {
		goto aq
	}
	L = aL
	N = cb
	O = a5
	P = 0
	Q = ag
	R = aZ
	S = iT
	goto e
cx:
	gm = 0
	aO = 10
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[66])))
	pZ = m.G14
	p0 = m.Env.PyDict_SetItem(m, W, pY, pZ)
	a = m.M
	if p0 < gm {
		goto ah
	}
	ao = Fn5300(m, T, W)
	a = m.M
	if ao == 0 {
		goto ah
	}
	gn = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[67])))
	p1 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[64])))
	ab = Fn5301(m, ao, T, gq, gq, W, p1, gn)
	a = m.M
	if ab == 0 {
		gr = 0
		u = aa
		v = aO
		w = gr
		x = gn
		y = ao
		t = W
		z = gr
		A = T
		goto d
	}
	if T == aa {
		goto cD
	}
	gs = 0
	p2 = m.G1
	p3 = m.Env.PyDict_SetItemString(m, ab, p2+88616, aa)
	a = m.M
	if !(gs <= p3) {
		u = aa
		v = aO
		w = ab
		x = gs
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
cD:
	gt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gt {
		goto ar
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gu
	if gu != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		nw = aO
		nx = ab
		ny = ao
		nz = W
		nA = T
		goto ai
	}
	gv = 0
	gw = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[68])))
	p5 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[69])))
	p6 = m.Env.PyDict_SetItem(m, ay, p4, p5)
	a = m.M
	if !(gv <= p6) {
		u = ay
		v = aO
		w = ab
		x = gv
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	gx = 0
	gy = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[70])))
	p8 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[69])))
	p9 = m.Env.PyDict_SetItem(m, ay, p7, p8)
	a = m.M
	if !(gx <= p9) {
		u = ay
		v = aO
		w = ab
		x = gx
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	gz = 0
	gA = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[71])))
	qb = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[69])))
	qc = m.Env.PyDict_SetItem(m, ay, qa, qb)
	a = m.M
	if !(gz <= qc) {
		u = ay
		v = aO
		w = ab
		x = gz
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	gB = 0
	gC = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[72])))
	qe = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[73])))
	qf = m.Env.PyDict_SetItem(m, ay, qd, qe)
	a = m.M
	if !(gB <= qf) {
		u = ay
		v = aO
		w = ab
		x = gB
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	qg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	qh = m.G9
	qi = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[74])))
	if qg != qh {
		goto cE
	}
	qj = m.Env.PyDict_SetItem(m, ab, gD, ay)
	a = m.M
	gE = qj
cF:
	gF = 0
	if gF <= gE {
		goto cG
	}
	u = ay
	v = aO
	w = ab
	x = gF
	y = ao
	t = W
	z = 0
	A = T
	goto d
cE:
	qk = m.Env.PyObject_SetItem(m, ab, gD, ay)
	a = m.M
	gE = qk
	goto cF
cG:
	gG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gG {
		goto as
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gH
	if gH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
as:
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qm
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	by = m.Env.PyObject_VectorcallDict(m, ao, b+48|4, int32(-2147483645), W)
	a = m.M
	if by == dE {
		nq = aO
		nr = ab
		ns = dE
		nt = ao
		nu = W
		nv = T
		goto aj
	}
	qn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	gI = 0
	gJ = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[28])))
	qp = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[67])))
	qq = m.Env.PyDict_SetItem(m, qo, qp, by)
	a = m.M
	if !(gI <= qq) {
		u = by
		v = aO
		w = ab
		x = gI
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	gK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gK {
		goto at
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gL
	if gL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
at:
	gM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gM {
		goto au
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gN
	if gN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	gO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gO {
		goto av
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gP
	if gP != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
av:
	gQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gQ {
		goto aw
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gR
	if gR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aw:
	gS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gS {
		goto ax
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gT
	if gT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[60])))
	bS = Fn5298(m, qs)
	a = m.M
	if bS == 0 {
		c = 1
		d = 17
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS
	ad = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ad == 0 {
		gU = 0
		eg = 17
		eh = gU
		ei = gU
		ej = bS
		goto w
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gV {
		goto ay
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gW
	if gW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ay:
	gX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gX {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gX + 1
cH:
	cZ = 17
	H = Fn5299(m, ad)
	a = m.M
	if H == 0 {
		c0 = 0
		l = cZ
		n = c0
		o = c0
		p = c0
		q = ad
		r = c0
		s = ad
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gY {
		goto az
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gZ
	if gZ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
az:
	g0 = 0
	ac = Fn5302(m, g0, H)
	a = m.M
	if ac == 0 {
		dF = 0
		l = cZ
		n = dF
		o = g0
		p = H
		q = ad
		r = dF
		s = dF
		goto b
	}
	g1 = 0
	dG = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[58])))
	qt = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[64])))
	qu = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[75])))
	U = Fn5301(m, ac, H, g2, g2, g1, qt, qu)
	a = m.M
	if U == 0 {
		g3 = 0
		l = cZ
		n = g3
		o = g1
		p = H
		q = ad
		r = g3
		s = ac
		goto b
	}
	if H == ad {
		goto cI
	}
	g4 = 0
	qv = m.G1
	qw = m.Env.PyDict_SetItemString(m, U, qv+88616, ad)
	a = m.M
	if qw < g4 {
		nq = cZ
		nr = U
		ns = g4
		nt = H
		nu = ad
		nv = ac
		goto aj
	}
cI:
	g5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g5 {
		goto aA
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g6
	if g6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	g7 = 0
	aD = m.Env.PyList_New(m, g7)
	a = m.M
	if aD == 0 {
		f = 17
		g = U
		h = g7
		i = H
		j = 0
		k = ac
		goto c
	}
	bz = 45
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		nw = bz
		nx = U
		ny = H
		nz = aD
		nA = ac
		goto ai
	}
	g8 = 0
	g9 = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[76])))
	qy = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[77])))
	qz = m.Env.PyDict_SetItem(m, az, qx, qy)
	a = m.M
	if !(g8 <= qz) {
		u = az
		v = bz
		w = U
		x = g8
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	ha = 0
	hb = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[78])))
	qB = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[79])))
	qC = m.Env.PyDict_SetItem(m, az, qA, qB)
	a = m.M
	if !(ha <= qC) {
		u = az
		v = bz
		w = U
		x = ha
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	hc = 0
	hd = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[80])))
	qE = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[81])))
	qF = m.Env.PyDict_SetItem(m, az, qD, qE)
	a = m.M
	if !(hc <= qF) {
		u = az
		v = bz
		w = U
		x = hc
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	dH = 0
	he = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[82])))
	qH = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[83])))
	qI = m.Env.PyDict_SetItem(m, az, qG, qH)
	a = m.M
	if !(dH <= qI) {
		u = az
		v = bz
		w = U
		x = dH
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	b5 = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[84])))
	qK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[64])))
	qL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[28])))
	qM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[85])))
	aP = Fn5303(m, b5+786208, qJ, qK, qL, qM)
	a = m.M
	if aP == 0 {
		u = az
		v = bz
		w = U
		x = dH
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	qN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	qO = m.Env.PyList_Append(m, aD, aP)
	a = m.M
	qP = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(aP)+64)) = dI
	hf = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < hf {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = hf + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = az
	b6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b6 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b6 + 1
	if b6 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	qQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	qR = m.G9
	qS = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[87])))
	if qQ != qR {
		goto cK
	}
	qT = m.Env.PyDict_SetItem(m, U, hg, aP)
	a = m.M
	hh = qT
cL:
	hi = 0
	if hh < hi {
		l = bz
		n = U
		o = hi
		p = H
		q = aD
		r = aP
		s = ac
		goto b
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hj {
		goto aB
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hk
	if hk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aB:
	hl = 0
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[58])))
	bf = Fn5304(m, ac, qW, H, U, hl)
	a = m.M
	if bf != 0 {
		goto cM
	}
	l = 17
	n = U
	o = hl
	p = H
	q = aD
	r = 0
	s = ac
	goto b
cK:
	qU = m.Env.PyObject_SetItem(m, U, hg, aP)
	a = m.M
	hh = qU
	goto cL
cM:
	qX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	Fn5305(m, aD, bf)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hm {
		goto aC
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hn
	if hn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	ho = 0
	hp = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[28])))
	qZ = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[58])))
	q0 = m.Env.PyDict_SetItem(m, qY, qZ, bf)
	a = m.M
	if !(ho <= q0) {
		f = 17
		g = U
		h = ho
		i = H
		j = bf
		k = ac
		goto c
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hq {
		goto aD
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hr
	if hr != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aD:
	hs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hs {
		goto aE
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ht
	if ht != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aE:
	hu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hu {
		goto aF
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hv
	if hv != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aF:
	hw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hw {
		goto aG
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hx
	if hx != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aG:
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[62])))
	bT = Fn5298(m, q2)
	a = m.M
	if bT == 0 {
		c = 1
		d = 86
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	ae = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ae == 0 {
		dJ = 0
		at = 86
		au = dJ
		av = dJ
		aw = bT
		ax = dJ
		goto f
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hy {
		goto aH
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hz
	if hz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aH:
	hA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hA {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hA + 1
cN:
	c1 = 86
	V = Fn5299(m, ae)
	a = m.M
	if V == 0 {
		dK = 0
		f = c1
		g = dK
		h = dK
		i = ae
		j = dK
		k = ae
		goto c
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hB {
		goto aI
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hC
	if hC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aI:
	dL = 0
	af = Fn5302(m, dL, V)
	a = m.M
	if af == dL {
		nl = c1
		nm = V
		nn = dL
		no = ae
		goto ak
	}
	dM = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[61])))
	q3 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[64])))
	q4 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[88])))
	X = Fn5301(m, af, V, hD, hD, 0, q3, q4)
	a = m.M
	if X == 0 {
		hE = 0
		f = c1
		g = V
		h = hE
		i = af
		j = hE
		k = ae
		goto c
	}
	if V == ae {
		goto cO
	}
	q5 = m.G1
	q6 = m.Env.PyDict_SetItemString(m, X, q5+88616, ae)
	a = m.M
	if !(0 <= q6) {
		f = c1
		g = V
		h = 0
		i = af
		j = X
		k = ae
		goto c
	}
cO:
	hF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hF {
		goto aJ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hG
	if hG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aJ:
	hH = 0
	aI = m.Env.PyList_New(m, hH)
	a = m.M
	if aI == 0 {
		at = 86
		au = V
		av = hH
		aw = af
		ax = X
		goto f
	}
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		f = 128
		g = V
		h = 0
		i = af
		j = X
		k = aI
		goto c
	}
	hI = 0
	c2 = 128
	hJ = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[89])))
	q8 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[90])))
	q9 = m.Env.PyDict_SetItem(m, aJ, q7, q8)
	a = m.M
	if q9 < hI {
		l = c2
		n = V
		o = hI
		p = af
		q = aJ
		r = X
		s = aI
		goto b
	}
	hK = 0
	hL = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[91])))
	rb = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[92])))
	rc = m.Env.PyDict_SetItem(m, aJ, ra, rb)
	a = m.M
	if rc < hK {
		l = c2
		n = V
		o = hK
		p = af
		q = aJ
		r = X
		s = aI
		goto b
	}
	dN = 0
	hM = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[82])))
	re = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[83])))
	rf = m.Env.PyDict_SetItem(m, aJ, rd, re)
	a = m.M
	if rf < dN {
		l = c2
		n = V
		o = dN
		p = af
		q = aJ
		r = X
		s = aI
		goto b
	}
	b7 = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[93])))
	rh = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[64])))
	ri = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[28])))
	rj = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[94])))
	aQ = Fn5303(m, b7+786224, rg, rh, ri, rj)
	a = m.M
	if aQ == 0 {
		l = c2
		n = V
		o = dN
		p = af
		q = aJ
		r = X
		s = aI
		goto b
	}
	rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	rl = m.Env.PyList_Append(m, aI, aQ)
	a = m.M
	rm = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+64)) = dO
	hN = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hN {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = hN + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = aJ
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b8 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b8 + 1
	if b8 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b8
	if b8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
y:
	rn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ro = m.G9
	rp = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[87])))
	if rn != ro {
		goto cQ
	}
	rq = m.Env.PyDict_SetItem(m, X, hO, aQ)
	a = m.M
	hP = rq
cR:
	hQ = 0
	if hQ <= hP {
		goto cS
	}
	L = aQ
	N = 128
	O = V
	P = hQ
	Q = af
	R = X
	S = aI
	goto e
cQ:
	rr = m.Env.PyObject_SetItem(m, X, hO, aQ)
	a = m.M
	hP = rr
	goto cR
cS:
	hR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hR {
		goto aK
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hS
	if hS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aK:
	hT = 0
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[61])))
	bg = Fn5304(m, af, rt, V, X, hT)
	a = m.M
	if bg == 0 {
		f = 86
		g = V
		h = hT
		i = af
		j = X
		k = aI
		goto c
	}
	ru = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	Fn5305(m, aI, bg)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hU {
		goto aL
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hV
	if hV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aL:
	hW = 0
	hX = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[28])))
	rw = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[61])))
	rx = m.Env.PyDict_SetItem(m, rv, rw, bg)
	a = m.M
	if !(hW <= rx) {
		L = bg
		N = 86
		O = V
		P = 0
		Q = af
		R = X
		S = hW
		goto e
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hY {
		goto aM
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hZ
	if hZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aM:
	h0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h0 {
		goto aN
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h1
	if h1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	h2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h2 {
		goto aO
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h3
	if h3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	h4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h4 {
		goto aP
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = h5
	if h5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	h6 = 157
	c3 = 1
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[56])))
	b9 = Fn5298(m, rz)
	a = m.M
	if b9 == 0 {
		c = c3
		d = h6
		goto a
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h7
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rB
	bU = Fn5306(m, b9, b+52, -2147483647, h7)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h8 {
		goto aQ
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = h9
	if h9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aQ:
	if bU == 0 {
		c = c3
		d = h6
		goto a
	}
	ia = 0
	ib = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[28])))
	rD = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[97])))
	rE = m.Env.PyDict_SetItem(m, rC, rD, bU)
	a = m.M
	if !(ia <= rE) {
		bq = 157
		br = bU
		bs = ia
		bt = 0
		goto l
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ic {
		goto aR
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = id
	if id != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aR:
	ie = 158
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[56])))
	ca = Fn5298(m, rG)
	a = m.M
	if ca == 0 {
		c = c3
		d = ie
		goto a
	}
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ig
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rI
	bV = Fn5306(m, ca, b+52, -2147483647, ig)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ih {
		goto aS
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ii
	if ii != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aS:
	if bV == 0 {
		c = c3
		d = ie
		goto a
	}
	ij = 0
	ik = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[28])))
	rK = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[99])))
	rL = m.Env.PyDict_SetItem(m, rJ, rK, bV)
	a = m.M
	if !(ij <= rL) {
		bq = 158
		br = bV
		bs = ij
		bt = 0
		goto l
	}
	il = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < il {
		goto aT
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = im
	if im != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aT:
	rM = m.G6
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rN
	dP = 1
	ap = m.Env.PyTuple_FromArray(m, b+48, dP)
	a = m.M
	if ap == 0 {
		c = dP
		d = 161
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < in {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = in + 1
cT:
	aK = Fn5299(m, ap)
	a = m.M
	if aK == 0 {
		kM = 161
		d3 = ap
		kN = 0
		goto ap
	}
	io = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < io {
		goto aU
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ip
	if ip != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aU:
	iq = 0
	aY = Fn5302(m, iq, aK)
	a = m.M
	if aY == 0 {
		bq = 161
		br = ap
		bs = iq
		bt = aK
		goto l
	}
	ir = 0
	dQ = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[100])))
	rO = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[64])))
	rP = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[101])))
	a4 = Fn5301(m, aY, aK, is, is, ir, rO, rP)
	a = m.M
	if a4 == 0 {
		at = 161
		au = ap
		av = ir
		aw = aY
		ax = aK
		goto f
	}
	if aK == ap {
		goto cU
	}
	it = 0
	rQ = m.G1
	rR = m.Env.PyDict_SetItemString(m, a4, rQ+88616, ap)
	a = m.M
	if !(it <= rR) {
		L = a4
		N = 161
		O = ap
		P = 0
		Q = aY
		R = aK
		S = it
		goto e
	}
cU:
	iu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iu {
		goto aV
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iv
	if iv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aV:
	iw = 161
	dR = 0
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[100])))
	bA = Fn5304(m, aY, rT, aK, a4, dR)
	a = m.M
	if bA == dR {
		nf = a4
		ng = iw
		nh = aY
		ni = aK
		nj = dR
		goto al
	}
	rU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	ix = 0
	iy = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[28])))
	rW = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[100])))
	rX = m.Env.PyDict_SetItem(m, rV, rW, bA)
	a = m.M
	if !(ix <= rX) {
		L = a4
		N = iw
		O = bA
		P = 0
		Q = aY
		R = aK
		S = ix
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iz {
		goto aW
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iA
	if iA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aW:
	iB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iB {
		goto aX
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iC
	if iC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aX:
	iD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iD {
		goto aY
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iE
	if iE != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aY:
	iF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iF {
		goto aZ
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iG
	if iG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aZ:
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[100])))
	bW = Fn5298(m, rZ)
	a = m.M
	if bW == 0 {
		c = dP
		d = 167
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
	ag = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ag == 0 {
		cJ = 167
		cK = 0
		cL = bW
		goto v
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iH {
		goto a0
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iI
	if iI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a0:
	iJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iJ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = iJ + 1
cV:
	aL = Fn5299(m, ag)
	a = m.M
	if aL == 0 {
		iK = 0
		at = 167
		au = iK
		av = iK
		aw = ag
		ax = ag
		goto f
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iL {
		goto a1
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iM
	if iM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a1:
	cb = 167
	iN = 0
	aZ = Fn5302(m, iN, aL)
	a = m.M
	if aZ != 0 {
		goto cC
	}
	iO = aL
	iP = cb
	iQ = ag
	iR = iN
	goto cy
aq:
	iU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iU {
		goto a2
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iV
	if iV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a2:
	dU = 0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[63])))
	bB = Fn5304(m, aZ, r5, aL, a5, dU)
	a = m.M
	if bB == dU {
		m3 = aL
		m4 = cb
		m5 = a5
		m6 = aZ
		m7 = dU
		goto am
	}
	r6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	iW = 0
	iX = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[28])))
	r8 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[63])))
	r9 = m.Env.PyDict_SetItem(m, r7, r8, bB)
	a = m.M
	if !(iW <= r9) {
		L = aL
		N = cb
		O = a5
		P = 0
		Q = bB
		R = aZ
		S = iW
		goto e
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iY {
		goto a3
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iZ
	if iZ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
a3:
	i0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < i0 {
		goto a4
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = i1
	if i1 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a4:
	i2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i2 {
		goto a5
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i3
	if i3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a5:
	i4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < i4 {
		goto a6
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = i5
	if i5 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a6:
	sa = m.G20
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sb
	dV = 1
	ah = m.Env.PyTuple_FromArray(m, b+48, dV)
	a = m.M
	if ah == 0 {
		c = dV
		d = 174
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i6 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = i6 + 1
cW:
	c4 = 174
	B = Fn5299(m, ah)
	a = m.M
	if B == 0 {
		c5 = 0
		L = ah
		N = c4
		O = c5
		P = c5
		Q = c5
		R = ah
		S = c5
		goto e
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i7 {
		goto a7
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i8
	if i8 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a7:
	i9 = 0
	C = Fn5302(m, i9, B)
	a = m.M
	if C == 0 {
		m9 = ah
		na = c4
		nb = B
		nc = 0
		nd = i9
		goto cz
	}
	c6 = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[102])))
	sc = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[64])))
	e = Fn5301(m, C, B, jb, jb, c6, sc, c6)
	a = m.M
	if e == c6 {
		m3 = ah
		m4 = c4
		m5 = B
		m6 = C
		m7 = c6
		goto am
	}
	if B == ah {
		goto cX
	}
	jc = 0
	sd = m.G1
	se = m.Env.PyDict_SetItemString(m, e, sd+88616, ah)
	a = m.M
	if !(jc <= se) {
		L = ah
		N = c4
		O = B
		P = 0
		Q = e
		R = C
		S = jc
		goto e
	}
cX:
	jd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jd {
		goto a8
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = je
	if je != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a8:
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		at = 175
		au = B
		av = 0
		aw = e
		ax = C
		goto f
	}
	dW = 0
	dX = 175
	sf = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[103])))
	sh = m.G5
	si = m.Env.PyDict_SetItem(m, aR, sg, sh)
	a = m.M
	if !(dW <= si) {
		L = aR
		N = dX
		O = B
		P = 0
		Q = e
		R = C
		S = dW
		goto e
	}
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		L = aR
		N = dX
		O = B
		P = 0
		Q = e
		R = C
		S = dW
		goto e
	}
	jf = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[104])))
	sk = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[105])))
	sl = m.Env.PyDict_SetItem(m, aS, sj, sk)
	a = m.M
	if sl < 0 {
		goto s
	}
	jg = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[103])))
	sn = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[106])))
	so = m.Env.PyDict_SetItem(m, aS, sm, sn)
	a = m.M
	if so < 0 {
		goto s
	}
	jh = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[82])))
	sq = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[83])))
	sr = m.Env.PyDict_SetItem(m, aS, sp, sq)
	a = m.M
	if sr < 0 {
		goto s
	}
	cc = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[107])))
	st = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[64])))
	su = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[28])))
	sv = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[108])))
	a0 = Fn5303(m, cc+786240, ss, st, su, sv)
	a = m.M
	if a0 == 0 {
		goto s
	}
	sw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+68)) = aR
	ji = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ji {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ji + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(a0)+76)) = aS
	jj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jj {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = jj + 1
cZ:
	jk = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jk {
		goto a9
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jl
	if jl != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a9:
	jm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jm {
		goto ba
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jn
	if jn != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ba:
	sx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sy = m.G9
	sz = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[87])))
	if sx != sy {
		goto c0
	}
	sA = m.Env.PyDict_SetItem(m, e, jo, a0)
	a = m.M
	jp = sA
c1:
	jq = 0
	if jq <= jp {
		goto c2
	}
	l = 175
	n = B
	o = jq
	p = e
	q = a0
	r = C
	s = 0
	goto b
c0:
	sB = m.Env.PyObject_SetItem(m, e, jo, a0)
	a = m.M
	jp = sB
	goto c1
c2:
	jr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jr {
		goto bb
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = js
	if js != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bb:
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		at = 190
		au = B
		av = 0
		aw = e
		ax = C
		goto f
	}
	dY = 0
	jt = 190
	ju = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[82])))
	sD = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[105])))
	sE = m.Env.PyDict_SetItem(m, a6, sC, sD)
	a = m.M
	if sE < dY {
		da = jt
		db = dY
		dc = a6
		goto t
	}
	cd = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[109])))
	sG = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[64])))
	sH = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[28])))
	sI = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[110])))
	a7 = Fn5303(m, cd+786256, sF, sG, sH, sI)
	a = m.M
	if a7 == 0 {
		da = jt
		db = dY
		dc = a6
		goto t
	}
	sJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = a6
	ce = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ce {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ce + 1
	if ce == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ce
	if ce != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	sK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sL = m.G9
	sM = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[104])))
	if sK != sL {
		goto c3
	}
	sN = m.Env.PyDict_SetItem(m, e, jv, a7)
	a = m.M
	jw = sN
c4:
	jx = 0
	if jx <= jw {
		goto c5
	}
	f = 190
	g = B
	h = jx
	i = e
	j = C
	k = a7
	goto c
c3:
	sO = m.Env.PyObject_SetItem(m, e, jv, a7)
	a = m.M
	jw = sO
	goto c4
c5:
	jy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jy {
		goto bc
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jz
	if jz != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bc:
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		at = 193
		au = B
		av = 0
		aw = e
		ax = C
		goto f
	}
	jA = 193
	jB = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[82])))
	sQ = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[69])))
	sR = m.Env.PyDict_SetItem(m, a8, sP, sQ)
	a = m.M
	if !(0 <= sR) {
		f = jA
		g = B
		h = 0
		i = e
		j = C
		k = a8
		goto c
	}
	cf = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[111])))
	sT = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[64])))
	sU = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[28])))
	sV = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[112])))
	a9 = Fn5303(m, cf+786272, sS, sT, sU, sV)
	a = m.M
	if a9 == 0 {
		f = jA
		g = B
		h = 0
		i = e
		j = C
		k = a8
		goto c
	}
	sW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+76)) = a8
	cg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cg {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cg + 1
	if cg == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	sX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sY = m.G9
	sZ = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[113])))
	if sX != sY {
		goto c6
	}
	s0 = m.Env.PyDict_SetItem(m, e, jC, a9)
	a = m.M
	jD = s0
c7:
	jE = 0
	if jE <= jD {
		goto c8
	}
	l = 193
	n = B
	o = jE
	p = e
	q = a9
	r = C
	s = 0
	goto b
c6:
	s1 = m.Env.PyObject_SetItem(m, e, jC, a9)
	a = m.M
	jD = s1
	goto c7
c8:
	jF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jF {
		goto bd
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jG
	if jG != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bd:
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		at = 204
		au = B
		av = 0
		aw = e
		ax = C
		goto f
	}
	dZ = 0
	jH = 204
	jI = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[82])))
	s3 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[69])))
	s4 = m.Env.PyDict_SetItem(m, ba, s2, s3)
	a = m.M
	if s4 < dZ {
		da = jH
		db = dZ
		dc = ba
		goto t
	}
	ch = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[114])))
	s6 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[64])))
	s7 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[28])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[115])))
	bb = Fn5303(m, ch+786288, s5, s6, s7, s8)
	a = m.M
	if bb == 0 {
		da = jH
		db = dZ
		dc = ba
		goto t
	}
	s9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = ba
	ci = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ci {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ci + 1
	if ci == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
B:
	ta = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tb = m.G9
	tc = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[116])))
	if ta != tb {
		goto c9
	}
	td = m.Env.PyDict_SetItem(m, e, jJ, bb)
	a = m.M
	jK = td
da:
	jL = 0
	if jL <= jK {
		goto db
	}
	f = 204
	g = B
	h = jL
	i = e
	j = C
	k = bb
	goto c
c9:
	te = m.Env.PyObject_SetItem(m, e, jJ, bb)
	a = m.M
	jK = te
	goto da
db:
	jM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jM {
		goto be
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jN
	if jN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
be:
	jO = 0
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[102])))
	bC = Fn5304(m, C, tg, B, e, jO)
	a = m.M
	if bC == 0 {
		at = 174
		au = B
		av = jO
		aw = e
		ax = C
		goto f
	}
	th = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	jP = 0
	jQ = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[28])))
	tj = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[102])))
	tk = m.Env.PyDict_SetItem(m, ti, tj, bC)
	a = m.M
	if !(jP <= tk) {
		f = 174
		g = B
		h = jP
		i = e
		j = C
		k = bC
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jR {
		goto bf
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jS
	if jS != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bf:
	jT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jT {
		goto bg
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jU
	if jU != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bg:
	jV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jV {
		goto bh
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jW
	if jW != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bh:
	jX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jX {
		goto bi
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jY
	if jY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bi:
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[102])))
	bX = Fn5298(m, tm)
	a = m.M
	if bX == 0 {
		c = dV
		d = 212
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bX
	jZ = 212
	ai = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ai == 0 {
		j0 = 0
		bq = jZ
		br = bX
		bs = j0
		bt = j0
		goto l
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < j1 {
		goto bj
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = j2
	if j2 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bj:
	j3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < j3 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = j3 + 1
dc:
	D = Fn5299(m, ai)
	a = m.M
	if D == 0 {
		bq = jZ
		br = ai
		bs = 0
		bt = ai
		goto l
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < j4 {
		goto bk
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = j5
	if j5 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bk:
	j6 = 212
	j7 = 0
	I = Fn5302(m, j7, D)
	a = m.M
	if I == j7 {
		mZ = j6
		m0 = D
		m1 = ai
		goto an
	}
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[117])))
	ka = 0
	tn = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[64])))
	E = Fn5301(m, I, D, j9, j9, ka, tn, ka)
	a = m.M
	if E == 0 {
		at = j6
		au = I
		av = 0
		aw = D
		ax = ai
		goto f
	}
	if D == ai {
		goto dd
	}
	kb = 0
	to = m.G1
	tp = m.Env.PyDict_SetItemString(m, E, to+88616, ai)
	a = m.M
	if !(kb <= tp) {
		f = 212
		g = I
		h = kb
		i = D
		j = ai
		k = E
		goto c
	}
dd:
	kc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kc {
		goto bl
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kd
	if kd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bl:
	d0 = 0
	aj = m.Env.PyList_New(m, d0)
	a = m.M
	if aj == 0 {
		f = 212
		g = I
		h = d0
		i = D
		j = 0
		k = E
		goto c
	}
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		f = 213
		g = I
		h = d0
		i = D
		j = aj
		k = E
		goto c
	}
	ke = 0
	bh = 213
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[118])))
	ts = m.G5
	tt = m.Env.PyDict_SetItem(m, ak, tr, ts)
	a = m.M
	if tt < ke {
		l = bh
		n = I
		o = ke
		p = D
		q = ak
		r = aj
		s = E
		goto b
	}
	d1 = 0
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[103])))
	tw = m.G5
	tx = m.Env.PyDict_SetItem(m, ak, tv, tw)
	a = m.M
	if tx < d1 {
		l = bh
		n = I
		o = d1
		p = D
		q = ak
		r = aj
		s = E
		goto b
	}
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		l = bh
		n = I
		o = d1
		p = D
		q = ak
		r = aj
		s = E
		goto b
	}
	kf = 0
	kg = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[104])))
	tz = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[105])))
	tA = m.Env.PyDict_SetItem(m, aq, ty, tz)
	a = m.M
	if tA < kf {
		u = aq
		v = bh
		w = I
		x = kf
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	kh = 0
	ki = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[118])))
	tC = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[52])))
	tD = m.Env.PyDict_SetItem(m, aq, tB, tC)
	a = m.M
	if tD < kh {
		u = aq
		v = bh
		w = I
		x = kh
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	kj = 0
	kk = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[103])))
	tF = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[106])))
	tG = m.Env.PyDict_SetItem(m, aq, tE, tF)
	a = m.M
	if tG < kj {
		u = aq
		v = bh
		w = I
		x = kj
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	kl = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[82])))
	tI = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[83])))
	tJ = m.Env.PyDict_SetItem(m, aq, tH, tI)
	a = m.M
	if !(0 <= tJ) {
		u = aq
		v = bh
		w = I
		x = 0
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	cj = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[119])))
	tL = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[64])))
	tM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[28])))
	tN = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[120])))
	aT = Fn5303(m, cj+786304, tK, tL, tM, tN)
	a = m.M
	if aT == 0 {
		u = aq
		v = bh
		w = I
		x = 0
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	tO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	tP = m.Env.PyList_Append(m, aj, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+68)) = ak
	km = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < km {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = km + 1
de:
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = aq
	kn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kn {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = kn + 1
df:
	ko = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ko {
		goto bm
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kp
	if kp != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bm:
	kq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kq {
		goto bn
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kr
	if kr != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bn:
	tQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	tR = m.G9
	tS = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[87])))
	if tQ != tR {
		goto dg
	}
	tT = m.Env.PyDict_SetItem(m, E, ks, aT)
	a = m.M
	kt = tT
dh:
	if 0 <= kt {
		goto di
	}
	f = 213
	g = I
	h = aT
	i = D
	j = aj
	k = E
	goto c
dg:
	tU = m.Env.PyObject_SetItem(m, E, ks, aT)
	a = m.M
	kt = tU
	goto dh
di:
	ku = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ku {
		goto bo
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kv
	if kv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bo:
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[117])))
	bi = Fn5304(m, I, tW, D, E, 0)
	a = m.M
	if bi == 0 {
		f = 212
		g = I
		h = 0
		i = D
		j = aj
		k = E
		goto c
	}
	tX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	Fn5305(m, aj, bi)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kw {
		goto bp
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kx
	if kx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bp:
	ky = 0
	kz = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[28])))
	tZ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[117])))
	t0 = m.Env.PyDict_SetItem(m, tY, tZ, bi)
	a = m.M
	if !(ky <= t0) {
		f = 212
		g = I
		h = bi
		i = D
		j = ky
		k = E
		goto c
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kA {
		goto bq
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kB
	if kB != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bq:
	kC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kC {
		goto br
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kD
	if kD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
br:
	kE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kE {
		goto bs
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kF
	if kF != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bs:
	kG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kG {
		goto bt
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kH
	if kH != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bt:
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[102])))
	bY = Fn5298(m, t2)
	a = m.M
	if bY == 0 {
		c = 1
		d = 224
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	kI = 224
	d2 = 0
	ar = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ar == d2 {
		mZ = kI
		m0 = bY
		m1 = d2
		goto an
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kJ {
		goto bu
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kK
	if kK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bu:
	kL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kL {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = kL + 1
dj:
	F = Fn5299(m, ar)
	a = m.M
	if F != 0 {
		goto cA
	}
	kM = kI
	d3 = ar
	kN = d2
	goto ap
cB:
	d4 = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[121])))
	t3 = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[64])))
	J = Fn5301(m, Y, F, kS, kS, d4, t3, d4)
	a = m.M
	if J == 0 {
		f = 224
		g = ar
		h = 0
		i = Y
		j = d4
		k = F
		goto c
	}
	if F == ar {
		goto dk
	}
	kT = 0
	t4 = m.G1
	t5 = m.Env.PyDict_SetItemString(m, J, t4+88616, ar)
	a = m.M
	if !(kT <= t5) {
		f = 224
		g = ar
		h = J
		i = Y
		j = kT
		k = F
		goto c
	}
dk:
	kU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kU {
		goto bv
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kV
	if kV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bv:
	aA = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aA == 0 {
		kW = 0
		f = 224
		g = kW
		h = J
		i = Y
		j = kW
		k = F
		goto c
	}
	d5 = 225
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		f = d5
		g = aA
		h = J
		i = Y
		j = 0
		k = F
		goto c
	}
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[103])))
	t8 = m.G5
	t9 = m.Env.PyDict_SetItem(m, aE, t7, t8)
	a = m.M
	if t9 < 0 {
		f = d5
		g = aA
		h = J
		i = Y
		j = aE
		k = F
		goto c
	}
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		f = d5
		g = aA
		h = J
		i = Y
		j = aE
		k = F
		goto c
	}
	c7 = 225
	kX = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[104])))
	ub = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[105])))
	uc = m.Env.PyDict_SetItem(m, aF, ua, ub)
	a = m.M
	if uc < 0 {
		L = aF
		N = c7
		O = aA
		P = J
		Q = Y
		R = aE
		S = F
		goto e
	}
	kY = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[103])))
	ue = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[106])))
	uf = m.Env.PyDict_SetItem(m, aF, ud, ue)
	a = m.M
	if uf < 0 {
		L = aF
		N = c7
		O = aA
		P = J
		Q = Y
		R = aE
		S = F
		goto e
	}
	kZ = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[82])))
	uh = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[83])))
	ui = m.Env.PyDict_SetItem(m, aF, ug, uh)
	a = m.M
	if ui < 0 {
		L = aF
		N = c7
		O = aA
		P = J
		Q = Y
		R = aE
		S = F
		goto e
	}
	ck = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[122])))
	uk = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[64])))
	ul = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[28])))
	um = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[123])))
	aU = Fn5303(m, ck+786320, uj, uk, ul, um)
	a = m.M
	if aU == 0 {
		L = aF
		N = c7
		O = aA
		P = J
		Q = Y
		R = aE
		S = F
		goto e
	}
	un = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	uo = m.Env.PyList_Append(m, aA, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+68)) = aE
	k0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < k0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = k0 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = aF
	k1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k1 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = k1 + 1
dm:
	k2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < k2 {
		goto bw
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = k3
	if k3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bw:
	k4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k4 {
		goto bx
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = k5
	if k5 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bx:
	up = *(*int32)(unsafe.Add(a, uint32(J)+4))
	uq = m.G9
	ur = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[87])))
	if up != uq {
		goto dn
	}
	us = m.Env.PyDict_SetItem(m, J, k6, aU)
	a = m.M
	k7 = us
do:
	k8 = 0
	if k8 <= k7 {
		goto dp
	}
	l = 225
	n = aA
	o = J
	p = Y
	q = aU
	r = k8
	s = F
	goto b
dn:
	ut = m.Env.PyObject_SetItem(m, J, k6, aU)
	a = m.M
	k7 = ut
	goto do
dp:
	k9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < k9 {
		goto by
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = la
	if la != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
by:
	lb = 0
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[121])))
	bj = Fn5304(m, Y, uv, F, J, lb)
	a = m.M
	if bj == 0 {
		f = 224
		g = aA
		h = J
		i = Y
		j = lb
		k = F
		goto c
	}
	uw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	Fn5305(m, aA, bj)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lc {
		goto bz
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ld
	if ld != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bz:
	le = 0
	lf = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[28])))
	uy = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[121])))
	uz = m.Env.PyDict_SetItem(m, ux, uy, bj)
	a = m.M
	if !(le <= uz) {
		l = 224
		n = 0
		o = J
		p = Y
		q = bj
		r = le
		s = F
		goto b
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lg {
		goto bA
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lh
	if lh != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bA:
	li = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < li {
		goto bB
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lj
	if lj != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bB:
	lk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lk {
		goto bC
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ll
	if ll != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bC:
	lm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lm {
		goto bD
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ln
	if ln != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bD:
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[102])))
	bZ = Fn5298(m, uB)
	a = m.M
	if bZ == 0 {
		c = 1
		d = 234
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ
	lo = 0
	lp = 234
	al = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if al == 0 {
		eg = lp
		eh = 0
		ei = lo
		ej = bZ
		goto w
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lq {
		goto bE
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = lr
	if lr != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bE:
	ls = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ls {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ls + 1
dq:
	G = Fn5299(m, al)
	a = m.M
	if G == 0 {
		lt = 0
		f = lp
		g = lt
		h = lt
		i = al
		j = lo
		k = al
		goto c
	}
	lu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lu {
		goto bF
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lv
	if lv != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bF:
	lw = 0
	Z = Fn5302(m, lw, G)
	a = m.M
	if Z == 0 {
		at = 234
		au = lw
		av = G
		aw = al
		ax = 0
		goto f
	}
	d6 = 0
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[124])))
	uC = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[64])))
	K = Fn5301(m, Z, G, ly, ly, d6, uC, d6)
	a = m.M
	if K == 0 {
		f = 234
		g = 0
		h = G
		i = al
		j = d6
		k = Z
		goto c
	}
	if G == al {
		goto dr
	}
	lz = 0
	uD = m.G1
	uE = m.Env.PyDict_SetItemString(m, K, uD+88616, al)
	a = m.M
	if !(lz <= uE) {
		l = 234
		n = 0
		o = G
		p = al
		q = K
		r = lz
		s = Z
		goto b
	}
dr:
	lA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lA {
		goto bG
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lB
	if lB != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bG:
	d7 = 0
	d8 = 234
	aB = m.Env.PyList_New(m, d7)
	a = m.M
	if aB == 0 {
		lC = 0
		l = d8
		n = lC
		o = G
		p = lC
		q = K
		r = d7
		s = Z
		goto b
	}
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		l = 235
		n = 0
		o = G
		p = aB
		q = K
		r = d7
		s = Z
		goto b
	}
	lD = 0
	uF = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[118])))
	uH = m.G5
	uI = m.Env.PyDict_SetItem(m, aC, uG, uH)
	a = m.M
	if uI < lD {
		ef = lD
		goto C
	}
	d9 = 0
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[103])))
	uL = m.G5
	uM = m.Env.PyDict_SetItem(m, aC, uK, uL)
	a = m.M
	if uM < d9 {
		ef = d9
		goto C
	}
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		ef = d9
		goto C
	}
	lE = 0
	lF = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[104])))
	uO = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[105])))
	uP = m.Env.PyDict_SetItem(m, as, uN, uO)
	a = m.M
	if lE <= uP {
		goto ds
	}
	u = as
	v = 235
	w = aC
	x = G
	y = aB
	t = K
	z = lE
	A = Z
	goto d
C:
	l = 235
	n = aC
	o = G
	p = aB
	q = K
	r = ef
	s = Z
	goto b
ds:
	lG = 0
	lH = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[118])))
	uR = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[52])))
	uS = m.Env.PyDict_SetItem(m, as, uQ, uR)
	a = m.M
	if !(lG <= uS) {
		u = as
		v = 235
		w = aC
		x = G
		y = aB
		t = K
		z = lG
		A = Z
		goto d
	}
	lI = 0
	lJ = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[103])))
	uU = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[106])))
	uV = m.Env.PyDict_SetItem(m, as, uT, uU)
	a = m.M
	if !(lI <= uV) {
		u = as
		v = 235
		w = aC
		x = G
		y = aB
		t = K
		z = lI
		A = Z
		goto d
	}
	ea = 0
	lK = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[82])))
	uX = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[83])))
	uY = m.Env.PyDict_SetItem(m, as, uW, uX)
	a = m.M
	if !(ea <= uY) {
		u = as
		v = 235
		w = aC
		x = G
		y = aB
		t = K
		z = ea
		A = Z
		goto d
	}
	cl = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[125])))
	u0 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[64])))
	u1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[28])))
	u2 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[126])))
	aV = Fn5303(m, cl+786336, uZ, u0, u1, u2)
	a = m.M
	if aV == 0 {
		u = as
		v = 235
		w = aC
		x = G
		y = aB
		t = K
		z = ea
		A = Z
		goto d
	}
	u3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	u4 = m.Env.PyList_Append(m, aB, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+68)) = aC
	lL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lL {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = lL + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = as
	lM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lM {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = lM + 1
du:
	lN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lN {
		goto bH
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lO
	if lO != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bH:
	lP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lP {
		goto bI
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lQ
	if lQ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bI:
	u5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	u6 = m.G9
	u7 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[87])))
	if u5 != u6 {
		goto dv
	}
	u8 = m.Env.PyDict_SetItem(m, K, lR, aV)
	a = m.M
	lS = u8
dw:
	lT = 0
	if lT <= lS {
		goto dx
	}
	l = 235
	n = lT
	o = G
	p = aB
	q = K
	r = aV
	s = Z
	goto b
dv:
	u9 = m.Env.PyObject_SetItem(m, K, lR, aV)
	a = m.M
	lS = u9
	goto dw
dx:
	lU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lU {
		goto bJ
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = lV
	if lV != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bJ:
	lW = 0
	va = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[124])))
	bk = Fn5304(m, Z, vb, G, K, lW)
	a = m.M
	if bk == 0 {
		l = d8
		n = 0
		o = G
		p = aB
		q = K
		r = lW
		s = Z
		goto b
	}
	vc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	Fn5305(m, aB, bk)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lX {
		goto bK
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lY
	if lY != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bK:
	lZ = 0
	l1 = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[28])))
	ve = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[124])))
	vf = m.Env.PyDict_SetItem(m, vd, ve, bk)
	a = m.M
	if !(lZ <= vf) {
		l = d8
		n = lZ
		o = G
		p = 0
		q = K
		r = bk
		s = Z
		goto b
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < l2 {
		goto bL
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = l3
	if l3 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bL:
	l4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < l4 {
		goto bM
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = l5
	if l5 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bM:
	l6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < l6 {
		goto bN
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = l7
	if l7 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bN:
	l8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < l8 {
		goto bO
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = l9
	if l9 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bO:
	vg = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[100])))
	b0 = Fn5298(m, vh)
	a = m.M
	if b0 == 0 {
		n2 = 246
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b0
	am = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if am == 0 {
		dd = b0
		de = 246
		goto M
	}
	ma = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ma {
		goto bP
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = mb
	if mb != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bP:
	mc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < mc {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = mc + 1
dy:
	aN = Fn5299(m, am)
	a = m.M
	if aN == 0 {
		eg = 246
		eh = am
		ei = 0
		ej = am
		goto w
	}
	md = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < md {
		goto bQ
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = me
	if me != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bQ:
	mf = 0
	c8 = 246
	bc = Fn5302(m, mf, aN)
	a = m.M
	if bc == 0 {
		eb = 0
		l = c8
		n = eb
		o = mf
		p = eb
		q = aN
		r = eb
		s = am
		goto b
	}
	mg = 0
	ec = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[127])))
	vi = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[64])))
	vj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[128])))
	bl = Fn5301(m, bc, aN, mh, mh, mg, vi, vj)
	a = m.M
	if bl == 0 {
		mi = 0
		l = c8
		n = mi
		o = bc
		p = mi
		q = aN
		r = mg
		s = am
		goto b
	}
	if aN == am {
		goto dz
	}
	mj = 0
	vk = m.G1
	vl = m.Env.PyDict_SetItemString(m, bl, vk+88616, am)
	a = m.M
	if vl < mj {
		mW = mj
		mX = am
		goto bR
	}
dz:
	mk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < mk {
		goto bS
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ml
	if ml != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bS:
	mm = 0
	vm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[127])))
	bD = Fn5304(m, bc, vn, aN, bl, mm)
	a = m.M
	if bD != 0 {
		goto dA
	}
	cm = c8
	cn = mm
	co = bc
	cp = aN
	cq = bl
	goto m
bR:
	l = c8
	n = mW
	o = bc
	p = 0
	q = aN
	r = bl
	s = mX
	goto b
dA:
	vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	mn = 0
	mo = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[28])))
	vq = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[127])))
	vr = m.Env.PyDict_SetItem(m, vp, vq, bD)
	a = m.M
	if vr < mn {
		mW = mn
		mX = bD
		goto bR
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mp {
		goto bT
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mq
	if mq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bT:
	mr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mr {
		goto bU
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ms
	if ms != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bU:
	mt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mt {
		goto bV
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mu
	if mu != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bV:
	mv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < mv {
		goto bW
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = mw
	if mw != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bW:
	vs = m.G61
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vt
	mx = 1
	an = m.Env.PyTuple_FromArray(m, b+48, mx)
	a = m.M
	if an == 0 {
		c = mx
		d = 252
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < my {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = my + 1
dB:
	c9 = 252
	aM = Fn5299(m, an)
	a = m.M
	if aM == 0 {
		mz = 0
		cm = c9
		cn = mz
		co = an
		cp = an
		cq = mz
		goto m
	}
	mA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mA {
		goto bX
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = mB
	if mB != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bX:
	mC = 0
	a1 = Fn5302(m, mC, aM)
	a = m.M
	if a1 == 0 {
		cm = c9
		cn = mC
		co = 0
		cp = an
		cq = aM
		goto m
	}
	ed = 0
	ee = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[129])))
	vu = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[64])))
	vv = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[130])))
	bd = Fn5301(m, a1, aM, mD, mD, ed, vu, vv)
	a = m.M
	if bd == ed {
		cm = c9
		cn = ed
		co = a1
		cp = an
		cq = aM
		goto m
	}
	if aM == an {
		goto dC
	}
	mE = 0
	vw = m.G1
	vx = m.Env.PyDict_SetItemString(m, bd, vw+88616, an)
	a = m.M
	if !(mE <= vx) {
		l = c9
		n = mE
		o = a1
		p = 0
		q = an
		r = aM
		s = bd
		goto b
	}
dC:
	mF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mF {
		goto bY
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = mG
	if mG != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bY:
	mH = 0
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[129])))
	bE = Fn5304(m, a1, vz, aM, bd, mH)
	a = m.M
	if bE == 0 {
		f = 252
		g = mH
		h = a1
		i = 0
		j = aM
		k = bd
		goto c
	}
	vA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	mI = 0
	mJ = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[28])))
	vC = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[129])))
	vD = m.Env.PyDict_SetItem(m, vB, vC, bE)
	a = m.M
	if !(mI <= vD) {
		l = 252
		n = mI
		o = a1
		p = 0
		q = bE
		r = aM
		s = bd
		goto b
	}
	mK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mK {
		goto bZ
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mL
	if mL != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bZ:
	mM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mM {
		goto b0
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mN
	if mN != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b0:
	mO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mO {
		goto b1
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mP
	if mP != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
b1:
	mQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < mQ {
		goto b2
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = mR
	if mR != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
b2:
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		goto g
	}
	mS = 0
	mT = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[28])))
	vF = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[131])))
	vG = m.Env.PyDict_SetItem(m, vE, vF, b1)
	a = m.M
	if !(mS <= vG) {
		cJ = 1
		cK = mS
		cL = b1
		goto v
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < mU {
		goto i
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = mV
	if mV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto i
b7:
	vO = m.Env.PyErr_Occurred(m)
	a = m.M
	if vO != 0 {
		goto i
	}
	vP = m.G1
	vQ = m.G3
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	m.Env.PyErr_SetString(m, vR, vP+20652)
	a = m.M
	goto i
b9:
	og = 0
	goto ca
}
func Fn8128(m *base.Module, l0 int32) int32 {
	a := m.M
	var lu, b, lv, dN, lw, lx, ly, dO, dP, ck, cF, dQ, dR, dS, dT, dU int32
	var dV, cG, lz, lA, lB, lC, cH, dW, cI, dX, lD, dY, cJ, lE, dZ, lF int32
	var d0, d1, d2, d3, d4, d5, d6, cK, I, bC, d7, d8, cL, lG, lH, a8 int32
	var cl, aO, lI, lJ, d9, ea, lK, eb, ec, cM, bD, lL, lM, cN, cm, cO int32
	var cP, cn, co, cQ, cR, cp, cS, lN, lO, ed, ee, cq, lP, cr, ef, eg int32
	var lQ, eh, ei, cT, cs, ej, lR, ek, el, cU, cV, em, en, eo, ep, eq int32
	var cW, ab, ac, lS, lT, lU, er, lV, es, lW, et, lX, eu, lY, ev, lZ int32
	var ew, l1, ex, l2, ey, l3, ez, l4, eA, bE, eB, eC, eD, eE, l5, l6 int32
	var cX, l7, l8, l9, eF, eG, eH, eI, eJ, eK, eL, ma, mb, mc, md, cY int32
	var me, eM, mf, mg, mh, cZ, mi, mj, mk, ml, c0, mm, mn, eN, mo, mp int32
	var mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF int32
	var mG, mH, mI, mJ, mK, mL, mM, eO, a9, eP, eQ, mN, mO, mP, eR, eS int32
	var c1, mQ, mR, ba, eT, mS, mT, mU, eU, eV, c2, mV, mW, bb, eW, mX int32
	var mY, mZ, eX, eY, c3, m0, m1, bc, eZ, m2, m3, m4, e0, e1, c4, m5 int32
	var m6, bd, e2, m7, m8, m9, e3, e4, c5, na, nb, be, e5, nc, nd, ne int32
	var e6, e7, c6, nf, ng, bf, e8, nh, ni, nj, e9, fa, c7, nk, nl, bg int32
	var fb, nm, nn, no, fc, fd, c8, np, nq, bh, fe, nr, ns, nt, ff, fg int32
	var c9, nu, nv, bi, fh, nw, nx, ny, fi, fj, ct, nz, nA, nB, bj, da int32
	var nC, nD, db, fk, bk, nE, nF, nG, fl, fm, fn, fo, fp, dc, nH, nI int32
	var bl, fq, nJ, nK, nL, fr, fs, dd, nM, nN, bm, ft, nO, nP, nQ, fu int32
	var fv, de, nR, nS, bn, fw, nT, nU, nV, fx, fy, df, nW, nX, bo, fz int32
	var nY, nZ, n0, fA, fB, dg, n1, n2, bp, fC, n3, n4, n5, fD, fE, dh int32
	var n6, n7, bq, fF, n8, n9, oa, fG, fH, di, ob, oc, br, fI, od, oe int32
	var of, fJ, fK, dj, og, oh, bs, fL, oi, oj, ok, fM, fN, ol, om, ah int32
	var on, fO, oo, fP, op, oq, bt, fQ, fR, fS, fT, or, os, bu, fU, fV int32
	var fW, fX, ot, ou, ov, fY, fZ, bF, f0, ow, ox, oy, oz, ai, oA, oB int32
	var dk, f1, f2, f3, oC, oD, oE, f4, f5, dl, dm, oF, f6, oG, y, f7 int32
	var bG, dn, oH, oI, oJ, oK, aj, oL, oM, oN, oO, f8, oP, oQ, f9, ga int32
	var gb, gc, cu, gd, bH, oR, oS, oT, oU, ad, oV, oW, do, ge, oX, oY int32
	var oZ, gf, o0, o1, gg, gh, gi, gj, cv, gk, bI, o2, o3, o4, o5, ak int32
	var o6, o7, o8, o9, gl, pa, pb, gm, gn, gp, gq, gr, pc, pd, gs, pe int32
	var aP, gt, pf, gu, gv, pg, ph, pi, gw, gx, gy, gz, pj, pk, al, pl int32
	var gA, pm, gB, pn, po, aQ, gC, gD, gE, F, gF, gG, gH, cw, t, gI int32
	var gJ, E, dp, gK, gL, pp, k, gM, pq, pr, gN, gO, gP, H, cx, gQ int32
	var bJ, ps, pt, pu, pv, ae, pw, px, py, pz, pA, gR, pB, pC, gS, gT int32
	var gU, cy, gV, bK, pD, pE, pF, pG, am, pH, pI, pJ, pK, gW, pL, pM int32
	var gX, gY, gZ, cz, g0, bL, pN, pO, pP, pQ, an, pR, pS, pT, pU, g1 int32
	var pV, pW, g2, g3, g4, cA, g5, bM, pX, pY, pZ, p0, ao, p1, p2, p3 int32
	var p4, g6, p5, p6, g7, g8, g9, p7, p8, ap, p9, ha, hb, hc, qa, qb int32
	var qc, hd, he, hf, hg, hh, hi, hj, hk, aq, dq, bN, qd, qe, qf, qg int32
	var aR, qh, hl, qi, qj, qk, hm, hn, dr, ds, ql, ho, qm, W, hp, bO int32
	var dt, qn, qo, qp, qq, ar, qr, qs, qt, qu, hq, qv, qw, hr, hs, ht int32
	var hu, hv, qx, qy, hw, qz, aS, qA, hx, hy, qB, qC, qD, hz, hA, hB int32
	var hC, du, dv, qE, hD, qF, g, hE, bP, dw, qG, qH, qI, qJ, as, qK int32
	var qL, qM, qN, hF, qO, qP, hG, hH, hI, hJ, hK, cB, bQ, qQ, qR, qS int32
	var qT, at, qU, qV, qW, qX, hL, qY, qZ, hM, hN, hO, hP, hQ, dx, bR int32
	var q0, q1, q2, q3, au, q4, q5, q6, q7, hR, q8, q9, hS, hT, hU, hV int32
	var hW, dy, bS, ra, rb, rc, rd, av, re, rf, rg, rh, hX, ri, rj, hY int32
	var hZ, h0, h1, h2, dz, bT, rk, rl, rm, rn, aw, ro, rp, rq, rr, h3 int32
	var rs, rt, h4, h5, h6, h7, h8, ru, rv, h9, rw, aT, rx, ia, ib, ry int32
	var rz, rA, ic, id, ie, ig, rB, rC, ax, rD, ih, rE, ii, rF, rG, bv int32
	var ij, ik, il, im, rH, rI, bw, in, io, ip, iq, rJ, rK, rL, ir, is int32
	var rM, rN, ay, rO, it, rP, iu, rQ, rR, bx, iv, iw, ix, rS, rT, by int32
	var iy, iz, iA, iB, rU, rV, rW, iC, iD, bz, bU, iE, rX, rY, rZ, iF int32
	var iG, iH, r0, r1, P, G, iI, cC, Q, iJ, iK, X, dA, iL, r2, r3 int32
	var af, r4, r5, iM, iN, r6, r7, aU, r8, iO, r9, sa, sb, iP, iQ, iR int32
	var iS, iT, iU, iV, iW, bV, sc, sd, se, sf, aV, sg, iX, sh, si, sj int32
	var iY, iZ, bW, i0, sk, sl, sm, sn, aW, so, i1, sp, sq, sr, i2, i3 int32
	var bX, i4, ss, st, su, sv, aX, sw, i5, sx, sy, sz, i6, i7, u, bY int32
	var sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP int32
	var sQ, sR, bA, dB, sS, sT, sU, i8, i9, sV, sW, az, sX, ja, sY, jb int32
	var sZ, s0, aY, jc, jd, s1, s2, s3, je, jf, jg, s4, s5, s6, jh, ji int32
	var l, s7, s8, aA, s9, jj, ta, jk, tb, tc, aZ, jl, jm, dC, td, te int32
	var tf, jn, jo, tg, th, aB, ti, jp, tj, jq, tk, tl, a0, jr, js, tm int32
	var tn, to, jt, ju, tp, tq, aC, tr, jv, ts, jw, tt, tu, a1, jx, jy int32
	var dD, tv, tw, tx, jz, jA, ty, tz, aD, tA, jB, tB, jC, tC, tD, a2 int32
	var jD, jE, tE, tF, tG, jF, jG, tH, tI, aE, tJ, jH, tK, jI, tL, tM int32
	var a3, jJ, jK, dE, tN, tO, tP, jL, jM, tQ, tR, aF, tS, jN, tT, jO int32
	var tU, tV, a4, jP, jQ, tW, tX, tY, jR, jS, jT, tZ, t0, t1, jU, jV int32
	var jW, dF, t2, jX, t3, f, bZ, jY, t4, t5, t6, t7, aG, t8, t9, ua int32
	var ub, jZ, uc, ud, j0, j1, j2, b0, j3, ue, uf, ug, uh, aH, ui, uj int32
	var uk, ul, j4, um, un, j5, j6, j7, b1, j8, uo, up, uq, ur, aI, us int32
	var ut, uu, uv, j9, uw, ux, ka, kb, kc, b2, kd, uy, uz, uA, uB, aJ int32
	var uC, uD, uE, uF, ke, uG, uH, kf, kg, kh, b3, ki, uI, uJ, uK, uL int32
	var aK, uM, uN, uO, uP, kj, uQ, uR, kk, kl, km, b4, kn, uS, uT, uU int32
	var uV, aL, uW, uX, uY, uZ, ko, u0, u1, kp, kq, kr, b5, ks, u2, u3 int32
	var u4, u5, aM, u6, u7, u8, u9, kt, va, vb, ku, kv, kw, b6, kx, vc int32
	var vd, ve, vf, aN, vg, vh, vi, vj, ky, vk, vl, kz, kA, kB, kC, vm int32
	var vn, vo, a5, vp, kD, vq, vr, vs, kE, kF, kG, kH, kI, vt, vu, vv int32
	var vw, b7, kJ, vx, vy, vz, vA, a6, vB, kK, vC, vD, vE, kL, kM, b8 int32
	var kN, vF, vG, vH, vI, a7, vJ, kO, vK, vL, vM, kP, kQ, kR, vN, vO int32
	var b9, cD, kS, kT, kU, kV, bB, kW, vP, vQ, vR, kX, kY, kZ, k0, k1 int32
	var k2, k3, k4, k5, k6, k7, k8, k9, Y, Z, aa, la, dG, dH, n, o int32
	var p, q, lb, J, R, S, T, U, V, lc, ld, z, A, B, C, D int32
	var le, lf, ca, cb, cc, cd, K, L, N, O, lg, lh, ce, cf, cg, v int32
	var w, x, li, lj, ch, ci, cj, h, i, j, lk, ll, r, s, lm, vS int32
	var vT, vU, dI, dJ, ln, lo, c, d, e, vV, lp, vW, vX, dK, lq, cE int32
	var vY, lr, ls, vZ, v0, v1, v2, ag, v3, v4, lt, dL, dM int32
	var v5, v6 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lD, oA, oL, oV, o6, pf, pw, px, pH, pR, p1, p9, qh, qr, qA, qK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qU, q4, re, ro, rx, r8, sg, so, sw, t8, ui, us, uC, uM, uW, u6
	_, _, _, _ = vg, vp, vB, vJ
	lu = m.G0
	b = lu - 256
	m.G0 = b
	lv = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[132])))
	if dN == 0 {
		goto bn
	}
	if dN != l0 {
		goto bo
	}
	dL = 0
	dM = b
p:
	m.G0 = dM + 256
	return dL
bn:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dO + 1
bp:
	dP = m.G1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[132]))) = l0
	ck = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[133]))) = ck
	cF = 0
	if ck != 0 {
		goto bq
	}
	c = b
	d = cF
	e = 1
a:
	vV = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[132])))
	if lp == 0 {
		goto br
	}
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[133])))
	if d^1|base.B2i32(vX == 0) != 0 {
		cE = lp
		goto bs
	}
	dK = m.G1
	Fn8161(m, dK+8250, e, dK+1010)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[132])))
	if lq == 0 {
		ag = c
		goto k
	}
	cE = lq
bs:
	vY = m.G1
	*(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[132]))) = 0
	lr = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < lr {
		ag = c
		goto k
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ls
	if ls != 0 {
		ag = c
		goto k
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	ag = c
k:
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[132])))
	if v4 != 0 {
		goto bt
	}
	lt = -1
bu:
	dL = lt
	dM = ag
	goto p
bo:
	lw = m.G1
	lx = m.G6
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	m.Env.PyErr_SetString(m, ly, lw+100103)
	a = m.M
	dL = -1
	dM = b
	goto p
bq:
	dQ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dQ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dQ + 1
bv:
	dR = m.G1
	dS = m.Env.PyImport_AddModuleRef(m, dR+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[134]))) = dS
	if dS == 0 {
		c = b
		d = cF
		e = 1
		goto a
	}
	dT = m.G1
	dU = m.Env.PyImport_AddModuleRef(m, dT+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[135]))) = dU
	if dU == 0 {
		c = b
		d = cF
		e = 1
		goto a
	}
	dV = 0
	cG = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[132])))
	lA = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[134])))
	lB = m.Env.PyObject_SetAttrString(m, lz, cG+88284, lA)
	a = m.M
	if !(dV <= lB) {
		c = b
		d = dV
		e = 1
		goto a
	}
	lC = m.G7
	cH = *(*int32)(unsafe.Add(a, uint32(lC)))
	if cH&-65536 == 51314688 {
		goto bw
	}
	dW = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cH) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cH)>>(uint(dW)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cI + 8255
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cI + 57881
	dX = b + 48
	lD = m.Env.PyOS_snprintf(m, dX, int32(200), cI+79303, b+dW)
	a = m.M
	dY = 1
	cJ = 0
	lE = m.Env.PyErr_WarnEx(m, cJ, dX, dY)
	a = m.M
	if lE < cJ {
		c = b
		d = cJ
		e = dY
		goto a
	}
bw:
	dZ = 0
	lF = m.G1
	d0 = m.Env.PyTuple_New(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[136]))) = d0
	if d0 == 0 {
		c = b
		d = dZ
		e = 1
		goto a
	}
	d1 = 0
	d2 = m.G1
	d3 = m.Env.PyBytes_FromStringAndSize(m, d2+107136, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[137]))) = d3
	if d3 == 0 {
		c = b
		d = d1
		e = 1
		goto a
	}
	d4 = 0
	d5 = m.G1
	d6 = m.Env.PyUnicode_FromStringAndSize(m, d5+107136, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[138]))) = d6
	if d6 == 0 {
		c = b
		d = d4
		e = 1
		goto a
	}
	cK = 0
	I = m.Env.PyBytes_FromStringAndSize(m, cK, int32(5905))
	a = m.M
	if I == cK {
		c = b
		d = cK
		e = 1
		goto a
	}
	bC = I + 16
	d7 = 0
	d8 = d7
	cL = d7
bx:
	lG = m.G1
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(lG+452272+cL))))
	a8 = d8
	cl = lH | 65280
	aO = cL + 1
by:
	if cl&1 == 0 {
		goto bz
	}
	lI = m.G1
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(lI+452272+aO))))
	*(*uint8)(unsafe.Add(a, uint32(bC+a8))) = uint8(lJ)
	d9 = 1
	cn = a8 + d9
	co = aO + d9
bA:
	if 5905 <= uint32(cn) {
		goto bB
	}
	if cl&512 == 0 {
		d8 = cn
		cL = co
		goto bx
	}
	a8 = cn
	cl = int32(uint32(cl) >> 1)
	aO = co
	goto by
bB:
	if co != 4417 {
		goto bC
	}
	cQ = 0
	cR = cQ
	cp = cQ
	cS = cQ
bD:
	lN = m.G1
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(lN+450576+cp))))
	ed = lO & 63
	ee = 0
	cq = m.Env.PyUnicode_DecodeUTF8(m, bC+cR, ed, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cq
	if cq == ee {
		cr = cq
		goto q
	}
	if uint32(cS) < 21 {
		cr = cq
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cr = lP
q:
	if cr != 0 {
		goto bE
	}
	ef = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ef {
		goto r
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	c = b
	d = 0
	e = 1
	goto a
bz:
	ea = aO + 2
	lK = m.G1
	eb = lK + 452272 + aO
	ec = int32(*(*int8)(unsafe.Add(a, uint32(eb))))
	cM = ec & 255
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(eb+1))))
	if ec <= -1 {
		goto bF
	}
	cN = ea
	cm = bD
	cO = cM
s:
	cP = cm + 3
	if cP == 0 {
		goto bG
	}
	base.MemoryCopy(m, bC+a8, bC+(a8-(cO+cm))+-3, cP)
bG:
	cn = cP + a8
	co = cN
	goto bA
bF:
	if !(base.I32_extend8_s(bD) < 0) {
		cN = ea
		cm = bD & 31
		cO = bD<<2&384 + cM
		goto s
	}
	lL = m.G1
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(lL+452272+aO+2))))
	cN = aO + 3
	cm = lM
	cO = bD<<7&16256 + cM
	goto s
bC:
	vS = m.G1
	vT = m.G6
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	m.Env.PyErr_SetString(m, vU, vS+77807)
	a = m.M
	dI = 1
	dJ = 0
	ln = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ln {
		c = b
		d = dJ
		e = dI
		goto a
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lo
	if lo != 0 {
		c = b
		d = dJ
		e = dI
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = b
	d = dJ
	e = dI
	goto a
bH:
	cT = eh
	cs = -168
bI:
	ej = m.G1
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(ej+452096+cs+168))))
	ek = lR & 511
	el = m.Env.PyBytes_FromStringAndSize(m, bC+cT, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej+978452+cs+2112))) = el
	if el != 0 {
		goto bJ
	}
	cU = 1
	cV = 0
	em = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < em {
		c = b
		d = cV
		e = cU
		goto a
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = en
	if en != 0 {
		c = b
		d = cV
		e = cU
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = b
	d = cV
	e = cU
	goto a
bE:
	lQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(lQ+978452+cp+428))) = cr
	eh = cR + ed
	ei = cS + 1
	if ei != 379 {
		cR = eh
		cp = cp + 4
		cS = ei
		goto bD
	}
	goto bH
bK:
	ep = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ep {
		goto t
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eq
	if eq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	cW = 428
bL:
	ab = 1
	ac = 0
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS+978452+cW)))
	lU = m.Env.PyObject_Hash(m, lT)
	a = m.M
	if lU == -1 {
		c = b
		d = ac
		e = ab
		goto a
	}
	er = cW + 4
	if er != 2112 {
		cW = er
		goto bL
	}
	lV = m.G1
	es = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[139]))) = es
	if es == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lW = m.G1
	et = m.Env.PyFloat_FromDouble(m, float64(0.999))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[140]))) = et
	if et == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lX = m.G1
	eu = m.Env.PyLong_FromLongLong(m, int64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[141]))) = eu
	if eu == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lY = m.G1
	ev = m.Env.PyLong_FromLongLong(m, int64(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[142]))) = ev
	if ev == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lZ = m.G1
	ew = m.Env.PyLong_FromLongLong(m, int64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[143]))) = ew
	if ew == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	l1 = m.G1
	ex = m.Env.PyLong_FromLongLong(m, int64(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[144]))) = ex
	if ex == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	l2 = m.G1
	ey = m.Env.PyLong_FromLongLong(m, int64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[145]))) = ey
	if ey == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	l3 = m.G1
	ez = m.Env.PyLong_FromLongLong(m, int64(4294967295))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[146]))) = ez
	if ez == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	l4 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	eA = 1
	bE = m.Env.PyTuple_Pack(m, eA, b)
	a = m.M
	if bE == 0 {
		goto bM
	}
	eB = m.G1
	eC = Fn8129(m, 0, eB+838048, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[147]))) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eD {
		cX = eC
		goto bN
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eE
	if eE != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bO:
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[147])))
	cX = l6
bN:
	if cX != 0 {
		eF = cX
		goto u
	}
bM:
	l7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l7 == 0 {
		goto bP
	}
	c = b
	d = eA
	e = 1
	goto a
bJ:
	eo = cs + 4
	if eo != 0 {
		cT = cT + ek
		cs = eo
		goto bI
	}
	goto bK
u:
	eG = m.G1
	eH = 0
	eI = Fn8129(m, eF, eG+838136, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[148]))) = eI
	if eI == eH {
		goto bQ
	}
	eJ = m.G1
	eK = 0
	eL = Fn8129(m, eK, eJ+838156, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[149]))) = eL
	if eL != 0 {
		goto bR
	}
bQ:
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma != 0 {
		goto b
	}
bR:
	mb = m.Env.PyErr_Occurred(m)
	a = m.M
	if mb != 0 {
		goto b
	}
	mc = m.Env.PyErr_Occurred(m)
	a = m.M
	if mc != 0 {
		goto b
	}
	md = m.Env.PyErr_Occurred(m)
	a = m.M
	if md != 0 {
		goto b
	}
	cY = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[147])))
	eM = Fn8129(m, me, cY+838736, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[150]))) = eM
	if eM != 0 {
		goto bS
	}
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf != 0 {
		goto b
	}
bS:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[151])))
	if mh == 0 {
		goto bT
	}
	cZ = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[132])))
	mj = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[152])))
	mk = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[153])))
	ml = m.Env.PyObject_SetAttr(m, mi, mj, mk)
	a = m.M
	if ml < 0 {
		goto b
	}
bT:
	c0 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c0 == 0 {
		goto b
	}
	mm = m.G1
	mn = m.Env.PyDict_GetItemString(m, c0, mm+8255)
	a = m.M
	if mn != 0 {
		goto bU
	}
	eN = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[132])))
	mp = m.Env.PyDict_SetItemString(m, c0, eN+8255, mo)
	a = m.M
	if mp < 0 {
		goto b
	}
bU:
	mq = Fn8130(m)
	a = m.M
	if mq < 0 {
		goto b
	}
	mr = Fn8131(m)
	a = m.M
	if mr < 0 {
		goto b
	}
	ms = Fn8132(m)
	a = m.M
	if ms < 0 {
		goto b
	}
	mt = Fn8133(m)
	a = m.M
	if mt < 0 {
		goto b
	}
	mu = Fn8134(m)
	a = m.M
	if mu < 0 {
		goto b
	}
	mv = Fn8135(m)
	a = m.M
	if mv < 0 {
		goto b
	}
	mw = Fn8136(m)
	a = m.M
	if mw < 0 {
		goto b
	}
	mx = Fn8137(m)
	a = m.M
	if mx < 0 {
		goto b
	}
	my = Fn8138(m)
	a = m.M
	if my < 0 {
		goto b
	}
	mz = Fn8139(m)
	a = m.M
	if mz < 0 {
		goto b
	}
	mA = Fn8140(m)
	a = m.M
	if mA < 0 {
		goto b
	}
	mB = Fn8141(m)
	a = m.M
	if mB < 0 {
		goto b
	}
	mC = Fn8142(m)
	a = m.M
	if mC < 0 {
		goto b
	}
	mD = Fn8143(m)
	a = m.M
	if mD < 0 {
		goto b
	}
	mE = Fn8144(m)
	a = m.M
	if mE < 0 {
		goto b
	}
	mF = Fn8145(m)
	a = m.M
	if mF < 0 {
		goto b
	}
	mG = Fn8146(m)
	a = m.M
	if mG < 0 {
		goto b
	}
	mH = Fn8147(m)
	a = m.M
	if mH < 0 {
		goto b
	}
	mI = Fn8148(m)
	a = m.M
	if mI < 0 {
		goto b
	}
	mJ = Fn8149(m)
	a = m.M
	if mJ < 0 {
		goto b
	}
	mK = Fn8150(m)
	a = m.M
	if mK < 0 {
		goto b
	}
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[154])))
	eO = 0
	a9 = Fn8151(m, mM, eO, eO)
	a = m.M
	if a9 != 0 {
		goto bV
	}
	r = b
	s = 13
e:
	c = r
	d = 1
	e = s
	goto a
bP:
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[147])))
	eF = l9
	goto u
b:
	lm = 1
	c = b
	d = lm
	e = lm
	goto a
bV:
	eP = 0
	eQ = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[133])))
	mO = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[154])))
	mP = m.Env.PyDict_SetItem(m, mN, mO, a9)
	a = m.M
	if eP <= mP {
		goto bW
	}
	n = a9
	o = 13
	p = eP
	q = 0
d:
	lb = 0
	J = n
	R = o
	S = p
	T = lb
	U = lb
	V = q
h:
	lc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lc {
		goto v
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ld
	if ld != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if T == 0 {
		ca = R
		cb = S
		cc = U
		cd = V
		goto l
	}
	z = R
	A = S
	B = T
	C = U
	D = V
g:
	le = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < le {
		ca = z
		cb = A
		cc = C
		cd = D
		goto l
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lf
	if lf != 0 {
		ca = z
		cb = A
		cc = C
		cd = D
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ca = z
	cb = A
	cc = C
	cd = D
l:
	if cc == 0 {
		ce = ca
		cf = cb
		cg = cd
		goto m
	}
	K = ca
	L = cb
	N = cc
	O = cd
i:
	lg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lg {
		ce = K
		cf = L
		cg = O
		goto m
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lh
	if lh != 0 {
		ce = K
		cf = L
		cg = O
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ce = K
	cf = L
	cg = O
m:
	if cg == 0 {
		ch = b
		ci = ce
		cj = cf
		goto n
	}
	v = ce
	w = cf
	x = cg
f:
	li = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < li {
		ch = b
		ci = v
		cj = w
		goto n
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lj
	if lj != 0 {
		ch = b
		ci = v
		cj = w
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ch = b
	ci = v
	cj = w
n:
	if cj == 0 {
		r = ch
		s = ci
		goto e
	}
	h = ch
	i = ci
	j = cj
c:
	lk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lk {
		r = h
		s = i
		goto e
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ll
	if ll != 0 {
		r = h
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = h
	s = i
	goto e
w:
	r = b
	s = 35
	goto e
bW:
	eR = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eR {
		goto x
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eS
	if eS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
x:
	c1 = 0
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[155])))
	ba = Fn8151(m, mR, c1, c1)
	a = m.M
	if ba == 0 {
		r = b
		s = 14
		goto e
	}
	eT = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[133])))
	mT = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[155])))
	mU = m.Env.PyDict_SetItem(m, mS, mT, ba)
	a = m.M
	if !(0 <= mU) {
		n = ba
		o = 14
		p = c1
		q = 0
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eU {
		goto y
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eV
	if eV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
y:
	c2 = 0
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[156])))
	bb = Fn8151(m, mW, c2, c2)
	a = m.M
	if bb == 0 {
		r = b
		s = 15
		goto e
	}
	eW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[133])))
	mY = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[156])))
	mZ = m.Env.PyDict_SetItem(m, mX, mY, bb)
	a = m.M
	if !(0 <= mZ) {
		n = bb
		o = 15
		p = c2
		q = 0
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eX {
		goto z
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eY
	if eY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	c3 = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[157])))
	bc = Fn8151(m, m1, c3, c3)
	a = m.M
	if bc == 0 {
		r = b
		s = 16
		goto e
	}
	eZ = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[133])))
	m3 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[157])))
	m4 = m.Env.PyDict_SetItem(m, m2, m3, bc)
	a = m.M
	if !(0 <= m4) {
		n = bc
		o = 16
		p = c3
		q = 0
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e0 {
		goto A
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e1
	if e1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	c4 = 0
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[158])))
	bd = Fn8151(m, m6, c4, c4)
	a = m.M
	if bd == 0 {
		r = b
		s = 17
		goto e
	}
	e2 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[133])))
	m8 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[158])))
	m9 = m.Env.PyDict_SetItem(m, m7, m8, bd)
	a = m.M
	if !(0 <= m9) {
		n = bd
		o = 17
		p = c4
		q = 0
		goto d
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e3 {
		goto B
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e4
	if e4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
B:
	c5 = 0
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[159])))
	be = Fn8151(m, nb, c5, c5)
	a = m.M
	if be == 0 {
		r = b
		s = 18
		goto e
	}
	e5 = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[133])))
	nd = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[159])))
	ne = m.Env.PyDict_SetItem(m, nc, nd, be)
	a = m.M
	if !(0 <= ne) {
		n = be
		o = 18
		p = c5
		q = 0
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e6 {
		goto C
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e7
	if e7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
C:
	c6 = 0
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[160])))
	bf = Fn8151(m, ng, c6, c6)
	a = m.M
	if bf == 0 {
		r = b
		s = 19
		goto e
	}
	e8 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[133])))
	ni = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[160])))
	nj = m.Env.PyDict_SetItem(m, nh, ni, bf)
	a = m.M
	if !(0 <= nj) {
		n = bf
		o = 19
		p = c6
		q = 0
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e9 {
		goto D
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fa
	if fa != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
D:
	c7 = 0
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[161])))
	bg = Fn8151(m, nl, c7, c7)
	a = m.M
	if bg == 0 {
		r = b
		s = 20
		goto e
	}
	fb = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[133])))
	nn = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[161])))
	no = m.Env.PyDict_SetItem(m, nm, nn, bg)
	a = m.M
	if !(0 <= no) {
		n = bg
		o = 20
		p = c7
		q = 0
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fc {
		goto E
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fd
	if fd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
E:
	c8 = 0
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[162])))
	bh = Fn8151(m, nq, c8, c8)
	a = m.M
	if bh == 0 {
		r = b
		s = 21
		goto e
	}
	fe = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[133])))
	ns = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[162])))
	nt = m.Env.PyDict_SetItem(m, nr, ns, bh)
	a = m.M
	if !(0 <= nt) {
		n = bh
		o = 21
		p = c8
		q = 0
		goto d
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ff {
		goto F
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fg
	if fg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
F:
	c9 = 0
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[163])))
	bi = Fn8151(m, nv, c9, c9)
	a = m.M
	if bi == 0 {
		r = b
		s = 22
		goto e
	}
	fh = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[133])))
	nx = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[163])))
	ny = m.Env.PyDict_SetItem(m, nw, nx, bi)
	a = m.M
	if !(0 <= ny) {
		n = bi
		o = 22
		p = c9
		q = 0
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fi {
		goto G
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fj
	if fj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
G:
	ct = m.G1
	v5 = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v5
	nz = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[167])))
	bj = Fn8151(m, nB, b+48, 4)
	a = m.M
	if bj == 0 {
		r = b
		s = 24
		goto e
	}
	da = m.G1
	v6 = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v6
	nC = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nD
	db = 0
bX:
	fk = *(*int32)(unsafe.Add(a, uint32(b+48+db)))
	bk = Fn8152(m, bj, fk)
	a = m.M
	if bk == 0 {
		goto H
	}
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[133])))
	nG = m.Env.PyDict_SetItem(m, nF, fk, bk)
	a = m.M
	if nG < 0 {
		goto H
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fl {
		goto I
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fm
	if fm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
I:
	fn = db + 4
	if fn != 16 {
		db = fn
		goto bX
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fo {
		goto J
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fp
	if fp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
J:
	dc = 0
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[168])))
	bl = Fn8151(m, nI, dc, dc)
	a = m.M
	if bl != 0 {
		goto bY
	}
	r = b
	s = 26
	goto e
o:
	n = y
	o = dG
	p = dH
	q = 0
	goto d
j:
	la = 0
	z = Y
	A = la
	B = Z
	C = aa
	D = la
	goto g
K:
	Y = k8
	Z = k9
	aa = 0
	goto j
L:
	J = k3
	R = k4
	S = k5
	T = k6
	U = 0
	V = k7
	goto h
M:
	k3 = kZ
	k4 = k0
	k5 = k1
	k6 = k2
	k7 = 0
	goto L
H:
	kZ = bj
	k0 = 24
	k1 = 0
	k2 = bk
	goto M
bY:
	fq = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[133])))
	nK = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[168])))
	nL = m.Env.PyDict_SetItem(m, nJ, nK, bl)
	a = m.M
	if !(0 <= nL) {
		n = bl
		o = 26
		p = dc
		q = 0
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fr {
		goto N
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fs
	if fs != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
N:
	dd = 0
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[169])))
	bm = Fn8151(m, nN, dd, dd)
	a = m.M
	if bm == 0 {
		r = b
		s = 27
		goto e
	}
	ft = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[133])))
	nP = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[169])))
	nQ = m.Env.PyDict_SetItem(m, nO, nP, bm)
	a = m.M
	if !(0 <= nQ) {
		n = bm
		o = 27
		p = dd
		q = 0
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fu {
		goto O
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fv
	if fv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
O:
	de = 0
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[170])))
	bn = Fn8151(m, nS, de, de)
	a = m.M
	if bn == 0 {
		r = b
		s = 28
		goto e
	}
	fw = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[133])))
	nU = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[169])))
	nV = m.Env.PyDict_SetItem(m, nT, nU, bn)
	a = m.M
	if !(0 <= nV) {
		n = bn
		o = 28
		p = de
		q = 0
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fx {
		goto P
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fy
	if fy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
P:
	df = 0
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[171])))
	bo = Fn8151(m, nX, df, df)
	a = m.M
	if bo == 0 {
		r = b
		s = 29
		goto e
	}
	fz = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[133])))
	nZ = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[169])))
	n0 = m.Env.PyDict_SetItem(m, nY, nZ, bo)
	a = m.M
	if !(0 <= n0) {
		n = bo
		o = 29
		p = df
		q = 0
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fA {
		goto Q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fB
	if fB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
Q:
	dg = 0
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[172])))
	bp = Fn8151(m, n2, dg, dg)
	a = m.M
	if bp == 0 {
		r = b
		s = 30
		goto e
	}
	fC = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[133])))
	n4 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[169])))
	n5 = m.Env.PyDict_SetItem(m, n3, n4, bp)
	a = m.M
	if !(0 <= n5) {
		n = bp
		o = 30
		p = dg
		q = 0
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fD {
		goto R
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fE
	if fE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
R:
	dh = 0
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[173])))
	bq = Fn8151(m, n7, dh, dh)
	a = m.M
	if bq == 0 {
		r = b
		s = 31
		goto e
	}
	fF = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[133])))
	n9 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[173])))
	oa = m.Env.PyDict_SetItem(m, n8, n9, bq)
	a = m.M
	if !(0 <= oa) {
		n = bq
		o = 31
		p = dh
		q = 0
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fG {
		goto S
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fH
	if fH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
S:
	di = 0
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[174])))
	br = Fn8151(m, oc, di, di)
	a = m.M
	if br == 0 {
		r = b
		s = 32
		goto e
	}
	fI = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[133])))
	oe = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[174])))
	of = m.Env.PyDict_SetItem(m, od, oe, br)
	a = m.M
	if !(0 <= of) {
		n = br
		o = 32
		p = di
		q = 0
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fJ {
		goto T
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fK
	if fK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
T:
	dj = 0
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[175])))
	bs = Fn8151(m, oh, dj, dj)
	a = m.M
	if bs == 0 {
		r = b
		s = 33
		goto e
	}
	fL = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[133])))
	oj = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[176])))
	ok = m.Env.PyDict_SetItem(m, oi, oj, bs)
	a = m.M
	if !(0 <= ok) {
		n = bs
		o = 33
		p = dj
		q = 0
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fM {
		goto U
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fN
	if fN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
U:
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[160])))
	ah = Fn8153(m, om)
	a = m.M
	if ah == 0 {
		goto w
	}
	on = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[177])))
	oo = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if fP == 0 {
		goto bZ
	}
	op = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, ah, fO)
	a = m.M
	bt = op
b0:
	if bt != 0 {
		goto b1
	}
	fQ = 0
	K = 35
	L = fQ
	N = ah
	O = fQ
	goto i
bZ:
	oq = m.Env.PyObject_GetAttr(m, ah, fO)
	a = m.M
	bt = oq
	goto b0
b1:
	fR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fR {
		goto V
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fS
	if fS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fT
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = os
	bu = Fn8154(m, bt, b+52, -2147483647, fT)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fU {
		goto W
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fV
	if fV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
W:
	if bu == 0 {
		goto w
	}
	fW = 0
	fX = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[133])))
	ou = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[179])))
	ov = m.Env.PyDict_SetItem(m, ot, ou, bu)
	a = m.M
	if !(fW <= ov) {
		n = bu
		o = 35
		p = fW
		q = 0
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fY {
		goto X
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fZ
	if fZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
X:
	bF = m.G1
	f0 = 0
	ow = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[180])))
	ox = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[181])))
	oy = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[133])))
	oz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[182])))
	ai = Fn8155(m, bF+837600, f0, ow, f0, ox, oy, oz)
	a = m.M
	if ai == 0 {
		r = b
		s = 38
		goto e
	}
	oA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	oB = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = dk
	f1 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < f1 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = f1 + 1
b2:
	f2 = 0
	f3 = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[133])))
	oD = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[180])))
	oE = m.Env.PyDict_SetItem(m, oC, oD, ai)
	a = m.M
	if !(f2 <= oE) {
		n = ai
		o = 38
		p = f2
		q = 0
		goto d
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f4 {
		goto Y
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f5
	if f5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	dl = 0
	dm = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[136])))
	f6 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[184])))
	oG = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[181])))
	y = Fn8156(m, dl, oF, f6, f6, oG, dl)
	a = m.M
	if y == 0 {
		r = b
		s = 43
		goto e
	}
	f7 = 44
	bG = m.G1
	dn = 0
	oH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[185])))
	oI = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[181])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[133])))
	oK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[186])))
	aj = Fn8155(m, bG+837616, dn, oH, dn, oI, oJ, oK)
	a = m.M
	if aj == dn {
		dG = f7
		dH = dl
		goto o
	}
	oL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	oM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	oN = m.G9
	oO = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[187])))
	if oM != oN {
		goto b3
	}
	oP = m.Env.PyDict_SetItem(m, y, f8, aj)
	a = m.M
	f9 = oP
b4:
	ga = 0
	if f9 < ga {
		n = y
		o = f7
		p = ga
		q = aj
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gb {
		goto Z
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gc
	if gc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Z:
	cu = 0
	gd = 47
	bH = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[188])))
	oS = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[181])))
	oT = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[133])))
	oU = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[189])))
	ad = Fn8155(m, bH+837632, cu, oR, cu, oS, oT, oU)
	a = m.M
	if ad == cu {
		dG = gd
		dH = cu
		goto o
	}
	oV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	oW = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = do
	ge = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ge {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = ge + 1
b5:
	oX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	oY = m.G9
	oZ = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[191])))
	if oX != oY {
		goto b6
	}
	o0 = m.Env.PyDict_SetItem(m, y, gf, ad)
	a = m.M
	gg = o0
b7:
	gh = 0
	if gg < gh {
		n = y
		o = gd
		p = gh
		q = ad
		goto d
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gi {
		goto aa
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gj
	if gj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aa:
	cv = 0
	gk = 63
	bI = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[192])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[181])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[133])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[193])))
	ak = Fn8155(m, bI+837648, cv, o2, cv, o3, o4, o5)
	a = m.M
	if ak == cv {
		dG = gk
		dH = cv
		goto o
	}
	o6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	o7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	o8 = m.G9
	o9 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[194])))
	if o7 != o8 {
		goto b8
	}
	pa = m.Env.PyDict_SetItem(m, y, gl, ak)
	a = m.M
	gm = pa
b9:
	gn = 0
	if gm < gn {
		n = y
		o = gk
		p = gn
		q = ak
		goto d
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gp {
		goto ab
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gq
	if gq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ab:
	gr = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[136])))
	pd = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[184])))
	gs = 43
	pe = m.G8
	aP = Fn8157(m, pe, pd, pc, y)
	a = m.M
	if aP != 0 {
		goto ca
	}
	gt = 0
	n = y
	o = gs
	p = gt
	q = gt
	goto d
b3:
	oQ = m.Env.PyObject_SetItem(m, y, f8, aj)
	a = m.M
	f9 = oQ
	goto b4
b6:
	o1 = m.Env.PyObject_SetItem(m, y, gf, ad)
	a = m.M
	gg = o1
	goto b7
b8:
	pb = m.Env.PyObject_SetItem(m, y, gl, ak)
	a = m.M
	gm = pb
	goto b9
ca:
	pf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	gu = 0
	gv = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[133])))
	ph = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[184])))
	pi = m.Env.PyDict_SetItem(m, pg, ph, aP)
	a = m.M
	if pi < gu {
		n = y
		o = gs
		p = gu
		q = aP
		goto d
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gw {
		goto ac
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gx
	if gx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ac:
	gy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gy {
		goto ad
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gz
	if gz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[154])))
	al = Fn8153(m, pk)
	a = m.M
	if al == 0 {
		r = b
		s = 67
		goto e
	}
	pl = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[195])))
	pm = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if gB == 0 {
		goto cb
	}
	pn = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, al, gA)
	a = m.M
	aQ = pn
cc:
	if aQ != 0 {
		goto cd
	}
	gC = 0
	n = al
	o = 67
	p = gC
	q = gC
	goto d
cb:
	po = m.Env.PyObject_GetAttr(m, al, gA)
	a = m.M
	aQ = po
	goto cc
cd:
	gD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gD {
		goto ae
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gE
	if gE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	F = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if F == 0 {
		v = 67
		w = 0
		x = aQ
		goto f
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gF {
		goto af
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gG
	if gG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
af:
	gH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gH {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gH + 1
ce:
	cw = 67
	t = Fn8158(m, F)
	a = m.M
	if t == 0 {
		n = F
		o = cw
		p = 0
		q = F
		goto d
	}
	gI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gI {
		goto ag
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gJ
	if gJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ag:
	E = Fn8159(m, t)
	a = m.M
	if E == 0 {
		kZ = F
		k0 = cw
		k1 = 0
		k2 = t
		goto M
	}
	dp = 0
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[196])))
	pp = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[181])))
	k = Fn8156(m, E, t, gL, gL, pp, dp)
	a = m.M
	if k == dp {
		k3 = F
		k4 = cw
		k5 = dp
		k6 = t
		k7 = E
		goto L
	}
	if t == F {
		goto cf
	}
	gM = 0
	pq = m.G1
	pr = m.Env.PyDict_SetItemString(m, k, pq+88616, F)
	a = m.M
	if pr < gM {
		J = F
		R = cw
		S = gM
		T = t
		U = k
		V = E
		goto h
	}
cf:
	gN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gN {
		goto ah
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gO
	if gO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	gP = 0
	H = m.Env.PyList_New(m, gP)
	a = m.M
	if H == 0 {
		z = 67
		A = gP
		B = t
		C = k
		D = E
		goto g
	}
	cx = 0
	gQ = 68
	bJ = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[197])))
	pt = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[181])))
	pu = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[133])))
	pv = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[198])))
	ae = Fn8155(m, bJ+837664, cx, ps, cx, pt, pu, pv)
	a = m.M
	if ae == cx {
		J = H
		R = gQ
		S = cx
		T = t
		U = k
		V = E
		goto h
	}
	pw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	px = m.Env.PyList_Append(m, H, ae)
	a = m.M
	py = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pz = m.G9
	pA = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[187])))
	if py != pz {
		goto cg
	}
	pB = m.Env.PyDict_SetItem(m, k, gR, ae)
	a = m.M
	gS = pB
ch:
	if 0 <= gS {
		goto ci
	}
	J = H
	R = gQ
	S = ae
	T = t
	U = k
	V = E
	goto h
cg:
	pC = m.Env.PyObject_SetItem(m, k, gR, ae)
	a = m.M
	gS = pC
	goto ch
ci:
	gT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gT {
		goto ai
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gU
	if gU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ai:
	cy = 0
	gV = 73
	bK = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[199])))
	pE = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[181])))
	pF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[133])))
	pG = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[200])))
	am = Fn8155(m, bK+837680, cy, pD, cy, pE, pF, pG)
	a = m.M
	if am == cy {
		J = H
		R = gV
		S = cy
		T = t
		U = k
		V = E
		goto h
	}
	pH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	pI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pJ = m.G9
	pK = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[201])))
	if pI != pJ {
		goto cj
	}
	pL = m.Env.PyDict_SetItem(m, k, gW, am)
	a = m.M
	gX = pL
ck:
	if 0 <= gX {
		goto cl
	}
	J = H
	R = gV
	S = am
	T = t
	U = k
	V = E
	goto h
cj:
	pM = m.Env.PyObject_SetItem(m, k, gW, am)
	a = m.M
	gX = pM
	goto ck
cl:
	gY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gY {
		goto aj
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gZ
	if gZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aj:
	cz = 0
	g0 = 77
	bL = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[202])))
	pO = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[181])))
	pP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[133])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[203])))
	an = Fn8155(m, bL+837696, cz, pN, cz, pO, pP, pQ)
	a = m.M
	if an == cz {
		J = H
		R = g0
		S = cz
		T = t
		U = k
		V = E
		goto h
	}
	pR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	pS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pT = m.G9
	pU = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[204])))
	if pS != pT {
		goto cm
	}
	pV = m.Env.PyDict_SetItem(m, k, g1, an)
	a = m.M
	g2 = pV
cn:
	if 0 <= g2 {
		goto co
	}
	J = H
	R = g0
	S = an
	T = t
	U = k
	V = E
	goto h
cm:
	pW = m.Env.PyObject_SetItem(m, k, g1, an)
	a = m.M
	g2 = pW
	goto cn
co:
	g3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g3 {
		goto ak
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g4
	if g4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ak:
	cA = 0
	g5 = 80
	bM = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[205])))
	pY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[181])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[133])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[206])))
	ao = Fn8155(m, bM+837712, cA, pX, cA, pY, pZ, p0)
	a = m.M
	if ao == cA {
		J = H
		R = g5
		S = cA
		T = t
		U = k
		V = E
		goto h
	}
	p1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	p3 = m.G9
	p4 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[207])))
	if p2 != p3 {
		goto cp
	}
	p5 = m.Env.PyDict_SetItem(m, k, g6, ao)
	a = m.M
	g7 = p5
cq:
	if 0 <= g7 {
		goto cr
	}
	J = H
	R = g5
	S = ao
	T = t
	U = k
	V = E
	goto h
cp:
	p6 = m.Env.PyObject_SetItem(m, k, g6, ao)
	a = m.M
	g7 = p6
	goto cq
cr:
	g8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g8 {
		goto al
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g9
	if g9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
al:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[196])))
	ap = Fn8157(m, E, p8, t, k)
	a = m.M
	if ap == 0 {
		J = H
		R = 67
		S = 0
		T = t
		U = k
		V = E
		goto h
	}
	p9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	Fn8160(m, H, ap)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ha {
		goto am
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hb
	if hb != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	hc = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[133])))
	qb = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[196])))
	qc = m.Env.PyDict_SetItem(m, qa, qb, ap)
	a = m.M
	if !(0 <= qc) {
		z = 67
		A = ap
		B = t
		C = k
		D = E
		goto g
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hd {
		goto an
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = he
	if he != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	hf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hf {
		goto ao
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hg
	if hg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	hh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hh {
		goto ap
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hi
	if hi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	hj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hj {
		goto aq
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hk
	if hk != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	aq = 1
	dq = 0
	bN = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[208])))
	qe = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[181])))
	qf = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[133])))
	qg = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[209])))
	aR = Fn8155(m, bN+837728, dq, qd, dq, qe, qf, qg)
	a = m.M
	if aR == 0 {
		c = b
		d = aq
		e = 90
		goto a
	}
	qh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	hl = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[133])))
	qj = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[208])))
	qk = m.Env.PyDict_SetItem(m, qi, qj, aR)
	a = m.M
	if !(0 <= qk) {
		Y = 90
		Z = aR
		aa = dq
		goto j
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hm {
		goto ar
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hn
	if hn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ar:
	dr = 0
	ds = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[136])))
	ho = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[210])))
	qm = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[181])))
	W = Fn8156(m, dr, ql, ho, ho, qm, dr)
	a = m.M
	if W == 0 {
		c = b
		d = aq
		e = 100
		goto a
	}
	hp = 101
	bO = m.G1
	dt = 0
	qn = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[211])))
	qo = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[181])))
	qp = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[133])))
	qq = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[212])))
	ar = Fn8155(m, bO+837744, dt, qn, dt, qo, qp, qq)
	a = m.M
	if ar == dt {
		Y = hp
		Z = W
		aa = dr
		goto j
	}
	qr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	qs = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qt = m.G9
	qu = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[187])))
	if qs != qt {
		goto cs
	}
	qv = m.Env.PyDict_SetItem(m, W, hq, ar)
	a = m.M
	hr = qv
ct:
	hs = 0
	if hs <= hr {
		goto cu
	}
	z = hp
	A = 0
	B = W
	C = hs
	D = ar
	goto g
cs:
	qw = m.Env.PyObject_SetItem(m, W, hq, ar)
	a = m.M
	hr = qw
	goto ct
cu:
	ht = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ht {
		goto as
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hu
	if hu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
as:
	hv = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[136])))
	qy = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[210])))
	hw = 100
	qz = m.G8
	aS = Fn8157(m, qz, qy, qx, W)
	a = m.M
	if aS == 0 {
		k8 = hw
		k9 = W
		goto K
	}
	qA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	hx = 0
	hy = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[133])))
	qC = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[210])))
	qD = m.Env.PyDict_SetItem(m, qB, qC, aS)
	a = m.M
	if !(hx <= qD) {
		z = hw
		A = 0
		B = W
		C = hx
		D = aS
		goto g
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hz {
		goto at
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hA
	if hA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
at:
	hB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hB {
		goto au
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hC
	if hC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
au:
	du = 0
	dv = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[136])))
	hD = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[213])))
	qF = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[181])))
	g = Fn8156(m, du, qE, hD, hD, qF, du)
	a = m.M
	if g == 0 {
		c = b
		d = aq
		e = 106
		goto a
	}
	hE = 107
	bP = m.G1
	dw = 0
	qG = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[214])))
	qH = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[181])))
	qI = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[133])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[215])))
	as = Fn8155(m, bP+837760, dw, qG, dw, qH, qI, qJ)
	a = m.M
	if as == dw {
		Y = hE
		Z = g
		aa = du
		goto j
	}
	qK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	qL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qM = m.G9
	qN = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[187])))
	if qL != qM {
		goto cv
	}
	qO = m.Env.PyDict_SetItem(m, g, hF, as)
	a = m.M
	hG = qO
cw:
	hH = 0
	if hH <= hG {
		goto cx
	}
	z = hE
	A = 0
	B = g
	C = hH
	D = as
	goto g
cv:
	qP = m.Env.PyObject_SetItem(m, g, hF, as)
	a = m.M
	hG = qP
	goto cw
cx:
	hI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hI {
		goto av
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hJ
	if hJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
av:
	hK = 114
	cB = 0
	bQ = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[216])))
	qR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[181])))
	qS = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[133])))
	qT = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[217])))
	at = Fn8155(m, bQ+837776, cB, qQ, cB, qR, qS, qT)
	a = m.M
	if at == cB {
		Y = hK
		Z = g
		aa = cB
		goto j
	}
	qU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	qV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qW = m.G9
	qX = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[218])))
	if qV != qW {
		goto cy
	}
	qY = m.Env.PyDict_SetItem(m, g, hL, at)
	a = m.M
	hM = qY
cz:
	hN = 0
	if hN <= hM {
		goto cA
	}
	z = hK
	A = 0
	B = g
	C = hN
	D = at
	goto g
cy:
	qZ = m.Env.PyObject_SetItem(m, g, hL, at)
	a = m.M
	hM = qZ
	goto cz
cA:
	hO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hO {
		goto aw
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hP
	if hP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aw:
	hQ = 138
	dx = 0
	bR = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[219])))
	q1 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[181])))
	q2 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[133])))
	q3 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[220])))
	au = Fn8155(m, bR+837792, 8, q0, dx, q1, q2, q3)
	a = m.M
	if au == dx {
		Y = hQ
		Z = g
		aa = dx
		goto j
	}
	q4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q6 = m.G9
	q7 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[221])))
	if q5 != q6 {
		goto cB
	}
	q8 = m.Env.PyDict_SetItem(m, g, hR, au)
	a = m.M
	hS = q8
cC:
	hT = 0
	if hT <= hS {
		goto cD
	}
	z = hQ
	A = 0
	B = g
	C = hT
	D = au
	goto g
cB:
	q9 = m.Env.PyObject_SetItem(m, g, hR, au)
	a = m.M
	hS = q9
	goto cC
cD:
	hU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hU {
		goto ax
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hV
	if hV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ax:
	hW = 194
	dy = 0
	bS = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[222])))
	rb = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[181])))
	rc = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[133])))
	rd = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[223])))
	av = Fn8155(m, bS+837808, 8, ra, dy, rb, rc, rd)
	a = m.M
	if av == dy {
		Y = hW
		Z = g
		aa = dy
		goto j
	}
	re = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rg = m.G9
	rh = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[224])))
	if rf != rg {
		goto cE
	}
	ri = m.Env.PyDict_SetItem(m, g, hX, av)
	a = m.M
	hY = ri
cF:
	hZ = 0
	if hZ <= hY {
		goto cG
	}
	z = hW
	A = 0
	B = g
	C = hZ
	D = av
	goto g
cE:
	rj = m.Env.PyObject_SetItem(m, g, hX, av)
	a = m.M
	hY = rj
	goto cF
cG:
	h0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h0 {
		goto ay
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = h1
	if h1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ay:
	h2 = 229
	dz = 0
	bT = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[225])))
	rl = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[181])))
	rm = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[133])))
	rn = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[226])))
	aw = Fn8155(m, bT+837824, 8, rk, dz, rl, rm, rn)
	a = m.M
	if aw == dz {
		Y = h2
		Z = g
		aa = dz
		goto j
	}
	ro = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	rp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rq = m.G9
	rr = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[227])))
	if rp != rq {
		goto cH
	}
	rs = m.Env.PyDict_SetItem(m, g, h3, aw)
	a = m.M
	h4 = rs
cI:
	h5 = 0
	if h5 <= h4 {
		goto cJ
	}
	z = h2
	A = 0
	B = g
	C = h5
	D = aw
	goto g
cH:
	rt = m.Env.PyObject_SetItem(m, g, h3, aw)
	a = m.M
	h4 = rt
	goto cI
cJ:
	h6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < h6 {
		goto az
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = h7
	if h7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
az:
	h8 = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[136])))
	rv = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[213])))
	h9 = 106
	rw = m.G8
	aT = Fn8157(m, rw, rv, ru, g)
	a = m.M
	if aT == 0 {
		k8 = h9
		k9 = g
		goto K
	}
	rx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	ia = 0
	ib = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[133])))
	rz = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[213])))
	rA = m.Env.PyDict_SetItem(m, ry, rz, aT)
	a = m.M
	if !(ia <= rA) {
		z = h9
		A = 0
		B = g
		C = ia
		D = aT
		goto g
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ic {
		goto aA
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = id
	if id != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aA:
	ie = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ie {
		goto aB
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ig
	if ig != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aB:
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[155])))
	ax = Fn8153(m, rC)
	a = m.M
	if ax == 0 {
		c = b
		d = aq
		e = 243
		goto a
	}
	rD = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[228])))
	rE = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(rE)+72))
	if ii == 0 {
		goto cK
	}
	rF = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, ax, ih)
	a = m.M
	bv = rF
cL:
	if bv != 0 {
		goto cM
	}
	ij = 0
	K = 243
	L = ij
	N = ax
	O = ij
	goto i
cK:
	rG = m.Env.PyObject_GetAttr(m, ax, ih)
	a = m.M
	bv = rG
	goto cL
cM:
	ik = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ik {
		goto aC
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = il
	if il != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aC:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = im
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rI
	bw = Fn8154(m, bv, b+52, -2147483647, im)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < in {
		goto aD
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = io
	if io != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aD:
	if bw == 0 {
		c = b
		d = aq
		e = 243
		goto a
	}
	ip = 0
	iq = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[133])))
	rK = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[230])))
	rL = m.Env.PyDict_SetItem(m, rJ, rK, bw)
	a = m.M
	if !(ip <= rL) {
		Y = 243
		Z = bw
		aa = ip
		goto j
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ir {
		goto aE
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = is
	if is != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aE:
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[157])))
	ay = Fn8153(m, rN)
	a = m.M
	if ay == 0 {
		c = b
		d = aq
		e = 244
		goto a
	}
	rO = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[231])))
	rP = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(rP)+72))
	if iu == 0 {
		goto cN
	}
	rQ = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, ay, it)
	a = m.M
	bx = rQ
cO:
	if bx != 0 {
		goto cP
	}
	v = 244
	w = 0
	x = ay
	goto f
cN:
	rR = m.Env.PyObject_GetAttr(m, ay, it)
	a = m.M
	bx = rR
	goto cO
cP:
	iv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iv {
		goto aF
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iw
	if iw != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aF:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ix
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rT
	by = Fn8154(m, bx, b+52, -2147483647, ix)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iy {
		goto aG
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iz
	if iz != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aG:
	if by == 0 {
		c = b
		d = aq
		e = 244
		goto a
	}
	iA = 0
	iB = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[133])))
	rV = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[232])))
	rW = m.Env.PyDict_SetItem(m, rU, rV, by)
	a = m.M
	if !(iA <= rW) {
		Y = 244
		Z = by
		aa = iA
		goto j
	}
	iC = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iC {
		goto aH
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iD
	if iD != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aH:
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		c = b
		d = aq
		e = 245
		goto a
	}
	bU = 0
	iE = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[133])))
	rY = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[233])))
	rZ = m.Env.PyDict_SetItem(m, rX, rY, bz)
	a = m.M
	if !(bU <= rZ) {
		iF = 0
		z = 245
		A = iF
		B = bz
		C = iF
		D = bU
		goto g
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iG {
		goto aI
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iH
	if iH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aI:
	r0 = m.G20
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r1
	P = 1
	G = m.Env.PyTuple_FromArray(m, b+48, P)
	a = m.M
	if G == 0 {
		c = b
		d = P
		e = 248
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iI {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = iI + 1
cQ:
	cC = 248
	Q = Fn8158(m, G)
	a = m.M
	if Q == 0 {
		z = cC
		A = 0
		B = G
		C = G
		D = bU
		goto g
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iJ {
		goto aJ
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iK
	if iK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aJ:
	X = Fn8159(m, Q)
	a = m.M
	if X == 0 {
		z = cC
		A = Q
		B = G
		C = 0
		D = bU
		goto g
	}
	dA = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[234])))
	r2 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[181])))
	r3 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[235])))
	af = Fn8156(m, X, Q, iL, iL, r2, r3)
	a = m.M
	if af == 0 {
		z = cC
		A = Q
		B = G
		C = X
		D = bU
		goto g
	}
	if Q == G {
		goto cR
	}
	r4 = m.G1
	r5 = m.Env.PyDict_SetItemString(m, af, r4+88616, G)
	a = m.M
	if !(0 <= r5) {
		z = cC
		A = Q
		B = G
		C = X
		D = af
		goto g
	}
cR:
	iM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iM {
		goto aK
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iN
	if iN != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aK:
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[234])))
	aU = Fn8157(m, X, r7, Q, af)
	a = m.M
	if aU == 0 {
		K = 248
		L = Q
		N = X
		O = af
		goto i
	}
	r8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	iO = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[133])))
	sa = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[234])))
	sb = m.Env.PyDict_SetItem(m, r9, sa, aU)
	a = m.M
	if !(0 <= sb) {
		z = 248
		A = Q
		B = aU
		C = X
		D = af
		goto g
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iP {
		goto aL
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iQ
	if iQ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aL:
	iR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iR {
		goto aM
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iS
	if iS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aM:
	iT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iT {
		goto aN
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iU
	if iU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	iV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iV {
		goto aO
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iW
	if iW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aO:
	bV = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[236])))
	sd = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[181])))
	se = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[133])))
	sf = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[237])))
	aV = Fn8155(m, bV+837840, 8, sc, 0, sd, se, sf)
	a = m.M
	if aV == 0 {
		c = b
		d = P
		e = 252
		goto a
	}
	sg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	iX = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[133])))
	si = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[236])))
	sj = m.Env.PyDict_SetItem(m, sh, si, aV)
	a = m.M
	if !(0 <= sj) {
		h = b
		i = 252
		j = aV
		goto c
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iY {
		goto aP
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iZ
	if iZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aP:
	bW = m.G1
	i0 = 0
	sk = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[238])))
	sl = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[181])))
	sm = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[133])))
	sn = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[239])))
	aW = Fn8155(m, bW+837856, i0, sk, i0, sl, sm, sn)
	a = m.M
	if aW == 0 {
		c = b
		d = P
		e = 271
		goto a
	}
	so = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	i1 = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[133])))
	sq = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[238])))
	sr = m.Env.PyDict_SetItem(m, sp, sq, aW)
	a = m.M
	if !(0 <= sr) {
		h = b
		i = 271
		j = aW
		goto c
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i2 {
		goto aQ
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i3
	if i3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aQ:
	bX = m.G1
	i4 = 0
	ss = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[240])))
	st = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[181])))
	su = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[133])))
	sv = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[241])))
	aX = Fn8155(m, bX+837872, i4, ss, i4, st, su, sv)
	a = m.M
	if aX == 0 {
		c = b
		d = P
		e = 292
		goto a
	}
	sw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	i5 = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[133])))
	sy = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[240])))
	sz = m.Env.PyDict_SetItem(m, sx, sy, aX)
	a = m.M
	if !(0 <= sz) {
		h = b
		i = 292
		j = aX
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i6 {
		goto aR
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i7
	if i7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aR:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		c = b
		d = P
		e = 310
		goto a
	}
	bY = 310
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[242])))
	sC = m.G33
	sD = m.Env.PyDict_SetItem(m, u, sB, sC)
	a = m.M
	if sD < 0 {
		h = b
		i = bY
		j = u
		goto c
	}
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[243])))
	sG = m.G27
	sH = m.Env.PyDict_SetItem(m, u, sF, sG)
	a = m.M
	if sH < 0 {
		h = b
		i = bY
		j = u
		goto c
	}
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[244])))
	sK = m.G25
	sL = m.Env.PyDict_SetItem(m, u, sJ, sK)
	a = m.M
	if sL < 0 {
		h = b
		i = bY
		j = u
		goto c
	}
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[245])))
	sO = m.G58
	sP = m.Env.PyDict_SetItem(m, u, sN, sO)
	a = m.M
	if sP < 0 {
		h = b
		i = bY
		j = u
		goto c
	}
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[246])))
	bA = Fn8153(m, sR)
	a = m.M
	if bA == 0 {
		h = b
		i = bY
		j = u
		goto c
	}
	dB = 0
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[247])))
	sU = m.Env.PyDict_SetItem(m, u, sT, bA)
	a = m.M
	if !(dB <= sU) {
		K = 310
		L = u
		N = bA
		O = dB
		goto i
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < i8 {
		goto aS
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = i9
	if i9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aS:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[173])))
	az = Fn8153(m, sW)
	a = m.M
	if az == 0 {
		h = b
		i = 311
		j = u
		goto c
	}
	sX = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[248])))
	sY = *(*int32)(unsafe.Add(a, uint32(az)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(sY)+72))
	if jb == 0 {
		goto cS
	}
	sZ = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, az, ja)
	a = m.M
	aY = sZ
cT:
	if aY != 0 {
		goto cU
	}
	K = 311
	L = u
	N = az
	O = dB
	goto i
cS:
	s0 = m.Env.PyObject_GetAttr(m, az, ja)
	a = m.M
	aY = s0
	goto cT
cU:
	jc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jc {
		goto aT
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jd
	if jd != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aT:
	s1 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[249])))
	s3 = m.Env.PyDict_SetItem(m, u, s2, aY)
	a = m.M
	if !(0 <= s3) {
		v = 310
		w = u
		x = aY
		goto f
	}
	je = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < je {
		goto aU
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jf
	if jf != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aU:
	jg = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[133])))
	s5 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[250])))
	s6 = m.Env.PyDict_SetItem(m, s4, s5, u)
	a = m.M
	if !(0 <= s6) {
		h = b
		i = 309
		j = u
		goto c
	}
	jh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jh {
		goto aV
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ji
	if ji != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aV:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		c = b
		d = P
		e = 314
		goto a
	}
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[169])))
	aA = Fn8153(m, s8)
	a = m.M
	if aA == 0 {
		h = b
		i = 314
		j = l
		goto c
	}
	s9 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[251])))
	ta = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(ta)+72))
	if jk == 0 {
		goto cV
	}
	tb = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, aA, jj)
	a = m.M
	aZ = tb
cW:
	if aZ != 0 {
		goto cX
	}
	v = 314
	w = l
	x = aA
	goto f
cV:
	tc = m.Env.PyObject_GetAttr(m, aA, jj)
	a = m.M
	aZ = tc
	goto cW
cX:
	jl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jl {
		goto aW
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jm
	if jm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aW:
	dC = 0
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[252])))
	tf = m.Env.PyDict_SetItem(m, l, te, aZ)
	a = m.M
	if !(dC <= tf) {
		K = 314
		L = l
		N = aZ
		O = dC
		goto i
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jn {
		goto aX
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jo
	if jo != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aX:
	tg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[169])))
	aB = Fn8153(m, th)
	a = m.M
	if aB == 0 {
		h = b
		i = 314
		j = l
		goto c
	}
	ti = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[253])))
	tj = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(tj)+72))
	if jq == 0 {
		goto cY
	}
	tk = m.T0[jq].(func(*base.Module, int32, int32) int32)(m, aB, jp)
	a = m.M
	a0 = tk
cZ:
	if a0 != 0 {
		goto c0
	}
	K = 314
	L = l
	N = aB
	O = dC
	goto i
cY:
	tl = m.Env.PyObject_GetAttr(m, aB, jp)
	a = m.M
	a0 = tl
	goto cZ
c0:
	jr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jr {
		goto aY
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = js
	if js != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aY:
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[254])))
	to = m.Env.PyDict_SetItem(m, l, tn, a0)
	a = m.M
	if !(0 <= to) {
		v = 314
		w = l
		x = a0
		goto f
	}
	jt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jt {
		goto aZ
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ju
	if ju != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aZ:
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[169])))
	aC = Fn8153(m, tq)
	a = m.M
	if aC == 0 {
		h = b
		i = 314
		j = l
		goto c
	}
	tr = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[255])))
	ts = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(ts)+72))
	if jw == 0 {
		goto c1
	}
	tt = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, aC, jv)
	a = m.M
	a1 = tt
c2:
	if a1 != 0 {
		goto c3
	}
	v = 314
	w = l
	x = aC
	goto f
c1:
	tu = m.Env.PyObject_GetAttr(m, aC, jv)
	a = m.M
	a1 = tu
	goto c2
c3:
	jx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jx {
		goto a0
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jy
	if jy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a0:
	dD = 0
	tv = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[256])))
	tx = m.Env.PyDict_SetItem(m, l, tw, a1)
	a = m.M
	if !(dD <= tx) {
		K = 314
		L = l
		N = a1
		O = dD
		goto i
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jz {
		goto a1
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jA
	if jA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a1:
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[169])))
	aD = Fn8153(m, tz)
	a = m.M
	if aD == 0 {
		h = b
		i = 315
		j = l
		goto c
	}
	tA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[257])))
	tB = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(tB)+72))
	if jC == 0 {
		goto c4
	}
	tC = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, aD, jB)
	a = m.M
	a2 = tC
c5:
	if a2 != 0 {
		goto c6
	}
	K = 315
	L = l
	N = aD
	O = dD
	goto i
c4:
	tD = m.Env.PyObject_GetAttr(m, aD, jB)
	a = m.M
	a2 = tD
	goto c5
c6:
	jD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jD {
		goto a2
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jE
	if jE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a2:
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[258])))
	tG = m.Env.PyDict_SetItem(m, l, tF, a2)
	a = m.M
	if !(0 <= tG) {
		v = 314
		w = l
		x = a2
		goto f
	}
	jF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jF {
		goto a3
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jG
	if jG != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a3:
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[169])))
	aE = Fn8153(m, tI)
	a = m.M
	if aE == 0 {
		h = b
		i = 315
		j = l
		goto c
	}
	tJ = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[259])))
	tK = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(tK)+72))
	if jI == 0 {
		goto c7
	}
	tL = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, aE, jH)
	a = m.M
	a3 = tL
c8:
	if a3 != 0 {
		goto c9
	}
	v = 315
	w = l
	x = aE
	goto f
c7:
	tM = m.Env.PyObject_GetAttr(m, aE, jH)
	a = m.M
	a3 = tM
	goto c8
c9:
	jJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jJ {
		goto a4
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jK
	if jK != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a4:
	dE = 0
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[260])))
	tP = m.Env.PyDict_SetItem(m, l, tO, a3)
	a = m.M
	if !(dE <= tP) {
		K = 314
		L = l
		N = a3
		O = dE
		goto i
	}
	jL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jL {
		goto a5
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jM
	if jM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a5:
	tQ = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[169])))
	aF = Fn8153(m, tR)
	a = m.M
	if aF == 0 {
		h = b
		i = 315
		j = l
		goto c
	}
	tS = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[261])))
	tT = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(tT)+72))
	if jO == 0 {
		goto da
	}
	tU = m.T0[jO].(func(*base.Module, int32, int32) int32)(m, aF, jN)
	a = m.M
	a4 = tU
db:
	if a4 != 0 {
		goto dc
	}
	K = 315
	L = l
	N = aF
	O = dE
	goto i
da:
	tV = m.Env.PyObject_GetAttr(m, aF, jN)
	a = m.M
	a4 = tV
	goto db
dc:
	jP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jP {
		goto a6
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jQ
	if jQ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a6:
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[262])))
	tY = m.Env.PyDict_SetItem(m, l, tX, a4)
	a = m.M
	if !(0 <= tY) {
		v = 314
		w = l
		x = a4
		goto f
	}
	jR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jR {
		goto a7
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jS
	if jS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a7:
	jT = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[133])))
	t0 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[263])))
	t1 = m.Env.PyDict_SetItem(m, tZ, t0, l)
	a = m.M
	if !(0 <= t1) {
		h = b
		i = 313
		j = l
		goto c
	}
	jU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jU {
		goto a8
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jV
	if jV != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a8:
	jW = 0
	dF = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[136])))
	jX = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[264])))
	t3 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[181])))
	f = Fn8156(m, jW, t2, jX, jX, t3, jW)
	a = m.M
	if f == 0 {
		c = b
		d = P
		e = 319
		goto a
	}
	bZ = m.G1
	jY = 0
	t4 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[265])))
	t5 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[181])))
	t6 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[133])))
	t7 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[266])))
	aG = Fn8155(m, bZ+837888, jY, t4, jY, t5, t6, t7)
	a = m.M
	if aG == 0 {
		h = b
		i = 320
		j = f
		goto c
	}
	t8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	t9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ua = m.G9
	ub = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[187])))
	if t9 != ua {
		goto dd
	}
	uc = m.Env.PyDict_SetItem(m, f, jZ, aG)
	a = m.M
	j0 = uc
de:
	if 0 <= j0 {
		goto df
	}
	v = 320
	w = f
	x = aG
	goto f
dd:
	ud = m.Env.PyObject_SetItem(m, f, jZ, aG)
	a = m.M
	j0 = ud
	goto de
df:
	j1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < j1 {
		goto a9
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = j2
	if j2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a9:
	b0 = m.G1
	j3 = 0
	ue = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[267])))
	uf = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[181])))
	ug = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[133])))
	uh = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[268])))
	aH = Fn8155(m, b0+837904, j3, ue, j3, uf, ug, uh)
	a = m.M
	if aH == 0 {
		h = b
		i = 325
		j = f
		goto c
	}
	ui = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	uj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	uk = m.G9
	ul = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[269])))
	if uj != uk {
		goto dg
	}
	um = m.Env.PyDict_SetItem(m, f, j4, aH)
	a = m.M
	j5 = um
dh:
	if 0 <= j5 {
		goto di
	}
	v = 325
	w = f
	x = aH
	goto f
dg:
	un = m.Env.PyObject_SetItem(m, f, j4, aH)
	a = m.M
	j5 = un
	goto dh
di:
	j6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < j6 {
		goto ba
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = j7
	if j7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ba:
	b1 = m.G1
	j8 = 0
	uo = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[270])))
	up = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[181])))
	uq = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[133])))
	ur = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[271])))
	aI = Fn8155(m, b1+837920, j8, uo, j8, up, uq, ur)
	a = m.M
	if aI == 0 {
		h = b
		i = 331
		j = f
		goto c
	}
	us = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	ut = *(*int32)(unsafe.Add(a, uint32(f)+4))
	uu = m.G9
	uv = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[272])))
	if ut != uu {
		goto dj
	}
	uw = m.Env.PyDict_SetItem(m, f, j9, aI)
	a = m.M
	ka = uw
dk:
	if 0 <= ka {
		goto dl
	}
	v = 331
	w = f
	x = aI
	goto f
dj:
	ux = m.Env.PyObject_SetItem(m, f, j9, aI)
	a = m.M
	ka = ux
	goto dk
dl:
	kb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kb {
		goto bb
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kc
	if kc != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bb:
	b2 = m.G1
	kd = 0
	uy = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[273])))
	uz = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[181])))
	uA = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[133])))
	uB = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[274])))
	aJ = Fn8155(m, b2+837936, kd, uy, kd, uz, uA, uB)
	a = m.M
	if aJ == 0 {
		h = b
		i = 345
		j = f
		goto c
	}
	uC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	uD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	uE = m.G9
	uF = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[275])))
	if uD != uE {
		goto dm
	}
	uG = m.Env.PyDict_SetItem(m, f, ke, aJ)
	a = m.M
	kf = uG
dn:
	if 0 <= kf {
		goto do
	}
	v = 345
	w = f
	x = aJ
	goto f
dm:
	uH = m.Env.PyObject_SetItem(m, f, ke, aJ)
	a = m.M
	kf = uH
	goto dn
do:
	kg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kg {
		goto bc
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kh
	if kh != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bc:
	b3 = m.G1
	ki = 0
	uI = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[276])))
	uJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[181])))
	uK = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[133])))
	uL = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[277])))
	aK = Fn8155(m, b3+837952, ki, uI, ki, uJ, uK, uL)
	a = m.M
	if aK == 0 {
		h = b
		i = 352
		j = f
		goto c
	}
	uM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	uN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	uO = m.G9
	uP = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[278])))
	if uN != uO {
		goto dp
	}
	uQ = m.Env.PyDict_SetItem(m, f, kj, aK)
	a = m.M
	kk = uQ
dq:
	if 0 <= kk {
		goto dr
	}
	v = 352
	w = f
	x = aK
	goto f
dp:
	uR = m.Env.PyObject_SetItem(m, f, kj, aK)
	a = m.M
	kk = uR
	goto dq
dr:
	kl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kl {
		goto bd
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = km
	if km != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bd:
	b4 = m.G1
	kn = 0
	uS = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[279])))
	uT = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[181])))
	uU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[133])))
	uV = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[280])))
	aL = Fn8155(m, b4+837968, kn, uS, kn, uT, uU, uV)
	a = m.M
	if aL == 0 {
		h = b
		i = 366
		j = f
		goto c
	}
	uW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	uX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	uY = m.G9
	uZ = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[281])))
	if uX != uY {
		goto ds
	}
	u0 = m.Env.PyDict_SetItem(m, f, ko, aL)
	a = m.M
	kp = u0
dt:
	if 0 <= kp {
		goto du
	}
	v = 366
	w = f
	x = aL
	goto f
ds:
	u1 = m.Env.PyObject_SetItem(m, f, ko, aL)
	a = m.M
	kp = u1
	goto dt
du:
	kq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kq {
		goto be
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kr
	if kr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
be:
	b5 = m.G1
	ks = 0
	u2 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[282])))
	u3 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[181])))
	u4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[133])))
	u5 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[283])))
	aM = Fn8155(m, b5+837984, ks, u2, ks, u3, u4, u5)
	a = m.M
	if aM == 0 {
		h = b
		i = 383
		j = f
		goto c
	}
	u6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	u7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u8 = m.G9
	u9 = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[284])))
	if u7 != u8 {
		goto dv
	}
	va = m.Env.PyDict_SetItem(m, f, kt, aM)
	a = m.M
	ku = va
dw:
	if 0 <= ku {
		goto dx
	}
	v = 383
	w = f
	x = aM
	goto f
dv:
	vb = m.Env.PyObject_SetItem(m, f, kt, aM)
	a = m.M
	ku = vb
	goto dw
dx:
	kv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kv {
		goto bf
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kw
	if kw != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bf:
	b6 = m.G1
	kx = 0
	vc = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[285])))
	vd = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[181])))
	ve = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[133])))
	vf = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[286])))
	aN = Fn8155(m, b6+838000, kx, vc, kx, vd, ve, vf)
	a = m.M
	if aN == 0 {
		h = b
		i = 415
		j = f
		goto c
	}
	vg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	vh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	vi = m.G9
	vj = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[287])))
	if vh != vi {
		goto dy
	}
	vk = m.Env.PyDict_SetItem(m, f, ky, aN)
	a = m.M
	kz = vk
dz:
	if 0 <= kz {
		goto dA
	}
	v = 415
	w = f
	x = aN
	goto f
dy:
	vl = m.Env.PyObject_SetItem(m, f, ky, aN)
	a = m.M
	kz = vl
	goto dz
dA:
	kA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kA {
		goto bg
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kB
	if kB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bg:
	kC = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[136])))
	vn = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[264])))
	vo = m.G8
	a5 = Fn8157(m, vo, vn, vm, f)
	a = m.M
	if a5 == 0 {
		h = b
		i = 319
		j = f
		goto c
	}
	vp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	kD = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[133])))
	vr = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[264])))
	vs = m.Env.PyDict_SetItem(m, vq, vr, a5)
	a = m.M
	if !(0 <= vs) {
		v = 319
		w = f
		x = a5
		goto f
	}
	kE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kE {
		goto bh
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kF
	if kF != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bh:
	kG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kG {
		goto bi
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kH
	if kH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bi:
	kI = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[133])))
	vu = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[288])))
	vv = m.G5
	vw = m.Env.PyDict_SetItem(m, vt, vu, vv)
	a = m.M
	if !(0 <= vw) {
		c = b
		d = P
		e = 438
		goto a
	}
	b7 = m.G1
	kJ = 0
	vx = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[287])))
	vy = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[181])))
	vz = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[133])))
	vA = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[289])))
	a6 = Fn8155(m, b7+838016, kJ, vx, kJ, vy, vz, vA)
	a = m.M
	if a6 == 0 {
		c = b
		d = P
		e = 441
		goto a
	}
	vB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	kK = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[133])))
	vD = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[287])))
	vE = m.Env.PyDict_SetItem(m, vC, vD, a6)
	a = m.M
	if !(0 <= vE) {
		h = b
		i = 441
		j = a6
		goto c
	}
	kL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kL {
		goto bj
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kM
	if kM != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bj:
	b8 = m.G1
	kN = 0
	vF = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[290])))
	vG = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[181])))
	vH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[133])))
	vI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[291])))
	a7 = Fn8155(m, b8+838032, kN, vF, kN, vG, vH, vI)
	a = m.M
	if a7 == 0 {
		c = b
		d = P
		e = 452
		goto a
	}
	vJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	kO = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[133])))
	vL = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[290])))
	vM = m.Env.PyDict_SetItem(m, vK, vL, a7)
	a = m.M
	if !(0 <= vM) {
		h = b
		i = 452
		j = a7
		goto c
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kP {
		goto bk
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kQ
	if kQ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bk:
	kR = 465
	vN = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[208])))
	b9 = Fn8153(m, vO)
	a = m.M
	if b9 == 0 {
		c = b
		d = P
		e = kR
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cD = Fn8154(m, b9, b+52, -2147483648, 0)
	a = m.M
	kS = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kS {
		goto bl
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = kT
	if kT != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bl:
	if cD == 0 {
		c = b
		d = P
		e = kR
		goto a
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kU {
		goto bm
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kV
	if kV != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
bm:
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		goto b
	}
	kW = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[133])))
	vQ = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[292])))
	vR = m.Env.PyDict_SetItem(m, vP, vQ, bB)
	a = m.M
	if !(0 <= vR) {
		h = b
		i = 1
		j = bB
		goto c
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kX {
		ag = b
		goto k
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kY
	if kY != 0 {
		ag = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	ag = b
	goto k
br:
	vZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if vZ != 0 {
		ag = c
		goto k
	}
	v0 = m.G1
	v1 = m.G3
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	m.Env.PyErr_SetString(m, v2, v0+8250)
	a = m.M
	ag = c
	goto k
bt:
	lt = 0
	goto bu
}
func Fn8826(m *base.Module) int32 {
	a := m.M
	var cA, b, aP, c, Y, cB, cC, cD, cE, cF, aQ, Z, cG, cH, cI, cJ int32
	var cK, aR, aa, cL, cM, cN, cO, cP, aS, ab, cQ, cR, cS, cT, cU, aT int32
	var ac, cV, cW, cX, cY, cZ, aU, ad, c0, c1, c2, c3, c4, aV, ae, c5 int32
	var c6, c7, c8, c9, aW, w, da, db, dc, dd, de, df, dg, dh, aX, aY int32
	var aH, di, dj, dk, aZ, a0, aI, dl, dm, dn, a1, af, do, dp, dq, dr int32
	var ds, a2, D, dt, du, dv, dw, dx, dy, a3, B, dz, dA, dB, dC, dD int32
	var dE, dF, a4, h, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, a5, a6, aJ, dT, dU, dV, a7, a8, aK, dW, dX, dY, a9, as, dZ int32
	var d0, d1, d2, ba, at, d3, d4, d5, d6, bb, ag, d7, d8, d9, ea, eb int32
	var bc, au, ec, ed, ee, ef, bd, av, eg, eh, ei, ej, be, E, ek, el int32
	var em, en, eo, ep, bf, ah, eq, bg, er, es, et, bh, o, eu, ev, ew int32
	var ex, ey, ez, eA, bi, ai, eB, eC, eD, eE, eF, bj, C, eG, eH, eI int32
	var eJ, eK, eL, eM, bk, p, eN, eO, eP, eQ, eR, eS, eT, eU, eV, bl int32
	var F, eW, eX, eY, eZ, e0, e1, bm, G, e2, e3, e4, e5, e6, e7, bn int32
	var H, e8, e9, fa, fb, fc, fd, bo, I, fe, ff, fg, fh, fi, fj, bp int32
	var J, fk, fl, fm, fn, fo, fp, bq, K, fq, fr, fs, ft, fu, fv, br int32
	var L, fw, fx, fy, fz, fA, fB, bs, N, fC, fD, fE, fF, fG, fH, bt int32
	var O, fI, fJ, fK, fL, fM, fN, bu, P, fO, fP, fQ, fR, fS, fT, bv int32
	var Q, fU, fV, fW, fX, fY, fZ, bw, R, f0, f1, f2, f3, f4, f5, bx int32
	var S, f6, f7, f8, f9, ga, gb, by, q, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, bz, aj, gl, gm, gn, gp, gq, bA, r, gr, gs, gt, gu, gv int32
	var gw, gx, gy, gz, bB, T, gA, gB, gC, gD, gE, gF, bC, aw, gG, gH int32
	var gI, gJ, bD, ax, gK, gL, gM, gN, bE, ay, gO, gP, gQ, gR, bF, k int32
	var gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, bG, e, g3, g4, g5 int32
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, bH, s, hi, hj int32
	var hk, hl, hm, bI, hn, ho, hp, bJ, x, hq, hr, hs, ht, hu, hv, hw int32
	var hx, bK, U, hy, hz, hA, hB, hC, hD, bL, az, hE, hF, hG, hH, bM int32
	var l, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, bN, ak, hT, bO int32
	var hU, hV, hW, bP, t, hX, hY, hZ, h0, h1, h2, h3, h4, h5, bQ, aA int32
	var h6, h7, h8, h9, bR, aB, ia, ib, ic, id, bS, al, ie, ig, ih, ii int32
	var ij, bT, i, ik, il, im, in, io, ip, iq, ir, is, it, bU, iu, iv int32
	var iw, bV, y, ix, iy, iz, iA, bW, iB, iC, iD, bX, d, iE, iF, iG int32
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, aL int32
	var bY, bZ, iW, iX, iY, b0, aC, iZ, i0, i1, i2, b1, n, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, b2, f, jd, je, jf, aM, jg, jh, ji int32
	var jj, jk, jl, jm, b3, jn, jo, jp, b4, g, jq, jr, js, b5, b6, jt int32
	var ju, jv, jw, b7, jx, jy, jz, jA, b8, z, jB, jC, jD, jE, jF, jG int32
	var jH, jI, b9, j, jJ, jK, jL, jM, jN, ca, cb, cc, cd, jO, jP, jQ int32
	var jR, ce, am, jS, jT, jU, jV, jW, cf, V, jX, jY, jZ, j0, j1, j2 int32
	var cg, W, j3, j4, j5, j6, j7, j8, ch, aD, j9, ka, kb, kc, ci, an int32
	var kd, ke, kf, kg, kh, cj, A, ki, kj, kk, kl, km, kn, ko, kp, ck int32
	var ao, kq, kr, ks, kt, ku, cl, u, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, cm, ap, kE, kF, kG, kH, kI, cn, aE, kJ, kK, kL, kM, co, aF int32
	var kN, kO, kP, kQ, cp, aq, kR, kS, kT, kU, kV, cq, X, kW, kX, kY int32
	var kZ, k0, k1, cr, v, k2, k3, k4, k5, k6, k7, k8, k9, la, cs, ar int32
	var lb, ct, lc, ld, le, cu, cv, cw, aN, cx, aO, cy, cz, aG int32
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int64
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK int64
	var lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l0 int64
	var l1, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg int64
	var mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw int64
	var mx, my, mz, mA, mB, mC, mD int64
	cA = m.G0
	b = cA - 784
	m.G0 = b
	aP = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aG = aP
		goto b
	}
	Y = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cC
	lf = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lf
	cD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[296])))
	cE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[297])))
	cF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[298])))
	aQ = Fn8863(m, b+664, b+672, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[299]))) = aQ
	if aQ == 0 {
		goto a
	}
	Z = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cH
	lg = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lg
	cI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[296])))
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[302])))
	cK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[303])))
	aR = Fn8863(m, b+656, b+672, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[304]))) = aR
	if aR == 0 {
		goto a
	}
	aa = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cM
	lh = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lh
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[296])))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[306])))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[303])))
	aS = Fn8863(m, b+648, b+672, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[307]))) = aS
	if aS == 0 {
		goto a
	}
	ab = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cR
	li = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = li
	cS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[296])))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[309])))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[310])))
	aT = Fn8863(m, b+640, b+672, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[311]))) = aT
	if aT == 0 {
		goto a
	}
	ac = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cW
	lj = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lj
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[296])))
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[313])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[310])))
	aU = Fn8863(m, b+632, b+672, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[314]))) = aU
	if aU == 0 {
		goto a
	}
	ad = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = c1
	lk = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lk
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[296])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[316])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[310])))
	aV = Fn8863(m, b+624, b+672, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[317]))) = aV
	if aV == 0 {
		goto a
	}
	ae = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = c6
	ll = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ll
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[296])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[321])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[322])))
	aW = Fn8863(m, b+616, b+672, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[323]))) = aW
	if aW == 0 {
		goto a
	}
	w = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = da
	db = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = de
	lm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lm
	df = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[296])))
	dg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[330])))
	dh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[331])))
	aX = Fn8863(m, b+608, b+672, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[332]))) = aX
	if aX == 0 {
		goto a
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = aY
	aH = m.G1
	ln = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ln
	di = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[296])))
	dj = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[334])))
	dk = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[335])))
	aZ = Fn8863(m, b+600, b+672, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[336]))) = aZ
	if aZ == aY {
		goto a
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a0
	aI = m.G1
	lo = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lo
	dl = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[296])))
	dm = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[334])))
	dn = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[335])))
	a1 = Fn8863(m, b+592, b+672, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[338]))) = a1
	if a1 == a0 {
		goto a
	}
	af = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dp
	lp = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lp
	dq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[296])))
	dr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[342])))
	ds = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[343])))
	a2 = Fn8863(m, b+584, b+672, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[344]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dv
	lq = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lq
	dw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[296])))
	dx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[340])))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[348])))
	a3 = Fn8863(m, b+576, b+672, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[349]))) = a3
	if a3 == 0 {
		goto a
	}
	B = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dC
	lr = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lr
	dD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[296])))
	dE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[340])))
	dF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[352])))
	a4 = Fn8863(m, b+568, b+672, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[353]))) = a4
	if a4 == 0 {
		goto a
	}
	h = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = dP
	ls = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lt
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[296])))
	dR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[340])))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[362])))
	a5 = Fn8863(m, b+560, b+672, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[363]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a6
	aJ = m.G1
	lu = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lu
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[296])))
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[365])))
	dV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[366])))
	a7 = Fn8863(m, b+552, b+672, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[367]))) = a7
	if a7 == a6 {
		goto a
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a8
	aK = m.G1
	lv = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lv
	dW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[296])))
	dX = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[369])))
	dY = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[370])))
	a9 = Fn8863(m, b+544, b+672, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[371]))) = a9
	if a9 == a8 {
		goto a
	}
	as = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dZ
	lw = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lw
	d0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[296])))
	d1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[321])))
	d2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[374])))
	ba = Fn8863(m, b+536, b+672, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[375]))) = ba
	if ba == 0 {
		goto a
	}
	at = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d3
	lx = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lx
	d4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[296])))
	d5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[378])))
	d6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[379])))
	bb = Fn8863(m, b+528, b+672, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[380]))) = bb
	if bb == 0 {
		goto a
	}
	ag = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = d8
	ly = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ly
	d9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[296])))
	ea = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[382])))
	eb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[383])))
	bc = Fn8863(m, b+520, b+672, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[384]))) = bc
	if bc == 0 {
		goto a
	}
	au = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ec
	lz = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lz
	ed = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[296])))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[321])))
	ef = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[387])))
	bd = Fn8863(m, b+512, b+672, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[388]))) = bd
	if bd == 0 {
		goto a
	}
	av = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eg
	lA = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lA
	eh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[296])))
	ei = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[334])))
	ej = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[391])))
	be = Fn8863(m, b+504, b+672, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[392]))) = be
	if be == 0 {
		goto a
	}
	E = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = el
	em = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = em
	lB = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lB
	en = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[296])))
	eo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[397])))
	ep = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[398])))
	bf = Fn8863(m, b+496, b+672, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[399]))) = bf
	if bf == 0 {
		goto a
	}
	ah = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eq
	bg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = bg
	lC = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lC
	er = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[296])))
	es = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[401])))
	et = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[402])))
	bh = Fn8863(m, b+488, b+672, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[403]))) = bh
	if bh == 0 {
		goto a
	}
	o = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ex
	lD = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = base.I64_rotl(lF, int64(32))
	ey = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[296])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[409])))
	eA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[410])))
	bi = Fn8863(m, b+480, b+672, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[411]))) = bi
	if bi == 0 {
		goto a
	}
	ai = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eC
	lG = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lG
	eD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[296])))
	eE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[340])))
	eF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[414])))
	bj = Fn8863(m, b+472, b+672, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[415]))) = bj
	if bj == 0 {
		goto a
	}
	C = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eJ
	lH = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lH
	eK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[296])))
	eL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[340])))
	eM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[420])))
	bk = Fn8863(m, b+464, b+672, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[421]))) = bk
	if bk == 0 {
		goto a
	}
	p = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = eS
	lI = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lI
	eT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[296])))
	eU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[428])))
	eV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[429])))
	bl = Fn8863(m, b+456, b+672, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[430]))) = bl
	if bl == 0 {
		goto a
	}
	F = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eY
	lJ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lJ
	eZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[296])))
	e0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[432])))
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[433])))
	bm = Fn8863(m, b+448, b+672, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[434]))) = bm
	if bm == 0 {
		goto a
	}
	G = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = e4
	lK = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lK
	e5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[296])))
	e6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[437])))
	e7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[438])))
	bn = Fn8863(m, b+440, b+672, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[439]))) = bn
	if bn == 0 {
		goto a
	}
	H = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fa
	lL = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lL
	fb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[296])))
	fc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[441])))
	fd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[442])))
	bo = Fn8863(m, b+432, b+672, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[443]))) = bo
	if bo == 0 {
		goto a
	}
	I = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fg
	lM = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lM
	fh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[296])))
	fi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[445])))
	fj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[446])))
	bp = Fn8863(m, b+424, b+672, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[447]))) = bp
	if bp == 0 {
		goto a
	}
	J = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fm
	lN = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lN
	fn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[296])))
	fo = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[449])))
	fp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[450])))
	bq = Fn8863(m, b+416, b+672, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[451]))) = bq
	if bq == 0 {
		goto a
	}
	K = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fs
	lO = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lO
	ft = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[296])))
	fu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[453])))
	fv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[454])))
	br = Fn8863(m, b+408, b+672, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[455]))) = br
	if br == 0 {
		goto a
	}
	L = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fy
	lP = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lP
	fz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[296])))
	fA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[457])))
	fB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[446])))
	bs = Fn8863(m, b+400, b+672, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[458]))) = bs
	if bs == 0 {
		goto a
	}
	N = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fE
	lQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lQ
	fF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[296])))
	fG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[460])))
	fH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[438])))
	bt = Fn8863(m, b+392, b+672, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[461]))) = bt
	if bt == 0 {
		goto a
	}
	O = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fK
	lR = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lR
	fL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[296])))
	fM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[463])))
	fN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[442])))
	bu = Fn8863(m, b+384, b+672, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[464]))) = bu
	if bu == 0 {
		goto a
	}
	P = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fQ
	lS = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lS
	fR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[296])))
	fS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[466])))
	fT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[446])))
	bv = Fn8863(m, b+376, b+672, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[467]))) = bv
	if bv == 0 {
		goto a
	}
	Q = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fW
	lT = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lT
	fX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[296])))
	fY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[469])))
	fZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[450])))
	bw = Fn8863(m, b+368, b+672, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[470]))) = bw
	if bw == 0 {
		goto a
	}
	R = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f2
	lU = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lU
	f3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[296])))
	f4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[472])))
	f5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[454])))
	bx = Fn8863(m, b+360, b+672, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[473]))) = bx
	if bx == 0 {
		goto a
	}
	S = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f8
	lV = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lV
	f9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[296])))
	ga = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[475])))
	gb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[446])))
	by = Fn8863(m, b+352, b+672, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[476]))) = by
	if by == 0 {
		goto a
	}
	q = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gh
	lW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lW
	gi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[296])))
	gj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[483])))
	gk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[484])))
	bz = Fn8863(m, b+344, b+672, gi, gj, gk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[485]))) = bz
	if bz == 0 {
		goto a
	}
	aj = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gm
	lX = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lX
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[296])))
	gp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[489])))
	gq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[490])))
	bA = Fn8863(m, b+336, b+672, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[491]))) = bA
	if bA == 0 {
		goto a
	}
	r = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gw
	lY = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lY
	gx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[296])))
	gy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[498])))
	gz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[499])))
	bB = Fn8863(m, b+328, b+672, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[500]))) = bB
	if bB == 0 {
		goto a
	}
	T = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gC
	lZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lZ
	gD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[296])))
	gE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[502])))
	gF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[503])))
	bC = Fn8863(m, b+320, b+672, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[504]))) = bC
	if bC == 0 {
		goto a
	}
	aw = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gG
	l0 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l0
	gH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[296])))
	gI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[506])))
	gJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[507])))
	bD = Fn8863(m, b+312, b+672, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[508]))) = bD
	if bD == 0 {
		goto a
	}
	ax = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gK
	l1 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[509])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l1
	gL = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[296])))
	gM = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[510])))
	gN = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[511])))
	bE = Fn8863(m, b+304, b+672, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[512]))) = bE
	if bE == 0 {
		goto a
	}
	ay = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gO
	l2 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[513])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l2
	gP = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[296])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[514])))
	gR = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[511])))
	bF = Fn8863(m, b+296, b+672, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[515]))) = bF
	if bF == 0 {
		goto a
	}
	k = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[296])))
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[522])))
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[523])))
	l3 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[524])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l3
	bG = Fn8863(m, b+288, b+672, g0, g1, g2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[525]))) = bG
	if bG == 0 {
		goto a
	}
	e = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = he
	l4 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[529])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l4
	hf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	hg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[530])))
	hh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[531])))
	bH = Fn8863(m, b+280, b+672, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[532]))) = bH
	if bH == 0 {
		goto a
	}
	s = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hm
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bI
	l5 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[535])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l5
	hn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[296])))
	ho = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[536])))
	hp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[537])))
	bJ = Fn8863(m, b+272, b+672, hn, ho, hp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[538]))) = bJ
	if bJ == 0 {
		goto a
	}
	x = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hu
	l6 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l6
	hv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[296])))
	hw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[540])))
	hx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[541])))
	bK = Fn8863(m, b+264, b+672, hv, hw, hx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[542]))) = bK
	if bK == 0 {
		goto a
	}
	U = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hA
	l7 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[544])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l7
	hB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[296])))
	hC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[545])))
	hD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[546])))
	bL = Fn8863(m, b+256, b+672, hB, hC, hD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[547]))) = bL
	if bL == 0 {
		goto a
	}
	az = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hE
	l8 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l8
	hF = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[296])))
	hG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[514])))
	hH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[549])))
	bM = Fn8863(m, b+248, b+672, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[550]))) = bM
	if bM == 0 {
		goto a
	}
	l = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[296])))
	hR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[553])))
	hS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[554])))
	l9 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l9
	bN = Fn8863(m, b+240, b+672, hQ, hR, hS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[556]))) = bN
	if bN == 0 {
		goto a
	}
	ak = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hT
	bO = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = bO
	ma = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ma
	hU = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[296])))
	hV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[558])))
	hW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[559])))
	bP = Fn8863(m, b+232, b+672, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[560]))) = bP
	if bP == 0 {
		goto a
	}
	t = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = h2
	mb = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mb
	h3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[296])))
	h4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[545])))
	h5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[564])))
	bQ = Fn8863(m, b+224, b+672, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[565]))) = bQ
	if bQ == 0 {
		goto a
	}
	aA = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = h6
	mc = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mc
	h7 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[296])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[567])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[568])))
	bR = Fn8863(m, b+216, b+672, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[569]))) = bR
	if bR == 0 {
		goto a
	}
	aB = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ia
	md = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = md
	ib = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[296])))
	ic = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[571])))
	id = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[572])))
	bS = Fn8863(m, b+208, b+672, ib, ic, id, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[573]))) = bS
	if bS == 0 {
		goto a
	}
	al = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ig
	me = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[575])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = me
	ih = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[296])))
	ii = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[576])))
	ij = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[577])))
	bT = Fn8863(m, b+200, b+672, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[578]))) = bT
	if bT == 0 {
		goto a
	}
	i = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = il
	im = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = im
	in = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = in
	io = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[582])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = is
	it = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = it
	bU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = bU
	mf = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[586])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mf
	iu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	iv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[587])))
	iw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[588])))
	bV = Fn8863(m, b+192, b+672, iu, iv, iw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[589]))) = bV
	if bV == 0 {
		goto a
	}
	y = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[590])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = iA
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bW
	mg = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[591])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mg
	iB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[296])))
	iC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[592])))
	iD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[593])))
	bX = Fn8863(m, b+184, b+672, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[594]))) = bX
	if bX == 0 {
		goto a
	}
	d = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[590])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[596])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[597])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[598])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[599])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[601])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = iV
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = aL
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = bZ
	iW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296])))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[609])))
	iY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[610])))
	mh = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[611])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mh
	b0 = Fn8863(m, b+176, b+672, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[612]))) = b0
	if b0 == 0 {
		goto a
	}
	aC = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = iZ
	mi = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[613])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mi
	i0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[296])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[602])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[614])))
	b1 = Fn8863(m, b+168, b+672, i0, i1, i2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[615]))) = b1
	if b1 == 0 {
		goto a
	}
	n = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[616])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[617])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[620])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[621])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[296])))
	jb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[622])))
	jc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[623])))
	mj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mj
	b2 = Fn8863(m, b+160, b+672, ja, jb, jc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[625]))) = b2
	if b2 == 0 {
		goto a
	}
	f = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[626])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jf
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[627])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = aM
	jg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[630])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[631])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[632])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = aM
	jl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = jm
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = b3
	mk = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[635])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mk
	jn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296])))
	jo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[636])))
	jp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[637])))
	b4 = Fn8863(m, b+152, b+672, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[638]))) = b4
	if b4 == 0 {
		goto a
	}
	g = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = js
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b6
	jt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[641])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[642])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[643])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = jw
	ml = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = ml
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[645])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = b7
	jx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[621])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = jx
	mm = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mm
	jy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	jz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[647])))
	jA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[648])))
	b8 = Fn8863(m, b+144, b+672, jy, jz, jA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[649]))) = b8
	if b8 == 0 {
		goto a
	}
	z = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[650])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[642])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[651])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jF
	mn = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mn
	jG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[296])))
	jH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[654])))
	jI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[655])))
	b9 = Fn8863(m, b+136, b+672, jG, jH, jI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[656]))) = b9
	if b9 == 0 {
		goto a
	}
	j = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[650])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[658])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[659])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jN
	ca = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = cd
	jO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = jO
	mo = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[661])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mo
	jP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	jQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[662])))
	jR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[663])))
	ce = Fn8863(m, b+128, b+672, jP, jQ, jR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[664]))) = ce
	if ce == 0 {
		goto a
	}
	am = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jT
	mp = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[665])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mp
	jU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[296])))
	jV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[297])))
	jW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[666])))
	cf = Fn8863(m, b+120, b+672, jU, jV, jW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[667]))) = cf
	if cf == 0 {
		goto a
	}
	V = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[668])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jZ
	mq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[669])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mq
	j0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[296])))
	j1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[409])))
	j2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[670])))
	cg = Fn8863(m, b+112, b+672, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[671]))) = cg
	if cg == 0 {
		goto a
	}
	W = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = j5
	mr = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[672])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mr
	j6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[296])))
	j7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[545])))
	j8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[673])))
	ch = Fn8863(m, b+104, b+672, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[674]))) = ch
	if ch == 0 {
		goto a
	}
	aD = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = j9
	ms = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[675])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ms
	ka = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[296])))
	kb = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[567])))
	kc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[568])))
	ci = Fn8863(m, b+96, b+672, ka, kb, kc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[676]))) = ci
	if ci == 0 {
		goto a
	}
	an = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ke
	mt = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mt
	kf = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[296])))
	kg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[510])))
	kh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[679])))
	cj = Fn8863(m, b+88, b+672, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[680]))) = cj
	if cj == 0 {
		goto a
	}
	A = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[681])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = km
	mu = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[682])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mu
	kn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[296])))
	ko = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[297])))
	kp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[683])))
	ck = Fn8863(m, b+80, b+672, kn, ko, kp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[684]))) = ck
	if ck == 0 {
		goto a
	}
	ao = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kr
	mv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[685])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mv
	ks = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[296])))
	kt = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[510])))
	ku = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[686])))
	cl = Fn8863(m, b+72, b+672, ks, kt, ku, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[687]))) = cl
	if cl == 0 {
		goto a
	}
	u = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[668])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[688])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kA
	mw = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[689])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mw
	kB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[296])))
	kC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[540])))
	kD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[690])))
	cm = Fn8863(m, b+64, b+672, kB, kC, kD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[691]))) = cm
	if cm == 0 {
		goto a
	}
	ap = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kF
	mx = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[692])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mx
	kG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[296])))
	kH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[693])))
	kI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[694])))
	cn = Fn8863(m, b+56, b+672, kG, kH, kI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[695]))) = cn
	if cn == 0 {
		goto a
	}
	aE = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kJ
	my = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[696])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = my
	kK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[296])))
	kL = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[697])))
	kM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[698])))
	co = Fn8863(m, b+48, b+672, kK, kL, kM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[699]))) = co
	if co == 0 {
		goto a
	}
	aF = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kN
	mz = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[700])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mz
	kO = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[296])))
	kP = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[409])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[698])))
	cp = Fn8863(m, b+40, b+672, kO, kP, kQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[701]))) = cp
	if cp == 0 {
		goto a
	}
	aq = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kS
	mA = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[702])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mA
	kT = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[296])))
	kU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[297])))
	kV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[703])))
	cq = Fn8863(m, b+32, b+672, kT, kU, kV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[704]))) = cq
	if cq == 0 {
		goto a
	}
	X = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kY
	mB = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[706])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mB
	kZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[296])))
	k0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[707])))
	k1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[708])))
	cr = Fn8863(m, b+24, b+672, kZ, k0, k1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[709]))) = cr
	if cr == 0 {
		goto a
	}
	v = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[710])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[711])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[712])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = k7
	mC = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[713])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mC
	k8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[296])))
	k9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[545])))
	la = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[714])))
	cs = Fn8863(m, b+16, b+672, k8, k9, la, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[715]))) = cs
	if cs == 0 {
		goto a
	}
	ar = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[716])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = lb
	ct = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ct
	mD = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[717])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mD
	lc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[296])))
	ld = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[718])))
	le = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[719])))
	cu = Fn8863(m, b+8, b+672, lc, ld, le, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[720]))) = cu
	if cu == 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		aG = 0
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	aN = 0
	if cw == aN {
		cz = aN
		goto c
	}
	aG = aN
b:
	m.G0 = b + 784
	return aG
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = cz
	goto b
a:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		aG = aP
		goto b
	}
	aO = -1
	cy = cx + aO
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		aG = aO
		goto b
	}
	cz = aO
	goto c
}
