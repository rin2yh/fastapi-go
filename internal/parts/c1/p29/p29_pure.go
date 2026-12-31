//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p28"
	"unsafe"
)

func Fn1100(m *base.Module, l0 int32) int32 {
	a := m.M
	var fS, pn, b, fT, fU, po, ea, pp, bH, fV, fW, pq, pr, ps, fX, eb int32
	var aC, pt, pu, cU, ec, fY, fZ, f0, f1, f2, bI, bq, f3, f4, e, f5 int32
	var f6, f7, f8, f9, ed, bJ, ah, ee, pv, pw, px, ef, ga, c, E, d int32
	var py, pz, pA, pB, gb, gc, gd, cV, r, br, ge, pC, gf, pD, pE, pF int32
	var pG, bK, eg, gg, gh, pH, gi, pI, pJ, pK, pL, pM, gj, pN, gk, pO int32
	var bL, gl, pP, gm, bM, gn, gp, bN, bs, gq, pQ, eh, pR, bO, gr, gs int32
	var pS, pT, pU, gt, ei, bP, gu, gv, gw, gx, gy, gz, V, s, gA, gB int32
	var pV, gC, pW, pX, pY, pZ, bQ, ej, gD, gE, p0, gF, p1, p2, p3, p4 int32
	var p5, gG, p6, gH, p7, bR, gI, p8, gJ, bS, gK, gL, gM, p9, gN, qa int32
	var gO, qb, qc, x, a1, gP, qd, ek, qe, bT, gQ, gR, qf, qg, qh, gS int32
	var ai, qi, gT, qj, gU, qk, ql, W, gV, gW, qm, qn, cW, el, gX, gY int32
	var gZ, g0, g1, bU, bt, g2, qo, qp, X, g3, g4, g5, g6, em, qq, qr int32
	var g7, cX, g8, qs, g9, qt, qu, qv, en, cY, ha, hb, hc, hd, he, hf int32
	var hg, qw, eo, qx, bV, hh, hi, qy, qz, qA, hj, ep, F, t, hk, hl int32
	var qB, hm, qC, qD, qE, qF, bW, eq, hn, ho, qG, hp, qH, qI, qJ, qK int32
	var qL, hq, qM, hr, qN, bX, hs, qO, ht, bY, hu, hv, hw, hx, hy, qP int32
	var er, qQ, cZ, hz, hA, qR, qS, qT, hB, hC, hD, hE, hF, aD, c0, qU int32
	var hG, qV, hH, qW, qX, G, hI, hJ, qY, bZ, qZ, q0, es, q1, q2, q3 int32
	var aj, q4, q5, q6, q7, q8, et, hK, hL, hM, q9, b0, hN, hO, ra, hP int32
	var rb, hQ, rc, rd, y, a2, hR, re, eu, rf, b1, hS, hT, rg, rh, ri int32
	var hU, ak, rj, hV, rk, hW, rl, rm, Y, hX, hY, hZ, rn, ro, c1, ev int32
	var h0, h1, h2, h3, bu, b2, h4, h5, rp, rq, Z, h6, h7, h8, h9, ew int32
	var rr, rs, ia, c2, ib, rt, ic, ru, rv, rw, ex, c3, id, ie, ig, ih int32
	var ii, ij, aE, rx, ey, a3, ry, ik, ez, il, eA, im, rz, a4, z, H int32
	var in, io, rA, eB, rB, b3, ip, iq, rC, rD, rE, eC, eD, eE, aF, rF int32
	var rG, c4, c5, ir, is, it, iu, b4, iv, bv, iw, v, ix, iy, iz, iA int32
	var c6, iB, rH, rI, iC, iD, c7, iE, rJ, iF, eF, iG, iH, b5, rK, rL int32
	var rM, rN, eG, iI, iJ, rO, rP, rQ, eH, b6, iK, eI, iL, eJ, iM, iN int32
	var iO, I, iP, iQ, eK, rR, eL, al, iR, iS, iT, iU, iV, rS, iW, iX int32
	var rT, rU, rV, rW, rX, iY, iZ, a5, i0, i1, c8, i2, i3, i4, i5, i6 int32
	var i7, i8, eM, i9, ja, eN, jb, jc, jd, c9, rY, rZ, aG, da, r0, je int32
	var r1, jf, r2, r3, R, jg, jh, r4, db, ji, eO, r5, r6, b7, jj, r7 int32
	var r8, jk, r9, sa, sb, sc, sd, se, bw, b8, jl, jm, eP, eQ, jn, jo int32
	var dc, a6, dd, de, sf, sg, eR, jp, jq, jr, js, jt, b9, eS, ju, jv int32
	var ca, aH, df, sh, jw, si, jx, sj, sk, A, jy, jz, sl, cb, sm, sn int32
	var eT, so, sp, sq, am, sr, ss, st, su, sv, eU, jA, jB, jC, sw, cc int32
	var jD, jE, bx, dg, aI, sx, jF, sy, jG, sz, sA, J, jH, jI, sB, cd int32
	var sC, sD, eV, sE, sF, sG, an, sH, sI, sJ, sK, sL, eW, jJ, jK, jL int32
	var sM, ce, jM, jN, eX, jO, dh, aJ, di, sN, jP, sO, jQ, sP, sQ, B int32
	var jR, jS, sR, cf, sS, sT, eY, sU, sV, sW, ao, sX, sY, sZ, s0, s1 int32
	var eZ, jT, jU, jV, s2, cg, jW, jX, s3, jY, s4, jZ, s5, s6, o, a7 int32
	var j0, j1, s7, e0, s8, ch, j2, j3, s9, ta, tb, j4, e1, a8, tc, j5 int32
	var td, j6, te, tf, ap, j7, j8, j9, tg, th, by, ci, ka, kb, e2, e3 int32
	var kc, kd, dj, a9, dk, dl, ti, tj, tk, dm, ke, kf, kg, kh, ki, aq int32
	var tl, tm, kj, dn, kk, tn, kl, to, tp, tq, e4, do, km, kn, ko, kp int32
	var kq, kr, aK, e5, dp, tr, ks, ts, kt, tt, tu, C, ku, kv, tv, cj int32
	var tw, tx, e6, ty, tz, tA, ar, tB, tC, tD, tE, tF, e7, kw, kx, ky int32
	var tG, ck, kz, kA, dq, dr, aL, tH, kB, tI, kC, tJ, tK, K, kD, kE int32
	var tL, cl, tM, tN, e8, tO, tP, tQ, as, tR, tS, tT, tU, tV, e9, kF int32
	var kG, kH, tW, cm, kI, kJ, cn, kK, aM, ds, tX, kL, tY, kM, tZ, t0 int32
	var D, kN, kO, t1, co, t2, t3, fa, t4, t5, t6, at, t7, t8, t9, ua int32
	var ub, fb, kP, kQ, kR, uc, cp, kS, kT, ud, kU, ue, kV, uf, ug, p int32
	var dt, ba, kW, uh, fc, ui, cq, kX, kY, uj, uk, ul, kZ, fd, bb, um int32
	var k0, un, k1, uo, up, aa, k2, k3, k4, uq, ur, bz, cr, k5, k6, fe int32
	var ff, k7, k8, aN, du, bc, dv, us, ut, ab, k9, la, lb, lc, fg, uu int32
	var uv, ld, dw, le, uw, lf, ux, uy, uz, fh, dx, lg, lh, li, lj, lk int32
	var ll, uA, lm, uB, ln, uC, uD, S, lo, uE, uF, uG, uH, lp, lq, lr int32
	var ls, lt, fi, lu, lv, lw, uI, lx, uJ, uK, ly, lz, dy, lA, lB, uL int32
	var fj, lC, bA, bB, T, U, dz, lD, lE, lF, lG, lH, lI, dA, lJ, lK int32
	var aO, fk, lL, bC, lM, bD, lN, au, q, lO, uM, fl, uN, cs, lP, lQ int32
	var uO, uP, uQ, lR, av, uR, lS, uS, lT, uT, uU, u, lU, lV, uV, uW int32
	var uX, uY, lW, uZ, lX, fm, lY, fn, fo, lZ, l1, fp, l2, u0, ct, l3 int32
	var fq, fr, l4, u1, l5, fs, bE, u2, u3, u4, dB, ft, l6, fu, l7, u5 int32
	var l8, fv, l9, u6, ma, cu, fw, u7, dC, mb, mc, u8, u9, dD, md, me int32
	var mf, mg, mh, mi, dE, mj, cv, fx, bd, mk, va, fy, vb, cw, ml, mm int32
	var vc, vd, ve, mn, be, mo, mp, mq, mr, ms, mt, vf, vg, vh, vi, cx int32
	var mu, vj, fz, vk, cy, mv, mw, vl, vm, vn, mx, aw, vo, vp, fA, fB int32
	var my, mz, mA, mB, mC, cz, bF, mD, n, mE, mF, mG, mH, dF, aP, mI int32
	var vq, vr, mJ, mK, dG, mL, vs, mM, fC, mN, mO, cA, vt, vu, vv, vw int32
	var fD, mP, mQ, vx, vy, vz, dH, mR, fE, mS, mT, mU, fF, cB, cC, mV int32
	var mW, L, cD, cE, cF, mX, mY, mZ, vA, fG, aQ, cG, m0, vB, vC, m1 int32
	var m2, m3, m4, m5, aR, aS, m6, m7, m8, m9, dI, na, nb, nc, dJ, nd int32
	var ne, nf, dK, ng, nh, ni, dL, nj, nk, nl, nm, nn, no, np, nq, nr int32
	var ns, cH, cI, cJ, ax, bf, w, vD, vE, nt, dM, nu, vF, nv, vG, vH int32
	var vI, nw, dN, nx, ny, nz, nA, nB, nC, vJ, nD, nE, vK, vL, vM, nF int32
	var nG, nH, nI, nJ, bg, bh, bi, nK, aT, aU, aV, aW, aX, nL, dO, nM int32
	var nN, nO, nP, nQ, nR, dP, dQ, cK, bj, vN, vO, vP, dR, dS, nS, nT int32
	var nU, nV, nW, bG, cL, nX, vQ, vR, ac, nY, nZ, n0, n1, n2, n3, bk int32
	var vS, vT, n4, dT, n5, vU, n6, vV, vW, vX, fH, dU, n7, n8, n9, oa int32
	var ob, oc, od, oe, vY, vZ, v0, v1, v2, of, v3, v4, dV, og, oh, v5 int32
	var oi, v6, oj, v7, v8, fI, ok, v9, fJ, wa, cM, ol, om, wb, wc, wd int32
	var on, fK, bl, we, oo, wf, op, wg, wh, ay, oq, or, os, wi, wj, cN int32
	var cO, ot, ou, fL, fM, ov, ow, aY, bm, dW, dX, wk, wl, wm, ox, oy int32
	var oz, oA, az, ad, wn, wo, oB, dY, oC, wp, oD, wq, wr, ws, fN, dZ int32
	var oE, oF, oG, oH, oI, oJ, oK, bn, fO, aA, wt, wu, oL, d0, oM, wv int32
	var oN, ww, wx, wy, fP, d1, oO, oP, oQ, oR, oS, oT, oU, oV, wz, wA int32
	var wB, wC, wD, oW, wE, wF, fQ, oX, oY, oZ, aZ, a0, j, k, l, o0 int32
	var f, g, h, i, cP, cQ, cR, cS, cT, o1, ae, af, N, O, aB, P int32
	var Q, ag, d2, o2, o3, o4, o5, d3, o6, o7, o8, o9, d4, pa, pb, pc int32
	var pd, pe, pf, pg, fR, d5, d6, d7, d8, ph, pi, bo, d9, bp, pj, pk int32
	var pl, pm int32
	_, _, _, _, _, _, _, _, _, _ = rN, rQ, rV, sc, u9, vw, vz, vM, v2, wD
	fS = 0
	pn = m.G0
	b = pn - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fT {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fT + 1
cW:
	fU = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[0])))
	ea = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[1])))
	pp = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, po, ea, pp)
	a = m.M
	if bH == 0 {
		goto cX
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fV {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fV + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bH
	aC = bH
cZ:
	pt = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	pu = m.G32
	if pt == pu {
		goto c0
	}
	f2 = b + 140
	bI = aC
	bq = 0
	f3 = -2147483648
c1:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	e = Fn772(m, bI, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	if bq == f4 {
		goto U
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f5 {
		goto U
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f6
	if f6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
U:
	f7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f7 {
		goto aR
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = f8
	if f8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aR:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f9
	if e != 0 {
		goto c2
	}
	ed = f9
aS:
	bJ = 0
	ae = l0
	af = bJ
	N = bJ
	O = ed
	aB = 1532
	P = bJ
	Q = bJ
	ag = bJ
c:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d2 == 0 {
		goto V
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < o2 {
		goto V
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = o3
	if o3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
V:
	if Q == 0 {
		goto W
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < o4 {
		goto W
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = o5
	if o5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if d3 == 0 {
		goto X
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < o6 {
		goto X
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = o7
	if o7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
X:
	if N == 0 {
		goto Y
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < o8 {
		goto Y
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = o9
	if o9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d4 == 0 {
		goto Z
	}
	pa = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < pa {
		goto Z
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = pb
	if pb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
Z:
	if P == 0 {
		goto aa
	}
	pc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pc {
		goto aa
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pd
	if pd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	if O == 0 {
		goto ab
	}
	pe = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pe {
		goto ab
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = pf
	if pf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	pg = m.G1
	Fn780(m, pg+8687, aB, pg+2244)
	a = m.M
	fR = 0
	if af == fR {
		bo = ae
		d9 = fR
		bp = ag
		goto ac
	}
	d5 = ae
	d6 = af
	d7 = fR
	d8 = ag
c3:
	ph = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < ph {
		bo = d5
		d9 = d7
		bp = d8
		goto ac
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = pi
	if pi != 0 {
		bo = d5
		d9 = d7
		bp = d8
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	bo = d5
	d9 = d7
	bp = d8
ac:
	if bp == 0 {
		goto ad
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < pj {
		goto ad
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = pk
	if pk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ad:
	if bo == 0 {
		goto ae
	}
	pl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pl {
		goto ae
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = pm
	if pm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ae:
	m.G0 = b + 160
	return d9
c2:
	ah = b + 140
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ee
	pv = m.G5
	pw = m.G14
	px = m.G26
	ef = base.B2i32(e == px)
	ga = ef | (base.B2i32(e == pw) | base.B2i32(e == pv))
	c = l0
	E = ee
	d = ee
f:
	py = m.G26
	if c == py {
		goto aT
	}
	pz = m.G14
	if c == pz {
		goto aT
	}
	pA = m.G5
	if c != pA {
		goto c4
	}
aT:
	pB = m.G26
	gd = base.B2i32(c == pB)
c5:
	if gd == 0 {
		goto aU
	}
	cV = 0
	r = Fn948(m, c, cV, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	br = 1534
	if r == cV {
		f = c
		g = cV
		h = br
		i = d
		goto a
	}
	ge = 1
	pC = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[2])))
	if r == gf {
		bM = ge
		goto r
	}
	pD = m.G5
	if r != pD {
		goto c6
	}
	bM = 0
r:
	gn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gn {
		goto aV
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gp
	if gp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if bM != 0 {
		goto c7
	}
	bN = 0
	bs = Fn948(m, c, bN, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bs
	if bs == bN {
		f = c
		g = bN
		h = br
		i = d
		goto a
	}
	gq = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[0])))
	eh = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[3])))
	pR = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, pQ, eh, pR)
	a = m.M
	if bO == 0 {
		goto c8
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gr {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gr + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO
	bP = bO
da:
	gu = 0
	gv = m.Env.PySequence_Contains(m, bP, bs)
	a = m.M
	if gv < gu {
		f = c
		g = gu
		h = br
		i = d
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gw {
		goto aW
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gx
	if gx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gy = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gy {
		goto aX
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gz
	if gz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if gv != 0 {
		goto aU
	}
c7:
	V = 0
	s = Fn948(m, c, V, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	gA = 1535
	if s == V {
		f = c
		g = V
		h = gA
		i = d
		goto a
	}
	gB = 1
	pV = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[4])))
	if s == gC {
		bS = gB
		goto s
	}
	pW = m.G5
	if s != pW {
		goto db
	}
	bS = 0
s:
	gK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gK {
		goto aY
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gL
	if gL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aY:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gM
	if bS == gM {
		goto dc
	}
	if E == 0 {
		goto af
	}
	p9 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[5])))
	qa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(qa)+72))
	if gO == 0 {
		goto dd
	}
	qb = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, e, gN)
	a = m.M
	x = qb
de:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	a1 = 1537
	if x == 0 {
		f = c
		g = V
		h = a1
		i = d
		goto a
	}
	gP = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[0])))
	ek = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[6])))
	qe = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, qd, ek, qe)
	a = m.M
	if bT == 0 {
		goto df
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gQ {
		ai = bT
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gQ + 1
	ai = bT
aZ:
	qi = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[7])))
	qj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(qj)+72))
	if gU == 0 {
		goto dg
	}
	qk = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, ai, gT)
	a = m.M
	W = qk
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	if W == 0 {
		j = ai
		k = V
		l = a1
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gV {
		goto a0
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gW
	if gW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a0:
	qm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qn = m.G32
	if qm == qn {
		goto di
	}
	g1 = -2147483647
	bU = W
	bt = 0
	g2 = ah
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qp
	X = Fn772(m, bU, g2, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	if bt == 0 {
		goto ag
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g3 {
		goto ag
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g4
	if g4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ag:
	g5 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < g5 {
		goto a1
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = g6
	if g6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
a1:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = em
	if X == em {
		aZ = a1
		a0 = em
		goto d
	}
	qq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qr = m.G11
	if qq != qr {
		goto dk
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if g7 <= cX {
		goto a2
	}
	if cX <= g7>>1 {
		goto a2
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g8 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = g8 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cX + 1
	qs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(qs+cX<<2))) = X
t:
	hc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hc {
		goto a3
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hd
	if hd != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < he {
		goto af
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hf
	if hf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	hg = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[0])))
	eo = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[9])))
	qx = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, qw, eo, qx)
	a = m.M
	if bV == 0 {
		goto dm
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hh {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = hh + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
	aA = bV
do:
	wt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	wu = m.G11
	if wt != wu {
		goto dp
	}
	oL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if oL <= d0 {
		goto a4
	}
	if d0 <= oL>>1 {
		goto a4
	}
	oM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oM {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = oM + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d0 + 1
	wv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(wv+d0<<2))) = aA
u:
	oQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oQ {
		goto a5
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = oR
	if oR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a5:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+56))
	if oU == oS {
		goto dr
	}
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	if oV != 0 {
		goto ds
	}
dr:
	wz = *(*int32)(unsafe.Add(a, uint32(oT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = wz
	wA = m.G1
	wB = m.G16
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = m.Env.PyErr_Format(m, wC, wA+71358, b+128)
	a = m.M
	oW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oW
	f = c
	g = oW
	h = 1541
	i = d
a:
	cP = f
	cQ = g
	cR = h
	cS = 0
	cT = i
v:
	o1 = 0
	ae = cP
	af = e
	N = o1
	O = cQ
	aB = cR
	P = cS
	Q = o1
	ag = cT
	goto c
cX:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto a6
	}
	pq = m.G20
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, fW, pr)
	a = m.M
	if ps != 0 {
		goto dt
	}
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fX
	ed = fX
	goto aS
a6:
	eb = Fn783(m, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eb
	if eb != 0 {
		aC = eb
		goto cZ
	}
	ed = 0
	goto aS
dt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
c0:
	cU = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < fY {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = fY + 1
du:
	fZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fZ {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fZ + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cU
	f0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f0 {
		goto a7
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f1
	if f1 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	f2 = b + 136
	bI = cU
	bq = ec
	f3 = 1
	goto c1
b:
	o0 = 0
	ae = c
	af = e
	N = j
	O = k
	aB = l
	P = o0
	Q = o0
	ag = d
	goto c
d:
	cP = c
	cQ = 0
	cR = aZ
	cS = a0
	cT = d
	goto v
dw:
	cP = c
	cQ = 0
	cR = 1539
	cS = oZ
	cT = d
	goto v
c4:
	gb = 0
	gc = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if gb <= gc {
		gd = gc
		goto c5
	}
	f = c
	g = gb
	h = 1534
	i = d
	goto a
a8:
	dP = 0
	dQ = 1544
	cK = Fn948(m, c, dP, dP)
	a = m.M
	if cK == dP {
		f = c
		g = dP
		h = dQ
		i = d
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	vN = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	vO = m.G32
	if vN == vO {
		goto dx
	}
	vP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	nW = -2147483646
	bG = vP
	cL = bj
	nX = ah
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = vR
	ac = Fn772(m, cL, nX, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	if bG == 0 {
		goto ah
	}
	nY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nY {
		goto ah
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = nZ
	if nZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < n0 {
		goto a9
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = n1
	if n1 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
a9:
	n2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < n2 {
		goto ba
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = n3
	if n3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ba:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	if ac == bk {
		f = c
		g = bk
		h = dQ
		i = d
		goto a
	}
	vS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vT = m.G11
	if vS != vT {
		goto dz
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n4 <= dT {
		goto bb
	}
	if dT <= n4>>1 {
		goto bb
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n5 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = n5 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dT + 1
	vU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(vU+dT<<2))) = ac
w:
	n9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n9 {
		goto bc
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = oa
	if oa != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bc:
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+56))
	if od == ob {
		goto dB
	}
	oe = *(*int32)(unsafe.Add(a, uint32(od)+4))
	if oe != 0 {
		goto dC
	}
dB:
	vY = *(*int32)(unsafe.Add(a, uint32(oc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = vY
	vZ = m.G1
	v0 = m.G16
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	v2 = m.Env.PyErr_Format(m, v1, vZ+71358, b+112)
	a = m.M
	of = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = of
	f = c
	g = of
	h = 1546
	i = d
	goto a
l:
	nL = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	dO = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = a4
	if dO == 0 {
		goto ai
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < nM {
		goto ai
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = nN
	if nN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ai:
	if z == 0 {
		goto aj
	}
	nO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nO {
		goto aj
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nP
	if nP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	if H == 0 {
		ae = c
		af = e
		N = aT
		O = aU
		aB = aV
		P = aW
		Q = aX
		ag = d
		goto c
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nQ {
		ae = c
		af = e
		N = aT
		O = aU
		aB = aV
		P = aW
		Q = aX
		ag = d
		goto c
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nR
	if nR != 0 {
		ae = c
		af = e
		N = aT
		O = aU
		aB = aV
		P = aW
		Q = aX
		ag = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ae = c
	af = e
	N = aT
	O = aU
	aB = aV
	P = aW
	Q = aX
	ag = d
	goto c
g:
	nK = 0
	aT = nK
	aU = bg
	aV = bh
	aW = bi
	aX = nK
	goto l
bd:
	nJ = 0
	bg = nJ
	bh = 1557
	bi = nJ
	goto g
be:
	bg = nH
	bh = nI
	bi = 0
	goto g
bf:
	nG = 0
	aT = nG
	aU = cv
	aV = fx
	aW = nG
	aX = bd
	goto l
bg:
	nF = 0
	bg = nF
	bh = 1560
	bi = nF
	goto g
bh:
	nA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nA {
		goto bi
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nB
	if nB != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bi:
	nC = 0
	vJ = Fn1035(m)
	a = m.M
	if vJ != 0 {
		bg = nC
		bh = aP
		bi = aQ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nz
	nD = m.G1
	if aQ != 0 {
		goto dD
	}
	nE = 29040
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nD + nE
	vK = m.G34
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	vM = m.Env.PyErr_Format(m, vL, nD+55460, b+48)
	a = m.M
	bg = nC
	bh = aP
	bi = aQ
	goto g
ak:
	vD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vE = m.G11
	if vD != vE {
		goto dF
	}
	nt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if nt <= dM {
		goto bj
	}
	if dM <= nt>>1 {
		goto bj
	}
	nu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nu {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = nu + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dM + 1
	vF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(vF+dM<<2))) = w
	c = ax
	E = bf
	d = w
	goto f
m:
	ax = cJ
	bf = cH
	w = cI
	goto ak
bk:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	cH = nq
	cI = nr
	cJ = ns
	goto m
e:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dz == 0 {
		goto al
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lD {
		goto al
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lE
	if lE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
al:
	if U == 0 {
		goto am
	}
	lF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lF {
		goto am
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lG
	if lG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	if T == 0 {
		goto an
	}
	lH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < lH {
		goto an
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lI
	if lI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dA == 0 {
		goto ao
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lJ {
		goto ao
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lK
	if lK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	if aO != 0 {
		goto dH
	}
	lL = 0
	au = lL
	q = lL
ap:
	lO = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[0])))
	fl = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[6])))
	uN = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, uM, fl, uN)
	a = m.M
	if cs == 0 {
		goto dI
	}
	lP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lP {
		av = cs
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = lP + 1
	av = cs
bl:
	uR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[11])))
	uS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(uS)+72))
	if lT == 0 {
		goto dJ
	}
	uT = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, av, lS)
	a = m.M
	u = uT
dK:
	if u != 0 {
		goto dL
	}
	cD = av
	cE = 0
	cF = 1557
x:
	mX = 0
	aT = cD
	aU = cE
	aV = cF
	aW = mX
	aX = mX
	goto l
aU:
	if ga != 0 {
		jd = ef
		goto bm
	}
	jb = 0
	jc = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if jb <= jc {
		jd = jc
		goto bm
	}
	f = c
	g = jb
	h = 1562
	i = d
	goto a
c6:
	pE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	pF = m.G33
	if pE != pF {
		goto dM
	}
	pG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if pG != 1 {
		goto dN
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	eg = bK & 32
	gg = int32(uint32(bK)>>2) & 7
	if gg == 1 {
		goto dO
	}
	if gg != 2 {
		goto dP
	}
	if eg == 0 {
		goto dQ
	}
	if bK&64 != 0 {
		goto dR
	}
	gh = 28
dS:
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(r+gh))))
	bL = pH
y:
	if bL == 92 {
		bM = ge
		goto r
	}
dN:
	bM = 0
	goto r
dM:
	gl = 0
	pP = m.Env.PyObject_RichCompare(m, r, gf, int32(2))
	a = m.M
	gm = Fn963(m, pP)
	a = m.M
	if gm < gl {
		f = c
		g = gl
		h = br
		i = d
		goto a
	}
	bM = gm
	goto r
dP:
	if eg == 0 {
		goto dT
	}
	if bK&64 != 0 {
		goto dU
	}
	gj = 28
dV:
	gk = r + gj
dW:
	pO = *(*int32)(unsafe.Add(a, uint32(gk)))
	bL = pO
	goto y
dQ:
	pL = *(*int32)(unsafe.Add(a, uint32(r)+28))
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(pL))))
	bL = pM
	goto y
dO:
	if eg == 0 {
		goto dX
	}
	if bK&64 != 0 {
		goto dY
	}
	gi = 28
dZ:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(r+gi))))
	bL = pI
	goto y
dR:
	gh = 20
	goto dS
dX:
	pJ = *(*int32)(unsafe.Add(a, uint32(r)+28))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(pJ))))
	bL = pK
	goto y
dY:
	gi = 20
	goto dZ
dT:
	pN = *(*int32)(unsafe.Add(a, uint32(r)+28))
	gk = pN
	goto dW
dU:
	gj = 20
	goto dV
c8:
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs == 0 {
		goto bn
	}
	pS = m.G20
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = m.Env.PyErr_GivenExceptionMatches(m, gs, pT)
	a = m.M
	if pU != 0 {
		goto d0
	}
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gt
	f = c
	g = gt
	h = br
	i = d
	goto a
bn:
	ei = Fn783(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ei
	if ei == 0 {
		f = c
		g = bN
		h = br
		i = d
		goto a
	}
	bP = ei
	goto da
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
db:
	pX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pY = m.G33
	if pX != pY {
		goto d1
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if pZ != 1 {
		goto d2
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ej = bQ & 32
	gD = int32(uint32(bQ)>>2) & 7
	if gD == 1 {
		goto d3
	}
	if gD != 2 {
		goto d4
	}
	if ej == 0 {
		goto d5
	}
	if bQ&64 != 0 {
		goto d6
	}
	gE = 28
d7:
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(s+gE))))
	bR = p0
z:
	if bR == 46 {
		bS = gB
		goto s
	}
d2:
	bS = 0
	goto s
d1:
	gI = 0
	p8 = m.Env.PyObject_RichCompare(m, s, gC, int32(2))
	a = m.M
	gJ = Fn963(m, p8)
	a = m.M
	if gJ < gI {
		aZ = gA
		a0 = gI
		goto d
	}
	bS = gJ
	goto s
d4:
	if ej == 0 {
		goto d8
	}
	if bQ&64 != 0 {
		goto d9
	}
	gG = 28
ea:
	gH = s + gG
eb:
	p7 = *(*int32)(unsafe.Add(a, uint32(gH)))
	bR = p7
	goto z
d5:
	p4 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(p4))))
	bR = p5
	goto z
d3:
	if ej == 0 {
		goto ec
	}
	if bQ&64 != 0 {
		goto ed
	}
	gF = 28
ee:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+gF))))
	bR = p1
	goto z
d6:
	gE = 20
	goto d7
ec:
	p2 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(p2))))
	bR = p3
	goto z
ed:
	gF = 20
	goto ee
d8:
	p6 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	gH = p6
	goto eb
d9:
	gG = 20
	goto ea
dc:
	F = 0
	t = Fn948(m, c, F, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	hk = 1543
	if t == F {
		f = c
		g = F
		h = hk
		i = d
		goto a
	}
	hl = 1
	qB = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[2])))
	if t == hm {
		bY = hl
		goto A
	}
	qC = m.G5
	if t != qC {
		goto ef
	}
	bY = 0
A:
	hu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hu {
		goto bo
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hv
	if hv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bo:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hw
	if bY == hw {
		goto eg
	}
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hx
	hy = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[0])))
	er = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[12])))
	qQ = *(*int32)(unsafe.Add(a, uint32(er)+12))
	cZ = m.Env.X_PyDict_GetItem_KnownHash(m, qP, er, qQ)
	a = m.M
	if cZ == hx {
		goto eh
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hz {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hz + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cZ
	goto a8
dd:
	qc = m.Env.PyObject_GetAttr(m, e, gN)
	a = m.M
	x = qc
	goto de
df:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto ej
	}
	qf = m.G20
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.Env.PyErr_GivenExceptionMatches(m, gR, qg)
	a = m.M
	if qh == 0 {
		f = c
		g = V
		h = a1
		i = d
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ej:
	gS = Fn783(m, ek)
	a = m.M
	if gS == 0 {
		f = c
		g = V
		h = a1
		i = d
		goto a
	}
	ai = gS
	goto aZ
dg:
	ql = m.Env.PyObject_GetAttr(m, ai, gT)
	a = m.M
	W = ql
	goto dh
di:
	cW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	el = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < gX {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = gX + 1
ek:
	gY = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gY {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gY + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cW
	gZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gZ {
		goto bp
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g0
	if g0 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bp:
	g1 = 2
	bU = cW
	bt = el
	g2 = b + 136
	goto dj
dk:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	en = 0
	cY = m.Env.PyObject_VectorcallMethod(m, qv, b+136, int32(-2147483646), en)
	a = m.M
	if cY == en {
		aZ = a1
		a0 = en
		goto d
	}
	ha = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ha {
		goto t
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hb
	if hb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	goto t
a2:
	g9 = 0
	qt = m.Env.PyList_Append(m, x, X)
	a = m.M
	if qt < g9 {
		aZ = a1
		a0 = g9
		goto d
	}
	goto t
dm:
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi == 0 {
		goto bq
	}
	qy = m.G20
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = m.Env.PyErr_GivenExceptionMatches(m, hi, qz)
	a = m.M
	if qA != 0 {
		goto em
	}
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hj
	f = c
	g = hj
	h = 1539
	i = d
	goto a
bq:
	ep = Fn783(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ep
	if ep != 0 {
		aA = ep
		goto do
	}
	f = c
	g = V
	h = 1539
	i = d
	goto a
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bq
ef:
	qD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	qE = m.G33
	if qD != qE {
		goto en
	}
	qF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if qF != 1 {
		goto eo
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eq = bW & 32
	hn = int32(uint32(bW)>>2) & 7
	if hn == 1 {
		goto ep
	}
	if hn != 2 {
		goto eq
	}
	if eq == 0 {
		goto er
	}
	if bW&64 != 0 {
		goto es
	}
	ho = 28
et:
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(t+ho))))
	bX = qG
B:
	if bX == 92 {
		bY = hl
		goto A
	}
eo:
	bY = 0
	goto A
en:
	hs = 0
	qO = m.Env.PyObject_RichCompare(m, t, hm, int32(2))
	a = m.M
	ht = Fn963(m, qO)
	a = m.M
	if ht < hs {
		aZ = hk
		a0 = hs
		goto d
	}
	bY = ht
	goto A
eq:
	if eq == 0 {
		goto eu
	}
	if bW&64 != 0 {
		goto ev
	}
	hq = 28
ew:
	hr = t + hq
ex:
	qN = *(*int32)(unsafe.Add(a, uint32(hr)))
	bX = qN
	goto B
er:
	qK = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qL = int32(*(*uint16)(unsafe.Add(a, uint32(qK))))
	bX = qL
	goto B
ep:
	if eq == 0 {
		goto ey
	}
	if bW&64 != 0 {
		goto ez
	}
	hp = 28
eA:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(t+hp))))
	bX = qH
	goto B
es:
	ho = 20
	goto et
ey:
	qI = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI))))
	bX = qJ
	goto B
ez:
	hp = 20
	goto eA
eu:
	qM = *(*int32)(unsafe.Add(a, uint32(t)+28))
	hr = qM
	goto ex
ev:
	hq = 20
	goto ew
eg:
	if ga != 0 {
		hF = ef
		goto br
	}
	hD = 0
	hE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if hD <= hE {
		hF = hE
		goto br
	}
	cP = c
	cQ = 0
	cR = 1551
	cS = hD
	cT = d
	goto v
eh:
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto bs
	}
	qR = m.G20
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = m.Env.PyErr_GivenExceptionMatches(m, hA, qS)
	a = m.M
	if qT != 0 {
		goto eB
	}
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hB
	f = c
	g = hB
	h = 1544
	i = d
	goto a
bs:
	hC = Fn783(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hC
	if hC != 0 {
		goto a8
	}
	f = c
	g = F
	h = 1544
	i = d
	goto a
eB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
br:
	if hF == 0 {
		goto aq
	}
	aD = Fn948(m, e, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	c0 = 1551
	if aD == 0 {
		f = c
		g = F
		h = c0
		i = d
		goto a
	}
	qU = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[14])))
	qV = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(qV)+72))
	if hH == 0 {
		goto eC
	}
	qW = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, aD, hG)
	a = m.M
	G = qW
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	if G == 0 {
		f = c
		g = F
		h = c0
		i = d
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hI {
		goto bt
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hJ
	if hJ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	qY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[15])))
	qZ = m.G5
	if bZ != qZ {
		goto eE
	}
	q0 = m.G5
	if G != q0 {
		goto C
	}
	b0 = 0
D:
	hN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hN {
		goto bu
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hO
	if hO != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bu:
	if b0 == 0 {
		goto aq
	}
	ra = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[5])))
	rb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(rb)+72))
	if hQ == 0 {
		goto eF
	}
	rc = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, e, hP)
	a = m.M
	y = rc
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	a2 = 1552
	if y == 0 {
		f = c
		g = F
		h = a2
		i = d
		goto a
	}
	hR = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[0])))
	eu = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[6])))
	rf = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, re, eu, rf)
	a = m.M
	if b1 == 0 {
		goto eH
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hS {
		ak = b1
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hS + 1
	ak = b1
bv:
	rj = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[7])))
	rk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(rk)+72))
	if hW == 0 {
		goto eI
	}
	rl = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, ak, hV)
	a = m.M
	Y = rl
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	if Y != 0 {
		goto eK
	}
	hX = 0
	ae = c
	af = e
	N = hX
	O = F
	aB = a2
	P = hX
	Q = ak
	ag = d
	goto c
aq:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	ey = rx
eL:
	a3 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if a3 == 0 {
		goto eM
	}
	ry = m.G5
	if a3 != ry {
		goto eN
	}
eM:
	ik = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	if ik != 0 {
		ey = ik
		goto eL
	}
	ez = 0
	a4 = ez
	z = ez
	H = ez
eO:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = in
	io = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[0])))
	eB = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[16])))
	rB = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, rA, eB, rB)
	a = m.M
	if b3 == in {
		goto eP
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ip {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ip + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	aF = b3
eR:
	rF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	rG = m.G32
	if rF == rG {
		goto eS
	}
	b4 = aF
	iv = -2147483647
	bv = 0
	iw = ah
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bv
	v = Fn772(m, b4, iw, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v
	if bv == 0 {
		goto ar
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ix {
		goto ar
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iy
	if iy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iz {
		goto bw
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iA
	if iA != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bw:
	c6 = 0
	if v == c6 {
		eH = c6
		goto as
	}
	iB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	rH = m.G13
	if iB == rH {
		goto eU
	}
	rI = m.G11
	if iB != rI {
		goto eV
	}
	iC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iC != 2 {
		b5 = iC
		goto bx
	}
	iD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < iE {
		iF = iD
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = iE + 1
	rJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	iF = rJ
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c7
	eF = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < iG {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = iG + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eF
	eJ = c7
by:
	iM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iM {
		goto bz
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iN
	if iN != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	a5 = eJ
at:
	if d == 0 {
		goto au
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i0 {
		goto au
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i1
	if i1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto bA
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i3
	if i3 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bA:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i4
	if z == i4 {
		goto av
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i5 {
		goto av
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i6
	if i6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	if a4 == 0 {
		goto aw
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i7 {
		goto aw
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i8
	if i8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aw:
	eM = 0
	if H == eM {
		cH = eM
		cI = a5
		cJ = c8
		goto m
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i9 {
		cH = eM
		cI = a5
		cJ = c8
		goto m
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ja
	eN = 0
	if ja == eN {
		nq = eN
		nr = a5
		ns = c8
		goto bk
	}
	ax = c8
	bf = eN
	w = a5
	goto ak
eC:
	qX = m.Env.PyObject_GetAttr(m, aD, hG)
	a = m.M
	G = qX
	goto eD
eY:
	q9 = m.Env.PyUnicode_Equal(m, G, bZ)
	a = m.M
	b0 = base.B2i32(q9 == 0)
	goto D
C:
	aj = m.Env.PyObject_RichCompare(m, G, bZ, int32(3))
	a = m.M
	if aj == 0 {
		f = c
		g = F
		h = c0
		i = d
		goto a
	}
	q4 = m.G26
	if aj == q4 {
		goto bB
	}
	q5 = m.G14
	if aj == q5 {
		goto bB
	}
	q6 = m.G5
	if aj != q6 {
		goto eZ
	}
bB:
	q7 = m.G26
	et = base.B2i32(aj == q7)
e0:
	hK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hK {
		goto bC
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hL
	if hL != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bC:
	hM = 0
	if et < hM {
		aZ = c0
		a0 = hM
		goto d
	}
	b0 = et
	goto D
eE:
	es = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q1 = m.G25
	if es == q1 {
		goto C
	}
	q2 = m.G27
	if es != q2 {
		goto e1
	}
	if G != bZ {
		goto C
	}
	b0 = 0
	goto D
e1:
	q3 = m.G33
	if es != q3 {
		goto C
	}
	if G != bZ {
		goto eY
	}
	b0 = 0
	goto D
eZ:
	q8 = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	et = q8
	goto e0
eF:
	rd = m.Env.PyObject_GetAttr(m, e, hP)
	a = m.M
	y = rd
	goto eG
eH:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT == 0 {
		goto e2
	}
	rg = m.G20
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ri = m.Env.PyErr_GivenExceptionMatches(m, hT, rh)
	a = m.M
	if ri == 0 {
		f = c
		g = F
		h = a2
		i = d
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e2:
	hU = Fn783(m, eu)
	a = m.M
	if hU == 0 {
		f = c
		g = F
		h = a2
		i = d
		goto a
	}
	ak = hU
	goto bv
eI:
	rm = m.Env.PyObject_GetAttr(m, ak, hV)
	a = m.M
	Y = rm
	goto eJ
eK:
	hY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hY {
		goto bD
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hZ
	if hZ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bD:
	rn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ro = m.G32
	if rn == ro {
		goto e3
	}
	bu = 0
	b2 = Y
	h4 = -2147483647
	h5 = ah
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = rq
	Z = Fn772(m, b2, h5, h4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	if bu == 0 {
		goto ax
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h6 {
		goto ax
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h7
	if h7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ax:
	h8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h8 {
		goto bE
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = h9
	if h9 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bE:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ew
	if Z == ew {
		f = c
		g = ew
		h = a2
		i = d
		goto a
	}
	rr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rs = m.G11
	if rr != rs {
		goto e5
	}
	ia = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ia <= c2 {
		goto bF
	}
	if c2 <= ia>>1 {
		goto bF
	}
	ib = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ib {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ib + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c2 + 1
	rt = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(rt+c2<<2))) = Z
E:
	ig = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ig {
		goto bG
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ih
	if ih != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bG:
	ii = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ii {
		goto bH
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ij
	if ij != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto aq
e3:
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < h0 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = h0 + 1
e7:
	h1 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < h1 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = h1 + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h2 {
		goto bI
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h3
	if h3 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bI:
	bu = ev
	b2 = c1
	h4 = 2
	h5 = b + 136
	goto e4
e5:
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	ex = 0
	c3 = m.Env.PyObject_VectorcallMethod(m, rw, b+136, int32(-2147483646), ex)
	a = m.M
	if c3 == ex {
		f = c
		g = ex
		h = a2
		i = d
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < id {
		goto E
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ie
	if ie != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto E
bF:
	ic = 0
	ru = m.Env.PyList_Append(m, y, Z)
	a = m.M
	if ru < ic {
		f = c
		g = ic
		h = a2
		i = d
		goto a
	}
	goto E
eN:
	il = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < il {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = il + 1
e9:
	eA = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	im = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < im {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = im + 1
fa:
	rz = m.Env.PyException_GetTraceback(m, a3)
	a = m.M
	a4 = a3
	z = eA
	H = rz
	goto eO
eP:
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq == 0 {
		goto bJ
	}
	rC = m.G20
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = m.Env.PyErr_GivenExceptionMatches(m, iq, rD)
	a = m.M
	if rE != 0 {
		goto fb
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eC
	T = eC
	U = eC
	goto e
bJ:
	eD = Fn783(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eD
	eE = 0
	if eD == eE {
		T = eE
		U = eE
		goto e
	}
	aF = eD
	goto eR
fb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
eS:
	c4 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ir {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ir + 1
fc:
	is = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < is {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = is + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c5
	it = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < it {
		goto bK
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iu
	if iu != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bK:
	b4 = c5
	iv = 2
	bv = c4
	iw = b + 136
	goto eT
eV:
	iO = 0
	I = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if I == iO {
		T = iO
		U = c6
		goto e
	}
	iP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iP {
		goto bL
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iQ
	if iQ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bL:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eK
	rR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(rR)+112))
	al = m.T0[eL].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	if al == eK {
		iS = eK
		goto fe
	}
	iR = m.T0[eL].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iR
	if iR != 0 {
		goto ff
	}
	iS = 1
fe:
	iT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iT {
		goto bM
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iU
	if iU != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bM:
	iV = 0
	rS = Fn1035(m)
	a = m.M
	if rS != 0 {
		T = iV
		U = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iS
	iW = m.G1
	if al != 0 {
		goto fg
	}
	iX = 29040
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iW + iX
	rT = m.G34
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = m.Env.PyErr_Format(m, rU, iW+55460, b+96)
	a = m.M
	T = iV
	U = al
	goto e
fi:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b6
	iK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iK {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = iK + 1
fj:
	eI = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eI
	iL = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < iL {
		eJ = b6
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = iL + 1
	eJ = b6
	goto by
as:
	T = 0
	U = eH
	goto e
bx:
	if b5 < 3 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	rK = m.G1
	rL = m.G34
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	rN = m.Env.PyErr_Format(m, rM, rK+106415, b+64)
	a = m.M
	T = 0
	U = c6
	goto e
eU:
	iH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iH == 2 {
		goto fi
	}
	b5 = iH
	goto bx
fk:
	eG = 0
	if b5 < eG {
		eH = eG
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	iI = m.G1
	if b5 == 1 {
		goto fl
	}
	iJ = 29040
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iI + iJ
	rO = m.G34
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_Format(m, rP, iI+55460, b+80)
	a = m.M
	eH = eG
	goto as
fl:
	iJ = 106951
	goto fm
ff:
	rW = m.T0[eL].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	rX = Fn1038(m, rW, 2)
	a = m.M
	if 0 <= rX {
		goto fn
	}
	T = I
	U = al
	goto e
fg:
	iX = 106951
	goto fh
fn:
	iY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iY {
		a5 = al
		goto at
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iZ
	if iZ != 0 {
		a5 = al
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	a5 = al
	goto at
bm:
	if jd != 0 {
		goto fo
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[6])))
	aG = Fn769(m, rZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	da = 1563
	if aG == c9 {
		f = c
		g = c9
		h = da
		i = d
		goto a
	}
	r0 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[11])))
	r1 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if jf == 0 {
		goto fp
	}
	r2 = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, aG, je)
	a = m.M
	R = r2
fq:
	if R == 0 {
		f = c
		g = c9
		h = da
		i = d
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jg {
		goto bN
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jh
	if jh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bN:
	r4 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[18])))
	ji = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ji {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ji + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = db
	eO = 0
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[19])))
	b7 = m.Env.PyObject_VectorcallMethod(m, r6, b+136, int32(-2147483646), eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b7
	Fn746(m, db)
	a = m.M
	if b7 != 0 {
		goto fs
	}
	j = R
	k = eO
	l = 1564
	goto b
fo:
	ca = 0
	aH = Fn948(m, e, ca, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	df = 1565
	if aH == ca {
		f = c
		g = ca
		h = df
		i = d
		goto a
	}
	sh = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[14])))
	si = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(si)+72))
	if jx == 0 {
		goto ft
	}
	sj = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, aH, jw)
	a = m.M
	A = sj
fu:
	if A == 0 {
		f = c
		g = ca
		h = df
		i = d
		goto a
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jy {
		goto bO
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jz
	if jz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	sl = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[15])))
	sm = m.G5
	if cb != sm {
		goto fv
	}
	sn = m.G5
	if A != sn {
		goto F
	}
	cc = 1
G:
	jD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jD {
		goto bP
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jE
	if jE != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bP:
	if cc != 0 {
		goto bQ
	}
	bx = 0
	dg = 1566
	aI = Fn948(m, e, bx, bx)
	a = m.M
	if aI == bx {
		f = c
		g = bx
		h = dg
		i = d
		goto a
	}
	sx = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[14])))
	sy = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(sy)+72))
	if jG == 0 {
		goto fw
	}
	sz = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, aI, jF)
	a = m.M
	J = sz
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	if J == 0 {
		j = aI
		k = bx
		l = dg
		goto b
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jH {
		goto bR
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jI
	if jI != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bR:
	sB = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[20])))
	sC = m.G5
	if cd != sC {
		goto fy
	}
	sD = m.G5
	if J != sD {
		goto H
	}
	ce = 1
I:
	jM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jM {
		goto bS
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jN
	if jN != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bS:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eX
	if ce == eX {
		goto h
	}
	jO = m.Env.PyObject_Size(m, e)
	a = m.M
	if jO != -1 {
		goto fz
	}
	f = c
	g = eX
	h = 1567
	i = d
	goto a
fp:
	r3 = m.Env.PyObject_GetAttr(m, aG, je)
	a = m.M
	R = r3
	goto fq
fs:
	jj = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	r7 = m.G33
	if jj == r7 {
		goto fA
	}
	r8 = m.G5
	if b7 != r8 {
		jk = m.G1
		r9 = *(*int32)(unsafe.Add(a, uint32(jj)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = jk + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = r9
		sa = m.G16
		sb = *(*int32)(unsafe.Add(a, uint32(sa)))
		sc = m.Env.PyErr_Format(m, sb, jk+28805, b)
		a = m.M
		j = R
		k = eO
		l = 1564
		goto b
	}
fA:
	sd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	se = m.G32
	if sd == se {
		goto fB
	}
	dc = 0
	a6 = R
	dd = -2147483647
	de = ah
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dc
	sf = Fn772(m, a6, de, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn746(m, sg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	jp = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jp {
		goto bT
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = jq
	if jq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
bT:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < js {
		goto bU
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jt
	if jt != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bU:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b9 == 0 {
		f = c
		g = jr
		h = da
		i = d
		goto a
	}
	eS = 0
	Fn815(m, b9, eS, eS)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ju {
		goto bV
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jv
	if jv != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	f = c
	g = eS
	h = da
	i = d
	goto a
fB:
	bw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw
	b8 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jl {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = jl + 1
fC:
	jm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jm {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = jm + 1
fD:
	eP = 2
	eQ = b + 136
	jn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jn {
		dc = bw
		a6 = b8
		dd = eP
		de = eQ
		goto ay
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jo
	if jo != 0 {
		dc = bw
		a6 = b8
		dd = eP
		de = eQ
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	dc = bw
	a6 = b8
	dd = eP
	de = eQ
	goto ay
ft:
	sk = m.Env.PyObject_GetAttr(m, aH, jw)
	a = m.M
	A = sk
	goto fu
i:
	j = bA
	k = 0
	l = bB
	goto b
fE:
	sw = m.Env.PyUnicode_Equal(m, A, cb)
	a = m.M
	cc = base.B2i32(sw != 0)
	goto G
F:
	am = m.Env.PyObject_RichCompare(m, A, cb, int32(2))
	a = m.M
	if am == 0 {
		bA = A
		bB = df
		goto i
	}
	sr = m.G26
	if am == sr {
		goto bW
	}
	ss = m.G14
	if am == ss {
		goto bW
	}
	st = m.G5
	if am != st {
		goto fF
	}
bW:
	su = m.G26
	eU = base.B2i32(am == su)
fG:
	jA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jA {
		goto bX
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jB
	if jB != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bX:
	jC = 0
	if eU < jC {
		j = A
		k = jC
		l = df
		goto b
	}
	cc = eU
	goto G
fv:
	eT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	so = m.G25
	if eT == so {
		goto F
	}
	sp = m.G27
	if eT != sp {
		goto fH
	}
	if A != cb {
		goto F
	}
	cc = 1
	goto G
fH:
	sq = m.G33
	if eT != sq {
		goto F
	}
	if A != cb {
		goto fE
	}
	cc = 1
	goto G
fF:
	sv = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	eU = sv
	goto fG
bY:
	f = c
	g = 0
	h = lC
	i = d
	goto a
h:
	aK = Fn948(m, e, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	e5 = 0
	dp = 1571
	if aK == e5 {
		f = c
		g = e5
		h = dp
		i = d
		goto a
	}
	tr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[14])))
	ts = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(ts)+72))
	if kt == 0 {
		goto fI
	}
	tt = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, aK, ks)
	a = m.M
	C = tt
fJ:
	if C == 0 {
		f = c
		g = e5
		h = dp
		i = d
		goto a
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ku {
		goto bZ
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kv
	if kv != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	tv = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[15])))
	tw = m.G5
	if cj != tw {
		goto fK
	}
	tx = m.G5
	if C != tx {
		goto J
	}
	ck = 1
K:
	kz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kz {
		goto b0
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kA
	if kA != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b0:
	if ck != 0 {
		goto b1
	}
	dq = 0
	dr = 1572
	aL = Fn948(m, e, -1, 1)
	a = m.M
	if aL == dq {
		f = c
		g = dq
		h = dr
		i = d
		goto a
	}
	tH = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[14])))
	tI = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(tI)+72))
	if kC == 0 {
		goto fL
	}
	tJ = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, aL, kB)
	a = m.M
	K = tJ
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	if K == 0 {
		j = aL
		k = dq
		l = dr
		goto b
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kD {
		goto b2
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kE
	if kE != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
b2:
	tL = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[20])))
	tM = m.G5
	if cl != tM {
		goto fN
	}
	tN = m.G5
	if K != tN {
		goto L
	}
	cm = 1
M:
	kI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kI {
		goto b3
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kJ
	if kJ != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
b3:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn
	if cm == cn {
		goto j
	}
	kK = m.Env.PyObject_Size(m, e)
	a = m.M
	if kK != -1 {
		goto fO
	}
	f = c
	g = cn
	h = 1573
	i = d
	goto a
bQ:
	s3 = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[5])))
	s4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(s4)+72))
	if jZ == 0 {
		goto fP
	}
	s5 = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, e, jY)
	a = m.M
	o = s5
fQ:
	a7 = 1569
	if o == 0 {
		lC = a7
		goto bY
	}
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j0
	j1 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[0])))
	e0 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[6])))
	s8 = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, s7, e0, s8)
	a = m.M
	if ch == j0 {
		goto fR
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j2 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = j2 + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ch
	a8 = ch
fT:
	tc = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[7])))
	td = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(td)+72))
	if j6 == 0 {
		goto fU
	}
	te = m.T0[j6].(func(*base.Module, int32, int32) int32)(m, a8, j5)
	a = m.M
	ap = te
fV:
	if ap == 0 {
		bA = o
		bB = a7
		goto i
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < j7 {
		goto b4
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = j8
	if j8 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
b4:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j9
	tg = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	th = m.G32
	if tg == th {
		goto fW
	}
	dj = j9
	a9 = ap
	dk = -2147483647
	dl = ah
az:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	ti = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = tj
	tk = Fn772(m, a9, dl, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tk
	dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dm == 0 {
		goto aA
	}
	ke = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ke {
		goto aA
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = kf
	if kf != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
aA:
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kh {
		goto b5
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ki
	if ki != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b5:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aq == 0 {
		j = o
		k = kg
		l = a7
		goto b
	}
	tl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	tm = m.G11
	if tl != tm {
		goto fX
	}
	kj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if kj <= dn {
		goto b6
	}
	if dn <= kj>>1 {
		goto b6
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kk {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = kk + 1
fY:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dn + 1
	tn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(tn+dn<<2))) = aq
N:
	ko = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ko {
		goto b7
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kp
	if kp != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b7:
	kq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kq {
		goto h
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kr
	if kr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto h
fw:
	sA = m.Env.PyObject_GetAttr(m, aI, jF)
	a = m.M
	J = sA
	goto fx
fZ:
	sM = m.Env.PyUnicode_Equal(m, J, cd)
	a = m.M
	ce = base.B2i32(sM != 0)
	goto I
H:
	an = m.Env.PyObject_RichCompare(m, J, cd, int32(2))
	a = m.M
	if an == 0 {
		f = c
		g = bx
		h = dg
		i = d
		goto a
	}
	sH = m.G26
	if an == sH {
		goto b8
	}
	sI = m.G14
	if an == sI {
		goto b8
	}
	sJ = m.G5
	if an != sJ {
		goto f0
	}
b8:
	sK = m.G26
	eW = base.B2i32(an == sK)
f1:
	jJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jJ {
		goto b9
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jK
	if jK != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b9:
	jL = 0
	if eW < jL {
		f = c
		g = jL
		h = dg
		i = d
		goto a
	}
	ce = eW
	goto I
fy:
	eV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	sE = m.G25
	if eV == sE {
		goto H
	}
	sF = m.G27
	if eV != sF {
		goto f2
	}
	if J != cd {
		goto H
	}
	ce = 1
	goto I
f2:
	sG = m.G33
	if eV != sG {
		goto H
	}
	if J != cd {
		goto fZ
	}
	ce = 1
	goto I
f0:
	sL = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	eW = sL
	goto f1
fz:
	if jO < 2 {
		goto h
	}
	dh = 0
	aJ = Fn948(m, e, 1, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	di = 1568
	if aJ == dh {
		f = c
		g = dh
		h = di
		i = d
		goto a
	}
	sN = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[14])))
	sO = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(sO)+72))
	if jQ == 0 {
		goto f3
	}
	sP = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, aJ, jP)
	a = m.M
	B = sP
f4:
	if B == 0 {
		f = c
		g = dh
		h = di
		i = d
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jR {
		goto ca
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jS
	if jS != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	sR = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[15])))
	sS = m.G5
	if cf != sS {
		goto f5
	}
	sT = m.G5
	if B != sT {
		goto O
	}
	cg = 1
P:
	jW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jW {
		goto cb
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jX
	if jX != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cb:
	if cg == 0 {
		goto h
	}
	goto bQ
f3:
	sQ = m.Env.PyObject_GetAttr(m, aJ, jP)
	a = m.M
	B = sQ
	goto f4
f6:
	s2 = m.Env.PyUnicode_Equal(m, B, cf)
	a = m.M
	cg = base.B2i32(s2 != 0)
	goto P
O:
	ao = m.Env.PyObject_RichCompare(m, B, cf, int32(2))
	a = m.M
	if ao == 0 {
		bA = B
		bB = di
		goto i
	}
	sX = m.G26
	if ao == sX {
		goto cc
	}
	sY = m.G14
	if ao == sY {
		goto cc
	}
	sZ = m.G5
	if ao != sZ {
		goto f7
	}
cc:
	s0 = m.G26
	eZ = base.B2i32(ao == s0)
f8:
	jT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jT {
		goto cd
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jU
	if jU != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cd:
	jV = 0
	if eZ < jV {
		j = B
		k = jV
		l = di
		goto b
	}
	cg = eZ
	goto P
f5:
	eY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	sU = m.G25
	if eY == sU {
		goto O
	}
	sV = m.G27
	if eY != sV {
		goto f9
	}
	if B != cf {
		goto O
	}
	cg = 1
	goto P
f9:
	sW = m.G33
	if eY != sW {
		goto O
	}
	if B != cf {
		goto f6
	}
	cg = 1
	goto P
f7:
	s1 = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	eZ = s1
	goto f8
fP:
	s6 = m.Env.PyObject_GetAttr(m, e, jY)
	a = m.M
	o = s6
	goto fQ
fR:
	j3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j3 == 0 {
		goto ce
	}
	s9 = m.G20
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.Env.PyErr_GivenExceptionMatches(m, j3, ta)
	a = m.M
	if tb != 0 {
		goto ga
	}
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j4
	j = o
	k = j4
	l = a7
	goto b
ce:
	e1 = Fn783(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e1
	if e1 == 0 {
		bA = o
		bB = a7
		goto i
	}
	a8 = e1
	goto fT
ga:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ce
fU:
	tf = m.Env.PyObject_GetAttr(m, a8, j5)
	a = m.M
	ap = tf
	goto fV
fW:
	by = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	ci = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ka {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ka + 1
gb:
	kb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kb {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = kb + 1
gc:
	e2 = 2
	e3 = b + 136
	kc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kc {
		dj = by
		a9 = ci
		dk = e2
		dl = e3
		goto az
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kd
	if kd != 0 {
		dj = by
		a9 = ci
		dk = e2
		dl = e3
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	dj = by
	a9 = ci
	dk = e2
	dl = e3
	goto az
fX:
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	e4 = 0
	do = m.Env.PyObject_VectorcallMethod(m, tq, b+136, int32(-2147483646), e4)
	a = m.M
	if do == e4 {
		j = o
		k = e4
		l = a7
		goto b
	}
	km = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < km {
		goto N
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = kn
	if kn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto N
b6:
	kl = 0
	to = m.Env.PyList_Append(m, o, aq)
	a = m.M
	if to < kl {
		j = o
		k = kl
		l = a7
		goto b
	}
	goto N
fI:
	tu = m.Env.PyObject_GetAttr(m, aK, ks)
	a = m.M
	C = tu
	goto fJ
gd:
	tG = m.Env.PyUnicode_Equal(m, C, cj)
	a = m.M
	ck = base.B2i32(tG != 0)
	goto K
J:
	ar = m.Env.PyObject_RichCompare(m, C, cj, int32(2))
	a = m.M
	if ar == 0 {
		bA = C
		bB = dp
		goto i
	}
	tB = m.G26
	if ar == tB {
		goto cf
	}
	tC = m.G14
	if ar == tC {
		goto cf
	}
	tD = m.G5
	if ar != tD {
		goto ge
	}
cf:
	tE = m.G26
	e7 = base.B2i32(ar == tE)
gf:
	kw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kw {
		goto cg
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kx
	if kx != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cg:
	ky = 0
	if e7 < ky {
		j = C
		k = ky
		l = dp
		goto b
	}
	ck = e7
	goto K
fK:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ty = m.G25
	if e6 == ty {
		goto J
	}
	tz = m.G27
	if e6 != tz {
		goto gg
	}
	if C != cj {
		goto J
	}
	ck = 1
	goto K
gg:
	tA = m.G33
	if e6 != tA {
		goto J
	}
	if C != cj {
		goto gd
	}
	ck = 1
	goto K
ge:
	tF = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	e7 = tF
	goto gf
j:
	uA = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[5])))
	uB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if ln == 0 {
		goto gh
	}
	uC = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, e, lm)
	a = m.M
	S = uC
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	lo = 1577
	if S == 0 {
		lC = lo
		goto bY
	}
	uE = m.G26
	if S == uE {
		goto ch
	}
	uF = m.G14
	if S == uF {
		goto ch
	}
	uG = m.G5
	if S != uG {
		goto gj
	}
ch:
	uH = m.G26
	lr = base.B2i32(S == uH)
gk:
	ls = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ls {
		goto ci
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = lt
	if lt != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ci:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fi
	if lr == fi {
		goto cj
	}
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[22])))
	lw = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[14])))
	uI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(uI)+76))
	if lx == 0 {
		goto gl
	}
	uJ = m.T0[lx].(func(*base.Module, int32, int32, int32) int32)(m, e, lw, lv)
	a = m.M
	ly = uJ
gm:
	lz = 0
	if lz <= ly {
		goto cj
	}
	f = c
	g = lz
	h = 1578
	i = d
	goto a
b1:
	ud = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[5])))
	ue = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(ue)+72))
	if kV == 0 {
		goto gn
	}
	uf = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, e, kU)
	a = m.M
	p = uf
gp:
	dt = 0
	ba = 1575
	if p == dt {
		f = c
		g = dt
		h = ba
		i = d
		goto a
	}
	kW = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[0])))
	fc = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[6])))
	ui = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, uh, fc, ui)
	a = m.M
	if cq == 0 {
		goto gq
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kX {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kX + 1
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cq
	bb = cq
gs:
	um = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[7])))
	un = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(un)+72))
	if k1 == 0 {
		goto gt
	}
	uo = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, bb, k0)
	a = m.M
	aa = uo
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	if aa == 0 {
		j = p
		k = dt
		l = ba
		goto b
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k2 {
		goto ck
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k3
	if k3 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ck:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k4
	uq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ur = m.G32
	if uq == ur {
		goto gv
	}
	aN = k4
	du = -2147483647
	bc = aa
	dv = ah
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ut
	ab = Fn772(m, bc, dv, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	if aN == 0 {
		goto aC
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < k9 {
		goto aC
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = la
	if la != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aC:
	lb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lb {
		goto cl
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lc
	if lc != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cl:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fg
	if ab == fg {
		j = p
		k = fg
		l = ba
		goto b
	}
	uu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	uv = m.G11
	if uu != uv {
		goto gw
	}
	ld = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ld <= dw {
		goto cm
	}
	if dw <= ld>>1 {
		goto cm
	}
	le = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < le {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = le + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dw + 1
	uw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(uw+dw<<2))) = ab
Q:
	li = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < li {
		goto cn
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lj
	if lj != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cn:
	lk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lk {
		goto j
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ll
	if ll != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto j
fL:
	tK = m.Env.PyObject_GetAttr(m, aL, kB)
	a = m.M
	K = tK
	goto fM
gy:
	tW = m.Env.PyUnicode_Equal(m, K, cl)
	a = m.M
	cm = base.B2i32(tW != 0)
	goto M
L:
	as = m.Env.PyObject_RichCompare(m, K, cl, int32(2))
	a = m.M
	if as == 0 {
		f = c
		g = dq
		h = dr
		i = d
		goto a
	}
	tR = m.G26
	if as == tR {
		goto co
	}
	tS = m.G14
	if as == tS {
		goto co
	}
	tT = m.G5
	if as != tT {
		goto gz
	}
co:
	tU = m.G26
	e9 = base.B2i32(as == tU)
gA:
	kF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kF {
		goto cp
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kG
	if kG != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cp:
	kH = 0
	if e9 < kH {
		f = c
		g = kH
		h = dr
		i = d
		goto a
	}
	cm = e9
	goto M
fN:
	e8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	tO = m.G25
	if e8 == tO {
		goto L
	}
	tP = m.G27
	if e8 != tP {
		goto gB
	}
	if K != cl {
		goto L
	}
	cm = 1
	goto M
gB:
	tQ = m.G33
	if e8 != tQ {
		goto L
	}
	if K != cl {
		goto gy
	}
	cm = 1
	goto M
gz:
	tV = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	e9 = tV
	goto gA
fO:
	if kK < 2 {
		goto j
	}
	aM = Fn948(m, e, -2, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	ds = 1574
	if aM == 0 {
		f = c
		g = cn
		h = ds
		i = d
		goto a
	}
	tX = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[14])))
	tY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(tY)+72))
	if kM == 0 {
		goto gC
	}
	tZ = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, aM, kL)
	a = m.M
	D = tZ
gD:
	if D == 0 {
		f = c
		g = cn
		h = ds
		i = d
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kN {
		goto cq
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kO
	if kO != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	t1 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[15])))
	t2 = m.G5
	if co != t2 {
		goto gE
	}
	t3 = m.G5
	if D != t3 {
		goto R
	}
	cp = 1
S:
	kS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kS {
		goto cr
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kT
	if kT != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cr:
	if cp == 0 {
		goto j
	}
	goto b1
gC:
	t0 = m.Env.PyObject_GetAttr(m, aM, kL)
	a = m.M
	D = t0
	goto gD
gF:
	uc = m.Env.PyUnicode_Equal(m, D, co)
	a = m.M
	cp = base.B2i32(uc != 0)
	goto S
R:
	at = m.Env.PyObject_RichCompare(m, D, co, int32(2))
	a = m.M
	if at == 0 {
		bA = D
		bB = ds
		goto i
	}
	t7 = m.G26
	if at == t7 {
		goto cs
	}
	t8 = m.G14
	if at == t8 {
		goto cs
	}
	t9 = m.G5
	if at != t9 {
		goto gG
	}
cs:
	ua = m.G26
	fb = base.B2i32(at == ua)
gH:
	kP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kP {
		goto ct
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kQ
	if kQ != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ct:
	kR = 0
	if fb < kR {
		j = D
		k = kR
		l = ds
		goto b
	}
	cp = fb
	goto S
gE:
	fa = *(*int32)(unsafe.Add(a, uint32(D)+4))
	t4 = m.G25
	if fa == t4 {
		goto R
	}
	t5 = m.G27
	if fa != t5 {
		goto gI
	}
	if D != co {
		goto R
	}
	cp = 1
	goto S
gI:
	t6 = m.G33
	if fa != t6 {
		goto R
	}
	if D != co {
		goto gF
	}
	cp = 1
	goto S
gG:
	ub = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	fb = ub
	goto gH
gn:
	ug = m.Env.PyObject_GetAttr(m, e, kU)
	a = m.M
	p = ug
	goto gp
gq:
	kY = m.Env.PyErr_Occurred(m)
	a = m.M
	if kY == 0 {
		goto cu
	}
	uj = m.G20
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	ul = m.Env.PyErr_GivenExceptionMatches(m, kY, uk)
	a = m.M
	if ul != 0 {
		goto gJ
	}
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kZ
	j = p
	k = kZ
	l = ba
	goto b
cu:
	fd = Fn783(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fd
	if fd == 0 {
		j = p
		k = dt
		l = ba
		goto b
	}
	bb = fd
	goto gs
gJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cu
gt:
	up = m.Env.PyObject_GetAttr(m, bb, k0)
	a = m.M
	aa = up
	goto gu
gv:
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k5 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = k5 + 1
gK:
	k6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < k6 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = k6 + 1
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	fe = 2
	ff = b + 136
	k7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < k7 {
		aN = cr
		du = fe
		bc = bz
		dv = ff
		goto aB
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = k8
	if k8 != 0 {
		aN = cr
		du = fe
		bc = bz
		dv = ff
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	aN = cr
	du = fe
	bc = bz
	dv = ff
	goto aB
gw:
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	fh = 0
	dx = m.Env.PyObject_VectorcallMethod(m, uz, b+136, int32(-2147483646), fh)
	a = m.M
	if dx == fh {
		j = p
		k = fh
		l = ba
		goto b
	}
	lg = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lg {
		goto Q
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lh
	if lh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	goto Q
cm:
	lf = 0
	ux = m.Env.PyList_Append(m, p, ab)
	a = m.M
	if ux < lf {
		j = p
		k = lf
		l = ba
		goto b
	}
	goto Q
gh:
	uD = m.Env.PyObject_GetAttr(m, e, lm)
	a = m.M
	S = uD
	goto gi
gj:
	lp = 0
	lq = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if lq < lp {
		f = c
		g = lp
		h = lo
		i = d
		goto a
	}
	lr = lq
	goto gk
cj:
	dy = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dy
	if dy != 0 {
		goto gM
	}
	cP = c
	cQ = 0
	cR = 1579
	cS = fi
	cT = d
	goto v
gl:
	uK = m.Env.PyObject_SetAttr(m, e, lw, lv)
	a = m.M
	ly = uK
	goto gm
gM:
	lA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lA {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lA + 1
gN:
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = e
	lB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lB {
		fj = dy
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lB + 1
	uL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fj = uL
gO:
	*(*int32)(unsafe.Add(a, uint32(fj)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	d5 = c
	d6 = e
	d7 = fj
	d8 = d
	goto c3
dH:
	bC = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	lM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lM {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = lM + 1
gP:
	bD = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	if bD == 0 {
		au = 0
		q = bC
		goto ap
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lN {
		au = bD
		q = bC
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = lN + 1
	au = bD
	q = bC
	goto ap
dI:
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ == 0 {
		goto gQ
	}
	uO = m.G20
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = m.Env.PyErr_GivenExceptionMatches(m, lQ, uP)
	a = m.M
	if uQ == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gQ:
	lR = Fn783(m, fl)
	a = m.M
	if lR == 0 {
		goto bd
	}
	av = lR
	goto bl
dJ:
	uU = m.Env.PyObject_GetAttr(m, av, lS)
	a = m.M
	u = uU
	goto dK
n:
	if d == 0 {
		goto aD
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m6 {
		goto aD
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m7
	if m7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	m8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m8 {
		goto cv
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m9
	if m9 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cv:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dI == 0 {
		goto aE
	}
	na = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < na {
		goto aE
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = nb
	if nb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
aE:
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nc
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dJ == nc {
		goto aF
	}
	nd = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nd {
		goto aF
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ne
	if ne != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aF:
	nf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nf
	dK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dK == nf {
		goto aG
	}
	ng = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ng {
		goto aG
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nh
	if nh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
aG:
	ni = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	dL = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = a4
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nj
	if dL == nj {
		goto aH
	}
	nk = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nk {
		goto aH
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nl
	if nl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
aH:
	if z == 0 {
		goto aI
	}
	nm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nm {
		goto aI
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nn
	if nn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	if H == 0 {
		cH = E
		cI = aR
		cJ = aS
		goto m
	}
	no = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < no {
		cH = E
		cI = aR
		cJ = aS
		goto m
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = np
	if np != 0 {
		ax = aS
		bf = E
		w = aR
		goto ak
	}
	nq = E
	nr = aR
	ns = aS
	goto bk
cw:
	m.Env.X_Py_Dealloc(m, m3)
	a = m.M
	aR = m4
	aS = m5
	goto n
gR:
	mY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mY {
		goto cx
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mZ
	if mZ != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cx:
	vA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(vA)+112))
	aQ = m.T0[fG].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if aQ != 0 {
		goto gS
	}
	nz = 0
	goto bh
dL:
	lU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lU {
		goto cy
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lV
	if lV != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cy:
	if q == u {
		dC = 1
		goto aJ
	}
	uV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+84))
	if -1 < uW {
		goto aK
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if uX&64 == 0 {
		goto aK
	}
	uY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(uY)+84))
	if -1 < lW {
		goto cz
	}
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if uZ&64 == 0 {
		goto cz
	}
	lX = 1
	if q == u {
		ct = lX
		goto o
	}
	fm = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if fm == 0 {
		goto gT
	}
	lY = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	if 1 <= lY {
		goto gU
	}
	l3 = 0
gV:
	dC = l3
aJ:
	mb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < mb {
		goto cA
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = mc
	if mc != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cA:
	if aO == 0 {
		goto cB
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if u8 == au {
		goto cB
	}
	u9 = m.Env.PyException_SetTraceback(m, aO, au)
	a = m.M
cB:
	dD = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = aO
	if dD == 0 {
		goto aL
	}
	md = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < md {
		goto aL
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = me
	if me != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aL:
	if q == 0 {
		goto aM
	}
	mf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mf {
		goto aM
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mg
	if mg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	if au == 0 {
		goto aN
	}
	mh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mh {
		goto aN
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mi
	if mi != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aN:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dE
	if dC != 0 {
		goto gW
	}
	bg = dE
	bh = 1555
	bi = 0
	goto g
aK:
	u7 = m.Env.PyErr_GivenExceptionMatches(m, q, u)
	a = m.M
	dC = u7
	goto aJ
cz:
	if lW&67108864 == 0 {
		goto aK
	}
	fq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= fq {
		goto gX
	}
	fw = 0
cC:
	dC = fw
	goto aJ
o:
	l3 = ct
	goto gV
gT:
	fp = q
gY:
	if fp == 0 {
		goto gZ
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(fp)+128))
	if l2 != u {
		fp = l2
		goto gY
	}
	ct = lX
	goto o
gU:
	fn = fm + 16
	fo = lY + -1
g0:
	lZ = *(*int32)(unsafe.Add(a, uint32(fn)))
	l1 = base.B2i32(lZ == u)
	if lZ == u {
		ct = l1
		goto o
	}
	if fo != 0 {
		fn = fn + 4
		fo = fo + -1
		goto g0
	}
	ct = l1
	goto o
gZ:
	u0 = m.G23
	ct = base.B2i32(u == u0)
	goto o
gX:
	fr = u + 16
	l4 = fq
g1:
	u1 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if q == u1 {
		goto g2
	}
	l5 = l4 + -1
	if l5 != 0 {
		fr = fr + 4
		l4 = l5
		goto g1
	}
	fs = 0
g3:
	bE = *(*int32)(unsafe.Add(a, uint32(u+16+fs<<2)))
	u2 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+84))
	if -1 < u3 {
		goto p
	}
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if u4&64 == 0 {
		goto p
	}
	dB = 1
	if q == bE {
		cu = dB
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ft == 0 {
		goto g4
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if l6 < 1 {
		goto p
	}
	fu = ft + 16
	l7 = l6
g5:
	u5 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if u5 == bE {
		cu = dB
		goto q
	}
	l8 = l7 + -1
	if l8 == 0 {
		goto p
	}
	fu = fu + 4
	l7 = l8
	goto g5
g2:
	fw = 1
	goto cC
q:
	fw = cu
	goto cC
g6:
	cu = 0
	goto q
p:
	ma = fs + 1
	if ma != fq {
		fs = ma
		goto g3
	}
	goto g6
g4:
	fv = q
g7:
	if fv == 0 {
		goto g8
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(fv)+128))
	if l9 != bE {
		fv = l9
		goto g7
	}
	cu = dB
	goto q
g8:
	u6 = m.G23
	if bE == u6 {
		cu = dB
		goto q
	}
	goto p
gW:
	mj = m.G1
	Fn780(m, mj+8687, 1555, mj+2244)
	a = m.M
	Fn941(m, aE, b+152, b+156, b+148)
	a = m.M
	cv = 0
	fx = 1558
	bd = Fn948(m, c, cv, cv)
	a = m.M
	if bd == cv {
		nH = cv
		nI = fx
		goto be
	}
	mk = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[0])))
	fy = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[24])))
	vb = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, va, fy, vb)
	a = m.M
	if cw == 0 {
		goto g9
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ml {
		be = cw
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ml + 1
	be = cw
cD:
	mo = 0
	mp = m.Env.PySequence_Contains(m, be, bd)
	a = m.M
	if mo <= mp {
		goto ha
	}
	aT = be
	aU = mo
	aV = fx
	aW = 0
	aX = bd
	goto l
g9:
	mm = m.Env.PyErr_Occurred(m)
	a = m.M
	if mm == 0 {
		goto hb
	}
	vc = m.G20
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	ve = m.Env.PyErr_GivenExceptionMatches(m, mm, vd)
	a = m.M
	if ve == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hb:
	mn = Fn783(m, fy)
	a = m.M
	if mn == 0 {
		goto bf
	}
	be = mn
	goto cD
ha:
	mq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mq {
		goto cE
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mr
	if mr != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cE:
	ms = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ms {
		goto cF
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = mt
	if mt != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cF:
	if mp == 0 {
		vf = m.Env.PyThreadState_Get(m)
		a = m.M
		vg = *(*int32)(unsafe.Add(a, uint32(b)+152))
		vh = *(*int32)(unsafe.Add(a, uint32(b)+156))
		vi = *(*int32)(unsafe.Add(a, uint32(b)+148))
		Fn805(m, vf, vg, vh, vi)
		a = m.M
		cx = 0
		*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = cx
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = cx
		bg = cx
		bh = 1559
		bi = cx
		goto g
	}
	mu = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[0])))
	fz = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[25])))
	vk = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, vj, fz, vk)
	a = m.M
	if cy == 0 {
		goto hc
	}
	mv = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < mv {
		aw = cy
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = mv + 1
	aw = cy
cG:
	vo = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	vp = m.G32
	if vo == vp {
		goto hd
	}
	mC = -2147483647
	cz = aw
	bF = 0
	mD = ah
he:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
	n = Fn772(m, cz, mD, mC)
	a = m.M
	if bF == 0 {
		goto aO
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mE {
		goto aO
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = mF
	if mF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aO:
	mG = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mG {
		goto cH
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mH
	if mH != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cH:
	dF = 0
	aP = 1560
	if n == dF {
		nH = dF
		nI = aP
		goto be
	}
	mI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vq = m.G13
	if mI == vq {
		goto hf
	}
	vr = m.G11
	if mI != vr {
		goto hg
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mJ != 2 {
		cA = mJ
		goto cI
	}
	mK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(mK)))
	mL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < mL {
		mM = mK
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = mL + 1
	vs = *(*int32)(unsafe.Add(a, uint32(n)+12))
	mM = vs
hh:
	fC = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(fC)))
	if mN <= 1073741823 {
		mT = mN
		mU = dG
		fF = fC
		goto cJ
	}
	cB = dG
	cC = fC
cK:
	mV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mV {
		aR = cB
		aS = cC
		goto n
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mW
	if mW == 0 {
		m3 = n
		m4 = cB
		m5 = cC
		goto cw
	}
	aR = cB
	aS = cC
	goto n
hc:
	mw = m.Env.PyErr_Occurred(m)
	a = m.M
	if mw == 0 {
		goto hi
	}
	vl = m.G20
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	vn = m.Env.PyErr_GivenExceptionMatches(m, mw, vm)
	a = m.M
	if vn == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hi:
	mx = Fn783(m, fz)
	a = m.M
	if mx == 0 {
		goto bg
	}
	aw = mx
	goto cG
hd:
	fA = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	my = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < my {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = my + 1
hj:
	mz = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < mz {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = mz + 1
hk:
	mA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mA {
		goto cL
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mB
	if mB != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cL:
	mC = 2
	cz = fA
	bF = fB
	mD = b + 136
	goto he
hg:
	L = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if L != 0 {
		goto gR
	}
	cD = n
	cE = dF
	cF = aP
	goto x
cJ:
	*(*int32)(unsafe.Add(a, uint32(fF))) = mT + 1
	cB = mU
	cC = fF
	goto cK
hl:
	dH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	mR = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < mR {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = mR + 1
hm:
	fE = *(*int32)(unsafe.Add(a, uint32(n)+20))
	mS = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741824 <= mS {
		cB = dH
		cC = fE
		goto cK
	}
	mT = mS
	mU = dH
	fF = fE
	goto cJ
cI:
	if cA < 3 {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	vt = m.G1
	vu = m.G34
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	vw = m.Env.PyErr_Format(m, vv, vt+106415, b+16)
	a = m.M
	cD = n
	cE = dF
	cF = aP
	goto x
hf:
	mO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mO == 2 {
		goto hl
	}
	cA = mO
	goto cI
hn:
	fD = 0
	if cA < fD {
		cD = n
		cE = fD
		cF = aP
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	mP = m.G1
	if cA == 1 {
		goto ho
	}
	mQ = 29040
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mP + mQ
	vx = m.G34
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	vz = m.Env.PyErr_Format(m, vy, mP+55460, b+32)
	a = m.M
	cD = n
	cE = fD
	cF = aP
	goto x
ho:
	mQ = 106951
	goto hp
gS:
	cG = m.T0[fG].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if cG == 0 {
		nz = 1
		goto bh
	}
	m0 = 0
	vB = m.T0[fG].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	vC = Fn1038(m, vB, 2)
	a = m.M
	if !(m0 <= vC) {
		aT = m0
		aU = L
		aV = aP
		aW = aQ
		aX = cG
		goto l
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < m1 {
		aR = aQ
		aS = cG
		goto n
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = m2
	if m2 != 0 {
		aR = aQ
		aS = cG
		goto n
	}
	m3 = L
	m4 = aQ
	m5 = cG
	goto cw
dF:
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	nw = 0
	dN = m.Env.PyObject_VectorcallMethod(m, vI, b+136, int32(-2147483646), nw)
	a = m.M
	if dN != 0 {
		goto hq
	}
	f = ax
	g = nw
	h = 1561
	i = w
	goto a
bj:
	nv = 0
	vG = m.Env.PyList_Append(m, e, w)
	a = m.M
	if nv <= vG {
		c = ax
		E = bf
		d = w
		goto f
	}
	f = ax
	g = nv
	h = 1561
	i = w
	goto a
hq:
	nx = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nx {
		c = ax
		E = bf
		d = w
		goto f
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ny
	if ny != 0 {
		c = ax
		E = bf
		d = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	c = ax
	E = bf
	d = w
	goto f
dD:
	nE = 106951
	goto dE
dx:
	dR = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nS {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = nS + 1
hr:
	nT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < nT {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = nT + 1
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dS
	nU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nU {
		goto cM
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nV
	if nV != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cM:
	nW = 3
	bG = dR
	cL = dS
	nX = b + 136
	goto dy
dz:
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	fH = 0
	dU = m.Env.PyObject_VectorcallMethod(m, vX, b+136, int32(-2147483646), fH)
	a = m.M
	if dU == fH {
		aZ = dQ
		a0 = fH
		goto d
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < n7 {
		goto w
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = n8
	if n8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	goto w
bb:
	n6 = 0
	vV = m.Env.PyList_Append(m, e, ac)
	a = m.M
	if vV < n6 {
		aZ = dQ
		a0 = n6
		goto d
	}
	goto w
dC:
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[26])))
	dV = m.T0[oe].(func(*base.Module, int32, int32) int32)(m, c, v4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dV
	if dV == 0 {
		f = c
		g = bk
		h = 1546
		i = d
		goto a
	}
	og = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < og {
		goto cN
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oh
	if oh != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cN:
	v5 = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[5])))
	v6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(v6)+72))
	if oj == 0 {
		goto ht
	}
	v7 = m.T0[oj].(func(*base.Module, int32, int32) int32)(m, e, oi)
	a = m.M
	fI = v7
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fI
	if fI == 0 {
		bn = bk
		goto k
	}
	ok = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[0])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[6])))
	wa = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, v9, fJ, wa)
	a = m.M
	if cM == 0 {
		goto hv
	}
	ol = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ol {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ol + 1
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cM
	bl = cM
hx:
	we = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[7])))
	wf = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	op = *(*int32)(unsafe.Add(a, uint32(wf)+72))
	if op == 0 {
		goto hy
	}
	wg = m.T0[op].(func(*base.Module, int32, int32) int32)(m, bl, oo)
	a = m.M
	ay = wg
hz:
	if ay == 0 {
		bn = bk
		goto k
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oq {
		goto cO
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = or
	if or != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cO:
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = os
	wi = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	wj = m.G32
	if wi == wj {
		goto hA
	}
	aY = os
	bm = ay
	dW = -2147483647
	dX = ah
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	wk = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wl
	wm = Fn772(m, bm, dX, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wm
	if aY == 0 {
		goto aQ
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ox {
		goto aQ
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oy
	if oy != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aQ:
	oz = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oz {
		goto cP
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oA
	if oA != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cP:
	az = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if az != 0 {
		goto hB
	}
	bn = 0
k:
	fO = 0
	ae = dV
	af = e
	N = fO
	O = bn
	aB = 1547
	P = fO
	Q = fO
	ag = d
	goto c
ht:
	v8 = m.Env.PyObject_GetAttr(m, e, oi)
	a = m.M
	fI = v8
	goto hu
hv:
	om = m.Env.PyErr_Occurred(m)
	a = m.M
	if om == 0 {
		goto cQ
	}
	wb = m.G20
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	wd = m.Env.PyErr_GivenExceptionMatches(m, om, wc)
	a = m.M
	if wd != 0 {
		goto hC
	}
	on = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = on
	bn = on
	goto k
cQ:
	fK = Fn783(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fK
	if fK == 0 {
		bn = bk
		goto k
	}
	bl = fK
	goto hx
hC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cQ
hy:
	wh = m.Env.PyObject_GetAttr(m, bl, oo)
	a = m.M
	ay = wh
	goto hz
hA:
	cN = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ot = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ot {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ot + 1
hD:
	ou = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ou {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ou + 1
hE:
	fL = 2
	fM = b + 136
	ov = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ov {
		aY = cO
		bm = cN
		dW = fL
		dX = fM
		goto aP
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ow
	if ow != 0 {
		aY = cO
		bm = cN
		dW = fL
		dX = fM
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aY = cO
	bm = cN
	dW = fL
	dX = fM
	goto aP
hB:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+156))
	wn = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	wo = m.G11
	if wn != wo {
		goto hF
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if oB <= dY {
		goto cR
	}
	if dY <= oB>>1 {
		goto cR
	}
	oC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oC {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = oC + 1
hG:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dY + 1
	wp = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(wp+dY<<2))) = az
T:
	oG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < oG {
		goto cS
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = oH
	if oH != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	oI = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oI {
		goto cT
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = oJ
	if oJ != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cT:
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oK
	c = dV
	E = oK
	goto f
hF:
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	fN = 0
	dZ = m.Env.PyObject_VectorcallMethod(m, ws, b+136, int32(-2147483646), fN)
	a = m.M
	if dZ == fN {
		bn = fN
		goto k
	}
	oE = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < oE {
		goto T
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = oF
	if oF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	goto T
cR:
	oD = 0
	wq = m.Env.PyList_Append(m, ad, az)
	a = m.M
	if wq < oD {
		bn = oD
		goto k
	}
	goto T
cU:
	goto dw
dp:
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	fP = 0
	d1 = m.Env.PyObject_VectorcallMethod(m, wy, b+136, int32(-2147483646), fP)
	a = m.M
	if d1 == fP {
		oZ = fP
		goto cU
	}
	oO = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oO {
		goto u
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oP
	if oP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	goto u
a4:
	oN = 0
	ww = m.Env.PyList_Append(m, e, aA)
	a = m.M
	if oN <= ww {
		goto u
	}
	oZ = oN
	goto cU
ds:
	wE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[26])))
	fQ = m.T0[oV].(func(*base.Module, int32, int32) int32)(m, c, wF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fQ
	if fQ == 0 {
		f = c
		g = V
		h = 1541
		i = d
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oX {
		goto cV
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oY
	if oY != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c = fQ
	E = 1
	goto f
}
func Fn3365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, d1, b, c, d2, d3, bk, d4, d5, d6, bl, d7, aN, d8, T, bm int32
	var bn, d9, ea, eb, aO, bo, bp, bq, ec, ed, aP, aQ, aR, ee, br, ef int32
	var eg, bs, bt, bu, eh, U, ei, bv, bw, bx, z, by, ej, ek, el, em int32
	var en, C, bz, bA, bB, bC, bD, av, bE, bF, aS, bG, bH, bI, bJ, eo int32
	var j, aT, bK, ep, eq, er, bL, es, et, eu, V, ev, ew, ex, ey, aw int32
	var W, ez, aU, A, eA, bM, aV, bN, aW, bO, eB, X, Y, Z, B, bP int32
	var eC, eD, eE, eF, eG, aa, bQ, bR, bS, bT, bU, bV, aX, bW, bX, ab int32
	var ac, ad, bY, bZ, b0, b1, b2, b3, d, e, f, ax, eH, eI, eJ, b4 int32
	var ae, b5, b6, eK, eL, u, eM, eN, aY, aZ, b7, b8, b9, ca, af, a0 int32
	var cb, cc, eO, cd, ce, cf, ay, eP, cg, eQ, eR, D, eS, ch, ci, cj int32
	var eT, eU, eV, az, ag, eW, eX, i, eY, eZ, v, e0, e1, a1, a2, ck int32
	var cl, cm, cn, co, ah, a3, cp, e2, e3, ai, cq, cr, e4, e5, a4, a5 int32
	var cs, ct, cu, cv, aj, cw, a6, cx, e6, ak, cy, cz, cA, cB, a7, cC int32
	var cD, cE, e7, e8, e9, E, F, G, H, cF, fa, w, fb, fc, a8, a9 int32
	var cG, cH, cI, cJ, al, I, cK, cL, fd, fe, ff, am, cM, cN, cO, cP int32
	var ba, cQ, cR, cS, cT, bb, cU, cV, cW, an, ao, bc, cX, cY, cZ, aA int32
	var c0, c1, c2, aB, c3, c4, c5, aC, c6, c7, c8, aD, c9, da, db, dc int32
	var dd, de, df, fg, fh, fi, k, l, n, o, p, q, J, K, L, N int32
	var r, O, aE, dg, dh, di, dj, dk, s, bd, fj, dl, dm, be, dn, ap int32
	var do, bf, dp, aq, ar, dq, bg, dr, ds, dt, du, aF, dv, dw, dx, dy int32
	var dz, dA, P, aG, aH, fk, fl, aI, dB, dC, dD, dE, dF, dG, bh, Q int32
	var dH, as, at, au, dI, aJ, dJ, dK, dL, dM, dN, dO, g, h, aK, dP int32
	var dQ, x, y, aL, dR, dS, aM, dT, dU, fm, dV, dW, dX, dY, fn, R int32
	var S, fo, dZ, d0 int32
	var bi, bj int64
	_ = fl
	t = 0
	d1 = m.G0
	b = d1 - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d2 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	default:
		dZ = b
		d0 = t
	}
aq:
	m.G0 = dZ + 48
	return d0
g:
	fo = *(*int32)(unsafe.Add(a, uint32(S)+44))
	dZ = S
	d0 = fo
	goto aq
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3243(m, l0)
	a = m.M
	S = R
	goto g
d:
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < dY {
		R = b
		goto e
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = dY + 1
	R = b
	goto e
H:
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	goto d
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aL == 0 {
		goto i
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dR {
		goto i
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dS
	if dS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aM == 0 {
		goto j
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dT {
		goto j
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dU
	if dU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
j:
	fm = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if fm == 0 {
		R = b
		goto e
	}
	dV = m.G1
	Fn3340(m)
	a = m.M
	Fn3230(m, dV+94439, y, dV+1058)
	a = m.M
	R = b
	goto e
a:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aK == 0 {
		x = g
		y = h
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dP {
		x = g
		y = h
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dQ
	if dQ != 0 {
		x = g
		y = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	x = g
	y = h
	goto c
I:
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH
	if aJ == 0 {
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dJ {
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dK
	if dK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
k:
	if at == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	if au == 0 {
		g = Q
		h = as
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dN {
		g = Q
		h = as
		goto a
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dO
	if dO != 0 {
		g = Q
		h = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	g = Q
	h = as
	goto a
f:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	if r == aE {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	dk = *(*int32)(unsafe.Add(a, uint32(O)+92))
	s = *(*int32)(unsafe.Add(a, uint32(dk)))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(dk))) = bd
	if s == bd {
		goto ar
	}
	fj = m.G5
	if s != fj {
		goto as
	}
ar:
	if s == 0 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	dp = 0
	aq = dp
	ar = dp
	dq = bd
at:
	Fn3341(m, O, b+28, b+24, b+20)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dr {
		goto J
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ds
	if ds != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dq
	if aF == dt {
		goto p
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dv {
		goto p
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dw
	if dw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	if ar == 0 {
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dx {
		goto q
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dy
	if dy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
q:
	if aq == 0 {
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dz {
		goto r
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dA
	if dA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aH == 0 {
		goto K
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if fk == P {
		goto K
	}
	fl = m.Env.PyException_SetTraceback(m, aH, P)
	a = m.M
K:
	aI = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = aH
	if aI == 0 {
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dB {
		goto s
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	if dC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aG == 0 {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dD {
		goto t
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dE
	if dE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	if P == 0 {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dF {
		goto u
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dG
	if dG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	Q = O
	dH = J
	as = K
	at = L
	au = N
	goto I
b:
	q = k
	J = l
	K = n
	L = o
	N = p
	r = 0
	goto f
au:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = G
	fh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fi
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	S = b
	goto g
L:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cX {
		goto M
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cY
	if cY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cZ
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aA == cZ {
		goto v
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c0 {
		goto v
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c1
	if c1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c2
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aB == c2 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
w:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aC == c5 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c6 {
		goto x
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c7
	if c7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = cW
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	if aD == c9 {
		goto y
	}
	da = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < da {
		goto y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = db
	if db != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	if an == 0 {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		goto z
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	if ao == 0 {
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < de {
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = df
	if df == 0 {
		dW = ao
		goto H
	}
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cF {
		w = E
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cF + 1
	fa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = fa
av:
	fb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fc = m.G32
	if fb == fc {
		goto aw
	}
	al = w
	I = 0
	cK = b | 4
	cL = -2147483645
ax:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	fd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ff
	am = Fn3260(m, al, cK, cL)
	a = m.M
	if I == 0 {
		goto B
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	cO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cO {
		goto N
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cP
	if cP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
N:
	ba = 0
	cQ = 101
	if am == ba {
		k = ba
		l = F
		n = cQ
		o = G
		p = H
		goto b
	}
	cR = Fn3360(m, l0, am, b+44)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cS {
		goto O
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cT
	if cT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
O:
	if cR == 1 {
		goto au
	}
	if cR != 0 {
		k = ba
		l = F
		n = cQ
		o = G
		p = H
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cU {
		goto P
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cV
	if cV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cW = F
	an = G
	ao = H
	goto L
C:
	ax = 0
	Fn3213(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	Fn3213(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	eH = m.G20
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = Fn3366(m, l1, eI)
	a = m.M
	if eJ != 0 {
		goto ay
	}
	Q = l1
	dH = d
	as = 95
	at = e
	au = f
	goto I
az:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Y
	Fn3253(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	S = b
	goto g
Q:
	if ac == 0 {
		goto D
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		goto D
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bZ
	if bZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	if ab == 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1
	if b1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	if ad == 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b2 {
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b3
	if b3 != 0 {
		goto d
	}
	dW = ad
	goto H
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j != 0 {
		goto aB
	}
	x = l1
	y = 88
	goto c
h:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		R = b
		goto e
	}
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(eo))) = bJ + 1
	R = b
	goto e
R:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = m.Env.PySequence_Contains(m, ei, U)
	a = m.M
	if 0 <= bv {
		goto aC
	}
	g = l1
	h = 79
	goto a
ap:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bj
	bs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bj
	bu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eh
	if l2 != 0 {
		cW = bs
		an = bt
		ao = bu
		goto L
	}
	k = 0
	l = bs
	n = 101
	o = bt
	p = bu
	goto b
ao:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bi
	aP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bi
	aR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ee
	if l2 != 0 {
		goto aD
	}
	k = 0
	l = aP
	n = 100
	o = aQ
	p = aR
	goto b
an:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	if l2 != 0 {
		ab = bo
		ac = bp
		ad = bq
		goto Q
	}
	d = bo
	e = bp
	f = bq
	goto C
am:
	if l2 != 0 {
		goto h
	}
	g = l1
	h = 80
	goto a
al:
	d3 = m.G5
	if l2 == d3 {
		goto aE
	}
	bk = 78
	if l2 == 0 {
		g = l1
		h = bk
		goto a
	}
	d4 = m.G1
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetString(m, d6, d4+67988)
	a = m.M
	g = l1
	h = bk
	goto a
aE:
	bl = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[28])))
	aN = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[29])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aN, d8)
	a = m.M
	if T == 0 {
		goto aF
	}
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bm + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = T
	goto R
aF:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto S
	}
	d9 = m.G20
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bn, ea)
	a = m.M
	if eb != 0 {
		goto aH
	}
	x = l1
	y = 79
	goto c
S:
	aO = Fn3233(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO
	if aO != 0 {
		U = aO
		goto R
	}
	x = l1
	y = 79
	goto c
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aD:
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < br {
		E = l2
		F = aP
		G = aQ
		H = aR
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = br + 1
	E = l2
	F = aP
	G = aQ
	H = aR
	goto A
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		goto T
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bx
	if bx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	if bv != 0 {
		goto aA
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = by + 1
aI:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = el
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	C = m.Env.PyObject_VectorcallMethod(m, en, b, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto U
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if C == 0 {
		g = l1
		h = 80
		goto a
	}
	bB = Fn3360(m, l0, C, b+44)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		goto V
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	if bB == 1 {
		goto aJ
	}
	if bB != 0 {
		x = l1
		y = 80
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = bH
	if bH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto h
aJ:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	S = b
	goto g
aB:
	aT = 88
	bK = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[31])))
	eq = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[32])))
	er = m.Env.PyDict_SetItem(m, j, ep, eq)
	a = m.M
	if er < 0 {
		g = l1
		h = aT
		goto a
	}
	bL = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[33])))
	et = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[34])))
	eu = m.Env.PyDict_SetItem(m, j, es, et)
	a = m.M
	if eu < 0 {
		g = l1
		h = aT
		goto a
	}
	V = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[35])))
	ew = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[36])))
	ex = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[28])))
	ey = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[37])))
	aw = Fn3227(m, V+751108, 8, ev, c, ew, ex, ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	if aw == 0 {
		g = l1
		h = aT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = j
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	if W == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aU = ez
aK:
	A = *(*int32)(unsafe.Add(a, uint32(aU)))
	if A == 0 {
		goto aL
	}
	eA = m.G5
	if A != eA {
		goto aM
	}
aL:
	bM = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if bM != 0 {
		aU = bM
		goto aK
	}
	aV = 0
	X = aV
	Y = aV
	Z = aV
aN:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bP + 1
aO:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eE
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	aa = m.Env.PyObject_VectorcallMethod(m, eG, b, int32(-2147483644), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	if aa == bS {
		d = X
		e = Y
		f = Z
		goto C
	}
	bT = Fn3360(m, l0, aa, b+44)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bU {
		goto X
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bV
	if bV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if bT == 1 {
		goto az
	}
	if bT != 0 {
		d = X
		e = Y
		f = Z
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ab = X
	ac = Y
	ad = Z
	goto Q
aM:
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bN + 1
aP:
	aW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
aQ:
	eB = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	X = A
	Y = aW
	Z = eB
	goto aN
ay:
	b4 = m.G1
	Fn3230(m, b4+94103, 95, b4+1058)
	a = m.M
	Fn3341(m, l1, b+36, b+40, b+32)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	b6 = 97
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[38])))
	u = Fn3224(m, eL)
	a = m.M
	if u == 0 {
		k = 0
		l = d
		n = b6
		o = e
		p = f
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eN = m.G32
	if eM == eN {
		goto aS
	}
	af = u
	a0 = 0
	cb = b + 4
	cc = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	eO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eO
	cd = Fn3260(m, af, cb, cc)
	a = m.M
	Fn3213(m, a0)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Z:
	ay = 0
	if cd != 0 {
		goto aU
	}
	q = 0
	J = d
	K = b6
	L = e
	N = f
	r = ay
	goto f
aS:
	aY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b7 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b7 + 1
aV:
	b8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b8 + 1
aW:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		goto aa
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	af = aY
	a0 = aZ
	cb = b
	cc = 2
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cd
	eP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eP != 0 {
		goto ab
	}
	cg = 98
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[39])))
	D = Fn3224(m, eR)
	a = m.M
	if D != 0 {
		goto aX
	}
	q = 0
	J = d
	K = cg
	L = e
	N = f
	r = ay
	goto f
aY:
	ag = 100
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[40])))
	i = Fn3224(m, eX)
	a = m.M
	if i != 0 {
		goto aZ
	}
	q = 0
	J = d
	K = ag
	L = e
	N = f
	r = ay
	goto f
ab:
	eT = m.Env.PyThreadState_Get(m)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn3261(m, eT, eU, ae, eV)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	k = az
	l = d
	n = 99
	o = e
	p = f
	goto b
aX:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ch = m.Env.PyObject_IsInstance(m, eS, D)
	a = m.M
	if ch == -1 {
		q = 0
		J = d
		K = cg
		L = e
		N = f
		r = D
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ci {
		goto ac
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cj
	if cj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	if ch != 0 {
		goto aY
	}
	goto ab
aZ:
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[41])))
	v = Fn3224(m, eZ)
	a = m.M
	if v == 0 {
		q = i
		J = d
		K = ag
		L = e
		N = f
		r = ay
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e1 = m.G32
	if e0 == e1 {
		goto a0
	}
	co = b + 4
	ah = v
	a3 = 0
	cp = -2147483646
a1:
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e3
	ai = Fn3260(m, ah, co, cp)
	a = m.M
	Fn3213(m, a3)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cq {
		goto ad
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	if cr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ad:
	if ai == 0 {
		k = i
		l = d
		n = ag
		o = e
		p = f
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e5 = m.G32
	if e4 == e5 {
		goto a2
	}
	aj = i
	cw = b + 4
	a6 = 0
	cx = -2147483646
a3:
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	ak = Fn3260(m, aj, cw, cx)
	a = m.M
	Fn3213(m, a6)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cy {
		goto ae
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cz
	if cz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cA {
		goto af
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cB
	if cB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
af:
	a7 = 0
	if ak == a7 {
		k = a7
		l = d
		n = ag
		o = e
		p = f
		goto b
	}
	cC = Fn3360(m, l0, ak, b+44)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ag:
	if cC == 1 {
		goto a4
	}
	if cC != 0 {
		k = a7
		l = d
		n = ag
		o = e
		p = f
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	E = e7
	F = d
	G = e
	H = f
	goto A
a0:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ck + 1
a5:
	cl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cl + 1
a6:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cm {
		goto ah
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cn
	if cn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	co = b
	ah = a1
	a3 = a2
	cp = 3
	goto a1
a2:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cs + 1
a7:
	ct = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ct {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ct + 1
a8:
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto ai
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	aj = a4
	cw = b
	a6 = a5
	cx = 3
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e9
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	S = b
	goto g
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cG + 1
a9:
	cH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cH {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cH + 1
ba:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cI {
		goto aj
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ
	if cJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	al = a8
	I = a9
	cK = b
	cL = 4
	goto ax
as:
	be = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dn {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dn + 1
bb:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ap != 0 {
		goto bc
	}
	bf = 0
ak:
	aq = bf
	ar = be
	dq = s
	goto at
bc:
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		bf = ap
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = do + 1
	bf = ap
	goto ak
}
func Fn6858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bU, u8, b, jq, u9, hC, va, dr, jr, js, vb, vc, vd, jt, bu, ve int32
	var vf, hD, hE, ju, jv, jw, jx, ds, db, jy, jz, jA, p, jB, jC, jD int32
	var jE, hF, vg, jF, vh, jG, vi, vj, bv, ah, vk, jH, vl, jI, vm, vn int32
	var o, jJ, jK, vo, vp, vq, vr, jL, jM, jN, jO, jP, jQ, vs, vt, jR int32
	var dc, jS, jT, jU, aK, hG, dt, aL, jV, jW, vu, vv, aO, jX, jY, jZ int32
	var j0, hH, vw, vx, vy, vz, j1, j2, L, j3, j4, j5, j6, vA, vB, fe int32
	var aP, j7, j8, j9, vC, hI, vD, du, ka, kb, vE, vF, vG, kc, bw, vH int32
	var kd, vI, ke, vJ, vK, dv, kf, kg, hJ, bJ, ai, vL, ff, vM, kh, vN int32
	var vO, vP, vQ, vR, ki, kj, kk, kl, km, kn, vS, hK, vT, dw, ko, kp int32
	var vU, vV, vW, kq, bx, vX, kr, vY, ks, vZ, v0, dx, kt, ku, hL, bK int32
	var ac, v1, fg, v2, kv, v3, kw, v4, v5, kx, v6, v7, v8, aj, v9, dy int32
	var wa, wb, wc, hM, wd, we, wf, wg, wh, wi, wj, wk, ky, kz, q, kA int32
	var kB, wl, kC, wm, kD, hN, wn, wo, ak, kE, kF, wp, by, kG, wq, wr int32
	var kH, kI, kJ, kK, hO, ws, fh, wt, kL, wu, aQ, wv, hP, fi, fj, fk int32
	var kM, fl, n, dz, fm, kN, ww, wx, kO, aR, e, fn, fo, fp, fq, fr int32
	var fs, ft, fu, fv, fw, fx, hQ, hR, hS, hT, hU, i, l, r, f, d int32
	var g, h, kP, kQ, kR, kS, D, j, k, bV, wy, wz, kT, wA, hV, kU int32
	var hW, kV, hX, kW, hY, kX, kY, wB, wC, wD, kZ, k0, k1, wE, dA, wF int32
	var wG, wH, wI, k2, k3, k4, wJ, wK, wL, bz, k5, bA, k6, bB, k7, wM int32
	var wN, bL, wO, k8, wP, k9, wQ, wR, fy, la, lb, dd, fz, lc, ld, le int32
	var wS, wT, wU, bM, wV, lf, wW, lg, wX, wY, fA, wZ, lh, li, lj, lk int32
	var ll, lm, ln, lo, lp, w0, hZ, w1, bW, lq, lr, ls, w2, fB, w3, lt int32
	var w4, lu, c, bN, lv, lw, lx, w5, h0, w6, dB, ly, lz, w7, w8, w9 int32
	var lA, bX, lB, lC, lD, lE, xa, lF, xb, lG, xc, xd, v, de, lH, xe int32
	var xf, lI, lJ, fC, lK, xg, h1, fD, lL, xh, lM, h2, lN, lO, dC, xi int32
	var xj, xk, xl, h3, lP, lQ, lR, xm, xn, xo, fE, lS, fF, lT, h4, lU int32
	var lV, lW, h5, lX, dD, dE, dF, lY, lZ, ad, l2, l3, xp, l4, xq, fG int32
	var df, xr, dg, xs, dG, xt, xu, l5, l6, l7, l8, l9, ma, bY, al, z int32
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, xv, xw, w, ml, mm, mn int32
	var mo, mp, xx, xy, xz, xA, mq, mr, ms, xB, h6, xC, dH, mt, mu, xD int32
	var xE, xF, mv, bZ, mw, mx, my, mz, xG, xH, A, mA, mB, mC, xI, xJ int32
	var mD, mE, fH, mF, xK, mG, h7, mH, mI, dI, xL, xM, xN, xO, h8, mJ int32
	var mK, mL, xP, xQ, xR, fI, mM, h9, mN, mO, ia, mP, dJ, dK, mQ, mR int32
	var am, mS, mT, xS, ib, bO, dL, mU, xT, xU, mV, mW, mX, mY, mZ, m0 int32
	var m1, m2, m3, m4, bP, bQ, m5, m6, m7, m8, m9, na, nb, xV, nc, xW int32
	var xX, nd, xY, ne, xZ, x0, x1, nf, x2, ng, x3, x4, bR, nh, x5, ic int32
	var x6, dM, ni, nj, x7, x8, x9, nk, b0, nl, nm, nn, no, np, fJ, nq int32
	var nr, ns, ya, id, yb, dN, nt, nu, yc, yd, ye, nv, bC, yf, yg, ie int32
	var ig, nw, nx, ny, nz, dO, dh, nA, nB, nC, y, nD, nE, nF, nG, ih int32
	var nH, nI, nJ, nK, yh, ii, yi, dP, nL, nM, yj, yk, yl, nN, b1, nO int32
	var ym, ij, yn, dQ, nP, nQ, yo, yp, yq, nR, di, yr, ys, aS, nS, nT int32
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, yt, ik, yu, dR, n3, n4, yv int32
	var yw, yx, n5, b2, n6, yy, n7, n8, n9, yz, oa, yA, ob, yB, yC, aM int32
	var oc, yD, yE, B, od, il, oe, of, og, oh, yF, yG, oi, oj, fK, ok int32
	var yH, ol, im, om, on, dS, yI, yJ, yK, yL, in, oo, op, yM, yN, yO int32
	var fL, oq, io, or, os, ip, ot, dT, dU, ou, ov, an, ow, ox, oy, yP int32
	var iq, b3, dV, oz, yQ, yR, oA, oB, oC, oD, oE, b4, b5, oF, oG, oH int32
	var oI, oJ, yS, ir, yT, dW, oK, oL, yU, yV, yW, oM, aT, oN, yX, is int32
	var yY, dX, oO, oP, yZ, y0, y1, oQ, dj, y2, y3, it, iu, oR, oS, oT int32
	var oU, dY, oV, oW, dk, oX, fM, oY, oZ, o0, o1, o2, o3, o4, o5, o6 int32
	var y4, o7, y5, o8, y6, y7, iv, o9, pa, pb, y8, y9, E, pc, pd, pe int32
	var pf, za, zb, pg, ph, fN, pi, zc, pj, iw, pk, pl, dZ, zd, ze, zf int32
	var zg, ix, pm, pn, po, zh, zi, zj, fO, pp, iy, pq, pr, iz, ps, d0 int32
	var d1, pt, pu, ao, pv, pw, zk, iA, bS, d2, px, zl, zm, py, pz, pA int32
	var pB, pC, b6, b7, zn, pD, zo, pE, zp, zq, C, zr, zs, zt, zu, pF int32
	var pG, pH, b8, pI, zv, pJ, zw, pK, zx, zy, bD, d3, iB, b9, pL, pM int32
	var pN, pO, iC, zz, pP, pQ, zA, zB, zC, iD, iE, pR, pS, pT, pU, pV int32
	var pW, iF, iG, pX, pY, pZ, zD, p0, p1, zE, zF, zG, p2, iH, fP, fQ int32
	var fR, iI, iJ, iK, iL, d4, p3, p4, zH, zI, bE, zJ, zK, d5, zL, zM int32
	var d6, d7, p5, p6, iM, iN, p7, p8, ca, fS, d8, fT, fU, p9, qa, qb int32
	var qc, qd, qe, zN, zO, zP, zQ, zR, zS, cb, iO, iP, zT, zU, zV, zW int32
	var cc, zX, zY, qf, qg, qh, qi, qj, qk, zZ, ql, qm, z0, z1, z2, fV int32
	var fW, fX, fY, iQ, qn, qo, qp, z3, qq, z4, qr, z5, z6, bT, qs, qt int32
	var qu, z7, z8, cd, qv, qw, qx, qy, qz, z9, iR, Aa, d9, qA, qB, Ab int32
	var Ac, Ad, qC, bF, Ae, Af, iS, iT, qD, qE, qF, qG, ea, dl, qH, qI int32
	var qJ, F, qK, qL, qM, qN, qO, Ag, Ah, qP, qQ, fZ, qR, Ai, qS, iU int32
	var qT, qU, eb, Aj, Ak, Al, Am, iV, qV, qW, qX, An, Ao, Ap, f0, qY int32
	var iW, qZ, q0, iX, q1, ec, ed, q2, q3, ap, q4, q5, Aq, iY, ce, ee int32
	var q6, Ar, As, q7, q8, q9, ra, rb, cf, dm, rc, rd, re, rf, rg, At int32
	var Au, Av, G, H, I, J, K, t, s, x, u, rh, Aw, iZ, Ax, ef int32
	var ri, rj, Ay, Az, AA, rk, bG, AB, rl, AC, rm, AD, AE, cg, rn, ro int32
	var rp, rq, rr, rs, dn, rt, ru, rv, rw, rx, ry, rz, AF, i0, AG, eg int32
	var rA, rB, AH, AI, AJ, rC, bH, AK, rD, AL, rE, AM, AN, ch, rF, rG int32
	var rH, rI, rJ, rK, rL, rM, rN, rO, AO, rP, AP, i1, AQ, eh, rQ, rR int32
	var AR, AS, AT, rS, aU, AU, f1, rT, rU, rV, do, AV, AW, i2, i3, rW int32
	var rX, rY, rZ, r0, ei, r1, dp, r2, aV, r3, r4, r5, r6, r7, r8, AX int32
	var AY, AZ, A0, r9, sa, sb, sc, sd, ci, se, sf, sg, sh, si, sj, sk int32
	var ej, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, i4, i5, i6, i7, i8, i9, ja, jb, jc int32
	var jd, je, sw, sx, sy, A1, sz, sA, A2, A3, A4, sB, sC, sD, sE, sF int32
	var sG, sH, sI, sJ, sK, sL, sM, jf, jg, jh, sN, sO, sP, sQ, sR, sS int32
	var sT, sU, sV, sW, sX, ji, jj, jk, jl, sY, sZ, s0, s1, s2, s3, s4 int32
	var s5, jm, jn, jo, s6, s7, A5, A6, A7, A8, A9, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, s8, s9, ta, cj, Ba, aq int32
	var tb, tc, td, ae, te, tf, af, tg, th, ti, tj, tk, tl, tm, tn, to int32
	var tp, tq, tr, ts, tt, tu, tv, tw, ek, el, aN, tx, ty, tz, tA, tB int32
	var tC, tD, tE, tF, tG, tH, bI, tI, tJ, tK, tL, tM, tN, tO, tP, tQ int32
	var tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6 int32
	var t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, uk, ul, um int32
	var un, uo, up, uq, ur, dq, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, gt, gu, us, ut, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, jp, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, uu, uv, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, uw, ux, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, uy int32
	var uz, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, uA, uB, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, cX, hi, hj, uC, uD, uE, ag, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, uF, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, uG, uH, hA int32
	var cY, cZ, c0, hB, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, uI, uJ int32
	var uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, uW, uX, uY, uZ int32
	var u0, u1, u2, u3, u4, u5, u6, u7 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wI, wL, xl, xo, xO, xR, yL, yO, zg, zj, zC, zG, z2, Am, Ap, A4
	_ = A9
	bU = 0
	u8 = m.G0
	b = u8 - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bU
	jq = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[42])))
	hC = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[43])))
	va = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	dr = m.Env.X_PyDict_GetItem_KnownHash(m, u9, hC, va)
	a = m.M
	if dr == bU {
		goto c7
	}
	jr = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < jr {
		bu = dr
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = jr + 1
	bu = dr
aA:
	ve = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	vf = m.G32
	if ve == vf {
		goto c8
	}
	ds = bu
	db = 0
	jy = b + 276
	jz = -2147483647
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = db
	jA = 0
	p = Fn6235(m, ds, jy, jz, jA)
	a = m.M
	if db == jA {
		goto x
	}
	jB = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < jB {
		goto x
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = jC
	if jC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
x:
	jD = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < jD {
		goto aB
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = jE
	if jE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aB:
	hF = 0
	if p == hF {
		uE = hF
		goto aC
	}
	vg = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[44])))
	vh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(vh)+72))
	if jG == 0 {
		goto da
	}
	vi = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, l0, jF)
	a = m.M
	bv = vi
db:
	if bv != 0 {
		goto dc
	}
	ah = 0
	be = b
	bf = ah
	bg = ah
	bh = ah
	bi = p
	bj = hF
	bk = 2009
	bl = ah
	bm = ah
	bn = ah
	bo = ah
	bp = ah
	bq = ah
	br = ah
	bs = ah
	bt = ah
c:
	uF = m.G1
	Fn6255(m, uF+57621, bk, uF+2714)
	a = m.M
	eY = be
	eZ = bf
	e0 = bg
	e1 = bh
	e2 = 0
	e3 = bi
	e4 = bj
	e5 = bl
	e6 = bm
	e7 = bn
	e8 = bo
	e9 = bp
	fa = bq
	fb = br
	fc = bs
	fd = bt
y:
	if e3 == 0 {
		hA = eY
		cY = eZ
		cZ = e0
		c0 = e1
		hB = e2
		c1 = e4
		c2 = e5
		c3 = e6
		c4 = e7
		c5 = e8
		c6 = e9
		c7 = fa
		c8 = fb
		c9 = fc
		da = fd
		goto z
	}
	hk = eY
	hl = eZ
	hm = e0
	hn = e1
	ho = e2
	hp = e3
	hq = e4
	hr = e5
	hs = e6
	ht = e7
	hu = e8
	hv = e9
	hw = fa
	hx = fb
	hy = fc
	hz = fd
dd:
	uG = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < uG {
		hA = hk
		cY = hl
		cZ = hm
		c0 = hn
		hB = ho
		c1 = hq
		c2 = hr
		c3 = hs
		c4 = ht
		c5 = hu
		c6 = hv
		c7 = hw
		c8 = hx
		c9 = hy
		da = hz
		goto z
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = uH
	if uH != 0 {
		hA = hk
		cY = hl
		cZ = hm
		c0 = hn
		hB = ho
		c1 = hq
		c2 = hr
		c3 = hs
		c4 = ht
		c5 = hu
		c6 = hv
		c7 = hw
		c8 = hx
		c9 = hy
		da = hz
		goto z
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
	hA = hk
	cY = hl
	cZ = hm
	c0 = hn
	hB = ho
	c1 = hq
	c2 = hr
	c3 = hs
	c4 = ht
	c5 = hu
	c6 = hv
	c7 = hw
	c8 = hx
	c9 = hy
	da = hz
z:
	if da == 0 {
		goto A
	}
	uI = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < uI {
		goto A
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = uJ
	if uJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
A:
	if c9 == 0 {
		goto B
	}
	uK = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < uK {
		goto B
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = uL
	if uL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
B:
	if c8 == 0 {
		goto C
	}
	uM = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < uM {
		goto C
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = uN
	if uN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
C:
	if cY == 0 {
		goto D
	}
	uO = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < uO {
		goto D
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = uP
	if uP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
D:
	if c0 == 0 {
		goto E
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < uQ {
		goto E
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = uR
	if uR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
E:
	if cZ == 0 {
		goto F
	}
	uS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < uS {
		goto F
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = uT
	if uT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
F:
	if c7 == 0 {
		goto G
	}
	uU = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < uU {
		goto G
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = uV
	if uV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
G:
	if c6 == 0 {
		goto H
	}
	uW = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < uW {
		goto H
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = uX
	if uX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
H:
	if c5 == 0 {
		goto I
	}
	uY = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < uY {
		goto I
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = uZ
	if uZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
I:
	if c4 == 0 {
		goto J
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < u0 {
		goto J
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = u1
	if u1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
J:
	if c3 == 0 {
		goto K
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < u2 {
		goto K
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = u3
	if u3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
K:
	if c2 == 0 {
		goto L
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < u4 {
		goto L
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = u5
	if u5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
L:
	if c1 == 0 {
		goto M
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < u6 {
		goto M
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = u7
	if u7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
M:
	m.G0 = hA + 320
	return hB
aC:
	ag = 0
	be = b
	bf = ag
	bg = ag
	bh = ag
	bi = ag
	bj = uE
	bk = 2007
	bl = ag
	bm = ag
	bn = ag
	bo = ag
	bp = ag
	bq = ag
	br = ag
	bs = ag
	bt = ag
	goto c
aD:
	uE = 0
	goto aC
c7:
	js = m.Env.PyErr_Occurred(m)
	a = m.M
	if js == 0 {
		goto de
	}
	vb = m.G20
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	vd = m.Env.PyErr_GivenExceptionMatches(m, js, vc)
	a = m.M
	if vd == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	jt = Fn6258(m, hC)
	a = m.M
	if jt == 0 {
		goto aD
	}
	bu = jt
	goto aA
c8:
	hD = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < ju {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = ju + 1
df:
	jv = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < jv {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = jv + 1
dg:
	jw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jw {
		goto aE
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jx
	if jx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aE:
	ds = hD
	db = hE
	jy = b + 272
	jz = 2
	goto c9
da:
	vj = m.Env.PyObject_GetAttr(m, l0, jF)
	a = m.M
	bv = vj
	goto db
dc:
	vk = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[45])))
	vl = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(vl)+72))
	if jI == 0 {
		goto dh
	}
	vm = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, bv, jH)
	a = m.M
	o = vm
di:
	if o != 0 {
		goto dj
	}
	tx = bv
	ty = 2009
dk:
	tz = tx
	tA = ty
	tB = 0
dl:
	tC = 0
	tD = tz
	tE = tC
	tF = tA
	tG = tC
	tH = tB
dm:
	bI = 0
	tI = tD
	tJ = tE
	tK = bI
	tL = bI
	tM = bI
	tN = tF
	tO = bI
	tP = bI
	tQ = bI
	tR = bI
	tS = bI
	tT = bI
	tU = tG
	tV = tH
dn:
	tW = tI
	tX = tJ
	tY = 0
	tZ = tK
	t0 = tL
	t1 = tM
	t2 = tN
	t3 = tO
	t4 = tP
	t5 = tQ
	t6 = tR
	t7 = tS
	t8 = tT
	t9 = tU
	ua = tV
do:
	ub = tW
	uc = tX
	ud = tY
	ue = tZ
	uf = t0
	ug = t1
	uh = t2
	ui = t3
	uj = t4
	uk = t5
	ul = t6
	um = t7
	un = t8
	uo = t9
	up = ua
	uq = 0
dp:
	ur = 0
	dq = ub
	gd = uc
	ge = ud
	gf = ue
	gg = uf
	gh = ug
	gi = uh
	gj = ui
	gk = uj
	gl = uk
	gm = ul
	gn = um
	gp = un
	gq = uo
	gr = up
	gs = uq
	gt = ur
	gu = ur
N:
	us = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < us {
		goto aF
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = ut
	if ut != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aF:
	gv = gd
	gw = ge
	gx = gf
	gy = gg
	gz = gh
	gA = gi
	gB = gl
	gC = gm
	gD = gn
	gE = gp
	gF = gq
	gG = gr
	gH = gs
	gI = gu
	gJ = gt
	gK = gj
	gL = gk
aG:
	jp = 0
	if gw == jp {
		ck = b
		cl = gv
		cm = gx
		cn = gy
		co = p
		cp = gz
		cq = gA
		cr = gB
		cs = gC
		ct = gD
		cu = gE
		cv = gF
		cw = gG
		cx = o
		cy = gH
		cz = jp
		cA = gI
		cB = gJ
		cC = gK
		cD = gL
		goto h
	}
	aW = gv
	aX = gw
	aY = gx
	aZ = gy
	a0 = gz
	a1 = gA
	a2 = gB
	a3 = gC
	a4 = gD
	a5 = gE
	a6 = gF
	a7 = gG
	a8 = gH
	a9 = jp
	ba = gI
	bb = gJ
	bc = gK
	bd = gL
d:
	uu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < uu {
		ck = b
		cl = aW
		cm = aY
		cn = aZ
		co = p
		cp = a0
		cq = a1
		cr = a2
		cs = a3
		ct = a4
		cu = a5
		cv = a6
		cw = a7
		cx = o
		cy = a8
		cz = a9
		cA = ba
		cB = bb
		cC = bc
		cD = bd
		goto h
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = uv
	if uv != 0 {
		ck = b
		cl = aW
		cm = aY
		cn = aZ
		co = p
		cp = a0
		cq = a1
		cr = a2
		cs = a3
		ct = a4
		cu = a5
		cv = a6
		cw = a7
		cx = o
		cy = a8
		cz = a9
		cA = ba
		cB = bb
		cC = bc
		cD = bd
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ck = b
	cl = aW
	cm = aY
	cn = aZ
	co = p
	cp = a0
	cq = a1
	cr = a2
	cs = a3
	ct = a4
	cu = a5
	cv = a6
	cw = a7
	cx = o
	cy = a8
	cz = a9
	cA = ba
	cB = bb
	cC = bc
	cD = bd
h:
	if cy == 0 {
		ar = ck
		as = cl
		at = cm
		au = cn
		av = co
		aw = cp
		ax = cq
		ay = cr
		az = cs
		aA = ct
		aB = cu
		aC = cv
		aD = cw
		aE = cx
		aF = cz
		aG = cA
		aH = cB
		aI = cC
		aJ = cD
		goto b
	}
	em = ck
	en = cl
	eo = cm
	ep = cn
	eq = co
	er = cp
	es = cq
	et = cr
	eu = cs
	ev = ct
	ew = cu
	ex = cv
	ey = cw
	ez = cx
	eA = cy
	eB = cz
	eC = cA
	eD = cB
	eE = cC
	eF = cD
aH:
	uw = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < uw {
		ar = em
		as = en
		at = eo
		au = ep
		av = eq
		aw = er
		ax = es
		ay = et
		az = eu
		aA = ev
		aB = ew
		aC = ex
		aD = ey
		aE = ez
		aF = eB
		aG = eC
		aH = eD
		aI = eE
		aJ = eF
		goto b
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ux
	if ux != 0 {
		ar = em
		as = en
		at = eo
		au = ep
		av = eq
		aw = er
		ax = es
		ay = et
		az = eu
		aA = ev
		aB = ew
		aC = ex
		aD = ey
		aE = ez
		aF = eB
		aG = eC
		aH = eD
		aI = eE
		aJ = eF
		goto b
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	ar = em
	as = en
	at = eo
	au = ep
	av = eq
	aw = er
	ax = es
	ay = et
	az = eu
	aA = ev
	aB = ew
	aC = ex
	aD = ey
	aE = ez
	aF = eB
	aG = eC
	aH = eD
	aI = eE
	aJ = eF
b:
	if aH == 0 {
		eG = ar
		eH = as
		eI = at
		eJ = au
		eK = av
		eL = aw
		eM = ax
		eN = ay
		eO = az
		eP = aA
		eQ = aB
		eR = aC
		eS = aD
		eT = aE
		eU = aF
		eV = aG
		eW = aI
		eX = aJ
		goto O
	}
	cE = ar
	cF = as
	cG = at
	cH = au
	cI = av
	cJ = aw
	cK = ax
	cL = ay
	cM = az
	cN = aA
	cO = aB
	cP = aC
	cQ = aD
	cR = aE
	cS = aF
	cT = aG
	cU = aH
	cV = aI
	cW = aJ
l:
	uy = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < uy {
		eG = cE
		eH = cF
		eI = cG
		eJ = cH
		eK = cI
		eL = cJ
		eM = cK
		eN = cL
		eO = cM
		eP = cN
		eQ = cO
		eR = cP
		eS = cQ
		eT = cR
		eU = cS
		eV = cT
		eW = cV
		eX = cW
		goto O
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = uz
	if uz != 0 {
		eG = cE
		eH = cF
		eI = cG
		eJ = cH
		eK = cI
		eL = cJ
		eM = cK
		eN = cL
		eO = cM
		eP = cN
		eQ = cO
		eR = cP
		eS = cQ
		eT = cR
		eU = cS
		eV = cT
		eW = cV
		eX = cW
		goto O
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	eG = cE
	eH = cF
	eI = cG
	eJ = cH
	eK = cI
	eL = cJ
	eM = cK
	eN = cL
	eO = cM
	eP = cN
	eQ = cO
	eR = cP
	eS = cQ
	eT = cR
	eU = cS
	eV = cT
	eW = cV
	eX = cW
O:
	if eV == 0 {
		g4 = eG
		g5 = eH
		g6 = eI
		g7 = eJ
		g8 = eK
		g9 = eL
		ha = eM
		hb = eN
		hc = eO
		hd = eP
		he = eQ
		hf = eR
		hg = eS
		hh = eT
		cX = eU
		hi = eW
		hj = eX
		goto P
	}
	gM = eG
	gN = eH
	gO = eI
	gP = eJ
	gQ = eK
	gR = eL
	gS = eM
	gT = eN
	gU = eO
	gV = eP
	gW = eQ
	gX = eR
	gY = eS
	gZ = eT
	g0 = eU
	g1 = eV
	g2 = eW
	g3 = eX
dq:
	uA = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < uA {
		g4 = gM
		g5 = gN
		g6 = gO
		g7 = gP
		g8 = gQ
		g9 = gR
		ha = gS
		hb = gT
		hc = gU
		hd = gV
		he = gW
		hf = gX
		hg = gY
		hh = gZ
		cX = g0
		hi = g2
		hj = g3
		goto P
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = uB
	if uB != 0 {
		g4 = gM
		g5 = gN
		g6 = gO
		g7 = gP
		g8 = gQ
		g9 = gR
		ha = gS
		hb = gT
		hc = gU
		hd = gV
		he = gW
		hf = gX
		hg = gY
		hh = gZ
		cX = g0
		hi = g2
		hj = g3
		goto P
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	g4 = gM
	g5 = gN
	g6 = gO
	g7 = gP
	g8 = gQ
	g9 = gR
	ha = gS
	hb = gT
	hc = gU
	hd = gV
	he = gW
	hf = gX
	hg = gY
	hh = gZ
	cX = g0
	hi = g2
	hj = g3
P:
	if cX == 0 {
		goto Q
	}
	uC = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < uC {
		goto Q
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = uD
	if uD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
Q:
	be = g4
	bf = g5
	bg = g6
	bh = g7
	bi = g8
	bj = g9
	bk = ha
	bl = hi
	bm = hj
	bn = hb
	bo = hc
	bp = hd
	bq = he
	br = hf
	bs = hg
	bt = hh
	goto c
dh:
	vn = m.Env.PyObject_GetAttr(m, bv, jH)
	a = m.M
	o = vn
	goto di
dj:
	jJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jJ {
		goto aI
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jK
	if jK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aI:
	vo = m.G26
	if o == vo {
		goto aJ
	}
	vp = m.G14
	if o == vp {
		goto aJ
	}
	vq = m.G5
	if o != vq {
		goto dr
	}
aJ:
	vr = m.G26
	jN = base.B2i32(o == vr)
ds:
	if jN == 0 {
		goto aK
	}
	jO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jO {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jO + 1
dt:
	jP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jP {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = jP + 1
du:
	jQ = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = vs
	vt = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	jR = 0
	dc = m.Env.PyObject_VectorcallMethod(m, vt, b+272, int32(-2147483646), jR)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jS {
		goto aL
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jT
	if jT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aL:
	jU = 2010
	if dc != 0 {
		goto dv
	}
	aK = 0
	tI = p
	tJ = aK
	tK = aK
	tL = aK
	tM = aK
	tN = jU
	tO = aK
	tP = aK
	tQ = aK
	tR = aK
	tS = aK
	tT = aK
	tU = jR
	tV = aK
	goto dn
i:
	aN = 0
	be = b
	bf = aN
	bg = aN
	bh = aN
	bi = p
	bj = ek
	bk = el
	bl = aN
	bm = aN
	bn = aN
	bo = aN
	bp = aN
	bq = aN
	br = aN
	bs = aN
	bt = o
	goto c
aM:
	ek = tw
	el = 2010
	goto i
dr:
	jL = 0
	jM = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if jM < jL {
		tw = jL
		goto aM
	}
	jN = jM
	goto ds
aN:
	ek = hH
	el = 2011
	goto i
aO:
	tv = 0
	em = b
	en = tg
	eo = th
	ep = ti
	eq = p
	er = tj
	es = tk
	et = tl
	eu = tm
	ev = tn
	ew = to
	ex = tp
	ey = tq
	ez = o
	eA = tr
	eB = tv
	eC = tv
	eD = ts
	eE = tt
	eF = tu
	goto aH
aP:
	af = 0
	tg = af
	th = af
	ti = af
	tj = af
	tk = te
	tl = af
	tm = af
	tn = af
	to = af
	tp = af
	tq = af
	tr = tf
	ts = af
	tt = af
	tu = af
	goto aO
aQ:
	ae = 0
	cE = b
	cF = ae
	cG = ae
	cH = ae
	cI = p
	cJ = ae
	cK = tb
	cL = ae
	cM = ae
	cN = ae
	cO = ae
	cP = ae
	cQ = ae
	cR = o
	cS = tc
	cT = ae
	cU = td
	cV = ae
	cW = ae
	goto l
e:
	Ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj)+28)) = Ba
	aq = 0
	hk = b
	hl = aq
	hm = aq
	hn = aq
	ho = cj
	hp = p
	hq = aq
	hr = aq
	hs = aq
	ht = aq
	hu = aq
	hv = aq
	hw = aq
	hx = aq
	hy = aq
	hz = o
	goto dd
dw:
	vO = m.G26
	if aP == vO {
		goto aR
	}
	vP = m.G14
	if aP == vP {
		goto aR
	}
	vQ = m.G5
	if aP != vQ {
		goto dx
	}
aR:
	vR = m.G26
	kk = base.B2i32(aP == vR)
dy:
	kl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kl {
		goto aS
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = km
	if km != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aS:
	if kk != 0 {
		goto dz
	}
	kn = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[42])))
	hK = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[48])))
	vT = *(*int32)(unsafe.Add(a, uint32(hK)+12))
	dw = m.Env.X_PyDict_GetItem_KnownHash(m, vS, hK, vT)
	a = m.M
	if dw == 0 {
		goto dA
	}
	ko = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ko {
		bx = dw
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = ko + 1
	bx = dw
aT:
	vX = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[49])))
	vY = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(vY)+72))
	if ks == 0 {
		goto dB
	}
	vZ = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, bx, kr)
	a = m.M
	dx = vZ
dC:
	if dx != 0 {
		goto dD
	}
	tx = bx
	ty = 2013
	goto dk
dE:
	j9 = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[42])))
	hI = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[48])))
	vD = *(*int32)(unsafe.Add(a, uint32(hI)+12))
	du = m.Env.X_PyDict_GetItem_KnownHash(m, vC, hI, vD)
	a = m.M
	if du == 0 {
		goto dF
	}
	ka = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < ka {
		bw = du
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = ka + 1
	bw = du
aU:
	vH = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[49])))
	vI = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(vI)+72))
	if ke == 0 {
		goto dG
	}
	vJ = m.T0[ke].(func(*base.Module, int32, int32) int32)(m, bw, kd)
	a = m.M
	dv = vJ
dH:
	if dv != 0 {
		goto dI
	}
	te = 2011
	tf = bw
	goto aP
aK:
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j6 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j6 + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	vA = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l0
	fe = 0
	aP = m.Env.PyObject_VectorcallMethod(m, vB, b+272, int32(-2147483646), fe)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j7 {
		goto aV
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j8
	if j8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aV:
	if aP != 0 {
		goto dw
	}
	ek = fe
	el = 2012
	goto i
dv:
	hG = 0
	dt = Fn6682(m, dc, hG, hG)
	a = m.M
	if dt == 0 {
		aL = 0
		tW = p
		tX = aL
		tY = dc
		tZ = aL
		t0 = aL
		t1 = aL
		t2 = jU
		t3 = aL
		t4 = aL
		t5 = aL
		t6 = aL
		t7 = aL
		t8 = aL
		t9 = aL
		ua = hG
		goto do
	}
	jV = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < jV {
		goto aW
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = jW
	if jW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dt
	vu = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = p
	aO = m.Env.PyObject_VectorcallMethod(m, vv, b+272, int32(-2147483646), int32(0))
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jX {
		goto aX
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jY
	if jY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aX:
	jZ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < jZ {
		goto aY
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = j0
	if j0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
aY:
	hH = 0
	if aO == hH {
		tw = hH
		goto aM
	}
	vw = m.G26
	if aO == vw {
		goto aZ
	}
	vx = m.G14
	if aO == vx {
		goto aZ
	}
	vy = m.G5
	if aO != vy {
		goto dK
	}
aZ:
	vz = m.G26
	j3 = base.B2i32(aO == vz)
dL:
	j4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < j4 {
		goto a0
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = j5
	if j5 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a0:
	if j3 == 0 {
		goto dE
	}
	goto aK
dK:
	j1 = 0
	j2 = m.Env.PyObject_IsTrue(m, aO)
	a = m.M
	if j1 <= j2 {
		j3 = j2
		goto dL
	}
	L = 0
	ck = b
	cl = L
	cm = L
	cn = L
	co = p
	cp = L
	cq = 2010
	cr = L
	cs = L
	ct = L
	cu = L
	cv = L
	cw = L
	cx = o
	cy = aO
	cz = j1
	cA = L
	cB = L
	cC = L
	cD = L
	goto h
dF:
	kb = m.Env.PyErr_Occurred(m)
	a = m.M
	if kb == 0 {
		goto dM
	}
	vE = m.G20
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	vG = m.Env.PyErr_GivenExceptionMatches(m, kb, vF)
	a = m.M
	if vG == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dM:
	kc = Fn6258(m, hI)
	a = m.M
	if kc == 0 {
		goto aN
	}
	bw = kc
	goto aU
dG:
	vK = m.Env.PyObject_GetAttr(m, bw, kd)
	a = m.M
	dv = vK
	goto dH
dI:
	kf = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kf {
		goto a1
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kg
	if kg != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a1:
	hJ = m.Env.PyDict_New(m)
	a = m.M
	if hJ == 0 {
		tb = 2011
		tc = 0
		td = dv
		goto aQ
	}
	bJ = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if bJ == 0 {
		ai = 0
		tg = ai
		th = ai
		ti = ai
		tj = ai
		tk = 2011
		tl = ai
		tm = ai
		tn = ai
		to = ai
		tp = ai
		tq = ai
		tr = hJ
		ts = dv
		tt = ai
		tu = ai
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+20)) = hJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = dv
	vL = m.G5
	ff = *(*int32)(unsafe.Add(a, uint32(vL)))
	if !(ff < 1073741824) {
		vM = m.G5
		*(*int32)(unsafe.Add(a, uint32(bJ)+24)) = vM
		cj = bJ
		goto e
	}
	kh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ)+24)) = kh
	*(*int32)(unsafe.Add(a, uint32(kh))) = ff + 1
	if ff == 1073741823 {
		cj = bJ
		goto e
	}
	vN = m.G5
	*(*int32)(unsafe.Add(a, uint32(vN))) = ff + 2
	cj = bJ
	goto e
dx:
	ki = 0
	kj = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if ki <= kj {
		kk = kj
		goto dy
	}
	tz = aP
	tA = 2012
	tB = ki
	goto dl
a2:
	ek = fe
	el = 2013
	goto i
dz:
	kw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v4 = m.G9
	v5 = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[52])))
	if kw == v4 {
		goto dN
	}
	v6 = m.G10
	if kw != v6 {
		goto dO
	}
dN:
	v7 = Fn6799(m, l1, kx)
	a = m.M
	aj = v7
dP:
	if aj != 0 {
		goto dQ
	}
	ek = fe
	el = 2014
	goto i
dA:
	kp = m.Env.PyErr_Occurred(m)
	a = m.M
	if kp == 0 {
		goto dR
	}
	vU = m.G20
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	vW = m.Env.PyErr_GivenExceptionMatches(m, kp, vV)
	a = m.M
	if vW == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dR:
	kq = Fn6258(m, hK)
	a = m.M
	if kq == 0 {
		goto a2
	}
	bx = kq
	goto aT
dB:
	v0 = m.Env.PyObject_GetAttr(m, bx, kr)
	a = m.M
	dx = v0
	goto dC
dD:
	kt = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kt {
		goto a3
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ku
	if ku != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a3:
	hL = m.Env.PyDict_New(m)
	a = m.M
	if hL == 0 {
		te = 2013
		tf = dx
		goto aP
	}
	bK = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if bK == 0 {
		ac = 0
		ub = hL
		uc = ac
		ud = ac
		ue = ac
		uf = ac
		ug = ac
		uh = 2013
		ui = ac
		uj = ac
		uk = ac
		ul = ac
		um = ac
		un = ac
		uo = ac
		up = ac
		uq = dx
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = hL
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = dx
	v1 = m.G5
	fg = *(*int32)(unsafe.Add(a, uint32(v1)))
	if !(fg < 1073741824) {
		v2 = m.G5
		*(*int32)(unsafe.Add(a, uint32(bK)+24)) = v2
		cj = bK
		goto e
	}
	kv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK)+24)) = kv
	*(*int32)(unsafe.Add(a, uint32(kv))) = fg + 1
	if fg == 1073741823 {
		cj = bK
		goto e
	}
	v3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(v3))) = fg + 2
	cj = bK
	goto e
dO:
	v8 = m.Env.PyObject_GetItem(m, l1, kx)
	a = m.M
	aj = v8
	goto dP
dQ:
	v9 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[53])))
	wa = m.G5
	if dy != wa {
		goto dS
	}
	wb = m.G5
	wc = m.G26
	if aj != wb {
		goto m
	}
	q = wc
n:
	kA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kA {
		goto a4
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kB
	if kB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a4:
	wl = m.G5
	kC = *(*int32)(unsafe.Add(a, uint32(wl)))
	if 1073741823 < kC {
		goto dT
	}
	wm = m.G5
	*(*int32)(unsafe.Add(a, uint32(wm))) = kC + 1
dT:
	kD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kD {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kD + 1
dU:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hN
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l0
	ak = m.Env.PyObject_VectorcallMethod(m, wo, b+272, int32(-2147483647), hN)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kE {
		goto a5
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kF
	if kF != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a5:
	wp = m.G5
	if ak != 0 {
		goto dV
	}
	by = 0
	be = b
	bf = by
	bg = by
	bh = by
	bi = p
	bj = hN
	bk = 2016
	bl = by
	bm = by
	bn = by
	bo = by
	bp = by
	bq = by
	br = wp
	bs = q
	bt = o
	goto c
m:
	kz = m.Env.PyObject_RichCompare(m, aj, dy, int32(2))
	a = m.M
	if kz != 0 {
		q = kz
		goto n
	}
	tb = 2014
	tc = 0
	td = aj
	goto aQ
dS:
	hM = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	wd = m.G25
	if hM == wd {
		goto m
	}
	we = m.G27
	if hM != we {
		goto dW
	}
	wf = m.G26
	if aj == dy {
		q = wf
		goto n
	}
	goto m
dW:
	wg = m.G33
	if hM != wg {
		goto m
	}
	wh = m.G26
	if aj == dy {
		q = wh
		goto n
	}
	wi = m.G14
	wj = m.G26
	wk = m.Env.PyUnicode_Equal(m, aj, dy)
	a = m.M
	if wk != 0 {
		goto dX
	}
	ky = wi
dY:
	q = ky
	goto n
dX:
	ky = wj
	goto dY
dV:
	kG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	wq = m.G11
	if kG == wq {
		goto dZ
	}
	wr = m.G13
	if kG != wr {
		goto d0
	}
dZ:
	kH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if kH <= 1073741823 {
		goto d1
	}
	fl = 0
	n = ak
	dz = 0
R:
	fm = b + 272 | 4
	kN = m.G5
	ww = m.G14
	wx = m.G26
	kO = base.B2i32(q == wx)
	aR = 0
	e = kN
	fn = aR
	fo = aR
	fp = aR
	fq = fl
	fr = aR
	fs = aR
	ft = aR
	fu = aR
	fv = aR
	fw = aR
	fx = aR
S:
	hQ = fn
	hR = fo
	hS = fp
	hT = fq
	hU = fr
	i = fs
	l = ft
	r = fu
	f = fv
	d = fw
	g = fx
a6:
	h = hU
	kP = hQ
	kQ = hT
	kR = hR
	kS = hS
d2:
	D = kP
	j = kR
	k = kS
	bV = kQ
d3:
	if dz != 0 {
		goto d4
	}
	wy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	wz = m.G11
	kT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if wy != wz {
		goto d5
	}
	if kT <= bV {
		goto o
	}
	wA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(wA+bV<<2)))
	kU = *(*int32)(unsafe.Add(a, uint32(hV)))
	if kU < 1073741824 {
		hX = hV
		kW = kU
		goto a7
	}
	hY = hV
a8:
	c = hY
	bN = bV + 1
d6:
	if D == 0 {
		goto T
	}
	lv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lv {
		goto T
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lw
	if lw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	lx = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[42])))
	h0 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[55])))
	w6 = *(*int32)(unsafe.Add(a, uint32(h0)+12))
	dB = m.Env.X_PyDict_GetItem_KnownHash(m, w5, h0, w6)
	a = m.M
	if dB == 0 {
		goto d7
	}
	ly = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < ly {
		bX = dB
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = ly + 1
	bX = dB
a9:
	lB = 0
	lC = m.Env.PyObject_IsInstance(m, c, bX)
	a = m.M
	if lC != -1 {
		goto d8
	}
	N = bX
	O = c
	P = lB
	Q = j
	R = k
	S = h
	T = 2017
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
a:
	s8 = 0
	dq = N
	gd = O
	ge = P
	gf = Q
	gg = R
	gh = S
	gi = T
	gj = U
	gk = V
	gl = W
	gm = X
	gn = Y
	gp = Z
	gq = aa
	gr = q
	gs = s8
	gt = ab
	gu = s8
	goto N
ba:
	cE = b
	cF = c
	cG = j
	cH = k
	cI = p
	cJ = h
	cK = s9
	cL = f
	cM = d
	cN = r
	cO = g
	cP = e
	cQ = q
	cR = o
	cS = ta
	cT = 0
	cU = n
	cV = i
	cW = l
	goto l
bb:
	s9 = 2017
	ta = 0
	goto ba
bc:
	if 1073741823 < hP {
		fl = fi
		n = fj
		dz = fk
		goto R
	}
	kM = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kM
	if kM != 0 {
		fl = fi
		n = fj
		dz = fk
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	fl = fi
	n = fj
	dz = fk
	goto R
d0:
	kK = 2016
	hO = 0
	ws = m.G5
	fh = m.Env.PyObject_GetIter(m, ak)
	a = m.M
	if fh == hO {
		tD = ak
		tE = hO
		tF = kK
		tG = ws
		tH = q
		goto dm
	}
	wt = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(wt)+112))
	wu = m.G5
	if kL != 0 {
		goto d9
	}
	aQ = 0
	N = ak
	O = hO
	P = aQ
	Q = aQ
	R = aQ
	S = aQ
	T = kK
	U = aQ
	V = aQ
	W = aQ
	X = aQ
	Y = aQ
	Z = aQ
	aa = wu
	ab = fh
	goto a
d1:
	kI = kH + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kI
	kJ = 0
	hP = kI
	fi = kJ
	fj = ak
	fk = kJ
	goto bc
d9:
	wv = *(*int32)(unsafe.Add(a, uint32(ak)))
	hP = wv
	fi = -1
	fj = fh
	fk = kL
	goto bc
U:
	s6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < s6 {
		goto bd
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = s7
	if s7 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bd:
	A5 = Fn6738(m)
	a = m.M
	if A5 != 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jm
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jn
	A6 = m.G1
	A7 = m.G34
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	A9 = m.Env.PyErr_Format(m, A8, A6+55460, b+224)
	a = m.M
ea:
	gv = c
	gw = jo
	gx = j
	gy = k
	gz = h
	gA = 2018
	gB = f
	gC = d
	gD = r
	gE = g
	gF = e
	gG = q
	gH = df
	gI = 0
	gJ = n
	gK = i
	gL = l
	goto aG
be:
	cE = b
	cF = c
	cG = al
	cH = z
	cI = p
	cJ = sY
	cK = sZ
	cL = s0
	cM = s1
	cN = s2
	cO = s3
	cP = e
	cQ = q
	cR = o
	cS = s4
	cT = s5
	cU = n
	cV = i
	cW = l
	goto l
V:
	sY = ji
	sZ = jj
	s0 = f
	s1 = d
	s2 = r
	s3 = g
	s4 = jk
	s5 = jl
	goto be
bf:
	sY = w
	sZ = sS
	s0 = sT
	s1 = sU
	s2 = sV
	s3 = bT
	s4 = sW
	s5 = sX
	goto be
bg:
	sS = sN
	sT = sO
	sU = sP
	sV = cd
	sW = sQ
	sX = sR
	goto bf
W:
	sN = 2023
	sO = f
	sP = d
	sQ = jh
	sR = 0
	goto bg
X:
	N = F
	O = c
	P = jf
	Q = al
	R = z
	S = w
	T = jg
	U = i
	V = l
	W = f
	X = d
	Y = cd
	Z = bT
	aa = e
	ab = n
	goto a
bh:
	gv = c
	gw = sB
	gx = sC
	gy = sD
	gz = sE
	gA = sF
	gB = sG
	gC = sH
	gD = sI
	gE = sJ
	gF = e
	gG = q
	gH = sK
	gI = 0
	gJ = n
	gK = sL
	gL = sM
	goto aG
bi:
	sx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sx {
		goto bj
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sy
	if sy != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bj:
	A1 = Fn6738(m)
	a = m.M
	if A1 != 0 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = sw
	sz = m.G1
	if ce != 0 {
		goto ec
	}
	sA = 29040
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = sz + sA
	A2 = m.G34
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)))
	A4 = m.Env.PyErr_Format(m, A3, sz+55460, b+176)
	a = m.M
eb:
	sB = ce
	sC = al
	sD = z
	sE = w
	sF = 2023
	sG = f
	sH = d
	sI = cd
	sJ = bT
	sK = 0
	sL = i
	sM = l
	goto bh
Y:
	ar = b
	as = c
	at = i4
	au = i5
	av = p
	aw = i6
	ax = i7
	ay = i8
	az = i9
	aA = ja
	aB = jb
	aC = e
	aD = q
	aE = o
	aF = 0
	aG = jc
	aH = n
	aI = jd
	aJ = je
	goto b
p:
	i4 = f2
	i5 = f3
	i6 = f4
	i7 = f5
	i8 = f8
	i9 = f9
	ja = ga
	jb = gb
	jc = gc
	jd = f6
	je = f7
	goto Y
bk:
	f2 = sl
	f3 = sm
	f4 = sn
	f5 = so
	f6 = sp
	f7 = sq
	f8 = su
	f9 = sv
	ga = sr
	gb = ss
	gc = st
	goto p
j:
	sl = G
	sm = H
	sn = I
	so = ej
	sp = J
	sq = K
	sr = t
	ss = u
	st = 0
	su = s
	sv = x
	goto bk
bl:
	ej = 2047
	goto j
bm:
	em = b
	en = c
	eo = G
	ep = H
	eq = p
	er = I
	es = sj
	et = s
	eu = x
	ev = t
	ew = u
	ex = e
	ey = q
	ez = o
	eA = sk
	eB = 0
	eC = rp
	eD = n
	eE = J
	eF = K
	goto aH
Z:
	eY = b
	eZ = c
	e0 = G
	e1 = H
	e2 = dn
	e3 = p
	e4 = I
	e5 = J
	e6 = K
	e7 = s
	e8 = x
	e9 = t
	fa = u
	fb = e
	fc = q
	fd = o
	goto y
bn:
	ej = 2049
	goto j
ee:
	ej = 2050
	goto j
aa:
	goto ee
ef:
	ci = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ci != 0 {
		goto eg
	}
	ej = 2052
	goto j
f:
	rh = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[42])))
	iZ = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[48])))
	Ax = *(*int32)(unsafe.Add(a, uint32(iZ)+12))
	ef = m.Env.X_PyDict_GetItem_KnownHash(m, Aw, iZ, Ax)
	a = m.M
	if ef == 0 {
		goto eh
	}
	ri = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < ri {
		bG = ef
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = ri + 1
	bG = ef
bo:
	AB = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[56])))
	AC = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	rm = *(*int32)(unsafe.Add(a, uint32(AC)+72))
	if rm == 0 {
		goto ei
	}
	AD = m.T0[rm].(func(*base.Module, int32, int32) int32)(m, bG, rl)
	a = m.M
	cg = AD
ej:
	if cg != 0 {
		goto ek
	}
	rJ = bG
	rK = 2047
	rL = 0
el:
	rM = 0
	aW = c
	aX = rJ
	aY = G
	aZ = H
	a0 = I
	a1 = rK
	a2 = s
	a3 = x
	a4 = t
	a5 = u
	a6 = e
	a7 = q
	a8 = rM
	a9 = rL
	ba = rM
	bb = n
	bc = J
	bd = K
	goto d
em:
	z3 = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[57])))
	z4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qr = *(*int32)(unsafe.Add(a, uint32(z4)+72))
	if qr == 0 {
		goto en
	}
	z5 = m.T0[qr].(func(*base.Module, int32, int32) int32)(m, c, qq)
	a = m.M
	bT = z5
eo:
	if bT != 0 {
		goto ep
	}
	ji = w
	jj = 2021
	jk = de
	jl = 0
	goto V
bp:
	qo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < qo {
		goto bq
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = qp
	if qp != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bq:
	if qn == 0 {
		h = w
		kP = c
		kQ = bN
		kR = al
		kS = z
		goto d2
	}
	goto em
ab:
	f2 = j
	f3 = k
	f4 = h
	f5 = iQ
	f6 = i
	f7 = l
	f8 = f
	f9 = d
	ga = r
	gb = g
	gc = 0
	goto p
br:
	iQ = 2025
	goto ab
q:
	ar = b
	as = c
	at = j
	au = k
	av = p
	aw = h
	ax = fV
	ay = f
	az = d
	aA = fW
	aB = g
	aC = e
	aD = q
	aE = o
	aF = fX
	aG = fY
	aH = n
	aI = i
	aJ = l
	goto b
bs:
	qh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qh {
		goto bt
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qi
	if qi != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bt:
	qj = 2026
	qk = 0
	zZ = Fn6738(m)
	a = m.M
	if zZ != 0 {
		fV = qj
		fW = r
		fX = qk
		fY = bO
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = qg
	ql = m.G1
	if bO != 0 {
		goto eq
	}
	qm = 29040
er:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ql + qm
	z0 = m.G34
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	z2 = m.Env.PyErr_Format(m, z1, ql+55460, b+128)
	a = m.M
	fV = qj
	fW = r
	fX = qk
	fY = bO
	goto q
es:
	x1 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[57])))
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(x2)+72))
	if ng == 0 {
		goto et
	}
	x3 = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, c, nf)
	a = m.M
	bR = x3
eu:
	if bR != 0 {
		goto ev
	}
	iQ = 2029
	goto ab
k:
	if d == 0 {
		goto ac
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m5 {
		goto ac
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m6
	if m6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if f == 0 {
		goto ad
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < m7 {
		goto ad
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = m8
	if m8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	m9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m9 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = m9 + 1
ew:
	if g == 0 {
		goto ae
	}
	na = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < na {
		goto ae
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nb
	if nb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	xV = m.G5
	nc = *(*int32)(unsafe.Add(a, uint32(xV)))
	if 1073741823 < nc {
		goto ex
	}
	xW = m.G5
	*(*int32)(unsafe.Add(a, uint32(xW))) = nc + 1
ex:
	xX = m.G5
	if r != 0 {
		goto ey
	}
	G = j
	H = k
	I = h
	J = i
	K = l
	t = xX
	s = bP
	x = bQ
	u = c
	goto f
bu:
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
	bP = m3
	bQ = m4
	goto k
ez:
	m0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < m0 {
		bP = dL
		bQ = bO
		goto k
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = m1
	if m1 != 0 {
		bP = dL
		bQ = bO
		goto k
	}
	m2 = am
	m3 = dL
	m4 = bO
	goto bu
bv:
	aW = c
	aX = mV
	aY = j
	aZ = k
	a0 = h
	a1 = mW
	a2 = f
	a3 = d
	a4 = r
	a5 = g
	a6 = e
	a7 = q
	a8 = mX
	a9 = mY
	ba = mZ
	bb = n
	bc = i
	bd = l
	goto d
eA:
	ms = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[42])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[58])))
	xC = *(*int32)(unsafe.Add(a, uint32(h6)+12))
	dH = m.Env.X_PyDict_GetItem_KnownHash(m, xB, h6, xC)
	a = m.M
	if dH == 0 {
		goto eB
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < mt {
		bZ = dH
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = mt + 1
	bZ = dH
bw:
	mw = m.Env.PyObject_IsInstance(m, c, bZ)
	a = m.M
	if mw != -1 {
		goto eC
	}
	N = bZ
	O = c
	P = lB
	Q = j
	R = k
	S = h
	T = 2025
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
eD:
	mk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mk {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = mk + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = z
	w = m.Env.PyObject_VectorcallMethod(m, xw, b+272, int32(-2147483646), int32(0))
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ml {
		goto bx
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mm
	if mm != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bx:
	if w != 0 {
		goto eF
	}
	ji = h
	jj = 2019
	jk = de
	jl = 0
	goto V
o:
	k0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < k0 {
		goto by
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = k1
	if k1 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
by:
	wE = m.G5
	if e == wE {
		goto eG
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dA == 3 {
		goto eH
	}
	if dA < 4 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 3
	wF = m.G1
	wG = m.G34
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = m.Env.PyErr_Format(m, wH, wF+106415, b+240)
	a = m.M
	be = b
	bf = D
	bg = j
	bh = k
	bi = p
	bj = h
	bk = 2054
	bl = i
	bm = l
	bn = f
	bo = d
	bp = r
	bq = g
	br = e
	bs = q
	bt = o
	goto c
d4:
	kX = m.T0[dz].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if kX != 0 {
		c = kX
		bN = bV
		goto d6
	}
	kY = m.Env.PyErr_Occurred(m)
	a = m.M
	if kY == 0 {
		goto o
	}
	wB = m.G15
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = Fn6292(m, kY, wC)
	a = m.M
	if wD != 0 {
		goto eJ
	}
	kZ = 0
	cE = b
	cF = D
	cG = j
	cH = k
	cI = p
	cJ = h
	cK = 2016
	cL = f
	cM = d
	cN = r
	cO = g
	cP = e
	cQ = q
	cR = o
	cS = kZ
	cT = kZ
	cU = n
	cV = i
	cW = l
	goto l
a7:
	*(*int32)(unsafe.Add(a, uint32(hX))) = kW + 1
	hY = hX
	goto a8
d5:
	if kT <= bV {
		goto o
	}
	hW = *(*int32)(unsafe.Add(a, uint32(n+16+bV<<2)))
	kV = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < kV {
		hY = hW
		goto a8
	}
	hX = hW
	kW = kV
	goto a7
eJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
eK:
	lo = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lo {
		goto bz
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lp
	if lp != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bz:
	w0 = m.G5
	hZ = m.Env.PyDict_New(m)
	a = m.M
	if hZ != 0 {
		goto eL
	}
	lq = w0
	lr = 0
eM:
	ls = 0
	aW = D
	aX = fA
	aY = j
	aZ = k
	a0 = h
	a1 = 2056
	a2 = f
	a3 = d
	a4 = r
	a5 = g
	a6 = lq
	a7 = q
	a8 = ls
	a9 = 0
	ba = lr
	bb = ls
	bc = i
	bd = l
	goto d
bA:
	gM = b
	gN = D
	gO = j
	gP = k
	gQ = p
	gR = h
	gS = lh
	gT = li
	gU = d
	gV = lj
	gW = lk
	gX = ll
	gY = q
	gZ = o
	g0 = lm
	g1 = ln
	g2 = i
	g3 = l
	goto dq
eG:
	wS = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[48])))
	wU = m.G5
	bM = Fn6228(m, wT)
	a = m.M
	if bM != 0 {
		goto eN
	}
	be = b
	bf = D
	bg = j
	bh = k
	bi = p
	bj = h
	bk = 2056
	bl = i
	bm = l
	bn = f
	bo = d
	bp = r
	bq = g
	br = wU
	bs = q
	bt = o
	goto c
eH:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < k5 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = k5 + 1
eO:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	k6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < k6 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = k6 + 1
eP:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	k7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < k7 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = k7 + 1
eQ:
	Fn6160(m, f)
	a = m.M
	Fn6160(m, g)
	a = m.M
	Fn6160(m, r)
	a = m.M
	wM = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[48])))
	bL = Fn6228(m, wN)
	a = m.M
	if bL != 0 {
		goto eR
	}
	be = b
	bf = D
	bg = j
	bh = k
	bi = p
	bj = h
	bk = 2055
	bl = i
	bm = l
	bn = bz
	bo = d
	bp = bB
	bq = bA
	br = e
	bs = q
	bt = o
	goto c
eI:
	k2 = 2054
	if dA < 0 {
		be = b
		bf = D
		bg = j
		bh = k
		bi = p
		bj = h
		bk = k2
		bl = i
		bm = l
		bn = f
		bo = d
		bp = r
		bq = g
		br = e
		bs = q
		bt = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dA
	k3 = m.G1
	if dA == 1 {
		goto eS
	}
	k4 = 29040
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = k3 + k4
	wJ = m.G34
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = m.Env.PyErr_Format(m, wK, k3+55460, b+256)
	a = m.M
	be = b
	bf = D
	bg = j
	bh = k
	bi = p
	bj = h
	bk = k2
	bl = i
	bm = l
	bn = f
	bo = d
	bp = r
	bq = g
	br = e
	bs = q
	bt = o
	goto c
eS:
	k4 = 106951
	goto eT
eR:
	wO = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[60])))
	wP = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(wP)+72))
	if k9 == 0 {
		goto eU
	}
	wQ = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, bL, k8)
	a = m.M
	fy = wQ
eV:
	if fy != 0 {
		goto eW
	}
	lh = 2055
	li = bz
	lj = bB
	lk = bA
	ll = e
	lm = 0
	ln = bL
	goto bA
eU:
	wR = m.Env.PyObject_GetAttr(m, bL, k8)
	a = m.M
	fy = wR
	goto eV
eW:
	la = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < la {
		goto bB
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lb
	if lb != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bB:
	dd = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if dd == 0 {
		fz = 0
		aW = D
		aX = fy
		aY = j
		aZ = k
		a0 = h
		a1 = 2055
		a2 = bz
		a3 = d
		a4 = bB
		a5 = bA
		a6 = e
		a7 = q
		a8 = fz
		a9 = fz
		ba = fz
		bb = fz
		bc = i
		bd = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(dd)+16)) = fy
	lc = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lc {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = lc + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(dd)+20)) = bz
	ld = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ld {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ld + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(dd)+24)) = bA
	le = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < le {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = le + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(dd)+28)) = bB
	eY = b
	eZ = D
	e0 = j
	e1 = k
	e2 = dd
	e3 = p
	e4 = h
	e5 = i
	e6 = l
	e7 = bz
	e8 = d
	e9 = bB
	fa = bA
	fb = e
	fc = q
	fd = o
	goto y
eN:
	wV = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[49])))
	wW = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(wW)+72))
	if lg == 0 {
		goto e0
	}
	wX = m.T0[lg].(func(*base.Module, int32, int32) int32)(m, bM, lf)
	a = m.M
	fA = wX
e1:
	wZ = m.G5
	if fA != 0 {
		goto eK
	}
	lh = 2056
	li = f
	lj = r
	lk = g
	ll = wZ
	lm = 0
	ln = bM
	goto bA
e0:
	wY = m.Env.PyObject_GetAttr(m, bM, lf)
	a = m.M
	fA = wY
	goto e1
e2:
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = hZ
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = fA
	w2 = m.G5
	fB = *(*int32)(unsafe.Add(a, uint32(w2)))
	if fB < 1073741824 {
		goto e3
	}
	w3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW)+24)) = w3
bC:
	lu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW)+28)) = lu
	eY = b
	eZ = D
	e0 = j
	e1 = k
	e2 = bW
	e3 = p
	e4 = h
	e5 = i
	e6 = l
	e7 = f
	e8 = d
	e9 = r
	fa = g
	fb = lu
	fc = q
	fd = o
	goto y
eL:
	w1 = m.G5
	bW = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if bW != 0 {
		goto e2
	}
	lq = w1
	lr = hZ
	goto eM
e3:
	lt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW)+24)) = lt
	*(*int32)(unsafe.Add(a, uint32(lt))) = fB + 1
	if fB == 1073741823 {
		goto bC
	}
	w4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(w4))) = fB + 2
	goto bC
d7:
	lz = m.Env.PyErr_Occurred(m)
	a = m.M
	if lz == 0 {
		goto e4
	}
	w7 = m.G20
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	w9 = m.Env.PyErr_GivenExceptionMatches(m, lz, w8)
	a = m.M
	if w9 == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e4:
	lA = Fn6258(m, h0)
	a = m.M
	if lA == 0 {
		goto bb
	}
	bX = lA
	goto a9
d8:
	lD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < lD {
		goto bD
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = lE
	if lE != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bD:
	if lC == 0 {
		goto eA
	}
	xa = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[61])))
	xb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(xb)+72))
	if lG == 0 {
		goto e5
	}
	xc = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, c, lF)
	a = m.M
	v = xc
e6:
	de = 0
	if v != 0 {
		goto e7
	}
	s9 = 2018
	ta = de
	goto ba
e5:
	xd = m.Env.PyObject_GetAttr(m, c, lF)
	a = m.M
	v = xd
	goto e6
e7:
	lH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	xe = m.G13
	if lH == xe {
		goto e8
	}
	xf = m.G11
	if lH != xf {
		goto e9
	}
	lI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if lI != 3 {
		dC = lI
		goto bE
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lK = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lK {
		h1 = lJ
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = lK + 1
	xg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h1 = xg
fa:
	fD = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < lL {
		lM = h1
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lL + 1
	xh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	lM = xh
fb:
	h2 = *(*int32)(unsafe.Add(a, uint32(lM)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(h2)))
	if lN <= 1073741823 {
		lV = fD
		lW = lN
		h5 = h2
		lX = fC
		goto bF
	}
	dD = fD
	dE = h2
	dF = fC
bG:
	lY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lY {
		bY = dD
		al = dE
		z = dF
		goto r
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lZ
	if lZ == 0 {
		l7 = v
		l8 = dD
		l9 = dE
		ma = dF
		goto bH
	}
	bY = dD
	al = dE
	z = dF
r:
	if k == 0 {
		goto af
	}
	mb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mb {
		goto af
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = mc
	if mc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	if j == 0 {
		goto ag
	}
	md = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < md {
		goto ag
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = me
	if me != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	mf = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mf {
		goto bI
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = mg
	if mg != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bI:
	if kO|(base.B2i32(q == ww)|base.B2i32(q == kN)) != 0 {
		mj = kO
		goto bJ
	}
	mh = 0
	mi = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if mh <= mi {
		mj = mi
		goto bJ
	}
	ji = h
	jj = 2019
	jk = 0
	jl = mh
	goto V
bH:
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
	bY = l8
	al = l9
	z = ma
	goto r
fc:
	l2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < l2 {
		goto bK
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = l3
	if l3 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bK:
	xp = m.G1
	l4 = 0
	xq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(xq)+112))
	df = m.T0[fG].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	if df != 0 {
		goto fd
	}
	jm = 0
	jn = xp + 29040
	jo = l4
	goto U
bL:
	N = v
	O = c
	P = 0
	Q = j
	R = k
	S = h
	T = 2018
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
e9:
	ad = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if ad != 0 {
		goto fc
	}
	goto bL
bF:
	*(*int32)(unsafe.Add(a, uint32(h5))) = lW + 1
	dD = lV
	dE = h5
	dF = lX
	goto bG
fe:
	fE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < lS {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = lS + 1
ff:
	fF = *(*int32)(unsafe.Add(a, uint32(v)+20))
	lT = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < lT {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = lT + 1
fg:
	h4 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	lU = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741824 <= lU {
		dD = fF
		dE = h4
		dF = fE
		goto bG
	}
	lV = fF
	lW = lU
	h5 = h4
	lX = fE
	goto bF
bE:
	if dC < 4 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 3
	xi = m.G1
	xj = m.G34
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	xl = m.Env.PyErr_Format(m, xk, xi+106415, b+192)
	a = m.M
	goto bL
e8:
	lO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if lO == 3 {
		goto fe
	}
	dC = lO
	goto bE
fh:
	h3 = 0
	lP = 2018
	if dC < h3 {
		N = v
		O = c
		P = h3
		Q = j
		R = k
		S = h
		T = lP
		U = i
		V = l
		W = f
		X = d
		Y = r
		Z = g
		aa = e
		ab = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dC
	lQ = m.G1
	if dC == 1 {
		goto fi
	}
	lR = 29040
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lQ + lR
	xm = m.G34
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	xo = m.Env.PyErr_Format(m, xn, lQ+55460, b+208)
	a = m.M
	N = v
	O = c
	P = h3
	Q = j
	R = k
	S = h
	T = lP
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
fi:
	lR = 106951
	goto fj
fd:
	xr = m.G1
	dg = m.T0[fG].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	if dg == 0 {
		jm = 1
		jn = xr + 106951
		jo = l4
		goto U
	}
	xs = m.G1
	dG = m.T0[fG].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	if dG == 0 {
		jm = 2
		jn = xs + 29040
		jo = dg
		goto U
	}
	xt = m.T0[fG].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	xu = Fn6741(m, xt, 3)
	a = m.M
	if !(0 <= xu) {
		mV = dg
		mW = 2018
		mX = df
		mY = ad
		mZ = dG
		goto bv
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < l5 {
		bY = dg
		al = dG
		z = df
		goto r
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = l6
	if l6 != 0 {
		bY = dg
		al = dG
		z = df
		goto r
	}
	l7 = ad
	l8 = dg
	l9 = dG
	ma = df
	goto bH
bJ:
	if mj == 0 {
		D = c
		j = al
		k = z
		bV = bN
		goto d3
	}
	goto eD
eF:
	mn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mn {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = mn + 1
fk:
	if h == 0 {
		goto ah
	}
	mo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mo {
		goto ah
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mp
	if mp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	xx = m.G26
	if w == xx {
		goto bM
	}
	xy = m.G14
	if w == xy {
		goto bM
	}
	xz = m.G5
	if w != xz {
		goto fl
	}
bM:
	xA = m.G26
	qn = base.B2i32(w == xA)
	goto bp
fl:
	mq = 0
	mr = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if mq <= mr {
		qn = mr
		goto bp
	}
	N = w
	O = c
	P = mq
	Q = al
	R = z
	S = w
	T = 2019
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
eB:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto fm
	}
	xD = m.G20
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = m.Env.PyErr_GivenExceptionMatches(m, mu, xE)
	a = m.M
	if xF == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fm:
	mv = Fn6258(m, h6)
	a = m.M
	if mv == 0 {
		goto br
	}
	bZ = mv
	goto bw
eC:
	mx = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < mx {
		goto bN
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = my
	if my != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bN:
	if mw == 0 {
		goto es
	}
	mz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mz {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mz + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	xG = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c
	A = m.Env.PyObject_VectorcallMethod(m, xH, b+272, int32(-2147483646), int32(0))
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mA {
		goto bO
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mB
	if mB != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bO:
	if A == 0 {
		iQ = 2026
		goto ab
	}
	mC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	xI = m.G13
	if mC == xI {
		goto fo
	}
	xJ = m.G11
	if mC != xJ {
		goto fp
	}
	mD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if mD != 2 {
		dI = mD
		goto bP
	}
	mE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < mF {
		mG = mE
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = mF + 1
	xK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	mG = xK
fq:
	h7 = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(h7)))
	if mH <= 1073741823 {
		mO = mH
		ia = h7
		mP = fH
		goto bQ
	}
	dJ = h7
	dK = fH
bR:
	mQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mQ {
		bP = dJ
		bQ = dK
		goto k
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = mR
	if mR == 0 {
		m2 = A
		m3 = dJ
		m4 = dK
		goto bu
	}
	bP = dJ
	bQ = dK
	goto k
fr:
	mS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mS {
		goto bS
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = mT
	if mT != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bS:
	xS = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(xS)+112))
	bO = m.T0[ib].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	if bO != 0 {
		goto fs
	}
	qg = 0
	goto bs
bT:
	N = A
	O = c
	P = 0
	Q = j
	R = k
	S = h
	T = 2026
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
fp:
	am = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if am != 0 {
		goto fr
	}
	goto bT
bQ:
	*(*int32)(unsafe.Add(a, uint32(ia))) = mO + 1
	dJ = ia
	dK = mP
	goto bR
ft:
	fI = *(*int32)(unsafe.Add(a, uint32(A)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < mM {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = mM + 1
fu:
	h9 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	mN = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741824 <= mN {
		dJ = h9
		dK = fI
		goto bR
	}
	mO = mN
	ia = h9
	mP = fI
	goto bQ
bP:
	if dI < 3 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	xL = m.G1
	xM = m.G34
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	xO = m.Env.PyErr_Format(m, xN, xL+106415, b+96)
	a = m.M
	goto bT
fo:
	mI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if mI == 2 {
		goto ft
	}
	dI = mI
	goto bP
fv:
	h8 = 0
	mJ = 2026
	if dI < h8 {
		N = A
		O = c
		P = h8
		Q = j
		R = k
		S = h
		T = mJ
		U = i
		V = l
		W = f
		X = d
		Y = r
		Z = g
		aa = e
		ab = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dI
	mK = m.G1
	if dI == 1 {
		goto fw
	}
	mL = 29040
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mK + mL
	xP = m.G34
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	xR = m.Env.PyErr_Format(m, xQ, mK+55460, b+112)
	a = m.M
	N = A
	O = c
	P = h8
	Q = j
	R = k
	S = h
	T = mJ
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
fw:
	mL = 106951
	goto fx
fs:
	dL = m.T0[ib].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	if dL == 0 {
		qg = 1
		goto bs
	}
	mU = 0
	xT = m.T0[ib].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	xU = Fn6741(m, xT, 2)
	a = m.M
	if mU <= xU {
		goto ez
	}
	mV = dL
	mW = 2026
	mX = am
	mY = mU
	mZ = bO
	goto bv
ey:
	nd = *(*int32)(unsafe.Add(a, uint32(r)))
	xY = m.G5
	if !(nd <= 1073741823) {
		G = j
		H = k
		I = h
		J = i
		K = l
		t = xY
		s = bP
		x = bQ
		u = c
		goto f
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ne
	xZ = m.G5
	if ne != 0 {
		G = j
		H = k
		I = h
		J = i
		K = l
		t = xZ
		s = bP
		x = bQ
		u = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	x0 = m.G5
	G = j
	H = k
	I = h
	J = i
	K = l
	t = x0
	s = bP
	x = bQ
	u = c
	goto f
et:
	x4 = m.Env.PyObject_GetAttr(m, c, nf)
	a = m.M
	bR = x4
	goto eu
ev:
	nh = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[42])))
	ic = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[63])))
	x6 = *(*int32)(unsafe.Add(a, uint32(ic)+12))
	dM = m.Env.X_PyDict_GetItem_KnownHash(m, x5, ic, x6)
	a = m.M
	if dM == 0 {
		goto fy
	}
	ni = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < ni {
		b0 = dM
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = ni + 1
	b0 = dM
bU:
	nl = m.Env.PyObject_IsInstance(m, bR, b0)
	a = m.M
	if nl != -1 {
		goto fz
	}
	N = bR
	O = c
	P = b0
	Q = j
	R = k
	S = h
	T = 2029
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
bV:
	N = bR
	O = c
	P = 0
	Q = j
	R = k
	S = h
	T = 2029
	U = i
	V = l
	W = f
	X = d
	Y = r
	Z = g
	aa = e
	ab = n
	goto a
fy:
	nj = m.Env.PyErr_Occurred(m)
	a = m.M
	if nj == 0 {
		goto fA
	}
	x7 = m.G20
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = m.Env.PyErr_GivenExceptionMatches(m, nj, x8)
	a = m.M
	if x9 == 0 {
		goto bV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fA:
	nk = Fn6258(m, ic)
	a = m.M
	if nk == 0 {
		goto bV
	}
	b0 = nk
	goto bU
fz:
	nm = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nm {
		goto bW
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = nn
	if nn != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bW:
	no = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < no {
		goto bX
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = np
	if np != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bX:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if nl == 0 {
		goto fB
	}
	if 1073741823 < fJ {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fJ + 1
fC:
	if r == 0 {
		goto ai
	}
	nq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nq {
		goto ai
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nr
	if nr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	ns = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[42])))
	id = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[64])))
	yb = *(*int32)(unsafe.Add(a, uint32(id)+12))
	dN = m.Env.X_PyDict_GetItem_KnownHash(m, ya, id, yb)
	a = m.M
	if dN == 0 {
		goto fD
	}
	nt = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nt {
		bC = dN
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = nt + 1
	bC = dN
bY:
	yf = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	yg = m.G32
	if yf == yg {
		goto fE
	}
	dO = bC
	dh = 0
	nA = b + 276
	nB = -2147483647
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dh
	nC = 0
	y = Fn6235(m, dO, nA, nB, nC)
	a = m.M
	if dh == nC {
		goto aj
	}
	nD = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < nD {
		goto aj
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = nE
	if nE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aj:
	nF = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < nF {
		goto bZ
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = nG
	if nG != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bZ:
	ih = 0
	if y != 0 {
		goto fG
	}
	nY = 2031
	nZ = l
fH:
	ar = b
	as = c
	at = j
	au = k
	av = p
	aw = h
	ax = nY
	ay = f
	az = d
	aA = c
	aB = g
	aC = e
	aD = q
	aE = o
	aF = ih
	aG = 0
	aH = n
	aI = i
	aJ = nZ
	goto b
b0:
	f2 = j
	f3 = k
	f4 = h
	f5 = 2031
	f6 = i
	f7 = l
	f8 = f
	f9 = d
	ga = c
	gb = g
	gc = 0
	goto p
b1:
	ar = b
	as = c
	at = j
	au = k
	av = p
	aw = h
	ax = 2033
	ay = f
	az = d
	aA = c
	aB = g
	aC = e
	aD = q
	aE = o
	aF = ih
	aG = y
	aH = n
	aI = i
	aJ = y
	goto b
b2:
	qf = 0
	dq = b1
	gd = c
	ge = qf
	gf = j
	gg = k
	gh = h
	gi = 2033
	gj = i
	gk = y
	gl = f
	gm = d
	gn = c
	gp = g
	gq = e
	gr = q
	gs = qf
	gt = n
	gu = y
	goto N
b3:
	ar = b
	as = c
	at = j
	au = k
	av = p
	aw = h
	ax = 2035
	ay = f
	az = d
	aA = c
	aB = g
	aC = e
	aD = q
	aE = o
	aF = ih
	aG = 0
	aH = n
	aI = aS
	aJ = y
	goto b
ak:
	d4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	p3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = p3
	Fn6160(m, iK)
	a = m.M
	Fn6160(m, iL)
	a = m.M
	Fn6160(m, p3)
	a = m.M
	Fn6160(m, iI)
	a = m.M
	Fn6160(m, iJ)
	a = m.M
	Fn6760(m, d4, b+304, b+300, b+296)
	a = m.M
	Fn6697(m, d4, b+316, b+312, b+308)
	a = m.M
	p4 = 2039
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[65])))
	bE = Fn6228(m, zI)
	a = m.M
	if bE != 0 {
		goto fI
	}
	iO = p4
	iP = 0
b4:
	zT = *(*int32)(unsafe.Add(a, uint32(b)+304))
	zU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	zV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn6707(m, d4, zT, zU, zV)
	a = m.M
	zW = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn6160(m, zW)
	a = m.M
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cc
	zX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn6160(m, zX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cc
	zY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn6160(m, zY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cc
	ar = b
	as = c
	at = j
	au = k
	av = p
	aw = h
	ax = iO
	ay = f
	az = d
	aA = c
	aB = g
	aC = e
	aD = q
	aE = o
	aF = cc
	aG = iP
	aH = n
	aI = aS
	aJ = y
	goto b
s:
	iI = fP
	iJ = fQ
	iK = 0
	iL = fR
	goto ak
b5:
	iH = 0
	fP = iH
	fQ = iH
	fR = iH
	goto s
b6:
	pY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pY {
		goto b7
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = pZ
	if pZ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b7:
	zD = Fn6738(m)
	a = m.M
	if zD != 0 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pX
	p0 = m.G1
	if b3 != 0 {
		goto fK
	}
	p1 = 29040
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p0 + p1
	zE = m.G34
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	zG = m.Env.PyErr_Format(m, zF, p0+55460, b+80)
	a = m.M
fJ:
	p2 = 0
	iI = p2
	iJ = p2
	iK = b3
	iL = 0
	goto ak
al:
	i4 = j
	i5 = k
	i6 = h
	i7 = iF
	i8 = b4
	i9 = b5
	ja = c
	jb = g
	jc = iG
	jd = aS
	je = y
	goto Y
b8:
	iF = 2039
	iG = 0
	goto al
b9:
	N = aT
	O = c
	P = 0
	Q = j
	R = k
	S = h
	T = 2040
	U = aS
	V = y
	W = b4
	X = b5
	Y = c
	Z = g
	aa = e
	ab = n
	goto a
ca:
	G = j
	H = k
	I = h
	J = pS
	K = pT
	t = c
	s = pU
	x = pV
	u = pW
	goto f
t:
	pS = aS
	pT = y
	pU = b4
	pV = b5
	pW = iv
	goto ca
fB:
	if 1073741823 < fJ {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fJ + 1
fM:
	Fn6160(m, r)
	a = m.M
	pb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pb {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = pb + 1
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	y8 = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c
	E = m.Env.PyObject_VectorcallMethod(m, y9, b+272, int32(-2147483646), int32(0))
	a = m.M
	pc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pc {
		goto cb
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = pd
	if pd != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cb:
	pe = 0
	if E != 0 {
		goto fO
	}
	f2 = j
	f3 = k
	f4 = h
	f5 = 2045
	f6 = i
	f7 = l
	f8 = f
	f9 = d
	ga = c
	gb = g
	gc = pe
	goto p
fD:
	nu = m.Env.PyErr_Occurred(m)
	a = m.M
	if nu == 0 {
		goto fP
	}
	yc = m.G20
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = m.Env.PyErr_GivenExceptionMatches(m, nu, yd)
	a = m.M
	if ye == 0 {
		goto b0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fP:
	nv = Fn6258(m, id)
	a = m.M
	if nv == 0 {
		goto b0
	}
	bC = nv
	goto bY
fE:
	ie = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	nw = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < nw {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = nw + 1
fQ:
	nx = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < nx {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = nx + 1
fR:
	ny = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ny {
		goto cc
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = nz
	if nz != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cc:
	dO = ie
	dh = ig
	nA = b + 272
	nB = 2
	goto fF
fS:
	if i == 0 {
		goto am
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n0 {
		goto am
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = n1
	if n1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
am:
	n2 = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[42])))
	ik = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[66])))
	yu = *(*int32)(unsafe.Add(a, uint32(ik)+12))
	dR = m.Env.X_PyDict_GetItem_KnownHash(m, yt, ik, yu)
	a = m.M
	if dR == 0 {
		goto fT
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < n3 {
		b2 = dR
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = n3 + 1
	b2 = dR
cd:
	n6 = 0
	yy = m.Env.PyObject_SetItem(m, y, b2, c)
	a = m.M
	if n6 <= yy {
		goto fU
	}
	n7 = 0
	aW = c
	aX = b2
	aY = j
	aZ = k
	a0 = h
	a1 = 2035
	a2 = f
	a3 = d
	a4 = c
	a5 = g
	a6 = e
	a7 = q
	a8 = n7
	a9 = n6
	ba = n7
	bb = n
	bc = aS
	bd = y
	goto d
fG:
	if l == 0 {
		goto an
	}
	nH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nH {
		goto an
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nI
	if nI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	nJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nJ {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = nJ + 1
fV:
	nK = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[42])))
	ii = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[66])))
	yi = *(*int32)(unsafe.Add(a, uint32(ii)+12))
	dP = m.Env.X_PyDict_GetItem_KnownHash(m, yh, ii, yi)
	a = m.M
	if dP == 0 {
		goto fW
	}
	nL = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < nL {
		b1 = dP
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = nL + 1
	b1 = dP
ce:
	nO = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[42])))
	ij = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[67])))
	yn = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	dQ = m.Env.X_PyDict_GetItem_KnownHash(m, ym, ij, yn)
	a = m.M
	if dQ == 0 {
		goto fX
	}
	nP = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < nP {
		di = dQ
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = nP + 1
	di = dQ
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b1
	yr = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = y
	aS = m.Env.PyObject_VectorcallMethod(m, ys, b+272, int32(-2147483645), int32(0))
	a = m.M
	nS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nS {
		goto cg
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nT
	if nT != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cg:
	nU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < nU {
		goto ch
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = nV
	if nV != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ch:
	nW = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < nW {
		goto ci
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = nX
	if nX != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ci:
	if aS != 0 {
		goto fS
	}
	nY = 2032
	nZ = y
	goto fH
fW:
	nM = m.Env.PyErr_Occurred(m)
	a = m.M
	if nM == 0 {
		goto fY
	}
	yj = m.G20
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	yl = m.Env.PyErr_GivenExceptionMatches(m, nM, yk)
	a = m.M
	if yl == 0 {
		goto b1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fY:
	nN = Fn6258(m, ii)
	a = m.M
	if nN == 0 {
		goto b1
	}
	b1 = nN
	goto ce
fX:
	nQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if nQ == 0 {
		goto fZ
	}
	yo = m.G20
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	yq = m.Env.PyErr_GivenExceptionMatches(m, nQ, yp)
	a = m.M
	if yq == 0 {
		goto b2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fZ:
	nR = Fn6258(m, ij)
	a = m.M
	if nR == 0 {
		goto b2
	}
	di = nR
	goto cf
fT:
	n4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n4 == 0 {
		goto f0
	}
	yv = m.G20
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = m.Env.PyErr_GivenExceptionMatches(m, n4, yw)
	a = m.M
	if yx == 0 {
		goto b3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f0:
	n5 = Fn6258(m, ik)
	a = m.M
	if n5 == 0 {
		goto b3
	}
	b2 = n5
	goto cd
fU:
	n8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < n8 {
		goto cj
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = n9
	if n9 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cj:
	yz = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[57])))
	yA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(yA)+72))
	if ob == 0 {
		goto f1
	}
	yB = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, c, oa)
	a = m.M
	aM = yB
f2:
	if aM == 0 {
		goto b5
	}
	oc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < oc {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = oc + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	yD = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aM
	B = m.Env.PyObject_VectorcallMethod(m, yE, b+272, int32(-2147483646), int32(0))
	a = m.M
	od = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < od {
		goto ao
	}
	il = od + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = il
	if il != 0 {
		of = il
		goto f4
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < oe {
		goto ao
	}
	of = oe
f4:
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = og
	if og != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ao:
	if B == 0 {
		goto b5
	}
	oh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	yF = m.G13
	if oh == yF {
		goto f5
	}
	yG = m.G11
	if oh != yG {
		goto f6
	}
	oi = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if oi != 2 {
		dS = oi
		goto ck
	}
	oj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(oj)))
	ok = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < ok {
		ol = oj
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = ok + 1
	yH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ol = yH
f7:
	im = *(*int32)(unsafe.Add(a, uint32(ol)+4))
	om = *(*int32)(unsafe.Add(a, uint32(im)))
	if om <= 1073741823 {
		os = om
		ip = im
		ot = fK
		goto cl
	}
	dT = im
	dU = fK
cm:
	ou = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ou {
		b4 = dT
		b5 = dU
		goto u
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ov
	if ov == 0 {
		oC = B
		oD = dT
		oE = dU
		goto cn
	}
	b4 = dT
	b5 = dU
u:
	if d == 0 {
		goto ap
	}
	oF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oF {
		goto ap
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oG
	if oG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	if f == 0 {
		goto aq
	}
	oH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oH {
		goto aq
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = oI
	if oI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	oJ = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[42])))
	ir = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[65])))
	yT = *(*int32)(unsafe.Add(a, uint32(ir)+12))
	dW = m.Env.X_PyDict_GetItem_KnownHash(m, yS, ir, yT)
	a = m.M
	if dW == 0 {
		goto f8
	}
	oK = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < oK {
		aT = dW
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = oK + 1
	aT = dW
co:
	oN = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[42])))
	is = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[66])))
	yY = *(*int32)(unsafe.Add(a, uint32(is)+12))
	dX = m.Env.X_PyDict_GetItem_KnownHash(m, yX, is, yY)
	a = m.M
	if dX == 0 {
		goto f9
	}
	oO = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oO {
		dj = dX
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = oO + 1
	dj = dX
cp:
	y2 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	y3 = m.G32
	if y2 == y3 {
		goto ga
	}
	dY = aT
	oV = fm
	oW = -2147483645
	dk = 0
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dk
	oX = 0
	fM = Fn6235(m, dY, oV, oW, oX)
	a = m.M
	if dk == oX {
		goto ar
	}
	oY = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < oY {
		goto ar
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = oZ
	if oZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ar:
	o0 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < o0 {
		goto cq
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = o1
	if o1 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cq:
	o2 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < o2 {
		goto cr
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = o3
	if o3 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
cr:
	o4 = 0
	if fM != 0 {
		goto gc
	}
	iF = 2039
	iG = o4
	goto al
f1:
	yC = m.Env.PyObject_GetAttr(m, c, oa)
	a = m.M
	aM = yC
	goto f2
cn:
	m.Env.X_Py_Dealloc(m, oC)
	a = m.M
	b4 = oD
	b5 = oE
	goto u
gd:
	ox = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ox {
		goto cs
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oy
	if oy != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cs:
	yP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(yP)+112))
	b3 = m.T0[iq].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	if b3 != 0 {
		goto ge
	}
	pX = 0
	goto b6
ct:
	ow = 0
	fP = B
	fQ = ow
	fR = ow
	goto s
f6:
	an = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if an != 0 {
		goto gd
	}
	goto ct
cl:
	*(*int32)(unsafe.Add(a, uint32(ip))) = os + 1
	dT = ip
	dU = ot
	goto cm
gf:
	fL = *(*int32)(unsafe.Add(a, uint32(B)+16))
	oq = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < oq {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = oq + 1
gg:
	io = *(*int32)(unsafe.Add(a, uint32(B)+20))
	or = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741824 <= or {
		dT = io
		dU = fL
		goto cm
	}
	os = or
	ip = io
	ot = fL
	goto cl
ck:
	if dS < 3 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	yI = m.G1
	yJ = m.G34
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	yL = m.Env.PyErr_Format(m, yK, yI+106415, b+48)
	a = m.M
	goto ct
f5:
	on = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if on == 2 {
		goto gf
	}
	dS = on
	goto ck
gh:
	in = 0
	if !(in <= dS) {
		fP = B
		fQ = 0
		fR = in
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	oo = m.G1
	if dS == 1 {
		goto gi
	}
	op = 29040
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oo + op
	yM = m.G34
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	yO = m.Env.PyErr_Format(m, yN, oo+55460, b+64)
	a = m.M
	fP = B
	fQ = 0
	fR = in
	goto s
gi:
	op = 106951
	goto gj
ge:
	dV = m.T0[iq].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	if dV == 0 {
		pX = 1
		goto b6
	}
	oz = 0
	yQ = m.T0[iq].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	yR = Fn6741(m, yQ, 2)
	a = m.M
	if yR < oz {
		iI = oz
		iJ = dV
		iK = b3
		iL = an
		goto ak
	}
	oA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < oA {
		b4 = dV
		b5 = b3
		goto u
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = oB
	if oB != 0 {
		b4 = dV
		b5 = b3
		goto u
	}
	oC = an
	oD = dV
	oE = b3
	goto cn
f8:
	oL = m.Env.PyErr_Occurred(m)
	a = m.M
	if oL == 0 {
		goto gk
	}
	yU = m.G20
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	yW = m.Env.PyErr_GivenExceptionMatches(m, oL, yV)
	a = m.M
	if yW == 0 {
		goto b8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gk:
	oM = Fn6258(m, ir)
	a = m.M
	if oM == 0 {
		goto b8
	}
	aT = oM
	goto co
f9:
	oP = m.Env.PyErr_Occurred(m)
	a = m.M
	if oP == 0 {
		goto gl
	}
	yZ = m.G20
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	y1 = m.Env.PyErr_GivenExceptionMatches(m, oP, y0)
	a = m.M
	if y1 == 0 {
		goto b9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gl:
	oQ = Fn6258(m, is)
	a = m.M
	if oQ == 0 {
		goto b9
	}
	dj = oQ
	goto cp
ga:
	it = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	oR = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < oR {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(iu))) = oR + 1
gm:
	oS = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < oS {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = oS + 1
gn:
	oT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < oT {
		goto cu
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oU
	if oU != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cu:
	dY = it
	oV = b + 272
	oW = 4
	dk = iu
	goto gb
gc:
	o5 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < o5 {
		goto cv
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = o6
	if o6 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
cv:
	y4 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[57])))
	y5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o8 = *(*int32)(unsafe.Add(a, uint32(y5)+72))
	if o8 == 0 {
		goto gp
	}
	y6 = m.T0[o8].(func(*base.Module, int32, int32) int32)(m, c, o7)
	a = m.M
	iv = y6
gq:
	if iv != 0 {
		goto gr
	}
	iF = 2042
	iG = o4
	goto al
gp:
	y7 = m.Env.PyObject_GetAttr(m, c, o7)
	a = m.M
	iv = y7
	goto gq
gr:
	if g == 0 {
		goto t
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o9 {
		goto t
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = pa
	if pa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto t
fO:
	pf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	za = m.G13
	if pf == za {
		goto gs
	}
	zb = m.G11
	if pf != zb {
		goto gt
	}
	pg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if pg != 2 {
		dZ = pg
		goto cw
	}
	ph = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(ph)))
	pi = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < pi {
		pj = ph
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = pi + 1
	zc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	pj = zc
gu:
	iw = *(*int32)(unsafe.Add(a, uint32(pj)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(iw)))
	if pk <= 1073741823 {
		pr = pk
		iz = iw
		ps = fN
		goto cx
	}
	d0 = iw
	d1 = fN
cy:
	pt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pt {
		b6 = d0
		b7 = d1
		goto v
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pu
	if pu == 0 {
		pA = E
		pB = d0
		pC = d1
		goto cz
	}
	b6 = d0
	b7 = d1
v:
	Fn6160(m, d)
	a = m.M
	Fn6160(m, f)
	a = m.M
	zn = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[69])))
	zo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(zo)+72))
	if pE == 0 {
		goto gv
	}
	zp = m.T0[pE].(func(*base.Module, int32, int32) int32)(m, c, pD)
	a = m.M
	C = zp
gw:
	if C == 0 {
		goto cA
	}
	zr = m.G26
	if C == zr {
		goto cB
	}
	zs = m.G14
	if C == zs {
		goto cB
	}
	zt = m.G5
	if C != zt {
		goto gx
	}
cB:
	zu = m.G26
	pH = base.B2i32(C == zu)
gy:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if pH != 0 {
		goto gz
	}
	if 1073741823 < b8 {
		goto cC
	}
	pI = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pI
	if pI != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cC:
	zv = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[57])))
	zw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(zw)+72))
	if pK == 0 {
		goto gA
	}
	zx = m.T0[pK].(func(*base.Module, int32, int32) int32)(m, c, pJ)
	a = m.M
	bD = zx
gB:
	if bD == 0 {
		goto cA
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < d3 {
		b9 = bD
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = d3 + 1
	if d3 == 1073741823 {
		b9 = bD
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = d3
	if d3 == 0 {
		iB = bD
		goto cD
	}
	b9 = bD
g:
	Fn6160(m, g)
	a = m.M
	pS = i
	pT = l
	pU = b6
	pV = b7
	pW = b9
	goto ca
as:
	pR = 0
	aW = c
	aX = E
	aY = j
	aZ = k
	a0 = h
	a1 = iD
	a2 = f
	a3 = d
	a4 = c
	a5 = g
	a6 = e
	a7 = q
	a8 = pR
	a9 = iE
	ba = pR
	bb = n
	bc = i
	bd = l
	goto d
cE:
	pM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pM {
		goto cF
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pN
	if pN != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cF:
	pO = 2045
	iC = 0
	zz = Fn6738(m)
	a = m.M
	if zz == iC {
		goto gC
	}
	fV = pO
	fW = c
	fX = iC
	fY = bS
	goto q
cz:
	m.Env.X_Py_Dealloc(m, pA)
	a = m.M
	b6 = pB
	b7 = pC
	goto v
gD:
	pv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pv {
		goto cG
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pw
	if pw != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cG:
	zk = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(zk)+112))
	bS = m.T0[iA].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	if bS != 0 {
		goto gE
	}
	pL = 0
	goto cE
cH:
	iD = 2045
	iE = 0
	goto as
gt:
	ao = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if ao != 0 {
		goto gD
	}
	goto cH
cx:
	*(*int32)(unsafe.Add(a, uint32(iz))) = pr + 1
	d0 = iz
	d1 = ps
	goto cy
gF:
	fO = *(*int32)(unsafe.Add(a, uint32(E)+16))
	pp = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < pp {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = pp + 1
gG:
	iy = *(*int32)(unsafe.Add(a, uint32(E)+20))
	pq = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741824 <= pq {
		d0 = iy
		d1 = fO
		goto cy
	}
	pr = pq
	iz = iy
	ps = fO
	goto cx
cw:
	if dZ < 3 {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	zd = m.G1
	ze = m.G34
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	zg = m.Env.PyErr_Format(m, zf, zd+106415, b)
	a = m.M
	goto cH
gs:
	pl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if pl == 2 {
		goto gF
	}
	dZ = pl
	goto cw
gH:
	ix = 0
	pm = 2045
	if dZ < ix {
		iD = pm
		iE = ix
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dZ
	pn = m.G1
	if dZ == 1 {
		goto gI
	}
	po = 29040
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pn + po
	zh = m.G34
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	zj = m.Env.PyErr_Format(m, zi, pn+55460, b+16)
	a = m.M
	iD = pm
	iE = ix
	goto as
gI:
	po = 106951
	goto gJ
gE:
	d2 = m.T0[iA].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	if d2 == 0 {
		pL = 1
		goto cE
	}
	px = 0
	zl = m.T0[iA].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	zm = Fn6741(m, zl, 2)
	a = m.M
	if !(px <= zm) {
		dq = ao
		gd = c
		ge = px
		gf = j
		gg = k
		gh = h
		gi = 2045
		gj = i
		gk = l
		gl = f
		gm = d
		gn = c
		gp = g
		gq = e
		gr = q
		gs = d2
		gt = n
		gu = bS
		goto N
	}
	py = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < py {
		b6 = d2
		b7 = bS
		goto v
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pz
	if pz != 0 {
		b6 = d2
		b7 = bS
		goto v
	}
	pA = ao
	pB = d2
	pC = bS
	goto cz
gv:
	zq = m.Env.PyObject_GetAttr(m, c, pD)
	a = m.M
	C = zq
	goto gw
cA:
	sl = j
	sm = k
	sn = h
	so = 2046
	sp = i
	sq = l
	sr = c
	ss = g
	st = pe
	su = b6
	sv = b7
	goto bk
gx:
	pF = 0
	pG = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if pF <= pG {
		pH = pG
		goto gy
	}
	ck = b
	cl = c
	cm = j
	cn = k
	co = p
	cp = h
	cq = 2046
	cr = b6
	cs = b7
	ct = c
	cu = g
	cv = e
	cw = q
	cx = o
	cy = C
	cz = pF
	cA = 0
	cB = n
	cC = i
	cD = l
	goto h
cD:
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
	b9 = iB
	goto g
gz:
	if 1073741823 < b8 {
		b9 = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b8 + 1
	if b8 == 1073741823 {
		b9 = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		b9 = C
		goto g
	}
	iB = C
	goto cD
gA:
	zy = m.Env.PyObject_GetAttr(m, c, pJ)
	a = m.M
	bD = zy
	goto gB
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pL
	pP = m.G1
	if bS != 0 {
		goto gK
	}
	pQ = 29040
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pP + pQ
	zA = m.G34
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	zC = m.Env.PyErr_Format(m, zB, pP+55460, b+32)
	a = m.M
	fV = pO
	fW = c
	fX = iC
	fY = bS
	goto q
gK:
	pQ = 106951
	goto gL
fK:
	p1 = 106951
	goto fL
fI:
	zJ = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[66])))
	d5 = Fn6228(m, zK)
	a = m.M
	if d5 == 0 {
		iO = 2040
		iP = bE
		goto b4
	}
	zL = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	zM = m.G32
	if zL == zM {
		goto gM
	}
	ca = bE
	fS = fm
	d8 = 0
	fT = -2147483645
at:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d5
	fU = Fn6235(m, ca, fS, fT, 0)
	a = m.M
	Fn6160(m, d8)
	a = m.M
	p9 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < p9 {
		goto cI
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qa
	if qa != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
cI:
	qb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < qb {
		goto cJ
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = qc
	if qc != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cJ:
	if fU != 0 {
		goto gN
	}
	iO = p4
	iP = 0
	goto b4
gM:
	d6 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	p5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < p5 {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = p5 + 1
gO:
	p6 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < p6 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = p6 + 1
gP:
	iM = 4
	iN = b + 272
	p7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < p7 {
		ca = d6
		fS = iN
		d8 = d7
		fT = iM
		goto at
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = p8
	if p8 != 0 {
		ca = d6
		fS = iN
		d8 = d7
		fT = iM
		goto at
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	ca = d6
	fS = iN
	d8 = d7
	fT = iM
	goto at
gN:
	qd = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < qd {
		goto cK
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = qe
	if qe != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
cK:
	zN = *(*int32)(unsafe.Add(a, uint32(b)+304))
	zO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	zP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn6707(m, d4, zN, zO, zP)
	a = m.M
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	zR = *(*int32)(unsafe.Add(a, uint32(b)+312))
	zS = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn6286(m, d4, zQ, zR, zS)
	a = m.M
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cb
	i4 = j
	i5 = k
	i6 = h
	i7 = 2037
	i8 = f
	i9 = d
	ja = c
	jb = g
	jc = cb
	jd = aS
	je = y
	goto Y
eq:
	qm = 106951
	goto er
en:
	z6 = m.Env.PyObject_GetAttr(m, c, qq)
	a = m.M
	bT = z6
	goto eo
ep:
	if g == 0 {
		goto au
	}
	qs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < qs {
		goto au
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = qt
	if qt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	qu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qu {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qu + 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	z7 = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l0
	cd = m.Env.PyObject_VectorcallMethod(m, z8, b+272, int32(-2147483646), int32(0))
	a = m.M
	qv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qv {
		goto cL
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = qw
	if qw != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
cL:
	if cd == 0 {
		sS = 2022
		sT = f
		sU = d
		sV = r
		sW = de
		sX = 0
		goto bf
	}
	if r == 0 {
		goto av
	}
	qx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < qx {
		goto av
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = qy
	if qy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	qz = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[42])))
	iR = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[71])))
	Aa = *(*int32)(unsafe.Add(a, uint32(iR)+12))
	d9 = m.Env.X_PyDict_GetItem_KnownHash(m, z9, iR, Aa)
	a = m.M
	if d9 == 0 {
		goto gR
	}
	qA = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < qA {
		bF = d9
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = qA + 1
	bF = d9
cM:
	Ae = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	Af = m.G32
	if Ae == Af {
		goto gS
	}
	ea = bF
	dl = 0
	qH = -2147483645
	qI = fm
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dl
	qJ = 0
	F = Fn6235(m, ea, qI, qH, qJ)
	a = m.M
	if dl == qJ {
		goto aw
	}
	qK = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < qK {
		goto aw
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = qL
	if qL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aw:
	qM = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qM {
		goto cN
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = qN
	if qN != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
cN:
	if F != 0 {
		goto gU
	}
	jh = 0
	goto W
gR:
	qB = m.Env.PyErr_Occurred(m)
	a = m.M
	if qB == 0 {
		goto gV
	}
	Ab = m.G20
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)))
	Ad = m.Env.PyErr_GivenExceptionMatches(m, qB, Ac)
	a = m.M
	if Ad == 0 {
		jh = de
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gV:
	qC = Fn6258(m, iR)
	a = m.M
	if qC == 0 {
		jh = de
		goto W
	}
	bF = qC
	goto cM
gS:
	iS = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	qD = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < qD {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(iT))) = qD + 1
gW:
	qE = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < qE {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = qE + 1
gX:
	qF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < qF {
		goto cO
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qG
	if qG != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cO:
	ea = iS
	dl = iT
	qH = 4
	qI = b + 272
	goto gT
gU:
	qO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Ag = m.G13
	if qO == Ag {
		goto gY
	}
	Ah = m.G11
	if qO != Ah {
		goto gZ
	}
	qP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if qP != 2 {
		eb = qP
		goto cP
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qR = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < qR {
		qS = qQ
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = qR + 1
	Ai = *(*int32)(unsafe.Add(a, uint32(F)+12))
	qS = Ai
g0:
	iU = *(*int32)(unsafe.Add(a, uint32(qS)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(iU)))
	if qT <= 1073741823 {
		q0 = qT
		iX = iU
		q1 = fZ
		goto cQ
	}
	ec = iU
	ed = fZ
cR:
	q2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < q2 {
		cf = ec
		dm = ed
		goto w
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = q3
	if q3 == 0 {
		q9 = F
		ra = ec
		rb = ed
		goto cS
	}
	cf = ec
	dm = ed
w:
	if d == 0 {
		goto ax
	}
	rc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < rc {
		goto ax
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = rd
	if rd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	if f == 0 {
		goto ay
	}
	re = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < re {
		goto ay
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = rf
	if rf != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ay:
	rg = 0
	At = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[72])))
	Av = m.Env.PyObject_SetItem(m, cf, Au, bT)
	a = m.M
	if Av < rg {
		goto g1
	}
	G = al
	H = z
	I = w
	J = i
	K = l
	t = cd
	s = cf
	x = dm
	u = bT
	goto f
cS:
	m.Env.X_Py_Dealloc(m, q9)
	a = m.M
	cf = ra
	dm = rb
	goto w
g2:
	q4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < q4 {
		goto cT
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = q5
	if q5 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cT:
	Aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(Aq)+112))
	ce = m.T0[iY].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	if ce != 0 {
		goto g3
	}
	sw = 0
	goto bi
cU:
	jf = 0
	jg = 2023
	goto X
gZ:
	ap = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if ap != 0 {
		goto g2
	}
	goto cU
cQ:
	*(*int32)(unsafe.Add(a, uint32(iX))) = q0 + 1
	ec = iX
	ed = q1
	goto cR
g4:
	f0 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	qY = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < qY {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = qY + 1
g5:
	iW = *(*int32)(unsafe.Add(a, uint32(F)+20))
	qZ = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741824 <= qZ {
		ec = iW
		ed = f0
		goto cR
	}
	q0 = qZ
	iX = iW
	q1 = f0
	goto cQ
cP:
	if eb < 3 {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	Aj = m.G1
	Ak = m.G34
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	Am = m.Env.PyErr_Format(m, Al, Aj+106415, b+144)
	a = m.M
	goto cU
gY:
	qU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if qU == 2 {
		goto g4
	}
	eb = qU
	goto cP
g6:
	iV = 0
	qV = 2023
	if eb < iV {
		jf = iV
		jg = qV
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eb
	qW = m.G1
	if eb == 1 {
		goto g7
	}
	qX = 29040
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qW + qX
	An = m.G34
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	Ap = m.Env.PyErr_Format(m, Ao, qW+55460, b+160)
	a = m.M
	jf = iV
	jg = qV
	goto X
g7:
	qX = 106951
	goto g8
g3:
	ee = m.T0[iY].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	if ee == 0 {
		sw = 1
		goto bi
	}
	q6 = 0
	Ar = m.T0[iY].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	As = Fn6741(m, Ar, 2)
	a = m.M
	if !(q6 <= As) {
		aW = c
		aX = ce
		aY = al
		aZ = z
		a0 = w
		a1 = 2023
		a2 = f
		a3 = d
		a4 = cd
		a5 = bT
		a6 = e
		a7 = q
		a8 = ap
		a9 = q6
		ba = ee
		bb = n
		bc = i
		bd = l
		goto d
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < q7 {
		cf = ee
		dm = ce
		goto w
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = q8
	if q8 != 0 {
		cf = ee
		dm = ce
		goto w
	}
	q9 = ap
	ra = ee
	rb = ce
	goto cS
g1:
	sN = 2024
	sO = cf
	sP = dm
	sQ = rg
	sR = 0
	goto bg
eh:
	rj = m.Env.PyErr_Occurred(m)
	a = m.M
	if rj == 0 {
		goto g9
	}
	Ay = m.G20
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	AA = m.Env.PyErr_GivenExceptionMatches(m, rj, Az)
	a = m.M
	if AA == 0 {
		goto bl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
g9:
	rk = Fn6258(m, iZ)
	a = m.M
	if rk == 0 {
		goto bl
	}
	bG = rk
	goto bo
ei:
	AE = m.Env.PyObject_GetAttr(m, bG, rl)
	a = m.M
	cg = AE
	goto ej
ha:
	rN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < rN {
		goto cV
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = rO
	if rO != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cV:
	if rI == 0 {
		hQ = c
		hR = G
		hS = H
		hT = bN
		hU = I
		i = J
		l = K
		r = t
		f = s
		d = x
		g = u
		goto a6
	}
	AO = m.G5
	if e == AO {
		goto hb
	}
	rP = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[42])))
	i1 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[73])))
	AQ = *(*int32)(unsafe.Add(a, uint32(i1)+12))
	eh = m.Env.X_PyDict_GetItem_KnownHash(m, AP, i1, AQ)
	a = m.M
	if eh == 0 {
		goto hc
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rQ {
		aU = eh
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = rQ + 1
	aU = eh
cW:
	AU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if AU == 0 {
		goto hd
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	rT = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < rT {
		do = f1
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = rT + 1
	do = f1
cX:
	AV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	AW = m.G32
	if AV == AW {
		goto he
	}
	r0 = -2147483645
	ei = aU
	r1 = fm
	dp = 0
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dp
	r2 = 0
	aV = Fn6235(m, ei, r1, r0, r2)
	a = m.M
	if dp == r2 {
		goto az
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < r3 {
		goto az
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = r4
	if r4 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
az:
	r5 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < r5 {
		goto cY
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = r6
	if r6 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
cY:
	r7 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < r7 {
		goto cZ
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = r8
	if r8 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
cZ:
	if aV == 0 {
		goto aa
	}
	AX = m.G26
	if aV == AX {
		goto c0
	}
	AY = m.G14
	if aV == AY {
		goto c0
	}
	AZ = m.G5
	if aV != AZ {
		goto hg
	}
c0:
	A0 = m.G26
	sb = base.B2i32(aV == A0)
hh:
	sc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < sc {
		goto c1
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = sd
	if sd != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
c1:
	if sb == 0 {
		hQ = c
		hR = G
		hS = H
		hT = bN
		hU = I
		i = J
		l = K
		r = t
		f = s
		d = x
		g = u
		goto a6
	}
hb:
	goto ef
ek:
	rn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rn {
		goto c2
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ro
	if ro != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
c2:
	rp = 0
	rq = Fn6847(m, x, cg)
	a = m.M
	if !(rp <= rq) {
		sj = 2047
		sk = cg
		goto bm
	}
	rr = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < rr {
		goto c3
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = rs
	if rs != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c3:
	if rq == 0 {
		goto hi
	}
	dn = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if dn != 0 {
		goto hj
	}
	ej = 2048
	goto j
hi:
	rz = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[42])))
	i0 = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[48])))
	AG = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	eg = m.Env.X_PyDict_GetItem_KnownHash(m, AF, i0, AG)
	a = m.M
	if eg == 0 {
		goto hk
	}
	rA = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < rA {
		bH = eg
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = rA + 1
	bH = eg
c4:
	AK = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[60])))
	AL = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	rE = *(*int32)(unsafe.Add(a, uint32(AL)+72))
	if rE == 0 {
		goto hl
	}
	AM = m.T0[rE].(func(*base.Module, int32, int32) int32)(m, bH, rD)
	a = m.M
	ch = AM
hm:
	if ch != 0 {
		goto hn
	}
	sj = 2049
	sk = bH
	goto bm
hj:
	rt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rt {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = rt + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(dn)+16)) = x
	ru = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ru {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ru + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(dn)+20)) = s
	rv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < rv {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = rv + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(dn)+24)) = u
	rw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < rw {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = rw + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(dn)+28)) = t
	rx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < rx {
		goto Z
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ry
	if ry != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto Z
hk:
	rB = m.Env.PyErr_Occurred(m)
	a = m.M
	if rB == 0 {
		goto hs
	}
	AH = m.G20
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	AJ = m.Env.PyErr_GivenExceptionMatches(m, rB, AI)
	a = m.M
	if AJ == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hs:
	rC = Fn6258(m, i0)
	a = m.M
	if rC == 0 {
		goto bn
	}
	bH = rC
	goto c4
hl:
	AN = m.Env.PyObject_GetAttr(m, bH, rD)
	a = m.M
	ch = AN
	goto hm
hn:
	rF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < rF {
		goto c5
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = rG
	if rG != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
c5:
	rH = 0
	rI = Fn6847(m, x, ch)
	a = m.M
	if rH <= rI {
		goto ha
	}
	rJ = ch
	rK = 2049
	rL = rH
	goto el
hc:
	rR = m.Env.PyErr_Occurred(m)
	a = m.M
	if rR == 0 {
		goto ht
	}
	AR = m.G20
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	AT = m.Env.PyErr_GivenExceptionMatches(m, rR, AS)
	a = m.M
	if AT == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ht:
	rS = Fn6258(m, i1)
	a = m.M
	if rS == 0 {
		goto aa
	}
	aU = rS
	goto cW
hd:
	rU = 0
	rV = Fn6685(m, e, rU)
	a = m.M
	if rV != 0 {
		do = rV
		goto cX
	}
	ar = b
	as = c
	at = G
	au = H
	av = p
	aw = I
	ax = 2050
	ay = s
	az = x
	aA = t
	aB = u
	aC = e
	aD = q
	aE = o
	aF = rU
	aG = aU
	aH = n
	aI = J
	aJ = K
	goto b
he:
	i2 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	rW = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < rW {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(i3))) = rW + 1
hu:
	rX = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < rX {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = rX + 1
hv:
	rY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < rY {
		goto c6
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = rZ
	if rZ != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
c6:
	r0 = 4
	ei = i2
	r1 = b + 272
	dp = i3
	goto hf
hg:
	r9 = 0
	sa = m.Env.PyObject_IsTrue(m, aV)
	a = m.M
	if r9 <= sa {
		sb = sa
		goto hh
	}
	sB = aV
	sC = G
	sD = H
	sE = I
	sF = 2050
	sG = s
	sH = x
	sI = t
	sJ = u
	sK = r9
	sL = J
	sM = K
	goto bh
eg:
	se = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < se {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = se + 1
hw:
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = s
	sf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < sf {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = sf + 1
hx:
	*(*int32)(unsafe.Add(a, uint32(ci)+20)) = u
	sg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < sg {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = sg + 1
hy:
	*(*int32)(unsafe.Add(a, uint32(ci)+24)) = t
	sh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < sh {
		e = ci
		fn = c
		fo = G
		fp = H
		fq = bN
		fr = I
		fs = J
		ft = K
		fu = t
		fv = s
		fw = x
		fx = u
		goto S
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = si
	if si != 0 {
		e = ci
		fn = c
		fo = G
		fp = H
		fq = bN
		fr = I
		fs = J
		ft = K
		fu = t
		fv = s
		fw = x
		fx = u
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = ci
	fn = c
	fo = G
	fp = H
	fq = bN
	fr = I
	fs = J
	ft = K
	fu = t
	fv = s
	fw = x
	fx = u
	goto S
ec:
	sA = 106951
	goto ed
}
func Fn8128(m *base.Module, l0 int32) int32 {
	a := m.M
	var mT, b, mU, ef, mV, mW, mX, eg, eh, cE, c1, ei, ej, ek, el, em int32
	var en, c2, mY, mZ, m0, m1, c3, eo, c4, ep, m2, eq, c5, m3, er, m4 int32
	var es, et, eu, ev, ew, ex, ey, c6, K, bV, ez, eA, c7, m5, m6, bg int32
	var cF, aS, m7, m8, eB, eC, m9, eD, eE, c8, bW, na, nb, c9, cG, da int32
	var db, cH, cI, dc, dd, cJ, de, nc, nd, eF, eG, cK, ne, cL, eH, eI int32
	var nf, eJ, eK, df, cM, eL, ng, eM, eN, dg, dh, eO, eP, eQ, eR, eS int32
	var di, ac, ad, nh, ni, nj, eT, nk, eU, nl, eV, nm, eW, nn, eX, no int32
	var eY, np, eZ, nq, e0, nr, e1, ns, e2, bX, e3, e4, e5, e6, nt, nu int32
	var dj, nv, nw, nx, e7, e8, e9, fa, fb, fc, fd, ny, nz, nA, nB, dk int32
	var nC, fe, nD, nE, nF, dl, nG, nH, nI, nJ, dm, nK, nL, ff, nM, nN int32
	var nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3 int32
	var n4, n5, n6, n7, n8, fg, bh, fh, fi, n9, oa, ob, fj, fk, dn, oc int32
	var od, bi, fl, oe, of, og, fm, fn, do, oh, oi, bj, fo, oj, ok, ol int32
	var fp, fq, dp, om, on, bk, fr, oo, op, oq, fs, ft, dq, or, os, bl int32
	var fu, ot, ou, ov, fv, fw, dr, ow, ox, bm, fx, oy, oz, oA, fy, fz int32
	var ds, oB, oC, bn, fA, oD, oE, oF, fB, fC, dt, oG, oH, bo, fD, oI int32
	var oJ, oK, fE, fF, du, oL, oM, bp, fG, oN, oO, oP, fH, fI, dv, oQ int32
	var oR, bq, fJ, oS, oT, oU, fK, fL, dw, oV, oW, br, fM, oX, oY, oZ int32
	var fN, fO, cN, o0, o1, o2, bs, dx, o3, o4, dy, fP, bt, o5, o6, o7 int32
	var fQ, fR, fS, fT, fU, dz, o8, o9, bu, fV, pa, pb, pc, fW, fX, dA int32
	var pd, pe, bv, fY, pf, pg, ph, fZ, f0, dB, pi, pj, bw, f1, pk, pl int32
	var pm, f2, f3, dC, pn, po, bx, f4, pp, pq, pr, f5, f6, dD, ps, pt int32
	var by, f7, pu, pv, pw, f8, f9, dE, px, py, bz, ga, pz, pA, pB, gb int32
	var gc, dF, pC, pD, bA, gd, pE, pF, pG, ge, gf, dG, pH, pI, bB, gg int32
	var pJ, pK, pL, gh, gi, dH, pM, pN, bC, gj, pO, pP, pQ, gk, gl, dI int32
	var pR, pS, bD, gm, pT, pU, pV, gn, gp, dJ, pW, pX, bE, gq, pY, pZ int32
	var p0, gr, gs, dK, p1, p2, bF, gt, p3, p4, p5, gu, gv, p6, p7, ak int32
	var p8, gw, p9, gx, qa, qb, bG, gy, gz, gA, gB, qc, qd, bH, gC, gD int32
	var gE, gF, qe, qf, qg, gG, gH, bY, gI, qh, qi, qj, qk, al, ql, qm int32
	var dL, gJ, gK, gL, qn, qo, qp, gM, gN, dM, dN, qq, gO, qr, B, gP int32
	var bZ, dO, qs, qt, qu, qv, am, qw, qx, qy, qz, gQ, qA, qB, gR, gS int32
	var gT, gU, cO, gV, b0, qC, qD, qE, qF, ae, qG, qH, dP, gW, qI, qJ int32
	var qK, gX, qL, qM, gY, gZ, g0, g1, cP, g2, b1, qN, qO, qP, qQ, an int32
	var qR, qS, qT, qU, g3, qV, qW, g4, g5, g6, g7, g8, qX, qY, g9, qZ int32
	var aT, ha, q0, hb, hc, q1, q2, q3, hd, he, hf, hg, q4, q5, ao, q6 int32
	var hh, q7, hi, q8, q9, aU, hj, hk, hl, G, hm, hn, ho, cQ, z, hp int32
	var hq, F, dQ, hr, hs, ra, r, ht, rb, rc, hu, hv, hw, J, cR, hx int32
	var b2, rd, re, rf, rg, af, rh, ri, rj, rk, rl, hy, rm, rn, hz, hA int32
	var hB, cS, hC, b3, ro, rp, rq, rr, ap, rs, rt, ru, rv, hD, rw, rx int32
	var hE, hF, hG, cT, hH, b4, ry, rz, rA, rB, aq, rC, rD, rE, rF, hI int32
	var rG, rH, hJ, hK, hL, cU, hM, b5, rI, rJ, rK, rL, ar, rM, rN, rO int32
	var rP, hN, rQ, rR, hO, hP, hQ, rS, rT, as, rU, hR, hS, hT, rV, rW int32
	var rX, hU, hV, hW, hX, hY, hZ, h0, h1, at, dR, b6, rY, rZ, r0, r1 int32
	var aV, r2, h2, r3, r4, r5, h3, h4, dS, dT, r6, h5, r7, T, h6, b7 int32
	var dU, r8, r9, sa, sb, au, sc, sd, se, sf, h7, sg, sh, h8, h9, ia int32
	var ib, ic, si, sj, id, sk, aW, sl, ie, ig, sm, sn, so, ih, ii, ij int32
	var ik, dV, dW, sp, il, sq, n, im, b8, dX, sr, ss, st, su, av, sv int32
	var sw, sx, sy, in, sz, sA, io, ip, iq, ir, is, cV, b9, sB, sC, sD int32
	var sE, aw, sF, sG, sH, sI, it, sJ, sK, iu, iv, iw, ix, iy, dY, ca int32
	var sL, sM, sN, sO, ax, sP, sQ, sR, sS, iz, sT, sU, iA, iB, iC, iD int32
	var iE, dZ, cb, sV, sW, sX, sY, ay, sZ, s0, s1, s2, iF, s3, s4, iG int32
	var iH, iI, iJ, iK, d0, cc, s5, s6, s7, s8, az, s9, ta, tb, tc, iL int32
	var td, te, iM, iN, iO, iP, iQ, tf, tg, iR, th, aX, ti, iS, iT, tj int32
	var tk, tl, iU, iV, iW, iX, tm, tn, aA, to, iY, tp, iZ, tq, tr, bI int32
	var i0, i1, i2, i3, ts, tt, bJ, i4, i5, i6, i7, tu, tv, tw, i8, i9 int32
	var tx, ty, aB, tz, ja, tA, jb, tB, tC, bK, jc, jd, je, tD, tE, bL int32
	var jf, jg, jh, ji, tF, tG, tH, jj, jk, bM, cd, jl, tI, tJ, tK, jm int32
	var jn, jo, tL, tM, H, I, jp, cW, N, jq, jr, Y, d1, js, tN, tO int32
	var ag, tP, tQ, jt, ju, tR, tS, aY, tT, jv, tU, tV, tW, jw, jx, jy int32
	var jz, jA, jB, jC, jD, ce, tX, tY, tZ, t0, aZ, t1, jE, t2, t3, t4 int32
	var jF, jG, cf, jH, t5, t6, t7, t8, a0, t9, jI, ua, ub, uc, jJ, jK int32
	var cg, jL, ud, ue, uf, ug, a1, uh, jM, ui, uj, uk, jN, jO, ch, jP int32
	var ul, um, un, uo, a2, up, jQ, uq, ur, us, jR, jS, ci, jT, ut, uu int32
	var uv, uw, a3, ux, jU, uy, uz, uA, jV, jW, y, uB, uC, aC, uD, jX int32
	var uE, jY, uF, uG, ah, jZ, j0, j1, uH, j2, uI, j3, uJ, uK, aD, j4 int32
	var j5, j6, uL, uM, bN, bO, j7, j8, j9, ka, cj, uN, uO, uP, kb, kc int32
	var uQ, uR, aE, uS, kd, uT, ke, uU, uV, ai, kf, kg, uW, kh, uX, ki int32
	var uY, uZ, aF, kj, kk, kl, u0, u1, bP, bQ, km, kn, ko, kp, d2, u2 int32
	var u3, u4, kq, kr, u5, u6, a4, ks, u7, u8, bR, bS, kt, ku, kv, kw int32
	var kx, u9, va, vb, ky, kz, kA, vc, vd, ve, kB, kC, ck, kD, vf, vg int32
	var vh, vi, a5, vj, kE, vk, vl, vm, kF, kG, A, cl, vn, vo, vp, vq int32
	var vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE, bT, d3 int32
	var vF, vG, vH, kH, kI, vI, vJ, aG, vK, kJ, vL, kK, vM, vN, a6, kL int32
	var kM, vO, vP, vQ, kN, kO, kP, vR, vS, vT, kQ, kR, x, vU, vV, aH int32
	var vW, kS, vX, kT, vY, vZ, a7, kU, kV, d4, v0, v1, v2, kW, kX, v3 int32
	var v4, aI, v5, kY, v6, kZ, v7, v8, a8, k0, k1, v9, wa, wb, k2, k3 int32
	var wc, wd, aJ, we, k4, wf, k5, wg, wh, a9, k6, k7, d5, wi, wj, wk int32
	var k8, k9, wl, wm, aK, wn, la, wo, lb, wp, wq, ba, lc, ld, wr, ws int32
	var wt, le, lf, wu, wv, aL, ww, lg, wx, lh, wy, wz, bb, li, lj, d6 int32
	var wA, wB, wC, lk, ll, wD, wE, aM, wF, lm, wG, ln, wH, wI, bc, lo int32
	var lp, wJ, wK, wL, lq, lr, ls, wM, wN, wO, lt, lu, lv, d7, wP, lw int32
	var wQ, o, cm, lx, wR, wS, wT, wU, aN, wV, wW, wX, wY, ly, wZ, w0 int32
	var lz, lA, lB, cn, lC, w1, w2, w3, w4, aO, w5, w6, w7, w8, lD, w9 int32
	var xa, lE, lF, lG, co, lH, xb, xc, xd, xe, aP, xf, xg, xh, xi, lI int32
	var xj, xk, lJ, lK, lL, cp, lM, xl, xm, xn, xo, aQ, xp, xq, xr, xs int32
	var lN, xt, xu, lO, lP, lQ, cq, lR, xv, xw, xx, xy, aR, xz, xA, xB int32
	var xC, lS, xD, xE, lT, lU, lV, lW, xF, xG, xH, bd, xI, lX, xJ, xK int32
	var xL, lY, lZ, l1, l2, l3, xM, xN, xO, xP, cr, l4, xQ, xR, xS, xT int32
	var be, xU, l5, xV, xW, xX, l6, l7, cs, l8, xY, xZ, x0, x1, bf, x2 int32
	var l9, x3, x4, x5, ma, mb, mc, x6, x7, ct, cX, md, me, mf, mg, bU int32
	var mh, x8, x9, ya, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt int32
	var mu, cY, cZ, mv, mw, mx, my, Z, aa, ab, mz, d8, d9, i, j, k int32
	var l, mA, L, O, P, Q, R, S, mB, mC, s, t, u, v, w, mD int32
	var mE, cu, cv, cw, cx, U, V, W, X, mF, mG, cy, cz, cA, C, D int32
	var E, mH, mI, cB, cC, cD, f, g, h, mJ, mK, p, q, mL, yb, yc int32
	var yd, ea, eb, mM, mN, c, d, e, ye, mO, yf, yg, ec, mP, c0, yh int32
	var mQ, mR, yi, yj, yk, yl, aj, ym, yn, mS, ed, ee int32
	var yo, yp int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = m2, ql, qw, qG, qR, q0, rh, ri, rs, rC, rM, rU, r2, sc, sl, sv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sF, sP, sZ, s9, ti, tT, t1, t9, uh, up, ux, vj, wV, w5, xf, xp
	_, _, _, _ = xz, xI, xU, x2
	mT = m.G0
	b = mT - 256
	m.G0 = b
	mU = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[74])))
	if ef == 0 {
		goto bJ
	}
	if ef != l0 {
		goto bK
	}
	ed = 0
	ee = b
q:
	m.G0 = ee + 256
	return ed
bJ:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eg {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eg + 1
bL:
	eh = m.G1
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[74]))) = l0
	cE = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[75]))) = cE
	c1 = 0
	if cE != 0 {
		goto bM
	}
	c = b
	d = c1
	e = 1
a:
	ye = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[74])))
	if mO == 0 {
		goto bN
	}
	yf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[75])))
	if d^1|base.B2i32(yg == 0) != 0 {
		c0 = mO
		goto bO
	}
	ec = m.G1
	Fn8159(m, ec+8250, e, ec+1010)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[74])))
	if mP == 0 {
		aj = c
		goto k
	}
	c0 = mP
bO:
	yh = m.G1
	*(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[74]))) = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < mQ {
		aj = c
		goto k
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = mR
	if mR != 0 {
		aj = c
		goto k
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	aj = c
k:
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[74])))
	if yn != 0 {
		goto bP
	}
	mS = -1
bQ:
	ed = mS
	ee = aj
	goto q
bK:
	mV = m.G1
	mW = m.G6
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	m.Env.PyErr_SetString(m, mX, mV+99918)
	a = m.M
	ed = -1
	ee = b
	goto q
bM:
	ei = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ei {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ei + 1
bR:
	ej = m.G1
	ek = m.Env.PyImport_AddModuleRef(m, ej+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[76]))) = ek
	if ek == 0 {
		c = b
		d = c1
		e = 1
		goto a
	}
	el = m.G1
	em = m.Env.PyImport_AddModuleRef(m, el+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[77]))) = em
	if em == 0 {
		c = b
		d = c1
		e = 1
		goto a
	}
	en = 0
	c2 = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[74])))
	mZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[76])))
	m0 = m.Env.PyObject_SetAttrString(m, mY, c2+88099, mZ)
	a = m.M
	if !(en <= m0) {
		c = b
		d = en
		e = 1
		goto a
	}
	m1 = m.G7
	c3 = *(*int32)(unsafe.Add(a, uint32(m1)))
	if c3&-65536 == 51314688 {
		goto bS
	}
	eo = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(c3) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(c3)>>(uint(eo)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	c4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c4 + 8255
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4 + 57703
	ep = b + 48
	m2 = m.Env.PyOS_snprintf(m, ep, int32(200), c4+79118, b+eo)
	a = m.M
	eq = 1
	c5 = 0
	m3 = m.Env.PyErr_WarnEx(m, c5, ep, eq)
	a = m.M
	if m3 < c5 {
		c = b
		d = c5
		e = eq
		goto a
	}
bS:
	er = 0
	m4 = m.G1
	es = m.Env.PyTuple_New(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[78]))) = es
	if es == 0 {
		c = b
		d = er
		e = 1
		goto a
	}
	et = 0
	eu = m.G1
	ev = m.Env.PyBytes_FromStringAndSize(m, eu+106951, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[79]))) = ev
	if ev == 0 {
		c = b
		d = et
		e = 1
		goto a
	}
	ew = 0
	ex = m.G1
	ey = m.Env.PyUnicode_FromStringAndSize(m, ex+106951, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[80]))) = ey
	if ey == 0 {
		c = b
		d = ew
		e = 1
		goto a
	}
	c6 = 0
	K = m.Env.PyBytes_FromStringAndSize(m, c6, int32(5570))
	a = m.M
	if K == c6 {
		c = b
		d = c6
		e = 1
		goto a
	}
	bV = K + 16
	ez = 0
	eA = ez
	c7 = ez
bT:
	m5 = m.G1
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(m5+451824+c7))))
	bg = eA
	cF = m6 | 65280
	aS = c7 + 1
bU:
	if cF&1 == 0 {
		goto bV
	}
	m7 = m.G1
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(m7+451824+aS))))
	*(*uint8)(unsafe.Add(a, uint32(bV+bg))) = uint8(m8)
	eB = 1
	cH = bg + eB
	cI = aS + eB
bW:
	if 5570 <= uint32(cH) {
		goto bX
	}
	if cF&512 == 0 {
		eA = cH
		c7 = cI
		goto bT
	}
	bg = cH
	cF = int32(uint32(cF) >> 1)
	aS = cI
	goto bU
bX:
	if cI != 4139 {
		goto bY
	}
	dc = 0
	dd = dc
	cJ = dc
	de = dc
bZ:
	nc = m.G1
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(nc+450176+cJ))))
	eF = nd & 63
	eG = 0
	cK = m.Env.PyUnicode_DecodeUTF8(m, bV+dd, eF, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK
	if cK == eG {
		cL = cK
		goto r
	}
	if uint32(de) < 22 {
		cL = cK
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	ne = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cL = ne
r:
	if cL != 0 {
		goto b0
	}
	eH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eH {
		goto s
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eI
	if eI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	c = b
	d = 0
	e = 1
	goto a
bV:
	eC = aS + 2
	m9 = m.G1
	eD = m9 + 451824 + aS
	eE = int32(*(*int8)(unsafe.Add(a, uint32(eD))))
	c8 = eE & 255
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(eD+1))))
	if eE <= -1 {
		goto b1
	}
	c9 = eC
	cG = bW
	da = c8
t:
	db = cG + 3
	if db == 0 {
		goto b2
	}
	base.MemoryCopy(m, bV+bg, bV+(bg-(da+cG))+-3, db)
b2:
	cH = db + bg
	cI = c9
	goto bW
b1:
	if !(base.I32_extend8_s(bW) < 0) {
		c9 = eC
		cG = bW & 31
		da = bW<<2&384 + c8
		goto t
	}
	na = m.G1
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(na+451824+aS+2))))
	c9 = aS + 3
	cG = nb
	da = bW<<7&16256 + c8
	goto t
bY:
	yb = m.G1
	yc = m.G6
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	m.Env.PyErr_SetString(m, yd, yb+77622)
	a = m.M
	ea = 1
	eb = 0
	mM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < mM {
		c = b
		d = eb
		e = ea
		goto a
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mN
	if mN != 0 {
		c = b
		d = eb
		e = ea
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = b
	d = eb
	e = ea
	goto a
b3:
	df = eJ
	cM = -152
b4:
	eL = m.G1
	ng = int32(*(*uint16)(unsafe.Add(a, uint32(eL+451664+cM+152))))
	eM = ng & 511
	eN = m.Env.PyBytes_FromStringAndSize(m, bV+df, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL+977172+cM+2036))) = eN
	if eN != 0 {
		goto b5
	}
	dg = 1
	dh = 0
	eO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eO {
		c = b
		d = dh
		e = dg
		goto a
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eP
	if eP != 0 {
		c = b
		d = dh
		e = dg
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = b
	d = dh
	e = dg
	goto a
b0:
	nf = m.G1
	*(*int32)(unsafe.Add(a, uint32(nf+977172+cJ+400))) = cL
	eJ = dd + eF
	eK = de + 1
	if eK != 371 {
		dd = eJ
		cJ = cJ + 4
		de = eK
		goto bZ
	}
	goto b3
b6:
	eR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eR {
		goto u
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eS
	if eS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	di = 400
b7:
	ac = 1
	ad = 0
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh+977172+di)))
	nj = m.Env.PyObject_Hash(m, ni)
	a = m.M
	if nj == -1 {
		c = b
		d = ad
		e = ac
		goto a
	}
	eT = di + 4
	if eT != 2036 {
		di = eT
		goto b7
	}
	nk = m.G1
	eU = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[81]))) = eU
	if eU == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	nl = m.G1
	eV = m.Env.PyFloat_FromDouble(m, float64(0.999))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[82]))) = eV
	if eV == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	nm = m.G1
	eW = m.Env.PyLong_FromLongLong(m, int64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[83]))) = eW
	if eW == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	nn = m.G1
	eX = m.Env.PyLong_FromLongLong(m, int64(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[84]))) = eX
	if eX == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	no = m.G1
	eY = m.Env.PyLong_FromLongLong(m, int64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[85]))) = eY
	if eY == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	np = m.G1
	eZ = m.Env.PyLong_FromLongLong(m, int64(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[86]))) = eZ
	if eZ == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	nq = m.G1
	e0 = m.Env.PyLong_FromLongLong(m, int64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[87]))) = e0
	if e0 == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	nr = m.G1
	e1 = m.Env.PyLong_FromLongLong(m, int64(4294967295))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[88]))) = e1
	if e1 == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	ns = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = ns
	e2 = 1
	bX = m.Env.PyTuple_Pack(m, e2, b)
	a = m.M
	if bX == 0 {
		goto b8
	}
	e3 = m.G1
	e4 = Fn8129(m, 0, e3+837200, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[89]))) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < e5 {
		dj = e4
		goto b9
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = e6
	if e6 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ca:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[89])))
	dj = nu
b9:
	if dj != 0 {
		e7 = dj
		goto v
	}
b8:
	nv = m.Env.PyErr_Occurred(m)
	a = m.M
	if nv == 0 {
		goto cb
	}
	c = b
	d = e2
	e = 1
	goto a
b5:
	eQ = cM + 4
	if eQ != 0 {
		df = df + eM
		cM = eQ
		goto b4
	}
	goto b6
v:
	e8 = m.G1
	e9 = 0
	fa = Fn8129(m, e7, e8+837288, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[90]))) = fa
	if fa == e9 {
		goto cc
	}
	fb = m.G1
	fc = 0
	fd = Fn8129(m, fc, fb+837308, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[91]))) = fd
	if fd != 0 {
		goto cd
	}
cc:
	ny = m.Env.PyErr_Occurred(m)
	a = m.M
	if ny != 0 {
		goto e
	}
cd:
	nz = m.Env.PyErr_Occurred(m)
	a = m.M
	if nz != 0 {
		goto e
	}
	nA = m.Env.PyErr_Occurred(m)
	a = m.M
	if nA != 0 {
		goto e
	}
	nB = m.Env.PyErr_Occurred(m)
	a = m.M
	if nB != 0 {
		goto e
	}
	dk = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[89])))
	fe = Fn8129(m, nC, dk+837888, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[92]))) = fe
	if fe != 0 {
		goto ce
	}
	nD = m.Env.PyErr_Occurred(m)
	a = m.M
	if nD != 0 {
		goto e
	}
ce:
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[93])))
	if nF == 0 {
		goto cf
	}
	dl = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[74])))
	nH = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[94])))
	nI = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[95])))
	nJ = m.Env.PyObject_SetAttr(m, nG, nH, nI)
	a = m.M
	if nJ < 0 {
		goto e
	}
cf:
	dm = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dm == 0 {
		goto e
	}
	nK = m.G1
	nL = m.Env.PyDict_GetItemString(m, dm, nK+8255)
	a = m.M
	if nL != 0 {
		goto cg
	}
	ff = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[74])))
	nN = m.Env.PyDict_SetItemString(m, dm, ff+8255, nM)
	a = m.M
	if nN < 0 {
		goto e
	}
cg:
	nO = Fn8130(m)
	a = m.M
	if nO < 0 {
		goto e
	}
	nP = Fn8131(m)
	a = m.M
	if nP < 0 {
		goto e
	}
	nQ = Fn8132(m)
	a = m.M
	if nQ < 0 {
		goto e
	}
	nR = Fn8133(m)
	a = m.M
	if nR < 0 {
		goto e
	}
	nS = Fn8134(m)
	a = m.M
	if nS < 0 {
		goto e
	}
	nT = Fn8135(m)
	a = m.M
	if nT < 0 {
		goto e
	}
	nU = Fn8136(m)
	a = m.M
	if nU < 0 {
		goto e
	}
	nV = Fn8137(m)
	a = m.M
	if nV < 0 {
		goto e
	}
	nW = Fn8138(m)
	a = m.M
	if nW < 0 {
		goto e
	}
	nX = Fn8139(m)
	a = m.M
	if nX < 0 {
		goto e
	}
	nY = Fn8140(m)
	a = m.M
	if nY < 0 {
		goto e
	}
	nZ = Fn8141(m)
	a = m.M
	if nZ < 0 {
		goto e
	}
	n0 = Fn8142(m)
	a = m.M
	if n0 < 0 {
		goto e
	}
	n1 = Fn8143(m)
	a = m.M
	if n1 < 0 {
		goto e
	}
	n2 = Fn8144(m)
	a = m.M
	if n2 < 0 {
		goto e
	}
	n3 = Fn8145(m)
	a = m.M
	if n3 < 0 {
		goto e
	}
	n4 = Fn8146(m)
	a = m.M
	if n4 < 0 {
		goto e
	}
	n5 = Fn8147(m)
	a = m.M
	if n5 < 0 {
		goto e
	}
	n6 = Fn8148(m)
	a = m.M
	if n6 < 0 {
		goto e
	}
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[96])))
	fg = 0
	bh = Fn8149(m, n8, fg, fg)
	a = m.M
	if bh != 0 {
		goto ch
	}
	p = b
	q = 10
d:
	c = p
	d = 1
	e = q
	goto a
cb:
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[89])))
	e7 = nx
	goto v
e:
	mL = 1
	c = b
	d = mL
	e = mL
	goto a
ch:
	fh = 0
	fi = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[75])))
	oa = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[96])))
	ob = m.Env.PyDict_SetItem(m, n9, oa, bh)
	a = m.M
	if fh <= ob {
		goto ci
	}
	i = bh
	j = 10
	k = fh
	l = 0
c:
	mA = 0
	L = i
	O = j
	P = k
	Q = mA
	R = mA
	S = l
h:
	mB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < mB {
		goto w
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mC
	if mC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	if Q == 0 {
		cu = O
		cv = P
		cw = R
		cx = S
		goto m
	}
	s = O
	t = P
	u = Q
	v = R
	w = S
f:
	mD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < mD {
		cu = s
		cv = t
		cw = v
		cx = w
		goto m
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = mE
	if mE != 0 {
		cu = s
		cv = t
		cw = v
		cx = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	cu = s
	cv = t
	cw = v
	cx = w
m:
	if cw == 0 {
		cy = cu
		cz = cv
		cA = cx
		goto n
	}
	U = cu
	V = cv
	W = cw
	X = cx
j:
	mF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mF {
		cy = U
		cz = V
		cA = X
		goto n
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = mG
	if mG != 0 {
		cy = U
		cz = V
		cA = X
		goto n
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	cy = U
	cz = V
	cA = X
n:
	if cA == 0 {
		cB = b
		cC = cy
		cD = cz
		goto o
	}
	C = cy
	D = cz
	E = cA
g:
	mH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mH {
		cB = b
		cC = C
		cD = D
		goto o
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mI
	if mI != 0 {
		cB = b
		cC = C
		cD = D
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	cB = b
	cC = C
	cD = D
o:
	if cD == 0 {
		p = cB
		q = cC
		goto d
	}
	f = cB
	g = cC
	h = cD
b:
	mJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mJ {
		p = f
		q = g
		goto d
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mK
	if mK != 0 {
		p = f
		q = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = f
	q = g
	goto d
x:
	p = b
	q = 37
	goto d
ci:
	fj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fj {
		goto y
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fk
	if fk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
y:
	dn = 0
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[97])))
	bi = Fn8149(m, od, dn, dn)
	a = m.M
	if bi == 0 {
		p = b
		q = 11
		goto d
	}
	fl = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[75])))
	of = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[97])))
	og = m.Env.PyDict_SetItem(m, oe, of, bi)
	a = m.M
	if !(0 <= og) {
		i = bi
		j = 11
		k = dn
		l = 0
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fm {
		goto z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fn
	if fn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
z:
	do = 0
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[98])))
	bj = Fn8149(m, oi, do, do)
	a = m.M
	if bj == 0 {
		p = b
		q = 12
		goto d
	}
	fo = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[75])))
	ok = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[98])))
	ol = m.Env.PyDict_SetItem(m, oj, ok, bj)
	a = m.M
	if !(0 <= ol) {
		i = bj
		j = 12
		k = do
		l = 0
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fp {
		goto A
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fq
	if fq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
A:
	dp = 0
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[99])))
	bk = Fn8149(m, on, dp, dp)
	a = m.M
	if bk == 0 {
		p = b
		q = 13
		goto d
	}
	fr = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[75])))
	op = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[99])))
	oq = m.Env.PyDict_SetItem(m, oo, op, bk)
	a = m.M
	if !(0 <= oq) {
		i = bk
		j = 13
		k = dp
		l = 0
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fs {
		goto B
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ft
	if ft != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	dq = 0
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[100])))
	bl = Fn8149(m, os, dq, dq)
	a = m.M
	if bl == 0 {
		p = b
		q = 14
		goto d
	}
	fu = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[75])))
	ou = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[100])))
	ov = m.Env.PyDict_SetItem(m, ot, ou, bl)
	a = m.M
	if !(0 <= ov) {
		i = bl
		j = 14
		k = dq
		l = 0
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fv {
		goto C
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fw
	if fw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
C:
	dr = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[101])))
	bm = Fn8149(m, ox, dr, dr)
	a = m.M
	if bm == 0 {
		p = b
		q = 15
		goto d
	}
	fx = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[75])))
	oz = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[101])))
	oA = m.Env.PyDict_SetItem(m, oy, oz, bm)
	a = m.M
	if !(0 <= oA) {
		i = bm
		j = 15
		k = dr
		l = 0
		goto c
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fy {
		goto D
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fz
	if fz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
D:
	ds = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[102])))
	bn = Fn8149(m, oC, ds, ds)
	a = m.M
	if bn == 0 {
		p = b
		q = 16
		goto d
	}
	fA = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[75])))
	oE = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[102])))
	oF = m.Env.PyDict_SetItem(m, oD, oE, bn)
	a = m.M
	if !(0 <= oF) {
		i = bn
		j = 16
		k = ds
		l = 0
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fB {
		goto E
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fC
	if fC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
E:
	dt = 0
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[103])))
	bo = Fn8149(m, oH, dt, dt)
	a = m.M
	if bo == 0 {
		p = b
		q = 17
		goto d
	}
	fD = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[75])))
	oJ = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[103])))
	oK = m.Env.PyDict_SetItem(m, oI, oJ, bo)
	a = m.M
	if !(0 <= oK) {
		i = bo
		j = 17
		k = dt
		l = 0
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fE {
		goto F
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fF
	if fF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
F:
	du = 0
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[104])))
	bp = Fn8149(m, oM, du, du)
	a = m.M
	if bp == 0 {
		p = b
		q = 18
		goto d
	}
	fG = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[75])))
	oO = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[104])))
	oP = m.Env.PyDict_SetItem(m, oN, oO, bp)
	a = m.M
	if !(0 <= oP) {
		i = bp
		j = 18
		k = du
		l = 0
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fH {
		goto G
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fI
	if fI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
G:
	dv = 0
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[105])))
	bq = Fn8149(m, oR, dv, dv)
	a = m.M
	if bq == 0 {
		p = b
		q = 19
		goto d
	}
	fJ = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[75])))
	oT = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[105])))
	oU = m.Env.PyDict_SetItem(m, oS, oT, bq)
	a = m.M
	if !(0 <= oU) {
		i = bq
		j = 19
		k = dv
		l = 0
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fK {
		goto H
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fL
	if fL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
H:
	dw = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[106])))
	br = Fn8149(m, oW, dw, dw)
	a = m.M
	if br == 0 {
		p = b
		q = 20
		goto d
	}
	fM = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[75])))
	oY = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[106])))
	oZ = m.Env.PyDict_SetItem(m, oX, oY, br)
	a = m.M
	if !(0 <= oZ) {
		i = br
		j = 20
		k = dw
		l = 0
		goto c
	}
	fN = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fN {
		goto I
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fO
	if fO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
I:
	cN = m.G1
	yo = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = yo
	o0 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[110])))
	bs = Fn8149(m, o2, b+48, 4)
	a = m.M
	if bs == 0 {
		p = b
		q = 22
		goto d
	}
	dx = m.G1
	yp = *(*int64)(unsafe.Add(a, uint32(dx)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = yp
	o3 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o4
	dy = 0
cj:
	fP = *(*int32)(unsafe.Add(a, uint32(b+48+dy)))
	bt = Fn8150(m, bs, fP)
	a = m.M
	if bt == 0 {
		goto J
	}
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[75])))
	o7 = m.Env.PyDict_SetItem(m, o6, fP, bt)
	a = m.M
	if o7 < 0 {
		goto J
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fQ {
		goto K
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fR
	if fR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
K:
	fS = dy + 4
	if fS != 16 {
		dy = fS
		goto cj
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fT {
		goto L
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fU
	if fU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
L:
	dz = 0
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[111])))
	bu = Fn8149(m, o9, dz, dz)
	a = m.M
	if bu != 0 {
		goto ck
	}
	p = b
	q = 24
	goto d
p:
	i = B
	j = d8
	k = d9
	l = 0
	goto c
i:
	mz = 0
	s = Z
	t = mz
	u = aa
	v = ab
	w = mz
	goto f
M:
	Z = mx
	aa = my
	ab = 0
	goto i
N:
	s = 304
	t = y
	u = mv
	v = mw
	w = 0
	goto f
l:
	s = 325
	t = x
	u = cY
	v = cZ
	w = 0
	goto f
O:
	s = 326
	t = x
	u = mt
	v = mu
	w = 0
	goto f
P:
	L = mo
	O = mp
	P = mq
	Q = mr
	R = 0
	S = ms
	goto h
Q:
	mo = mk
	mp = ml
	mq = mm
	mr = mn
	ms = 0
	goto P
J:
	mk = bs
	ml = 22
	mm = 0
	mn = bt
	goto Q
ck:
	fV = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[75])))
	pb = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[111])))
	pc = m.Env.PyDict_SetItem(m, pa, pb, bu)
	a = m.M
	if !(0 <= pc) {
		i = bu
		j = 24
		k = dz
		l = 0
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fW {
		goto R
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fX
	if fX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
R:
	dA = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[112])))
	bv = Fn8149(m, pe, dA, dA)
	a = m.M
	if bv == 0 {
		p = b
		q = 25
		goto d
	}
	fY = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[75])))
	pg = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[112])))
	ph = m.Env.PyDict_SetItem(m, pf, pg, bv)
	a = m.M
	if !(0 <= ph) {
		i = bv
		j = 25
		k = dA
		l = 0
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fZ {
		goto S
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f0
	if f0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
S:
	dB = 0
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[113])))
	bw = Fn8149(m, pj, dB, dB)
	a = m.M
	if bw == 0 {
		p = b
		q = 26
		goto d
	}
	f1 = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[75])))
	pl = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[112])))
	pm = m.Env.PyDict_SetItem(m, pk, pl, bw)
	a = m.M
	if !(0 <= pm) {
		i = bw
		j = 26
		k = dB
		l = 0
		goto c
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f2 {
		goto T
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f3
	if f3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
T:
	dC = 0
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[114])))
	bx = Fn8149(m, po, dC, dC)
	a = m.M
	if bx == 0 {
		p = b
		q = 27
		goto d
	}
	f4 = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[75])))
	pq = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[112])))
	pr = m.Env.PyDict_SetItem(m, pp, pq, bx)
	a = m.M
	if !(0 <= pr) {
		i = bx
		j = 27
		k = dC
		l = 0
		goto c
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f5 {
		goto U
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f6
	if f6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
U:
	dD = 0
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[115])))
	by = Fn8149(m, pt, dD, dD)
	a = m.M
	if by == 0 {
		p = b
		q = 28
		goto d
	}
	f7 = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[75])))
	pv = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[112])))
	pw = m.Env.PyDict_SetItem(m, pu, pv, by)
	a = m.M
	if !(0 <= pw) {
		i = by
		j = 28
		k = dD
		l = 0
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f8 {
		goto V
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f9
	if f9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
V:
	dE = 0
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[116])))
	bz = Fn8149(m, py, dE, dE)
	a = m.M
	if bz == 0 {
		p = b
		q = 29
		goto d
	}
	ga = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[75])))
	pA = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[112])))
	pB = m.Env.PyDict_SetItem(m, pz, pA, bz)
	a = m.M
	if !(0 <= pB) {
		i = bz
		j = 29
		k = dE
		l = 0
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gb {
		goto W
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gc
	if gc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
W:
	dF = 0
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[117])))
	bA = Fn8149(m, pD, dF, dF)
	a = m.M
	if bA == 0 {
		p = b
		q = 30
		goto d
	}
	gd = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[75])))
	pF = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[112])))
	pG = m.Env.PyDict_SetItem(m, pE, pF, bA)
	a = m.M
	if !(0 <= pG) {
		i = bA
		j = 30
		k = dF
		l = 0
		goto c
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ge {
		goto X
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gf
	if gf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
X:
	dG = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[118])))
	bB = Fn8149(m, pI, dG, dG)
	a = m.M
	if bB == 0 {
		p = b
		q = 31
		goto d
	}
	gg = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[75])))
	pK = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[112])))
	pL = m.Env.PyDict_SetItem(m, pJ, pK, bB)
	a = m.M
	if !(0 <= pL) {
		i = bB
		j = 31
		k = dG
		l = 0
		goto c
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gh {
		goto Y
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gi
	if gi != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
Y:
	dH = 0
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[119])))
	bC = Fn8149(m, pN, dH, dH)
	a = m.M
	if bC == 0 {
		p = b
		q = 32
		goto d
	}
	gj = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[75])))
	pP = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[119])))
	pQ = m.Env.PyDict_SetItem(m, pO, pP, bC)
	a = m.M
	if !(0 <= pQ) {
		i = bC
		j = 32
		k = dH
		l = 0
		goto c
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gk {
		goto Z
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gl
	if gl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Z:
	dI = 0
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[120])))
	bD = Fn8149(m, pS, dI, dI)
	a = m.M
	if bD == 0 {
		p = b
		q = 33
		goto d
	}
	gm = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[75])))
	pU = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[120])))
	pV = m.Env.PyDict_SetItem(m, pT, pU, bD)
	a = m.M
	if !(0 <= pV) {
		i = bD
		j = 33
		k = dI
		l = 0
		goto c
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gn {
		goto aa
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gp
	if gp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aa:
	dJ = 0
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[121])))
	bE = Fn8149(m, pX, dJ, dJ)
	a = m.M
	if bE == 0 {
		p = b
		q = 34
		goto d
	}
	gq = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[75])))
	pZ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[122])))
	p0 = m.Env.PyDict_SetItem(m, pY, pZ, bE)
	a = m.M
	if !(0 <= p0) {
		i = bE
		j = 34
		k = dJ
		l = 0
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gr {
		goto ab
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gs
	if gs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ab:
	dK = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[123])))
	bF = Fn8149(m, p2, dK, dK)
	a = m.M
	if bF == 0 {
		p = b
		q = 35
		goto d
	}
	gt = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[75])))
	p4 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[122])))
	p5 = m.Env.PyDict_SetItem(m, p3, p4, bF)
	a = m.M
	if !(0 <= p5) {
		i = bF
		j = 35
		k = dK
		l = 0
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gu {
		goto ac
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gv
	if gv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ac:
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[103])))
	ak = Fn8151(m, p7)
	a = m.M
	if ak == 0 {
		goto x
	}
	p8 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[124])))
	p9 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(p9)+72))
	if gx == 0 {
		goto cl
	}
	qa = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, ak, gw)
	a = m.M
	bG = qa
cm:
	if bG != 0 {
		goto cn
	}
	gy = 0
	U = 37
	V = gy
	W = ak
	X = gy
	goto j
cl:
	qb = m.Env.PyObject_GetAttr(m, ak, gw)
	a = m.M
	bG = qb
	goto cm
cn:
	gz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gz {
		goto ad
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gA
	if gA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ad:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gB
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qd
	bH = Fn8152(m, bG, b+52, -2147483647, gB)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gC {
		goto ae
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gD
	if gD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ae:
	if bH == 0 {
		goto x
	}
	gE = 0
	gF = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[75])))
	qf = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[126])))
	qg = m.Env.PyDict_SetItem(m, qe, qf, bH)
	a = m.M
	if !(gE <= qg) {
		i = bH
		j = 37
		k = gE
		l = 0
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gG {
		goto af
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gH
	if gH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
af:
	bY = m.G1
	gI = 0
	qh = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[127])))
	qi = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[128])))
	qj = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[75])))
	qk = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[129])))
	al = Fn8153(m, bY+836752, gI, qh, gI, qi, qj, qk)
	a = m.M
	if al == 0 {
		p = b
		q = 40
		goto d
	}
	ql = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	qm = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(al)+64)) = dL
	gJ = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < gJ {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = gJ + 1
co:
	gK = 0
	gL = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[75])))
	qo = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[127])))
	qp = m.Env.PyDict_SetItem(m, qn, qo, al)
	a = m.M
	if !(gK <= qp) {
		i = al
		j = 40
		k = gK
		l = 0
		goto c
	}
	gM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gM {
		goto ag
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gN
	if gN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ag:
	dM = 0
	dN = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[78])))
	gO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[131])))
	qr = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[128])))
	B = Fn8154(m, dM, qq, gO, gO, qr, dM)
	a = m.M
	if B == 0 {
		p = b
		q = 45
		goto d
	}
	gP = 46
	bZ = m.G1
	dO = 0
	qs = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[132])))
	qt = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[128])))
	qu = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[75])))
	qv = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[133])))
	am = Fn8153(m, bZ+836768, dO, qs, dO, qt, qu, qv)
	a = m.M
	if am == dO {
		d8 = gP
		d9 = dM
		goto p
	}
	qw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	qx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qy = m.G9
	qz = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[134])))
	if qx != qy {
		goto cp
	}
	qA = m.Env.PyDict_SetItem(m, B, gQ, am)
	a = m.M
	gR = qA
cq:
	gS = 0
	if gR < gS {
		i = B
		j = gP
		k = gS
		l = am
		goto c
	}
	gT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gT {
		goto ah
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gU
	if gU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ah:
	cO = 0
	gV = 49
	b0 = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[135])))
	qD = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[128])))
	qE = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[75])))
	qF = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[136])))
	ae = Fn8153(m, b0+836784, cO, qC, cO, qD, qE, qF)
	a = m.M
	if ae == cO {
		d8 = gV
		d9 = cO
		goto p
	}
	qG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	qH = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = dP
	gW = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < gW {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = gW + 1
cr:
	qI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qJ = m.G9
	qK = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[138])))
	if qI != qJ {
		goto cs
	}
	qL = m.Env.PyDict_SetItem(m, B, gX, ae)
	a = m.M
	gY = qL
ct:
	gZ = 0
	if gY < gZ {
		i = B
		j = gV
		k = gZ
		l = ae
		goto c
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g0 {
		goto ai
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g1
	if g1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ai:
	cP = 0
	g2 = 65
	b1 = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[139])))
	qO = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[128])))
	qP = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[75])))
	qQ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[140])))
	an = Fn8153(m, b1+836800, cP, qN, cP, qO, qP, qQ)
	a = m.M
	if an == cP {
		d8 = g2
		d9 = cP
		goto p
	}
	qR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	qS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qT = m.G9
	qU = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[141])))
	if qS != qT {
		goto cu
	}
	qV = m.Env.PyDict_SetItem(m, B, g3, an)
	a = m.M
	g4 = qV
cv:
	g5 = 0
	if g4 < g5 {
		i = B
		j = g2
		k = g5
		l = an
		goto c
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g6 {
		goto aj
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g7
	if g7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aj:
	g8 = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[78])))
	qY = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[131])))
	g9 = 45
	qZ = m.G8
	aT = Fn8155(m, qZ, qY, qX, B)
	a = m.M
	if aT != 0 {
		goto cw
	}
	ha = 0
	i = B
	j = g9
	k = ha
	l = ha
	goto c
cp:
	qB = m.Env.PyObject_SetItem(m, B, gQ, am)
	a = m.M
	gR = qB
	goto cq
cs:
	qM = m.Env.PyObject_SetItem(m, B, gX, ae)
	a = m.M
	gY = qM
	goto ct
cu:
	qW = m.Env.PyObject_SetItem(m, B, g3, an)
	a = m.M
	g4 = qW
	goto cv
cw:
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	hb = 0
	hc = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[75])))
	q2 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[131])))
	q3 = m.Env.PyDict_SetItem(m, q1, q2, aT)
	a = m.M
	if q3 < hb {
		i = B
		j = g9
		k = hb
		l = aT
		goto c
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hd {
		goto ak
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = he
	if he != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ak:
	hf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hf {
		goto al
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hg
	if hg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
al:
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[96])))
	ao = Fn8151(m, q5)
	a = m.M
	if ao == 0 {
		p = b
		q = 69
		goto d
	}
	q6 = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[142])))
	q7 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(q7)+72))
	if hi == 0 {
		goto cx
	}
	q8 = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, ao, hh)
	a = m.M
	aU = q8
cy:
	if aU != 0 {
		goto cz
	}
	hj = 0
	i = ao
	j = 69
	k = hj
	l = hj
	goto c
cx:
	q9 = m.Env.PyObject_GetAttr(m, ao, hh)
	a = m.M
	aU = q9
	goto cy
cz:
	hk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hk {
		goto am
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hl
	if hl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	G = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if G == 0 {
		C = 69
		D = 0
		E = aU
		goto g
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hm {
		goto an
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hn
	if hn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
an:
	ho = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ho {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ho + 1
cA:
	cQ = 69
	z = Fn8156(m, G)
	a = m.M
	if z == 0 {
		i = G
		j = cQ
		k = 0
		l = G
		goto c
	}
	hp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hp {
		goto ao
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hq
	if hq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	F = Fn8157(m, z)
	a = m.M
	if F == 0 {
		mk = G
		ml = cQ
		mm = 0
		mn = z
		goto Q
	}
	dQ = 0
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[143])))
	ra = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[128])))
	r = Fn8154(m, F, z, hs, hs, ra, dQ)
	a = m.M
	if r == dQ {
		mo = G
		mp = cQ
		mq = dQ
		mr = z
		ms = F
		goto P
	}
	if z == G {
		goto cB
	}
	ht = 0
	rb = m.G1
	rc = m.Env.PyDict_SetItemString(m, r, rb+88431, G)
	a = m.M
	if rc < ht {
		L = G
		O = cQ
		P = ht
		Q = z
		R = r
		S = F
		goto h
	}
cB:
	hu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hu {
		goto ap
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hv
	if hv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	hw = 0
	J = m.Env.PyList_New(m, hw)
	a = m.M
	if J == 0 {
		s = 69
		t = hw
		u = z
		v = r
		w = F
		goto f
	}
	cR = 0
	hx = 70
	b2 = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[144])))
	re = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[128])))
	rf = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[75])))
	rg = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[145])))
	af = Fn8153(m, b2+836816, cR, rd, cR, re, rf, rg)
	a = m.M
	if af == cR {
		L = J
		O = hx
		P = cR
		Q = z
		R = r
		S = F
		goto h
	}
	rh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	ri = m.Env.PyList_Append(m, J, af)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rk = m.G9
	rl = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[134])))
	if rj != rk {
		goto cC
	}
	rm = m.Env.PyDict_SetItem(m, r, hy, af)
	a = m.M
	hz = rm
cD:
	if 0 <= hz {
		goto cE
	}
	L = J
	O = hx
	P = af
	Q = z
	R = r
	S = F
	goto h
cC:
	rn = m.Env.PyObject_SetItem(m, r, hy, af)
	a = m.M
	hz = rn
	goto cD
cE:
	hA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hA {
		goto aq
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hB
	if hB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aq:
	cS = 0
	hC = 75
	b3 = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[146])))
	rp = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[128])))
	rq = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[75])))
	rr = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[147])))
	ap = Fn8153(m, b3+836832, cS, ro, cS, rp, rq, rr)
	a = m.M
	if ap == cS {
		L = J
		O = hC
		P = cS
		Q = z
		R = r
		S = F
		goto h
	}
	rs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ru = m.G9
	rv = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[148])))
	if rt != ru {
		goto cF
	}
	rw = m.Env.PyDict_SetItem(m, r, hD, ap)
	a = m.M
	hE = rw
cG:
	if 0 <= hE {
		goto cH
	}
	L = J
	O = hC
	P = ap
	Q = z
	R = r
	S = F
	goto h
cF:
	rx = m.Env.PyObject_SetItem(m, r, hD, ap)
	a = m.M
	hE = rx
	goto cG
cH:
	hF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hF {
		goto ar
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hG
	if hG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	cT = 0
	hH = 79
	b4 = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[149])))
	rz = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[128])))
	rA = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[75])))
	rB = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[150])))
	aq = Fn8153(m, b4+836848, cT, ry, cT, rz, rA, rB)
	a = m.M
	if aq == cT {
		L = J
		O = hH
		P = cT
		Q = z
		R = r
		S = F
		goto h
	}
	rC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	rD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rE = m.G9
	rF = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[151])))
	if rD != rE {
		goto cI
	}
	rG = m.Env.PyDict_SetItem(m, r, hI, aq)
	a = m.M
	hJ = rG
cJ:
	if 0 <= hJ {
		goto cK
	}
	L = J
	O = hH
	P = aq
	Q = z
	R = r
	S = F
	goto h
cI:
	rH = m.Env.PyObject_SetItem(m, r, hI, aq)
	a = m.M
	hJ = rH
	goto cJ
cK:
	hK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hK {
		goto as
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hL
	if hL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	cU = 0
	hM = 82
	b5 = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[152])))
	rJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[128])))
	rK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[75])))
	rL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[153])))
	ar = Fn8153(m, b5+836864, cU, rI, cU, rJ, rK, rL)
	a = m.M
	if ar == cU {
		L = J
		O = hM
		P = cU
		Q = z
		R = r
		S = F
		goto h
	}
	rM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	rN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rO = m.G9
	rP = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[154])))
	if rN != rO {
		goto cL
	}
	rQ = m.Env.PyDict_SetItem(m, r, hN, ar)
	a = m.M
	hO = rQ
cM:
	if 0 <= hO {
		goto cN
	}
	L = J
	O = hM
	P = ar
	Q = z
	R = r
	S = F
	goto h
cL:
	rR = m.Env.PyObject_SetItem(m, r, hN, ar)
	a = m.M
	hO = rR
	goto cM
cN:
	hP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hP {
		goto at
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hQ
	if hQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[143])))
	as = Fn8155(m, F, rT, z, r)
	a = m.M
	if as == 0 {
		L = J
		O = 69
		P = 0
		Q = z
		R = r
		S = F
		goto h
	}
	rU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	Fn8158(m, J, as)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hR {
		goto au
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hS
	if hS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	hT = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[75])))
	rW = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[143])))
	rX = m.Env.PyDict_SetItem(m, rV, rW, as)
	a = m.M
	if !(0 <= rX) {
		s = 69
		t = as
		u = z
		v = r
		w = F
		goto f
	}
	hU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hU {
		goto av
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hV
	if hV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
av:
	hW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hW {
		goto aw
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hX
	if hX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aw:
	hY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hY {
		goto ax
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hZ
	if hZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	h0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h0 {
		goto ay
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h1
	if h1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	at = 1
	dR = 0
	b6 = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[155])))
	rZ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[128])))
	r0 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[75])))
	r1 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[156])))
	aV = Fn8153(m, b6+836880, dR, rY, dR, rZ, r0, r1)
	a = m.M
	if aV == 0 {
		c = b
		d = at
		e = 92
		goto a
	}
	r2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	h2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[75])))
	r4 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[155])))
	r5 = m.Env.PyDict_SetItem(m, r3, r4, aV)
	a = m.M
	if !(0 <= r5) {
		Z = 92
		aa = aV
		ab = dR
		goto i
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < h3 {
		goto az
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = h4
	if h4 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
az:
	dS = 0
	dT = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[78])))
	h5 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[157])))
	r7 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[128])))
	T = Fn8154(m, dS, r6, h5, h5, r7, dS)
	a = m.M
	if T == 0 {
		c = b
		d = at
		e = 102
		goto a
	}
	h6 = 103
	b7 = m.G1
	dU = 0
	r8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[158])))
	r9 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[128])))
	sa = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[75])))
	sb = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[159])))
	au = Fn8153(m, b7+836896, dU, r8, dU, r9, sa, sb)
	a = m.M
	if au == dU {
		Z = h6
		aa = T
		ab = dS
		goto i
	}
	sc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	sd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	se = m.G9
	sf = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[134])))
	if sd != se {
		goto cO
	}
	sg = m.Env.PyDict_SetItem(m, T, h7, au)
	a = m.M
	h8 = sg
cP:
	h9 = 0
	if h9 <= h8 {
		goto cQ
	}
	s = h6
	t = 0
	u = T
	v = h9
	w = au
	goto f
cO:
	sh = m.Env.PyObject_SetItem(m, T, h7, au)
	a = m.M
	h8 = sh
	goto cP
cQ:
	ia = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ia {
		goto aA
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ib
	if ib != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aA:
	ic = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[78])))
	sj = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[157])))
	id = 102
	sk = m.G8
	aW = Fn8155(m, sk, sj, si, T)
	a = m.M
	if aW == 0 {
		mx = id
		my = T
		goto M
	}
	sl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	ie = 0
	ig = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[75])))
	sn = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[157])))
	so = m.Env.PyDict_SetItem(m, sm, sn, aW)
	a = m.M
	if !(ie <= so) {
		s = id
		t = 0
		u = T
		v = ie
		w = aW
		goto f
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ih {
		goto aB
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ii
	if ii != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aB:
	ij = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ij {
		goto aC
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ik
	if ik != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aC:
	dV = 0
	dW = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[78])))
	il = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[160])))
	sq = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[128])))
	n = Fn8154(m, dV, sp, il, il, sq, dV)
	a = m.M
	if n == 0 {
		c = b
		d = at
		e = 108
		goto a
	}
	im = 109
	b8 = m.G1
	dX = 0
	sr = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[161])))
	ss = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[128])))
	st = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[75])))
	su = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[162])))
	av = Fn8153(m, b8+836912, dX, sr, dX, ss, st, su)
	a = m.M
	if av == dX {
		Z = im
		aa = n
		ab = dV
		goto i
	}
	sv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	sw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	sx = m.G9
	sy = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[134])))
	if sw != sx {
		goto cR
	}
	sz = m.Env.PyDict_SetItem(m, n, in, av)
	a = m.M
	io = sz
cS:
	ip = 0
	if ip <= io {
		goto cT
	}
	s = im
	t = 0
	u = n
	v = ip
	w = av
	goto f
cR:
	sA = m.Env.PyObject_SetItem(m, n, in, av)
	a = m.M
	io = sA
	goto cS
cT:
	iq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iq {
		goto aD
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ir
	if ir != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	is = 116
	cV = 0
	b9 = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[163])))
	sC = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[128])))
	sD = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[75])))
	sE = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[164])))
	aw = Fn8153(m, b9+836928, cV, sB, cV, sC, sD, sE)
	a = m.M
	if aw == cV {
		Z = is
		aa = n
		ab = cV
		goto i
	}
	sF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	sG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	sH = m.G9
	sI = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[165])))
	if sG != sH {
		goto cU
	}
	sJ = m.Env.PyDict_SetItem(m, n, it, aw)
	a = m.M
	iu = sJ
cV:
	iv = 0
	if iv <= iu {
		goto cW
	}
	s = is
	t = 0
	u = n
	v = iv
	w = aw
	goto f
cU:
	sK = m.Env.PyObject_SetItem(m, n, it, aw)
	a = m.M
	iu = sK
	goto cV
cW:
	iw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iw {
		goto aE
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ix
	if ix != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aE:
	iy = 140
	dY = 0
	ca = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[166])))
	sM = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[128])))
	sN = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[75])))
	sO = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[167])))
	ax = Fn8153(m, ca+836944, 8, sL, dY, sM, sN, sO)
	a = m.M
	if ax == dY {
		Z = iy
		aa = n
		ab = dY
		goto i
	}
	sP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	sQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	sR = m.G9
	sS = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[168])))
	if sQ != sR {
		goto cX
	}
	sT = m.Env.PyDict_SetItem(m, n, iz, ax)
	a = m.M
	iA = sT
cY:
	iB = 0
	if iB <= iA {
		goto cZ
	}
	s = iy
	t = 0
	u = n
	v = iB
	w = ax
	goto f
cX:
	sU = m.Env.PyObject_SetItem(m, n, iz, ax)
	a = m.M
	iA = sU
	goto cY
cZ:
	iC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iC {
		goto aF
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iD
	if iD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	iE = 196
	dZ = 0
	cb = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[169])))
	sW = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[128])))
	sX = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[75])))
	sY = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[170])))
	ay = Fn8153(m, cb+836960, 8, sV, dZ, sW, sX, sY)
	a = m.M
	if ay == dZ {
		Z = iE
		aa = n
		ab = dZ
		goto i
	}
	sZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	s0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	s1 = m.G9
	s2 = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[171])))
	if s0 != s1 {
		goto c0
	}
	s3 = m.Env.PyDict_SetItem(m, n, iF, ay)
	a = m.M
	iG = s3
c1:
	iH = 0
	if iH <= iG {
		goto c2
	}
	s = iE
	t = 0
	u = n
	v = iH
	w = ay
	goto f
c0:
	s4 = m.Env.PyObject_SetItem(m, n, iF, ay)
	a = m.M
	iG = s4
	goto c1
c2:
	iI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iI {
		goto aG
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iJ
	if iJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	iK = 231
	d0 = 0
	cc = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[172])))
	s6 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[128])))
	s7 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[75])))
	s8 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[173])))
	az = Fn8153(m, cc+836976, 8, s5, d0, s6, s7, s8)
	a = m.M
	if az == d0 {
		Z = iK
		aa = n
		ab = d0
		goto i
	}
	s9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(n)+4))
	tb = m.G9
	tc = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[174])))
	if ta != tb {
		goto c3
	}
	td = m.Env.PyDict_SetItem(m, n, iL, az)
	a = m.M
	iM = td
c4:
	iN = 0
	if iN <= iM {
		goto c5
	}
	s = iK
	t = 0
	u = n
	v = iN
	w = az
	goto f
c3:
	te = m.Env.PyObject_SetItem(m, n, iL, az)
	a = m.M
	iM = te
	goto c4
c5:
	iO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iO {
		goto aH
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iP
	if iP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aH:
	iQ = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[78])))
	tg = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[160])))
	iR = 108
	th = m.G8
	aX = Fn8155(m, th, tg, tf, n)
	a = m.M
	if aX == 0 {
		mx = iR
		my = n
		goto M
	}
	ti = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	iS = 0
	iT = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[75])))
	tk = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[160])))
	tl = m.Env.PyDict_SetItem(m, tj, tk, aX)
	a = m.M
	if !(iS <= tl) {
		s = iR
		t = 0
		u = n
		v = iS
		w = aX
		goto f
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iU {
		goto aI
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iV
	if iV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aI:
	iW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iW {
		goto aJ
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iX
	if iX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aJ:
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[97])))
	aA = Fn8151(m, tn)
	a = m.M
	if aA == 0 {
		c = b
		d = at
		e = 245
		goto a
	}
	to = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[175])))
	tp = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(tp)+72))
	if iZ == 0 {
		goto c6
	}
	tq = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, aA, iY)
	a = m.M
	bI = tq
c7:
	if bI != 0 {
		goto c8
	}
	i0 = 0
	U = 245
	V = i0
	W = aA
	X = i0
	goto j
c6:
	tr = m.Env.PyObject_GetAttr(m, aA, iY)
	a = m.M
	bI = tr
	goto c7
c8:
	i1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i1 {
		goto aK
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i2
	if i2 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aK:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i3
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tt
	bJ = Fn8152(m, bI, b+52, -2147483647, i3)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < i4 {
		goto aL
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = i5
	if i5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aL:
	if bJ == 0 {
		c = b
		d = at
		e = 245
		goto a
	}
	i6 = 0
	i7 = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[75])))
	tv = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[177])))
	tw = m.Env.PyDict_SetItem(m, tu, tv, bJ)
	a = m.M
	if !(i6 <= tw) {
		Z = 245
		aa = bJ
		ab = i6
		goto i
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < i8 {
		goto aM
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = i9
	if i9 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aM:
	tx = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[99])))
	aB = Fn8151(m, ty)
	a = m.M
	if aB == 0 {
		c = b
		d = at
		e = 246
		goto a
	}
	tz = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[178])))
	tA = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(tA)+72))
	if jb == 0 {
		goto c9
	}
	tB = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, aB, ja)
	a = m.M
	bK = tB
da:
	if bK != 0 {
		goto db
	}
	C = 246
	D = 0
	E = aB
	goto g
c9:
	tC = m.Env.PyObject_GetAttr(m, aB, ja)
	a = m.M
	bK = tC
	goto da
db:
	jc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jc {
		goto aN
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jd
	if jd != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = je
	tD = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tE
	bL = Fn8152(m, bK, b+52, -2147483647, je)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jf {
		goto aO
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jg
	if jg != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aO:
	if bL == 0 {
		c = b
		d = at
		e = 246
		goto a
	}
	jh = 0
	ji = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[75])))
	tG = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[179])))
	tH = m.Env.PyDict_SetItem(m, tF, tG, bL)
	a = m.M
	if !(jh <= tH) {
		Z = 246
		aa = bL
		ab = jh
		goto i
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jj {
		goto aP
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jk
	if jk != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aP:
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == 0 {
		c = b
		d = at
		e = 247
		goto a
	}
	cd = 0
	jl = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[75])))
	tJ = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[180])))
	tK = m.Env.PyDict_SetItem(m, tI, tJ, bM)
	a = m.M
	if !(cd <= tK) {
		jm = 0
		s = 247
		t = jm
		u = bM
		v = jm
		w = cd
		goto f
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jn {
		goto aQ
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jo
	if jo != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aQ:
	tL = m.G20
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tM
	H = 1
	I = m.Env.PyTuple_FromArray(m, b+48, H)
	a = m.M
	if I == 0 {
		c = b
		d = H
		e = 250
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jp {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = jp + 1
dc:
	cW = 250
	N = Fn8156(m, I)
	a = m.M
	if N == 0 {
		s = cW
		t = 0
		u = I
		v = I
		w = cd
		goto f
	}
	jq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jq {
		goto aR
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jr
	if jr != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aR:
	Y = Fn8157(m, N)
	a = m.M
	if Y == 0 {
		s = cW
		t = N
		u = I
		v = 0
		w = cd
		goto f
	}
	d1 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[181])))
	tN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[128])))
	tO = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[182])))
	ag = Fn8154(m, Y, N, js, js, tN, tO)
	a = m.M
	if ag == 0 {
		s = cW
		t = N
		u = I
		v = Y
		w = cd
		goto f
	}
	if N == I {
		goto dd
	}
	tP = m.G1
	tQ = m.Env.PyDict_SetItemString(m, ag, tP+88431, I)
	a = m.M
	if !(0 <= tQ) {
		s = cW
		t = N
		u = I
		v = Y
		w = ag
		goto f
	}
dd:
	jt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jt {
		goto aS
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ju
	if ju != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aS:
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[181])))
	aY = Fn8155(m, Y, tS, N, ag)
	a = m.M
	if aY == 0 {
		U = 250
		V = N
		W = Y
		X = ag
		goto j
	}
	tT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	jv = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[75])))
	tV = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[181])))
	tW = m.Env.PyDict_SetItem(m, tU, tV, aY)
	a = m.M
	if !(0 <= tW) {
		s = 250
		t = N
		u = aY
		v = Y
		w = ag
		goto f
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jw {
		goto aT
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jx
	if jx != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aT:
	jy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jy {
		goto aU
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jz
	if jz != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aU:
	jA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jA {
		goto aV
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jB
	if jB != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aV:
	jC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jC {
		goto aW
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jD
	if jD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aW:
	ce = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[183])))
	tY = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[128])))
	tZ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[75])))
	t0 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[184])))
	aZ = Fn8153(m, ce+836992, 8, tX, 0, tY, tZ, t0)
	a = m.M
	if aZ == 0 {
		c = b
		d = H
		e = 254
		goto a
	}
	t1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	jE = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[75])))
	t3 = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[183])))
	t4 = m.Env.PyDict_SetItem(m, t2, t3, aZ)
	a = m.M
	if !(0 <= t4) {
		f = b
		g = 254
		h = aZ
		goto b
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jF {
		goto aX
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jG
	if jG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aX:
	cf = m.G1
	jH = 0
	t5 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[185])))
	t6 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[128])))
	t7 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[75])))
	t8 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[186])))
	a0 = Fn8153(m, cf+837008, jH, t5, jH, t6, t7, t8)
	a = m.M
	if a0 == 0 {
		c = b
		d = H
		e = 273
		goto a
	}
	t9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	jI = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[75])))
	ub = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[185])))
	uc = m.Env.PyDict_SetItem(m, ua, ub, a0)
	a = m.M
	if !(0 <= uc) {
		f = b
		g = 273
		h = a0
		goto b
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jJ {
		goto aY
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jK
	if jK != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aY:
	cg = m.G1
	jL = 0
	ud = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[187])))
	ue = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[128])))
	uf = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[75])))
	ug = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[188])))
	a1 = Fn8153(m, cg+837024, jL, ud, jL, ue, uf, ug)
	a = m.M
	if a1 == 0 {
		c = b
		d = H
		e = 277
		goto a
	}
	uh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	jM = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[75])))
	uj = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[187])))
	uk = m.Env.PyDict_SetItem(m, ui, uj, a1)
	a = m.M
	if !(0 <= uk) {
		f = b
		g = 277
		h = a1
		goto b
	}
	jN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jN {
		goto aZ
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jO
	if jO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aZ:
	ch = m.G1
	jP = 0
	ul = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[189])))
	um = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[128])))
	un = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[75])))
	uo = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[190])))
	a2 = Fn8153(m, ch+837040, jP, ul, jP, um, un, uo)
	a = m.M
	if a2 == 0 {
		c = b
		d = H
		e = 292
		goto a
	}
	up = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	jQ = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[75])))
	ur = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[189])))
	us = m.Env.PyDict_SetItem(m, uq, ur, a2)
	a = m.M
	if !(0 <= us) {
		f = b
		g = 292
		h = a2
		goto b
	}
	jR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jR {
		goto a0
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jS
	if jS != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a0:
	ci = m.G1
	jT = 0
	ut = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[191])))
	uu = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[128])))
	uv = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[75])))
	uw = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[192])))
	a3 = Fn8153(m, ci+837056, jT, ut, jT, uu, uv, uw)
	a = m.M
	if a3 == 0 {
		c = b
		d = H
		e = 296
		goto a
	}
	ux = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	jU = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[75])))
	uz = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[191])))
	uA = m.Env.PyDict_SetItem(m, uy, uz, a3)
	a = m.M
	if !(0 <= uA) {
		f = b
		g = 296
		h = a3
		goto b
	}
	jV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jV {
		goto a1
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jW
	if jW != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a1:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = b
		d = H
		e = 304
		goto a
	}
	uB = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[122])))
	aC = Fn8151(m, uC)
	a = m.M
	if aC == 0 {
		f = b
		g = 304
		h = y
		goto b
	}
	uD = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[193])))
	uE = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(uE)+72))
	if jY == 0 {
		goto de
	}
	uF = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, aC, jX)
	a = m.M
	ah = uF
df:
	jZ = 0
	if ah != 0 {
		goto dg
	}
	U = 304
	V = y
	W = aC
	X = jZ
	goto j
de:
	uG = m.Env.PyObject_GetAttr(m, aC, jX)
	a = m.M
	ah = uG
	goto df
dg:
	j0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < j0 {
		goto a2
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = j1
	if j1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a2:
	uH = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[194])))
	uI = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(uI)+72))
	if j3 == 0 {
		goto dh
	}
	uJ = m.T0[j3].(func(*base.Module, int32, int32) int32)(m, ah, j2)
	a = m.M
	aD = uJ
di:
	if aD != 0 {
		goto dj
	}
	C = 304
	D = y
	E = ah
	goto g
dh:
	uK = m.Env.PyObject_GetAttr(m, ah, j2)
	a = m.M
	aD = uK
	goto di
dj:
	j4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < j4 {
		goto a3
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = j5
	if j5 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a3:
	j6 = 304
	uL = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[185])))
	bN = Fn8151(m, uM)
	a = m.M
	if bN == 0 {
		U = j6
		V = y
		W = aD
		X = jZ
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	bO = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bO == 0 {
		U = j6
		V = y
		W = aD
		X = bN
		goto j
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j7 {
		goto a4
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j8
	if j8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a4:
	j9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < j9 {
		goto a5
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ka
	if ka != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
a5:
	cj = 0
	uN = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[195])))
	uP = m.Env.PyDict_SetItem(m, y, uO, bO)
	a = m.M
	if uP < cj {
		mv = bO
		mw = cj
		goto N
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kb {
		goto a6
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kc
	if kc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
a6:
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[112])))
	aE = Fn8151(m, uR)
	a = m.M
	if aE == 0 {
		f = b
		g = 305
		h = y
		goto b
	}
	uS = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[193])))
	uT = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(uT)+72))
	if ke == 0 {
		goto dk
	}
	uU = m.T0[ke].(func(*base.Module, int32, int32) int32)(m, aE, kd)
	a = m.M
	ai = uU
dl:
	if ai != 0 {
		goto dm
	}
	s = 305
	t = y
	u = aE
	v = cj
	w = 0
	goto f
dk:
	uV = m.Env.PyObject_GetAttr(m, aE, kd)
	a = m.M
	ai = uV
	goto dl
dm:
	kf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kf {
		goto a7
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kg
	if kg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a7:
	uW = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[196])))
	uX = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(uX)+72))
	if ki == 0 {
		goto dn
	}
	uY = m.T0[ki].(func(*base.Module, int32, int32) int32)(m, ai, kh)
	a = m.M
	aF = uY
do:
	if aF != 0 {
		goto dp
	}
	C = 305
	D = y
	E = ai
	goto g
dn:
	uZ = m.Env.PyObject_GetAttr(m, ai, kh)
	a = m.M
	aF = uZ
	goto do
dp:
	kj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kj {
		goto a8
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kk
	if kk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a8:
	kl = 305
	u0 = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[189])))
	bP = Fn8151(m, u1)
	a = m.M
	if bP == 0 {
		s = kl
		t = y
		u = aF
		v = cj
		w = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	bQ = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bQ == 0 {
		s = kl
		t = y
		u = aF
		v = cj
		w = bP
		goto f
	}
	km = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < km {
		goto a9
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kn
	if kn != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a9:
	ko = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ko {
		goto ba
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kp
	if kp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ba:
	d2 = 0
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[197])))
	u4 = m.Env.PyDict_SetItem(m, y, u3, bQ)
	a = m.M
	if !(d2 <= u4) {
		U = 304
		V = y
		W = bQ
		X = d2
		goto j
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kq {
		goto bb
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kr
	if kr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bb:
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[181])))
	a4 = Fn8151(m, u6)
	a = m.M
	if a4 == 0 {
		f = b
		g = 306
		h = y
		goto b
	}
	ks = 306
	u7 = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[191])))
	bR = Fn8151(m, u8)
	a = m.M
	if bR == 0 {
		U = ks
		V = y
		W = a4
		X = d2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	bS = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bS == 0 {
		U = ks
		V = y
		W = a4
		X = bR
		goto j
	}
	kt = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kt {
		goto bc
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ku
	if ku != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bc:
	kv = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kv {
		goto bd
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kw
	if kw != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bd:
	kx = 0
	u9 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[198])))
	vb = m.Env.PyDict_SetItem(m, y, va, bS)
	a = m.M
	if vb < kx {
		mv = bS
		mw = kx
		goto N
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ky {
		goto be
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kz
	if kz != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
be:
	kA = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[75])))
	vd = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[199])))
	ve = m.Env.PyDict_SetItem(m, vc, vd, y)
	a = m.M
	if !(0 <= ve) {
		f = b
		g = 303
		h = y
		goto b
	}
	kB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kB {
		goto bf
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kC
	if kC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bf:
	ck = m.G1
	kD = 0
	vf = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[200])))
	vg = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[128])))
	vh = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[75])))
	vi = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[201])))
	a5 = Fn8153(m, ck+837072, kD, vf, kD, vg, vh, vi)
	a = m.M
	if a5 == 0 {
		c = b
		d = H
		e = 310
		goto a
	}
	vj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	kE = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[75])))
	vl = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[200])))
	vm = m.Env.PyDict_SetItem(m, vk, vl, a5)
	a = m.M
	if !(0 <= vm) {
		f = b
		g = 310
		h = a5
		goto b
	}
	kF = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kF {
		goto bg
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kG
	if kG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bg:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c = b
		d = H
		e = 321
		goto a
	}
	cl = 321
	vn = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[202])))
	vp = m.G33
	vq = m.Env.PyDict_SetItem(m, A, vo, vp)
	a = m.M
	if vq < 0 {
		f = b
		g = cl
		h = A
		goto b
	}
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[203])))
	vt = m.G27
	vu = m.Env.PyDict_SetItem(m, A, vs, vt)
	a = m.M
	if vu < 0 {
		f = b
		g = cl
		h = A
		goto b
	}
	vv = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[204])))
	vx = m.G25
	vy = m.Env.PyDict_SetItem(m, A, vw, vx)
	a = m.M
	if vy < 0 {
		f = b
		g = cl
		h = A
		goto b
	}
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[205])))
	vB = m.G58
	vC = m.Env.PyDict_SetItem(m, A, vA, vB)
	a = m.M
	if vC < 0 {
		f = b
		g = cl
		h = A
		goto b
	}
	vD = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[206])))
	bT = Fn8151(m, vE)
	a = m.M
	if bT == 0 {
		f = b
		g = cl
		h = A
		goto b
	}
	d3 = 0
	vF = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[207])))
	vH = m.Env.PyDict_SetItem(m, A, vG, bT)
	a = m.M
	if !(d3 <= vH) {
		s = 321
		t = A
		u = bT
		v = d3
		w = 0
		goto f
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kH {
		goto bh
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kI
	if kI != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bh:
	vI = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[119])))
	aG = Fn8151(m, vJ)
	a = m.M
	if aG == 0 {
		f = b
		g = 322
		h = A
		goto b
	}
	vK = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[208])))
	vL = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(vL)+72))
	if kK == 0 {
		goto dq
	}
	vM = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, aG, kJ)
	a = m.M
	a6 = vM
dr:
	if a6 != 0 {
		goto ds
	}
	s = 322
	t = A
	u = aG
	v = d3
	w = 0
	goto f
dq:
	vN = m.Env.PyObject_GetAttr(m, aG, kJ)
	a = m.M
	a6 = vN
	goto dr
ds:
	kL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kL {
		goto bi
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kM
	if kM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bi:
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[209])))
	vQ = m.Env.PyDict_SetItem(m, A, vP, a6)
	a = m.M
	if !(0 <= vQ) {
		C = 321
		D = A
		E = a6
		goto g
	}
	kN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kN {
		goto bj
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kO
	if kO != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bj:
	kP = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[75])))
	vS = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[210])))
	vT = m.Env.PyDict_SetItem(m, vR, vS, A)
	a = m.M
	if !(0 <= vT) {
		f = b
		g = 320
		h = A
		goto b
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kQ {
		goto bk
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kR
	if kR != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bk:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = b
		d = H
		e = 325
		goto a
	}
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[112])))
	aH = Fn8151(m, vV)
	a = m.M
	if aH == 0 {
		f = b
		g = 325
		h = x
		goto b
	}
	vW = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[211])))
	vX = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(vX)+72))
	if kT == 0 {
		goto dt
	}
	vY = m.T0[kT].(func(*base.Module, int32, int32) int32)(m, aH, kS)
	a = m.M
	a7 = vY
du:
	if a7 != 0 {
		goto dv
	}
	C = 325
	D = x
	E = aH
	goto g
dt:
	vZ = m.Env.PyObject_GetAttr(m, aH, kS)
	a = m.M
	a7 = vZ
	goto du
dv:
	kU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kU {
		goto bl
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kV
	if kV != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bl:
	d4 = 0
	v0 = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[212])))
	v2 = m.Env.PyDict_SetItem(m, x, v1, a7)
	a = m.M
	if v2 < d4 {
		cY = a7
		cZ = d4
		goto l
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kW {
		goto bm
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kX
	if kX != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bm:
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[112])))
	aI = Fn8151(m, v4)
	a = m.M
	if aI == 0 {
		f = b
		g = 325
		h = x
		goto b
	}
	v5 = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[213])))
	v6 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(v6)+72))
	if kZ == 0 {
		goto dw
	}
	v7 = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, aI, kY)
	a = m.M
	a8 = v7
dx:
	if a8 == 0 {
		cY = aI
		cZ = d4
		goto l
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < k0 {
		goto bn
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = k1
	if k1 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bn:
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[214])))
	wb = m.Env.PyDict_SetItem(m, x, wa, a8)
	a = m.M
	if 0 <= wb {
		goto dy
	}
	C = 325
	D = x
	E = a8
	goto g
dw:
	v8 = m.Env.PyObject_GetAttr(m, aI, kY)
	a = m.M
	a8 = v8
	goto dx
dy:
	k2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < k2 {
		goto bo
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = k3
	if k3 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bo:
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[112])))
	aJ = Fn8151(m, wd)
	a = m.M
	if aJ == 0 {
		f = b
		g = 325
		h = x
		goto b
	}
	we = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[215])))
	wf = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(wf)+72))
	if k5 == 0 {
		goto dz
	}
	wg = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, aJ, k4)
	a = m.M
	a9 = wg
dA:
	if a9 != 0 {
		goto dB
	}
	C = 325
	D = x
	E = aJ
	goto g
dz:
	wh = m.Env.PyObject_GetAttr(m, aJ, k4)
	a = m.M
	a9 = wh
	goto dA
dB:
	k6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < k6 {
		goto bp
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = k7
	if k7 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bp:
	d5 = 0
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[216])))
	wk = m.Env.PyDict_SetItem(m, x, wj, a9)
	a = m.M
	if wk < d5 {
		cY = a9
		cZ = d5
		goto l
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < k8 {
		goto bq
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = k9
	if k9 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bq:
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[112])))
	aK = Fn8151(m, wm)
	a = m.M
	if aK == 0 {
		f = b
		g = 326
		h = x
		goto b
	}
	wn = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[217])))
	wo = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(wo)+72))
	if lb == 0 {
		goto dC
	}
	wp = m.T0[lb].(func(*base.Module, int32, int32) int32)(m, aK, la)
	a = m.M
	ba = wp
dD:
	if ba == 0 {
		mt = aK
		mu = d5
		goto O
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lc {
		goto br
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ld
	if ld != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
br:
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[218])))
	wt = m.Env.PyDict_SetItem(m, x, ws, ba)
	a = m.M
	if 0 <= wt {
		goto dE
	}
	C = 325
	D = x
	E = ba
	goto g
dC:
	wq = m.Env.PyObject_GetAttr(m, aK, la)
	a = m.M
	ba = wq
	goto dD
dE:
	le = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < le {
		goto bs
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lf
	if lf != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bs:
	wu = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[112])))
	aL = Fn8151(m, wv)
	a = m.M
	if aL == 0 {
		f = b
		g = 326
		h = x
		goto b
	}
	ww = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[219])))
	wx = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(wx)+72))
	if lh == 0 {
		goto dF
	}
	wy = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, aL, lg)
	a = m.M
	bb = wy
dG:
	if bb != 0 {
		goto dH
	}
	C = 326
	D = x
	E = aL
	goto g
dF:
	wz = m.Env.PyObject_GetAttr(m, aL, lg)
	a = m.M
	bb = wz
	goto dG
dH:
	li = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < li {
		goto bt
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lj
	if lj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bt:
	d6 = 0
	wA = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[220])))
	wC = m.Env.PyDict_SetItem(m, x, wB, bb)
	a = m.M
	if wC < d6 {
		cY = bb
		cZ = d6
		goto l
	}
	lk = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lk {
		goto bu
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ll
	if ll != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bu:
	wD = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[112])))
	aM = Fn8151(m, wE)
	a = m.M
	if aM == 0 {
		f = b
		g = 326
		h = x
		goto b
	}
	wF = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[221])))
	wG = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(wG)+72))
	if ln == 0 {
		goto dI
	}
	wH = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, aM, lm)
	a = m.M
	bc = wH
dJ:
	if bc == 0 {
		mt = aM
		mu = d6
		goto O
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lo {
		goto bv
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lp
	if lp != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bv:
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[222])))
	wL = m.Env.PyDict_SetItem(m, x, wK, bc)
	a = m.M
	if 0 <= wL {
		goto dK
	}
	C = 325
	D = x
	E = bc
	goto g
dI:
	wI = m.Env.PyObject_GetAttr(m, aM, lm)
	a = m.M
	bc = wI
	goto dJ
dK:
	lq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lq {
		goto bw
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lr
	if lr != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bw:
	ls = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[75])))
	wN = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[223])))
	wO = m.Env.PyDict_SetItem(m, wM, wN, x)
	a = m.M
	if !(0 <= wO) {
		f = b
		g = 324
		h = x
		goto b
	}
	lt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lt {
		goto bx
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lu
	if lu != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bx:
	lv = 0
	d7 = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[78])))
	lw = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[224])))
	wQ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[128])))
	o = Fn8154(m, lv, wP, lw, lw, wQ, lv)
	a = m.M
	if o == 0 {
		c = b
		d = H
		e = 330
		goto a
	}
	cm = m.G1
	lx = 0
	wR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[225])))
	wS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[128])))
	wT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[75])))
	wU = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[226])))
	aN = Fn8153(m, cm+837088, lx, wR, lx, wS, wT, wU)
	a = m.M
	if aN == 0 {
		f = b
		g = 331
		h = o
		goto b
	}
	wV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	wW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	wX = m.G9
	wY = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[134])))
	if wW != wX {
		goto dL
	}
	wZ = m.Env.PyDict_SetItem(m, o, ly, aN)
	a = m.M
	lz = wZ
dM:
	if 0 <= lz {
		goto dN
	}
	C = 331
	D = o
	E = aN
	goto g
dL:
	w0 = m.Env.PyObject_SetItem(m, o, ly, aN)
	a = m.M
	lz = w0
	goto dM
dN:
	lA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lA {
		goto by
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lB
	if lB != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
by:
	cn = m.G1
	lC = 0
	w1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[227])))
	w2 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[128])))
	w3 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[75])))
	w4 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[228])))
	aO = Fn8153(m, cn+837104, lC, w1, lC, w2, w3, w4)
	a = m.M
	if aO == 0 {
		f = b
		g = 336
		h = o
		goto b
	}
	w5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	w6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	w7 = m.G9
	w8 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[229])))
	if w6 != w7 {
		goto dO
	}
	w9 = m.Env.PyDict_SetItem(m, o, lD, aO)
	a = m.M
	lE = w9
dP:
	if 0 <= lE {
		goto dQ
	}
	C = 336
	D = o
	E = aO
	goto g
dO:
	xa = m.Env.PyObject_SetItem(m, o, lD, aO)
	a = m.M
	lE = xa
	goto dP
dQ:
	lF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lF {
		goto bz
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lG
	if lG != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bz:
	co = m.G1
	lH = 0
	xb = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[230])))
	xc = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[128])))
	xd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[75])))
	xe = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[231])))
	aP = Fn8153(m, co+837120, lH, xb, lH, xc, xd, xe)
	a = m.M
	if aP == 0 {
		f = b
		g = 350
		h = o
		goto b
	}
	xf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	xg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	xh = m.G9
	xi = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[232])))
	if xg != xh {
		goto dR
	}
	xj = m.Env.PyDict_SetItem(m, o, lI, aP)
	a = m.M
	lJ = xj
dS:
	if 0 <= lJ {
		goto dT
	}
	C = 350
	D = o
	E = aP
	goto g
dR:
	xk = m.Env.PyObject_SetItem(m, o, lI, aP)
	a = m.M
	lJ = xk
	goto dS
dT:
	lK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lK {
		goto bA
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lL
	if lL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bA:
	cp = m.G1
	lM = 0
	xl = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[233])))
	xm = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[128])))
	xn = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[75])))
	xo = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[234])))
	aQ = Fn8153(m, cp+837136, lM, xl, lM, xm, xn, xo)
	a = m.M
	if aQ == 0 {
		f = b
		g = 364
		h = o
		goto b
	}
	xp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	xq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	xr = m.G9
	xs = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[235])))
	if xq != xr {
		goto dU
	}
	xt = m.Env.PyDict_SetItem(m, o, lN, aQ)
	a = m.M
	lO = xt
dV:
	if 0 <= lO {
		goto dW
	}
	C = 364
	D = o
	E = aQ
	goto g
dU:
	xu = m.Env.PyObject_SetItem(m, o, lN, aQ)
	a = m.M
	lO = xu
	goto dV
dW:
	lP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lP {
		goto bB
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lQ
	if lQ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bB:
	cq = m.G1
	lR = 0
	xv = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[236])))
	xw = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[128])))
	xx = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[75])))
	xy = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[237])))
	aR = Fn8153(m, cq+837152, lR, xv, lR, xw, xx, xy)
	a = m.M
	if aR == 0 {
		f = b
		g = 396
		h = o
		goto b
	}
	xz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	xA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	xB = m.G9
	xC = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[238])))
	if xA != xB {
		goto dX
	}
	xD = m.Env.PyDict_SetItem(m, o, lS, aR)
	a = m.M
	lT = xD
dY:
	if 0 <= lT {
		goto dZ
	}
	C = 396
	D = o
	E = aR
	goto g
dX:
	xE = m.Env.PyObject_SetItem(m, o, lS, aR)
	a = m.M
	lT = xE
	goto dY
dZ:
	lU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lU {
		goto bC
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lV
	if lV != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bC:
	lW = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[78])))
	xG = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[224])))
	xH = m.G8
	bd = Fn8155(m, xH, xG, xF, o)
	a = m.M
	if bd == 0 {
		f = b
		g = 330
		h = o
		goto b
	}
	xI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	lX = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[75])))
	xK = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[224])))
	xL = m.Env.PyDict_SetItem(m, xJ, xK, bd)
	a = m.M
	if !(0 <= xL) {
		C = 330
		D = o
		E = bd
		goto g
	}
	lY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lY {
		goto bD
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lZ
	if lZ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bD:
	l1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < l1 {
		goto bE
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = l2
	if l2 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bE:
	l3 = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[75])))
	xN = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[239])))
	xO = m.G5
	xP = m.Env.PyDict_SetItem(m, xM, xN, xO)
	a = m.M
	if !(0 <= xP) {
		c = b
		d = H
		e = 422
		goto a
	}
	cr = m.G1
	l4 = 0
	xQ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[238])))
	xR = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[128])))
	xS = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[75])))
	xT = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[240])))
	be = Fn8153(m, cr+837168, l4, xQ, l4, xR, xS, xT)
	a = m.M
	if be == 0 {
		c = b
		d = H
		e = 425
		goto a
	}
	xU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	l5 = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[75])))
	xW = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[238])))
	xX = m.Env.PyDict_SetItem(m, xV, xW, be)
	a = m.M
	if !(0 <= xX) {
		f = b
		g = 425
		h = be
		goto b
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < l6 {
		goto bF
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = l7
	if l7 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bF:
	cs = m.G1
	l8 = 0
	xY = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[241])))
	xZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[128])))
	x0 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[75])))
	x1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[242])))
	bf = Fn8153(m, cs+837184, l8, xY, l8, xZ, x0, x1)
	a = m.M
	if bf == 0 {
		c = b
		d = H
		e = 436
		goto a
	}
	x2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	l9 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[75])))
	x4 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[241])))
	x5 = m.Env.PyDict_SetItem(m, x3, x4, bf)
	a = m.M
	if !(0 <= x5) {
		f = b
		g = 436
		h = bf
		goto b
	}
	ma = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ma {
		goto bG
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mb
	if mb != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bG:
	mc = 449
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[155])))
	ct = Fn8151(m, x7)
	a = m.M
	if ct == 0 {
		c = b
		d = H
		e = mc
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cX = Fn8152(m, ct, b+52, -2147483648, 0)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < md {
		goto bH
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = me
	if me != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bH:
	if cX == 0 {
		c = b
		d = H
		e = mc
		goto a
	}
	mf = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mf {
		goto bI
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = mg
	if mg != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bI:
	bU = m.Env.PyDict_New(m)
	a = m.M
	if bU == 0 {
		goto e
	}
	mh = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[75])))
	x9 = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[243])))
	ya = m.Env.PyDict_SetItem(m, x8, x9, bU)
	a = m.M
	if !(0 <= ya) {
		f = b
		g = 1
		h = bU
		goto b
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < mi {
		aj = b
		goto k
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = mj
	if mj != 0 {
		aj = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	aj = b
	goto k
bN:
	yi = m.Env.PyErr_Occurred(m)
	a = m.M
	if yi != 0 {
		aj = c
		goto k
	}
	yj = m.G1
	yk = m.G3
	yl = *(*int32)(unsafe.Add(a, uint32(yk)))
	m.Env.PyErr_SetString(m, yl, yj+8250)
	a = m.M
	aj = c
	goto k
bP:
	mS = 0
	goto bQ
}
