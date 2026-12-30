//go:build !arm64 && !amd64

package p24

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p23"
	"unsafe"
)

func Fn226(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn678(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn388(m, rm+4503, bv, rm+2422)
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
	Fn388(m, qX+4503, eo, qX+2422)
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
	Fn388(m, p7+4503, aa, p7+2422)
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
		rX = Fn534(m, t, F)
		a = m.M
		h = rX
		goto aF
	}
cZ:
	rY = Fn535(m, t, F)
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
	hS = Fn559(m, c, x)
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
	h0 = Fn573(m, h, l)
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
	ia = Fn630(m, k, az)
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
	iS = Fn399(m, cj, iQ, iR)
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
	ii = Fn410(m, et)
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
	is = Fn410(m, ev)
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
	iB = Fn399(m, ch, iz, iA)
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
	iL = Fn410(m, ez)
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
	aD = Fn644(m, aB, aC)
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
	p = Fn394(m, aD, aF, jm)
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
	jr = Fn559(m, p, e)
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
	d = Fn679(m, p, c)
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
	jw = Fn410(m, eC)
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
	jK = Fn410(m, eD)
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
	jV = Fn410(m, eE)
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
	kd = Fn573(m, aH, f)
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
	bD = Fn644(m, aJ, aK)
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
	mJ = Fn402(m, j, uJ)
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
	ct = Fn382(m, t2)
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
	B = Fn394(m, bD, f, kt)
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
	kw = Fn400(m, B, ts)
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
	C = Fn382(m, tu)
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
	cn = Fn393(m, f, tA, 1, eF)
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
	dt = Fn399(m, co, kF, kG)
	a = m.M
	Fn368(m, eI)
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
	i = Fn536(m, V, aM)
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
	j = Fn399(m, aN, dv, dw)
	a = m.M
	Fn368(m, cs)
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
	q = Fn627(m, aO, aP, aP, aP, b+28, aP, aP, aP)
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
	lF = Fn546(m, aQ, ua, 1)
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
	lL = Fn559(m, aR, e)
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
	cu = Fn382(m, ug)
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
	Fn368(m, l1)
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
	X = Fn382(m, uC)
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
	Fn368(m, l1)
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
	bF = Fn394(m, aS, e, lZ)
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
	cv = Fn590(m, D, bG, l7)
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
	K = Fn382(m, uu)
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
	mk = Fn399(m, cw, mi, mj)
	a = m.M
	Fn368(m, eR)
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
	my = Fn399(m, cx, mw, mx)
	a = m.M
	Fn368(m, eV)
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
	nf = Fn559(m, r, e)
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
	y = Fn547(m, aU, uN, 1, mM)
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
	mZ = Fn675(m, aV, aW)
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
	cy = Fn680(m, u, e2, -1)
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
	dC = Fn547(m, f, uW, nc, nc)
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
	bM = Fn382(m, uY)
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
	cA = Fn382(m, vj)
	a = m.M
	if cA != 0 {
		goto fB
	}
	e8 = 1782
	goto ad
fs:
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[15])))
	L = Fn382(m, u6)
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
	Fn368(m, l1)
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
	ny = Fn399(m, cz, nx, nw)
	a = m.M
	Fn368(m, e7)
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
	cB = Fn382(m, vo)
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
	Fn368(m, l1)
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
	cC = Fn382(m, vt)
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
	Fn368(m, l1)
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
	cD = Fn382(m, vx)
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
	Fn368(m, l1)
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
	Fn368(m, l1)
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
	cE = Fn382(m, vF)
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
	Fn368(m, l1)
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
	qp = Fn399(m, cM, qn, qo)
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
	qi = Fn410(m, fS)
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
func Fn5666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ae, l7, b, l8, l9, bL, ma, cJ, au, mb, ea, cK, eb, cL, ec, mc int32
	var aW, L, N, ed, ee, md, cM, me, bj, ef, eg, mf, mg, mh, eh, cN int32
	var ei, mi, cO, mj, bk, ej, ek, mk, ml, mm, el, mn, cP, mo, av, mp int32
	var em, mq, en, mr, ms, aw, mt, eo, ep, eq, er, mu, es, et, eu, ev int32
	var ew, ex, mv, ey, cQ, mw, ez, mx, my, j, mz, eA, eB, cR, mA, cS int32
	var eC, eD, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, bl, mM, mN int32
	var cT, ax, eE, cU, mO, mP, mQ, eF, aX, eG, eH, bm, mR, mS, aY, eI int32
	var eJ, mT, bM, eK, eL, mU, ay, mV, eM, mW, eN, mX, mY, D, eO, eP int32
	var mZ, m0, bN, bO, eQ, eR, eS, eT, eU, aZ, a0, eV, m1, af, eW, eX int32
	var eY, eZ, e0, e1, e2, e3, a1, ag, e4, e5, e6, e7, e8, e9, fa, c int32
	var bP, m2, cV, az, m3, fb, cW, fc, fd, y, fe, bQ, ff, fg, fh, bR int32
	var fi, fj, fk, fl, fm, fn, fo, m4, bS, aA, ah, m5, fp, m6, m7, m8 int32
	var m9, na, cX, fq, cY, fr, nb, fs, cZ, ft, nc, nd, c0, fu, k, fv int32
	var ne, fw, nf, fx, ng, nh, aB, bn, fy, ni, c1, nj, bo, fz, fA, nk int32
	var nl, nm, fB, fC, c2, fD, nn, a2, O, P, no, np, nq, nr, ns, fE int32
	var fF, fG, bT, nt, c3, aC, nu, fH, c4, fI, c5, fJ, nv, a3, Q, R int32
	var fK, fL, nw, nx, a4, fM, fN, fO, ny, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, nz, nA, nB, nC, bU, fY, fZ, c6, bV, f0, f1, f2, bW, f3 int32
	var f4, f5, nD, f6, nE, bX, bY, aD, ai, nF, f7, nG, nH, nI, nJ, nK int32
	var c7, nL, f8, c8, f9, nM, ga, c9, gb, nN, nO, da, nP, a5, gc, gd int32
	var nQ, nR, nS, nT, bp, ge, gf, gg, bq, gh, S, bZ, nU, gi, gj, gk int32
	var db, gl, br, gm, dc, nV, gn, gp, gq, gr, bs, bt, gs, gt, gu, b0 int32
	var gv, gw, gx, gy, gz, gA, a6, b1, b2, nW, nX, b3, gB, gC, gD, gE int32
	var gF, gG, dd, nY, aj, ak, gH, b4, gI, gJ, gK, gL, bu, gM, gN, gO int32
	var aE, nZ, de, aF, n0, gP, df, gQ, dg, gR, n1, aG, t, u, n2, gS int32
	var n3, gT, n4, n5, z, al, dh, gU, n6, di, n7, bv, gV, gW, n8, n9 int32
	var oa, dj, am, ob, gX, oc, gY, od, oe, aH, gZ, g0, dk, g1, g2, g3 int32
	var g4, of, dl, og, bw, g5, g6, oh, oi, oj, dm, g7, g8, aI, ok, g9 int32
	var ol, ha, om, on, an, hb, hc, hd, he, hf, hg, hh, hi, hj, dn, oo int32
	var op, do, hk, hl, hm, dp, oq, or, a7, hn, ho, hp, hq, dq, dr, hr int32
	var hs, A, ht, hu, hv, hw, hx, hy, hz, hA, ds, os, ot, ou, hB, hC int32
	var hD, l, n, b5, hE, hF, hG, hH, hI, hJ, b6, hK, hL, hM, b7, hN int32
	var hO, hP, b8, hQ, hR, hS, dt, ov, aJ, ao, ow, hT, ox, oy, oz, oA int32
	var oB, du, hU, dv, hV, oC, hW, dw, hX, oD, oE, dx, hY, hZ, b9, h0 int32
	var h1, oF, h2, oG, h3, ca, h4, h5, h6, h7, oH, bx, h8, oI, h9, oJ int32
	var oK, ap, E, dy, ia, oL, oM, oN, a8, ib, dz, ic, id, oO, ie, cb int32
	var ig, ih, ii, ij, oP, cc, oQ, ik, il, oR, oS, h, im, oT, dA, oU int32
	var by, in, io, oV, oW, oX, oY, dB, oZ, aK, o0, ip, o1, iq, o2, o3 int32
	var aL, o4, cd, ir, is, o5, it, iu, iv, iw, o6, ix, o7, iy, o8, o9 int32
	var aM, pa, pb, iz, iA, iB, iC, iD, pc, iE, pd, iF, pe, pf, o, pg int32
	var iG, dC, ph, dD, iH, iI, pi, pj, pk, pl, pm, pn, po, pp, pq, pr int32
	var ps, bz, pt, pu, dE, aN, iJ, pv, iK, pw, iL, px, py, T, pz, pA int32
	var iM, pB, iN, pC, pD, p, pE, iO, iP, dF, pF, dG, iQ, iR, pG, pH int32
	var pI, pJ, pK, pL, pM, pN, pO, pP, pQ, bA, pR, pS, aO, dH, iS, dI int32
	var pT, pU, iT, pV, pW, iU, iV, iW, iX, iY, a9, iZ, i0, i1, i2, i3 int32
	var i4, pX, pY, ba, i5, i6, pZ, i7, dJ, i8, i9, p0, p1, ja, p2, jb int32
	var p3, p4, aP, p5, jc, p6, jd, je, jf, jg, jh, p7, ji, p8, jj, p9 int32
	var qa, q, qb, dK, dL, qc, dM, jk, jl, qd, qe, qf, qg, qh, qi, qj int32
	var qk, ql, qm, qn, bB, qo, qp, dN, aQ, jm, qq, jn, qr, jo, qs, qt int32
	var U, qu, qv, jp, qw, jq, qx, qy, r, qz, jr, js, jt, dO, qA, dP int32
	var ju, jv, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, bC, qM, qN int32
	var aR, dQ, jw, dR, qO, qP, jx, qQ, qR, jy, jz, jA, jB, jC, bb, jD int32
	var jE, jF, jG, jH, jI, qS, qT, bc, jJ, jK, qU, dS, jL, jM, qV, jN int32
	var jO, jP, jQ, jR, jS, jT, qW, qX, qY, bD, jU, jV, qZ, d, e, f int32
	var ce, jW, jX, v, g, w, i, B, jY, cf, jZ, j0, j1, cg, j2, j3 int32
	var j4, ch, j5, j6, j7, ci, j8, j9, ka, kb, q0, aS, aq, q1, kc, q2 int32
	var q3, q4, q5, q6, dT, kd, ke, dU, q7, kf, dV, kg, q8, q9, dW, ra int32
	var rb, rc, kh, ki, rd, re, bE, kj, kk, rf, kl, km, kn, bd, cj, ck int32
	var rg, rh, cl, ko, kp, kq, kr, ks, kt, dX, ri, V, W, ku, cm, kv int32
	var kw, kx, ky, kz, kA, kB, kC, kD, kE, X, rj, kF, rk, kG, rl, rm int32
	var aT, kH, kI, kJ, kK, kL, kM, kN, kO, kP, cn, rn, ro, rp, rq, be int32
	var kQ, dY, dZ, kR, kS, rr, rs, rt, ru, kT, kU, kV, co, rv, rw, rx int32
	var ry, bf, kW, d0, d1, kX, kY, rz, rA, rB, rC, kZ, k0, k1, cp, rD int32
	var rE, rF, rG, bg, k2, d2, d3, k3, k4, k5, cq, rH, bh, rI, cr, k6 int32
	var k7, k8, k9, la, lb, lc, F, G, ld, C, s, bF, cs, le, lf, ct int32
	var lg, lh, li, cu, lj, lk, ll, Y, d4, rJ, lm, ln, lo, d5, lp, bG int32
	var lq, d6, lr, bH, ls, bI, lt, lu, lv, cv, lw, lx, ly, lz, lA, lB int32
	var bi, cw, cx, rK, rL, cy, lC, lD, lE, lF, lG, lH, d7, ar, lI, cz int32
	var lJ, lK, lL, lM, rM, cA, rN, lN, lO, rO, rP, H, I, J, Z, K int32
	var aa, ab, ac, cB, lP, lQ, aU, x, aV, ad, as, cC, lR, lS, cD, lT int32
	var lU, cE, lV, lW, cF, lX, lY, rQ, rR, cG, cH, d8, d9, cI, lZ, bJ int32
	var bK, at, l5, l6 int32
	_, _, _, _ = nX, rh, rI, rL
	ae = 0
	l7 = m.G0
	b = l7 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+87)))
	if l9&1 == ae {
		goto b6
	}
	bL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ma = *(*int32)(unsafe.Add(a, uint32(bL)+92))
	cJ = ma
b7:
	au = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if au == 0 {
		goto b8
	}
	mb = m.G5
	if au != mb {
		goto b9
	}
b8:
	ea = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if ea != 0 {
		cJ = ea
		goto b7
	}
	cK = 0
	aW = cK
	L = cK
	N = cK
ca:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ed
	ee = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[28])))
	cM = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[29])))
	me = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, md, cM, me)
	a = m.M
	if bj == ed {
		goto cb
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ef {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ef + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	ay = bj
cd:
	mV = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[29])))
	mW = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if eN == 0 {
		goto ce
	}
	mX = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, ay, eM)
	a = m.M
	D = mX
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	if D != 0 {
		goto cg
	}
	y = 0
f:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fe
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bQ == fe {
		goto x
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ff {
		goto x
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fg
	if fg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
x:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fh
	bR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bR == fh {
		goto y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fi {
		goto y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fj
	if fj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
y:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fk
	if y == fk {
		goto z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fl {
		goto z
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fm
	if fm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(bL)+88))
	m4 = m.G67
	bS = 42
	if fo == fn {
		ar = bS
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(m4)))
	if aA == ah {
		goto A
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(m5)+84))
	if fp&67108864 == 0 {
		goto ch
	}
	m6 = Fn5670(m, aA, ah)
	a = m.M
	c0 = m6
aO:
	if c0 == 0 {
		ar = bS
		goto n
	}
A:
	fu = m.G1
	Fn5495(m, fu+17755, 42, fu+1056)
	a = m.M
	Fn5671(m, bL, b+60, b+48, b+52)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fv {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fv + 1
ci:
	ne = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[30])))
	nf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if fx == 0 {
		goto cj
	}
	ng = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, k, fw)
	a = m.M
	aB = ng
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	bn = 44
	if aB != 0 {
		goto cl
	}
	C = bn
	s = 0
b:
	bF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cs
	if s == cs {
		goto B
	}
	le = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < le {
		goto B
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lf
	if lf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ct == 0 {
		goto C
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < lg {
		goto C
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lh
	if lh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
C:
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = li
	cu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cu == li {
		goto D
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lj {
		goto D
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lk
	if lk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
D:
	ll = *(*int32)(unsafe.Add(a, uint32(bF)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(ll)))
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(ll))) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	if Y == d4 {
		goto cm
	}
	rJ = m.G5
	if Y != rJ {
		goto cn
	}
cm:
	lm = 0
	if Y == lm {
		goto E
	}
	ln = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ln {
		goto E
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = lo
	if lo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	lr = 0
	bH = lr
	ls = lm
	bI = lr
co:
	Fn5671(m, bF, b+40, b+36, b+32)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lt {
		goto aP
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lu
	if lu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	lv = *(*int32)(unsafe.Add(a, uint32(bF)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = ls
	if cv == 0 {
		goto F
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lw {
		goto F
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lx
	if lx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
F:
	if bH == 0 {
		goto G
	}
	ly = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ly {
		goto G
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = lz
	if lz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
G:
	if bI == 0 {
		goto H
	}
	lA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < lA {
		goto H
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = lB
	if lB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
H:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cx == 0 {
		goto aQ
	}
	rK = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	if rK == bi {
		goto aQ
	}
	rL = m.Env.PyException_SetTraceback(m, cx, bi)
	a = m.M
aQ:
	cy = *(*int32)(unsafe.Add(a, uint32(bF)+88))
	*(*int32)(unsafe.Add(a, uint32(bF)+88)) = cx
	if cy == 0 {
		goto I
	}
	lC = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lC {
		goto I
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lD
	if lD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
I:
	if cw == 0 {
		goto J
	}
	lE = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lE {
		goto J
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lF
	if lF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
J:
	if bi == 0 {
		goto K
	}
	lG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lG {
		goto K
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lH
	if lH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
K:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d7
	ar = C
n:
	lI = *(*int32)(unsafe.Add(a, uint32(bL)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = aW
	if cz == 0 {
		goto L
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lJ {
		goto L
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lK
	if lK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
L:
	if L == 0 {
		goto M
	}
	lL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lL {
		goto M
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lM
	if lM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	rM = m.G1
	cA = 0
	if N != 0 {
		goto cp
	}
	H = rM + 1056
	I = ar
	J = cA
e:
	Z = H
	K = b
	aa = I
	ab = 0
	ac = J
k:
	cB = *(*int32)(unsafe.Add(a, uint32(K)+60))
	if cB == 0 {
		aU = Z
		x = K
		aV = aa
		ad = ab
		as = ac
		goto i
	}
	lP = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < lP {
		aU = Z
		x = K
		aV = aa
		ad = ab
		as = ac
		goto i
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = lQ
	if lQ != 0 {
		aU = Z
		x = K
		aV = aa
		ad = ab
		as = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	aU = Z
	x = K
	aV = aa
	ad = ab
	as = ac
i:
	cC = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if cC == 0 {
		goto N
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < lR {
		goto N
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = lS
	if lS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
N:
	cD = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if cD == 0 {
		goto O
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < lT {
		goto O
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = lU
	if lU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
O:
	cE = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if cE == 0 {
		goto P
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < lV {
		goto P
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = lW
	if lW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
P:
	cF = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if cF == 0 {
		goto Q
	}
	lX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < lX {
		goto Q
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = lY
	if lY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
Q:
	rQ = m.G1
	Fn5495(m, rQ+17755, aV, aU)
	a = m.M
	if ad != 0 {
		goto cq
	}
	bJ = x
	bK = 0
	at = as
o:
	if at == 0 {
		goto R
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < l5 {
		goto R
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = l6
	if l6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	m.G0 = bJ + 64
	return bK
aR:
	if 1073741823 < d8 {
		bJ = cG
		bK = cH
		at = cI
		goto o
	}
	lZ = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = lZ
	if lZ != 0 {
		bJ = cG
		bK = cH
		at = cI
		goto o
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	bJ = cG
	bK = cH
	at = cI
	goto o
S:
	rj = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[31])))
	rk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(rk)+72))
	if kG == 0 {
		goto cr
	}
	rl = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, X, kF)
	a = m.M
	aT = rl
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT
	if aT == 0 {
		C = bn
		s = X
		goto b
	}
	kH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kH {
		goto aS
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kI
	if kI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	kJ = 0
	kK = Fn5672(m, aB, aT)
	a = m.M
	if kK < kJ {
		C = bn
		s = kJ
		goto b
	}
	kL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kL {
		goto aT
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kM
	if kM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kN {
		goto aU
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kO
	if kO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aU:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kP
	if kK == kP {
		goto ct
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cn
	rn = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ro
	rp = m.G25
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	be = Fn5487(m, rq, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be
	Fn5460(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cn
	if be != 0 {
		goto cu
	}
	C = 45
	s = cn
	goto b
aV:
	no = m.G31
	if l3 == no {
		goto aW
	}
	np = m.G30
	if l3 == np {
		goto aW
	}
	nq = m.G5
	if l3 != nq {
		goto cv
	}
aW:
	nr = m.G31
	fG = base.B2i32(l3 == nr)
cw:
	if fG == 0 {
		goto p
	}
	bT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	c3 = nt
cx:
	aC = *(*int32)(unsafe.Add(a, uint32(c3)))
	if aC == 0 {
		goto cy
	}
	nu = m.G5
	if aC != nu {
		goto cz
	}
cy:
	fH = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if fH != 0 {
		c3 = fH
		goto cx
	}
	c4 = 0
	a3 = c4
	Q = c4
	R = c4
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	fK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fK {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fK + 1
cB:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fL
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	a4 = m.Env.PyObject_VectorcallMethod(m, nx, b+16, int32(-2147483647), fL)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fM {
		goto aX
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fN
	if fN != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fO
	ny = m.G1
	if a4 == fO {
		goto cC
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fP {
		goto aY
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fQ
	if fQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aY:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fR
	if Q == fR {
		goto T
	}
	fS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fS {
		goto T
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fT
	if fT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	if a3 == 0 {
		goto U
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fU {
		goto U
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fV
	if fV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
U:
	if R == 0 {
		goto p
	}
	fW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fW {
		goto p
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fX
	if fX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	nz = m.G31
	if l4 == nz {
		goto aZ
	}
	nA = m.G30
	if l4 == nA {
		goto aZ
	}
	nB = m.G5
	if l4 != nB {
		goto cD
	}
aZ:
	nC = m.G31
	gO = base.B2i32(l4 == nC)
cE:
	if gO != 0 {
		goto cF
	}
	h = 0
cG:
	im = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[28])))
	dA = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[29])))
	oU = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, oT, dA, oU)
	a = m.M
	if by == 0 {
		goto cH
	}
	in = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < in {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = in + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	aK = by
cJ:
	o0 = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[34])))
	o1 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(o1)+72))
	if iq == 0 {
		goto cK
	}
	o2 = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, aK, ip)
	a = m.M
	aL = o2
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	o4 = m.G1
	cd = 80
	if aL != 0 {
		goto cM
	}
	d = o4 + 1056
	e = cd
	f = h
a:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ce == 0 {
		v = d
		g = b
		w = e
		i = c
		B = f
		goto g
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jW {
		v = d
		g = b
		w = e
		i = c
		B = f
		goto g
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jX
	if jX != 0 {
		v = d
		g = b
		w = e
		i = c
		B = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	v = d
	g = b
	w = e
	i = c
	B = f
g:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = jY
	cf = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if cf == jY {
		goto V
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jZ {
		goto V
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = j0
	if j0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
V:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = j1
	cg = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if cg == j1 {
		goto W
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < j2 {
		goto W
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = j3
	if j3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
W:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = j4
	ch = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if ch == j4 {
		goto X
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j5 {
		goto X
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j6
	if j6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
X:
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = j7
	ci = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if ci == j7 {
		goto Y
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j8 {
		goto Y
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j9
	if j9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
Y:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(bP)+88))
	q0 = m.G70
	if kb == ka {
		V = v
		W = w
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(q0)))
	if aS == aq {
		goto Z
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(q1)+84))
	if kc&67108864 == 0 {
		goto cN
	}
	q2 = Fn5670(m, aS, aq)
	a = m.M
	dW = q2
a0:
	if dW == 0 {
		V = v
		W = w
		goto l
	}
Z:
	ra = m.G1
	Fn5495(m, ra+17755, w, v)
	a = m.M
	Fn5671(m, bP, g+52, g+44, g+56)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(rb)+87)))
	if rc&1 == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = i
	kh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kh {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = kh + 1
cO:
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ki
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	bE = m.Env.PyObject_VectorcallMethod(m, re, g+8, int32(-2147483647), ki)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = bE
	kj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kj {
		goto a2
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kk
	if kk != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	rf = m.G1
	if bE != 0 {
		goto cP
	}
	V = rf + 1056
	W = 93
l:
	ku = *(*int32)(unsafe.Add(a, uint32(bP)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = a2
	if cm == 0 {
		goto aa
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kv {
		goto aa
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kw
	if kw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aa:
	if O == 0 {
		goto ab
	}
	kx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kx {
		goto ab
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ky
	if ky != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	if P == 0 {
		Z = V
		K = g
		aa = W
		ab = i
		ac = B
		goto k
	}
	kz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kz {
		Z = V
		K = g
		aa = W
		ab = i
		ac = B
		goto k
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kA
	if kA != 0 {
		Z = V
		K = g
		aa = W
		ab = i
		ac = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	Z = V
	K = g
	aa = W
	ab = i
	ac = B
	goto k
cQ:
	fC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fC {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fC + 1
cR:
	c2 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fD {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = fD + 1
cS:
	nn = m.Env.PyException_GetTraceback(m, az)
	a = m.M
	a2 = az
	O = c2
	P = nn
	goto aV
cT:
	if ag == 0 {
		y = a1
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fc {
		y = a1
		goto f
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fd
	if fd != 0 {
		y = a1
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	y = a1
	goto f
j:
	bP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(bP)+92))
	cV = m2
cU:
	az = *(*int32)(unsafe.Add(a, uint32(cV)))
	if az == 0 {
		goto cV
	}
	m3 = m.G5
	if az != m3 {
		goto cQ
	}
cV:
	fb = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if fb != 0 {
		cV = fb
		goto cU
	}
	cW = 0
	a2 = cW
	O = cW
	P = cW
	goto aV
b6:
	ei = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[28])))
	cO = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[29])))
	mj = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, mi, cO, mj)
	a = m.M
	if bk == 0 {
		goto cW
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ej {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ej + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	av = bk
cY:
	mp = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[29])))
	mq = *(*int32)(unsafe.Add(a, uint32(av)+4))
	en = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if en == 0 {
		goto cZ
	}
	mr = m.T0[en].(func(*base.Module, int32, int32) int32)(m, av, em)
	a = m.M
	aw = mr
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	mt = m.G1
	eo = 54
	if aw != 0 {
		goto c1
	}
	H = mt + 1056
	I = eo
	J = 0
	goto e
b9:
	eb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eb {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eb + 1
c2:
	cL = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ec {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ec + 1
c3:
	mc = m.Env.PyException_GetTraceback(m, au)
	a = m.M
	aW = au
	L = cL
	N = mc
	goto ca
cb:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto a3
	}
	mf = m.G11
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_GivenExceptionMatches(m, eg, mg)
	a = m.M
	if mh != 0 {
		goto c4
	}
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eh
	y = eh
	goto f
a3:
	cN = Fn5498(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN
	if cN != 0 {
		ay = cN
		goto cd
	}
	y = 0
	goto f
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cW:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto a4
	}
	mk = m.G11
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, ek, ml)
	a = m.M
	if mm != 0 {
		goto c5
	}
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el
	mn = m.G1
	H = mn + 1056
	I = 54
	J = el
	goto e
a4:
	cP = Fn5498(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cP
	mo = m.G1
	if cP != 0 {
		av = cP
		goto cY
	}
	H = mo + 1056
	I = 54
	J = 0
	goto e
c5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
cZ:
	ms = m.Env.PyObject_GetAttr(m, av, em)
	a = m.M
	aw = ms
	goto c0
c1:
	ep = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ep {
		goto a5
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eq
	if eq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a5:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	mu = m.G1
	es = m.Env.PyObject_IsInstance(m, l0, aw)
	a = m.M
	if es == -1 {
		H = mu + 1056
		I = eo
		J = er
		goto e
	}
	et = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < et {
		goto a6
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eu
	if eu != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a6:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ev
	if es == ev {
		goto c6
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ew {
		c = l0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ew + 1
	c = l0
	goto j
c6:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ex
	mv = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[36])))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(mw)+72))
	if ez == ex {
		goto c7
	}
	mx = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, cQ, ey)
	a = m.M
	j = mx
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	mz = m.G1
	eA = 58
	eB = 0
	if j != 0 {
		goto c9
	}
	aU = mz + 1056
	x = b
	aV = eA
	ad = eB
	as = 0
	goto i
c7:
	my = m.Env.PyObject_GetAttr(m, cQ, ey)
	a = m.M
	j = my
	goto c8
c9:
	cR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mA = m.G17
	if cR != mA {
		goto da
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cS {
		eD = cS
		goto db
	}
	eC = cS + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = eC
	eD = eC
db:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	cT = eD
	ax = j
dc:
	if 1073741823 < cT {
		goto a7
	}
	eE = cT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eE
	if eE != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a7:
	cU = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	mQ = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	aX = Fn5669(m, b+16, 3, mQ+39, eF<<25>>31+int32(uint32(eF)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	if aX != 0 {
		goto dd
	}
	aU = cU + 1056
	x = b
	aV = eA
	ad = eB
	as = 0
	goto i
da:
	mB = m.G36
	if cR != mB {
		goto de
	}
	mC = m.G36
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+44))
	mE = m.T0[mD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	bl = mE
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	mM = m.G1
	if bl != 0 {
		goto df
	}
	H = mM + 1056
	I = 58
	J = 0
	goto e
de:
	mF = m.G35
	if cR == mF {
		mG = m.G35
		mH = *(*int32)(unsafe.Add(a, uint32(mG)+44))
		mI = m.T0[mH].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		bl = mI
		goto a8
	}
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[39])))
	mL = m.Env.PyObject_Format(m, j, mK)
	a = m.M
	bl = mL
	goto a8
df:
	mN = *(*int32)(unsafe.Add(a, uint32(j)))
	cT = mN
	ax = bl
	goto dc
dd:
	eG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eG {
		goto a9
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eH
	if eH != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a9:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	mR = m.G10
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	aY = Fn5487(m, mS, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	Fn5460(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	eI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eI {
		goto ba
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eJ
	if eJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	mT = m.G1
	if aY == 0 {
		aU = mT + 1056
		x = b
		aV = 57
		ad = bm
		as = 0
		goto i
	}
	bM = 0
	Fn5530(m, aY, bM, bM, bM)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eK {
		goto bb
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eL
	if eL != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	mU = m.G1
	H = mU + 1056
	I = 57
	J = bM
	goto e
ce:
	mY = m.Env.PyObject_GetAttr(m, ay, eM)
	a = m.M
	D = mY
	goto cf
cg:
	eO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eO {
		goto bc
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eP
	if eP != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bc:
	mZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m0 = m.G43
	if mZ == m0 {
		goto dg
	}
	eU = b + 20
	aZ = D
	a0 = 0
	eV = -2147483648
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	m1 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	if af == 0 {
		y = aZ
		goto f
	}
	eW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eW {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eW + 1
di:
	eX = m.Env.PyObject_Vectorcall(m, aZ, eU, eV, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eX
	if a0 == 0 {
		goto ac
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e0 {
		goto bd
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e1
	if e1 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e2 {
		goto be
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e3
	if e3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
be:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eX == a1 {
		goto cT
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e4
	if L == e4 {
		goto ad
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e5 {
		goto ad
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e6
	if e6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	if aW == 0 {
		goto ae
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e7 {
		goto ae
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e8
	if e8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ae:
	if N == 0 {
		c = ag
		goto j
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e9 {
		c = ag
		goto j
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fa
	if fa != 0 {
		c = ag
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = ag
	goto j
dg:
	bN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eQ {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eQ + 1
dj:
	eR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eR {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eR + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	eS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eS {
		goto bf
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eT
	if eT != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bf:
	eU = b + 16
	aZ = bO
	a0 = bN
	eV = 1
	goto dh
ch:
	m7 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+84))
	if -1 < m8 {
		goto q
	}
	if -1 < fp {
		goto q
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if m9&1073741824 == 0 {
		goto q
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if na&64 == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aA)+172))
	if cX == 0 {
		goto dl
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if fq < 1 {
		ar = bS
		goto n
	}
	cY = cX + 16
	fr = fq
dm:
	nb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if nb == ah {
		goto A
	}
	fs = fr + -1
	if fs == 0 {
		ar = bS
		goto n
	}
	cY = cY + 4
	fr = fs
	goto dm
q:
	nd = m.Env.PyErr_GivenExceptionMatches(m, aA, ah)
	a = m.M
	c0 = nd
	goto aO
dl:
	cZ = aA
dn:
	if cZ == 0 {
		goto do
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if ft != ah {
		cZ = ft
		goto dn
	}
	goto A
do:
	nc = m.G14
	c0 = base.B2i32(ah == nc)
	goto aO
cj:
	nh = m.Env.PyObject_GetAttr(m, k, fw)
	a = m.M
	aB = nh
	goto ck
cl:
	fy = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[28])))
	c1 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[30])))
	nj = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, ni, c1, nj)
	a = m.M
	if bo == 0 {
		goto dp
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fz {
		X = bo
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fz + 1
	X = bo
	goto S
dp:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto bg
	}
	nk = m.G11
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = m.Env.PyErr_GivenExceptionMatches(m, fA, nl)
	a = m.M
	if nm != 0 {
		goto dq
	}
	C = bn
	s = 0
	goto b
bg:
	fB = Fn5498(m, c1)
	a = m.M
	if fB != 0 {
		X = fB
		goto S
	}
	C = bn
	s = 0
	goto b
dq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
dr:
	kB = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kB {
		goto bh
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kC
	if kC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kD = *(*int32)(unsafe.Add(a, uint32(c)))
	if kD <= 1073741823 {
		goto ds
	}
	bJ = b
	bK = c
	at = h
	goto o
cv:
	ns = m.G1
	fE = 0
	fF = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if fE <= fF {
		fG = fF
		goto cw
	}
	d = ns + 1056
	e = 62
	f = fE
	goto a
m:
	gH = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	b4 = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = a3
	if b4 == 0 {
		goto af
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gI {
		goto af
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gJ
	if gJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
af:
	if Q == 0 {
		goto ag
	}
	gK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gK {
		goto ag
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gL
	if gL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ag:
	bu = 0
	if R == bu {
		d = aj
		e = ak
		f = bu
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gM {
		d = aj
		e = ak
		f = bu
		goto a
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gN
	if gN != 0 {
		d = aj
		e = ak
		f = bu
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = aj
	e = ak
	f = bu
	goto a
bi:
	Fn5671(m, bq, b+32, b+36, b+40)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gs {
		goto bj
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gt
	if gt != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bj:
	gu = *(*int32)(unsafe.Add(a, uint32(bq)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gr
	if b0 == 0 {
		goto ah
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gv {
		goto ah
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gw
	if gw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ah:
	if bs == 0 {
		goto ai
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gx {
		goto ai
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gy
	if gy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ai:
	if bt == 0 {
		goto aj
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gz {
		goto aj
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gA
	if gA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aj:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b2 == 0 {
		goto bk
	}
	nW = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	if nW == a6 {
		goto bk
	}
	nX = m.Env.PyException_SetTraceback(m, b2, a6)
	a = m.M
bk:
	b3 = *(*int32)(unsafe.Add(a, uint32(bq)+88))
	*(*int32)(unsafe.Add(a, uint32(bq)+88)) = b2
	if b3 == 0 {
		goto ak
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gB {
		goto ak
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gC
	if gC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ak:
	if b1 == 0 {
		goto al
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gD {
		goto al
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gE
	if gE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
al:
	if a6 == 0 {
		goto am
	}
	gF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gF {
		goto am
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gG
	if gG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
am:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dd
	nY = m.G1
	aj = nY + 1056
	ak = 66
	goto m
r:
	gq = 0
	gr = gi
	bs = gq
	bt = gq
	goto bi
cD:
	nV = m.G1
	gn = 0
	gp = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if gn <= gp {
		gO = gp
		goto cE
	}
	d = nV + 1056
	e = 68
	f = gn
	goto a
cC:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bU == 0 {
		goto an
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fY {
		goto an
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fZ
	if fZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
an:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c6
	bV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bV == c6 {
		goto ao
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f0 {
		goto ao
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = f1
	if f1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ao:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f2
	bW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bW == f2 {
		goto ap
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < f3 {
		goto ap
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = f4
	if f4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ap:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f5
	nD = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(bT)+88))
	nE = m.G67
	if f6 != 0 {
		goto dt
	}
	aj = nD + 1056
	ak = 64
	goto m
cz:
	fI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fI {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fI + 1
du:
	c5 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fJ {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fJ + 1
dv:
	nv = m.Env.PyException_GetTraceback(m, aC)
	a = m.M
	a3 = aC
	Q = c5
	R = nv
	goto cA
dt:
	if a4 != 0 {
		goto dw
	}
	bX = 64
dx:
	if a4 != 0 {
		goto dy
	}
	bY = ny + 1056
dz:
	aD = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(nE)))
	if aD == ai {
		goto aq
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(nF)+84))
	if f7&67108864 == 0 {
		goto dA
	}
	nG = Fn5670(m, aD, ai)
	a = m.M
	da = nG
bl:
	if da == 0 {
		aj = bY
		ak = bX
		goto m
	}
aq:
	nP = m.G1
	Fn5495(m, nP+17755, bX, bY)
	a = m.M
	Fn5671(m, bT, b+48, b+60, b+52)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gc {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gc + 1
dB:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gd
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nR
	nS = m.G25
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	bp = Fn5487(m, nT, b+20, -2147483647)
	a = m.M
	if bp == gd {
		goto ar
	}
	ge = 0
	Fn5530(m, bp, ge, ge, a5)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gf {
		goto ar
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gg
	if gg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ar:
	bq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(bq)+92))
	S = *(*int32)(unsafe.Add(a, uint32(gh)))
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(gh))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bZ
	if S == bZ {
		goto dC
	}
	nU = m.G5
	if S != nU {
		goto dD
	}
dC:
	gi = 0
	if S == gi {
		goto r
	}
	gj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gj {
		goto r
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gk
	if gk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto r
dw:
	bX = 0
	goto dx
dy:
	bY = 0
	goto dz
dA:
	nH = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+84))
	if -1 < nI {
		goto s
	}
	if -1 < f7 {
		goto s
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if nJ&1073741824 == 0 {
		goto s
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+87)))
	if nK&64 == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aD)+172))
	if c7 == 0 {
		goto dE
	}
	nL = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if 1 <= f8 {
		goto dF
	}
	aj = nL + 1056
	ak = 64
	goto m
s:
	nO = m.Env.PyErr_GivenExceptionMatches(m, aD, ai)
	a = m.M
	da = nO
	goto bl
dE:
	c9 = aD
dG:
	if c9 == 0 {
		goto dH
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c9)+128))
	if gb != ai {
		c9 = gb
		goto dG
	}
	goto aq
dF:
	c8 = c7 + 16
	f9 = f8
dI:
	nM = *(*int32)(unsafe.Add(a, uint32(c8)))
	if nM == ai {
		goto aq
	}
	ga = f9 + -1
	if ga != 0 {
		c8 = c8 + 4
		f9 = ga
		goto dI
	}
	aj = bY
	ak = bX
	goto m
dH:
	nN = m.G14
	da = base.B2i32(ai == nN)
	goto bl
dD:
	db = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gl {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gl + 1
dJ:
	br = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if br != 0 {
		goto dK
	}
	dc = 0
bm:
	gr = S
	bs = db
	bt = dc
	goto bi
dK:
	gm = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gm {
		dc = br
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = gm + 1
	dc = br
	goto bm
cF:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nZ = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	de = nZ
dL:
	aF = *(*int32)(unsafe.Add(a, uint32(de)))
	if aF == 0 {
		goto dM
	}
	n0 = m.G5
	if aF != n0 {
		goto dN
	}
dM:
	gP = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if gP != 0 {
		de = gP
		goto dL
	}
	df = 0
	aG = df
	t = df
	u = df
dO:
	n2 = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[42])))
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if gT == 0 {
		goto dP
	}
	n4 = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, c, gS)
	a = m.M
	z = n4
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	al = 70
	dh = 0
	if z == dh {
		l = dh
		n = al
		goto c
	}
	gU = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[28])))
	di = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[29])))
	n7 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, n6, di, n7)
	a = m.M
	if bv == 0 {
		goto dR
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gV {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gV + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	am = bv
dT:
	ob = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[43])))
	oc = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(oc)+72))
	if gY == 0 {
		goto dU
	}
	od = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, am, gX)
	a = m.M
	aH = od
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	if aH != 0 {
		goto dW
	}
	l = am
	n = al
c:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b5 == 0 {
		goto as
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hE {
		goto as
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = hF
	if hF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
as:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hG
	if l == hG {
		goto at
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hH {
		goto at
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hI
	if hI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hJ
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b6 == hJ {
		goto au
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hK {
		goto au
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hL
	if hL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
au:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hM
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b7 == hM {
		goto av
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hN {
		goto av
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hO
	if hO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
av:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hP
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b8 == hP {
		goto aw
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hQ {
		goto aw
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hR
	if hR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aw:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hS
	dt = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	ov = m.G67
	if dt == hS {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(ov)))
	if aJ != ao {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = 0
	b9 = dt
dY:
	h0 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h0 {
		goto ax
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = h1
	if h1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ax:
	oF = m.G5
	h2 = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < h2 {
		goto dZ
	}
	oG = m.G5
	*(*int32)(unsafe.Add(a, uint32(oG))) = h2 + 1
dZ:
	h3 = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = aG
	if ca == 0 {
		goto ay
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h4 {
		goto ay
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h5
	if h5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ay:
	if t == 0 {
		goto az
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h6 {
		goto az
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h7
	if h7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
az:
	oH = m.G5
	bx = 0
	if u == bx {
		ap = bx
		E = oH
		goto h
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(u)))
	oI = m.G5
	if 1073741823 < h8 {
		ap = bx
		E = oI
		goto h
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = h9
	oJ = m.G5
	if h9 != 0 {
		ap = bx
		E = oJ
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	oK = m.G5
	ap = bx
	E = oK
h:
	if ap != 0 {
		h = E
		goto cG
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dy
	ia = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oL
	oM = m.G25
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	a8 = Fn5487(m, oN, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	Fn5460(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dy
	ib = 78
	if a8 != 0 {
		goto d0
	}
	d = ia + 1056
	e = ib
	f = E
	goto a
dN:
	gQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gQ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = gQ + 1
d1:
	dg = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gR {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gR + 1
d2:
	n1 = m.Env.PyException_GetTraceback(m, aF)
	a = m.M
	aG = aF
	t = dg
	u = n1
	goto dO
dP:
	n5 = m.Env.PyObject_GetAttr(m, c, gS)
	a = m.M
	z = n5
	goto dQ
t:
	ie = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	cb = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = aG
	if cb == 0 {
		goto aA
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ig {
		goto aA
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ih
	if ih != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aA:
	if t == 0 {
		goto aB
	}
	ii = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ii {
		goto aB
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ij
	if ij != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aB:
	oP = m.G1
	cc = 0
	if u != 0 {
		goto d3
	}
	d = oP + 1056
	e = n
	f = cc
	goto a
bn:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(hC))) = hD
	l = hD
	n = al
	goto c
dR:
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW == 0 {
		goto bo
	}
	n8 = m.G11
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, gW, n9)
	a = m.M
	if oa != 0 {
		goto d4
	}
	hC = b + 60
	goto bn
bo:
	dj = Fn5498(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dj
	if dj == 0 {
		l = dh
		n = al
		goto c
	}
	am = dj
	goto dT
d4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
dU:
	oe = m.Env.PyObject_GetAttr(m, am, gX)
	a = m.M
	aH = oe
	goto dV
dW:
	gZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gZ {
		goto bp
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g0
	if g0 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bp:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dk
	g1 = Fn5672(m, z, aH)
	a = m.M
	if g1 < dk {
		l = dk
		n = al
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g2 {
		goto bq
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g3
	if g3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if g1 != 0 {
		goto d5
	}
	g4 = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[28])))
	dl = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[29])))
	og = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, of, dl, og)
	a = m.M
	if bw == 0 {
		goto d6
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g5 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = g5 + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	aI = bw
d8:
	ok = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[45])))
	ol = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(ol)+72))
	if ha == 0 {
		goto d9
	}
	om = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, aI, g9)
	a = m.M
	an = om
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	if an != 0 {
		goto eb
	}
	l = 0
	n = al
	goto c
br:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ht
	if t == ht {
		goto aC
	}
	hu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hu {
		goto aC
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hv
	if hv != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aC:
	if aG == 0 {
		goto aD
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hw {
		goto aD
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hx
	if hx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aD:
	if u == 0 {
		goto aE
	}
	hy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hy {
		goto aE
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hz
	if hz != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	hA = m.G31
	ds = base.B2i32(A == hA)
	if A == hA {
		ap = ds
		E = A
		goto h
	}
	os = m.G30
	if A == os {
		ap = ds
		E = A
		goto h
	}
	ot = m.G5
	if A == ot {
		ap = ds
		E = A
		goto h
	}
	ou = m.G1
	hB = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= hB {
		ap = hB
		E = A
		goto h
	}
	d = ou + 1056
	e = 77
	f = A
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hm {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hm + 1
ec:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dp
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	a7 = m.Env.PyObject_VectorcallMethod(m, or, b+16, int32(-2147483647), dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	hn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hn {
		goto bs
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ho
	if ho != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bs:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hp
	hq = 71
	if a7 == hp {
		l = dp
		n = hq
		goto c
	}
	dq = 0
	dr = Fn5660(m, a7, 1, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dr
	if dr == dq {
		l = dq
		n = hq
		goto c
	}
	hr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hr {
		goto bt
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hs
	if hs != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	A = dr
	goto br
d5:
	g7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g7 {
		goto u
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g8
	if g8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto u
d6:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto bu
	}
	oh = m.G11
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_GivenExceptionMatches(m, g6, oi)
	a = m.M
	if oj != 0 {
		goto ed
	}
	hC = b + 48
	goto bn
bu:
	dm = Fn5498(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dm
	if dm != 0 {
		aI = dm
		goto d8
	}
	l = 0
	n = al
	goto c
ed:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
d9:
	on = m.Env.PyObject_GetAttr(m, aI, g9)
	a = m.M
	an = on
	goto ea
eb:
	hb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hb {
		goto bv
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hc
	if hc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bv:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hd
	he = Fn5672(m, z, an)
	a = m.M
	if he < hd {
		l = an
		n = al
		goto c
	}
	hf = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hf {
		goto bw
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hg
	if hg != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bw:
	hh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hh {
		goto bx
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hi
	if hi != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bx:
	if he != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	hj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hj {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hj + 1
ee:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dn
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	do = m.Env.PyObject_VectorcallMethod(m, op, b+16, int32(-2147483647), dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	hk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hk {
		goto by
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hl
	if hl != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if do != 0 {
		A = do
		goto br
	}
	l = dn
	n = 73
	goto c
dX:
	ow = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(ow)+84))
	if hT&67108864 == 0 {
		goto ef
	}
	ox = Fn5670(m, aJ, ao)
	a = m.M
	dx = ox
bz:
	if dx == 0 {
		goto t
	}
bA:
	hY = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = hZ
	if hY == hZ {
		goto ax
	}
	b9 = hY
	goto dY
ef:
	oy = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+84))
	if -1 < oz {
		goto v
	}
	if -1 < hT {
		goto v
	}
	oA = *(*int32)(unsafe.Add(a, uint32(aJ)+84))
	if oA&1073741824 == 0 {
		goto v
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if oB&64 == 0 {
		goto v
	}
	du = *(*int32)(unsafe.Add(a, uint32(aJ)+172))
	if du == 0 {
		goto eg
	}
	hU = *(*int32)(unsafe.Add(a, uint32(du)+8))
	if hU < 1 {
		goto t
	}
	dv = du + 16
	hV = hU
eh:
	oC = *(*int32)(unsafe.Add(a, uint32(dv)))
	if oC == ao {
		goto bA
	}
	hW = hV + -1
	if hW == 0 {
		goto t
	}
	dv = dv + 4
	hV = hW
	goto eh
v:
	oE = m.Env.PyErr_GivenExceptionMatches(m, aJ, ao)
	a = m.M
	dx = oE
	goto bz
eg:
	dw = aJ
ei:
	if dw == 0 {
		goto ej
	}
	hX = *(*int32)(unsafe.Add(a, uint32(dw)+128))
	if hX != ao {
		dw = hX
		goto ei
	}
	goto bA
ej:
	oD = m.G14
	dx = base.B2i32(ao == oD)
	goto bz
d0:
	dz = 0
	Fn5530(m, a8, dz, dz, dz)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ic {
		goto bB
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = id
	if id != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	oO = m.G1
	d = oO + 1056
	e = ib
	f = E
	goto a
d3:
	oQ = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(ik <= 1073741823) {
		d = oQ + 1056
		e = n
		f = cc
		goto a
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = il
	oR = m.G1
	if il != 0 {
		d = oR + 1056
		e = n
		f = cc
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	oS = m.G1
	d = oS + 1056
	e = n
	f = cc
	goto a
cH:
	io = m.Env.PyErr_Occurred(m)
	a = m.M
	if io == 0 {
		goto bC
	}
	oV = m.G11
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = m.Env.PyErr_GivenExceptionMatches(m, io, oW)
	a = m.M
	if oX != 0 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	oY = m.G1
	d = oY + 1056
	e = 80
	f = h
	goto a
bC:
	dB = Fn5498(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	oZ = m.G1
	if dB != 0 {
		aK = dB
		goto cJ
	}
	d = oZ + 1056
	e = 80
	f = h
	goto a
ek:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
cK:
	o3 = m.Env.PyObject_GetAttr(m, aK, ip)
	a = m.M
	aL = o3
	goto cL
cM:
	ir = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ir {
		goto bD
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = is
	if is != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bD:
	o5 = m.G1
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = it
	iu = Fn5673(m, l2, aL)
	a = m.M
	if !(it <= iu) {
		d = o5 + 1056
		e = cd
		f = h
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iv {
		goto bE
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iw
	if iw != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bE:
	if iu == 0 {
		goto bF
	}
	o6 = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[42])))
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(o7)+72))
	if iy == 0 {
		goto el
	}
	o8 = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, c, ix)
	a = m.M
	aM = o8
em:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	pa = m.G1
	if aM != 0 {
		goto en
	}
	d = pa + 1056
	e = cd
	f = h
	goto a
bF:
	p1 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[47])))
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if jb == 0 {
		goto eo
	}
	p3 = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, c, ja)
	a = m.M
	aP = p3
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	p5 = m.G1
	jc = 86
	if aP != 0 {
		goto eq
	}
	d = p5 + 1056
	e = jc
	f = h
	goto a
el:
	o9 = m.Env.PyObject_GetAttr(m, c, ix)
	a = m.M
	aM = o9
	goto em
en:
	pb = m.G1
	iz = Fn5673(m, aM, l2)
	a = m.M
	if !(0 <= iz) {
		d = pb + 1056
		e = cd
		f = h
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iA {
		goto bG
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iB
	if iB != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bG:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iC
	if iz == iC {
		goto bF
	}
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iD
	pc = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[48])))
	pd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(pd)+72))
	if iF == iD {
		goto er
	}
	pe = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, l2, iE)
	a = m.M
	o = pe
es:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	pg = m.G1
	iG = 82
	if o != 0 {
		goto et
	}
	d = pg + 1056
	e = iG
	f = h
	goto a
er:
	pf = m.Env.PyObject_GetAttr(m, l2, iE)
	a = m.M
	o = pf
	goto es
et:
	dC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ph = m.G17
	if dC != ph {
		goto eu
	}
	dD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dD {
		iI = dD
		goto ev
	}
	iH = dD + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = iH
	iI = iH
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	dE = iI
	aN = o
ew:
	if 1073741823 < dE {
		goto bH
	}
	iJ = dE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iJ
	if iJ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bH:
	pv = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[42])))
	pw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if iL == 0 {
		goto ex
	}
	px = m.T0[iL].(func(*base.Module, int32, int32) int32)(m, c, iK)
	a = m.M
	T = px
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	pz = m.G1
	if T != 0 {
		goto ez
	}
	d = pz + 1056
	e = 83
	f = h
	goto a
eu:
	pi = m.G36
	if dC != pi {
		goto eA
	}
	pj = m.G36
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+44))
	pl = m.T0[pk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bz = pl
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bz
	pt = m.G1
	if bz != 0 {
		goto eB
	}
	v = pt + 1056
	g = b
	w = 82
	i = c
	B = h
	goto g
eA:
	pm = m.G35
	if dC == pm {
		pn = m.G35
		po = *(*int32)(unsafe.Add(a, uint32(pn)+44))
		pp = m.T0[po].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bz = pp
		goto bI
	}
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[39])))
	ps = m.Env.PyObject_Format(m, o, pr)
	a = m.M
	bz = ps
	goto bI
eB:
	pu = *(*int32)(unsafe.Add(a, uint32(o)))
	dE = pu
	aN = bz
	goto ew
ex:
	py = m.Env.PyObject_GetAttr(m, c, iK)
	a = m.M
	T = py
	goto ey
ez:
	pA = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[48])))
	pB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(pB)+72))
	if iN == 0 {
		goto eC
	}
	pC = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, T, iM)
	a = m.M
	p = pC
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	pE = m.G1
	if p != 0 {
		goto eE
	}
	d = pE + 1056
	e = 83
	f = h
	goto a
eC:
	pD = m.Env.PyObject_GetAttr(m, T, iM)
	a = m.M
	p = pD
	goto eD
eE:
	iO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iO {
		goto bJ
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iP
	if iP != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bJ:
	dF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pF = m.G17
	if dF != pF {
		goto eF
	}
	dG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dG {
		iR = dG
		goto eG
	}
	iQ = dG + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = iQ
	iR = iQ
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	aO = p
	dH = iR
eH:
	if 1073741823 < dH {
		goto bK
	}
	iS = dH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iS
	if iS != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bK:
	dI = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pT
	pU = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = pU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	iT = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	pV = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	pW = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	iU = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	iV = 25
	iW = 31
	iX = 2
	iY = 7
	a9 = Fn5669(m, b+16, 4, pV+pW+40, iU<<(uint(iV)%32)>>(uint(iW)%32)+int32(uint32(iU)>>(uint(iX)%32))&iY|(iT<<(uint(iV)%32)>>(uint(iW)%32)+int32(uint32(iT)>>(uint(iX)%32))&iY))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	if a9 != 0 {
		goto eI
	}
	d = dI + 1056
	e = iG
	f = h
	goto a
eF:
	pG = m.G36
	if dF != pG {
		goto eJ
	}
	pH = m.G36
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+44))
	pJ = m.T0[pI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	bA = pJ
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bA
	pR = m.G1
	if bA != 0 {
		goto eK
	}
	d = pR + 1056
	e = 83
	f = h
	goto a
eJ:
	pK = m.G35
	if dF == pK {
		pL = m.G35
		pM = *(*int32)(unsafe.Add(a, uint32(pL)+44))
		pN = m.T0[pM].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		bA = pN
		goto bL
	}
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[39])))
	pQ = m.Env.PyObject_Format(m, p, pP)
	a = m.M
	bA = pQ
	goto bL
eK:
	pS = *(*int32)(unsafe.Add(a, uint32(p)))
	aO = bA
	dH = pS
	goto eH
eI:
	iZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iZ {
		goto bM
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = i0
	if i0 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < i1 {
		goto bN
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = i2
	if i2 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bN:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9
	pX = m.G25
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	ba = Fn5487(m, pY, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	Fn5460(m, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i3
	i5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < i5 {
		goto bO
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = i6
	if i6 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	pZ = m.G1
	i7 = 81
	if ba == 0 {
		d = pZ + 1056
		e = i7
		f = h
		goto a
	}
	dJ = 0
	Fn5530(m, ba, dJ, dJ, dJ)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < i8 {
		goto bP
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = i9
	if i9 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	p0 = m.G1
	d = p0 + 1056
	e = i7
	f = h
	goto a
eo:
	p4 = m.Env.PyObject_GetAttr(m, c, ja)
	a = m.M
	aP = p4
	goto ep
eq:
	p6 = m.G1
	jd = Fn5673(m, aP, l1)
	a = m.M
	if !(0 <= jd) {
		d = p6 + 1056
		e = jc
		f = h
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < je {
		goto bQ
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jf
	if jf != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bQ:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jg
	if jd == jg {
		goto eL
	}
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jh
	p7 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[48])))
	p8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(p8)+72))
	if jj == jh {
		goto eM
	}
	p9 = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, l1, ji)
	a = m.M
	q = p9
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	qb = m.G1
	dK = 88
	if q != 0 {
		goto eO
	}
	d = qb + 1056
	e = dK
	f = h
	goto a
eL:
	if O == 0 {
		goto aF
	}
	jN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jN {
		goto aF
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jO
	if jO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	if a2 == 0 {
		goto aG
	}
	jP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jP {
		goto aG
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jQ
	if jQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aG:
	if P == 0 {
		goto aH
	}
	jR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jR {
		goto aH
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jS
	if jS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	jT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jT {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jT + 1
eP:
	qW = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qW
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	bD = m.Env.PyObject_VectorcallMethod(m, qY, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	jU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jU {
		goto bR
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jV
	if jV != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	qZ = m.G1
	if bD != 0 {
		goto dr
	}
	Z = qZ + 1056
	K = b
	aa = 97
	ab = c
	ac = h
	goto k
eM:
	qa = m.Env.PyObject_GetAttr(m, l1, ji)
	a = m.M
	q = qa
	goto eN
eO:
	dL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	qc = m.G17
	if dL != qc {
		goto eQ
	}
	dM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dM {
		jl = dM
		goto eR
	}
	jk = dM + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = jk
	jl = jk
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	dN = jl
	aQ = q
eS:
	if 1073741823 < dN {
		goto bS
	}
	jm = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jm
	if jm != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bS:
	qq = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[47])))
	qr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(qr)+72))
	if jo == 0 {
		goto eT
	}
	qs = m.T0[jo].(func(*base.Module, int32, int32) int32)(m, c, jn)
	a = m.M
	U = qs
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	qu = m.G1
	if U != 0 {
		goto eV
	}
	d = qu + 1056
	e = dK
	f = h
	goto a
eQ:
	qd = m.G36
	if dL != qd {
		goto eW
	}
	qe = m.G36
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+44))
	qg = m.T0[qf].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	bB = qg
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB
	qo = m.G1
	if bB != 0 {
		goto eX
	}
	d = qo + 1056
	e = dK
	f = h
	goto a
eW:
	qh = m.G35
	if dL == qh {
		qi = m.G35
		qj = *(*int32)(unsafe.Add(a, uint32(qi)+44))
		qk = m.T0[qj].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		bB = qk
		goto bT
	}
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[39])))
	qn = m.Env.PyObject_Format(m, q, qm)
	a = m.M
	bB = qn
	goto bT
eX:
	qp = *(*int32)(unsafe.Add(a, uint32(q)))
	dN = qp
	aQ = bB
	goto eS
eT:
	qt = m.Env.PyObject_GetAttr(m, c, jn)
	a = m.M
	U = qt
	goto eU
eV:
	qv = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[48])))
	qw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(qw)+72))
	if jq == 0 {
		goto eY
	}
	qx = m.T0[jq].(func(*base.Module, int32, int32) int32)(m, U, jp)
	a = m.M
	r = qx
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	qz = m.G1
	jr = 88
	if r != 0 {
		goto e0
	}
	v = qz + 1056
	g = b
	w = jr
	i = c
	B = h
	goto g
eY:
	qy = m.Env.PyObject_GetAttr(m, U, jp)
	a = m.M
	r = qy
	goto eZ
e0:
	js = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < js {
		goto bU
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jt
	if jt != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bU:
	dO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qA = m.G17
	if dO != qA {
		goto e1
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dP {
		jv = dP
		goto e2
	}
	ju = dP + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ju
	jv = ju
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	aR = r
	dQ = jv
e3:
	if 1073741823 < dQ {
		goto bV
	}
	jw = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jw
	if jw != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bV:
	dR = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qO
	qP = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = qP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	jx = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	qQ = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	qR = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	jy = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	jz = 25
	jA = 31
	jB = 2
	jC = 7
	bb = Fn5669(m, b+16, 4, qQ+qR+37, jy<<(uint(jz)%32)>>(uint(jA)%32)+int32(uint32(jy)>>(uint(jB)%32))&jC|(jx<<(uint(jz)%32)>>(uint(jA)%32)+int32(uint32(jx)>>(uint(jB)%32))&jC))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb
	if bb != 0 {
		goto e4
	}
	v = dR + 1056
	g = b
	w = jr
	i = c
	B = h
	goto g
e1:
	qB = m.G36
	if dO != qB {
		goto e5
	}
	qC = m.G36
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+44))
	qE = m.T0[qD].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	bC = qE
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bC
	qM = m.G1
	if bC != 0 {
		goto e6
	}
	d = qM + 1056
	e = 88
	f = h
	goto a
e5:
	qF = m.G35
	if dO == qF {
		qG = m.G35
		qH = *(*int32)(unsafe.Add(a, uint32(qG)+44))
		qI = m.T0[qH].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		bC = qI
		goto bW
	}
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[39])))
	qL = m.Env.PyObject_Format(m, r, qK)
	a = m.M
	bC = qL
	goto bW
e6:
	qN = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = bC
	dQ = qN
	goto e3
e4:
	jD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jD {
		goto bX
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jE
	if jE != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	jF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jF {
		goto bY
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jG
	if jG != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bY:
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	qS = m.G25
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	bc = Fn5487(m, qT, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	Fn5460(m, jI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jH
	jJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jJ {
		goto bZ
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jK
	if jK != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	qU = m.G1
	if bc == 0 {
		v = qU + 1056
		g = b
		w = 87
		i = c
		B = h
		goto g
	}
	dS = 0
	Fn5530(m, bc, dS, dS, dS)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jL {
		goto b0
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jM
	if jM != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	qV = m.G1
	d = qV + 1056
	e = 87
	f = h
	goto a
cN:
	q3 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+84))
	if -1 < q4 {
		goto w
	}
	if -1 < kc {
		goto w
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if q5&1073741824 == 0 {
		goto w
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+87)))
	if q6&64 == 0 {
		goto w
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aS)+172))
	if dT == 0 {
		goto e7
	}
	kd = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	if kd < 1 {
		V = v
		W = w
		goto l
	}
	ke = kd
	dU = dT + 16
e8:
	q7 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if q7 == aq {
		goto Z
	}
	kf = ke + -1
	if kf == 0 {
		V = v
		W = w
		goto l
	}
	ke = kf
	dU = dU + 4
	goto e8
w:
	q9 = m.Env.PyErr_GivenExceptionMatches(m, aS, aq)
	a = m.M
	dW = q9
	goto a0
e7:
	dV = aS
e9:
	if dV == 0 {
		goto fa
	}
	kg = *(*int32)(unsafe.Add(a, uint32(dV)+128))
	if kg != aq {
		dV = kg
		goto e9
	}
	goto Z
fa:
	q8 = m.G14
	dW = base.B2i32(aq == q8)
	goto a0
a1:
	kn = m.Env.PyThreadState_Get(m)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(g)+56))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ck = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if ck == 0 {
		goto b1
	}
	rg = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	if rg == bd {
		goto b1
	}
	rh = m.Env.PyException_SetTraceback(m, ck, bd)
	a = m.M
b1:
	cl = *(*int32)(unsafe.Add(a, uint32(kn)+88))
	*(*int32)(unsafe.Add(a, uint32(kn)+88)) = ck
	if cl == 0 {
		goto aI
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ko {
		goto aI
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kp
	if kp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aI:
	if cj == 0 {
		goto aJ
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kq {
		goto aJ
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kr
	if kr != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aJ:
	if bd == 0 {
		goto aK
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ks {
		goto aK
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kt
	if kt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aK:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = dX
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = dX
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = dX
	ri = m.G1
	V = ri + 1056
	W = 95
	goto l
cP:
	kl = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < kl {
		goto b2
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = km
	if km != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = 0
	goto a1
ds:
	kE = kD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = kE
	cG = b
	cH = c
	d8 = kE
	d9 = c
	cI = h
	goto aR
cr:
	rm = m.Env.PyObject_GetAttr(m, X, kF)
	a = m.M
	aT = rm
	goto cs
d:
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = ld
	C = G
	s = ld
	goto b
ct:
	rr = m.G31
	if l3 == rr {
		goto b3
	}
	rs = m.G30
	if l3 == rs {
		goto b3
	}
	rt = m.G5
	if l3 != rt {
		goto fb
	}
b3:
	ru = m.G31
	kV = base.B2i32(l3 == ru)
fc:
	if kV == 0 {
		goto fd
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rw
	rx = m.G25
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	bf = Fn5487(m, ry, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bf
	Fn5460(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	if bf != 0 {
		goto fe
	}
	C = 49
	s = co
	goto b
cu:
	kQ = 0
	Fn5530(m, be, kQ, kQ, k)
	a = m.M
	dY = 45
	dZ = b + 44
	kR = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kR {
		F = dZ
		G = dY
		goto d
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kS
	if kS != 0 {
		F = dZ
		G = dY
		goto d
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	F = dZ
	G = dY
	goto d
fb:
	kT = 0
	kU = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if kT <= kU {
		kV = kU
		goto fc
	}
	C = 48
	s = kT
	goto b
fd:
	rz = m.G31
	if l4 == rz {
		goto b4
	}
	rA = m.G30
	if l4 == rA {
		goto b4
	}
	rB = m.G5
	if l4 != rB {
		goto ff
	}
b4:
	rC = m.G31
	k1 = base.B2i32(l4 == rC)
fg:
	if k1 == 0 {
		goto fh
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cp
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rE
	rF = m.G25
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	bg = Fn5487(m, rG, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	Fn5460(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	if bg != 0 {
		goto fi
	}
	C = 51
	s = cp
	goto b
fe:
	kW = 0
	Fn5530(m, bf, kW, kW, k)
	a = m.M
	d0 = 49
	d1 = b + 44
	kX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kX {
		F = d1
		G = d0
		goto d
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kY
	if kY != 0 {
		F = d1
		G = d0
		goto d
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	F = d1
	G = d0
	goto d
ff:
	kZ = 0
	k0 = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if kZ <= k0 {
		k1 = k0
		goto fg
	}
	C = 50
	s = kZ
	goto b
fh:
	k5 = m.Env.PyThreadState_Get(m)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	rH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if rH == bh {
		goto fj
	}
	rI = m.Env.PyException_SetTraceback(m, k, bh)
	a = m.M
fj:
	cr = *(*int32)(unsafe.Add(a, uint32(k5)+88))
	*(*int32)(unsafe.Add(a, uint32(k5)+88)) = k
	if cr == 0 {
		goto aL
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k6 {
		goto aL
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = k7
	if k7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aL:
	if cq == 0 {
		goto aM
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < k8 {
		goto aM
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = k9
	if k9 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aM:
	if bh == 0 {
		goto aN
	}
	la = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < la {
		goto aN
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lb
	if lb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aN:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lc
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lc
	F = b + 52
	G = 53
	goto d
fi:
	k2 = 0
	Fn5530(m, bg, k2, k2, k)
	a = m.M
	d2 = 51
	d3 = b + 44
	k3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < k3 {
		F = d3
		G = d2
		goto d
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = k4
	if k4 != 0 {
		F = d3
		G = d2
		goto d
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	F = d3
	G = d2
	goto d
cn:
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < lp {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = lp + 1
fk:
	bG = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if bG != 0 {
		goto fl
	}
	d6 = 0
b5:
	bH = d5
	ls = Y
	bI = d6
	goto co
fl:
	lq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lq {
		d6 = bG
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = lq + 1
	d6 = bG
	goto b5
cp:
	rN = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(lN <= 1073741823) {
		H = rN + 1056
		I = ar
		J = cA
		goto e
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lO
	rO = m.G1
	if lO != 0 {
		H = rO + 1056
		I = ar
		J = cA
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	rP = m.G1
	H = rP + 1056
	I = ar
	J = cA
	goto e
cq:
	rR = *(*int32)(unsafe.Add(a, uint32(ad)))
	cG = x
	cH = 0
	d8 = rR
	d9 = ad
	cI = as
	goto aR
}
func Fn7186(m *base.Module, l0 int32) int32 {
	a := m.M
	var nP, b, nQ, fV, nR, nS, nT, fW, fX, dp, ef, fY, fZ, f0, f1, f2 int32
	var f3, eg, nU, nV, nW, nX, eh, f4, ei, f5, nY, f6, ej, nZ, f7, n0 int32
	var f8, f9, ga, gb, gc, gd, ge, ek, C, cd, gf, gg, el, n1, n2, bt int32
	var dq, aN, n3, n4, gh, gi, n5, gj, gk, em, ce, n6, n7, en, dr, eo int32
	var ep, ds, dt, eq, er, du, es, n8, n9, gl, gm, dv, oa, dw, gn, gp int32
	var ob, gq, gr, et, dx, gs, oc, gt, gu, eu, ev, gv, gw, gx, gy, gz int32
	var ew, od, oe, of, gA, og, gB, cf, gC, gD, gE, gF, oh, oi, ex, oj int32
	var ok, ol, gG, gH, gI, gJ, gK, gL, gM, om, on, oo, op, oq, or, ey int32
	var os, ot, ou, ov, ez, ow, ox, gN, oy, oz, oA, oB, oC, oD, oE, oF int32
	var oG, oH, aO, eA, oI, oJ, oK, oL, oM, oN, dy, bu, gO, gP, oO, oP int32
	var oQ, gQ, gR, gS, oR, eB, oS, aP, gT, oT, gU, bv, gV, oU, oV, oW int32
	var gW, gX, gY, gZ, g0, oX, eC, oY, aQ, g1, oZ, g2, bw, g3, o0, o1 int32
	var o2, g4, g5, g6, g7, aR, o3, o4, o5, o6, o7, o8, g8, bx, by, o9 int32
	var pa, pb, pc, pd, eD, g9, bz, pe, pf, pg, ha, hb, hc, hd, he, hf int32
	var ph, eE, pi, aS, hg, pj, hh, bA, hi, pk, pl, pm, hj, hk, hl, hm int32
	var eF, pn, po, hn, pp, aT, ho, pq, hp, bB, hq, pr, ps, pt, hr, hs int32
	var ht, hu, pu, pv, Z, pw, px, py, pz, hv, hw, hx, hy, hz, eG, pA int32
	var pB, hA, pC, aU, hB, pD, hC, bC, hD, pE, pF, pG, hE, hF, hG, hH int32
	var hI, pH, pI, cg, pJ, pK, bD, hJ, hK, hL, hM, pL, pM, pN, hN, hO int32
	var hP, pO, pP, ch, pQ, pR, bE, hQ, hR, hS, hT, pS, pT, pU, hU, hV int32
	var ag, eH, hW, hX, pV, pW, pX, ci, pY, pZ, p0, p1, az, p2, cj, hY int32
	var hZ, p3, p4, p5, eI, h0, h1, ah, eJ, h2, h3, p6, p7, p8, ck, p9 int32
	var qa, qb, qc, aA, qd, cl, h4, h5, qe, qf, qg, h6, h7, ai, eK, h8 int32
	var h9, qh, qi, qj, cm, qk, ql, qm, qn, aB, qo, cn, ia, ib, qp, qq int32
	var qr, eL, ic, id, ie, dz, qs, ig, qt, qu, l, R, eM, ih, eN, ii int32
	var qv, qw, qx, ij, ik, qy, qz, qA, qB, qC, qD, il, qE, qF, im, in int32
	var io, ip, iq, qG, qH, qI, S, dA, qJ, eO, qK, qL, aV, ir, qM, qN int32
	var bF, qO, qP, eP, qQ, aW, is, co, it, iu, iv, iw, ix, cp, iy, iz int32
	var bG, iA, iB, iC, iD, iE, iF, qR, qS, qT, iG, iH, iI, iJ, iK, iL int32
	var aj, iM, iN, iO, qU, qV, qW, eQ, cq, qX, qY, qZ, q0, aC, q1, cr int32
	var iP, iQ, q2, q3, q4, iR, iS, iT, q5, q6, cs, bH, iU, iV, eR, iW int32
	var q7, q8, q9, iX, iY, ra, rb, aD, rc, iZ, rd, i0, re, rf, aX, i1 int32
	var i2, n, bI, i3, i4, i5, dB, q, bJ, i6, i7, D, eS, eT, eU, eV int32
	var i8, i9, ja, rg, r, jb, jc, jd, je, jf, jg, jh, rh, ri, ji, jj int32
	var jk, eW, rj, rk, aE, rl, jl, rm, jm, rn, ro, bK, jn, jo, aY, jp int32
	var jq, rp, rq, rr, jr, rs, rt, js, jt, ju, jv, ru, rv, aZ, rw, jw int32
	var jx, rx, ry, rz, jy, jz, jA, jB, jC, jD, jE, jF, rA, rB, a0, jG int32
	var jH, rC, rD, bL, eX, bM, jI, jJ, jK, jL, o, dC, jM, jN, jO, j int32
	var ct, jP, jQ, jR, eY, k, eZ, jS, rE, rF, i, jT, rG, rH, jU, jV int32
	var rI, rJ, jW, jX, jY, rK, rL, jZ, e0, cu, T, j0, j1, rM, rN, rO int32
	var j2, j3, rP, rQ, rR, e1, cv, rS, rT, rU, rV, ak, rW, cw, rX, rY int32
	var rZ, j4, r0, r1, j5, j6, j7, j8, dD, al, j9, ka, r2, r3, r4, e2 int32
	var cx, r5, r6, r7, r8, am, r9, cy, sa, sb, sc, kb, sd, se, kc, kd int32
	var ke, kf, a1, s, kg, kh, sf, sg, sh, ki, kj, si, sj, sk, kk, kl int32
	var sl, sm, sn, km, kn, so, sp, sq, e3, cz, sr, ss, st, su, an, sv int32
	var cA, sw, sx, sy, ko, sz, sA, kp, kq, kr, ks, kt, sB, sC, a2, sD int32
	var ku, kv, sE, sF, sG, kw, kx, ky, kz, kA, kB, kC, kD, sH, sI, a3 int32
	var kE, e4, sJ, sK, bN, bO, kF, kG, kH, kI, e5, kJ, p, kK, kL, kM int32
	var d, cB, kN, kO, f, a4, e6, kP, sL, sM, c, kQ, sN, sO, kR, kS int32
	var ao, kT, kU, sP, sQ, sR, sS, sT, sU, kV, sV, sW, kW, kX, kY, kZ int32
	var sX, sY, k0, k1, k2, sZ, s0, k3, dE, s1, s2, aF, s3, k4, s4, k5 int32
	var s5, s6, aG, k6, k7, s7, s8, s9, k8, ta, tb, k9, la, lb, lc, U int32
	var ld, le, tc, td, te, lf, lg, tf, tg, th, e7, cC, ti, tj, tk, tl int32
	var t, tm, e8, tn, to, lh, tp, tq, li, tr, ts, lj, lk, tt, tu, cD int32
	var tv, tw, tx, ll, ty, tz, lm, ln, lo, lp, aH, lq, lr, tA, tB, tC int32
	var e9, cE, tD, tE, tF, tG, a5, tH, cF, ls, tI, tJ, a6, lt, lu, tK int32
	var tL, tM, lv, tN, tO, lw, lx, ly, lz, lA, tP, tQ, a7, ap, lB, lC int32
	var tR, tS, tT, lD, lE, tU, tV, tW, fa, cG, tX, tY, tZ, t0, a8, t1 int32
	var cH, a9, lF, lG, lH, lI, t2, t3, t4, lJ, t5, t6, lK, lL, lM, lN int32
	var lO, t7, t8, ba, fb, aI, lP, lQ, t9, ua, ub, fc, cI, uc, ud, ue int32
	var uf, bb, ug, cJ, bc, lR, lS, lT, lU, uh, ui, uj, lV, uk, ul, lW int32
	var lX, lY, lZ, E, l1, l2, um, un, uo, l3, l4, up, uq, ur, l5, cK int32
	var us, ut, uu, uv, u, l6, uw, fd, ux, uy, l7, uz, uA, l8, uB, uC int32
	var l9, ma, uD, uE, cL, uF, uG, uH, mb, uI, uJ, mc, md, me, mf, aq int32
	var mg, mh, uK, uL, uM, mi, mj, uN, uO, uP, fe, cM, uQ, uR, uS, uT int32
	var ar, uU, cN, uV, uW, uX, mk, uY, uZ, ml, mm, mn, mo, as, mp, mq int32
	var u0, u1, u2, mr, ms, u3, u4, u5, ff, cO, u6, u7, u8, u9, at, va int32
	var cP, vb, vc, vd, mt, ve, vf, mu, mv, mw, mx, my, aJ, mz, mA, vg int32
	var vh, vi, fg, cQ, vj, vk, vl, vm, au, vn, cR, vo, vp, vq, mB, vr int32
	var vs, mC, mD, mE, mF, vt, vu, bd, vv, mG, mH, vw, vx, vy, mI, mJ int32
	var mK, mL, mM, mN, mO, mP, bP, mQ, mR, vz, vA, vB, fh, mS, mT, mU int32
	var fi, fj, mV, mW, fk, fl, mX, cS, cT, cU, mY, fm, V, W, X, Y int32
	var fn, fo, fp, fq, mZ, be, bf, bg, bh, bi, bj, dF, dG, dH, dI, m0 int32
	var aa, ab, ac, ad, ae, af, m1, m2, m3, m4, m5, fr, fs, ft, fu, fv int32
	var fw, dJ, dK, dL, dM, dN, dO, dP, fx, dQ, dR, dS, dT, dU, dV, dW int32
	var m6, m7, m8, m9, na, nb, nc, nd, ne, F, G, H, I, J, fy, fz int32
	var fA, fB, fC, fD, nf, fE, bQ, bR, bS, bT, bU, bV, v, w, x, y int32
	var z, A, B, bW, bX, bY, bZ, b0, b1, b2, b3, ng, cV, cW, cX, fF int32
	var K, L, N, O, P, Q, fG, nh, ni, aK, aL, aM, av, aw, ax, nj int32
	var nk, nl, nm, cY, fH, fI, fJ, fK, fL, fM, fN, fO, fP, bk, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, nn, no, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, np, nq, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, nr, ns, dh, di, dj, bl, dk, dl, dm, dn int32
	var do, nt, nu, d6, d7, d8, d9, ea, eb, ec, ed, nv, nw, bm, bn, bo int32
	var bp, bq, br, bs, nx, ny, nz, nA, nB, nC, nD, nE, nF, vC, vD, vE int32
	var fQ, fR, nG, nH, nI, nJ, g, e, h, vF, nK, vG, vH, fS, nL, ee int32
	var vI, nM, nN, vJ, vK, vL, vM, ay, vN, vO, nO, fT, fU int32
	var vP, vQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nY, p2, qd, qo, qJ, q1, rw, rW, r9, sv, sD, tm, tH, t1, ug, uw
	_, _, _, _ = uU, va, vn, vv
	nP = m.G0
	b = nP - 256
	m.G0 = b
	nQ = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[53])))
	if fV == 0 {
		goto bP
	}
	if fV != l0 {
		goto bQ
	}
	fT = 0
	fU = b
aa:
	m.G0 = fU + 256
	return fT
bP:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fW {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fW + 1
bR:
	fX = m.G1
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[53]))) = l0
	dp = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[54]))) = dp
	ef = 0
	if dp != 0 {
		goto bS
	}
	g = ef
	e = b
	h = 1
a:
	vF = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[53])))
	if nK == 0 {
		goto bT
	}
	vG = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[54])))
	if g^1|base.B2i32(vH == 0) != 0 {
		ee = nK
		goto bU
	}
	fS = m.G1
	Fn7208(m, fS+55904, h, fS+2397)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[53])))
	if nL == 0 {
		ay = e
		goto h
	}
	ee = nL
bU:
	vI = m.G1
	*(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[53]))) = 0
	nM = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < nM {
		ay = e
		goto h
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = nN
	if nN != 0 {
		ay = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	ay = e
h:
	vN = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[53])))
	if vO != 0 {
		goto bV
	}
	nO = -1
bW:
	fT = nO
	fU = ay
	goto aa
bQ:
	nR = m.G1
	nS = m.G6
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	m.Env.PyErr_SetString(m, nT, nR+121659)
	a = m.M
	fT = -1
	fU = b
	goto aa
bS:
	fY = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fY {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = fY + 1
bX:
	fZ = m.G1
	f0 = m.Env.PyImport_AddModuleRef(m, fZ+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[55]))) = f0
	if f0 == 0 {
		g = ef
		e = b
		h = 1
		goto a
	}
	f1 = m.G1
	f2 = m.Env.PyImport_AddModuleRef(m, f1+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[56]))) = f2
	if f2 == 0 {
		g = ef
		e = b
		h = 1
		goto a
	}
	f3 = 0
	eg = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[53])))
	nV = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[55])))
	nW = m.Env.PyObject_SetAttrString(m, nU, eg+104650, nV)
	a = m.M
	if !(f3 <= nW) {
		g = f3
		e = b
		h = 1
		goto a
	}
	nX = m.G7
	eh = *(*int32)(unsafe.Add(a, uint32(nX)))
	if eh&-65536 == 51314688 {
		goto bY
	}
	f4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eh) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eh)>>(uint(f4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ei = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ei + 55909
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ei + 61061
	f5 = b + 48
	nY = m.Env.PyOS_snprintf(m, f5, int32(200), ei+91543, b+f4)
	a = m.M
	f6 = 1
	ej = 0
	nZ = m.Env.PyErr_WarnEx(m, ej, f5, f6)
	a = m.M
	if nZ < ej {
		g = ej
		e = b
		h = f6
		goto a
	}
bY:
	f7 = 0
	n0 = m.G1
	f8 = m.Env.PyTuple_New(m, f7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[57]))) = f8
	if f8 == 0 {
		g = f7
		e = b
		h = 1
		goto a
	}
	f9 = 0
	ga = m.G1
	gb = m.Env.PyBytes_FromStringAndSize(m, ga+123923, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[58]))) = gb
	if gb == 0 {
		g = f9
		e = b
		h = 1
		goto a
	}
	gc = 0
	gd = m.G1
	ge = m.Env.PyUnicode_FromStringAndSize(m, gd+123923, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[59]))) = ge
	if ge == 0 {
		g = gc
		e = b
		h = 1
		goto a
	}
	ek = 0
	C = m.Env.PyBytes_FromStringAndSize(m, ek, int32(2483))
	a = m.M
	if C == ek {
		g = ek
		e = b
		h = 1
		goto a
	}
	cd = C + 16
	gf = 0
	gg = gf
	el = gf
bZ:
	n1 = m.G1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(n1+398736+el))))
	bt = gg
	dq = n2 | 65280
	aN = el + 1
b0:
	if dq&1 == 0 {
		goto b1
	}
	n3 = m.G1
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(n3+398736+aN))))
	*(*uint8)(unsafe.Add(a, uint32(cd+bt))) = uint8(n4)
	gh = 1
	ds = bt + gh
	dt = aN + gh
b2:
	if 2483 <= uint32(ds) {
		goto b3
	}
	if dq&512 == 0 {
		gg = ds
		el = dt
		goto bZ
	}
	bt = ds
	dq = int32(uint32(dq) >> 1)
	aN = dt
	goto b0
b3:
	if dt != 1797 {
		goto b4
	}
	eq = 0
	er = eq
	du = eq
	es = eq
b5:
	n8 = m.G1
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(n8+398128+du))))
	gl = n9 & 511
	gm = 0
	dv = m.Env.PyUnicode_DecodeUTF8(m, cd+er, gl, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dv
	if dv == gm {
		dw = dv
		goto ab
	}
	if uint32(es) < 29 {
		dw = dv
		goto ab
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dw = oa
ab:
	if dw != 0 {
		goto b6
	}
	gn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gn {
		goto u
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gp
	if gp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	g = 0
	e = b
	h = 1
	goto a
b1:
	gi = aN + 2
	n5 = m.G1
	gj = n5 + 398736 + aN
	gk = int32(*(*int8)(unsafe.Add(a, uint32(gj))))
	em = gk & 255
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(gj+1))))
	if gk <= -1 {
		goto b7
	}
	en = gi
	dr = ce
	eo = em
ac:
	ep = dr + 3
	if ep == 0 {
		goto b8
	}
	base.MemoryCopy(m, cd+bt, cd+(bt-(eo+dr))+-3, ep)
b8:
	ds = ep + bt
	dt = en
	goto b2
b7:
	if !(base.I32_extend8_s(ce) < 0) {
		en = gi
		dr = ce & 31
		eo = ce<<2&384 + em
		goto ac
	}
	n6 = m.G1
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(n6+398736+aN+2))))
	en = aN + 3
	dr = n7
	eo = ce<<7&16256 + em
	goto ac
ad:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	g = nI
	e = b
	h = nJ
	goto a
b4:
	vC = m.G1
	vD = m.G6
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	m.Env.PyErr_SetString(m, vE, vC+89834)
	a = m.M
	fQ = 1
	fR = 0
	nG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nG {
		g = fR
		e = b
		h = fQ
		goto a
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nH
	if nH != 0 {
		g = fR
		e = b
		h = fQ
		goto a
	}
	nI = fR
	nJ = fQ
	goto ad
b9:
	et = gq
	dx = -60
ca:
	gs = m.G1
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(gs+398672+dx+60))))
	gt = oc & 127
	gu = m.Env.PyBytes_FromStringAndSize(m, cd+et, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gs+952164+dx+788))) = gu
	if gu != 0 {
		goto cb
	}
	eu = 1
	ev = 0
	gv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gv {
		g = ev
		e = b
		h = eu
		goto a
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gw
	if gw == 0 {
		nI = ev
		nJ = eu
		goto ad
	}
	g = ev
	e = b
	h = eu
	goto a
b6:
	ob = m.G1
	*(*int32)(unsafe.Add(a, uint32(ob+952164+du+192))) = dw
	gq = er + gl
	gr = es + 1
	if gr != 134 {
		er = gq
		du = du + 4
		es = gr
		goto b5
	}
	goto b9
cc:
	gy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gy {
		goto ae
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gz
	if gz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	ew = 192
cd:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od+952164+ew)))
	of = m.Env.PyObject_Hash(m, oe)
	a = m.M
	if of == -1 {
		goto u
	}
	gA = ew + 4
	if gA != 788 {
		ew = gA
		goto cd
	}
	og = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = og
	gB = 1
	cf = m.Env.PyTuple_Pack(m, gB, b)
	a = m.M
	if cf == 0 {
		goto ce
	}
	gC = m.G1
	gD = Fn7187(m, 0, gC+777472, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[60]))) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gE {
		ex = gD
		goto cf
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = gF
	if gF != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
cg:
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[60])))
	ex = oi
cf:
	if ex != 0 {
		gG = ex
		goto af
	}
ce:
	oj = m.Env.PyErr_Occurred(m)
	a = m.M
	if oj == 0 {
		goto ch
	}
	g = gB
	e = b
	h = 1
	goto a
cb:
	gx = dx + 4
	if gx != 0 {
		et = et + gt
		dx = gx
		goto ca
	}
	goto cc
af:
	gH = m.G1
	gI = 0
	gJ = Fn7187(m, gG, gH+777560, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[61]))) = gJ
	if gJ == gI {
		goto ci
	}
	gK = m.G1
	gL = 0
	gM = Fn7187(m, gL, gK+777580, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[62]))) = gM
	if gM != 0 {
		goto cj
	}
ci:
	om = m.Env.PyErr_Occurred(m)
	a = m.M
	if om != 0 {
		goto b
	}
cj:
	on = m.Env.PyErr_Occurred(m)
	a = m.M
	if on != 0 {
		goto b
	}
	oo = m.Env.PyErr_Occurred(m)
	a = m.M
	if oo != 0 {
		goto b
	}
	op = m.Env.PyErr_Occurred(m)
	a = m.M
	if op != 0 {
		goto b
	}
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[63])))
	if or == 0 {
		goto ck
	}
	ey = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[53])))
	ot = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[64])))
	ou = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[65])))
	ov = m.Env.PyObject_SetAttr(m, os, ot, ou)
	a = m.M
	if ov < 0 {
		goto b
	}
ck:
	ez = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ez == 0 {
		goto b
	}
	ow = m.G1
	ox = m.Env.PyDict_GetItemString(m, ez, ow+55909)
	a = m.M
	if ox != 0 {
		goto cl
	}
	gN = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[53])))
	oz = m.Env.PyDict_SetItemString(m, ez, gN+55909, oy)
	a = m.M
	if oz < 0 {
		goto b
	}
cl:
	oA = Fn7188(m)
	a = m.M
	if oA < 0 {
		goto b
	}
	oB = Fn7189(m)
	a = m.M
	if oB < 0 {
		goto b
	}
	oC = Fn7190(m)
	a = m.M
	if oC < 0 {
		goto b
	}
	oD = Fn7191(m)
	a = m.M
	if oD < 0 {
		goto b
	}
	oE = Fn7192(m)
	a = m.M
	if oE < 0 {
		goto b
	}
	oF = Fn7193(m)
	a = m.M
	if oF < 0 {
		goto b
	}
	oG = Fn7194(m)
	a = m.M
	if oG < 0 {
		goto b
	}
	oH = Fn7195(m)
	a = m.M
	if oH < 0 {
		goto b
	}
	aO = 1
	eA = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[54])))
	oJ = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[66])))
	oK = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[67])))
	oL = m.Env.PyDict_SetItem(m, oI, oJ, oK)
	a = m.M
	if 0 <= oL {
		goto cm
	}
	g = aO
	e = b
	h = 3
	goto a
ch:
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[60])))
	gG = ol
	goto af
b:
	nF = 1
	g = nF
	e = b
	h = nF
	goto a
cm:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[68])))
	dy = 0
	bu = Fn7196(m, oN, dy, dy, dy, dy)
	a = m.M
	if bu == 0 {
		g = aO
		e = b
		h = 13
		goto a
	}
	gO = 0
	gP = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[54])))
	oP = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[68])))
	oQ = m.Env.PyDict_SetItem(m, oO, oP, bu)
	a = m.M
	if gO <= oQ {
		goto cn
	}
	av = bu
	aw = 13
	ax = gO
i:
	nj = av
	nk = aw
	nl = 0
	nm = ax
co:
	cY = 0
	fH = nj
	fI = nk
	fJ = cY
	fK = cY
	fL = nl
	fM = nm
	fN = cY
	fO = cY
	fP = cY
ag:
	bk = fH
	b4 = fI
	b5 = fJ
	b6 = 0
	b7 = fK
	b8 = fL
	b9 = fM
	ca = fN
	cb = fO
	cc = fP
p:
	nn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < nn {
		goto ah
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = no
	if no != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ah:
	if b6 == 0 {
		cZ = b4
		c0 = b5
		c1 = b7
		c2 = b8
		c3 = b9
		c4 = ca
		c5 = cb
		c6 = cc
		goto v
	}
	dX = b4
	dY = b5
	dZ = b6
	d0 = b7
	d1 = b8
	d2 = b9
	d3 = ca
	d4 = cb
	d5 = cc
cp:
	np = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < np {
		cZ = dX
		c0 = dY
		c1 = d0
		c2 = d1
		c3 = d2
		c4 = d3
		c5 = d4
		c6 = d5
		goto v
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = nq
	if nq != 0 {
		cZ = dX
		c0 = dY
		c1 = d0
		c2 = d1
		c3 = d2
		c4 = d3
		c5 = d4
		c6 = d5
		goto v
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	cZ = dX
	c0 = dY
	c1 = d0
	c2 = d1
	c3 = d2
	c4 = d3
	c5 = d4
	c6 = d5
v:
	if c4 == 0 {
		dh = aO
		di = b
		dj = cZ
		bl = c0
		dk = c1
		dl = c2
		dm = c3
		dn = c5
		do = c6
		goto w
	}
	c7 = aO
	c8 = b
	c9 = cZ
	da = c0
	db = c1
	dc = c2
	dd = c3
	de = c4
	df = c5
	dg = c6
ai:
	nr = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < nr {
		dh = c7
		di = c8
		dj = c9
		bl = da
		dk = db
		dl = dc
		dm = dd
		dn = df
		do = dg
		goto w
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = ns
	if ns != 0 {
		dh = c7
		di = c8
		dj = c9
		bl = da
		dk = db
		dl = dc
		dm = dd
		dn = df
		do = dg
		goto w
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	dh = c7
	di = c8
	dj = c9
	bl = da
	dk = db
	dl = dc
	dm = dd
	dn = df
	do = dg
w:
	if bl == 0 {
		goto x
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < nt {
		goto x
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = nu
	if nu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
x:
	if dk == 0 {
		bm = dh
		bn = di
		bo = dj
		bp = dl
		bq = dm
		br = dn
		bs = do
		goto y
	}
	d6 = dh
	d7 = di
	d8 = dj
	d9 = dk
	ea = dl
	eb = dm
	ec = dn
	ed = do
cq:
	nv = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < nv {
		bm = d6
		bn = d7
		bo = d8
		bp = ea
		bq = eb
		br = ec
		bs = ed
		goto y
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = nw
	if nw != 0 {
		bm = d6
		bn = d7
		bo = d8
		bp = ea
		bq = eb
		br = ec
		bs = ed
		goto y
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	bm = d6
	bn = d7
	bo = d8
	bp = ea
	bq = eb
	br = ec
	bs = ed
y:
	if br == 0 {
		goto z
	}
	nx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nx {
		goto z
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ny
	if ny != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
z:
	if bs == 0 {
		goto A
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < nz {
		goto A
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = nA
	if nA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
A:
	if bp == 0 {
		goto B
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < nB {
		goto B
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = nC
	if nC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
B:
	if bq == 0 {
		g = bm
		e = bn
		h = bo
		goto a
	}
	nD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nD {
		g = bm
		e = bn
		h = bo
		goto a
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nE
	if nE != 0 {
		g = bm
		e = bn
		h = bo
		goto a
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	g = bm
	e = bn
	h = bo
	goto a
cn:
	gQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gQ {
		goto aj
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gR
	if gR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aj:
	gS = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oR
	eB = 0
	oS = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[70])))
	aP = Fn7196(m, oS, b+48, 1, eB, eB)
	a = m.M
	if aP == 0 {
		g = 1
		e = b
		h = 14
		goto a
	}
	gT = 14
	oT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[69])))
	bv = Fn7197(m, aP, gU)
	a = m.M
	if bv == 0 {
		aK = aP
		aL = gT
		aM = eB
		goto j
	}
	gV = 0
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[54])))
	oW = m.Env.PyDict_SetItem(m, oV, gU, bv)
	a = m.M
	if oW < gV {
		V = aP
		W = gT
		X = bv
		Y = gV
		goto f
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gW {
		goto ak
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gX
	if gX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ak:
	gY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gY {
		goto al
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gZ
	if gZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
al:
	g0 = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oX
	eC = 0
	oY = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[72])))
	aQ = Fn7196(m, oY, b+48, 1, eC, eC)
	a = m.M
	if aQ != 0 {
		goto cr
	}
	g = 1
	e = b
	h = 15
	goto a
j:
	nj = aK
	nk = aL
	nl = aM
	nm = 0
	goto co
am:
	av = nh
	aw = ni
	ax = 0
	goto i
d:
	fG = 0
	dX = K
	dY = L
	dZ = N
	d0 = O
	d1 = fG
	d2 = fG
	d3 = P
	d4 = Q
	d5 = fG
	goto cp
n:
	fF = 0
	K = cV
	L = fF
	N = cW
	O = fF
	P = cX
	Q = fF
	goto d
l:
	ng = 0
	bk = bW
	b4 = bX
	b5 = ng
	b6 = bY
	b7 = bZ
	b8 = b0
	b9 = b1
	ca = ng
	cb = b2
	cc = b3
	goto p
c:
	bW = v
	bX = w
	bY = x
	bZ = y
	b0 = z
	b1 = A
	b2 = 0
	b3 = B
	goto l
m:
	v = bQ
	w = bR
	x = bS
	y = bT
	z = bU
	A = bV
	B = 0
	goto c
C:
	bQ = S
	bR = ir
	bS = l
	bT = aV
	bU = fE
	bV = 0
	goto m
D:
	nf = 0
	bW = fy
	bX = fz
	bY = fA
	bZ = nf
	b0 = fB
	b1 = fC
	b2 = nf
	b3 = fD
	goto l
e:
	fy = F
	fz = G
	fA = H
	fB = I
	fC = J
	fD = 0
	goto D
an:
	ne = 0
	bk = m6
	b4 = m7
	b5 = ne
	b6 = m8
	b7 = ne
	b8 = m9
	b9 = na
	ca = nb
	cb = nc
	cc = nd
	goto p
q:
	m6 = dQ
	m7 = dR
	m8 = dS
	m9 = dT
	na = dU
	nb = dV
	nc = 0
	nd = dW
	goto an
ao:
	K = jk
	L = 0
	N = q
	O = r
	P = D
	Q = eW
	goto d
r:
	fx = 0
	bk = dJ
	b4 = dK
	b5 = fx
	b6 = dL
	b7 = dM
	b8 = dN
	b9 = dO
	ca = dP
	cb = fx
	cc = fx
	goto p
E:
	dJ = fr
	dK = fs
	dL = ft
	dM = fu
	dN = 0
	dO = fv
	dP = fw
	goto r
ap:
	m5 = 0
	K = m1
	L = m2
	N = m3
	O = m5
	P = m4
	Q = m5
	goto d
g:
	dJ = aa
	dK = ab
	dL = ac
	dM = ad
	dN = ae
	dO = 0
	dP = af
	goto r
s:
	m0 = 0
	bQ = dF
	bR = dG
	bS = dH
	bT = dI
	bU = m0
	bV = m0
	goto m
k:
	v = be
	w = bf
	x = bg
	y = bh
	z = bi
	A = 0
	B = bj
	goto c
F:
	mZ = 0
	K = fn
	L = mZ
	N = fo
	O = fp
	P = fq
	Q = mZ
	goto d
f:
	F = V
	G = W
	H = X
	I = Y
	J = 0
	goto e
cr:
	g1 = 15
	oZ = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[71])))
	bw = Fn7197(m, aQ, g2)
	a = m.M
	if bw == 0 {
		aK = aQ
		aL = g1
		aM = eC
		goto j
	}
	g3 = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[54])))
	o2 = m.Env.PyDict_SetItem(m, o1, g2, bw)
	a = m.M
	if o2 < g3 {
		V = aQ
		W = g1
		X = bw
		Y = g3
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g4 {
		goto aq
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g5
	if g5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aq:
	g6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g6 {
		goto ar
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g7
	if g7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ar:
	aR = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o4
	vP = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vP
	o5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o6
	o7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[79])))
	g8 = 0
	bx = Fn7196(m, o8, b+48, 7, g8, g8)
	a = m.M
	if bx == 0 {
		g = 1
		e = b
		h = 16
		goto a
	}
	by = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pa
	vQ = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vQ
	pb = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pd
	eD = 0
cs:
	g9 = *(*int32)(unsafe.Add(a, uint32(b+48+eD)))
	bz = Fn7197(m, bx, g9)
	a = m.M
	if bz == 0 {
		goto as
	}
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[54])))
	pg = m.Env.PyDict_SetItem(m, pf, g9, bz)
	a = m.M
	if pg < 0 {
		goto as
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ha {
		goto at
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hb
	if hb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
at:
	hc = eD + 4
	if hc != 28 {
		eD = hc
		goto cs
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hd {
		goto au
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = he
	if he != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
au:
	hf = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ph
	eE = 0
	pi = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[81])))
	aS = Fn7196(m, pi, b+48, 1, eE, eE)
	a = m.M
	if aS != 0 {
		goto ct
	}
	g = 1
	e = b
	h = 17
	goto a
cu:
	if q == n {
		goto cv
	}
	jh = 0
	rh = m.G1
	ri = m.Env.PyDict_SetItemString(m, r, rh+104743, n)
	a = m.M
	if ri < jh {
		aa = n
		ab = dB
		ac = q
		ad = r
		ae = jh
		af = D
		goto g
	}
cv:
	ji = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ji {
		goto av
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jj
	if jj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	jk = 103
	eW = 0
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[68])))
	aE = Fn7198(m, rk)
	a = m.M
	if aE == eW {
		goto ao
	}
	rl = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[82])))
	rm = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(rm)+72))
	if jm == 0 {
		goto cw
	}
	rn = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, aE, jl)
	a = m.M
	bK = rn
cx:
	if bK == 0 {
		K = jk
		L = aE
		N = q
		O = r
		P = D
		Q = eW
		goto d
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jn {
		goto aw
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jo
	if jo != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	aY = Fn7199(m, bK, b+52, -2147483648)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jp {
		goto ax
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jq
	if jq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ax:
	if aY == 0 {
		goto ao
	}
	rp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rq = m.G9
	rr = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[83])))
	if rp != rq {
		goto cy
	}
	rs = m.Env.PyDict_SetItem(m, r, jr, aY)
	a = m.M
	js = rs
cz:
	jt = 0
	if jt <= js {
		goto cA
	}
	fr = aY
	fs = 103
	ft = q
	fu = r
	fv = jt
	fw = D
	goto E
ay:
	dQ = jb
	dR = jc
	dS = jd
	dT = je
	dU = jf
	dV = jg
	dW = 0
	goto q
cB:
	i8 = 0
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[84])))
	rg = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[85])))
	r = Fn7201(m, D, q, ja, ja, rg, i8)
	a = m.M
	if r != 0 {
		goto cu
	}
	jb = n
	jc = dB
	jd = q
	je = i8
	jf = 0
	jg = D
	goto ay
G:
	F = eS
	G = eT
	H = eU
	I = 0
	J = eV
	goto e
az:
	hy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hy {
		goto aA
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hz
	if hz != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aA:
	if hx == 0 {
		goto t
	}
	eG = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[87])))
	hA = 1
	pC = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[88])))
	aU = Fn7196(m, pB, b+48, hA, pC, hA)
	a = m.M
	if aU != 0 {
		goto cC
	}
	g = 1
	e = b
	h = 22
	goto a
as:
	eS = bx
	eT = 16
	eU = bz
	eV = 0
	goto G
ct:
	hg = 17
	pj = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[80])))
	bA = Fn7197(m, aS, hh)
	a = m.M
	if bA == 0 {
		aK = aS
		aL = hg
		aM = eE
		goto j
	}
	hi = 0
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[54])))
	pm = m.Env.PyDict_SetItem(m, pl, hh, bA)
	a = m.M
	if pm < hi {
		V = aS
		W = hg
		X = bA
		Y = hi
		goto f
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hj {
		goto aB
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hk
	if hk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aB:
	hl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hl {
		goto aC
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hm
	if hm != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aC:
	eF = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[90])))
	hn = 1
	pp = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[91])))
	aT = Fn7196(m, po, b+48, hn, pp, hn)
	a = m.M
	if aT == 0 {
		g = 1
		e = b
		h = 19
		goto a
	}
	ho = 19
	pq = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[89])))
	bB = Fn7197(m, aT, hp)
	a = m.M
	if bB == 0 {
		nh = aT
		ni = ho
		goto am
	}
	hq = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[54])))
	pt = m.Env.PyDict_SetItem(m, ps, hp, bB)
	a = m.M
	if pt < hq {
		V = aT
		W = ho
		X = bB
		Y = hq
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hr {
		goto aD
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hs
	if hs != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aD:
	ht = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ht {
		goto aE
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hu
	if hu != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aE:
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[73])))
	Z = Fn7198(m, pv)
	a = m.M
	if Z == 0 {
		g = 1
		e = b
		h = 21
		goto a
	}
	pw = m.G31
	if Z == pw {
		goto aF
	}
	px = m.G30
	if Z == px {
		goto aF
	}
	py = m.G5
	if Z != py {
		goto cD
	}
aF:
	pz = m.G31
	hx = base.B2i32(Z == pz)
	goto az
cD:
	hv = 0
	hw = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if hv <= hw {
		hx = hw
		goto az
	}
	av = Z
	aw = 21
	ax = hv
	goto i
t:
	hI = 24
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[76])))
	cg = Fn7198(m, pI)
	a = m.M
	if cg != 0 {
		goto cE
	}
	g = 1
	e = b
	h = hI
	goto a
cC:
	hB = 22
	pD = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[86])))
	bC = Fn7197(m, aU, hC)
	a = m.M
	if bC == 0 {
		nh = aU
		ni = hB
		goto am
	}
	hD = 0
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[54])))
	pG = m.Env.PyDict_SetItem(m, pF, hC, bC)
	a = m.M
	if pG < hD {
		V = aU
		W = hB
		X = bC
		Y = hD
		goto f
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hE {
		goto aG
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hF
	if hF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aG:
	hG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hG {
		goto t
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hH
	if hH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto t
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pK
	bD = Fn7199(m, cg, b+52, -2147483647)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hJ {
		goto aH
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hK
	if hK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aH:
	if bD == 0 {
		g = 1
		e = b
		h = hI
		goto a
	}
	hL = 0
	hM = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[54])))
	pM = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[92])))
	pN = m.Env.PyDict_SetItem(m, pL, pM, bD)
	a = m.M
	if !(hL <= pN) {
		av = bD
		aw = 24
		ax = hL
		goto i
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hN {
		goto aI
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hO
	if hO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aI:
	hP = 25
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[76])))
	ch = Fn7198(m, pP)
	a = m.M
	if ch == 0 {
		g = 1
		e = b
		h = hP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pR
	bE = Fn7199(m, ch, b+52, -2147483647)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hQ {
		goto aJ
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hR
	if hR != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aJ:
	if bE == 0 {
		g = 1
		e = b
		h = hP
		goto a
	}
	hS = 0
	hT = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[54])))
	pT = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[93])))
	pU = m.Env.PyDict_SetItem(m, pS, pT, bE)
	a = m.M
	if !(hS <= pU) {
		av = bE
		aw = 25
		ax = hS
		goto i
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hU {
		goto aK
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hV
	if hV != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aK:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		g = 1
		e = b
		h = 28
		goto a
	}
	eH = 0
	hW = 28
	hX = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[94])))
	pW = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[95])))
	pX = m.Env.PyDict_SetItem(m, ag, pV, pW)
	a = m.M
	if pX < eH {
		aK = ag
		aL = hW
		aM = eH
		goto j
	}
	ci = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[96])))
	pZ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[85])))
	p0 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[54])))
	p1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[97])))
	az = Fn7200(m, ci+777232, 8, pY, pZ, p0, p1)
	a = m.M
	if az == 0 {
		aK = ag
		aL = hW
		aM = eH
		goto j
	}
	p2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ag
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cj + 1
	if cj == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cj
	if cj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
H:
	hY = 0
	hZ = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[54])))
	p4 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[96])))
	p5 = m.Env.PyDict_SetItem(m, p3, p4, az)
	a = m.M
	if !(hY <= p5) {
		eI = 0
		K = 28
		L = eI
		N = az
		O = eI
		P = hY
		Q = eI
		goto d
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h0 {
		goto aL
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h1
	if h1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aL:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		g = 1
		e = b
		h = 43
		goto a
	}
	eJ = 0
	h2 = 43
	h3 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[94])))
	p7 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[95])))
	p8 = m.Env.PyDict_SetItem(m, ah, p6, p7)
	a = m.M
	if p8 < eJ {
		cV = h2
		cW = ah
		cX = eJ
		goto n
	}
	ck = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[98])))
	qa = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[85])))
	qb = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[54])))
	qc = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[99])))
	aA = Fn7200(m, ck+777248, 8, p9, qa, qb, qc)
	a = m.M
	if aA == 0 {
		cV = h2
		cW = ah
		cX = eJ
		goto n
	}
	qd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = ah
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cl + 1
	if cl == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cl
	if cl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
I:
	h4 = 0
	h5 = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[54])))
	qf = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[98])))
	qg = m.Env.PyDict_SetItem(m, qe, qf, aA)
	a = m.M
	if !(h4 <= qg) {
		av = aA
		aw = 43
		ax = h4
		goto i
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h6 {
		goto aM
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h7
	if h7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		g = 1
		e = b
		h = 55
		goto a
	}
	eK = 0
	h8 = 55
	h9 = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[94])))
	qi = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[95])))
	qj = m.Env.PyDict_SetItem(m, ai, qh, qi)
	a = m.M
	if qj < eK {
		aK = ai
		aL = h8
		aM = eK
		goto j
	}
	cm = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[100])))
	ql = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[85])))
	qm = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[54])))
	qn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[101])))
	aB = Fn7200(m, cm+777264, 8, qk, ql, qm, qn)
	a = m.M
	if aB == 0 {
		aK = ai
		aL = h8
		aM = eK
		goto j
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = ai
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cn {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cn + 1
	if cn == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cn
	if cn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	ia = 0
	ib = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[54])))
	qq = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[100])))
	qr = m.Env.PyDict_SetItem(m, qp, qq, aB)
	a = m.M
	if !(ia <= qr) {
		eL = 0
		K = 55
		L = eL
		N = aB
		O = eL
		P = ia
		Q = eL
		goto d
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ic {
		goto aN
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = id
	if id != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	ie = 0
	dz = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[57])))
	ig = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[102])))
	qt = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[85])))
	qu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[103])))
	l = Fn7201(m, ie, qs, ig, ig, qt, qu)
	a = m.M
	if l == 0 {
		g = 1
		e = b
		h = 72
		goto a
	}
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		eM = 0
		K = 72
		L = eM
		N = l
		O = eM
		P = ie
		Q = eM
		goto d
	}
	ih = 0
	eN = 72
	ii = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[104])))
	qw = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[105])))
	qx = m.Env.PyDict_SetItem(m, R, qv, qw)
	a = m.M
	if qx < ih {
		V = R
		W = eN
		X = l
		Y = ih
		goto f
	}
	ij = 0
	ik = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[106])))
	qz = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[107])))
	qA = m.Env.PyDict_SetItem(m, R, qy, qz)
	a = m.M
	if qA < ij {
		V = R
		W = eN
		X = l
		Y = ij
		goto f
	}
	qB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qC = m.G9
	qD = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[108])))
	if qB != qC {
		goto cF
	}
	qE = m.Env.PyDict_SetItem(m, l, il, R)
	a = m.M
	im = qE
cG:
	in = 0
	if im < in {
		V = R
		W = eN
		X = l
		Y = in
		goto f
	}
	io = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < io {
		goto aO
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ip
	if ip != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aO:
	iq = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[57])))
	qH = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[102])))
	qI = m.G8
	S = Fn7202(m, qI, qH, qG, l)
	a = m.M
	if S != 0 {
		goto cH
	}
	dA = 0
	K = 72
	L = dA
	N = l
	O = dA
	P = dA
	Q = dA
	goto d
cF:
	qF = m.Env.PyObject_SetItem(m, l, il, R)
	a = m.M
	im = qF
	goto cG
cH:
	qJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eO = 0
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[77])))
	aV = Fn7198(m, qL)
	a = m.M
	if aV == eO {
		V = S
		W = 70
		X = l
		Y = eO
		goto f
	}
	ir = 71
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[69])))
	bF = Fn7198(m, qN)
	a = m.M
	if bF == 0 {
		fE = eO
		goto C
	}
	qO = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qO
	qP = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qP
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eP
	qQ = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[109])))
	if aW == 0 {
		bQ = S
		bR = ir
		bS = l
		bT = aV
		bU = eP
		bV = bF
		goto m
	}
	is = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < is {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = is + 1
cI:
	co = m.Env.PyObject_Vectorcall(m, bF, b+52, int32(-2147483648), aW)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < it {
		goto aP
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iu
	if iu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aP:
	iv = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iv {
		goto aQ
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = iw
	if iw != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aQ:
	if co == 0 {
		fE = eP
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ix
	cp = Fn7199(m, co, b+52, -2147483647)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iy {
		goto aR
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iz
	if iz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aR:
	if cp == 0 {
		fE = ix
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp
	bG = Fn7199(m, aV, b+52, -2147483647)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iA {
		goto aS
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iB
	if iB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aS:
	iC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iC {
		goto aT
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iD
	if iD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aT:
	if bG == 0 {
		eS = S
		eT = 70
		eU = l
		eV = 0
		goto G
	}
	iE = 0
	iF = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[54])))
	qS = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[102])))
	qT = m.Env.PyDict_SetItem(m, qR, qS, bG)
	a = m.M
	if !(iE <= qT) {
		jb = S
		jc = 72
		jd = l
		je = 0
		jf = iE
		jg = bG
		goto ay
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iG {
		goto aU
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iH
	if iH != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aU:
	iI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iI {
		goto aV
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iJ
	if iJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	iK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iK {
		goto aW
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iL
	if iL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aW:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		g = 1
		e = b
		h = 83
		goto a
	}
	iM = 0
	iN = 83
	iO = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[94])))
	qV = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[102])))
	qW = m.Env.PyDict_SetItem(m, aj, qU, qV)
	a = m.M
	if qW < iM {
		cV = iN
		cW = aj
		cX = iM
		goto n
	}
	eQ = 0
	cq = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[110])))
	qY = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[85])))
	qZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[54])))
	q0 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[111])))
	aC = Fn7200(m, cq+777280, eQ, qX, qY, qZ, q0)
	a = m.M
	if aC == eQ {
		cV = iN
		cW = aj
		cX = eQ
		goto n
	}
	q1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = aj
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cr + 1
	if cr == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cr
	if cr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	iP = 0
	iQ = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[54])))
	q3 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[110])))
	q4 = m.Env.PyDict_SetItem(m, q2, q3, aC)
	a = m.M
	if !(iP <= q4) {
		av = aC
		aw = 83
		ax = iP
		goto i
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iR {
		goto aX
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iS
	if iS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aX:
	iT = 99
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[80])))
	cs = Fn7198(m, q6)
	a = m.M
	if cs == 0 {
		g = 1
		e = b
		h = iT
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bH = Fn7199(m, cs, b+52, -2147483648)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iU {
		goto aY
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iV
	if iV != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aY:
	if bH == 0 {
		g = 1
		e = b
		h = iT
		goto a
	}
	eR = 0
	iW = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[54])))
	q8 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[112])))
	q9 = m.Env.PyDict_SetItem(m, q7, q8, bH)
	a = m.M
	if !(eR <= q9) {
		av = bH
		aw = 99
		ax = eR
		goto i
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iX {
		goto aZ
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iY
	if iY != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aZ:
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[68])))
	aD = Fn7198(m, rb)
	a = m.M
	if aD == 0 {
		g = 1
		e = b
		h = 102
		goto a
	}
	rc = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[113])))
	rd = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if i0 == 0 {
		goto cJ
	}
	re = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, aD, iZ)
	a = m.M
	aX = re
cK:
	if aX != 0 {
		goto cL
	}
	av = aD
	aw = 102
	ax = eR
	goto i
cJ:
	rf = m.Env.PyObject_GetAttr(m, aD, iZ)
	a = m.M
	aX = rf
	goto cK
cL:
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < i1 {
		goto a0
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = i2
	if i2 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	n = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if n == 0 {
		bI = 0
		c7 = aO
		c8 = b
		c9 = 102
		da = bI
		db = bI
		dc = bI
		dd = bI
		de = aX
		df = bI
		dg = bI
		goto ai
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i3 {
		goto a1
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i4
	if i4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a1:
	i5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i5 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = i5 + 1
cM:
	dB = 102
	q = Fn7203(m, n)
	a = m.M
	if q == 0 {
		bJ = 0
		fH = n
		fI = dB
		fJ = bJ
		fK = bJ
		fL = bJ
		fM = bJ
		fN = n
		fO = bJ
		fP = bJ
		goto ag
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i6 {
		goto a2
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i7
	if i7 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a2:
	D = Fn7204(m, q)
	a = m.M
	if D != 0 {
		goto cB
	}
	eS = n
	eT = dB
	eU = q
	eV = 0
	goto G
cw:
	ro = m.Env.PyObject_GetAttr(m, aE, jl)
	a = m.M
	bK = ro
	goto cx
cy:
	rt = m.Env.PyObject_SetItem(m, r, jr, aY)
	a = m.M
	js = rt
	goto cz
cA:
	ju = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ju {
		goto a3
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jv
	if jv != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a3:
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[84])))
	aZ = Fn7202(m, D, rv, q, r)
	a = m.M
	if aZ == 0 {
		fn = 102
		fo = q
		fp = r
		fq = D
		goto F
	}
	rw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	jw = 0
	jx = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[54])))
	ry = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[84])))
	rz = m.Env.PyDict_SetItem(m, rx, ry, aZ)
	a = m.M
	if !(jw <= rz) {
		fr = aZ
		fs = 102
		ft = q
		fu = r
		fv = jw
		fw = D
		goto E
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jy {
		goto a4
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jz
	if jz != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a4:
	jA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jA {
		goto a5
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jB
	if jB != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a5:
	jC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jC {
		goto a6
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jD
	if jD != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a6:
	jE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jE {
		goto a7
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jF
	if jF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a7:
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[75])))
	a0 = Fn7198(m, rB)
	a = m.M
	if a0 == 0 {
		g = 1
		e = b
		h = 106
		goto a
	}
	jG = 106
	jH = 0
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[92])))
	bL = Fn7198(m, rD)
	a = m.M
	if bL == 0 {
		eX = 0
		K = jG
		L = jH
		N = a0
		O = eX
		P = eX
		Q = eX
		goto d
	}
	bM = Fn7205(m, a0, bL)
	a = m.M
	if bM == 0 {
		m1 = jG
		m2 = jH
		m3 = a0
		m4 = bL
		goto ap
	}
	jI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jI {
		goto a8
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jJ
	if jJ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a8:
	jK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jK {
		goto a9
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jL
	if jL != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bM
	o = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if o == 0 {
		dC = 0
		d6 = aO
		d7 = b
		d8 = 106
		d9 = bM
		ea = dC
		eb = dC
		ec = dC
		ed = dC
		goto cq
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jM {
		goto ba
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jN
	if jN != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ba:
	jO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jO {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = jO + 1
cN:
	j = Fn7203(m, o)
	a = m.M
	if j == 0 {
		ct = 0
		c7 = aO
		c8 = b
		c9 = 106
		da = ct
		db = o
		dc = ct
		dd = ct
		de = o
		df = ct
		dg = ct
		goto ai
	}
	jP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jP {
		goto bb
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jQ
	if jQ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bb:
	jR = 106
	eY = 0
	k = Fn7204(m, j)
	a = m.M
	if k == eY {
		m1 = jR
		m2 = eY
		m3 = j
		m4 = o
		goto ap
	}
	eZ = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[114])))
	rE = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[85])))
	rF = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[115])))
	i = Fn7201(m, k, j, jS, jS, rE, rF)
	a = m.M
	if i == 0 {
		K = jR
		L = eY
		N = j
		O = k
		P = o
		Q = 0
		goto d
	}
	if j == o {
		goto cO
	}
	jT = 0
	rG = m.G1
	rH = m.Env.PyDict_SetItemString(m, i, rG+104743, o)
	a = m.M
	if !(jT <= rH) {
		fr = i
		fs = 106
		ft = j
		fu = k
		fv = jT
		fw = o
		goto E
	}
cO:
	jU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jU {
		goto bc
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jV
	if jV != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bc:
	rI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rJ = m.G9
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[116])))
	jY = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[117])))
	if rI != rJ {
		goto cP
	}
	rK = m.Env.PyDict_SetItem(m, i, jY, jX)
	a = m.M
	jZ = rK
cQ:
	e0 = 0
	if e0 <= jZ {
		goto cR
	}
	bQ = i
	bR = 114
	bS = j
	bT = k
	bU = 0
	bV = e0
	goto m
cP:
	rL = m.Env.PyObject_SetItem(m, i, jY, jX)
	a = m.M
	jZ = rL
	goto cQ
cR:
	cu = 116
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		bQ = i
		bR = cu
		bS = j
		bT = k
		bU = 0
		bV = e0
		goto m
	}
	j0 = 0
	j1 = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[118])))
	rN = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[119])))
	rO = m.Env.PyDict_SetItem(m, T, rM, rN)
	a = m.M
	if rO < j0 {
		aa = i
		ab = cu
		ac = j
		ad = k
		ae = j0
		af = T
		goto g
	}
	j2 = 0
	j3 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[120])))
	rQ = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[121])))
	rR = m.Env.PyDict_SetItem(m, T, rP, rQ)
	a = m.M
	if rR < j2 {
		aa = i
		ab = cu
		ac = j
		ad = k
		ae = j2
		af = T
		goto g
	}
	e1 = 0
	cv = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[122])))
	rT = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[85])))
	rU = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[54])))
	rV = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[123])))
	ak = Fn7200(m, cv+777296, e1, rS, rT, rU, rV)
	a = m.M
	if ak == e1 {
		aa = i
		ab = cu
		ac = j
		ad = k
		ae = e1
		af = T
		goto g
	}
	rW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = T
	cw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cw + 1
	if cw == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	rX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rY = m.G9
	rZ = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[124])))
	if rX != rY {
		goto cS
	}
	r0 = m.Env.PyDict_SetItem(m, i, j4, ak)
	a = m.M
	j5 = r0
cT:
	j6 = 0
	if j6 <= j5 {
		goto cU
	}
	v = i
	w = cu
	x = j
	y = k
	z = ak
	A = 0
	B = j6
	goto c
cS:
	r1 = m.Env.PyObject_SetItem(m, i, j4, ak)
	a = m.M
	j5 = r1
	goto cT
cU:
	j7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < j7 {
		goto bd
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j8
	if j8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bd:
	dD = 121
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		dF = i
		dG = dD
		dH = j
		dI = k
		goto s
	}
	j9 = 0
	ka = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[94])))
	r3 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[125])))
	r4 = m.Env.PyDict_SetItem(m, al, r2, r3)
	a = m.M
	if r4 < j9 {
		be = i
		bf = dD
		bg = j
		bh = k
		bi = al
		bj = j9
		goto k
	}
	e2 = 0
	cx = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[126])))
	r6 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[85])))
	r7 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[54])))
	r8 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[127])))
	am = Fn7200(m, cx+777312, e2, r5, r6, r7, r8)
	a = m.M
	if am == e2 {
		be = i
		bf = dD
		bg = j
		bh = k
		bi = al
		bj = e2
		goto k
	}
	r9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = al
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cy + 1
	if cy == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cy
	if cy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	sa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sb = m.G9
	sc = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[128])))
	if sa != sb {
		goto cV
	}
	sd = m.Env.PyDict_SetItem(m, i, kb, am)
	a = m.M
	kc = sd
cW:
	kd = 0
	if kc < kd {
		aa = i
		ab = dD
		ac = j
		ad = k
		ae = kd
		af = am
		goto g
	}
	ke = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ke {
		goto be
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kf
	if kf != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
be:
	a1 = 124
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		dF = i
		dG = a1
		dH = j
		dI = k
		goto s
	}
	kg = 0
	kh = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[129])))
	sg = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[130])))
	sh = m.Env.PyDict_SetItem(m, s, sf, sg)
	a = m.M
	if sh < kg {
		aa = i
		ab = a1
		ac = j
		ad = k
		ae = kg
		af = s
		goto g
	}
	ki = 0
	kj = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[131])))
	sj = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[132])))
	sk = m.Env.PyDict_SetItem(m, s, si, sj)
	a = m.M
	if sk < ki {
		aa = i
		ab = a1
		ac = j
		ad = k
		ae = ki
		af = s
		goto g
	}
	kk = 0
	kl = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[133])))
	sm = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[134])))
	sn = m.Env.PyDict_SetItem(m, s, sl, sm)
	a = m.M
	if sn < kk {
		aa = i
		ab = a1
		ac = j
		ad = k
		ae = kk
		af = s
		goto g
	}
	km = 0
	kn = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[94])))
	sp = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[95])))
	sq = m.Env.PyDict_SetItem(m, s, so, sp)
	a = m.M
	if sq < km {
		aa = i
		ab = a1
		ac = j
		ad = k
		ae = km
		af = s
		goto g
	}
	e3 = 0
	cz = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[135])))
	ss = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[85])))
	st = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[54])))
	su = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[136])))
	an = Fn7200(m, cz+777328, e3, sr, ss, st, su)
	a = m.M
	if an == e3 {
		aa = i
		ab = a1
		ac = j
		ad = k
		ae = e3
		af = s
		goto g
	}
	sv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = s
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cA + 1
	if cA == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cA
	if cA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	sw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sx = m.G9
	sy = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[137])))
	if sw != sx {
		goto cX
	}
	sz = m.Env.PyDict_SetItem(m, i, ko, an)
	a = m.M
	kp = sz
cY:
	kq = 0
	if kq <= kp {
		goto cZ
	}
	v = i
	w = a1
	x = j
	y = k
	z = an
	A = 0
	B = kq
	goto c
cV:
	se = m.Env.PyObject_SetItem(m, i, kb, am)
	a = m.M
	kc = se
	goto cW
cX:
	sA = m.Env.PyObject_SetItem(m, i, ko, an)
	a = m.M
	kp = sA
	goto cY
cZ:
	kr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kr {
		goto bf
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ks
	if ks != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bf:
	kt = 106
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[114])))
	a2 = Fn7202(m, k, sC, j, i)
	a = m.M
	if a2 == 0 {
		dF = i
		dG = kt
		dH = j
		dI = k
		goto s
	}
	sD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	ku = 0
	kv = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[54])))
	sF = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[114])))
	sG = m.Env.PyDict_SetItem(m, sE, sF, a2)
	a = m.M
	if sG < ku {
		be = i
		bf = kt
		bg = j
		bh = k
		bi = a2
		bj = ku
		goto k
	}
	kw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kw {
		goto bg
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kx
	if kx != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bg:
	ky = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ky {
		goto bh
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kz
	if kz != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bh:
	kA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kA {
		goto bi
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kB
	if kB != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bi:
	kC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kC {
		goto bj
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kD
	if kD != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bj:
	sH = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[75])))
	a3 = Fn7198(m, sI)
	a = m.M
	if a3 == 0 {
		g = 1
		e = b
		h = 133
		goto a
	}
	kE = 133
	e4 = 0
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[92])))
	bN = Fn7198(m, sK)
	a = m.M
	if bN == e4 {
		cV = kE
		cW = a3
		cX = e4
		goto n
	}
	bO = Fn7205(m, a3, bN)
	a = m.M
	if bO == 0 {
		fn = kE
		fo = a3
		fp = bN
		fq = e4
		goto F
	}
	kF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kF {
		goto bk
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kG
	if kG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bk:
	kH = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kH {
		goto bl
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kI
	if kI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	e5 = 0
	kJ = 133
	p = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if p == e5 {
		aK = bO
		aL = kJ
		aM = e5
		goto j
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kK {
		goto bm
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kL
	if kL != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bm:
	kM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kM {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kM + 1
c0:
	d = Fn7203(m, p)
	a = m.M
	if d == 0 {
		cB = 0
		fH = p
		fI = kJ
		fJ = cB
		fK = p
		fL = e5
		fM = cB
		fN = cB
		fO = cB
		fP = cB
		goto ag
	}
	kN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kN {
		goto bn
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kO
	if kO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bn:
	f = Fn7204(m, d)
	a = m.M
	if f == 0 {
		fn = 133
		fo = d
		fp = p
		fq = 0
		goto F
	}
	a4 = 133
	e6 = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[138])))
	sL = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[85])))
	sM = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[139])))
	c = Fn7201(m, f, d, kP, kP, sL, sM)
	a = m.M
	if c == 0 {
		dF = f
		dG = a4
		dH = d
		dI = p
		goto s
	}
	if d == p {
		goto c1
	}
	kQ = 0
	sN = m.G1
	sO = m.Env.PyDict_SetItemString(m, c, sN+104743, p)
	a = m.M
	if sO < kQ {
		be = f
		bf = a4
		bg = d
		bh = p
		bi = c
		bj = kQ
		goto k
	}
c1:
	kR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kR {
		goto bo
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kS
	if kS != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bo:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		V = f
		W = a4
		X = d
		Y = c
		goto f
	}
	kT = 0
	kU = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[83])))
	sQ = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[140])))
	sR = m.Env.PyDict_SetItem(m, ao, sP, sQ)
	a = m.M
	if sR < kT {
		be = f
		bf = a4
		bg = d
		bh = ao
		bi = c
		bj = kT
		goto k
	}
	sS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sT = m.G9
	sU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[108])))
	if sS != sT {
		goto c2
	}
	sV = m.Env.PyDict_SetItem(m, c, kV, ao)
	a = m.M
	kW = sV
c3:
	kX = 0
	if kW < kX {
		be = f
		bf = a4
		bg = d
		bh = ao
		bi = c
		bj = kX
		goto k
	}
	kY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kY {
		goto bp
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kZ
	if kZ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bp:
	sX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sY = m.G9
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[141])))
	k2 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[117])))
	if sX != sY {
		goto c4
	}
	sZ = m.Env.PyDict_SetItem(m, c, k2, k1)
	a = m.M
	k3 = sZ
c5:
	dE = 0
	if dE <= k3 {
		goto c6
	}
	F = f
	G = 141
	H = d
	I = c
	J = dE
	goto e
c2:
	sW = m.Env.PyObject_SetItem(m, c, kV, ao)
	a = m.M
	kW = sW
	goto c3
c4:
	s0 = m.Env.PyObject_SetItem(m, c, k2, k1)
	a = m.M
	k3 = s0
	goto c5
c6:
	s1 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[84])))
	aF = Fn7198(m, s2)
	a = m.M
	if aF == 0 {
		F = f
		G = 143
		H = d
		I = c
		J = dE
		goto e
	}
	s3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[83])))
	s4 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(s4)+72))
	if k5 == 0 {
		goto c7
	}
	s5 = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, aF, k4)
	a = m.M
	aG = s5
c8:
	if aG != 0 {
		goto c9
	}
	bQ = f
	bR = 143
	bS = d
	bT = aF
	bU = c
	bV = dE
	goto m
c7:
	s6 = m.Env.PyObject_GetAttr(m, aF, k4)
	a = m.M
	aG = s6
	goto c8
c9:
	k6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k6 {
		goto bq
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = k7
	if k7 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bq:
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s8 = m.G9
	s9 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[83])))
	if s7 != s8 {
		goto da
	}
	ta = m.Env.PyDict_SetItem(m, c, k8, aG)
	a = m.M
	k9 = ta
db:
	la = 0
	if la <= k9 {
		goto dc
	}
	dQ = f
	dR = 143
	dS = d
	dT = c
	dU = 0
	dV = aG
	dW = la
	goto q
da:
	tb = m.Env.PyObject_SetItem(m, c, k8, aG)
	a = m.M
	k9 = tb
	goto db
dc:
	lb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lb {
		goto br
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lc
	if lc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
br:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		F = f
		G = 145
		H = d
		I = c
		J = 0
		goto e
	}
	ld = 0
	le = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[142])))
	td = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[143])))
	te = m.Env.PyDict_SetItem(m, U, tc, td)
	a = m.M
	if te < ld {
		fm = ld
		goto O
	}
	lf = 0
	lg = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[144])))
	tg = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[121])))
	th = m.Env.PyDict_SetItem(m, U, tf, tg)
	a = m.M
	if th < lf {
		fm = lf
		goto O
	}
	e7 = 0
	cC = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[145])))
	tj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[85])))
	tk = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[54])))
	tl = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[146])))
	t = Fn7200(m, cC+777344, e7, ti, tj, tk, tl)
	a = m.M
	if t == e7 {
		fm = e7
		goto O
	}
	tm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	e8 = 0
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[147])))
	lh = m.Env.PyObject_CallObject(m, to, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = lh
	if lh != 0 {
		goto dd
	}
	dJ = f
	dK = 145
	dL = d
	dM = t
	dN = c
	dO = e8
	dP = U
	goto r
O:
	dQ = f
	dR = 145
	dS = d
	dT = c
	dU = 0
	dV = U
	dW = fm
	goto q
dd:
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[83])))
	li = m.Env.PyObject_GetItem(m, c, tq)
	a = m.M
	if li != 0 {
		lk = li
		goto bs
	}
	tr = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[83])))
	lj = Fn7198(m, ts)
	a = m.M
	if lj != 0 {
		lk = lj
		goto bs
	}
	dJ = f
	dK = 146
	dL = d
	dM = t
	dN = c
	dO = e8
	dP = U
	goto r
bs:
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = U
	tt = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(tt)+8)) = lk
	tu = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = tu + 4535
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cD + 1
	if cD == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	tv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tw = m.G9
	tx = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[124])))
	if tv != tw {
		goto de
	}
	ty = m.Env.PyDict_SetItem(m, c, ll, t)
	a = m.M
	lm = ty
df:
	ln = 0
	if ln <= lm {
		goto dg
	}
	v = f
	w = 145
	x = d
	y = t
	z = c
	A = 0
	B = ln
	goto c
de:
	tz = m.Env.PyObject_SetItem(m, c, ll, t)
	a = m.M
	lm = tz
	goto df
dg:
	lo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < lo {
		goto bt
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = lp
	if lp != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bt:
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		F = f
		G = 151
		H = d
		I = c
		J = 0
		goto e
	}
	lq = 0
	lr = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[94])))
	tB = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[148])))
	tC = m.Env.PyDict_SetItem(m, aH, tA, tB)
	a = m.M
	if tC < lq {
		mX = lq
		goto bu
	}
	e9 = 0
	cE = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[149])))
	tE = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[85])))
	tF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[54])))
	tG = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[150])))
	a5 = Fn7200(m, cE+777360, e9, tD, tE, tF, tG)
	a = m.M
	if a5 == e9 {
		mX = e9
		goto bu
	}
	tH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+76)) = aH
	cF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cF {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cF + 1
	if cF == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Q:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ls
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	a6 = Fn7199(m, tJ, b+52, -2147483647)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lt {
		goto bv
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lu
	if lu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bv:
	if a6 != 0 {
		goto dh
	}
	fy = f
	fz = 151
	fA = d
	fB = c
	fC = 0
	fD = ls
	goto D
o:
	mY = 0
	bW = f
	bX = cS
	bY = d
	bZ = mY
	b0 = c
	b1 = mY
	b2 = cT
	b3 = cU
	goto l
bu:
	cS = 151
	cT = aH
	cU = mX
	goto o
dh:
	tK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tL = m.G9
	tM = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[152])))
	if tK != tL {
		goto di
	}
	tN = m.Env.PyDict_SetItem(m, c, lv, a6)
	a = m.M
	lw = tN
dj:
	lx = 0
	if lx <= lw {
		goto dk
	}
	v = f
	w = 151
	x = d
	y = a6
	z = c
	A = 0
	B = lx
	goto c
di:
	tO = m.Env.PyObject_SetItem(m, c, lv, a6)
	a = m.M
	lw = tO
	goto dj
dk:
	ly = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ly {
		goto bw
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lz
	if lz != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bw:
	lA = 0
	tP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[78])))
	a7 = Fn7198(m, tQ)
	a = m.M
	if a7 == 0 {
		fy = f
		fz = 160
		fA = d
		fB = c
		fC = 0
		fD = lA
		goto D
	}
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		dQ = f
		dR = 160
		dS = d
		dT = c
		dU = 0
		dV = a7
		dW = lA
		goto q
	}
	lB = 0
	lC = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[144])))
	tS = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[93])))
	tT = m.Env.PyDict_SetItem(m, ap, tR, tS)
	a = m.M
	if tT < lB {
		fl = lB
		goto R
	}
	lD = 0
	lE = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[94])))
	tV = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[153])))
	tW = m.Env.PyDict_SetItem(m, ap, tU, tV)
	a = m.M
	if tW < lD {
		fl = lD
		goto R
	}
	fa = 0
	cG = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[154])))
	tY = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[85])))
	tZ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[54])))
	t0 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[155])))
	a8 = Fn7200(m, cG+777376, fa, tX, tY, tZ, t0)
	a = m.M
	if a8 == fa {
		fl = fa
		goto R
	}
	t1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+76)) = ap
	cH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cH + 1
	if cH == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cH
	if cH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	a9 = Fn7199(m, a7, b+52, -2147483647)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lF {
		goto bx
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lG
	if lG != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bx:
	lH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lH {
		goto by
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lI
	if lI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
by:
	if a9 != 0 {
		goto dl
	}
	F = f
	G = 160
	H = d
	I = c
	J = 0
	goto e
R:
	m6 = f
	m7 = 160
	m8 = d
	m9 = c
	na = 0
	nb = a7
	nc = ap
	nd = fl
	goto an
dl:
	t2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t3 = m.G9
	t4 = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[156])))
	if t2 != t3 {
		goto dm
	}
	t5 = m.Env.PyDict_SetItem(m, c, lJ, a9)
	a = m.M
	lK = t5
dn:
	lL = 0
	if lL <= lK {
		goto do
	}
	v = f
	w = 160
	x = d
	y = a9
	z = c
	A = 0
	B = lL
	goto c
dm:
	t6 = m.Env.PyObject_SetItem(m, c, lJ, a9)
	a = m.M
	lK = t6
	goto dn
do:
	lM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lM {
		goto bz
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lN
	if lN != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bz:
	lO = 0
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[78])))
	ba = Fn7198(m, t8)
	a = m.M
	if ba == 0 {
		fb = 0
		bW = f
		bX = 163
		bY = d
		bZ = fb
		b0 = c
		b1 = fb
		b2 = lO
		b3 = fb
		goto l
	}
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		cS = 163
		cT = lO
		cU = ba
		goto o
	}
	lP = 0
	lQ = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[94])))
	ua = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[92])))
	ub = m.Env.PyDict_SetItem(m, aI, t9, ua)
	a = m.M
	if ub < lP {
		mW = lP
		goto bA
	}
	fc = 0
	cI = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[154])))
	ud = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[85])))
	ue = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[54])))
	uf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[157])))
	bb = Fn7200(m, cI+777392, fc, uc, ud, ue, uf)
	a = m.M
	if bb == fc {
		mW = fc
		goto bA
	}
	ug = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = aI
	cJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cJ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cJ + 1
	if cJ == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cJ
	if cJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = Fn7199(m, ba, b+52, -2147483647)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lR {
		goto bB
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lS
	if lS != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bB:
	lT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lT {
		goto bC
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lU
	if lU != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bC:
	if bc != 0 {
		goto dp
	}
	F = f
	G = 163
	H = d
	I = c
	J = 0
	goto e
bA:
	fk = 0
	bk = f
	b4 = 163
	b5 = aI
	b6 = d
	b7 = fk
	b8 = c
	b9 = fk
	ca = fk
	cb = mW
	cc = ba
	goto p
dp:
	uh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ui = m.G9
	uj = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[156])))
	if uh != ui {
		goto dq
	}
	uk = m.Env.PyDict_SetItem(m, c, lV, bc)
	a = m.M
	lW = uk
dr:
	lX = 0
	if lX <= lW {
		goto ds
	}
	v = f
	w = 163
	x = d
	y = bc
	z = c
	A = 0
	B = lX
	goto c
dq:
	ul = m.Env.PyObject_SetItem(m, c, lV, bc)
	a = m.M
	lW = ul
	goto dr
ds:
	lY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lY {
		goto bD
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lZ
	if lZ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bD:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		F = f
		G = 166
		H = d
		I = c
		J = 0
		goto e
	}
	l1 = 0
	l2 = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[144])))
	un = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[158])))
	uo = m.Env.PyDict_SetItem(m, E, um, un)
	a = m.M
	if uo < l1 {
		mV = l1
		goto bE
	}
	l3 = 0
	l4 = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[94])))
	uq = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[153])))
	ur = m.Env.PyDict_SetItem(m, E, up, uq)
	a = m.M
	if ur < l3 {
		mV = l3
		goto bE
	}
	l5 = 0
	cK = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[154])))
	ut = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[85])))
	uu = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[54])))
	uv = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[159])))
	u = Fn7200(m, cK+777408, l5, us, ut, uu, uv)
	a = m.M
	if u != 0 {
		goto dt
	}
	l6 = 0
	bW = f
	bX = 166
	bY = d
	bZ = E
	b0 = c
	b1 = l6
	b2 = l5
	b3 = l6
	goto l
bE:
	v = f
	w = 166
	x = d
	y = E
	z = c
	A = 0
	B = mV
	goto c
dt:
	uw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	fd = 0
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[147])))
	l7 = m.Env.PyObject_CallObject(m, uy, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = l7
	if l7 == 0 {
		v = f
		w = 166
		x = d
		y = E
		z = c
		A = fd
		B = u
		goto c
	}
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[83])))
	l8 = m.Env.PyObject_GetItem(m, c, uA)
	a = m.M
	if l8 != 0 {
		ma = l8
		goto bF
	}
	uB = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[83])))
	l9 = Fn7198(m, uC)
	a = m.M
	if l9 != 0 {
		ma = l9
		goto bF
	}
	v = f
	w = 167
	x = d
	y = E
	z = c
	A = fd
	B = u
	goto c
bF:
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = E
	uD = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(uD)+8)) = ma
	uE = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = uE + 4536
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cL {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cL + 1
	if cL == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	uF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uG = m.G9
	uH = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[156])))
	if uF != uG {
		goto du
	}
	uI = m.Env.PyDict_SetItem(m, c, mb, u)
	a = m.M
	mc = uI
dv:
	md = 0
	if md <= mc {
		goto dw
	}
	cS = 166
	cT = md
	cU = u
	goto o
du:
	uJ = m.Env.PyObject_SetItem(m, c, mb, u)
	a = m.M
	mc = uJ
	goto dv
dw:
	me = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < me {
		goto bG
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = mf
	if mf != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bG:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		F = f
		G = 189
		H = d
		I = c
		J = 0
		goto e
	}
	mg = 0
	mh = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[120])))
	uL = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[92])))
	uM = m.Env.PyDict_SetItem(m, aq, uK, uL)
	a = m.M
	if uM < mg {
		fj = mg
		goto V
	}
	mi = 0
	mj = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[94])))
	uO = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[125])))
	uP = m.Env.PyDict_SetItem(m, aq, uN, uO)
	a = m.M
	if uP < mi {
		fj = mi
		goto V
	}
	fe = 0
	cM = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[160])))
	uR = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[85])))
	uS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[54])))
	uT = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[161])))
	ar = Fn7200(m, cM+777424, fe, uQ, uR, uS, uT)
	a = m.M
	if ar == fe {
		fj = fe
		goto V
	}
	uU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = aq
	cN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cN {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cN + 1
	if cN == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cN
	if cN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	uV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uW = m.G9
	uX = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[162])))
	if uV != uW {
		goto dx
	}
	uY = m.Env.PyDict_SetItem(m, c, mk, ar)
	a = m.M
	ml = uY
dy:
	mm = 0
	if mm <= ml {
		goto dz
	}
	v = f
	w = 189
	x = d
	y = ar
	z = c
	A = 0
	B = mm
	goto c
V:
	cS = 189
	cT = fj
	cU = aq
	goto o
dx:
	uZ = m.Env.PyObject_SetItem(m, c, mk, ar)
	a = m.M
	ml = uZ
	goto dy
dz:
	mn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mn {
		goto bH
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mo
	if mo != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bH:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		F = f
		G = 202
		H = d
		I = c
		J = 0
		goto e
	}
	mp = 0
	mq = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[163])))
	u1 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[125])))
	u2 = m.Env.PyDict_SetItem(m, as, u0, u1)
	a = m.M
	if u2 < mp {
		fi = mp
		goto X
	}
	mr = 0
	ms = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[94])))
	u4 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[95])))
	u5 = m.Env.PyDict_SetItem(m, as, u3, u4)
	a = m.M
	if u5 < mr {
		fi = mr
		goto X
	}
	ff = 0
	cO = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[164])))
	u7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[85])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[54])))
	u9 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[165])))
	at = Fn7200(m, cO+777440, ff, u6, u7, u8, u9)
	a = m.M
	if at == ff {
		fi = ff
		goto X
	}
	va = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = as
	cP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cP {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cP + 1
	if cP == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cP
	if cP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Y:
	vb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vc = m.G9
	vd = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[166])))
	if vb != vc {
		goto dA
	}
	ve = m.Env.PyDict_SetItem(m, c, mt, at)
	a = m.M
	mu = ve
dB:
	mv = 0
	if mv <= mu {
		goto dC
	}
	mw = 0
	bW = f
	bX = 202
	bY = d
	bZ = mw
	b0 = c
	b1 = mw
	b2 = mv
	b3 = at
	goto l
X:
	v = f
	w = 202
	x = d
	y = as
	z = c
	A = 0
	B = fi
	goto c
dA:
	vf = m.Env.PyObject_SetItem(m, c, mt, at)
	a = m.M
	mu = vf
	goto dB
dC:
	mx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mx {
		goto bI
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = my
	if my != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bI:
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		F = f
		G = 227
		H = d
		I = c
		J = 0
		goto e
	}
	mz = 0
	mA = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[94])))
	vh = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[143])))
	vi = m.Env.PyDict_SetItem(m, aJ, vg, vh)
	a = m.M
	if vi < mz {
		mU = mz
		goto bJ
	}
	fg = 0
	cQ = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[167])))
	vk = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[85])))
	vl = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[54])))
	vm = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[168])))
	au = Fn7200(m, cQ+777456, fg, vj, vk, vl, vm)
	a = m.M
	if au == fg {
		mU = fg
		goto bJ
	}
	vn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = aJ
	cR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cR {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cR + 1
	if cR == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cR
	if cR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Z:
	vo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vp = m.G9
	vq = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[169])))
	if vo != vp {
		goto dD
	}
	vr = m.Env.PyDict_SetItem(m, c, mB, au)
	a = m.M
	mC = vr
dE:
	mD = 0
	if mD <= mC {
		goto dF
	}
	v = f
	w = 227
	x = d
	y = au
	z = c
	A = 0
	B = mD
	goto c
bJ:
	cS = 227
	cT = mU
	cU = aJ
	goto o
dD:
	vs = m.Env.PyObject_SetItem(m, c, mB, au)
	a = m.M
	mC = vs
	goto dE
dF:
	mE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mE {
		goto bK
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mF
	if mF != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bK:
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[138])))
	bd = Fn7202(m, f, vu, d, c)
	a = m.M
	if bd == 0 {
		V = f
		W = a4
		X = d
		Y = c
		goto f
	}
	vv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	mG = 0
	mH = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[54])))
	vx = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[138])))
	vy = m.Env.PyDict_SetItem(m, vw, vx, bd)
	a = m.M
	if vy < mG {
		be = f
		bf = a4
		bg = d
		bh = bd
		bi = c
		bj = mG
		goto k
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mI {
		goto bL
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mJ
	if mJ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bL:
	mK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mK {
		goto bM
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mL
	if mL != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bM:
	mM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mM {
		goto bN
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mN
	if mN != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bN:
	mO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mO {
		goto bO
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mP
	if mP != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bO:
	bP = m.Env.PyDict_New(m)
	a = m.M
	if bP == 0 {
		goto b
	}
	mQ = 0
	mR = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[54])))
	vA = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[170])))
	vB = m.Env.PyDict_SetItem(m, vz, vA, bP)
	a = m.M
	if !(mQ <= vB) {
		fh = 0
		K = 1
		L = fh
		N = bP
		O = fh
		P = mQ
		Q = fh
		goto d
	}
	mS = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mS {
		ay = b
		goto h
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mT
	if mT != 0 {
		ay = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	ay = b
	goto h
bT:
	vJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if vJ != 0 {
		ay = e
		goto h
	}
	vK = m.G1
	vL = m.G3
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	m.Env.PyErr_SetString(m, vM, vK+55904)
	a = m.M
	ay = e
	goto h
bV:
	nO = 0
	goto bW
}
func Fn9407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, l4, b, c, l5, l6, eW, dl, l7, l8, l9, bK, ac, ad, ma, mb int32
	var eX, bL, eY, mc, eZ, md, me, mf, dm, bM, e0, e1, s, e2, mg, mh int32
	var e3, e4, bN, e5, mi, dn, be, e6, mj, do, bO, e7, mk, dp, bP, e8 int32
	var ml, e9, bQ, fa, fb, bf, mm, mn, mo, mp, dq, fc, fd, fe, mq, mr int32
	var ms, bR, ff, bg, fg, bS, fh, bT, fi, bU, fj, q, bh, mt, mu, aG int32
	var aH, dr, mv, ds, dt, mw, bi, mx, bV, my, du, mz, mA, fk, fl, bj int32
	var bk, bl, bm, bn, fm, mB, fn, mC, mD, fo, dv, ae, mE, fp, dw, fq int32
	var dx, fr, mF, mG, fs, ft, dy, af, mH, fu, dz, fv, dA, fw, mI, d int32
	var e, f, fx, mJ, dB, mK, bo, fy, fz, mL, mM, mN, mO, mP, fA, mQ int32
	var mR, fB, mS, fC, fD, mT, fE, J, mU, fF, mV, fG, mW, mX, A, mY int32
	var fH, fI, fJ, fK, mZ, m0, bW, dC, fL, fM, fN, fO, fP, fQ, fR, ag int32
	var m1, m2, m3, m4, ah, fS, dD, fT, fU, fV, fW, dE, fX, fY, fZ, f0 int32
	var m5, f1, dF, f2, f3, ai, f4, m6, m7, m8, bX, bp, f5, f6, m9, f7 int32
	var f8, aI, na, f9, nb, nc, ga, gb, gc, dG, nd, gd, ne, nf, ge, dH int32
	var bY, gf, gg, v, bq, br, w, ng, nh, gh, ni, dI, gi, dJ, gj, dK int32
	var gk, bZ, dL, gl, nj, nk, nl, nm, gm, gn, dM, aJ, nn, gp, no, gq int32
	var np, nq, nr, ns, aj, nt, gr, b0, gs, gt, nu, gu, nv, nw, bs, nx int32
	var ny, nz, nA, dN, nB, ak, dO, nC, nD, nE, gv, aK, dP, gw, gx, aL int32
	var nF, nG, aM, gy, gz, nH, b1, gA, gB, nI, aN, p, gC, nJ, nK, gD int32
	var gE, dQ, gF, nL, dR, dS, gG, nM, dT, dU, gH, nN, dV, dW, gI, nO int32
	var gJ, dX, gK, gL, bt, gM, nP, nQ, nR, nS, dY, gN, dZ, gO, nT, nU int32
	var nV, b2, gP, b3, gQ, b4, gR, d0, gS, d1, gT, d2, d3, d4, gU, gV int32
	var nW, bu, r, d5, gW, gX, gY, nX, nY, aO, P, gZ, nZ, g0, Q, n0 int32
	var al, n1, g1, n2, g2, n3, n4, g3, g4, b5, b6, b7, b8, g5, g6, d6 int32
	var g7, g8, d7, g9, ha, d8, n5, hb, hc, b9, n6, hd, he, hf, R, n7 int32
	var n8, n9, hg, oa, d9, S, ob, hh, bv, hi, ca, hj, oc, am, aP, aQ int32
	var an, hk, od, oe, of, aR, hl, hm, hn, og, ho, hp, hq, hr, ea, oh int32
	var hs, oi, ht, T, U, ao, V, oj, hu, ok, ol, om, on, oo, eb, op int32
	var hv, ec, hw, oq, hx, ed, hy, or, os, ee, ot, aS, hz, ou, bw, ov int32
	var cb, ow, ox, oy, hA, B, aT, oz, oA, hB, oB, oC, ef, hC, oD, W int32
	var eg, oE, hD, hE, oF, oG, ap, hF, hG, C, hH, hI, hJ, oH, hK, oI int32
	var oJ, oK, oL, hL, oM, oN, hM, oO, oP, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, cc, hX, hY, oQ, hZ, eh, oR, h0, oS, oT, aU, h1, cd int32
	var oU, oV, oW, oX, ce, ei, oY, oZ, h2, h3, o0, o1, ej, h4, h5, ek int32
	var h6, h7, cf, bx, h8, cg, h9, o2, o3, el, ia, ib, ic, ch, id, ie int32
	var ig, ih, ii, ci, ij, ik, il, cj, o4, im, ck, cl, in, io, ip, iq int32
	var ir, is, em, en, cm, cn, it, co, cp, cq, cr, aV, aW, eo, iu, iv int32
	var aq, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, cs, iw, pf, pg, ep int32
	var ix, ph, aX, iy, iz, iA, iB, iC, pi, pj, pk, pl, eq, iD, iE, ct int32
	var ar, as, er, iF, pm, iG, iH, cu, iI, iJ, iK, iL, iM, iN, iO, cv int32
	var pn, cw, cx, iP, iQ, iR, iS, iT, iU, po, pp, iV, pq, es, pr, iW int32
	var iX, ps, iY, pt, et, pu, iZ, i0, by, bz, aY, aZ, i1, i2, pv, pw int32
	var px, py, pz, pA, eu, cy, cz, cA, pB, i3, i4, pC, pD, at, au, av int32
	var aw, ax, g, h, i, j, k, l, n, i5, u, ay, D, E, F, x int32
	var G, H, y, cB, i6, i7, i8, i9, ja, cC, jb, jc, jd, je, jf, jg int32
	var jh, cD, ji, jj, jk, cE, jl, jm, jn, jo, pE, az, X, pF, jp, pG int32
	var pH, pI, pJ, pK, ev, jq, ew, jr, pL, js, ex, jt, pM, pN, ey, pO int32
	var a0, ju, cF, jv, jw, cG, bA, jx, cH, jy, pP, pQ, jz, cI, pR, a1 int32
	var pS, cJ, jA, jB, jC, jD, jE, jF, ez, jG, a2, cK, cL, jH, jI, jJ int32
	var K, eA, pT, jK, jL, jM, eB, jN, bB, jO, eC, jP, a3, a4, eD, eE int32
	var jQ, jR, jS, jT, cM, jU, jV, jW, jX, jY, jZ, a5, cN, cO, pU, pV int32
	var cP, j0, j1, j2, j3, j4, j5, a6, pW, t, bC, bD, j6, cQ, j7, j8 int32
	var j9, ka, kb, kc, cR, kd, ke, kf, cS, kg, kh, ki, cT, kj, kk, kl int32
	var cU, km, kn, pX, ko, pY, pZ, eF, aA, p0, kp, eG, kq, eH, kr, p1 int32
	var p2, aB, aC, aD, aE, ks, kt, p3, p4, cV, ku, kv, kw, kx, ky, kz int32
	var kA, kB, kC, kD, kE, kF, eI, p5, Y, I, p6, kG, p7, p8, p9, qa int32
	var qb, kH, eJ, kI, eK, eL, kJ, kK, eM, kL, qc, bE, kM, qd, eN, kN int32
	var kO, cW, kP, kQ, kR, a7, cX, cY, qe, qf, cZ, kS, kT, kU, kV, kW int32
	var kX, eO, kY, kZ, c0, qg, c1, c2, k0, k1, k2, k3, k4, k5, a8, c3 int32
	var c4, k6, k7, k8, c5, k9, la, lb, c6, lc, ld, le, c7, lf, lg, lh int32
	var L, c8, qh, li, lj, eP, lk, bF, ll, eQ, lm, bG, bH, ln, qi, lo int32
	var qj, eR, qk, lp, lq, ql, lr, qm, eS, qn, ls, lt, lu, c9, lv, lw int32
	var lx, ly, lz, lA, a9, da, db, qo, qp, dc, lB, lC, lD, lE, lF, lG int32
	var dd, Z, aa, ab, bI, bJ, ba, bb, lH, lI, qq, qr, qs, qt, qu, de int32
	var df, lJ, lK, lL, aF, bc, z, bd, N, O, dg, lM, lN, lO, lP, lQ int32
	var lR, dh, lS, lT, di, lU, lV, dj, lW, lX, qv, lY, dk, eT, eU, qw int32
	var lZ, l3 int32
	var eV int64
	_, _, _, _, _, _, _, _, _, _, _ = mp, ms, nR, nV, oL, pz, pS, pV, qf, qp, qu
	o = 0
	l4 = m.G0
	b = l4 - 224
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l5 {
	case 0:
		goto bT
	case 1:
		goto bU
	default:
		lZ = b
		l3 = o
	}
bV:
	m.G0 = lZ + 224
	return l3
aP:
	qw = *(*int32)(unsafe.Add(a, uint32(eU)+220))
	lZ = eU
	l3 = qw
	goto bV
w:
	*(*int32)(unsafe.Add(a, uint32(dk)+56)) = -1
	Fn8975(m, dk)
	a = m.M
	eU = eT
	goto aP
e:
	dg = *(*int32)(unsafe.Add(a, uint32(z)+216))
	if dg == 0 {
		goto x
	}
	lM = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < lM {
		goto x
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = lN
	if lN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
x:
	if N == 0 {
		goto y
	}
	lO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lO {
		goto y
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lP
	if lP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if O == 0 {
		goto z
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lQ {
		goto z
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lR
	if lR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	dh = *(*int32)(unsafe.Add(a, uint32(z)+212))
	if dh == 0 {
		goto A
	}
	lS = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < lS {
		goto A
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = lT
	if lT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
A:
	di = *(*int32)(unsafe.Add(a, uint32(z)+208))
	if di == 0 {
		goto B
	}
	lU = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lU {
		goto B
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lV
	if lV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
B:
	dj = *(*int32)(unsafe.Add(a, uint32(z)+192))
	if dj == 0 {
		goto C
	}
	lW = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lW {
		goto C
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = lX
	if lX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
C:
	qv = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	if qv == 0 {
		dk = aF
		eT = z
		goto w
	}
	lY = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, lY+59045, bd, lY+967)
	a = m.M
	dk = aF
	eT = z
	goto w
aQ:
	aF = l0
	bc = l1
	z = b
	bd = 1020
	N = 0
	O = lL
	goto e
aR:
	lJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lJ {
		aF = l0
		bc = l1
		z = b
		bd = bh
		N = de
		O = df
		goto e
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lK
	if lK != 0 {
		aF = l0
		bc = l1
		z = b
		bd = bh
		N = de
		O = df
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aF = l0
	bc = l1
	z = b
	bd = bh
	N = de
	O = df
	goto e
f:
	lH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lH {
		goto aS
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lI
	if lI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	qq = Fn9329(m)
	a = m.M
	if qq != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	qr = m.G1
	qs = m.G25
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = m.Env.PyErr_Format(m, qt, qr+59554, b+96)
	a = m.M
bW:
	if aH == 0 {
		aF = l0
		bc = l1
		z = b
		bd = bh
		N = ba
		O = bb
		goto e
	}
	de = ba
	df = bb
	goto aR
b:
	aF = l0
	bc = Z
	z = b
	bd = aa
	N = ab
	O = 0
	goto e
c:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cB == 0 {
		goto D
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i6 {
		goto D
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i7
	if i7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
D:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i8
	if F == i8 {
		goto E
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i9 {
		goto E
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ja
	if ja != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cC == 0 {
		goto F
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jb {
		goto F
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jc
	if jc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
F:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = jd
	if D == jd {
		goto G
	}
	je = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < je {
		goto G
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jf
	if jf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if E == 0 {
		goto H
	}
	jg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jg {
		goto H
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jh
	if jh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cD == 0 {
		goto I
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ji {
		goto I
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jj
	if jj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
I:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jk
	cE = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cE == jk {
		goto J
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jl {
		goto J
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jm
	if jm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
J:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(u)+88))
	pE = m.G67
	if jo == jn {
		t = u
		bC = x
		bD = y
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(jo)+4))
	X = *(*int32)(unsafe.Add(a, uint32(pE)))
	if az == X {
		goto K
	}
	pF = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(pF)+84))
	if jp&67108864 == 0 {
		goto bX
	}
	pG = Fn8965(m, az, X)
	a = m.M
	ey = pG
aT:
	if ey == 0 {
		t = u
		bC = x
		bD = y
		goto k
	}
K:
	pO = m.G1
	Fn8947(m, pO+59011, x, y)
	a = m.M
	Fn8948(m, u, b+212, b+216, b+208)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ju = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ju {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ju + 1
bY:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a0
	if cF == 0 {
		goto L
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jv {
		goto L
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jw
	if jw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
L:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jx = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if jx <= cH {
		goto aU
	}
	if cH <= jx>>1 {
		goto aU
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jy {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = jy + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = cH + 1
	pP = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	*(*int32)(unsafe.Add(a, uint32(pP+cH<<2))) = cG
b0:
	jz = m.Env.PyThreadState_Get(m)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)+212))
	pR = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if pR == a1 {
		goto b1
	}
	pS = m.Env.PyException_SetTraceback(m, a0, a1)
	a = m.M
b1:
	cJ = *(*int32)(unsafe.Add(a, uint32(jz)+88))
	*(*int32)(unsafe.Add(a, uint32(jz)+88)) = a0
	if cJ == 0 {
		goto M
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jA {
		goto M
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jB
	if jB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
M:
	if cI == 0 {
		goto N
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jC {
		goto N
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jD
	if jD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
N:
	if a1 == 0 {
		goto O
	}
	jE = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jE {
		goto O
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jF
	if jF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
O:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ez
	jG = 1051
b2:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cL == cK {
		goto P
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jH {
		goto P
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jI
	if jI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
P:
	jJ = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	K = *(*int32)(unsafe.Add(a, uint32(jJ)))
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(jJ))) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eA
	if K == eA {
		goto b3
	}
	pT = m.G5
	if K != pT {
		goto b4
	}
b3:
	jK = 0
	if K == jK {
		goto Q
	}
	jL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jL {
		goto Q
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jM
	if jM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	jP = 0
	a3 = jP
	a4 = jP
	eD = jK
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4
	Fn8948(m, a2, b+180, b+184, b+188)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jQ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < jQ {
		goto aV
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = jR
	if jR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
aV:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	cM = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = eD
	if cM == jS {
		goto R
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jU {
		goto R
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jV
	if jV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
R:
	if a3 == 0 {
		goto S
	}
	jW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jW {
		goto S
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jX
	if jX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
S:
	if a4 == 0 {
		goto T
	}
	jY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jY {
		goto T
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jZ
	if jZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cO == 0 {
		goto aW
	}
	pU = *(*int32)(unsafe.Add(a, uint32(cO)+20))
	if pU == a5 {
		goto aW
	}
	pV = m.Env.PyException_SetTraceback(m, cO, a5)
	a = m.M
aW:
	cP = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	*(*int32)(unsafe.Add(a, uint32(a2)+88)) = cO
	if cP == 0 {
		goto U
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < j0 {
		goto U
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = j1
	if j1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
U:
	if cN == 0 {
		goto V
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j2 {
		goto V
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = j3
	if j3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
V:
	if a5 == 0 {
		goto W
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < j4 {
		goto W
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = j5
	if j5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
W:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a6
	pW = m.G1
	t = a2
	bC = jG
	bD = pW + 967
k:
	j6 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	cQ = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = ay
	if cQ == 0 {
		goto X
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < j7 {
		goto X
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = j8
	if j8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
X:
	if G == 0 {
		goto Y
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j9 {
		goto Y
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ka
	if ka != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	if H == 0 {
		goto Z
	}
	kb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kb {
		goto Z
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kc
	if kc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR == 0 {
		goto aa
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kd {
		goto aa
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ke
	if ke != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aa:
	kf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kf
	cS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cS == kf {
		goto ab
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < kg {
		goto ab
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = kh
	if kh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
ab:
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ki
	cT = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cT == ki {
		goto ac
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kj {
		goto ac
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = kk
	if kk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
ac:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kl
	cU = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cU == kl {
		goto ad
	}
	km = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < km {
		goto ad
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = kn
	if kn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	pX = m.G1
	Fn8947(m, pX+59011, bC, bD)
	a = m.M
	Fn8948(m, t, b+208, b+216, b+212)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(c)+60))
	pY = m.G5
	if ko == pY {
		goto g
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(t)+92))
	eF = pZ
b6:
	aA = *(*int32)(unsafe.Add(a, uint32(eF)))
	if aA == 0 {
		goto b7
	}
	p0 = m.G5
	if aA != p0 {
		goto b8
	}
b7:
	kp = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if kp != 0 {
		eF = kp
		goto b6
	}
	eG = 0
	aB = ko
	aC = eG
	aD = eG
	aE = eG
b9:
	ks = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ks {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ks + 1
ca:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kt
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	cV = m.Env.PyObject_VectorcallMethod(m, p4, b+112, int32(-2147483647), kt)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ku {
		goto aX
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kv
	if kv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aX:
	if cV == 0 {
		goto cb
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kw {
		goto aY
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kx
	if kx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aY:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ky
	if aE == ky {
		goto ae
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kz {
		goto ae
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kA
	if kA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ae:
	if aC == 0 {
		goto af
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kB {
		goto af
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kC
	if kC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
af:
	if aD == 0 {
		goto g
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kD {
		goto g
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kE
	if kE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
g:
	kR = m.Env.PyThreadState_Get(m)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+208))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cY == 0 {
		goto aZ
	}
	qe = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	if qe == a7 {
		goto aZ
	}
	qf = m.Env.PyException_SetTraceback(m, cY, a7)
	a = m.M
aZ:
	cZ = *(*int32)(unsafe.Add(a, uint32(kR)+88))
	*(*int32)(unsafe.Add(a, uint32(kR)+88)) = cY
	if cZ == 0 {
		goto ag
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kS {
		goto ag
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kT
	if kT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ag:
	if cX == 0 {
		goto ah
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kU {
		goto ah
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kV
	if kV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ah:
	if a7 == 0 {
		goto ai
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kW {
		goto ai
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kX
	if kX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ai:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eO
	kY = 1061
cc:
	kZ = *(*int32)(unsafe.Add(a, uint32(t)+92))
	c0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	qg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = qg
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c0 == 0 {
		goto aj
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < k0 {
		goto aj
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = k1
	if k1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aj:
	if c2 == 0 {
		goto ak
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < k2 {
		goto ak
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = k3
	if k3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
ak:
	if c1 == 0 {
		goto al
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < k4 {
		goto al
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = k5
	if k5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
al:
	a8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if c4 == c3 {
		goto am
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < k6 {
		goto am
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = k7
	if k7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
am:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = k8
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c5 == k8 {
		goto an
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < k9 {
		goto an
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = la
	if la != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
an:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = lb
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c6 == lb {
		goto ao
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lc {
		goto ao
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ld
	if ld != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ao:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = le
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 == le {
		goto ap
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < lf {
		goto ap
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lg
	if lg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
ap:
	lh = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	L = *(*int32)(unsafe.Add(a, uint32(lh)))
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(lh))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c8
	if L == c8 {
		goto cd
	}
	qh = m.G5
	if L != qh {
		goto ce
	}
cd:
	if L == 0 {
		goto aq
	}
	li = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < li {
		goto aq
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lj
	if lj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	lm = 0
	bG = lm
	bH = lm
	ln = c8
cf:
	Fn8948(m, a8, b+196, b+200, b+204)
	a = m.M
	qi = m.G5
	lo = *(*int32)(unsafe.Add(a, uint32(qi)))
	if 1073741823 < lo {
		goto cg
	}
	qj = m.G5
	*(*int32)(unsafe.Add(a, uint32(qj))) = lo + 1
cg:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qk = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = qk
	lp = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < lp {
		goto a0
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = lq
	if lq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
a0:
	ql = m.G5
	lr = *(*int32)(unsafe.Add(a, uint32(ql)))
	if 1073741823 < lr {
		goto ch
	}
	qm = m.G5
	*(*int32)(unsafe.Add(a, uint32(qm))) = lr + 1
ch:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qn = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qn
	ls = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ls {
		goto a1
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = lt
	if lt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
a1:
	lu = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	c9 = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = ln
	if c9 == 0 {
		goto ar
	}
	lv = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < lv {
		goto ar
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = lw
	if lw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
ar:
	if bG == 0 {
		goto as
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lx {
		goto as
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ly
	if ly != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
as:
	if bH == 0 {
		goto at
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < lz {
		goto at
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = lA
	if lA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	da = *(*int32)(unsafe.Add(a, uint32(b)+196))
	db = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if db == 0 {
		goto a2
	}
	qo = *(*int32)(unsafe.Add(a, uint32(db)+20))
	if qo == a9 {
		goto a2
	}
	qp = m.Env.PyException_SetTraceback(m, db, a9)
	a = m.M
a2:
	dc = *(*int32)(unsafe.Add(a, uint32(a8)+88))
	*(*int32)(unsafe.Add(a, uint32(a8)+88)) = db
	if dc == 0 {
		goto au
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < lB {
		goto au
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = lC
	if lC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
au:
	if da == 0 {
		goto av
	}
	lD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lD {
		goto av
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = lE
	if lE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
av:
	if a9 == 0 {
		goto aw
	}
	lF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lF {
		goto aw
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lG
	if lG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aw:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dd
	Z = a8
	aa = kY
	ab = dd
	goto b
a:
	i5 = 0
	u = g
	ay = h
	D = i5
	E = i5
	F = i
	x = j
	G = k
	H = l
	y = n
	goto c
d:
	g = l1
	h = at
	i = 0
	j = au
	k = av
	l = aw
	n = ax
	goto a
ci:
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = i4
	pC = m.G1
	if i4 == 0 {
		goto cj
	}
	u = l1
	ay = d
	D = P
	E = cz
	F = cA
	x = bu
	G = e
	H = f
	y = pC + 967
	goto c
ck:
	u = l1
	ay = d
	D = P
	E = aY
	F = eu
	x = bu
	G = e
	H = f
	y = pA + 967
	goto c
a3:
	pB = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if i3 <= 1073741823 {
		goto ci
	}
	u = l1
	ay = d
	D = P
	E = cz
	F = cA
	x = bu
	G = e
	H = f
	y = pB + 967
	goto c
h:
	i1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < i1 {
		goto a4
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i2
	if i2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a4:
	pv = Fn9329(m)
	a = m.M
	if pv != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	pw = m.G1
	px = m.G25
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = m.Env.PyErr_Format(m, py, pw+59554, b+48)
	a = m.M
cl:
	pA = m.G1
	eu = 0
	if aZ == eu {
		goto ck
	}
	cy = aZ
	cz = aY
	cA = eu
	goto a3
l:
	er = *(*int32)(unsafe.Add(a, uint32(c)+60))
	iF = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < iF {
		iG = er
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = iF + 1
	pm = *(*int32)(unsafe.Add(a, uint32(c)+60))
	iG = pm
cm:
	iH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cu = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iG
	if cu == 0 {
		goto ax
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iI {
		goto ax
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iJ
	if iJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ax:
	if ar == 0 {
		goto ay
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iK {
		goto ay
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iL
	if iL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ay:
	if as == 0 {
		goto az
	}
	iM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iM {
		goto az
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iN
	if iN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(iO)))
	pn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(iO))) = pn
	cw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cv == 0 {
		goto aA
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iP {
		goto aA
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iQ
	if iQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aA:
	if cx == 0 {
		goto aB
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iR {
		goto aB
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iS
	if iS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aB:
	if cw == 0 {
		goto aC
	}
	iT = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iT {
		goto aC
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iU
	if iU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aC:
	po = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	pp = m.G5
	iV = *(*int32)(unsafe.Add(a, uint32(pp)))
	if 1073741823 < iV {
		goto cn
	}
	pq = m.G5
	*(*int32)(unsafe.Add(a, uint32(pq))) = iV + 1
cn:
	es = *(*int32)(unsafe.Add(a, uint32(c)+24))
	pr = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = pr
	iW = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < iW {
		goto a5
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = iX
	if iX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
a5:
	ps = m.G5
	iY = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < iY {
		goto co
	}
	pt = m.G5
	*(*int32)(unsafe.Add(a, uint32(pt))) = iY + 1
co:
	et = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pu = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pu
	iZ = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < iZ {
		goto a6
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = i0
	if i0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = po
	dk = l0
	eT = b
	goto w
aD:
	mU = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[172])))
	mV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(mV)+72))
	if fG == 0 {
		goto cp
	}
	mW = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, J, fF)
	a = m.M
	A = mW
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = A
	mY = m.G1
	fH = 1025
	if A != 0 {
		goto cr
	}
	fI = 0
	u = l1
	ay = d
	D = J
	E = fI
	F = fI
	x = fH
	G = e
	H = f
	y = mY + 967
	goto c
a7:
	at = d
	au = 1025
	av = e
	aw = f
	ax = fE
	goto d
bU:
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = eV
	fB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = eV
	fC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mR
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mQ
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mS
	mT = m.G1
	if l2 != 0 {
		ct = fD
		ar = fB
		as = fC
		goto l
	}
	at = fD
	au = 1047
	av = fB
	aw = fC
	ax = mT + 967
	goto d
bT:
	l6 = m.G5
	if l2 == l6 {
		goto cs
	}
	eW = 1017
	dl = 0
	if l2 == dl {
		Z = l1
		aa = eW
		ab = dl
		goto b
	}
	l7 = m.G1
	l8 = m.G10
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.Env.PyErr_SetString(m, l9, l7+78268)
	a = m.M
	Z = l1
	aa = eW
	ab = dl
	goto b
cs:
	bK = 0
	ac = m.Env.PyList_New(m, bK)
	a = m.M
	if ac == 0 {
		Z = l1
		aa = 1019
		ab = bK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ma = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mb = m.G20
	if ma != mb {
		goto ct
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if eX <= bL {
		goto a8
	}
	if bL <= eX>>1 {
		goto a8
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eY {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eY + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bL + 1
	mc = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(mc+bL<<2))) = ac
m:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mg = m.G21
	if e2 == mg {
		goto cv
	}
	mh = m.G20
	if e2 != mh {
		goto cw
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if e3 != 5 {
		bf = e3
		goto a9
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < e5 {
		dn = e4
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = e5 + 1
	mi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dn = mi
cx:
	be = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e6 {
		do = dn
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = e6 + 1
	mj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	do = mj
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = be
	bO = *(*int32)(unsafe.Add(a, uint32(do)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < e7 {
		dp = do
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = e7 + 1
	mk = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dp = mk
cz:
	bP = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < e8 {
		e9 = dp
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = e8 + 1
	ml = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e9 = ml
cA:
	bQ = *(*int32)(unsafe.Add(a, uint32(e9)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fa {
		bj = be
		bk = bQ
		bl = bO
		bm = bN
		bn = bP
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fa + 1
	bj = be
	bk = bQ
	bl = bO
	bm = bN
	bn = bP
n:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fm
	mB = m.G5
	fn = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < fn {
		goto cB
	}
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(mC))) = fn + 1
cB:
	mD = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mD
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dv = fo
cC:
	ae = *(*int32)(unsafe.Add(a, uint32(dv)))
	if ae == 0 {
		goto cD
	}
	mE = m.G5
	if ae != mE {
		goto cE
	}
cD:
	fp = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if fp != 0 {
		dv = fp
		goto cC
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dw
	fs = fo
	ft = dw
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ft
	dy = fs
cG:
	af = *(*int32)(unsafe.Add(a, uint32(dy)))
	if af == 0 {
		goto cH
	}
	mH = m.G5
	if af != mH {
		goto cI
	}
cH:
	fu = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if fu != 0 {
		dy = fu
		goto cG
	}
	dz = 0
	d = dz
	e = dz
	f = dz
cJ:
	fx = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[173])))
	dB = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[172])))
	mK = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, mJ, dB, mK)
	a = m.M
	if bo == 0 {
		goto cK
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fy {
		J = bo
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fy + 1
	J = bo
	goto aD
ct:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ad
	dm = 0
	bM = m.Env.PyObject_VectorcallMethod(m, mf, b+160, int32(-2147483646), dm)
	a = m.M
	if bM == dm {
		lL = dm
		goto aQ
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < e0 {
		goto m
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = e1
	if e1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto m
a8:
	eZ = 0
	md = m.Env.PyList_Append(m, ad, ac)
	a = m.M
	if eZ <= md {
		goto m
	}
	lL = eZ
	goto aQ
cw:
	q = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = q
	bh = 1021
	if q == 0 {
		Z = l1
		aa = bh
		ab = bK
		goto b
	}
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(mu)+112))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aH != 0 {
		goto cL
	}
	dr = 0
	bI = dr
	bJ = mt + 30434
	ba = dr
	bb = dr
	goto f
cM:
	bR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ff {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ff + 1
cN:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bg
	fg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fg {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fg + 1
cO:
	bS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	fh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fh {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fh + 1
cP:
	bT = *(*int32)(unsafe.Add(a, uint32(s)+28))
	fi = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fi {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fi + 1
cQ:
	bU = *(*int32)(unsafe.Add(a, uint32(s)+32))
	fj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fj {
		bj = bg
		bk = bU
		bl = bS
		bm = bR
		bn = bT
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fj + 1
	bj = bg
	bk = bU
	bl = bS
	bm = bR
	bn = bT
	goto n
a9:
	if bf < 6 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 5
	mm = m.G1
	mn = m.G25
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = m.Env.PyErr_Format(m, mo, mm+123429, b+64)
	a = m.M
	Z = l1
	aa = 1021
	ab = bK
	goto b
cv:
	fb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fb == 5 {
		goto cM
	}
	bf = fb
	goto a9
cR:
	dq = 0
	fc = 1021
	if bf < dq {
		Z = l1
		aa = fc
		ab = dq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	fd = m.G1
	if bf == 1 {
		goto cS
	}
	fe = 30434
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fd + fe
	mq = m.G25
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = m.Env.PyErr_Format(m, mr, fd+59554, b+80)
	a = m.M
	Z = l1
	aa = fc
	ab = dq
	goto b
cS:
	fe = 123923
	goto cT
cL:
	mv = m.G1
	ds = 0
	dt = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if dt == 0 {
		bI = 1
		bJ = mv + 123923
		ba = 0
		bb = ds
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dt
	mw = m.G1
	bi = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if bi == 0 {
		bI = 2
		bJ = mw + 30434
		ba = 0
		bb = ds
		goto f
	}
	mx = m.G1
	bV = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if bV == 0 {
		bI = 3
		bJ = mx + 30434
		ba = bi
		bb = ds
		goto f
	}
	my = m.G1
	du = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if du == 0 {
		bI = 4
		bJ = my + 30434
		ba = bi
		bb = bV
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = du
	mz = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	mA = Fn9332(m, mz, 5)
	a = m.M
	if !(0 <= mA) {
		de = bi
		df = bV
		goto aR
	}
	fk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fk {
		goto ba
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fl
	if fl != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	bj = dt
	bk = du
	bl = bi
	bm = aH
	bn = bV
	goto n
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ae
	fq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fq {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fq + 1
cU:
	dx = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dx
	fr = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < fr {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = fr + 1
cV:
	mF = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fs = mG
	ft = mF
	goto cF
cI:
	fv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fv {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fv + 1
cW:
	dA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < fw {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = fw + 1
cX:
	mI = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	d = af
	e = dA
	f = mI
	goto cJ
cK:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto bb
	}
	mL = m.G1
	mM = m.G11
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, fz, mN)
	a = m.M
	if mO != 0 {
		goto cY
	}
	fE = mL + 967
	goto a7
bb:
	mP = m.G1
	fA = Fn8967(m, dB)
	a = m.M
	if fA != 0 {
		J = fA
		goto aD
	}
	fE = mP + 967
	goto a7
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
cp:
	mX = m.Env.PyObject_GetAttr(m, J, fF)
	a = m.M
	A = mX
	goto cq
cr:
	fJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fJ {
		goto bc
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fK
	if fK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bc:
	mZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m0 = m.G43
	if mZ == m0 {
		goto cZ
	}
	fP = -2147483648
	fQ = b + 160 | 4
	fR = A
	ag = 0
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ag
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = m3
	m4 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[175])))
	if ah == 0 {
		f0 = ag
		goto c1
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fS {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fS + 1
c2:
	dD = m.Env.PyObject_Vectorcall(m, fR, fQ, fP, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dD
	if ag == 0 {
		goto aE
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fT {
		goto aE
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fU
	if fU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	fV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fV {
		goto bd
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fW
	if fW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	fX = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < fX {
		goto be
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = fY
	if fY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
be:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fZ
	if dD != 0 {
		goto c3
	}
	f0 = fZ
c1:
	m5 = m.G1
	f1 = 0
	u = l1
	ay = d
	D = f1
	E = f0
	F = f1
	x = fH
	G = e
	H = f
	y = m5 + 967
	goto c
cZ:
	bW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < fL {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = fL + 1
c4:
	fM = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fM {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fM + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
	fN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fN {
		goto bf
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fO
	if fO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bf:
	fP = 1
	fQ = b + 160
	fR = bW
	ag = dC
	goto c0
c3:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dD
	f2 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < f2 {
		goto bg
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = f3
	if f3 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bg:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ai
	f4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f4 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = f4 + 1
c6:
	m6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = m6
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ai
	bX = 0
	bp = m.Env.PyObject_VectorcallMethod(m, m8, b+160, int32(-2147483646), bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bp
	f5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f5 {
		goto bh
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f6
	if f6 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	m9 = m.G1
	if bp == 0 {
		g = l1
		h = d
		i = bX
		j = 1026
		k = e
		l = f
		n = m9 + 967
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f7 {
		goto bi
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f8
	if f8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bi:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	na = m.G5
	if aI == na {
		goto o
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	nb = m.G20
	if f9 == nb {
		goto c7
	}
	nc = m.G21
	if f9 != nc {
		goto c8
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aI
	ga = 0
	gb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gb {
		dH = ga
		bY = ga
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gb + 1
	gc = 0
	dH = gc
	bY = gc
bj:
	gf = b + 124
	gg = 0
	v = dH
	bq = gg
	br = gg
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bY != 0 {
		goto c9
	}
	ng = *(*int32)(unsafe.Add(a, uint32(w)+4))
	nh = m.G20
	gh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ng != nh {
		goto da
	}
	if gh <= v {
		goto p
	}
	ni = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(ni+v<<2)))
	gi = *(*int32)(unsafe.Add(a, uint32(dI)))
	if gi < 1073741824 {
		dK = dI
		gk = gi
		goto bk
	}
	bZ = dI
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bZ
	aN = v + 1
	p = bZ
db:
	gC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nJ = m.G21
	if gC == nJ {
		goto dc
	}
	nK = m.G20
	if gC != nK {
		goto dd
	}
	gD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gD != 5 {
		bt = gD
		goto bm
	}
	gE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < gF {
		dR = gE
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gF + 1
	nL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dR = nL
de:
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < gG {
		dT = dR
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = gG + 1
	nM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dT = nM
df:
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < gH {
		dV = dT
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = gH + 1
	nN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dV = nN
dg:
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < gI {
		gJ = dV
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = gI + 1
	nO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gJ = nO
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(gJ)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < gK {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = gK + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dX
	d2 = dU
	d3 = dQ
	d4 = dS
bn:
	gU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gU {
		goto bo
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gV
	if gV != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	b5 = d2
	b6 = d3
	b7 = d4
aF:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b6
	if b8 == 0 {
		goto aG
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < g5 {
		goto aG
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = g6
	if g6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aG:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b7
	g7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < g7 {
		goto bp
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = g8
	if g8 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bp:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5
	g9 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < g9 {
		goto bq
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = ha
	if ha != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bq:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n5
	hb = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hb {
		goto br
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = hc
	if hc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
br:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n6
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hd
	if b9 == hd {
		goto aH
	}
	he = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < he {
		goto aH
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hf
	if hf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aH:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = R
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hg = Fn9261(m, n8, n9)
	a = m.M
	if R <= hg {
		goto dj
	}
	g = l1
	h = d
	i = R
	j = 1030
	k = e
	l = f
	n = n7 + 967
	goto a
o:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iw = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iw {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = iw + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	pf = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pg
	ep = 0
	ix = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[177])))
	aX = m.Env.PyObject_VectorcallMethod(m, ph, b+120, int32(-2147483645), ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aX
	Fn8899(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ep
	iy = 1047
	if aX != 0 {
		goto dl
	}
	g = l1
	h = d
	i = ep
	j = iy
	k = e
	l = f
	n = ix + 967
	goto a
c8:
	dG = m.Env.PyObject_GetIter(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dG
	nd = m.G1
	gd = 1028
	if dG == 0 {
		g = l1
		h = d
		i = bX
		j = gd
		k = e
		l = f
		n = nd + 967
		goto a
	}
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(nf)+112))
	if ge != 0 {
		dH = -1
		bY = ge
		goto bj
	}
	g = l1
	h = d
	i = bX
	j = gd
	k = e
	l = f
	n = ne + 967
	goto a
q:
	aV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	Fn8899(m, cp)
	a = m.M
	Fn8899(m, cq)
	a = m.M
	Fn8899(m, co)
	a = m.M
	Fn9316(m, aV, b+144, b+140, b+136)
	a = m.M
	Fn8948(m, aV, b+156, b+152, b+148)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iu = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < iu {
		goto bs
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = iv
	if iv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bs:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn8949(m, aV, o5, o6, o7)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	pa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn8992(m, aV, o8, o9, pa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	pd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	pe = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8949(m, aV, pc, pd, pe)
	a = m.M
	g = aV
	h = d
	i = R
	j = cr
	k = e
	l = f
	n = pb + 967
	goto a
r:
	it = 0
	co = it
	cp = it
	cq = cm
	cr = cn
	goto q
bt:
	cm = 0
	cn = bw
	goto r
dm:
	co = em
	cp = B
	cq = 0
	cr = en
	goto q
p:
	gm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gm {
		goto bu
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gn
	if gn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bu:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dM
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nn = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if nn == dM {
		goto dn
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	no = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if gp <= no>>1 {
		goto do
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = gq
	np = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	nq = *(*int32)(unsafe.Add(a, uint32(np+gq<<2)))
	aj = nq
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aj
	nt = m.G1
	gr = 1044
	if aj != 0 {
		goto dq
	}
	g = l1
	h = d
	i = dM
	j = gr
	k = e
	l = f
	n = nt + 967
	goto a
c9:
	dL = m.T0[bY].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dL
	if dL != 0 {
		aN = v
		p = dL
		goto db
	}
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto p
	}
	nj = m.G1
	nk = m.G22
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = Fn8997(m, gl, nl)
	a = m.M
	if nm != 0 {
		goto dr
	}
	at = d
	au = 1028
	av = e
	aw = f
	ax = nj + 967
	goto d
bk:
	*(*int32)(unsafe.Add(a, uint32(dK))) = gk + 1
	bZ = dK
	goto bl
da:
	if gh <= v {
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(w+v<<2+16)))
	gj = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gj {
		bZ = dJ
		goto bl
	}
	dK = dJ
	gk = gj
	goto bk
dr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
dn:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gu
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bs = m.Env.PyObject_Repr(m, nw)
	a = m.M
	if bs != 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	nx = m.G1
	g = l1
	h = d
	i = gu
	j = 1046
	k = e
	l = f
	n = nx + 967
	goto a
do:
	nr = m.G1
	ns = Fn9409(m, nr+964296, aJ)
	a = m.M
	aj = ns
	goto dp
dq:
	b0 = 0
	Fn8996(m, aj, b0, b0, b0)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gs {
		goto bv
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gt
	if gt != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	nu = m.G1
	g = l1
	h = d
	i = b0
	j = gr
	k = e
	l = f
	n = nu + 967
	goto a
ds:
	ny = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[178])))
	nz = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	nA = m.G17
	if nz != nA {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bs
	ak = bs
du:
	dO = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	nE = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	aK = Fn9300(m, b+120, 3, nE+44, gv<<25>>31+int32(uint32(gv)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aK
	dP = 1046
	if aK != 0 {
		goto dv
	}
	at = d
	au = dP
	av = e
	aw = f
	ax = dO + 967
	goto d
dt:
	dN = Fn9299(m, bs, ny)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dN
	nB = m.G1
	if dN != 0 {
		ak = dN
		goto du
	}
	at = d
	au = 1046
	av = e
	aw = f
	ax = nB + 967
	goto d
dv:
	gw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gw {
		goto bw
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gx
	if gx != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bw:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	nF = m.G67
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	aM = Fn8957(m, nG, b+116, -2147483647, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aM
	Fn8899(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aL
	gy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gy {
		goto bx
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gz
	if gz != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	nH = m.G1
	if aM == 0 {
		g = l1
		h = d
		i = aL
		j = dP
		k = e
		l = f
		n = nH + 967
		goto a
	}
	b1 = 0
	Fn8996(m, aM, b1, b1, b1)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gA {
		goto by
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gB
	if gB != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	nI = m.G1
	g = l1
	h = d
	i = b1
	j = dP
	k = e
	l = f
	n = nI + 967
	goto a
dd:
	nW = m.G1
	bu = 1028
	r = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if r != 0 {
		goto dw
	}
	at = d
	au = bu
	av = e
	aw = f
	ax = nW + 967
	goto d
dx:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gP {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gP + 1
dy:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	gQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gQ {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gQ + 1
dz:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	gR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gR {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gR + 1
dA:
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d0
	gS = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < gS {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = gS + 1
dB:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d1
	gT = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < gT {
		d2 = b4
		d3 = b2
		d4 = b3
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = gT + 1
	d2 = b4
	d3 = b2
	d4 = b3
	goto bn
bm:
	if bt < 6 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5
	gM = m.G1
	nP = m.G25
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, gM+123429, b+16)
	a = m.M
	at = d
	au = 1028
	av = e
	aw = f
	ax = gM + 967
	goto d
dc:
	gL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gL == 5 {
		goto dx
	}
	bt = gL
	goto bm
dC:
	nS = m.G1
	dY = 0
	gN = 1028
	if !(dY <= bt) {
		g = l1
		h = d
		i = dY
		j = gN
		k = e
		l = f
		n = nS + 967
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt
	dZ = m.G1
	if bt == 1 {
		goto dD
	}
	gO = 30434
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ + gO
	nT = m.G25
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, dZ+59554, b+32)
	a = m.M
	g = l1
	h = d
	i = dY
	j = gN
	k = e
	l = f
	n = dZ + 967
	goto a
dD:
	gO = 123923
	goto dE
dw:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	gW = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < gW {
		goto bz
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = gX
	if gX != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bz:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gY
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(nY)+112))
	P = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if P == 0 {
		gZ = 0
		by = gZ
		bz = nX + 30434
		aY = gY
		aZ = gZ
		goto h
	}
	nZ = m.G1
	g0 = 0
	Q = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if Q == 0 {
		by = 1
		bz = nZ + 123923
		aY = 0
		aZ = g0
		goto h
	}
	n0 = m.G1
	al = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if al == 0 {
		by = 2
		bz = n0 + 30434
		aY = Q
		aZ = g0
		goto h
	}
	n1 = m.G1
	g1 = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if g1 == 0 {
		by = 3
		bz = n1 + 30434
		aY = Q
		aZ = al
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g1
	n2 = m.G1
	g2 = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if g2 == 0 {
		by = 4
		bz = n2 + 30434
		aY = Q
		aZ = al
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = g2
	n3 = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	n4 = Fn9332(m, n3, 5)
	a = m.M
	if n4 < 0 {
		cy = al
		cz = Q
		cA = r
		goto a3
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g3 {
		b5 = al
		b6 = P
		b7 = Q
		goto aF
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g4
	if g4 != 0 {
		b5 = al
		b6 = P
		b7 = Q
		goto aF
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b5 = al
	b6 = P
	b7 = Q
	goto aF
dj:
	if hg != 0 {
		v = aN
		goto i
	}
	oa = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	d9 = oa
dF:
	S = *(*int32)(unsafe.Add(a, uint32(d9)))
	if S == 0 {
		goto dG
	}
	ob = m.G5
	if S != ob {
		goto dH
	}
dG:
	hh = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if hh != 0 {
		d9 = hh
		goto dF
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bv
	am = bv
	aP = bv
	aQ = bv
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = an
	hk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hk {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = hk + 1
dJ:
	od = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = od
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	aR = m.Env.PyObject_VectorcallMethod(m, of, b+120, int32(-2147483646), int32(0))
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hl {
		goto bA
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hm
	if hm != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bA:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hn
	og = m.G1
	if aR == hn {
		goto dK
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ho {
		goto bB
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hp
	if hp != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	Fn8949(m, l1, aQ, aP, am)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hq {
		goto o
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hr
	if hr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto o
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = S
	hi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hi {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hi + 1
dL:
	ca = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	hj = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hj {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = hj + 1
dM:
	oc = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	am = oc
	aP = S
	aQ = ca
	goto dI
dK:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ea
	oh = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oi = m.G67
	ht = 1033
	if hs == 0 {
		Fn8949(m, l1, aQ, aP, am)
		a = m.M
		g = l1
		h = d
		i = R
		j = ht
		k = e
		l = f
		n = oh + 967
		goto a
	}
	if aR != 0 {
		goto dN
	}
	T = 1033
dO:
	if aR != 0 {
		goto dP
	}
	U = og + 967
dQ:
	ao = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	V = *(*int32)(unsafe.Add(a, uint32(oi)))
	if ao == V {
		goto s
	}
	oj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(oj)+84))
	if hu&67108864 == 0 {
		goto dR
	}
	ok = Fn8965(m, ao, V)
	a = m.M
	ee = ok
bC:
	if ee != 0 {
		goto s
	}
	Fn8949(m, l1, aQ, aP, am)
	a = m.M
	g = l1
	h = d
	i = R
	j = T
	k = e
	l = f
	n = U
	goto a
dN:
	T = br
	goto dO
dP:
	U = bq
	goto dQ
s:
	ot = m.G1
	Fn8947(m, ot+59011, T, U)
	a = m.M
	Fn8948(m, l1, b+216, b+192, b+208)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+192))
	hz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hz {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hz + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aS
	ou = m.G1
	bw = 1038
	ov = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cb = m.Env.PyObject_Repr(m, ov)
	a = m.M
	if cb == 0 {
		goto bt
	}
	ow = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[178])))
	ox = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	oy = m.G17
	if ox == oy {
		B = cb
		goto dT
	}
	hA = Fn9299(m, cb, ow)
	a = m.M
	if hA == 0 {
		goto bt
	}
	B = hA
dT:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oz = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	oA = m.G17
	if oz != oA {
		goto dU
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aT)))
	oB = m.G17
	if 1073741823 < hB {
		W = aT
		eg = oB
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = hB + 1
	oC = m.G17
	W = aT
	eg = oC
bD:
	oE = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[182])))
	hE = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if hE == 0 {
		goto dV
	}
	oF = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, W, hD)
	a = m.M
	ap = oF
dW:
	if ap == 0 {
		em = W
		en = bw
		goto aI
	}
	hF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hF {
		goto bE
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hG
	if hG != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	C = Fn8957(m, ap, b+120|4, -2147483648, 0)
	a = m.M
	if C != 0 {
		goto dX
	}
	co = 0
	cp = B
	cq = ap
	cr = bw
	goto q
dR:
	ol = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+84))
	if -1 < om {
		goto t
	}
	if -1 < hu {
		goto t
	}
	on = *(*int32)(unsafe.Add(a, uint32(ao)+84))
	if on&1073741824 == 0 {
		goto t
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if oo&64 == 0 {
		goto t
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+172))
	if eb == 0 {
		goto dY
	}
	op = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if 1 <= hv {
		goto dZ
	}
	Fn8949(m, l1, aQ, aP, am)
	a = m.M
	g = l1
	h = d
	i = R
	j = ht
	k = e
	l = f
	n = op + 967
	goto a
t:
	os = m.Env.PyErr_GivenExceptionMatches(m, ao, V)
	a = m.M
	ee = os
	goto bC
dY:
	ed = ao
d0:
	if ed == 0 {
		goto d1
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ed)+128))
	if hy == V {
		goto s
	}
	ed = hy
	goto d0
dZ:
	ec = eb + 16
	hw = hv
d2:
	oq = *(*int32)(unsafe.Add(a, uint32(ec)))
	if oq == V {
		goto s
	}
	hx = hw + -1
	if hx != 0 {
		ec = ec + 4
		hw = hx
		goto d2
	}
	Fn8949(m, l1, aQ, aP, am)
	a = m.M
	g = l1
	h = d
	i = R
	j = T
	k = e
	l = f
	n = U
	goto a
d1:
	or = m.G14
	ee = base.B2i32(V == or)
	goto bC
dU:
	ef = m.Env.PyObject_Str(m, aT)
	a = m.M
	if ef == 0 {
		hC = 0
		co = hC
		cp = B
		cq = hC
		cr = bw
		goto q
	}
	oD = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	W = ef
	eg = oD
	goto bD
dV:
	oG = m.Env.PyObject_GetAttr(m, W, hD)
	a = m.M
	ap = oG
	goto dW
aI:
	goto dm
dX:
	hH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hH {
		goto bF
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hI
	if hI != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bF:
	hJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oH = m.G17
	if hJ != oH {
		hK = m.G1
		oI = *(*int32)(unsafe.Add(a, uint32(hJ)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = hK + 30500
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = oI
		oJ = m.G10
		oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
		oL = m.Env.PyErr_Format(m, oK, hK+30205, b)
		a = m.M
		em = C
		en = bw
		goto aI
	}
	hL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oN
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = B
	hM = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	oO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(C)+16))
	hO = 25
	hP = 31
	hQ = 2
	hR = 7
	hS = Fn9300(m, b+160, 4, oO+oP+44, hN<<(uint(hO)%32)>>(uint(hP)%32)+int32(uint32(hN)>>(uint(hQ)%32))&hR|(hM<<(uint(hO)%32)>>(uint(hP)%32)+int32(uint32(hM)>>(uint(hQ)%32))&hR))
	a = m.M
	if hS == 0 {
		em = C
		en = 1037
		goto aI
	}
	hT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hT {
		goto bG
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hU
	if hU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bG:
	hV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hV {
		goto bH
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hW
	if hW != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bH:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hS
	if cc == 0 {
		goto aJ
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hX {
		goto aJ
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hY
	if hY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aJ:
	oQ = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[185])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oR = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if h0 == 0 {
		goto d3
	}
	oS = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, eh, hZ)
	a = m.M
	aU = oS
d4:
	h1 = 1040
	cd = 0
	if aU == cd {
		cm = cd
		cn = h1
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	oU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oU
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[186])))
	oX = m.G67
	ce = *(*int32)(unsafe.Add(a, uint32(oX)))
	ei = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if oW != ei {
		goto d5
	}
	h2 = 24
d6:
	h3 = *(*int32)(unsafe.Add(a, uint32(ce+h2)))
	if h3 == 0 {
		goto bI
	}
	o0 = m.T0[h3].(func(*base.Module, int32, int32, int32, int32) int32)(m, ce, gf, -2147483646, 0)
	a = m.M
	ej = o0
d7:
	h4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < h4 {
		goto bJ
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = h5
	if h5 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bJ:
	if ej == 0 {
		cm = cd
		cn = h1
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ej
	h6 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < h6 {
		goto bK
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = h7
	if h7 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bK:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	h8 = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if h8 <= cg {
		goto bL
	}
	if cg <= h8>>1 {
		goto bL
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h9 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = h9 + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = cg + 1
	o2 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(o2+cg<<2))) = cf
d9:
	el = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ia = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ia {
		goto bM
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = ib
	if ib != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bM:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ic
	ch = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ch == ic {
		goto aK
	}
	id = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < id {
		goto aK
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ie
	if ie != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ig {
		goto bN
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ih
	if ih != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bN:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ii
	ci = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ci == ii {
		goto aL
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ij {
		goto aL
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ik
	if ik != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aL:
	il = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cj = *(*int32)(unsafe.Add(a, uint32(il)))
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(il))) = o4
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = im
	ck = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cj == im {
		goto aM
	}
	in = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < in {
		goto aM
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = io
	if io != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aM:
	if cl == 0 {
		goto aN
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ip {
		goto aN
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iq
	if iq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aN:
	if ck == 0 {
		v = aN
		bq = U
		br = T
		goto i
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ir {
		v = aN
		bq = U
		br = T
		goto i
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = is
	if is != 0 {
		v = aN
		bq = U
		br = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	v = aN
	bq = U
	br = T
	goto i
d3:
	oT = m.Env.PyObject_GetAttr(m, eh, hZ)
	a = m.M
	aU = oT
	goto d4
bI:
	o1 = m.Env.PyObject_VectorcallDict(m, ce, gf, int32(-2147483646), int32(0))
	a = m.M
	ej = o1
	goto d7
d5:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+85)))
	if oY&8 == 0 {
		goto bI
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(ei)+28))
	h2 = oZ
	goto d6
bL:
	o3 = m.Env.PyList_Append(m, bx, cf)
	a = m.M
	if o3 != -1 {
		goto d9
	}
	cm = cd
	cn = 1041
	goto r
dl:
	iz = Fn9287(m, l0, aX, b+220)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iA {
		goto bO
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iB
	if iB != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bO:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = iC
	pi = m.G1
	if iz == 1 {
		goto ea
	}
	if iz != 0 {
		g = l1
		h = d
		i = iC
		j = iy
		k = e
		l = f
		n = pi + 967
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	iD = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < iD {
		ct = d
		ar = e
		as = f
		goto l
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = iE
	if iE != 0 {
		ct = d
		ar = e
		as = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
	ct = d
	ar = e
	as = f
	goto l
ea:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = pk
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	pl = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = pl
	Fn8985(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	eU = b
	goto aP
cj:
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	pD = m.G1
	u = l1
	ay = d
	D = P
	E = cz
	F = cA
	x = bu
	G = e
	H = f
	y = pD + 967
	goto c
bX:
	pH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+84))
	if -1 < pI {
		goto u
	}
	if -1 < jp {
		goto u
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if pJ&1073741824 == 0 {
		goto u
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if pK&64 == 0 {
		goto u
	}
	ev = *(*int32)(unsafe.Add(a, uint32(az)+172))
	if ev == 0 {
		goto eb
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if jq < 1 {
		t = u
		bC = x
		bD = y
		goto k
	}
	ew = ev + 16
	jr = jq
ec:
	pL = *(*int32)(unsafe.Add(a, uint32(ew)))
	if pL == X {
		goto K
	}
	js = jr + -1
	if js == 0 {
		t = u
		bC = x
		bD = y
		goto k
	}
	ew = ew + 4
	jr = js
	goto ec
u:
	pN = m.Env.PyErr_GivenExceptionMatches(m, az, X)
	a = m.M
	ey = pN
	goto aT
eb:
	ex = az
ed:
	if ex == 0 {
		goto ee
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ex)+128))
	if jt != X {
		ex = jt
		goto ed
	}
	goto K
ee:
	pM = m.G14
	ey = base.B2i32(X == pM)
	goto aT
aU:
	pQ = m.Env.PyList_Append(m, bA, cG)
	a = m.M
	if pQ != -1 {
		goto b0
	}
	jG = 1050
	goto b2
b4:
	eB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < jN {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = jN + 1
ef:
	bB = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if bB != 0 {
		goto eg
	}
	eC = 0
bP:
	a3 = eB
	a4 = eC
	eD = K
	goto b5
eg:
	jO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jO {
		eC = bB
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = jO + 1
	eC = bB
	goto bP
bQ:
	Fn8949(m, t, aE, aC, aD)
	a = m.M
	kY = 1055
	goto cc
b8:
	kq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kq {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = kq + 1
eh:
	eH = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kr {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = kr + 1
ei:
	p1 = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aB = p2
	aC = aA
	aD = p1
	aE = eH
	goto b9
cb:
	kF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kF
	eI = *(*int32)(unsafe.Add(a, uint32(t)+88))
	p5 = m.G67
	if eI == kF {
		goto bQ
	}
	Y = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	I = *(*int32)(unsafe.Add(a, uint32(p5)))
	if Y != I {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = 0
	cW = eI
ek:
	kP = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kP {
		goto aO
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kQ
	if kQ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aO:
	Fn8949(m, t, aE, aC, aD)
	a = m.M
	goto g
ej:
	p6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(p6)+84))
	if kG&67108864 == 0 {
		goto el
	}
	p7 = Fn8965(m, Y, I)
	a = m.M
	eN = p7
bR:
	if eN == 0 {
		goto bQ
	}
	kN = *(*int32)(unsafe.Add(a, uint32(t)+88))
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = kO
	if kN == kO {
		goto aO
	}
	cW = kN
	goto ek
el:
	p8 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+84))
	if -1 < p9 {
		goto v
	}
	if -1 < kG {
		goto v
	}
	qa = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if qa&1073741824 == 0 {
		goto v
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if qb&64 == 0 {
		goto v
	}
	kH = 1
	if Y == I {
		bE = kH
		goto j
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if eJ == 0 {
		goto em
	}
	kI = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	if 1 <= kI {
		goto en
	}
	kM = 0
eo:
	eN = kM
	goto bR
v:
	qd = m.Env.PyErr_GivenExceptionMatches(m, Y, I)
	a = m.M
	eN = qd
	goto bR
j:
	kM = bE
	goto eo
em:
	eM = Y
ep:
	if eM == 0 {
		goto eq
	}
	kL = *(*int32)(unsafe.Add(a, uint32(eM)+128))
	if kL != I {
		eM = kL
		goto ep
	}
	bE = kH
	goto j
en:
	eK = eJ + 16
	eL = kI + -1
er:
	kJ = *(*int32)(unsafe.Add(a, uint32(eK)))
	kK = base.B2i32(kJ == I)
	if kJ == I {
		bE = kK
		goto j
	}
	if eL != 0 {
		eK = eK + 4
		eL = eL + -1
		goto er
	}
	bE = kK
	goto j
eq:
	qc = m.G14
	bE = base.B2i32(I == qc)
	goto j
ce:
	eP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < lk {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = lk + 1
es:
	bF = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if bF != 0 {
		goto et
	}
	eQ = 0
bS:
	bG = eP
	bH = eQ
	ln = L
	goto cf
et:
	ll = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ll {
		eQ = bF
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ll + 1
	eQ = bF
	goto bS
}
