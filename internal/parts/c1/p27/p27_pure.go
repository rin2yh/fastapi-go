//go:build !arm64 && !amd64

package p27

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p26"
	"unsafe"
)

func Fn1262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a9, pI, b, c, pJ, pK, gf, dP, pL, pM, pN, gg, gh, bv, gi, pO int32
	var pP, gj, gk, b3, pQ, gl, u, dQ, aK, b4, gm, gn, pR, pS, dR, gp int32
	var pT, pU, pV, dS, gq, dT, gr, gs, gt, pW, E, pX, pY, gu, b5, gv int32
	var dU, gw, gx, gy, dV, gz, pZ, p0, J, dW, p1, p2, gA, b6, p3, dX int32
	var gB, dY, gC, dZ, gD, d0, p4, gE, ba, gF, p5, p6, p7, d1, gG, gH int32
	var b7, p8, gI, gJ, b8, gK, gL, p9, gM, d2, qa, gN, qb, qc, K, gO int32
	var gP, gQ, gR, qd, qe, U, gS, d3, gT, gU, gV, qf, qg, qh, qi, gW int32
	var gX, gY, gZ, g0, b9, bb, qj, ap, qk, g1, ql, g2, qm, qn, A, g3 int32
	var g4, g5, g6, g7, g8, qo, bw, qp, qq, d4, qr, qs, qt, ai, qu, qv int32
	var qw, qx, qy, d5, g9, ha, hb, qz, bx, hc, hd, d6, bc, qA, aq, qB int32
	var he, qC, hf, qD, qE, L, hg, hh, hi, hj, qF, qG, hk, hl, d7, hm int32
	var hn, ho, ca, cb, hp, hq, by, qH, qI, hr, hs, d8, bd, ht, qJ, qK int32
	var qL, hu, hv, qM, cc, qN, qO, qP, bz, qQ, qR, hw, hx, qS, qT, bA int32
	var v, qU, hy, d9, qV, hz, qW, qX, cd, hA, B, ea, hB, qY, hC, qZ int32
	var q0, hD, ce, hE, q1, hF, q2, q3, q4, hG, cf, hH, hI, hJ, hK, hL int32
	var hM, bB, bC, bD, hN, be, bE, cg, q5, q6, q7, q8, q9, hO, eb, hP int32
	var ra, ec, ed, hQ, rb, hR, ch, ci, bf, cj, ck, ee, ef, e, eg, eh int32
	var cl, hS, hT, cm, rc, hU, hV, cn, hW, rd, ei, re, bF, hX, hY, rf int32
	var rg, rh, hZ, aj, ri, rj, co, ej, h0, h1, h2, h3, h4, bG, h5, h6 int32
	var rk, rl, rm, cp, h7, h8, cq, h9, ia, ek, bH, bI, rn, ro, aL, ib int32
	var rp, rq, el, ic, id, ie, ig, ih, ii, em, ij, ik, cr, rr, bg, il int32
	var en, im, in, io, cs, ip, iq, ir, rs, is, eo, rt, it, ru, rv, ep int32
	var eq, ct, iu, iv, rw, iw, er, rx, ix, ry, rz, N, es, rA, rB, rC int32
	var rD, iy, iz, bJ, iA, iB, iC, iD, iE, iF, iG, iH, rE, iI, et, eu int32
	var rF, bh, cu, V, iJ, iK, rG, iL, iM, rH, rI, rJ, iN, rK, iO, cv int32
	var iP, iQ, ev, rL, iR, bi, aM, cw, ar, iS, iT, rM, iU, rN, iV, rO int32
	var rP, ew, iW, iX, cx, rQ, rR, as, rS, iY, rT, iZ, rU, rV, W, i0 int32
	var i1, rW, rX, cy, cz, i2, i3, i4, i5, ex, bK, i6, i7, rY, rZ, bj int32
	var i8, i9, cA, cB, r0, ja, jb, jc, jd, je, jf, jg, jh, r1, r2, r3 int32
	var r4, r5, r6, r7, ji, ey, jj, jk, cC, jl, cD, jm, jn, r8, ez, jo int32
	var r9, sa, jp, cE, jq, jr, bL, js, sb, sc, jt, ju, jv, cF, sd, jw int32
	var d, jx, eA, cG, ak, se, sf, jy, sg, eB, jz, eC, jA, jB, eD, cH int32
	var eE, jC, sh, si, sj, jD, jE, jF, sk, sl, sm, jG, cI, jH, jI, cJ int32
	var eF, jJ, sn, jK, eG, jL, so, jM, sp, cK, jN, jO, F, cL, jP, sq int32
	var sr, jQ, jR, eH, jS, ss, jT, eI, jU, jV, bM, st, su, sv, sw, eJ int32
	var jW, jX, jY, sx, sy, sz, eK, jZ, eL, j0, j1, j2, sA, G, cM, j3 int32
	var eM, j4, j5, eN, sB, eO, cN, j6, j7, j8, j9, eP, sC, ka, kb, sD int32
	var sE, sF, kc, sG, sH, kd, ke, kf, cO, kg, kh, cP, sI, ki, kj, kk int32
	var aN, sJ, at, sK, kl, sL, sM, sN, cQ, eQ, km, kn, ko, kp, bN, kq int32
	var kr, eR, eS, eT, sO, sP, eU, ks, sQ, sR, eV, sS, sT, eW, kt, ku int32
	var sU, kv, eX, sV, kw, sW, sX, O, au, kx, sY, sZ, s0, s1, ky, kz int32
	var kA, kB, kC, s2, cR, bO, s3, cS, s4, s5, eY, aO, kD, kE, s6, eZ int32
	var s7, bP, kF, kG, s8, s9, ta, e0, e1, aP, tb, kH, tc, kI, td, te int32
	var X, kJ, kK, kL, tf, tg, bk, bl, kM, kN, e2, e3, kO, kP, av, cT int32
	var aQ, cU, th, ti, Y, kQ, kR, kS, kT, e4, Z, tj, tk, kU, cV, kV int32
	var tl, kW, tm, tn, to, e5, cW, kX, kY, kZ, k0, k1, k2, tp, tq, aa int32
	var aR, k3, k4, tr, e6, ts, bQ, k5, k6, tt, tu, tv, e7, e8, aS, tw int32
	var k7, tx, k8, ty, tz, ab, k9, la, lb, tA, tB, bm, bn, lc, ld, e9 int32
	var fa, le, lf, aw, aT, cX, cY, tC, tD, tE, lg, lh, li, lj, fb, al int32
	var tF, tG, lk, cZ, ll, tH, lm, tI, tJ, tK, fc, c0, ln, lo, fd, lp int32
	var lq, lr, ls, ax, lt, tL, tM, bo, fe, lu, lv, lw, tN, tO, tP, tQ int32
	var tR, tS, tT, tU, lx, ly, tV, aU, lz, ff, fg, lA, lB, tW, lC, fh int32
	var tX, lD, tY, tZ, c1, fi, c2, lE, lF, t0, lG, fj, t1, lH, t2, t3 int32
	var P, lI, t4, t5, t6, t7, lJ, lK, lL, lM, lN, lO, t8, fk, aV, t9 int32
	var lP, fl, lQ, fm, lR, ua, aW, C, H, lS, ub, fn, uc, bR, lT, lU int32
	var ud, ue, uf, lV, Q, ug, lW, uh, lX, ui, uj, R, lY, lZ, l3, uk int32
	var ul, um, fo, l4, fp, l5, l6, l7, l8, fq, l9, ma, un, fr, aX, uo int32
	var mb, fs, mc, ft, md, up, aY, am, ac, uq, ur, me, mf, c3, mg, mh int32
	var aZ, mi, us, ut, uu, c4, mj, mk, ml, mm, a0, mn, uv, mo, uw, ux int32
	var mp, mq, mr, fu, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD int32
	var c5, c6, c7, mE, mF, c8, mG, uy, w, uz, a1, uA, S, uB, uC, uD int32
	var bS, fv, fw, mH, mI, fx, fy, mJ, fz, uE, fA, mK, uF, mL, fB, mM int32
	var fC, fD, mN, mO, fE, mP, uG, I, c9, uH, uI, mQ, fF, mR, fG, uJ int32
	var mS, uK, uL, an, fH, uM, mT, uN, mU, uO, uP, mV, fI, uQ, uR, uS int32
	var uT, mW, fJ, mX, mY, mZ, fK, m0, m1, m2, da, m3, m4, m5, db, m6 int32
	var m7, m8, dc, m9, na, nb, dd, nc, nd, ne, nf, ng, nh, ni, nj, nk int32
	var uU, fL, uV, bT, nl, nm, uW, uX, uY, nn, fM, no, a2, uZ, np, u0 int32
	var nq, u1, u2, ad, fN, nr, ns, nt, u3, u4, bp, bq, nu, nv, fO, fP int32
	var nw, nx, de, a3, ay, df, u5, ae, ny, nz, nA, nB, nC, u6, u7, u8 int32
	var u9, fQ, nD, nE, nF, nG, nH, va, nI, fR, vb, nJ, vc, vd, af, a4 int32
	var nK, nL, ve, fS, vf, bU, nM, nN, vg, vh, vi, fT, fU, a5, vj, nO int32
	var vk, nP, vl, vm, ag, nQ, nR, nS, vn, vo, br, bs, nT, nU, fV, fW int32
	var nV, nW, az, dg, a6, dh, nX, ah, nY, nZ, n0, n1, n2, vp, vq, n3 int32
	var di, n4, vr, vs, vt, dj, dk, n5, n6, fX, vu, fY, n7, n8, n9, oa int32
	var ob, oc, od, oe, of, og, dl, bt, oh, oi, dm, oj, ok, ol, dn, om int32
	var on, oo, do, op, oq, aA, or, vv, dp, a7, aB, vw, os, vx, vy, vz int32
	var vA, vB, fZ, ot, f0, ou, vC, ov, f1, ow, vD, vE, f2, dq, vF, f3 int32
	var vG, bV, ox, oy, vH, vI, vJ, oz, ao, vK, oA, vL, oB, vM, vN, D int32
	var f4, oC, oD, oE, vO, oF, vP, a8, oG, vQ, vR, f5, oH, oI, oJ, oK int32
	var oL, oM, f6, oN, oO, oP, dr, oQ, oR, oS, ds, oT, oU, oV, dt, oW int32
	var oX, oY, du, oZ, o0, o1, o2, o3, o4, o5, x, y, z, o6, dv, o7 int32
	var o8, o9, pa, pb, pc, dw, bW, pd, dx, pe, vS, vT, pf, pg, f, g int32
	var h, ph, f7, f8, f9, pi, ga, gb, pj, bX, bY, bZ, pk, aC, aD, aE int32
	var aF, aG, i, j, k, pl, l, n, o, p, q, r, s, t, dy, dz int32
	var dA, dB, dC, dD, dE, dF, pm, pn, dG, dH, po, bu, b0, T, b1, aH int32
	var aI, aJ, dI, pp, pq, dJ, pr, ps, dK, pt, pu, dL, pv, pw, px, py int32
	var dM, pz, pA, pB, pC, pD, pE, gc, vU, pF, b2, dN, dO, gd, ge int32
	var vV, vW float64
	var vX, vY, pG, pH int64
	_, _, _, _ = r5, sw, sz, sF
	a9 = 0
	pI = m.G0
	b = pI - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	pJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch pJ {
	case 0:
		goto cF
	case 1:
		goto cG
	default:
		gd = b
		ge = a9
	}
aX:
	m.G0 = gd + 112
	return ge
r:
	*(*int32)(unsafe.Add(a, uint32(b2)+56)) = -1
	Fn1020(m, b2)
	a = m.M
	gd = dN
	ge = dO
	goto aX
m:
	dI = *(*int32)(unsafe.Add(a, uint32(T)+100))
	if dI == 0 {
		goto E
	}
	pp = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < pp {
		goto E
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = pq
	if pq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
E:
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+96))
	if dJ == 0 {
		goto F
	}
	pr = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < pr {
		goto F
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ps
	if ps != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
F:
	dK = *(*int32)(unsafe.Add(a, uint32(T)+92))
	if dK == 0 {
		goto G
	}
	pt = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < pt {
		goto G
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = pu
	if pu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
G:
	dL = *(*int32)(unsafe.Add(a, uint32(T)+88))
	if dL == 0 {
		goto H
	}
	pv = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < pv {
		goto H
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = pw
	if pw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
H:
	if aH == 0 {
		goto I
	}
	px = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < px {
		goto I
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = py
	if py != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	dM = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if dM == 0 {
		goto J
	}
	pz = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < pz {
		goto J
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = pA
	if pA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
J:
	if aJ == 0 {
		goto K
	}
	pB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pB {
		goto K
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pC
	if pC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	if aI == 0 {
		goto L
	}
	pD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pD {
		goto L
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pE
	if pE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	gc = 0
	vU = *(*int32)(unsafe.Add(a, uint32(b0)+88))
	if vU == gc {
		b2 = bu
		dN = T
		dO = gc
		goto r
	}
	pF = m.G1
	Fn1168(m)
	a = m.M
	Fn1009(m, pF+19672, b1, pF+2354)
	a = m.M
	b2 = bu
	dN = T
	dO = gc
	goto r
s:
	po = 0
	bu = l0
	b0 = l1
	T = b
	b1 = dG
	aH = dH
	aI = po
	aJ = po
	goto m
aY:
	pm = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < pm {
		bu = dy
		b0 = dz
		T = dA
		b1 = dB
		aH = dC
		aI = dE
		aJ = dF
		goto m
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = pn
	if pn != 0 {
		bu = dy
		b0 = dz
		T = dA
		b1 = dB
		aH = dC
		aI = dE
		aJ = dF
		goto m
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	bu = dy
	b0 = dz
	T = dA
	b1 = dB
	aH = dC
	aI = dE
	aJ = dF
	goto m
c:
	if r == 0 {
		bu = l
		b0 = n
		T = o
		b1 = p
		aH = q
		aI = s
		aJ = t
		goto m
	}
	dy = l
	dz = n
	dA = o
	dB = p
	dC = q
	dD = r
	dE = s
	dF = t
	goto aY
a:
	pl = 0
	l = l0
	n = l1
	o = b
	p = i
	q = pl
	r = j
	s = k
	t = pl
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	i = aE
	j = J
	k = gP
	goto a
n:
	pk = 0
	aC = pk
	aD = pk
	aE = bX
	aF = bY
	aG = bZ
	goto f
aZ:
	pj = 0
	bX = gO
	bY = pj
	bZ = pj
	goto n
M:
	bX = ga
	bY = 0
	bZ = gb
	goto n
N:
	pi = 0
	aC = f7
	aD = pi
	aE = f8
	aF = pi
	aG = f9
	goto f
a0:
	i = 773
	j = e
	k = 0
	goto a
a1:
	ph = 0
	l = l0
	n = l1
	o = b
	p = 788
	q = d
	r = e
	s = ph
	t = ph
	goto c
b:
	l = l0
	n = l1
	o = b
	p = f
	q = g
	r = e
	s = h
	t = 0
	goto c
a2:
	i = 827
	j = pf
	k = pg
	goto a
a3:
	iG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iG {
		goto a4
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iH
	if iH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a4:
	if iF != 0 {
		goto k
	}
	rE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iI = m.Env.PyObject_Size(m, rE)
	a = m.M
	if iI == -1 {
		i = es
		j = e
		k = eq
		goto a
	}
	if iI < 2 {
		goto k
	}
	et = 0
	eu = 780
	rF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bh = Fn1176(m, rF, 1, et)
	a = m.M
	if bh == et {
		i = eu
		j = e
		k = et
		goto a
	}
	cu = 0
	V = Fn1176(m, bh, cu, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	if V == cu {
		f = eu
		g = bh
		h = cu
		goto b
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iJ {
		goto a5
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iK
	if iK != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a5:
	rG = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[0])))
	if V != iL {
		goto cH
	}
	cv = 1
O:
	iP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iP {
		goto a6
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iQ
	if iQ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a6:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ev
	if cv == ev {
		goto k
	}
	rL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iR = 0
	bi = Fn1176(m, rL, 1, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	aM = 781
	if bi == iR {
		i = aM
		j = e
		k = ev
		goto a
	}
	cw = 0
	ar = Fn1176(m, bi, 1, cw)
	a = m.M
	if ar == cw {
		i = aM
		j = e
		k = cw
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iS {
		goto a7
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iT
	if iT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a7:
	rM = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[1])))
	rN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(rN)+72))
	if iV == 0 {
		goto cI
	}
	rO = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, ar, iU)
	a = m.M
	ew = rO
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ew
	if ew == 0 {
		f = aM
		g = ar
		h = cw
		goto b
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iW {
		goto a8
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iX
	if iX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a8:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cx
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[2])))
	as = Fn998(m, rR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	if as == cx {
		i = aM
		j = e
		k = cx
		goto a
	}
	rS = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[3])))
	rT = *(*int32)(unsafe.Add(a, uint32(as)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(rT)+72))
	if iZ == 0 {
		goto cK
	}
	rU = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, as, iY)
	a = m.M
	W = rU
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	if W == 0 {
		i = aM
		j = e
		k = cx
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < i0 {
		goto a9
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = i1
	if i1 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	rW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	rX = m.G32
	if rW == rX {
		goto cM
	}
	ex = 0
	bK = W
	i6 = -2147483647
	i7 = b + 76
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ex
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rZ
	bj = Fn1001(m, bK, i7, i6)
	a = m.M
	Fn975(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < i8 {
		goto ba
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = i9
	if i9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ba:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cA
	if bj == cA {
		i = aM
		j = e
		k = cA
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	r0 = Fn1254(m, cB, bj)
	a = m.M
	if r0 == -1 {
		f = aM
		g = bj
		h = cA
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ja {
		goto bb
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jb
	if jb != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	jc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jc {
		goto bc
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jd
	if jd != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bc:
	je = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+56))
	if jg == 0 {
		goto cO
	}
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+4))
	if jh != 0 {
		goto cP
	}
cO:
	r1 = *(*int32)(unsafe.Add(a, uint32(jf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r1
	r2 = m.G1
	r3 = m.G26
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = m.Env.PyErr_Format(m, r4, r2+62991, b+64)
	a = m.M
cQ:
	i = 783
	j = e
	k = 0
	goto a
P:
	iA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iA {
		goto bd
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iB
	if iB != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bd:
	iC = m.G5
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < iD {
		b2 = l0
		dN = b
		dO = iC
		goto r
	}
	iE = m.G5
	*(*int32)(unsafe.Add(a, uint32(iE))) = iD + 1
	b2 = l0
	dN = b
	dO = iE
	goto r
Q:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ef
	if cl == 0 {
		goto R
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hS {
		goto R
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hT
	if hT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
R:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = rc
	if cm == 0 {
		goto S
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hU {
		goto S
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hV
	if hV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
S:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	hW = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[5])))
	ei = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[6])))
	re = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, rd, ei, re)
	a = m.M
	if bF == cn {
		goto cR
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hX {
		aj = bF
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = hX + 1
	aj = bF
be:
	ri = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	rj = m.G32
	if ri == rj {
		goto cS
	}
	h4 = 0
	bG = aj
	h5 = b + 76
	h6 = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h4
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rl
	rm = Fn1001(m, bG, h5, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rm
	cp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cp == 0 {
		goto T
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < h7 {
		goto T
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = h8
	if h8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
T:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cq
	h9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < h9 {
		goto bf
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ia
	if ia != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bf:
	ek = 773
	bH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bH == 0 {
		i = ek
		j = e
		k = cq
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	rn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rn
	ro = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[7])))
	if aL == 0 {
		i = ek
		j = e
		k = cq
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ib {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ib + 1
cU:
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[8])))
	el = m.Env.PyObject_Vectorcall(m, rq, b+76, int32(-2147483647), aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = el
	if bI == 0 {
		goto U
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ic {
		goto U
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = id
	if id != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ie {
		goto bg
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ig
	if ig != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ih {
		goto bh
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ii
	if ii != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bh:
	if el == 0 {
		i = ek
		j = e
		k = cq
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = el
	ij = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < ij {
		goto bi
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = ik
	if ik != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bi:
	cr = 0
	rr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bg = Fn1176(m, rr, cr, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	il = 774
	if bg == cr {
		i = il
		j = e
		k = cr
		goto a
	}
	en = 0
	im = Fn1176(m, bg, 1, en)
	a = m.M
	if im == en {
		i = il
		j = e
		k = en
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < in {
		goto bj
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = io
	if io != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bj:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = im
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ip
	if cs == ip {
		goto V
	}
	iq = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iq {
		goto V
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ir
	if ir != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
V:
	rs = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[9])))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rt = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	it = *(*int32)(unsafe.Add(a, uint32(rt)+72))
	if it == 0 {
		goto cV
	}
	ru = m.T0[it].(func(*base.Module, int32, int32) int32)(m, eo, is)
	a = m.M
	ep = ru
cW:
	eq = 0
	if ep != 0 {
		goto cX
	}
	i = 775
	j = e
	k = eq
	goto a
t:
	ee = 0
	switch ch + 1 {
	case 0:
		l = l0
		n = l1
		o = b
		p = 772
		q = ee
		r = bf
		s = ee
		t = ee
		goto c
	case 1:
		bJ = bf
		goto P
	default:
		ef = ci
		e = bf
		eg = cj
		eh = ck
		goto Q
	}
bk:
	q5 = m.Env.PyDict_Size(m, be)
	a = m.M
	if bE == q5 {
		goto cY
	}
	q6 = m.G1
	q7 = m.G6
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	m.Env.PyErr_SetString(m, q8, q6+43941)
	a = m.M
	ch = -1
	ci = 0
	bf = be
	cj = bE
	ck = cg
	goto t
o:
	hN = 0
	dy = l0
	dz = l1
	dA = b
	dB = bB
	dC = bC
	dD = bD
	dE = hN
	dF = hN
	goto aY
h:
	if dW != 0 {
		goto cZ
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p2 = m.G22
	gA = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p1 != p2 {
		goto c0
	}
	if gA <= b6 {
		goto bl
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(p3+b6<<2)))
	gB = *(*int32)(unsafe.Add(a, uint32(dX)))
	if gB < 1073741824 {
		dZ = dX
		gD = gB
		goto bm
	}
	d0 = dX
bn:
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p4 + 1
	gJ = d0
c1:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gJ
	if b8 == 0 {
		goto W
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gK {
		goto W
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gL
	if gL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
W:
	p9 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[10])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qa = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(qa)+72))
	if gN == 0 {
		goto c2
	}
	qb = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, d2, gM)
	a = m.M
	K = qb
c3:
	gO = 764
	gP = 0
	if K == gP {
		goto aZ
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gQ {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = gQ + 1
c4:
	gR = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qd
	qe = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	U = m.Env.PyObject_VectorcallMethod(m, qe, b+72, int32(-2147483646), int32(0))
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gS {
		goto X
	}
	d3 = gS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d3
	if d3 != 0 {
		gU = d3
		goto c5
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gT {
		goto X
	}
	gU = gT
c5:
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gV
	if gV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	if U == 0 {
		goto aZ
	}
	qf = m.G33
	if U == qf {
		goto bo
	}
	qg = m.G34
	if U == qg {
		goto bo
	}
	qh = m.G5
	if U != qh {
		goto c6
	}
bo:
	qi = m.G33
	gY = base.B2i32(U == qi)
c7:
	gZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gZ {
		goto bp
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g0
	if g0 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bp:
	if gY == 0 {
		goto h
	}
	b9 = 766
	bb = 0
	qj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ap = Fn1176(m, qj, bb, bb)
	a = m.M
	if ap == bb {
		ga = b9
		gb = bb
		goto M
	}
	qk = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[10])))
	ql = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(ql)+72))
	if g2 == 0 {
		goto c8
	}
	qm = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, ap, g1)
	a = m.M
	A = qm
c9:
	if A != 0 {
		goto da
	}
	g3 = ap
	g4 = b9
	g5 = bb
db:
	g6 = 0
	aC = g6
	aD = g3
	aE = g4
	aF = g6
	aG = g5
	goto f
cG:
	u = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dQ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	if l2 == dQ {
		pf = u
		pg = dQ
		goto a2
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if gm != 0 {
		be = u
		bE = b4
		cg = gm
		goto bk
	}
	gn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	pR = m.G16
	if gn != pR {
		goto dc
	}
	pS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if pS <= aK {
		bJ = u
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK + 1
	dR = *(*int32)(unsafe.Add(a, uint32(u+aK<<2+16)))
	gp = *(*int32)(unsafe.Add(a, uint32(dR)))
	if gp < 1073741824 {
		dT = dR
		gr = gp
		goto bq
	}
	E = dR
Y:
	pX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(pX)+87)))
	if pY&4 == 0 {
		goto dd
	}
	gu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if gu != 2 {
		goto de
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gv {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gv + 1
df:
	dU = *(*int32)(unsafe.Add(a, uint32(E)+20))
	gw = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < gw {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = gw + 1
dg:
	gx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gx {
		goto br
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gy
	if gy != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	ef = b5
	e = u
	eg = b4
	eh = 0
	goto Q
cF:
	pK = m.G5
	if l2 == pK {
		goto dh
	}
	gf = 755
	dP = 0
	if l2 == dP {
		dG = gf
		dH = dP
		goto s
	}
	pL = m.G1
	pM = m.G26
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	m.Env.PyErr_SetString(m, pN, pL+35711)
	a = m.M
	dG = gf
	dH = dP
	goto s
dh:
	gg = 0
	gh = m.Env.PyDict_New(m)
	a = m.M
	if gh == 0 {
		dG = 762
		dH = gg
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gh
	bv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gi = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	pO = m.G22
	if gi == pO {
		goto di
	}
	pP = m.G16
	if gi != pP {
		goto dj
	}
di:
	gj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gj {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gj + 1
dk:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gk
	J = bv
	dW = gk
	goto h
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -1
	b3 = m.Env.PyObject_GetIter(m, bv)
	a = m.M
	if b3 == 0 {
		dG = 763
		dH = gg
		goto s
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(pQ)+112))
	if gl != 0 {
		J = b3
		dW = gl
		goto h
	}
	bB = 763
	bC = 0
	bD = b3
	goto o
dl:
	gs = m.Env.PyIter_Next(m, u)
	a = m.M
	if gs != 0 {
		E = gs
		goto Y
	}
	gt = 0
	pW = Fn1263(m)
	a = m.M
	ch = pW
	ci = gt
	bf = u
	cj = b4
	ck = gt
	goto t
bq:
	*(*int32)(unsafe.Add(a, uint32(dT))) = gr + 1
	E = dT
	goto Y
dc:
	pT = m.G22
	if gn != pT {
		goto dl
	}
	pU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if pU <= aK {
		bJ = u
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK + 1
	pV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(pV+aK<<2)))
	gq = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741824 <= gq {
		E = dS
		goto Y
	}
	dT = dS
	gr = gq
	goto bq
dd:
	pZ = Fn1265(m, E, b+100, b+92)
	a = m.M
	if pZ == 0 {
		goto dm
	}
	bB = 772
	bC = 0
	bD = u
	goto o
de:
	dV = 0
	gz = 772
	if gu < dV {
		bB = gz
		bC = dV
		bD = u
		goto o
	}
	Fn1264(m, E)
	a = m.M
	bB = gz
	bC = dV
	bD = u
	goto o
dm:
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ef = p0
	e = u
	eg = b4
	eh = 0
	goto Q
Z:
	gG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gG {
		goto bs
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gH
	if gH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p8 = m.Env.PyDict_Size(m, b7)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gI {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gI + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	be = b7
	bE = p8
	cg = 1
	goto bk
bl:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d1
	goto Z
cZ:
	gE = m.T0[dW].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if gE != 0 {
		gJ = gE
		goto c1
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	gF = m.Env.PyErr_Occurred(m)
	a = m.M
	if gF == ba {
		goto Z
	}
	p5 = m.G37
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = Fn1033(m, gF, p6)
	a = m.M
	if p7 != 0 {
		goto do
	}
	bB = 763
	bC = ba
	bD = J
	goto o
bm:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gD + 1
	d0 = dZ
	goto bn
c0:
	if gA <= b6 {
		goto bl
	}
	dY = *(*int32)(unsafe.Add(a, uint32(J+16+b6<<2)))
	gC = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < gC {
		d0 = dY
		goto bn
	}
	dZ = dY
	gD = gC
	goto bm
do:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
c2:
	qc = m.Env.PyObject_GetAttr(m, d2, gM)
	a = m.M
	K = qc
	goto c3
da:
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g7 {
		goto bt
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g8
	if g8 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bt:
	qo = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[13])))
	qp = m.G5
	if bw != qp {
		goto dp
	}
	qq = m.G5
	if A != qq {
		goto u
	}
	bx = 0
v:
	hc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hc {
		goto bu
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hd
	if hd != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bu:
	if bx != 0 {
		goto h
	}
	d6 = 768
	bc = 0
	qA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aq = Fn1176(m, qA, bc, bc)
	a = m.M
	if aq == bc {
		ga = d6
		gb = bc
		goto M
	}
	qB = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[14])))
	qC = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(qC)+72))
	if hf == 0 {
		goto dq
	}
	qD = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, aq, he)
	a = m.M
	L = qD
dr:
	if L == 0 {
		bX = d6
		bY = aq
		bZ = bc
		goto n
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hg {
		goto bv
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hh
	if hh != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bv:
	hi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hi {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hi + 1
ds:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hj
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	hk = m.Env.PyObject_VectorcallMethod(m, qG, b+72, int32(-2147483647), hj)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hl {
		goto aa
	}
	d7 = hl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 != 0 {
		hn = d7
		goto dt
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hm {
		goto aa
	}
	hn = hm
dt:
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ho
	if ho != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aa:
	ca = 0
	if hk == ca {
		aC = ca
		aD = ca
		aE = d6
		aF = ca
		aG = bc
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hk
	if cb == 0 {
		goto ab
	}
	hp = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hp {
		goto ab
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hq
	if hq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ab:
	by = 0
	qH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hr = m.Env.PyDict_Contains(m, qH, qI)
	a = m.M
	if by <= hr {
		goto du
	}
	bX = 769
	bY = by
	bZ = 0
	goto n
c6:
	gW = 0
	gX = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if gX < gW {
		g3 = U
		g4 = gO
		g5 = gW
		goto db
	}
	gY = gX
	goto c7
c8:
	qn = m.Env.PyObject_GetAttr(m, ap, g1)
	a = m.M
	A = qn
	goto c9
dv:
	qz = m.Env.PyUnicode_Equal(m, A, bw)
	a = m.M
	bx = base.B2i32(qz == 0)
	goto v
u:
	ai = m.Env.PyObject_RichCompare(m, A, bw, int32(3))
	a = m.M
	if ai == 0 {
		f7 = A
		f8 = b9
		f9 = bb
		goto N
	}
	qu = m.G33
	if ai == qu {
		goto bw
	}
	qv = m.G34
	if ai == qv {
		goto bw
	}
	qw = m.G5
	if ai != qw {
		goto dw
	}
bw:
	qx = m.G33
	d5 = base.B2i32(ai == qx)
dx:
	g9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g9 {
		goto bx
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ha
	if ha != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bx:
	hb = 0
	if d5 < hb {
		f7 = A
		f8 = b9
		f9 = hb
		goto N
	}
	bx = d5
	goto v
dp:
	d4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	qr = m.G12
	if d4 == qr {
		goto u
	}
	qs = m.G11
	if d4 != qs {
		goto dy
	}
	if A != bw {
		goto u
	}
	bx = 0
	goto v
dy:
	qt = m.G15
	if d4 != qt {
		goto u
	}
	if A != bw {
		goto dv
	}
	bx = 0
	goto v
dw:
	qy = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	d5 = qy
	goto dx
dq:
	qE = m.Env.PyObject_GetAttr(m, aq, he)
	a = m.M
	L = qE
	goto dr
du:
	if hr != 0 {
		goto ac
	}
	hs = 770
	d8 = 0
	bd = m.Env.PyList_New(m, d8)
	a = m.M
	if bd == d8 {
		ga = hs
		gb = d8
		goto M
	}
	ht = 0
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qL = m.Env.PyDict_SetItem(m, qJ, qK, bd)
	a = m.M
	if qL < ht {
		f7 = bd
		f8 = hs
		f9 = ht
		goto N
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hu {
		goto ac
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hv
	if hv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ac:
	qM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qN = m.Env.PyDict_GetItemRef(m, qM, cc, b+72)
	a = m.M
	if qN != 0 {
		goto p
	}
	qO = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(qO)+87)))
	if qP&4 == 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	bz = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if bz == 0 {
		goto p
	}
	qQ = m.G38
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	m.Env.PyErr_SetObject(m, qR, bz)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hw {
		goto p
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hx
	if hx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
p:
	bA = 771
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v != 0 {
		goto dA
	}
	bX = bA
	bY = by
	bZ = 0
	goto n
dz:
	qS = m.G38
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	m.Env.PyErr_SetObject(m, qT, cc)
	a = m.M
	goto p
dA:
	qU = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[16])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qV = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(qV)+72))
	if hz == 0 {
		goto dB
	}
	qW = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, d9, hy)
	a = m.M
	cd = qW
dC:
	if cd != 0 {
		goto dD
	}
	hA = 0
	aC = v
	aD = hA
	aE = bA
	aF = by
	aG = hA
	goto f
dB:
	qX = m.Env.PyObject_GetAttr(m, d9, hy)
	a = m.M
	cd = qX
	goto dC
dD:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B == 0 {
		aC = v
		aD = 0
		aE = bA
		aF = by
		aG = cd
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = cd
	ea = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hB = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < hB {
		hC = ea
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = hB + 1
	qY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hC = qY
dE:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = hC
	qZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	q0 = m.G22
	if qZ != q0 {
		goto dF
	}
	hD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if hD <= ce {
		goto by
	}
	if ce <= hD>>1 {
		goto by
	}
	hE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hE {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = hE + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ce + 1
	q1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(q1+ce<<2))) = B
w:
	hJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hJ {
		goto bz
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hK
	if hK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bz:
	hL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hL {
		goto h
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hM
	if hM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto h
dF:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	hG = 0
	cf = m.Env.PyObject_VectorcallMethod(m, q4, b+72, int32(-2147483646), hG)
	a = m.M
	if cf != 0 {
		goto dH
	}
	aC = v
	aD = B
	aE = bA
	aF = 0
	aG = hG
	goto f
by:
	hF = 0
	q2 = m.Env.PyList_Append(m, v, B)
	a = m.M
	if hF <= q2 {
		goto w
	}
	aC = v
	aD = B
	aE = bA
	aF = 0
	aG = hF
	goto f
dH:
	hH = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hH {
		goto w
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hI
	if hI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	goto w
cY:
	q9 = m.Env.PyDict_Next(m, be, b+104, b+72, b+108)
	a = m.M
	if q9 == 0 {
		hO = 0
		ch = hO
		ci = hO
		bf = be
		cj = bE
		ck = cg
		goto t
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hP = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < hP {
		ec = eb
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = hP + 1
	ra = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ec = ra
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hQ = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < hQ {
		hR = ed
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = hQ + 1
	rb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hR = rb
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hR
	ch = 1
	ci = ec
	bf = be
	cj = bE
	ck = cg
	goto t
cR:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto dK
	}
	rf = m.G8
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = m.Env.PyErr_GivenExceptionMatches(m, hY, rg)
	a = m.M
	if rh == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dK:
	hZ = Fn1012(m, ei)
	a = m.M
	if hZ == 0 {
		goto a0
	}
	aj = hZ
	goto be
cS:
	co = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	ej = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = h0 + 1
dL:
	h1 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < h1 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = h1 + 1
dM:
	h2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h2 {
		goto bA
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = h3
	if h3 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bA:
	h4 = co
	bG = ej
	h5 = b + 72
	h6 = 2
	goto cT
cV:
	rv = m.Env.PyObject_GetAttr(m, eo, is)
	a = m.M
	ep = rv
	goto cW
cX:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ep
	if ct == 0 {
		goto ad
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iu {
		goto ad
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iv
	if iv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ad:
	rw = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[18])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rx = *(*int32)(unsafe.Add(a, uint32(er)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(rx)+72))
	if ix == 0 {
		goto dN
	}
	ry = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, er, iw)
	a = m.M
	N = ry
dO:
	es = 779
	if N == 0 {
		i = es
		j = e
		k = eq
		goto a
	}
	rA = m.G33
	if N == rA {
		goto bB
	}
	rB = m.G34
	if N == rB {
		goto bB
	}
	rC = m.G5
	if N != rC {
		goto dP
	}
bB:
	rD = m.G33
	iF = base.B2i32(N == rD)
	goto a3
dN:
	rz = m.Env.PyObject_GetAttr(m, er, iw)
	a = m.M
	N = rz
	goto dO
dP:
	iy = 0
	iz = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if iy <= iz {
		iF = iz
		goto a3
	}
	l = l0
	n = l1
	o = b
	p = es
	q = N
	r = e
	s = 0
	t = iy
	goto c
k:
	cC = 0
	jl = m.Env.PyList_New(m, cC)
	a = m.M
	if jl != 0 {
		goto dQ
	}
	i = 786
	j = e
	k = cC
	goto a
cH:
	iM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	rH = m.G11
	if iM == rH {
		rI = *(*int32)(unsafe.Add(a, uint32(V)+8))
		cv = rI & 1
		goto O
	}
	rJ = m.G12
	if iM == rJ {
		vV = *(*float64)(unsafe.Add(a, uint32(V)+8))
		cv = base.F64_eq(vV, float64(0))
		goto O
	}
	iN = 0
	rK = m.Env.PyObject_RichCompare(m, V, iL, int32(2))
	a = m.M
	iO = Fn1191(m, rK)
	a = m.M
	if iO < iN {
		i = eu
		j = e
		k = iN
		goto a
	}
	cv = iO
	goto O
cI:
	rP = m.Env.PyObject_GetAttr(m, ar, iU)
	a = m.M
	ew = rP
	goto cJ
cK:
	rV = m.Env.PyObject_GetAttr(m, as, iY)
	a = m.M
	W = rV
	goto cL
cM:
	cy = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(W)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < i2 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = i2 + 1
dR:
	i3 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < i3 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = i3 + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cz
	i4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < i4 {
		goto bC
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = i5
	if i5 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bC:
	ex = cy
	bK = cz
	i6 = 2
	i7 = b + 72
	goto cN
dT:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < jj {
		goto k
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = jk
	if jk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	goto k
cP:
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[19])))
	ji = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, je, r7)
	a = m.M
	if ji != 0 {
		goto dT
	}
	goto cQ
dQ:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jl
	if cD == 0 {
		goto ae
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jm {
		goto ae
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jn
	if jn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ae:
	r8 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[0])))
	jo = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < jo {
		jp = ez
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = jo + 1
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[0])))
	jp = sa
dU:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jp
	if cE == 0 {
		goto af
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jq {
		goto af
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jr
	if jr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
af:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	js = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	sb = m.G22
	if js == sb {
		goto dV
	}
	sc = m.G16
	if js != sc {
		goto dW
	}
dV:
	jt = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jt {
		ju = 0
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jt + 1
	ju = 0
dX:
	d = bL
	jx = ju
	eA = 0
dY:
	cG = b + 76
	ak = jx
ag:
	if eA != 0 {
		goto dZ
	}
	se = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sf = m.G22
	jy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if se != sf {
		goto d0
	}
	if jy <= ak {
		goto x
	}
	sg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(sg+ak<<2)))
	jz = *(*int32)(unsafe.Add(a, uint32(eB)))
	if jz < 1073741824 {
		jB = jz
		eD = eB
		goto bD
	}
	cH = eB
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cH
	F = cH
	cL = ak + 1
d1:
	jP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	sq = m.G16
	if jP == sq {
		goto d2
	}
	sr = m.G22
	if jP != sr {
		goto d3
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if jQ != 2 {
		bM = jQ
		goto bF
	}
	jR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < jS {
		jT = jR
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = jS + 1
	ss = *(*int32)(unsafe.Add(a, uint32(F)+12))
	jT = ss
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < jU {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = jU + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eI
bG:
	j1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < j1 {
		goto bH
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = j2
	if j2 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	sA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	kf = sA
d6:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kf
	if cO == 0 {
		goto ah
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kg {
		goto ah
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kh
	if kh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ah:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	sI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = sI
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ki
	if cP == ki {
		goto ai
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kj {
		goto ai
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kk
	if kk != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sJ = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aN != sJ {
		goto d7
	}
	sK = m.G5
	if at == sK {
		goto i
	}
d8:
	sS = m.Env.PyObject_RichCompare(m, at, aN, int32(3))
	a = m.M
	sT = Fn1191(m, sS)
	a = m.M
	eW = sT
d9:
	kt = 0
	if kt <= eW {
		ku = eW
		goto bI
	}
	l = l0
	n = l1
	o = b
	p = 789
	q = d
	r = e
	s = kt
	t = 0
	goto c
dW:
	jv = 788
	cF = m.Env.PyObject_GetIter(m, bL)
	a = m.M
	if cF == 0 {
		i = jv
		j = e
		k = cC
		goto a
	}
	sd = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(sd)+112))
	if jw == 0 {
		f = jv
		g = cF
		h = cC
		goto b
	}
	d = cF
	jx = -1
	eA = jw
	goto dY
bJ:
	l = l0
	n = l1
	o = b
	p = 825
	q = d
	r = e
	s = fi
	t = 0
	goto c
x:
	jD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jD {
		goto bK
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jE
	if jE != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bK:
	jF = 0
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[20])))
	sm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jG = m.Env.PyUnicode_Join(m, sl, sm)
	a = m.M
	if jG != 0 {
		goto ea
	}
	i = 826
	j = e
	k = jF
	goto a
dZ:
	eE = m.T0[eA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eE
	if eE != 0 {
		F = eE
		cL = ak
		goto d1
	}
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC == 0 {
		goto x
	}
	sh = m.G37
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = Fn1033(m, jC, si)
	a = m.M
	if sj == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
bD:
	*(*int32)(unsafe.Add(a, uint32(eD))) = jB + 1
	cH = eD
	goto bE
d0:
	if jy <= ak {
		goto x
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d+16+ak<<2)))
	jA = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < jA {
		cH = eC
		goto bE
	}
	jB = jA
	eD = eC
	goto bD
ea:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jG
	if cI == 0 {
		goto aj
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jH {
		goto aj
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jI
	if jI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aj:
	cJ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cJ == 0 {
		pf = e
		pg = jF
		goto a2
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jJ = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < jJ {
		jK = eF
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = jJ + 1
	sn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jK = sn
eb:
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = jK
	eG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jL = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < jL {
		jM = eG
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = jL + 1
	so = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jM = so
ec:
	*(*int32)(unsafe.Add(a, uint32(cJ)+20)) = jM
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eh
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eg
	sp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = sp
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cK == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jN {
		goto ak
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jO
	if jO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	gd = b
	ge = cJ
	goto aX
d3:
	G = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	cM = 788
	if G != 0 {
		goto ed
	}
	j3 = 0
	l = l0
	n = l1
	o = b
	p = cM
	q = d
	r = e
	s = j3
	t = j3
	goto c
ee:
	eK = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eK
	jZ = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < jZ {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = jZ + 1
ef:
	eL = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eL
	j0 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < j0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = j0 + 1
	goto bG
bF:
	if bM < 3 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	st = m.G1
	su = m.G39
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = m.Env.PyErr_Format(m, sv, st+98481, b+16)
	a = m.M
	goto a1
d2:
	jV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if jV == 2 {
		goto ee
	}
	bM = jV
	goto bF
eg:
	eJ = 0
	jW = 788
	if bM < eJ {
		f = jW
		g = d
		h = eJ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	jX = m.G1
	if bM == 1 {
		goto eh
	}
	jY = 26280
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jX + jY
	sx = m.G39
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = m.Env.PyErr_Format(m, sy, jX+49410, b+32)
	a = m.M
	l = l0
	n = l1
	o = b
	p = jW
	q = d
	r = e
	s = eJ
	t = 0
	goto c
eh:
	jY = 99017
	goto ei
ed:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j4 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < j4 {
		goto bL
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = j5
	if j5 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bL:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eN
	sB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(sB)+112))
	cN = m.T0[eO].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	if cN == eN {
		j7 = eN
		goto ej
	}
	j6 = m.T0[eO].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j6
	if j6 != 0 {
		goto ek
	}
	j7 = 1
ej:
	j8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j8 {
		goto bM
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j9
	if j9 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bM:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eP
	sC = Fn1263(m)
	a = m.M
	if sC != 0 {
		f = cM
		g = d
		h = eP
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j7
	ka = m.G1
	if cN != 0 {
		goto el
	}
	kb = 26280
em:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ka + kb
	sD = m.G39
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_Format(m, sE, ka+49410, b+48)
	a = m.M
	f = cM
	g = d
	h = eP
	goto b
ek:
	kc = 0
	sG = m.T0[eO].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	sH = Fn1266(m, sG, 2)
	a = m.M
	if sH < kc {
		f = cM
		g = d
		h = kc
		goto b
	}
	kd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kd {
		goto bN
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ke
	if ke != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	kf = cN
	goto d6
el:
	kb = 99017
	goto em
i:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	tL = m.G11
	tM = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[21])))
	if lt != tL {
		goto en
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if fe&1 == 0 {
		goto eo
	}
	lu = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lu {
		ff = bo
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = lu + 1
	ff = bo
bO:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ff
	lA = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < lA {
		goto bP
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = lB
	if lB != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
bP:
	tW = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[22])))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	tX = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(tX)+72))
	if lD == 0 {
		goto ep
	}
	tY = m.T0[lD].(func(*base.Module, int32, int32) int32)(m, fh, lC)
	a = m.M
	c1 = tY
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c1
	fi = 0
	if c1 != 0 {
		goto er
	}
	l = l0
	n = l1
	o = b
	p = 801
	q = d
	r = e
	s = fi
	t = 0
	goto c
al:
	sU = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[18])))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	sV = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(sV)+72))
	if kw == 0 {
		goto es
	}
	sW = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, eX, kv)
	a = m.M
	O = sW
et:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	au = 0
	kx = 793
	if O == au {
		f = kx
		g = d
		h = au
		goto b
	}
	sY = m.G33
	if O == sY {
		goto bQ
	}
	sZ = m.G34
	if O == sZ {
		goto bQ
	}
	s0 = m.G5
	if O != s0 {
		goto eu
	}
bQ:
	s1 = m.G33
	kA = base.B2i32(O == s1)
ev:
	kB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kB {
		goto bR
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kC
	if kC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	s2 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[1])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	s3 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(s3)+72))
	if kA != 0 {
		goto ew
	}
	if cS == 0 {
		goto ex
	}
	s4 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, bO, cR)
	a = m.M
	eY = s4
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eY
	aO = 794
	if eY == 0 {
		f = aO
		g = d
		h = au
		goto b
	}
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kD
	kE = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[5])))
	eZ = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[2])))
	s7 = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, s6, eZ, s7)
	a = m.M
	if bP == kD {
		goto ez
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kF {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = kF + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	aP = bP
eB:
	tb = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[3])))
	tc = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(tc)+72))
	if kI == 0 {
		goto eC
	}
	td = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, aP, kH)
	a = m.M
	X = td
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	if X == 0 {
		f = aO
		g = d
		h = au
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kJ {
		goto bS
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kK
	if kK != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bS:
	kL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kL
	tf = *(*int32)(unsafe.Add(a, uint32(X)+4))
	tg = m.G32
	if tf == tg {
		goto eE
	}
	av = kL
	cT = -2147483647
	aQ = X
	cU = cG
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ti
	Y = Fn1001(m, aQ, cU, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	if av == 0 {
		goto an
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kQ {
		goto an
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kR
	if kR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kS {
		goto bT
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kT
	if kT != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bT:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e4
	if Y == e4 {
		f = aO
		g = d
		h = e4
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	tj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	tk = m.G22
	if tj != tk {
		goto eF
	}
	kU = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if kU <= cV {
		goto bU
	}
	if cV <= kU>>1 {
		goto bU
	}
	kV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kV {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = kV + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cV + 1
	tl = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(tl+cV<<2))) = Y
y:
	kZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kZ {
		goto bV
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = k0
	if k0 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < k1 {
		goto bW
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = k2
	if k2 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ak = cL
	goto ag
bI:
	if ku == 0 {
		goto i
	}
	goto al
d7:
	if at == aN {
		goto i
	}
	kl = *(*int32)(unsafe.Add(a, uint32(at)+4))
	sL = m.G12
	if kl == sL {
		sM = Fn1267(m, at, aN)
		a = m.M
		eW = sM
		goto d9
	}
	sN = m.G11
	if kl != sN {
		goto d8
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if cQ != eQ {
		goto eH
	}
	bN = int32(uint32(cQ) >> 3)
eI:
	if bN == 0 {
		goto i
	}
	if bN == 1 {
		goto eJ
	}
	kq = bN << 2
	kr = 8
	eR = at + kq + kr
	eS = bN
	eT = aN + kq + kr
eK:
	sO = *(*int32)(unsafe.Add(a, uint32(eR)))
	sP = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = sO - sP
	if uint32(eS) < 2 {
		eV = eU
		goto bX
	}
	ks = -4
	if eU == 0 {
		eR = eR + ks
		eS = eS + -1
		eT = eT + ks
		goto eK
	}
	eV = eU
bX:
	ku = base.B2i32(eV != 0)
	goto bI
eH:
	km = 3
	kn = cQ & km
	if kn != eQ&km {
		goto al
	}
	ko = 3
	kp = int32(uint32(cQ) >> (uint(ko) % 32))
	if base.B2i32(kp-int32(uint32(eQ)>>(uint(ko)%32)) != 0)&base.B2i32(kn != 1) != 0 {
		goto al
	}
	bN = kp
	goto eI
eJ:
	sQ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	sR = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	eV = sQ - sR
	goto bX
es:
	sX = m.Env.PyObject_GetAttr(m, eX, kv)
	a = m.M
	O = sX
	goto et
eu:
	ky = 0
	kz = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if ky <= kz {
		kA = kz
		goto ev
	}
	l = l0
	n = l1
	o = b
	p = kx
	q = d
	r = e
	s = 0
	t = ky
	goto c
ew:
	if cS == 0 {
		goto eL
	}
	tp = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, bO, cR)
	a = m.M
	aa = tp
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	aR = 798
	if aa == 0 {
		f = aR
		g = d
		h = au
		goto b
	}
	k3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k3
	k4 = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[5])))
	e6 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[2])))
	ts = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, tr, e6, ts)
	a = m.M
	if bQ == k3 {
		goto eN
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < k5 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = k5 + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	aS = bQ
eP:
	tw = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[3])))
	tx = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(tx)+72))
	if k8 == 0 {
		goto eQ
	}
	ty = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, aS, k7)
	a = m.M
	ab = ty
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	if ab == 0 {
		f = aR
		g = d
		h = au
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < k9 {
		goto bY
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = la
	if la != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bY:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lb
	tA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	tB = m.G32
	if tA == tB {
		goto eS
	}
	aw = lb
	aT = ab
	cX = cG
	cY = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = tD
	tE = Fn1001(m, aT, cX, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = tE
	if aw == 0 {
		goto ap
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lg {
		goto ap
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lh
	if lh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	li = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < li {
		goto bZ
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lj
	if lj != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bZ:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fb
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == fb {
		f = aR
		g = d
		h = fb
		goto b
	}
	tF = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	tG = m.G22
	if tF != tG {
		goto eT
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if lk <= cZ {
		goto b0
	}
	if cZ <= lk>>1 {
		goto b0
	}
	ll = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ll {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ll + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cZ + 1
	tH = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(tH+cZ<<2))) = al
z:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	lp = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < lp {
		goto b1
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = lq
	if lq != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	lr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lr {
		goto i
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ls
	if ls != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto i
ex:
	s5 = m.Env.PyObject_GetAttr(m, bO, cR)
	a = m.M
	eY = s5
	goto ey
ez:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG == 0 {
		goto b2
	}
	s8 = m.G8
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	ta = m.Env.PyErr_GivenExceptionMatches(m, kG, s9)
	a = m.M
	if ta != 0 {
		goto eV
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	l = l0
	n = l1
	o = b
	p = aO
	q = d
	r = e
	s = e0
	t = e0
	goto c
b2:
	e1 = Fn1012(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e1
	if e1 == 0 {
		f = aO
		g = d
		h = au
		goto b
	}
	aP = e1
	goto eB
eV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b2
eC:
	te = m.Env.PyObject_GetAttr(m, aP, kH)
	a = m.M
	X = te
	goto eD
eE:
	bk = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(X)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kM {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = kM + 1
eW:
	kN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kN {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = kN + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	e2 = 2
	e3 = b + 72
	kO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kO {
		av = bk
		cT = e2
		aQ = bl
		cU = e3
		goto am
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kP
	if kP != 0 {
		av = bk
		cT = e2
		aQ = bl
		cU = e3
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	av = bk
	cT = e2
	aQ = bl
	cU = e3
	goto am
eF:
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	e5 = 0
	cW = m.Env.PyObject_VectorcallMethod(m, to, b+72, int32(-2147483646), e5)
	a = m.M
	if cW == e5 {
		f = aO
		g = d
		h = e5
		goto b
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kX {
		goto y
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kY
	if kY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	goto y
bU:
	kW = 0
	tm = m.Env.PyList_Append(m, Z, Y)
	a = m.M
	if tm < kW {
		f = aO
		g = d
		h = kW
		goto b
	}
	goto y
eL:
	tq = m.Env.PyObject_GetAttr(m, bO, cR)
	a = m.M
	aa = tq
	goto eM
eN:
	k6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k6 == 0 {
		goto b3
	}
	tt = m.G8
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	tv = m.Env.PyErr_GivenExceptionMatches(m, k6, tu)
	a = m.M
	if tv != 0 {
		goto eY
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e7
	l = l0
	n = l1
	o = b
	p = aR
	q = d
	r = e
	s = e7
	t = e7
	goto c
b3:
	e8 = Fn1012(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e8
	if e8 == 0 {
		f = aR
		g = d
		h = au
		goto b
	}
	aS = e8
	goto eP
eY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b3
eQ:
	tz = m.Env.PyObject_GetAttr(m, aS, k7)
	a = m.M
	ab = tz
	goto eR
eS:
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lc {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = lc + 1
eZ:
	ld = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ld {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ld + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	e9 = 2
	fa = b + 72
	le = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < le {
		aw = bm
		aT = bn
		cX = fa
		cY = e9
		goto ao
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lf
	if lf != 0 {
		aw = bm
		aT = bn
		cX = fa
		cY = e9
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	aw = bm
	aT = bn
	cX = fa
	cY = e9
	goto ao
eT:
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	fc = 0
	c0 = m.Env.PyObject_VectorcallMethod(m, tK, b+72, int32(-2147483646), fc)
	a = m.M
	if c0 == fc {
		f = aR
		g = d
		h = fc
		goto b
	}
	ln = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < ln {
		goto z
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = lo
	if lo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	goto z
b0:
	lm = 0
	tI = m.Env.PyList_Append(m, aa, al)
	a = m.M
	if tI < lm {
		f = aR
		g = d
		h = lm
		goto b
	}
	goto z
q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	if aU != 0 {
		ff = aU
		goto bO
	}
	lz = 0
	l = l0
	n = l1
	o = b
	p = 800
	q = d
	r = e
	s = lz
	t = lz
	goto c
e1:
	lx = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if lv != 0 {
		goto e2
	}
	ly = lx
e3:
	tV = m.Env.PyLong_FromLong(m, ly+1)
	a = m.M
	aU = tV
	goto q
en:
	tS = m.G12
	if lt != tS {
		goto e4
	}
	vW = *(*float64)(unsafe.Add(a, uint32(ax)+8))
	tT = m.Env.PyFloat_FromDouble(m, base.F64_add(vW, float64(1)))
	a = m.M
	aU = tT
	goto q
eo:
	lv = fe & 2
	lw = int32(uint32(fe) >> 3)
	if lw == 1 {
		goto e1
	}
	if lw != 2 {
		goto e5
	}
	vX = int64(*(*uint32)(unsafe.Add(a, uint32(ax)+16)))
	vY = int64(*(*uint32)(unsafe.Add(a, uint32(ax)+12)))
	pG = vX<<30 | vY
	if lv != 0 {
		goto e6
	}
	pH = pG
e7:
	tN = m.Env.PyLong_FromLongLong(m, pH+1)
	a = m.M
	aU = tN
	goto q
e5:
	tO = m.G11
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+48))
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	tR = m.T0[tQ].(func(*base.Module, int32, int32) int32)(m, ax, bo)
	a = m.M
	aU = tR
	goto q
e6:
	pH = 0 - pG
	goto e7
e4:
	tU = m.Env.PyNumber_InPlaceAdd(m, ax, bo)
	a = m.M
	aU = tU
	goto q
e2:
	ly = 0 - lx
	goto e3
ep:
	tZ = m.Env.PyObject_GetAttr(m, fh, lC)
	a = m.M
	c1 = tZ
	goto eq
er:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c1
	if c2 == 0 {
		goto aq
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < lE {
		goto aq
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = lF
	if lF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aq:
	t0 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[18])))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t1 = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(t1)+72))
	if lH == 0 {
		goto e8
	}
	t2 = m.T0[lH].(func(*base.Module, int32, int32) int32)(m, fj, lG)
	a = m.M
	P = t2
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	lI = 802
	if P == 0 {
		f = lI
		g = d
		h = fi
		goto b
	}
	t4 = m.G33
	if P == t4 {
		goto b4
	}
	t5 = m.G34
	if P == t5 {
		goto b4
	}
	t6 = m.G5
	if P != t6 {
		goto fa
	}
b4:
	t7 = m.G33
	lL = base.B2i32(P == t7)
fb:
	lM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lM {
		goto b5
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lN
	if lN != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b5:
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lO
	if lL == lO {
		goto g
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fk = t8
fc:
	aV = *(*int32)(unsafe.Add(a, uint32(fk)))
	if aV == 0 {
		goto fd
	}
	t9 = m.G5
	if aV != t9 {
		goto fe
	}
fd:
	lP = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if lP != 0 {
		fk = lP
		goto fc
	}
	fl = 0
	aW = fl
	C = fl
	H = fl
ff:
	lS = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[5])))
	fn = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[25])))
	uc = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, ub, fn, uc)
	a = m.M
	if bR == 0 {
		goto fg
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < lT {
		Q = bR
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = lT + 1
	Q = bR
b6:
	ug = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[26])))
	uh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(uh)+72))
	if lX == 0 {
		goto fh
	}
	ui = m.T0[lX].(func(*base.Module, int32, int32) int32)(m, Q, lW)
	a = m.M
	R = ui
fi:
	if R == 0 {
		goto fj
	}
	lY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lY {
		goto b7
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lZ
	if lZ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	l3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < l3 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = l3 + 1
fk:
	uk = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = uk
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	fo = m.Env.PyObject_VectorcallMethod(m, um, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fo
	l4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if l4 < 1073741824 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
ar:
	if fo != 0 {
		goto fm
	}
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l8
A:
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ol
	dn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dn == ol {
		goto as
	}
	om = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < om {
		goto as
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = on
	if on != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
as:
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oo
	do = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if do == oo {
		goto at
	}
	op = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < op {
		goto at
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = oq
	if oq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
at:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	or = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	vv = m.G54
	dp = 804
	if or != 0 {
		goto fn
	}
	x = dp
	y = 0
	z = aA
d:
	o6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dv = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = aW
	if dv == 0 {
		goto au
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < o7 {
		goto au
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = o8
	if o8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
au:
	if C == 0 {
		goto av
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < o9 {
		goto av
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pa
	if pa != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	if H == 0 {
		goto aw
	}
	pb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pb {
		goto aw
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = pc
	if pc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	l = l0
	n = l1
	o = b
	p = x
	q = d
	r = e
	s = y
	t = z
	goto c
e8:
	t3 = m.Env.PyObject_GetAttr(m, fj, lG)
	a = m.M
	P = t3
	goto e9
fa:
	lJ = 0
	lK = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if lJ <= lK {
		lL = lK
		goto fb
	}
	l = l0
	n = l1
	o = b
	p = lI
	q = d
	r = e
	s = 0
	t = lJ
	goto c
g:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	pd = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if pd <= dx {
		goto b8
	}
	if dx <= pd>>1 {
		goto b8
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < pe {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = pe + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = dx + 1
	vS = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	*(*int32)(unsafe.Add(a, uint32(vS+dx<<2))) = dw
	ak = cL
	goto ag
fe:
	lQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lQ {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = lQ + 1
fp:
	fm = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lR {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = lR + 1
fq:
	ua = m.Env.PyException_GetTraceback(m, aV)
	a = m.M
	aW = aV
	C = fm
	H = ua
	goto ff
b9:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto g
ca:
	oi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oi
	dm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dm == oi {
		goto ax
	}
	oj = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < oj {
		goto ax
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ok
	if ok != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto A
fg:
	lU = m.Env.PyErr_Occurred(m)
	a = m.M
	if lU == 0 {
		goto cb
	}
	ud = m.G8
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	uf = m.Env.PyErr_GivenExceptionMatches(m, lU, ue)
	a = m.M
	if uf != 0 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto ca
cb:
	lV = Fn1012(m, fn)
	a = m.M
	if lV == 0 {
		goto ca
	}
	Q = lV
	goto b6
fr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cb
fh:
	uj = m.Env.PyObject_GetAttr(m, Q, lW)
	a = m.M
	R = uj
	goto fi
l:
	oh = 0
	x = bt
	y = oh
	z = oh
	goto d
B:
	Fn1268(m, l1, ac, aY, am)
	a = m.M
	bt = dl
	goto l
j:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nj
	nk = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[5])))
	fL = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[28])))
	uV = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, uU, fL, uV)
	a = m.M
	if bT == nj {
		goto fs
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nl {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = nl + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	a2 = bT
fu:
	uZ = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[29])))
	u0 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(u0)+72))
	if nq == 0 {
		goto fv
	}
	u1 = m.T0[nq].(func(*base.Module, int32, int32) int32)(m, a2, np)
	a = m.M
	ad = u1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	fN = 823
	if ad == 0 {
		bt = fN
		goto l
	}
	nr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nr {
		goto cc
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ns
	if ns != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cc:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nt
	u3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	u4 = m.G32
	if u3 == u4 {
		goto fx
	}
	de = -2147483647
	a3 = ad
	ay = nt
	df = cG
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	u5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u5
	ae = Fn1001(m, a3, df, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	if ay == 0 {
		goto az
	}
	ny = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ny {
		goto az
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nz
	if nz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	nA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < nA {
		goto cd
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = nB
	if nB != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cd:
	nC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nC
	if ae == nC {
		bt = fN
		goto l
	}
	u6 = m.G33
	if ae == u6 {
		goto ce
	}
	u7 = m.G34
	if ae == u7 {
		goto ce
	}
	u8 = m.G5
	if ae != u8 {
		goto fy
	}
ce:
	u9 = m.G33
	nE = base.B2i32(ae == u9)
fz:
	nF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < nF {
		goto cf
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = nG
	if nG != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cf:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nH
	if nE == nH {
		goto cg
	}
	va = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[1])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	vb = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(vb)+72))
	if nJ == 0 {
		goto fA
	}
	vc = m.T0[nJ].(func(*base.Module, int32, int32) int32)(m, fR, nI)
	a = m.M
	af = vc
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	a4 = 824
	if af == 0 {
		bt = a4
		goto l
	}
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nK
	nL = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[5])))
	fS = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[2])))
	vf = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, ve, fS, vf)
	a = m.M
	if bU == nK {
		goto fC
	}
	nM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nM {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = nM + 1
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU
	a5 = bU
fE:
	vj = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[30])))
	vk = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(vk)+72))
	if nP == 0 {
		goto fF
	}
	vl = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, a5, nO)
	a = m.M
	ag = vl
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	if ag == 0 {
		bt = a4
		goto l
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < nQ {
		goto ch
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = nR
	if nR != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ch:
	nS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nS
	vn = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	vo = m.G32
	if vn == vo {
		goto fH
	}
	az = nS
	dg = -2147483648
	a6 = ag
	dh = cG
aA:
	nX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	ah = Fn1001(m, a6, dh, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	if az == nX {
		goto aB
	}
	nY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nY {
		goto aB
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nZ
	if nZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < n0 {
		goto ci
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = n1
	if n1 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ci:
	n2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n2
	if ah != 0 {
		goto fI
	}
	x = a4
	y = n2
	z = 0
	goto d
cj:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto j
aC:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c7 == c6 {
		goto aD
	}
	mE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < mE {
		goto aD
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mF
	if mF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aD:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c8
	mG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if mG == c8 {
		w = c8
		goto fJ
	}
	uy = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	w = uy
fJ:
	uz = m.G55
	a1 = *(*int32)(unsafe.Add(a, uint32(uz)))
	uA = m.G54
	if w == a1 {
		goto aE
	}
	S = *(*int32)(unsafe.Add(a, uint32(uA)))
	if w == S {
		goto aE
	}
	uB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+84))
	if -1 < uC {
		goto ck
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if uD&64 == 0 {
		goto ck
	}
	if a1 == 0 {
		goto fK
	}
	bS = 1
	if w == a1 {
		I = bS
		goto e
	}
	if w == S {
		I = bS
		goto e
	}
	fv = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if fv != 0 {
		goto fL
	}
	fw = w
fM:
	if fw == 0 {
		goto fN
	}
	mH = *(*int32)(unsafe.Add(a, uint32(fw)+128))
	if mH != a1 {
		fw = mH
		goto fM
	}
	I = bS
e:
	c9 = I
aF:
	mQ = c9
fO:
	if mQ == 0 {
		dl = c5
		goto B
	}
aE:
	fF = m.G1
	Fn1009(m, fF+19499, c5, fF+2354)
	a = m.M
	Fn1169(m, l1, b+92, b+84, b+88)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[31])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	uJ = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(uJ)+72))
	if mS == 0 {
		goto fP
	}
	uK = m.T0[mS].(func(*base.Module, int32, int32) int32)(m, fG, mR)
	a = m.M
	an = uK
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	fH = 822
	if an == 0 {
		dl = fH
		goto B
	}
	uM = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[32])))
	uN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(uN)+64))
	if mU == 0 {
		goto fR
	}
	uO = m.G1
	uP = m.Env.Py_EnterRecursiveCall(m, uO+12836)
	a = m.M
	if uP != 0 {
		goto aG
	}
	mV = 0
	fI = m.T0[mU].(func(*base.Module, int32, int32, int32) int32)(m, an, mT, mV)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fI == mV {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fI
	mX = fI
fT:
	mY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mY {
		goto cl
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = mZ
	if mZ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cl:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mX
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	m0 = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < m0 {
		goto cm
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = m1
	if m1 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
cm:
	m2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = m2
	da = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if da == m2 {
		goto aH
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < m3 {
		goto aH
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = m4
	if m4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aH:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = m5
	db = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if db == m5 {
		goto aI
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < m6 {
		goto aI
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = m7
	if m7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aI:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m8
	dc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dc == m8 {
		goto aJ
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < m9 {
		goto aJ
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = na
	if na != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aJ:
	nb = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dd = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = aY
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nc
	if dd == nc {
		goto aK
	}
	nd = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nd {
		goto aK
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = ne
	if ne != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aK:
	if ac == 0 {
		goto aL
	}
	nf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < nf {
		goto aL
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ng
	if ng != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	if am == 0 {
		goto j
	}
	nh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < nh {
		goto j
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ni
	if ni != 0 {
		goto j
	}
	goto cj
fj:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mC {
		goto A
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mD
	if mD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto A
fl:
	fp = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fp
	if fp == 0 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	l6 = fp
fV:
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = l7
	if l7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto ar
fU:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	l5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < l5 {
		goto ar
	}
	l6 = l5
	goto fV
fm:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fo
	l9 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < l9 {
		goto cn
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = ma
	if ma != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
cn:
	un = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fr = un
fW:
	aX = *(*int32)(unsafe.Add(a, uint32(fr)))
	if aX == 0 {
		goto fX
	}
	uo = m.G5
	if aX != uo {
		goto fY
	}
fX:
	mb = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	if mb != 0 {
		fr = mb
		goto fW
	}
	fs = 0
	aY = fs
	am = fs
	ac = fs
fZ:
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[33])))
	me = 0
	mf = Fn996(m, ur, me, me)
	a = m.M
	if mf != 0 {
		goto f0
	}
	c5 = 814
	goto aC
fY:
	mc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mc {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = mc + 1
f1:
	ft = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	md = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < md {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = md + 1
f2:
	up = m.Env.PyException_GetTraceback(m, aX)
	a = m.M
	aY = aX
	am = up
	ac = ft
	goto fZ
f0:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mf
	if c3 == 0 {
		goto aM
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mg {
		goto aM
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = mh
	if mh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	mi = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mi {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mi + 1
f3:
	us = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = us
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	c4 = m.Env.PyObject_VectorcallMethod(m, uu, b+72, int32(-2147483646), int32(0))
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mj {
		goto co
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mk
	if mk != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
co:
	if c4 == 0 {
		c5 = 815
		goto aC
	}
	ml = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ml {
		goto cp
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = mm
	if mm != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	mn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mn {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = mn + 1
f4:
	uv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = uv
	mo = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uw
	ux = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	mp = m.Env.PyObject_VectorcallMethod(m, ux, b+72, int32(-2147483645), int32(0))
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mq {
		goto cq
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mr
	if mr != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cq:
	if mp == 0 {
		c5 = 816
		goto aC
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mp
	ms = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ms {
		goto cr
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = mt
	if mt != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
cr:
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mu
	if ac == mu {
		goto aN
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mv {
		goto aN
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mw
	if mw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aN:
	if aY == 0 {
		goto aO
	}
	mx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mx {
		goto aO
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = my
	if my != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aO:
	if am == 0 {
		goto j
	}
	mz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < mz {
		goto j
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = mA
	if mA == 0 {
		goto cj
	}
	goto j
ck:
	uH = m.Env.PyErr_GivenExceptionMatches(m, w, a1)
	a = m.M
	if uH != 0 {
		goto aE
	}
	uI = m.Env.PyErr_GivenExceptionMatches(m, w, S)
	a = m.M
	mQ = uI
	goto fO
fK:
	mL = 1
	if w == S {
		I = mL
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if fB == 0 {
		goto f5
	}
	mM = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	if 1 <= mM {
		goto f6
	}
	c9 = 0
	goto aF
fN:
	uE = m.G30
	if a1 == uE {
		I = bS
		goto e
	}
	fA = w
f7:
	if fA == 0 {
		goto f8
	}
	mK = *(*int32)(unsafe.Add(a, uint32(fA)+128))
	if mK != S {
		fA = mK
		goto f7
	}
	I = bS
	goto e
fL:
	mI = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if !(1 <= mI) {
		c9 = 0
		goto aF
	}
	fx = fv + 16
	fy = mI + -1
f9:
	mJ = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = base.B2i32(mJ == a1) | base.B2i32(mJ == S)
	if fz != 0 {
		I = fz
		goto e
	}
	if fy != 0 {
		fx = fx + 4
		fy = fy + -1
		goto f9
	}
	I = fz
	goto e
f8:
	uF = m.G30
	c9 = base.B2i32(S == uF)
	goto aF
f5:
	fE = w
ga:
	if fE == 0 {
		goto gb
	}
	mP = *(*int32)(unsafe.Add(a, uint32(fE)+128))
	if mP != S {
		fE = mP
		goto ga
	}
	I = mL
	goto e
f6:
	fC = fB + 16
	fD = mM + -1
gc:
	mN = *(*int32)(unsafe.Add(a, uint32(fC)))
	mO = base.B2i32(mN == S)
	if mN == S {
		I = mO
		goto e
	}
	if fD != 0 {
		fC = fC + 4
		fD = fD + -1
		goto gc
	}
	I = mO
	goto e
gb:
	uG = m.G30
	I = base.B2i32(S == uG)
	goto e
fP:
	uL = m.Env.PyObject_GetAttr(m, fG, mR)
	a = m.M
	an = uL
	goto fQ
fR:
	mW = 0
	fJ = m.Env.PyObject_Call(m, an, mT, mW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fJ
	if fJ == mW {
		dl = fH
		goto B
	}
	mX = fJ
	goto fT
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	dl = fH
	goto B
fS:
	uQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if uQ != 0 {
		goto aG
	}
	uR = m.G1
	uS = m.G28
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	m.Env.PyErr_SetString(m, uT, uR+47128)
	a = m.M
	goto aG
fs:
	nm = m.Env.PyErr_Occurred(m)
	a = m.M
	if nm == 0 {
		goto cs
	}
	uW = m.G8
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_GivenExceptionMatches(m, nm, uX)
	a = m.M
	if uY != 0 {
		goto gd
	}
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nn
	no = nn
ge:
	x = 823
	y = no
	z = 0
	goto d
cs:
	fM = Fn1012(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fM
	if fM != 0 {
		a2 = fM
		goto fu
	}
	no = 0
	goto ge
gd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cs
fv:
	u2 = m.Env.PyObject_GetAttr(m, a2, np)
	a = m.M
	ad = u2
	goto fw
fx:
	bp = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < nu {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = nu + 1
gf:
	nv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nv {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = nv + 1
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	fO = 2
	fP = b + 72
	nw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < nw {
		de = fO
		a3 = bq
		ay = bp
		df = fP
		goto ay
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = nx
	if nx != 0 {
		de = fO
		a3 = bq
		ay = bp
		df = fP
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	de = fO
	a3 = bq
	ay = bp
	df = fP
	goto ay
fy:
	fQ = 0
	nD = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if nD < fQ {
		x = fN
		y = fQ
		z = fQ
		goto d
	}
	nE = nD
	goto fz
cg:
	if C == 0 {
		goto aP
	}
	ob = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ob {
		goto aP
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = oc
	if oc != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aP:
	if aW == 0 {
		goto aQ
	}
	od = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < od {
		goto aQ
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = oe
	if oe != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aQ:
	if H == 0 {
		goto g
	}
	of = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < of {
		goto g
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = og
	if og != 0 {
		goto g
	}
	goto b9
fA:
	vd = m.Env.PyObject_GetAttr(m, fR, nI)
	a = m.M
	af = vd
	goto fB
fC:
	nN = m.Env.PyErr_Occurred(m)
	a = m.M
	if nN == 0 {
		goto ct
	}
	vg = m.G8
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	vi = m.Env.PyErr_GivenExceptionMatches(m, nN, vh)
	a = m.M
	if vi != 0 {
		goto gh
	}
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fT
	x = a4
	y = fT
	z = fT
	goto d
ct:
	fU = Fn1012(m, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fU
	if fU == 0 {
		bt = a4
		goto l
	}
	a5 = fU
	goto fE
gh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ct
fF:
	vm = m.Env.PyObject_GetAttr(m, a5, nO)
	a = m.M
	ag = vm
	goto fG
fH:
	br = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nT {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = nT + 1
gi:
	nU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < nU {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = nU + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	fV = 1
	fW = b + 72
	nV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < nV {
		az = br
		dg = fV
		a6 = bs
		dh = fW
		goto aA
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = nW
	if nW != 0 {
		az = br
		dg = fV
		a6 = bs
		dh = fW
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	az = br
	dg = fV
	a6 = bs
	dh = fW
	goto aA
fI:
	vp = *(*int32)(unsafe.Add(a, uint32(af)+4))
	vq = m.G22
	if vp != vq {
		goto gk
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	di = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if n3 <= di {
		goto cu
	}
	if di <= n3>>1 {
		goto cu
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < n4 {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = n4 + 1
gl:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = di + 1
	vr = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(vr+di<<2))) = ah
C:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	n7 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < n7 {
		goto cv
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = n8
	if n8 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	n9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < n9 {
		goto cw
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = oa
	if oa != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto cg
cu:
	fX = 0
	vu = m.Env.PyList_Append(m, af, ah)
	a = m.M
	if vu < fX {
		x = a4
		y = fX
		z = fX
		goto d
	}
	goto C
gk:
	vs = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	dj = 0
	dk = m.Env.PyObject_VectorcallMethod(m, vt, b+72, int32(-2147483646), dj)
	a = m.M
	if dk == dj {
		x = a4
		y = dj
		z = dj
		goto d
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < n5 {
		goto C
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = n6
	if n6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	goto C
fn:
	a7 = *(*int32)(unsafe.Add(a, uint32(or)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(vv)))
	if a7 == aB {
		goto aR
	}
	vw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	os = *(*int32)(unsafe.Add(a, uint32(vw)+84))
	if os&67108864 == 0 {
		goto gm
	}
	vx = Fn1269(m, a7, aB)
	a = m.M
	f2 = vx
cx:
	if f2 == 0 {
		x = dp
		y = 0
		z = aA
		goto d
	}
aR:
	dq = m.G1
	Fn1009(m, dq+19499, 804, dq+2354)
	a = m.M
	Fn1169(m, l1, b+96, b+88, b+100)
	a = m.M
	vF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[5])))
	f3 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[25])))
	vG = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, vF, f3, vG)
	a = m.M
	if bV == 0 {
		goto gn
	}
	ox = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ox {
		ao = bV
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ox + 1
	ao = bV
cy:
	vK = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[26])))
	vL = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(vL)+72))
	if oB == 0 {
		goto gp
	}
	vM = m.T0[oB].(func(*base.Module, int32, int32) int32)(m, ao, oA)
	a = m.M
	D = vM
gq:
	f4 = 809
	if D != 0 {
		goto gr
	}
	x = f4
	y = 0
	z = ao
	goto d
gm:
	vy = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+84))
	if -1 < vz {
		goto D
	}
	if -1 < os {
		goto D
	}
	vA = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if vA&1073741824 == 0 {
		goto D
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if vB&64 == 0 {
		goto D
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a7)+172))
	if fZ == 0 {
		goto gs
	}
	ot = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	if 1 <= ot {
		goto gt
	}
	x = dp
	y = 0
	z = aA
	goto d
D:
	vE = m.Env.PyErr_GivenExceptionMatches(m, a7, aB)
	a = m.M
	f2 = vE
	goto cx
gs:
	f1 = a7
gu:
	if f1 == 0 {
		goto gv
	}
	ow = *(*int32)(unsafe.Add(a, uint32(f1)+128))
	if ow == aB {
		goto aR
	}
	f1 = ow
	goto gu
gt:
	f0 = fZ + 16
	ou = ot
gw:
	vC = *(*int32)(unsafe.Add(a, uint32(f0)))
	if vC == aB {
		goto aR
	}
	ov = ou + -1
	if ov != 0 {
		f0 = f0 + 4
		ou = ov
		goto gw
	}
	x = dp
	y = 0
	z = aA
	goto d
gv:
	vD = m.G30
	f2 = base.B2i32(aB == vD)
	goto cx
cz:
	x = 809
	y = 0
	z = aA
	goto d
gn:
	oy = m.Env.PyErr_Occurred(m)
	a = m.M
	if oy == 0 {
		goto gx
	}
	vH = m.G8
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = m.Env.PyErr_GivenExceptionMatches(m, oy, vI)
	a = m.M
	if vJ == 0 {
		goto cz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gx:
	oz = Fn1012(m, f3)
	a = m.M
	if oz == 0 {
		goto cz
	}
	ao = oz
	goto cy
gp:
	vN = m.Env.PyObject_GetAttr(m, ao, oA)
	a = m.M
	D = vN
	goto gq
gr:
	oC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < oC {
		goto cA
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = oD
	if oD != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	oE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < oE {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = oE + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	vO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = vO
	oF = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vP
	a8 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[37])))
	if a8 == 0 {
		x = f4
		y = D
		z = aA
		goto d
	}
	oG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < oG {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = oG + 1
gz:
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[38])))
	f5 = m.Env.PyObject_VectorcallMethod(m, vR, b+72, int32(-2147483646), a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f5
	oH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < oH {
		goto cB
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = oI
	if oI != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	oJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < oJ {
		goto cC
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = oK
	if oK != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cC:
	oL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < oL {
		goto cD
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = oM
	if oM != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cD:
	if f5 == 0 {
		x = f4
		y = 0
		z = aA
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f5
	oN = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < oN {
		goto cE
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = oO
	if oO != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
cE:
	oP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oP
	dr = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dr == oP {
		goto aS
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < oQ {
		goto aS
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = oR
	if oR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aS:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oS
	ds = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ds == oS {
		goto aT
	}
	oT = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < oT {
		goto aT
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = oU
	if oU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aT:
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oV
	dt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dt == oV {
		goto aU
	}
	oW = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < oW {
		goto aU
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = oX
	if oX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
aU:
	oY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	du = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = aW
	oZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oZ
	if du == oZ {
		goto aV
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < o0 {
		goto aV
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = o1
	if o1 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
aV:
	if C == 0 {
		goto aW
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < o2 {
		goto aW
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = o3
	if o3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aW:
	if H == 0 {
		goto g
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < o4 {
		goto g
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = o5
	if o5 == 0 {
		goto b9
	}
	goto g
b8:
	vT = m.Env.PyList_Append(m, bW, dw)
	a = m.M
	if vT != -1 {
		ak = cL
		goto ag
	}
	goto bJ
	goto bJ
}
func Fn1523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, e0, c, e1, aO, aP, a2, e2, e3, T, au, e4, e5, e6, av, a3 int32
	var b, d, aw, e7, e8, e9, a4, a5, fa, a6, fb, a7, fc, fd, y, fe int32
	var a8, ff, a9, fg, fh, U, ax, aQ, ba, bb, bc, Z, bd, be, bf, bg int32
	var bh, bi, fi, bj, fj, bk, fk, fl, r, fm, bl, fn, bm, fo, fp, B int32
	var bn, bo, bp, bq, fq, fr, fs, ft, C, br, bs, bt, bu, fu, bv, fv int32
	var bw, fw, fx, V, aR, bx, by, bz, bA, bB, fy, ay, fz, bC, fA, fB int32
	var p, bD, fC, fD, aa, aS, bE, bF, bG, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, bH, fN, fO, s, fP, bI, fQ, bJ, fR, fS, D, bK, bL, bM int32
	var bN, fT, fU, fV, fW, f, bO, bP, bQ, bR, bS, fX, bT, fY, fZ, f0 int32
	var f1, ag, aT, bU, bV, f2, bW, f3, f4, f5, f6, f7, bX, f8, bY, f9 int32
	var ah, bZ, ga, b0, b1, b2, gb, az, b3, b4, gc, aA, gd, b5, ge, gf int32
	var o, b6, b7, gg, gh, t, b8, b9, gi, gj, ca, aB, cb, gk, cc, gl int32
	var gm, gn, cd, aC, ce, cf, cg, ch, ci, cj, gp, ck, gq, gr, u, gs int32
	var cl, gt, cm, gu, gv, E, cn, co, cp, cq, cr, gw, gx, gy, gz, g int32
	var cs, ct, cu, cv, cw, gA, cx, gB, gC, gD, gE, ai, aU, cy, cz, gF int32
	var cA, gG, gH, gI, gJ, gK, cB, gL, cC, gM, aj, gN, cD, aD, cE, cF int32
	var cG, cH, gO, gP, F, cI, cJ, cK, aE, cL, gQ, gR, gS, cM, gT, cN int32
	var gU, gV, v, gW, cO, gX, cP, gY, gZ, G, cQ, cR, cS, cT, g0, g1 int32
	var g2, g3, h, cU, cV, cW, cX, cY, g4, cZ, g5, g6, g7, g8, ak, aV int32
	var c0, c1, g9, c2, ha, hb, hc, hd, he, c3, hf, c4, hg, al, c5, hh int32
	var c6, aF, c7, c8, hi, aG, hj, c9, hk, hl, q, da, hm, hn, ab, aW int32
	var db, dc, dd, ho, hp, hq, hr, hs, ht, hu, hv, hw, de, hx, hy, w int32
	var hz, df, hA, dg, hB, hC, H, dh, di, dj, dk, hD, hE, hF, hG, i int32
	var dl, dm, dn, do, dp, hH, dq, hI, hJ, hK, hL, am, aX, dr, ds, hM int32
	var dt, hN, hO, hP, hQ, hR, du, hS, dv, hT, an, hU, dw, dx, dy, hV int32
	var aH, dz, dA, hW, hX, dB, hY, dC, hZ, dD, h0, h1, x, h2, dE, h3 int32
	var dF, h4, h5, I, dG, dH, dI, dJ, h6, h7, h8, h9, J, dK, dL, dM int32
	var dN, ia, dO, ib, dP, ic, id, W, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var ie, ig, K, dY, dZ, d0, aI, d1, ih, ii, d2, ij, aY, ik, ao, d3 int32
	var d4, il, im, in, d5, L, io, d6, ip, d7, iq, ir, N, d8, d9, is int32
	var it, aZ, a0, ea, eb, ec, ed, ac, ap, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, ad, R, en, eo, iu, ep, iv, eq, iw, ix, er, es, et, eu int32
	var ev, aJ, iy, aK, ew, iz, iA, ex, ey, ae, aL, aM, ez, S, eA, eB int32
	var iB, eC, iC, eD, iD, iE, eE, eF, eG, eH, eI, eJ, j, k, l, n int32
	var eK, eL, aq, ar, as, O, P, Q, eM, eN, X, Y, z, A, eO, eP int32
	var e, eQ, af, eR, eS, aN, eT, eU, eV, at int32
	var iF, iG, iH, eW, eX, iI, iJ, eY, eZ int64
	var iK, iL float64
	_, _ = e6, e9
	a1 = 0
	e0 = m.G0
	c = e0 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	e1 = m.G1
	iF = *(*int64)(unsafe.Add(a, uint32(e1)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = iF
	if l3 == a1 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto f
	}
	if aO == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 44755
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw + 99017
	e7 = m.G26
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, aw+98397, c)
	a = m.M
f:
	eV = m.G1
	Fn1421(m, eV+44724, 403, eV+2539)
	a = m.M
	at = 0
j:
	m.G0 = c + 64
	return at
t:
	if d == 0 {
		goto u
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto u
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eS
	if eS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aN == 0 {
		at = af
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eT {
		at = af
		goto j
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU
	if eU != 0 {
		at = af
		goto j
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	at = af
	goto j
a:
	eQ = m.G1
	Fn1421(m, eQ+44724, e, eQ+2539)
	a = m.M
	af = 0
	goto t
b:
	fa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[40])))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if a7 == 0 {
		goto aM
	}
	fc = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, b, a6)
	a = m.M
	y = fc
aN:
	if y != 0 {
		goto aO
	}
	e = 406
	goto a
aP:
	if T == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto f
v:
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	if d != 0 {
		goto b
	}
	e = 405
	goto a
C:
	if l2 != 1 {
		goto aL
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	b = av
	goto v
D:
	e2 = m.G1
	e3 = Fn1462(m, l3, l1+l2<<2, c+56, c+52, l2, aO, e2+44755)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if e3 < 0 {
		goto aP
	}
	if l2 != 0 {
		b = T
		goto v
	}
	if T != 0 {
		b = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au + 44755
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = au + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au + 99017
	e4 = m.G26
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, au+98397, c+32)
	a = m.M
	goto f
aK:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < a2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = a2 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aP
	goto D
d:
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eO {
		e = A
		goto a
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eP
	if eP != 0 {
		e = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = A
	goto a
g:
	if X == 0 {
		e = Y
		goto a
	}
	z = X
	A = Y
	goto d
e:
	eM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eM {
		X = P
		Y = Q
		goto g
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eN
	if eN != 0 {
		X = P
		Y = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	X = P
	Y = Q
	goto g
k:
	if aq == 0 {
		X = ar
		Y = as
		goto g
	}
	O = aq
	P = ar
	Q = as
	goto e
c:
	eK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eK {
		aq = j
		ar = l
		as = n
		goto k
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eL
	if eL != 0 {
		aq = j
		ar = l
		as = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aq = j
	ar = l
	as = n
	goto k
aS:
	j = eH
	k = eI
	l = eJ
	n = 407
	goto c
aM:
	fd = m.Env.PyObject_GetAttr(m, b, a6)
	a = m.M
	y = fd
	goto aN
aO:
	fe = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[41])))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if a9 == 0 {
		goto aT
	}
	fg = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, b, a8)
	a = m.M
	U = fg
aU:
	ax = 406
	aQ = 0
	if U != 0 {
		goto aV
	}
	j = 0
	k = y
	l = aQ
	n = ax
	goto c
aT:
	fh = m.Env.PyObject_GetAttr(m, b, a8)
	a = m.M
	U = fh
	goto aU
aV:
	ba = m.Env.PyObject_Size(m, U)
	a = m.M
	if ba == -1 {
		j = U
		k = y
		l = aQ
		n = ax
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	Z = m.Env.PyLong_FromSsize_t(m, ba)
	a = m.M
	if Z == 0 {
		j = 0
		k = y
		l = aQ
		n = ax
		goto c
	}
	bd = 0
	be = Fn1491(m, y, Z)
	a = m.M
	if be < bd {
		j = Z
		k = y
		l = bd
		n = ax
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	if be == 0 {
		goto H
	}
	fi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[41])))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if bk == 0 {
		goto aW
	}
	fk = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, b, bj)
	a = m.M
	r = fk
aX:
	if r != 0 {
		goto aY
	}
	e = 407
	goto a
I:
	goto aS
w:
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eB
	if eB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	iB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[40])))
	iC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(iC)+76))
	if eD == 0 {
		goto aZ
	}
	iD = m.T0[eD].(func(*base.Module, int32, int32, int32) int32)(m, b, eC, S)
	a = m.M
	eE = iD
a0:
	if 0 <= eE {
		goto a1
	}
	z = S
	A = 408
	goto d
l:
	ez = 0
	j = ez
	k = aL
	l = ez
	n = aM
	goto c
h:
	if ae != 0 {
		S = ae
		goto w
	}
	aL = p
	aM = 408
	goto l
K:
	ex = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ex {
		goto b
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ey
	if ey != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
x:
	en = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	iu = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[40])))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iv)+76))
	if eq == 0 {
		goto a2
	}
	iw = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, b, ep, R)
	a = m.M
	er = iw
a3:
	es = 0
	if es <= er {
		goto a4
	}
	O = R
	P = es
	Q = 414
	goto e
i:
	if ad != 0 {
		R = ad
		goto x
	}
	aL = q
	aM = 414
	goto l
M:
	el = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < el {
		goto b
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = em
	if em != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
H:
	d2 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[42])))
	aY = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[43])))
	ik = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ij, aY, ik)
	a = m.M
	if ao == 0 {
		goto a5
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d3 {
		L = ao
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d3 + 1
	L = ao
N:
	io = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[44])))
	ip = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if d7 == 0 {
		goto a6
	}
	iq = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, L, d6)
	a = m.M
	N = iq
a7:
	if N != 0 {
		goto a8
	}
	z = L
	A = 424
	goto d
aW:
	fl = m.Env.PyObject_GetAttr(m, b, bj)
	a = m.M
	r = fl
	goto aX
aY:
	fm = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[40])))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if bm == 0 {
		goto a9
	}
	fo = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, b, bl)
	a = m.M
	B = fo
ba:
	if B != 0 {
		goto bb
	}
	O = r
	P = 0
	Q = 407
	goto e
a9:
	fp = m.Env.PyObject_GetAttr(m, b, bl)
	a = m.M
	B = fp
	goto ba
bb:
	bn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	bp = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	if bp == 0 {
		goto O
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bq == 0 {
		goto O
	}
	fq = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, r, B)
	a = m.M
	C = fq
P:
	if C != 0 {
		goto bc
	}
	eH = r
	eI = B
	eJ = 0
	goto I
O:
	if bo == 0 {
		goto bd
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if fr != 0 {
		fs = Fn1503(m, r, B)
		a = m.M
		C = fs
		goto P
	}
bd:
	ft = Fn1504(m, r, B)
	a = m.M
	C = ft
	goto P
bc:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	fu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[45])))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if bw == 0 {
		goto be
	}
	fw = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, b, bv)
	a = m.M
	V = fw
bf:
	if V != 0 {
		goto bg
	}
	z = C
	A = 407
	goto d
be:
	fx = m.Env.PyObject_GetAttr(m, b, bv)
	a = m.M
	V = fx
	goto bf
bg:
	aR = 0
	bx = m.Env.PySequence_Contains(m, V, C)
	a = m.M
	if bx < aR {
		eH = aR
		eI = V
		eJ = C
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto S
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		goto T
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bB
	if bB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if bx != 1 {
		goto bh
	}
	fz = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[40])))
	if ay == 0 {
		goto bi
	}
	fA = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, b, bC)
	a = m.M
	p = fA
bj:
	if p != 0 {
		goto bk
	}
	e = 408
	goto a
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if az == 0 {
		goto bl
	}
	gd = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[46])))
	if aA == 0 {
		goto bm
	}
	ge = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, b, b5)
	a = m.M
	o = ge
bn:
	if o != 0 {
		goto bo
	}
	e = 410
	goto a
bp:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bF != 0 {
		goto bq
	}
	b2 = b1
br:
	gb = m.Env.PyLong_FromLong(m, b2+1)
	a = m.M
	ae = gb
	goto h
bh:
	fM = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[41])))
	if ay == 0 {
		goto bs
	}
	fN = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, b, bH)
	a = m.M
	s = fN
bt:
	if s != 0 {
		goto bu
	}
	e = 409
	goto a
bi:
	fB = m.Env.PyObject_GetAttr(m, b, bC)
	a = m.M
	p = fB
	goto bj
bk:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fC = m.G11
	fD = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[47])))
	if bD != fC {
		goto bv
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aS&1 == 0 {
		goto bw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bE {
		S = aa
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bE + 1
	S = aa
	goto w
bv:
	fJ = m.G12
	if bD != fJ {
		goto bx
	}
	iK = *(*float64)(unsafe.Add(a, uint32(p)+8))
	fK = m.Env.PyFloat_FromDouble(m, base.F64_add(iK, float64(1)))
	a = m.M
	ae = fK
	goto h
bw:
	bF = aS & 2
	bG = int32(uint32(aS) >> 3)
	if bG == 1 {
		goto bp
	}
	if bG != 2 {
		goto by
	}
	iG = int64(*(*uint32)(unsafe.Add(a, uint32(p)+16)))
	iH = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
	eW = iG<<30 | iH
	if bF != 0 {
		goto bz
	}
	eX = eW
bA:
	fE = m.Env.PyLong_FromLongLong(m, eX+1)
	a = m.M
	ae = fE
	goto h
by:
	fF = m.G11
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+48))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, p, aa)
	a = m.M
	ae = fI
	goto h
bz:
	eX = 0 - eW
	goto bA
bx:
	fL = m.Env.PyNumber_InPlaceAdd(m, p, aa)
	a = m.M
	ae = fL
	goto h
bs:
	fO = m.Env.PyObject_GetAttr(m, b, bH)
	a = m.M
	s = fO
	goto bt
bu:
	fP = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[40])))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if bJ == 0 {
		goto bB
	}
	fR = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, b, bI)
	a = m.M
	D = fR
bC:
	if D != 0 {
		goto bD
	}
	z = s
	A = 409
	goto d
bB:
	fS = m.Env.PyObject_GetAttr(m, b, bI)
	a = m.M
	D = fS
	goto bC
bD:
	bK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+52))
	bM = *(*int32)(unsafe.Add(a, uint32(bK)+56))
	if bM == 0 {
		goto V
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto V
	}
	fT = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, s, D)
	a = m.M
	f = fT
W:
	if f != 0 {
		goto bE
	}
	j = aR
	k = D
	l = s
	n = 409
	goto c
V:
	if bL == 0 {
		goto bF
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	if fU != 0 {
		fV = Fn1503(m, s, D)
		a = m.M
		f = fV
		goto W
	}
bF:
	fW = Fn1504(m, s, D)
	a = m.M
	f = fW
	goto W
bE:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto Y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	bS = 1
	fX = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[48])))
	if f == bT {
		az = bS
		goto m
	}
	fY = m.G5
	if f == fY {
		goto Z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f0 = m.G15
	if fZ != f0 {
		goto bG
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if f1 != 1 {
		goto Z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = ag & 32
	bU = int32(uint32(ag)>>2) & 7
	if bU == 1 {
		goto bH
	}
	if bU != 2 {
		goto bI
	}
	if aT == 0 {
		goto bJ
	}
	if ag&64 != 0 {
		goto bK
	}
	bV = 28
bL:
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(f+bV))))
	ah = f2
n:
	if ah == 40 {
		az = bS
		goto m
	}
Z:
	az = 0
	goto m
bG:
	bZ = 0
	ga = m.Env.PyObject_RichCompare(m, f, bT, int32(2))
	a = m.M
	b0 = Fn1480(m, ga)
	a = m.M
	if bZ <= b0 {
		az = b0
		goto m
	}
	aq = f
	ar = bZ
	as = 409
	goto k
bI:
	if aT == 0 {
		goto bM
	}
	if ag&64 != 0 {
		goto bN
	}
	bX = 28
bO:
	bY = f + bX
bP:
	f9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	ah = f9
	goto n
bJ:
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f6))))
	ah = f7
	goto n
bH:
	if aT == 0 {
		goto bQ
	}
	if ag&64 != 0 {
		goto bR
	}
	bW = 28
bS:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bW))))
	ah = f3
	goto n
bK:
	bV = 20
	goto bL
bQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	ah = f5
	goto n
bR:
	bW = 20
	goto bS
bM:
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bY = f8
	goto bP
bN:
	bX = 20
	goto bO
bq:
	b2 = 0 - b1
	goto br
bl:
	gp = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[41])))
	if aA == 0 {
		goto bT
	}
	gq = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, b, ck)
	a = m.M
	u = gq
bU:
	if u != 0 {
		goto bV
	}
	e = 411
	goto a
bm:
	gf = m.Env.PyObject_GetAttr(m, b, b5)
	a = m.M
	o = gf
	goto bn
bo:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b6 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b6 + 1
bW:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b7
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	t = m.Env.PyObject_VectorcallMethod(m, gh, c+56, int32(-2147483647), b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aa:
	if t == 0 {
		O = o
		P = 0
		Q = 410
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gj = m.G22
	if gi != gj {
		goto bX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ca <= aB {
		goto ab
	}
	if aB <= ca>>1 {
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cb + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aB + 1
	gk = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(gk+aB<<2))) = t
o:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
bX:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	cd = 0
	aC = m.Env.PyObject_VectorcallMethod(m, gn, c+56, int32(-2147483646), cd)
	a = m.M
	if aC != 0 {
		goto bZ
	}
	j = o
	k = t
	l = cd
	n = 410
	goto c
ab:
	cc = 0
	gl = m.Env.PyList_Append(m, o, t)
	a = m.M
	if cc <= gl {
		goto o
	}
	j = o
	k = t
	l = cc
	n = 410
	goto c
bZ:
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto o
bT:
	gr = m.Env.PyObject_GetAttr(m, b, ck)
	a = m.M
	u = gr
	goto bU
bV:
	gs = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[40])))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if cm == 0 {
		goto b0
	}
	gu = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, b, cl)
	a = m.M
	E = gu
b1:
	cn = 411
	if E == 0 {
		aL = u
		aM = cn
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+52))
	cq = *(*int32)(unsafe.Add(a, uint32(co)+56))
	if cq == 0 {
		goto ad
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		goto ad
	}
	gw = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, u, E)
	a = m.M
	g = gw
ae:
	if g != 0 {
		goto b2
	}
	j = E
	k = u
	l = 0
	n = cn
	goto c
b0:
	gv = m.Env.PyObject_GetAttr(m, b, cl)
	a = m.M
	E = gv
	goto b1
ad:
	if cp == 0 {
		goto b3
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if gx != 0 {
		gy = Fn1503(m, u, E)
		a = m.M
		g = gy
		goto ae
	}
b3:
	gz = Fn1504(m, u, E)
	a = m.M
	g = gz
	goto ae
b2:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto af
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cu {
		goto ag
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cv
	if cv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	cw = 1
	gA = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[51])))
	if g == cx {
		aD = cw
		goto y
	}
	gB = m.G5
	if g == gB {
		goto ah
	}
	gC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gD = m.G15
	if gC != gD {
		goto b4
	}
	gE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gE != 1 {
		goto ah
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = ai & 32
	cy = int32(uint32(ai)>>2) & 7
	if cy == 1 {
		goto b5
	}
	if cy != 2 {
		goto b6
	}
	if aU == 0 {
		goto b7
	}
	if ai&64 != 0 {
		goto b8
	}
	cz = 28
b9:
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(g+cz))))
	aj = gF
p:
	if aj == 91 {
		aD = cw
		goto y
	}
ah:
	aD = 0
y:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto ai
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	if aD == 0 {
		goto ca
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cG {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cG + 1
cb:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cH
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	F = m.Env.PyObject_VectorcallMethod(m, gP, c+56, int32(-2147483647), cH)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cI {
		goto aj
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	if cJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aj:
	if F != 0 {
		goto cc
	}
	e = 412
	goto a
b4:
	gN = m.Env.PyObject_RichCompare(m, g, cx, int32(2))
	a = m.M
	cD = Fn1480(m, gN)
	a = m.M
	if 0 <= cD {
		aD = cD
		goto y
	}
	X = g
	Y = 411
	goto g
b6:
	if aU == 0 {
		goto cd
	}
	if ai&64 != 0 {
		goto ce
	}
	cB = 28
cf:
	cC = g + cB
cg:
	gM = *(*int32)(unsafe.Add(a, uint32(cC)))
	aj = gM
	goto p
b7:
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(gJ))))
	aj = gK
	goto p
b5:
	if aU == 0 {
		goto ch
	}
	if ai&64 != 0 {
		goto ci
	}
	cA = 28
cj:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(g+cA))))
	aj = gG
	goto p
b8:
	cz = 20
	goto b9
ch:
	gH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	aj = gI
	goto p
ci:
	cA = 20
	goto cj
cd:
	gL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cC = gL
	goto cg
ce:
	cB = 20
	goto cf
ca:
	gS = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[41])))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if cN == 0 {
		goto ck
	}
	gU = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, b, cM)
	a = m.M
	v = gU
cl:
	if v != 0 {
		goto cm
	}
	e = 413
	goto a
cc:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cK <= aE {
		goto ak
	}
	if aE <= cK>>1 {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cL + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gQ+aE<<2))) = F
	goto K
ak:
	gR = m.Env.PyList_Append(m, d, F)
	a = m.M
	if gR != -1 {
		goto K
	}
	z = F
	A = 412
	goto d
ck:
	gV = m.Env.PyObject_GetAttr(m, b, cM)
	a = m.M
	v = gV
	goto cl
cm:
	gW = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[40])))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cP == 0 {
		goto co
	}
	gY = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, b, cO)
	a = m.M
	G = gY
cp:
	if G != 0 {
		goto cq
	}
	z = v
	A = 413
	goto d
co:
	gZ = m.Env.PyObject_GetAttr(m, b, cO)
	a = m.M
	G = gZ
	goto cp
cq:
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+52))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ)+56))
	if cS == 0 {
		goto al
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if cT == 0 {
		goto al
	}
	g0 = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, v, G)
	a = m.M
	h = g0
am:
	if h != 0 {
		goto cr
	}
	O = G
	P = v
	Q = 413
	goto e
al:
	if cR == 0 {
		goto cs
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if g1 != 0 {
		g2 = Fn1503(m, v, G)
		a = m.M
		h = g2
		goto am
	}
cs:
	g3 = Fn1504(m, v, G)
	a = m.M
	h = g3
	goto am
cr:
	cU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cU {
		goto an
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cV
	if cV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cW {
		goto ao
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	if cX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	cY = 1
	g4 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[53])))
	if h == cZ {
		aF = cY
		goto z
	}
	g5 = m.G5
	if h == g5 {
		goto ap
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g7 = m.G15
	if g6 != g7 {
		goto ct
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g8 != 1 {
		goto ap
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = ak & 32
	c0 = int32(uint32(ak)>>2) & 7
	if c0 == 1 {
		goto cu
	}
	if c0 != 2 {
		goto cv
	}
	if aV == 0 {
		goto cw
	}
	if ak&64 != 0 {
		goto cx
	}
	c1 = 28
cy:
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(h+c1))))
	al = g9
q:
	if al == 46 {
		aF = cY
		goto z
	}
ap:
	aF = 0
z:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c7 {
		goto aq
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c8
	if c8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if aF == 0 {
		goto cz
	}
	hj = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[40])))
	if aG == 0 {
		goto cA
	}
	hk = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, b, c9)
	a = m.M
	q = hk
cB:
	if q != 0 {
		goto cC
	}
	e = 414
	goto a
ct:
	c5 = 0
	hh = m.Env.PyObject_RichCompare(m, h, cZ, int32(2))
	a = m.M
	c6 = Fn1480(m, hh)
	a = m.M
	if c5 <= c6 {
		aF = c6
		goto z
	}
	j = c5
	k = h
	l = 0
	n = 413
	goto c
cv:
	if aV == 0 {
		goto cD
	}
	if ak&64 != 0 {
		goto cE
	}
	c3 = 28
cF:
	c4 = h + c3
cG:
	hg = *(*int32)(unsafe.Add(a, uint32(c4)))
	al = hg
	goto q
cw:
	hd = *(*int32)(unsafe.Add(a, uint32(h)+28))
	he = int32(*(*uint16)(unsafe.Add(a, uint32(hd))))
	al = he
	goto q
cu:
	if aV == 0 {
		goto cH
	}
	if ak&64 != 0 {
		goto cI
	}
	c2 = 28
cJ:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(h+c2))))
	al = ha
	goto q
cx:
	c1 = 20
	goto cy
cH:
	hb = *(*int32)(unsafe.Add(a, uint32(h)+28))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	al = hc
	goto q
cI:
	c2 = 20
	goto cJ
cD:
	hf = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c4 = hf
	goto cG
cE:
	c3 = 20
	goto cF
r:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dz {
		goto ar
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	if dA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if aH == 0 {
		goto cK
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[43])))
	dB = Fn1418(m, hX)
	a = m.M
	if dB != 0 {
		af = dB
		goto t
	}
	e = 419
	goto a
cL:
	dx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if dc != 0 {
		goto cM
	}
	dy = dx
cN:
	hV = m.Env.PyLong_FromLong(m, dy+1)
	a = m.M
	ad = hV
	goto i
cz:
	hw = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[41])))
	if aG == 0 {
		goto cO
	}
	hx = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, b, de)
	a = m.M
	w = hx
cP:
	if w != 0 {
		goto cQ
	}
	e = 416
	goto a
cA:
	hl = m.Env.PyObject_GetAttr(m, b, c9)
	a = m.M
	q = hl
	goto cB
cC:
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hm = m.G11
	hn = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[47])))
	if da != hm {
		goto cR
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aW&1 == 0 {
		goto cS
	}
	db = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < db {
		R = ab
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = db + 1
	R = ab
	goto x
cR:
	ht = m.G12
	if da != ht {
		goto cT
	}
	iL = *(*float64)(unsafe.Add(a, uint32(q)+8))
	hu = m.Env.PyFloat_FromDouble(m, base.F64_add(iL, float64(1)))
	a = m.M
	ad = hu
	goto i
cS:
	dc = aW & 2
	dd = int32(uint32(aW) >> 3)
	if dd == 1 {
		goto cL
	}
	if dd != 2 {
		goto cU
	}
	iI = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	iJ = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	eY = iI<<30 | iJ
	if dc != 0 {
		goto cV
	}
	eZ = eY
cW:
	ho = m.Env.PyLong_FromLongLong(m, eZ+1)
	a = m.M
	ad = ho
	goto i
cU:
	hp = m.G11
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+48))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, q, ab)
	a = m.M
	ad = hs
	goto i
cV:
	eZ = 0 - eY
	goto cW
cT:
	hv = m.Env.PyNumber_InPlaceAdd(m, q, ab)
	a = m.M
	ad = hv
	goto i
cO:
	hy = m.Env.PyObject_GetAttr(m, b, de)
	a = m.M
	w = hy
	goto cP
cQ:
	hz = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[40])))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dg == 0 {
		goto cX
	}
	hB = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, b, df)
	a = m.M
	H = hB
cY:
	if H != 0 {
		goto cZ
	}
	O = w
	P = 0
	Q = 416
	goto e
cX:
	hC = m.Env.PyObject_GetAttr(m, b, df)
	a = m.M
	H = hC
	goto cY
cZ:
	dh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+52))
	dj = *(*int32)(unsafe.Add(a, uint32(dh)+56))
	if dj == 0 {
		goto as
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if dk == 0 {
		goto as
	}
	hD = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, w, H)
	a = m.M
	i = hD
at:
	if i != 0 {
		goto c0
	}
	j = w
	k = H
	l = 0
	n = 416
	goto c
as:
	if di == 0 {
		goto c1
	}
	hE = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if hE != 0 {
		hF = Fn1503(m, w, H)
		a = m.M
		i = hF
		goto at
	}
c1:
	hG = Fn1504(m, w, H)
	a = m.M
	i = hG
	goto at
c0:
	dl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dl {
		goto au
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dm
	if dm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	dn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dn {
		goto av
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = do
	if do != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	dp = 1
	hH = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[54])))
	if i == dq {
		aH = dp
		goto r
	}
	hI = m.G5
	if i == hI {
		goto aw
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hK = m.G15
	if hJ != hK {
		goto c2
	}
	hL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hL != 1 {
		goto aw
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aX = am & 32
	dr = int32(uint32(am)>>2) & 7
	if dr == 1 {
		goto c3
	}
	if dr != 2 {
		goto c4
	}
	if aX == 0 {
		goto c5
	}
	if am&64 != 0 {
		goto c6
	}
	ds = 28
c7:
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(i+ds))))
	an = hM
s:
	if an == 64 {
		aH = dp
		goto r
	}
aw:
	aH = 0
	goto r
c2:
	hU = m.Env.PyObject_RichCompare(m, i, dq, int32(2))
	a = m.M
	dw = Fn1480(m, hU)
	a = m.M
	if 0 <= dw {
		aH = dw
		goto r
	}
	X = i
	Y = 416
	goto g
c4:
	if aX == 0 {
		goto c8
	}
	if am&64 != 0 {
		goto c9
	}
	du = 28
da:
	dv = i + du
db:
	hT = *(*int32)(unsafe.Add(a, uint32(dv)))
	an = hT
	goto s
c5:
	hQ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(hQ))))
	an = hR
	goto s
c3:
	if aX == 0 {
		goto dc
	}
	if am&64 != 0 {
		goto dd
	}
	dt = 28
de:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(i+dt))))
	an = hN
	goto s
c6:
	ds = 20
	goto c7
dc:
	hO = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO))))
	an = hP
	goto s
dd:
	dt = 20
	goto de
c8:
	hS = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dv = hS
	goto db
c9:
	du = 20
	goto da
cM:
	dy = 0 - dx
	goto cN
cK:
	hY = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[41])))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dD == 0 {
		goto df
	}
	h0 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, b, dC)
	a = m.M
	x = h0
dg:
	if x != 0 {
		goto dh
	}
	e = 420
	goto a
df:
	h1 = m.Env.PyObject_GetAttr(m, b, dC)
	a = m.M
	x = h1
	goto dg
dh:
	h2 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[40])))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dF == 0 {
		goto di
	}
	h4 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, b, dE)
	a = m.M
	I = h4
dj:
	if I != 0 {
		goto dk
	}
	z = x
	A = 420
	goto d
di:
	h5 = m.Env.PyObject_GetAttr(m, b, dE)
	a = m.M
	I = h5
	goto dj
dk:
	dG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+56))
	if dI == 0 {
		goto ax
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto ax
	}
	h6 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, x, I)
	a = m.M
	J = h6
ay:
	if J != 0 {
		goto dl
	}
	j = 0
	k = I
	l = x
	n = 420
	goto c
ax:
	if dH == 0 {
		goto dm
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if h7 != 0 {
		h8 = Fn1503(m, x, I)
		a = m.M
		J = h8
		goto ay
	}
dm:
	h9 = Fn1504(m, x, I)
	a = m.M
	J = h9
	goto ay
dl:
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	ia = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[55])))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dP == 0 {
		goto dn
	}
	ic = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, b, dO)
	a = m.M
	W = ic
do:
	if W != 0 {
		goto dp
	}
	O = J
	P = 0
	Q = 420
	goto e
dn:
	id = m.Env.PyObject_GetAttr(m, b, dO)
	a = m.M
	W = id
	goto do
dp:
	dQ = 0
	dR = m.Env.PySequence_Contains(m, W, J)
	a = m.M
	if !(dQ <= dR) {
		j = J
		k = W
		l = dQ
		n = 420
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto aB
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dU {
		goto aC
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dV
	if dV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	if dR == 1 {
		goto H
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dW {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dW + 1
dq:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dX
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	K = m.Env.PyObject_VectorcallMethod(m, ig, c+56, int32(-2147483647), dX)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dY {
		goto aD
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dZ
	if dZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aD:
	if K == 0 {
		e = 423
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d0 <= aI {
		goto aE
	}
	if aI <= d0>>1 {
		goto aE
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d1 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d1 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI + 1
	ih = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ih+aI<<2))) = K
	goto M
aE:
	ii = m.Env.PyList_Append(m, d, K)
	a = m.M
	if ii != -1 {
		goto M
	}
	aL = K
	aM = 423
	goto l
A:
	e = 424
	goto a
a5:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto ds
	}
	il = m.G8
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, d4, im)
	a = m.M
	if in == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	d5 = Fn1427(m, aY)
	a = m.M
	if d5 == 0 {
		goto A
	}
	L = d5
	goto N
a6:
	ir = m.Env.PyObject_GetAttr(m, L, d6)
	a = m.M
	N = ir
	goto a7
a8:
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto aF
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d9
	if d9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aF:
	is = *(*int32)(unsafe.Add(a, uint32(N)+4))
	it = m.G32
	if is == it {
		goto dt
	}
	ac = 0
	ap = N
	ee = -2147483647
	ef = c + 60
du:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ac
	eg = Fn1428(m, ap, ef, ee)
	a = m.M
	if ac == 0 {
		goto B
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eh {
		goto B
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ei
	if ei != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	ej = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ej {
		goto aG
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ek
	if ek != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aG:
	if eg != 0 {
		af = eg
		goto t
	}
	goto A
dt:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ea {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ea + 1
dv:
	eb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eb {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eb + 1
dw:
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ec {
		goto aH
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ed
	if ed != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	ac = a0
	ap = aZ
	ee = 2
	ef = c + 56
	goto du
a2:
	ix = m.Env.PyObject_SetAttr(m, b, ep, R)
	a = m.M
	er = ix
	goto a3
a4:
	et = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < et {
		goto aI
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eu
	if eu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aI:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iy = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[53])))
	if ev <= aJ {
		goto aJ
	}
	if aJ <= ev>>1 {
		goto aJ
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ew {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ew + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ + 1
	iz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iz+aJ<<2))) = aK
	goto b
aJ:
	iA = m.Env.PyList_Append(m, d, aK)
	a = m.M
	if iA != -1 {
		goto b
	}
	e = 415
	goto a
aZ:
	iE = m.Env.PyObject_SetAttr(m, b, eC, S)
	a = m.M
	eE = iE
	goto a0
a1:
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto b
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
}
func Fn5008(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, nk, b, nl, fF, nm, nn, no, fG, fH, aG, t, fI, fJ, fK, fL int32
	var fM, fN, bA, np, nq, nr, ns, bB, fO, bC, fP, nt, bD, nu, fQ, bE int32
	var nv, fR, bF, fS, fT, bG, fU, fV, bH, l, aa, fW, fX, bI, nw, nx int32
	var O, aH, A, ny, nz, fY, fZ, nA, f0, f1, bJ, ab, nB, nC, bK, aI int32
	var bL, bM, aJ, aK, bN, aL, bO, bP, nD, nE, f2, f3, aM, nF, aN, f4 int32
	var f5, nG, f6, f7, nH, u, f8, nI, f9, nJ, ga, nK, gb, nL, gc, nM int32
	var gd, nN, ge, nO, gf, gg, gh, bQ, gi, nP, nQ, nR, gj, bR, nS, gk int32
	var ac, nT, gl, nU, ad, ae, gm, gn, gp, gq, gr, nV, gs, nW, nX, nY int32
	var gt, af, gu, gv, gw, gx, nZ, n0, gy, n1, n2, n3, n4, gz, bS, n5 int32
	var n6, n7, n8, gA, bT, n9, oa, gB, gC, ob, oc, gD, od, gE, oe, gF int32
	var of, gG, og, P, oh, oi, aO, gH, v, gI, oj, ok, ol, bU, gJ, gK int32
	var Q, om, on, aP, gL, gM, gN, oo, op, oq, bV, gO, gP, ag, gQ, or int32
	var aQ, ah, gR, gS, gT, bW, gU, os, ot, ou, bX, gV, gW, gX, ov, bY int32
	var bZ, ow, ox, oy, b0, gY, gZ, b1, b2, g0, g1, b3, g2, oz, aR, oA int32
	var aS, b4, oB, g3, b5, b6, oC, oD, oE, b7, g4, g5, b8, b9, g6, g7 int32
	var ca, g8, oF, aT, oG, aU, cb, oH, g9, cc, cd, oI, oJ, oK, ce, ha int32
	var hb, cf, cg, hc, hd, ch, he, oL, o, oM, aV, ci, oN, hf, cj, hg int32
	var oO, oP, oQ, ck, hh, hi, hj, cl, hk, hl, cm, aW, oR, cn, co, cp int32
	var cq, oS, hm, cr, oT, oU, oV, cs, hn, ho, hp, ct, hq, hr, ai, cu int32
	var oW, oX, oY, aX, aj, hs, ht, hu, cv, hv, oZ, o0, o1, cw, hw, hx int32
	var hy, o2, cx, cy, o3, o4, o5, cz, hz, hA, cA, cB, hB, hC, cC, hD int32
	var o6, aY, o7, aZ, cD, o8, hE, cE, cF, o9, pa, pb, cG, hF, hG, cH int32
	var cI, hH, hI, cJ, hJ, pc, s, pd, a0, cK, pe, hK, cL, hL, pf, pg int32
	var ph, cM, hM, hN, cN, cO, hO, hP, cP, hQ, pi, a1, ak, hR, hS, hT int32
	var cQ, hU, pj, pk, pl, cR, hV, hW, hX, pm, cS, cT, pn, po, pp, cU int32
	var hY, hZ, cV, cW, h0, h1, cX, h2, pq, a2, pr, a3, cY, ps, h3, cZ int32
	var c0, pt, pu, pv, c1, h4, h5, c2, c3, h6, h7, c4, h8, pw, a4, px int32
	var a5, c5, py, h9, c6, c7, pz, pA, pB, c8, ia, ib, c9, da, ic, id int32
	var db, ie, pC, a6, pD, a7, dc, pE, ig, dd, de, pF, pG, pH, df, ih int32
	var ii, dg, dh, ij, ik, di, il, pI, a8, pJ, a9, dj, pK, im, dk, dl int32
	var pL, pM, pN, dm, in, io, dn, do, ip, iq, dp, ir, pO, k, pP, ba int32
	var dq, pQ, is, dr, it, pR, pS, pT, ds, iu, iv, dt, du, iw, ix, dv int32
	var dw, pU, pV, pW, bb, al, iy, iz, iA, dx, iB, pX, pY, pZ, dy, iC int32
	var iD, iE, p0, dz, iF, p1, p2, p3, dA, iG, iH, dB, dC, iI, iJ, dD int32
	var iK, p4, bc, am, iL, iM, iN, dE, iO, p5, p6, p7, dF, iP, iQ, iR int32
	var p8, dG, dH, p9, qa, qb, dI, iS, iT, dJ, dK, iU, iV, dL, iW, qc int32
	var bd, qd, be, dM, qe, iX, dN, dO, qf, qg, qh, dP, iY, iZ, dQ, dR int32
	var i0, i1, bf, qi, qj, R, qk, ql, bg, an, i2, i3, i4, dS, i5, qm int32
	var qn, qo, dT, i6, i7, i8, qp, dU, dV, qq, qr, qs, dW, i9, ja, dX int32
	var jb, jc, bh, ao, jd, qt, qu, dY, qv, je, dZ, qw, qx, qy, d0, jf int32
	var jg, d1, jh, ji, bi, qz, qA, qB, qC, bj, qD, qE, qF, qG, bk, d2 int32
	var qH, qI, B, jj, qJ, qK, C, qL, jk, qM, qN, qO, jl, jm, jn, jo int32
	var qP, d3, qQ, qR, qS, qT, qU, ap, jp, qV, qW, jq, D, qX, qY, qZ int32
	var d4, jr, q0, q1, q2, d5, js, jt, ju, jv, bl, q3, q4, q5, d6, E int32
	var q6, q7, q8, q9, ra, bm, d7, rb, rc, F, jw, rd, re, G, rf, jx int32
	var rg, rh, ri, jy, jz, jA, jB, rj, d8, rk, rl, rm, rn, ro, d9, jC int32
	var H, bn, jD, rp, rq, rr, jE, ea, rs, rt, ru, rv, aq, rw, rx, ry int32
	var rz, eb, rA, rB, ec, jF, ed, jG, jH, ee, jI, rC, rD, rE, rF, ef int32
	var jJ, jK, jL, eg, eh, jM, jN, rG, rH, rI, jO, ei, rJ, rK, rL, rM int32
	var ar, rN, rO, rP, rQ, ej, rR, rS, ek, jP, el, jQ, jR, em, jS, rT int32
	var rU, rV, rW, en, jT, jU, jV, jW, as, rX, rY, rZ, r0, eo, g, h int32
	var ep, eq, jX, r1, jY, r2, r3, r4, r5, er, jZ, j0, j1, r6, r7, es int32
	var j2, r8, r9, sa, et, j3, j4, j5, sb, sc, eu, j6, sd, se, sf, ev int32
	var j7, j8, ew, sg, sh, at, si, j9, sj, ka, sk, sl, I, ex, kb, kc int32
	var kd, sm, sn, ey, ke, so, sp, kf, kg, kh, ez, ki, kj, kk, sq, sr int32
	var au, ss, kl, st, km, su, sv, J, eA, kn, ko, kp, sw, sx, eB, kq int32
	var sy, sz, kr, ks, kt, eC, ku, kv, kw, sA, sB, av, sC, kx, sD, ky int32
	var sE, sF, K, eD, kz, kA, kB, sG, sH, eE, kC, sI, sJ, kD, kE, kF int32
	var eF, kG, kH, kI, sK, sL, aw, sM, kJ, sN, kK, sO, sP, L, eG, kL int32
	var kM, kN, ax, sQ, sR, sS, sT, eH, sU, kO, sV, sW, sX, kP, kQ, eI int32
	var eJ, kR, kS, sY, sZ, kT, s0, s1, S, kU, s2, s3, s4, eK, kV, kW int32
	var eL, kX, kY, s5, s6, T, ay, s7, s8, s9, ta, eM, tb, kZ, tc, td int32
	var te, k0, k1, eN, eO, k2, k3, k4, tf, tg, th, ti, tj, tk, eP, k5 int32
	var tl, tm, tn, eQ, k6, k7, k8, to, tp, eR, k9, tq, tr, ts, eS, la int32
	var lb, lc, tt, tu, eT, ld, tv, tw, tx, eU, le, lf, lg, ty, tz, eV int32
	var lh, tA, tB, tC, eW, li, lj, lk, tD, tE, eX, ll, tF, tG, tH, eY int32
	var lm, ln, lo, tI, tJ, eZ, lp, tK, tL, tM, e0, lq, lr, ls, tN, tO int32
	var e1, lt, tP, tQ, tR, e2, lu, lv, lw, tS, tT, e3, lx, tU, tV, tW int32
	var e4, ly, lz, lA, tX, tY, e5, lB, tZ, t0, t1, e6, lC, lD, lE, t2 int32
	var t3, e7, lF, t4, t5, t6, e8, lG, lH, e9, t7, t8, lI, az, t9, ua int32
	var ub, uc, N, ud, lJ, ue, uf, ug, fa, lK, lL, lM, lN, lO, uh, ui int32
	var U, fb, uj, uk, ul, lP, lQ, um, un, V, lR, uo, up, uq, lS, lT int32
	var bo, ur, us, ut, uu, uv, uw, W, fc, ux, uy, uz, lU, lV, uA, uB int32
	var X, fd, uC, uD, uE, lW, lX, uF, uG, Y, lY, uH, uI, uJ, lZ, l1 int32
	var fe, l2, uK, uL, uM, uN, ff, l3, l4, l5, fg, l6, i, bp, l7, uO int32
	var uP, uQ, l8, fh, uR, uS, uT, uU, aA, uV, uW, uX, uY, w, uZ, fi int32
	var l9, fj, ma, mb, fk, mc, u0, u1, u2, md, me, bq, u3, u4, mf, br int32
	var u5, u6, aB, u7, u8, Z, u9, mg, mh, fl, mi, mj, mk, fm, ml, va int32
	var vb, vc, mm, mn, j, n, mo, mp, vd, ve, vf, mq, mr, vg, vh, vi int32
	var ms, mt, vj, vk, vl, mu, mv, vm, vn, vo, mw, mx, vp, vq, vr, my int32
	var mz, vs, vt, vu, mA, mB, vv, vw, vx, mC, mD, vy, vz, vA, mE, mF int32
	var vB, vC, vD, fn, mG, vE, vF, vG, aC, vH, vI, vJ, vK, fo, vL, vM int32
	var mH, fp, mI, vN, mJ, aD, bs, mK, vO, vP, vQ, vR, fq, mL, mM, fr int32
	var fs, mN, mO, vS, vT, vU, mP, mQ, vV, vW, vX, vY, ft, mR, mS, bt int32
	var bu, mT, fu, fv, fw, vZ, v0, v1, mU, fx, fy, fz, v2, v3, v4, p int32
	var fA, fB, mV, mW, mX, mY, mZ, m0, v5, v6, v7, fC, m1, m2, m3, bv int32
	var q, r, m4, c, d, e, f, bw, m5, m6, x, aE, y, aF, bx, m7 int32
	var m8, by, m9, na, nb, nc, nd, ne, v8, nf, v9, wa, fD, ng, bz, wb int32
	var nh, ni, wc, wd, we, wf, wg, wh, nj, fE int32
	var wi, wj, wk, wl, wm, wn, wo, wp, wq int64
	_, _, _, _, _, _, _, _, _, _, _ = nt, qL, rf, rA, rR, r1, sU, tb, ud, uZ, vL
	z = 0
	nk = m.G0
	b = nk - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	nl = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[57])))
	if fF == z {
		goto bw
	}
	if fF == l0 {
		fE = z
		goto w
	}
	nm = m.G1
	nn = m.G6
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	m.Env.PyErr_SetString(m, no, nm+92742)
	a = m.M
	fE = -1
w:
	m.G0 = b + 272
	return fE
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fG + 1
bx:
	fH = m.G1
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[57]))) = l0
	aG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[58]))) = aG
	t = 1
	if aG == 0 {
		bv = t
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fI + 1
by:
	fJ = m.G1
	fK = m.Env.PyImport_AddModuleRef(m, fJ+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[59]))) = fK
	if fK == 0 {
		bv = t
		goto f
	}
	fL = m.G1
	fM = m.Env.PyImport_AddModuleRef(m, fL+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[60]))) = fM
	if fM == 0 {
		bv = t
		goto f
	}
	fN = 0
	bA = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[57])))
	nq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[59])))
	nr = m.Env.PyObject_SetAttrString(m, np, bA+79331, nq)
	a = m.M
	if nr < fN {
		q = fN
		r = t
		goto c
	}
	ns = m.G7
	bB = *(*int32)(unsafe.Add(a, uint32(ns)))
	if bB&-65536 == 51314688 {
		goto x
	}
	fO = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bB) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bB)>>(uint(fO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bC + 17320
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bC + 50919
	fP = b + 64
	nt = m.Env.PyOS_snprintf(m, fP, int32(200), bC+70480, b+fO)
	a = m.M
	bD = 0
	nu = m.Env.PyErr_WarnEx(m, bD, fP, int32(1))
	a = m.M
	if bD <= nu {
		goto x
	}
	fQ = 0
	c = bD
	d = 1
	e = fQ
	f = fQ
a:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bw == 0 {
		x = c
		aE = d
		y = e
		aF = f
		goto g
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < m5 {
		x = c
		aE = d
		y = e
		aF = f
		goto g
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = m6
	if m6 != 0 {
		x = c
		aE = d
		y = e
		aF = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	x = c
	aE = d
	y = e
	aF = f
g:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bx == 0 {
		goto j
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < m7 {
		goto j
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = m8
	if m8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
j:
	by = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if by == 0 {
		goto k
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < m9 {
		goto k
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = na
	if na != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	nb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nb {
		goto l
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nc
	if nc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	nd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nd {
		goto m
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ne
	if ne != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	v8 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[57])))
	if nf == 0 {
		goto bz
	}
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[58])))
	if aF^1|base.B2i32(wa == 0) != 0 {
		bz = nf
		goto bA
	}
	fD = m.G1
	Fn5018(m, fD+17315, aE, fD+1563)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[57])))
	if ng == 0 {
		goto d
	}
	bz = ng
bA:
	wb = m.G1
	*(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[57]))) = 0
	nh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nh {
		goto d
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ni
	if ni != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
d:
	wg = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[57])))
	if wh != 0 {
		goto bB
	}
	nj = -1
bC:
	fE = nj
	goto w
c:
	m4 = 0
	c = q
	d = r
	e = m4
	f = m4
	goto a
f:
	q = 0
	r = bv
	goto c
x:
	bE = 0
	nv = m.G1
	fR = m.Env.PyTuple_New(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[61]))) = fR
	if fR == bE {
		q = bE
		r = t
		goto c
	}
	bF = 0
	fS = m.G1
	fT = m.Env.PyBytes_FromStringAndSize(m, fS+99017, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[62]))) = fT
	if fT == bF {
		q = bF
		r = t
		goto c
	}
	bG = 0
	fU = m.G1
	fV = m.Env.PyUnicode_FromStringAndSize(m, fU+99017, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[63]))) = fV
	if fV == bG {
		q = bG
		r = t
		goto c
	}
	bH = 0
	l = m.Env.PyBytes_FromStringAndSize(m, bH, int32(5271))
	a = m.M
	if l == bH {
		q = bH
		r = t
		goto c
	}
	aa = l + 16
	fW = 0
	fX = fW
	bI = fW
bD:
	nw = m.G1
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(nw+311344+bI))))
	O = fX
	aH = nx | 65280
	A = bI + 1
bE:
	if aH&1 == 0 {
		goto bF
	}
	ny = m.G1
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ny+311344+A))))
	*(*uint8)(unsafe.Add(a, uint32(aa+O))) = uint8(nz)
	fY = 1
	aJ = O + fY
	aK = A + fY
bG:
	if 5271 <= uint32(aJ) {
		goto bH
	}
	if aH&512 == 0 {
		fX = aJ
		bI = aK
		goto bD
	}
	O = aJ
	aH = int32(uint32(aH) >> 1)
	A = aK
	goto bE
bH:
	if aK != 3068 {
		goto bI
	}
	bN = 0
	aL = bN
	bO = bN
	bP = bN
bJ:
	nD = m.G1
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(nD+310736+aL))))
	f2 = nE & 511
	f3 = 0
	aM = m.Env.PyUnicode_DecodeUTF8(m, aa+bO, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	if aM == f3 {
		aN = aM
		goto y
	}
	if uint32(bP) < 20 {
		aN = aM
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = nF
y:
	if aN != 0 {
		goto bK
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f4 {
		goto z
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f5
	if f5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	q = 0
	r = 1
	goto c
bF:
	fZ = A + 2
	nA = m.G1
	f0 = nA + 311344 + A
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(f0))))
	bJ = f1 & 255
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f0+1))))
	if f1 <= -1 {
		goto bL
	}
	bK = fZ
	aI = ab
	bL = bJ
A:
	bM = aI + 3
	if bM == 0 {
		goto bM
	}
	base.MemoryCopy(m, aa+O, aa+(O-(bL+aI))+-3, bM)
bM:
	aJ = bM + O
	aK = bK
	goto bG
bL:
	if !(base.I32_extend8_s(ab) < 0) {
		bK = fZ
		aI = ab & 31
		bL = ab<<2&384 + bJ
		goto A
	}
	nB = m.G1
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB+311344+A+2))))
	bK = A + 3
	aI = nC
	bL = ab<<7&16256 + bJ
	goto A
B:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = 0
	r = m3
	goto c
bI:
	v5 = m.G1
	v6 = m.G6
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	m.Env.PyErr_SetString(m, v7, v5+69012)
	a = m.M
	fC = 1
	m1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < m1 {
		q = 0
		r = fC
		goto c
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = m2
	if m2 != 0 {
		q = 0
		r = fC
		goto c
	}
	m3 = fC
	goto B
bN:
	nH = m.G1
	u = aa + f6
	f8 = m.Env.PyBytes_FromStringAndSize(m, u, int32(1002))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[64]))) = f8
	if f8 == 0 {
		goto e
	}
	nI = m.G1
	f9 = m.Env.PyBytes_FromStringAndSize(m, u+1002, int32(47))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[65]))) = f9
	if f9 == 0 {
		goto e
	}
	nJ = m.G1
	ga = m.Env.PyBytes_FromStringAndSize(m, u+1049, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[66]))) = ga
	if ga == 0 {
		goto e
	}
	nK = m.G1
	gb = m.Env.PyBytes_FromStringAndSize(m, u+1055, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[67]))) = gb
	if gb == 0 {
		goto e
	}
	nL = m.G1
	gc = m.Env.PyBytes_FromStringAndSize(m, u+1063, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[68]))) = gc
	if gc == 0 {
		goto e
	}
	nM = m.G1
	gd = m.Env.PyBytes_FromStringAndSize(m, u+1069, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[69]))) = gd
	if gd == 0 {
		goto e
	}
	nN = m.G1
	ge = m.Env.PyBytes_FromStringAndSize(m, u+1077, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[70]))) = ge
	if ge == 0 {
		goto e
	}
	nO = m.G1
	gf = m.Env.PyBytes_FromStringAndSize(m, u+1094, int32(57))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[71]))) = gf
	if gf == 0 {
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		goto C
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bQ = 136
bO:
	gi = 1
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP+919668+bQ)))
	nR = m.Env.PyObject_Hash(m, nQ)
	a = m.M
	if nR == -1 {
		bv = gi
		goto f
	}
	gj = bQ + 4
	if gj != 764 {
		bQ = gj
		goto bO
	}
	bR = 0
	nS = m.G1
	gk = m.Env.PyLong_FromLong(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[72]))) = gk
	if gk == bR {
		q = bR
		r = gi
		goto c
	}
	ac = 0
	nT = m.Env.PyErr_Occurred(m)
	a = m.M
	if nT != 0 {
		p = ac
		goto b
	}
	gl = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gl == 0 {
		goto h
	}
	nU = m.G1
	ad = m.Env.PyUnicode_FromStringAndSize(m, nU+86372, int32(9))
	a = m.M
	if ad == 0 {
		goto h
	}
	ae = m.Env.PyObject_GetItem(m, gl, ad)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gm {
		goto D
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gn
	if gn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
D:
	if ae == 0 {
		goto h
	}
	gp = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gq {
		goto E
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gr
	if gr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	if gp == -1 {
		goto h
	}
	nV = m.G1
	*(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[73]))) = gp
bP:
	nY = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = nY
	gt = 1
	af = m.Env.PyTuple_Pack(m, gt, b)
	a = m.M
	if af == 0 {
		goto bQ
	}
	gu = m.G1
	gv = Fn5009(m, 0, gu+765520, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[74]))) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gw {
		gy = gv
		goto bR
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gx
	if gx != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bS:
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[74])))
	gy = n0
bR:
	if gy != 0 {
		goto bT
	}
bQ:
	n1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n1 != 0 {
		fA = ac
		fB = gt
		goto n
	}
bT:
	n2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n2 != 0 {
		p = ac
		goto b
	}
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[75])))
	if n4 == 0 {
		goto F
	}
	gz = 0
	bS = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[57])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[76])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[77])))
	n8 = m.Env.PyObject_SetAttr(m, n5, n6, n7)
	a = m.M
	if gz <= n8 {
		goto F
	}
	gA = 1
	c = 0
	d = gA
	e = gz
	f = gA
	goto a
bK:
	nG = m.G1
	*(*int32)(unsafe.Add(a, uint32(nG+919668+aL+136))) = aN
	f6 = bO + f2
	f7 = bP + 1
	if f7 != 149 {
		aL = aL + 4
		bO = f6
		bP = f7
		goto bJ
	}
	goto bN
e:
	mV = 1
	mW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mW {
		mZ = 0
		goto bU
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mX
	mY = 0
	if mX == mY {
		m3 = mV
		goto B
	}
	mZ = mY
bU:
	m0 = 0
	c = m0
	d = mV
	e = mZ
	f = m0
	goto a
n:
	c = fA
	d = fB
	e = 0
	f = 1
	goto a
b:
	fA = p
	fB = 1
	goto n
h:
	gs = 1
	nW = m.G1
	*(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[73]))) = gs
	nX = m.Env.PyErr_Occurred(m)
	a = m.M
	if nX != 0 {
		fA = ac
		fB = gs
		goto n
	}
	goto bP
F:
	bT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bT == 0 {
		p = ac
		goto b
	}
	n9 = m.G1
	oa = m.Env.PyDict_GetItemString(m, bT, n9+17320)
	a = m.M
	if oa != 0 {
		goto bV
	}
	gB = 0
	gC = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[57])))
	oc = m.Env.PyDict_SetItemString(m, bT, gC+17320, ob)
	a = m.M
	if oc < gB {
		p = gB
		goto b
	}
bV:
	gD = 0
	od = Fn5010(m)
	a = m.M
	if od < gD {
		p = gD
		goto b
	}
	gE = 0
	oe = Fn5011(m)
	a = m.M
	if oe < gE {
		p = gE
		goto b
	}
	gF = 0
	of = Fn5012(m)
	a = m.M
	if of < gF {
		p = gF
		goto b
	}
	gG = 0
	og = Fn5013(m)
	a = m.M
	if og < gG {
		p = gG
		goto b
	}
	P = 0
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[78])))
	aO = Fn5014(m, oi, P, P, P, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	if aO == P {
		p = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	gH = 0
	v = 1
	gI = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[58])))
	ok = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[78])))
	ol = m.Env.PyDict_SetItem(m, oj, ok, aO)
	a = m.M
	if !(gH <= ol) {
		c = gH
		d = 1
		e = 0
		f = v
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gJ {
		goto G
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gK
	if gK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
G:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[79])))
	aP = Fn5014(m, on, Q, Q, Q, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	gL = 2
	if aP == 0 {
		c = Q
		d = gL
		e = 0
		f = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	gM = 0
	gN = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[58])))
	op = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[79])))
	oq = m.Env.PyDict_SetItem(m, oo, op, aP)
	a = m.M
	if !(gM <= oq) {
		c = 0
		d = gL
		e = gM
		f = v
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gO {
		goto H
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gP
	if gP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
H:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	gQ = m.G1
	wi = *(*int64)(unsafe.Add(a, uint32(gQ)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wi
	or = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[81])))
	aQ = Fn5014(m, or, b+64, 2, ag, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	ah = 3
	if aQ == 0 {
		c = ag
		d = ah
		e = 0
		f = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[82])))
	gT = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[80])))
	bW = Fn5015(m, aQ, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	if bW == 0 {
		c = ag
		d = ah
		e = 0
		f = v
		goto a
	}
	gU = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[58])))
	ou = m.Env.PyDict_SetItem(m, ot, gT, bW)
	a = m.M
	if !(gU <= ou) {
		c = gU
		d = ah
		e = 0
		f = v
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gV {
		goto I
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gW
	if gW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
I:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gX
	ov = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bY = Fn5015(m, ov, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	if bY == 0 {
		c = gX
		d = ah
		e = 0
		f = v
		goto a
	}
	bZ = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[58])))
	oy = m.Env.PyDict_SetItem(m, ox, gS, bY)
	a = m.M
	if oy < bZ {
		c = bZ
		d = ah
		e = bZ
		f = v
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gY {
		goto J
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gZ
	if gZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
J:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < g0 {
		goto K
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = g1
	if g1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
K:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	g2 = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oz
	aR = 1
	oA = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[84])))
	aS = Fn5014(m, oA, b+64, aR, b3, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	b4 = 4
	if aS == 0 {
		c = b1
		d = b4
		e = 0
		f = aR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	oB = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[83])))
	b5 = Fn5015(m, aS, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	if b5 == 0 {
		c = b1
		d = b4
		e = 0
		f = aR
		goto a
	}
	b6 = 0
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[58])))
	oE = m.Env.PyDict_SetItem(m, oD, g3, b5)
	a = m.M
	if oE < b6 {
		c = b6
		d = b4
		e = b6
		f = aR
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	g4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < g4 {
		goto L
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = g5
	if g5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
L:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < g6 {
		goto M
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = g7
	if g7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
M:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	g8 = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oF
	aT = 1
	oG = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[86])))
	aU = Fn5014(m, oG, b+64, aT, ca, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	cb = 5
	if aU == 0 {
		c = b8
		d = cb
		e = 0
		f = aT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	oH = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[85])))
	cc = Fn5015(m, aU, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	if cc == 0 {
		c = b8
		d = cb
		e = 0
		f = aT
		goto a
	}
	cd = 0
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[58])))
	oK = m.Env.PyDict_SetItem(m, oJ, g9, cc)
	a = m.M
	if oK < cd {
		c = cd
		d = cb
		e = cd
		f = aT
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ha = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ha {
		goto N
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hb
	if hb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
N:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hc = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hc {
		goto O
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hd
	if hd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
O:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ch
	he = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oL
	o = 1
	oM = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[88])))
	aV = Fn5014(m, oM, b+64, o, ch, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	ci = 6
	if aV == 0 {
		c = cf
		d = ci
		e = 0
		f = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	oN = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[87])))
	cj = Fn5015(m, aV, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	if cj == 0 {
		c = cf
		d = ci
		e = 0
		f = o
		goto a
	}
	hg = 0
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[58])))
	oQ = m.Env.PyDict_SetItem(m, oP, hf, cj)
	a = m.M
	if !(hg <= oQ) {
		c = 0
		d = ci
		e = hg
		f = o
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hh {
		goto P
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hi
	if hi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
P:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hj
	cl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hk = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hk {
		goto Q
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hl
	if hl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
Q:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	aW = m.G1
	wj = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wl
	oR = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[92])))
	cn = Fn5014(m, oR, b+64, 6, cm, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	co = 7
	if cn == 0 {
		c = hj
		d = co
		e = 0
		f = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cn
	cp = m.G1
	wm = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wo
	cq = 0
bW:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hm = *(*int32)(unsafe.Add(a, uint32(b+64+cq)))
	cr = Fn5015(m, oS, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	if cr == 0 {
		ep = co
		eq = o
		goto o
	}
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[58])))
	oV = m.Env.PyDict_SetItem(m, oU, hm, cr)
	a = m.M
	if oV < 0 {
		ep = co
		eq = o
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hn = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hn {
		goto R
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ho
	if ho != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hp = cq + 4
	if hp != 24 {
		cq = hp
		goto bW
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hq = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hq {
		goto S
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hr
	if hr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
S:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	cu = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[95])))
	aX = Fn5014(m, oY, b+64, 2, ai, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	aj = 15
	if aX != 0 {
		goto bX
	}
	c = ai
	d = aj
	e = 0
	f = o
	goto a
p:
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5022(m, ao, v2, v3, v4)
	a = m.M
	c = fx
	d = fy
	e = fz
	f = 1
	goto a
T:
	fx = bj
	fy = mU
	fz = 0
	goto p
q:
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5022(m, ap, vZ, v0, v1)
	a = m.M
	c = fu
	d = fv
	e = fw
	f = 1
	goto a
U:
	fu = E
	fv = mT
	fw = 0
	goto q
i:
	x = 0
	aE = bt
	y = bu
	aF = 1
	goto g
bY:
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	jY = 0
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r4 = m.G17
	r5 = m.Env.PyDict_SetItem(m, r3, r4, r2)
	a = m.M
	if jY <= r5 {
		goto bZ
	}
	c = 0
	d = h
	e = jY
	f = g
	goto a
o:
	jX = 0
	c = jX
	d = ep
	e = jX
	f = eq
	goto a
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[94])))
	hu = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[93])))
	cv = Fn5015(m, aX, hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	if cv == 0 {
		c = ai
		d = aj
		e = 0
		f = o
		goto a
	}
	hv = 0
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[58])))
	o1 = m.Env.PyDict_SetItem(m, o0, hu, cv)
	a = m.M
	if !(hv <= o1) {
		c = hv
		d = aj
		e = 0
		f = o
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hw = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hw {
		goto V
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hx
	if hx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
V:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hy
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cx = Fn5015(m, o2, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cx
	if cx == 0 {
		c = hy
		d = aj
		e = 0
		f = o
		goto a
	}
	cy = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[58])))
	o5 = m.Env.PyDict_SetItem(m, o4, ht, cx)
	a = m.M
	if o5 < cy {
		c = cy
		d = aj
		e = cy
		f = o
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hz = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hz {
		goto W
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = hA
	if hA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
W:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hB {
		goto X
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = hC
	if hC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
X:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	hD = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o6
	aY = 1
	o7 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[97])))
	aZ = Fn5014(m, o7, b+64, aY, cC, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	cD = 16
	if aZ == 0 {
		c = cA
		d = cD
		e = 0
		f = aY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	o8 = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[96])))
	cE = Fn5015(m, aZ, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	if cE == 0 {
		c = cA
		d = cD
		e = 0
		f = aY
		goto a
	}
	cF = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[58])))
	pb = m.Env.PyDict_SetItem(m, pa, hE, cE)
	a = m.M
	if pb < cF {
		c = cF
		d = cD
		e = cF
		f = aY
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hF = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hF {
		goto Y
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = hG
	if hG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
Y:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hH = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hH {
		goto Z
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = hI
	if hI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
Z:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cJ
	hJ = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pc
	s = 1
	pd = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[99])))
	a0 = Fn5014(m, pd, b+64, s, cJ, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	cK = 17
	if a0 == 0 {
		c = cH
		d = cK
		e = 0
		f = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	pe = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[98])))
	cL = Fn5015(m, a0, hK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	if cL == 0 {
		c = cH
		d = cK
		e = 0
		f = s
		goto a
	}
	hL = 0
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[58])))
	ph = m.Env.PyDict_SetItem(m, pg, hK, cL)
	a = m.M
	if !(hL <= ph) {
		c = 0
		d = cK
		e = hL
		f = s
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hM = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hM {
		goto aa
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = hN
	if hN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aa:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hO = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hO {
		goto ab
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = hP
	if hP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ab:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	hQ = m.G1
	wp = *(*int64)(unsafe.Add(a, uint32(hQ)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wp
	pi = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[101])))
	a1 = Fn5014(m, pi, b+64, 2, cP, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	ak = 18
	if a1 == 0 {
		c = cN
		d = ak
		e = 0
		f = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[102])))
	hT = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[100])))
	cQ = Fn5015(m, a1, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	if cQ == 0 {
		c = cN
		d = ak
		e = 0
		f = s
		goto a
	}
	hU = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[58])))
	pl = m.Env.PyDict_SetItem(m, pk, hT, cQ)
	a = m.M
	if !(hU <= pl) {
		c = hU
		d = ak
		e = 0
		f = s
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hV = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hV {
		goto ac
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = hW
	if hW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ac:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hX
	pm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cS = Fn5015(m, pm, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	if cS == 0 {
		c = hX
		d = ak
		e = 0
		f = s
		goto a
	}
	cT = 0
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[58])))
	pp = m.Env.PyDict_SetItem(m, po, hS, cS)
	a = m.M
	if pp < cT {
		c = cT
		d = ak
		e = cT
		f = s
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hY = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hY {
		goto ad
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = hZ
	if hZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ad:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h0 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < h0 {
		goto ae
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = h1
	if h1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ae:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cX
	h2 = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pq
	a2 = 1
	pr = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[104])))
	a3 = Fn5014(m, pr, b+64, a2, cX, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	cY = 19
	if a3 == 0 {
		c = cV
		d = cY
		e = 0
		f = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	ps = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[103])))
	cZ = Fn5015(m, a3, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	if cZ == 0 {
		c = cV
		d = cY
		e = 0
		f = a2
		goto a
	}
	c0 = 0
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[58])))
	pv = m.Env.PyDict_SetItem(m, pu, h3, cZ)
	a = m.M
	if pv < c0 {
		c = c0
		d = cY
		e = c0
		f = a2
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < h4 {
		goto af
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = h5
	if h5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
af:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h6 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < h6 {
		goto ag
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = h7
	if h7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ag:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c4
	h8 = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pw
	a4 = 1
	px = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[106])))
	a5 = Fn5014(m, px, b+64, a4, c4, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	c5 = 21
	if a5 == 0 {
		c = c2
		d = c5
		e = 0
		f = a4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	py = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[105])))
	c6 = Fn5015(m, a5, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c6
	if c6 == 0 {
		c = c2
		d = c5
		e = 0
		f = a4
		goto a
	}
	c7 = 0
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[58])))
	pB = m.Env.PyDict_SetItem(m, pA, h9, c6)
	a = m.M
	if pB < c7 {
		c = c7
		d = c5
		e = c7
		f = a4
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ia = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ia {
		goto ah
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ib
	if ib != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
ah:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ic = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ic {
		goto ai
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = id
	if id != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ai:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = db
	ie = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pC
	a6 = 1
	pD = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[108])))
	a7 = Fn5014(m, pD, b+64, a6, db, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	dc = 22
	if a7 == 0 {
		c = c9
		d = dc
		e = 0
		f = a6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	pE = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[107])))
	dd = Fn5015(m, a7, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd
	if dd == 0 {
		c = c9
		d = dc
		e = 0
		f = a6
		goto a
	}
	de = 0
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[58])))
	pH = m.Env.PyDict_SetItem(m, pG, ig, dd)
	a = m.M
	if pH < de {
		c = de
		d = dc
		e = de
		f = a6
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ih = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ih {
		goto aj
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ii
	if ii != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aj:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ij = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ij {
		goto ak
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ik
	if ik != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ak:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = di
	il = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pI
	a8 = 1
	pJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[110])))
	a9 = Fn5014(m, pJ, b+64, a8, di, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	dj = 23
	if a9 == 0 {
		c = dg
		d = dj
		e = 0
		f = a8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	pK = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[109])))
	dk = Fn5015(m, a9, im)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dk
	if dk == 0 {
		c = dg
		d = dj
		e = 0
		f = a8
		goto a
	}
	dl = 0
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[58])))
	pN = m.Env.PyDict_SetItem(m, pM, im, dk)
	a = m.M
	if pN < dl {
		c = dl
		d = dj
		e = dl
		f = a8
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	in = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < in {
		goto al
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = io
	if io != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
al:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ip = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ip {
		goto am
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = iq
	if iq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
am:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dp
	ir = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pO
	k = 1
	pP = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[112])))
	ba = Fn5014(m, pP, b+64, k, dp, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	dq = 24
	if ba == 0 {
		c = dn
		d = dq
		e = 0
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	pQ = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[111])))
	dr = Fn5015(m, ba, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dr
	if dr == 0 {
		c = dn
		d = dq
		e = 0
		f = k
		goto a
	}
	it = 0
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[58])))
	pT = m.Env.PyDict_SetItem(m, pS, is, dr)
	a = m.M
	if !(it <= pT) {
		c = 0
		d = dq
		e = it
		f = k
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iu = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < iu {
		goto an
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = iv
	if iv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
an:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iw = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < iw {
		goto ao
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = ix
	if ix != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
ao:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dv
	dw = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[115])))
	bb = Fn5014(m, pW, b+64, 2, dv, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	al = 25
	if bb == 0 {
		c = dt
		d = al
		e = 0
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bb
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[114])))
	iA = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[113])))
	dx = Fn5015(m, bb, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	if dx == 0 {
		c = dt
		d = al
		e = 0
		f = k
		goto a
	}
	iB = 0
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[58])))
	pZ = m.Env.PyDict_SetItem(m, pY, iA, dx)
	a = m.M
	if !(iB <= pZ) {
		c = iB
		d = al
		e = 0
		f = k
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < iC {
		goto ap
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = iD
	if iD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
ap:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iE
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dz = Fn5015(m, p0, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	if dz == 0 {
		c = iE
		d = al
		e = 0
		f = k
		goto a
	}
	iF = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[58])))
	p3 = m.Env.PyDict_SetItem(m, p2, iz, dz)
	a = m.M
	if !(iF <= p3) {
		c = 0
		d = al
		e = iF
		f = k
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iG = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < iG {
		goto aq
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = iH
	if iH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
aq:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iI = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iI {
		goto ar
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = iJ
	if iJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
ar:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	iK = m.G1
	wq = *(*int64)(unsafe.Add(a, uint32(iK)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wq
	p4 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[117])))
	bc = Fn5014(m, p4, b+64, 2, dD, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	am = 26
	if bc == 0 {
		c = dB
		d = am
		e = 0
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[118])))
	iN = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[116])))
	dE = Fn5015(m, bc, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dE
	if dE == 0 {
		c = dB
		d = am
		e = 0
		f = k
		goto a
	}
	iO = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[58])))
	p7 = m.Env.PyDict_SetItem(m, p6, iN, dE)
	a = m.M
	if !(iO <= p7) {
		c = 0
		d = am
		e = iO
		f = k
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iP = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < iP {
		goto as
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = iQ
	if iQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
as:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iR
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dG = Fn5015(m, p8, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dG
	if dG == 0 {
		c = 0
		d = am
		e = iR
		f = k
		goto a
	}
	dH = 0
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[58])))
	qb = m.Env.PyDict_SetItem(m, qa, iM, dG)
	a = m.M
	if qb < dH {
		c = dH
		d = am
		e = dH
		f = k
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iS = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < iS {
		goto at
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = iT
	if iT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
at:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iU = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iU {
		goto au
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = iV
	if iV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
au:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL
	iW = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qc
	bd = 1
	qd = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[120])))
	be = Fn5014(m, qd, b+64, bd, dL, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	dM = 27
	if be == 0 {
		c = dJ
		d = dM
		e = 0
		f = bd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = be
	qe = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[119])))
	dN = Fn5015(m, be, iX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	if dN == 0 {
		c = dJ
		d = dM
		e = 0
		f = bd
		goto a
	}
	dO = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[58])))
	qh = m.Env.PyDict_SetItem(m, qg, iX, dN)
	a = m.M
	if qh < dO {
		c = dO
		d = dM
		e = dO
		f = bd
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iY = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < iY {
		goto av
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = iZ
	if iZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
av:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i0 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < i0 {
		goto aw
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = i1
	if i1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bf = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qi
	qj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qj
	R = 1
	qk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[123])))
	ql = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[124])))
	bg = Fn5014(m, qk, b+64, 2, ql, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	an = 29
	if bg == 0 {
		c = dQ
		d = an
		e = 0
		f = R
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[122])))
	i4 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[121])))
	dS = Fn5015(m, bg, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	if dS == 0 {
		c = dQ
		d = an
		e = 0
		f = R
		goto a
	}
	i5 = 0
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[58])))
	qo = m.Env.PyDict_SetItem(m, qn, i4, dS)
	a = m.M
	if !(i5 <= qo) {
		c = 0
		d = an
		e = i5
		f = R
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i6 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < i6 {
		goto ax
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = i7
	if i7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
ax:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i8
	qp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dU = Fn5015(m, qp, i3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	if dU == 0 {
		c = 0
		d = an
		e = i8
		f = R
		goto a
	}
	dV = 0
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[58])))
	qs = m.Env.PyDict_SetItem(m, qr, i3, dU)
	a = m.M
	if qs < dV {
		c = dV
		d = an
		e = dV
		f = R
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i9 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < i9 {
		goto ay
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = ja
	if ja != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jb = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < jb {
		goto az
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = jc
	if jc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
az:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5016(m, ao, b+60, b+48, b+44)
	a = m.M
	jd = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[126])))
	dY = Fn5014(m, qu, b+64, 1, bh, bh)
	a = m.M
	if dY == bh {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dY
	qv = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[125])))
	dZ = Fn5015(m, dY, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dZ
	if dZ == 0 {
		goto r
	}
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[58])))
	qy = m.Env.PyDict_SetItem(m, qx, je, dZ)
	a = m.M
	if qy < 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jf = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < jf {
		goto aA
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = jg
	if jg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jh = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jh {
		goto aB
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = ji
	if ji != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
aB:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	qz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5007(m, qz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	qA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5007(m, qA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	qB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5007(m, qB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
b0:
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5016(m, ap, b+44, b+48, b+60)
	a = m.M
	jp = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qV
	qW = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[127])))
	jq = 0
	D = Fn5014(m, qW, b+64, 1, jq, jq)
	a = m.M
	if D != 0 {
		goto b1
	}
	qX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d6 = qX
aC:
	E = 0
	Fn5007(m, E)
	a = m.M
	Fn5007(m, E)
	a = m.M
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5007(m, q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5007(m, q7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	Fn5007(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	q8 = m.G3
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = Fn5017(m, ap, q9)
	a = m.M
	if ra != 0 {
		goto b2
	}
	mT = 45
	goto U
r:
	qC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5007(m, qC)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	qD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5007(m, qD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	qE = m.G3
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = Fn5017(m, ao, qF)
	a = m.M
	if qG == 0 {
		mU = 36
		goto T
	}
	bk = m.G1
	Fn5018(m, bk+17320, 36, bk+1563)
	a = m.M
	Fn5019(m, ao, b+56, b+52, b+40)
	a = m.M
	d2 = 39
	qH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[125])))
	qI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[128])))
	B = Fn5020(m, qH, qI)
	a = m.M
	if B == 0 {
		mU = d2
		goto T
	}
	jj = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[125])))
	qK = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[61])))
	C = Fn5021(m, qJ, qK, B)
	a = m.M
	if C == 0 {
		fx = bj
		fy = d2
		fz = B
		goto p
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	jk = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[58])))
	qN = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[125])))
	qO = m.Env.PyDict_SetItem(m, qM, qN, C)
	a = m.M
	if !(0 <= qO) {
		fx = C
		fy = d2
		fz = B
		goto p
	}
	jl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jl {
		goto aD
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jm
	if jm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aD:
	jn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jn {
		goto aE
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jo
	if jo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5007(m, qP)
	a = m.M
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d3
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5007(m, qQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d3
	qR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5007(m, qR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
	qS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	qT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5022(m, ao, qS, qT, qU)
	a = m.M
	goto b0
aF:
	d9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	if d9 != 0 {
		goto b3
	}
	bt = 53
	bu = 0
	goto i
b1:
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[125])))
	d4 = Fn5015(m, D, qZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d4
	if d4 == 0 {
		d6 = D
		goto aC
	}
	jr = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[58])))
	q1 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[129])))
	q2 = m.Env.PyDict_SetItem(m, q0, q1, d4)
	a = m.M
	if q2 < 0 {
		d6 = D
		goto aC
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	js = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < js {
		goto aG
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = jt
	if jt != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ju {
		goto aH
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jv
	if jv != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aH:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5007(m, q3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5007(m, q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5007(m, q5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	goto aF
b2:
	bm = m.G1
	Fn5018(m, bm+17320, 45, bm+1563)
	a = m.M
	Fn5019(m, ap, b+40, b+52, b+56)
	a = m.M
	d7 = 48
	rb = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[129])))
	rc = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[128])))
	F = Fn5020(m, rb, rc)
	a = m.M
	if F == 0 {
		mT = d7
		goto U
	}
	jw = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[129])))
	re = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[61])))
	G = Fn5021(m, rd, re, F)
	a = m.M
	if G == 0 {
		fu = E
		fv = d7
		fw = F
		goto q
	}
	rf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	jx = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[58])))
	rh = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[129])))
	ri = m.Env.PyDict_SetItem(m, rg, rh, G)
	a = m.M
	if !(0 <= ri) {
		fu = G
		fv = d7
		fw = F
		goto q
	}
	jy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jy {
		goto aI
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jz
	if jz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	jA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jA {
		goto aJ
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jB
	if jB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	rj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5007(m, rj)
	a = m.M
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d8
	rk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5007(m, rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	rl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5007(m, rl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d8
	rm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ro = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5022(m, ap, rm, rn, ro)
	a = m.M
	goto aF
b3:
	jC = 0
	H = 1
	bn = 53
	jD = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[130])))
	rq = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[131])))
	rr = m.Env.PyDict_SetItem(m, d9, rp, rq)
	a = m.M
	if !(jC <= rr) {
		c = 0
		d = bn
		e = jC
		f = H
		goto a
	}
	jE = m.G1
	ea = 0
	rs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rt = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[132])))
	ru = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[133])))
	rv = m.Env.PyDict_SetItem(m, rs, rt, ru)
	a = m.M
	if !(ea <= rv) {
		c = ea
		d = bn
		e = 0
		f = H
		goto a
	}
	aq = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[134])))
	rx = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[128])))
	ry = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[58])))
	rz = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[135])))
	eb = Fn5023(m, aq+765392, rw, rx, ry, rz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	if eb == 0 {
		c = ea
		d = bn
		e = 0
		f = H
		goto a
	}
	rA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eb)
	a = m.M
	rB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(rB)+76)) = ec
	jF = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jF {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = jF + 1
	ed = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jG = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < jG {
		goto s
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = jH
	if jH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
s:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	jI = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[58])))
	rD = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[134])))
	rE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rF = m.Env.PyDict_SetItem(m, rC, rD, rE)
	a = m.M
	if !(ee <= rF) {
		c = 0
		d = bn
		e = ee
		f = H
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < jJ {
		goto aK
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = jK
	if jK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
aK:
	jL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jL
	eg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eg
	eh = 59
	if eg == 0 {
		c = 0
		d = eh
		e = jL
		f = H
		goto a
	}
	jM = 0
	jN = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[136])))
	rH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[85])))
	rI = m.Env.PyDict_SetItem(m, eg, rG, rH)
	a = m.M
	if !(jM <= rI) {
		c = 0
		d = eh
		e = jM
		f = H
		goto a
	}
	jO = m.G1
	ei = 0
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rK = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[132])))
	rL = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[137])))
	rM = m.Env.PyDict_SetItem(m, rJ, rK, rL)
	a = m.M
	if rM < ei {
		c = ei
		d = eh
		e = ei
		f = H
		goto a
	}
	ar = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[138])))
	rO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[128])))
	rP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[58])))
	rQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[139])))
	ej = Fn5023(m, ar+765408, rN, rO, rP, rQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ej
	if ej == 0 {
		bt = 59
		bu = 0
		goto i
	}
	rR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ej)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(rS)+76)) = ek
	jP = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jP {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = jP + 1
	el = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jQ = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < jQ {
		goto t
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = jR
	if jR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
t:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = em
	jS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[58])))
	rU = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[138])))
	rV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rW = m.Env.PyDict_SetItem(m, rT, rU, rV)
	a = m.M
	if !(em <= rW) {
		c = em
		d = 59
		e = 0
		f = 1
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jT = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jT {
		goto aL
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = jU
	if jU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aL:
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jV
	jW = m.Env.X_PyDict_NewPresized(m, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jW
	if jW == 0 {
		bt = 85
		bu = jV
		goto i
	}
	as = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[140])))
	rY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[128])))
	rZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[58])))
	r0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[141])))
	eo = Fn5023(m, as+765424, rX, rY, rZ, r0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	g = 1
	h = 85
	if eo != 0 {
		goto bY
	}
	ep = h
	eq = g
	goto o
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jZ = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jZ {
		goto aM
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = j0
	if j0 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
aM:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j1
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[125])))
	es = Fn5024(m, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = es
	if es == 0 {
		c = j1
		d = 86
		e = 0
		f = g
		goto a
	}
	j2 = 0
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r9 = m.G15
	sa = m.Env.PyDict_SetItem(m, r8, es, r9)
	a = m.M
	if !(j2 <= sa) {
		c = 0
		d = h
		e = j2
		f = g
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j3 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < j3 {
		goto aN
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = j4
	if j4 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
aN:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j5
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[129])))
	eu = Fn5024(m, sc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu
	if eu == 0 {
		c = j5
		d = 87
		e = 0
		f = g
		goto a
	}
	j6 = 0
	sd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	se = m.G15
	sf = m.Env.PyDict_SetItem(m, sd, eu, se)
	a = m.M
	if !(j6 <= sf) {
		c = 0
		d = h
		e = j6
		f = g
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j7 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < j7 {
		goto aO
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = j8
	if j8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
aO:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[79])))
	at = Fn5024(m, sh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	if at == ew {
		goto aP
	}
	si = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[142])))
	sj = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(sj)+72))
	if ka == 0 {
		goto b4
	}
	sk = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, at, j9)
	a = m.M
	I = sk
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	if I == 0 {
		goto aP
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kb = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kb {
		goto aQ
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = kc
	if kc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aQ:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kd
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[134])))
	ey = Fn5024(m, sn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ey
	if ey != 0 {
		goto b6
	}
	c = 0
	d = 88
	e = kd
	f = g
	goto a
aP:
	c = ew
	d = 88
	e = 0
	f = g
	goto a
b4:
	sl = m.Env.PyObject_GetAttr(m, at, j9)
	a = m.M
	I = sl
	goto b5
b6:
	ke = 0
	so = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sp = m.Env.PyDict_SetItem(m, so, I, ey)
	a = m.M
	if !(ke <= sp) {
		c = 0
		d = h
		e = ke
		f = g
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kf {
		goto aR
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kg
	if kg != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aR:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kh
	ez = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ki = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ki {
		goto aS
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = kj
	if kj != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aS:
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kk
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[79])))
	au = Fn5024(m, sr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	if au == kk {
		goto aT
	}
	ss = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[79])))
	st = *(*int32)(unsafe.Add(a, uint32(au)+4))
	km = *(*int32)(unsafe.Add(a, uint32(st)+72))
	if km == 0 {
		goto b7
	}
	su = m.T0[km].(func(*base.Module, int32, int32) int32)(m, au, kl)
	a = m.M
	J = su
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	if J == 0 {
		goto aT
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kn = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < kn {
		goto aU
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ko
	if ko != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aU:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kp
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[134])))
	eB = Fn5024(m, sx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eB
	if eB != 0 {
		goto b9
	}
	c = 0
	d = 89
	e = kp
	f = g
	goto a
aT:
	c = kh
	d = 89
	e = 0
	f = g
	goto a
b7:
	sv = m.Env.PyObject_GetAttr(m, au, kl)
	a = m.M
	J = sv
	goto b8
b9:
	kq = 0
	sy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sz = m.Env.PyDict_SetItem(m, sy, J, eB)
	a = m.M
	if !(kq <= sz) {
		c = 0
		d = h
		e = kq
		f = g
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kr {
		goto aV
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ks
	if ks != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aV:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kt
	eC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ku = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < ku {
		goto aW
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = kv
	if kv != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
aW:
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kw
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[79])))
	av = Fn5024(m, sB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	if av == kw {
		goto aX
	}
	sC = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[143])))
	sD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if ky == 0 {
		goto ca
	}
	sE = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, av, kx)
	a = m.M
	K = sE
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	if K == 0 {
		goto aX
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kz = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kz {
		goto aY
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kA
	if kA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
aY:
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kB
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[134])))
	eE = Fn5024(m, sH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eE
	if eE != 0 {
		goto cc
	}
	c = 0
	d = 90
	e = kB
	f = g
	goto a
aX:
	c = kt
	d = 90
	e = 0
	f = g
	goto a
ca:
	sF = m.Env.PyObject_GetAttr(m, av, kx)
	a = m.M
	K = sF
	goto cb
cc:
	kC = 0
	sI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sJ = m.Env.PyDict_SetItem(m, sI, K, eE)
	a = m.M
	if !(kC <= sJ) {
		c = 0
		d = h
		e = kC
		f = g
		goto a
	}
	kD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kD {
		goto aZ
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kE
	if kE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aZ:
	kF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kF
	eF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kG {
		goto a0
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = kH
	if kH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
a0:
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kI
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[79])))
	aw = Fn5024(m, sL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	if aw == kI {
		goto a1
	}
	sM = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[144])))
	sN = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(sN)+72))
	if kK == 0 {
		goto cd
	}
	sO = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, aw, kJ)
	a = m.M
	L = sO
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	if L == 0 {
		goto a1
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kL = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kL {
		goto a2
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = kM
	if kM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
a2:
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kN
	ax = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[140])))
	sR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[128])))
	sS = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[58])))
	sT = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[145])))
	eH = Fn5023(m, ax+765440, sQ, sR, sS, sT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eH
	if eH != 0 {
		goto cf
	}
	c = 0
	d = 91
	e = kN
	f = g
	goto a
a1:
	c = kF
	d = 91
	e = 0
	f = g
	goto a
cd:
	sP = m.Env.PyObject_GetAttr(m, aw, kJ)
	a = m.M
	L = sP
	goto ce
cf:
	sU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
	a = m.M
	kO = 0
	sV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sX = m.Env.PyDict_SetItem(m, sV, L, sW)
	a = m.M
	if !(kO <= sX) {
		c = 0
		d = h
		e = kO
		f = g
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kP {
		goto a3
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kQ
	if kQ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a3:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kR = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kR {
		goto a4
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kS
	if kS != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[85])))
	kT = Fn5024(m, sZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kT
	if kT == 0 {
		c = eI
		d = 92
		e = 0
		f = g
		goto a
	}
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[138])))
	S = Fn5024(m, s1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	if S == 0 {
		c = eI
		d = 92
		e = 0
		f = g
		goto a
	}
	kU = 0
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s4 = m.Env.PyDict_SetItem(m, s2, s3, S)
	a = m.M
	if !(kU <= s4) {
		c = 0
		d = h
		e = kU
		f = g
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kV = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kV {
		goto a5
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kW
	if kW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
a5:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	kX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kX {
		goto a6
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kY
	if kY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a6:
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[87])))
	T = Fn5024(m, s6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	if T == 0 {
		c = eL
		d = 93
		e = 0
		f = g
		goto a
	}
	ay = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[140])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[128])))
	s9 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[58])))
	ta = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[146])))
	eM = Fn5023(m, ay+765456, s7, s8, s9, ta)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eM
	if eM == 0 {
		c = eL
		d = 93
		e = 0
		f = g
		goto a
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eM)
	a = m.M
	kZ = 0
	tc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	td = *(*int32)(unsafe.Add(a, uint32(b)+52))
	te = m.Env.PyDict_SetItem(m, tc, T, td)
	a = m.M
	if !(kZ <= te) {
		c = 0
		d = h
		e = kZ
		f = g
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < k0 {
		goto a7
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = k1
	if k1 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a7:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k2 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < k2 {
		goto a8
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = k3
	if k3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
a8:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k4
	tf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tg = m.G22
	th = m.G19
	ti = m.Env.PyDict_SetItem(m, tf, th, tg)
	a = m.M
	if !(k4 <= ti) {
		c = eN
		d = h
		e = 0
		f = g
		goto a
	}
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[82])))
	eP = Fn5024(m, tk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eP
	if eP == 0 {
		c = eN
		d = 95
		e = 0
		f = g
		goto a
	}
	k5 = 0
	tl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tm = m.G22
	tn = m.Env.PyDict_SetItem(m, tl, eP, tm)
	a = m.M
	if !(k5 <= tn) {
		c = 0
		d = h
		e = k5
		f = g
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k6 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < k6 {
		goto a9
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = k7
	if k7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
a9:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k8
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[98])))
	eR = Fn5024(m, tp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR
	if eR == 0 {
		c = k8
		d = 96
		e = 0
		f = g
		goto a
	}
	k9 = 0
	tq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tr = m.G22
	ts = m.Env.PyDict_SetItem(m, tq, eR, tr)
	a = m.M
	if !(k9 <= ts) {
		c = 0
		d = h
		e = k9
		f = g
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	la = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < la {
		goto ba
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = lb
	if lb != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ba:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lc
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[89])))
	eT = Fn5024(m, tu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT
	if eT == 0 {
		c = lc
		d = 97
		e = 0
		f = g
		goto a
	}
	ld = 0
	tv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tw = m.G15
	tx = m.Env.PyDict_SetItem(m, tv, eT, tw)
	a = m.M
	if !(ld <= tx) {
		c = 0
		d = h
		e = ld
		f = g
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	le = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < le {
		goto bb
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = lf
	if lf != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bb:
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lg
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[147])))
	eV = Fn5024(m, tz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV
	if eV == 0 {
		c = lg
		d = 98
		e = 0
		f = g
		goto a
	}
	lh = 0
	tA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tB = m.G15
	tC = m.Env.PyDict_SetItem(m, tA, eV, tB)
	a = m.M
	if !(lh <= tC) {
		c = 0
		d = h
		e = lh
		f = g
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	li = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < li {
		goto bc
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = lj
	if lj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bc:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lk
	tD = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[90])))
	eX = Fn5024(m, tE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eX
	if eX == 0 {
		c = lk
		d = 99
		e = 0
		f = g
		goto a
	}
	ll = 0
	tF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tG = m.G15
	tH = m.Env.PyDict_SetItem(m, tF, eX, tG)
	a = m.M
	if !(ll <= tH) {
		c = 0
		d = h
		e = ll
		f = g
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lm = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < lm {
		goto bd
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = ln
	if ln != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bd:
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lo
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[148])))
	eZ = Fn5024(m, tJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eZ
	if eZ == 0 {
		c = lo
		d = 100
		e = 0
		f = g
		goto a
	}
	lp = 0
	tK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tL = m.G15
	tM = m.Env.PyDict_SetItem(m, tK, eZ, tL)
	a = m.M
	if !(lp <= tM) {
		c = 0
		d = h
		e = lp
		f = g
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lq = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < lq {
		goto be
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = lr
	if lr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
be:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ls
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[91])))
	e1 = Fn5024(m, tO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e1
	if e1 == 0 {
		c = ls
		d = 101
		e = 0
		f = g
		goto a
	}
	lt = 0
	tP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tQ = m.G15
	tR = m.Env.PyDict_SetItem(m, tP, e1, tQ)
	a = m.M
	if !(lt <= tR) {
		c = 0
		d = h
		e = lt
		f = g
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lu = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lu {
		goto bf
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = lv
	if lv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
bf:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lw
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[149])))
	e3 = Fn5024(m, tT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	if e3 == 0 {
		c = lw
		d = 102
		e = 0
		f = g
		goto a
	}
	lx = 0
	tU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tV = m.G15
	tW = m.Env.PyDict_SetItem(m, tU, e3, tV)
	a = m.M
	if !(lx <= tW) {
		c = 0
		d = h
		e = lx
		f = g
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ly = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ly {
		goto bg
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = lz
	if lz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bg:
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lA
	tX = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[114])))
	e5 = Fn5024(m, tY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e5
	if e5 == 0 {
		c = lA
		d = 103
		e = 0
		f = g
		goto a
	}
	lB = 0
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t0 = m.G15
	t1 = m.Env.PyDict_SetItem(m, tZ, e5, t0)
	a = m.M
	if !(lB <= t1) {
		c = 0
		d = h
		e = lB
		f = g
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lC = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lC {
		goto bh
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lD
	if lD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bh:
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lE
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[93])))
	e7 = Fn5024(m, t3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	if e7 == 0 {
		c = lE
		d = 104
		e = 0
		f = g
		goto a
	}
	lF = 0
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t5 = m.G15
	t6 = m.Env.PyDict_SetItem(m, t4, e7, t5)
	a = m.M
	if !(lF <= t6) {
		c = 0
		d = h
		e = lF
		f = g
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lG = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < lG {
		goto bi
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = lH
	if lH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bi:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e9
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[96])))
	lI = Fn5024(m, t8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lI
	if lI == 0 {
		c = e9
		d = 105
		e = 0
		f = g
		goto a
	}
	az = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[140])))
	ua = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[128])))
	ub = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[58])))
	uc = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[150])))
	N = Fn5023(m, az+765472, t9, ua, ub, uc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	if N == 0 {
		c = e9
		d = 105
		e = 0
		f = g
		goto a
	}
	ud = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	lJ = 0
	ue = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ug = m.Env.PyDict_SetItem(m, ue, uf, N)
	a = m.M
	if !(lJ <= ug) {
		c = 0
		d = h
		e = lJ
		f = g
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lK = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lK {
		goto bj
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = lL
	if lL != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bj:
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lN {
		goto bk
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lO
	if lO != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bk:
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[116])))
	U = Fn5024(m, ui)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	if U == 0 {
		c = lM
		d = 106
		e = 0
		f = g
		goto a
	}
	fb = 0
	uj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uk = m.G15
	ul = m.Env.PyDict_SetItem(m, uj, U, uk)
	a = m.M
	if !(fb <= ul) {
		c = fb
		d = h
		e = 0
		f = g
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lP {
		goto bl
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lQ
	if lQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bl:
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[118])))
	V = Fn5024(m, un)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	if V == 0 {
		c = fb
		d = 107
		e = 0
		f = g
		goto a
	}
	lR = 0
	uo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	up = m.G15
	uq = m.Env.PyDict_SetItem(m, uo, V, up)
	a = m.M
	if !(lR <= uq) {
		c = 0
		d = h
		e = lR
		f = g
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lS {
		goto bm
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lT
	if lT != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bm:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	ur = *(*int32)(unsafe.Add(a, uint32(b)+56))
	us = m.G22
	ut = m.G24
	uu = m.Env.PyDict_SetItem(m, ur, ut, us)
	a = m.M
	if !(bo <= uu) {
		c = bo
		d = h
		e = 0
		f = g
		goto a
	}
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[103])))
	W = Fn5024(m, uw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	if W == 0 {
		c = bo
		d = 109
		e = 0
		f = g
		goto a
	}
	fc = 0
	ux = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uy = m.G15
	uz = m.Env.PyDict_SetItem(m, ux, W, uy)
	a = m.M
	if !(fc <= uz) {
		c = fc
		d = h
		e = 0
		f = g
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lU {
		goto bn
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lV
	if lV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bn:
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[121])))
	X = Fn5024(m, uB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	if X == 0 {
		c = fc
		d = 110
		e = 0
		f = g
		goto a
	}
	fd = 0
	uC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uD = m.G15
	uE = m.Env.PyDict_SetItem(m, uC, X, uD)
	a = m.M
	if !(fd <= uE) {
		c = fd
		d = h
		e = 0
		f = g
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lW {
		goto bo
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lX
	if lX != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bo:
	uF = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[113])))
	Y = Fn5024(m, uG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	if Y == 0 {
		c = fd
		d = 111
		e = 0
		f = g
		goto a
	}
	lY = 0
	uH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uI = m.G15
	uJ = m.Env.PyDict_SetItem(m, uH, Y, uI)
	a = m.M
	if !(lY <= uJ) {
		c = 0
		d = h
		e = lY
		f = g
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lZ {
		goto bp
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = l1
	if l1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bp:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fe
	l2 = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58])))
	uL = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[151])))
	uM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uN = m.Env.PyDict_SetItem(m, uK, uL, uM)
	a = m.M
	if !(fe <= uN) {
		c = fe
		d = 84
		e = 0
		f = g
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l3 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < l3 {
		goto bq
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = l4
	if l4 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
bq:
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	fg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fg
	if fg == 0 {
		bt = 115
		bu = l5
		goto i
	}
	l6 = 0
	i = 1
	bp = 115
	l7 = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[152])))
	uP = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[153])))
	uQ = m.Env.PyDict_SetItem(m, fg, uO, uP)
	a = m.M
	if !(l6 <= uQ) {
		c = 0
		d = bp
		e = l6
		f = i
		goto a
	}
	l8 = m.G1
	fh = 0
	uR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uS = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[132])))
	uT = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[154])))
	uU = m.Env.PyDict_SetItem(m, uR, uS, uT)
	a = m.M
	if !(fh <= uU) {
		c = fh
		d = bp
		e = 0
		f = i
		goto a
	}
	aA = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[155])))
	uW = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[128])))
	uX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[58])))
	uY = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[156])))
	w = Fn5023(m, aA+765488, uV, uW, uX, uY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	if w == 0 {
		c = fh
		d = bp
		e = 0
		f = i
		goto a
	}
	uZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = fi
	l9 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < l9 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = l9 + 1
	fj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ma = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < ma {
		goto u
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = mb
	if mb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
u:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fk
	mc = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[58])))
	u1 = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[155])))
	u2 = m.Env.PyDict_SetItem(m, u0, u1, w)
	a = m.M
	if !(fk <= u2) {
		c = 0
		d = bp
		e = fk
		f = i
		goto a
	}
	md = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < md {
		goto br
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = me
	if me != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
br:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[155])))
	mf = Fn5024(m, u4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mf
	br = 126
	if mf == 0 {
		c = bq
		d = br
		e = 0
		f = i
		goto a
	}
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[151])))
	aB = Fn5024(m, u6)
	a = m.M
	if aB == 0 {
		c = bq
		d = br
		e = 0
		f = i
		goto a
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z = Fn5025(m, u8, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5007(m, u9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mg {
		goto bs
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mh
	if mh != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bs:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mi = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mi {
		goto bt
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = mj
	if mj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bt:
	mk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mk
	if Z == 0 {
		c = 0
		d = br
		e = mk
		f = i
		goto a
	}
	fm = 0
	ml = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[58])))
	vb = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[157])))
	vc = m.Env.PyDict_SetItem(m, va, vb, Z)
	a = m.M
	if !(fm <= vc) {
		c = fm
		d = br
		e = 0
		f = i
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mm {
		goto bu
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mn
	if mn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bu:
	j = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	n = 129
	if j == 0 {
		c = fm
		d = n
		e = 0
		f = i
		goto a
	}
	mo = 0
	mp = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[158])))
	ve = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[159])))
	vf = m.Env.PyDict_SetItem(m, j, vd, ve)
	a = m.M
	if !(mo <= vf) {
		c = 0
		d = n
		e = mo
		f = i
		goto a
	}
	mq = 0
	mr = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[160])))
	vh = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[161])))
	vi = m.Env.PyDict_SetItem(m, j, vg, vh)
	a = m.M
	if !(mq <= vi) {
		c = 0
		d = n
		e = mq
		f = i
		goto a
	}
	ms = 0
	mt = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[162])))
	vk = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[163])))
	vl = m.Env.PyDict_SetItem(m, j, vj, vk)
	a = m.M
	if !(ms <= vl) {
		c = 0
		d = n
		e = ms
		f = i
		goto a
	}
	mu = 0
	mv = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[164])))
	vn = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[165])))
	vo = m.Env.PyDict_SetItem(m, j, vm, vn)
	a = m.M
	if !(mu <= vo) {
		c = 0
		d = n
		e = mu
		f = i
		goto a
	}
	mw = 0
	mx = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[166])))
	vq = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[167])))
	vr = m.Env.PyDict_SetItem(m, j, vp, vq)
	a = m.M
	if !(mw <= vr) {
		c = 0
		d = n
		e = mw
		f = i
		goto a
	}
	my = 0
	mz = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[168])))
	vt = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[169])))
	vu = m.Env.PyDict_SetItem(m, j, vs, vt)
	a = m.M
	if !(my <= vu) {
		c = 0
		d = n
		e = my
		f = i
		goto a
	}
	mA = 0
	mB = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[170])))
	vw = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[171])))
	vx = m.Env.PyDict_SetItem(m, j, vv, vw)
	a = m.M
	if !(mA <= vx) {
		c = 0
		d = n
		e = mA
		f = i
		goto a
	}
	mC = 0
	mD = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[172])))
	vz = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[173])))
	vA = m.Env.PyDict_SetItem(m, j, vy, vz)
	a = m.M
	if !(mC <= vA) {
		c = 0
		d = n
		e = mC
		f = i
		goto a
	}
	mE = 0
	mF = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[174])))
	vC = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[175])))
	vD = m.Env.PyDict_SetItem(m, j, vB, vC)
	a = m.M
	if !(mE <= vD) {
		c = 0
		d = n
		e = mE
		f = i
		goto a
	}
	fn = 0
	mG = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[132])))
	vF = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[102])))
	vG = m.Env.PyDict_SetItem(m, j, vE, vF)
	a = m.M
	if !(fn <= vG) {
		c = fn
		d = n
		e = 0
		f = i
		goto a
	}
	aC = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[176])))
	vI = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[128])))
	vJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[58])))
	vK = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[177])))
	fo = Fn5023(m, aC+765504, vH, vI, vJ, vK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo
	if fo == 0 {
		c = fn
		d = n
		e = 0
		f = i
		goto a
	}
	vL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	vM = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fp = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(mH)+64)) = fp
	mI = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mI {
		mJ = mH
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = mI + 1
	vN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mJ = vN
cg:
	*(*int32)(unsafe.Add(a, uint32(mJ)+76)) = j
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD + 1
	if aD == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bs
	mK = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[58])))
	vP = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[176])))
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vR = m.Env.PyDict_SetItem(m, vO, vP, vQ)
	a = m.M
	if vR < bs {
		c = bs
		d = n
		e = bs
		f = i
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mL = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < mL {
		goto bv
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = mM
	if mM != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bv:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fr
	fs = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fs
	if fs == fr {
		p = fr
		goto b
	}
	mN = 0
	mO = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[179])))
	vT = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[180])))
	vU = m.Env.PyDict_SetItem(m, fs, vS, vT)
	a = m.M
	if vU < mN {
		p = mN
		goto b
	}
	mP = 0
	mQ = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[58])))
	vW = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[181])))
	vX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vY = m.Env.PyDict_SetItem(m, vV, vW, vX)
	a = m.M
	if vY < mP {
		p = mP
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mR = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mR {
		goto d
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = mS
	if mS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
	goto d
bz:
	wc = m.Env.PyErr_Occurred(m)
	a = m.M
	if wc != 0 {
		goto d
	}
	wd = m.G1
	we = m.G3
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	m.Env.PyErr_SetString(m, wf, wd+17315)
	a = m.M
	goto d
bB:
	nj = 0
	goto bC
}
func Fn5099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var j, p7, b, g6, g7, g8, p8, p9, qa, qb, g9, ha, hb, dw, hc, bv int32
	var hd, qc, bw, he, hf, qd, qe, c, b0, hg, qf, qg, qh, qi, hh, hi int32
	var hj, hk, hl, qj, hm, hn, dx, ho, hp, hq, hr, qk, ql, qm, qn, R int32
	var hs, qo, qp, dy, dz, ht, hu, dA, dB, hv, hw, b1, b2, qq, b3, qr int32
	var b4, hx, hy, hz, hA, hB, hC, hD, hE, qs, hF, qt, qu, qv, qw, dC int32
	var qx, qy, hG, hH, qz, dD, aq, hI, qA, hJ, hK, hL, qB, qC, dE, dF int32
	var hM, hN, qD, ar, bc, hO, b5, hP, hQ, qE, dG, as, at, G, qF, qG int32
	var qH, au, hR, hS, hT, J, hU, hV, k, qI, hW, qJ, qK, dH, dI, hX int32
	var hY, dJ, dK, dL, hZ, h0, b6, b7, qL, qM, qN, b8, h1, h2, h3, dM int32
	var h4, h5, b9, ca, dN, h6, h7, dO, h8, h9, f, g, ia, ib, qO, qP int32
	var qQ, qR, qS, dP, ic, id, d, ie, ig, qT, qU, qV, qW, qX, dQ, ih int32
	var ii, ij, e, ik, qY, dR, qZ, bx, il, im, q0, q1, q2, in, dS, io int32
	var ip, dT, iq, ir, is, it, iu, q3, by, iv, q4, iw, q5, q6, q7, cb int32
	var ix, iy, dU, iz, iA, bz, iB, dV, iC, q8, dW, q9, bA, iD, iE, ra int32
	var rb, rc, iF, dX, iG, iH, iI, rd, dY, re, bB, iJ, iK, rf, rg, rh int32
	var iL, dZ, iM, cc, ri, iN, rj, iO, rk, rl, d0, d1, d2, iP, iQ, d3 int32
	var rm, rn, d4, d5, iR, iS, d6, d7, d8, iT, iU, cd, ce, ro, rp, rq int32
	var cf, iV, iW, iX, d9, iY, iZ, i0, av, rr, rs, rt, ru, i1, i2, rv int32
	var cg, i3, i4, i5, rw, rx, ry, rz, ea, rA, rB, i6, i7, rC, eb, rD int32
	var bC, i8, i9, rE, rF, rG, ja, ec, jb, jc, rH, ed, rI, bD, jd, je int32
	var rJ, rK, rL, jf, ee, jg, jh, ji, ef, jj, jk, ch, rM, jl, rN, jm int32
	var rO, rP, ci, jn, rQ, rR, eg, jo, jp, eh, jq, jr, js, rS, rT, jt int32
	var ei, rU, ej, ju, rV, rW, bE, ek, jv, rX, rY, rZ, jw, r0, el, jx int32
	var jy, em, r1, r2, en, jz, jA, eo, jB, jC, cj, jD, jE, jF, bd, jG int32
	var jH, jI, jJ, r3, r4, H, jK, jL, ck, r5, r6, r7, r8, jM, jN, ep int32
	var jO, jP, bF, aw, r9, eq, jQ, jR, er, jS, jT, sa, jU, jV, ax, sb int32
	var es, jW, et, jX, jY, sc, jZ, j0, ab, eu, sd, j1, se, sf, sg, sh int32
	var si, j2, j3, j4, sj, j5, be, j6, j7, j8, j9, ka, kb, S, Z, cl int32
	var cm, bf, sk, sl, sm, T, kc, cn, kd, ke, kf, sn, so, kg, sp, kh int32
	var ki, sq, co, sr, ss, st, ay, su, sv, sw, sx, kj, kk, sy, cp, kl int32
	var km, kn, ko, sz, kp, kq, sA, bg, kr, ks, kt, ev, sB, sC, bG, sD int32
	var sE, ew, ex, ku, kv, ey, ez, eA, kw, kx, cq, cr, sF, sG, ac, ky int32
	var sH, sI, sJ, kz, kA, eB, kB, kC, cs, kD, ct, sK, sL, aa, sM, sN int32
	var eC, bh, kE, kF, eD, eE, kG, kH, az, cu, cv, sO, sP, bH, kI, sQ int32
	var kJ, sR, sS, eF, kK, kL, kM, kN, cw, bI, eG, sT, cx, cy, sU, eH int32
	var kO, kP, kQ, kR, sV, sW, kS, eI, kT, sX, sY, kU, eJ, sZ, s0, s1 int32
	var s2, kV, s3, s4, s5, s6, s7, s8, s9, ta, tb, eK, kW, kX, eL, kY int32
	var kZ, tc, td, eM, k0, eN, k1, k2, eO, k3, k4, k5, U, k6, te, tf int32
	var k7, k8, eP, k9, tg, la, eQ, th, cz, cA, bJ, ti, tj, lb, cB, tk int32
	var eR, lc, eS, ld, le, eT, cC, tl, eU, eV, lf, tm, tn, to, eW, eX int32
	var lg, lh, li, lj, eY, cD, tp, tq, bK, tr, ts, eZ, bL, lk, ll, e0 int32
	var e1, e2, lm, ln, bi, cE, cF, tt, aA, lo, tu, tv, lp, lq, e3, lr int32
	var ls, lt, lu, lv, lw, tw, e4, lx, ly, lz, bM, lA, tx, lB, e5, lC int32
	var lD, cG, cH, ty, tz, e6, e7, tA, lE, e8, lF, lG, e9, tB, tC, fa int32
	var fb, lH, lI, fc, fd, fe, lJ, lK, cI, cJ, tD, tE, tF, tG, ff, lL int32
	var lM, fg, lN, lO, lP, tH, tI, cK, fh, tJ, lQ, tK, tL, tM, tN, tO int32
	var lR, fi, lS, lT, lU, cL, tP, tQ, tR, ad, ae, N, tS, tT, tU, V int32
	var I, bN, tV, lV, tW, tX, fj, fk, lW, lX, fl, fm, fn, lY, lZ, cM int32
	var cN, tY, tZ, t0, t1, l9, fo, ma, mb, mc, fp, md, fq, me, mf, mg int32
	var fr, mh, mi, cO, t2, t3, bO, fs, t4, t5, ft, fu, mj, mk, fv, fw int32
	var fx, ml, mm, cP, cQ, t6, t7, t8, t9, mn, fy, mo, mp, mq, aB, ua int32
	var ub, uc, ud, mr, ms, ue, cR, mt, mu, mv, cS, mw, uf, ug, mx, fz int32
	var uh, bP, my, ui, uj, uk, fA, bQ, cT, ul, um, un, mz, bR, uo, up int32
	var uq, ur, bj, us, ut, uu, uv, uw, ux, mA, mB, fB, mC, uy, O, aC int32
	var uz, cU, fC, uA, uB, uC, uD, mD, fD, uE, uF, uG, mE, mF, fE, mG int32
	var uH, bk, mH, mI, uI, mJ, cV, uJ, uK, bS, mK, mL, bl, fF, cW, mM int32
	var mN, uL, uM, uN, uO, uP, uQ, bm, mO, mP, uR, uS, uT, fG, fH, cX int32
	var K, uU, uV, uW, uX, uY, uZ, u0, u1, u2, mQ, mR, u3, u4, u5, cY int32
	var u6, u7, u8, mS, mT, u9, fI, va, vb, vc, vd, ve, fJ, cZ, fK, vf int32
	var vg, bT, vh, vi, fL, fM, mU, mV, fN, fO, fP, mW, mX, c0, c1, vj int32
	var vk, af, mY, vl, fQ, vm, mZ, m0, fR, m1, m2, m3, m4, c2, m5, vn int32
	var vo, vp, m6, m7, m8, bn, fS, m9, na, fT, vq, vr, fU, fV, nb, nc int32
	var fW, fX, fY, nd, ne, c3, c4, vs, vt, vu, vv, nf, ng, nh, fZ, ni int32
	var nj, nk, nl, nm, f0, nn, no, np, ag, ah, f1, nq, nr, ns, nt, nu int32
	var f2, c5, bo, nv, nw, nx, ny, nz, nA, nB, nC, nD, f3, f4, nE, nF int32
	var nG, nH, nI, f5, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, W, c6, c7 int32
	var c8, X, P, bp, bq, nS, f6, c9, vw, nT, vx, nU, vy, vz, f7, nV int32
	var f8, nW, nX, f9, vA, vB, ga, gb, nY, nZ, gc, gd, ge, n0, n1, da int32
	var db, vC, vD, vE, dc, n2, n3, n4, gf, n5, n6, n7, br, gg, n8, vF int32
	var gh, vG, bU, n9, oa, vH, vI, vJ, ob, gi, dd, vK, vL, gj, gk, oc int32
	var od, gl, gm, gn, oe, of, de, df, vM, vN, bV, og, vO, oh, vP, vQ int32
	var dg, oi, oj, gp, ok, ol, gq, om, on, oo, op, oq, h, i, or, os int32
	var ot, gr, gs, gt, dh, vR, vS, gu, gv, ou, ov, gw, gx, gy, ow, ox int32
	var di, dj, vT, vU, bW, oy, vV, oz, vW, vX, dk, oA, oB, gz, oC, oD int32
	var gA, oE, oF, oG, oH, oI, oJ, gB, oK, Q, gC, gD, gE, gF, Y, dl int32
	var dm, dn, bX, do, dp, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV int32
	var oW, oX, oY, oZ, o0, o1, o2, o3, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, aD, gR, gS, gT, gU, gV, gW, ai, aj, ak, al, am, an int32
	var ao, o4, o5, o6, o7, o8, o9, pa, pb, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, pc, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, bs int32
	var bt, bu, pd, pe, pf, pg, ph, pi, L, pj, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, dq, pk int32
	var pl, dr, pm, pn, ds, po, pp, dt, pq, pr, du, ps, pt, dv, pu, pv int32
	var pw, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH int32
	var pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX int32
	var pY, pZ, p0, bY, ba, bb, bZ, ap, p1, p2, p3, p4, p5, p6 int32
	_, _, _ = qv, sg, tM
	j = 0
	p7 = m.G0
	b = p7 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g6 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g6 + 1
ci:
	g7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g7 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g7 + 1
cj:
	g8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < g8 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = g8 + 1
ck:
	p8 = m.G33
	if l7 == p8 {
		goto ar
	}
	p9 = m.G34
	if l7 == p9 {
		goto ar
	}
	qa = m.G5
	if l7 != qa {
		goto cl
	}
ar:
	qb = m.G33
	hb = base.B2i32(l7 == qb)
cm:
	if hb == 0 {
		goto cn
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l7)))
	if dw <= 1073741823 {
		goto co
	}
	c = l7
	b0 = dw
as:
	if 1073741823 < b0 {
		goto at
	}
	hg = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = hg
	if hg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	qf = m.G33
	if c == qf {
		goto au
	}
	qg = m.G34
	if c == qg {
		goto au
	}
	qh = m.G5
	if c != qh {
		goto cp
	}
au:
	qi = m.G33
	hj = base.B2i32(c == qi)
cq:
	if hj != 0 {
		goto cr
	}
	hk = 0
	f = hk
	g = hk
cs:
	ia = m.G5
	if l1 == ia {
		d = ia
		goto j
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qO = m.G24
	if ib != qO {
		goto ct
	}
	d = l1
j:
	ie = m.G5
	if l2 == ie {
		e = ie
		goto k
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qT = m.G24
	if ig != qT {
		goto cu
	}
	e = l2
k:
	ik = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[58])))
	dR = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[111])))
	qZ = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, qY, dR, qZ)
	a = m.M
	if bx == 0 {
		goto cv
	}
	il = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < il {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = il + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	io = bx
cx:
	ip = m.Env.PyObject_IsInstance(m, l0, io)
	a = m.M
	if ip == -1 {
		goto av
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	iq = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iq {
		goto aw
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = ir
	if ir != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
aw:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = is
	if ip == is {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l0
	it = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < it {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = it + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	iu = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q3
	by = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	if by == 0 {
		goto cA
	}
	iv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iv {
		iw = by
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = iv + 1
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iw = q4
cB:
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[184])))
	q7 = m.Env.PyObject_VectorcallMethod(m, q6, b+48, int32(-2147483647), iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q7
	cb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cb == 0 {
		goto r
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ix {
		goto r
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iy
	if iy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iz = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iz {
		goto ax
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = iA
	if iA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bz != 0 {
		goto cC
	}
cA:
	gR = d
	gS = e
	gT = 0
	gU = 244
	gV = f
	gW = g
ay:
	ai = gR
	aj = gS
	ak = gT
	al = gU
	am = gV
	an = 0
	ao = gW
c:
	o4 = ai
	o5 = aj
	o6 = ak
	o7 = al
	o8 = am
	o9 = 0
	pa = an
	pb = ao
cD:
	gX = o4
	gY = o5
	gZ = o6
	g0 = o7
	g1 = o8
	g2 = o9
	g3 = pa
	g4 = pb
	g5 = 0
az:
	pc = 0
	aE = gX
	aF = gY
	aG = gZ
	aH = g0
	aI = g1
	aJ = g2
	aK = g3
	aL = g4
	aM = g5
	aN = pc
	aO = pc
f:
	aP = 0
	n = aE
	o = aF
	p = c
	q = aG
	r = aH
	s = aI
	t = aJ
	u = aK
	v = aL
	w = aM
	x = aN
	y = aO
	z = aP
	A = aP
	B = aP
	C = aP
	D = aP
	E = aP
	F = aP
b:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dq == 0 {
		goto s
	}
	pk = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < pk {
		goto s
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = pl
	if pl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
s:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dr == 0 {
		goto t
	}
	pm = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < pm {
		goto t
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = pn
	if pn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
t:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ds == 0 {
		goto u
	}
	po = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < po {
		goto u
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = pp
	if pp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
u:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dt == 0 {
		goto v
	}
	pq = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < pq {
		goto v
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = pr
	if pr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
v:
	du = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if du == 0 {
		goto w
	}
	ps = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < ps {
		goto w
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = pt
	if pt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
w:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dv == 0 {
		goto x
	}
	pu = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pu {
		goto x
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = pv
	if pv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
x:
	pw = m.G1
	Fn5018(m, pw+39584, r, pw+1563)
	a = m.M
	aQ = 0
	aR = n
	aS = o
	aT = b
	aU = p
	aV = q
	aW = s
	aX = t
	aY = u
	aZ = v
	a0 = w
	a1 = x
	a2 = y
	a3 = z
	a4 = A
	a5 = B
	a6 = C
	a7 = D
	a8 = E
	a9 = F
y:
	if aZ == 0 {
		goto z
	}
	px = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < px {
		goto z
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = py
	if py != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
z:
	if aW == 0 {
		goto A
	}
	pz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < pz {
		goto A
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = pA
	if pA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
A:
	if a9 == 0 {
		goto B
	}
	pB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pB {
		goto B
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pC
	if pC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
B:
	if a8 == 0 {
		goto C
	}
	pD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pD {
		goto C
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pE
	if pE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
C:
	if a7 == 0 {
		goto D
	}
	pF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < pF {
		goto D
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = pG
	if pG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
D:
	if a6 == 0 {
		goto E
	}
	pH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pH {
		goto E
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pI
	if pI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
E:
	if a5 == 0 {
		goto F
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pJ {
		goto F
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pK
	if pK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	if a4 == 0 {
		goto G
	}
	pL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pL {
		goto G
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pM
	if pM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
G:
	if a3 == 0 {
		goto H
	}
	pN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < pN {
		goto H
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = pO
	if pO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
H:
	if a2 == 0 {
		goto I
	}
	pP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < pP {
		goto I
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = pQ
	if pQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	if a1 == 0 {
		goto J
	}
	pR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pR {
		goto J
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = pS
	if pS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
J:
	if a0 == 0 {
		goto K
	}
	pT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pT {
		goto K
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pU
	if pU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
K:
	if aX == 0 {
		goto L
	}
	pV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < pV {
		goto L
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = pW
	if pW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
L:
	if aY == 0 {
		goto M
	}
	pX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pX {
		goto M
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pY
	if pY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
M:
	if aV == 0 {
		bY = aQ
		ba = aR
		bb = aS
		bZ = aT
		ap = aU
		goto l
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < pZ {
		bY = aQ
		ba = aR
		bb = aS
		bZ = aT
		ap = aU
		goto l
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = p0
	if p0 != 0 {
		bY = aQ
		ba = aR
		bb = aS
		bZ = aT
		ap = aU
		goto l
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	bY = aQ
	ba = aR
	bb = aS
	bZ = aT
	ap = aU
l:
	p1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < p1 {
		goto aA
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = p2
	if p2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aA:
	p3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < p3 {
		goto aB
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = p4
	if p4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aB:
	if ap == 0 {
		goto N
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < p5 {
		goto N
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = p6
	if p6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	m.G0 = bZ + 176
	return bY
aC:
	l = 0
	n = l1
	o = l2
	p = l7
	q = pj
	r = 231
	s = l
	t = l
	u = l
	v = l
	w = l
	x = l
	y = l
	z = l
	A = l
	B = l
	C = l
	D = l
	E = l
	F = l
	goto b
cl:
	g9 = 0
	ha = m.Env.PyObject_IsTrue(m, l7)
	a = m.M
	if ha < g9 {
		pj = g9
		goto aC
	}
	hb = ha
	goto cm
cn:
	bv = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	if bv != 0 {
		goto cE
	}
	pj = 0
	goto aC
co:
	hc = dw + 1
	*(*int32)(unsafe.Add(a, uint32(l7))) = hc
	c = l7
	b0 = hc
	goto as
cE:
	hd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hd {
		bw = bv
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = hd + 1
	qc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bw = qc
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bw
	he = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < he {
		goto aD
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hf
	if hf != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	qd = *(*int32)(unsafe.Add(a, uint32(l7)))
	qe = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c = qe
	b0 = qd
	goto as
aE:
	L = 0
	n = l1
	o = l2
	p = pe
	q = pf
	r = pg
	s = L
	t = ph
	u = pi
	v = L
	w = L
	x = L
	y = L
	z = L
	A = L
	B = L
	C = L
	D = L
	E = L
	F = L
	goto b
g:
	pd = 0
	pe = bs
	pf = bt
	pg = bu
	ph = pd
	pi = pd
	goto aE
cp:
	hh = 0
	hi = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if hh <= hi {
		hj = hi
		goto cq
	}
	bs = c
	bt = hh
	bu = 232
	goto g
O:
	aD = 0
	aQ = gG
	aR = gH
	aS = gI
	aT = b
	aU = c
	aV = gJ
	aW = gK
	aX = gL
	aY = gM
	aZ = gN
	a0 = gO
	a1 = gP
	a2 = gQ
	a3 = aD
	a4 = aD
	a5 = aD
	a6 = aD
	a7 = aD
	a8 = aD
	a9 = aD
	goto y
aF:
	o3 = 0
	gG = oU
	gH = oV
	gI = oW
	gJ = oX
	gK = oY
	gL = oZ
	gM = o0
	gN = o1
	gO = o2
	gP = o3
	gQ = o3
	goto O
aG:
	oU = oM
	oV = oN
	oW = oO
	oX = oP
	oY = oQ
	oZ = oR
	o0 = oS
	o1 = oT
	o2 = 0
	goto aF
m:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bX
	oL = 0
	oM = dl
	oN = dm
	oO = dn
	oP = bX
	oQ = do
	oR = oL
	oS = oL
	oT = dp
	goto aG
cr:
	hl = 0
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hm = m.Env.PySequence_Contains(m, c, qj)
	a = m.M
	if !(hl <= hm) {
		bs = c
		bt = hl
		bu = 233
		goto g
	}
	if hm != 1 {
		goto cG
	}
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hn
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+52))
	hq = *(*int32)(unsafe.Add(a, uint32(ho)+56))
	if hq == hn {
		goto aH
	}
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	if hr == 0 {
		goto aH
	}
	qk = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, c, dx)
	a = m.M
	R = qk
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = R
	hs = 234
	if R != 0 {
		goto cH
	}
	bs = c
	bt = 0
	bu = hs
	goto g
cG:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hE
	qs = m.G5
	if c != qs {
		goto cI
	}
	hF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hF + 19215
	qt = m.G4
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = m.Env.PyErr_Format(m, qu, hF+98657, b+32)
	a = m.M
	qw = m.G5
	bs = qw
	bt = hE
	bu = 236
	goto g
aH:
	if hp == 0 {
		goto cJ
	}
	ql = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	if ql != 0 {
		qm = Fn5088(m, c, dx)
		a = m.M
		R = qm
		goto aI
	}
cJ:
	qn = Fn5089(m, c, dx)
	a = m.M
	R = qn
	goto aI
cH:
	qo = *(*int32)(unsafe.Add(a, uint32(R)+4))
	qp = m.G32
	if qo == qp {
		goto cK
	}
	b1 = b + 52
	b2 = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	qq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qq
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	qr = Fn5025(m, b3, b1, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qr
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b4 == 0 {
		goto Q
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hx {
		goto Q
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hy
	if hy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
Q:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hA {
		goto aJ
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hB
	if hB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if hC != 0 {
		goto cL
	}
	hD = 0
	pe = c
	pf = hD
	pg = hs
	ph = hz
	pi = hD
	goto aE
cK:
	dy = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ht {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = ht + 1
cM:
	hu = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hu {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hu + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dz
	dA = 2
	dB = b + 48
	hv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hv {
		b1 = dB
		b2 = dA
		goto P
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hw
	if hw != 0 {
		b1 = dB
		b2 = dA
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	b1 = dB
	b2 = dA
	goto P
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bY = hC
	ba = l1
	bb = l2
	bZ = b
	ap = c
	goto l
cI:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qx = m.G23
	qy = m.G1
	if dC == qx {
		goto cO
	}
	hG = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[185])))
	hH = m.G18
	qz = base.B2i32(dC == hH)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = qz
	if dC == hH {
		goto aK
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dD
	if hG == dD {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hG, b+48, int32(-2147483647), int32(0))
	a = m.M
	if aq != 0 {
		goto cQ
	}
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hI
	bs = c
	bt = hI
	bu = 236
	goto g
aL:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b5 == 0 {
		goto R
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hP {
		goto R
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = hQ
	if hQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
R:
	qE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qE
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dG
	as = dG
	at = dG
cR:
	G = 0
	qF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	qG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	qH = Fn5087(m, qF, qG, b+160, b+164, b+168, hO)
	a = m.M
	switch qH + 1 {
	case 0:
		n = l1
		o = l2
		p = c
		q = G
		r = 236
		s = as
		t = G
		u = G
		v = at
		w = G
		x = G
		y = G
		z = G
		A = G
		B = G
		C = G
		D = G
		E = G
		F = G
		goto b
	case 1:
		goto cS
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if at == 0 {
		goto S
	}
	hR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hR {
		goto S
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hS
	if hS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hT
	J = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if as == hT {
		goto T
	}
	hU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hU {
		goto T
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hV
	if hV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
T:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	qI = m.Env.PyObject_IsInstance(m, l0, au)
	a = m.M
	switch qI + 1 {
	case 0:
		n = l1
		o = l2
		p = c
		q = k
		r = 237
		s = J
		t = k
		u = k
		v = au
		w = k
		x = k
		y = k
		z = k
		A = k
		B = k
		C = k
		D = k
		E = k
		F = k
		goto b
	case 1:
		as = J
		at = au
		goto cR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hW {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hW + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	qJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qK = m.G32
	if qJ != qK {
		b6 = -2147483647
		b7 = b + 52
		goto U
	}
	dH = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hX {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = hX + 1
cU:
	hY = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < hY {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = hY + 1
cV:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dI
	dK = 2
	dL = b + 48
	hZ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < hZ {
		b6 = dK
		b7 = dL
		goto U
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = h0
	if h0 != 0 {
		b6 = dK
		b7 = dL
		goto U
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	b6 = dK
	b7 = dL
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	qL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	qN = Fn5025(m, qM, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qN
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b8 == 0 {
		goto V
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < h1 {
		goto V
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = h2
	if h2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
V:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h3
	dM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	h4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < h4 {
		goto aM
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = h5
	if h5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b9 != 0 {
		goto cW
	}
	gR = l1
	gS = l2
	gT = h3
	gU = 238
	gV = J
	gW = au
	goto ay
h:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ar
	if ar != 0 {
		hO = bc
		goto aL
	}
	bs = c
	bt = 0
	bu = 236
	goto g
cP:
	qD = m.Env.PyObject_GetIter(m, c)
	a = m.M
	ar = qD
	bc = dD
	goto h
cQ:
	hL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	qB = m.G16
	if hL == qB {
		goto cX
	}
	qC = m.G22
	if hL != qC {
		goto cY
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aq
	hO = 0
	goto aL
aK:
	qA = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qA
	hJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hJ {
		ar = c
		bc = 1
		goto h
	}
	hK = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hJ + hK
	ar = c
	bc = hK
	goto h
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	goto aK
cY:
	dE = m.Env.PyObject_GetIter(m, aq)
	a = m.M
	dF = 0
	hM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hM {
		ar = dE
		bc = dF
		goto h
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hN
	if hN != 0 {
		ar = dE
		bc = dF
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ar = dE
	bc = dF
	goto h
cS:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < h8 {
		goto aN
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = h9
	if h9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f = as
	g = at
	goto cs
cW:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ca
	dN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < h6 {
		dl = b9
		dm = l1
		dn = l2
		bX = ca
		do = J
		dp = au
		goto m
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = h7
	if h7 != 0 {
		dl = b9
		dm = l1
		dn = l2
		bX = ca
		do = J
		dp = au
		goto m
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	dl = b9
	dm = l1
	dn = l2
	bX = ca
	do = J
	dp = au
	goto m
ct:
	qP = m.G24
	qQ = m.Env.PyType_IsSubtype(m, ib, qP)
	a = m.M
	if qQ != 0 {
		d = l1
		goto j
	}
	qR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(qR)+87)))
	if qS&32 != 0 {
		d = l1
		goto j
	}
	dP = m.Env.PySet_New(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dP
	if dP == 0 {
		gR = l1
		gS = l2
		gT = 0
		gU = 240
		gV = f
		gW = g
		goto ay
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ic {
		goto aO
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = id
	if id != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	d = dP
	goto j
cu:
	qU = m.G24
	qV = m.Env.PyType_IsSubtype(m, ig, qU)
	a = m.M
	if qV != 0 {
		e = l2
		goto k
	}
	qW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(qW)+87)))
	if qX&32 != 0 {
		e = l2
		goto k
	}
	dQ = m.Env.PySet_New(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dQ
	if dQ == 0 {
		ih = 0
		ai = d
		aj = l2
		ak = ih
		al = 242
		am = f
		an = ih
		ao = g
		goto c
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ii {
		goto aP
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ij
	if ij != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	e = dQ
	goto k
W:
	Y = 0
	n = d
	o = e
	p = c
	q = gC
	r = gD
	s = f
	t = Y
	u = gE
	v = g
	w = Y
	x = Y
	y = Y
	z = Y
	A = Y
	B = Y
	C = Y
	D = Y
	E = Y
	F = gF
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gB
	Q = 0
	aQ = oJ
	aR = d
	aS = e
	aT = b
	aU = c
	aV = Q
	aW = f
	aX = Q
	aY = gB
	aZ = g
	a0 = Q
	a1 = Q
	a2 = Q
	a3 = Q
	a4 = Q
	a5 = Q
	a6 = Q
	a7 = Q
	a8 = Q
	a9 = oK
	goto y
aR:
	vR = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	vS = m.G32
	if vR == vS {
		goto cZ
	}
	di = b + 48 | 4
	dj = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	vT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vT
	vU = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bW
	if bW == 0 {
		goto c0
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < oy {
		oz = bW
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = oy + 1
	vV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oz = vV
c1:
	vW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vX = m.Env.PyObject_Vectorcall(m, vW, di, dj, oz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vX
	dk = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dk == 0 {
		goto Y
	}
	oA = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < oA {
		goto Y
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = oB
	if oB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oC = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < oC {
		goto aS
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = oD
	if oD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	oE = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < oE {
		goto aT
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = oF
	if oF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
aT:
	oG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if oH != 0 {
		oJ = oH
		gB = oG
		oK = bz
		goto aQ
	}
c0:
	oI = 0
	gC = oI
	gD = 253
	gE = oI
	gF = bz
	goto W
Z:
	gC = 0
	gD = gr
	gE = gs
	gF = gt
	goto W
cy:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iH
	iI = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[58])))
	dY = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[78])))
	re = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, rd, dY, re)
	a = m.M
	if bB == iH {
		goto c2
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iJ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iJ + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	cc = bB
c4:
	ri = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[187])))
	rj = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(rj)+72))
	if iO == 0 {
		goto c5
	}
	rk = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, cc, iN)
	a = m.M
	d0 = rk
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d0
	d1 = 259
	if d0 == 0 {
		os = d1
		goto aU
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iP = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < iP {
		goto aV
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = iQ
	if iQ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	rm = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	rn = m.G32
	if rm == rn {
		goto c7
	}
	cd = b + 52
	ce = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	ro = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	rq = Fn5025(m, rp, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = rq
	cf = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cf == 0 {
		goto ab
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iV {
		goto ab
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iW
	if iW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ab:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iX
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iY = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iY {
		goto aW
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = iZ
	if iZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
aW:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i0
	av = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if av == i0 {
		h = d1
		i = iX
		goto a
	}
	rr = m.G33
	if av == rr {
		goto aX
	}
	rs = m.G34
	if av == rs {
		goto aX
	}
	rt = m.G5
	if av != rt {
		goto c8
	}
aX:
	ru = m.G33
	cg = av
	i3 = base.B2i32(av != ru)
c9:
	i4 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < i4 {
		goto aY
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = i5
	if i5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if i3 != 0 {
		goto da
	}
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[73])))
	if rx == 0 {
		goto aZ
	}
	ry = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+84))
	if -1 < rz {
		goto aZ
	}
	ea = 0
	rA = m.G42
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	Fn5100(m, rB, ea)
	a = m.M
	ai = d
	aj = e
	ak = ea
	al = 260
	am = f
	an = ea
	ao = g
	goto c
cC:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV
	iC = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[58])))
	dW = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[176])))
	q9 = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, q8, dW, q9)
	a = m.M
	if bA == dV {
		goto db
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iD {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iD + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bA
	dh = bA
	goto aR
a0:
	ai = d
	aj = e
	ak = 0
	al = 243
	am = f
	an = iB
	ao = g
	goto c
av:
	iB = 0
	goto a0
cv:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto a1
	}
	q0 = m.G8
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = m.Env.PyErr_GivenExceptionMatches(m, im, q1)
	a = m.M
	if q2 != 0 {
		goto dd
	}
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = in
	iB = in
	goto a0
a1:
	dS = Fn5033(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dS
	if dS == 0 {
		goto av
	}
	io = dS
	goto cx
dd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
db:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto a2
	}
	ra = m.G8
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = m.Env.PyErr_GivenExceptionMatches(m, iE, rb)
	a = m.M
	if rc != 0 {
		goto de
	}
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iF
	iG = iF
df:
	gr = 253
	gs = iG
	gt = bz
	goto Z
a2:
	dX = Fn5033(m, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dX
	if dX != 0 {
		dh = dX
		goto aR
	}
	iG = 0
	goto df
de:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
c2:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto a3
	}
	rf = m.G8
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = m.Env.PyErr_GivenExceptionMatches(m, iK, rg)
	a = m.M
	if rh != 0 {
		goto dg
	}
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iL
	iM = iL
dh:
	ai = d
	aj = e
	ak = 0
	al = 259
	am = f
	an = iM
	ao = g
	goto c
a3:
	dZ = Fn5033(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dZ
	if dZ != 0 {
		cc = dZ
		goto c4
	}
	iM = 0
	goto dh
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
c5:
	rl = m.Env.PyObject_GetAttr(m, cc, iN)
	a = m.M
	d0 = rl
	goto c6
aU:
	ot = 0
	ai = d
	aj = e
	ak = ot
	al = os
	am = f
	an = ot
	ao = g
	goto c
c7:
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iR {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = iR + 1
di:
	iS = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iS {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = iS + 1
dj:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d5
	d7 = 2
	d8 = b + 48
	iT = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < iT {
		cd = d8
		ce = d7
		goto aa
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = iU
	if iU != 0 {
		cd = d8
		ce = d7
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	cd = d8
	ce = d7
	goto aa
a:
	or = 0
	o4 = d
	o5 = e
	o6 = or
	o7 = h
	o8 = f
	o9 = i
	pa = or
	pb = g
	goto cD
c8:
	i1 = 0
	i2 = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if i2 < i1 {
		h = d1
		i = i1
		goto a
	}
	rv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cg = rv
	i3 = base.B2i32(i2 == 0)
	goto c9
a4:
	vw = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[188])))
	vx = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(vx)+72))
	if nU == 0 {
		goto dk
	}
	vy = m.T0[nU].(func(*base.Module, int32, int32) int32)(m, c9, nT)
	a = m.M
	f7 = vy
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f7
	nV = 261
	if f7 == 0 {
		os = nV
		goto aU
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nW = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < nW {
		goto a5
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = nX
	if nX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vA = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	vB = m.G32
	if vA == vB {
		goto dm
	}
	da = b + 52
	db = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	vC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vC
	vD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vE = Fn5025(m, vD, da, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vE
	dc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dc == 0 {
		goto ad
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < n2 {
		goto ad
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = n3
	if n3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
ad:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n4
	gf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	n5 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < n5 {
		goto a6
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = n6
	if n6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
a6:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n7
	br = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if br == n7 {
		h = nV
		i = n4
		goto a
	}
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gg
	n8 = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[58])))
	gh = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[176])))
	vG = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, vF, gh, vG)
	a = m.M
	if bU == gg {
		goto dn
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < n9 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = n9 + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bU
	dd = bU
dp:
	vK = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	vL = m.G32
	if vK == vL {
		goto dq
	}
	de = b + 48 | 4
	df = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	vM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vM
	vN = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bV
	if bV == 0 {
		goto dr
	}
	og = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < og {
		oh = bV
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = og + 1
	vO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	oh = vO
ds:
	vP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	vQ = m.Env.PyObject_Vectorcall(m, vP, de, df, oh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vQ
	dg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dg == 0 {
		goto af
	}
	oi = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < oi {
		goto af
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = oj
	if oj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ok = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ok {
		goto a7
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = ol
	if ol != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	om = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < om {
		goto a8
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = on
	if on != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
a8:
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if op != 0 {
		oJ = op
		gB = oo
		oK = br
		goto aQ
	}
dr:
	oq = 0
	gC = oq
	gD = 262
	gE = oq
	gF = br
	goto W
da:
	jc = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[58])))
	ed = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[87])))
	rI = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, rH, ed, rI)
	a = m.M
	if bD == 0 {
		goto dt
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jd {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jd + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	jh = bD
dv:
	ji = m.Env.PyObject_IsInstance(m, l0, jh)
	a = m.M
	if ji != -1 {
		goto dw
	}
	h = 273
	i = 0
	goto a
aZ:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i6
	i7 = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[58])))
	eb = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[78])))
	rD = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, rC, eb, rD)
	a = m.M
	if bC == i6 {
		goto dx
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < i8 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = i8 + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	c9 = bC
	goto a4
dx:
	i9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i9 == 0 {
		goto a9
	}
	rE = m.G8
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = m.Env.PyErr_GivenExceptionMatches(m, i9, rF)
	a = m.M
	if rG != 0 {
		goto dz
	}
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ja
	jb = ja
dA:
	ai = d
	aj = e
	ak = 0
	al = 261
	am = f
	an = jb
	ao = g
	goto c
a9:
	ec = Fn5033(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ec
	if ec != 0 {
		c9 = ec
		goto a4
	}
	jb = 0
	goto dA
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
dt:
	je = m.Env.PyErr_Occurred(m)
	a = m.M
	if je == 0 {
		goto ba
	}
	rJ = m.G8
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = m.Env.PyErr_GivenExceptionMatches(m, je, rK)
	a = m.M
	if rL != 0 {
		goto dB
	}
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jf
	jg = jf
dC:
	ai = d
	aj = e
	ak = 0
	al = 273
	am = f
	an = jg
	ao = g
	goto c
ba:
	ee = Fn5033(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ee
	if ee != 0 {
		jh = ee
		goto dv
	}
	jg = 0
	goto dC
dB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
dw:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < jj {
		goto bb
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = jk
	if jk != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bb:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ch
	if ji == ch {
		goto dD
	}
	rM = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[190])))
	rN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(rN)+72))
	if jm == 0 {
		goto dE
	}
	rO = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, l0, jl)
	a = m.M
	ci = rO
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	jn = 0
	if ci != 0 {
		goto dG
	}
	h = 274
	i = jn
	goto a
ag:
	dl = f6
	dm = d
	dn = e
	bX = 0
	do = f
	dp = g
	goto m
i:
	nS = 0
	oM = bp
	oN = d
	oO = e
	oP = nS
	oQ = f
	oR = bq
	oS = nS
	oT = g
	goto aG
dD:
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[94])))
	eg = Fn5024(m, rR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eg
	jo = 275
	if eg == 0 {
		h = jo
		i = ch
		goto a
	}
	jp = m.Env.PyObject_IsInstance(m, l0, eg)
	a = m.M
	if jp == -1 {
		h = jo
		i = ch
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jq = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jq {
		goto bc
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = jr
	if jr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bc:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = js
	if jp == js {
		goto dH
	}
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rT = m.G15
	if rS != rT {
		goto dI
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jt {
		f6 = l0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jt + 1
	f6 = l0
	goto ag
dE:
	rP = m.Env.PyObject_GetAttr(m, l0, jl)
	a = m.M
	ci = rP
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bp = ci
	bq = jn
	goto i
dH:
	rU = m.G5
	ej = *(*int32)(unsafe.Add(a, uint32(rU)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ju {
		bE = ej
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = ju + 1
	rV = m.G5
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+4))
	bE = rW
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bE
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(ek)+84))
	if jv&268435456 != 0 {
		bd = bE
		goto n
	}
	rX = m.G12
	if ek == rX {
		bd = bE
		goto n
	}
	if jv&16777216 != 0 {
		bd = bE
		goto n
	}
	rY = m.G12
	rZ = m.Env.PyType_IsSubtype(m, ek, rY)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if rZ != 0 {
		bd = jw
		goto n
	}
	r0 = m.Env.PyObject_IsInstance(m, l0, jw)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jx = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < jx {
		goto bd
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = jy
	if jy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bd:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = em
	if r0 != 0 {
		goto be
	}
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[119])))
	en = Fn5024(m, r2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = en
	jz = 279
	if en == 0 {
		h = jz
		i = em
		goto a
	}
	jA = m.Env.PyObject_IsInstance(m, l0, en)
	a = m.M
	if jA == -1 {
		h = jz
		i = em
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jB = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jB {
		goto bf
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = jC
	if jC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bf:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cj
	if jA == cj {
		goto dK
	}
	jD = m.G5
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < jE {
		bp = jD
		bq = cj
		goto i
	}
	jF = m.G5
	*(*int32)(unsafe.Add(a, uint32(jF))) = jE + 1
	bp = jF
	bq = cj
	goto i
dI:
	ei = m.Env.PyObject_Str(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ei
	if ei != 0 {
		f6 = ei
		goto ag
	}
	h = 276
	i = 0
	goto a
dK:
	r3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(r3)+87)))
	if r4&32 == 0 {
		goto dL
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	jK = 0
	if H != 0 {
		goto dM
	}
	h = 282
	i = jK
	goto a
be:
	jI = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jJ {
		bp = l0
		bq = jI
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jJ + 1
	bp = l0
	bq = jI
	goto i
n:
	jG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jG {
		goto bg
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jH
	if jH != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto be
bh:
	P = 0
	n = d
	o = e
	p = c
	q = P
	r = 283
	s = f
	t = jK
	u = P
	v = g
	w = P
	x = P
	y = P
	z = P
	A = P
	B = P
	C = P
	D = P
	E = H
	F = P
	goto b
o:
	X = 0
	n = d
	o = e
	p = c
	q = X
	r = c6
	s = f
	t = c7
	u = X
	v = g
	w = X
	x = X
	y = X
	z = X
	A = X
	B = X
	C = X
	D = c8
	E = H
	F = X
	goto b
bi:
	W = 0
	n = d
	o = e
	p = c
	q = W
	r = 287
	s = f
	t = bF
	u = W
	v = g
	w = W
	x = W
	y = W
	z = W
	A = W
	B = W
	C = W
	D = ax
	E = H
	F = W
	goto b
bj:
	n = d
	o = e
	p = c
	q = nJ
	r = nK
	s = f
	t = nL
	u = nM
	v = g
	w = nN
	x = nO
	y = nP
	z = nQ
	A = nR
	B = cn
	C = T
	D = ab
	E = H
	F = 0
	goto b
bk:
	f5 = 0
	nJ = nF
	nK = nG
	nL = nH
	nM = nI
	nN = f5
	nO = f5
	nP = f5
	nQ = S
	nR = Z
	goto bj
ah:
	nE = 0
	nF = nE
	nG = f3
	nH = f4
	nI = nE
	goto bk
bl:
	f3 = 293
	f4 = nD
	goto ah
bm:
	nJ = nv
	nK = nw
	nL = nx
	nM = ny
	nN = nz
	nO = nA
	nP = nB
	nQ = nC
	nR = cs
	goto bj
bn:
	bo = 0
	aQ = H
	aR = d
	aS = e
	aT = b
	aU = c
	aV = bo
	aW = f
	aX = kQ
	aY = bo
	aZ = g
	a0 = bo
	a1 = bo
	a2 = bo
	a3 = S
	a4 = Z
	a5 = cl
	a6 = cm
	a7 = ab
	a8 = H
	a9 = bo
	goto y
bo:
	c5 = 0
	aE = d
	aF = e
	aG = c5
	aH = 320
	aI = f
	aJ = k9
	aK = c5
	aL = g
	aM = c5
	aN = c5
	aO = U
	goto f
bp:
	f2 = 0
	aE = d
	aF = e
	aG = nt
	aH = nu
	aI = f
	aJ = f2
	aK = f2
	aL = g
	aM = f2
	aN = cD
	aO = U
	goto f
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nr
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ns
	nt = ns
	nu = nq
	goto bp
dN:
	lA = 0
	tx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lB = m.Env.PySequence_Contains(m, eM, tx)
	a = m.M
	if lB < lA {
		h = k0
		i = lA
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lC = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < lC {
		goto br
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = lD
	if lD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
br:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	if lB != 1 {
		goto dO
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cH
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[151])))
	e6 = Fn5024(m, tz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e6
	e7 = 337
	if e6 == cH {
		h = e7
		i = cH
		goto a
	}
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lE = Fn5094(m, e6, tA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lE
	if lE == 0 {
		h = e7
		i = cH
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lF = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < lF {
		goto bs
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = lG
	if lG != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tB = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	tC = m.G32
	if tB == tC {
		goto dP
	}
	cI = b + 52
	cJ = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	tD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tD
	tE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tF = Fn5025(m, tE, cI, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tF
	tG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5007(m, tG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lL = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < lL {
		goto bt
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = lM
	if lM != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
bt:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fg
	lN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if lN == fg {
		h = e7
		i = fg
		goto a
	}
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lO
	bp = lN
	bq = lO
	goto i
dQ:
	bM = 0
	nv = bM
	nw = 316
	nx = eG
	ny = bM
	nz = bM
	nA = bM
	nB = bM
	nC = cw
	goto bm
dL:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[98])))
	kS = Fn5024(m, sW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kS
	eI = 0
	kT = 318
	if kS == eI {
		h = kT
		i = eI
		goto a
	}
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[82])))
	kU = Fn5024(m, sY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kU
	if kU == 0 {
		h = kT
		i = eI
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sZ = *(*int32)(unsafe.Add(a, uint32(eJ)+84))
	s0 = m.G24
	if eJ == s0 {
		goto d
	}
	if sZ&33554432 != 0 {
		goto d
	}
	s1 = m.G24
	s2 = m.Env.PyType_IsSubtype(m, eJ, s1)
	a = m.M
	if s2 != 0 {
		goto d
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s3 = m.G19
	if kV == s3 {
		goto d
	}
	s4 = m.G19
	s5 = m.Env.PyType_IsSubtype(m, kV, s4)
	a = m.M
	if s5 != 0 {
		goto d
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	s7 = m.Env.PyObject_IsInstance(m, l0, s6)
	a = m.M
	if s7 != 0 {
		goto d
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(s8)+87)))
	if s9&4 != 0 {
		goto d
	}
	ta = *(*int32)(unsafe.Add(a, uint32(b)+168))
	tb = m.Env.PyObject_IsInstance(m, l0, ta)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	kW = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kW {
		goto bu
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kX
	if kX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kY = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < kY {
		goto bv
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = kZ
	if kZ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if tb != 0 {
		goto bw
	}
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[151])))
	eM = Fn5024(m, td)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eM
	k0 = 336
	if eM != 0 {
		goto dN
	}
	h = k0
	i = 0
	goto a
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	jL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jL {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jL + 1
dR:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[191])))
	r7 = m.Env.PyObject_VectorcallMethod(m, r6, b+48, int32(-2147483647), ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5007(m, r8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	jM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jM == ck {
		goto bh
	}
	jN = m.Env.PySet_New(m, jM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jN
	if jN == 0 {
		goto bh
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jO = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < jO {
		goto bx
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = jP
	if jP != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bx:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bF
	aw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	r9 = m.G5
	if d != r9 {
		goto dS
	}
	ax = aw
dT:
	sb = m.G5
	if e != sb {
		goto dU
	}
	ab = ax
dV:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eu
	sd = m.G5
	if l0 != sd {
		goto dW
	}
	j1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j1 + 19215
	se = m.G4
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = m.Env.PyErr_Format(m, sf, j1+98657, b+16)
	a = m.M
	c6 = 288
	c7 = eu
	c8 = ab
	goto o
dS:
	eq = m.Env.PySet_New(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eq
	jQ = 285
	if eq == 0 {
		c6 = jQ
		c7 = bF
		c8 = aw
		goto o
	}
	jR = m.Env.PyNumber_InPlaceAnd(m, aw, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jR
	if jR == 0 {
		c6 = jQ
		c7 = bF
		c8 = aw
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jS = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jS {
		goto by
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = jT
	if jT != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	sa = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jU {
		goto bz
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jV
	if jV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ax = sa
	goto dT
dU:
	es = m.Env.PySet_New(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	if es == 0 {
		goto bi
	}
	jW = m.Env.PyNumber_InPlaceSubtract(m, ax, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jW
	if jW == 0 {
		goto bi
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jX = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < jX {
		goto bA
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = jY
	if jY != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	sc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jZ {
		goto bB
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j0
	if j0 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ab = sc
	goto dV
dW:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[185])))
	j2 = Fn5090(m, l0, si, b+160, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j2
	j3 = 288
	if j2 == 0 {
		c6 = j3
		c7 = eu
		c8 = ab
		goto o
	}
	j4 = b + 48 | 4
	sj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5007(m, sj)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j5
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	j6 = m.G5
	j7 = m.G34
	j8 = m.G33
	j9 = base.B2i32(l6 == j8)
	ka = base.B2i32(l8 == j8)
	kb = j5
	S = be
	Z = be
	cl = be
	cm = be
dX:
	bf = 0
	sk = *(*int32)(unsafe.Add(a, uint32(b)+160))
	sl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	sm = Fn5087(m, kb, sk, b+156, b+172, b+168, sl)
	a = m.M
	switch sm + 1 {
	case 0:
		n = d
		o = e
		p = c
		q = be
		r = j3
		s = f
		t = bf
		u = bf
		v = g
		w = bf
		x = bf
		y = bf
		z = S
		A = Z
		B = cl
		C = cm
		D = ab
		E = H
		F = bf
		goto b
	case 1:
		goto dY
	default:
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5007(m, cm)
	a = m.M
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kc
	cn = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5007(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kc
	if ka|(base.B2i32(l8 == j7)|base.B2i32(l8 == j6)) != 0 {
		kf = ka
		goto bC
	}
	kd = 0
	ke = m.Env.PyObject_IsTrue(m, l8)
	a = m.M
	if kd <= ke {
		kf = ke
		goto bC
	}
	f3 = 291
	f4 = kd
	goto ah
dY:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kO = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kO {
		goto bD
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = kP
	if kP != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bD:
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kR {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kR + 1
	goto bn
bC:
	if kf == 0 {
		goto bE
	}
	sn = *(*int32)(unsafe.Add(a, uint32(T)+4))
	so = int32(*(*uint8)(unsafe.Add(a, uint32(sn)+87)))
	if so&16 == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	kg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kg {
		kh = T
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = kg + 1
	sp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kh = sp
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kh
	ki = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sq
	co = 0
	sr = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[193])))
	ss = m.Env.PyObject_VectorcallMethod(m, sr, b+48, int32(-2147483646), co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5007(m, st)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	ay = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ay == co {
		nD = co
		goto bl
	}
	su = m.G33
	if ay == su {
		goto bF
	}
	sv = m.G34
	if ay == sv {
		goto bF
	}
	sw = m.G5
	if ay != sw {
		goto d0
	}
bF:
	sx = m.G33
	cp = ay
	kl = base.B2i32(ay != sx)
d1:
	km = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < km {
		goto bG
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kn
	if kn != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bG:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ko
	if kl == ko {
		cx = S
		cy = Z
		goto p
	}
bE:
	sz = m.G5
	if cn != sz {
		goto bH
	}
	if j9|(base.B2i32(l6 == j7)|base.B2i32(l6 == j6)) != 0 {
		kr = j9
		goto bI
	}
	kp = 0
	kq = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	sA = m.G5
	if kp <= kq {
		kr = kq
		goto bI
	}
	bg = 0
	n = d
	o = e
	p = c
	q = bg
	r = 295
	s = f
	t = kp
	u = bg
	v = g
	w = bg
	x = bg
	y = bg
	z = S
	A = Z
	B = sA
	C = T
	D = ab
	E = H
	F = bg
	goto b
p:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kb = sU
	S = cx
	Z = cy
	cl = cn
	cm = T
	goto dX
d0:
	kj = 0
	kk = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if kk < kj {
		nD = kj
		goto bl
	}
	sy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cp = sy
	kl = base.B2i32(kk == 0)
	goto d1
bH:
	ks = 0
	kt = m.Env.PySequence_Contains(m, ab, T)
	a = m.M
	if ks <= kt {
		goto d2
	}
	f3 = 296
	f4 = ks
	goto ah
bI:
	if kr != 0 {
		cx = S
		cy = Z
		goto p
	}
	goto bH
d2:
	if kt != 1 {
		cx = S
		cy = Z
		goto p
	}
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ev
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[176])))
	bG = Fn5024(m, sC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	if bG == ev {
		goto bJ
	}
	sD = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	sE = m.G32
	if sD != sE {
		cq = -2147483647
		cr = j4
		goto aj
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ku {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = ku + 1
d3:
	kv = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kv {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = kv + 1
d4:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ex
	ez = 2
	eA = b + 48
	kw = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kw {
		cq = ez
		cr = eA
		goto aj
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = kx
	if kx != 0 {
		cq = ez
		cr = eA
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	cq = ez
	cr = eA
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	sF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sF
	sG = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	if ac == 0 {
		goto bJ
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ky {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ky + 1
d5:
	sH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	sI = m.Env.PyObject_Vectorcall(m, sH, cr, cq, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = sI
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5007(m, sJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kz {
		goto bK
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kA
	if kA != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kB = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < kB {
		goto bL
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = kC
	if kC != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cs != 0 {
		goto d6
	}
bJ:
	kD = 0
	nF = kD
	nG = 298
	nH = kD
	nI = ev
	goto bk
d6:
	Fn5007(m, Z)
	a = m.M
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ct
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[176])))
	aa = Fn5024(m, sL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	if aa == ct {
		goto bM
	}
	sM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	sN = m.G32
	if sM == sN {
		goto d7
	}
	az = aa
	cu = -2147483647
	cv = j4
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	sO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sO
	sP = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bH
	if bH == 0 {
		goto bM
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kI {
		kJ = bH
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = kI + 1
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kJ = sQ
d8:
	sR = m.Env.PyObject_Vectorcall(m, az, cv, cu, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = sR
	sS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5007(m, sS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kK = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kK {
		goto bN
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = kL
	if kL != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kM {
		goto bO
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kN
	if kN != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cw != 0 {
		goto d9
	}
bM:
	bI = 0
	nv = bI
	nw = 307
	nx = bI
	ny = ct
	nz = bI
	nA = bI
	nB = bI
	nC = S
	goto bm
d9:
	Fn5007(m, S)
	a = m.M
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eG
	sT = m.Env.PyDict_SetItem(m, H, cs, cw)
	a = m.M
	if sT < eG {
		goto dQ
	}
	cx = cw
	cy = cs
	goto p
d7:
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eC
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	kE = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kE {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = kE + 1
ea:
	kF = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kF {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = kF + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	eD = 2
	eE = b + 48
	kG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kG {
		az = bh
		cu = eD
		cv = eE
		goto ak
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kH
	if kH != 0 {
		az = bh
		cu = eD
		cv = eE
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	az = bh
	cu = eD
	cv = eE
	goto ak
bw:
	k5 = 0
	U = m.Env.PyList_New(m, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	if U != 0 {
		goto ec
	}
	h = 319
	i = k5
	goto a
d:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	k1 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < k1 {
		goto bP
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = k2
	if k2 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	k3 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < k3 {
		goto bQ
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = k4
	if k4 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto bw
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	te = m.G22
	if k6 == te {
		goto ed
	}
	tf = m.G16
	if k6 != tf {
		goto ee
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k7 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k7 + 1
ef:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = k8
	eQ = k8
eg:
	th = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cz = th
	cA = 0
eh:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eQ != 0 {
		goto ei
	}
	ti = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	tj = m.G22
	lb = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ti != tj {
		goto ej
	}
	if lb <= cB {
		goto bR
	}
	tk = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(tk+cB<<2)))
	lc = *(*int32)(unsafe.Add(a, uint32(eR)))
	if lc < 1073741824 {
		le = lc
		eT = eR
		goto bS
	}
	cC = eR
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cC
	tl = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = tl + 1
	cD = cC
ek:
	Fn5007(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[176])))
	bK = Fn5024(m, tq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	if bK != 0 {
		goto el
	}
	nq = 322
	nr = cz
	goto bq
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	eP = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eP
	k9 = 0
	if eP == k9 {
		goto bo
	}
	tg = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	la = *(*int32)(unsafe.Add(a, uint32(tg)+112))
	if la == 0 {
		goto bo
	}
	eQ = la
	goto eg
al:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lg = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < lg {
		goto bU
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = lh
	if lh != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bU:
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lj {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = lj + 1
em:
	eY = 0
	gG = U
	gH = d
	gI = e
	gJ = eY
	gK = f
	gL = li
	gM = eY
	gN = g
	gO = eY
	gP = cA
	gQ = U
	goto O
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	goto al
ei:
	eU = m.T0[eQ].(func(*base.Module, int32) int32)(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eU
	if eU != 0 {
		cD = eU
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eV
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf == eV {
		goto al
	}
	tm = m.G37
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = Fn5067(m, lf, tn)
	a = m.M
	if to != 0 {
		goto en
	}
	eW = 0
	aE = d
	aF = e
	aG = eW
	aH = 320
	aI = f
	aJ = eV
	aK = eW
	aL = g
	aM = eW
	aN = cA
	aO = U
	goto f
bS:
	*(*int32)(unsafe.Add(a, uint32(eT))) = le + 1
	cC = eT
	goto bT
ej:
	if lb <= cB {
		goto bR
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bJ+cB<<2+16)))
	ld = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ld {
		cC = eS
		goto bT
	}
	le = ld
	eT = eS
	goto bS
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
el:
	tr = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ts = m.G32
	if tr == ts {
		goto eo
	}
	bi = 0
	cE = -2147483647
	cF = b + 48 | 4
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	tt = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[189])))
	if aA == 0 {
		lv = bi
		goto ep
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lo {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = lo + 1
eq:
	tu = *(*int32)(unsafe.Add(a, uint32(b)+172))
	tv = m.Env.PyObject_Vectorcall(m, tu, cF, cE, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tv
	Fn5007(m, bi)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lp {
		goto bV
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lq
	if lq != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bV:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lr = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < lr {
		goto bW
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = ls
	if ls != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
bW:
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if lu != 0 {
		goto er
	}
	lv = lt
ep:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lw
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lv
	nt = lw
	nu = 322
	goto bp
eo:
	eZ = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	lk = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lk {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = lk + 1
es:
	ll = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ll {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ll + 1
et:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eZ
	e1 = 2
	e2 = b + 48
	lm = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < lm {
		bi = bL
		cE = e1
		cF = e2
		goto am
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = ln
	if ln != 0 {
		bi = bL
		cE = e1
		cF = e2
		goto am
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	bi = bL
	cE = e1
	cF = e2
	goto am
er:
	tw = Fn5101(m, U, lu)
	a = m.M
	if tw == -1 {
		nq = 321
		nr = 0
		goto bq
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lx = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < lx {
		goto bX
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = ly
	if ly != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bX:
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lz
	cz = lz
	cA = cD
	goto eh
dO:
	lP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lP
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[157])))
	cK = Fn5024(m, tI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cK
	fh = 338
	if cK == lP {
		h = fh
		i = cG
		goto a
	}
	tJ = m.G5
	if cK != tJ {
		goto eu
	}
	lQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = lQ + 19215
	tK = m.G4
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	tM = m.Env.PyErr_Format(m, tL, lQ+98657, b)
	a = m.M
	h = fh
	i = cG
	goto a
dP:
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lH {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = lH + 1
ev:
	lI = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < lI {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = lI + 1
ew:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fb
	fd = 2
	fe = b + 48
	lJ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < lJ {
		cI = fe
		cJ = fd
		goto ai
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = lK
	if lK != 0 {
		cI = fe
		cJ = fd
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
	cI = fe
	cJ = fd
	goto ai
eu:
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[185])))
	lR = Fn5090(m, cK, tO, b+156, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lR
	if lR == 0 {
		h = fh
		i = cG
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lS = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < lS {
		goto bY
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = lT
	if lT != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
bY:
	lU = b + 52
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	tP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5007(m, tP)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tQ
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cL
	tR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ad = cL
	ae = cL
ex:
	N = 0
	tS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	tT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	tU = Fn5087(m, tS, tT, b+160, b+168, b+164, tR)
	a = m.M
	switch tU + 1 {
	case 0:
		n = d
		o = e
		p = c
		q = N
		r = 338
		s = f
		t = ad
		u = N
		v = g
		w = ae
		x = N
		y = N
		z = N
		A = N
		B = N
		C = N
		D = N
		E = N
		F = N
		goto b
	case 1:
		goto ey
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5007(m, ae)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	bN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5007(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	tV = m.Env.PyObject_IsInstance(m, l0, bN)
	a = m.M
	switch tV + 1 {
	case 0:
		n = d
		o = e
		p = c
		q = I
		r = 339
		s = f
		t = bN
		u = I
		v = g
		w = V
		x = I
		y = I
		z = I
		A = I
		B = I
		C = I
		D = I
		E = I
		F = I
		goto b
	case 1:
		ad = bN
		ae = V
		goto ex
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	lV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lV {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = lV + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	tW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	tX = m.G32
	if tW != tX {
		cM = -2147483647
		cN = lU
		goto an
	}
	fj = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(V)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < lW {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = lW + 1
eA:
	lX = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < lX {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = lX + 1
eB:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fk
	fm = 2
	fn = b + 48
	lY = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lY {
		cM = fm
		cN = fn
		goto an
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = lZ
	if lZ != 0 {
		cM = fm
		cN = fn
		goto an
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
	cM = fm
	cN = fn
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	tY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tY
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t0 = Fn5025(m, tZ, cN, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t0
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5007(m, t1)
	a = m.M
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l9
	fo = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ma = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ma {
		goto bZ
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mb
	if mb != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if mc != 0 {
		goto eC
	}
	fp = 0
	aE = d
	aF = e
	aG = fp
	aH = 340
	aI = f
	aJ = bN
	aK = fp
	aL = g
	aM = V
	aN = l9
	aO = fp
	goto f
ey:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+148))
	mh = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < mh {
		goto b0
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = mi
	if mi != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
b0:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cO
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[122])))
	bO = Fn5024(m, t3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bO
	fs = 341
	if bO == cO {
		ag = fs
		ah = cO
		goto e
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	t5 = m.G32
	if t4 != t5 {
		cP = -2147483647
		cQ = lU
		goto ao
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	mj = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mj {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = mj + 1
eD:
	mk = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < mk {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = mk + 1
eE:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fu
	fw = 2
	fx = b + 48
	ml = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < ml {
		cP = fw
		cQ = fx
		goto ao
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = mm
	if mm != 0 {
		cP = fw
		cQ = fx
		goto ao
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	cP = fw
	cQ = fx
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t6
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t8 = Fn5025(m, t7, cQ, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t8
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5007(m, t9)
	a = m.M
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mn
	fy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mo = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < mo {
		goto b1
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = mp
	if mp != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
b1:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mq
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aB == mq {
		ag = fs
		ah = mn
		goto e
	}
	ua = m.G33
	if aB == ua {
		goto b2
	}
	ub = m.G34
	if aB == ub {
		goto b2
	}
	uc = m.G5
	if aB != uc {
		goto eF
	}
b2:
	ud = m.G33
	cR = aB
	mt = base.B2i32(aB != ud)
eG:
	mu = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < mu {
		goto b3
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = mv
	if mv != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
b3:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cS
	if mt != 0 {
		goto eH
	}
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mw
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[107])))
	mx = Fn5024(m, ug)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mx
	fz = 342
	if mx == mw {
		ag = fz
		ah = cS
		goto e
	}
	uh = m.G1
	bP = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if bP != 0 {
		goto eI
	}
	my = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = my
	ag = 344
	ah = my
e:
	f1 = 0
	aE = d
	aF = e
	aG = f1
	aH = ag
	aI = f
	aJ = ad
	aK = f1
	aL = g
	aM = ae
	aN = ah
	aO = f1
	goto f
eC:
	md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = md
	fq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	me = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < me {
		goto b4
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = mf
	if mf != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
b4:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mg
	oU = mc
	oV = d
	oW = e
	oX = md
	oY = f
	oZ = bN
	o0 = mg
	o1 = g
	o2 = V
	goto aF
eF:
	mr = 0
	ms = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	if ms < mr {
		ag = fs
		ah = mr
		goto e
	}
	ue = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cR = ue
	mt = base.B2i32(ms == 0)
	goto eG
b5:
	m5 = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vo
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2
	vp = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	m6 = vp + 80
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	m8 = m7<<25>>31 + int32(uint32(m7)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = m8
	bn = Fn5104(m, b+48, m6, m8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	if bn != 0 {
		goto eJ
	}
	ag = 343
	ah = cS
	goto e
eH:
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5016(m, bQ, b+140, b+136, b+132)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cT
	ul = m.G23
	um = Fn5025(m, ul, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = um
	un = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5007(m, un)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	mz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if mz == cT {
		goto eK
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
	uo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn5007(m, uo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	up = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn5007(m, up)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	uq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5007(m, uq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	fJ = bR
	cZ = mz
eL:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fK
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[176])))
	bT = Fn5024(m, vg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	if bT == fK {
		goto b6
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	vi = m.G32
	if vh != vi {
		c0 = -2147483647
		c1 = b + 48 | 4
		goto ap
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < mU {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = mU + 1
eM:
	mV = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < mV {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = mV + 1
eN:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fM
	fO = 2
	fP = b + 48
	mW = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < mW {
		c0 = fO
		c1 = fP
		goto ap
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = mX
	if mX != 0 {
		c0 = fO
		c1 = fP
		goto ap
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	c0 = fO
	c1 = fP
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	vj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vj
	vk = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	if af == 0 {
		goto b6
	}
	mY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mY {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = mY + 1
eO:
	vl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fQ = m.Env.PyObject_Vectorcall(m, vl, c1, c0, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fQ
	vm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5007(m, vm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	mZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mZ {
		goto b7
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = m0
	if m0 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	m1 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < m1 {
		goto b8
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = m2
	if m2 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
b8:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = m3
	if fQ != 0 {
		goto eP
	}
b6:
	aE = d
	aF = e
	aG = fJ
	aH = 356
	aI = f
	aJ = ad
	aK = cZ
	aL = g
	aM = ae
	aN = fK
	aO = 0
	goto f
eI:
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[63])))
	uj = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	uk = m.G15
	if uj == uk {
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
		c2 = bP
		goto b5
	}
	fA = Fn5102(m, bP, ui)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fA
	if fA != 0 {
		c2 = fA
		goto b5
	}
	ag = 344
	ah = cS
	goto e
eK:
	ur = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5007(m, ur)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	us = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5007(m, us)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bj
	ut = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn5007(m, ut)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bj
	uu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5007(m, uu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	uv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5007(m, uv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	uw = m.G8
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	mA = Fn5017(m, bQ, ux)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mA
	if mA != 0 {
		goto eQ
	}
	mQ = 0
	mR = 347
eR:
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5022(m, bQ, u3, u4, u5)
	a = m.M
	gX = d
	gY = e
	gZ = mQ
	g0 = mR
	g1 = f
	g2 = ad
	g3 = bj
	g4 = g
	g5 = ae
	goto az
eS:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cY
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn5007(m, u6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5007(m, u7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cY
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn5007(m, u8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	mS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mS {
		goto b9
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mT
	if mT != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b9:
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5007(m, u9)
	a = m.M
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fI
	va = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5007(m, va)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fI
	vb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn5007(m, vb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fI
	vc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	vd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ve = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5022(m, bQ, vc, vd, ve)
	a = m.M
	fJ = aC
	cZ = mD
	goto eL
eQ:
	mB = m.G1
	Fn5018(m, mB+39584, 347, mB+1563)
	a = m.M
	Fn5019(m, bQ, b+148, b+164, b+144)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < mC {
		O = fB
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = mC + 1
	uy = *(*int32)(unsafe.Add(a, uint32(b)+164))
	O = uy
eT:
	aC = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aC
	if aC != 0 {
		goto eU
	}
	fG = 349
	fH = O
ca:
	cX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	uU = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5007(m, uU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	uV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn5007(m, uV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	Fn5007(m, K)
	a = m.M
	uW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5007(m, uW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	Fn5103(m, cX, b+92, b+96, b+100)
	a = m.M
	Fn5019(m, cX, b+120, b+124, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K
	Fn5007(m, fH)
	a = m.M
	uX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	uY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn5022(m, cX, uX, uY, uZ)
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn5068(m, cX, u0, u1, u2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	mQ = aC
	mR = fG
	goto eR
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	uz = Fn5101(m, aC, O)
	a = m.M
	if uz == -1 {
		fG = 350
		fH = O
		goto ca
	}
	cU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5016(m, cU, b+128, b+124, b+120)
	a = m.M
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[197])))
	uC = Fn5025(m, uB, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = uC
	uD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5007(m, uD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	mD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if mD != 0 {
		goto eS
	}
	fD = 0
	Fn5007(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fD
	uE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5007(m, uE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fD
	uF = m.G8
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	mE = Fn5017(m, cU, uG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mE
	if mE != 0 {
		goto eV
	}
	mO = 352
	mP = O
eW:
	uR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	uS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	uT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn5022(m, cU, uR, uS, uT)
	a = m.M
	fG = mO
	fH = mP
	goto ca
eV:
	mF = m.G1
	Fn5018(m, mF+39584, 352, mF+1563)
	a = m.M
	Fn5019(m, cU, b+172, b+168, b+116)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	mG = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < mG {
		bk = fE
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = mG + 1
	uH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bk = uH
eX:
	mH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mH {
		goto cb
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mI
	if mI != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cb:
	uI = Fn5101(m, aC, bk)
	a = m.M
	if uI != -1 {
		goto eY
	}
	bl = 354
q:
	fF = 0
	cW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fF
	Fn5007(m, fF)
	a = m.M
	Fn5103(m, cW, b+100, b+96, b+92)
	a = m.M
	Fn5019(m, cW, b+112, b+108, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bl
	mM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mM {
		goto cc
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mN
	if mN != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cc:
	uL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	uM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	uN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn5022(m, cW, uL, uM, uN)
	a = m.M
	uO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	uP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5068(m, cW, uO, uP, uQ)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bm
	mO = bl
	mP = fF
	goto eW
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mJ
	cV = 355
	uJ = m.G39
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	bS = Fn5025(m, uK, b+52, -2147483647)
	a = m.M
	if bS == mJ {
		bl = cV
		goto q
	}
	Fn5100(m, bS, bk)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < mK {
		bl = cV
		goto q
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = mL
	if mL != 0 {
		bl = cV
		goto q
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	bl = cV
	goto q
eP:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = m4
	gG = fQ
	gH = d
	gI = e
	gJ = fJ
	gK = f
	gL = ad
	gM = cZ
	gN = g
	gO = ae
	gP = m4
	gQ = m3
	goto O
eJ:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	m9 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < m9 {
		goto cd
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = na
	if na != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vq = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	vr = m.G32
	if vq != vr {
		c3 = -2147483647
		c4 = b + 44
		goto aq
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	nb = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nb {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = nb + 1
eZ:
	nc = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nc {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = nc + 1
e0:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fV
	fX = 2
	fY = b + 40
	nd = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < nd {
		c3 = fX
		c4 = fY
		goto aq
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = ne
	if ne != 0 {
		c3 = fX
		c4 = fY
		goto aq
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	c3 = fX
	c4 = fY
aq:
	vs = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vs
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn
	vt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vu = Fn5025(m, vt, c4, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vu
	vv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5007(m, vv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	nf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nf {
		goto ce
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ng
	if ng != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ce:
	nh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nh
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ni = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < ni {
		goto cf
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nj
	if nj != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
cf:
	nk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if nl == nk {
		ag = fz
		ah = nh
		goto e
	}
	nm = 0
	Fn5100(m, nl, nm)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	nn = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < nn {
		goto cg
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = no
	if no != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
cg:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = np
	gX = d
	gY = e
	gZ = nm
	g0 = fz
	g1 = f
	g2 = ad
	g3 = np
	g4 = g
	g5 = ae
	goto az
dk:
	vz = m.Env.PyObject_GetAttr(m, c9, nT)
	a = m.M
	f7 = vz
	goto dl
dm:
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(f9)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < nY {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = nY + 1
e1:
	nZ = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < nZ {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = nZ + 1
e2:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gb
	gd = 2
	ge = b + 48
	n0 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < n0 {
		da = ge
		db = gd
		goto ac
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = n1
	if n1 != 0 {
		da = ge
		db = gd
		goto ac
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	da = ge
	db = gd
	goto ac
dn:
	oa = m.Env.PyErr_Occurred(m)
	a = m.M
	if oa == 0 {
		goto ch
	}
	vH = m.G8
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = m.Env.PyErr_GivenExceptionMatches(m, oa, vI)
	a = m.M
	if vJ != 0 {
		goto e3
	}
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ob
	gr = 262
	gs = ob
	gt = br
	goto Z
ch:
	gi = Fn5033(m, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gi
	if gi != 0 {
		dd = gi
		goto dp
	}
	gr = 262
	gs = 0
	gt = br
	goto Z
e3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ch
dq:
	gj = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	oc = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < oc {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = oc + 1
e4:
	od = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < od {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = od + 1
e5:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gk
	gm = 2
	gn = b + 48
	oe = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < oe {
		de = gn
		df = gm
		goto ae
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = of
	if of != 0 {
		de = gn
		df = gm
		goto ae
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	de = gn
	df = gm
	goto ae
cZ:
	gu = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < ou {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = ou + 1
e6:
	ov = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < ov {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = ov + 1
e7:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gv
	gx = 2
	gy = b + 48
	ow = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < ow {
		di = gy
		dj = gx
		goto X
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = ox
	if ox != 0 {
		di = gy
		dj = gx
		goto X
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
	di = gy
	dj = gx
	goto X
}
