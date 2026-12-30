//go:build !arm64 && !amd64

package p23

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p22"
	"unsafe"
)

func Fn270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 12761
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 50546
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 50546
	goto b
}
func Fn1103(m *base.Module, l0 int32, l1 int32) int32 {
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
	uW = m.G21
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
	Fn969(m, uf+17943, cQ, uf+4316)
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
	uN = m.G15
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uP = m.Env.PyErr_GivenExceptionMatches(m, j8, uO)
	a = m.M
	if uP == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	j9 = Fn972(m, gR)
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
	uS = m.G15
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
	gT = Fn972(m, gS)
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
	uY = m.G30
	if kA == uY {
		goto c4
	}
	uZ = m.G31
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
	u2 = m.G30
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
	Fn946(m, dE)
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
	vc = m.G30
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
	u8 = m.G30
	if kR == u8 {
		goto dr
	}
	u9 = m.G31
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
	u5 = m.G25
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = Fn993(m, kM, u6)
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
	vf = m.G25
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	vh = Fn993(m, k1, vg)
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
	vk = m.G15
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	vm = m.Env.PyErr_GivenExceptionMatches(m, k8, vl)
	a = m.M
	if vm == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	k9 = Fn972(m, g8)
	a = m.M
	if k9 == 0 {
		goto a5
	}
	U = k9
	goto a4
dv:
	vn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	vo = m.G21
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
	vs = m.G15
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = m.Env.PyErr_GivenExceptionMatches(m, lv, vt)
	a = m.M
	if vu == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	lw = Fn972(m, hd)
	a = m.M
	if lw == 0 {
		goto bb
	}
	V = lw
	goto ba
dG:
	vv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	vw = m.G21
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
	vy = m.G30
	if lR == vy {
		goto dP
	}
	vz = m.G31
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
	vC = m.G30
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
	yI = m.G21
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
	Fn946(m, dv)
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
	vI = m.G30
	if l9 == vI {
		goto d6
	}
	vJ = m.G31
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
	vM = m.G30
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
	ym = m.G21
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
	Fn946(m, aW)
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
	vF = m.G25
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = Fn993(m, l4, vG)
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
	Fn946(m, bE)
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
	vP = m.G25
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	vR = Fn993(m, mj, vQ)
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
	vS = m.G30
	if mm == vS {
		goto er
	}
	vT = m.G31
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
	vW = m.G30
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
	Fn946(m, dn)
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
	Fn946(m, ad)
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
	Fn946(m, fO)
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
	vZ = m.G25
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	v1 = Fn993(m, mv, v0)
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
	Fn946(m, mU)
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
	Fn946(m, fJ)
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
	mP = Fn1104(m, n, aX)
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
	wg = m.G11
	wh = m.G12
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
	Fn946(m, cC)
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
	Fn946(m, j)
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
	ws = m.G21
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
	Y = Fn965(m, cZ, no, nn, np)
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
	wt = m.G12
	if Y == wt {
		goto bX
	}
	wu = m.G11
	if Y == wu {
		goto bX
	}
	wv = m.G5
	if Y != wv {
		goto fa
	}
bX:
	ww = m.G12
	pl = base.B2i32(Y == ww)
	goto bR
e7:
	nh = m.Env.PyErr_Occurred(m)
	a = m.M
	if nh == 0 {
		goto fb
	}
	wo = m.G15
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	wq = m.Env.PyErr_GivenExceptionMatches(m, nh, wp)
	a = m.M
	if wq == 0 {
		goto bP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fb:
	ni = Fn972(m, hD)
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
	wA = m.G31
	if nE == wA {
		goto fe
	}
	wB = m.G30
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
	ah = Fn959(m, wO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	hL = 364
	if ah == cE {
		h6 = cE
		goto aw
	}
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[20])))
	hM = Fn959(m, wQ)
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
	wR = m.G20
	n2 = *(*int32)(unsafe.Add(a, uint32(wR)))
	if 1073741823 < n2 {
		goto fh
	}
	wS = m.G20
	*(*int32)(unsafe.Add(a, uint32(wS))) = n2 + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = hM
	wT = m.G20
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = wT
	wU = m.G9
	hN = Fn967(m, wU, aZ)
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
	wV = m.G20
	n5 = *(*int32)(unsafe.Add(a, uint32(wV)))
	if 1073741823 < n5 {
		goto fi
	}
	wW = m.G20
	*(*int32)(unsafe.Add(a, uint32(wW))) = n5 + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = hN
	wX = m.G20
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = wX
	wY = m.G9
	c4 = Fn967(m, wY, a0)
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
	w0 = m.G21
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
	bK = Fn965(m, bJ, fq, fp, 0)
	a = m.M
	Fn946(m, c6)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = og + 20412
	w2 = m.G4
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = m.Env.PyErr_Format(m, w3, og+95018, b)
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
	xH = Fn1096(m)
	a = m.M
	if xH != 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pf
	pj = m.G1
	if bI != 0 {
		goto fm
	}
	pk = 24961
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pj + pk
	xI = m.G24
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	xK = m.Env.PyErr_Format(m, xJ, pj+48057, b+48)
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
	wE = m.G24
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	wG = m.Env.PyErr_Format(m, wF, wD+94881, b+16)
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
	nN = 24961
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nM + nN
	wH = m.G24
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	wJ = m.Env.PyErr_Format(m, wI, nM+48057, b+32)
	a = m.M
	h7 = nL
	h8 = hH
	goto ay
ft:
	nN = 95378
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
	wM = Fn1099(m, wL)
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
	ai = Fn1095(m, bK, oh, w7, b+84, b+80)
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
	Fn946(m, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fr
	ok = fr
	a1 = fr
fx:
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bL = ok
fy:
	xa = Fn1093(m, ai, w9, b+88, 0, b+92, w8)
	a = m.M
	switch xa + 1 {
	case 0:
		goto fz
	case 1:
		goto fA
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn946(m, bL)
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
	al = Fn959(m, xt)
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
	hX = Fn959(m, xv)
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
	xw = m.G20
	oH = *(*int32)(unsafe.Add(a, uint32(xw)))
	if 1073741823 < oH {
		goto fD
	}
	xx = m.G20
	*(*int32)(unsafe.Add(a, uint32(xx))) = oH + 1
fD:
	*(*int32)(unsafe.Add(a, uint32(a3)+20)) = hX
	xy = m.G20
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = xy
	xz = m.G9
	hY = Fn967(m, xz, a3)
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
	ak = Fn959(m, xe)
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
	xh = m.G32
	if om != xh {
		goto fJ
	}
fI:
	xi = Fn1082(m, aj, on)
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
	xl = m.G21
	if xk == xl {
		goto fM
	}
	os = -2147483646
	hT = 0
	ot = aV
	c9 = ak
fN:
	xm = m.G20
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	a2 = Fn965(m, c9, ot, os, 0)
	a = m.M
	Fn946(m, hT)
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
	Fn946(m, a2)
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
	ft = Fn1067(m, cI, fs, fs)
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
	Fn946(m, a1)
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
	xF = m.G21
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
	h1 = Fn965(m, bM, fv, fu, 0)
	a = m.M
	Fn946(m, dc)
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
	xA = m.G20
	oK = *(*int32)(unsafe.Add(a, uint32(xA)))
	if 1073741823 < oK {
		goto fU
	}
	xB = m.G20
	*(*int32)(unsafe.Add(a, uint32(xB))) = oK + 1
fU:
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = hY
	xC = m.G20
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = xC
	oL = 373
	xD = m.G9
	da = Fn967(m, xD, a4)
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
	pk = 95378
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
	yd = m.G15
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	yf = m.Env.PyErr_GivenExceptionMatches(m, pT, ye)
	a = m.M
	if yf == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f4:
	pU = Fn972(m, ij)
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
	yi = m.G15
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
	il = Fn972(m, ik)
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
	yt = m.G21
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
	yz = m.G15
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = m.Env.PyErr_GivenExceptionMatches(m, qR, yA)
	a = m.M
	if yB == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gk:
	qS = Fn972(m, it)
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
	yE = m.G15
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = m.Env.PyErr_GivenExceptionMatches(m, qV, yF)
	a = m.M
	if yG == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gl:
	qW = Fn972(m, iu)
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
	yP = m.G21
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
	y4 = m.G12
	if as == y4 {
		goto cH
	}
	y5 = m.G11
	if as == y5 {
		goto cH
	}
	y6 = m.G5
	if as != y6 {
		goto gB
	}
cH:
	y7 = m.G12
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
	y1 = m.G33
	if iF == y1 {
		goto m
	}
	y2 = m.G34
	if iF != y2 {
		goto gD
	}
	if L != dB {
		goto m
	}
	dC = 1
	goto n
gD:
	y3 = m.G20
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
	zk = m.G33
	if iK == zk {
		goto j
	}
	zl = m.G34
	if iK != zl {
		goto gG
	}
	if C != dG {
		goto j
	}
	dH = 1
	goto k
gG:
	zm = m.G20
	if iK != zm {
		goto j
	}
	if C != dG {
		goto gE
	}
	dH = 1
	goto k
gF:
	zn = m.G12
	if aP == zn {
		goto cJ
	}
	zo = m.G11
	if aP == zo {
		goto cJ
	}
	zp = m.G5
	if aP != zp {
		goto gH
	}
cJ:
	zq = m.G12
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
func Fn2435(m *base.Module, l0 int32) int32 {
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
	Fn2452(m, er+17863, d, er+1773)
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
	m.Env.PyErr_SetString(m, ol, oj+89239)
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
	ey = m.Env.PyImport_AddModuleRef(m, ex+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[29]))) = ey
	if ey == 0 {
		c = dg
		d = 1
		goto a
	}
	ez = m.G1
	eA = m.Env.PyImport_AddModuleRef(m, ez+56585)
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
	oo = m.Env.PyObject_SetAttrString(m, om, dh+76223, on)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dj + 17868
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dj + 49329
	eD = b + 48
	oq = m.Env.PyOS_snprintf(m, eD, int32(200), dj+66380, b+eC)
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
	eJ = m.Env.PyBytes_FromStringAndSize(m, eI+95378, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[32]))) = eJ
	if eJ == 0 {
		c = eH
		d = 1
		goto a
	}
	eK = 0
	eL = m.G1
	eM = m.Env.PyUnicode_FromStringAndSize(m, eL+95378, eK)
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
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(ot+157632+dm))))
	bF = eO
	cP = ou | 65280
	bu = dm + 1
ce:
	if cP&1 == 0 {
		goto cf
	}
	ov = m.G1
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(ov+157632+bu))))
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
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(oA+157136+cT))))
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
	eR = ox + 157632 + bu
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
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(oy+157632+bu+2))))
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
	m.Env.PyErr_SetString(m, vJ, vH+64509)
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
	oN = *(*int32)(unsafe.Add(a, uint32(oM+832708+du)))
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
	fc = Fn2436(m, 0, fb+669584, b4)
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
	*(*int32)(unsafe.Add(a, uint32(oD+832708+cT+140))) = cV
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
	o1 = m.Env.PyDict_GetItemString(m, dw, o0+17868)
	a = m.M
	if o1 != 0 {
		goto ct
	}
	fg = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[27])))
	o3 = m.Env.PyDict_SetItemString(m, dw, fg+17868, o2)
	a = m.M
	if o3 < 0 {
		goto g
	}
ct:
	o4 = Fn2437(m)
	a = m.M
	if o4 < 0 {
		goto g
	}
	o5 = Fn2438(m)
	a = m.M
	if o5 < 0 {
		goto g
	}
	o6 = Fn2439(m)
	a = m.M
	if o6 < 0 {
		goto g
	}
	o7 = Fn2440(m)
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
	aW = Fn2441(m, pa, b+48, 2)
	a = m.M
	if aW == 0 {
		goto g
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[47])))
	cW = 1
	fj = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[46])))
	bG = Fn2442(m, aW, fj)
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
	bH = Fn2442(m, aW, fi)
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
	aH = Fn2441(m, pi, b+48, 3)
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
	bJ = Fn2442(m, aH, fu)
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
	bK = Fn2442(m, aH, ft)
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
	bL = Fn2442(m, aH, fs)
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
	bv = Fn2441(m, pt, b+48, dA)
	a = m.M
	if bv == 0 {
		c = dA
		d = 4
		goto a
	}
	fH = 4
	pu = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[53])))
	bM = Fn2442(m, bv, fI)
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
	aX = Fn2441(m, pA, b+48, 2)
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
	bN = Fn2442(m, aX, fQ)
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
	bO = Fn2442(m, aX, fP)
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
	bw = Fn2441(m, pI, b+48, f0)
	a = m.M
	if bw == 0 {
		c = f0
		d = 6
		goto a
	}
	f1 = 6
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[58])))
	bP = Fn2442(m, bw, pK)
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
	bx = Fn2441(m, pP, b+48, dC)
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
	bQ = Fn2442(m, bx, pR)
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
	bR = Fn2443(m, pW)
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
	T = Fn2444(m, aa)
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
	Y = Fn2447(m, kQ, F)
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
	a5 = Fn2446(m, aZ, aL, iS, iS, dS, r0, r1)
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
	r3 = m.Env.PyDict_SetItemString(m, a5, r2+76538, ag)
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
	pZ = m.G11
	p0 = m.Env.PyDict_SetItem(m, W, pY, pZ)
	a = m.M
	if p0 < gm {
		goto ah
	}
	ao = Fn2445(m, T, W)
	a = m.M
	if ao == 0 {
		goto ah
	}
	gn = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[67])))
	p1 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[64])))
	ab = Fn2446(m, ao, T, gq, gq, W, p1, gn)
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
	p3 = m.Env.PyDict_SetItemString(m, ab, p2+76538, aa)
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
	bS = Fn2443(m, qs)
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
	H = Fn2444(m, ad)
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
	ac = Fn2447(m, g0, H)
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
	U = Fn2446(m, ac, H, g2, g2, g1, qt, qu)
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
	qw = m.Env.PyDict_SetItemString(m, U, qv+76538, ad)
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
	aP = Fn2448(m, b5+669440, qJ, qK, qL, qM)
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
	bf = Fn2449(m, ac, qW, H, U, hl)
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
	Fn2450(m, aD, bf)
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
	bT = Fn2443(m, q2)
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
	V = Fn2444(m, ae)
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
	af = Fn2447(m, dL, V)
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
	X = Fn2446(m, af, V, hD, hD, 0, q3, q4)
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
	q6 = m.Env.PyDict_SetItemString(m, X, q5+76538, ae)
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
	aQ = Fn2448(m, b7+669456, rg, rh, ri, rj)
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
	bg = Fn2449(m, af, rt, V, X, hT)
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
	Fn2450(m, aI, bg)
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
	b9 = Fn2443(m, rz)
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
	bU = Fn2451(m, b9, b+52, -2147483647, h7)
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
	ca = Fn2443(m, rG)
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
	bV = Fn2451(m, ca, b+52, -2147483647, ig)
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
	aK = Fn2444(m, ap)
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
	aY = Fn2447(m, iq, aK)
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
	a4 = Fn2446(m, aY, aK, is, is, ir, rO, rP)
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
	rR = m.Env.PyDict_SetItemString(m, a4, rQ+76538, ap)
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
	bA = Fn2449(m, aY, rT, aK, a4, dR)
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
	bW = Fn2443(m, rZ)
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
	aL = Fn2444(m, ag)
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
	aZ = Fn2447(m, iN, aL)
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
	bB = Fn2449(m, aZ, r5, aL, a5, dU)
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
	sa = m.G15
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
	B = Fn2444(m, ah)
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
	C = Fn2447(m, i9, B)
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
	e = Fn2446(m, C, B, jb, jb, c6, sc, c6)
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
	se = m.Env.PyDict_SetItemString(m, e, sd+76538, ah)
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
	a0 = Fn2448(m, cc+669472, ss, st, su, sv)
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
	a7 = Fn2448(m, cd+669488, sF, sG, sH, sI)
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
	a9 = Fn2448(m, cf+669504, sS, sT, sU, sV)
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
	bb = Fn2448(m, ch+669520, s5, s6, s7, s8)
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
	bC = Fn2449(m, C, tg, B, e, jO)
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
	bX = Fn2443(m, tm)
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
	D = Fn2444(m, ai)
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
	I = Fn2447(m, j7, D)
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
	E = Fn2446(m, I, D, j9, j9, ka, tn, ka)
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
	tp = m.Env.PyDict_SetItemString(m, E, to+76538, ai)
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
	aT = Fn2448(m, cj+669536, tK, tL, tM, tN)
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
	bi = Fn2449(m, I, tW, D, E, 0)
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
	Fn2450(m, aj, bi)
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
	bY = Fn2443(m, t2)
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
	F = Fn2444(m, ar)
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
	J = Fn2446(m, Y, F, kS, kS, d4, t3, d4)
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
	t5 = m.Env.PyDict_SetItemString(m, J, t4+76538, ar)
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
	aU = Fn2448(m, ck+669552, uj, uk, ul, um)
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
	bj = Fn2449(m, Y, uv, F, J, lb)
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
	Fn2450(m, aA, bj)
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
	bZ = Fn2443(m, uB)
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
	G = Fn2444(m, al)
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
	Z = Fn2447(m, lw, G)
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
	K = Fn2446(m, Z, G, ly, ly, d6, uC, d6)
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
	uE = m.Env.PyDict_SetItemString(m, K, uD+76538, al)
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
	aV = Fn2448(m, cl+669568, uZ, u0, u1, u2)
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
	bk = Fn2449(m, Z, vb, G, K, lW)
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
	Fn2450(m, aB, bk)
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
	b0 = Fn2443(m, vh)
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
	aN = Fn2444(m, am)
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
	bc = Fn2447(m, mf, aN)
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
	bl = Fn2446(m, bc, aN, mh, mh, mg, vi, vj)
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
	vl = m.Env.PyDict_SetItemString(m, bl, vk+76538, am)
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
	bD = Fn2449(m, bc, vn, aN, bl, mm)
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
	vs = m.G49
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
	aM = Fn2444(m, an)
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
	a1 = Fn2447(m, mC, aM)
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
	bd = Fn2446(m, a1, aM, mD, mD, ed, vu, vv)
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
	vx = m.Env.PyDict_SetItemString(m, bd, vw+76538, an)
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
	bE = Fn2449(m, a1, vz, aM, bd, mH)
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
	m.Env.PyErr_SetString(m, vR, vP+17863)
	a = m.M
	goto i
b9:
	og = 0
	goto ca
}
func Fn8717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aY, n8, b, fi, n9, oa, fj, fk, bH, fl, ob, fm, cG, fn, fo, bI int32
	var oc, od, oe, of, dF, fp, fq, fr, og, oh, oi, cH, fs, cI, ft, I int32
	var cJ, oj, dG, cK, dH, Q, ok, ol, fu, fv, g, c, bJ, f, aZ, fw int32
	var om, on, a0, dI, fx, fy, fz, oo, op, oq, or, os, ot, ou, ov, fA int32
	var fB, ow, ar, bK, fC, dJ, ox, oy, bL, oz, ad, fD, fE, fF, fG, as int32
	var fH, oA, oB, oC, oD, oE, fI, fJ, fK, oF, oG, a1, dK, fL, fM, fN int32
	var oH, oI, oJ, oK, oL, oM, oN, oO, fO, fP, oP, a2, a3, oQ, oR, bM int32
	var bN, fQ, fR, dL, dM, fS, fT, ae, cL, at, cM, N, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, oS, oT, E, f3, dN, f4, f5, f6, cN, f7, f8 int32
	var f9, oU, oV, a4, dO, ga, gb, gc, oW, oX, oY, oZ, o0, o1, o2, o3 int32
	var gd, ge, o4, au, bO, gf, dP, o5, o6, bP, o7, dQ, gg, gh, gi, gj int32
	var gk, gl, F, A, o8, gm, o9, pa, pb, pc, bQ, dR, gn, gp, pd, pe int32
	var pf, pg, ph, pi, gq, gr, pj, pk, pl, pm, pn, gs, po, gt, pp, bR int32
	var gu, pq, gv, pr, gw, ps, pt, cO, cP, gx, gy, gz, gA, a5, bS, gB int32
	var gC, dS, gD, gE, gF, gG, gH, gI, gJ, a6, gK, pu, pv, a7, dT, gL int32
	var gM, gN, pw, px, py, pz, pA, pB, pC, pD, gO, gP, pE, av, gQ, bT int32
	var gR, bU, cQ, gS, gT, pF, gU, pG, gV, pH, pI, h, bV, dU, dV, a8 int32
	var a9, x, ba, aw, pJ, dW, ax, pK, gW, dX, gX, dY, gY, pL, bb, X int32
	var Y, gZ, pM, pN, bc, bd, g0, g1, dZ, d0, g2, g3, cR, cS, ay, af int32
	var B, g4, g5, g6, g7, g8, pO, pP, g9, ha, cT, hb, pQ, hc, d1, hd int32
	var he, bW, d2, pR, pS, pT, pU, d3, hf, hg, pV, pW, pX, bX, hh, d4 int32
	var hi, d5, hj, hk, J, hl, hm, d6, pY, d7, R, hn, ho, hp, hq, pZ int32
	var hr, hs, p0, p1, p2, ht, hu, p3, p4, hv, hw, j, hx, hy, i, hz int32
	var hA, hB, hC, hD, hE, hF, hG, hH, p5, p6, cU, cV, hI, hJ, hK, az int32
	var S, hL, cW, hM, hN, hO, cX, hP, hQ, hR, hS, hT, hU, p7, cY, aA int32
	var ag, p8, hV, p9, qa, qb, qc, qd, d8, hW, d9, hX, qe, hY, ea, hZ int32
	var qf, qg, eb, h0, Z, h1, h2, qh, ec, qi, bY, h3, h4, qj, qk, ql int32
	var h5, be, bf, h6, h7, ed, ee, h8, h9, aB, ah, cZ, c0, bZ, ia, ib int32
	var ic, id, ef, ie, ig, ih, qm, qn, bg, eg, ii, ij, ik, qo, qp, qq int32
	var qr, qs, qt, qu, qv, il, im, qw, aC, in, io, eh, qx, qy, b0, qz int32
	var T, ip, iq, ei, ir, is, it, iu, aD, iv, qA, qB, qC, qD, qE, iw int32
	var ix, iy, qF, qG, bh, ej, iz, iA, iB, qH, qI, qJ, qK, qL, qM, qN int32
	var qO, iC, iD, qP, bi, bj, qQ, qR, b1, b2, iE, iF, ek, el, iG, iH int32
	var c1, aE, c2, ai, O, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, qS, qT int32
	var C, iR, em, iS, iT, iU, iV, iW, iX, iY, qU, qV, bk, en, iZ, i0 int32
	var i1, qW, qX, qY, qZ, q0, q1, q2, q3, i2, i3, q4, aF, b3, i4, eo int32
	var q5, q6, b4, q7, b5, i5, i6, i7, i8, i9, ja, D, d, jb, q8, q9 int32
	var bl, ep, jc, ra, rb, rc, rd, re, jd, je, jf, rf, rg, rh, ri, rj int32
	var rk, rl, rm, jg, jh, rn, aG, e, ji, jj, ro, jk, rp, rq, rr, rs int32
	var b6, eq, jl, jm, rt, jn, ru, rv, rw, rx, ry, jo, rz, jp, rA, b7 int32
	var jq, rB, jr, rC, js, rD, rE, rF, b8, er, jt, ju, rG, jv, rH, rI int32
	var rJ, rK, rL, jw, rM, jx, rN, b9, jy, rO, jz, rP, rQ, rR, jA, rS int32
	var rT, jB, es, rU, jC, jD, rV, rW, rX, rY, rZ, r0, r1, r2, jE, jF int32
	var r3, P, jG, jH, aH, r4, et, aI, r5, jI, eu, jJ, ev, jK, r6, aJ int32
	var K, G, jL, jM, jN, jO, r7, r8, r9, sa, aj, jP, ak, jQ, jR, jS int32
	var jT, sb, sc, bm, ew, jU, jV, jW, sd, se, sf, sg, sh, si, sj, sk int32
	var jX, jY, sl, aK, y, jZ, j0, j1, j2, j3, j4, j5, sm, sn, so, sp int32
	var al, j6, j7, j8, j9, ka, kb, sq, sr, bn, ex, kc, kd, ke, ss, st int32
	var su, sv, sw, sx, sy, sz, kf, kg, sA, bo, bp, sB, sC, sD, bq, ca int32
	var kh, ki, ey, ez, kj, kk, am, c3, aL, c4, U, kl, km, kn, ko, kp int32
	var kq, kr, ks, kt, sE, sF, eA, ku, eB, kv, kw, kx, ky, kz, z, kA int32
	var sG, sH, br, eC, kB, kC, kD, sI, sJ, sK, sL, sM, sN, sO, sP, kE int32
	var kF, sQ, aM, kG, kH, eD, sR, kI, sS, cb, sT, cc, kJ, kK, eE, kL int32
	var kM, kN, kO, kP, kQ, kR, kS, kT, kU, sU, sV, sW, sX, sY, eF, H int32
	var aa, L, c5, kV, kW, kX, kY, kZ, c6, k0, k1, k2, c7, k3, k4, k5 int32
	var cd, sZ, aN, an, s0, k6, s1, s2, s3, s4, s5, eG, k7, eH, k8, s6 int32
	var k9, eI, la, s7, s8, eJ, s9, c8, lb, c9, lc, ld, le, da, lf, lg int32
	var lh, li, lj, lk, db, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, ao int32
	var k, ta, lv, eK, tb, tc, td, te, ce, eL, lw, lx, tf, ly, tg, th int32
	var ti, tj, tk, lz, tl, lA, tm, cf, lB, tn, lC, dc, eM, to, tp, ab int32
	var cg, tq, tr, bs, ch, lD, lE, eN, eO, lF, lG, aO, dd, ci, de, ts int32
	var tt, cj, lH, lI, eP, df, lJ, lK, bt, bu, dg, tu, tv, ap, lL, tw int32
	var tx, ck, ty, tz, tA, tB, bv, cl, lM, lN, eQ, eR, lO, lP, aP, cm int32
	var dh, di, tC, tD, bw, lQ, lR, lS, lT, eS, lU, lV, lW, lX, eT, tE int32
	var lY, tF, tG, bx, by, lZ, l5, eU, eV, l6, l7, aQ, cn, dj, dk, l8 int32
	var l9, ma, mb, mc, md, bz, dl, me, mf, mg, mh, mi, mj, mk, ml, mm int32
	var eW, eX, V, mn, tH, dm, mo, tI, mp, mq, tJ, tK, eY, bA, tL, tM int32
	var eZ, e0, mr, ms, mt, mu, co, bB, mv, mw, tN, tO, cp, mx, my, mz int32
	var mA, mB, mC, cq, tP, mD, mE, W, cr, dn, mF, mG, mH, ac, mI, tQ int32
	var mJ, mK, mL, e1, mM, cs, mN, e2, mO, ct, mP, cu, mQ, mR, mS, do int32
	var mT, mU, mV, mW, mX, mY, bC, dp, dq, tR, tS, dr, mZ, m0, m1, m2 int32
	var m3, m4, e3, cv, m5, ds, m6, m7, m8, m9, na, nb, nc, nd, ne, nf int32
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, cw, l, n, o, p int32
	var q, r, s, t, u, v, w, ng, nh, ni, ff, tT, nj, nk, tU, tV int32
	var tW, bD, bE, aq, aR, dt, du, fg, bF, bG, dv, dw, dx, dy, dz, dA int32
	var nl, nm, dB, nn, no, dC, np, nq, nr, ns, nt, nu, nv, fh, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, nw, nx, dD, dE, aS, aT, aU, aV, aW int32
	var aX, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ int32
	var tX, tY, nK, nL, tZ, t0, nM, nN, t1, t2, nO, nP, t3, t4, nQ, nR int64
	var t5, t6, nS, nT, t7, t8, nU, nV, t9, ua, nW, nX, ub, uc, nY, nZ int64
	var ud, ue, n0, n1, uf, ug, n2, n3, uh, ui, n4, n5, uj, uk, n6, n7 int64
	var ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw float64
	_, _, _, _, _, _, _, _, _, _, _, _ = of, oi, oE, pi, pU, pX, p2, qE, re, sY, tS, tW
	aY = 0
	n8 = m.G0
	b = n8 - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aY
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n9 = m.G31
	if fi == n9 {
		goto cy
	}
	oa = m.G30
	if fi != oa {
		goto cz
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fj != 2 {
		bI = fj
		goto a1
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fl {
		fm = fk
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fl + 1
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fm = ob
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bH
	cG = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fn {
		g = cG
		c = bH
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fn + 1
	g = cG
	c = bH
u:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bJ
	f = m.Env.PyList_New(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	if f != 0 {
		goto cB
	}
	aZ = 0
	l = b
	n = c
	o = g
	p = 223
	q = bJ
	r = aZ
	s = aZ
	t = aZ
	u = aZ
	v = aZ
	w = aZ
a:
	aR = l
	dt = n
	du = o
	fg = p
	bF = q
	bG = r
	dv = s
	dw = t
	dx = u
	dy = v
	dz = w
a2:
	dA = *(*int32)(unsafe.Add(a, uint32(aR)+220))
	if dA == 0 {
		goto E
	}
	nl = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nl {
		goto E
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nm
	if nm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
E:
	dB = *(*int32)(unsafe.Add(a, uint32(aR)+216))
	if dB == 0 {
		goto F
	}
	nn = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < nn {
		goto F
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = no
	if no != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
F:
	dC = *(*int32)(unsafe.Add(a, uint32(aR)+212))
	if dC == 0 {
		goto G
	}
	np = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < np {
		goto G
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = nq
	if nq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
G:
	if bG == 0 {
		goto H
	}
	nr = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nr {
		goto H
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ns
	if ns != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
H:
	if bF == 0 {
		goto I
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nt {
		goto I
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nu
	if nu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
I:
	nv = m.G1
	Fn8610(m, nv+5316, fg, nv+2627)
	a = m.M
	fh = 0
	if dt == fh {
		dD = fh
		dE = aR
		aS = du
		aT = dv
		aU = dw
		aV = dx
		aW = dy
		aX = dz
		goto J
	}
	cx = fh
	cy = aR
	cz = dt
	cA = du
	cB = dv
	cC = dw
	cD = dx
	cE = dy
	cF = dz
a3:
	nw = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < nw {
		dD = cx
		dE = cy
		aS = cA
		aT = cB
		aU = cC
		aV = cD
		aW = cE
		aX = cF
		goto J
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = nx
	if nx != 0 {
		dD = cx
		dE = cy
		aS = cA
		aT = cB
		aU = cC
		aV = cD
		aW = cE
		aX = cF
		goto J
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	dD = cx
	dE = cy
	aS = cA
	aT = cB
	aU = cC
	aV = cD
	aW = cE
	aX = cF
J:
	if aS == 0 {
		goto K
	}
	ny = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ny {
		goto K
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = nz
	if nz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
K:
	if aX == 0 {
		goto L
	}
	nA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nA {
		goto L
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nB
	if nB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
L:
	if aW == 0 {
		goto M
	}
	nC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nC {
		goto M
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nD
	if nD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
M:
	if aV == 0 {
		goto N
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nE {
		goto N
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nF
	if nF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
N:
	if aU == 0 {
		goto O
	}
	nG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nG {
		goto O
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nH
	if nH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
O:
	if aT == 0 {
		goto P
	}
	nI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nI {
		goto P
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nJ
	if nJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
P:
	m.G0 = dE + 224
	return dD
e:
	aq = 0
	aR = b
	dt = aq
	du = bD
	fg = bE
	bF = aq
	bG = aq
	dv = aq
	dw = aq
	dx = aq
	dy = aq
	dz = aq
	goto a2
a4:
	nh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nh {
		goto a5
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ni
	if ni != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a5:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ff
	tT = Fn8700(m)
	a = m.M
	if tT != 0 {
		bD = ff
		bE = cJ
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ng
	nj = m.G1
	if cK != 0 {
		goto cC
	}
	nk = 24961
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nj + nk
	tU = m.G24
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = m.Env.PyErr_Format(m, tV, nj+48057, b+160)
	a = m.M
	bD = ff
	bE = cJ
	goto e
cz:
	I = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = I
	cJ = 222
	if I != 0 {
		goto cE
	}
	bD = 0
	bE = cJ
	goto e
cF:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fs {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fs + 1
cG:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ft {
		g = cI
		c = cH
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ft + 1
	g = cI
	c = cH
	goto u
a1:
	if bI < 3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	oc = m.G1
	od = m.G24
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, oc+94881, b+128)
	a = m.M
	bD = 0
	bE = 222
	goto e
cy:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fo == 2 {
		goto cF
	}
	bI = fo
	goto a1
cH:
	dF = 0
	fp = 222
	if bI < dF {
		bD = dF
		bE = fp
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI
	fq = m.G1
	if bI != 0 {
		goto cI
	}
	fr = 24961
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fq + fr
	og = m.G24
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_Format(m, oh, fq+48057, b+144)
	a = m.M
	bD = dF
	bE = fp
	goto e
cI:
	fr = 95378
	goto cJ
cE:
	oj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(oj)+112))
	cK = m.T0[dG].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cK
	if cK == 0 {
		ng = 0
		goto a4
	}
	dH = m.T0[dG].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dH
	if dH == 0 {
		ng = 1
		goto a4
	}
	Q = 0
	ok = m.T0[dG].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	ol = Fn8701(m, ok)
	a = m.M
	if ol < Q {
		aR = b
		dt = Q
		du = Q
		fg = cJ
		bF = Q
		bG = Q
		dv = Q
		dw = Q
		dx = Q
		dy = Q
		dz = Q
		goto a2
	}
	fu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fu {
		goto a6
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fv
	if fv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	g = dH
	c = cK
	goto u
cB:
	fw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	om = m.G34
	on = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[132])))
	if fw != om {
		goto cK
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dI&1 == 0 {
		goto cL
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fx {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fx + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = a0
	bK = a0
cN:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(fC)+56))
	if dJ == 0 {
		goto a7
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if ox == 0 {
		goto a7
	}
	oy = m.G5
	bL = m.Env.PySlice_New(m, g, bK, oy)
	a = m.M
	if bL == 0 {
		goto a8
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	ad = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fD {
		goto a9
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fE
	if fE != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ad
	if ad == 0 {
		fe = bJ
		goto Q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fF {
		goto ba
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fG
	if fG != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ba:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = as
	fH = m.Env.PySequence_Contains(m, l4, ad)
	a = m.M
	if as <= fH {
		goto cO
	}
	e9 = g
	fa = 225
	fb = 0
	fc = as
bb:
	fd = 0
	l = b
	n = c
	o = e9
	p = fa
	q = fb
	r = fc
	s = fd
	t = fd
	u = fd
	v = ad
	w = f
	goto a
Q:
	cw = 0
	l = b
	n = c
	o = g
	p = 224
	q = fe
	r = cw
	s = cw
	t = cw
	u = cw
	v = cw
	w = f
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ar
	if ar == 0 {
		fe = bJ
		goto Q
	}
	bK = ar
	goto cN
cP:
	fA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fy != 0 {
		goto cQ
	}
	fB = fA
cR:
	ow = m.Env.PyLong_FromLong(m, fB+1)
	a = m.M
	ar = ow
	goto h
cK:
	ot = m.G33
	if fw != ot {
		goto cS
	}
	ul = *(*float64)(unsafe.Add(a, uint32(g)+8))
	ou = m.Env.PyFloat_FromDouble(m, base.F64_add(ul, float64(1)))
	a = m.M
	ar = ou
	goto h
cL:
	fy = dI & 2
	fz = int32(uint32(dI) >> 3)
	if fz == 1 {
		goto cP
	}
	if fz != 2 {
		goto cT
	}
	tX = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	tY = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	nK = tX<<30 | tY
	if fy != 0 {
		goto cU
	}
	nL = nK
cV:
	oo = m.Env.PyLong_FromLongLong(m, nL+1)
	a = m.M
	ar = oo
	goto h
cT:
	op = m.G34
	oq = *(*int32)(unsafe.Add(a, uint32(op)+48))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.T0[or].(func(*base.Module, int32, int32) int32)(m, g, a0)
	a = m.M
	ar = os
	goto h
cU:
	nL = 0 - nK
	goto cV
cS:
	ov = m.Env.PyNumber_Add(m, g, a0)
	a = m.M
	ar = ov
	goto h
cQ:
	fB = 0 - fA
	goto cR
cO:
	if fH == 1 {
		goto cW
	}
	F = g
	A = ad
cX:
	o8 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[133])))
	if A == gm {
		goto R
	}
	o9 = m.G5
	if A == o9 {
		goto S
	}
	pa = *(*int32)(unsafe.Add(a, uint32(A)+4))
	pb = m.G20
	if pa != pb {
		goto cY
	}
	pc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if pc != 1 {
		goto S
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dR = bQ & 32
	gn = int32(uint32(bQ)>>2) & 7
	if gn == 1 {
		goto cZ
	}
	if gn != 2 {
		goto c0
	}
	if dR == 0 {
		goto c1
	}
	if bQ&64 != 0 {
		goto c2
	}
	gp = 28
c3:
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(A+gp))))
	bR = pd
v:
	if bR == 93 {
		goto R
	}
S:
	pF = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[134])))
	pG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(pG)+72))
	if gV == 0 {
		goto c4
	}
	pH = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, f, gU)
	a = m.M
	h = pH
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	if h != 0 {
		goto c6
	}
	nd = 233
	ne = 0
	nf = as
c7:
	e4 = 0
	l = b
	n = c
	o = F
	p = nd
	q = ne
	r = nf
	s = e4
	t = e4
	u = e4
	v = A
	w = f
	goto a
a8:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fI
	fe = fI
	goto Q
a7:
	oA = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = oA
	oB = m.G1
	oC = m.G10
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, oB+58379, b)
	a = m.M
	goto a8
T:
	e9 = e6
	fa = e7
	fb = e8
	fc = 0
	goto bb
U:
	e6 = E
	e7 = 227
	e8 = e5
	goto T
bc:
	nd = gS
	ne = gT
	nf = 0
	goto c7
R:
	pr = m.G5
	if l2 != pr {
		goto c8
	}
	a6 = f
c9:
	gK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pu = m.G34
	pv = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[132])))
	if gK != pu {
		goto da
	}
	dT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dT&1 == 0 {
		goto db
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gL {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gL + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a7
	gQ = a7
dd:
	bT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bT
	if bT == 0 {
		goto bd
	}
	gR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gR {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gR + 1
de:
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = gQ
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = a6
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bU
	cx = bT
	cy = b
	cz = c
	cA = F
	cB = bU
	cC = bU
	cD = bU
	cE = A
	cF = a6
	goto a3
cY:
	gu = 0
	pq = m.Env.PyObject_RichCompare(m, A, gm, int32(2))
	a = m.M
	gv = Fn8702(m, pq)
	a = m.M
	if gu <= gv {
		goto df
	}
	gS = 229
	gT = gu
	goto bc
c0:
	if dR == 0 {
		goto dg
	}
	if bQ&64 != 0 {
		goto dh
	}
	gs = 28
di:
	gt = A + gs
dj:
	pp = *(*int32)(unsafe.Add(a, uint32(gt)))
	bR = pp
	goto v
c1:
	pm = *(*int32)(unsafe.Add(a, uint32(A)+28))
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(pm))))
	bR = pn
	goto v
cZ:
	if dR == 0 {
		goto dk
	}
	if bQ&64 != 0 {
		goto dl
	}
	gr = 28
dm:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(A+gr))))
	bR = pj
	goto v
be:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gq
	e5 = gq
	goto U
bf:
	pe = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pe
	pf = m.G1
	pg = m.G10
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_Format(m, ph, pf+58379, b+16)
	a = m.M
	goto be
cW:
	fJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < fJ {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = fJ + 1
dn:
	fK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oF = m.G34
	oG = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[132])))
	if fK != oF {
		goto do
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dK&1 == 0 {
		goto dp
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fL {
		a3 = a1
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fL + 1
	a3 = a1
bg:
	oQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	oR = m.G21
	if oQ == oR {
		goto dq
	}
	ae = 0
	cL = -2147483646
	at = l3
	cM = b + 180
V:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ae
	N = Fn8622(m, at, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = N
	if ae == 0 {
		goto W
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fU {
		goto W
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fV
	if fV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
W:
	fW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fW {
		goto bh
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fX
	if fX != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bh:
	fY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fY {
		goto bi
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fZ
	if fZ != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bi:
	f0 = 226
	if N != 0 {
		goto dr
	}
	e6 = g
	e7 = f0
	e8 = 0
	goto T
i:
	if a2 != 0 {
		a3 = a2
		goto bg
	}
	e9 = g
	fa = 226
	fb = l3
	fc = as
	goto bb
ds:
	fO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fM != 0 {
		goto dt
	}
	fP = fO
du:
	oP = m.Env.PyLong_FromLong(m, fP+1)
	a = m.M
	a2 = oP
	goto i
do:
	oM = m.G33
	if fK != oM {
		goto dv
	}
	um = *(*float64)(unsafe.Add(a, uint32(g)+8))
	oN = m.Env.PyFloat_FromDouble(m, base.F64_add(um, float64(1)))
	a = m.M
	a2 = oN
	goto i
dp:
	fM = dK & 2
	fN = int32(uint32(dK) >> 3)
	if fN == 1 {
		goto ds
	}
	if fN != 2 {
		goto dw
	}
	tZ = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	t0 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	nM = tZ<<30 | t0
	if fM != 0 {
		goto dx
	}
	nN = nM
dy:
	oH = m.Env.PyLong_FromLongLong(m, nN+1)
	a = m.M
	a2 = oH
	goto i
dw:
	oI = m.G34
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+48))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.T0[oK].(func(*base.Module, int32, int32) int32)(m, g, a1)
	a = m.M
	a2 = oL
	goto i
dx:
	nN = 0 - nM
	goto dy
dv:
	oO = m.Env.PyNumber_Add(m, g, a1)
	a = m.M
	a2 = oO
	goto i
dt:
	fP = 0 - fO
	goto du
dq:
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fQ {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fQ + 1
dz:
	fR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fR {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fR + 1
dA:
	dL = 3
	dM = b + 176
	fS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < fS {
		ae = bN
		cL = dL
		at = bM
		cM = dM
		goto V
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = fT
	if fT != 0 {
		ae = bN
		cL = dL
		at = bM
		cM = dM
		goto V
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	ae = bN
	cL = dL
	at = bM
	cM = dM
	goto V
dr:
	f1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f1 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = f1 + 1
dB:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f2
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	E = m.Env.PyObject_VectorcallMethod(m, oT, b+176, int32(-2147483647), f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = E
	f3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if f3 < 1073741824 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
X:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN
	if E != 0 {
		goto dD
	}
	e6 = g
	e7 = f0
	e8 = cN
	goto T
dC:
	dN = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN == 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	f5 = dN
dF:
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f6
	if f6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto X
dE:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f4 {
		goto X
	}
	f5 = f4
	goto dF
dD:
	f7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f7 {
		goto bj
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f8
	if f8 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bj:
	f9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oU = m.G34
	oV = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[132])))
	if f9 != oU {
		goto dG
	}
	dO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dO&1 == 0 {
		goto dH
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ga {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ga + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a4
	bO = a4
dJ:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gf)+56))
	if dP == 0 {
		goto bf
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if o5 == 0 {
		goto bf
	}
	o6 = m.G5
	bP = m.Env.PySlice_New(m, E, bO, o6)
	a = m.M
	if bP == 0 {
		goto be
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	dQ = m.T0[o7].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gg {
		goto bk
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gh
	if gh != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dQ
	if dQ == 0 {
		e5 = cN
		goto U
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gi {
		goto bl
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gj
	if gj != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gk {
		goto bm
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gl
	if gl != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	F = E
	A = dQ
	goto cX
j:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = au
	if au == 0 {
		e5 = cN
		goto U
	}
	bO = au
	goto dJ
dK:
	gd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if gb != 0 {
		goto dL
	}
	ge = gd
dM:
	o4 = m.Env.PyLong_FromLong(m, ge+1)
	a = m.M
	au = o4
	goto j
dG:
	o1 = m.G33
	if f9 != o1 {
		goto dN
	}
	un = *(*float64)(unsafe.Add(a, uint32(E)+8))
	o2 = m.Env.PyFloat_FromDouble(m, base.F64_add(un, float64(1)))
	a = m.M
	au = o2
	goto j
dH:
	gb = dO & 2
	gc = int32(uint32(dO) >> 3)
	if gc == 1 {
		goto dK
	}
	if gc != 2 {
		goto dO
	}
	t1 = int64(*(*uint32)(unsafe.Add(a, uint32(E)+16)))
	t2 = int64(*(*uint32)(unsafe.Add(a, uint32(E)+12)))
	nO = t1<<30 | t2
	if gb != 0 {
		goto dP
	}
	nP = nO
dQ:
	oW = m.Env.PyLong_FromLongLong(m, nP+1)
	a = m.M
	au = oW
	goto j
dO:
	oX = m.G34
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+48))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = m.T0[oZ].(func(*base.Module, int32, int32) int32)(m, E, a4)
	a = m.M
	au = o0
	goto j
dP:
	nP = 0 - nO
	goto dQ
dN:
	o3 = m.Env.PyNumber_Add(m, E, a4)
	a = m.M
	au = o3
	goto j
dL:
	ge = 0 - gd
	goto dM
c2:
	gp = 20
	goto c3
dk:
	pk = *(*int32)(unsafe.Add(a, uint32(A)+28))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk))))
	bR = pl
	goto v
dl:
	gr = 20
	goto dm
dg:
	po = *(*int32)(unsafe.Add(a, uint32(A)+28))
	gt = po
	goto dj
dh:
	gs = 20
	goto di
df:
	if gv == 0 {
		goto S
	}
	goto R
c8:
	gw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gw {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gw + 1
dR:
	ps = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pt = m.G21
	if ps == pt {
		goto dS
	}
	a5 = 0
	bS = l2
	gB = b + 180
	gC = -2147483647
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a5
	dS = Fn8622(m, bS, gB, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dS
	if a5 == 0 {
		goto Y
	}
	gD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gD {
		goto Y
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gE
	if gE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Y:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gG {
		goto bn
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gH
	if gH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if dS != 0 {
		goto dU
	}
	gS = 231
	gT = gF
	goto bc
dS:
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gx {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gx + 1
dV:
	gy = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gy {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gy + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cP
	gz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gz {
		goto bo
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gA
	if gA != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
bo:
	a5 = cO
	bS = cP
	gB = b + 176
	gC = 2
	goto dT
dU:
	gI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gI {
		goto bp
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gJ
	if gJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	a6 = dS
	goto c9
bd:
	cQ = 0
	l = b
	n = c
	o = F
	p = 232
	q = cQ
	r = as
	s = cQ
	t = cQ
	u = cQ
	v = A
	w = a6
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = av
	if av == 0 {
		goto bd
	}
	gQ = av
	goto dd
dX:
	gO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if gM != 0 {
		goto dY
	}
	gP = gO
dZ:
	pE = m.Env.PyLong_FromLong(m, gP+1)
	a = m.M
	av = pE
	goto k
da:
	pB = m.G33
	if gK != pB {
		goto d0
	}
	uo = *(*float64)(unsafe.Add(a, uint32(F)+8))
	pC = m.Env.PyFloat_FromDouble(m, base.F64_add(uo, float64(1)))
	a = m.M
	av = pC
	goto k
db:
	gM = dT & 2
	gN = int32(uint32(dT) >> 3)
	if gN == 1 {
		goto dX
	}
	if gN != 2 {
		goto d1
	}
	t3 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	t4 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	nQ = t3<<30 | t4
	if gM != 0 {
		goto d2
	}
	nR = nQ
d3:
	pw = m.Env.PyLong_FromLongLong(m, nR+1)
	a = m.M
	av = pw
	goto k
d1:
	px = m.G34
	py = *(*int32)(unsafe.Add(a, uint32(px)+48))
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.T0[pz].(func(*base.Module, int32, int32) int32)(m, F, a7)
	a = m.M
	av = pA
	goto k
d2:
	nR = 0 - nQ
	goto d3
d0:
	pD = m.Env.PyNumber_Add(m, F, a7)
	a = m.M
	av = pD
	goto k
dY:
	gP = 0 - gO
	goto dZ
c4:
	pI = m.Env.PyObject_GetAttr(m, f, gU)
	a = m.M
	h = pI
	goto c5
c6:
	bV = b + 180
	dU = b + 176 | 4
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dV
	a8 = F
	a9 = A
	x = dV
	ba = dV
d4:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	dW = pJ
d5:
	ax = *(*int32)(unsafe.Add(a, uint32(dW)))
	if ax == 0 {
		goto d6
	}
	pK = m.G5
	if ax != pK {
		goto d7
	}
d6:
	gW = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	if gW != 0 {
		dW = gW
		goto d5
	}
	dX = 0
	bb = dX
	X = dX
	Y = dX
d8:
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gZ {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gZ + 1
d9:
	pM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pN = m.G21
	if pM == pN {
		goto ea
	}
	cR = -2147483646
	cS = bV
	ay = l1
	af = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = af
	B = Fn8622(m, ay, cS, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = B
	if af == 0 {
		goto aa
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g4 {
		goto aa
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g5
	if g5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g6 {
		goto bq
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g7
	if g7 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bq:
	if B == 0 {
		goto br
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	pO = m.G31
	if g8 == pO {
		goto eb
	}
	pP = m.G30
	if g8 != pP {
		goto ec
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if g9 != 2 {
		bW = g9
		goto bs
	}
	ha = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < hb {
		hc = ha
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = hb + 1
	pQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hc = pQ
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cT
	d1 = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < hd {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hd + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d1
	d5 = cT
bt:
	hj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hj {
		goto bu
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hk
	if hk != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	j = d5
ab:
	if ba == 0 {
		goto ac
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hx {
		goto ac
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hy
	if hy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hz = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hz {
		goto bv
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hA
	if hA != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bv:
	if X == 0 {
		goto ad
	}
	hB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hB {
		goto ad
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hC
	if hC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	if bb == 0 {
		goto ae
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hD {
		goto ae
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hE
	if hE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ae:
	if Y == 0 {
		goto af
	}
	hF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hF {
		goto af
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hG
	if hG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hH {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hH + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	p5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p6 = m.G21
	if p5 == p6 {
		goto eg
	}
	aB = h
	ah = 0
	cZ = bV
	c0 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ah
	bZ = Fn8622(m, aB, cZ, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bZ
	if ah == 0 {
		goto ah
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ia {
		goto ah
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ib
	if ib != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	ic = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ic {
		goto bw
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = id
	if id != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bw:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ef
	if bZ != 0 {
		goto eh
	}
	eW = 239
	eX = ef
bx:
	l = b
	n = c
	o = i
	p = eW
	q = eX
	r = 0
	s = x
	t = j
	u = h
	v = a9
	w = f
	goto a
l:
	m5 = *(*int32)(unsafe.Add(a, uint32(az)))
	ds = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = bb
	if ds == 0 {
		goto ai
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < m6 {
		goto ai
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = m7
	if m7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ai:
	if X == 0 {
		goto aj
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < m8 {
		goto aj
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = m9
	if m9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aj:
	na = 0
	if Y == na {
		goto ak
	}
	nb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nb {
		goto ak
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nc
	if nc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ak:
	l = b
	n = c
	o = a8
	p = cv
	q = na
	r = 0
	s = x
	t = ba
	u = h
	v = a9
	w = f
	goto a
c:
	cr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dn
	if W == dn {
		goto al
	}
	mF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mF {
		goto al
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = mG
	if mG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	mH = *(*int32)(unsafe.Add(a, uint32(cr)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(mH)))
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(mH))) = mI
	if ac == mI {
		goto ei
	}
	tQ = m.G5
	if ac != tQ {
		goto ej
	}
ei:
	mJ = 0
	if ac == mJ {
		goto am
	}
	mK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mK {
		goto am
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mL
	if mL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
am:
	mO = 0
	ct = mO
	mP = mJ
	cu = mO
ek:
	Fn8611(m, cr, b+208, b+204, b+200)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mQ {
		goto by
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mR
	if mR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
by:
	mS = *(*int32)(unsafe.Add(a, uint32(cr)+92))
	do = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mP
	if do == 0 {
		goto an
	}
	mT = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < mT {
		goto an
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = mU
	if mU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
an:
	if cu == 0 {
		goto ao
	}
	mV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < mV {
		goto ao
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = mW
	if mW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ao:
	if ct == 0 {
		goto ap
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mX {
		goto ap
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = mY
	if mY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dq == 0 {
		goto bz
	}
	tR = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	if tR == bC {
		goto bz
	}
	tS = m.Env.PyException_SetTraceback(m, dq, bC)
	a = m.M
bz:
	dr = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	*(*int32)(unsafe.Add(a, uint32(cr)+88)) = dq
	if dr == 0 {
		goto aq
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < mZ {
		goto aq
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = m0
	if m0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aq:
	if dp == 0 {
		goto ar
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < m1 {
		goto ar
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = m2
	if m2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ar:
	if bC == 0 {
		goto as
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < m3 {
		goto as
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = m4
	if m4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
as:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e3
	cv = 238
	goto l
at:
	mn = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	tH = m.G25
	if mn != tH {
		goto el
	}
	dm = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	mo = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < mo {
		bA = dm
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = mo + 1
	bA = dm
bA:
	tL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	tM = m.G21
	if tL == tM {
		goto em
	}
	co = V
	bB = 0
	mv = -2147483645
	mw = dU
en:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tO
	cp = Fn8622(m, co, mw, mv)
	a = m.M
	if bB == 0 {
		goto au
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < mx {
		goto au
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = my
	if my != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
au:
	mz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < mz {
		goto bB
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = mA
	if mA != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bB:
	mB = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < mB {
		goto bC
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = mC
	if mC != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bC:
	cq = 0
	if cp == cq {
		W = cq
		goto c
	}
	tP = m.G5
	Fn8697(m, cp, tP)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mD {
		W = cq
		goto c
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = mE
	if mE != 0 {
		W = cq
		goto c
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	W = cq
	goto c
bD:
	l = b
	n = c
	o = mk
	p = ml
	q = mm
	r = 0
	s = x
	t = j
	u = h
	v = T
	w = f
	goto a
bE:
	mk = i
	ml = mi
	mm = mj
	goto bD
bF:
	l = b
	n = c
	o = mg
	p = mh
	q = 0
	r = iV
	s = x
	t = j
	u = h
	v = T
	w = f
	goto a
av:
	tE = m.G5
	if l2 == tE {
		bz = f
		goto bG
	}
	lY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < lY {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = lY + 1
eo:
	tF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tG = m.G21
	if tF == tG {
		goto ep
	}
	aQ = l2
	cn = 0
	dj = -2147483647
	dk = bV
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn
	l8 = Fn8622(m, aQ, dk, dj)
	a = m.M
	Fn8597(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	l9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < l9 {
		goto bH
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ma
	if ma != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bH:
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mb
	if l8 != 0 {
		goto eq
	}
	l = b
	n = c
	o = e
	p = 262
	q = 0
	r = mb
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
w:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[137])))
	ap = Fn8614(m, tv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ap
	lL = 248
	if ap == dg {
		eT = dg
		goto ax
	}
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[132])))
	ck = Fn8708(m, e, tx, 1)
	a = m.M
	if ck == 0 {
		eT = dg
		goto ax
	}
	ty = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	tz = m.G21
	if ty == tz {
		goto er
	}
	tA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	tB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aP = tA
	cm = tB
	dh = -2147483645
	di = dU
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ck
	bw = Fn8622(m, aP, di, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bw
	Fn8597(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	lQ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lQ {
		goto bI
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lR
	if lR != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bI:
	lS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lS {
		goto bJ
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lT
	if lT != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bJ:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eS
	if bw == eS {
		eT = eS
		goto ax
	}
	lU = 0
	Fn8697(m, bw, lU)
	a = m.M
	lV = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lV {
		goto bK
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = lW
	if lW != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bK:
	lX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lX
	l = b
	n = c
	o = e
	p = lL
	q = lU
	r = lX
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
x:
	l = b
	n = c
	o = H
	p = aa
	q = lp
	r = 0
	s = P
	t = j
	u = h
	v = d
	w = f
	goto a
f:
	l = b
	n = c
	o = ao
	p = bt
	q = bu
	r = 0
	s = P
	t = j
	u = h
	v = k
	w = f
	goto a
es:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eM
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[137])))
	ab = Fn8614(m, tp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ab
	cg = 259
	if ab == eM {
		bt = cg
		bu = eM
		goto f
	}
	tq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	tr = m.G21
	if tq == tr {
		goto et
	}
	aO = ab
	dd = -2147483645
	ci = 0
	de = dU
az:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tt
	cj = Fn8622(m, aO, de, dd)
	a = m.M
	Fn8597(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	lH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lH {
		goto bL
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lI
	if lI != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bL:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eP
	if cj == eP {
		bt = cg
		bu = eP
		goto f
	}
	df = 0
	Fn8697(m, cj, df)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lJ {
		bt = cg
		bu = df
		goto f
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lK
	if lK != 0 {
		bt = cg
		bu = df
		goto f
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	bt = cg
	bu = df
	goto f
d7:
	gX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gX {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gX + 1
eu:
	dY = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < gY {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = gY + 1
ev:
	pL = m.Env.PyException_GetTraceback(m, ax)
	a = m.M
	bb = ax
	X = dY
	Y = pL
	goto d8
ea:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g0 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = g0 + 1
ew:
	g1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g1 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = g1 + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bd
	dZ = 3
	d0 = b + 176
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g2 {
		cR = dZ
		cS = d0
		ay = bd
		af = bc
		goto Z
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g3
	if g3 != 0 {
		cR = dZ
		cS = d0
		ay = bd
		af = bc
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	cR = dZ
	cS = d0
	ay = bd
	af = bc
	goto Z
eg:
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < h6 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = h6 + 1
ey:
	h7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < h7 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = h7 + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bf
	ed = 2
	ee = b + 176
	h8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h8 {
		aB = bf
		ah = be
		cZ = ee
		c0 = ed
		goto ag
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = h9
	if h9 != 0 {
		aB = bf
		ah = be
		cZ = ee
		c0 = ed
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aB = bf
	ah = be
	cZ = ee
	c0 = ed
	goto ag
d:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hL
	cW = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cW == hL {
		goto aA
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hM {
		goto aA
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = hN
	if hN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aA:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = hO
	cX = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cX == hO {
		goto aB
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hP {
		goto aB
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = hQ
	if hQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aB:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hR
	if S == hR {
		goto aC
	}
	hS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hS {
		goto aC
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hT
	if hT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	hU = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	p7 = m.G25
	cY = 236
	if hU == 0 {
		cv = cY
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(p7)))
	if aA == ag {
		goto aD
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(p8)+84))
	if hV&67108864 == 0 {
		goto eA
	}
	p9 = Fn8630(m, aA, ag)
	a = m.M
	eb = p9
bM:
	if eb == 0 {
		cv = cY
		goto l
	}
aD:
	h0 = m.G1
	Fn8610(m, h0+5316, 236, h0+2627)
	a = m.M
	Fn8611(m, aw, b+216, b+212, b+220)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+212))
	h1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h1 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = h1 + 1
eB:
	h2 = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[140])))
	ec = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[137])))
	qi = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, qh, ec, qi)
	a = m.M
	if bY == 0 {
		goto eC
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < h3 {
		V = bY
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = h3 + 1
	V = bY
	goto at
bN:
	az = hK
	S = 0
	goto d
br:
	hK = aw + 92
	goto bN
bO:
	hI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hI {
		az = cU
		S = cV
		goto d
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hJ
	if hJ != 0 {
		az = cU
		S = cV
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	az = cU
	S = cV
	goto d
eD:
	cU = aw + 92
	cV = J
	goto bO
ec:
	J = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if J == 0 {
		goto br
	}
	hl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hl {
		goto bP
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hm
	if hm != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bP:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d6
	pY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(pY)+112))
	R = m.T0[d7].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = R
	if R == d6 {
		ho = d6
		goto eE
	}
	hn = m.T0[d7].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hn
	if hn != 0 {
		goto eF
	}
	ho = 1
eE:
	hp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hp {
		goto bQ
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hq
	if hq != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bQ:
	pZ = Fn8700(m)
	a = m.M
	if pZ != 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ho
	hr = m.G1
	if R != 0 {
		goto eH
	}
	hs = 24961
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hr + hs
	p0 = m.G24
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = m.Env.PyErr_Format(m, p1, hr+48057, b+112)
	a = m.M
eG:
	ht = aw + 92
	hu = 0
	if R != 0 {
		cU = ht
		cV = hu
		goto bO
	}
	az = ht
	S = hu
	goto d
eJ:
	bX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bX
	hh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hh {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hh + 1
eK:
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d4
	hi = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hi {
		d5 = bX
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = hi + 1
	d5 = bX
	goto bt
bs:
	d2 = aw + 92
	if bW < 3 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	pR = m.G1
	pS = m.G24
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = m.Env.PyErr_Format(m, pT, pR+94881, b+80)
	a = m.M
	hK = d2
	goto bN
eb:
	he = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if he == 2 {
		goto eJ
	}
	bW = he
	goto bs
eL:
	d3 = 0
	if bW < d3 {
		az = d2
		S = d3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	hf = m.G1
	if bW != 0 {
		goto eM
	}
	hg = 24961
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hf + hg
	pV = m.G24
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = m.Env.PyErr_Format(m, pW, hf+48057, b+96)
	a = m.M
	az = d2
	S = d3
	goto d
eM:
	hg = 95378
	goto eN
eF:
	p3 = m.T0[d7].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	p4 = Fn8701(m, p3)
	a = m.M
	if p4 < 0 {
		goto eD
	}
	hv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hv {
		j = R
		goto ab
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hw
	if hw != 0 {
		j = R
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	j = R
	goto ab
eH:
	hs = 95378
	goto eI
eA:
	qa = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+84))
	if -1 < qb {
		goto y
	}
	if -1 < hV {
		goto y
	}
	qc = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if qc&1073741824 == 0 {
		goto y
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if qd&64 == 0 {
		goto y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)+172))
	if d8 == 0 {
		goto eO
	}
	hW = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if hW < 1 {
		cv = cY
		goto l
	}
	d9 = d8 + 16
	hX = hW
eP:
	qe = *(*int32)(unsafe.Add(a, uint32(d9)))
	if qe == ag {
		goto aD
	}
	hY = hX + -1
	if hY == 0 {
		cv = cY
		goto l
	}
	d9 = d9 + 4
	hX = hY
	goto eP
y:
	qg = m.Env.PyErr_GivenExceptionMatches(m, aA, ag)
	a = m.M
	eb = qg
	goto bM
eO:
	ea = aA
eQ:
	if ea == 0 {
		goto eR
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ea)+128))
	if hZ != ag {
		ea = hZ
		goto eQ
	}
	goto aD
eR:
	qf = m.G18
	eb = base.B2i32(ag == qf)
	goto bM
eC:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto bR
	}
	qj = m.G15
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_GivenExceptionMatches(m, h4, qk)
	a = m.M
	if ql != 0 {
		goto eS
	}
	W = 0
	goto c
bR:
	h5 = Fn8632(m, ec)
	a = m.M
	if h5 != 0 {
		V = h5
		goto at
	}
	W = 0
	goto c
eS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bR
eh:
	ie = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ie {
		goto bS
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ig
	if ig != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bS:
	ih = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qm = m.G34
	qn = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[132])))
	if ih != qm {
		goto eT
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eg&1 == 0 {
		goto eU
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ii {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ii + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bg
	in = bg
eW:
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(io)+56))
	if eh == 0 {
		goto bT
	}
	qx = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if qx == 0 {
		goto bT
	}
	qy = m.G5
	b0 = m.Env.PySlice_New(m, i, in, qy)
	a = m.M
	if b0 == 0 {
		goto bU
	}
	qz = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	T = m.T0[qz].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ip {
		goto bV
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iq
	if iq != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	if T == 0 {
		goto bW
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ir = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < ir {
		goto bX
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = is
	if is != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < it {
		goto bY
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iu
	if iu != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bY:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aD
	iv = m.Env.PySequence_Contains(m, l4, T)
	a = m.M
	if !(aD <= iv) {
		mi = 241
		mj = aD
		goto bE
	}
	if iv == 1 {
		goto eX
	}
	D = i
	d = T
aE:
	jb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	q8 = m.G34
	q9 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[132])))
	if jb != q8 {
		goto eY
	}
	ep = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ep&1 == 0 {
		goto eZ
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jc {
		e = bl
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = jc + 1
	e = bl
bZ:
	ji = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ji {
		goto b0
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jj
	if jj != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	ro = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[133])))
	if d == jk {
		goto av
	}
	rp = m.G5
	if d == rp {
		goto e0
	}
	rq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rr = m.G20
	if rq != rr {
		goto e1
	}
	rs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if rs != 1 {
		goto b1
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eq = b6 & 32
	jl = int32(uint32(b6)>>2) & 7
	if jl == 1 {
		goto e2
	}
	if jl != 2 {
		goto e3
	}
	if eq == 0 {
		goto e4
	}
	if b6&64 != 0 {
		goto e5
	}
	jm = 28
e6:
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(d+jm))))
	b7 = rt
z:
	if b7 == 93 {
		goto av
	}
b1:
	rC = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[141])))
	if d == js {
		goto aF
	}
	rD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rE = m.G20
	if rD != rE {
		goto e7
	}
	rF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if rF != 1 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	er = b8 & 32
	jt = int32(uint32(b8)>>2) & 7
	if jt == 1 {
		goto e8
	}
	if jt != 2 {
		goto e9
	}
	if er == 0 {
		goto fa
	}
	if b8&64 != 0 {
		goto fb
	}
	ju = 28
fc:
	rG = int32(*(*uint16)(unsafe.Add(a, uint32(d+ju))))
	b9 = rG
A:
	if b9 != 44 {
		goto w
	}
aF:
	jA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rS = m.G34
	rT = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[132])))
	if jA != rS {
		goto fd
	}
	es = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if es&1 == 0 {
		goto fe
	}
	rU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	P = rU
m:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = P
	if P != 0 {
		goto ff
	}
	l = b
	n = c
	o = e
	p = 249
	q = aD
	r = 0
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
bU:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iw
	eW = 240
	eX = iw
	goto bx
bT:
	qA = *(*int32)(unsafe.Add(a, uint32(io)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qA
	qB = m.G1
	qC = m.G10
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	qE = m.Env.PyErr_Format(m, qD, qB+58379, b+32)
	a = m.M
	goto bU
bW:
	eW = 240
	eX = ef
	goto bx
n:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aC
	if aC == 0 {
		goto bW
	}
	in = aC
	goto eW
fg:
	il = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ij != 0 {
		goto fh
	}
	im = il
fi:
	qw = m.Env.PyLong_FromLong(m, im+1)
	a = m.M
	aC = qw
	goto n
eT:
	qt = m.G33
	if ih != qt {
		goto fj
	}
	up = *(*float64)(unsafe.Add(a, uint32(i)+8))
	qu = m.Env.PyFloat_FromDouble(m, base.F64_add(up, float64(1)))
	a = m.M
	aC = qu
	goto n
eU:
	ij = eg & 2
	ik = int32(uint32(eg) >> 3)
	if ik == 1 {
		goto fg
	}
	if ik != 2 {
		goto fk
	}
	t5 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	t6 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	nS = t5<<30 | t6
	if ij != 0 {
		goto fl
	}
	nT = nS
fm:
	qo = m.Env.PyLong_FromLongLong(m, nT+1)
	a = m.M
	aC = qo
	goto n
fk:
	qp = m.G34
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+48))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	qs = m.T0[qr].(func(*base.Module, int32, int32) int32)(m, i, bg)
	a = m.M
	aC = qs
	goto n
fl:
	nT = 0 - nS
	goto fm
fj:
	qv = m.Env.PyNumber_Add(m, i, bg)
	a = m.M
	aC = qv
	goto n
fh:
	im = 0 - il
	goto fi
o:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aG
	if aG != 0 {
		e = aG
		goto bZ
	}
	l = b
	n = c
	o = D
	p = 244
	q = aD
	r = 0
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
fn:
	jg = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if je != 0 {
		goto fo
	}
	jh = jg
fp:
	rn = m.Env.PyLong_FromLong(m, jh+1)
	a = m.M
	aG = rn
	goto o
eY:
	rk = m.G33
	if jb != rk {
		goto fq
	}
	us = *(*float64)(unsafe.Add(a, uint32(D)+8))
	rl = m.Env.PyFloat_FromDouble(m, base.F64_add(us, float64(1)))
	a = m.M
	aG = rl
	goto o
eZ:
	je = ep & 2
	jf = int32(uint32(ep) >> 3)
	if jf == 1 {
		goto fn
	}
	if jf != 2 {
		goto fr
	}
	ub = int64(*(*uint32)(unsafe.Add(a, uint32(D)+16)))
	uc = int64(*(*uint32)(unsafe.Add(a, uint32(D)+12)))
	nY = ub<<30 | uc
	if je != 0 {
		goto fs
	}
	nZ = nY
ft:
	rf = m.Env.PyLong_FromLongLong(m, nZ+1)
	a = m.M
	aG = rf
	goto o
b2:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jd
	mk = C
	ml = 243
	mm = jd
	goto bD
b3:
	ra = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ra
	rb = m.G1
	rc = m.G10
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = m.Env.PyErr_Format(m, rd, rb+58379, b+48)
	a = m.M
	goto b2
b4:
	mg = C
	mh = 243
	goto bF
eX:
	ix = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ix {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ix + 1
fu:
	iy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qF = m.G34
	qG = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[132])))
	if iy != qF {
		goto fv
	}
	ej = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ej&1 == 0 {
		goto fw
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iz {
		bj = bh
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = iz + 1
	bj = bh
b5:
	qQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	qR = m.G21
	if qQ == qR {
		goto fx
	}
	c1 = -2147483646
	aE = l3
	c2 = bV
	ai = 0
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ai
	O = Fn8622(m, aE, c2, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	if ai == 0 {
		goto aH
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iI {
		goto aH
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iJ
	if iJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aH:
	iK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iK {
		goto b6
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iL
	if iL != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
b6:
	iM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iM {
		goto b7
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iN
	if iN != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b7:
	iO = 242
	if O != 0 {
		goto fy
	}
	mi = iO
	mj = 0
	goto bE
p:
	if bi != 0 {
		bj = bi
		goto b5
	}
	l = b
	n = c
	o = i
	p = 242
	q = aD
	r = l3
	s = x
	t = j
	u = h
	v = T
	w = f
	goto a
fz:
	iC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if iA != 0 {
		goto fA
	}
	iD = iC
fB:
	qP = m.Env.PyLong_FromLong(m, iD+1)
	a = m.M
	bi = qP
	goto p
fv:
	qM = m.G33
	if iy != qM {
		goto fC
	}
	uq = *(*float64)(unsafe.Add(a, uint32(i)+8))
	qN = m.Env.PyFloat_FromDouble(m, base.F64_add(uq, float64(1)))
	a = m.M
	bi = qN
	goto p
fw:
	iA = ej & 2
	iB = int32(uint32(ej) >> 3)
	if iB == 1 {
		goto fz
	}
	if iB != 2 {
		goto fD
	}
	t7 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	t8 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	nU = t7<<30 | t8
	if iA != 0 {
		goto fE
	}
	nV = nU
fF:
	qH = m.Env.PyLong_FromLongLong(m, nV+1)
	a = m.M
	bi = qH
	goto p
fD:
	qI = m.G34
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+48))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = m.T0[qK].(func(*base.Module, int32, int32) int32)(m, i, bh)
	a = m.M
	bi = qL
	goto p
fE:
	nV = 0 - nU
	goto fF
fC:
	qO = m.Env.PyNumber_Add(m, i, bh)
	a = m.M
	bi = qO
	goto p
fA:
	iD = 0 - iC
	goto fB
fx:
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iE {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = iE + 1
fG:
	iF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iF {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = iF + 1
fH:
	ek = 3
	el = b + 176
	iG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < iG {
		c1 = ek
		aE = b1
		c2 = el
		ai = b2
		goto aG
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = iH
	if iH != 0 {
		c1 = ek
		aE = b1
		c2 = el
		ai = b2
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	c1 = ek
	aE = b1
	c2 = el
	ai = b2
	goto aG
fy:
	iP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iP {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = iP + 1
fI:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iQ
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O
	C = m.Env.PyObject_VectorcallMethod(m, qT, b+176, int32(-2147483647), iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = C
	iR = *(*int32)(unsafe.Add(a, uint32(O)))
	if iR < 1073741824 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
aI:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = iV
	if C != 0 {
		goto fK
	}
	mg = i
	mh = iO
	goto bF
fJ:
	em = iR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = em
	if em == 0 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	iT = em
fM:
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iU
	if iU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto aI
fL:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	iS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iS {
		goto aI
	}
	iT = iS
	goto fM
fK:
	iW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iW {
		goto b8
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iX
	if iX != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b8:
	iY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	qU = m.G34
	qV = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[132])))
	if iY != qU {
		goto fN
	}
	en = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if en&1 == 0 {
		goto fO
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iZ {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = iZ + 1
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bk
	b3 = bk
fQ:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(i4)+56))
	if eo == 0 {
		goto b3
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if q5 == 0 {
		goto b3
	}
	q6 = m.G5
	b4 = m.Env.PySlice_New(m, C, b3, q6)
	a = m.M
	if b4 == 0 {
		goto b2
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	b5 = m.T0[q7].(func(*base.Module, int32, int32) int32)(m, c, b4)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i5 {
		goto b9
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i6
	if i6 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b5
	if b5 == 0 {
		goto b4
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i7 {
		goto ca
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i8
	if i8 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < i9 {
		D = C
		d = b5
		goto aE
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ja
	if ja != 0 {
		D = C
		d = b5
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	D = C
	d = b5
	goto aE
q:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aF
	if aF == 0 {
		goto b4
	}
	b3 = aF
	goto fQ
fR:
	i2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if i0 != 0 {
		goto fS
	}
	i3 = i2
fT:
	q4 = m.Env.PyLong_FromLong(m, i3+1)
	a = m.M
	aF = q4
	goto q
fN:
	q1 = m.G33
	if iY != q1 {
		goto fU
	}
	ur = *(*float64)(unsafe.Add(a, uint32(C)+8))
	q2 = m.Env.PyFloat_FromDouble(m, base.F64_add(ur, float64(1)))
	a = m.M
	aF = q2
	goto q
fO:
	i0 = en & 2
	i1 = int32(uint32(en) >> 3)
	if i1 == 1 {
		goto fR
	}
	if i1 != 2 {
		goto fV
	}
	t9 = int64(*(*uint32)(unsafe.Add(a, uint32(C)+16)))
	ua = int64(*(*uint32)(unsafe.Add(a, uint32(C)+12)))
	nW = t9<<30 | ua
	if i0 != 0 {
		goto fW
	}
	nX = nW
fX:
	qW = m.Env.PyLong_FromLongLong(m, nX+1)
	a = m.M
	aF = qW
	goto q
fV:
	qX = m.G34
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+48))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = m.T0[qZ].(func(*base.Module, int32, int32) int32)(m, C, bk)
	a = m.M
	aF = q0
	goto q
fW:
	nX = 0 - nW
	goto fX
fU:
	q3 = m.Env.PyNumber_Add(m, C, bk)
	a = m.M
	aF = q3
	goto q
fS:
	i3 = 0 - i2
	goto fT
fr:
	rg = m.G34
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+48))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = m.T0[ri].(func(*base.Module, int32, int32) int32)(m, D, bl)
	a = m.M
	aG = rj
	goto o
fs:
	nZ = 0 - nY
	goto ft
fq:
	rm = m.Env.PyNumber_InPlaceAdd(m, D, bl)
	a = m.M
	aG = rm
	goto o
fo:
	jh = 0 - jg
	goto fp
e0:
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[141])))
	rR = m.G5
	if rQ != rR {
		goto w
	}
	goto aF
e1:
	jq = 0
	rB = m.Env.PyObject_RichCompare(m, d, jk, int32(2))
	a = m.M
	jr = Fn8702(m, rB)
	a = m.M
	if jq <= jr {
		goto fY
	}
	l = b
	n = c
	o = e
	p = 245
	q = 0
	r = jq
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
e3:
	if eq == 0 {
		goto fZ
	}
	if b6&64 != 0 {
		goto f0
	}
	jo = 28
f1:
	jp = d + jo
f2:
	rA = *(*int32)(unsafe.Add(a, uint32(jp)))
	b7 = rA
	goto z
e4:
	rx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(rx))))
	b7 = ry
	goto z
e2:
	if eq == 0 {
		goto f3
	}
	if b6&64 != 0 {
		goto f4
	}
	jn = 28
f5:
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(d+jn))))
	b7 = ru
	goto z
e5:
	jm = 20
	goto e6
f3:
	rv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(rv))))
	b7 = rw
	goto z
f4:
	jn = 20
	goto f5
fZ:
	rz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	jp = rz
	goto f2
f0:
	jo = 20
	goto f1
fY:
	if jr != 0 {
		goto av
	}
	goto b1
e7:
	jy = 0
	rO = m.Env.PyObject_RichCompare(m, d, js, int32(3))
	a = m.M
	jz = Fn8702(m, rO)
	a = m.M
	if jy <= jz {
		goto f6
	}
	l = b
	n = c
	o = e
	p = 247
	q = 0
	r = jy
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
e9:
	if er == 0 {
		goto f7
	}
	if b8&64 != 0 {
		goto f8
	}
	jw = 28
f9:
	jx = d + jw
ga:
	rN = *(*int32)(unsafe.Add(a, uint32(jx)))
	b9 = rN
	goto A
fa:
	rK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(rK))))
	b9 = rL
	goto A
e8:
	if er == 0 {
		goto gb
	}
	if b8&64 != 0 {
		goto gc
	}
	jv = 28
gd:
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(d+jv))))
	b9 = rH
	goto A
fb:
	ju = 20
	goto fc
gb:
	rI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(rI))))
	b9 = rJ
	goto A
gc:
	jv = 20
	goto gd
f7:
	rM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	jx = rM
	goto ga
f8:
	jw = 20
	goto f9
f6:
	if jz == 0 {
		goto aF
	}
	goto w
ge:
	jE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if jC != 0 {
		goto gf
	}
	jF = jE
gg:
	r3 = m.Env.PyLong_FromLong(m, jF+-1)
	a = m.M
	P = r3
	goto m
fd:
	r0 = m.G33
	if jA != r0 {
		goto gh
	}
	ut = *(*float64)(unsafe.Add(a, uint32(e)+8))
	r1 = m.Env.PyFloat_FromDouble(m, base.F64_add(ut, float64(-1)))
	a = m.M
	P = r1
	goto m
fe:
	jC = es & 2
	jD = int32(uint32(es) >> 3)
	if jD == 1 {
		goto ge
	}
	if jD != 2 {
		goto gi
	}
	ud = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	ue = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	n0 = ud<<30 | ue
	if jC != 0 {
		goto gj
	}
	n1 = n0
gk:
	rV = m.Env.PyLong_FromLongLong(m, n1+-1)
	a = m.M
	P = rV
	goto m
gi:
	rW = m.G34
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+48))
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+4))
	rZ = m.T0[rY].(func(*base.Module, int32, int32) int32)(m, e, jB)
	a = m.M
	P = rZ
	goto m
gj:
	n1 = 0 - n0
	goto gk
gh:
	r2 = m.Env.PyNumber_Subtract(m, e, jB)
	a = m.M
	P = r2
	goto m
gf:
	jF = 0 - jE
	goto gg
ff:
	if x == 0 {
		goto aJ
	}
	jG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jG {
		goto aJ
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jH
	if jH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	r4 = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	et = r4
gl:
	aI = *(*int32)(unsafe.Add(a, uint32(et)))
	if aI == 0 {
		goto gm
	}
	r5 = m.G5
	if aI != r5 {
		goto gn
	}
gm:
	jI = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if jI != 0 {
		et = jI
		goto gl
	}
	eu = 0
	aJ = eu
	K = eu
	G = eu
gp:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+52))
	jN = *(*int32)(unsafe.Add(a, uint32(jL)+56))
	if jN == 0 {
		goto cb
	}
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	if jO == 0 {
		goto cb
	}
	r7 = m.T0[jO].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	aj = r7
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aj
	jP = 251
	ak = 0
	if aj == ak {
		H = e
		aa = jP
		L = ak
		goto b
	}
	jQ = m.Env.PySequence_Contains(m, l4, aj)
	a = m.M
	if jQ < 0 {
		H = e
		aa = jP
		L = ak
		goto b
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jR {
		goto cd
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jS
	if jS != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if jQ != 1 {
		z = e
		goto aK
	}
	jT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sb = m.G34
	sc = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[132])))
	if jT != sb {
		goto gq
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ew&1 == 0 {
		goto gr
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jU {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = jU + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bm
	y = bm
gt:
	jZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jZ {
		goto ce
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j0
	if j0 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ce:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+52))
	j4 = *(*int32)(unsafe.Add(a, uint32(j2)+56))
	if j4 == j1 {
		goto cf
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	if j5 == 0 {
		goto cf
	}
	sm = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	al = sm
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = al
	j6 = 253
	if al != 0 {
		goto gu
	}
	H = y
	aa = j6
	L = ak
b:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c5 == 0 {
		goto aL
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kV {
		goto aL
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = kW
	if kW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aL:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = kX
	if L == kX {
		goto aM
	}
	kY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kY {
		goto aM
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kZ
	if kZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c6 == 0 {
		goto aN
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < k0 {
		goto aN
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = k1
	if k1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aN:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = k2
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c7 == k2 {
		goto aO
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < k3 {
		goto aO
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = k4
	if k4 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aO:
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = k5
	cd = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	sZ = m.G29
	if cd == k5 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	an = *(*int32)(unsafe.Add(a, uint32(sZ)))
	if aN != an {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = 0
	c9 = cd
gw:
	lc = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < lc {
		goto aP
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ld
	if ld != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aP:
	le = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	da = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(le))) = aJ
	if da == 0 {
		goto aQ
	}
	lf = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lf {
		goto aQ
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = lg
	if lg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aQ:
	if G == 0 {
		goto aR
	}
	lh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lh {
		goto aR
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = li
	if li != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aR:
	if K != 0 {
		goto gx
	}
	ao = H
	k = d
g:
	ta = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[133])))
	if k == lv {
		goto ch
	}
	eK = 0
	tb = m.G5
	if k == tb {
		dc = eK
		goto aS
	}
	tc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	td = m.G20
	if tc != td {
		goto gy
	}
	te = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if te != 1 {
		dc = eK
		goto aS
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eL = ce & 32
	lw = int32(uint32(ce)>>2) & 7
	if lw == 1 {
		goto gz
	}
	if lw != 2 {
		goto gA
	}
	if eL == 0 {
		goto gB
	}
	if ce&64 != 0 {
		goto gC
	}
	lx = 28
gD:
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(k+lx))))
	cf = tf
C:
	if cf == 93 {
		goto ch
	}
	dc = eK
aS:
	if dc == 0 {
		a8 = ao
		a9 = k
		x = P
		ba = j
		goto d4
	}
ch:
	goto es
gn:
	jJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jJ {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = jJ + 1
gE:
	ev = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < jK {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = jK + 1
gF:
	r6 = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	aJ = aI
	K = r6
	G = ev
	goto gp
cb:
	if jM == 0 {
		goto gG
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	if r8 != 0 {
		r9 = Fn8703(m, c, e)
		a = m.M
		aj = r9
		goto cc
	}
gG:
	sa = Fn8704(m, c, e)
	a = m.M
	aj = sa
	goto cc
ci:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ao = lt
	k = lu
	goto g
aT:
	H = y
	aa = eF
	L = 0
	goto b
aK:
	kA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	sG = m.G34
	sH = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[132])))
	if kA != sG {
		goto gH
	}
	eC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if eC&1 == 0 {
		goto gI
	}
	kB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kB {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = kB + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = br
	kG = br
gK:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(kH)+56))
	if eD == 0 {
		goto cj
	}
	sR = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if sR == 0 {
		goto cj
	}
	kI = 255
	sS = m.G5
	cb = m.Env.PySlice_New(m, z, kG, sS)
	a = m.M
	if cb == 0 {
		H = z
		aa = kI
		L = ak
		goto b
	}
	sT = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	cc = m.T0[sT].(func(*base.Module, int32, int32) int32)(m, c, cb)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kJ {
		goto ck
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kK
	if kK != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ck:
	if cc == 0 {
		H = z
		aa = kI
		L = ak
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	kL = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kL {
		goto cl
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = kM
	if kM != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	kN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kN {
		goto cm
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kO
	if kO != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cm:
	if G == 0 {
		goto aU
	}
	kP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kP {
		goto aU
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kQ
	if kQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aU:
	if aJ == 0 {
		goto aV
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kR {
		goto aV
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kS
	if kS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aV:
	if K == 0 {
		ao = z
		k = cc
		goto g
	}
	kT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kT {
		ao = z
		k = cc
		goto g
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kU
	if kU == 0 {
		lt = z
		lu = cc
		goto ci
	}
	ao = z
	k = cc
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aK
	if aK != 0 {
		y = aK
		goto gt
	}
	H = e
	aa = 252
	L = ak
	goto b
gL:
	jX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if jV != 0 {
		goto gM
	}
	jY = jX
gN:
	sl = m.Env.PyLong_FromLong(m, jY+1)
	a = m.M
	aK = sl
	goto r
gq:
	si = m.G33
	if jT != si {
		goto gO
	}
	uu = *(*float64)(unsafe.Add(a, uint32(e)+8))
	sj = m.Env.PyFloat_FromDouble(m, base.F64_add(uu, float64(1)))
	a = m.M
	aK = sj
	goto r
gr:
	jV = ew & 2
	jW = int32(uint32(ew) >> 3)
	if jW == 1 {
		goto gL
	}
	if jW != 2 {
		goto gP
	}
	uf = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	ug = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	n2 = uf<<30 | ug
	if jV != 0 {
		goto gQ
	}
	n3 = n2
gR:
	sd = m.Env.PyLong_FromLongLong(m, n3+1)
	a = m.M
	aK = sd
	goto r
gP:
	se = m.G34
	sf = *(*int32)(unsafe.Add(a, uint32(se)+48))
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = m.T0[sg].(func(*base.Module, int32, int32) int32)(m, e, bm)
	a = m.M
	aK = sh
	goto r
gQ:
	n3 = 0 - n2
	goto gR
gO:
	sk = m.Env.PyNumber_InPlaceAdd(m, e, bm)
	a = m.M
	aK = sk
	goto r
gM:
	jY = 0 - jX
	goto gN
cf:
	if j3 == 0 {
		goto gS
	}
	sn = *(*int32)(unsafe.Add(a, uint32(j3)+12))
	if sn != 0 {
		so = Fn8703(m, c, y)
		a = m.M
		al = so
		goto cg
	}
gS:
	sp = Fn8704(m, c, y)
	a = m.M
	al = sp
	goto cg
gu:
	j7 = m.Env.PySequence_Contains(m, l4, al)
	a = m.M
	if j7 < 0 {
		eF = j6
		goto aT
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < j8 {
		goto cn
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = j9
	if j9 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if j7 != 1 {
		z = y
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	ka = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ka {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ka + 1
gT:
	kb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	sq = m.G34
	sr = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[132])))
	if kb != sq {
		goto gU
	}
	ex = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ex&1 == 0 {
		goto gV
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kc {
		bp = bn
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = kc + 1
	bp = bn
co:
	sB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	sC = m.G21
	if sB == sC {
		goto gW
	}
	sD = *(*int32)(unsafe.Add(a, uint32(b)+216))
	am = sD
	c3 = -2147483646
	aL = l3
	c4 = bV
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = am
	U = Fn8622(m, aL, c4, c3)
	a = m.M
	if am == 0 {
		goto aX
	}
	kl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kl {
		goto aX
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = km
	if km != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	kn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kn {
		goto cp
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ko
	if ko != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cp:
	kp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kp {
		goto cq
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kq
	if kq != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cq:
	kr = 254
	if U == 0 {
		eF = kr
		goto aT
	}
	ks = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ks {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ks + 1
gX:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kt
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U
	eA = m.Env.PyObject_VectorcallMethod(m, sF, b+176, int32(-2147483647), kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eA
	ku = *(*int32)(unsafe.Add(a, uint32(U)))
	if ku < 1073741824 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
aY:
	if eA == 0 {
		eF = kr
		goto aT
	}
	ky = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ky {
		goto cr
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kz
	if kz != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	z = eA
	goto aK
s:
	if bo != 0 {
		bp = bo
		goto co
	}
	H = y
	aa = 254
	L = l3
	goto b
gZ:
	kf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if kd != 0 {
		goto g0
	}
	kg = kf
g1:
	sA = m.Env.PyLong_FromLong(m, kg+1)
	a = m.M
	bo = sA
	goto s
gU:
	sx = m.G33
	if kb != sx {
		goto g2
	}
	uv = *(*float64)(unsafe.Add(a, uint32(y)+8))
	sy = m.Env.PyFloat_FromDouble(m, base.F64_add(uv, float64(1)))
	a = m.M
	bo = sy
	goto s
gV:
	kd = ex & 2
	ke = int32(uint32(ex) >> 3)
	if ke == 1 {
		goto gZ
	}
	if ke != 2 {
		goto g3
	}
	uh = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	ui = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	n4 = uh<<30 | ui
	if kd != 0 {
		goto g4
	}
	n5 = n4
g5:
	ss = m.Env.PyLong_FromLongLong(m, n5+1)
	a = m.M
	bo = ss
	goto s
g3:
	st = m.G34
	su = *(*int32)(unsafe.Add(a, uint32(st)+48))
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = m.T0[sv].(func(*base.Module, int32, int32) int32)(m, y, bn)
	a = m.M
	bo = sw
	goto s
g4:
	n5 = 0 - n4
	goto g5
g2:
	sz = m.Env.PyNumber_Add(m, y, bn)
	a = m.M
	bo = sz
	goto s
g0:
	kg = 0 - kf
	goto g1
gW:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bq
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	kh = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kh {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = kh + 1
g6:
	ki = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ki {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ki + 1
g7:
	ey = 3
	ez = b + 176
	kj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < kj {
		am = bq
		c3 = ey
		aL = ca
		c4 = ez
		goto aW
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = kk
	if kk != 0 {
		am = bq
		c3 = ey
		aL = ca
		c4 = ez
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	am = bq
	c3 = ey
	aL = ca
	c4 = ez
	goto aW
gY:
	eB = ku + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eB
	if eB == 0 {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kw = eB
g9:
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kx
	if kx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto aY
g8:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kv {
		goto aY
	}
	kw = kv
	goto g9
cs:
	H = z
	aa = 255
	L = ak
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aM
	if aM == 0 {
		goto cs
	}
	kG = aM
	goto gK
ha:
	kE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if kC != 0 {
		goto hb
	}
	kF = kE
hc:
	sQ = m.Env.PyLong_FromLong(m, kF+1)
	a = m.M
	aM = sQ
	goto t
gH:
	sN = m.G33
	if kA != sN {
		goto hd
	}
	uw = *(*float64)(unsafe.Add(a, uint32(z)+8))
	sO = m.Env.PyFloat_FromDouble(m, base.F64_add(uw, float64(1)))
	a = m.M
	aM = sO
	goto t
gI:
	kC = eC & 2
	kD = int32(uint32(eC) >> 3)
	if kD == 1 {
		goto ha
	}
	if kD != 2 {
		goto he
	}
	uj = int64(*(*uint32)(unsafe.Add(a, uint32(z)+16)))
	uk = int64(*(*uint32)(unsafe.Add(a, uint32(z)+12)))
	n6 = uj<<30 | uk
	if kC != 0 {
		goto hf
	}
	n7 = n6
hg:
	sI = m.Env.PyLong_FromLongLong(m, n7+1)
	a = m.M
	aM = sI
	goto t
he:
	sJ = m.G34
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+48))
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	sM = m.T0[sL].(func(*base.Module, int32, int32) int32)(m, z, br)
	a = m.M
	aM = sM
	goto t
hf:
	n7 = 0 - n6
	goto hg
hd:
	sP = m.Env.PyNumber_Add(m, z, br)
	a = m.M
	aM = sP
	goto t
hb:
	kF = 0 - kE
	goto hc
cj:
	sU = *(*int32)(unsafe.Add(a, uint32(kH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sU
	sV = m.G1
	sW = m.G10
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_Format(m, sX, sV+58379, b+64)
	a = m.M
	goto cs
hh:
	ls = lj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ls
	if ls != 0 {
		ao = H
		k = d
		goto g
	}
	lt = H
	lu = d
	goto ci
B:
	lk = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	db = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = aJ
	if db == 0 {
		goto aZ
	}
	ll = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ll {
		goto aZ
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lm
	if lm != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aZ:
	if G == 0 {
		goto a0
	}
	ln = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ln {
		goto a0
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lo
	if lo != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a0:
	lp = 0
	if K == lp {
		goto x
	}
	lq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lq {
		goto x
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lr
	if lr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto x
gv:
	s0 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(s0)+84))
	if k6&67108864 == 0 {
		goto hi
	}
	s1 = Fn8630(m, aN, an)
	a = m.M
	eJ = s1
ct:
	if eJ == 0 {
		goto B
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	c8 = s9
cu:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = lb
	if c8 == lb {
		goto aP
	}
	c9 = c8
	goto gw
hi:
	s2 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+84))
	if -1 < s3 {
		goto D
	}
	if -1 < k6 {
		goto D
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if s4&1073741824 == 0 {
		goto D
	}
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if s5&64 == 0 {
		goto D
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aN)+172))
	if eG == 0 {
		goto hj
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	if k7 < 1 {
		goto B
	}
	eH = eG + 16
	k8 = k7
hk:
	s6 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if s6 == an {
		c8 = cd
		goto cu
	}
	k9 = k8 + -1
	if k9 == 0 {
		goto B
	}
	eH = eH + 4
	k8 = k9
	goto hk
D:
	s8 = m.Env.PyErr_GivenExceptionMatches(m, aN, an)
	a = m.M
	eJ = s8
	goto ct
hj:
	eI = aN
hl:
	if eI == 0 {
		goto hm
	}
	la = *(*int32)(unsafe.Add(a, uint32(eI)+128))
	if la != an {
		eI = la
		goto hl
	}
	c8 = cd
	goto cu
hm:
	s7 = m.G18
	eJ = base.B2i32(an == s7)
	goto ct
gx:
	lj = *(*int32)(unsafe.Add(a, uint32(K)))
	if lj <= 1073741823 {
		goto hh
	}
	ao = H
	k = d
	goto g
gy:
	lB = 0
	tn = m.Env.PyObject_RichCompare(m, k, lv, int32(2))
	a = m.M
	lC = Fn8702(m, tn)
	a = m.M
	if lB <= lC {
		dc = lC
		goto aS
	}
	bt = 258
	bu = lB
	goto f
gA:
	if eL == 0 {
		goto hn
	}
	if ce&64 != 0 {
		goto ho
	}
	lz = 28
hp:
	lA = k + lz
hq:
	tm = *(*int32)(unsafe.Add(a, uint32(lA)))
	cf = tm
	goto C
gB:
	tj = *(*int32)(unsafe.Add(a, uint32(k)+28))
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(tj))))
	cf = tk
	goto C
gz:
	if eL == 0 {
		goto hr
	}
	if ce&64 != 0 {
		goto hs
	}
	ly = 28
ht:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(k+ly))))
	cf = tg
	goto C
gC:
	lx = 20
	goto gD
hr:
	th = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(th))))
	cf = ti
	goto C
hs:
	ly = 20
	goto ht
hn:
	tl = *(*int32)(unsafe.Add(a, uint32(k)+28))
	lA = tl
	goto hq
ho:
	lz = 20
	goto hp
et:
	bs = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lD {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = lD + 1
hu:
	lE = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lE {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = lE + 1
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bs
	eN = 4
	eO = b + 176
	lF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lF {
		aO = bs
		dd = eN
		ci = ch
		de = eO
		goto az
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lG
	if lG != 0 {
		aO = bs
		dd = eN
		ci = ch
		de = eO
		goto az
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	aO = bs
	dd = eN
	ci = ch
	de = eO
	goto az
ax:
	l = b
	n = c
	o = e
	p = lL
	q = eT
	r = 0
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
er:
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lM {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = lM + 1
hw:
	lN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lN {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = lN + 1
hx:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bv
	eQ = 4
	eR = b + 176
	lO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lO {
		aP = bv
		cm = cl
		dh = eQ
		di = eR
		goto ay
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lP
	if lP != 0 {
		aP = bv
		cm = cl
		dh = eQ
		di = eR
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aP = bv
	cm = cl
	dh = eQ
	di = eR
	goto ay
bG:
	dl = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dl != 0 {
		goto hy
	}
	l = b
	n = c
	o = e
	p = 263
	q = aD
	r = 0
	s = x
	t = j
	u = h
	v = d
	w = bz
	goto a
ep:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < lZ {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = lZ + 1
hz:
	l5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < l5 {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = l5 + 1
hA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = by
	eU = 2
	eV = b + 176
	l6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l6 {
		aQ = by
		cn = bx
		dj = eU
		dk = eV
		goto aw
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = l7
	if l7 != 0 {
		aQ = by
		cn = bx
		dj = eU
		dk = eV
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	aQ = by
	cn = bx
	dj = eU
	dk = eV
	goto aw
eq:
	mc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mc {
		goto cv
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = md
	if md != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
cv:
	bz = l8
	goto bG
hy:
	me = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < me {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = me + 1
hB:
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = bz
	mf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mf {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mf + 1
hC:
	*(*int32)(unsafe.Add(a, uint32(dl)+20)) = e
	cx = dl
	cy = b
	cz = c
	cA = e
	cB = x
	cC = j
	cD = h
	cE = d
	cF = bz
	goto a3
el:
	tI = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[142])))
	mq = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if mq == 0 {
		goto hD
	}
	tJ = m.T0[mq].(func(*base.Module, int32, int32) int32)(m, Z, mp)
	a = m.M
	eY = tJ
hE:
	if eY == 0 {
		W = V
		goto c
	}
	bA = eY
	goto bA
hD:
	tK = m.Env.PyObject_GetAttr(m, Z, mp)
	a = m.M
	eY = tK
	goto hE
em:
	eZ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < mr {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = mr + 1
hF:
	ms = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ms {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ms + 1
hG:
	mt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mt {
		goto cw
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = mu
	if mu != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cw:
	co = eZ
	bB = e0
	mv = 4
	mw = b + 176
	goto en
ej:
	e1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < mM {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = mM + 1
hH:
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if cs != 0 {
		goto hI
	}
	e2 = 0
cx:
	ct = e2
	mP = ac
	cu = e1
	goto ek
hI:
	mN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < mN {
		e2 = cs
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = mN + 1
	e2 = cs
	goto cx
cC:
	nk = 95378
	goto cD
}
func Fn8977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eK, kF, kG, kH, kI, eL, eM, kJ, kK, eN, eO, kL, kM, eP, eQ int64
	var kN, b, dt, kO, du, dv, eR, dw, eS, dx, eT, dy, eU, kP, kQ, eV int32
	var kR, eW, kS, eX, cb, eY, kT, eZ, kU, e0, cc, kV, dz, kW, dA, cd int32
	var e1, e2, ce, e3, dB, dC, dD, e4, dE, e5, kX, e6, kY, e7, dF, kZ int32
	var e8, k0, e9, bc, k1, fa, fb, k2, k3, k4, T, U, f, fc, fd, fe int32
	var k5, dG, k6, bd, ff, k7, fg, fh, k8, k9, la, dH, lb, dI, be, fi int32
	var lc, ld, dJ, le, lf, s, fj, fk, lg, lh, fl, ap, fm, fn, fo, fp int32
	var li, lj, lk, fq, fr, g, fs, ll, dK, lm, bf, ft, fu, ln, lo, lp int32
	var fv, I, lq, fw, lr, fx, ls, lt, J, fy, fz, fA, lu, lv, dL, dM int32
	var fB, fC, fD, fE, fF, bg, aq, fG, t, fH, fI, fJ, fK, dN, lw, lx int32
	var ly, fL, fM, fN, lz, dO, cf, fO, c, fP, lA, dP, lB, bh, fQ, fR int32
	var lC, lD, lE, fS, K, lF, fT, lG, fU, lH, lI, L, N, fV, fW, lJ int32
	var lK, dQ, dR, fX, fY, fZ, f0, ar, bi, f1, f2, lL, lM, i, f3, f4 int32
	var f5, f6, dS, f7, lN, dT, lO, bj, f8, f9, lP, lQ, lR, ga, O, lS int32
	var gb, lT, gc, lU, lV, X, as, gd, ge, gf, gg, gh, gi, gj, cg, gk int32
	var gl, gm, l, dU, gn, gp, gq, lW, dV, bk, gr, dW, lX, j, gs, gt int32
	var gu, gv, gw, lY, lZ, at, gx, gy, gz, bl, o, gA, gB, gC, l4, gD int32
	var l5, l6, l7, l8, bm, dX, gE, gF, l9, gG, ma, mb, mc, md, me, gH int32
	var mf, gI, mg, bn, gJ, mh, gK, ch, gL, gM, gN, ci, mi, cj, gO, mj int32
	var mk, gP, ml, dY, mm, bo, gQ, gR, mn, mo, mp, gS, v, gT, gU, mq int32
	var mr, bp, gV, gW, bq, ms, mt, dZ, d0, gX, gY, gZ, g0, g1, br, g2 int32
	var au, P, g3, g4, g5, g6, g7, g8, g9, ck, ha, mu, mv, hb, hc, hd int32
	var mw, mx, d1, cl, he, bs, my, mz, d2, hf, hg, hh, k, hi, h, mA int32
	var d3, hj, mB, mC, d4, d5, hk, hl, mD, hm, cm, bt, w, d6, d, hn int32
	var mE, e, ho, hp, hq, hr, hs, mF, mG, av, ht, hu, p, hv, hw, hx int32
	var mH, hy, mI, mJ, mK, mL, bu, d7, hz, hA, mM, hB, mN, mO, mP, mQ int32
	var mR, hC, mS, hD, mT, bv, hE, mU, hF, hG, cn, hH, hI, hJ, co, mV int32
	var cp, hK, mW, mX, hL, hM, mY, mZ, x, hN, hO, hP, cq, hQ, hR, m0 int32
	var m1, n, hS, d8, hT, hU, hV, hW, hX, hY, m2, d9, m3, bw, hZ, h0 int32
	var m4, m5, m6, h1, r, h2, h3, m7, m8, cr, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, m9, na, nb, nc, bx, q, ic, id, ie, ig, nd, ne, aw, ea int32
	var ih, ii, ij, nf, ng, nh, ni, nj, nk, nl, nm, ik, il, nn, ax, Q int32
	var im, no, np, ay, eb, in, io, ip, nq, nr, ns, nt, nu, nv, nw, nx int32
	var iq, ir, ny, az, is, Y, it, aA, iu, iv, iw, ec, nz, nA, by, nB int32
	var u, ix, iy, iz, iA, iB, iC, nC, nD, iD, iE, iF, nE, ed, cs, iG int32
	var V, ee, W, iH, iI, iJ, iK, iL, iM, nF, iN, ef, nG, nH, iO, nI int32
	var nJ, nK, nL, eg, iP, R, iQ, iR, iS, iT, iU, ct, iV, nM, nN, nO int32
	var nP, nQ, nR, nS, iW, iX, iY, nT, nU, aB, eh, iZ, i0, i1, nV, nW int32
	var nX, nY, nZ, n0, n1, n2, i2, i3, n3, aC, Z, i4, i5, i6, i7, i8 int32
	var i9, ja, jb, jc, jd, cu, cv, je, n4, n5, ei, cw, cx, cy, jf, jg int32
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, aD, aa, ab, aE, aF, cz, jq int32
	var jr, js, ej, aG, aH, aI, aJ, cA, cB, cC, cD, jt, ju, jv, jw, jx int32
	var jy, jz, jA, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, jB, cO, cP int32
	var cQ, ek, el, cR, jC, jD, jE, jF, cS, em, en, eo, ep, eq, er, es int32
	var et, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, eu, ac, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, jS, jT, bM, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, jU, jV, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, jW, jX, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, jY, jZ, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, j0 int32
	var j1, j2, j3, eH, eI, eJ, b0, j4, j5, bb, y, z, A, B, C, D int32
	var E, F, G, H, j6, b1, b2, S, b3, b4, dj, b5, b6, b7, b8, j7 int32
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, dk int32
	var kn, ko, dl, kp, kq, dm, kr, ks, dn, kt, ku, kv, do, n6, n7, n8 int32
	var dp, kw, kx, dq, ky, kz, dr, kA, kB, ds, kC, kD, kE, b9, ca int32
	var n9, oa, ob float64
	_, _, _, _ = k1, k4, nS, n8
	eK = 0
	kN = m.G0
	b = kN - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eK
	dt = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kO
	kF = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kG
	if l3 == 0 {
		goto ac
	}
	du = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if du < 0 {
		goto t
	}
	if du == 0 {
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
		goto ag
	case 4:
		goto by
	default:
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bc + 49926
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc + 24961
	k1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bA
	}
	fa = bc + 7248
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fa
	if l2 < 2 {
		goto bC
	}
	fb = 4
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fb
	k2 = m.G10
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, bc+94797, b)
	a = m.M
j:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dq == 0 {
		goto u
	}
	ky = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ky {
		goto u
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kz
	if kz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
u:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dr == 0 {
		goto v
	}
	kA = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < kA {
		goto v
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = kB
	if kB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
v:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ds == 0 {
		goto w
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kC {
		goto w
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = kD
	if kD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
w:
	kE = m.G1
	Fn8838(m, kE+49919, 211, kE+3178)
	a = m.M
	b9 = 0
	ca = b
k:
	m.G0 = ca + 128
	return b9
t:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dp == 0 {
		goto j
	}
	kw = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < kw {
		goto j
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = kx
	if kx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto j
ah:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do + 49926
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = do + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do + 24961
	n6 = m.G10
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_Format(m, n7, do+94797, b+48)
	a = m.M
	goto t
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fc {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fc + 1
bE:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fe = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[146])))
	dG = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[147])))
	k6 = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, k5, dG, k6)
	a = m.M
	if bd == 0 {
		goto bF
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bd)))
	if ff < 1073741824 {
		goto bG
	}
	k7 = m.G5
	if bd == k7 {
		goto x
	}
	g = 0
d:
	fs = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[146])))
	dK = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[147])))
	lm = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, ll, dK, lm)
	a = m.M
	if bf == 0 {
		goto bH
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ft {
		I = bf
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ft + 1
	I = bf
ai:
	lq = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[148])))
	lr = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if fx == 0 {
		goto bI
	}
	ls = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, I, fw)
	a = m.M
	J = ls
bJ:
	if J != 0 {
		goto bK
	}
	fy = 0
	gg = I
	gh = fy
	gi = 225
	gj = fy
bL:
	cg = 0
	jt = gg
	ju = cg
	jv = cg
	jw = gh
	jx = cg
	jy = gi
	jz = gj
	jA = cg
bM:
	cE = jt
	cF = ju
	cG = 0
	cH = jv
	cI = jw
	cJ = f
	cK = jx
	cL = jy
	cM = jz
	cN = jA
y:
	jB = 0
	cT = cE
	cU = cF
	cV = cG
	cW = cH
	cX = cI
	cY = cJ
	cZ = g
	c0 = cK
	c1 = cL
	c2 = cM
	c3 = jB
	c4 = jB
	c5 = cN
bN:
	jW = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < jW {
		bN = cU
		bO = cV
		bP = b
		bQ = cW
		bR = cX
		bS = cY
		bT = cZ
		bU = c0
		bV = c1
		bW = c2
		bX = c3
		bY = c4
		bZ = c5
		goto z
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = jX
	if jX != 0 {
		bN = cU
		bO = cV
		bP = b
		bQ = cW
		bR = cX
		bS = cY
		bT = cZ
		bU = c0
		bV = c1
		bW = c2
		bX = c3
		bY = c4
		bZ = c5
		goto z
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	bN = cU
	bO = cV
	bP = b
	bQ = cW
	bR = cX
	bS = cY
	bT = cZ
	bU = c0
	bV = c1
	bW = c2
	bX = c3
	bY = c4
	bZ = c5
z:
	if bO == 0 {
		ad = bN
		ae = bP
		af = bQ
		ag = bR
		ah = bS
		ai = bT
		aj = bU
		ak = bV
		al = bW
		am = bX
		an = bY
		ao = bZ
		goto A
	}
	c6 = bN
	c7 = bO
	c8 = bP
	c9 = bQ
	da = bR
	db = bS
	dc = bT
	dd = bU
	de = bV
	df = bW
	dg = bX
	dh = bY
	di = bZ
bO:
	jY = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jY {
		ad = c6
		ae = c8
		af = c9
		ag = da
		ah = db
		ai = dc
		aj = dd
		ak = de
		al = df
		am = dg
		an = dh
		ao = di
		goto A
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = jZ
	if jZ != 0 {
		ad = c6
		ae = c8
		af = c9
		ag = da
		ah = db
		ai = dc
		aj = dd
		ak = de
		al = df
		am = dg
		an = dh
		ao = di
		goto A
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	ad = c6
	ae = c8
	af = c9
	ag = da
	ah = db
	ai = dc
	aj = dd
	ak = de
	al = df
	am = dg
	an = dh
	ao = di
A:
	if an == 0 {
		goto B
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < j0 {
		goto B
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = j1
	if j1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
B:
	if am == 0 {
		y = ad
		z = ae
		A = af
		B = ag
		C = ah
		D = ai
		E = aj
		F = ak
		G = al
		H = ao
		goto a
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < j2 {
		y = ad
		z = ae
		A = af
		B = ag
		C = ah
		D = ai
		E = aj
		F = ak
		G = al
		H = ao
		goto a
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = j3
	if j3 != 0 {
		y = ad
		z = ae
		A = af
		B = ag
		C = ah
		D = ai
		E = aj
		F = ak
		G = al
		H = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	y = ad
	z = ae
	A = af
	B = ag
	C = ah
	D = ai
	E = aj
	F = ak
	G = al
	H = ao
a:
	j6 = m.G1
	Fn8838(m, j6+49919, F, j6+3178)
	a = m.M
	b1 = 0
	b2 = y
	S = z
	b3 = A
	b4 = B
	dj = C
	b5 = D
	b6 = E
	b7 = G
	b8 = H
bP:
	if b5 == 0 {
		goto C
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < j7 {
		goto C
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = j8
	if j8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
C:
	if b4 == 0 {
		goto D
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < j9 {
		goto D
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ka
	if ka != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
D:
	if b7 == 0 {
		goto E
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kb {
		goto E
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = kc
	if kc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
E:
	if b3 == 0 {
		goto F
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kd {
		goto F
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ke
	if ke != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
F:
	if b2 == 0 {
		goto G
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kf {
		goto G
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kg
	if kg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
G:
	if b8 == 0 {
		goto H
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kh {
		goto H
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ki
	if ki != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
H:
	if b6 == 0 {
		goto I
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kj {
		goto I
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = kk
	if kk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
I:
	kl = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kl {
		goto aj
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = km
	if km != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
aj:
	dk = *(*int32)(unsafe.Add(a, uint32(S)+80))
	if dk == 0 {
		goto J
	}
	kn = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < kn {
		goto J
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = ko
	if ko != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
J:
	dl = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if dl == 0 {
		goto K
	}
	kp = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < kp {
		goto K
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = kq
	if kq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
K:
	dm = *(*int32)(unsafe.Add(a, uint32(S)+88))
	if dm == 0 {
		goto L
	}
	kr = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < kr {
		goto L
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ks
	if ks != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
L:
	dn = *(*int32)(unsafe.Add(a, uint32(S)+92))
	if dn == 0 {
		b9 = b1
		ca = S
		goto k
	}
	kt = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < kt {
		b9 = b1
		ca = S
		goto k
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = ku
	if ku != 0 {
		b9 = b1
		ca = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	b9 = b1
	ca = S
	goto k
ac:
	dA = 0
	switch l2 + -2 {
	case 0:
		dB = dA
		dC = dA
		goto ak
	case 1:
		e2 = dA
		goto al
	case 2:
		goto bQ
	default:
		goto bz
	}
ad:
	kP = m.G1
	kQ = Fn8934(m, l3, l1+l2<<2, b+96, b+80, l2, du, kP+49926)
	a = m.M
	if kQ < 0 {
		goto t
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eV != 0 {
		cb = eV
		goto bR
	}
	kR = m.G11
	eW = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < eW {
		goto bS
	}
	kS = m.G11
	*(*int32)(unsafe.Add(a, uint32(kS))) = eW + 1
bS:
	eX = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eX
	cb = eX
bR:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eY != 0 {
		cc = eY
		goto bT
	}
	kT = m.G11
	eZ = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < eZ {
		goto bU
	}
	kU = m.G11
	*(*int32)(unsafe.Add(a, uint32(kU))) = eZ + 1
bU:
	e0 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e0
	cc = e0
bT:
	if 1 < uint32(l2) {
		T = cb
		U = cc
		goto c
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if kV == 0 {
		kv = l2
		goto ah
	}
	dz = l2 + 1
	if dz == 2 {
		T = cb
		U = cc
		goto c
	}
	kW = *(*int32)(unsafe.Add(a, uint32(b+80+dz<<2)))
	if kW == 0 {
		kv = dz
		goto ah
	}
	T = cb
	U = cc
	goto c
ae:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	eU = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < eU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = eU + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dy
	goto ad
af:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < eT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = eT + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dx
	goto ae
ag:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < eS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = eS + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	goto af
by:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < eR {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = eR + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dv
	goto ag
ak:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < e4 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = e4 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	e5 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < e5 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = e5 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
	if dB != 0 {
		dF = dB
		goto b1
	}
	kX = m.G11
	e6 = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < e6 {
		goto b2
	}
	kY = m.G11
	*(*int32)(unsafe.Add(a, uint32(kY))) = e6 + 1
b2:
	e7 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e7
	dF = e7
b1:
	if dC != 0 {
		T = dF
		U = dC
		goto c
	}
	kZ = m.G11
	e8 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < e8 {
		goto b3
	}
	k0 = m.G11
	*(*int32)(unsafe.Add(a, uint32(k0))) = e8 + 1
b3:
	e9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e9
	T = dF
	U = e9
	goto c
al:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < e3 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = e3 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	dB = ce
	dC = e2
	goto ak
bQ:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < e1 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = e1 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd
	e2 = cd
	goto al
bA:
	fa = bc + 7675
	goto bB
bC:
	fb = 2
	goto bD
am:
	bb = 0
	y = bb
	z = b
	A = bb
	B = bb
	C = f
	D = bb
	E = j4
	F = j5
	G = bb
	H = bb
	goto a
an:
	j4 = 0
	j5 = 219
	goto am
M:
	b0 = 0
	y = b0
	z = b
	A = b0
	B = b0
	C = f
	D = eH
	E = eI
	F = eJ
	G = b0
	H = b0
	goto a
e:
	if aY == 0 {
		bN = aZ
		bO = a0
		bP = b
		bQ = a1
		bR = a2
		bS = a3
		bT = a4
		bU = a5
		bV = a6
		bW = a7
		bX = a8
		bY = a9
		bZ = ba
		goto z
	}
	cT = aY
	cU = aZ
	cV = a0
	cW = a1
	cX = a2
	cY = a3
	cZ = a4
	c0 = a5
	c1 = a6
	c2 = a7
	c3 = a8
	c4 = a9
	c5 = ba
	goto bN
l:
	jU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jU {
		aY = aK
		aZ = aL
		a0 = aM
		a1 = aO
		a2 = aP
		a3 = aQ
		a4 = aR
		a5 = aS
		a6 = aT
		a7 = aU
		a8 = aV
		a9 = aW
		ba = aX
		goto e
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jV
	if jV != 0 {
		aY = aK
		aZ = aL
		a0 = aM
		a1 = aO
		a2 = aP
		a3 = aQ
		a4 = aR
		a5 = aS
		a6 = aT
		a7 = aU
		a8 = aV
		a9 = aW
		ba = aX
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aY = aK
	aZ = aL
	a0 = aM
	a1 = aO
	a2 = aP
	a3 = aQ
	a4 = aR
	a5 = aS
	a6 = aT
	a7 = aU
	a8 = aV
	a9 = aW
	ba = aX
	goto e
ao:
	if ex == 0 {
		aY = bM
		aZ = ev
		a0 = ew
		a1 = ey
		a2 = bM
		a3 = ez
		a4 = eA
		a5 = eB
		a6 = eC
		a7 = eD
		a8 = eE
		a9 = eF
		ba = eG
		goto e
	}
	aK = bM
	aL = ev
	aM = ew
	aN = ex
	aO = ey
	aP = bM
	aQ = ez
	aR = eA
	aS = eB
	aT = eC
	aU = eD
	aV = eE
	aW = eF
	aX = eG
	goto l
f:
	jS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jS {
		goto ap
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jT
	if jT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	bM = bD
	ev = bz
	ew = bA
	ex = bB
	ey = bC
	ez = bE
	eA = bF
	eB = bK
	eC = bG
	eD = bH
	eE = bI
	eF = bJ
	eG = bL
	goto ao
aq:
	eu = 0
	ac = jH
	bz = jI
	bA = eu
	bB = jJ
	bC = jK
	bD = jL
	bE = jM
	bF = jN
	bG = jO
	bH = jP
	bI = eu
	bJ = eu
	bK = jQ
	bL = jR
	goto f
N:
	jG = 0
	jH = em
	jI = en
	jJ = jG
	jK = eo
	jL = ep
	jM = f
	jN = eq
	jO = er
	jP = es
	jQ = jG
	jR = et
	goto aq
ar:
	cS = 0
	em = jC
	en = cS
	eo = cS
	ep = jD
	eq = jE
	er = jF
	es = cS
	et = cS
	goto N
x:
	dJ = 0
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[149])))
	s = Fn8831(m, lf, dJ, dJ)
	a = m.M
	if s != 0 {
		goto b6
	}
	j4 = dJ
	j5 = 220
	goto am
as:
	if 1073741823 < dI {
		goto at
	}
	fi = dI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fi
	if fi != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	lc = m.G5
	if be == lc {
		goto x
	}
	g = 0
	goto d
bF:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto b7
	}
	k8 = m.G15
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_GivenExceptionMatches(m, fh, k9)
	a = m.M
	if la == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dH = Fn8858(m, dG)
	a = m.M
	if dH == 0 {
		goto an
	}
	lb = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = lb
	be = dH
	goto as
bG:
	fg = ff + 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fg
	dI = fg
	be = bd
	goto as
at:
	ld = m.G5
	if be == ld {
		goto x
	}
	g = 0
	goto d
b6:
	fj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fj {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fj + 1
b8:
	fk = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	fl = 0
	ap = m.Env.PyObject_VectorcallMethod(m, lh, b+96, int32(-2147483646), fl)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fm {
		goto au
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fn
	if fn != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	if ap == 0 {
		eH = s
		eI = fl
		eJ = 222
		goto M
	}
	fo = 0
	fp = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[146])))
	lj = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[147])))
	lk = m.Env.PyDict_SetItem(m, li, lj, ap)
	a = m.M
	if !(fo <= lk) {
		jC = ap
		jD = fo
		jE = s
		jF = 222
		goto ar
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fq {
		g = s
		goto d
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fr
	if fr != 0 {
		g = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	g = s
	goto d
av:
	eH = g
	eI = 0
	eJ = 225
	goto M
bH:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto b9
	}
	ln = m.G15
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_GivenExceptionMatches(m, fu, lo)
	a = m.M
	if lp == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	fv = Fn8858(m, dK)
	a = m.M
	if fv == 0 {
		goto av
	}
	I = fv
	goto ai
bI:
	lt = m.Env.PyObject_GetAttr(m, I, fw)
	a = m.M
	J = lt
	goto bJ
O:
	cR = 0
	y = cR
	z = b
	A = cR
	B = c
	C = f
	D = g
	E = el
	F = 226
	G = cR
	H = cR
	goto a
m:
	ek = 0
	y = ek
	z = b
	A = ek
	B = c
	C = cO
	D = g
	E = cP
	F = cQ
	G = i
	H = ek
	goto a
aw:
	cO = f
	cP = dS
	cQ = 228
	goto m
ca:
	gk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gk {
		goto ax
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gl
	if gl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	if gf == 0 {
		goto cb
	}
	gm = 0
	l = m.Env.PyList_New(m, gm)
	a = m.M
	if l != 0 {
		goto cc
	}
	cO = f
	cP = gm
	cQ = 229
	goto m
bK:
	fz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fz {
		goto ay
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fA
	if fA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ay:
	lu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lv = m.G21
	if lu == lv {
		goto cd
	}
	fF = b + 100
	bg = J
	aq = 0
	fG = -2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	t = Fn8842(m, bg, fF, fG)
	a = m.M
	if aq == 0 {
		goto P
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fH {
		goto P
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fI
	if fI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
P:
	fJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fJ {
		goto az
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fK
	if fK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
az:
	dN = 0
	if t != 0 {
		goto cf
	}
	eH = g
	eI = dN
	eJ = 225
	goto M
cd:
	dL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < fB {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = fB + 1
cg:
	fC = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < fC {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = fC + 1
ch:
	fD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fD {
		goto aA
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fE
	if fE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	fF = b + 96
	bg = dL
	aq = dM
	fG = 2
	goto ce
cf:
	lw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lx = m.G30
	if lw != lx {
		goto aB
	}
	ly = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, t)
	a = m.M
	if ly == 0 {
		goto aB
	}
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if fL <= 1073741823 {
		goto ci
	}
	c = t
Q:
	fP = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[146])))
	dP = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[147])))
	lB = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, lA, dP, lB)
	a = m.M
	if bh == 0 {
		goto cj
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fQ {
		K = bh
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fQ + 1
	K = bh
aC:
	lF = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[152])))
	lG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if fU == 0 {
		goto ck
	}
	lH = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, K, fT)
	a = m.M
	L = lH
cl:
	if L != 0 {
		goto cm
	}
	N = 0
	aK = N
	aL = N
	aM = N
	aN = K
	aO = N
	aP = c
	aQ = f
	aR = g
	aS = N
	aT = 226
	aU = N
	aV = N
	aW = N
	aX = N
	goto l
aD:
	if 1073741823 < dO {
		c = cf
		goto Q
	}
	fO = dO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fO
	if fO != 0 {
		c = cf
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = cf
	goto Q
aB:
	fN = m.Env.PySequence_List(m, t)
	a = m.M
	if fN != 0 {
		goto cn
	}
	jC = t
	jD = 0
	jE = g
	jF = 225
	goto ar
ci:
	fM = fL + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = fM
	dO = fM
	cf = t
	goto aD
cn:
	lz = *(*int32)(unsafe.Add(a, uint32(t)))
	dO = lz
	cf = fN
	goto aD
cj:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto co
	}
	lC = m.G15
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, fR, lD)
	a = m.M
	if lE == 0 {
		el = dN
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fS = Fn8858(m, dP)
	a = m.M
	if fS == 0 {
		el = dN
		goto O
	}
	K = fS
	goto aC
ck:
	lI = m.Env.PyObject_GetAttr(m, K, fT)
	a = m.M
	L = lI
	goto cl
cm:
	fV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fV {
		goto aE
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fW
	if fW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aE:
	lJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lK = m.G21
	if lJ == lK {
		goto cp
	}
	ar = 0
	bi = L
	f1 = b + 100
	f2 = -2147483646
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fd
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lM
	i = Fn8842(m, bi, f1, f2)
	a = m.M
	if ar == 0 {
		goto R
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f3 {
		goto R
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = f4
	if f4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	f5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f5 {
		goto aF
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f6
	if f6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aF:
	dS = 0
	if i == dS {
		el = dS
		goto O
	}
	f7 = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[146])))
	dT = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[154])))
	lO = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, lN, dT, lO)
	a = m.M
	if bj == 0 {
		goto cr
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f8 {
		O = bj
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = f8 + 1
	O = bj
aG:
	lS = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[155])))
	lT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if gc == 0 {
		goto cs
	}
	lU = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, O, gb)
	a = m.M
	X = lU
ct:
	if X != 0 {
		goto cu
	}
	as = 0
	c6 = as
	c7 = O
	c8 = b
	c9 = as
	da = c
	db = f
	dc = g
	dd = as
	de = 228
	df = i
	dg = as
	dh = as
	di = as
	goto bO
cp:
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < fX {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = fX + 1
cv:
	fY = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < fY {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = fY + 1
cw:
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto aH
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	ar = dR
	bi = dQ
	f1 = b + 96
	f2 = 3
	goto cq
cr:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto cx
	}
	lP = m.G15
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, f9, lQ)
	a = m.M
	if lR == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	ga = Fn8858(m, dT)
	a = m.M
	if ga == 0 {
		goto aw
	}
	O = ga
	goto aG
cs:
	lV = m.Env.PyObject_GetAttr(m, O, gb)
	a = m.M
	X = lV
	goto ct
cu:
	gd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gd {
		goto aI
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ge
	if ge != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aI:
	gf = m.Env.PyObject_IsInstance(m, f, X)
	a = m.M
	if gf != -1 {
		goto ca
	}
	gg = X
	gh = c
	gi = 228
	gj = i
	goto bL
n:
	jt = c
	ju = j
	jv = l
	jw = c
	jx = 0
	jy = cC
	jz = i
	jA = cD
	goto bM
o:
	cE = c
	cF = e
	cG = cA
	cH = h
	cI = c
	cJ = k
	cK = w
	cL = cB
	cM = i
	cN = d
	goto y
aJ:
	cE = c
	cF = e
	cG = cq
	cH = h
	cI = c
	cJ = k
	cK = n
	cL = 245
	cM = i
	cN = d
	goto y
b:
	aK = c
	aL = e
	aM = aG
	aN = r
	aO = h
	aP = c
	aQ = k
	aR = g
	aS = n
	aT = aH
	aU = i
	aV = aI
	aW = aJ
	aX = d
	goto l
S:
	aG = 0
	aH = ee
	aI = ej
	aJ = W
	goto b
p:
	cz = m.Env.PyList_AsTuple(m, aa)
	a = m.M
	if cz != 0 {
		goto cy
	}
	y = aD
	z = b
	A = aa
	B = c
	C = ab
	D = g
	E = aE
	F = 251
	G = i
	H = aF
	goto a
aK:
	aD = jl
	aa = jm
	ab = jn
	aE = jo
	aF = jp
	goto p
aL:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	jl = jg
	jm = jh
	jn = ji
	jo = jj
	jp = jk
	goto aK
cb:
	my = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(my)+87)))
	if mz&4 != 0 {
		k = f
		goto aM
	}
	d2 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d2 != 0 {
		goto cz
	}
	cO = f
	cP = 0
	cQ = 237
	goto m
cc:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		gp = dU
		goto cA
	}
	gn = dU + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = gn
	gp = gn
cA:
	gq = 0
	lW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lW < 1 {
		d1 = gp
		cl = gq
		goto aN
	}
	dV = 0
	bk = dV
	gr = dV
	dW = dV
cB:
	lX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(lX+dW)))
	gs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gs {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gs + 1
cC:
	if bk == 0 {
		goto T
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gt {
		goto T
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gu
	if gu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
T:
	gv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gv {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gv + 1
cD:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gw
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	at = m.Env.PyObject_VectorcallMethod(m, lZ, b+96, int32(-2147483647), gw)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gx {
		goto aO
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gy
	if gy != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	gz = 231
	bl = 0
	if at == bl {
		cC = gz
		cD = bl
		goto n
	}
	o = Fn8966(m, at, -1, 1)
	a = m.M
	if o != 0 {
		goto cE
	}
	cE = c
	cF = j
	cG = at
	cH = l
	cI = c
	cJ = f
	cK = 0
	cL = gz
	cM = i
	cN = bl
	goto y
aN:
	if d1 <= 1073741823 {
		goto cF
	}
	aD = cl
	aa = l
	ab = f
	aE = gq
	aF = 0
	goto p
cG:
	mx = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = mx
	cl = j
	goto aN
cE:
	gA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gA {
		goto aP
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gB
	if gB != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aP:
	gC = 1
	l4 = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[157])))
	if o == gD {
		ch = gC
		goto U
	}
	l5 = m.G5
	if o == l5 {
		goto aQ
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l7 = m.G20
	if l6 != l7 {
		goto cH
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if l8 != 1 {
		goto aQ
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dX = bm & 32
	gE = int32(uint32(bm)>>2) & 7
	if gE == 1 {
		goto cI
	}
	if gE != 2 {
		goto cJ
	}
	if dX == 0 {
		goto cK
	}
	if bm&64 != 0 {
		goto cL
	}
	gF = 28
cM:
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(o+gF))))
	bn = l9
q:
	if bn == 37 {
		ch = gC
		goto U
	}
aQ:
	ch = 0
U:
	gL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gL {
		goto aR
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gM
	if gM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aR:
	if ch == 0 {
		goto cN
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+8))
	mi = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[157])))
	if gN <= ci {
		goto aS
	}
	if ci <= gN>>1 {
		goto aS
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gO {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gO + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ci + 1
	mj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(mj+ci<<2))) = cj
r:
	hd = gr + 1
	mw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hd < mw {
		bk = j
		gr = hd
		dW = dW + 4
		goto cB
	}
	goto cG
cH:
	gJ = 0
	mh = m.Env.PyObject_RichCompare(m, o, gD, int32(2))
	a = m.M
	gK = Fn8951(m, mh)
	a = m.M
	if gJ <= gK {
		ch = gK
		goto U
	}
	em = o
	en = j
	eo = l
	ep = c
	eq = g
	er = 231
	es = i
	et = gJ
	goto N
cJ:
	if dX == 0 {
		goto cP
	}
	if bm&64 != 0 {
		goto cQ
	}
	gH = 28
cR:
	gI = o + gH
cS:
	mg = *(*int32)(unsafe.Add(a, uint32(gI)))
	bn = mg
	goto q
cK:
	md = *(*int32)(unsafe.Add(a, uint32(o)+28))
	me = int32(*(*uint16)(unsafe.Add(a, uint32(md))))
	bn = me
	goto q
cI:
	if dX == 0 {
		goto cT
	}
	if bm&64 != 0 {
		goto cU
	}
	gG = 28
cV:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(o+gG))))
	bn = ma
	goto q
cL:
	gF = 20
	goto cM
cT:
	mb = *(*int32)(unsafe.Add(a, uint32(o)+28))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	bn = mc
	goto q
cU:
	gG = 20
	goto cV
cP:
	mf = *(*int32)(unsafe.Add(a, uint32(o)+28))
	gI = mf
	goto cS
cQ:
	gH = 20
	goto cR
cN:
	gP = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[146])))
	dY = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[158])))
	mm = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, ml, dY, mm)
	a = m.M
	if bo == 0 {
		goto cW
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gQ {
		v = bo
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gQ + 1
	v = bo
aT:
	gT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gT {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gT + 1
cX:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gU
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bp = m.Env.PyObject_VectorcallMethod(m, mr, b+96, int32(-2147483647), gU)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gV {
		goto aU
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gW
	if gW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aU:
	if bp != 0 {
		goto cY
	}
	bq = 0
	aK = c
	aL = j
	aM = bq
	aN = v
	aO = l
	aP = c
	aQ = f
	aR = g
	aS = bq
	aT = 234
	aU = i
	aV = bq
	aW = bq
	aX = bq
	goto l
aS:
	mk = m.Env.PyList_Append(m, l, cj)
	a = m.M
	if mk != -1 {
		goto r
	}
	cC = 232
	cD = bl
	goto n
aV:
	cC = 234
	cD = bl
	goto n
cW:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto cZ
	}
	mn = m.G15
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = m.Env.PyErr_GivenExceptionMatches(m, gR, mo)
	a = m.M
	if mp == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	gS = Fn8858(m, dY)
	a = m.M
	if gS == 0 {
		goto aV
	}
	v = gS
	goto aT
cY:
	ms = *(*int32)(unsafe.Add(a, uint32(v)+4))
	mt = m.G21
	if ms == mt {
		goto c0
	}
	g1 = -2147483644
	br = v
	g2 = b + 96 | 4
	au = 0
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	P = Fn8842(m, br, g2, g1)
	a = m.M
	if au == 0 {
		goto V
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g3 {
		goto V
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g4
	if g4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
V:
	g5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g5 {
		goto aW
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g6
	if g6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aW:
	g7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g7 {
		goto aX
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g8
	if g8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aX:
	if P != 0 {
		goto c2
	}
	cC = 234
	cD = 0
	goto n
c0:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < gX {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = gX + 1
c3:
	gY = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < gY {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gY + 1
c4:
	gZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gZ {
		goto aY
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g0
	if g0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aY:
	g1 = 5
	br = dZ
	g2 = b + 96
	au = d0
	goto c1
c2:
	g9 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if g9 <= ck {
		goto aZ
	}
	if ck <= g9>>1 {
		goto aZ
	}
	ha = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ha {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ha + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ck + 1
	mu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(mu+ck<<2))) = P
c6:
	hb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hb {
		goto r
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hc
	if hc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto r
aZ:
	mv = m.Env.PyList_Append(m, l, P)
	a = m.M
	if mv != -1 {
		goto c6
	}
	em = P
	en = j
	eo = l
	ep = c
	eq = g
	er = 234
	es = i
	et = 0
	goto N
cF:
	he = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = he
	bs = 0
	if he == bs {
		jg = cl
		jh = l
		ji = f
		jj = bs
		jk = bs
		goto aL
	}
	aD = cl
	aa = l
	ab = f
	aE = bs
	aF = bs
	goto p
aM:
	hi = 0
	h = m.Env.PyList_New(m, hi)
	a = m.M
	if h != 0 {
		goto c7
	}
	cO = k
	cP = hi
	cQ = 238
	goto m
cz:
	hf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hf {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hf + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(d2)+16)) = f
	hg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hg {
		goto a0
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hh
	if hh != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a0:
	k = d2
	goto aM
c7:
	mA = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[159])))
	hj = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < hj {
		d4 = d3
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = hj + 1
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[159])))
	d4 = mC
c9:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		hl = d5
		goto da
	}
	hk = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hk
	hl = hk
da:
	mD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= mD {
		goto db
	}
	hm = 0
	ei = hl
	cw = hm
	cx = hm
	cy = d4
dc:
	if 1073741823 < ei {
		jl = cw
		jm = h
		jn = k
		jo = cx
		jp = cy
		goto aK
	}
	jf = ei + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jf
	if jf != 0 {
		aD = cw
		aa = h
		ab = k
		aE = cx
		aF = cy
		goto p
	}
	jg = cw
	jh = h
	ji = k
	jj = cx
	jk = cy
	goto aL
db:
	cm = 0
	bt = cm
	w = cm
	d6 = cm
	d = d4
	hn = cm
dd:
	mE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(mE+d6)))
	ho = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ho {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ho + 1
de:
	if bt == 0 {
		goto W
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hp {
		goto W
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hq
	if hq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
W:
	hr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hr {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hr + 1
df:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hs
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	av = m.Env.PyObject_VectorcallMethod(m, mG, b+96, int32(-2147483647), hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ht {
		goto a1
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hu
	if hu != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a1:
	if av != 0 {
		goto dg
	}
	cA = 0
	cB = 241
	goto o
dh:
	n5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ei = n5
	cw = e
	cx = cu
	cy = cv
	goto dc
dg:
	p = Fn8966(m, av, -1, 1)
	a = m.M
	if p == 0 {
		jH = av
		jI = e
		jJ = 0
		jK = h
		jL = c
		jM = k
		jN = g
		jO = 241
		jP = i
		jQ = w
		jR = d
		goto aq
	}
	hv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hv {
		goto a2
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hw
	if hw != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a2:
	hx = 1
	mH = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[157])))
	if p == hy {
		cn = hx
		goto X
	}
	mI = m.G5
	if p == mI {
		goto a3
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mK = m.G20
	if mJ != mK {
		goto di
	}
	mL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if mL != 1 {
		goto a3
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d7 = bu & 32
	hz = int32(uint32(bu)>>2) & 7
	if hz == 1 {
		goto dj
	}
	if hz != 2 {
		goto dk
	}
	if d7 == 0 {
		goto dl
	}
	if bu&64 != 0 {
		goto dm
	}
	hA = 28
dn:
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(p+hA))))
	bv = mM
s:
	if bv == 37 {
		cn = hx
		goto X
	}
a3:
	cn = 0
X:
	hH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hH {
		goto a4
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hI
	if hI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a4:
	if cn == 0 {
		goto do
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	co = *(*int32)(unsafe.Add(a, uint32(h)+8))
	mV = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[157])))
	if hJ <= co {
		goto a5
	}
	if co <= hJ>>1 {
		goto a5
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hK {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = hK + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = co + 1
	mW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(mW+co<<2))) = cp
	cu = w
	cv = d
a6:
	je = hn + 1
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if je < n4 {
		bt = e
		w = cu
		d6 = d6 + 4
		d = cv
		hn = je
		goto dd
	}
	goto dh
di:
	hE = 0
	mU = m.Env.PyObject_RichCompare(m, p, hy, int32(2))
	a = m.M
	hF = Fn8951(m, mU)
	a = m.M
	if hE <= hF {
		cn = hF
		goto X
	}
	hG = 0
	bM = c
	ev = e
	ew = hE
	ex = p
	ey = h
	ez = k
	eA = g
	eB = w
	eC = 241
	eD = i
	eE = hG
	eF = hG
	eG = d
	goto ao
dk:
	if d7 == 0 {
		goto dq
	}
	if bu&64 != 0 {
		goto dr
	}
	hC = 28
ds:
	hD = p + hC
dt:
	mT = *(*int32)(unsafe.Add(a, uint32(hD)))
	bv = mT
	goto s
dl:
	mQ = *(*int32)(unsafe.Add(a, uint32(p)+28))
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(mQ))))
	bv = mR
	goto s
dj:
	if d7 == 0 {
		goto du
	}
	if bu&64 != 0 {
		goto dv
	}
	hB = 28
dw:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(p+hB))))
	bv = mN
	goto s
dm:
	hA = 20
	goto dn
du:
	mO = *(*int32)(unsafe.Add(a, uint32(p)+28))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(mO))))
	bv = mP
	goto s
dv:
	hB = 20
	goto dw
dq:
	mS = *(*int32)(unsafe.Add(a, uint32(p)+28))
	hD = mS
	goto dt
dr:
	hC = 20
	goto ds
do:
	hL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hL {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hL + 1
dx:
	hM = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	x = m.Env.PyObject_VectorcallMethod(m, mZ, b+96, int32(-2147483646), int32(0))
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hN {
		goto a7
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hO
	if hO != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a7:
	hP = 244
	cq = 0
	if x == cq {
		cA = cq
		cB = hP
		goto o
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hQ {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hQ + 1
dy:
	hR = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	n = m.Env.PyObject_VectorcallMethod(m, m1, b+96, int32(-2147483646), int32(0))
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hS {
		goto Y
	}
	d8 = hS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d8
	if d8 != 0 {
		hU = d8
		goto dz
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hT {
		goto Y
	}
	hU = hT
dz:
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hV
	if hV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	if n == 0 {
		cA = cq
		cB = hP
		goto o
	}
	if w == 0 {
		goto Z
	}
	hW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hW {
		goto Z
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hX
	if hX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	hY = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[146])))
	d9 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[158])))
	m3 = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, m2, d9, m3)
	a = m.M
	if bw == 0 {
		goto dA
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hZ {
		r = bw
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = hZ + 1
	r = bw
a8:
	h2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h2 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h2 + 1
dB:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h3
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	cr = m.Env.PyObject_VectorcallMethod(m, m8, b+96, int32(-2147483647), h3)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h4 {
		goto a9
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h5
	if h5 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a9:
	h6 = 0
	if cr != 0 {
		goto dC
	}
	h7 = 0
	aG = h7
	aH = 245
	aI = h6
	aJ = h7
	goto b
a5:
	mX = m.Env.PyList_Append(m, h, cp)
	a = m.M
	if mX != -1 {
		cu = w
		cv = d
		goto a6
	}
	cA = 0
	cB = 242
	goto o
dA:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 == 0 {
		goto dD
	}
	m4 = m.G15
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_GivenExceptionMatches(m, h0, m5)
	a = m.M
	if m6 == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	h1 = Fn8858(m, d9)
	a = m.M
	if h1 == 0 {
		goto aJ
	}
	r = h1
	goto a8
dC:
	h8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+52))
	ia = *(*int32)(unsafe.Add(a, uint32(h8)+56))
	if ia == 0 {
		goto ba
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	if ib == 0 {
		goto ba
	}
	m9 = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	bx = m9
bb:
	if bx != 0 {
		goto dE
	}
	aG = 0
	aH = 246
	aI = h6
	aJ = cr
	goto b
ba:
	if h9 == 0 {
		goto dF
	}
	na = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	if na != 0 {
		nb = Fn8964(m, k, d)
		a = m.M
		bx = nb
		goto bb
	}
dF:
	nc = Fn8965(m, k, d)
	a = m.M
	bx = nc
	goto bb
dE:
	q = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if q == 0 {
		ic = 0
		ac = bx
		bz = e
		bA = ic
		bB = r
		bC = h
		bD = c
		bE = k
		bF = g
		bG = 245
		bH = i
		bI = ic
		bJ = cr
		bK = n
		bL = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cr
	id = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < id {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = id + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = T
	ie = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ie {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ie + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = U
	ig = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nd = m.G34
	ne = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[163])))
	if ig != nd {
		goto dI
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ea&1 == 0 {
		goto dJ
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ih {
		Q = aw
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ih + 1
	Q = aw
bc:
	im = *(*int32)(unsafe.Add(a, uint32(d)+4))
	no = m.G34
	np = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[163])))
	if im != no {
		goto dK
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eb&1 == 0 {
		goto dL
	}
	in = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < in {
		Y = ay
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = in + 1
	Y = ay
bd:
	it = 249
	aA = Fn8967(m, Y, n, 0)
	a = m.M
	if aA != 0 {
		goto dM
	}
	ac = Q
	bz = e
	bA = q
	bB = r
	bC = h
	bD = c
	bE = k
	bF = g
	bG = it
	bH = i
	bI = 0
	bJ = Y
	bK = n
	bL = d
	goto f
dN:
	ja = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ja {
		goto be
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jb
	if jb != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
be:
	jc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jc {
		goto bf
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jd
	if jd != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bf:
	cu = n
	cv = i4
	goto a6
bg:
	aY = c
	aZ = e
	a0 = 0
	a1 = h
	a2 = c
	a3 = k
	a4 = g
	a5 = n
	a6 = i7
	a7 = i
	a8 = i8
	a9 = i9
	ba = d
	goto e
bh:
	iW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iW {
		goto bi
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iX
	if iX != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bi:
	iY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	nT = m.G34
	nU = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[163])))
	if iY != nT {
		goto dO
	}
	eh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eh&1 == 0 {
		goto dP
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iZ {
		Z = aB
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = iZ + 1
	Z = aB
bj:
	i4 = Fn8967(m, d, Z, 1)
	a = m.M
	if i4 != 0 {
		goto dN
	}
	i5 = 250
	i6 = Z
dQ:
	i7 = i5
	i8 = i6
	i9 = 0
	goto bg
aa:
	ac = Q
	bz = e
	bA = q
	bB = r
	bC = h
	bD = c
	bE = k
	bF = g
	bG = it
	bH = i
	bI = aA
	bJ = 0
	bK = n
	bL = d
	goto f
bk:
	nO = *(*int32)(unsafe.Add(a, uint32(iw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nO
	nP = m.G1
	nQ = m.G10
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_Format(m, nR, nP+58379, b+32)
	a = m.M
	goto aa
dR:
	iJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iJ {
		goto bl
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iK
	if iK != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bl:
	iL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iL {
		goto bm
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iM
	if iM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bm:
	nF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(nF)+64))
	if iN == 0 {
		goto dS
	}
	ef = 0
	nG = m.G1
	nH = m.Env.Py_EnterRecursiveCall(m, nG+12646)
	a = m.M
	if nH != 0 {
		ej = ef
		goto S
	}
	iO = m.T0[iN].(func(*base.Module, int32, int32, int32) int32)(m, r, W, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iO != 0 {
		R = iO
		goto bn
	}
	nI = m.Env.PyErr_Occurred(m)
	a = m.M
	if nI != 0 {
		ej = ef
		goto S
	}
	nJ = m.G1
	nK = m.G14
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	m.Env.PyErr_SetString(m, nL, nJ+45831)
	a = m.M
	aG = 0
	aH = ee
	aI = ef
	aJ = W
	goto b
bo:
	aG = q
	aH = iH
	aI = iI
	aJ = 0
	goto b
g:
	if ax != 0 {
		Q = ax
		goto bc
	}
	iH = 249
	iI = 0
	goto bo
dT:
	ik = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ii != 0 {
		goto dU
	}
	il = ik
dV:
	nn = m.Env.PyLong_FromLong(m, il+1)
	a = m.M
	ax = nn
	goto g
dI:
	nk = m.G33
	if ig != nk {
		goto dW
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	nl = m.Env.PyFloat_FromDouble(m, base.F64_add(n9, float64(1)))
	a = m.M
	ax = nl
	goto g
dJ:
	ii = ea & 2
	ij = int32(uint32(ea) >> 3)
	if ij == 1 {
		goto dT
	}
	if ij != 2 {
		goto dX
	}
	kH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	kI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	eL = kH<<30 | kI
	if ii != 0 {
		goto dY
	}
	eM = eL
dZ:
	nf = m.Env.PyLong_FromLongLong(m, eM+1)
	a = m.M
	ax = nf
	goto g
dX:
	ng = m.G34
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+48))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	ax = nj
	goto g
dY:
	eM = 0 - eL
	goto dZ
dW:
	nm = m.Env.PyNumber_Add(m, d, aw)
	a = m.M
	ax = nm
	goto g
dU:
	il = 0 - ik
	goto dV
h:
	if az != 0 {
		Y = az
		goto bd
	}
	is = 0
	ac = Q
	bz = e
	bA = q
	bB = r
	bC = h
	bD = c
	bE = k
	bF = g
	bG = 249
	bH = i
	bI = is
	bJ = is
	bK = n
	bL = d
	goto f
d0:
	iq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if io != 0 {
		goto d1
	}
	ir = iq
d2:
	ny = m.Env.PyLong_FromLong(m, ir+1)
	a = m.M
	az = ny
	goto h
dK:
	nv = m.G33
	if im != nv {
		goto d3
	}
	oa = *(*float64)(unsafe.Add(a, uint32(d)+8))
	nw = m.Env.PyFloat_FromDouble(m, base.F64_add(oa, float64(1)))
	a = m.M
	az = nw
	goto h
dL:
	io = eb & 2
	ip = int32(uint32(eb) >> 3)
	if ip == 1 {
		goto d0
	}
	if ip != 2 {
		goto d4
	}
	kJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	kK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	eN = kJ<<30 | kK
	if io != 0 {
		goto d5
	}
	eO = eN
d6:
	nq = m.Env.PyLong_FromLongLong(m, eO+1)
	a = m.M
	az = nq
	goto h
d4:
	nr = m.G34
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+48))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.T0[nt].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	az = nu
	goto h
d5:
	eO = 0 - eN
	goto d6
d3:
	nx = m.Env.PyNumber_Add(m, d, ay)
	a = m.M
	az = nx
	goto h
d1:
	ir = 0 - iq
	goto d2
dM:
	iu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iu {
		goto bp
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iv
	if iv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bp:
	iw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(iw)+56))
	if ec == 0 {
		goto bk
	}
	nz = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	if nz == 0 {
		goto bk
	}
	nA = m.G5
	by = m.Env.PySlice_New(m, Q, aA, nA)
	a = m.M
	if by == 0 {
		goto aa
	}
	nB = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	u = m.T0[nB].(func(*base.Module, int32, int32) int32)(m, k, by)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ix {
		goto bq
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iy
	if iy != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bq:
	if u == 0 {
		goto aa
	}
	iz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iz {
		goto br
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iA
	if iA != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
br:
	iB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iB {
		goto bs
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iC
	if iC != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bs:
	nC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nD = m.G31
	if nC != nD {
		goto d7
	}
	iD = *(*int32)(unsafe.Add(a, uint32(u)))
	if iD <= 1073741823 {
		goto d8
	}
	V = u
ab:
	ee = 245
	W = m.Env.PyNumber_Add(m, q, V)
	a = m.M
	if W != 0 {
		goto dR
	}
	iH = ee
	iI = V
	goto bo
bt:
	if 1073741823 < ed {
		V = cs
		goto ab
	}
	iG = ed + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iG
	if iG != 0 {
		V = cs
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	V = cs
	goto ab
d7:
	iF = m.Env.PySequence_Tuple(m, u)
	a = m.M
	if iF != 0 {
		goto d9
	}
	aG = q
	aH = 245
	aI = 0
	aJ = u
	goto b
d8:
	iE = iD + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = iE
	ed = iE
	cs = u
	goto bt
d9:
	nE = *(*int32)(unsafe.Add(a, uint32(u)))
	ed = nE
	cs = iF
	goto bt
bn:
	iQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iQ {
		goto bu
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iR
	if iR != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bu:
	iS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iS {
		goto bv
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iT
	if iT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bv:
	iU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if iU <= ct {
		goto bw
	}
	if ct <= iU>>1 {
		goto bw
	}
	iV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iV {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = iV + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ct + 1
	nM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(nM+ct<<2))) = R
	goto bh
dS:
	eg = 0
	iP = m.Env.PyObject_Call(m, r, W, eg)
	a = m.M
	if iP == eg {
		ej = eg
		goto S
	}
	R = iP
	goto bn
bw:
	nN = m.Env.PyList_Append(m, h, R)
	a = m.M
	if nN != -1 {
		goto bh
	}
	i7 = 245
	i8 = R
	i9 = 0
	goto bg
i:
	if aC != 0 {
		Z = aC
		goto bj
	}
	i5 = 250
	i6 = 0
	goto dQ
eb:
	i2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if i0 != 0 {
		goto ec
	}
	i3 = i2
ed:
	n3 = m.Env.PyLong_FromLong(m, i3+1)
	a = m.M
	aC = n3
	goto i
dO:
	n0 = m.G33
	if iY != n0 {
		goto ee
	}
	ob = *(*float64)(unsafe.Add(a, uint32(n)+8))
	n1 = m.Env.PyFloat_FromDouble(m, base.F64_add(ob, float64(1)))
	a = m.M
	aC = n1
	goto i
dP:
	i0 = eh & 2
	i1 = int32(uint32(eh) >> 3)
	if i1 == 1 {
		goto eb
	}
	if i1 != 2 {
		goto ef
	}
	kL = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	kM = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	eP = kL<<30 | kM
	if i0 != 0 {
		goto eg
	}
	eQ = eP
eh:
	nV = m.Env.PyLong_FromLongLong(m, eQ+1)
	a = m.M
	aC = nV
	goto i
ef:
	nW = m.G34
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+48))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.T0[nY].(func(*base.Module, int32, int32) int32)(m, aB, n)
	a = m.M
	aC = nZ
	goto i
eg:
	eQ = 0 - eP
	goto eh
ee:
	n2 = m.Env.PyNumber_Add(m, aB, n)
	a = m.M
	aC = n2
	goto i
ec:
	i3 = 0 - i2
	goto ed
cy:
	jq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jq {
		goto bx
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jr
	if jr != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bx:
	js = m.Env.PyNumber_Remainder(m, i, cz)
	a = m.M
	if js != 0 {
		b1 = js
		b2 = aD
		S = b
		b3 = aa
		b4 = c
		dj = cz
		b5 = g
		b6 = aE
		b7 = i
		b8 = aF
		goto bP
	}
	y = aD
	z = b
	A = aa
	B = c
	C = cz
	D = g
	E = aE
	F = 253
	G = i
	H = aF
	goto a
}
