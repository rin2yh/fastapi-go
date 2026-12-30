//go:build !arm64 && !amd64

package p24

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p23"
	"unsafe"
)

func Fn683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var rp, b, ha, rq, hb, rr, hc, rs, rt, w, ru, rv, rw, rx, hd, he int32
	var hf, hg, hh, hi, hj, ry, rz, z, hk, hl, rA, rB, rC, rD, hm, hn int32
	var ho, hp, rE, rF, c, hq, hr, hs, b9, rG, rH, e, ht, hu, rI, rJ int32
	var rK, rL, hv, hw, hx, rM, hy, rN, hz, rO, rP, dk, t, hA, hB, rQ int32
	var hC, rR, hD, rS, hE, rT, rU, F, G, hF, hG, hH, hI, rV, rW, rX int32
	var rY, h, R, hJ, hK, hL, hM, hN, hO, rZ, hP, r0, hQ, r1, r2, x int32
	var eq, hR, ca, hS, cb, hT, r3, hU, hV, dl, er, hW, l, hX, hY, cc int32
	var hZ, h0, cd, h1, r4, h2, h3, es, dm, h4, k, h5, h6, ce, r5, h7 int32
	var r6, h8, r7, r8, az, h9, ia, H, ib, ic, id, ie, r9, et, sa, cf int32
	var ig, ih, sb, sc, sd, ii, bw, se, sf, dn, ij, ik, il, im, eu, in int32
	var io, ip, sg, ev, sh, cg, iq, ir, si, sj, sk, is, A, sl, it, sm int32
	var iu, sn, so, bx, sp, sq, ew, ex, iv, iw, ix, iy, ch, iz, by, iA int32
	var sr, ss, iB, iC, iD, iE, iF, iG, iH, ey, iI, st, ez, su, ci, iJ int32
	var iK, sv, sw, sx, iL, I, sy, sz, eA, eB, iM, iN, iO, iP, cj, iQ int32
	var bz, iR, iS, iT, iU, iV, iW, iX, sA, iY, sB, iZ, sC, sD, aA, i0 int32
	var i1, i2, aB, sE, i3, sF, i4, sG, sH, aC, i5, i6, i7, i8, i9, ja int32
	var aD, jb, jc, jd, je, jf, aE, jg, jh, ji, jj, sI, jk, sJ, jl, sK int32
	var sL, aF, J, jm, p, S, jn, jo, jp, jq, do, jr, js, jt, sM, eC int32
	var sN, ck, ju, jv, sO, sP, sQ, jw, aG, sR, jx, sS, jy, sT, sU, bA int32
	var T, jz, sV, sW, U, jA, jB, jC, jD, jE, jF, jG, jH, sX, eD, sY int32
	var cl, jI, jJ, sZ, s0, s1, jK, bB, s2, s3, dp, jL, jM, jN, jO, jP int32
	var jQ, jR, jS, s4, eE, s5, cm, jT, jU, s6, s7, s8, jV, bC, s9, ta int32
	var dq, jW, jX, jY, jZ, j0, j1, j2, d, tb, tc, td, dr, te, j3, j4 int32
	var j5, j6, j7, j8, j9, f, tf, ka, tg, kb, th, ti, aH, kc, kd, ke int32
	var kf, kg, tj, kh, tk, ki, tl, tm, aI, kj, kk, kl, aJ, tn, km, to int32
	var kn, tp, tq, aK, bD, ko, kp, kq, kr, ks, kt, B, bE, ku, kv, ds int32
	var tr, ts, kw, tt, tu, C, tv, kx, tw, ky, tx, ty, aL, kz, kA, eF int32
	var tz, tA, cn, tB, tC, eG, eH, kB, kC, kD, kE, co, eI, kF, kG, tD int32
	var tE, dt, kH, kI, kJ, kK, kL, kM, kN, kO, tF, eJ, kP, tG, tH, cp int32
	var kQ, kR, n, g, tI, kS, tJ, kT, tK, tL, V, eK, tM, kU, tN, kV int32
	var tO, tP, aM, kW, kX, eL, i, du, kY, kZ, k0, k1, k2, tQ, tR, cq int32
	var cr, k3, k4, eM, k5, k6, aN, cs, dv, dw, j, k7, k8, k9, la, lb int32
	var lc, ld, le, lf, tS, lg, tT, lh, tU, tV, aO, li, aP, q, lj, lk int32
	var ll, lm, ln, lo, lp, lq, tW, tX, tY, tZ, lr, ls, dx, t0, lt, lu int32
	var lv, lw, t1, t2, ct, W, t3, t4, lx, dy, ly, lz, lA, lB, t5, lC int32
	var t6, lD, t7, t8, aQ, lE, t9, ua, lF, lG, lH, ub, lI, uc, lJ, ud int32
	var ue, aR, lK, lL, lM, lN, lO, uf, ug, cu, lP, uh, ui, eN, dz, lQ int32
	var lR, lS, lT, uj, lU, uk, lV, ul, um, D, un, lW, uo, lX, up, uq int32
	var aS, lY, lZ, bF, l2, l3, ur, us, bG, l4, l5, l6, l7, cv, l8, l9 int32
	var ma, mb, ut, uu, K, uv, mc, uw, md, ux, uy, bH, eO, uz, uA, eP int32
	var eQ, me, mf, mg, mh, mi, cw, mj, eR, mk, ml, mm, mn, mo, eS, bI int32
	var mp, mq, bJ, mr, uB, uC, X, uD, uE, eT, eU, ms, mt, mu, mv, cx int32
	var mw, mx, eV, my, mz, mA, E, mB, mC, mD, mE, bK, bL, mF, mG, aT int32
	var mH, uF, eW, mI, uG, uH, o, eX, uI, uJ, mJ, uK, uL, mK, mL, aU int32
	var mM, uM, uN, y, eY, mN, mO, uO, uP, mP, mQ, mR, eZ, uQ, e0, dA int32
	var mS, u, mT, mU, mV, aV, uR, mW, uS, mX, uT, uU, aW, dB, mY, mZ int32
	var m0, m1, m2, m3, m4, m5, e1, m6, m7, m8, m9, e2, cy, na, nb, uV int32
	var uW, nc, dC, nd, ne, v, r, e3, nf, ng, uX, uY, bM, e4, uZ, nh int32
	var u0, ni, u1, u2, bN, dD, nj, u3, u4, nk, nl, nm, nn, no, u5, u6 int32
	var L, u7, np, u8, nq, u9, va, bO, nr, vb, vc, e5, e6, ns, nt, nu int32
	var nv, cz, e7, nw, nx, ny, nz, nA, nB, nC, nD, s, vd, ve, vf, nE int32
	var vg, nF, nG, nH, vh, nI, nJ, nK, nL, vi, vj, cA, vk, vl, nM, dE int32
	var nN, nO, nP, nQ, vm, nR, nS, nT, nU, vn, vo, cB, vp, vq, nV, dF int32
	var nW, nX, nY, nZ, vr, n0, n1, n2, n3, vs, vt, cC, vu, vv, n4, dG int32
	var n5, n6, n7, n8, n9, vw, vx, cD, vy, vz, oa, dH, ob, oc, od, oe int32
	var vA, vB, vC, vD, of, og, oh, oi, vE, vF, cE, vG, vH, oj, dI, ok int32
	var ol, om, on, oo, op, oq, or, os, ot, ou, ov, e8, ow, ox, N, O int32
	var oy, e9, fa, oz, oA, oB, oC, oD, oE, oF, fb, fc, fd, oG, oH, oI int32
	var oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, oU, oV, oW, oX, oY, oZ, o0, o1, fn, fo, bP, o2 int32
	var o3, o4, o5, o6, fp, o7, o8, o9, fq, aX, aY, aZ, a0, a1, pa, pb int32
	var pc, pd, pe, pf, dJ, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq int32
	var pr, ps, pt, pu, pv, a2, a3, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, pw, px, py, pz, pA, pB, pC, pD, pE, fC, Y, fD, fE, pF int32
	var pG, pH, pI, pJ, pK, pL, pM, pN, cF, fF, pO, pP, P, pQ, pR, pS int32
	var pT, pU, pV, pW, pX, pY, pZ, p0, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, fQ, fR, p1, dK, dL, dM, dN, dO, cG, cH, cI, cJ, p2, p3 int32
	var p4, p5, p6, dP, dQ, dR, dS, dT, dU, cK, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, p7, p8, p9, qa, qb, vI, vJ, qc, qd, qe int32
	var qf, vK, fS, vL, cL, qg, qh, vM, vN, vO, qi, Q, vP, vQ, fT, fU int32
	var qj, qk, ql, qm, cM, qn, bQ, qo, qp, qq, qr, qs, qt, qu, qv, qw int32
	var qx, qy, qz, qA, a4, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, qM, f8, f9, cN, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, qN, qO, gn, gp, gq, gr int32
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, cO, d7, d8, bR, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, qP, qQ, gD int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, en, g0, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var qR, qS, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, qT, qU, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, qV, qW, c5, c6, eo, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, qX, g9, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, qY, qZ, di, dj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, re int32
	var rf, rg, rh, ri, rj, rk, rl, bv, rm, b7, b8, rn, ro, ep int32
	rp = m.G0
	b = rp - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ha = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ha {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ha + 1
ct:
	rq = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[0])))
	rr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(rr)+72))
	if hc == 0 {
		goto cu
	}
	rs = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, l0, hb)
	a = m.M
	w = rs
cv:
	if w != 0 {
		goto cw
	}
	bv = 1723
c:
	rm = m.G1
	Fn393(m, rm+3601, bv, rm+1936)
	a = m.M
	b7 = l0
	b8 = 0
t:
	rn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < rn {
		ep = b8
		goto u
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ro
	if ro != 0 {
		ep = b8
		goto u
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	ep = b8
u:
	m.G0 = b + 32
	return ep
cu:
	rt = m.Env.PyObject_GetAttr(m, l0, hb)
	a = m.M
	w = rt
	goto cv
cw:
	ru = m.G31
	if w == ru {
		goto af
	}
	rv = m.G30
	if w == rv {
		goto af
	}
	rw = m.G5
	if w != rw {
		goto cx
	}
af:
	rx = m.G31
	hf = base.B2i32(w == rx)
cy:
	hg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hg {
		goto ag
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hh
	if hh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	if hf == 0 {
		goto cz
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hi {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hi + 1
cA:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hj
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	z = m.Env.PyObject_VectorcallMethod(m, rz, b, int32(-2147483647), hj)
	a = m.M
	hk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hk {
		goto ah
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hl
	if hl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ah:
	if z != 0 {
		goto cB
	}
	bv = 1724
	goto c
j:
	if bl == 0 {
		goto v
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < q0 {
		goto v
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = q1
	if q1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
v:
	if bk == 0 {
		goto w
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < q2 {
		goto w
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = q3
	if q3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
w:
	if bm == 0 {
		goto x
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < q4 {
		goto x
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = q5
	if q5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
x:
	if bn == 0 {
		goto y
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < q6 {
		goto y
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = q7
	if q7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
y:
	if bo == 0 {
		goto z
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < q8 {
		goto z
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = q9
	if q9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
z:
	if bp == 0 {
		goto A
	}
	ra = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ra {
		goto A
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = rb
	if rb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
A:
	if bu == 0 {
		goto B
	}
	rc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < rc {
		goto B
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = rd
	if rd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
B:
	if bq == 0 {
		goto C
	}
	re = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < re {
		goto C
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = rf
	if rf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
C:
	if br == 0 {
		goto D
	}
	rg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < rg {
		goto D
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = rh
	if rh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
D:
	if bs == 0 {
		goto E
	}
	ri = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ri {
		goto E
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = rj
	if rj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
E:
	if bt == 0 {
		goto F
	}
	rk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < rk {
		goto F
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = rl
	if rl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
F:
	if di == 0 {
		ep = dj
		goto u
	}
	b7 = di
	b8 = dj
	goto t
d:
	qY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qY {
		di = al
		dj = am
		bk = ao
		bl = ap
		bm = aq
		bn = ar
		bo = as
		bp = at
		bq = au
		br = av
		bs = aw
		bt = ax
		bu = ay
		goto j
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qZ
	if qZ != 0 {
		di = al
		dj = am
		bk = ao
		bl = ap
		bm = aq
		bn = ar
		bo = as
		bp = at
		bq = au
		br = av
		bs = aw
		bt = ax
		bu = ay
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	di = al
	dj = am
	bk = ao
	bl = ap
	bm = aq
	bn = ar
	bo = as
	bp = at
	bq = au
	br = av
	bs = aw
	bt = ax
	bu = ay
	goto j
k:
	qX = m.G1
	Fn393(m, qX+3601, eo, qX+1936)
	a = m.M
	g9 = 0
	if c6 == g9 {
		di = c5
		dj = g9
		bk = c7
		bl = c8
		bm = c9
		bn = da
		bo = db
		bp = dc
		bq = dd
		br = de
		bs = df
		bt = dg
		bu = dh
		goto j
	}
	al = c5
	am = g9
	an = c6
	ao = c7
	ap = c8
	aq = c9
	ar = da
	as = db
	at = dc
	au = dd
	av = de
	aw = df
	ax = dg
	ay = dh
	goto d
g:
	qV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qV {
		c5 = a5
		c6 = a6
		eo = a7
		c7 = a8
		c8 = a9
		c9 = ba
		da = bb
		db = bc
		dc = bd
		dd = be
		de = bf
		df = bg
		dg = bh
		dh = bj
		goto k
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = qW
	if qW != 0 {
		c5 = a5
		c6 = a6
		eo = a7
		c7 = a8
		c8 = a9
		c9 = ba
		da = bb
		db = bc
		dc = bd
		dd = be
		de = bf
		df = bg
		dg = bh
		dh = bj
		goto k
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	c5 = a5
	c6 = a6
	eo = a7
	c7 = a8
	c8 = a9
	c9 = ba
	da = bb
	db = bc
	dc = bd
	dd = be
	de = bf
	df = bg
	dg = bh
	dh = bj
	goto k
h:
	if b5 == 0 {
		c5 = bS
		c6 = bT
		eo = bU
		c7 = bV
		c8 = bW
		c9 = bX
		da = bY
		db = bZ
		dc = b0
		dd = b1
		de = b2
		df = b3
		dg = b4
		dh = b6
		goto k
	}
	a5 = bS
	a6 = bT
	a7 = bU
	a8 = bV
	a9 = bW
	ba = bX
	bb = bY
	bc = bZ
	bd = b0
	be = b1
	bf = b2
	bg = b3
	bh = b4
	bi = b5
	bj = b6
	goto g
G:
	qT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < qT {
		bS = cP
		bT = cR
		bU = cS
		bV = cT
		bW = cU
		bX = cV
		bY = cW
		bZ = cX
		b0 = cY
		b1 = cZ
		b2 = c0
		b3 = c1
		b4 = c2
		b5 = c3
		b6 = c4
		goto h
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = qU
	if qU != 0 {
		bS = cP
		bT = cR
		bU = cS
		bV = cT
		bW = cU
		bX = cV
		bY = cW
		bZ = cX
		b0 = cY
		b1 = cZ
		b2 = c0
		b3 = c1
		b4 = c2
		b5 = c3
		b6 = c4
		goto h
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	bS = cP
	bT = cR
	bU = cS
	bV = cT
	bW = cU
	bX = cV
	bY = cW
	bZ = cX
	b0 = cY
	b1 = cZ
	b2 = c0
	b3 = c1
	b4 = c2
	b5 = c3
	b6 = c4
	goto h
ai:
	qR = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < qR {
		goto aj
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = qS
	if qS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aj:
	if gU == 0 {
		bS = gT
		bT = gV
		bU = gW
		bV = gX
		bW = gY
		bX = gZ
		bY = g0
		bZ = g1
		b0 = g2
		b1 = g3
		b2 = g4
		b3 = g5
		b4 = g6
		b5 = g7
		b6 = g8
		goto h
	}
	cP = gT
	cQ = gU
	cR = gV
	cS = gW
	cT = gX
	cU = gY
	cV = gZ
	cW = g0
	cX = g1
	cY = g2
	cZ = g3
	c0 = g4
	c1 = g5
	c2 = g6
	c3 = g7
	c4 = g8
	goto G
ak:
	if gJ != 0 {
		goto cC
	}
	bS = gD
	bT = gF
	bU = gG
	bV = gH
	bW = gI
	bX = gE
	bY = gK
	bZ = gL
	b0 = gM
	b1 = gN
	b2 = gO
	b3 = gP
	b4 = gQ
	b5 = gS
	b6 = gR
	goto h
l:
	qP = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qP {
		goto al
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qQ
	if qQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
al:
	gD = d7
	gE = ec
	gF = d8
	gG = d9
	gH = ea
	gI = eb
	gJ = ed
	gK = ee
	gL = ef
	gM = eg
	gN = eh
	gO = ei
	gP = ej
	gQ = ek
	gR = el
	gS = em
	goto ak
am:
	cO = 0
	if gq == cO {
		gD = gn
		gE = cO
		gF = gp
		gG = gr
		gH = gs
		gI = gt
		gJ = gu
		gK = gv
		gL = gw
		gM = gx
		gN = gy
		gO = gz
		gP = gA
		gQ = cO
		gR = gC
		gS = gB
		goto ak
	}
	d7 = gn
	d8 = gp
	bR = gq
	d9 = gr
	ea = gs
	eb = gt
	ec = cO
	ed = gu
	ee = gv
	ef = gw
	eg = gx
	eh = gy
	ei = gz
	ej = gA
	ek = cO
	el = gC
	em = gB
	goto l
H:
	qN = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < qN {
		goto an
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = qO
	if qO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
an:
	gn = f8
	gp = ga
	gq = gb
	gr = gc
	gs = gd
	gt = ge
	gu = gf
	gv = gl
	gw = gg
	gx = gh
	gy = gi
	gz = gj
	gA = gk
	gB = f9
	gC = gm
	goto am
I:
	qM = 0
	f8 = l0
	f9 = qM
	cN = fV
	ga = fW
	gb = fX
	gc = fY
	gd = fZ
	ge = f0
	gf = f1
	gg = f2
	gh = f3
	gi = f4
	gj = f5
	gk = f6
	gl = f7
	gm = qM
	goto H
m:
	fV = dV
	fW = dW
	fX = dX
	fY = dY
	fZ = dZ
	f0 = d0
	f1 = 0
	f2 = d1
	f3 = d2
	f4 = d3
	f5 = d4
	f6 = d5
	f7 = d6
	goto I
ao:
	dV = qB
	dW = qC
	dX = 0
	dY = qD
	dZ = qE
	d0 = qF
	d1 = qG
	d2 = qH
	d3 = qI
	d4 = qJ
	d5 = qK
	d6 = qL
	goto m
ap:
	a4 = 0
	qB = qx
	qC = qy
	qD = qz
	qE = a4
	qF = qA
	qG = a4
	qH = a4
	qI = a4
	qJ = a4
	qK = a4
	qL = a4
	goto ao
aq:
	qx = qu
	qy = qv
	qz = qw
	qA = 0
	goto ap
cx:
	hd = 0
	he = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if hd <= he {
		hf = he
		goto cy
	}
	qu = w
	qv = hd
	qw = 1723
	goto aq
ar:
	p9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < p9 {
		goto as
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qa
	if qa != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
as:
	if p8 == 0 {
		goto cD
	}
	qb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qb {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qb + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	vI = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	qc = m.Env.PyObject_VectorcallMethod(m, vJ, b, int32(-2147483646), int32(0))
	a = m.M
	qd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qd {
		goto at
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = qe
	if qe != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
at:
	if qc != 0 {
		b7 = l0
		b8 = qc
		goto t
	}
	bv = 1726
	goto c
cz:
	ho = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ho {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ho + 1
cF:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hp
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	c = m.Env.PyObject_VectorcallMethod(m, rF, b, int32(-2147483647), hp)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hq {
		goto au
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hr
	if hr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
au:
	if c != 0 {
		goto cG
	}
	bv = 1733
	goto c
cB:
	rA = m.G31
	if z == rA {
		goto av
	}
	rB = m.G30
	if z == rB {
		goto av
	}
	rC = m.G5
	if z != rC {
		goto cH
	}
av:
	rD = m.G31
	p8 = base.B2i32(z == rD)
	goto ar
cH:
	hm = 0
	hn = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if hm <= hn {
		p8 = hn
		goto ar
	}
	qu = z
	qv = hm
	qw = 1724
	goto aq
cG:
	hs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hs {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hs + 1
cI:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	e = m.Env.PyObject_VectorcallMethod(m, rH, b, int32(-2147483647), b9)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ht {
		goto aw
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hu
	if hu != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aw:
	if e != 0 {
		goto cJ
	}
	dK = 1734
	dL = b9
J:
	dM = dK
	dN = dL
	dO = 0
K:
	cG = dM
	cH = dN
	cI = dO
	cJ = 0
n:
	p2 = cG
	p3 = cH
	p4 = cI
	p5 = cJ
	p6 = 0
cK:
	dP = p2
	dQ = p3
	dR = p4
	dS = p5
	dT = p6
	dU = 0
L:
	cK = 0
	Z = l0
	aa = dP
	ab = dQ
	ac = dR
	ad = dS
	ae = dT
	af = dU
	ag = cK
	ah = cK
	ai = cK
	aj = cK
	ak = cK
b:
	p7 = m.G1
	Fn393(m, p7+3601, aa, p7+1936)
	a = m.M
	al = Z
	am = 0
	an = c
	ao = ab
	ap = e
	aq = ac
	ar = ad
	as = ae
	at = af
	au = ag
	av = ah
	aw = ai
	ax = aj
	ay = ak
	goto d
cJ:
	rI = m.G31
	if l0 == rI {
		goto ax
	}
	rJ = m.G30
	if l0 == rJ {
		goto ax
	}
	rK = m.G5
	if l0 != rK {
		goto cL
	}
ax:
	rL = m.G31
	hx = base.B2i32(l0 == rL)
cM:
	if hx != 0 {
		goto cN
	}
	rM = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[10])))
	rN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(rN)+72))
	if hz == 0 {
		goto cO
	}
	rO = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, l1, hy)
	a = m.M
	dk = rO
cP:
	if dk != 0 {
		goto cQ
	}
	dK = 1736
	dL = b9
	goto J
cL:
	hv = 0
	hw = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if hv <= hw {
		hx = hw
		goto cM
	}
	dM = 1735
	dN = 0
	dO = hv
	goto K
M:
	p1 = 0
	gT = l0
	gU = fG
	gV = c
	gW = fH
	gX = fI
	gY = e
	gZ = fJ
	en = fK
	g0 = fL
	g1 = fM
	g2 = fN
	g3 = fO
	g4 = fP
	g5 = fQ
	g6 = fR
	g7 = p1
	g8 = p1
	goto ai
ay:
	fG = 0
	fH = pQ
	fI = pR
	fJ = pS
	fK = pT
	fL = pU
	fM = pV
	fN = pW
	fO = pX
	fP = pY
	fQ = pZ
	fR = p0
	goto M
az:
	P = 0
	cP = l0
	cQ = pO
	cR = c
	cS = pP
	cT = h
	cU = e
	cV = k
	cW = P
	cX = P
	cY = P
	cZ = P
	c0 = P
	c1 = P
	c2 = P
	c3 = P
	c4 = P
	goto G
aA:
	pO = l1
	pP = 1739
	goto az
N:
	cG = 1740
	cH = h
	cI = k
	cJ = fF
	goto n
aB:
	cF = 0
	al = l0
	am = pI
	an = c
	ao = pJ
	ap = e
	aq = pK
	ar = pL
	as = pM
	at = pN
	au = cF
	av = cF
	aw = cF
	ax = cF
	ay = cF
	goto d
aC:
	pH = 0
	pI = pF
	pJ = h
	pK = k
	pL = pG
	pM = pH
	pN = pH
	goto aB
aD:
	dM = 1742
	dN = h
	dO = k
	goto K
cN:
	sA = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[3])))
	sB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(sB)+72))
	if iZ == 0 {
		goto cR
	}
	sC = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, l0, iY)
	a = m.M
	aA = sC
cS:
	if aA != 0 {
		goto cT
	}
	dK = 1746
	dL = b9
	goto J
cO:
	rP = m.Env.PyObject_GetAttr(m, l1, hy)
	a = m.M
	dk = rP
	goto cP
cQ:
	t = m.Env.PyList_New(m, int32(2))
	a = m.M
	if t == 0 {
		qx = dk
		qy = c
		qz = 1736
		qA = e
		goto ap
	}
	hA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(hA))) = dk
	hB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hB {
		hC = hA
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hB + 1
	rQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	hC = rQ
cU:
	*(*int32)(unsafe.Add(a, uint32(hC)+4)) = e
	rR = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[6])))
	rS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(rS)+72))
	if hE == 0 {
		goto cV
	}
	rT = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, l1, hD)
	a = m.M
	F = rT
cW:
	if F != 0 {
		goto cX
	}
	G = 0
	pQ = 1736
	pR = G
	pS = G
	pT = t
	pU = G
	pV = G
	pW = G
	pX = G
	pY = G
	pZ = G
	p0 = G
	goto ay
cV:
	rU = m.Env.PyObject_GetAttr(m, l1, hD)
	a = m.M
	F = rU
	goto cW
cX:
	hF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+52))
	hH = *(*int32)(unsafe.Add(a, uint32(hF)+56))
	if hH == 0 {
		goto aE
	}
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	if hI == 0 {
		goto aE
	}
	rV = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, t, F)
	a = m.M
	h = rV
aF:
	if h != 0 {
		goto cY
	}
	R = 0
	fV = F
	fW = c
	fX = R
	fY = 1736
	fZ = R
	f0 = e
	f1 = t
	f2 = R
	f3 = R
	f4 = R
	f5 = R
	f6 = R
	f7 = R
	goto I
aE:
	if hG == 0 {
		goto cZ
	}
	rW = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	if rW != 0 {
		rX = Fn539(m, t, F)
		a = m.M
		h = rX
		goto aF
	}
cZ:
	rY = Fn540(m, t, F)
	a = m.M
	h = rY
	goto aF
cY:
	hJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hJ {
		goto aG
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hK
	if hK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	hL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hL {
		goto aH
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hM
	if hM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	hN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hN {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hN + 1
c0:
	hO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hO {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hO + 1
c1:
	rZ = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[4])))
	r0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(r0)+72))
	if hQ == 0 {
		goto c2
	}
	r1 = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, l0, hP)
	a = m.M
	x = r1
c3:
	eq = 1737
	hR = 0
	if x != 0 {
		goto c4
	}
	ca = 0
	dV = c
	dW = c
	dX = h
	dY = eq
	dZ = h
	d0 = e
	d1 = ca
	d2 = ca
	d3 = ca
	d4 = ca
	d5 = ca
	d6 = hR
	goto m
c2:
	r2 = m.Env.PyObject_GetAttr(m, l0, hP)
	a = m.M
	x = r2
	goto c3
c4:
	hS = Fn564(m, c, x)
	a = m.M
	if !(0 <= hS) {
		cb = 0
		fV = c
		fW = c
		fX = h
		fY = eq
		fZ = h
		f0 = e
		f1 = x
		f2 = cb
		f3 = cb
		f4 = cb
		f5 = cb
		f6 = cb
		f7 = hR
		goto I
	}
	if hS == 0 {
		goto c5
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hT {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hT + 1
c6:
	r3 = *(*int32)(unsafe.Add(a, uint32(x)))
	dl = c
	er = r3
c7:
	if 1073741823 < er {
		l = dl
		goto O
	}
	hW = er + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hW
	if hW != 0 {
		l = dl
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = dl
O:
	hX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hX {
		goto aI
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hY
	if hY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cc + 1
	if cc == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cc
	if cc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	hZ = 0
	h0 = Fn578(m, h, l)
	a = m.M
	if hZ <= h0 {
		goto c8
	}
	cd = 0
	dV = l
	dW = c
	dX = h
	dY = eq
	dZ = h
	d0 = e
	d1 = cd
	d2 = cd
	d3 = cd
	d4 = cd
	d5 = cd
	d6 = hZ
	goto m
c5:
	hU = *(*int32)(unsafe.Add(a, uint32(x)))
	if !(hU <= 1073741823) {
		l = x
		goto O
	}
	hV = hU + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = hV
	dl = x
	er = hV
	goto c7
c8:
	if h0 == 0 {
		goto c9
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h1 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = h1 + 1
da:
	r4 = *(*int32)(unsafe.Add(a, uint32(l)))
	es = r4
	dm = h
db:
	if 1073741823 < es {
		k = dm
		goto Q
	}
	h4 = es + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h4
	if h4 != 0 {
		k = dm
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	k = dm
Q:
	h5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h5 {
		goto aJ
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = h6
	if h6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ce {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ce + 1
	if ce == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	r5 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[4])))
	r6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(r6)+72))
	if h8 == 0 {
		goto dc
	}
	r7 = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, l0, h7)
	a = m.M
	az = r7
dd:
	if az != 0 {
		goto de
	}
	dM = 1738
	dN = h
	dO = k
	goto K
c9:
	h2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(h2 <= 1073741823) {
		k = l
		goto Q
	}
	h3 = h2 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = h3
	es = h3
	dm = l
	goto db
dc:
	r8 = m.Env.PyObject_GetAttr(m, l0, h7)
	a = m.M
	az = r8
	goto dd
de:
	h9 = 0
	ia = Fn635(m, k, az)
	a = m.M
	if !(h9 <= ia) {
		H = 0
		d7 = l0
		d8 = c
		bR = az
		d9 = 1738
		ea = h
		eb = e
		ec = k
		ed = H
		ee = H
		ef = H
		eg = H
		eh = H
		ei = H
		ej = H
		ek = H
		el = h9
		em = H
		goto l
	}
	ib = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ib {
		goto aK
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ic
	if ic != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	if ia == 0 {
		goto df
	}
	id = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < id {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = id + 1
dg:
	ie = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[11])))
	et = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[12])))
	sa = *(*int32)(unsafe.Add(a, uint32(et)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, r9, et, sa)
	a = m.M
	if cf == 0 {
		goto dh
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ig {
		bw = cf
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ig + 1
	bw = cf
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	dn = m.Env.PyObject_VectorcallMethod(m, sf, b, int32(-2147483646), int32(0))
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ij {
		goto aM
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ik
	if ik != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aM:
	il = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < il {
		goto aN
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = im
	if im != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aN:
	eu = 0
	if dn != 0 {
		goto di
	}
	cG = 1739
	cH = h
	cI = k
	cJ = eu
	goto n
df:
	iI = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[11])))
	ez = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[14])))
	su = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, st, ez, su)
	a = m.M
	if ci == 0 {
		goto dj
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iJ {
		I = ci
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = iJ + 1
	I = ci
aO:
	sy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	sz = m.G43
	if sy == sz {
		goto dk
	}
	cj = I
	iQ = b + 4
	bz = 0
	iR = -2147483647
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	iS = Fn404(m, cj, iQ, iR)
	a = m.M
	if bz == 0 {
		goto S
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iT {
		goto S
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iU
	if iU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
S:
	iV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iV {
		goto aP
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iW
	if iW != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aP:
	iX = 0
	if iS != 0 {
		pF = iS
		pG = iX
		goto aC
	}
	cG = 1742
	cH = h
	cI = k
	cJ = iX
	goto n
dh:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto dm
	}
	sb = m.G11
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = m.Env.PyErr_GivenExceptionMatches(m, ih, sc)
	a = m.M
	if sd == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	ii = Fn415(m, et)
	a = m.M
	if ii == 0 {
		goto aA
	}
	bw = ii
	goto aL
di:
	in = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < in {
		goto aQ
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = io
	if io != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aQ:
	ip = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[11])))
	ev = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[15])))
	sh = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, sg, ev, sh)
	a = m.M
	if cg == 0 {
		goto dn
	}
	iq = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iq {
		A = cg
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = iq + 1
	A = cg
aR:
	sl = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[16])))
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(sm)+72))
	if iu == 0 {
		goto do
	}
	sn = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, l0, it)
	a = m.M
	bx = sn
dp:
	if bx != 0 {
		goto dq
	}
	pO = A
	pP = 1740
	goto az
dn:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto dr
	}
	si = m.G11
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	sk = m.Env.PyErr_GivenExceptionMatches(m, ir, sj)
	a = m.M
	if sk == 0 {
		fF = eu
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	is = Fn415(m, ev)
	a = m.M
	if is == 0 {
		fF = eu
		goto N
	}
	A = is
	goto aR
do:
	so = m.Env.PyObject_GetAttr(m, l0, it)
	a = m.M
	bx = so
	goto dp
dq:
	sp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	sq = m.G43
	if sp == sq {
		goto ds
	}
	ch = A
	iz = b | 4
	by = 0
	iA = -2147483645
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ss
	iB = Fn404(m, ch, iz, iA)
	a = m.M
	if by == 0 {
		goto T
	}
	iC = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iC {
		goto T
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iD
	if iD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
T:
	iE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iE {
		goto aS
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iF
	if iF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aS:
	iG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iG {
		goto aT
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iH
	if iH != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aT:
	ey = 0
	if iB == ey {
		fF = ey
		goto N
	}
	pF = iB
	pG = ey
	goto aC
ds:
	ew = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(A)+12))
	iv = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < iv {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = iv + 1
du:
	iw = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < iw {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = iw + 1
dv:
	ix = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ix {
		goto aU
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iy
	if iy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aU:
	ch = ew
	iz = b
	by = ex
	iA = 4
	goto dt
dj:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto dw
	}
	sv = m.G11
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = m.Env.PyErr_GivenExceptionMatches(m, iK, sw)
	a = m.M
	if sx == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	iL = Fn415(m, ez)
	a = m.M
	if iL == 0 {
		goto aD
	}
	I = iL
	goto aO
dk:
	eA = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < iM {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = iM + 1
dx:
	iN = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < iN {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = iN + 1
dy:
	iO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iO {
		goto aV
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iP
	if iP != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aV:
	cj = eA
	iQ = b
	bz = eB
	iR = 2
	goto dl
cR:
	sD = m.Env.PyObject_GetAttr(m, l0, iY)
	a = m.M
	aA = sD
	goto cS
cT:
	i0 = m.Env.PyObject_Size(m, aA)
	a = m.M
	if i0 != -1 {
		goto dz
	}
	i7 = aA
	i8 = 1746
	i9 = 0
dA:
	ja = 0
	jb = i7
	jc = i8
	jd = ja
	je = i9
	jf = ja
dB:
	aE = 0
	pg = jb
	ph = jc
	pi = jd
	pj = aE
	pk = aE
	pl = aE
	pm = aE
	pn = aE
	po = aE
	pp = aE
	pq = je
	pr = jf
dC:
	ps = 0
	d7 = l0
	d8 = c
	bR = pg
	d9 = ph
	ea = ps
	eb = e
	ec = ps
	ed = pi
	ee = pj
	ef = pk
	eg = pl
	eh = pm
	ei = pn
	ej = po
	ek = pp
	el = pq
	em = pr
	goto l
U:
	cG = fD
	cH = fE
	cI = 0
	cJ = p
	goto n
aW:
	Y = 0
	pQ = 1749
	pR = Y
	pS = Y
	pT = l1
	pU = p
	pV = Y
	pW = Y
	pX = Y
	pY = Y
	pZ = Y
	p0 = Y
	goto ay
aX:
	fC = 0
	qB = l1
	qC = c
	qD = pA
	qE = pB
	qF = e
	qG = pC
	qH = pD
	qI = fC
	qJ = fC
	qK = fC
	qL = pE
	goto ao
aY:
	pz = 0
	pA = 1750
	pB = pz
	pC = U
	pD = pz
	pE = p
	goto aX
aZ:
	py = 0
	p2 = px
	p3 = py
	p4 = py
	p5 = p
	p6 = U
	goto cK
V:
	pw = 0
	cP = l0
	cQ = fr
	cR = c
	cS = fs
	cT = pw
	cU = e
	cV = pw
	cW = ft
	cX = fu
	cY = fv
	cZ = fw
	c0 = fx
	c1 = fy
	c2 = fz
	c3 = fA
	c4 = fB
	goto G
a0:
	a3 = 0
	fr = l1
	fs = 1751
	ft = p
	fu = U
	fv = a3
	fw = a3
	fx = a3
	fy = a3
	fz = a3
	fA = a3
	fB = a3
	goto V
a1:
	a2 = 0
	al = l0
	am = U
	an = c
	ao = 0
	ap = e
	aq = a2
	ar = p
	as = U
	at = a2
	au = a2
	av = a2
	aw = a2
	ax = a2
	ay = a2
	goto d
a2:
	pv = 0
	dP = pt
	dQ = pu
	dR = pv
	dS = f
	dT = pv
	dU = d
	goto L
a3:
	pt = 1760
	pu = 0
	goto a2
dD:
	jg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jg {
		goto a4
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jh
	if jh != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a4:
	ji = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ji {
		goto a5
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jj
	if jj != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a5:
	sI = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[5])))
	sJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(sJ)+72))
	if jl == 0 {
		goto dE
	}
	sK = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, l1, jk)
	a = m.M
	aF = sK
dF:
	if aF != 0 {
		goto dG
	}
	J = 0
	fr = aD
	fs = 1746
	ft = J
	fu = J
	fv = J
	fw = J
	fx = J
	fy = J
	fz = J
	fA = J
	fB = J
	goto V
dH:
	aD = Fn649(m, aB, aC)
	a = m.M
	if aD != 0 {
		goto dD
	}
	jb = aB
	jc = i5
	jd = aC
	je = i6
	jf = 0
	goto dB
dz:
	i1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i1 {
		goto a6
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i2
	if i2 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a6:
	aB = m.Env.PyLong_FromSsize_t(m, i0)
	a = m.M
	if aB == 0 {
		dK = 1746
		dL = 0
		goto J
	}
	sE = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[4])))
	sF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(sF)+72))
	if i4 == 0 {
		goto dI
	}
	sG = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, l0, i3)
	a = m.M
	aC = sG
dJ:
	i5 = 1746
	i6 = 0
	if aC != 0 {
		goto dH
	}
	i7 = aB
	i8 = i5
	i9 = i6
	goto dA
dI:
	sH = m.Env.PyObject_GetAttr(m, l0, i3)
	a = m.M
	aC = sH
	goto dJ
dE:
	sL = m.Env.PyObject_GetAttr(m, l1, jk)
	a = m.M
	aF = sL
	goto dF
dG:
	jm = 0
	p = Fn399(m, aD, aF, jm)
	a = m.M
	if p == 0 {
		S = 0
		fG = aD
		fH = 1746
		fI = jm
		fJ = S
		fK = aF
		fL = S
		fM = S
		fN = S
		fO = S
		fP = S
		fQ = S
		fR = S
		goto M
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jn {
		goto a7
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jo
	if jo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a7:
	jp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jp {
		goto a8
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jq
	if jq != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a8:
	do = 0
	jr = Fn564(m, p, e)
	a = m.M
	if !(do <= jr) {
		fD = 1747
		fE = do
		goto U
	}
	if jr == 0 {
		goto dK
	}
	js = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < js {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = js + 1
dL:
	jt = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[11])))
	eC = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[18])))
	sN = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, sM, eC, sN)
	a = m.M
	if ck == 0 {
		goto dM
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ju {
		aG = ck
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ju + 1
	aG = ck
a9:
	sR = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[16])))
	sS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(sS)+72))
	if jy == 0 {
		goto dN
	}
	sT = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, l0, jx)
	a = m.M
	bA = sT
dO:
	if bA != 0 {
		goto dP
	}
	T = 0
	fG = aG
	fH = 1749
	fI = T
	fJ = T
	fK = l1
	fL = p
	fM = T
	fN = T
	fO = T
	fP = T
	fQ = T
	fR = T
	goto M
dK:
	d = Fn684(m, p, c)
	a = m.M
	if d != 0 {
		goto dQ
	}
	fD = 1754
	fE = do
	goto U
dM:
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv == 0 {
		goto dR
	}
	sO = m.G11
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	sQ = m.Env.PyErr_GivenExceptionMatches(m, jv, sP)
	a = m.M
	if sQ == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dR:
	jw = Fn415(m, eC)
	a = m.M
	if jw == 0 {
		goto aW
	}
	aG = jw
	goto a9
dN:
	sU = m.Env.PyObject_GetAttr(m, l0, jx)
	a = m.M
	bA = sU
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	jz = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = sV
	sW = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	U = m.Env.PyObject_VectorcallMethod(m, sW, b, int32(-2147483644), int32(0))
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jA {
		goto ba
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = jB
	if jB != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
ba:
	jC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jC {
		goto bb
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jD
	if jD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bb:
	jE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jE {
		goto bc
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = jF
	if jF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bc:
	if U == 0 {
		fD = 1749
		fE = 0
		goto U
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jG {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jG + 1
dS:
	jH = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[11])))
	eD = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[20])))
	sY = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, sX, eD, sY)
	a = m.M
	if cl == 0 {
		goto dT
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jI {
		bB = cl
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = jI + 1
	bB = cl
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	dp = m.Env.PyObject_VectorcallMethod(m, s3, b, int32(-2147483646), int32(0))
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jL {
		goto be
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = jM
	if jM != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
be:
	jN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jN {
		goto bf
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = jO
	if jO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bf:
	if dp != 0 {
		goto dU
	}
	px = 1750
	goto aZ
dT:
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ == 0 {
		goto dV
	}
	sZ = m.G11
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_GivenExceptionMatches(m, jJ, s0)
	a = m.M
	if s1 == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dV:
	jK = Fn415(m, eD)
	a = m.M
	if jK == 0 {
		goto aY
	}
	bB = jK
	goto bd
dU:
	jP = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < jP {
		goto bg
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = jQ
	if jQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bg:
	jR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jR {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jR + 1
dW:
	jS = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[11])))
	eE = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[21])))
	s5 = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, s4, eE, s5)
	a = m.M
	if cm == 0 {
		goto dX
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jT {
		bC = cm
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = jT + 1
	bC = cm
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	s9 = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	dq = m.Env.PyObject_VectorcallMethod(m, ta, b, int32(-2147483646), int32(0))
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jW {
		goto bi
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = jX
	if jX != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bi:
	jY = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jY {
		goto bj
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jZ
	if jZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bj:
	if dq != 0 {
		goto dY
	}
	px = 1751
	goto aZ
dX:
	jU = m.Env.PyErr_Occurred(m)
	a = m.M
	if jU == 0 {
		goto dZ
	}
	s6 = m.G11
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = m.Env.PyErr_GivenExceptionMatches(m, jU, s7)
	a = m.M
	if s8 == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	jV = Fn415(m, eE)
	a = m.M
	if jV == 0 {
		goto a0
	}
	bC = jV
	goto bh
dY:
	j0 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < j0 {
		goto bk
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = j1
	if j1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bk:
	j2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j2 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = j2 + 1
	goto a1
dQ:
	tb = m.G5
	tc = m.G30
	td = m.G31
	dr = base.B2i32(d == td) | (base.B2i32(d == tc) | base.B2i32(d == tb))
	if dr != 1 {
		goto d0
	}
	te = m.G31
	j6 = base.B2i32(d == te)
d1:
	if j6 != 0 {
		goto d2
	}
	f = p
W:
	tf = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[4])))
	tg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(tg)+72))
	if kb == 0 {
		goto d3
	}
	th = m.T0[kb].(func(*base.Module, int32, int32) int32)(m, l0, ka)
	a = m.M
	aH = th
d4:
	if aH != 0 {
		goto d5
	}
	pt = 1759
	pu = do
	goto a2
d0:
	j3 = 0
	j4 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if j3 <= j4 {
		j6 = j4
		goto d1
	}
	j5 = 0
	dP = 1755
	dQ = j5
	dR = j3
	dS = p
	dT = j5
	dU = d
	goto L
d2:
	j7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j7 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j7 + 1
d6:
	j8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < j8 {
		f = c
		goto W
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = j9
	if j9 != 0 {
		f = c
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = c
	goto W
d3:
	ti = m.Env.PyObject_GetAttr(m, l0, ka)
	a = m.M
	aH = ti
	goto d4
d5:
	kc = 0
	kd = Fn578(m, aH, f)
	a = m.M
	if kc <= kd {
		goto d7
	}
	ke = 0
	aX = aH
	aY = 1759
	aZ = ke
	a0 = kc
	a1 = ke
e:
	pa = aX
	pb = aY
	pc = aZ
	pd = 0
	pe = a0
	pf = a1
d8:
	dJ = 0
	pg = pa
	ph = pb
	pi = pc
	pj = f
	pk = dJ
	pl = d
	pm = dJ
	pn = dJ
	po = dJ
	pp = pd
	pq = pe
	pr = pf
	goto dC
d7:
	kf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kf {
		goto bl
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kg
	if kg != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bl:
	if kd == 0 {
		goto d9
	}
	tj = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[3])))
	tk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(tk)+72))
	if ki == 0 {
		goto ea
	}
	tl = m.T0[ki].(func(*base.Module, int32, int32) int32)(m, l0, kh)
	a = m.M
	aI = tl
eb:
	if aI == 0 {
		goto a3
	}
	kj = m.Env.PyObject_Size(m, aI)
	a = m.M
	if kj == -1 {
		o7 = aI
		goto bm
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kk {
		goto bn
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kl
	if kl != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bn:
	aJ = m.Env.PyLong_FromSsize_t(m, kj)
	a = m.M
	if aJ == 0 {
		goto a3
	}
	tn = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[4])))
	to = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(to)+72))
	if kn == 0 {
		goto ec
	}
	tp = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, l0, km)
	a = m.M
	aK = tp
ed:
	if aK == 0 {
		o7 = aJ
		goto bm
	}
	bD = Fn649(m, aJ, aK)
	a = m.M
	if bD != 0 {
		goto ee
	}
	ko = 0
	o2 = aK
	o3 = aJ
	o4 = 1760
	o5 = ko
	o6 = ko
ef:
	fp = 0
	dV = o2
	dW = c
	dX = o3
	dY = o4
	dZ = o5
	d0 = e
	d1 = o6
	d2 = d
	d3 = fp
	d4 = fp
	d5 = fp
	d6 = f
	goto m
bo:
	fq = 0
	aX = o8
	aY = o9
	aZ = fq
	a0 = fq
	a1 = fq
	goto e
bm:
	o8 = o7
	o9 = 1760
	goto bo
X:
	bP = 0
	Z = l0
	aa = fn
	ab = fo
	ac = bP
	ad = f
	ae = bP
	af = d
	ag = bP
	ah = bP
	ai = bP
	aj = bP
	ak = B
	goto b
bp:
	o1 = 0
	Z = g
	aa = oV
	ab = oW
	ac = oX
	ad = f
	ae = oY
	af = d
	ag = oZ
	ah = o0
	ai = o1
	aj = o1
	ak = n
	goto b
Y:
	oU = 0
	f8 = g
	f9 = oU
	cN = fe
	ga = c
	gb = ff
	gc = fg
	gd = fh
	ge = e
	gf = oU
	gg = fi
	gh = d
	gi = fj
	gj = fk
	gk = fl
	gl = fm
	gm = n
	goto H
bq:
	fe = oM
	ff = 0
	fg = oN
	fh = oO
	fi = oP
	fj = oQ
	fk = oR
	fl = oS
	fm = oT
	goto Y
br:
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if mG != 0 {
		goto eg
	}
	if 1073741823 < aT {
		goto bs
	}
	mH = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mH
	if mH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bs:
	uF = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[17])))
	mI = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < mI {
		o = eW
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = mI + 1
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[17])))
	o = uH
bt:
	eX = 0
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[22])))
	mJ = Fn407(m, j, uJ)
	a = m.M
	if eX <= mJ {
		goto eh
	}
	fb = 1767
	fc = eX
	fd = o
bu:
	oG = fb
	oH = fc
	oI = 0
	oJ = f
	oK = fd
ei:
	oL = 0
	Z = g
	aa = oG
	ab = oH
	ac = oI
	ad = oJ
	ae = oL
	af = d
	ag = i
	ah = j
	ai = oK
	aj = oL
	ak = n
	goto b
d9:
	if dr == 0 {
		goto ej
	}
	t0 = m.G31
	lv = base.B2i32(d == t0)
ek:
	if lv == 0 {
		goto o
	}
	lw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < lw {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = lw + 1
el:
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[23])))
	ct = Fn387(m, t2)
	a = m.M
	if ct != 0 {
		goto em
	}
	W = 0
	a5 = l0
	a6 = c
	a7 = 1794
	a8 = W
	a9 = e
	ba = W
	bb = f
	bc = W
	bd = d
	be = W
	bf = W
	bg = W
	bh = W
	bi = l1
	bj = W
	goto g
ea:
	tm = m.Env.PyObject_GetAttr(m, l0, kh)
	a = m.M
	aI = tm
	goto eb
ec:
	tq = m.Env.PyObject_GetAttr(m, l0, km)
	a = m.M
	aK = tq
	goto ed
ee:
	kp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kp {
		goto bv
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kq
	if kq != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bv:
	kr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kr {
		goto bw
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ks
	if ks != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bw:
	kt = 0
	B = Fn399(m, bD, f, kt)
	a = m.M
	if B == 0 {
		bE = 0
		fr = bD
		fs = 1760
		ft = f
		fu = bE
		fv = d
		fw = bE
		fx = bE
		fy = bE
		fz = bE
		fA = bE
		fB = kt
		goto V
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ku {
		goto bx
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kv
	if kv != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	ds = 0
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[22])))
	kw = Fn405(m, B, ts)
	a = m.M
	if !(ds <= kw) {
		fn = 1761
		fo = ds
		goto X
	}
	if kw != 0 {
		goto en
	}
	n = B
	g = l0
Z:
	tI = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[24])))
	tJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(tJ)+72))
	if kT == 0 {
		goto eo
	}
	tK = m.T0[kT].(func(*base.Module, int32, int32) int32)(m, g, kS)
	a = m.M
	V = tK
ep:
	if V != 0 {
		goto eq
	}
	eK = 0
	lb = 1764
	lc = ds
	ld = eK
	le = eK
	lf = eK
er:
	oV = lb
	oW = lc
	oX = ld
	oY = le
	oZ = lf
	o0 = 0
	goto bp
en:
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[15])))
	C = Fn387(m, tu)
	a = m.M
	if C == 0 {
		fn = 1762
		fo = ds
		goto X
	}
	tv = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[16])))
	tw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(tw)+72))
	if ky == 0 {
		goto es
	}
	tx = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, l0, kx)
	a = m.M
	aL = tx
et:
	kz = 1762
	if aL != 0 {
		goto eu
	}
	kA = 0
	aX = C
	aY = kz
	aZ = kA
	a0 = B
	a1 = kA
	goto e
es:
	ty = m.Env.PyObject_GetAttr(m, l0, kx)
	a = m.M
	aL = ty
	goto et
eu:
	eF = 0
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[7])))
	cn = Fn398(m, f, tA, 1, eF)
	a = m.M
	if cn == eF {
		aX = C
		aY = kz
		aZ = aL
		a0 = B
		a1 = eF
		goto e
	}
	tB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	tC = m.G43
	if tB == tC {
		goto ev
	}
	co = C
	eI = 0
	kF = b | 4
	kG = -2147483645
ew:
	*(*int32)(unsafe.Add(a, uint32(b))) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cn
	tD = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = tE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	dt = Fn404(m, co, kF, kG)
	a = m.M
	Fn373(m, eI)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kH {
		goto by
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kI
	if kI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
by:
	kJ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kJ {
		goto bz
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kK
	if kK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bz:
	kL = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kL {
		goto bA
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kM
	if kM != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bA:
	if dt != 0 {
		goto ex
	}
	fn = 1762
	fo = 0
	goto X
ev:
	eG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kB {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = kB + 1
ey:
	kC = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kC {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = kC + 1
ez:
	kD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kD {
		goto bB
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kE
	if kE != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bB:
	co = eG
	eI = eH
	kF = b
	kG = 4
	goto ew
ex:
	kN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kN {
		goto bC
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kO
	if kO != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bC:
	tF = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[22])))
	kP = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kP {
		cp = eJ
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kP + 1
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[22])))
	cp = tH
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cp
	kQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kQ {
		n = cp
		g = dt
		goto Z
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kR
	if kR != 0 {
		n = cp
		g = dt
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	n = cp
	g = dt
	goto Z
eo:
	tL = m.Env.PyObject_GetAttr(m, g, kS)
	a = m.M
	V = tL
	goto ep
eB:
	lp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lp {
		goto bD
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lq
	if lq != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bD:
	tW = m.G31
	if q == tW {
		goto bE
	}
	tX = m.G30
	if q == tX {
		goto bE
	}
	tY = m.G5
	if q != tY {
		goto eC
	}
bE:
	tZ = m.G31
	mG = base.B2i32(q == tZ)
	goto br
bF:
	oM = lj
	oN = lk
	oO = ll
	oP = lm
	oQ = ln
	oR = lo
	oS = 0
	oT = f
	goto bq
eD:
	tS = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[3])))
	tT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(tT)+72))
	if lh == 0 {
		goto eE
	}
	tU = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, g, lg)
	a = m.M
	aO = tU
eF:
	if aO != 0 {
		goto eG
	}
	li = 0
	oV = 1766
	oW = k9
	oX = li
	oY = li
	oZ = i
	o0 = j
	goto bp
eq:
	tM = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[26])))
	tN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(tN)+72))
	if kV == 0 {
		goto eH
	}
	tO = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, l1, kU)
	a = m.M
	aM = tO
eI:
	kW = 1764
	kX = 0
	if aM != 0 {
		goto eJ
	}
	eL = 0
	lj = V
	lk = kW
	ll = eL
	lm = kX
	ln = eL
	lo = eL
	goto bF
eH:
	tP = m.Env.PyObject_GetAttr(m, l1, kU)
	a = m.M
	aM = tP
	goto eI
eJ:
	i = Fn541(m, V, aM)
	a = m.M
	if i == 0 {
		du = 0
		fe = V
		ff = aM
		fg = kW
		fh = du
		fi = kX
		fj = du
		fk = du
		fl = du
		fm = f
		goto Y
	}
	kY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kY {
		goto bG
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kZ
	if kZ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bG:
	k0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < k0 {
		goto bH
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = k1
	if k1 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bH:
	k2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k2 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k2 + 1
eK:
	tQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	tR = m.G43
	if tQ == tR {
		goto eL
	}
	aN = i
	cs = 0
	dv = b + 4
	dw = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = cs
	j = Fn404(m, aN, dv, dw)
	a = m.M
	Fn373(m, cs)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < k7 {
		goto bI
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = k8
	if k8 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bI:
	k9 = 0
	if j != 0 {
		goto eD
	}
	la = 0
	lb = 1765
	lc = k9
	ld = la
	le = la
	lf = i
	goto er
eL:
	cq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k3 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k3 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = k3 + 1
eM:
	k4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < k4 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = k4 + 1
eN:
	eM = 3
	k5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k5 {
		aN = cq
		cs = cr
		dv = b
		dw = eM
		goto aa
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = k6
	if k6 != 0 {
		aN = cq
		cs = cr
		dv = b
		dw = eM
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aN = cq
	cs = cr
	dv = b
	dw = eM
	goto aa
eE:
	tV = m.Env.PyObject_GetAttr(m, g, lg)
	a = m.M
	aO = tV
	goto eF
eG:
	aP = 0
	q = Fn632(m, aO, aP, aP, aP, b+28, aP, aP, aP)
	a = m.M
	if q != 0 {
		goto eB
	}
	lj = aO
	lk = 1766
	ll = aP
	lm = 0
	ln = i
	lo = j
	goto bF
eC:
	lr = 0
	ls = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if lr <= ls {
		mG = ls
		goto br
	}
	dx = 0
	gn = g
	gp = c
	gq = q
	gr = 1766
	gs = lr
	gt = e
	gu = dx
	gv = f
	gw = dx
	gx = d
	gy = i
	gz = j
	gA = dx
	gB = dx
	gC = n
	goto am
f:
	mF = 0
	dP = bK
	dQ = mF
	dR = bL
	dS = f
	dT = mF
	dU = d
	goto L
ej:
	lt = 0
	lu = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if lt <= lu {
		lv = lu
		goto ek
	}
	bK = 1793
	bL = lt
	goto f
o:
	t5 = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[6])))
	t6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(t6)+72))
	if lD == 0 {
		goto eO
	}
	t7 = m.T0[lD].(func(*base.Module, int32, int32) int32)(m, l1, lC)
	a = m.M
	aQ = t7
eP:
	if aQ == 0 {
		goto bJ
	}
	lE = 0
	t9 = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[7])))
	lF = Fn551(m, aQ, ua, 1)
	a = m.M
	if lF < lE {
		mC = aQ
		mD = lE
		goto bK
	}
	lG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lG {
		goto bL
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lH
	if lH != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bL:
	if lF == 0 {
		goto bM
	}
	ub = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[4])))
	uc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(uc)+72))
	if lJ == 0 {
		goto eQ
	}
	ud = m.T0[lJ].(func(*base.Module, int32, int32) int32)(m, l0, lI)
	a = m.M
	aR = ud
eR:
	if aR == 0 {
		goto bJ
	}
	lK = 0
	lL = Fn564(m, aR, e)
	a = m.M
	if lL < lK {
		mC = aR
		mD = lK
		goto bK
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lM {
		goto bN
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lN
	if lN != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bN:
	if lL == 0 {
		goto bM
	}
	lO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < lO {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = lO + 1
eS:
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[12])))
	cu = Fn387(m, ug)
	a = m.M
	if cu != 0 {
		goto eT
	}
	lP = 0
	pA = 1798
	pB = lP
	pC = lP
	pD = d
	pE = f
	goto aX
em:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	t3 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	lx = 0
	dy = m.Env.PyObject_VectorcallMethod(m, t4, b, int32(-2147483646), lx)
	a = m.M
	Fn373(m, l1)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ly {
		goto bO
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lz
	if lz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bO:
	if dy == 0 {
		bK = 1794
		bL = lx
		goto f
	}
	lA = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < lA {
		goto o
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = lB
	if lB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	goto o
eO:
	t8 = m.Env.PyObject_GetAttr(m, l1, lC)
	a = m.M
	aQ = t8
	goto eP
bJ:
	bK = 1797
	bL = 0
	goto f
bK:
	mE = 0
	aX = mC
	aY = 1797
	aZ = mE
	a0 = mD
	a1 = mE
	goto e
bM:
	mr = 1803
	uB = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[14])))
	X = Fn387(m, uC)
	a = m.M
	if X != 0 {
		goto eU
	}
	bK = mr
	bL = 0
	goto f
eQ:
	ue = m.Env.PyObject_GetAttr(m, l0, lI)
	a = m.M
	aR = ue
	goto eR
eT:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	eN = 0
	dz = m.Env.PyObject_VectorcallMethod(m, ui, b, int32(-2147483646), eN)
	a = m.M
	Fn373(m, l1)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lQ {
		goto bP
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lR
	if lR != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bP:
	if dz == 0 {
		bK = 1798
		bL = eN
		goto f
	}
	lS = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lS {
		goto bQ
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lT
	if lT != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bQ:
	uj = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[3])))
	uk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(uk)+72))
	if lV == 0 {
		goto eV
	}
	ul = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, l0, lU)
	a = m.M
	D = ul
eW:
	if D != 0 {
		goto eX
	}
	bK = 1799
	bL = eN
	goto f
eV:
	um = m.Env.PyObject_GetAttr(m, l0, lU)
	a = m.M
	D = um
	goto eW
eX:
	un = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[4])))
	uo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(uo)+72))
	if lX == 0 {
		goto eY
	}
	up = m.T0[lX].(func(*base.Module, int32, int32) int32)(m, l0, lW)
	a = m.M
	aS = up
eZ:
	lY = 1799
	if aS == 0 {
		o8 = D
		o9 = lY
		goto bo
	}
	lZ = 0
	bF = Fn399(m, aS, e, lZ)
	a = m.M
	if bF != 0 {
		goto e0
	}
	aX = D
	aY = lY
	aZ = 0
	a0 = lZ
	a1 = aS
	goto e
eY:
	uq = m.Env.PyObject_GetAttr(m, l0, lW)
	a = m.M
	aS = uq
	goto eZ
e0:
	l2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < l2 {
		goto bR
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = l3
	if l3 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bR:
	ur = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[17])))
	bG = m.Env.PyNumber_Multiply(m, us, bF)
	a = m.M
	if bG == 0 {
		l4 = 0
		o2 = bF
		o3 = D
		o4 = 1799
		o5 = l4
		o6 = l4
		goto ef
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < l5 {
		goto bS
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = l6
	if l6 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bS:
	l7 = 0
	cv = Fn595(m, D, bG, l7)
	a = m.M
	if cv == 0 {
		aX = D
		aY = 1799
		aZ = 0
		a0 = l7
		a1 = bG
		goto e
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < l8 {
		goto bT
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = l9
	if l9 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bT:
	ma = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ma {
		goto bU
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = mb
	if mb != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bU:
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[15])))
	K = Fn387(m, uu)
	a = m.M
	if K != 0 {
		goto e1
	}
	mp = 1800
	mq = 0
e2:
	bJ = 0
	Z = l0
	aa = mp
	ab = bJ
	ac = mq
	ad = f
	ae = bJ
	af = d
	ag = bJ
	ah = bJ
	ai = bJ
	aj = cv
	ak = bJ
	goto b
e1:
	uv = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[16])))
	uw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	md = *(*int32)(unsafe.Add(a, uint32(uw)+72))
	if md == 0 {
		goto e3
	}
	ux = m.T0[md].(func(*base.Module, int32, int32) int32)(m, l0, mc)
	a = m.M
	bH = ux
e4:
	if bH != 0 {
		goto e5
	}
	eO = 0
	pa = K
	pb = 1800
	pc = eO
	pd = cv
	pe = eO
	pf = eO
	goto d8
e3:
	uy = m.Env.PyObject_GetAttr(m, l0, mc)
	a = m.M
	bH = uy
	goto e4
e5:
	uz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	uA = m.G43
	if uz == uA {
		goto e6
	}
	mi = b | 4
	cw = K
	mj = -2147483645
	eR = 0
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(b))) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	mk = Fn404(m, cw, mi, mj)
	a = m.M
	Fn373(m, eR)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ml {
		goto bV
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = mm
	if mm != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bV:
	mn = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < mn {
		goto bW
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = mo
	if mo != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bW:
	eS = 0
	if mk == eS {
		goto e8
	}
	bI = 0
	al = l0
	am = mk
	an = c
	ao = bI
	ap = e
	aq = eS
	ar = f
	as = bI
	at = d
	au = bI
	av = bI
	aw = bI
	ax = cv
	ay = bI
	goto d
e6:
	eP = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	me = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < me {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = me + 1
e9:
	mf = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < mf {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = mf + 1
fa:
	mg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < mg {
		goto bX
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mh
	if mh != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bX:
	mi = b
	cw = eP
	mj = 4
	eR = eQ
	goto e7
e8:
	mp = 1800
	mq = eS
	goto e2
eU:
	uD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	uE = m.G43
	if uD == uE {
		goto fb
	}
	cx = X
	mw = b + 4
	mx = -2147483647
	eV = 0
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = eV
	my = Fn404(m, cx, mw, mx)
	a = m.M
	Fn373(m, eV)
	a = m.M
	mz = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < mz {
		goto bY
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = mA
	if mA != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bY:
	E = 0
	if my == E {
		Z = l0
		aa = mr
		ab = E
		ac = E
		ad = f
		ae = E
		af = d
		ag = E
		ah = E
		ai = E
		aj = E
		ak = E
		goto b
	}
	mB = 0
	pI = my
	pJ = E
	pK = mB
	pL = f
	pM = mB
	pN = d
	goto aB
fb:
	eT = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ms = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < ms {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = ms + 1
fd:
	mt = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < mt {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = mt + 1
fe:
	mu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < mu {
		goto bZ
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = mv
	if mv != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bZ:
	cx = eT
	mw = b
	mx = 2
	eV = eU
	goto fc
eg:
	if 1073741823 < aT {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aT + 1
	if aT == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	o = q
	goto bt
eh:
	if mJ != 0 {
		goto ff
	}
	v = o
	r = f
p:
	e3 = 0
	nf = Fn564(m, r, e)
	a = m.M
	if e3 <= nf {
		goto fg
	}
	e9 = 1774
	fa = e3
b0:
	oz = e9
	oA = fa
	oB = 0
fh:
	oG = oz
	oH = oA
	oI = oB
	oJ = r
	oK = v
	goto ei
b1:
	oF = 0
	Z = g
	aa = oC
	ab = oD
	ac = oE
	ad = f
	ae = oF
	af = d
	ag = i
	ah = j
	ai = u
	aj = oF
	ak = n
	goto b
b2:
	oC = 1769
	oD = 0
	oE = 0
	goto b1
ff:
	uK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	uL = m.G36
	if uK != uL {
		goto fi
	}
	mK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mK {
		aU = o
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = mK + 1
	aU = o
b3:
	mM = 0
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[7])))
	y = Fn552(m, aU, uN, 1, mM)
	a = m.M
	if y != 0 {
		goto fj
	}
	eY = 0
	a5 = g
	a6 = c
	a7 = 1768
	a8 = mM
	a9 = e
	ba = eY
	bb = f
	bc = eY
	bd = d
	be = i
	bf = j
	bg = o
	bh = eY
	bi = aU
	bj = n
	goto g
fi:
	mL = m.Env.PyNumber_Long(m, o)
	a = m.M
	if mL != 0 {
		aU = mL
		goto b3
	}
	fb = 1768
	fc = eX
	fd = o
	goto bu
fj:
	mN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mN {
		goto b4
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mO
	if mO != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
b4:
	uO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	uP = m.G17
	if uO != uP {
		goto fk
	}
	mP = *(*int32)(unsafe.Add(a, uint32(y)))
	if mP <= 1073741823 {
		goto fl
	}
	u = y
ac:
	mT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mT {
		goto b5
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mU
	if mU != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b5:
	mV = m.Env.PyObject_Size(m, u)
	a = m.M
	if mV == -1 {
		goto b2
	}
	aV = m.Env.PyLong_FromSsize_t(m, mV)
	a = m.M
	if aV == 0 {
		goto b2
	}
	uR = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[5])))
	uS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(uS)+72))
	if mX == 0 {
		goto fm
	}
	uT = m.T0[mX].(func(*base.Module, int32, int32) int32)(m, l1, mW)
	a = m.M
	aW = uT
fn:
	if aW != 0 {
		goto fo
	}
	dB = 0
	a5 = g
	a6 = c
	a7 = 1769
	a8 = dB
	a9 = e
	ba = dB
	bb = f
	bc = dB
	bd = d
	be = i
	bf = j
	bg = u
	bh = dB
	bi = aV
	bj = n
	goto g
fp:
	m6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < m6 {
		goto b6
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = m7
	if m7 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
b6:
	m8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < m8 {
		goto b7
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = m9
	if m9 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b7:
	if mZ != 0 {
		goto fq
	}
	v = u
	r = f
	goto p
b8:
	e1 = 0
	d7 = g
	d8 = c
	bR = m0
	d9 = m1
	ea = e1
	eb = e
	ec = e1
	ed = m2
	ee = f
	ef = e1
	eg = d
	eh = i
	ei = j
	ej = m3
	ek = m4
	el = n
	em = m5
	goto l
b9:
	if 1073741823 < e0 {
		u = dA
		goto ac
	}
	mS = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = mS
	if mS != 0 {
		u = dA
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	u = dA
	goto ac
fk:
	mR = m.Env.PyObject_Str(m, y)
	a = m.M
	if mR != 0 {
		goto fr
	}
	eZ = 0
	m0 = y
	m1 = 1768
	m2 = eZ
	m3 = o
	m4 = eZ
	m5 = eZ
	goto b8
fl:
	mQ = mP + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = mQ
	e0 = mQ
	dA = y
	goto b9
fr:
	uQ = *(*int32)(unsafe.Add(a, uint32(y)))
	e0 = uQ
	dA = mR
	goto b9
fm:
	uU = m.Env.PyObject_GetAttr(m, l1, mW)
	a = m.M
	aW = uU
	goto fn
fo:
	mY = 0
	mZ = Fn680(m, aV, aW)
	a = m.M
	if mY <= mZ {
		goto fp
	}
	m0 = aW
	m1 = 1769
	m2 = mY
	m3 = u
	m4 = 0
	m5 = aV
	goto b8
fq:
	e2 = 0
	cy = Fn685(m, u, e2, -1)
	a = m.M
	if cy == 0 {
		oC = 1770
		oD = e2
		oE = 0
		goto b1
	}
	na = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < na {
		goto ca
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nb
	if nb != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ca:
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[7])))
	nc = 1
	dC = Fn552(m, f, uW, nc, nc)
	a = m.M
	if dC == 0 {
		fb = 1771
		fc = e2
		fd = cy
		goto bu
	}
	nd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < nd {
		v = cy
		r = dC
		goto p
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ne
	if ne != 0 {
		v = cy
		r = dC
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = cy
	r = dC
	goto p
fg:
	if nf == 0 {
		goto fs
	}
	ng = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ng {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ng + 1
ft:
	uX = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[18])))
	bM = Fn387(m, uY)
	a = m.M
	if bM != 0 {
		goto fu
	}
	e4 = 0
	os = 1775
	ot = e4
	ou = e4
	ov = e4
fv:
	a5 = g
	a6 = c
	a7 = os
	a8 = ot
	a9 = e
	ba = ou
	bb = r
	bc = ov
	bd = d
	be = i
	bf = j
	bg = v
	bh = 0
	bi = l1
	bj = n
	goto g
a:
	oy = 0
	Z = g
	aa = N
	ab = oy
	ac = O
	ad = r
	ae = s
	af = d
	ag = i
	ah = j
	ai = v
	aj = oy
	ak = n
	goto b
cb:
	N = 1781
	O = ox
	goto a
ad:
	ow = 0
	fe = l1
	ff = ow
	fg = e8
	fh = ow
	fi = s
	fj = i
	fk = j
	fl = v
	fm = r
	goto Y
cc:
	vd = m.G5
	ve = m.G30
	vf = m.G31
	nE = base.B2i32(j == vf) | (base.B2i32(j == ve) | base.B2i32(j == vd))
	if nE != 1 {
		goto fw
	}
	vg = m.G31
	nH = base.B2i32(j == vg)
fx:
	if nH == 0 {
		goto i
	}
	if dr == 0 {
		goto fy
	}
	vh = m.G31
	nK = base.B2i32(d == vh)
fz:
	if nK == 0 {
		goto i
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < nL {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = nL + 1
fA:
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[27])))
	cA = Fn387(m, vj)
	a = m.M
	if cA != 0 {
		goto fB
	}
	e8 = 1782
	goto ad
fs:
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[15])))
	L = Fn387(m, u6)
	a = m.M
	if L != 0 {
		goto fC
	}
	e9 = 1777
	fa = e3
	goto b0
fu:
	uZ = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[16])))
	u0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(u0)+72))
	if ni == 0 {
		goto fD
	}
	u1 = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, g, nh)
	a = m.M
	bN = u1
fE:
	if bN != 0 {
		goto fF
	}
	dD = 0
	f8 = g
	f9 = l1
	cN = bM
	ga = c
	gb = dD
	gc = 1775
	gd = dD
	ge = e
	gf = dD
	gg = dD
	gh = d
	gi = i
	gj = j
	gk = v
	gl = r
	gm = n
	goto H
fD:
	u2 = m.Env.PyObject_GetAttr(m, g, nh)
	a = m.M
	bN = u2
	goto fE
fF:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN
	nj = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u3
	u4 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	nk = m.Env.PyObject_VectorcallMethod(m, u4, b, int32(-2147483644), int32(0))
	a = m.M
	Fn373(m, l1)
	a = m.M
	nl = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < nl {
		goto cd
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = nm
	if nm != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cd:
	nn = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < nn {
		goto ce
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = no
	if no != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ce:
	if nk != 0 {
		s = nk
		goto cc
	}
	e9 = 1775
	fa = 0
	goto b0
fC:
	u7 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[16])))
	u8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(u8)+72))
	if nq == 0 {
		goto fG
	}
	u9 = m.T0[nq].(func(*base.Module, int32, int32) int32)(m, g, np)
	a = m.M
	bO = u9
fH:
	if bO != 0 {
		goto fI
	}
	nr = 0
	oM = L
	oN = 1777
	oO = nr
	oP = nr
	oQ = i
	oR = j
	oS = v
	oT = r
	goto bq
fG:
	va = m.Env.PyObject_GetAttr(m, g, np)
	a = m.M
	bO = va
	goto fH
fI:
	vb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	vc = m.G43
	if vb == vc {
		goto fJ
	}
	cz = L
	e7 = 0
	nw = -2147483645
	nx = b | 4
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	ny = Fn404(m, cz, nx, nw)
	a = m.M
	Fn373(m, e7)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nz {
		goto cf
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = nA
	if nA != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cf:
	nB = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < nB {
		goto cg
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = nC
	if nC != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cg:
	if ny != 0 {
		s = ny
		goto cc
	}
	nD = 0
	oz = 1777
	oA = nD
	oB = nD
	goto fh
fJ:
	e5 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ns = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < ns {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = ns + 1
fL:
	nt = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < nt {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = nt + 1
fM:
	nu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nu {
		goto ch
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nv
	if nv != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ch:
	cz = e5
	e7 = e6
	nw = 4
	nx = b
	goto fK
fw:
	nF = 0
	nG = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if nG < nF {
		ox = nF
		goto cb
	}
	nH = nG
	goto fx
i:
	if dr == 0 {
		goto fN
	}
	vm = m.G31
	nT = base.B2i32(d == vm)
fO:
	if nT == 0 {
		goto q
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < nU {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = nU + 1
fP:
	vn = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[23])))
	cB = Fn387(m, vo)
	a = m.M
	if cB != 0 {
		goto fQ
	}
	oq = 1784
fR:
	or = 0
	os = oq
	ot = or
	ou = or
	ov = s
	goto fv
fy:
	nI = 0
	nJ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if nJ < nI {
		ox = nI
		goto cb
	}
	nK = nJ
	goto fz
fB:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cA
	nM = 0
	dE = m.Env.PyObject_VectorcallMethod(m, vl, b, int32(-2147483646), nM)
	a = m.M
	Fn373(m, l1)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < nN {
		goto ci
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = nO
	if nO != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ci:
	if dE == 0 {
		N = 1782
		O = nM
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nP {
		goto i
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nQ
	if nQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	goto i
fN:
	nR = 0
	nS = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if nR <= nS {
		nT = nS
		goto fO
	}
	N = 1783
	O = nR
	goto a
q:
	if nE == 0 {
		goto fS
	}
	vr = m.G31
	n2 = base.B2i32(j == vr)
fT:
	if n2 == 0 {
		goto r
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n3 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n3 + 1
fU:
	vs = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[20])))
	cC = Fn387(m, vt)
	a = m.M
	if cC != 0 {
		goto fV
	}
	e8 = 1786
	goto ad
fQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	vp = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cB
	nV = 0
	dF = m.Env.PyObject_VectorcallMethod(m, vq, b, int32(-2147483646), nV)
	a = m.M
	Fn373(m, l1)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < nW {
		goto cj
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = nX
	if nX != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cj:
	if dF == 0 {
		N = 1784
		O = nV
		goto a
	}
	nY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < nY {
		goto q
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = nZ
	if nZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	goto q
fS:
	n0 = 0
	n1 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if n0 <= n1 {
		n2 = n1
		goto fT
	}
	N = 1785
	O = n0
	goto a
r:
	n9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n9 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n9 + 1
fW:
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[21])))
	cD = Fn387(m, vx)
	a = m.M
	if cD != 0 {
		goto fX
	}
	oq = 1787
	goto fR
fV:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	vu = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	n4 = 0
	dG = m.Env.PyObject_VectorcallMethod(m, vv, b, int32(-2147483646), n4)
	a = m.M
	Fn373(m, l1)
	a = m.M
	n5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < n5 {
		goto ck
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = n6
	if n6 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
ck:
	if dG == 0 {
		N = 1786
		O = n4
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < n7 {
		goto r
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = n8
	if n8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	goto r
fX:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	oa = 0
	dH = m.Env.PyObject_VectorcallMethod(m, vz, b, int32(-2147483646), oa)
	a = m.M
	Fn373(m, l1)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ob {
		goto cl
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = oc
	if oc != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cl:
	if dH == 0 {
		N = 1787
		O = oa
		goto a
	}
	od = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < od {
		goto cm
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = oe
	if oe != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
cm:
	vA = m.G31
	if s == vA {
		goto cn
	}
	vB = m.G30
	if s == vB {
		goto cn
	}
	vC = m.G5
	if s != vC {
		goto fY
	}
cn:
	vD = m.G31
	oh = base.B2i32(s == vD)
fZ:
	if oh != 0 {
		goto s
	}
	oi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < oi {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = oi + 1
f0:
	vE = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[12])))
	cE = Fn387(m, vF)
	a = m.M
	if cE != 0 {
		goto f1
	}
	e8 = 1790
	goto ad
fY:
	of = 0
	og = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if of <= og {
		oh = og
		goto fZ
	}
	N = 1788
	O = of
	goto a
s:
	oo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < oo {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = oo + 1
f2:
	op = 0
	al = g
	am = s
	an = c
	ao = op
	ap = e
	aq = 0
	ar = r
	as = s
	at = d
	au = i
	av = j
	aw = v
	ax = op
	ay = n
	goto d
f1:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	vG = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	oj = 0
	dI = m.Env.PyObject_VectorcallMethod(m, vH, b, int32(-2147483646), oj)
	a = m.M
	Fn373(m, l1)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ok {
		goto co
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ol
	if ol != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
co:
	if dI == 0 {
		N = 1790
		O = oj
		goto a
	}
	om = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < om {
		goto s
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = on
	if on != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
	goto s
cD:
	qf = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[11])))
	fS = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[14])))
	vL = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	cL = m.Env.X_PyDict_GetItem_KnownHash(m, vK, fS, vL)
	a = m.M
	if cL == 0 {
		goto f3
	}
	qg = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < qg {
		Q = cL
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = qg + 1
	Q = cL
cp:
	vP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	vQ = m.G43
	if vP == vQ {
		goto f4
	}
	cM = Q
	qn = b + 4
	bQ = 0
	qo = -2147483647
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	qp = Fn404(m, cM, qn, qo)
	a = m.M
	if bQ == 0 {
		goto ae
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qq {
		goto ae
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qr
	if qr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ae:
	qs = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < qs {
		goto cq
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = qt
	if qt != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cq:
	if qp != 0 {
		b7 = l0
		b8 = qp
		goto t
	}
	bv = 1729
	goto c
f3:
	qh = m.Env.PyErr_Occurred(m)
	a = m.M
	if qh == 0 {
		goto cr
	}
	vM = m.G11
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	vO = m.Env.PyErr_GivenExceptionMatches(m, qh, vN)
	a = m.M
	if vO != 0 {
		goto f6
	}
	bv = 1729
	goto c
cr:
	qi = Fn415(m, fS)
	a = m.M
	if qi != 0 {
		Q = qi
		goto cp
	}
	bv = 1729
	goto c
f6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cr
f4:
	fT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	qj = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < qj {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = qj + 1
f7:
	qk = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < qk {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = qk + 1
f8:
	ql = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ql {
		goto cs
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = qm
	if qm != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cs:
	cM = fT
	qn = b
	bQ = fU
	qo = 2
	goto f5
cC:
	gT = gD
	gU = 0
	gV = gF
	gW = gG
	gX = gH
	gY = gI
	gZ = gE
	en = gJ
	g0 = gK
	g1 = gL
	g2 = gM
	g3 = gN
	g4 = gO
	g5 = gP
	g6 = gQ
	g7 = gS
	g8 = gR
	goto ai
}
func Fn706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, d, l, n, o, b, p, q, c, e, g, h, i, r, s int32
	var t, u, v, f int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G36
	if j != k {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&1 == 0 {
		goto c
	}
	l = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	return l
b:
	return f
a:
	u = m.G5
	v = m.Env.PyNumber_Power(m, l0, l1, u)
	a = m.M
	f = v
	goto b
c:
	if d&2 != 0 {
		goto a
	}
	if 15 < uint32(d) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = n
e:
	if b < 0 {
		goto f
	}
	if 30 < uint32(b) {
		goto g
	}
	p = m.Env.PyLong_FromLong(m, int32(1)<<(uint(b)%32))
	a = m.M
	return p
d:
	o = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = o
	goto e
f:
	if b != -1 {
		goto a
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i == 0 {
		goto a
	}
	r = m.G11
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_GivenExceptionMatches(m, i, s)
	a = m.M
	if t != 0 {
		goto h
	}
	return 0
g:
	if !(63 < uint32(b)) {
		q = m.Env.PyLong_FromUnsignedLongLong(m, int64(1)<<(uint(base.I64_extend_i32_u(b))%64))
		a = m.M
		return q
	}
	c = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if c == 0 {
		return 0
	}
	e = m.Env.PyNumber_Lshift(m, c, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		f = e
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return e
h:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn1915(m *base.Module) int32 {
	a := m.M
	var dp, b, bl, c, aG, dq, dr, ds, dt, bm, ac, du, dv, dw, dx, dy int32
	var bn, aH, dz, dA, dB, dC, bo, aI, dD, dE, dF, dG, bp, aJ, dH, dI int32
	var dJ, dK, bq, aK, dL, dM, dN, dO, br, ad, dP, dQ, dR, dS, dT, bs int32
	var r, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, bt, T, d5, d6 int32
	var d7, d8, d9, bu, U, ea, eb, ec, ed, ee, ef, eg, bv, u, eh, ei int32
	var ej, ek, el, em, en, eo, ep, eq, er, bw, X, es, et, eu, ev, ew int32
	var ex, bx, A, ey, ez, eA, eB, eC, eD, eE, eF, eG, by, I, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, bz, s, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, bA, h, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, bB, aL, fi, fj, fk, fl, bC, aM, fm int32
	var fn, fo, fp, bD, aN, fq, fr, fs, ft, bE, aO, fu, fv, fw, fx, bF int32
	var f, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, bi, fV, fW, fX, fY, fZ, bG, l int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, bH, z int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, bI, J, gp, gq, gr, gs int32
	var gt, gu, gv, gw, bJ, p, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int32
	var gH, gI, bK, i, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, bL, ae, g1, g2, g3, g4, g5, bM, d, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, bN, ht, hu, hv, hw, hx, hy, hz, bO, hA int32
	var hB, hC, hD, bP, q, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, bQ, B, hR, hS, hT, hU, hV, hW, hX, hY, hZ, bR, e, h0 int32
	var h1, bS, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, bT, v int32
	var iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, bU, C, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, bV, D, iP, iQ, iR, iS, iT, iU, iV, iW int32
	var iX, bW, j, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, bX, g, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int32
	var jp, jq, jr, js, jt, ju, jv, jw, jx, bY, af, jy, jz, jA, jB, jC int32
	var bZ, aP, jD, jE, jF, jG, b0, aQ, jH, jI, jJ, jK, b1, w, jL, jM int32
	var jN, jO, jP, jQ, jR, jS, jT, jU, b2, x, jV, jW, jX, jY, jZ, j0 int32
	var j1, b3, j2, j3, j4, b4, ag, j5, j6, j7, j8, j9, b5, aR, ka, kb int32
	var kc, kd, b6, aS, ke, kf, kg, kh, b7, aT, ki, kj, kk, kl, b8, ah int32
	var km, kn, ko, kp, kq, b9, ai, kr, ks, kt, ku, kv, ca, aj, kw, kx int32
	var ky, kz, kA, cb, aU, kB, kC, kD, kE, cc, aV, kF, kG, kH, kI, cd int32
	var ak, kJ, kK, kL, kM, kN, ce, aW, kO, kP, kQ, kR, cf, y, kS, kT int32
	var kU, kV, kW, kX, kY, kZ, k0, k1, k2, cg, aX, k3, k4, k5, k6, ch int32
	var al, k7, k8, k9, la, lb, ci, am, lc, ld, le, lf, lg, cj, an, lh int32
	var li, lj, lk, ck, ao, ll, lm, ln, lo, lp, cl, aY, lq, lr, ls, lt int32
	var cm, aZ, lu, lv, lw, lx, cn, ap, ly, co, lz, lA, lB, cp, Y, lC int32
	var lD, lE, lF, lG, lH, cq, aq, lI, lJ, lK, lL, lM, cr, ar, lN, lO int32
	var lP, lQ, lR, cs, a0, lS, lT, lU, lV, ct, a1, lW, lX, lY, lZ, cu int32
	var a2, l0, l1, l2, l3, cv, V, l4, l5, l6, l7, l8, l9, ma, cw, as int32
	var mb, mc, md, me, mf, cx, a3, mg, mh, mi, mj, cy, E, mk, ml, mm int32
	var mn, mo, mp, mq, mr, ms, cz, k, mt, mu, mv, mw, mx, my, mz, mA int32
	var mB, mC, mD, mE, mF, mG, mH, mI, cA, F, mJ, mK, mL, mM, mN, mO int32
	var mP, mQ, mR, cB, K, mS, mT, mU, mV, mW, mX, mY, mZ, cC, L, m0 int32
	var m1, m2, m3, m4, m5, m6, m7, cD, a4, m8, m9, na, nb, cE, at, nc int32
	var nd, ne, nf, ng, cF, a5, nh, ni, nj, nk, cG, a6, nl, nm, nn, no int32
	var cH, au, np, nq, nr, ns, nt, cI, av, nu, nv, nw, nx, ny, cJ, Z int32
	var nz, nA, nB, nC, nD, nE, cK, a7, nF, nG, nH, nI, cL, a8, nJ, nK int32
	var nL, nM, cM, a9, nN, nO, nP, nQ, cN, ba, nR, nS, nT, nU, cO, aa int32
	var nV, nW, nX, nY, nZ, n0, cP, bb, n1, n2, n3, n4, cQ, aw, n5, n6 int32
	var n7, n8, n9, cR, bc, oa, ob, oc, od, cS, ax, oe, of, og, oh, oi int32
	var cT, bd, oj, ok, ol, om, cU, be, on, oo, op, oq, cV, G, or, os int32
	var ot, ou, ov, ow, ox, oy, oz, cW, H, oA, oB, oC, oD, oE, oF, oG int32
	var oH, oI, cX, N, oJ, oK, oL, oM, oN, oO, oP, oQ, cY, ab, oR, oS int32
	var oT, oU, oV, oW, cZ, O, oX, oY, oZ, o0, o1, o2, o3, o4, c0, ay int32
	var o5, o6, o7, o8, o9, c1, P, pa, pb, pc, pd, pe, pf, pg, ph, c2 int32
	var W, pi, pj, pk, pl, pm, pn, po, c3, az, pp, pq, pr, ps, pt, c4 int32
	var o, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, c5 int32
	var Q, pI, pJ, pK, pL, pM, pN, pO, pP, c6, R, pQ, pR, pS, pT, pU int32
	var pV, pW, c7, bf, pX, pY, pZ, p0, c8, aA, p1, p2, p3, p4, p5, c9 int32
	var t, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, da, S, qi int32
	var qj, qk, ql, qm, qn, qo, qp, db, aB, qq, qr, qs, qt, qu, dc, aC int32
	var qv, qw, qx, qy, qz, dd, aD, qA, qB, qC, qD, qE, de, n, qF, qG int32
	var qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, df, aE, qU int32
	var qV, qW, qX, qY, dg, bg, qZ, q0, q1, q2, dh, aF, q3, q4, q5, q6 int32
	var q7, di, dj, dk, bj, dl, bk, dm, dn, bh int32
	var q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, do, rj, rk, rl, rm int64
	var rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC int64
	var rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS int64
	var rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8 int64
	var r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so int64
	var sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE int64
	var sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU int64
	var sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta int64
	var tb int64
	dp = m.G0
	b = dp - 1072
	m.G0 = b
	bl = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bh = bl
		goto b
	}
	aG = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = dq
	q8 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q8
	dr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[30])))
	ds = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[31])))
	dt = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[32])))
	bm = Fn1974(m, b+920, b+928, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[33]))) = bm
	if bm == 0 {
		goto a
	}
	ac = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = dv
	q9 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = q9
	dw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[30])))
	dx = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[37])))
	dy = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[38])))
	bn = Fn1974(m, b+912, b+928, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[39]))) = bn
	if bn == 0 {
		goto a
	}
	aH = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = dz
	ra = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ra
	dA = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[30])))
	dB = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[41])))
	dC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[38])))
	bo = Fn1974(m, b+904, b+928, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[42]))) = bo
	if bo == 0 {
		goto a
	}
	aI = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = dD
	rb = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = rb
	dE = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[30])))
	dF = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[31])))
	dG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[45])))
	bp = Fn1974(m, b+896, b+928, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[46]))) = bp
	if bp == 0 {
		goto a
	}
	aJ = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = dH
	rc = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = rc
	dI = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[30])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[48])))
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[38])))
	bq = Fn1974(m, b+888, b+928, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[49]))) = bq
	if bq == 0 {
		goto a
	}
	aK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = dL
	rd = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = rd
	dM = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[30])))
	dN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[51])))
	dO = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[38])))
	br = Fn1974(m, b+880, b+928, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[52]))) = br
	if br == 0 {
		goto a
	}
	ad = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = dQ
	re = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = re
	dR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[30])))
	dS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[55])))
	dT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[38])))
	bs = Fn1974(m, b+872, b+928, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[56]))) = bs
	if bs == 0 {
		goto a
	}
	r = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = dX
	rf = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = rf
	dY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = d1
	rg = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = rg
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[66])))
	d4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	bt = Fn1974(m, b+864, b+928, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68]))) = bt
	if bt == 0 {
		goto a
	}
	T = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = d6
	rh = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[71])))
	do = 32
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = base.I64_rotl(ri, do)
	rj = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = base.I64_rotl(rj, do)
	d7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[30])))
	d8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[73])))
	d9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	bu = Fn1974(m, b+856, b+928, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[74]))) = bu
	if bu == 0 {
		goto a
	}
	U = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = ed
	rk = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = rk
	ee = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[30])))
	ef = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[79])))
	eg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[80])))
	bv = Fn1974(m, b+848, b+928, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[81]))) = bv
	if bv == 0 {
		goto a
	}
	u = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = el
	em = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = em
	en = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	eq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	er = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	rl = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = rl
	bw = Fn1974(m, b+840, b+928, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92]))) = bw
	if bw == 0 {
		goto a
	}
	X = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = es
	et = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = eu
	rm = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = rm
	ev = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[30])))
	ew = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[95])))
	ex = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[96])))
	bx = Fn1974(m, b+832, b+928, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[97]))) = bx
	if bx == 0 {
		goto a
	}
	A = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = eD
	rn = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = rn
	eE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[30])))
	eF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[104])))
	eG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[105])))
	by = Fn1974(m, b+824, b+928, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[106]))) = by
	if by == 0 {
		goto a
	}
	I = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = eL
	ro = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ro
	eM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[30])))
	eN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[108])))
	eO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[38])))
	bz = Fn1974(m, b+816, b+928, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[109]))) = bz
	if bz == 0 {
		goto a
	}
	s = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = eT
	rp = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+948)) = rp
	eU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = eW
	rq = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = rq
	eX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	eY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	eZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	bA = Fn1974(m, b+808, b+928, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116]))) = bA
	if bA == 0 {
		goto a
	}
	h = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = fe
	rr = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = rr
	ff = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	fg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	fh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	bB = Fn1974(m, b+800, b+928, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131]))) = bB
	if bB == 0 {
		goto a
	}
	aL = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = fi
	rs = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = rs
	fj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[30])))
	fk = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[31])))
	fl = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[134])))
	bC = Fn1974(m, b+792, b+928, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[135]))) = bC
	if bC == 0 {
		goto a
	}
	aM = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = fm
	rt = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = rt
	fn = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[30])))
	fo = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[137])))
	fp = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[138])))
	bD = Fn1974(m, b+784, b+928, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[139]))) = bD
	if bD == 0 {
		goto a
	}
	aN = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = fq
	ru = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ru
	fr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[30])))
	fs = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[31])))
	ft = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[141])))
	bE = Fn1974(m, b+776, b+928, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[142]))) = bE
	if bE == 0 {
		goto a
	}
	aO = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = fu
	rv = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = rv
	fv = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[30])))
	fw = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[31])))
	fx = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[144])))
	bF = Fn1974(m, b+768, b+928, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[145]))) = bF
	if bF == 0 {
		goto a
	}
	f = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = fU
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = bi
	fV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = bi
	fW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	fY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	rw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = rw
	bG = Fn1974(m, b+760, b+928, fZ, fY, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163]))) = bG
	if bG == 0 {
		goto a
	}
	l = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = f3
	rx = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = rx
	f4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = ga
	ry = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ry
	gb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	gc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167])))
	gd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
	bH = Fn1974(m, b+752, b+928, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169]))) = bH
	if bH == 0 {
		goto a
	}
	z = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	gm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	gn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	rz = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = rz
	bI = Fn1974(m, b+744, b+928, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[174]))) = bI
	if bI == 0 {
		goto a
	}
	J = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = gt
	rA = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rA
	gu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[30])))
	gv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[177])))
	gw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[38])))
	bJ = Fn1974(m, b+736, b+928, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[178]))) = bJ
	if bJ == 0 {
		goto a
	}
	p = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = gB
	rB = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+948)) = rB
	gC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = gF
	rC = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = rC
	gG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	gH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	gI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	bK = Fn1974(m, b+728, b+928, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181]))) = bK
	if bK == 0 {
		goto a
	}
	i = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = gX
	rD = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rD
	gY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	gZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	g0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191])))
	bL = Fn1974(m, b+720, b+928, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192]))) = bL
	if bL == 0 {
		goto a
	}
	ae = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = g2
	rE = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = rE
	g3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[30])))
	g4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[31])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[196])))
	bM = Fn1974(m, b+712, b+928, g3, g4, g5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[197]))) = bM
	if bM == 0 {
		goto a
	}
	d = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = hs
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = bN
	ht = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = hz
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = bO
	hA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	hC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	hD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	rF = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = rF
	bP = Fn1974(m, b+704, b+928, hD, hC, hB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218]))) = bP
	if bP == 0 {
		goto a
	}
	q = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = hN
	rG = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = rG
	hO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	hP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[222])))
	hQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[223])))
	bQ = Fn1974(m, b+696, b+928, hO, hP, hQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[224]))) = bQ
	if bQ == 0 {
		goto a
	}
	B = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = hW
	rH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = rH
	hX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[30])))
	hY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[226])))
	hZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	bR = Fn1974(m, b+688, b+928, hX, hY, hZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[227]))) = bR
	if bR == 0 {
		goto a
	}
	e = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = h1
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = bS
	h2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = h7
	rI = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+964)) = rI
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = il
	im = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = im
	in = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = in
	io = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	it = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	iu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	rJ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = rJ
	bT = Fn1974(m, b+680, b+928, iu, it, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244]))) = bT
	if bT == 0 {
		goto a
	}
	v = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30])))
	iE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[245])))
	iF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[246])))
	rK = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = rK
	bU = Fn1974(m, b+672, b+928, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[248]))) = bU
	if bU == 0 {
		goto a
	}
	C = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = iL
	rL = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = rL
	iM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30])))
	iN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[251])))
	iO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[38])))
	bV = Fn1974(m, b+664, b+928, iM, iN, iO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[252]))) = bV
	if bV == 0 {
		goto a
	}
	D = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = iU
	rM = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rM
	iV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[30])))
	iW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[254])))
	iX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	bW = Fn1974(m, b+656, b+928, iV, iW, iX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[255]))) = bW
	if bW == 0 {
		goto a
	}
	j = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = i0
	rN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+940)) = rN
	i1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = jb
	rO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = rO
	jc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	jd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[263])))
	je = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[264])))
	bX = Fn1974(m, b+648, b+928, jc, jd, je, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265]))) = bX
	if bX == 0 {
		goto a
	}
	g = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = jh
	rP = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+940)) = rP
	ji = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	jw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	jx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	rQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = rQ
	bY = Fn1974(m, b+640, b+928, jv, jw, jx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271]))) = bY
	if bY == 0 {
		goto a
	}
	af = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = jz
	rR = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rR
	jA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[30])))
	jB = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[275])))
	jC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[276])))
	bZ = Fn1974(m, b+632, b+928, jA, jB, jC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[277]))) = bZ
	if bZ == 0 {
		goto a
	}
	aP = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = jD
	rS = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = rS
	jE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[30])))
	jF = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[280])))
	jG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[281])))
	b0 = Fn1974(m, b+624, b+928, jE, jF, jG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[282]))) = b0
	if b0 == 0 {
		goto a
	}
	aQ = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = jH
	rT = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = rT
	jI = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[30])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[284])))
	jK = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[285])))
	b1 = Fn1974(m, b+616, b+928, jI, jJ, jK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[286]))) = b1
	if b1 == 0 {
		goto a
	}
	w = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = jR
	rU = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+956)) = base.I64_rotl(rU, int64(32))
	jS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[289])))
	jT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[290])))
	jU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	rV = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rV
	b2 = Fn1974(m, b+608, b+928, jU, jT, jS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[292]))) = b2
	if b2 == 0 {
		goto a
	}
	x = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = j1
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = b3
	j2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30])))
	j3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[298])))
	j4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[299])))
	rW = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = rW
	b4 = Fn1974(m, b+600, b+928, j2, j3, j4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[301]))) = b4
	if b4 == 0 {
		goto a
	}
	ag = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = j6
	rX = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = rX
	j7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[30])))
	j8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[303])))
	j9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[304])))
	b5 = Fn1974(m, b+592, b+928, j7, j8, j9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[305]))) = b5
	if b5 == 0 {
		goto a
	}
	aR = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ka
	rY = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = rY
	kb = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[30])))
	kc = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[307])))
	kd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[308])))
	b6 = Fn1974(m, b+584, b+928, kb, kc, kd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[309]))) = b6
	if b6 == 0 {
		goto a
	}
	aS = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ke
	rZ = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = rZ
	kf = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[30])))
	kg = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[307])))
	kh = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[311])))
	b7 = Fn1974(m, b+576, b+928, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[312]))) = b7
	if b7 == 0 {
		goto a
	}
	aT = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ki
	r0 = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r0
	kj = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[30])))
	kk = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[314])))
	kl = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[315])))
	b8 = Fn1974(m, b+568, b+928, kj, kk, kl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[316]))) = b8
	if b8 == 0 {
		goto a
	}
	ah = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = kn
	r1 = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r1
	ko = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[30])))
	kp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[318])))
	kq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[319])))
	b9 = Fn1974(m, b+560, b+928, ko, kp, kq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[320]))) = b9
	if b9 == 0 {
		goto a
	}
	ai = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = ks
	r2 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r2
	kt = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[30])))
	ku = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[322])))
	kv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[323])))
	ca = Fn1974(m, b+552, b+928, kt, ku, kv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[324]))) = ca
	if ca == 0 {
		goto a
	}
	aj = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = kx
	r3 = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = r3
	ky = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[30])))
	kz = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[326])))
	kA = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[327])))
	cb = Fn1974(m, b+544, b+928, ky, kz, kA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[328]))) = cb
	if cb == 0 {
		goto a
	}
	aU = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = kB
	r4 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r4
	kC = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[30])))
	kD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[330])))
	kE = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[331])))
	cc = Fn1974(m, b+536, b+928, kC, kD, kE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[332]))) = cc
	if cc == 0 {
		goto a
	}
	aV = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = kF
	r5 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r5
	kG = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[30])))
	kH = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[334])))
	kI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[335])))
	cd = Fn1974(m, b+528, b+928, kG, kH, kI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[336]))) = cd
	if cd == 0 {
		goto a
	}
	ak = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = kK
	r6 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r6
	kL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[30])))
	kM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[339])))
	kN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[323])))
	ce = Fn1974(m, b+520, b+928, kL, kM, kN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[340]))) = ce
	if ce == 0 {
		goto a
	}
	aW = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = kO
	r7 = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r7
	kP = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[30])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[342])))
	kR = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[323])))
	cf = Fn1974(m, b+512, b+928, kP, kQ, kR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[343]))) = cf
	if cf == 0 {
		goto a
	}
	y = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	k1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[318])))
	k2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[345])))
	r8 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r8
	cg = Fn1974(m, b+504, b+928, k0, k1, k2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[347]))) = cg
	if cg == 0 {
		goto a
	}
	aX = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = k3
	r9 = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r9
	k4 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[30])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[349])))
	k6 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[350])))
	ch = Fn1974(m, b+496, b+928, k4, k5, k6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[351]))) = ch
	if ch == 0 {
		goto a
	}
	al = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = k8
	sa = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = sa
	k9 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[30])))
	la = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[353])))
	lb = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[354])))
	ci = Fn1974(m, b+488, b+928, k9, la, lb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[355]))) = ci
	if ci == 0 {
		goto a
	}
	am = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = ld
	sb = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = sb
	le = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[30])))
	lf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[357])))
	lg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[358])))
	cj = Fn1974(m, b+480, b+928, le, lf, lg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[359]))) = cj
	if cj == 0 {
		goto a
	}
	an = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lh
	sc = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+932)) = base.I64_rotl(sd, int64(32))
	li = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[30])))
	lj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[361])))
	lk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[362])))
	ck = Fn1974(m, b+472, b+928, li, lj, lk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[363]))) = ck
	if ck == 0 {
		goto a
	}
	ao = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = lm
	se = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = se
	ln = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[30])))
	lo = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[365])))
	lp = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[366])))
	cl = Fn1974(m, b+464, b+928, ln, lo, lp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[367]))) = cl
	if cl == 0 {
		goto a
	}
	aY = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lq
	sf = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = sf
	lr = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[30])))
	ls = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[369])))
	lt = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[370])))
	cm = Fn1974(m, b+456, b+928, lr, ls, lt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[371]))) = cm
	if cm == 0 {
		goto a
	}
	aZ = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lu
	sg = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = sg
	lv = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[30])))
	lw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[373])))
	lx = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[370])))
	cn = Fn1974(m, b+448, b+928, lv, lw, lx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[374]))) = cn
	if cn == 0 {
		goto a
	}
	ap = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = ly
	co = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = co
	sh = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = sh
	lz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[30])))
	lA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[231])))
	lB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[376])))
	cp = Fn1974(m, b+440, b+928, lz, lA, lB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[377]))) = cp
	if cp == 0 {
		goto a
	}
	Y = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = lE
	si = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = si
	lF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[30])))
	lG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[379])))
	lH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[380])))
	cq = Fn1974(m, b+432, b+928, lF, lG, lH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[381]))) = cq
	if cq == 0 {
		goto a
	}
	aq = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = lJ
	sj = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = sj
	lK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[30])))
	lL = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[383])))
	lM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[384])))
	cr = Fn1974(m, b+424, b+928, lK, lL, lM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[385]))) = cr
	if cr == 0 {
		goto a
	}
	ar = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = lO
	sk = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = sk
	lP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[30])))
	lQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[387])))
	lR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[384])))
	cs = Fn1974(m, b+416, b+928, lP, lQ, lR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[388]))) = cs
	if cs == 0 {
		goto a
	}
	a0 = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lS
	sl = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = sl
	lT = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[30])))
	lU = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[318])))
	lV = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[390])))
	ct = Fn1974(m, b+408, b+928, lT, lU, lV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[391]))) = ct
	if ct == 0 {
		goto a
	}
	a1 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lW
	sm = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = sm
	lX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[30])))
	lY = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[349])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[393])))
	cu = Fn1974(m, b+400, b+928, lX, lY, lZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[394]))) = cu
	if cu == 0 {
		goto a
	}
	a2 = m.G1
	l0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = l0
	sn = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = sn
	l1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[30])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[396])))
	l3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[397])))
	cv = Fn1974(m, b+392, b+928, l1, l2, l3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[398]))) = cv
	if cv == 0 {
		goto a
	}
	V = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = l7
	so = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = so
	l8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[30])))
	l9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[402])))
	ma = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[403])))
	cw = Fn1974(m, b+384, b+928, l8, l9, ma, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[404]))) = cw
	if cw == 0 {
		goto a
	}
	as = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = mc
	sp = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = sp
	md = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[30])))
	me = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[407])))
	mf = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[408])))
	cx = Fn1974(m, b+376, b+928, md, me, mf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[409]))) = cx
	if cx == 0 {
		goto a
	}
	a3 = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = mg
	sq = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = sq
	mh = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[30])))
	mi = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[411])))
	mj = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[412])))
	cy = Fn1974(m, b+368, b+928, mh, mi, mj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[413]))) = cy
	if cy == 0 {
		goto a
	}
	E = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = mp
	sr = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = sr
	mq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[30])))
	mr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[415])))
	ms = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[416])))
	cz = Fn1974(m, b+360, b+928, mq, mr, ms, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[417]))) = cz
	if cz == 0 {
		goto a
	}
	k = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = mF
	ss = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ss
	mG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	mH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[421])))
	mI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[422])))
	cA = Fn1974(m, b+352, b+928, mG, mH, mI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[423]))) = cA
	if cA == 0 {
		goto a
	}
	F = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = mO
	st = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = st
	mP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	mQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[425])))
	mR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[426])))
	cB = Fn1974(m, b+344, b+928, mP, mQ, mR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[427]))) = cB
	if cB == 0 {
		goto a
	}
	K = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = mW
	su = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = su
	mX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[30])))
	mY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[429])))
	mZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[430])))
	cC = Fn1974(m, b+336, b+928, mX, mY, mZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[431]))) = cC
	if cC == 0 {
		goto a
	}
	L = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = m4
	sv = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = sv
	m5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	m6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[433])))
	m7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[434])))
	cD = Fn1974(m, b+328, b+928, m5, m6, m7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[435]))) = cD
	if cD == 0 {
		goto a
	}
	a4 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = m8
	sw = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sw
	m9 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[30])))
	na = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[437])))
	nb = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[438])))
	cE = Fn1974(m, b+320, b+928, m9, na, nb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[439]))) = cE
	if cE == 0 {
		goto a
	}
	at = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = nd
	sx = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = sx
	ne = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[30])))
	nf = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[442])))
	ng = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[443])))
	cF = Fn1974(m, b+312, b+928, ne, nf, ng, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[444]))) = cF
	if cF == 0 {
		goto a
	}
	a5 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nh
	sy = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = sy
	ni = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[30])))
	nj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[446])))
	nk = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[447])))
	cG = Fn1974(m, b+304, b+928, ni, nj, nk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[448]))) = cG
	if cG == 0 {
		goto a
	}
	a6 = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nl
	sz = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = sz
	nm = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[30])))
	nn = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[450])))
	no = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[447])))
	cH = Fn1974(m, b+296, b+928, nm, nn, no, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[451]))) = cH
	if cH == 0 {
		goto a
	}
	au = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = nq
	sA = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = sA
	nr = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[30])))
	ns = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[454])))
	nt = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[455])))
	cI = Fn1974(m, b+288, b+928, nr, ns, nt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[456]))) = cI
	if cI == 0 {
		goto a
	}
	av = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = nv
	sB = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = sB
	nw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[30])))
	nx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[458])))
	ny = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[459])))
	cJ = Fn1974(m, b+280, b+928, nw, nx, ny, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[460]))) = cJ
	if cJ == 0 {
		goto a
	}
	Z = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = nB
	sC = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = sC
	nC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[30])))
	nD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[463])))
	nE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[464])))
	cK = Fn1974(m, b+272, b+928, nC, nD, nE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[465]))) = cK
	if cK == 0 {
		goto a
	}
	a7 = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nF
	sD = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = sD
	nG = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[30])))
	nH = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[467])))
	nI = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[468])))
	cL = Fn1974(m, b+264, b+928, nG, nH, nI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[469]))) = cL
	if cL == 0 {
		goto a
	}
	a8 = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nJ
	sE = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = sE
	nK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[30])))
	nL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[471])))
	nM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[472])))
	cM = Fn1974(m, b+256, b+928, nK, nL, nM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[473]))) = cM
	if cM == 0 {
		goto a
	}
	a9 = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nN
	sF = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = sF
	nO = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[30])))
	nP = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[475])))
	nQ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[476])))
	cN = Fn1974(m, b+248, b+928, nO, nP, nQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[477]))) = cN
	if cN == 0 {
		goto a
	}
	ba = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nR
	sG = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = sG
	nS = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[30])))
	nT = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[479])))
	nU = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[480])))
	cO = Fn1974(m, b+240, b+928, nS, nT, nU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[481]))) = cO
	if cO == 0 {
		goto a
	}
	aa = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = nX
	sH = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = sH
	nY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[30])))
	nZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[484])))
	n0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[485])))
	cP = Fn1974(m, b+232, b+928, nY, nZ, n0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[486]))) = cP
	if cP == 0 {
		goto a
	}
	bb = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = n1
	sI = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sI
	n2 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[30])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[488])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[489])))
	cQ = Fn1974(m, b+224, b+928, n2, n3, n4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[490]))) = cQ
	if cQ == 0 {
		goto a
	}
	aw = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = n6
	sJ = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sJ
	n7 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[30])))
	n8 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[379])))
	n9 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[493])))
	cR = Fn1974(m, b+216, b+928, n7, n8, n9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[494]))) = cR
	if cR == 0 {
		goto a
	}
	bc = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = oa
	sK = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sK
	ob = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[30])))
	oc = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[496])))
	od = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[412])))
	cS = Fn1974(m, b+208, b+928, ob, oc, od, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[497]))) = cS
	if cS == 0 {
		goto a
	}
	ax = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = of
	sL = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sL
	og = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[30])))
	oh = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[500])))
	oi = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[501])))
	cT = Fn1974(m, b+200, b+928, og, oh, oi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[502]))) = cT
	if cT == 0 {
		goto a
	}
	bd = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = oj
	sM = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sM
	ok = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[30])))
	ol = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[504])))
	om = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[505])))
	cU = Fn1974(m, b+192, b+928, ok, ol, om, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[506]))) = cU
	if cU == 0 {
		goto a
	}
	be = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = on
	sN = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[507])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sN
	oo = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[30])))
	op = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[508])))
	oq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[509])))
	cV = Fn1974(m, b+184, b+928, oo, op, oq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[510]))) = cV
	if cV == 0 {
		goto a
	}
	G = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = or
	os = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = ow
	sO = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[514])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sO
	ox = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[30])))
	oy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[515])))
	oz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[516])))
	cW = Fn1974(m, b+176, b+928, ox, oy, oz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[517]))) = cW
	if cW == 0 {
		goto a
	}
	H = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = oF
	sP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[519])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sP
	oG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[30])))
	oH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[520])))
	oI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[521])))
	cX = Fn1974(m, b+168, b+928, oG, oH, oI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[522]))) = cX
	if cX == 0 {
		goto a
	}
	N = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = oK
	oL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = oL
	oM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = oN
	sQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[523])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sQ
	oO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[30])))
	oP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[524])))
	oQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[525])))
	cY = Fn1974(m, b+160, b+928, oO, oP, oQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[526]))) = cY
	if cY == 0 {
		goto a
	}
	ab = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = oR
	oS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = oT
	sR = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[528])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sR
	oU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[30])))
	oV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[529])))
	oW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[530])))
	cZ = Fn1974(m, b+152, b+928, oU, oV, oW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[531]))) = cZ
	if cZ == 0 {
		goto a
	}
	O = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = oY
	oZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = o1
	sS = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[532])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sS
	o2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[30])))
	o3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[533])))
	o4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[534])))
	c0 = Fn1974(m, b+144, b+928, o2, o3, o4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[535]))) = c0
	if c0 == 0 {
		goto a
	}
	ay = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = o6
	sT = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[537])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sT
	o7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[30])))
	o8 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[538])))
	o9 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[539])))
	c1 = Fn1974(m, b+136, b+928, o7, o8, o9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[540]))) = c1
	if c1 == 0 {
		goto a
	}
	P = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = pe
	sU = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sU
	pf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[30])))
	pg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[542])))
	ph = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[543])))
	c2 = Fn1974(m, b+128, b+928, pf, pg, ph, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[544]))) = c2
	if c2 == 0 {
		goto a
	}
	W = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = pl
	sV = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[546])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sV
	pm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[30])))
	pn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[547])))
	po = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[548])))
	c3 = Fn1974(m, b+120, b+928, pm, pn, po, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[549]))) = c3
	if c3 == 0 {
		goto a
	}
	az = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = pp
	pq = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = pq
	sW = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sW
	pr = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[30])))
	ps = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[551])))
	pt = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[552])))
	c4 = Fn1974(m, b+112, b+928, pr, ps, pt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[553]))) = c4
	if c4 == 0 {
		goto a
	}
	o = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = pw
	px = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = px
	py = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = pB
	pC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = pC
	pD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = pE
	sX = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sX
	pF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	pG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[557])))
	pH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[558])))
	c5 = Fn1974(m, b+104, b+928, pF, pG, pH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[559]))) = c5
	if c5 == 0 {
		goto a
	}
	Q = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = pI
	pJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = pJ
	pK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = pM
	sY = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sY
	pN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[30])))
	pO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[561])))
	pP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[562])))
	c6 = Fn1974(m, b+96, b+928, pN, pO, pP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[563]))) = c6
	if c6 == 0 {
		goto a
	}
	R = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = pQ
	pR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = pR
	sZ = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = sZ
	pS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = pS
	pT = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = pT
	s0 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s0
	pU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[30])))
	pV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[565])))
	pW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[566])))
	c7 = Fn1974(m, b+88, b+928, pU, pV, pW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[567]))) = c7
	if c7 == 0 {
		goto a
	}
	bf = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = pX
	s1 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s1
	pY = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[30])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[569])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[570])))
	c8 = Fn1974(m, b+80, b+928, pY, pZ, p0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[571]))) = c8
	if c8 == 0 {
		goto a
	}
	aA = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = p2
	s2 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s2
	p3 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[30])))
	p4 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[574])))
	p5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[575])))
	c9 = Fn1974(m, b+72, b+928, p3, p4, p5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[576]))) = c9
	if c9 == 0 {
		goto a
	}
	t = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = p6
	p7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = p7
	p8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = p8
	p9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = qa
	qb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = qb
	qc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = qc
	qd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = qd
	qe = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[582])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = qe
	s3 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[583])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s3
	qf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[30])))
	qg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[584])))
	qh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[585])))
	da = Fn1974(m, b+64, b+928, qf, qg, qh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[586]))) = da
	if da == 0 {
		goto a
	}
	S = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = qi
	qj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = qj
	qk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = qk
	ql = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = ql
	qm = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = qm
	s4 = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[589])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s4
	qn = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[30])))
	qo = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[590])))
	qp = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[591])))
	db = Fn1974(m, b+56, b+928, qn, qo, qp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[592]))) = db
	if db == 0 {
		goto a
	}
	aB = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = qq
	qr = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = qr
	s5 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[593])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s5
	qs = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[30])))
	qt = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[594])))
	qu = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[595])))
	dc = Fn1974(m, b+48, b+928, qs, qt, qu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[596]))) = dc
	if dc == 0 {
		goto a
	}
	aC = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = qv
	qw = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = qw
	s6 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[597])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s6
	qx = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[30])))
	qy = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[598])))
	qz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[599])))
	dd = Fn1974(m, b+40, b+928, qx, qy, qz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[600]))) = dd
	if dd == 0 {
		goto a
	}
	aD = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = qA
	qB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = qB
	s7 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[601])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s7
	qC = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[30])))
	qD = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[602])))
	qE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[603])))
	de = Fn1974(m, b+32, b+928, qC, qD, qE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[604]))) = de
	if de == 0 {
		goto a
	}
	n = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = qF
	qG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = qG
	qH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = qH
	qI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = qI
	qJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = qJ
	qK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = qM
	qN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = qN
	qO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[610])))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = qO
	qP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = qP
	qQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = qQ
	s8 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[611])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s8
	qR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	qS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[612])))
	qT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[613])))
	df = Fn1974(m, b+24, b+928, qR, qS, qT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[614]))) = df
	if df == 0 {
		goto a
	}
	aE = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[615])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = qV
	s9 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[616])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s9
	qW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[30])))
	qX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[617])))
	qY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[618])))
	dg = Fn1974(m, b+16, b+928, qW, qX, qY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[619]))) = dg
	if dg == 0 {
		goto a
	}
	bg = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = qZ
	ta = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[620])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ta
	q0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[30])))
	q1 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[621])))
	q2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[370])))
	dh = Fn1974(m, b+8, b+928, q0, q1, q2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[622]))) = dh
	if dh == 0 {
		goto a
	}
	aF = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = q3
	q4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[615])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = q4
	tb = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[623])))
	*(*int64)(unsafe.Add(a, uint32(b))) = tb
	q5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[30])))
	q6 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[624])))
	q7 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[625])))
	di = Fn1974(m, b, b+928, q5, q6, q7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[626]))) = di
	if di == 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		bh = 0
		goto b
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	bj = 0
	if dk == bj {
		dn = bj
		goto c
	}
	bh = bj
b:
	m.G0 = b + 1072
	return bh
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bh = dn
	goto b
a:
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		bh = bl
		goto b
	}
	bk = -1
	dm = dl + bk
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	if dm != 0 {
		bh = bk
		goto b
	}
	dn = bk
	goto c
}
func Fn8294(m *base.Module, l0 int32) int32 {
	a := m.M
	var mH, b, ef, eg, mI, c3, mJ, a8, eh, ei, mK, mL, mM, ej, ai, mN int32
	var mO, c4, c5, ek, el, em, en, a9, a1, eo, ep, eq, c, er, es, et int32
	var eu, aI, d, e, mP, mQ, mR, ev, mS, ew, ex, ey, c6, w, ez, mT int32
	var eA, mU, mV, mW, mX, ba, c7, eB, eC, mY, eD, mZ, m0, m1, m2, m3 int32
	var eE, m4, eF, m5, bb, eG, m6, eH, ck, eI, eJ, c8, aJ, eK, m7, c9 int32
	var m8, bc, eL, eM, m9, na, nb, eN, aK, eO, eP, eQ, eR, eS, eT, eU int32
	var aL, eV, nc, da, nd, bd, eW, eX, ne, nf, ng, eY, aM, eZ, e0, e1 int32
	var e2, e3, e4, e5, nh, db, ni, be, e6, e7, nj, nk, nl, e8, e9, x int32
	var fa, nm, fb, nn, no, np, nq, bf, dc, fc, fd, nr, fe, ns, nt, nu int32
	var nv, nw, ff, nx, fg, ny, bg, fh, nz, fi, nA, fj, fk, cl, y, nB int32
	var fl, nC, nD, nE, nF, bh, dd, fm, fn, nG, fo, nH, nI, nJ, nK, nL int32
	var fp, nM, fq, nN, bi, fr, nO, fs, cm, ft, fu, nP, nQ, av, nR, fv int32
	var nS, fw, nT, nU, W, fx, fy, fz, nV, cn, fA, nW, nX, aw, fB, nY int32
	var nZ, fC, n0, n1, n2, n3, n4, n5, de, df, fD, fE, fF, fG, fH, dg int32
	var fI, bj, bk, fJ, fK, fL, fM, co, fN, fO, fP, fQ, n6, dh, n7, bl int32
	var fR, fS, n8, n9, oa, fT, X, ob, oc, fU, cp, fV, od, fW, oe, of int32
	var og, di, cq, fX, fY, fZ, f0, f1, oh, dj, oi, bm, f2, f3, oj, ok int32
	var ol, f4, ae, f5, f6, f7, om, on, oo, op, oq, or, os, bn, f8, ot int32
	var ou, dk, dl, f9, ga, gb, gc, gd, a2, bo, ge, s, gf, gg, gh, gi int32
	var gj, gk, gl, ov, ow, gm, gn, cr, gp, ox, gq, dm, gr, gs, bp, oy int32
	var oz, oA, oB, dn, gt, gu, gv, oC, oD, oE, cs, gw, do, gx, gy, dp int32
	var gz, bq, br, gA, gB, R, gC, gD, gE, oF, dq, aN, bs, oG, oH, gF int32
	var gG, gH, gI, gJ, a3, Y, gK, gL, gM, gN, oI, oJ, gO, ct, gP, oK int32
	var oL, oM, oN, gQ, cu, gR, gS, q, n, oO, oP, oQ, oR, gT, gU, dr int32
	var z, gV, oS, gW, oT, oU, oV, oW, bt, ds, gX, gY, oX, gZ, oY, oZ int32
	var o0, o1, o2, g0, o3, g1, o4, bu, g2, o5, g3, cv, g4, g5, g6, o6 int32
	var dt, o7, bv, g7, g8, o8, o9, pa, g9, Z, pb, pc, ha, cw, hb, pd int32
	var hc, pe, pf, pg, du, cx, hd, he, hf, hg, hh, hi, hj, ph, pi, pj int32
	var pk, pl, pm, pn, p, hk, hl, po, pp, pq, pr, hm, hn, ho, aO, hp int32
	var ps, dv, pt, bw, hq, hr, pu, pv, pw, hs, aP, ht, hu, hv, hw, hx int32
	var hy, hz, px, dw, py, bx, hA, hB, pz, pA, pB, hC, aj, pC, pD, dx int32
	var dy, hD, hE, hF, hG, by, hH, a4, hI, t, hJ, hK, hL, hM, hN, pE int32
	var pF, hO, hP, cy, hQ, pG, hR, dz, hS, hT, bz, pH, pI, pJ, pK, dA int32
	var hU, hV, hW, pL, pM, pN, cz, hX, dB, hY, hZ, h0, dC, bA, bB, h1 int32
	var h2, S, h3, h4, pO, dD, ax, bC, h5, pP, pQ, h6, h7, h8, h9, ia int32
	var aa, a5, ib, ic, id, ie, pR, pS, ig, cA, ih, pT, pU, pV, pW, ii int32
	var cB, ij, ik, o, r, pX, pY, pZ, p0, il, im, in, A, io, p1, ip int32
	var p2, p3, p4, p5, bD, dE, iq, ir, p6, is, p7, p8, p9, qa, qb, it int32
	var qc, iu, qd, bE, iv, qe, iw, cC, ix, iy, iz, qf, dF, qg, bF, iA int32
	var iB, qh, qi, qj, iC, ab, qk, ql, iD, cD, iE, qm, iF, qn, qo, qp int32
	var dG, cE, iG, iH, iI, iJ, iK, qq, dH, qr, bG, iL, iM, qs, qt, qu int32
	var iN, af, iO, iP, iQ, qv, qw, qx, qy, qz, qA, qB, bH, iR, qC, qD int32
	var dI, dJ, iS, iT, iU, iV, a6, iW, bI, iX, u, iY, iZ, i0, i1, i2 int32
	var i3, i4, qE, qF, i5, i6, cF, i7, qG, i8, dK, i9, ja, bJ, qH, qI int32
	var qJ, qK, dL, jb, jc, jd, qL, qM, qN, cG, je, dM, jf, jg, jh, dN int32
	var bK, bL, ji, jj, T, jk, jl, qO, dO, ay, bM, jm, qP, qQ, jn, jo int32
	var jp, jq, jr, J, ak, js, jt, ju, jv, qR, qS, jw, cH, jx, qT, qU int32
	var qV, qW, jy, cI, jz, jA, jB, jC, jD, jE, dP, qX, jF, jG, qY, qZ int32
	var q0, jH, jI, jJ, jK, jL, jM, q1, jN, jO, q2, q3, q4, cJ, cK, cL int32
	var cM, cN, aQ, aR, aS, aT, aU, jP, jQ, jR, jS, jT, jU, jV, jW, dQ int32
	var dR, k, l, q5, q6, q7, q8, jX, jY, q9, ra, az, rb, jZ, rc, j0 int32
	var rd, re, al, j1, j2, j3, rf, rg, dS, dT, j4, j5, j6, j7, bN, j8 int32
	var dU, j9, rh, ri, bO, ka, kb, cO, kc, kd, ke, dV, B, rj, kf, rk int32
	var rl, rm, rn, bP, dW, kg, kh, ro, ki, rp, rq, rr, rs, rt, kj, ru int32
	var kk, rv, bQ, kl, km, rw, kn, cP, ko, kp, rx, ry, aA, rz, kq, rA int32
	var kr, rB, rC, ac, ks, kt, rD, cQ, ku, dX, rE, rF, aB, kv, kw, rG int32
	var rH, kx, rI, rJ, rK, rL, rM, rN, dY, dZ, ky, kz, kA, kB, kC, d0 int32
	var bR, kD, bS, kE, kF, kG, kH, cR, kI, kJ, kK, kL, rO, d1, rP, bT int32
	var kM, kN, rQ, rR, rS, kO, U, rT, kP, rU, kQ, d2, rV, rW, d3, kR int32
	var rX, rY, rZ, r0, kS, kT, ag, kU, kV, r1, r2, kW, cS, kX, r3, kY int32
	var r4, r5, r6, d4, cT, kZ, k0, k1, k2, k3, k4, k5, r7, r8, r9, sa int32
	var sb, sc, sd, d5, cU, k6, k7, k8, am, an, ao, k9, la, lb, se, lc int32
	var ld, sf, sg, sh, le, cV, lf, lg, lh, si, d6, sj, bU, li, lj, sk int32
	var sl, sm, lk, ad, sn, so, ll, cW, lm, sp, ln, sq, sr, ss, d7, cX int32
	var lo, lp, lq, lr, ls, lt, lu, st, su, sv, sw, sx, sy, sz, cY, lv int32
	var lw, lx, ap, sA, sB, d8, d9, ly, lz, lA, lB, lC, bV, a7, lD, v int32
	var lE, lF, lG, lH, lI, sC, sD, lJ, lK, cZ, lL, sE, lM, ea, lN, lO int32
	var bW, sF, sG, sH, sI, eb, lP, lQ, lR, lS, lT, lU, sJ, sK, sL, c0 int32
	var lV, ec, lW, ed, lX, lY, bX, bY, lZ, l1, V, l2, l3, l4, sM, ee int32
	var aV, bZ, sN, sO, l5, l6, l7, l8, l9, ah, C, ma, mb, mc, md, sP int32
	var sQ, me, c1, mf, sR, sS, sT, sU, mg, c2, mh, mi, mj, mk, ml, sV int32
	var mm, mn, sW, sX, sY, mo, D, E, F, G, H, I, b0, b1, b2, b3 int32
	var b4, b5, b6, mp, mq, aC, aD, aE, aF, aG, aH, K, L, N, O, P int32
	var Q, mr, ms, aW, aX, aY, aZ, a0, aq, ar, as, at, au, mt, mu, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, mv, mw, mx, f, g, h, i int32
	var j, my, ch, mz, mA, ci, cj, mB, mC, mD, mE, mF, mG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n3, oq, oB, oE, pl, pK, pN, qz, qK, qN, q0, q4, rL, sb, sh, sx
	_, _, _ = sI, sL, sY
	mH = m.G0
	b = mH - 304
	m.G0 = b
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ef {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ef + 1
co:
	eg = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[627])))
	c3 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[628])))
	mJ = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mI, c3, mJ)
	a = m.M
	if a8 == 0 {
		goto cp
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eh {
		ai = a8
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eh + 1
	ai = a8
Z:
	mN = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	mO = m.G43
	if mN == mO {
		goto cq
	}
	a9 = ai
	a1 = 0
	eo = b + 300
	ep = -2147483648
cr:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a1
	c = Fn7958(m, a9, eo, ep)
	a = m.M
	if a1 == eq {
		goto D
	}
	er = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < er {
		goto D
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = es
	if es != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
D:
	et = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aa:
	if c == 0 {
		goto E
	}
	aI = b + 300
	d = l0
	e = 0
d:
	mP = m.G5
	mQ = m.G30
	mR = m.G31
	ev = base.B2i32(d == mR) | (base.B2i32(d == mQ) | base.B2i32(d == mP))
	if ev != 1 {
		goto cs
	}
	mS = m.G31
	ex = base.B2i32(d == mS)
ct:
	if ex == 0 {
		goto ab
	}
	ey = 1710
	c6 = 0
	w = Fn8133(m, d, c6, c6)
	a = m.M
	if w == c6 {
		f = d
		g = b
		h = c
		i = e
		j = ey
		goto a
	}
	ez = 1
	mT = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[629])))
	if w == eA {
		ck = ez
		goto F
	}
	mU = m.G5
	if w == mU {
		goto ac
	}
	mV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	mW = m.G17
	if mV != mW {
		goto cu
	}
	mX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if mX != 1 {
		goto ac
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c7 = ba & 32
	eB = int32(uint32(ba)>>2) & 7
	if eB == 1 {
		goto cv
	}
	if eB != 2 {
		goto cw
	}
	if c7 == 0 {
		goto cx
	}
	if ba&64 != 0 {
		goto cy
	}
	eC = 28
cz:
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(w+eC))))
	bb = mY
l:
	if bb == 44 {
		ck = ez
		goto F
	}
ac:
	ck = 0
F:
	eI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eI {
		goto ad
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eJ
	if eJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	if ck != 0 {
		goto ae
	}
	c8 = 0
	aJ = Fn8133(m, d, c8, c8)
	a = m.M
	if aJ == c8 {
		f = d
		g = b
		h = c
		i = e
		j = ey
		goto a
	}
	eK = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[627])))
	c9 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[630])))
	m8 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, m7, c9, m8)
	a = m.M
	if bc == 0 {
		goto cA
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eL {
		aK = bc
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eL + 1
	aK = bc
af:
	eO = 0
	eP = m.Env.PySequence_Contains(m, aK, aJ)
	a = m.M
	if eO <= eP {
		goto cB
	}
	D = d
	E = aJ
	F = aK
	G = eO
	H = e
	I = 1710
b:
	b0 = D
	b1 = E
	b2 = F
	b3 = G
	b4 = H
	b5 = I
	b6 = 0
ag:
	mp = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < mp {
		aC = b0
		aD = b2
		aE = b3
		aF = b4
		aG = b5
		aH = b6
		goto g
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = mq
	if mq != 0 {
		aC = b0
		aD = b2
		aE = b3
		aF = b4
		aG = b5
		aH = b6
		goto g
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	aC = b0
	aD = b2
	aE = b3
	aF = b4
	aG = b5
	aH = b6
g:
	if aE == 0 {
		aW = aC
		aX = aD
		aY = aF
		aZ = aG
		a0 = aH
		goto i
	}
	K = aC
	L = aD
	N = aE
	O = aF
	P = aG
	Q = aH
c:
	mr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < mr {
		aW = K
		aX = L
		aY = O
		aZ = P
		a0 = Q
		goto i
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ms
	if ms != 0 {
		aW = K
		aX = L
		aY = O
		aZ = P
		a0 = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aW = K
	aX = L
	aY = O
	aZ = P
	a0 = Q
i:
	if aX == 0 {
		b7 = aW
		b8 = aY
		b9 = aZ
		ca = a0
		goto G
	}
	aq = aW
	ar = aX
	as = aY
	at = aZ
	au = a0
h:
	mt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mt {
		b7 = aq
		b8 = as
		b9 = at
		ca = au
		goto G
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mu
	if mu != 0 {
		b7 = aq
		b8 = as
		b9 = at
		ca = au
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	b7 = aq
	b8 = as
	b9 = at
	ca = au
G:
	if ca == 0 {
		f = b7
		g = b
		h = c
		i = b8
		j = b9
		goto a
	}
	cb = b7
	cc = b
	cd = c
	ce = b8
	cf = b9
	cg = ca
ah:
	mv = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mv {
		f = cb
		g = cc
		h = cd
		i = ce
		j = cf
		goto a
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = mw
	if mw != 0 {
		f = cb
		g = cc
		h = cd
		i = ce
		j = cf
		goto a
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	f = cb
	g = cc
	h = cd
	i = ce
	j = cf
a:
	my = m.G1
	Fn7966(m, my+58055, j, my+1698)
	a = m.M
	ch = f
	mz = g
	mA = 0
	ci = h
	cj = i
cC:
	if ci == 0 {
		goto H
	}
	mB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mB {
		goto H
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = mC
	if mC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
H:
	if cj == 0 {
		goto I
	}
	mD = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mD {
		goto I
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = mE
	if mE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
I:
	if ch == 0 {
		goto J
	}
	mF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mF {
		goto J
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mG
	if mG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
J:
	m.G0 = mz + 304
	return mA
E:
	mx = 0
	f = l0
	g = b
	h = mx
	i = mx
	j = 1709
	goto a
cp:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto cD
	}
	mK = m.G11
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_GivenExceptionMatches(m, ei, mL)
	a = m.M
	if mM == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	ej = Fn7969(m, c3)
	a = m.M
	if ej == 0 {
		goto E
	}
	ai = ej
	goto Z
cq:
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ek {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ek + 1
cE:
	el = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < el {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = el + 1
cF:
	em = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < em {
		goto ai
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = en
	if en != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ai:
	a9 = c4
	a1 = c5
	eo = b + 296
	ep = 1
	goto cr
aj:
	mo = 0
	D = d
	E = aJ
	F = mo
	G = mo
	H = e
	I = 1710
	goto b
ak:
	aq = d
	ar = aL
	as = e
	at = 1711
	au = 0
	goto h
al:
	mk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mk {
		goto am
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ml
	if ml != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
am:
	sV = Fn8220(m)
	a = m.M
	if sV != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mj
	mm = m.G1
	if aV != 0 {
		goto cH
	}
	mn = 24710
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mm + mn
	sW = m.G25
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_Format(m, sX, mm+49421, b+272)
	a = m.M
cG:
	aC = d
	aD = 0
	aE = aV
	aF = e
	aG = 1712
	aH = 0
	goto g
cJ:
	f = ah
	g = b
	h = c
	i = C
	j = 1713
	goto a
cs:
	ew = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ew {
		ex = ew
		goto ct
	}
	f = d
	g = b
	h = c
	i = e
	j = 1710
	goto a
j:
	if e == 0 {
		goto K
	}
	ma = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ma {
		goto K
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mb
	if mb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	mc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mc {
		goto an
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = md
	if md != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	sP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sQ = m.G20
	if sP != sQ {
		goto cK
	}
	me = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if me <= c1 {
		goto ao
	}
	if c1 <= me>>1 {
		goto ao
	}
	mf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mf {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = mf + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c1 + 1
	sR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sR+c1<<2))) = C
	d = ah
	e = C
	goto d
ap:
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
	ah = l8
	C = l9
	goto j
cM:
	l3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < l3 {
		goto aq
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = l4
	if l4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	sM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(sM)+112))
	aV = m.T0[ee].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if aV != 0 {
		goto cN
	}
	mj = 0
	goto al
ar:
	l2 = 0
	D = d
	E = v
	F = l2
	G = l2
	H = e
	I = 1712
	goto b
cO:
	V = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if V != 0 {
		goto cM
	}
	goto ar
L:
	lZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lZ {
		ah = bX
		C = bY
		goto j
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = l1
	if l1 == 0 {
		l7 = v
		l8 = bX
		l9 = bY
		goto ap
	}
	ah = bX
	C = bY
	goto j
as:
	*(*int32)(unsafe.Add(a, uint32(ed))) = lY + 1
	bX = ed
	bY = lX
	goto L
cP:
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	lV = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lV {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = lV + 1
cQ:
	ec = *(*int32)(unsafe.Add(a, uint32(v)+20))
	lW = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741824 <= lW {
		bX = ec
		bY = c0
		goto L
	}
	ed = ec
	lX = c0
	lY = lW
	goto as
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bW
	lT = m.G1
	if bW == 1 {
		goto cS
	}
	lU = 24710
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lT + lU
	sJ = m.G25
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sL = m.Env.PyErr_Format(m, sK, lT+49421, b+256)
	a = m.M
	D = d
	E = v
	F = 0
	G = eb
	H = e
	I = lP
	goto b
at:
	D = d
	E = lQ
	F = 0
	G = lR
	H = e
	I = lS
	goto b
M:
	sA = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	sB = m.G43
	if sA == sB {
		goto cU
	}
	lC = -2147483647
	bV = ap
	a7 = 0
	lD = aI
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a7
	v = Fn7958(m, bV, lD, lC)
	a = m.M
	if a7 == 0 {
		goto N
	}
	lE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lE {
		goto N
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lF
	if lF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
N:
	lG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lG {
		goto au
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lH
	if lH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
au:
	if v != 0 {
		goto cW
	}
	f = d
	g = b
	h = c
	i = e
	j = 1712
	goto a
m:
	lf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lf {
		goto av
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lg
	if lg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	if cV == 0 {
		goto d
	}
	lh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[627])))
	d6 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[631])))
	sj = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, si, d6, sj)
	a = m.M
	if bU == 0 {
		goto cX
	}
	li = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < li {
		ad = bU
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = li + 1
	ad = bU
aw:
	sn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	so = m.G20
	if sn != so {
		goto cY
	}
	ll = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ll <= cW {
		goto ax
	}
	if cW <= ll>>1 {
		goto ax
	}
	lm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lm {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = lm + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cW + 1
	sp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sp+cW<<2))) = ad
n:
	lq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lq {
		goto ay
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lr
	if lr != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	ls = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+56))
	if lt == 0 {
		goto c0
	}
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+4))
	if lu != 0 {
		goto c1
	}
c0:
	st = *(*int32)(unsafe.Add(a, uint32(ls)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = st
	su = m.G1
	sv = m.G10
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = m.Env.PyErr_Format(m, sw, su+67404, b+288)
	a = m.M
c2:
	f = d
	g = b
	h = c
	i = e
	j = 1716
	goto a
ab:
	if ev == 0 {
		goto c3
	}
	nA = m.G31
	fk = base.B2i32(d == nA)
c4:
	if fk == 0 {
		goto az
	}
	cl = 0
	y = Fn8133(m, d, cl, cl)
	a = m.M
	if y != 0 {
		goto c5
	}
	f = d
	g = b
	h = c
	i = e
	j = 1717
	goto a
cu:
	eG = 0
	m6 = m.Env.PyObject_RichCompare(m, w, eA, int32(2))
	a = m.M
	eH = Fn8148(m, m6)
	a = m.M
	if eG <= eH {
		ck = eH
		goto F
	}
	D = d
	E = w
	F = 0
	G = eG
	H = e
	I = 1710
	goto b
cw:
	if c7 == 0 {
		goto c6
	}
	if ba&64 != 0 {
		goto c7
	}
	eE = 28
c8:
	eF = w + eE
c9:
	m5 = *(*int32)(unsafe.Add(a, uint32(eF)))
	bb = m5
	goto l
cx:
	m2 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(m2))))
	bb = m3
	goto l
cv:
	if c7 == 0 {
		goto da
	}
	if ba&64 != 0 {
		goto db
	}
	eD = 28
dc:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(w+eD))))
	bb = mZ
	goto l
cy:
	eC = 20
	goto cz
da:
	m0 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(m0))))
	bb = m1
	goto l
db:
	eD = 20
	goto dc
c6:
	m4 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	eF = m4
	goto c9
c7:
	eE = 20
	goto c8
ae:
	eU = 0
	aL = Fn8133(m, d, eU, eU)
	a = m.M
	if aL != 0 {
		goto dd
	}
	f = d
	g = b
	h = c
	i = e
	j = 1711
	goto a
cA:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto de
	}
	m9 = m.G11
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, eM, na)
	a = m.M
	if nb == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	eN = Fn7969(m, c9)
	a = m.M
	if eN == 0 {
		goto aj
	}
	aK = eN
	goto af
cB:
	eQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eQ {
		goto aA
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eR
	if eR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aA:
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eS {
		goto aB
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eT
	if eT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aB:
	if eP != 1 {
		goto ab
	}
	goto ae
dd:
	eV = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[627])))
	da = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[630])))
	nd = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, nc, da, nd)
	a = m.M
	if bd == 0 {
		goto df
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eW {
		aM = bd
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eW + 1
	aM = bd
aC:
	eZ = 0
	e0 = m.Env.PySequence_Contains(m, aM, aL)
	a = m.M
	if eZ <= e0 {
		goto dg
	}
	D = d
	E = aM
	F = aL
	G = eZ
	H = e
	I = 1711
	goto b
df:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto dh
	}
	ne = m.G11
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.Env.PyErr_GivenExceptionMatches(m, eX, nf)
	a = m.M
	if ng == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	eY = Fn7969(m, da)
	a = m.M
	if eY == 0 {
		goto ak
	}
	aM = eY
	goto aC
dg:
	e1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e1 {
		goto aD
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e2
	if e2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aD:
	e3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e3 {
		goto aE
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e4
	if e4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aE:
	if e0 != 1 {
		goto di
	}
	e5 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[627])))
	db = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[632])))
	ni = *(*int32)(unsafe.Add(a, uint32(db)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, nh, db, ni)
	a = m.M
	if be == 0 {
		goto dj
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e6 {
		ap = be
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = e6 + 1
	ap = be
	goto M
di:
	e9 = 0
	x = Fn8133(m, d, e9, e9)
	a = m.M
	if x != 0 {
		goto dk
	}
	f = d
	g = b
	h = c
	i = e
	j = 1714
	goto a
dj:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto aF
	}
	nj = m.G11
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_GivenExceptionMatches(m, e7, nk)
	a = m.M
	if nl != 0 {
		goto dl
	}
	f = d
	g = b
	h = c
	i = e
	j = 1712
	goto a
aF:
	e8 = Fn7969(m, db)
	a = m.M
	if e8 != 0 {
		ap = e8
		goto M
	}
	f = d
	g = b
	h = c
	i = e
	j = 1712
	goto a
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
dk:
	fa = 1
	nm = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[629])))
	if x == fb {
		cV = fa
		goto m
	}
	nn = m.G5
	if x == nn {
		goto aG
	}
	no = *(*int32)(unsafe.Add(a, uint32(x)+4))
	np = m.G17
	if no != np {
		goto dm
	}
	nq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if nq != 1 {
		goto aG
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dc = bf & 32
	fc = int32(uint32(bf)>>2) & 7
	if fc == 1 {
		goto dn
	}
	if fc != 2 {
		goto do
	}
	if dc == 0 {
		goto dp
	}
	if bf&64 != 0 {
		goto dq
	}
	fd = 28
dr:
	nr = int32(*(*uint16)(unsafe.Add(a, uint32(x+fd))))
	bg = nr
o:
	if bg == 44 {
		cV = fa
		goto m
	}
aG:
	cV = 0
	goto m
dm:
	fh = 0
	nz = m.Env.PyObject_RichCompare(m, x, fb, int32(2))
	a = m.M
	fi = Fn8148(m, nz)
	a = m.M
	if fh <= fi {
		cV = fi
		goto m
	}
	D = d
	E = x
	F = 0
	G = fh
	H = e
	I = 1714
	goto b
do:
	if dc == 0 {
		goto ds
	}
	if bf&64 != 0 {
		goto dt
	}
	ff = 28
du:
	fg = x + ff
dv:
	ny = *(*int32)(unsafe.Add(a, uint32(fg)))
	bg = ny
	goto o
dp:
	nv = *(*int32)(unsafe.Add(a, uint32(x)+28))
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(nv))))
	bg = nw
	goto o
dn:
	if dc == 0 {
		goto dw
	}
	if bf&64 != 0 {
		goto dx
	}
	fe = 28
dy:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(x+fe))))
	bg = ns
	goto o
dq:
	fd = 20
	goto dr
dw:
	nt = *(*int32)(unsafe.Add(a, uint32(x)+28))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(nt))))
	bg = nu
	goto o
dx:
	fe = 20
	goto dy
ds:
	nx = *(*int32)(unsafe.Add(a, uint32(x)+28))
	fg = nx
	goto dv
dt:
	ff = 20
	goto du
c3:
	fj = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= fj {
		fk = fj
		goto c4
	}
	f = d
	g = b
	h = c
	i = e
	j = 1717
	goto a
dz:
	fQ = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[627])))
	dh = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[633])))
	n7 = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, n6, dh, n7)
	a = m.M
	if bl == 0 {
		goto dA
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fR {
		X = bl
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fR + 1
	X = bl
aH:
	ob = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oc = m.G20
	if ob != oc {
		goto dB
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fU <= cp {
		goto aI
	}
	if cp <= fU>>1 {
		goto aI
	}
	fV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fV {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = fV + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp + 1
	od = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(od+cp<<2))) = X
p:
	fZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fZ {
		goto aJ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f0
	if f0 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	f1 = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[627])))
	dj = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[634])))
	oi = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, oh, dj, oi)
	a = m.M
	if bm == 0 {
		goto dD
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < f2 {
		ae = bm
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = f2 + 1
	ae = bm
aK:
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+56))
	if f6 == 0 {
		goto dE
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	if f7 != 0 {
		goto dF
	}
dE:
	om = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = om
	on = m.G1
	oo = m.G10
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, on+67404, b+16)
	a = m.M
dG:
	f8 = 0
	K = d
	L = f8
	N = ae
	O = e
	P = 1721
	Q = f8
	goto c
az:
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[635])))
	av = Fn7955(m, nQ)
	a = m.M
	if av != 0 {
		goto dH
	}
	f = d
	g = b
	h = c
	i = e
	j = 1718
	goto a
c5:
	nB = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[636])))
	if y == fl {
		cm = cl
		goto O
	}
	nC = m.G5
	if y == nC {
		goto aL
	}
	nD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	nE = m.G17
	if nD != nE {
		goto dI
	}
	nF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if nF != 1 {
		goto aL
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dd = bh & 32
	fm = int32(uint32(bh)>>2) & 7
	if fm == 1 {
		goto dJ
	}
	if fm != 2 {
		goto dK
	}
	if dd == 0 {
		goto dL
	}
	if bh&64 != 0 {
		goto dM
	}
	fn = 28
dN:
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(y+fn))))
	bi = nG
q:
	if bi == 64 {
		cm = cl
		goto O
	}
aL:
	cm = 1
O:
	ft = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ft {
		goto aM
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fu
	if fu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aM:
	if cm == 0 {
		goto dz
	}
	goto az
dI:
	fr = 0
	nO = m.Env.PyObject_RichCompare(m, y, fl, int32(3))
	a = m.M
	fs = Fn8148(m, nO)
	a = m.M
	if fr <= fs {
		cm = fs
		goto O
	}
	D = d
	E = y
	F = 0
	G = fr
	H = e
	I = 1717
	goto b
dK:
	if dd == 0 {
		goto dO
	}
	if bh&64 != 0 {
		goto dP
	}
	fp = 28
dQ:
	fq = y + fp
dR:
	nN = *(*int32)(unsafe.Add(a, uint32(fq)))
	bi = nN
	goto q
dL:
	nK = *(*int32)(unsafe.Add(a, uint32(y)+28))
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(nK))))
	bi = nL
	goto q
dJ:
	if dd == 0 {
		goto dS
	}
	if bh&64 != 0 {
		goto dT
	}
	fo = 28
dU:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(y+fo))))
	bi = nH
	goto q
dM:
	fn = 20
	goto dN
dS:
	nI = *(*int32)(unsafe.Add(a, uint32(y)+28))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(nI))))
	bi = nJ
	goto q
dT:
	fo = 20
	goto dU
dO:
	nM = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fq = nM
	goto dR
dP:
	fp = 20
	goto dQ
dH:
	nR = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[637])))
	nS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if fw == 0 {
		goto dV
	}
	nT = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, av, fv)
	a = m.M
	W = nT
dW:
	if W != 0 {
		goto dX
	}
	fx = 0
	K = d
	L = fx
	N = av
	O = e
	P = 1718
	Q = fx
	goto c
dV:
	nU = m.Env.PyObject_GetAttr(m, av, fv)
	a = m.M
	W = nU
	goto dW
dX:
	fy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fy {
		goto aN
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fz
	if fz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aN:
	nV = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[638])))
	fA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fA {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fA + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cn
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[639])))
	aw = m.Env.PyObject_VectorcallMethod(m, nX, b+296, int32(-2147483646), int32(0))
	a = m.M
	Fn7932(m, cn)
	a = m.M
	if aw == 0 {
		cb = d
		cc = b
		cd = c
		ce = e
		cf = 1719
		cg = W
		goto ah
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	nY = m.G17
	if fB == nY {
		goto dZ
	}
	nZ = m.G5
	if aw != nZ {
		fC = m.G1
		n0 = *(*int32)(unsafe.Add(a, uint32(fB)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = fC + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = n0
		n1 = m.G10
		n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
		n3 = m.Env.PyErr_Format(m, n2, fC+24481, b)
		a = m.M
		aC = d
		aD = 0
		aE = aw
		aF = e
		aG = 1719
		aH = W
		goto g
	}
dZ:
	n4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	n5 = m.G43
	if n4 == n5 {
		goto d0
	}
	fH = -2147483647
	dg = 0
	fI = aI
	bj = W
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aw
	bk = Fn7958(m, bj, fI, fH)
	a = m.M
	Fn7932(m, dg)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fJ {
		goto aO
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fK
	if fK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aO:
	fL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fL {
		goto aP
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fM
	if fM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aP:
	co = 1718
	if bk == 0 {
		f = d
		g = b
		h = c
		i = e
		j = co
		goto a
	}
	fN = 0
	Fn8001(m, bk, fN, fN)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fO {
		f = d
		g = b
		h = c
		i = e
		j = co
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fP
	if fP != 0 {
		f = d
		g = b
		h = c
		i = e
		j = co
		goto a
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	f = d
	g = b
	h = c
	i = e
	j = co
	goto a
d0:
	de = *(*int32)(unsafe.Add(a, uint32(W)+8))
	df = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fD {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fD + 1
d2:
	fE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fE {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = fE + 1
d3:
	fF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fF {
		goto aQ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fG
	if fG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aQ:
	fH = 2
	dg = df
	fI = b + 296
	bj = de
	goto d1
dA:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto aR
	}
	n8 = m.G11
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, fS, n9)
	a = m.M
	if oa != 0 {
		goto d4
	}
	f = d
	g = b
	h = c
	i = e
	j = 1720
	goto a
aR:
	fT = Fn7969(m, dh)
	a = m.M
	if fT != 0 {
		X = fT
		goto aH
	}
	f = d
	g = b
	h = c
	i = e
	j = 1720
	goto a
d4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
aS:
	D = d
	E = X
	F = 0
	G = le
	H = e
	I = 1720
	goto b
dB:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	di = 0
	cq = m.Env.PyObject_VectorcallMethod(m, og, b+296, int32(-2147483646), di)
	a = m.M
	if cq == di {
		le = di
		goto aS
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fX {
		goto p
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = fY
	if fY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	goto p
aI:
	fW = 0
	oe = m.Env.PyList_Append(m, c, X)
	a = m.M
	if fW <= oe {
		goto p
	}
	le = fW
	goto aS
dD:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto aT
	}
	oj = m.G11
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_GivenExceptionMatches(m, f3, ok)
	a = m.M
	if ol != 0 {
		goto d5
	}
	f = d
	g = b
	h = c
	i = e
	j = 1721
	goto a
aT:
	f4 = Fn7969(m, dj)
	a = m.M
	if f4 != 0 {
		ae = f4
		goto aK
	}
	f = d
	g = b
	h = c
	i = e
	j = 1721
	goto a
d5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
d6:
	ot = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ou = m.G43
	if ot == ou {
		goto d7
	}
	gd = -2147483647
	a2 = 0
	bo = ae
	ge = aI
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a2
	s = Fn7958(m, bo, ge, gd)
	a = m.M
	if a2 == 0 {
		goto P
	}
	gf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gf {
		goto P
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gg
	if gg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
P:
	gh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gh {
		goto aU
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gi
	if gi != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aU:
	gj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gj {
		goto aV
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gk
	if gk != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aV:
	if s != 0 {
		goto d9
	}
	f = d
	g = b
	h = c
	i = e
	j = 1721
	goto a
dF:
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[641])))
	bn = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, d, os)
	a = m.M
	if bn != 0 {
		goto d6
	}
	goto dG
d7:
	dk = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < f9 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = f9 + 1
ea:
	ga = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ga {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = ga + 1
eb:
	gb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gb {
		goto aW
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gc
	if gc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aW:
	gd = 2
	a2 = dl
	bo = dk
	ge = b + 296
	goto d8
d9:
	gl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ov = m.G21
	if gl == ov {
		goto ec
	}
	ow = m.G20
	if gl != ow {
		goto ed
	}
	gm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gm != 2 {
		bp = gm
		goto aX
	}
	gn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gp {
		gq = gn
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gp + 1
	ox = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gq = ox
ee:
	dm = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(dm)))
	if gr <= 1073741823 {
		gy = gr
		dp = dm
		gz = cr
		goto aY
	}
	bq = dm
	br = cr
aZ:
	gA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gA {
		a3 = bq
		Y = br
		goto r
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gB
	if gB == 0 {
		gH = s
		gI = bq
		gJ = br
		goto a0
	}
	a3 = bq
	Y = br
r:
	if e == 0 {
		goto Q
	}
	gK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gK {
		goto Q
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gL
	if gL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	gM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gM {
		goto a1
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gN
	if gN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	oI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oJ = m.G20
	if oI != oJ {
		goto ef
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gO <= ct {
		goto a2
	}
	if ct <= gO>>1 {
		goto a2
	}
	gP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gP {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gP + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ct + 1
	oK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oK+ct<<2))) = Y
s:
	q = a3
	n = Y
k:
	oO = m.G31
	if q == oO {
		goto a3
	}
	oP = m.G30
	if q == oP {
		goto a3
	}
	oQ = m.G5
	if q != oQ {
		goto eh
	}
a3:
	oR = m.G31
	gU = base.B2i32(q == oR)
ei:
	if gU == 0 {
		dQ = q
		dR = n
		goto R
	}
	dr = 0
	z = Fn8133(m, q, dr, dr)
	a = m.M
	if z == dr {
		goto a4
	}
	gV = 1
	oS = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[629])))
	if z == gW {
		cv = gV
		goto S
	}
	oT = m.G5
	if z == oT {
		goto a5
	}
	oU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	oV = m.G17
	if oU != oV {
		goto ej
	}
	oW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if oW != 1 {
		goto a5
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ds = bt & 32
	gX = int32(uint32(bt)>>2) & 7
	if gX == 1 {
		goto ek
	}
	if gX != 2 {
		goto el
	}
	if ds == 0 {
		goto em
	}
	if bt&64 != 0 {
		goto en
	}
	gY = 28
eo:
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(z+gY))))
	bu = oX
t:
	if bu == 44 {
		cv = gV
		goto S
	}
a5:
	cv = 0
S:
	g4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g4 {
		goto a6
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g5
	if g5 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a6:
	if cv == 0 {
		dQ = q
		dR = n
		goto R
	}
	g6 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[627])))
	dt = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[631])))
	o7 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, o6, dt, o7)
	a = m.M
	if bv == 0 {
		goto ep
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < g7 {
		Z = bv
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = g7 + 1
	Z = bv
a7:
	pb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pc = m.G20
	if pb != pc {
		goto eq
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ha <= cw {
		goto a8
	}
	if cw <= ha>>1 {
		goto a8
	}
	hb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hb {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = hb + 1
er:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cw + 1
	pd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(pd+cw<<2))) = Z
u:
	hf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hf {
		goto a9
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hg
	if hg != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a9:
	hh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+56))
	if hi == 0 {
		goto es
	}
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	if hj != 0 {
		goto et
	}
es:
	ph = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ph
	pi = m.G1
	pj = m.G10
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = m.Env.PyErr_Format(m, pk, pi+67404, b+64)
	a = m.M
	am = q
	an = 1725
	ao = n
e:
	f = am
	g = b
	h = c
	i = ao
	j = an
	goto a
ba:
	la = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < la {
		goto bb
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lb
	if lb != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bb:
	se = Fn8220(m)
	a = m.M
	if se != 0 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k9
	lc = m.G1
	if aN != 0 {
		goto ev
	}
	ld = 24710
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = lc + ld
	sf = m.G25
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = m.Env.PyErr_Format(m, sg, lc+49421, b+224)
	a = m.M
eu:
	aC = d
	aD = 0
	aE = aN
	aF = e
	aG = 1721
	aH = 0
	goto g
a0:
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
	a3 = gI
	Y = gJ
	goto r
ex:
	gD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gD {
		goto bc
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gE
	if gE != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bc:
	oF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(oF)+112))
	aN = m.T0[dq].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if aN != 0 {
		goto ey
	}
	k9 = 0
	goto ba
bd:
	gC = 0
	D = d
	E = s
	F = gC
	G = gC
	H = e
	I = 1721
	goto b
ed:
	R = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if R != 0 {
		goto ex
	}
	goto bd
aY:
	*(*int32)(unsafe.Add(a, uint32(dp))) = gy + 1
	bq = dp
	br = gz
	goto aZ
ez:
	cs = *(*int32)(unsafe.Add(a, uint32(s)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gw {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gw + 1
eA:
	do = *(*int32)(unsafe.Add(a, uint32(s)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741824 <= gx {
		bq = do
		br = cs
		goto aZ
	}
	gy = gx
	dp = do
	gz = cs
	goto aY
aX:
	if bp < 3 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	oy = m.G1
	oz = m.G25
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_Format(m, oA, oy+98363, b+192)
	a = m.M
	goto bd
ec:
	gs = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gs == 2 {
		goto ez
	}
	bp = gs
	goto aX
eB:
	dn = 0
	gt = 1721
	if bp < dn {
		lQ = s
		lR = dn
		lS = gt
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bp
	gu = m.G1
	if bp == 1 {
		goto eC
	}
	gv = 24710
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gu + gv
	oC = m.G25
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, gu+49421, b+208)
	a = m.M
	D = d
	E = s
	F = 0
	G = dn
	H = e
	I = gt
	goto b
eC:
	gv = 98896
	goto eD
ey:
	bs = m.T0[dq].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if bs == 0 {
		k9 = 1
		goto ba
	}
	oG = m.T0[dq].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	oH = Fn8223(m, oG, 2)
	a = m.M
	if !(0 <= oH) {
		K = d
		L = bs
		N = aN
		O = e
		P = 1721
		Q = R
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gF {
		a3 = bs
		Y = aN
		goto r
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gG
	if gG != 0 {
		a3 = bs
		Y = aN
		goto r
	}
	gH = R
	gI = bs
	gJ = aN
	goto a0
be:
	am = a3
	an = 1722
	ao = Y
	goto e
ef:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	gQ = 0
	cu = m.Env.PyObject_VectorcallMethod(m, oN, b+296, int32(-2147483646), gQ)
	a = m.M
	if cu == gQ {
		goto be
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < gR {
		goto s
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = gS
	if gS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	goto s
a2:
	oL = m.Env.PyList_Append(m, c, Y)
	a = m.M
	if 0 <= oL {
		goto s
	}
	goto be
bf:
	q5 = m.G31
	if k == q5 {
		goto bg
	}
	q6 = m.G30
	if k == q6 {
		goto bg
	}
	q7 = m.G5
	if k != q7 {
		goto eE
	}
bg:
	q8 = m.G31
	jY = base.B2i32(k == q8)
eF:
	if jY != 0 {
		goto eG
	}
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[635])))
	az = Fn7955(m, ra)
	a = m.M
	if az != 0 {
		goto eH
	}
	f = k
	g = b
	h = c
	i = l
	j = 1738
	goto a
R:
	k = dQ
	l = dR
	goto bf
a4:
	am = q
	an = 1723
	ao = n
	goto e
bh:
	D = jT
	E = jU
	F = 0
	G = jV
	H = n
	I = jW
	goto b
bi:
	jT = q
	jU = jQ
	jV = jR
	jW = jS
	goto bh
bj:
	am = q
	an = 1724
	ao = n
	goto e
bk:
	jQ = Z
	jR = jP
	jS = 1724
	goto bi
bl:
	jT = p
	jU = aO
	jV = 0
	jW = 1728
	goto bh
T:
	f = p
	g = b
	h = c
	i = n
	j = 1729
	goto a
f:
	aq = aQ
	ar = aR
	as = aT
	at = aS
	au = aU
	goto h
v:
	aC = cJ
	aD = cK
	aE = cL
	aF = cN
	aG = cM
	aH = 0
	goto g
bm:
	jJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jJ {
		goto bn
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jK
	if jK != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bn:
	jL = 1729
	jM = 0
	q1 = Fn8220(m)
	a = m.M
	if q1 != 0 {
		cJ = p
		cK = jM
		cL = ax
		cM = jL
		cN = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jI
	jN = m.G1
	if ax != 0 {
		goto eI
	}
	jO = 24710
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jN + jO
	q2 = m.G25
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_Format(m, q3, jN+49421, b+176)
	a = m.M
	cJ = p
	cK = jM
	cL = ax
	cM = jL
	cN = n
	goto v
bo:
	f = a5
	g = b
	h = c
	i = aa
	j = 1730
	goto a
bp:
	am = o
	an = 1734
	ao = r
	goto e
bq:
	aQ = o
	aR = ab
	aS = 1734
	aT = r
	aU = jH
	goto f
U:
	am = o
	an = 1735
	ao = r
	goto e
eK:
	jC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jC {
		goto br
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jD
	if jD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
br:
	jE = 1735
	dP = 0
	qX = Fn8220(m)
	a = m.M
	if qX == dP {
		goto eL
	}
	cJ = o
	cK = dP
	cL = ay
	cM = jE
	cN = r
	goto v
eh:
	gT = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if gT < 0 {
		goto a4
	}
	gU = gT
	goto ei
ej:
	g2 = 0
	o5 = m.Env.PyObject_RichCompare(m, z, gW, int32(2))
	a = m.M
	g3 = Fn8148(m, o5)
	a = m.M
	if g2 <= g3 {
		cv = g3
		goto S
	}
	jQ = z
	jR = g2
	jS = 1723
	goto bi
el:
	if ds == 0 {
		goto eM
	}
	if bt&64 != 0 {
		goto eN
	}
	g0 = 28
eO:
	g1 = z + g0
eP:
	o4 = *(*int32)(unsafe.Add(a, uint32(g1)))
	bu = o4
	goto t
em:
	o1 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(o1))))
	bu = o2
	goto t
ek:
	if ds == 0 {
		goto eQ
	}
	if bt&64 != 0 {
		goto eR
	}
	gZ = 28
eS:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(z+gZ))))
	bu = oY
	goto t
en:
	gY = 20
	goto eo
eQ:
	oZ = *(*int32)(unsafe.Add(a, uint32(z)+28))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(oZ))))
	bu = o0
	goto t
eR:
	gZ = 20
	goto eS
eM:
	o3 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	g1 = o3
	goto eP
eN:
	g0 = 20
	goto eO
ep:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto eT
	}
	o8 = m.G11
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = m.Env.PyErr_GivenExceptionMatches(m, g8, o9)
	a = m.M
	if pa == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eT:
	g9 = Fn7969(m, dt)
	a = m.M
	if g9 == 0 {
		goto bj
	}
	Z = g9
	goto a7
eq:
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	du = 0
	cx = m.Env.PyObject_VectorcallMethod(m, pg, b+296, int32(-2147483646), du)
	a = m.M
	if cx == du {
		jP = du
		goto bk
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hd {
		goto u
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = he
	if he != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	goto u
a8:
	hc = 0
	pe = m.Env.PyList_Append(m, c, Z)
	a = m.M
	if hc <= pe {
		goto u
	}
	jP = hc
	goto bk
et:
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[641])))
	p = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, q, pn)
	a = m.M
	if p == 0 {
		am = q
		an = 1725
		ao = n
		goto e
	}
	hk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hk {
		goto bs
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hl
	if hl != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bs:
	po = m.G31
	if p == po {
		goto bt
	}
	pp = m.G30
	if p == pp {
		goto bt
	}
	pq = m.G5
	if p != pq {
		goto eU
	}
bt:
	pr = m.G31
	hn = base.B2i32(p == pr)
eV:
	if hn != 0 {
		goto eW
	}
	k = p
	l = n
	goto bf
eU:
	hm = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= hm {
		hn = hm
		goto eV
	}
	f = p
	g = b
	h = c
	i = n
	j = 1726
	goto a
eW:
	ho = 0
	aO = Fn8133(m, p, ho, ho)
	a = m.M
	if aO == 0 {
		f = p
		g = b
		h = c
		i = n
		j = 1728
		goto a
	}
	hp = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[627])))
	dv = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[630])))
	pt = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, ps, dv, pt)
	a = m.M
	if bw == 0 {
		goto eX
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hq {
		aP = bw
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = hq + 1
	aP = bw
bu:
	ht = 0
	hu = m.Env.PySequence_Contains(m, aP, aO)
	a = m.M
	if ht <= hu {
		goto eY
	}
	D = p
	E = aO
	F = aP
	G = ht
	H = n
	I = 1728
	goto b
eX:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr == 0 {
		goto eZ
	}
	pu = m.G11
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_GivenExceptionMatches(m, hr, pv)
	a = m.M
	if pw == 0 {
		goto bl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eZ:
	hs = Fn7969(m, dv)
	a = m.M
	if hs == 0 {
		goto bl
	}
	aP = hs
	goto bu
eY:
	hv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hv {
		goto bv
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hw
	if hw != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bv:
	hx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hx {
		goto bw
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hy
	if hy != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bw:
	if hu == 1 {
		goto e0
	}
	o = p
	r = n
e1:
	pX = m.G31
	if o == pX {
		goto bx
	}
	pY = m.G30
	if o == pY {
		goto bx
	}
	pZ = m.G5
	if o != pZ {
		goto e2
	}
bx:
	p0 = m.G31
	im = base.B2i32(o == p0)
e3:
	if im == 0 {
		dQ = o
		dR = r
		goto R
	}
	in = 0
	A = Fn8133(m, o, in, in)
	a = m.M
	if A != 0 {
		goto e4
	}
	am = o
	an = 1733
	ao = r
	goto e
e0:
	hz = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[627])))
	dw = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[632])))
	py = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, px, dw, py)
	a = m.M
	if bx == 0 {
		goto e5
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hA {
		aj = bx
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hA + 1
	aj = bx
by:
	pC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	pD = m.G43
	if pC == pD {
		goto e6
	}
	by = aj
	hH = -2147483647
	a4 = 0
	hI = aI
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a4
	t = Fn7958(m, by, hI, hH)
	a = m.M
	if a4 == 0 {
		goto V
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hJ {
		goto V
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hK
	if hK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
V:
	hL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hL {
		goto bz
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hM
	if hM != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bz:
	if t == 0 {
		goto T
	}
	hN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	pE = m.G21
	if hN == pE {
		goto e8
	}
	pF = m.G20
	if hN != pF {
		goto e9
	}
	hO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hO != 2 {
		bz = hO
		goto bA
	}
	hP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hQ {
		hR = hP
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = hQ + 1
	pG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	hR = pG
fa:
	dz = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(dz)))
	if hS <= 1073741823 {
		hZ = hS
		h0 = cy
		dC = dz
		goto bB
	}
	bA = cy
	bB = dz
bC:
	h1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h1 {
		aa = bA
		a5 = bB
		goto w
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h2
	if h2 == 0 {
		h8 = t
		h9 = bA
		ia = bB
		goto bD
	}
	aa = bA
	a5 = bB
w:
	ib = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ib {
		goto bE
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ic
	if ic != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bE:
	id = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < id {
		goto bF
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ie
	if ie != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bF:
	pR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pS = m.G20
	if pR != pS {
		goto fb
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ig <= cA {
		goto bG
	}
	if cA <= ig>>1 {
		goto bG
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ih {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ih + 1
fc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cA + 1
	pT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(pT+cA<<2))) = aa
x:
	o = a5
	r = aa
	goto e1
e5:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto fd
	}
	pz = m.G11
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_GivenExceptionMatches(m, hB, pA)
	a = m.M
	if pB == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fd:
	hC = Fn7969(m, dw)
	a = m.M
	if hC == 0 {
		goto T
	}
	aj = hC
	goto by
e6:
	dx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hD {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = hD + 1
fe:
	hE = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hE {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hE + 1
ff:
	hF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hF {
		goto bH
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hG
	if hG != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bH:
	by = dx
	hH = 2
	a4 = dy
	hI = b + 296
	goto e7
bD:
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
	aa = h9
	a5 = ia
	goto w
fg:
	h3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h3 {
		goto bI
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h4
	if h4 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bI:
	pO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(pO)+112))
	ax = m.T0[dD].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if ax != 0 {
		goto fh
	}
	jI = 0
	goto bm
bJ:
	aQ = p
	aR = t
	aS = 1729
	aT = n
	aU = 0
	goto f
e9:
	S = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if S != 0 {
		goto fg
	}
	goto bJ
bB:
	*(*int32)(unsafe.Add(a, uint32(dC))) = hZ + 1
	bA = h0
	bB = dC
	goto bC
fi:
	cz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hX {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = hX + 1
fj:
	dB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	hY = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741824 <= hY {
		bA = cz
		bB = dB
		goto bC
	}
	hZ = hY
	h0 = cz
	dC = dB
	goto bB
bA:
	if bz < 3 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	pH = m.G1
	pI = m.G25
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = m.Env.PyErr_Format(m, pJ, pH+98363, b+144)
	a = m.M
	goto bJ
e8:
	hT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hT == 2 {
		goto fi
	}
	bz = hT
	goto bA
fk:
	dA = 0
	hU = 1729
	if bz < dA {
		aQ = p
		aR = t
		aS = hU
		aT = n
		aU = dA
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bz
	hV = m.G1
	if bz == 1 {
		goto fl
	}
	hW = 24710
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hV + hW
	pL = m.G25
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = m.Env.PyErr_Format(m, pM, hV+49421, b+160)
	a = m.M
	aQ = p
	aR = t
	aS = hU
	aT = n
	aU = dA
	goto f
fl:
	hW = 98896
	goto fm
fh:
	bC = m.T0[dD].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if bC == 0 {
		jI = 1
		goto bm
	}
	h5 = 0
	pP = m.T0[dD].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	pQ = Fn8223(m, pP, 2)
	a = m.M
	if !(h5 <= pQ) {
		b0 = p
		b1 = bC
		b2 = h5
		b3 = ax
		b4 = n
		b5 = 1729
		b6 = S
		goto ag
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h6 {
		aa = ax
		a5 = bC
		goto w
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h7
	if h7 != 0 {
		aa = ax
		a5 = bC
		goto w
	}
	h8 = S
	h9 = ax
	ia = bC
	goto bD
fb:
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	ii = 0
	cB = m.Env.PyObject_VectorcallMethod(m, pW, b+296, int32(-2147483646), ii)
	a = m.M
	if cB == ii {
		goto bo
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ij {
		goto x
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ik
	if ik != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	goto x
bG:
	pU = m.Env.PyList_Append(m, c, aa)
	a = m.M
	if 0 <= pU {
		goto x
	}
	goto bo
e2:
	il = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= il {
		im = il
		goto e3
	}
	am = o
	an = 1731
	ao = r
	goto e
e4:
	io = 1
	p1 = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[636])))
	if A == ip {
		cC = io
		goto W
	}
	p2 = m.G5
	if A == p2 {
		goto bK
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	p4 = m.G17
	if p3 != p4 {
		goto fn
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if p5 != 1 {
		goto bK
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dE = bD & 32
	iq = int32(uint32(bD)>>2) & 7
	if iq == 1 {
		goto fo
	}
	if iq != 2 {
		goto fp
	}
	if dE == 0 {
		goto fq
	}
	if bD&64 != 0 {
		goto fr
	}
	ir = 28
fs:
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(A+ir))))
	bE = p6
y:
	if bE == 64 {
		cC = io
		goto W
	}
bK:
	cC = 0
W:
	ix = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ix {
		goto bL
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iy
	if iy != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bL:
	if cC == 0 {
		q = o
		n = r
		goto k
	}
	iz = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[627])))
	dF = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[633])))
	qg = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, qf, dF, qg)
	a = m.M
	if bF == 0 {
		goto ft
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iA {
		ab = bF
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iA + 1
	ab = bF
bM:
	qk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ql = m.G20
	if qk != ql {
		goto fu
	}
	iD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iD <= cD {
		goto bN
	}
	if cD <= iD>>1 {
		goto bN
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iE {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = iE + 1
fv:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cD + 1
	qm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(qm+cD<<2))) = ab
z:
	iI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iI {
		goto bO
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iJ
	if iJ != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bO:
	iK = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[627])))
	dH = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[634])))
	qr = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, qq, dH, qr)
	a = m.M
	if bG == 0 {
		goto fw
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iL {
		af = bG
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = iL + 1
	af = bG
bP:
	iO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+56))
	if iP == 0 {
		goto fx
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	if iQ != 0 {
		goto fy
	}
fx:
	qv = *(*int32)(unsafe.Add(a, uint32(iO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qv
	qw = m.G1
	qx = m.G10
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_Format(m, qy, qw+67404, b+80)
	a = m.M
fz:
	iR = 0
	K = o
	L = iR
	N = af
	O = r
	P = 1735
	Q = iR
	goto c
fn:
	iv = 0
	qe = m.Env.PyObject_RichCompare(m, A, ip, int32(2))
	a = m.M
	iw = Fn8148(m, qe)
	a = m.M
	if iv <= iw {
		cC = iw
		goto W
	}
	aW = o
	aX = A
	aY = r
	aZ = 1733
	a0 = iv
	goto i
fp:
	if dE == 0 {
		goto fA
	}
	if bD&64 != 0 {
		goto fB
	}
	it = 28
fC:
	iu = A + it
fD:
	qd = *(*int32)(unsafe.Add(a, uint32(iu)))
	bE = qd
	goto y
fq:
	qa = *(*int32)(unsafe.Add(a, uint32(A)+28))
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(qa))))
	bE = qb
	goto y
fo:
	if dE == 0 {
		goto fE
	}
	if bD&64 != 0 {
		goto fF
	}
	is = 28
fG:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(A+is))))
	bE = p7
	goto y
fr:
	ir = 20
	goto fs
fE:
	p8 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(p8))))
	bE = p9
	goto y
fF:
	is = 20
	goto fG
fA:
	qc = *(*int32)(unsafe.Add(a, uint32(A)+28))
	iu = qc
	goto fD
fB:
	it = 20
	goto fC
ft:
	iB = m.Env.PyErr_Occurred(m)
	a = m.M
	if iB == 0 {
		goto fH
	}
	qh = m.G11
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_GivenExceptionMatches(m, iB, qi)
	a = m.M
	if qj == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fH:
	iC = Fn7969(m, dF)
	a = m.M
	if iC == 0 {
		goto bp
	}
	ab = iC
	goto bM
fu:
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	dG = 0
	cE = m.Env.PyObject_VectorcallMethod(m, qp, b+296, int32(-2147483646), dG)
	a = m.M
	if cE == dG {
		jH = dG
		goto bq
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iG {
		goto z
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iH
	if iH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	goto z
bN:
	iF = 0
	qn = m.Env.PyList_Append(m, c, ab)
	a = m.M
	if iF <= qn {
		goto z
	}
	jH = iF
	goto bq
fw:
	iM = m.Env.PyErr_Occurred(m)
	a = m.M
	if iM == 0 {
		goto fI
	}
	qs = m.G11
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = m.Env.PyErr_GivenExceptionMatches(m, iM, qt)
	a = m.M
	if qu == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fI:
	iN = Fn7969(m, dH)
	a = m.M
	if iN == 0 {
		goto U
	}
	af = iN
	goto bP
fJ:
	qC = *(*int32)(unsafe.Add(a, uint32(af)+4))
	qD = m.G43
	if qC == qD {
		goto fK
	}
	a6 = 0
	iW = -2147483647
	bI = af
	iX = aI
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a6
	u = Fn7958(m, bI, iX, iW)
	a = m.M
	if a6 == 0 {
		goto X
	}
	iY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iY {
		goto X
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iZ
	if iZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
X:
	i0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < i0 {
		goto bQ
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = i1
	if i1 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bQ:
	i2 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < i2 {
		goto bR
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = i3
	if i3 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bR:
	if u == 0 {
		goto U
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	qE = m.G21
	if i4 == qE {
		goto fM
	}
	qF = m.G20
	if i4 != qF {
		goto fN
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if i5 != 2 {
		bJ = i5
		goto bS
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < i7 {
		i8 = i6
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = i7 + 1
	qG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i8 = qG
fO:
	dK = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if i9 <= 1073741823 {
		jg = i9
		jh = cF
		dN = dK
		goto bT
	}
	bK = cF
	bL = dK
bU:
	ji = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ji {
		J = bK
		ak = bL
		goto A
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jj
	if jj == 0 {
		jp = u
		jq = bK
		jr = bL
		goto bV
	}
	J = bK
	ak = bL
A:
	js = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < js {
		goto bW
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jt
	if jt != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bW:
	ju = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ju {
		goto bX
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jv
	if jv != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bX:
	qR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qS = m.G20
	if qR != qS {
		goto fP
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jw <= cH {
		goto bY
	}
	if cH <= jw>>1 {
		goto bY
	}
	jx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jx {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = jx + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cH + 1
	qT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(qT+cH<<2))) = J
fR:
	q = ak
	n = J
	goto k
fy:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[641])))
	bH = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, o, qB)
	a = m.M
	if bH != 0 {
		goto fJ
	}
	goto fz
fK:
	dI = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	iS = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < iS {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = iS + 1
fS:
	iT = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < iT {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = iT + 1
fT:
	iU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iU {
		goto bZ
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iV
	if iV != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bZ:
	a6 = dJ
	iW = 2
	bI = dI
	iX = b + 296
	goto fL
b0:
	goto eK
bV:
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
	J = jq
	ak = jr
	goto A
fU:
	jk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jk {
		goto b1
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jl
	if jl != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
b1:
	qO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(qO)+112))
	ay = m.T0[dO].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if ay != 0 {
		goto fV
	}
	jB = 0
	goto b0
b2:
	aQ = o
	aR = u
	aS = 1735
	aT = r
	aU = 0
	goto f
fN:
	T = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if T != 0 {
		goto fU
	}
	goto b2
bT:
	*(*int32)(unsafe.Add(a, uint32(dN))) = jg + 1
	bK = jh
	bL = dN
	goto bU
fW:
	cG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	je = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < je {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = je + 1
fX:
	dM = *(*int32)(unsafe.Add(a, uint32(u)+20))
	jf = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741824 <= jf {
		bK = cG
		bL = dM
		goto bU
	}
	jg = jf
	jh = cG
	dN = dM
	goto bT
bS:
	if bJ < 3 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	qH = m.G1
	qI = m.G25
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_Format(m, qJ, qH+98363, b+96)
	a = m.M
	goto b2
fM:
	ja = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ja == 2 {
		goto fW
	}
	bJ = ja
	goto bS
fY:
	dL = 0
	jb = 1735
	if !(dL <= bJ) {
		aQ = o
		aR = u
		aS = jb
		aT = r
		aU = dL
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	jc = m.G1
	if bJ == 1 {
		goto fZ
	}
	jd = 24710
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jc + jd
	qL = m.G25
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = m.Env.PyErr_Format(m, qM, jc+49421, b+112)
	a = m.M
	aQ = o
	aR = u
	aS = jb
	aT = r
	aU = dL
	goto f
fZ:
	jd = 98896
	goto f0
fV:
	bM = m.T0[dO].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if bM == 0 {
		jB = 1
		goto b0
	}
	jm = 0
	qP = m.T0[dO].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	qQ = Fn8223(m, qP, 2)
	a = m.M
	if !(jm <= qQ) {
		b0 = o
		b1 = T
		b2 = jm
		b3 = ay
		b4 = r
		b5 = 1735
		b6 = bM
		goto ag
	}
	jn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jn {
		J = ay
		ak = bM
		goto A
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jo
	if jo != 0 {
		J = ay
		ak = bM
		goto A
	}
	jp = T
	jq = ay
	jr = bM
	goto bV
b3:
	f = ak
	g = b
	h = c
	i = J
	j = 1736
	goto a
fP:
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	jy = 0
	cI = m.Env.PyObject_VectorcallMethod(m, qW, b+296, int32(-2147483646), jy)
	a = m.M
	if cI == jy {
		goto b3
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jz {
		q = ak
		n = J
		goto k
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jA
	if jA != 0 {
		q = ak
		n = J
		goto k
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto fR
bY:
	qU = m.Env.PyList_Append(m, c, J)
	a = m.M
	if 0 <= qU {
		q = ak
		n = J
		goto k
	}
	goto b3
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jB
	jF = m.G1
	if ay != 0 {
		goto f1
	}
	jG = 24710
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jF + jG
	qY = m.G25
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = m.Env.PyErr_Format(m, qZ, jF+49421, b+128)
	a = m.M
	cJ = o
	cK = dP
	cL = ay
	cM = jE
	cN = r
	goto v
f1:
	jG = 98896
	goto f2
eI:
	jO = 98896
	goto eJ
eE:
	jX = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= jX {
		jY = jX
		goto eF
	}
	f = k
	g = b
	h = c
	i = l
	j = 1737
	goto a
eG:
	dV = 0
	B = Fn8133(m, k, dV, dV)
	a = m.M
	if B != 0 {
		goto f3
	}
	f = k
	g = b
	h = c
	i = l
	j = 1739
	goto a
eH:
	rb = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[637])))
	rc = *(*int32)(unsafe.Add(a, uint32(az)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(rc)+72))
	if j0 == 0 {
		goto f4
	}
	rd = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, az, jZ)
	a = m.M
	al = rd
f5:
	if al != 0 {
		goto f6
	}
	j1 = 0
	K = k
	L = j1
	N = az
	O = l
	P = 1738
	Q = j1
	goto c
f4:
	re = m.Env.PyObject_GetAttr(m, az, jZ)
	a = m.M
	al = re
	goto f5
f6:
	j2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j2 {
		goto b4
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j3
	if j3 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
b4:
	rf = *(*int32)(unsafe.Add(a, uint32(al)+4))
	rg = m.G43
	if rf == rg {
		goto f7
	}
	bN = al
	j8 = -2147483647
	dU = 0
	j9 = aI
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dU
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[642])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ri
	bO = Fn7958(m, bN, j9, j8)
	a = m.M
	Fn7932(m, dU)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ka {
		goto b5
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kb
	if kb != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
b5:
	cO = 1738
	if bO == 0 {
		f = k
		g = b
		h = c
		i = l
		j = cO
		goto a
	}
	kc = 0
	Fn8001(m, bO, kc, kc)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kd {
		f = k
		g = b
		h = c
		i = l
		j = cO
		goto a
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ke
	if ke != 0 {
		f = k
		g = b
		h = c
		i = l
		j = cO
		goto a
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	f = k
	g = b
	h = c
	i = l
	j = cO
	goto a
f7:
	dS = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(al)+12))
	j4 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < j4 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = j4 + 1
f9:
	j5 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < j5 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = j5 + 1
ga:
	j6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < j6 {
		goto b6
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = j7
	if j7 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b6:
	bN = dS
	j8 = 2
	dU = dT
	j9 = b + 296
	goto f8
f3:
	rj = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[643])))
	if B == kf {
		cP = dV
		goto Y
	}
	rk = m.G5
	if B != rk {
		goto gb
	}
	cP = 1
Y:
	ko = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ko {
		goto b7
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kp
	if kp != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
b7:
	if cP == 0 {
		goto gc
	}
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[635])))
	aA = Fn7955(m, ry)
	a = m.M
	if aA != 0 {
		goto gd
	}
	f = k
	g = b
	h = c
	i = l
	j = 1740
	goto a
gb:
	rl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rm = m.G17
	if rl != rm {
		goto ge
	}
	rn = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if rn != 1 {
		goto gf
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dW = bP & 32
	kg = int32(uint32(bP)>>2) & 7
	if kg == 1 {
		goto gg
	}
	if kg != 2 {
		goto gh
	}
	if dW == 0 {
		goto gi
	}
	if bP&64 != 0 {
		goto gj
	}
	kh = 28
gk:
	ro = int32(*(*uint16)(unsafe.Add(a, uint32(B+kh))))
	bQ = ro
B:
	if bQ == 58 {
		kl = 2
		goto gl
	}
gf:
	kl = 3
gl:
	cP = base.B2i32(3 == kl)
	goto Y
ge:
	km = 0
	rw = m.Env.PyObject_RichCompare(m, B, kf, int32(3))
	a = m.M
	kn = Fn8148(m, rw)
	a = m.M
	if km <= kn {
		cP = kn
		goto Y
	}
	aW = k
	aX = B
	aY = l
	aZ = 1739
	a0 = km
	goto i
gh:
	if dW == 0 {
		goto gm
	}
	if bP&64 != 0 {
		goto gn
	}
	kj = 28
gp:
	kk = B + kj
gq:
	rv = *(*int32)(unsafe.Add(a, uint32(kk)))
	bQ = rv
	goto B
gi:
	rs = *(*int32)(unsafe.Add(a, uint32(B)+28))
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(rs))))
	bQ = rt
	goto B
gg:
	if dW == 0 {
		goto gr
	}
	if bP&64 != 0 {
		goto gs
	}
	ki = 28
gt:
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(B+ki))))
	bQ = rp
	goto B
gj:
	kh = 20
	goto gk
gr:
	rq = *(*int32)(unsafe.Add(a, uint32(B)+28))
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(rq))))
	bQ = rr
	goto B
gs:
	ki = 20
	goto gt
gm:
	ru = *(*int32)(unsafe.Add(a, uint32(B)+28))
	kk = ru
	goto gq
gn:
	kj = 20
	goto gp
gc:
	kL = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[627])))
	d1 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[644])))
	rP = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, rO, d1, rP)
	a = m.M
	if bT == 0 {
		goto gu
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kM {
		U = bT
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = kM + 1
	U = bT
b8:
	rT = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[645])))
	rU = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(rU)+64))
	if kQ == 0 {
		goto gv
	}
	d2 = 1742
	rV = m.G1
	rW = m.Env.Py_EnterRecursiveCall(m, rV+15237)
	a = m.M
	if rW == 0 {
		goto gw
	}
	aq = k
	ar = U
	as = l
	at = d2
	au = 0
	goto h
gd:
	rz = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[637])))
	rA = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(rA)+72))
	if kr == 0 {
		goto gx
	}
	rB = m.T0[kr].(func(*base.Module, int32, int32) int32)(m, aA, kq)
	a = m.M
	ac = rB
gy:
	if ac != 0 {
		goto gz
	}
	cb = k
	cc = b
	cd = c
	ce = l
	cf = 1740
	cg = aA
	goto ah
gx:
	rC = m.Env.PyObject_GetAttr(m, aA, kq)
	a = m.M
	ac = rC
	goto gy
gz:
	ks = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ks {
		goto b9
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kt
	if kt != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b9:
	rD = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[646])))
	ku = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ku {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ku + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cQ
	dX = 0
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[639])))
	aB = m.Env.PyObject_VectorcallMethod(m, rF, b+296, int32(-2147483646), dX)
	a = m.M
	Fn7932(m, cQ)
	a = m.M
	kv = 1741
	if aB == 0 {
		K = k
		L = dX
		N = ac
		O = l
		P = kv
		Q = 0
		goto c
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	rG = m.G17
	if kw == rG {
		goto gB
	}
	rH = m.G5
	if aB != rH {
		kx = m.G1
		rI = *(*int32)(unsafe.Add(a, uint32(kw)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = kx + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = rI
		rJ = m.G10
		rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
		rL = m.Env.PyErr_Format(m, rK, kx+24481, b+48)
		a = m.M
		K = k
		L = dX
		N = ac
		O = l
		P = kv
		Q = aB
		goto c
	}
gB:
	rM = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	rN = m.G43
	if rM == rN {
		goto gC
	}
	kC = -2147483647
	d0 = 0
	bR = ac
	kD = aI
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aB
	bS = Fn7958(m, bR, kD, kC)
	a = m.M
	Fn7932(m, d0)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kE {
		goto ca
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kF
	if kF != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ca:
	kG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kG {
		goto cb
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kH
	if kH != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cb:
	cR = 1740
	if bS == 0 {
		f = k
		g = b
		h = c
		i = l
		j = cR
		goto a
	}
	kI = 0
	Fn8001(m, bS, kI, kI)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kJ {
		f = k
		g = b
		h = c
		i = l
		j = cR
		goto a
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kK
	if kK != 0 {
		f = k
		g = b
		h = c
		i = l
		j = cR
		goto a
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	f = k
	g = b
	h = c
	i = l
	j = cR
	goto a
gC:
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ky {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ky + 1
gE:
	kz = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < kz {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = kz + 1
gF:
	kA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kA {
		goto cc
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kB
	if kB != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cc:
	kC = 2
	d0 = dZ
	bR = dY
	kD = b + 296
	goto gD
gu:
	kN = m.Env.PyErr_Occurred(m)
	a = m.M
	if kN == 0 {
		goto cd
	}
	rQ = m.G11
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = m.Env.PyErr_GivenExceptionMatches(m, kN, rR)
	a = m.M
	if rS != 0 {
		goto gG
	}
	f = k
	g = b
	h = c
	i = l
	j = 1742
	goto a
cd:
	kO = Fn7969(m, d1)
	a = m.M
	if kO != 0 {
		U = kO
		goto b8
	}
	f = k
	g = b
	h = c
	i = l
	j = 1742
	goto a
gG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cd
ce:
	kU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kU {
		goto cf
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kV
	if kV != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cf:
	r1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r2 = m.G20
	if r1 != r2 {
		goto gH
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kW <= cS {
		goto cg
	}
	if cS <= kW>>1 {
		goto cg
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kX {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = kX + 1
gI:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cS + 1
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(r3+cS<<2))) = ag
C:
	k1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k1 {
		goto ch
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = k2
	if k2 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ch:
	k3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+56))
	if k4 == 0 {
		goto gJ
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	if k5 != 0 {
		goto gK
	}
gJ:
	r7 = *(*int32)(unsafe.Add(a, uint32(k3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r7
	r8 = m.G1
	r9 = m.G10
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	sb = m.Env.PyErr_Format(m, sa, r8+67404, b+32)
	a = m.M
	f = k
	g = b
	h = c
	i = l
	j = 1743
	goto a
gv:
	kS = 0
	kT = m.Env.PyObject_Call(m, U, kP, kS)
	a = m.M
	if kT != 0 {
		ag = kT
		goto ce
	}
	aq = k
	ar = U
	as = l
	at = 1742
	au = kS
	goto h
gw:
	d3 = 0
	kR = m.T0[kQ].(func(*base.Module, int32, int32, int32) int32)(m, U, kP, d3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if kR != 0 {
		ag = kR
		goto ce
	}
	rX = m.Env.PyErr_Occurred(m)
	a = m.M
	if rX != 0 {
		aq = k
		ar = U
		as = l
		at = d2
		au = d3
		goto h
	}
	rY = m.G1
	rZ = m.G12
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	m.Env.PyErr_SetString(m, r0, rY+46857)
	a = m.M
	aq = k
	ar = U
	as = l
	at = d2
	au = d3
	goto h
ci:
	K = k
	L = 0
	N = ag
	O = l
	P = 1742
	Q = k8
	goto c
gH:
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	d4 = 0
	cT = m.Env.PyObject_VectorcallMethod(m, r6, b+296, int32(-2147483646), d4)
	a = m.M
	if cT == d4 {
		k8 = d4
		goto ci
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kZ {
		goto C
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = k0
	if k0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	goto C
cg:
	kY = 0
	r4 = m.Env.PyList_Append(m, c, ag)
	a = m.M
	if kY <= r4 {
		goto C
	}
	k8 = kY
	goto ci
gK:
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[641])))
	d5 = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, k, sd)
	a = m.M
	if d5 == 0 {
		f = k
		g = b
		h = c
		i = l
		j = 1743
		goto a
	}
	cU = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cU == 0 {
		k6 = 0
		K = k
		L = k6
		N = d5
		O = l
		P = 1743
		Q = k6
		goto c
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k7 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k7 + 1
gL:
	*(*int32)(unsafe.Add(a, uint32(cU)+20)) = d5
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = c
	ch = k
	mz = b
	mA = cU
	ci = c
	cj = l
	goto cC
ev:
	ld = 98896
	goto ew
cX:
	lj = m.Env.PyErr_Occurred(m)
	a = m.M
	if lj == 0 {
		goto cj
	}
	sk = m.G11
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	sm = m.Env.PyErr_GivenExceptionMatches(m, lj, sl)
	a = m.M
	if sm != 0 {
		goto gM
	}
	f = d
	g = b
	h = c
	i = e
	j = 1715
	goto a
cj:
	lk = Fn7969(m, d6)
	a = m.M
	if lk != 0 {
		ad = lk
		goto aw
	}
	f = d
	g = b
	h = c
	i = e
	j = 1715
	goto a
gM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cj
ck:
	D = d
	E = ad
	F = 0
	G = lx
	H = e
	I = 1715
	goto b
cY:
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	d7 = 0
	cX = m.Env.PyObject_VectorcallMethod(m, ss, b+296, int32(-2147483646), d7)
	a = m.M
	if cX == d7 {
		lx = d7
		goto ck
	}
	lo = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lo {
		goto n
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lp
	if lp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	goto n
ax:
	ln = 0
	sq = m.Env.PyList_Append(m, c, ad)
	a = m.M
	if ln <= sq {
		goto n
	}
	lx = ln
	goto ck
c1:
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[641])))
	cY = m.T0[lu].(func(*base.Module, int32, int32) int32)(m, d, sz)
	a = m.M
	if cY == 0 {
		goto c2
	}
	lv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lv {
		d = cY
		goto d
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lw
	if lw != 0 {
		d = cY
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = cY
	goto d
cU:
	d8 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ly = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ly {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = ly + 1
gN:
	lz = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < lz {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = lz + 1
gO:
	lA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lA {
		goto cl
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lB
	if lB != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cl:
	lC = 2
	bV = d8
	a7 = d9
	lD = b + 296
	goto cV
cW:
	lI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	sC = m.G21
	if lI == sC {
		goto gP
	}
	sD = m.G20
	if lI != sD {
		goto cO
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if lJ != 2 {
		bW = lJ
		goto cm
	}
	lK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(lK)))
	lL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lL {
		lM = lK
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lL + 1
	sE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	lM = sE
gQ:
	ea = *(*int32)(unsafe.Add(a, uint32(lM)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(ea)))
	if lN <= 1073741823 {
		ed = ea
		lX = cZ
		lY = lN
		goto as
	}
	bX = ea
	bY = cZ
	goto L
cm:
	if bW < 3 {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 2
	sF = m.G1
	sG = m.G25
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	sI = m.Env.PyErr_Format(m, sH, sF+98363, b+240)
	a = m.M
	goto ar
gP:
	lO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if lO == 2 {
		goto cP
	}
	bW = lO
	goto cm
gR:
	eb = 0
	lP = 1712
	if eb <= bW {
		goto cR
	}
	lQ = v
	lR = eb
	lS = lP
	goto at
cS:
	lU = 98896
	goto cT
cN:
	bZ = m.T0[ee].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if bZ == 0 {
		mj = 1
		goto al
	}
	sN = m.T0[ee].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	sO = Fn8223(m, sN, 2)
	a = m.M
	if !(0 <= sO) {
		K = d
		L = bZ
		N = aV
		O = e
		P = 1712
		Q = V
		goto c
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l5 {
		ah = bZ
		C = aV
		goto j
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = l6
	if l6 != 0 {
		ah = bZ
		C = aV
		goto j
	}
	l7 = V
	l8 = bZ
	l9 = aV
	goto ap
cn:
	goto cJ
cK:
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	mg = 0
	c2 = m.Env.PyObject_VectorcallMethod(m, sU, b+296, int32(-2147483646), mg)
	a = m.M
	if c2 == mg {
		goto cn
	}
	mh = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < mh {
		d = ah
		e = C
		goto d
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = mi
	if mi != 0 {
		d = ah
		e = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	d = ah
	e = C
	goto d
ao:
	sS = m.Env.PyList_Append(m, c, C)
	a = m.M
	if 0 <= sS {
		d = ah
		e = C
		goto d
	}
	goto cn
cH:
	mn = 98896
	goto cI
}
func Fn8360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fc, n4, b, fd, n5, fe, n6, ff, n7, n8, O, n9, fg, oa, ob, fh int32
	var fi, fj, oc, ce, fk, bD, od, oe, fl, cf, of, c0, cg, ch, ci, fm int32
	var cj, f, bE, fn, n, j, fo, aC, fp, fq, fr, aD, aE, aF, P, aa int32
	var fs, ft, fu, fv, fw, aL, c1, aM, c2, r, u, v, w, aN, og, oh int32
	var fx, oi, c3, fy, c4, fz, c5, fA, ck, c6, fB, oj, ok, ol, om, fC int32
	var fD, fE, fF, fG, fH, o, cl, fI, on, oo, fJ, fK, c7, fL, op, fM int32
	var c8, fN, fO, bF, fP, oq, or, os, ot, c9, da, fQ, ou, ov, ow, db int32
	var fR, dc, fS, fT, fU, ox, oy, Q, fV, fW, dd, oz, de, bi, fX, fY int32
	var fZ, f0, oA, df, oB, oC, f1, oD, oE, f2, f3, f4, h, f5, f6, f7 int32
	var i, f8, f9, dg, oF, ga, ag, gb, gc, oG, oH, ab, gd, dh, ge, gf int32
	var gg, oI, gh, gi, oJ, oK, R, gj, di, gk, gl, gm, bG, gn, oL, gp int32
	var oM, oN, oO, oP, oQ, gq, gr, dj, gs, oR, oS, oT, gt, gu, gv, bj int32
	var oU, gw, oV, bk, gx, gy, dk, oW, oX, gz, gA, gB, gC, gD, oY, dl int32
	var gE, oZ, o0, ac, gF, gG, bH, bI, bJ, o1, dm, aX, o2, gH, dn, gI int32
	var do, gJ, o3, aY, x, y, gK, o4, o5, bl, gL, gM, o6, gN, gO, gP int32
	var gQ, gR, gS, gT, gU, gV, o7, aO, gW, gX, gY, o8, dp, o9, bK, gZ int32
	var dq, cm, g0, g1, dr, pa, g2, pb, g3, aZ, a0, a1, aP, pc, g4, pd int32
	var pe, pf, pg, ph, ds, pi, g5, dt, g6, pj, g7, du, g8, pk, pl, dv int32
	var dw, pm, dx, pn, bL, g9, ha, po, pp, pq, pr, ps, hb, hc, pt, pu int32
	var pv, pw, px, hd, he, aG, py, hf, pz, hg, pA, pB, aH, pC, dy, hh int32
	var hi, pD, pE, dz, dA, hj, hk, hl, hm, bm, hn, ho, bM, ah, hp, hq int32
	var hr, hs, pF, ht, pG, pH, pI, pJ, pK, hu, hv, hw, hx, hy, pL, dB int32
	var hz, pM, pN, cn, hA, hB, pO, dC, hC, pP, pQ, co, hD, hE, pR, dD int32
	var hF, pS, pT, cp, hG, hH, hI, hJ, hK, s, t, cq, hL, hM, hN, cr int32
	var hO, hP, hQ, cs, hR, hS, hT, ct, hU, hV, hW, hX, hY, hZ, h0, h1 int32
	var pU, dE, pV, bN, h2, h3, pW, pX, pY, h4, pZ, dF, p0, a2, p1, h5 int32
	var p2, h6, p3, p4, z, p5, h7, h8, h9, ia, ib, ic, p6, aQ, id, p7 int32
	var p8, aR, ie, ig, ih, ii, ij, ik, il, p9, im, in, qa, bn, io, qb int32
	var qc, aS, ip, iq, qd, ir, qe, qf, dG, qg, qh, qi, qj, is, it, iu int32
	var dH, bO, bP, cu, cv, cw, cx, iv, cy, iw, ix, iy, iz, iA, iB, iC int32
	var aI, qk, ql, cz, dI, iD, iE, iF, iG, bQ, iH, iI, iJ, qm, cA, iK int32
	var iL, iM, iN, qn, iO, bR, iP, qo, qp, a3, iQ, iR, iS, iT, iU, qq int32
	var iV, qr, qs, dJ, qt, qu, qv, qw, iW, iX, iY, iZ, i0, i1, i2, i3 int32
	var dK, dL, dM, dN, dO, dP, bo, bp, p, aT, S, T, bq, qx, dQ, qy int32
	var i4, i5, i6, aU, qz, i7, q, qA, qB, dR, i8, qC, bS, dS, i9, dT int32
	var ja, jb, jc, jd, bT, je, dU, dV, dW, qD, qE, dX, jf, qF, qG, qH int32
	var qI, dY, qJ, jg, qK, qL, qM, bU, jh, ji, aJ, a4, jj, jk, jl, br int32
	var qN, cB, jm, qO, bs, jn, jo, bt, qP, jp, jq, dZ, qQ, qR, jr, js int32
	var qS, d0, jt, d1, qT, qU, bV, ju, d2, jv, jw, jx, jy, qV, ai, d3 int32
	var qW, qX, jz, cC, jA, qY, qZ, jB, q0, jC, q1, jD, cD, jE, jF, jG int32
	var jH, q2, d4, jI, q3, q4, d5, jJ, jK, jL, q5, d6, d7, jM, jN, U int32
	var e, ad, aj, ae, ak, al, c, V, q6, q7, q8, q9, ra, jO, jP, jQ int32
	var rb, cE, jR, rc, rd, jS, d8, re, bW, rf, jT, jU, jV, cF, rg, jW int32
	var cG, rh, ri, rj, rk, jX, rl, jY, rm, g, jZ, j0, j1, rn, ro, bu int32
	var d9, j2, j3, j4, rp, rq, rr, rs, rt, ru, rv, rw, j5, j6, rx, a5 int32
	var ry, j7, rz, bX, j8, j9, ka, ea, kb, kc, kd, rA, eb, ke, rB, rC int32
	var kf, kg, kh, A, B, rD, ki, kj, rE, rF, kk, ec, rG, kl, km, rH int32
	var rI, rJ, rK, rL, rM, rN, rO, kn, ko, rP, W, rQ, kp, kq, kr, ks int32
	var kt, X, ku, kv, kw, ed, kx, ky, kz, ee, ef, rR, a6, d, kA, a7 int32
	var kB, bY, rS, k, kC, kD, rT, eg, kE, kF, kG, kH, rU, eh, rV, bZ int32
	var kI, kJ, rW, rX, rY, rZ, r0, kK, kL, aK, r1, kM, r2, kN, r3, r4 int32
	var C, r5, kO, kP, kQ, kR, kS, r6, a8, kT, r7, r8, l, kU, kV, kW int32
	var kX, kY, kZ, k0, r9, k1, k2, ei, sa, ej, k3, bv, sb, sc, aV, k4 int32
	var k5, k6, k7, sd, se, k8, ek, sf, k9, la, sg, sh, si, sj, sk, sl int32
	var sm, sn, so, bw, lb, sp, sq, Y, lc, ld, sr, el, le, ss, st, em int32
	var su, sv, sw, sx, sy, sz, lf, cH, lg, sA, sB, lh, sC, li, sD, lj int32
	var cI, lk, ll, lm, ln, sE, en, lo, sF, sG, aW, lp, lq, lr, sH, sI int32
	var bx, eo, ls, lt, lu, sJ, sK, sL, sM, sN, sO, sP, sQ, lv, lw, sR int32
	var a9, sS, ep, lx, ly, sT, ba, lz, lA, lB, lC, eq, sU, lD, b0, sV int32
	var Z, lE, lF, sW, lG, sX, sY, sZ, s0, s1, cJ, s2, lH, lI, lJ, lK int32
	var lL, lM, lN, s3, s4, s5, s6, s7, lO, lP, lQ, by, s8, lR, lS, s9 int32
	var bz, lT, lU, er, ta, tb, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8 int32
	var l9, ma, mb, mc, md, am, tc, me, mf, mg, es, et, td, cK, cL, cM int32
	var cN, te, tf, tg, th, ti, mh, mi, mj, eu, tj, mk, ml, mm, mn, mo int32
	var mp, mq, bA, bB, bC, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, ev, ew, ex, ey, ez int32
	var eA, cO, cP, cQ, cR, mN, mO, mP, mQ, mR, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, mS, e2, e3, D, E, F, G, mT, mU, mV, cS int32
	var cT, cU, cV, cW, mW, mX, mY, mZ, bb, bc, bd, be, bf, m0, e4, e5 int32
	var e6, e7, e8, e9, fa, bg, bh, fb, m1, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, na, nb, nc, nd, af, an, H, ao, ap, aq, I, ar, J, K, L int32
	var N, as, at, au, av, aw, ax, ay, az, aA, aB, cX, ne, nf, ng, nh int32
	var cY, ni, nj, cZ, nk, nl, nm, nn, no, np, nq, nr, ns, nt, tk, nu int32
	var b1, nv, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, nw, nx int32
	var ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN int32
	var nO, nP, nQ, nR, nS, nT, nU, nV int32
	var tl, tm, nW, nX, tn, to, nY, nZ, tp, tq, n0, n1, tr, ts, n2, n3 int64
	var tt, tu, tv, tw float64
	_, _, _, _, _, _, _, _ = os, ow, oT, qj, qw, sx, s1, ti
	fc = 0
	n4 = m.G0
	b = n4 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fd {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fd + 1
cc:
	n5 = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[647])))
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if ff == 0 {
		goto cd
	}
	n7 = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, l0, fe)
	a = m.M
	O = n7
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	n9 = m.G1
	if O != 0 {
		goto cf
	}
	fk = n9 + 1698
cg:
	bD = 0
	m7 = fk
	m8 = bD
	m9 = 3158
	na = bD
	nb = bD
	nc = bD
	nd = bD
ch:
	af = 0
	an = l2
	H = b
	ao = af
	ap = 0
	aq = m7
	I = m8
	ar = m9
	J = na
	K = nb
	L = nc
	N = nd
	as = af
	at = af
	au = af
	av = af
	aw = af
	ax = af
	ay = af
	az = af
	aA = af
	aB = af
b:
	cX = *(*int32)(unsafe.Add(a, uint32(H)+156))
	if cX == 0 {
		goto y
	}
	ne = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ne {
		goto y
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = nf
	if nf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
y:
	if I == 0 {
		goto z
	}
	ng = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ng {
		goto z
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nh
	if nh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	cY = *(*int32)(unsafe.Add(a, uint32(H)+152))
	if cY == 0 {
		goto A
	}
	ni = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ni {
		goto A
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = nj
	if nj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+148))
	if cZ == 0 {
		goto B
	}
	nk = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nk {
		goto B
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nl
	if nl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
B:
	if N == 0 {
		goto C
	}
	nm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < nm {
		goto C
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = nn
	if nn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	if L == 0 {
		goto D
	}
	no = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < no {
		goto D
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = np
	if np != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if K == 0 {
		goto E
	}
	nq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < nq {
		goto E
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = nr
	if nr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	ns = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ns {
		goto F
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = nt
	if nt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	tk = m.G1
	Fn7966(m, tk+19794, ar, aq)
	a = m.M
	nu = 0
	b1 = an
	nv = H
	b2 = ao
	b3 = ap
	b4 = as
	b5 = at
	b6 = au
	b7 = av
	b8 = aw
	b9 = ax
	ca = ay
	cb = az
	cc = aA
	cd = aB
ci:
	if cc == 0 {
		goto G
	}
	nw = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < nw {
		goto G
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = nx
	if nx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
G:
	if b2 == 0 {
		goto H
	}
	ny = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ny {
		goto H
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = nz
	if nz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
H:
	if cb == 0 {
		goto I
	}
	nA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < nA {
		goto I
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = nB
	if nB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
I:
	if ca == 0 {
		goto J
	}
	nC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nC {
		goto J
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = nD
	if nD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
J:
	if b9 == 0 {
		goto K
	}
	nE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < nE {
		goto K
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = nF
	if nF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
K:
	if cd == 0 {
		goto L
	}
	nG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < nG {
		goto L
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = nH
	if nH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
L:
	if b8 == 0 {
		goto M
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < nI {
		goto M
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = nJ
	if nJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
M:
	if b7 == 0 {
		goto N
	}
	nK = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < nK {
		goto N
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = nL
	if nL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
N:
	if b6 == 0 {
		goto O
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < nM {
		goto O
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = nN
	if nN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
O:
	if b3 == 0 {
		goto P
	}
	nO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < nO {
		goto P
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = nP
	if nP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
P:
	if b5 == 0 {
		goto Q
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < nQ {
		goto Q
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = nR
	if nR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
Q:
	if b4 == 0 {
		goto R
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < nS {
		goto R
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = nT
	if nT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
R:
	if b1 == 0 {
		goto S
	}
	nU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < nU {
		goto S
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = nV
	if nV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
S:
	m.G0 = nv + 160
	return nu
cd:
	n8 = m.Env.PyObject_GetAttr(m, l0, fe)
	a = m.M
	O = n8
	goto ce
l:
	fn = b + 132
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n
	j = l2
	fo = n
	aC = n
	fp = n
	fq = cj
	fr = n
	aD = n
	aE = n
	aF = n
	P = n
	aa = n
	fs = n
	ft = n
	fu = n
	fv = n
	fw = n
cj:
	aL = fo
	c1 = fp
	aM = fq
	c2 = fr
	r = fs
	u = ft
	v = fu
	w = fv
	aN = fw
aD:
	if bE != 0 {
		goto ck
	}
	og = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oh = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if og != oh {
		goto cl
	}
	if fx <= aM {
		goto m
	}
	oi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(oi+aM<<2)))
	fy = *(*int32)(unsafe.Add(a, uint32(c3)))
	if fy < 1073741824 {
		c5 = c3
		fA = fy
		goto aE
	}
	ck = c3
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ck
	o = ck
	cl = aM + 1
cm:
	fI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	on = m.G21
	if fI == on {
		goto cn
	}
	oo = m.G20
	if fI != oo {
		goto co
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fJ != 2 {
		bF = fJ
		goto aG
	}
	fK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fL {
		fM = fK
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fL + 1
	op = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fM = op
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fN {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fN + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c8
aH:
	fT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fT {
		goto aI
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fU
	if fU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ox = *(*int32)(unsafe.Add(a, uint32(b)+152))
	h = ox
T:
	if aN == 0 {
		goto U
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f5 {
		goto U
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f6
	if f6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
U:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f7
	i = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aL == f7 {
		goto V
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f8 {
		goto V
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f9
	if f9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
V:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dg
	oF = m.G1
	ga = 3164
	ag = Fn8133(m, l1, -1, 1)
	a = m.M
	if ag != 0 {
		goto cr
	}
	bb = oF + 1698
	bc = ga
	bd = dg
	be = v
	bf = w
d:
	m0 = 0
	e4 = bb
	e5 = bc
	e6 = bd
	e7 = m0
	e8 = m0
	e9 = be
	fa = bf
aJ:
	an = j
	H = b
	ao = i
	ap = aC
	aq = e4
	I = f
	ar = e5
	J = e6
	K = e7
	L = e8
	N = 0
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = u
	ay = e9
	az = fa
	aA = h
	aB = r
	goto b
aK:
	if 1073741823 < c0 {
		cj = cg
		f = ch
		bE = ci
		goto l
	}
	fm = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fm
	if fm != 0 {
		cj = cg
		f = ch
		bE = ci
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	cj = cg
	f = ch
	bE = ci
	goto l
cs:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(oe)+112))
	if fl != 0 {
		goto ct
	}
	cf = 0
	m7 = od + 1698
	m8 = ce
	m9 = 3158
	na = cf
	nb = cf
	nc = cf
	nd = cf
	goto ch
cf:
	fg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	oa = m.G20
	if fg == oa {
		goto cu
	}
	ob = m.G21
	if fg != ob {
		goto cv
	}
cu:
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if fh <= 1073741823 {
		goto cw
	}
	cj = 0
	f = O
	bE = 0
	goto l
cv:
	oc = m.G1
	ce = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if ce != 0 {
		goto cs
	}
	fk = oc + 1698
	goto cg
cw:
	fi = fh + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	fj = 0
	c0 = fi
	cg = fj
	ch = O
	ci = fj
	goto aK
ct:
	of = *(*int32)(unsafe.Add(a, uint32(O)))
	c0 = of
	cg = -1
	ch = ce
	ci = fl
	goto aK
aL:
	an = j
	H = b
	ao = aL
	ap = aC
	aq = m1
	I = f
	ar = m2
	J = m3
	K = m4
	L = m5
	N = m6
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = u
	ay = v
	az = w
	aA = aN
	aB = r
	goto b
c:
	fb = 0
	m1 = bg
	m2 = 3158
	m3 = bh
	m4 = fb
	m5 = fb
	m6 = fb
	goto aL
aM:
	mZ = 0
	e4 = mX
	e5 = mY
	e6 = mZ
	e7 = bG
	e8 = mZ
	e9 = v
	fa = w
	goto aJ
aN:
	mX = mW
	mY = 3165
	goto aM
n:
	an = j
	H = b
	ao = i
	ap = aC
	aq = cS
	I = f
	ar = cT
	J = cU
	K = cV
	L = cW
	N = 0
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = u
	ay = ac
	az = l3
	aA = h
	aB = r
	goto b
aO:
	mV = 0
	cS = mU
	cT = iO
	cU = iU
	cV = mV
	cW = mV
	goto n
a:
	mT = 0
	an = j
	H = b
	ao = i
	ap = aC
	aq = D
	I = f
	ar = E
	J = F
	K = G
	L = mT
	N = mT
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = aT
	ay = S
	az = T
	aA = h
	aB = p
	goto b
cx:
	D = e2
	E = dQ
	F = 0
	G = e3
	goto a
m:
	fC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fC {
		goto aP
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fD
	if fD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aP:
	fE = m.G5
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < fF {
		fH = fE
		goto cy
	}
	fG = m.G5
	*(*int32)(unsafe.Add(a, uint32(fG))) = fF + 1
	fH = fG
cy:
	nu = fH
	b1 = j
	nv = b
	b2 = aL
	b3 = aC
	b4 = aD
	b5 = aE
	b6 = aF
	b7 = P
	b8 = aa
	b9 = u
	ca = v
	cb = w
	cc = aN
	cd = r
	goto ci
ck:
	c6 = m.T0[bE].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c6
	if c6 != 0 {
		o = c6
		cl = aM
		goto cm
	}
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB == 0 {
		goto m
	}
	oj = m.G1
	ok = m.G22
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = Fn7990(m, fB, ol)
	a = m.M
	if om != 0 {
		goto cz
	}
	bg = oj + 1698
	bh = 0
	goto c
aE:
	*(*int32)(unsafe.Add(a, uint32(c5))) = fA + 1
	ck = c5
	goto aF
cl:
	if fx <= aM {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f+16+aM<<2)))
	fz = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fz {
		ck = c4
		goto aF
	}
	c5 = c4
	fA = fz
	goto aE
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aQ:
	gu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gu {
		goto aR
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gv
	if gv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if gt != 0 {
		goto aS
	}
	bj = Fn8133(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bj
	oU = m.G1
	if bj != 0 {
		goto cA
	}
	mW = oU + 1698
	goto aN
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fY
	dj = m.G1
	if bi != 0 {
		goto cC
	}
	gs = 24710
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dj + gs
	oR = m.G25
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = m.Env.PyErr_Format(m, oS, dj+49421, b+112)
	a = m.M
	bg = dj + 1698
	bh = df
	goto c
co:
	oy = m.G1
	Q = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if Q != 0 {
		goto cE
	}
	bg = oy + 1698
	bh = 0
	goto c
cF:
	db = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = db
	fR = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < fR {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = fR + 1
cG:
	dc = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dc
	fS = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < fS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = fS + 1
	goto aH
aG:
	if bF < 3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	fP = m.G1
	oq = m.G25
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.Env.PyErr_Format(m, or, fP+98363, b+80)
	a = m.M
	bg = fP + 1698
	bh = 0
	goto c
cn:
	fO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fO == 2 {
		goto cF
	}
	bF = fO
	goto aG
cH:
	ot = m.G1
	c9 = 0
	if !(c9 <= bF) {
		bg = ot + 1698
		bh = c9
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	da = m.G1
	if bF == 1 {
		goto cI
	}
	fQ = 24710
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = da + fQ
	ou = m.G25
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	ow = m.Env.PyErr_Format(m, ov, da+49421, b+96)
	a = m.M
	bg = da + 1698
	bh = c9
	goto c
cI:
	fQ = 98896
	goto cJ
cE:
	fV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fV {
		goto aT
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fW
	if fW != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dd
	oz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	de = *(*int32)(unsafe.Add(a, uint32(oz)+112))
	bi = m.T0[de].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bi
	if bi == dd {
		fY = dd
		goto cK
	}
	fX = m.T0[de].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fX
	if fX != 0 {
		goto cL
	}
	fY = 1
cK:
	fZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fZ {
		goto aU
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f0
	if f0 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	oA = m.G1
	df = 0
	oB = Fn8220(m)
	a = m.M
	if oB == df {
		goto cB
	}
	bg = oA + 1698
	bh = df
	goto c
cL:
	oC = m.G1
	f1 = 0
	oD = m.T0[de].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	oE = Fn8223(m, oD, 2)
	a = m.M
	if !(f1 <= oE) {
		f2 = 0
		m1 = oC + 1698
		m2 = 3158
		m3 = f1
		m4 = f2
		m5 = f2
		m6 = Q
		goto aL
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f3 {
		h = bi
		goto T
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f4
	if f4 != 0 {
		h = bi
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	h = bi
	goto T
cr:
	gb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gb {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = gb + 1
cM:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gc
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[648])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	ab = m.Env.PyObject_VectorcallMethod(m, oH, b+128, int32(-2147483647), gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	gd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gd {
		goto W
	}
	dh = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	if dh != 0 {
		gf = dh
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ge {
		goto W
	}
	gf = ge
cN:
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gg
	if gg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	oI = m.G1
	if ab == 0 {
		bb = oI + 1698
		bc = ga
		bd = dg
		be = v
		bf = w
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gh {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gh + 1
cO:
	gi = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[649])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[650])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	R = m.Env.PyObject_VectorcallMethod(m, oK, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	gj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gj < 1073741824 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
X:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	gn = 3164
	oL = m.G1
	gp = oL + 1698
	if R != 0 {
		goto cQ
	}
	mX = gp
	mY = gn
	goto aM
cP:
	di = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = di
	if di == 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gl = di
cS:
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gm
	if gm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto X
cR:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gk {
		goto X
	}
	gl = gk
	goto cS
cQ:
	oM = m.G31
	if R == oM {
		goto aV
	}
	oN = m.G30
	if R == oN {
		goto aV
	}
	oO = m.G5
	if R != oO {
		goto cT
	}
aV:
	oP = m.G31
	gt = base.B2i32(R == oP)
	goto aQ
cT:
	oQ = m.G1
	gq = 0
	gr = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if gq <= gr {
		gt = gr
		goto aQ
	}
	bb = oQ + 1698
	bc = gn
	bd = gq
	be = v
	bf = w
	goto d
cC:
	gs = 98896
	goto cD
aS:
	gB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < gB {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = gB + 1
cU:
	if w == 0 {
		goto Y
	}
	gC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gC {
		goto Y
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gD
	if gD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	oY = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[651])))
	gE = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gE {
		ac = dl
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gE + 1
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[651])))
	ac = o0
cV:
	if v == 0 {
		goto Z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gF {
		goto Z
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gG
	if gG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if R != 0 {
		goto cW
	}
	bH = 3164
cX:
	if R != 0 {
		goto cY
	}
	bI = gp
cZ:
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	dm = o1
c0:
	aX = *(*int32)(unsafe.Add(a, uint32(dm)))
	if aX == 0 {
		goto c1
	}
	o2 = m.G5
	if aX != o2 {
		goto c2
	}
c1:
	gH = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if gH != 0 {
		dm = gH
		goto c0
	}
	dn = 0
	aY = dn
	x = dn
	y = dn
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	gK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gK {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gK + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	bl = m.Env.PyObject_VectorcallMethod(m, o5, b+128, int32(-2147483646), int32(0))
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gL {
		goto aW
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gM
	if gM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aW:
	o6 = m.G1
	if bl == 0 {
		goto c5
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gN {
		goto aX
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gO
	if gO != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aX:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gP
	if x == gP {
		goto aa
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gQ {
		goto aa
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gR
	if gR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	if aY == 0 {
		goto ab
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gS {
		goto ab
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gT
	if gT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ab:
	if y == 0 {
		goto ac
	}
	gU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gU {
		goto ac
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gV
	if gV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	o7 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[653])))
	gW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gW {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gW + 1
c6:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gX
	gY = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[627])))
	dp = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[654])))
	o9 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, o8, dp, o9)
	a = m.M
	if bK == gX {
		goto c7
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gZ {
		aI = bK
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = gZ + 1
	aI = bK
aY:
	qk = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ql = m.G43
	if qk == ql {
		goto c8
	}
	bQ = aI
	iH = 0
	iI = fn
	iJ = -2147483647
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iH
	qm = Fn7958(m, bQ, iI, iJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = qm
	cA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cA == 0 {
		goto ad
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iK {
		goto ad
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = iL
	if iL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	iM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iM {
		goto aZ
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iN
	if iN != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aZ:
	qn = m.G1
	iO = 3183
	bR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bR != 0 {
		goto da
	}
	iP = 0
	cS = qn + 1698
	cT = iO
	cU = iP
	cV = iP
	cW = aO
	goto n
cA:
	gw = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[649])))
	bk = m.Env.PyNumber_InPlaceAdd(m, bj, oV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bk
	if bk == 0 {
		mW = gw + 1698
		goto aN
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gx {
		goto a0
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gy
	if gy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a0:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dk
	oW = Fn8201(m, l1, -1, bk, 1)
	a = m.M
	oX = m.G1
	if !(dk <= oW) {
		bb = oX + 1698
		bc = 3165
		bd = dk
		be = v
		bf = w
		goto d
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gz {
		goto a1
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gA
	if gA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	goto aS
cW:
	bH = c2
	goto cX
cY:
	bI = c1
	goto cZ
c2:
	gI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gI {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = gI + 1
db:
	do = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < gJ {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = gJ + 1
dc:
	o3 = m.Env.PyException_GetTraceback(m, aX)
	a = m.M
	aY = aX
	x = do
	y = o3
	goto c3
o:
	bq = Fn8133(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bq
	qx = m.G1
	dQ = 3184
	if bq != 0 {
		goto dd
	}
	e2 = qx + 1698
	e3 = bG
a2:
	goto cx
a3:
	bo = bI
	bp = bH
	p = a3
	aT = u
	S = ac
	T = l3
	goto o
ae:
	bo = dL
	bp = dM
	p = dN
	aT = dK
	S = dO
	T = dP
	goto o
a4:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dK = iY
	dL = iZ
	dM = i0
	dN = i1
	dO = i2
	dP = i3
	goto ae
p:
	iv = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = aY
	if cy == 0 {
		goto af
	}
	iw = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iw {
		goto af
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ix
	if ix != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
af:
	if x == 0 {
		goto ag
	}
	iy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iy {
		goto ag
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iz
	if iz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	iA = 0
	if y == iA {
		goto ah
	}
	iB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iB {
		goto ah
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iC
	if iC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	cS = cv
	cT = cw
	cU = iA
	cV = cu
	cW = cx
	goto n
g:
	cu = 0
	cv = bO
	cw = bP
	cx = dr
	goto p
a5:
	bO = a0
	bP = aZ
	goto g
ai:
	py = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[655])))
	pz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(pz)+72))
	if hg == 0 {
		goto de
	}
	pA = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, aG, hf)
	a = m.M
	aH = pA
df:
	pC = m.G1
	dy = 3173
	if aH != 0 {
		goto dg
	}
	cu = aG
	cv = pC + 1698
	cw = dy
	cx = dr
	goto p
c7:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto a6
	}
	pt = m.G1
	pu = m.G11
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_GivenExceptionMatches(m, hc, pv)
	a = m.M
	if pw != 0 {
		goto dh
	}
	he = pt + 1698
di:
	cS = he
	cT = 3183
	cU = 0
	cV = bG
	cW = aO
	goto n
c5:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dq
	cm = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cm == dq {
		goto aj
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < g0 {
		goto aj
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = g1
	if g1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aj:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	pa = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(bJ)+88))
	pb = m.G85
	g3 = 3169
	if g2 == 0 {
		bO = pa + 1698
		bP = g3
		goto g
	}
	if bl != 0 {
		goto dj
	}
	aZ = 3169
dk:
	if bl != 0 {
		goto dl
	}
	a0 = o6 + 1698
dm:
	a1 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(pb)))
	if a1 == aP {
		goto ak
	}
	pc = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(pc)+84))
	if g4&67108864 == 0 {
		goto dn
	}
	pd = Fn8226(m, a1, aP)
	a = m.M
	dv = pd
a7:
	if dv == 0 {
		goto a5
	}
ak:
	dw = m.G1
	Fn7966(m, dw+19794, aZ, a0)
	a = m.M
	Fn8126(m, bJ, b+152, b+156, b+148)
	a = m.M
	pm = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[627])))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[656])))
	pn = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, pm, dx, pn)
	a = m.M
	if bL == 0 {
		goto do
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g9 {
		aG = bL
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = g9 + 1
	aG = bL
	goto ai
dj:
	aZ = bH
	goto dk
dl:
	a0 = bI
	goto dm
dn:
	pe = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+84))
	if -1 < pf {
		goto q
	}
	if -1 < g4 {
		goto q
	}
	pg = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if pg&1073741824 == 0 {
		goto q
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+87)))
	if ph&64 == 0 {
		goto q
	}
	ds = *(*int32)(unsafe.Add(a, uint32(a1)+172))
	if ds == 0 {
		goto dp
	}
	pi = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if 1 <= g5 {
		goto dq
	}
	bO = pi + 1698
	bP = g3
	goto g
q:
	pl = m.Env.PyErr_GivenExceptionMatches(m, a1, aP)
	a = m.M
	dv = pl
	goto a7
dp:
	du = a1
dr:
	if du == 0 {
		goto ds
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(du)+128))
	if g8 != aP {
		du = g8
		goto dr
	}
	goto ak
dq:
	dt = ds + 16
	g6 = g5
dt:
	pj = *(*int32)(unsafe.Add(a, uint32(dt)))
	if pj == aP {
		goto ak
	}
	g7 = g6 + -1
	if g7 != 0 {
		dt = dt + 4
		g6 = g7
		goto dt
	}
	goto a5
ds:
	pk = m.G14
	dv = base.B2i32(aP == pk)
	goto a7
do:
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha == 0 {
		goto a8
	}
	po = m.G1
	pp = m.G11
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_GivenExceptionMatches(m, ha, pq)
	a = m.M
	if pr != 0 {
		goto du
	}
	bO = po + 1698
	bP = 3173
	goto g
a8:
	ps = m.G1
	hb = Fn7969(m, dx)
	a = m.M
	if hb != 0 {
		aG = hb
		goto ai
	}
	bO = ps + 1698
	bP = 3173
	goto g
du:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
a6:
	px = m.G1
	hd = Fn7969(m, dp)
	a = m.M
	if hd != 0 {
		aI = hd
		goto aY
	}
	he = px + 1698
	goto di
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
de:
	pB = m.Env.PyObject_GetAttr(m, aG, hf)
	a = m.M
	aH = pB
	goto df
dg:
	hh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hh {
		goto a9
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hi
	if hi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a9:
	pD = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	pE = m.G43
	if pD == pE {
		goto dv
	}
	bm = 0
	hn = -2147483647
	ho = fn
	bM = aH
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	ah = Fn7958(m, bM, ho, hn)
	a = m.M
	if bm == 0 {
		goto al
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hp {
		goto al
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hq
	if hq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
al:
	hr = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hr {
		goto ba
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hs
	if hs != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ba:
	pF = m.G1
	if ah != 0 {
		goto dx
	}
	ht = 0
	cu = ht
	cv = pF + 1698
	cw = dy
	cx = ht
	goto p
dv:
	dz = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hj {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = hj + 1
dy:
	hk = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hk {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hk + 1
dz:
	hl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hl {
		goto bb
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hm
	if hm != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bb:
	bm = dA
	hn = 2
	ho = b + 128
	bM = dz
	goto dw
dx:
	pG = m.G31
	if ah == pG {
		goto bc
	}
	pH = m.G30
	if ah == pH {
		goto bc
	}
	pI = m.G5
	if ah != pI {
		goto dA
	}
bc:
	pJ = m.G31
	hw = base.B2i32(ah == pJ)
dB:
	hx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hx {
		goto bd
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hy
	if hy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	if hw == 0 {
		goto dC
	}
	pL = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[657])))
	hz = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < hz {
		cn = dB
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = hz + 1
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[657])))
	cn = pN
dD:
	hA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < hA {
		goto be
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = hB
	if hB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
be:
	pO = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[658])))
	hC = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hC {
		co = dC
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hC + 1
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[658])))
	co = pQ
dE:
	hD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hD {
		s = co
		t = cn
		goto r
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hE
	if hE == 0 {
		hI = ac
		hJ = co
		hK = cn
		goto bf
	}
	s = co
	t = cn
r:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cq == 0 {
		goto am
	}
	hL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hL {
		goto am
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hM
	if hM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
am:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hN
	cr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cr == hN {
		goto an
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hO {
		goto an
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = hP
	if hP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
an:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hQ
	cs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cs == hQ {
		goto ao
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hR {
		goto ao
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hS
	if hS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ao:
	hT = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = aY
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hU
	if ct == hU {
		goto ap
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hV {
		goto ap
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hW
	if hW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ap:
	if x == 0 {
		goto aq
	}
	hX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hX {
		goto aq
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hY
	if hY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aq:
	if y == 0 {
		goto ar
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hZ {
		goto ar
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h0
	if h0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	h1 = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[627])))
	dE = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[659])))
	pV = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, pU, dE, pV)
	a = m.M
	if bN == 0 {
		goto dF
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < h2 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = h2 + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	a2 = bN
dH:
	p1 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[660])))
	p2 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if h6 == 0 {
		goto dI
	}
	p3 = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, a2, h5)
	a = m.M
	z = p3
dJ:
	p5 = m.G1
	h7 = 0
	h8 = 3179
	if z != 0 {
		goto dK
	}
	bb = p5 + 1698
	bc = h8
	bd = h7
	be = s
	bf = t
	goto d
dA:
	pK = m.G1
	hu = 0
	hv = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if hu <= hv {
		hw = hv
		goto dB
	}
	cu = hu
	cv = pK + 1698
	cw = dy
	cx = ah
	goto p
bf:
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
	s = hJ
	t = hK
	goto r
dC:
	pR = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[661])))
	hF = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hF {
		cp = dD
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = hF + 1
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[661])))
	cp = pT
dL:
	hG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if !(hG <= 1073741823) {
		s = ac
		t = cp
		goto r
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = hH
	if hH != 0 {
		s = ac
		t = cp
		goto r
	}
	hI = l3
	hJ = ac
	hK = cp
	goto bf
dF:
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 == 0 {
		goto bg
	}
	pW = m.G11
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_GivenExceptionMatches(m, h3, pX)
	a = m.M
	if pY != 0 {
		goto dM
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h4
	pZ = m.G1
	bb = pZ + 1698
	bc = 3179
	bd = h4
	be = s
	bf = t
	goto d
bg:
	dF = Fn7969(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dF
	p0 = m.G1
	if dF != 0 {
		a2 = dF
		goto dH
	}
	bb = p0 + 1698
	bc = 3179
	bd = 0
	be = s
	bf = t
	goto d
dM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
dI:
	p4 = m.Env.PyObject_GetAttr(m, a2, h5)
	a = m.M
	z = p4
	goto dJ
dK:
	h9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h9 {
		goto bh
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ia
	if ia != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	ib = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ib {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ib + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	ic = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[662])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p6
	aQ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[663])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aQ
	if aQ == 0 {
		il = z
		goto dO
	}
	id = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < id {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = id + 1
dP:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[664])))
	aR = m.Env.PyObject_VectorcallMethod(m, p8, b+128, int32(-2147483646), aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	ie = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ie {
		goto bi
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ig
	if ig != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ih {
		goto bj
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ii
	if ii != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ij = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ij {
		goto bk
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ik
	if ik != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bk:
	if aR != 0 {
		goto dQ
	}
	il = 0
dO:
	p9 = m.G1
	e4 = p9 + 1698
	e5 = h8
	e6 = h7
	e7 = 0
	e8 = il
	e9 = s
	fa = t
	goto aJ
dQ:
	if u == 0 {
		goto as
	}
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < im {
		goto as
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = in
	if in != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	qa = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[665])))
	io = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < io {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = io + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	aS = m.Env.PyObject_VectorcallMethod(m, qc, b+128, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS
	ip = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ip {
		goto bl
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iq
	if iq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bl:
	qd = m.G1
	if aS != 0 {
		goto dS
	}
	iu = qd + 1698
dT:
	dH = 0
	an = j
	H = b
	ao = i
	ap = aC
	aq = iu
	I = f
	ar = 3181
	J = 0
	K = dH
	L = dH
	N = dH
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = aR
	ay = s
	az = t
	aA = h
	aB = r
	goto b
dS:
	ir = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	qe = m.G17
	if ir == qe {
		goto dU
	}
	qf = m.G5
	if aS != qf {
		dG = m.G1
		qg = *(*int32)(unsafe.Add(a, uint32(ir)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = dG + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = qg
		qh = m.G10
		qi = *(*int32)(unsafe.Add(a, uint32(qh)))
		qj = m.Env.PyErr_Format(m, qi, dG+24481, b+48)
		a = m.M
		iu = dG + 1698
		goto dT
	}
dU:
	if r == 0 {
		dK = aR
		dL = a0
		dM = aZ
		dN = aS
		dO = s
		dP = t
		goto ae
	}
	is = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < is {
		dK = aR
		dL = a0
		dM = aZ
		dN = aS
		dO = s
		dP = t
		goto ae
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = it
	if it == 0 {
		iY = aR
		iZ = a0
		i0 = aZ
		i1 = aS
		i2 = s
		i3 = t
		goto a4
	}
	bo = a0
	bp = aZ
	p = aS
	aT = aR
	S = s
	T = t
	goto o
c8:
	cz = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cz
	dI = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iD {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = iD + 1
dV:
	iE = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < iE {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = iE + 1
dW:
	iF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iF {
		goto bm
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iG
	if iG != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bm:
	bQ = dI
	iH = cz
	iI = b + 128
	iJ = 2
	goto c9
da:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	a3 = m.Env.PyObject_VectorcallMethod(m, qp, b+128, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a3
	iQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iQ {
		goto bn
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iR
	if iR != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bn:
	iS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iS {
		goto bo
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iT
	if iT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bo:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = iU
	qq = m.G1
	if a3 == 0 {
		mU = qq + 1698
		goto aO
	}
	iV = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	qr = m.G17
	if iV == qr {
		goto dX
	}
	qs = m.G5
	if a3 != qs {
		dJ = m.G1
		qt = *(*int32)(unsafe.Add(a, uint32(iV)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = dJ + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = qt
		qu = m.G10
		qv = *(*int32)(unsafe.Add(a, uint32(qu)))
		qw = m.Env.PyErr_Format(m, qv, dJ+24481, b+64)
		a = m.M
		mU = dJ + 1698
		goto aO
	}
dX:
	if r == 0 {
		goto a3
	}
	iW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iW {
		goto a3
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iX
	if iX != 0 {
		bo = bI
		bp = bH
		p = a3
		aT = u
		S = ac
		T = l3
		goto o
	}
	iY = u
	iZ = bI
	i0 = bH
	i1 = a3
	i2 = ac
	i3 = l3
	goto a4
dd:
	qy = m.G1
	i4 = m.Env.PyObject_Size(m, bq)
	a = m.M
	if i4 == -1 {
		e2 = qy + 1698
		e3 = bG
		goto a2
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < i5 {
		goto bp
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = i6
	if i6 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bp:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	qz = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if i7 == -1 {
		D = qz + 1698
		E = dQ
		F = aU
		G = 0
		goto a
	}
	q = m.Env.PyLong_FromSsize_t(m, i4+i7+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	qA = m.G1
	if q == 0 {
		D = qA + 1698
		E = dQ
		F = aU
		G = 0
		goto a
	}
	qB = m.G5
	if q == qB {
		goto bq
	}
	dR = 0
	if q == j {
		aJ = q
		a4 = dR
		goto e
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qC = m.G36
	if i8 != qC {
		goto dY
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bS != dS {
		goto dZ
	}
	bT = int32(uint32(bS) >> 3)
d0:
	if bT == 0 {
		aJ = q
		a4 = dR
		goto e
	}
	if bT == 1 {
		goto d1
	}
	je = bT << 2
	dU = bT
	dV = j + 8 + je
	dW = q + je + 8
d2:
	qD = *(*int32)(unsafe.Add(a, uint32(dW)))
	qE = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = qD - qE
	if uint32(dU) < 2 {
		bU = dX
		goto br
	}
	jf = -4
	if dX == 0 {
		dU = dU + -1
		dV = dV + jf
		dW = dW + jf
		goto d2
	}
	bU = dX
br:
	if bU == 0 {
		aJ = q
		a4 = dR
		goto e
	}
	if bS&2 != 0 {
		goto d3
	}
	jh = bU
d4:
	ji = jh
d5:
	aJ = q
	a4 = int32(uint32(ji) >> 31)
e:
	jj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jj {
		goto bs
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jk
	if jk != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bs:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jl
	if a4 == jl {
		goto d6
	}
	br = Fn8133(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = br
	qN = m.G1
	cB = 3185
	if br != 0 {
		goto d7
	}
	D = qN + 1698
	E = cB
	F = aU
	G = 0
	goto a
d1:
	qL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	qM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bU = qL - qM
	goto br
bt:
	qJ = m.G1
	jg = 0
	if jg <= dY {
		goto d8
	}
	e2 = qJ + 1698
	e3 = jg
	goto a2
bq:
	qH = m.Env.PyObject_RichCompare(m, q, j, int32(0))
	a = m.M
	qI = Fn8148(m, qH)
	a = m.M
	dY = qI
	goto bt
dY:
	qF = m.G35
	if i8 != qF {
		goto bq
	}
	qG = Fn8361(m, q, j)
	a = m.M
	dY = qG
	goto bt
dZ:
	i9 = 3
	dT = bS & i9
	ja = dS & i9
	if !(uint32(dT) <= uint32(ja)) {
		aJ = q
		a4 = 1
		goto e
	}
	if !(uint32(ja) <= uint32(dT)) {
		aJ = q
		a4 = 0
		goto e
	}
	jb = 3
	jc = int32(uint32(bS) >> (uint(jb) % 32))
	jd = (jc - int32(uint32(dS)>>(uint(jb)%32))) * (1 - dT)
	if jd != 0 {
		ji = jd
		goto d5
	}
	bT = jc
	goto d0
d8:
	qK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aJ = qK
	a4 = dY
	goto e
d3:
	jh = 0 - bU
	goto d4
bu:
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	aL = i
	c1 = bo
	aM = cl
	c2 = bp
	r = p
	u = aT
	v = S
	w = T
	aN = h
	goto aD
d9:
	q2 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[666])))
	jI = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < jI {
		d5 = d4
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = jI + 1
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[666])))
	d5 = q4
ea:
	if aa == 0 {
		goto at
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jJ {
		goto at
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jK
	if jK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
at:
	jL = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[667])))
	d6 = m.Env.PyNumber_Add(m, T, q5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d6
	if d6 != 0 {
		goto eb
	}
	d7 = 0
	eN = j
	eO = i
	eP = aC
	eQ = jL + 1698
	eR = 3193
	eS = bV
	eT = d7
	eU = d7
	eV = d7
	eW = aD
	eX = aE
	eY = aF
	eZ = P
	e0 = aT
	e1 = d5
bv:
	an = eN
	H = b
	ao = eO
	ap = eP
	aq = eQ
	I = f
	ar = eR
	J = eS
	K = eT
	L = eU
	N = eV
	as = eW
	at = eX
	au = eY
	av = eZ
	aw = e1
	ax = e0
	ay = S
	az = T
	aA = h
	aB = p
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	aL = i
	c1 = bo
	aM = cl
	c2 = bp
	r = p
	u = aT
	v = S
	w = T
	aN = h
	goto aD
d6:
	qS = m.G1
	d0 = 3187
	jt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jt != -1 {
		goto ec
	}
	D = qS + 1698
	E = d0
	F = aU
	G = 0
	goto a
d7:
	jm = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[668])))
	bs = m.Env.PyNumber_Add(m, br, qO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bs
	if bs == 0 {
		D = jm + 1698
		E = cB
		F = aU
		G = 0
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jn {
		goto bw
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jo
	if jo != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bw:
	bt = m.Env.PyNumber_Add(m, bs, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	qP = m.G1
	if bt == 0 {
		D = qP + 1698
		E = cB
		F = aU
		G = 0
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jp {
		goto bx
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jq
	if jq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bx:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dZ
	qQ = Fn8201(m, l1, -1, bt, 1)
	a = m.M
	qR = m.G1
	if !(dZ <= qQ) {
		D = qR + 1698
		E = cB
		F = dZ
		G = 0
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jr {
		goto s
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = js
	if js != 0 {
		goto s
	}
	mS = bt
	goto bu
ec:
	d1 = m.Env.PyLong_FromSsize_t(m, jt+2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	qT = m.G1
	if d1 == 0 {
		D = qT + 1698
		E = d0
		F = aU
		G = 0
		goto a
	}
	qU = m.G1
	bV = 0
	ju = Fn8342(m, d1, j)
	a = m.M
	if !(bV <= ju) {
		D = qU + 1698
		E = d0
		F = bV
		G = 0
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jv = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jv {
		goto by
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = jw
	if jw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
by:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jx
	if ju == jx {
		goto d9
	}
	jy = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[668])))
	ai = m.Env.PyUnicode_Concat(m, qV, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	d3 = 3188
	if ai == 0 {
		D = jy + 1698
		E = d3
		F = bV
		G = 0
		goto a
	}
	qW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qX = m.G20
	if qW != qX {
		goto ed
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if jz <= cC {
		goto bz
	}
	if cC <= jz>>1 {
		goto bz
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jA {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = jA + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cC + 1
	qY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(qY+cC<<2))) = ai
t:
	jG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jG {
		goto s
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jH
	if jH == 0 {
		mS = ai
		goto bu
	}
	goto s
ed:
	jC = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l1
	jD = 0
	cD = m.Env.PyObject_VectorcallMethod(m, q1, b+128, int32(-2147483646), jD)
	a = m.M
	if cD != 0 {
		goto ef
	}
	D = jC + 1698
	E = d3
	F = jD
	G = 0
	goto a
bz:
	qZ = m.G1
	jB = 0
	q0 = m.Env.PyList_Append(m, l1, ai)
	a = m.M
	if jB <= q0 {
		goto t
	}
	D = qZ + 1698
	E = d3
	F = jB
	G = 0
	goto a
ef:
	jE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jE {
		goto t
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jF
	if jF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	goto t
eb:
	if P == 0 {
		goto au
	}
	jM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jM {
		goto au
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jN
	if jN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	U = j
	e = i
	ad = aC
	aj = aD
	ae = aE
	ak = aF
	al = aT
	c = d5
	V = d6
u:
	q6 = m.G31
	if e == q6 {
		goto bA
	}
	q7 = m.G30
	if e == q7 {
		goto bA
	}
	q8 = m.G5
	if e != q8 {
		goto eg
	}
bA:
	q9 = m.G31
	jQ = base.B2i32(e == q9)
eh:
	if jQ != 0 {
		goto ei
	}
	j = U
	fo = e
	aC = ad
	fp = bo
	fq = cl
	fr = bp
	aD = aj
	aE = ae
	aF = ak
	P = V
	aa = c
	fs = p
	ft = al
	fu = S
	fv = T
	fw = h
	goto cj
av:
	eN = eB
	eO = e
	eP = eC
	eQ = eD
	eR = eE
	eS = eF
	eT = eG
	eU = eH
	eV = eI
	eW = eJ
	eX = eK
	eY = eL
	eZ = V
	e0 = eM
	e1 = c
	goto bv
bB:
	eB = U
	eC = ad
	eD = mN
	eE = mO
	eF = mP
	eG = mQ
	eH = mR
	eI = 0
	eJ = aj
	eK = ae
	eL = ak
	eM = al
	goto av
v:
	mN = cO
	mO = cP
	mP = cQ
	mQ = cR
	mR = 0
	goto bB
aw:
	cO = eA
	cP = cE
	cQ = bV
	cR = 0
	goto v
ax:
	ez = 0
	eB = ev
	eC = ad
	eD = ew
	eE = ex
	eF = ez
	eG = ey
	eH = ez
	eI = ez
	eJ = aj
	eK = ae
	eL = g
	eM = al
	goto av
bC:
	an = A
	H = b
	ao = e
	ap = d
	aq = mH
	I = f
	ar = mI
	J = mJ
	K = bX
	L = mK
	N = mL
	as = mM
	at = X
	au = g
	av = V
	aw = c
	ax = a7
	ay = S
	az = T
	aA = h
	aB = p
	goto b
bD:
	mH = mD
	mI = mE
	mJ = mF
	mK = mG
	mL = 0
	mM = k
	goto bC
bE:
	mD = mA
	mE = mB
	mF = mC
	mG = 0
	goto bD
bF:
	eB = A
	eC = ms
	eD = mt
	eE = mu
	eF = mv
	eG = mw
	eH = mx
	eI = 0
	eJ = my
	eK = X
	eL = g
	eM = mz
	goto av
f:
	mr = 0
	ms = d
	mt = bA
	mu = bB
	mv = mr
	mw = mr
	mx = bC
	my = k
	mz = l
	goto bF
bG:
	ms = mk
	mt = ml
	mu = mm
	mv = mn
	mw = mo
	mx = 0
	my = mp
	mz = mq
	goto bF
bH:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eu
	tj = m.G1
	mk = mh
	ml = tj + 1698
	mm = 3204
	mn = eu
	mo = eu
	mp = mi
	mq = mj
	goto bG
ej:
	te = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = te
	tf = m.G1
	tg = m.G10
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = m.Env.PyErr_Format(m, th, tf+67404, b)
	a = m.M
	mh = cK
	mi = cL
	mj = cM
	goto bH
eg:
	ra = m.G1
	jO = 0
	jP = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if jO <= jP {
		jQ = jP
		goto eh
	}
	cO = ra + 1698
	cP = 3194
	cQ = 0
	cR = jO
	goto v
ei:
	rb = m.G1
	cE = 3195
	jR = m.Env.PyObject_Size(m, h)
	a = m.M
	if jR == -1 {
		eA = rb + 1698
		goto aw
	}
	rc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rd = m.G17
	if rc != rd {
		goto ek
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jS {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jS + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	bW = c
em:
	rf = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if jT != -1 {
		goto en
	}
	eA = rf + 1698
	goto aw
ek:
	d8 = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d8
	re = m.G1
	if d8 != 0 {
		bW = d8
		goto em
	}
	eA = re + 1698
	goto aw
en:
	jU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jU {
		goto bI
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jV
	if jV != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bI:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cF
	rg = m.G1
	jW = m.Env.PyObject_Size(m, V)
	a = m.M
	if jW == -1 {
		cO = rg + 1698
		cP = cE
		cQ = 0
		cR = cF
		goto v
	}
	cG = m.Env.PyLong_FromSsize_t(m, jR+jT+jW+3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	rh = m.G1
	if cG == 0 {
		cO = rh + 1698
		cP = cE
		cQ = 0
		cR = cF
		goto v
	}
	ri = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	rj = m.G36
	if ri == rj {
		g = cG
		goto bJ
	}
	rk = m.G1
	jX = 0
	rl = Fn8251(m, b+148)
	a = m.M
	if jX <= rl {
		goto eo
	}
	jY = 0
	mN = rk + 1698
	mO = cE
	mP = jY
	mQ = jY
	mR = jX
	goto bB
bJ:
	if ak == 0 {
		goto ay
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jZ {
		goto ay
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j0
	if j0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ay:
	j1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rn = m.G36
	ro = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[669])))
	if j1 != rn {
		goto ep
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d9&1 == 0 {
		goto eq
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < j2 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = j2 + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	j7 = bu
es:
	rz = m.G1
	bX = 0
	j8 = Fn8357(m, U, j7)
	a = m.M
	if bX <= j8 {
		goto et
	}
	j9 = rz + 1698
	ka = bX
eu:
	ev = U
	ew = j9
	ex = 3196
	ey = ka
	goto ax
eo:
	rm = *(*int32)(unsafe.Add(a, uint32(b)+148))
	g = rm
	goto bJ
et:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < kb {
		goto bK
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = kc
	if kc != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bK:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kd
	if j8 == kd {
		A = U
		goto ev
	}
	rA = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[670])))
	ke = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ke {
		kf = eb
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = ke + 1
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[670])))
	kf = rC
ew:
	kg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kg {
		goto bL
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kh
	if kh != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bL:
	A = kf
ev:
	B = Fn8341(m, A, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	rD = m.G1
	ki = 3202
	if B != 0 {
		goto ex
	}
	ev = A
	ew = rD + 1698
	ex = ki
	ey = bX
	goto ax
h:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	ry = m.G1
	if a5 != 0 {
		j7 = a5
		goto es
	}
	j9 = ry + 1698
	ka = cF
	goto eu
ey:
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if j3 != 0 {
		goto ez
	}
	j6 = j5
eA:
	rx = m.Env.PyLong_FromLong(m, j6+3)
	a = m.M
	a5 = rx
	goto h
ep:
	ru = m.G35
	if j1 != ru {
		goto eB
	}
	tt = *(*float64)(unsafe.Add(a, uint32(g)+8))
	rv = m.Env.PyFloat_FromDouble(m, base.F64_add(tt, float64(3)))
	a = m.M
	a5 = rv
	goto h
eq:
	j3 = d9 & 2
	j4 = int32(uint32(d9) >> 3)
	if j4 == 1 {
		goto ey
	}
	if j4 != 2 {
		goto eC
	}
	tl = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	tm = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	nW = tl<<30 | tm
	if j3 != 0 {
		goto eD
	}
	nX = nW
eE:
	rp = m.Env.PyLong_FromLongLong(m, nX+3)
	a = m.M
	a5 = rp
	goto h
eC:
	rq = m.G36
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+48))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	rt = m.T0[rs].(func(*base.Module, int32, int32) int32)(m, g, bu)
	a = m.M
	a5 = rt
	goto h
eD:
	nX = 0 - nW
	goto eE
eB:
	rw = m.Env.PyNumber_Add(m, g, bu)
	a = m.M
	a5 = rw
	goto h
ez:
	j6 = 0 - j5
	goto eA
ex:
	kj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rE = m.G36
	rF = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[671])))
	if kj != rE {
		goto eF
	}
	ec = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ec&1 == 0 {
		goto eG
	}
	rG = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	W = rG
i:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	rQ = m.G1
	if W != 0 {
		goto eH
	}
	ev = A
	ew = rQ + 1698
	ex = ki
	ey = bX
	goto ax
eI:
	kn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if kl != 0 {
		goto eJ
	}
	ko = kn
eK:
	rP = m.Env.PyLong_FromLong(m, ko+-2)
	a = m.M
	W = rP
	goto i
eF:
	rM = m.G35
	if kj != rM {
		goto eL
	}
	tu = *(*float64)(unsafe.Add(a, uint32(B)+8))
	rN = m.Env.PyFloat_FromDouble(m, base.F64_add(tu, float64(-2)))
	a = m.M
	W = rN
	goto i
eG:
	kl = ec & 2
	km = int32(uint32(ec) >> 3)
	if km == 1 {
		goto eI
	}
	if km != 2 {
		goto eM
	}
	tn = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	to = int64(*(*uint32)(unsafe.Add(a, uint32(B)+12)))
	nY = tn<<30 | to
	if kl != 0 {
		goto eN
	}
	nZ = nY
eO:
	rH = m.Env.PyLong_FromLongLong(m, nZ+-2)
	a = m.M
	W = rH
	goto i
eM:
	rI = m.G36
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+48))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+4))
	rL = m.T0[rK].(func(*base.Module, int32, int32) int32)(m, B, kk)
	a = m.M
	W = rL
	goto i
eN:
	nZ = 0 - nY
	goto eO
eL:
	rO = m.Env.PyNumber_Subtract(m, B, kk)
	a = m.M
	W = rO
	goto i
eJ:
	ko = 0 - kn
	goto eK
eH:
	kp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kp {
		goto bM
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kq
	if kq != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	kr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kr {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = kr + 1
eP:
	if ad == 0 {
		goto az
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ks {
		goto az
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kt
	if kt != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
az:
	X = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ku = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ku {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ku + 1
eQ:
	if ae == 0 {
		goto aA
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kv {
		goto aA
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kw
	if kw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aA:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+152))
	kx = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < kx {
		goto bN
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ky
	if ky != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
bN:
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kz
	ee = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+56))
	if ef == kz {
		cK = W
		cL = aj
		cM = al
		cN = ee
		goto w
	}
	rR = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	if rR == 0 {
		cK = W
		cL = aj
		cM = al
		cN = ee
		goto w
	}
	a6 = aj
	d = W
	kA = ef + 4
	a7 = al
eR:
	kB = m.G5
	bY = m.Env.PySlice_New(m, kB, d, kB)
	a = m.M
	if bY != 0 {
		goto eS
	}
	mh = d
	mi = a6
	mj = a7
	goto bH
w:
	goto ej
bO:
	cK = am
	cL = k
	cM = l
	cN = es
	goto w
eS:
	rS = *(*int32)(unsafe.Add(a, uint32(kA)))
	k = m.T0[rS].(func(*base.Module, int32, int32) int32)(m, e, bY)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kC {
		goto bP
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kD
	if kD != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	rT = m.G1
	if k == 0 {
		eg = 0
		mH = rT + 1698
		mI = 3204
		mJ = eg
		mK = eg
		mL = eg
		mM = a6
		goto bC
	}
	if a6 == 0 {
		goto aB
	}
	kE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kE {
		goto aB
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kF
	if kF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aB:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kG
	kH = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[627])))
	eh = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[659])))
	rV = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, rU, eh, rV)
	a = m.M
	if bZ == kG {
		goto eT
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kI {
		aK = bZ
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kI + 1
	aK = bZ
bQ:
	r1 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[660])))
	r2 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(r2)+72))
	if kN == 0 {
		goto eU
	}
	r3 = m.T0[kN].(func(*base.Module, int32, int32) int32)(m, aK, kM)
	a = m.M
	C = r3
eV:
	r5 = m.G1
	kO = 3205
	if C != 0 {
		goto eW
	}
	mD = r5 + 1698
	mE = kO
	mF = 0
	mG = aK
	goto bD
eT:
	kJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kJ == 0 {
		goto bR
	}
	rW = m.G1
	rX = m.G11
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_GivenExceptionMatches(m, kJ, rY)
	a = m.M
	if rZ != 0 {
		goto eX
	}
	kL = rW + 1698
eY:
	mA = kL
	mB = 3205
	mC = 0
	goto bE
bR:
	r0 = m.G1
	kK = Fn7969(m, eh)
	a = m.M
	if kK != 0 {
		aK = kK
		goto bQ
	}
	kL = r0 + 1698
	goto eY
eX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bR
eU:
	r4 = m.Env.PyObject_GetAttr(m, aK, kM)
	a = m.M
	C = r4
	goto eV
eW:
	kP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kP {
		goto bS
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kQ
	if kQ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	kR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kR {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = kR + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	kS = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[662])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r6
	a8 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[663])))
	if a8 != 0 {
		goto e0
	}
	k0 = C
e1:
	r9 = m.G1
	mA = r9 + 1698
	mB = kO
	mC = k0
	goto bE
e2:
	if a7 == 0 {
		goto aC
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < k1 {
		goto aC
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = k2
	if k2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ei
	sa = m.G1
	ej = 3207
	k3 = m.Env.PyObject_Size(m, l)
	a = m.M
	if k3 != -1 {
		goto e3
	}
	bA = sa + 1698
	bB = ej
	bC = ei
	goto f
e0:
	kT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kT {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = kT + 1
e4:
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[664])))
	l = m.Env.PyObject_VectorcallMethod(m, r8, b+128, int32(-2147483646), a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	kU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kU {
		goto bT
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kV
	if kV != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	kW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kW {
		goto bU
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kX
	if kX != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bU:
	kY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kY {
		goto bV
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kZ
	if kZ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bV:
	if l != 0 {
		goto e2
	}
	k0 = 0
	goto e1
e3:
	bv = m.Env.PyLong_FromSsize_t(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	sb = m.G1
	if bv == 0 {
		bA = sb + 1698
		bB = ej
		bC = ei
		goto f
	}
	sc = m.G1
	aV = 0
	k4 = Fn8342(m, bv, X)
	a = m.M
	if !(aV <= k4) {
		bA = sc + 1698
		bB = ej
		bC = aV
		goto f
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < k5 {
		goto bW
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = k6
	if k6 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if k4 != 0 {
		goto e5
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sd = m.G36
	se = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[672])))
	if k7 != sd {
		goto e6
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ek&1 == 0 {
		goto e7
	}
	sf = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	am = sf
j:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	tc = m.G1
	if am != 0 {
		goto e8
	}
	bA = tc + 1698
	bB = 3209
	bC = aV
	goto f
bX:
	mk = d
	ml = mc
	mm = el
	mn = 0
	mo = md
	mp = k
	mq = l
	goto bG
bY:
	lz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lz {
		goto bZ
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lA
	if lA != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bZ:
	lB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(lC)+56))
	if eq == lB {
		goto b0
	}
	sU = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if sU == 0 {
		goto b0
	}
	lD = m.G5
	b0 = m.Env.PySlice_New(m, d, lD, lD)
	a = m.M
	if b0 == 0 {
		goto b1
	}
	sV = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	Z = m.T0[sV].(func(*base.Module, int32, int32) int32)(m, e, b0)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < lE {
		goto b2
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = lF
	if lF != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Z
	sW = m.G1
	if Z != 0 {
		goto e9
	}
	lG = 0
	lH = sW + 1698
	lI = 3214
	lJ = lG
	lK = lG
	lL = aV
fa:
	an = A
	H = b
	ao = e
	ap = d
	aq = lH
	I = f
	ar = lI
	J = lJ
	K = lK
	L = lL
	N = 0
	as = k
	at = X
	au = g
	av = aW
	aw = ba
	ax = l
	ay = S
	az = T
	aA = h
	aB = p
	goto b
fb:
	lx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k9 != 0 {
		goto fc
	}
	ly = lx
fd:
	sT = m.Env.PyLong_FromLong(m, ly+-1)
	a = m.M
	am = sT
	goto j
e5:
	so = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[673])))
	lb = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lb {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = lb + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	Y = m.Env.PyObject_VectorcallMethod(m, sq, b+128, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	lc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lc {
		goto b3
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ld
	if ld != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
b3:
	sr = m.G1
	el = 3210
	if Y != 0 {
		goto ff
	}
	bA = sr + 1698
	bB = el
	bC = aV
	goto f
e6:
	sl = m.G35
	if k7 != sl {
		goto fg
	}
	tv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	sm = m.Env.PyFloat_FromDouble(m, base.F64_add(tv, float64(-1)))
	a = m.M
	am = sm
	goto j
e7:
	k9 = ek & 2
	la = int32(uint32(ek) >> 3)
	if la == 1 {
		goto fb
	}
	if la != 2 {
		goto fh
	}
	tp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	tq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	n0 = tp<<30 | tq
	if k9 != 0 {
		goto fi
	}
	n1 = n0
fj:
	sg = m.Env.PyLong_FromLongLong(m, n1+-1)
	a = m.M
	am = sg
	goto j
fh:
	sh = m.G36
	si = *(*int32)(unsafe.Add(a, uint32(sh)+48))
	sj = *(*int32)(unsafe.Add(a, uint32(si)+4))
	sk = m.T0[sj].(func(*base.Module, int32, int32) int32)(m, d, k8)
	a = m.M
	am = sk
	goto j
fi:
	n1 = 0 - n0
	goto fj
fg:
	sn = m.Env.PyNumber_InPlaceSubtract(m, d, k8)
	a = m.M
	am = sn
	goto j
ff:
	le = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ss = m.G17
	if le == ss {
		goto fk
	}
	st = m.G5
	if Y != st {
		em = m.G1
		su = *(*int32)(unsafe.Add(a, uint32(le)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = em + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = su
		sv = m.G10
		sw = *(*int32)(unsafe.Add(a, uint32(sv)))
		sx = m.Env.PyErr_Format(m, sw, em+24481, b+32)
		a = m.M
		bA = em + 1698
		bB = el
		bC = aV
		goto f
	}
fk:
	sy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sz = m.G20
	if sy != sz {
		goto fl
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if lf <= cH {
		goto b4
	}
	if cH <= lf>>1 {
		goto b4
	}
	lg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lg {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = lg + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cH + 1
	sA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(sA+cH<<2))) = Y
x:
	lm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lm {
		goto b5
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ln
	if ln != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	sE = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[662])))
	lo = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < lo {
		aW = en
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = lo + 1
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[662])))
	aW = sG
fn:
	lp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lp {
		goto b6
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lq
	if lq != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b6:
	lr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sH = m.G36
	sI = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[672])))
	if lr != sH {
		goto fo
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eo&1 == 0 {
		goto fp
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ls {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ls + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	ba = bx
	goto bY
fl:
	li = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l1
	lj = 0
	cI = m.Env.PyObject_VectorcallMethod(m, sD, b+128, int32(-2147483646), lj)
	a = m.M
	if cI != 0 {
		goto fr
	}
	mc = li + 1698
	md = lj
	goto bX
b4:
	sB = m.G1
	lh = 0
	sC = m.Env.PyList_Append(m, l1, Y)
	a = m.M
	if lh <= sC {
		goto x
	}
	mc = sB + 1698
	md = lh
	goto bX
fr:
	lk = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lk {
		goto x
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ll
	if ll != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto x
k:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	sS = m.G1
	if a9 != 0 {
		ba = a9
		goto bY
	}
	ep = 0
	eN = A
	eO = e
	eP = d
	eQ = sS + 1698
	eR = 3213
	eS = ep
	eT = ep
	eU = aV
	eV = ep
	eW = k
	eX = X
	eY = g
	eZ = aW
	e0 = l
	e1 = c
	goto bv
fs:
	lv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if lt != 0 {
		goto ft
	}
	lw = lv
fu:
	sR = m.Env.PyLong_FromLong(m, lw+1)
	a = m.M
	a9 = sR
	goto k
fo:
	sO = m.G35
	if lr != sO {
		goto fv
	}
	tw = *(*float64)(unsafe.Add(a, uint32(c)+8))
	sP = m.Env.PyFloat_FromDouble(m, base.F64_add(tw, float64(1)))
	a = m.M
	a9 = sP
	goto k
fp:
	lt = eo & 2
	lu = int32(uint32(eo) >> 3)
	if lu == 1 {
		goto fs
	}
	if lu != 2 {
		goto fw
	}
	tr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	ts = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	n2 = tr<<30 | ts
	if lt != 0 {
		goto fx
	}
	n3 = n2
fy:
	sJ = m.Env.PyLong_FromLongLong(m, n3+1)
	a = m.M
	a9 = sJ
	goto k
fw:
	sK = m.G36
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+48))
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = m.T0[sM].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	a9 = sN
	goto k
fx:
	n3 = 0 - n2
	goto fy
fv:
	sQ = m.Env.PyNumber_InPlaceAdd(m, c, bx)
	a = m.M
	a9 = sQ
	goto k
ft:
	lw = 0 - lv
	goto fu
fc:
	ly = 0 - lx
	goto fd
e9:
	lM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lM {
		goto b7
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lN
	if lN != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	s3 = m.G31
	if Z == s3 {
		goto b8
	}
	s4 = m.G30
	if Z == s4 {
		goto b8
	}
	s5 = m.G5
	if Z != s5 {
		goto fz
	}
b8:
	s6 = m.G31
	lQ = base.B2i32(Z == s6)
fA:
	if lQ == 0 {
		U = A
		e = Z
		ad = d
		aj = k
		ae = X
		ak = g
		al = l
		c = ba
		V = aW
		goto u
	}
	by = Fn8133(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	s8 = m.G1
	lR = 3216
	if by != 0 {
		goto fB
	}
	l5 = s8 + 1698
fC:
	l6 = 0
	l7 = l5
	l8 = lR
	l9 = l6
	ma = l6
	mb = aV
fD:
	an = A
	H = b
	ao = Z
	ap = d
	aq = l7
	I = f
	ar = l8
	J = l9
	K = ma
	L = mb
	N = 0
	as = k
	at = X
	au = g
	av = aW
	aw = ba
	ax = l
	ay = S
	az = T
	aA = h
	aB = p
	goto b
b1:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cJ
	s2 = m.G1
	lH = s2 + 1698
	lI = 3214
	lJ = cJ
	lK = cJ
	lL = cJ
	goto fa
b0:
	sX = *(*int32)(unsafe.Add(a, uint32(lC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = sX
	sY = m.G1
	sZ = m.G10
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_Format(m, s0, sY+67404, b+16)
	a = m.M
	goto b1
fE:
	lZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lZ {
		U = A
		e = Z
		ad = d
		aj = k
		ae = X
		ak = g
		al = l
		c = ba
		V = aW
		goto u
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = l4
	if l4 != 0 {
		U = A
		e = Z
		ad = d
		aj = k
		ae = X
		ak = g
		al = l
		c = ba
		V = aW
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	U = A
	e = Z
	ad = d
	aj = k
	ae = X
	ak = g
	al = l
	c = ba
	V = aW
	goto u
b9:
	l7 = lV
	l8 = lW
	l9 = lX
	ma = lY
	mb = 0
	goto fD
fz:
	s7 = m.G1
	lO = 0
	lP = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if lO <= lP {
		lQ = lP
		goto fA
	}
	lV = s7 + 1698
	lW = 3215
	lX = 0
	lY = lO
	goto b9
fB:
	lS = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[649])))
	bz = m.Env.PyNumber_InPlaceAdd(m, by, s9)
	a = m.M
	if bz == 0 {
		l5 = lS + 1698
		goto fC
	}
	lT = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lT {
		goto ca
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = lU
	if lU != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ca:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = er
	ta = Fn8201(m, l1, -1, bz, 1)
	a = m.M
	tb = m.G1
	if er <= ta {
		goto fE
	}
	lV = tb + 1698
	lW = lR
	lX = bz
	lY = er
	goto b9
e8:
	me = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < me {
		goto cb
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mf
	if mf != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cb:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mg
	es = *(*int32)(unsafe.Add(a, uint32(e)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+56))
	if et == mg {
		cK = am
		cL = k
		cM = l
		cN = es
		goto w
	}
	td = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if td != 0 {
		a6 = k
		d = am
		kA = et + 4
		a7 = l
		goto eR
	}
	goto bO
	goto bO
}
