//go:build !arm64 && !amd64

package p9

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p8"
	"unsafe"
)

func Fn368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn327(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[1])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905156+g<<2)+3232))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn791(m, b2)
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
	Fn940(m)
	a = m.M
	Fn780(m, pF+21801, b1, pF+2244)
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
	bh = Fn948(m, rF, 1, et)
	a = m.M
	if bh == et {
		i = eu
		j = e
		k = et
		goto a
	}
	cu = 0
	V = Fn948(m, bh, cu, cu)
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
	iL = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[2])))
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
	bi = Fn948(m, rL, 1, iR)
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
	ar = Fn948(m, bi, 1, cw)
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
	iU = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[3])))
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
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[4])))
	as = Fn769(m, rR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	if as == cx {
		i = aM
		j = e
		k = cx
		goto a
	}
	rS = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[5])))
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
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rZ
	bj = Fn772(m, bK, i7, i6)
	a = m.M
	Fn746(m, ex)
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
	r0 = Fn1026(m, cB, bj)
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
	r3 = m.G16
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = m.Env.PyErr_Format(m, r4, r2+71406, b+64)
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
	rd = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[7])))
	ei = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[8])))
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
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rl
	rm = Fn772(m, bG, h5, h6)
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
	aL = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[9])))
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
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[10])))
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
	bg = Fn948(m, rr, cr, cr)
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
	im = Fn948(m, bg, 1, en)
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
	is = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[11])))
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
	m.Env.PyErr_SetString(m, q8, q6+49079)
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
	p2 = m.G11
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
	gM = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[12])))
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
	qd = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qd
	qe = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[14])))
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
	qf = m.G26
	if U == qf {
		goto bo
	}
	qg = m.G14
	if U == qg {
		goto bo
	}
	qh = m.G5
	if U != qh {
		goto c6
	}
bo:
	qi = m.G26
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
	ap = Fn948(m, qj, bb, bb)
	a = m.M
	if ap == bb {
		ga = b9
		gb = bb
		goto M
	}
	qk = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[12])))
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
	pR = m.G13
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
	pM = m.G16
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	m.Env.PyErr_SetString(m, pN, pL+38840)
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
	pO = m.G11
	if gi == pO {
		goto di
	}
	pP = m.G13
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
	pW = Fn1035(m)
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
	pT = m.G11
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
	pZ = Fn1037(m, E, b+100, b+92)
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
	Fn1036(m, E)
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
	p5 = m.G15
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = Fn804(m, gF, p6)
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
	bw = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[15])))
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
	aq = Fn948(m, qA, bc, bc)
	a = m.M
	if aq == bc {
		ga = d6
		gb = bc
		goto M
	}
	qB = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[16])))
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
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[17])))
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
	qu = m.G26
	if ai == qu {
		goto bw
	}
	qv = m.G14
	if ai == qv {
		goto bw
	}
	qw = m.G5
	if ai != qw {
		goto dw
	}
bw:
	qx = m.G26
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
	qr = m.G25
	if d4 == qr {
		goto u
	}
	qs = m.G27
	if d4 != qs {
		goto dy
	}
	if A != bw {
		goto u
	}
	bx = 0
	goto v
dy:
	qt = m.G33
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
	qQ = m.G21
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
	qS = m.G21
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	m.Env.PyErr_SetObject(m, qT, cc)
	a = m.M
	goto p
dA:
	qU = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[18])))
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
	q0 = m.G11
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
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[19])))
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
	rf = m.G20
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = m.Env.PyErr_GivenExceptionMatches(m, hY, rg)
	a = m.M
	if rh == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dK:
	hZ = Fn783(m, ei)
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
	iw = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[20])))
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
	rA = m.G26
	if N == rA {
		goto bB
	}
	rB = m.G14
	if N == rB {
		goto bB
	}
	rC = m.G5
	if N != rC {
		goto dP
	}
bB:
	rD = m.G26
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
	rH = m.G27
	if iM == rH {
		rI = *(*int32)(unsafe.Add(a, uint32(V)+8))
		cv = rI & 1
		goto O
	}
	rJ = m.G25
	if iM == rJ {
		vV = *(*float64)(unsafe.Add(a, uint32(V)+8))
		cv = base.F64_eq(vV, float64(0))
		goto O
	}
	iN = 0
	rK = m.Env.PyObject_RichCompare(m, V, iL, int32(2))
	a = m.M
	iO = Fn963(m, rK)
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
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[21])))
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
	ez = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[2])))
	jo = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < jo {
		jp = ez
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = jo + 1
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[2])))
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
	sb = m.G11
	if js == sb {
		goto dV
	}
	sc = m.G13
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
	sf = m.G11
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
	sq = m.G13
	if jP == sq {
		goto d2
	}
	sr = m.G11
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
	sT = Fn963(m, sS)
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
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[22])))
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
	sh = m.G15
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = Fn804(m, jC, si)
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
	su = m.G34
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = m.Env.PyErr_Format(m, sv, st+106534, b+16)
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
	jY = 29262
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jX + jY
	sx = m.G34
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = m.Env.PyErr_Format(m, sy, jX+55352, b+32)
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
	jY = 107070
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
	sC = Fn1035(m)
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
	kb = 29262
em:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ka + kb
	sD = m.G34
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_Format(m, sE, ka+55352, b+48)
	a = m.M
	f = cM
	g = d
	h = eP
	goto b
ek:
	kc = 0
	sG = m.T0[eO].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	sH = Fn1038(m, sG, 2)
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
	kb = 107070
	goto em
i:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	tL = m.G27
	tM = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[23])))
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
	lC = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[24])))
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
	kv = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[20])))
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
	sY = m.G26
	if O == sY {
		goto bQ
	}
	sZ = m.G14
	if O == sZ {
		goto bQ
	}
	s0 = m.G5
	if O != s0 {
		goto eu
	}
bQ:
	s1 = m.G26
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
	cR = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[3])))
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
	s6 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[7])))
	eZ = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[4])))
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
	kH = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[5])))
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
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ti
	Y = Fn772(m, aQ, cU, cT)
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
	tk = m.G11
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
	sL = m.G25
	if kl == sL {
		sM = Fn1039(m, at, aN)
		a = m.M
		eW = sM
		goto d9
	}
	sN = m.G27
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
	tr = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[7])))
	e6 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[4])))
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
	k7 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[5])))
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
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = tD
	tE = Fn772(m, aT, cX, cY)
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
	tG = m.G11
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
	s8 = m.G20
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
	e1 = Fn783(m, eZ)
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
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[19])))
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
	tt = m.G20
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
	e8 = Fn783(m, e6)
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
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[19])))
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
	tS = m.G25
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
	tO = m.G27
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
	lG = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[20])))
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
	t4 = m.G26
	if P == t4 {
		goto b4
	}
	t5 = m.G14
	if P == t5 {
		goto b4
	}
	t6 = m.G5
	if P != t6 {
		goto fa
	}
b4:
	t7 = m.G26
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
	ub = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[7])))
	fn = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[27])))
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
	lW = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[28])))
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
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[29])))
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
	vv = m.G51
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
	ud = m.G20
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	uf = m.Env.PyErr_GivenExceptionMatches(m, lU, ue)
	a = m.M
	if uf != 0 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto ca
cb:
	lV = Fn783(m, fn)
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
	Fn1040(m, l1, ac, aY, am)
	a = m.M
	bt = dl
	goto l
j:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nj
	nk = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[7])))
	fL = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[30])))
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
	np = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[31])))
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
	ae = Fn772(m, a3, df, de)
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
	u6 = m.G26
	if ae == u6 {
		goto ce
	}
	u7 = m.G14
	if ae == u7 {
		goto ce
	}
	u8 = m.G5
	if ae != u8 {
		goto fy
	}
ce:
	u9 = m.G26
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
	nI = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[3])))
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
	ve = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[7])))
	fS = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[4])))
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
	nO = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[32])))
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
	ah = Fn772(m, a6, dh, dg)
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
	uz = m.G52
	a1 = *(*int32)(unsafe.Add(a, uint32(uz)))
	uA = m.G51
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
	Fn780(m, fF+21628, c5, fF+2244)
	a = m.M
	Fn941(m, l1, b+92, b+84, b+88)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[33])))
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
	mT = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[34])))
	uN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(uN)+64))
	if mU == 0 {
		goto fR
	}
	uO = m.G1
	uP = m.Env.Py_EnterRecursiveCall(m, uO+14230)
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
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[35])))
	me = 0
	mf = Fn767(m, ur, me, me)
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
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[36])))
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
	uw = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uw
	ux = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[33])))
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
	uE = m.G23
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
	uF = m.G23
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
	uG = m.G23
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
	uS = m.G24
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	m.Env.PyErr_SetString(m, uT, uR+53042)
	a = m.M
	goto aG
fs:
	nm = m.Env.PyErr_Occurred(m)
	a = m.M
	if nm == 0 {
		goto cs
	}
	uW = m.G20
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
	fM = Fn783(m, fL)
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
	vg = m.G20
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
	fU = Fn783(m, fS)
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
	vq = m.G11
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
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[19])))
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
	vx = Fn1041(m, a7, aB)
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
	Fn780(m, dq+21628, 804, dq+2244)
	a = m.M
	Fn941(m, l1, b+96, b+88, b+100)
	a = m.M
	vF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[7])))
	f3 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[27])))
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
	oA = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[28])))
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
	vD = m.G23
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
	vH = m.G20
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = m.Env.PyErr_GivenExceptionMatches(m, oy, vI)
	a = m.M
	if vJ == 0 {
		goto cz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gx:
	oz = Fn783(m, f3)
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
	vP = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vP
	a8 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[39])))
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
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[40])))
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
func Fn3770(m *base.Module, l0 int32) int32 {
	a := m.M
	var Fb, b, Fc, iJ, Fd, Fe, Ff, iK, iL, fQ, gV, iM, iN, iO, iP, iQ int32
	var iR, gW, Fg, Fh, Fi, Fj, gX, iS, gY, iT, Fk, iU, gZ, Fl, iV, Fm int32
	var iW, iX, iY, iZ, i0, i1, i2, g0, au, dX, i3, i4, g1, Fn, Fo, ca int32
	var fR, bk, Fp, Fq, i5, i6, Fr, i7, i8, g2, dY, Fs, Ft, g3, fS, g4 int32
	var g5, fT, fU, g6, g7, fV, g8, Fu, Fv, i9, ja, fW, Fw, fX, jb, jc int32
	var Fx, jd, je, g9, fY, jf, Fy, jg, jh, ha, hb, ji, jj, jk, jl, jm int32
	var hc, hd, he, Fz, FA, FB, jn, FC, jo, FD, jp, jq, FE, dZ, d0, jr int32
	var js, jt, ju, jv, FF, jw, FG, FH, FI, FJ, jx, d1, jy, jz, jA, jB int32
	var FK, FL, jC, FM, FN, hf, FO, jD, jE, jF, jG, jH, FP, FQ, FR, FS int32
	var hg, FT, FU, FV, FW, hh, FX, FY, jI, FZ, F0, F1, F2, F3, F4, F5 int32
	var F6, F7, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh, Gi, Gj, hi, cb int32
	var jJ, jK, Gk, Gl, Gm, jL, jM, jN, fZ, Gn, Go, cc, jO, Gp, Gq, Gr int32
	var jP, jQ, f0, Gs, Gt, Gu, aq, f1, jR, jS, jT, bf, jU, cd, jV, Gv int32
	var Gw, Gx, jW, jX, ce, jY, Gy, Gz, GA, jZ, j0, cf, j1, GB, GC, GD int32
	var j2, j3, cg, j4, GE, GF, GG, j5, j6, j7, j8, j9, GH, hj, GI, bl int32
	var ka, GJ, kb, ch, kc, GK, GL, GM, kd, ke, kf, kg, d2, GN, GO, GP int32
	var kh, GQ, ae, d3, ki, kj, kk, kl, aT, km, ci, kn, GR, GS, GT, ko int32
	var kp, cj, kq, GU, GV, GW, kr, ks, ck, kt, GX, GY, GZ, ku, kv, cl int32
	var kw, G4, Ha, Hb, kx, ky, cm, kz, Hc, Hd, He, kA, kB, kC, kD, kE int32
	var Hf, kF, Hg, bm, kG, Hh, kH, cn, kI, Hi, Hj, Hk, kJ, kK, kL, kM int32
	var kN, Hl, kO, Hm, bn, kP, Hn, kQ, co, kR, Ho, Hp, Hq, kS, kT, kU int32
	var kV, kW, Hr, kX, Hs, bo, kY, Ht, kZ, cp, k0, Hu, Hv, Hw, k1, k2 int32
	var k3, k4, k5, Hx, d4, Hy, bp, k6, Hz, k7, cq, k8, HA, HB, HC, k9 int32
	var la, lb, lc, ld, HD, aU, le, lf, f2, lg, cr, lh, HE, HF, HG, li int32
	var lj, cs, lk, HH, HI, HJ, ll, lm, ln, lo, f3, HK, HL, HM, HN, av int32
	var hk, lp, lq, ct, lr, cu, ls, HO, HP, HQ, lt, lu, cv, lv, HR, HS int32
	var HT, lw, lx, cw, ly, HU, HV, HW, lz, lA, lB, lC, f4, HX, HY, HZ int32
	var H0, aw, hl, lD, lE, cx, lF, cy, lG, H1, H2, H3, lH, lI, cz, lJ int32
	var H4, H5, H6, lK, lL, cA, lM, H7, H8, H9, lN, lO, lP, lQ, lR, Ia int32
	var hm, Ib, bq, lS, Ic, lT, cB, lU, Id, Ie, If, lV, lW, lX, lY, hn int32
	var Ig, Ih, ax, ho, lZ, l1, cC, l2, cD, l3, Ii, Ij, Ik, l4, l5, cE int32
	var l6, Il, Im, In, l7, l8, cF, l9, Io, Ip, Iq, ma, mb, mc, md, me int32
	var Ir, mf, Is, br, mg, It, mh, cG, mi, Iu, Iv, Iw, mj, mk, ml, mm int32
	var mn, Ix, mo, Iy, bs, mp, Iz, mq, cH, mr, IA, IB, IC, ms, mt, mu int32
	var mv, mw, ID, f5, IE, bt, mx, IF, my, cI, mz, IG, IH, II, mA, mB int32
	var mC, mD, f6, IJ, IK, IL, IM, ay, hp, mE, mF, cJ, mG, cK, mH, IN int32
	var IO, IP, mI, mJ, cL, mK, IQ, IR, IS, mL, mM, cM, mN, IT, IU, IV int32
	var mO, mP, mQ, mR, hq, IW, IX, IY, aV, mS, mT, f7, mU, cN, mV, IZ int32
	var I0, I1, mW, mX, cO, mY, I2, I3, I4, mZ, m0, m1, m2, m3, I5, m4 int32
	var I6, bu, m5, I7, m6, cP, m7, I8, I9, Ja, m8, m9, na, nb, nc, Jb int32
	var nd, Jc, bv, ne, Jd, nf, cQ, ng, Je, Jf, Jg, nh, ni, nj, nk, nl int32
	var Jh, nm, Ji, bw, nn, Jj, no, cR, np, Jk, Jl, Jm, nq, nr, ns, nt int32
	var nu, Jn, nv, Jo, bx, nw, Jp, nx, cS, ny, Jq, Jr, Js, nz, nA, nB int32
	var nC, nD, Jt, nE, Ju, by, nF, Jv, nG, cT, nH, Jw, Jx, Jy, nI, nJ int32
	var nK, nL, nM, Jz, nN, JA, bz, nO, JB, nP, cU, nQ, JC, JD, JE, nR int32
	var nS, nT, nU, nV, JF, nW, JG, bA, nX, JH, nY, cV, nZ, JI, JJ, JK int32
	var n0, n1, n2, n3, n4, JL, n5, JM, bB, n6, JN, n7, cW, n8, JO, JP int32
	var JQ, n9, oa, ob, oc, od, JR, hr, JS, bC, oe, JT, of, cX, og, JU int32
	var JV, JW, oh, oi, oj, ok, f8, JX, JY, JZ, J0, az, hs, ol, om, cY int32
	var on, cZ, oo, J1, J2, J3, op, oq, c0, or, J4, J5, J6, os, ot, c1 int32
	var ou, J7, J8, J9, ov, ow, ox, oy, oz, Ka, ht, Kb, bD, oA, Kc, oB int32
	var c2, oC, Kd, Ke, Kf, oD, oE, oF, oG, c3, Kg, Kh, Ki, Kj, Kk, c4 int32
	var d5, Kl, Km, Kn, Ko, hu, oH, c5, Kp, Kq, Kr, oI, oJ, oK, oL, oM int32
	var oN, Ks, d6, Kt, bE, oO, Ku, oP, c6, oQ, Kv, Kw, Kx, bF, oR, oS int32
	var oT, oU, Ky, Kz, c7, hv, hw, KA, KB, bG, oV, c8, oW, oX, oY, oZ int32
	var o0, c9, f9, o1, KC, KD, KE, o2, o3, KF, KG, aW, KH, KI, KJ, KK int32
	var o4, o5, o6, hx, o7, o8, o9, pa, KL, KM, bH, pb, KN, pc, da, pd int32
	var KO, KP, KQ, pe, pf, pg, ph, pi, KR, KS, bI, pj, KT, pk, db, pl int32
	var KU, KV, KW, pm, pn, po, pp, KX, KY, dc, pq, am, pr, ps, pt, h int32
	var bJ, pu, pv, l, dd, d7, hy, pw, KZ, K0, c, bK, px, K1, K2, py int32
	var pz, hz, i, de, g, pA, pB, K3, K4, K5, pC, pD, K6, K7, K8, pE int32
	var pF, K9, La, Lb, pG, pH, Lc, Ld, Le, pI, pJ, Lf, Lg, Lh, pK, pL int32
	var Li, Lj, Lk, pM, pN, Ll, Lm, Ln, pO, pP, Lo, Lp, Lq, pQ, pR, Lr int32
	var Ls, Lt, pS, pT, Lu, Lv, Lw, pU, pV, Lx, Ly, Lz, pW, pX, LA, LB int32
	var LC, pY, pZ, LD, LE, LF, p0, p1, LG, LH, LI, p2, p3, LJ, LK, LL int32
	var p4, p5, LM, LN, LO, p6, p7, LP, LQ, LR, p8, p9, LS, LT, LU, qa int32
	var qb, LV, LW, LX, qc, qd, LY, LZ, L0, qe, qf, L3, L5, L7, qg, qh int32
	var Ma, Mb, Mc, qi, qj, Md, Me, Mf, qk, ql, Mg, Mh, Mi, qm, qn, Mj int32
	var Mk, Ml, qo, qp, Mm, Mn, Mo, qq, qr, Mp, Mq, Mr, qs, qt, Ms, Mt int32
	var Mu, qu, qv, Mv, Mw, Mx, qw, qx, My, Mz, MA, qy, qz, MB, MC, MD int32
	var qA, qB, ME, MF, MG, qC, qD, MH, MI, MJ, qE, qF, MK, ML, MM, qG int32
	var qH, MN, MO, MP, qI, qJ, MQ, MR, MS, qK, qL, MT, MU, MV, qM, qN int32
	var MW, MX, MY, qO, qP, MZ, M0, M1, qQ, qR, M2, M3, M4, qS, qT, M5 int32
	var M6, M7, ga, d8, M8, M9, Na, Nb, an, Nc, gb, Nd, Ne, qU, Nf, Ng int32
	var df, Nh, Ni, d9, qV, qW, qX, qY, qZ, q0, hA, hB, Nj, Nk, Nl, dg int32
	var Nm, Nn, ea, q1, q2, q3, q4, q5, q6, No, Np, eb, Nq, Nr, Ns, q7 int32
	var Nt, Nu, q8, q9, ra, bg, rb, rc, Nv, Nw, Nx, gc, ec, Ny, Nz, NA int32
	var NB, a5, NC, ed, ND, NE, NF, rd, NG, NH, re, ee, rf, rg, bh, rh int32
	var ri, NI, NJ, NK, gd, ef, NL, NM, NN, NO, a6, NP, eg, NQ, NR, NS int32
	var rj, NT, NU, rk, eh, rl, rm, bi, rn, ro, NV, NW, NX, ge, ei, NY int32
	var NZ, N0, N1, a7, N2, ej, N3, N4, N5, rp, N6, N7, rq, ek, rr, rs int32
	var aL, rt, ru, N8, N9, Oa, rv, rw, Ob, Oc, Od, rx, ry, Oe, Of, Og int32
	var rz, rA, Oh, Oi, Oj, hC, el, Ok, Ol, Om, On, aX, Oo, Op, em, Oq int32
	var Or, Os, rB, Ot, Ou, rC, en, rD, rE, w, rF, rG, Ov, Ow, Ox, rH int32
	var rI, Oy, Oz, OA, rJ, rK, OB, OC, OD, rL, rM, OE, OF, OG, rN, rO int32
	var OH, OI, OJ, rP, rQ, OK, OL, OM, rR, rS, ON, OO, OP, rT, rU, OQ int32
	var OR, OS, rV, rW, OT, OU, OV, rX, rY, OW, OX, OY, rZ, r0, OZ, O0 int32
	var O1, r1, r2, O2, O3, O4, r3, r4, O5, O6, O7, r5, r6, O8, O9, Pa int32
	var r7, r8, Pb, Pc, Pd, r9, sa, Pe, Pf, Pg, sb, sc, Ph, Pi, Pj, sd int32
	var se, Pk, Pl, Pm, sf, sg, Pn, Po, Pp, sh, si, Pq, Pr, Ps, sj, sk int32
	var Pt, Pu, Pv, sl, sm, Pw, Px, Py, sn, so, Pz, PA, PB, sp, sq, PC int32
	var PD, PE, sr, ss, PF, PG, PH, st, su, PI, PJ, PK, sv, sw, PL, PM int32
	var PN, eo, sx, PO, PP, PQ, PR, S, PS, PT, PU, sy, sz, PV, PW, ep int32
	var PX, sA, sB, sC, sD, PY, PZ, P0, dh, P1, P2, eq, sE, sF, sG, sH int32
	var sI, hD, hE, P3, P4, P5, di, hF, P6, P7, er, sJ, sK, sL, sM, sN int32
	var sO, sP, P8, P9, es, Qa, Qb, Qc, sQ, Qd, Qe, sR, sS, sT, et, Qf int32
	var Qg, aY, Qh, Qi, Qj, Qk, sU, eu, sV, sW, sX, Ql, Qm, dj, Qn, Qo int32
	var ev, gf, bL, sY, sZ, s0, s1, Qp, Qq, Qr, s2, Qs, Qt, s3, ew, s4 int32
	var s5, aO, s6, Qu, Qv, Qw, s7, Qx, Qy, Qz, s8, QA, QB, QC, s9, QD int32
	var QE, QF, ex, hG, QG, QH, QI, QJ, aZ, QK, QL, hH, ta, ey, QM, QN int32
	var QO, tb, QP, QQ, tc, hI, td, te, tf, aP, tg, th, QR, QS, QT, hJ int32
	var ti, QU, QV, QW, aA, tj, tk, QX, QY, QZ, tl, tm, Q0, Q1, Q2, tn int32
	var to, Q3, Q4, Q5, tp, tq, Q6, Q7, Q8, tr, ts, Q9, Ra, Rb, gg, ez int32
	var Rc, Rd, Re, Rf, a0, Rg, tt, tu, tv, tw, tx, ty, Rh, Ri, Rj, tz int32
	var Rk, Rl, tA, tB, tC, x, tD, tE, Rm, Rn, Ro, tF, tG, Rp, Rq, Rr int32
	var tH, tI, Rs, Rt, Ru, tJ, tK, Rv, Rw, Rx, tL, tM, Ry, Rz, RA, tN int32
	var tO, RB, RC, RD, tP, tQ, RE, RF, RG, tR, tS, RH, RI, RJ, tT, tU int32
	var RK, RL, RM, tV, tW, RN, RO, RP, tX, tY, RQ, RR, RS, tZ, t0, RT int32
	var RU, RV, t1, t2, RW, RX, RY, t3, t4, RZ, R0, R1, t5, t6, R2, R3 int32
	var R4, t7, t8, R5, R6, R7, t9, ua, R8, R9, Sa, ub, uc, Sb, Sc, Sd int32
	var ud, ue, Se, Sf, Sg, uf, ug, Sh, Si, Sj, uh, ui, Sk, Sl, Sm, uj int32
	var uk, Sn, So, Sp, ul, um, Sq, Sr, Ss, un, uo, St, Su, Sv, up, uq int32
	var Sw, Sx, Sy, ur, us, Sz, SA, SB, gh, eA, SC, SD, SE, SF, ac, SG int32
	var hK, SH, SI, ut, SJ, SK, eB, SL, hL, uu, uv, uw, SM, SN, SO, dk int32
	var SP, SQ, eC, hM, ux, uy, uz, uA, uB, hN, SR, SS, ST, dl, SU, SV int32
	var eD, uC, uD, uE, uF, uG, uH, SW, SX, eE, SY, SZ, S0, uI, S1, S2 int32
	var uJ, uK, uL, a1, uM, S3, S4, S5, S6, aB, uN, uO, S7, S8, S9, uP int32
	var uQ, Ta, Tb, Tc, uR, uS, Td, Te, Tf, uT, uU, Tg, Th, Ti, uV, uW int32
	var Tj, Tk, Tl, gi, eF, Tm, Tn, To, Tp, aQ, Tq, Tr, hO, uX, uY, uZ int32
	var u0, u1, u2, u3, Ts, Tt, Tu, u4, Tv, Tw, u5, hP, u6, u7, a2, u8 int32
	var Tx, Ty, Tz, TA, aC, u9, va, TB, TC, TD, vb, vc, TE, TF, TG, vd int32
	var ve, TH, TI, TJ, vf, vg, TK, TL, TM, gj, eG, TN, TO, TP, TQ, aR int32
	var TR, TS, hQ, vh, vi, vj, vk, vl, vm, vn, TT, TU, TV, vo, TW, TX int32
	var vp, eH, vq, vr, R, vs, TY, TZ, T0, vt, T1, T2, T3, vu, T4, T5 int32
	var T6, vv, T7, T8, T9, vw, Ua, Ub, Uc, vx, Ud, Ue, Uf, vy, Ug, Uh int32
	var Ui, vz, Uj, Uk, Ul, vA, Um, Un, Uo, vB, Up, Uq, Ur, vC, Us, Ut int32
	var Uu, vD, Uv, Uw, Ux, vE, Uy, Uz, UA, eI, hR, UB, UC, UD, UE, af int32
	var UF, UG, UH, vF, UI, UJ, dm, UK, UL, eJ, vG, vH, vI, vJ, vK, UM int32
	var UN, UO, dn, UP, UQ, eK, hS, vL, vM, vN, vO, vP, vQ, UR, US, eL int32
	var UT, UU, UV, vR, UW, UX, vS, vT, vU, z, vV, vW, UY, UZ, U0, vX int32
	var vY, U1, U2, U3, vZ, v0, U4, U5, U6, v1, v2, U7, U8, U9, v3, v4 int32
	var Va, Vb, Vc, v5, v6, Vd, Ve, Vf, v7, v8, Vg, Vh, Vi, v9, wa, Vj int32
	var Vk, Vl, wb, wc, Vm, Vn, Vo, wd, we, Vp, Vq, Vr, wf, wg, Vs, Vt int32
	var Vu, wh, wi, Vv, Vw, Vx, wj, wk, Vy, Vz, VA, wl, wm, VB, VC, VD int32
	var wn, wo, VE, VF, VG, wp, wq, VH, VI, VJ, wr, ws, VK, VL, VM, wt int32
	var wu, VN, VO, VP, wv, ww, VQ, VR, VS, wx, wy, VT, VU, VV, wz, wA int32
	var VW, VX, VY, wB, wC, VZ, V0, V1, wD, wE, V2, V3, V4, wF, wG, V5 int32
	var V6, V7, wH, wI, V8, V9, Wa, wJ, wK, Wb, Wc, Wd, eM, wL, We, Wf int32
	var Wg, Wh, T, Wi, Wj, Wk, wM, wN, Wl, Wm, eN, Wn, wO, wP, wQ, Wo int32
	var Wp, Wq, do, Wr, Ws, eO, hT, wR, wS, wT, wU, wV, Wt, Wu, Wv, dp int32
	var Ww, Wx, eP, wW, wX, wY, wZ, w0, w1, Wy, Wz, eQ, WA, WB, WC, w2 int32
	var WD, WE, w3, w4, w5, A, w6, WF, WG, WH, w7, WI, WJ, WK, w8, WL int32
	var WM, WN, w9, WO, WP, WQ, xa, WR, WS, WT, xb, WU, WV, WW, xc, WX int32
	var WY, WZ, xd, W0, W1, W2, xe, W3, W4, W5, xf, W6, W7, W8, xg, W9 int32
	var Xa, Xb, xh, Xc, Xd, Xe, xi, Xf, Xg, Xh, xj, Xi, Xj, Xk, xk, Xl int32
	var Xm, Xn, xl, Xo, Xp, Xq, xm, Xr, Xs, Xt, xn, Xu, Xv, Xw, xo, Xx int32
	var Xy, Xz, xp, XA, XB, XC, xq, XD, XE, XF, xr, XG, XH, XI, xs, XJ int32
	var XK, XL, xt, XM, XN, XO, xu, XP, XQ, XR, xv, XS, XT, XU, eR, hU int32
	var XV, XW, XX, XY, ag, XZ, X0, X1, xw, X2, X3, eS, X4, xx, xy, xz int32
	var X5, X6, X7, dq, X8, X9, eT, xA, xB, xC, xD, xE, Ya, Yb, Yc, dr int32
	var Yd, Ye, eU, hV, xF, xG, xH, xI, xJ, xK, Yf, Yg, eV, Yh, Yi, Yj int32
	var xL, Yk, Yl, xM, xN, xO, B, xP, xQ, Ym, Yn, Yo, xR, xS, Yp, Yq int32
	var Yr, xT, xU, Ys, Yt, Yu, xV, xW, Yv, Yw, Yx, xX, xY, Yy, Yz, YA int32
	var xZ, x0, YB, YC, YD, x1, x2, YE, YF, YG, x3, x4, YH, YI, YJ, x5 int32
	var x6, YK, YL, YM, x7, x8, YN, YO, YP, x9, ya, YQ, YR, YS, yb, yc int32
	var YT, YU, YV, yd, ye, YW, YX, YY, yf, yg, YZ, Y0, Y1, yh, yi, Y2 int32
	var Y3, Y4, yj, yk, Y5, Y6, Y7, yl, ym, Y8, Y9, Za, yn, yo, Zb, Zc int32
	var Zd, yp, yq, Ze, Zf, Zg, yr, ys, Zh, Zi, Zj, yt, yu, Zk, Zl, Zm int32
	var yv, yw, Zn, Zo, Zp, yx, yy, Zq, Zr, Zs, yz, yA, Zt, Zu, Zv, yB int32
	var yC, Zw, Zx, Zy, yD, yE, Zz, ZA, ZB, eW, yF, ZC, ZD, ZE, ZF, U int32
	var ZG, ZH, ZI, yG, yH, ZJ, ZK, eX, ZL, yI, yJ, yK, ZM, ZN, ZO, ds int32
	var ZP, ZQ, eY, hW, yL, yM, yN, yO, yP, ZR, ZS, ZT, dt, ZU, ZV, eZ int32
	var yQ, yR, yS, yT, yU, yV, ZW, ZX, e0, ZY, ZZ, Z0, yW, Z1, Z2, yX int32
	var yY, yZ, C, y0, Z3, Z4, Z5, y1, Z6, Z7, Z8, y2, Z9, aaa, aab, y3 int32
	var aac, aad, aae, y4, aaf, aag, aah, y5, aai, aaj, aak, y6, aal, aam, aan, y7 int32
	var aao, aap, aaq, y8, aar, aas, aat, y9, aau, aav, aaw, za, aax, aay, aaz, zb int32
	var aaA, aaB, aaC, zc, aaD, aaE, aaF, zd, aaG, aaH, aaI, ze, aaJ, aaK, aaL, zf int32
	var aaM, aaN, aaO, zg, aaP, aaQ, aaR, zh, aaS, aaT, aaU, zi, aaV, aaW, aaX, zj int32
	var aaY, aaZ, aa0, zk, aa1, aa2, aa3, zl, aa4, aa5, aa6, zm, aa7, aa8, aa9, zn int32
	var aba, abb, abc, zo, abd, abe, abf, zp, abg, abh, abi, e1, hX, abj, abk, abl int32
	var abm, ah, abn, abo, abp, zq, abq, abr, e2, abs, zr, zs, zt, abt, abu, abv int32
	var du, abw, abx, e3, zu, zv, zw, zx, zy, aby, abz, abA, dv, abB, abC, e4 int32
	var hY, zz, zA, zB, zC, zD, zE, abD, abE, e5, abF, abG, abH, zF, abI, abJ int32
	var zG, zH, zI, y, zJ, zK, abK, abL, abM, zL, zM, abN, abO, abP, zN, zO int32
	var abQ, abR, abS, zP, zQ, abT, abU, abV, zR, zS, abW, abX, abY, zT, zU, abZ int32
	var ab0, ab1, zV, zW, ab2, ab3, ab4, zX, zY, ab5, ab6, ab7, zZ, z0, ab8, ab9 int32
	var aca, z1, z2, acb, acc, acd, z3, z4, ace, acf, acg, z5, ach, aci, acj, z6 int32
	var ack, acl, acm, z7, acn, aco, acp, z8, acq, acr, acs, z9, act, acu, acv, Aa int32
	var acw, acx, acy, Ab, acz, acA, acB, Ac, acC, acD, acE, Ad, acF, acG, acH, Ae int32
	var acI, acJ, acK, Af, acL, acM, acN, Ag, acO, acP, acQ, Ah, acR, acS, acT, Ai int32
	var acU, acV, acW, Aj, acX, acY, acZ, e6, hZ, ac0, ac1, ac2, ac3, ai, ac4, ac5 int32
	var ac6, Ak, ac7, ac8, e7, ac9, Al, Am, An, ada, adb, adc, dw, add, ade, e8 int32
	var h0, Ao, Ap, Aq, Ar, As, adf, adg, adh, dx, adi, adj, e9, At, Au, Av int32
	var Aw, Ax, Ay, adk, adl, fa, adm, adn, ado, Az, adp, adq, AA, AB, AC, D int32
	var AD, adr, ads, adt, AE, adu, adv, adw, AF, adx, ady, adz, AG, adA, adB, adC int32
	var AH, adD, adE, adF, AI, adG, adH, adI, AJ, adJ, adK, adL, AK, adM, adN, adO int32
	var AL, adP, adQ, adR, AM, adS, adT, adU, AN, adV, adW, adX, AO, adY, adZ, ad0 int32
	var AP, ad1, ad2, ad3, AQ, ad4, ad5, ad6, AR, ad7, ad8, ad9, AS, aea, aeb, aec int32
	var AT, aed, aee, aef, AU, aeg, aeh, aei, AV, aej, aek, ael, AW, aem, aen, aeo int32
	var AX, aep, aeq, aer, AY, aes, aet, aeu, AZ, aev, aew, aex, A0, aey, aez, aeA int32
	var A1, aeB, aeC, aeD, A2, aeE, aeF, aeG, fb, h1, aeH, aeI, aeJ, aeK, aj, aeL int32
	var aeM, aeN, A3, aeO, aeP, fc, aeQ, A4, A5, A6, aeR, aeS, aeT, dy, aeU, aeV int32
	var fd, A7, A8, A9, Ba, Bb, aeW, aeX, aeY, dz, aeZ, ae0, fe, h2, Bc, Bd int32
	var Be, Bf, Bg, Bh, ae1, ae2, ff, ae3, ae4, ae5, Bi, ae6, ae7, Bj, Bk, Bl int32
	var E, Bm, ae8, ae9, afa, Bn, afb, afc, afd, Bo, afe, aff, afg, Bp, afh, afi int32
	var afj, Bq, afk, afl, afm, Br, afn, afo, afp, Bs, afq, afr, afs, Bt, aft, afu int32
	var afv, Bu, afw, afx, afy, Bv, afz, afA, afB, Bw, afC, afD, afE, Bx, afF, afG int32
	var afH, By, afI, afJ, afK, Bz, afL, afM, afN, BA, afO, afP, afQ, BB, afR, afS int32
	var afT, BC, afU, afV, afW, BD, afX, afY, afZ, BE, af0, af1, af2, BF, af3, af4 int32
	var af5, BG, af6, af7, af8, BH, af9, aga, agb, BI, agc, agd, age, BJ, agf, agg int32
	var agh, BK, agi, agj, agk, BL, agl, agm, agn, fg, h3, ago, agp, agq, agr, ak int32
	var ags, agt, agu, BM, agv, agw, fh, agx, BN, BO, BP, agy, agz, agA, dA, agB int32
	var agC, fi, h4, BQ, BR, BS, BT, BU, agD, agE, agF, dB, agG, agH, fj, BV int32
	var BW, BX, BY, BZ, B0, agI, agJ, fk, agK, agL, agM, B1, agN, agO, B2, B3 int32
	var B4, F, B5, agP, agQ, agR, B6, agS, agT, agU, B7, agV, agW, agX, B8, agY int32
	var agZ, ag0, B9, ag1, ag2, ag3, Ca, ag4, ag5, ag6, Cb, ag7, ag8, ag9, Cc, aha int32
	var ahb, ahc, Cd, ahd, ahe, ahf, Ce, ahg, ahh, ahi, Cf, ahj, ahk, ahl, Cg, ahm int32
	var ahn, aho, Ch, ahp, ahq, ahr, Ci, ahs, aht, ahu, Cj, ahv, ahw, ahx, Ck, ahy int32
	var ahz, ahA, Cl, ahB, ahC, ahD, Cm, ahE, ahF, ahG, Cn, ahH, ahI, ahJ, Co, ahK int32
	var ahL, ahM, Cp, ahN, ahO, ahP, Cq, ahQ, ahR, ahS, Cr, ahT, ahU, ahV, Cs, ahW int32
	var ahX, ahY, Ct, ahZ, ah0, ah1, Cu, ah2, ah3, ah4, fl, h5, ah5, ah6, ah7, ah8 int32
	var al, ah9, aia, aib, Cv, aic, aid, fm, aie, Cw, Cx, Cy, aif, aig, aih, dC int32
	var aii, aij, fn, Cz, CA, CB, CC, CD, aik, ail, aim, dD, ain, aio, fo, h6 int32
	var CE, CF, CG, CH, CI, CJ, aip, aiq, fp, air, ais, ait, CK, aiu, aiv, CL int32
	var CM, CN, a3, CO, aiw, aix, aiy, CP, aiz, aiA, aiB, CQ, aiC, aiD, aiE, fq int32
	var h7, aiF, aiG, aiH, aiI, a4, aiJ, aiK, h8, CR, fr, aiL, aiM, aiN, CS, aiO int32
	var aiP, CT, fs, CU, CV, aiQ, aiR, ft, aiS, aiT, dE, CW, CX, CY, a8, CZ int32
	var aiU, aiV, aiW, C0, aiX, aiY, aiZ, fu, h9, ai0, ai1, ai2, ai3, bM, ai4, fv int32
	var bN, C1, C2, C3, C4, ai5, ai6, ai7, C5, ai8, ai9, C6, fw, C7, C8, a9 int32
	var C9, aja, ajb, ajc, Da, ajd, aje, ajf, fx, ia, ajg, ajh, aji, ajj, ba, ajk int32
	var fy, ajl, ajm, ajn, Db, ajo, ajp, Dc, ib, Dd, De, bb, Df, ajq, ajr, ajs int32
	var Dg, ajt, aju, ajv, fz, ic, ajw, ajx, ajy, ajz, bc, ajA, fA, ajB, ajC, ajD int32
	var Dh, ajE, ajF, Di, fB, Dj, Dk, ajG, ajH, bj, ajI, Dl, Dm, Dn, Do, ajJ int32
	var ajK, ajL, fC, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, dF, Dx, Dy, ajM, ajN int32
	var ajO, fD, Dz, DA, id, fE, DB, DC, DD, ao, ap, DE, gk, gl, gm, gn int32
	var aS, dG, N, dH, dI, dJ, ad, dK, dL, bO, ie, ig, ih, DF, DG, DH int32
	var DI, DJ, DK, DL, dM, ii, ij, O, dN, ik, il, gp, aM, aN, DM, aD int32
	var aE, aF, aG, V, W, X, Y, Z, DN, dO, dP, DO, DP, DQ, DR, DS int32
	var im, H, DT, fF, fG, fH, DU, DV, DW, DX, bP, bQ, bR, bS, bT, DY int32
	var in, DZ, D0, D1, D2, D3, D4, gq, dQ, dR, ar, as, at, D5, D6, D7 int32
	var D8, io, ip, D9, Ea, Eb, Ec, bd, iq, ir, is, gr, G, gs, Ed, Ee int32
	var Ef, it, bU, bV, bW, bX, bY, bZ, Eg, Eh, Ei, Ej, Ek, b0, El, Em int32
	var aa, ab, En, dS, dT, dU, dV, iu, I, J, K, L, b1, P, Q, aH int32
	var aI, aJ, aK, Eo, Ep, Eq, Er, Es, Et, Eu, Ev, Ew, Ex, Ey, Ez, EA int32
	var EB, gt, gu, gv, gw, gx, gy, gz, gA, EC, ED, EE, EF, EG, dW, k int32
	var n, o, p, j, q, r, s, t, u, v, EH, EI, EJ, EK, iv, iw int32
	var ix, iy, iz, iA, iB, iC, iD, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var EL, EM, fI, fJ, fK, fL, fM, fN, fO, fP, gK, gL, gM, gN, gO, gP int32
	var gQ, gR, gS, EN, EO, b2, b3, b4, b5, b6, b7, b8, b9, EP, EQ, ER int32
	var ES, ET, EU, EV, EW, EX, EY, gT, EZ, E0, E1, ajP, ajQ, ajR, iE, iF int32
	var E2, E3, E4, E5, d, e, f, ajS, E6, ajT, ajU, iG, E7, gU, ajV, E8 int32
	var E9, ajW, ajX, ajY, ajZ, be, aj0, aj1, Fa, iH, iI int32
	var aj2, aj3, aj4, aj5, aj6, aj7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Fk, Nc, NC, NP, N2, Oo, Op, PS, QK, Rg, SG, Tq, TR, UF, Wi, XZ
	_, _, _, _, _, _, _, _, _, _, _ = ZG, abn, ac4, aeL, ags, ah9, aiJ, ai4, ajk, ajA, ajI
	Fb = m.G0
	b = Fb - 256
	m.G0 = b
	Fc = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[41])))
	if iJ == 0 {
		goto eu
	}
	if iJ != l0 {
		goto ev
	}
	iH = 0
	iI = b
aL:
	m.G0 = iI + 256
	return iH
eu:
	iK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iK {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iK + 1
ew:
	iL = m.G1
	*(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[41]))) = l0
	fQ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[42]))) = fQ
	gV = 0
	if fQ != 0 {
		goto ex
	}
	d = b
	e = gV
	f = 1
a:
	ajS = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(ajS)+uint32(_consts[41])))
	if E6 == 0 {
		goto ey
	}
	ajT = m.G1
	ajU = *(*int32)(unsafe.Add(a, uint32(ajT)+uint32(_consts[42])))
	if e^1|base.B2i32(ajU == 0) != 0 {
		gU = E6
		goto ez
	}
	iG = m.G1
	Fn3811(m, iG+21095, f, iG+1634)
	a = m.M
	E7 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[41])))
	if E7 == 0 {
		be = d
		goto A
	}
	gU = E7
ez:
	ajV = m.G1
	*(*int32)(unsafe.Add(a, uint32(ajV)+uint32(_consts[41]))) = 0
	E8 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < E8 {
		be = d
		goto A
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = E9
	if E9 != 0 {
		be = d
		goto A
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
	be = d
A:
	aj0 = m.G1
	aj1 = *(*int32)(unsafe.Add(a, uint32(aj0)+uint32(_consts[41])))
	if aj1 != 0 {
		goto eA
	}
	Fa = -1
eB:
	iH = Fa
	iI = be
	goto aL
ev:
	Fd = m.G1
	Fe = m.G6
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	m.Env.PyErr_SetString(m, Ff, Fd+101777)
	a = m.M
	iH = -1
	iI = b
	goto aL
ex:
	iM = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < iM {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = iM + 1
eC:
	iN = m.G1
	iO = m.Env.PyImport_AddModuleRef(m, iN+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[43]))) = iO
	if iO == 0 {
		d = b
		e = gV
		f = 1
		goto a
	}
	iP = m.G1
	iQ = m.Env.PyImport_AddModuleRef(m, iP+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[44]))) = iQ
	if iQ == 0 {
		d = b
		e = gV
		f = 1
		goto a
	}
	iR = 0
	gW = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[41])))
	Fh = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[43])))
	Fi = m.Env.PyObject_SetAttrString(m, Fg, gW+88218, Fh)
	a = m.M
	if !(iR <= Fi) {
		d = b
		e = iR
		f = 1
		goto a
	}
	Fj = m.G7
	gX = *(*int32)(unsafe.Add(a, uint32(Fj)))
	if gX&-65536 == 51314688 {
		goto eD
	}
	iS = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(gX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(gX)>>(uint(iS)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	gY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gY + 21100
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gY + 57751
	iT = b + 48
	Fk = m.Env.PyOS_snprintf(m, iT, int32(200), gY+79204, b+iS)
	a = m.M
	iU = 1
	gZ = 0
	Fl = m.Env.PyErr_WarnEx(m, gZ, iT, iU)
	a = m.M
	if Fl < gZ {
		d = b
		e = gZ
		f = iU
		goto a
	}
eD:
	iV = 0
	Fm = m.G1
	iW = m.Env.PyTuple_New(m, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[45]))) = iW
	if iW == 0 {
		d = b
		e = iV
		f = 1
		goto a
	}
	iX = 0
	iY = m.G1
	iZ = m.Env.PyBytes_FromStringAndSize(m, iY+107070, iX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[46]))) = iZ
	if iZ == 0 {
		d = b
		e = iX
		f = 1
		goto a
	}
	i0 = 0
	i1 = m.G1
	i2 = m.Env.PyUnicode_FromStringAndSize(m, i1+107070, i0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[47]))) = i2
	if i2 == 0 {
		d = b
		e = i0
		f = 1
		goto a
	}
	g0 = 0
	au = m.Env.PyBytes_FromStringAndSize(m, g0, int32(53269))
	a = m.M
	if au == g0 {
		d = b
		e = g0
		f = 1
		goto a
	}
	dX = au + 16
	i3 = 0
	i4 = i3
	g1 = i3
eE:
	Fn = m.G1
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(Fn+287024+g1))))
	ca = i4
	fR = Fo | 65280
	bk = g1 + 1
eF:
	if fR&1 == 0 {
		goto eG
	}
	Fp = m.G1
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(Fp+287024+bk))))
	*(*uint8)(unsafe.Add(a, uint32(dX+ca))) = uint8(Fq)
	i5 = 1
	fT = ca + i5
	fU = bk + i5
eH:
	if 53269 <= uint32(fT) {
		goto eI
	}
	if fR&512 == 0 {
		i4 = fT
		g1 = fU
		goto eE
	}
	ca = fT
	fR = int32(uint32(fR) >> 1)
	bk = fU
	goto eF
eI:
	if fU != 15990 {
		goto eJ
	}
	g6 = 0
	g7 = g6
	fV = g6
	g8 = g6
eK:
	Fu = m.G1
	Fv = int32(*(*uint16)(unsafe.Add(a, uint32(Fu+285136+fV))))
	i9 = Fv & 4095
	ja = 0
	fW = m.Env.PyUnicode_DecodeUTF8(m, dX+g7, i9, ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fW
	if fW == ja {
		fX = fW
		goto aM
	}
	if uint32(g8) < 119 {
		fX = fW
		goto aM
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fX = Fw
aM:
	if fX != 0 {
		goto eL
	}
	jb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jb {
		goto aN
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jc
	if jc != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aN:
	d = b
	e = 0
	f = 1
	goto a
eG:
	i6 = bk + 2
	Fr = m.G1
	i7 = Fr + 287024 + bk
	i8 = int32(*(*int8)(unsafe.Add(a, uint32(i7))))
	g2 = i8 & 255
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(i7+1))))
	if i8 <= -1 {
		goto eM
	}
	g3 = i6
	fS = dY
	g4 = g2
aO:
	g5 = fS + 3
	if g5 == 0 {
		goto eN
	}
	base.MemoryCopy(m, dX+ca, dX+(ca-(g4+fS))+-3, g5)
eN:
	fT = g5 + ca
	fU = g3
	goto eH
eM:
	if !(base.I32_extend8_s(dY) < 0) {
		g3 = i6
		fS = dY & 31
		g4 = dY<<2&384 + g2
		goto aO
	}
	Fs = m.G1
	Ft = int32(*(*uint8)(unsafe.Add(a, uint32(Fs+287024+bk+2))))
	g3 = bk + 3
	fS = Ft
	g4 = dY<<7&16256 + g2
	goto aO
aP:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	d = b
	e = E4
	f = E5
	goto a
eJ:
	ajP = m.G1
	ajQ = m.G6
	ajR = *(*int32)(unsafe.Add(a, uint32(ajQ)))
	m.Env.PyErr_SetString(m, ajR, ajP+77708)
	a = m.M
	iE = 0
	iF = 1
	E2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < E2 {
		d = b
		e = iE
		f = iF
		goto a
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = E3
	if E3 != 0 {
		d = b
		e = iE
		f = iF
		goto a
	}
	E4 = iE
	E5 = iF
	goto aP
eO:
	g9 = jd
	fY = -132
eP:
	jf = m.G1
	Fy = int32(*(*uint16)(unsafe.Add(a, uint32(jf+286880+fY+132))))
	jg = Fy & 1023
	jh = m.Env.PyBytes_FromStringAndSize(m, dX+g9, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jf+936772+fY+2288))) = jh
	if jh != 0 {
		goto eQ
	}
	ha = 0
	hb = 1
	ji = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ji {
		d = b
		e = ha
		f = hb
		goto a
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jj
	if jj == 0 {
		E4 = ha
		E5 = hb
		goto aP
	}
	d = b
	e = ha
	f = hb
	goto a
eL:
	Fx = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fx+936772+fV+420))) = fX
	jd = g7 + i9
	je = g8 + 1
	if je != 434 {
		g7 = jd
		fV = fV + 4
		g8 = je
		goto eK
	}
	goto eO
eR:
	jl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jl {
		goto aQ
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jm
	if jm != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aQ:
	hc = 420
eS:
	hd = 0
	he = 1
	Fz = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(Fz+936772+hc)))
	FB = m.Env.PyObject_Hash(m, FA)
	a = m.M
	if FB == -1 {
		d = b
		e = hd
		f = he
		goto a
	}
	jn = hc + 4
	if jn != 2288 {
		hc = jn
		goto eS
	}
	FC = m.G1
	jo = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[48]))) = jo
	if jo == 0 {
		d = b
		e = hd
		f = he
		goto a
	}
	FD = m.G1
	jp = m.Env.PyLong_FromLong(m, int32(500))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[49]))) = jp
	if jp == 0 {
		d = b
		e = hd
		f = he
		goto a
	}
	jq = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if jq == 0 {
		goto Q
	}
	FE = m.G1
	dZ = m.Env.PyUnicode_FromStringAndSize(m, FE+95019, int32(9))
	a = m.M
	if dZ == 0 {
		goto Q
	}
	d0 = m.Env.PyObject_GetItem(m, jq, dZ)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < jr {
		goto aR
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = js
	if js != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
aR:
	if d0 == 0 {
		goto Q
	}
	jt = m.Env.PyObject_IsTrue(m, d0)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ju {
		goto aS
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = jv
	if jv != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aS:
	if jt == -1 {
		goto Q
	}
	FF = m.G1
	*(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[50]))) = jt
eT:
	FI = m.Env.PyErr_Occurred(m)
	a = m.M
	if FI != 0 {
		goto m
	}
	FJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = FJ
	jx = 1
	d1 = m.Env.PyTuple_Pack(m, jx, b)
	a = m.M
	if d1 == 0 {
		goto eU
	}
	jy = m.G1
	jz = Fn3771(m, 0, jy+758192, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[51]))) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jA {
		jC = jz
		goto eV
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = jB
	if jB != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
eW:
	FK = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[51])))
	jC = FL
eV:
	if jC != 0 {
		goto aT
	}
eU:
	FM = m.Env.PyErr_Occurred(m)
	a = m.M
	if FM == 0 {
		goto aT
	}
	d = b
	e = 1
	f = jx
	goto a
eQ:
	jk = fY + 4
	if jk != 0 {
		g9 = g9 + jg
		fY = jk
		goto eP
	}
	goto eR
Q:
	jw = 1
	FG = m.G1
	*(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[50]))) = jw
	FH = m.Env.PyErr_Occurred(m)
	a = m.M
	if FH == 0 {
		goto eT
	}
	d = b
	e = 1
	f = jw
	goto a
m:
	E1 = 1
	d = b
	e = E1
	f = E1
	goto a
aT:
	FN = m.Env.PyErr_Occurred(m)
	a = m.M
	if FN != 0 {
		goto m
	}
	hf = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[51])))
	jD = 0
	jE = Fn3771(m, FO, hf+758280, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[52]))) = jE
	if jE == jD {
		goto eX
	}
	jF = m.G1
	jG = 0
	jH = Fn3771(m, jG, jF+758300, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[53]))) = jH
	if jH != 0 {
		goto eY
	}
eX:
	FP = m.Env.PyErr_Occurred(m)
	a = m.M
	if FP != 0 {
		goto m
	}
eY:
	FQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if FQ != 0 {
		goto m
	}
	FR = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(FR)+uint32(_consts[54])))
	if FS == 0 {
		goto eZ
	}
	hg = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[41])))
	FU = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[55])))
	FV = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[56])))
	FW = m.Env.PyObject_SetAttr(m, FT, FU, FV)
	a = m.M
	if FW < 0 {
		goto m
	}
eZ:
	hh = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if hh == 0 {
		goto m
	}
	FX = m.G1
	FY = m.Env.PyDict_GetItemString(m, hh, FX+21100)
	a = m.M
	if FY != 0 {
		goto e0
	}
	jI = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[41])))
	F0 = m.Env.PyDict_SetItemString(m, hh, jI+21100, FZ)
	a = m.M
	if F0 < 0 {
		goto m
	}
e0:
	F1 = Fn3772(m)
	a = m.M
	if F1 < 0 {
		goto m
	}
	F2 = Fn3773(m)
	a = m.M
	if F2 < 0 {
		goto m
	}
	F3 = Fn3774(m)
	a = m.M
	if F3 < 0 {
		goto m
	}
	F4 = Fn3775(m)
	a = m.M
	if F4 < 0 {
		goto m
	}
	F5 = Fn3776(m)
	a = m.M
	if F5 < 0 {
		goto m
	}
	F6 = Fn3777(m)
	a = m.M
	if F6 < 0 {
		goto m
	}
	F7 = Fn3778(m)
	a = m.M
	if F7 < 0 {
		goto m
	}
	F8 = Fn3779(m)
	a = m.M
	if F8 < 0 {
		goto m
	}
	F9 = Fn3780(m)
	a = m.M
	if F9 < 0 {
		goto m
	}
	Ga = Fn3781(m)
	a = m.M
	if Ga < 0 {
		goto m
	}
	Gb = Fn3782(m)
	a = m.M
	if Gb < 0 {
		goto m
	}
	Gc = Fn3783(m)
	a = m.M
	if Gc < 0 {
		goto m
	}
	Gd = Fn3784(m)
	a = m.M
	if Gd < 0 {
		goto m
	}
	Ge = Fn3785(m)
	a = m.M
	if Ge < 0 {
		goto m
	}
	Gf = Fn3786(m)
	a = m.M
	if Gf < 0 {
		goto m
	}
	Gg = Fn3787(m)
	a = m.M
	if Gg < 0 {
		goto m
	}
	Gh = Fn3788(m)
	a = m.M
	if Gh < 0 {
		goto m
	}
	Gi = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[57])))
	hi = 0
	cb = Fn3789(m, Gj, hi, hi)
	a = m.M
	if cb == hi {
		goto m
	}
	jJ = 0
	jK = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[42])))
	Gl = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[57])))
	Gm = m.Env.PyDict_SetItem(m, Gk, Gl, cb)
	a = m.M
	if jJ <= Gm {
		goto e1
	}
	gu = cb
	gv = 1
	gw = jJ
X:
	gx = gu
	gy = gv
	gz = gw
	gA = 0
Y:
	EC = gx
	ED = gy
	EE = 0
	EF = gz
	EG = gA
e2:
	dW = 0
	k = EC
	n = dW
	o = ED
	p = dW
	j = dW
	q = dW
	r = EE
	s = EF
	t = dW
	u = dW
	v = EG
b:
	EH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < EH {
		goto aU
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = EI
	if EI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	if j == 0 {
		goto Z
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < EJ {
		goto Z
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = EK
	if EK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	iv = v
	iw = n
	ix = o
	iy = p
	iz = s
	iA = q
	iB = r
	iC = t
	iD = u
e3:
	if iD == 0 {
		fI = iv
		fJ = iw
		fK = ix
		fL = iy
		fM = iz
		fN = iA
		fO = iB
		fP = iC
		goto aa
	}
	gB = iv
	gC = iw
	gD = ix
	gE = iy
	gF = iz
	gG = iA
	gH = iB
	gI = iC
	gJ = iD
e4:
	EL = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < EL {
		fI = gB
		fJ = gC
		fK = gD
		fL = gE
		fM = gF
		fN = gG
		fO = gH
		fP = gI
		goto aa
	}
	EM = EL + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = EM
	if EM != 0 {
		fI = gB
		fJ = gC
		fK = gD
		fL = gE
		fM = gF
		fN = gG
		fO = gH
		fP = gI
		goto aa
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	fI = gB
	fJ = gC
	fK = gD
	fL = gE
	fM = gF
	fN = gG
	fO = gH
	fP = gI
aa:
	if fP == 0 {
		b2 = fI
		b3 = b
		b4 = fJ
		b5 = fK
		b6 = fL
		b7 = fM
		b8 = fN
		b9 = fO
		goto ab
	}
	gK = fI
	gL = b
	gM = fJ
	gN = fK
	gO = fL
	gP = fM
	gQ = fN
	gR = fO
	gS = fP
e5:
	EN = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < EN {
		b2 = gK
		b3 = gL
		b4 = gM
		b5 = gN
		b6 = gO
		b7 = gP
		b8 = gQ
		b9 = gR
		goto ab
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = EO
	if EO != 0 {
		b2 = gK
		b3 = gL
		b4 = gM
		b5 = gN
		b6 = gO
		b7 = gP
		b8 = gQ
		b9 = gR
		goto ab
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	b2 = gK
	b3 = gL
	b4 = gM
	b5 = gN
	b6 = gO
	b7 = gP
	b8 = gQ
	b9 = gR
ab:
	if b6 == 0 {
		goto ac
	}
	EP = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < EP {
		goto ac
	}
	EQ = EP + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = EQ
	if EQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ac:
	if b4 == 0 {
		goto ad
	}
	ER = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ER {
		goto ad
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ES
	if ES != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ad:
	if b8 == 0 {
		goto ae
	}
	ET = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ET {
		goto ae
	}
	EU = ET + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = EU
	if EU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ae:
	if b9 == 0 {
		goto af
	}
	EV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < EV {
		goto af
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = EW
	if EW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
af:
	if b2 == 0 {
		goto ag
	}
	EX = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < EX {
		goto ag
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = EY
	if EY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ag:
	gT = 1
	if b7 == 0 {
		d = b3
		e = gT
		f = b5
		goto a
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < EZ {
		d = b3
		e = gT
		f = b5
		goto a
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = E0
	if E0 != 0 {
		d = b3
		e = gT
		f = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	d = b3
	e = gT
	f = b5
	goto a
e1:
	jL = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jL {
		goto aV
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jM
	if jM != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aV:
	jN = 1
	fZ = 0
	Gn = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[58])))
	cc = Fn3789(m, Go, fZ, fZ)
	a = m.M
	if cc == 0 {
		d = b
		e = jN
		f = 2
		goto a
	}
	jO = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[42])))
	Gq = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[58])))
	Gr = m.Env.PyDict_SetItem(m, Gp, Gq, cc)
	a = m.M
	if !(0 <= Gr) {
		gu = cc
		gv = 2
		gw = fZ
		goto X
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jP {
		goto aW
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jQ
	if jQ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aW:
	f0 = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gs
	aj2 = *(*int64)(unsafe.Add(a, uint32(f0)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aj2
	Gt = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Gt
	Gu = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[62])))
	aq = Fn3789(m, Gu, b+48, 4)
	a = m.M
	if aq == 0 {
		d = b
		e = jN
		f = 3
		goto a
	}
	f1 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[61])))
	jS = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[63])))
	jT = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[60])))
	bf = 3
	jU = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[59])))
	cd = Fn3790(m, aq, jU)
	a = m.M
	if cd == 0 {
		gu = aq
		gv = bf
		gw = fZ
		goto X
	}
	jV = 0
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[42])))
	Gx = m.Env.PyDict_SetItem(m, Gw, jU, cd)
	a = m.M
	if Gx < jV {
		aH = aq
		aI = bf
		aJ = cd
		aK = jV
		goto v
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jW {
		goto aX
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jX
	if jX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aX:
	ce = Fn3790(m, aq, jT)
	a = m.M
	if ce == 0 {
		P = aq
		Q = bf
		goto n
	}
	jY = 0
	Gy = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[42])))
	GA = m.Env.PyDict_SetItem(m, Gz, jT, ce)
	a = m.M
	if GA < jY {
		aH = aq
		aI = bf
		aJ = ce
		aK = jY
		goto v
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jZ {
		goto aY
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = j0
	if j0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aY:
	cf = Fn3790(m, aq, jS)
	a = m.M
	if cf == 0 {
		P = aq
		Q = bf
		goto n
	}
	j1 = 0
	GB = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[42])))
	GD = m.Env.PyDict_SetItem(m, GC, jS, cf)
	a = m.M
	if GD < j1 {
		aH = aq
		aI = bf
		aJ = cf
		aK = j1
		goto v
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < j2 {
		goto aZ
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = j3
	if j3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aZ:
	cg = Fn3790(m, aq, jR)
	a = m.M
	if cg == 0 {
		P = aq
		Q = bf
		goto n
	}
	j4 = 0
	GE = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[42])))
	GG = m.Env.PyDict_SetItem(m, GF, jR, cg)
	a = m.M
	if GG < j4 {
		I = aq
		J = bf
		K = cg
		L = j4
		goto d
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < j5 {
		goto a0
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = j6
	if j6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
a0:
	j7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < j7 {
		goto a1
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = j8
	if j8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a1:
	j9 = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GH
	hj = 1
	GI = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[65])))
	bl = Fn3789(m, GI, b+48, hj)
	a = m.M
	if bl != 0 {
		goto e6
	}
	d = b
	e = hj
	f = 4
	goto a
a2:
	gt = 0
	k = Ev
	n = gt
	o = Ew
	p = gt
	j = Ex
	q = Ey
	r = Ez
	s = EA
	t = gt
	u = gt
	v = EB
	goto b
a3:
	Ev = Ep
	Ew = Eq
	Ex = Er
	Ey = 0
	Ez = Es
	EA = Et
	EB = Eu
	goto a2
v:
	Eo = 0
	Ep = aH
	Eq = aI
	Er = aJ
	Es = aK
	Et = Eo
	Eu = Eo
	goto a3
n:
	gu = P
	gv = Q
	gw = 0
	goto X
d:
	b1 = 0
	k = I
	n = b1
	o = J
	p = b1
	j = K
	q = b1
	r = b1
	s = b1
	t = L
	u = b1
	v = b1
	goto b
e6:
	ka = 4
	GJ = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[64])))
	ch = Fn3790(m, bl, kb)
	a = m.M
	if ch == 0 {
		P = bl
		Q = ka
		goto n
	}
	kc = 0
	GK = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[42])))
	GM = m.Env.PyDict_SetItem(m, GL, kb, ch)
	a = m.M
	if GM < kc {
		I = bl
		J = ka
		K = ch
		L = kc
		goto d
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kd {
		goto a4
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ke
	if ke != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
a4:
	kf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kf {
		goto a5
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kg
	if kg != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a5:
	d2 = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GN
	aj3 = *(*int64)(unsafe.Add(a, uint32(d2)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aj3
	GO = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = GO
	GP = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = GP
	kh = 5
	GQ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[70])))
	ae = Fn3789(m, GQ, b+48, kh)
	a = m.M
	if ae == 0 {
		d = b
		e = hj
		f = kh
		goto a
	}
	d3 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[69])))
	kj = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[68])))
	kk = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[71])))
	kl = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[67])))
	aT = 5
	km = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[66])))
	ci = Fn3790(m, ae, km)
	a = m.M
	if ci == 0 {
		P = ae
		Q = aT
		goto n
	}
	kn = 0
	GR = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[42])))
	GT = m.Env.PyDict_SetItem(m, GS, km, ci)
	a = m.M
	if GT < kn {
		aH = ae
		aI = aT
		aJ = ci
		aK = kn
		goto v
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ko {
		goto a6
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kp
	if kp != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a6:
	cj = Fn3790(m, ae, kl)
	a = m.M
	if cj == 0 {
		P = ae
		Q = aT
		goto n
	}
	kq = 0
	GU = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[42])))
	GW = m.Env.PyDict_SetItem(m, GV, kl, cj)
	a = m.M
	if GW < kq {
		aH = ae
		aI = aT
		aJ = cj
		aK = kq
		goto v
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kr {
		goto a7
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ks
	if ks != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a7:
	ck = Fn3790(m, ae, kk)
	a = m.M
	if ck == 0 {
		P = ae
		Q = aT
		goto n
	}
	kt = 0
	GX = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[42])))
	GZ = m.Env.PyDict_SetItem(m, GY, kk, ck)
	a = m.M
	if GZ < kt {
		aH = ae
		aI = aT
		aJ = ck
		aK = kt
		goto v
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ku {
		goto a8
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kv
	if kv != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a8:
	cl = Fn3790(m, ae, kj)
	a = m.M
	if cl == 0 {
		P = ae
		Q = aT
		goto n
	}
	kw = 0
	G4 = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[42])))
	Hb = m.Env.PyDict_SetItem(m, Ha, kj, cl)
	a = m.M
	if Hb < kw {
		aH = ae
		aI = aT
		aJ = cl
		aK = kw
		goto v
	}
	kx = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kx {
		goto a9
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ky
	if ky != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
a9:
	cm = Fn3790(m, ae, ki)
	a = m.M
	if cm == 0 {
		P = ae
		Q = aT
		goto n
	}
	kz = 0
	Hc = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[42])))
	He = m.Env.PyDict_SetItem(m, Hd, ki, cm)
	a = m.M
	if He < kz {
		I = ae
		J = aT
		K = cm
		L = kz
		goto d
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kA {
		goto ba
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kB
	if kB != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ba:
	kC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kC {
		goto bb
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kD
	if kD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bb:
	kE = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hf
	kF = 1
	Hg = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[73])))
	bm = Fn3789(m, Hg, b+48, kF)
	a = m.M
	if bm == 0 {
		d = b
		e = kF
		f = 7
		goto a
	}
	kG = 7
	Hh = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[72])))
	cn = Fn3790(m, bm, kH)
	a = m.M
	if cn == 0 {
		P = bm
		Q = kG
		goto n
	}
	kI = 0
	Hi = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[42])))
	Hk = m.Env.PyDict_SetItem(m, Hj, kH, cn)
	a = m.M
	if Hk < kI {
		I = bm
		J = kG
		K = cn
		L = kI
		goto d
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kJ {
		goto bc
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kK
	if kK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bc:
	kL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kL {
		goto bd
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = kM
	if kM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bd:
	kN = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hl
	kO = 1
	Hm = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[75])))
	bn = Fn3789(m, Hm, b+48, kO)
	a = m.M
	if bn == 0 {
		d = b
		e = kO
		f = 8
		goto a
	}
	kP = 8
	Hn = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[74])))
	co = Fn3790(m, bn, kQ)
	a = m.M
	if co == 0 {
		P = bn
		Q = kP
		goto n
	}
	kR = 0
	Ho = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[42])))
	Hq = m.Env.PyDict_SetItem(m, Hp, kQ, co)
	a = m.M
	if Hq < kR {
		I = bn
		J = kP
		K = co
		L = kR
		goto d
	}
	kS = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kS {
		goto be
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kT
	if kT != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
be:
	kU = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kU {
		goto bf
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kV
	if kV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bf:
	kW = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hr
	kX = 1
	Hs = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[77])))
	bo = Fn3789(m, Hs, b+48, kX)
	a = m.M
	if bo == 0 {
		d = b
		e = kX
		f = 9
		goto a
	}
	kY = 9
	Ht = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[76])))
	cp = Fn3790(m, bo, kZ)
	a = m.M
	if cp == 0 {
		P = bo
		Q = kY
		goto n
	}
	k0 = 0
	Hu = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[42])))
	Hw = m.Env.PyDict_SetItem(m, Hv, kZ, cp)
	a = m.M
	if Hw < k0 {
		I = bo
		J = kY
		K = cp
		L = k0
		goto d
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < k1 {
		goto bg
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = k2
	if k2 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bg:
	k3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < k3 {
		goto bh
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = k4
	if k4 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bh:
	k5 = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hx
	d4 = 1
	Hy = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[79])))
	bp = Fn3789(m, Hy, b+48, d4)
	a = m.M
	if bp == 0 {
		d = b
		e = d4
		f = 10
		goto a
	}
	k6 = 10
	Hz = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[78])))
	cq = Fn3790(m, bp, k7)
	a = m.M
	if cq == 0 {
		P = bp
		Q = k6
		goto n
	}
	k8 = 0
	HA = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[42])))
	HC = m.Env.PyDict_SetItem(m, HB, k7, cq)
	a = m.M
	if HC < k8 {
		I = bp
		J = k6
		K = cq
		L = k8
		goto d
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < k9 {
		goto bi
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = la
	if la != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bi:
	lb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lb {
		goto bj
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lc
	if lc != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bj:
	ld = m.G1
	aj4 = *(*int64)(unsafe.Add(a, uint32(ld)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj4
	HD = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[81])))
	aU = Fn3789(m, HD, b+48, 2)
	a = m.M
	if aU == 0 {
		d = b
		e = d4
		f = 11
		goto a
	}
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[82])))
	f2 = 11
	lg = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[80])))
	cr = Fn3790(m, aU, lg)
	a = m.M
	if cr == 0 {
		P = aU
		Q = f2
		goto n
	}
	lh = 0
	HE = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[42])))
	HG = m.Env.PyDict_SetItem(m, HF, lg, cr)
	a = m.M
	if HG < lh {
		aH = aU
		aI = f2
		aJ = cr
		aK = lh
		goto v
	}
	li = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < li {
		goto bk
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lj
	if lj != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bk:
	cs = Fn3790(m, aU, lf)
	a = m.M
	if cs == 0 {
		P = aU
		Q = f2
		goto n
	}
	lk = 0
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[42])))
	HJ = m.Env.PyDict_SetItem(m, HI, lf, cs)
	a = m.M
	if HJ < lk {
		I = aU
		J = f2
		K = cs
		L = lk
		goto d
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ll {
		goto bl
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = lm
	if lm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bl:
	ln = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ln {
		goto bm
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lo
	if lo != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bm:
	f3 = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HK
	HL = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HL
	HM = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HM
	HN = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[86])))
	av = Fn3789(m, HN, b+48, 3)
	a = m.M
	if av == 0 {
		d = b
		e = d4
		f = 12
		goto a
	}
	hk = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[85])))
	lq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[84])))
	ct = 12
	lr = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[83])))
	cu = Fn3790(m, av, lr)
	a = m.M
	if cu == 0 {
		P = av
		Q = ct
		goto n
	}
	ls = 0
	HO = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[42])))
	HQ = m.Env.PyDict_SetItem(m, HP, lr, cu)
	a = m.M
	if HQ < ls {
		aH = av
		aI = ct
		aJ = cu
		aK = ls
		goto v
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lt {
		goto bn
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lu
	if lu != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bn:
	cv = Fn3790(m, av, lq)
	a = m.M
	if cv == 0 {
		P = av
		Q = ct
		goto n
	}
	lv = 0
	HR = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[42])))
	HT = m.Env.PyDict_SetItem(m, HS, lq, cv)
	a = m.M
	if HT < lv {
		aH = av
		aI = ct
		aJ = cv
		aK = lv
		goto v
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lw {
		goto bo
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lx
	if lx != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bo:
	cw = Fn3790(m, av, lp)
	a = m.M
	if cw == 0 {
		P = av
		Q = ct
		goto n
	}
	ly = 0
	HU = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[42])))
	HW = m.Env.PyDict_SetItem(m, HV, lp, cw)
	a = m.M
	if HW < ly {
		I = av
		J = ct
		K = cw
		L = ly
		goto d
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lz {
		goto bp
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lA
	if lA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bp:
	lB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lB {
		goto bq
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lC
	if lC != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bq:
	f4 = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HX
	HY = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HY
	HZ = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HZ
	H0 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[90])))
	aw = Fn3789(m, H0, b+48, 3)
	a = m.M
	if aw == 0 {
		d = b
		e = d4
		f = 17
		goto a
	}
	hl = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[89])))
	lE = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[88])))
	cx = 17
	lF = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[87])))
	cy = Fn3790(m, aw, lF)
	a = m.M
	if cy == 0 {
		P = aw
		Q = cx
		goto n
	}
	lG = 0
	H1 = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[42])))
	H3 = m.Env.PyDict_SetItem(m, H2, lF, cy)
	a = m.M
	if H3 < lG {
		aH = aw
		aI = cx
		aJ = cy
		aK = lG
		goto v
	}
	lH = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lH {
		goto br
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lI
	if lI != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
br:
	cz = Fn3790(m, aw, lE)
	a = m.M
	if cz == 0 {
		P = aw
		Q = cx
		goto n
	}
	lJ = 0
	H4 = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[42])))
	H6 = m.Env.PyDict_SetItem(m, H5, lE, cz)
	a = m.M
	if H6 < lJ {
		aH = aw
		aI = cx
		aJ = cz
		aK = lJ
		goto v
	}
	lK = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lK {
		goto bs
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lL
	if lL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bs:
	cA = Fn3790(m, aw, lD)
	a = m.M
	if cA == 0 {
		P = aw
		Q = cx
		goto n
	}
	lM = 0
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[42])))
	H9 = m.Env.PyDict_SetItem(m, H8, lD, cA)
	a = m.M
	if H9 < lM {
		I = aw
		J = cx
		K = cA
		L = lM
		goto d
	}
	lN = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < lN {
		goto bt
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = lO
	if lO != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bt:
	lP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lP {
		goto bu
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lQ
	if lQ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bu:
	lR = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ia
	hm = 1
	Ib = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[92])))
	bq = Fn3789(m, Ib, b+48, hm)
	a = m.M
	if bq == 0 {
		d = b
		e = hm
		f = 22
		goto a
	}
	lS = 22
	Ic = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[91])))
	cB = Fn3790(m, bq, lT)
	a = m.M
	if cB == 0 {
		P = bq
		Q = lS
		goto n
	}
	lU = 0
	Id = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[42])))
	If = m.Env.PyDict_SetItem(m, Ie, lT, cB)
	a = m.M
	if If < lU {
		I = bq
		J = lS
		K = cB
		L = lU
		goto d
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < lV {
		goto bv
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = lW
	if lW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bv:
	lX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lX {
		goto bw
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lY
	if lY != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bw:
	hn = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ig
	aj5 = *(*int64)(unsafe.Add(a, uint32(hn)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aj5
	Ih = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[95])))
	ax = Fn3789(m, Ih, b+48, 3)
	a = m.M
	if ax == 0 {
		d = b
		e = hm
		f = 23
		goto a
	}
	ho = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[96])))
	l1 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[94])))
	cC = 23
	l2 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[93])))
	cD = Fn3790(m, ax, l2)
	a = m.M
	if cD == 0 {
		P = ax
		Q = cC
		goto n
	}
	l3 = 0
	Ii = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[42])))
	Ik = m.Env.PyDict_SetItem(m, Ij, l2, cD)
	a = m.M
	if Ik < l3 {
		aH = ax
		aI = cC
		aJ = cD
		aK = l3
		goto v
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < l4 {
		goto bx
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = l5
	if l5 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
bx:
	cE = Fn3790(m, ax, l1)
	a = m.M
	if cE == 0 {
		P = ax
		Q = cC
		goto n
	}
	l6 = 0
	Il = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[42])))
	In = m.Env.PyDict_SetItem(m, Im, l1, cE)
	a = m.M
	if In < l6 {
		dS = ax
		dT = cC
		dU = cE
		dV = l6
		goto D
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < l7 {
		goto by
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = l8
	if l8 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
by:
	cF = Fn3790(m, ax, lZ)
	a = m.M
	if cF == 0 {
		P = ax
		Q = cC
		goto n
	}
	l9 = 0
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[42])))
	Iq = m.Env.PyDict_SetItem(m, Ip, lZ, cF)
	a = m.M
	if Iq < l9 {
		I = ax
		J = cC
		K = cF
		L = l9
		goto d
	}
	ma = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ma {
		goto bz
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = mb
	if mb != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bz:
	mc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mc {
		goto bA
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = md
	if md != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bA:
	me = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ir
	mf = 1
	Is = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[98])))
	br = Fn3789(m, Is, b+48, mf)
	a = m.M
	if br != 0 {
		goto e7
	}
	d = b
	e = mf
	f = 28
	goto a
D:
	iu = 0
	Ev = dS
	Ew = dT
	Ex = dU
	Ey = dV
	Ez = iu
	EA = iu
	EB = iu
	goto a2
e7:
	mg = 28
	It = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[97])))
	cG = Fn3790(m, br, mh)
	a = m.M
	if cG == 0 {
		P = br
		Q = mg
		goto n
	}
	mi = 0
	Iu = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[42])))
	Iw = m.Env.PyDict_SetItem(m, Iv, mh, cG)
	a = m.M
	if Iw < mi {
		I = br
		J = mg
		K = cG
		L = mi
		goto d
	}
	mj = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mj {
		goto bB
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mk
	if mk != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bB:
	ml = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ml {
		goto bC
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mm
	if mm != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bC:
	mn = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ix
	mo = 1
	Iy = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[100])))
	bs = Fn3789(m, Iy, b+48, mo)
	a = m.M
	if bs == 0 {
		d = b
		e = mo
		f = 29
		goto a
	}
	mp = 29
	Iz = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[99])))
	cH = Fn3790(m, bs, mq)
	a = m.M
	if cH == 0 {
		aa = bs
		ab = mp
		goto o
	}
	mr = 0
	IA = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[42])))
	IC = m.Env.PyDict_SetItem(m, IB, mq, cH)
	a = m.M
	if IC < mr {
		I = bs
		J = mp
		K = cH
		L = mr
		goto d
	}
	ms = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ms {
		goto bD
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mt
	if mt != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bD:
	mu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mu {
		goto bE
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mv
	if mv != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bE:
	mw = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ID
	f5 = 1
	IE = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[102])))
	bt = Fn3789(m, IE, b+48, f5)
	a = m.M
	if bt != 0 {
		goto e8
	}
	d = b
	e = f5
	f = 30
	goto a
o:
	En = 0
	gx = aa
	gy = ab
	gz = En
	gA = En
	goto Y
e8:
	mx = 30
	IF = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[101])))
	cI = Fn3790(m, bt, my)
	a = m.M
	if cI == 0 {
		aa = bt
		ab = mx
		goto o
	}
	mz = 0
	IG = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[42])))
	II = m.Env.PyDict_SetItem(m, IH, my, cI)
	a = m.M
	if II < mz {
		I = bt
		J = mx
		K = cI
		L = mz
		goto d
	}
	mA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < mA {
		goto bF
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = mB
	if mB != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bF:
	mC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mC {
		goto bG
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mD
	if mD != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bG:
	f6 = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IJ
	IK = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IK
	IL = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = IL
	IM = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[106])))
	ay = Fn3789(m, IM, b+48, 3)
	a = m.M
	if ay == 0 {
		d = b
		e = f5
		f = 31
		goto a
	}
	hp = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[105])))
	mF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[104])))
	cJ = 31
	mG = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[103])))
	cK = Fn3790(m, ay, mG)
	a = m.M
	if cK == 0 {
		aa = ay
		ab = cJ
		goto o
	}
	mH = 0
	IN = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[42])))
	IP = m.Env.PyDict_SetItem(m, IO, mG, cK)
	a = m.M
	if IP < mH {
		dS = ay
		dT = cJ
		dU = cK
		dV = mH
		goto D
	}
	mI = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < mI {
		goto bH
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = mJ
	if mJ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bH:
	cL = Fn3790(m, ay, mF)
	a = m.M
	if cL == 0 {
		aa = ay
		ab = cJ
		goto o
	}
	mK = 0
	IQ = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[42])))
	IS = m.Env.PyDict_SetItem(m, IR, mF, cL)
	a = m.M
	if IS < mK {
		dS = ay
		dT = cJ
		dU = cL
		dV = mK
		goto D
	}
	mL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < mL {
		goto bI
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = mM
	if mM != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bI:
	cM = Fn3790(m, ay, mE)
	a = m.M
	if cM == 0 {
		aa = ay
		ab = cJ
		goto o
	}
	mN = 0
	IT = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[42])))
	IV = m.Env.PyDict_SetItem(m, IU, mE, cM)
	a = m.M
	if IV < mN {
		I = ay
		J = cJ
		K = cM
		L = mN
		goto d
	}
	mO = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mO {
		goto bJ
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = mP
	if mP != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bJ:
	mQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mQ {
		goto bK
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mR
	if mR != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bK:
	hq = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IW
	IX = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IX
	IY = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[109])))
	aV = Fn3789(m, IY, b+48, 2)
	a = m.M
	if aV == 0 {
		d = b
		e = f5
		f = 36
		goto a
	}
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[108])))
	f7 = 36
	mU = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[107])))
	cN = Fn3790(m, aV, mU)
	a = m.M
	if cN == 0 {
		aa = aV
		ab = f7
		goto o
	}
	mV = 0
	IZ = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[42])))
	I1 = m.Env.PyDict_SetItem(m, I0, mU, cN)
	a = m.M
	if I1 < mV {
		dS = aV
		dT = f7
		dU = cN
		dV = mV
		goto D
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < mW {
		goto bL
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = mX
	if mX != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bL:
	cO = Fn3790(m, aV, mT)
	a = m.M
	if cO == 0 {
		aa = aV
		ab = f7
		goto o
	}
	mY = 0
	I2 = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[42])))
	I4 = m.Env.PyDict_SetItem(m, I3, mT, cO)
	a = m.M
	if I4 < mY {
		I = aV
		J = f7
		K = cO
		L = mY
		goto d
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < mZ {
		goto bM
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = m0
	if m0 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bM:
	m1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < m1 {
		goto bN
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = m2
	if m2 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bN:
	m3 = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I5
	m4 = 1
	I6 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[111])))
	bu = Fn3789(m, I6, b+48, m4)
	a = m.M
	if bu == 0 {
		d = b
		e = m4
		f = 37
		goto a
	}
	m5 = 37
	I7 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[110])))
	cP = Fn3790(m, bu, m6)
	a = m.M
	if cP == 0 {
		aa = bu
		ab = m5
		goto o
	}
	m7 = 0
	I8 = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[42])))
	Ja = m.Env.PyDict_SetItem(m, I9, m6, cP)
	a = m.M
	if Ja < m7 {
		I = bu
		J = m5
		K = cP
		L = m7
		goto d
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < m8 {
		goto bO
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = m9
	if m9 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bO:
	na = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < na {
		goto bP
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = nb
	if nb != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bP:
	nc = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Jb
	nd = 1
	Jc = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[113])))
	bv = Fn3789(m, Jc, b+48, nd)
	a = m.M
	if bv == 0 {
		d = b
		e = nd
		f = 38
		goto a
	}
	ne = 38
	Jd = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[112])))
	cQ = Fn3790(m, bv, nf)
	a = m.M
	if cQ == 0 {
		aa = bv
		ab = ne
		goto o
	}
	ng = 0
	Je = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[42])))
	Jg = m.Env.PyDict_SetItem(m, Jf, nf, cQ)
	a = m.M
	if Jg < ng {
		I = bv
		J = ne
		K = cQ
		L = ng
		goto d
	}
	nh = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < nh {
		goto bQ
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ni
	if ni != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bQ:
	nj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nj {
		goto bR
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = nk
	if nk != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bR:
	nl = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Jh
	nm = 1
	Ji = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[115])))
	bw = Fn3789(m, Ji, b+48, nm)
	a = m.M
	if bw == 0 {
		d = b
		e = nm
		f = 39
		goto a
	}
	nn = 39
	Jj = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[114])))
	cR = Fn3790(m, bw, no)
	a = m.M
	if cR == 0 {
		aa = bw
		ab = nn
		goto o
	}
	np = 0
	Jk = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[42])))
	Jm = m.Env.PyDict_SetItem(m, Jl, no, cR)
	a = m.M
	if Jm < np {
		I = bw
		J = nn
		K = cR
		L = np
		goto d
	}
	nq = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < nq {
		goto bS
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = nr
	if nr != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bS:
	ns = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ns {
		goto bT
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = nt
	if nt != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bT:
	nu = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Jn
	nv = 1
	Jo = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[117])))
	bx = Fn3789(m, Jo, b+48, nv)
	a = m.M
	if bx == 0 {
		d = b
		e = nv
		f = 40
		goto a
	}
	nw = 40
	Jp = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[116])))
	cS = Fn3790(m, bx, nx)
	a = m.M
	if cS == 0 {
		aa = bx
		ab = nw
		goto o
	}
	ny = 0
	Jq = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[42])))
	Js = m.Env.PyDict_SetItem(m, Jr, nx, cS)
	a = m.M
	if Js < ny {
		I = bx
		J = nw
		K = cS
		L = ny
		goto d
	}
	nz = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < nz {
		goto bU
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = nA
	if nA != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bU:
	nB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < nB {
		goto bV
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = nC
	if nC != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bV:
	nD = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Jt
	nE = 1
	Ju = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[119])))
	by = Fn3789(m, Ju, b+48, nE)
	a = m.M
	if by == 0 {
		d = b
		e = nE
		f = 41
		goto a
	}
	nF = 41
	Jv = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[118])))
	cT = Fn3790(m, by, nG)
	a = m.M
	if cT == 0 {
		aa = by
		ab = nF
		goto o
	}
	nH = 0
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[42])))
	Jy = m.Env.PyDict_SetItem(m, Jx, nG, cT)
	a = m.M
	if Jy < nH {
		I = by
		J = nF
		K = cT
		L = nH
		goto d
	}
	nI = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nI {
		goto bW
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = nJ
	if nJ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bW:
	nK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < nK {
		goto bX
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = nL
	if nL != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bX:
	nM = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Jz
	nN = 1
	JA = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[121])))
	bz = Fn3789(m, JA, b+48, nN)
	a = m.M
	if bz == 0 {
		d = b
		e = nN
		f = 42
		goto a
	}
	nO = 42
	JB = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[120])))
	cU = Fn3790(m, bz, nP)
	a = m.M
	if cU == 0 {
		aa = bz
		ab = nO
		goto o
	}
	nQ = 0
	JC = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[42])))
	JE = m.Env.PyDict_SetItem(m, JD, nP, cU)
	a = m.M
	if JE < nQ {
		I = bz
		J = nO
		K = cU
		L = nQ
		goto d
	}
	nR = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < nR {
		goto bY
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = nS
	if nS != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bY:
	nT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nT {
		goto bZ
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = nU
	if nU != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bZ:
	nV = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JF
	nW = 1
	JG = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[123])))
	bA = Fn3789(m, JG, b+48, nW)
	a = m.M
	if bA == 0 {
		d = b
		e = nW
		f = 43
		goto a
	}
	nX = 43
	JH = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[122])))
	cV = Fn3790(m, bA, nY)
	a = m.M
	if cV == 0 {
		aa = bA
		ab = nX
		goto o
	}
	nZ = 0
	JI = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[42])))
	JK = m.Env.PyDict_SetItem(m, JJ, nY, cV)
	a = m.M
	if JK < nZ {
		I = bA
		J = nX
		K = cV
		L = nZ
		goto d
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < n0 {
		goto b0
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = n1
	if n1 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
b0:
	n2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < n2 {
		goto b1
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = n3
	if n3 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
b1:
	n4 = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JL
	n5 = 1
	JM = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[125])))
	bB = Fn3789(m, JM, b+48, n5)
	a = m.M
	if bB == 0 {
		d = b
		e = n5
		f = 44
		goto a
	}
	n6 = 44
	JN = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[124])))
	cW = Fn3790(m, bB, n7)
	a = m.M
	if cW == 0 {
		aa = bB
		ab = n6
		goto o
	}
	n8 = 0
	JO = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[42])))
	JQ = m.Env.PyDict_SetItem(m, JP, n7, cW)
	a = m.M
	if JQ < n8 {
		I = bB
		J = n6
		K = cW
		L = n8
		goto d
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < n9 {
		goto b2
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = oa
	if oa != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
b2:
	ob = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ob {
		goto b3
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = oc
	if oc != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
b3:
	od = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JR
	hr = 1
	JS = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[127])))
	bC = Fn3789(m, JS, b+48, hr)
	a = m.M
	if bC == 0 {
		d = b
		e = hr
		f = 45
		goto a
	}
	oe = 45
	JT = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[126])))
	cX = Fn3790(m, bC, of)
	a = m.M
	if cX == 0 {
		aa = bC
		ab = oe
		goto o
	}
	og = 0
	JU = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[42])))
	JW = m.Env.PyDict_SetItem(m, JV, of, cX)
	a = m.M
	if JW < og {
		I = bC
		J = oe
		K = cX
		L = og
		goto d
	}
	oh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < oh {
		goto b4
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = oi
	if oi != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
b4:
	oj = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < oj {
		goto b5
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ok
	if ok != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b5:
	f8 = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JX
	JY = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = JY
	JZ = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = JZ
	J0 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[131])))
	az = Fn3789(m, J0, b+48, 3)
	a = m.M
	if az == 0 {
		d = b
		e = hr
		f = 46
		goto a
	}
	hs = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[130])))
	om = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[129])))
	cY = 46
	on = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[128])))
	cZ = Fn3790(m, az, on)
	a = m.M
	if cZ == 0 {
		aa = az
		ab = cY
		goto o
	}
	oo = 0
	J1 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[42])))
	J3 = m.Env.PyDict_SetItem(m, J2, on, cZ)
	a = m.M
	if J3 < oo {
		dS = az
		dT = cY
		dU = cZ
		dV = oo
		goto D
	}
	op = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < op {
		goto b6
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = oq
	if oq != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
b6:
	c0 = Fn3790(m, az, om)
	a = m.M
	if c0 == 0 {
		aa = az
		ab = cY
		goto o
	}
	or = 0
	J4 = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[42])))
	J6 = m.Env.PyDict_SetItem(m, J5, om, c0)
	a = m.M
	if J6 < or {
		dS = az
		dT = cY
		dU = c0
		dV = or
		goto D
	}
	os = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < os {
		goto b7
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = ot
	if ot != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
b7:
	c1 = Fn3790(m, az, ol)
	a = m.M
	if c1 == 0 {
		aa = az
		ab = cY
		goto o
	}
	ou = 0
	J7 = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[42])))
	J9 = m.Env.PyDict_SetItem(m, J8, ol, c1)
	a = m.M
	if J9 < ou {
		I = az
		J = cY
		K = c1
		L = ou
		goto d
	}
	ov = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ov {
		goto b8
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ow
	if ow != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
b8:
	ox = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ox {
		goto b9
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = oy
	if oy != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
b9:
	oz = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ka
	ht = 1
	Kb = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[133])))
	bD = Fn3789(m, Kb, b+48, ht)
	a = m.M
	if bD == 0 {
		d = b
		e = ht
		f = 47
		goto a
	}
	oA = 47
	Kc = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[132])))
	c2 = Fn3790(m, bD, oB)
	a = m.M
	if c2 == 0 {
		aa = bD
		ab = oA
		goto o
	}
	oC = 0
	Kd = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[42])))
	Kf = m.Env.PyDict_SetItem(m, Ke, oB, c2)
	a = m.M
	if Kf < oC {
		I = bD
		J = oA
		K = c2
		L = oC
		goto d
	}
	oD = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < oD {
		goto ca
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = oE
	if oE != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
ca:
	oF = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < oF {
		goto cb
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = oG
	if oG != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cb:
	c3 = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Kg
	Kh = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Kh
	Ki = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ki
	Kj = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Kj
	aj6 = *(*int64)(unsafe.Add(a, uint32(c3)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj6
	Kk = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[139])))
	c4 = Fn3789(m, Kk, b+48, 6)
	a = m.M
	if c4 == 0 {
		d = b
		e = ht
		f = 48
		goto a
	}
	d5 = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Kl
	Km = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Km
	Kn = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Kn
	Ko = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ko
	aj7 = *(*int64)(unsafe.Add(a, uint32(d5)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj7
	hu = 0
e9:
	oH = *(*int32)(unsafe.Add(a, uint32(b+48+hu)))
	c5 = Fn3790(m, c4, oH)
	a = m.M
	if c5 == 0 {
		goto cc
	}
	Kp = m.G1
	Kq = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[42])))
	Kr = m.Env.PyDict_SetItem(m, Kq, oH, c5)
	a = m.M
	if Kr < 0 {
		goto cc
	}
	oI = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < oI {
		goto cd
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = oJ
	if oJ != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
cd:
	oK = hu + 4
	if oK != 24 {
		hu = oK
		goto e9
	}
	oL = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < oL {
		goto ce
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = oM
	if oM != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ce:
	oN = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ks
	d6 = 1
	Kt = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[141])))
	bE = Fn3789(m, Kt, b+48, d6)
	a = m.M
	if bE != 0 {
		goto fa
	}
	d = b
	e = d6
	f = 49
	goto a
cf:
	o8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < o8 {
		goto cg
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = o9
	if o9 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cg:
	if o7 == 0 {
		goto R
	}
	pa = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KL
	KM = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[143])))
	bH = Fn3789(m, KM, b+48, 1)
	a = m.M
	if bH != 0 {
		goto fb
	}
	d = b
	e = 1
	f = 54
	goto a
cc:
	hx = 0
	Ep = c4
	Eq = 48
	Er = c5
	Es = hx
	Et = hx
	Eu = hx
	goto a3
fa:
	oO = 49
	Ku = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[140])))
	c6 = Fn3790(m, bE, oP)
	a = m.M
	if c6 == 0 {
		aa = bE
		ab = oO
		goto o
	}
	oQ = 0
	Kv = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[42])))
	Kx = m.Env.PyDict_SetItem(m, Kw, oP, c6)
	a = m.M
	if !(oQ <= Kx) {
		bF = 0
		k = bE
		n = bF
		o = oO
		p = bF
		j = c6
		q = bF
		r = bF
		s = bF
		t = bF
		u = oQ
		v = bF
		goto b
	}
	oR = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < oR {
		goto ch
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = oS
	if oS != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ch:
	oT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < oT {
		goto ci
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = oU
	if oU != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ci:
	Ky = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[69])))
	c7 = Fn3791(m, Kz)
	a = m.M
	if c7 == 0 {
		d = b
		e = d6
		f = 51
		goto a
	}
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hv
	hw = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KA
	KB = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = KB
	bG = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[146])))
	if bG == hv {
		o0 = c7
		goto fc
	}
	oV = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < oV {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = oV + 1
fd:
	c8 = m.Env.PyObject_Vectorcall(m, c7, b+52, int32(-2147483647), bG)
	a = m.M
	oW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < oW {
		goto cj
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = oX
	if oX != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cj:
	oY = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < oY {
		goto ck
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = oZ
	if oZ != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
ck:
	if c8 != 0 {
		goto fe
	}
	o0 = 0
fc:
	c9 = 0
	iv = c9
	iw = c9
	ix = 51
	iy = c9
	iz = c9
	iA = c9
	iB = c9
	iC = hv
	iD = o0
	goto e3
fe:
	f9 = 0
	o1 = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[42])))
	KD = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[144])))
	KE = m.Env.PyDict_SetItem(m, KC, KD, c8)
	a = m.M
	if !(f9 <= KE) {
		gx = c8
		gy = 51
		gz = 0
		gA = f9
		goto Y
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < o2 {
		goto cl
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = o3
	if o3 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
cl:
	KF = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[66])))
	aW = Fn3791(m, KG)
	a = m.M
	if aW == 0 {
		d = b
		e = d6
		f = 53
		goto a
	}
	KH = m.G26
	if aW == KH {
		goto cm
	}
	KI = m.G14
	if aW == KI {
		goto cm
	}
	KJ = m.G5
	if aW != KJ {
		goto ff
	}
cm:
	KK = m.G26
	o7 = base.B2i32(aW == KK)
	goto cf
ff:
	o4 = 0
	o5 = m.Env.PyObject_IsTrue(m, aW)
	a = m.M
	if o4 <= o5 {
		o7 = o5
		goto cf
	}
	o6 = 0
	EC = aW
	ED = 53
	EE = o4
	EF = o6
	EG = o6
	goto e2
cn:
	gx = El
	gy = Em
	gz = 0
	gA = f9
	goto Y
co:
	b0 = 0
	k = Eh
	n = b0
	o = Ei
	p = b0
	j = b0
	q = b0
	r = b0
	s = b0
	t = Ej
	u = Ek
	v = b0
	goto b
R:
	KX = m.G1
	KY = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[112])))
	dc = Fn3791(m, KY)
	a = m.M
	if dc != 0 {
		goto fg
	}
	d = b
	e = d6
	f = 58
	goto a
fb:
	pb = 54
	KN = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[142])))
	da = Fn3790(m, bH, pc)
	a = m.M
	if da == 0 {
		El = bH
		Em = pb
		goto cn
	}
	pd = 0
	KO = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[42])))
	KQ = m.Env.PyDict_SetItem(m, KP, pc, da)
	a = m.M
	if KQ < pd {
		Eh = bH
		Ei = pb
		Ej = pd
		Ek = da
		goto co
	}
	pe = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < pe {
		goto cp
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = pf
	if pf != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
cp:
	pg = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pg {
		goto cq
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ph
	if ph != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cq:
	pi = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KR
	KS = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[148])))
	bI = Fn3789(m, KS, b+48, 1)
	a = m.M
	if bI == 0 {
		d = b
		e = 1
		f = 55
		goto a
	}
	pj = 55
	KT = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[147])))
	db = Fn3790(m, bI, pk)
	a = m.M
	if db == 0 {
		aa = bI
		ab = pj
		goto o
	}
	pl = 0
	KU = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[42])))
	KW = m.Env.PyDict_SetItem(m, KV, pk, db)
	a = m.M
	if KW < pl {
		Eh = bI
		Ei = pj
		Ej = pl
		Ek = db
		goto co
	}
	pm = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < pm {
		goto cr
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = pn
	if pn != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
cr:
	po = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < po {
		goto R
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = pp
	if pp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	goto R
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dc
	pq = 58
	am = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if am == 0 {
		El = dc
		Em = pq
		goto cn
	}
	pr = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < pr {
		goto cs
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ps
	if ps != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cs:
	pt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < pt {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = pt + 1
fh:
	h = Fn3792(m, am)
	a = m.M
	if h == 0 {
		bJ = 0
		k = am
		n = bJ
		o = pq
		p = bJ
		j = bJ
		q = bJ
		r = bJ
		s = bJ
		t = bJ
		u = am
		v = f9
		goto b
	}
	pu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < pu {
		goto ct
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = pv
	if pv != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ct:
	l = Fn3793(m, h)
	a = m.M
	if l == 0 {
		dd = 0
		gB = dd
		gC = dd
		gD = 58
		gE = dd
		gF = dd
		gG = dd
		gH = dd
		gI = h
		gJ = am
		goto e4
	}
	d7 = 58
	hy = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[145])))
	KZ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[149])))
	K0 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[150])))
	c = Fn3794(m, l, h, pw, pw, KZ, K0)
	a = m.M
	if c == 0 {
		bK = 0
		k = l
		n = bK
		o = d7
		p = bK
		j = bK
		q = bK
		r = bK
		s = bK
		t = h
		u = am
		v = bK
		goto b
	}
	if h == am {
		goto fi
	}
	px = 0
	K1 = m.G1
	K2 = m.Env.PyDict_SetItemString(m, c, K1+88550, am)
	a = m.M
	if K2 < px {
		Ed = d7
		Ee = px
		Ef = am
		goto cu
	}
fi:
	py = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < py {
		goto cv
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = pz
	if pz != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cv:
	hz = 0
	i = m.Env.PyList_New(m, hz)
	a = m.M
	if i != 0 {
		goto fj
	}
	de = 0
	k = l
	n = de
	o = d7
	p = de
	j = c
	q = hz
	r = de
	s = de
	t = h
	u = de
	v = de
	goto b
B:
	Eg = 0
	k = l
	n = Eg
	o = bU
	p = Eg
	j = c
	q = bV
	r = bW
	s = bX
	t = h
	u = bY
	v = bZ
	goto b
cu:
	it = 0
	bU = Ed
	bV = Ee
	bW = it
	bX = it
	bY = Ef
	bZ = it
	goto B
fj:
	g = m.Env.X_PyDict_NewPresized(m, int32(41))
	a = m.M
	if g == 0 {
		Ed = 74
		Ee = hz
		Ef = i
		goto cu
	}
	pA = 0
	pB = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[151])))
	K4 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[144])))
	K5 = m.Env.PyDict_SetItem(m, g, K3, K4)
	a = m.M
	if K5 < pA {
		G = pA
		goto c
	}
	pC = 0
	pD = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[152])))
	K7 = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[153])))
	K8 = m.Env.PyDict_SetItem(m, g, K6, K7)
	a = m.M
	if K8 < pC {
		G = pC
		goto c
	}
	pE = 0
	pF = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[154])))
	La = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[155])))
	Lb = m.Env.PyDict_SetItem(m, g, K9, La)
	a = m.M
	if Lb < pE {
		G = pE
		goto c
	}
	pG = 0
	pH = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[156])))
	Ld = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[157])))
	Le = m.Env.PyDict_SetItem(m, g, Lc, Ld)
	a = m.M
	if Le < pG {
		G = pG
		goto c
	}
	pI = 0
	pJ = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[158])))
	Lg = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[159])))
	Lh = m.Env.PyDict_SetItem(m, g, Lf, Lg)
	a = m.M
	if Lh < pI {
		G = pI
		goto c
	}
	pK = 0
	pL = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[160])))
	Lj = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[161])))
	Lk = m.Env.PyDict_SetItem(m, g, Li, Lj)
	a = m.M
	if Lk < pK {
		G = pK
		goto c
	}
	pM = 0
	pN = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[162])))
	Lm = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[163])))
	Ln = m.Env.PyDict_SetItem(m, g, Ll, Lm)
	a = m.M
	if Ln < pM {
		G = pM
		goto c
	}
	pO = 0
	pP = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[164])))
	Lp = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[165])))
	Lq = m.Env.PyDict_SetItem(m, g, Lo, Lp)
	a = m.M
	if Lq < pO {
		G = pO
		goto c
	}
	pQ = 0
	pR = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[166])))
	Ls = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[167])))
	Lt = m.Env.PyDict_SetItem(m, g, Lr, Ls)
	a = m.M
	if Lt < pQ {
		G = pQ
		goto c
	}
	pS = 0
	pT = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[168])))
	Lv = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[169])))
	Lw = m.Env.PyDict_SetItem(m, g, Lu, Lv)
	a = m.M
	if Lw < pS {
		G = pS
		goto c
	}
	pU = 0
	pV = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[170])))
	Ly = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[171])))
	Lz = m.Env.PyDict_SetItem(m, g, Lx, Ly)
	a = m.M
	if Lz < pU {
		G = pU
		goto c
	}
	pW = 0
	pX = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[172])))
	LB = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[173])))
	LC = m.Env.PyDict_SetItem(m, g, LA, LB)
	a = m.M
	if LC < pW {
		G = pW
		goto c
	}
	pY = 0
	pZ = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[174])))
	LE = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[175])))
	LF = m.Env.PyDict_SetItem(m, g, LD, LE)
	a = m.M
	if LF < pY {
		G = pY
		goto c
	}
	p0 = 0
	p1 = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[176])))
	LH = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[177])))
	LI = m.Env.PyDict_SetItem(m, g, LG, LH)
	a = m.M
	if LI < p0 {
		G = p0
		goto c
	}
	p2 = 0
	p3 = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[178])))
	LK = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[179])))
	LL = m.Env.PyDict_SetItem(m, g, LJ, LK)
	a = m.M
	if LL < p2 {
		G = p2
		goto c
	}
	p4 = 0
	p5 = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[180])))
	LN = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[181])))
	LO = m.Env.PyDict_SetItem(m, g, LM, LN)
	a = m.M
	if LO < p4 {
		G = p4
		goto c
	}
	p6 = 0
	p7 = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[182])))
	LQ = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[183])))
	LR = m.Env.PyDict_SetItem(m, g, LP, LQ)
	a = m.M
	if LR < p6 {
		G = p6
		goto c
	}
	p8 = 0
	p9 = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[184])))
	LT = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[185])))
	LU = m.Env.PyDict_SetItem(m, g, LS, LT)
	a = m.M
	if LU < p8 {
		G = p8
		goto c
	}
	qa = 0
	qb = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[186])))
	LW = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[187])))
	LX = m.Env.PyDict_SetItem(m, g, LV, LW)
	a = m.M
	if LX < qa {
		G = qa
		goto c
	}
	qc = 0
	qd = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[188])))
	LZ = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[189])))
	L0 = m.Env.PyDict_SetItem(m, g, LY, LZ)
	a = m.M
	if L0 < qc {
		G = qc
		goto c
	}
	qe = 0
	qf = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[190])))
	L5 = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[191])))
	L7 = m.Env.PyDict_SetItem(m, g, L3, L5)
	a = m.M
	if L7 < qe {
		G = qe
		goto c
	}
	qg = 0
	qh = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[192])))
	Mb = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[193])))
	Mc = m.Env.PyDict_SetItem(m, g, Ma, Mb)
	a = m.M
	if Mc < qg {
		G = qg
		goto c
	}
	qi = 0
	qj = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[194])))
	Me = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[195])))
	Mf = m.Env.PyDict_SetItem(m, g, Md, Me)
	a = m.M
	if Mf < qi {
		G = qi
		goto c
	}
	qk = 0
	ql = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[196])))
	Mh = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[197])))
	Mi = m.Env.PyDict_SetItem(m, g, Mg, Mh)
	a = m.M
	if Mi < qk {
		G = qk
		goto c
	}
	qm = 0
	qn = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[198])))
	Mk = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[199])))
	Ml = m.Env.PyDict_SetItem(m, g, Mj, Mk)
	a = m.M
	if Ml < qm {
		G = qm
		goto c
	}
	qo = 0
	qp = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[200])))
	Mn = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[201])))
	Mo = m.Env.PyDict_SetItem(m, g, Mm, Mn)
	a = m.M
	if Mo < qo {
		G = qo
		goto c
	}
	qq = 0
	qr = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[202])))
	Mq = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[203])))
	Mr = m.Env.PyDict_SetItem(m, g, Mp, Mq)
	a = m.M
	if Mr < qq {
		G = qq
		goto c
	}
	qs = 0
	qt = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[204])))
	Mt = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[205])))
	Mu = m.Env.PyDict_SetItem(m, g, Ms, Mt)
	a = m.M
	if Mu < qs {
		G = qs
		goto c
	}
	qu = 0
	qv = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[206])))
	Mw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[207])))
	Mx = m.Env.PyDict_SetItem(m, g, Mv, Mw)
	a = m.M
	if Mx < qu {
		G = qu
		goto c
	}
	qw = 0
	qx = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[208])))
	Mz = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[209])))
	MA = m.Env.PyDict_SetItem(m, g, My, Mz)
	a = m.M
	if MA < qw {
		G = qw
		goto c
	}
	qy = 0
	qz = m.G1
	MB = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[210])))
	MC = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[211])))
	MD = m.Env.PyDict_SetItem(m, g, MB, MC)
	a = m.M
	if MD < qy {
		G = qy
		goto c
	}
	qA = 0
	qB = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[140])))
	MF = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[212])))
	MG = m.Env.PyDict_SetItem(m, g, ME, MF)
	a = m.M
	if MG < qA {
		G = qA
		goto c
	}
	qC = 0
	qD = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[213])))
	MI = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[214])))
	MJ = m.Env.PyDict_SetItem(m, g, MH, MI)
	a = m.M
	if MJ < qC {
		G = qC
		goto c
	}
	qE = 0
	qF = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[215])))
	ML = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[216])))
	MM = m.Env.PyDict_SetItem(m, g, MK, ML)
	a = m.M
	if MM < qE {
		bd = qE
		goto z
	}
	qG = 0
	qH = m.G1
	MN = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[217])))
	MO = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[218])))
	MP = m.Env.PyDict_SetItem(m, g, MN, MO)
	a = m.M
	if MP < qG {
		bd = qG
		goto z
	}
	qI = 0
	qJ = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[219])))
	MR = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[220])))
	MS = m.Env.PyDict_SetItem(m, g, MQ, MR)
	a = m.M
	if MS < qI {
		bd = qI
		goto z
	}
	qK = 0
	qL = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[221])))
	MU = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[222])))
	MV = m.Env.PyDict_SetItem(m, g, MT, MU)
	a = m.M
	if MV < qK {
		bd = qK
		goto z
	}
	qM = 0
	qN = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[223])))
	MX = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[224])))
	MY = m.Env.PyDict_SetItem(m, g, MW, MX)
	a = m.M
	if MY < qM {
		bd = qM
		goto z
	}
	qO = 0
	qP = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[225])))
	M0 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[226])))
	M1 = m.Env.PyDict_SetItem(m, g, MZ, M0)
	a = m.M
	if M1 < qO {
		bd = qO
		goto z
	}
	qQ = 0
	qR = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[227])))
	M3 = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[228])))
	M4 = m.Env.PyDict_SetItem(m, g, M2, M3)
	a = m.M
	if M4 < qQ {
		bd = qQ
		goto z
	}
	qS = 0
	qT = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[229])))
	M6 = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[230])))
	M7 = m.Env.PyDict_SetItem(m, g, M5, M6)
	a = m.M
	if M7 < qS {
		bd = qS
		goto z
	}
	ga = 0
	d8 = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[231])))
	M9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[149])))
	Na = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[42])))
	Nb = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[232])))
	an = Fn3795(m, d8+757808, ga, M8, ga, M9, Na, Nb)
	a = m.M
	if an == ga {
		bd = ga
		goto z
	}
	Nc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	gb = 0
	Nd = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[233])))
	qU = m.Env.PyObject_CallObject(m, Ne, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+56)) = qU
	if qU != 0 {
		goto fk
	}
	io = 74
	ip = gb
cw:
	D9 = io
	Ea = ip
	Eb = 0
fl:
	Ec = 0
	k = l
	n = an
	o = D9
	p = g
	j = c
	q = Ea
	r = Ec
	s = Eb
	t = h
	u = i
	v = Ec
	goto b
c:
	gs = 0
	k = l
	n = gs
	o = 74
	p = g
	j = c
	q = G
	r = gs
	s = gs
	t = h
	u = i
	v = gs
	goto b
ah:
	gr = 0
	k = l
	n = gr
	o = iq
	p = ir
	j = c
	q = is
	r = gr
	s = gr
	t = h
	u = i
	v = gr
	goto b
z:
	iq = 74
	ir = g
	is = bd
	goto ah
fk:
	Nf = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[80])))
	df = Fn3791(m, Ng)
	a = m.M
	if df == 0 {
		io = 402
		ip = gb
		goto cw
	}
	Nh = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[129])))
	d9 = Fn3791(m, Ni)
	a = m.M
	if d9 == 0 {
		qV = 0
		k = l
		n = an
		o = 402
		p = g
		j = c
		q = gb
		r = qV
		s = qV
		t = h
		u = i
		v = df
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d9
	qW = Fn3796(m, df, b+52, -2147483647)
	a = m.M
	qX = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < qX {
		goto cx
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = qY
	if qY != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
cx:
	qZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < qZ {
		goto cy
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = q0
	if q0 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
cy:
	hA = 0
	if qW == 0 {
		hB = 0
		k = l
		n = an
		o = 402
		p = g
		j = c
		q = hA
		r = hB
		s = hB
		t = h
		u = i
		v = hB
		goto b
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(an)+56))
	*(*int32)(unsafe.Add(a, uint32(Nj)+8)) = qW
	Nk = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)+uint32(_consts[80])))
	dg = Fn3791(m, Nl)
	a = m.M
	if dg == 0 {
		io = 787
		ip = hA
		goto cw
	}
	Nm = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[110])))
	ea = Fn3791(m, Nn)
	a = m.M
	if ea == 0 {
		D9 = 787
		Ea = hA
		Eb = dg
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ea
	q1 = Fn3796(m, dg, b+52, -2147483647)
	a = m.M
	q2 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < q2 {
		goto cz
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = q3
	if q3 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
cz:
	q4 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < q4 {
		goto cA
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = q5
	if q5 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cA:
	if q1 != 0 {
		goto fm
	}
	q6 = 0
	bP = an
	bQ = 787
	bR = g
	bS = q6
	bT = q6
E:
	DY = 0
	k = l
	n = bP
	o = bQ
	p = bR
	j = c
	q = DY
	r = DY
	s = bS
	t = h
	u = i
	v = bT
	goto b
cB:
	bU = D5
	bV = 0
	bW = D6
	bX = D7
	bY = i
	bZ = D8
	goto B
s:
	D5 = ar
	D6 = 0
	D7 = as
	D8 = at
	goto cB
F:
	ar = dQ
	as = 0
	at = dR
	goto s
cC:
	gq = 0
	k = l
	n = D2
	o = D3
	p = gq
	j = c
	q = D4
	r = gq
	s = gq
	t = h
	u = i
	v = gq
	goto b
cD:
	D2 = bg
	D3 = 1063
	D4 = D1
	goto cC
cE:
	iq = 1117
	ir = bh
	is = D0
	goto ah
cF:
	D2 = bi
	D3 = 1152
	D4 = DZ
	goto cC
ai:
	iq = 1207
	ir = aL
	is = in
	goto ah
fm:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = g
	No = *(*int32)(unsafe.Add(a, uint32(an)+56))
	*(*int32)(unsafe.Add(a, uint32(No)+12)) = q1
	Np = m.G2
	*(*int32)(unsafe.Add(a, uint32(an)+72)) = Np + 1970
	eb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eb {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eb + 1
	if eb == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	if eb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	Nq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Nr = m.G9
	Ns = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[234])))
	if Nq != Nr {
		goto fn
	}
	Nt = m.Env.PyDict_SetItem(m, c, q7, an)
	a = m.M
	q8 = Nt
fo:
	if 0 <= q8 {
		goto fp
	}
	dO = an
	dP = 74
M:
	DO = 0
	DP = dO
	DQ = dP
	DR = DO
	DS = DO
fq:
	im = 0
	k = l
	n = DP
	o = DQ
	p = im
	j = c
	q = im
	r = im
	s = DR
	t = h
	u = i
	v = DS
	goto b
fn:
	Nu = m.Env.PyObject_SetItem(m, c, q7, an)
	a = m.M
	q8 = Nu
	goto fo
cG:
	bP = DU
	bQ = DV
	bR = DW
	bS = DX
	bT = 0
	goto E
N:
	DU = fF
	DV = fG
	DW = fH
	DX = 0
	goto cG
cH:
	fF = DT
	fG = 1207
	fH = aL
	goto N
e:
	fF = w
	fG = 1239
	fH = H
	goto N
fp:
	q9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < q9 {
		goto cI
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ra
	if ra != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cI:
	bg = m.Env.PyDict_New(m)
	a = m.M
	if bg == 0 {
		dQ = 1063
		dR = 0
		goto F
	}
	rb = 0
	rc = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[229])))
	Nw = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[134])))
	Nx = m.Env.PyDict_SetItem(m, bg, Nv, Nw)
	a = m.M
	if Nx < rb {
		D1 = rb
		goto cD
	}
	gc = 0
	ec = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[235])))
	Nz = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[149])))
	NA = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[42])))
	NB = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[236])))
	a5 = Fn3795(m, ec+757824, gc, Ny, gc, Nz, NA, NB)
	a = m.M
	if a5 == gc {
		D1 = gc
		goto cD
	}
	NC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+76)) = bg
	ed = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ed {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ed + 1
	if ed == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ed
	if ed != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ak:
	ND = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NE = m.G9
	NF = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[237])))
	if ND != NE {
		goto fr
	}
	NG = m.Env.PyDict_SetItem(m, c, rd, a5)
	a = m.M
	re = NG
fs:
	if 0 <= re {
		goto ft
	}
	ee = 0
	k = l
	n = ee
	o = 1063
	p = a5
	j = c
	q = ee
	r = ee
	s = ee
	t = h
	u = i
	v = ee
	goto b
fr:
	NH = m.Env.PyObject_SetItem(m, c, rd, a5)
	a = m.M
	re = NH
	goto fs
ft:
	rf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < rf {
		goto cJ
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = rg
	if rg != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cJ:
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		dQ = 1117
		dR = 0
		goto F
	}
	rh = 0
	ri = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[229])))
	NJ = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[238])))
	NK = m.Env.PyDict_SetItem(m, bh, NI, NJ)
	a = m.M
	if NK < rh {
		D0 = rh
		goto cE
	}
	gd = 0
	ef = m.G1
	NL = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[239])))
	NM = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[149])))
	NN = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[42])))
	NO = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[240])))
	a6 = Fn3795(m, ef+757840, gd, NL, gd, NM, NN, NO)
	a = m.M
	if a6 == gd {
		D0 = gd
		goto cE
	}
	NP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+76)) = bh
	eg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eg {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eg + 1
	if eg == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eg
	if eg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
al:
	NQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NR = m.G9
	NS = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[241])))
	if NQ != NR {
		goto fu
	}
	NT = m.Env.PyDict_SetItem(m, c, rj, a6)
	a = m.M
	rk = NT
fv:
	if 0 <= rk {
		goto fw
	}
	eh = 0
	k = l
	n = a6
	o = 1117
	p = eh
	j = c
	q = eh
	r = eh
	s = eh
	t = h
	u = i
	v = eh
	goto b
fu:
	NU = m.Env.PyObject_SetItem(m, c, rj, a6)
	a = m.M
	rk = NU
	goto fv
fw:
	rl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < rl {
		goto cK
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = rm
	if rm != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cK:
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		dQ = 1152
		dR = 0
		goto F
	}
	rn = 0
	ro = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[229])))
	NW = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[230])))
	NX = m.Env.PyDict_SetItem(m, bi, NV, NW)
	a = m.M
	if NX < rn {
		DZ = rn
		goto cF
	}
	ge = 0
	ei = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[242])))
	NZ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[149])))
	N0 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[42])))
	N1 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[243])))
	a7 = Fn3795(m, ei+757856, ge, NY, ge, NZ, N0, N1)
	a = m.M
	if a7 == ge {
		DZ = ge
		goto cF
	}
	N2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = bi
	ej = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ej {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ej + 1
	if ej == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ej
	if ej != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
am:
	N3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N4 = m.G9
	N5 = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[244])))
	if N3 != N4 {
		goto fx
	}
	N6 = m.Env.PyDict_SetItem(m, c, rp, a7)
	a = m.M
	rq = N6
fy:
	if 0 <= rq {
		goto fz
	}
	ek = 0
	k = l
	n = ek
	o = 1152
	p = a7
	j = c
	q = ek
	r = ek
	s = ek
	t = h
	u = i
	v = ek
	goto b
fx:
	N7 = m.Env.PyObject_SetItem(m, c, rp, a7)
	a = m.M
	rq = N7
	goto fy
fz:
	rr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < rr {
		goto cL
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = rs
	if rs != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cL:
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		dQ = 1207
		dR = 0
		goto F
	}
	rt = 0
	ru = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[245])))
	N9 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[138])))
	Oa = m.Env.PyDict_SetItem(m, aL, N8, N9)
	a = m.M
	if Oa < rt {
		in = rt
		goto ai
	}
	rv = 0
	rw = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[246])))
	Oc = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[137])))
	Od = m.Env.PyDict_SetItem(m, aL, Ob, Oc)
	a = m.M
	if Od < rv {
		in = rv
		goto ai
	}
	rx = 0
	ry = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[247])))
	Of = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[248])))
	Og = m.Env.PyDict_SetItem(m, aL, Oe, Of)
	a = m.M
	if Og < rx {
		in = rx
		goto ai
	}
	rz = 0
	rA = m.G1
	Oh = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[229])))
	Oi = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[230])))
	Oj = m.Env.PyDict_SetItem(m, aL, Oh, Oi)
	a = m.M
	if Oj < rz {
		DT = rz
		goto cH
	}
	hC = 0
	el = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[249])))
	Ol = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[149])))
	Om = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[42])))
	On = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[250])))
	aX = Fn3795(m, el+757872, 8, Ok, hC, Ol, Om, On)
	a = m.M
	if aX == hC {
		DT = hC
		goto cH
	}
	Oo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	Op = m.Env.PyList_Append(m, i, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = aL
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = em + 1
	if em == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = em
	if em != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
an:
	Oq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Or = m.G9
	Os = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(Os)+uint32(_consts[251])))
	if Oq != Or {
		goto fA
	}
	Ot = m.Env.PyDict_SetItem(m, c, rB, aX)
	a = m.M
	rC = Ot
fB:
	if 0 <= rC {
		goto fC
	}
	en = 0
	k = l
	n = aX
	o = 1207
	p = en
	j = c
	q = en
	r = en
	s = en
	t = h
	u = i
	v = en
	goto b
fA:
	Ou = m.Env.PyObject_SetItem(m, c, rB, aX)
	a = m.M
	rC = Ou
	goto fB
fC:
	rD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < rD {
		goto cM
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = rE
	if rE != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cM:
	w = m.Env.X_PyDict_NewPresized(m, int32(27))
	a = m.M
	if w == 0 {
		dQ = 1239
		dR = 0
		goto F
	}
	rF = 0
	rG = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[252])))
	Ow = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[253])))
	Ox = m.Env.PyDict_SetItem(m, w, Ov, Ow)
	a = m.M
	if Ox < rF {
		H = rF
		goto e
	}
	rH = 0
	rI = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[254])))
	Oz = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[255])))
	OA = m.Env.PyDict_SetItem(m, w, Oy, Oz)
	a = m.M
	if OA < rH {
		H = rH
		goto e
	}
	rJ = 0
	rK = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[256])))
	OC = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[71])))
	OD = m.Env.PyDict_SetItem(m, w, OB, OC)
	a = m.M
	if OD < rJ {
		H = rJ
		goto e
	}
	rL = 0
	rM = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[257])))
	OF = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[258])))
	OG = m.Env.PyDict_SetItem(m, w, OE, OF)
	a = m.M
	if OG < rL {
		H = rL
		goto e
	}
	rN = 0
	rO = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[259])))
	OI = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[260])))
	OJ = m.Env.PyDict_SetItem(m, w, OH, OI)
	a = m.M
	if OJ < rN {
		H = rN
		goto e
	}
	rP = 0
	rQ = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[172])))
	OL = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[261])))
	OM = m.Env.PyDict_SetItem(m, w, OK, OL)
	a = m.M
	if OM < rP {
		H = rP
		goto e
	}
	rR = 0
	rS = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[160])))
	OO = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[262])))
	OP = m.Env.PyDict_SetItem(m, w, ON, OO)
	a = m.M
	if OP < rR {
		H = rR
		goto e
	}
	rT = 0
	rU = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[162])))
	OR = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[262])))
	OS = m.Env.PyDict_SetItem(m, w, OQ, OR)
	a = m.M
	if OS < rT {
		H = rT
		goto e
	}
	rV = 0
	rW = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[263])))
	OU = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[253])))
	OV = m.Env.PyDict_SetItem(m, w, OT, OU)
	a = m.M
	if OV < rV {
		H = rV
		goto e
	}
	rX = 0
	rY = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[206])))
	OX = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[264])))
	OY = m.Env.PyDict_SetItem(m, w, OW, OX)
	a = m.M
	if OY < rX {
		H = rX
		goto e
	}
	rZ = 0
	r0 = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[140])))
	O0 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[265])))
	O1 = m.Env.PyDict_SetItem(m, w, OZ, O0)
	a = m.M
	if O1 < rZ {
		H = rZ
		goto e
	}
	r1 = 0
	r2 = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[266])))
	O3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[267])))
	O4 = m.Env.PyDict_SetItem(m, w, O2, O3)
	a = m.M
	if O4 < r1 {
		H = r1
		goto e
	}
	r3 = 0
	r4 = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[268])))
	O6 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[262])))
	O7 = m.Env.PyDict_SetItem(m, w, O5, O6)
	a = m.M
	if O7 < r3 {
		H = r3
		goto e
	}
	r5 = 0
	r6 = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[269])))
	O9 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[270])))
	Pa = m.Env.PyDict_SetItem(m, w, O8, O9)
	a = m.M
	if Pa < r5 {
		H = r5
		goto e
	}
	r7 = 0
	r8 = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[271])))
	Pc = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[270])))
	Pd = m.Env.PyDict_SetItem(m, w, Pb, Pc)
	a = m.M
	if Pd < r7 {
		H = r7
		goto e
	}
	r9 = 0
	sa = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[272])))
	Pf = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[273])))
	Pg = m.Env.PyDict_SetItem(m, w, Pe, Pf)
	a = m.M
	if Pg < r9 {
		H = r9
		goto e
	}
	sb = 0
	sc = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[274])))
	Pi = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[273])))
	Pj = m.Env.PyDict_SetItem(m, w, Ph, Pi)
	a = m.M
	if Pj < sb {
		H = sb
		goto e
	}
	sd = 0
	se = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[275])))
	Pl = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[273])))
	Pm = m.Env.PyDict_SetItem(m, w, Pk, Pl)
	a = m.M
	if Pm < sd {
		H = sd
		goto e
	}
	sf = 0
	sg = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[276])))
	Po = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[273])))
	Pp = m.Env.PyDict_SetItem(m, w, Pn, Po)
	a = m.M
	if Pp < sf {
		H = sf
		goto e
	}
	sh = 0
	si = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[213])))
	Pr = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[273])))
	Ps = m.Env.PyDict_SetItem(m, w, Pq, Pr)
	a = m.M
	if Ps < sh {
		H = sh
		goto e
	}
	sj = 0
	sk = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[277])))
	Pu = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[278])))
	Pv = m.Env.PyDict_SetItem(m, w, Pt, Pu)
	a = m.M
	if Pv < sj {
		H = sj
		goto e
	}
	sl = 0
	sm = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[279])))
	Px = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[262])))
	Py = m.Env.PyDict_SetItem(m, w, Pw, Px)
	a = m.M
	if Py < sl {
		H = sl
		goto e
	}
	sn = 0
	so = m.G1
	Pz = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[280])))
	PA = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[281])))
	PB = m.Env.PyDict_SetItem(m, w, Pz, PA)
	a = m.M
	if PB < sn {
		H = sn
		goto e
	}
	sp = 0
	sq = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[217])))
	PD = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[282])))
	PE = m.Env.PyDict_SetItem(m, w, PC, PD)
	a = m.M
	if PE < sp {
		H = sp
		goto e
	}
	sr = 0
	ss = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[225])))
	PG = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[226])))
	PH = m.Env.PyDict_SetItem(m, w, PF, PG)
	a = m.M
	if PH < sr {
		H = sr
		goto e
	}
	st = 0
	su = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[227])))
	PJ = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[228])))
	PK = m.Env.PyDict_SetItem(m, w, PI, PJ)
	a = m.M
	if PK < st {
		H = st
		goto e
	}
	sv = 0
	sw = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[229])))
	PM = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[230])))
	PN = m.Env.PyDict_SetItem(m, w, PL, PM)
	a = m.M
	if PN < sv {
		H = sv
		goto e
	}
	eo = m.G1
	sx = 0
	PO = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[283])))
	PP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[149])))
	PQ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[42])))
	PR = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[284])))
	S = Fn3795(m, eo+757888, sx, PO, sx, PP, PQ, PR)
	a = m.M
	if S == 0 {
		dO = w
		dP = 1239
		goto M
	}
	PS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	PT = m.G1
	PU = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[285])))
	sy = 0
	sz = m.Env.PyObject_CallObject(m, PU, sy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = sz
	if sz == sy {
		H = S
		goto e
	}
	PV = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[80])))
	ep = Fn3791(m, PW)
	a = m.M
	if ep == 0 {
		fF = w
		fG = 1244
		fH = S
		goto N
	}
	PX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = PX
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	sA = Fn3796(m, ep, b+52, -2147483647)
	a = m.M
	sB = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < sB {
		goto cN
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = sC
	if sC != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cN:
	if sA == 0 {
		sD = 0
		bP = w
		bQ = 1244
		bR = S
		bS = sD
		bT = sD
		goto E
	}
	PY = *(*int32)(unsafe.Add(a, uint32(S)+56))
	*(*int32)(unsafe.Add(a, uint32(PY)+8)) = sA
	PZ = m.G1
	P0 = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[80])))
	dh = Fn3791(m, P0)
	a = m.M
	if dh == 0 {
		fF = w
		fG = 1262
		fH = S
		goto N
	}
	P1 = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[129])))
	eq = Fn3791(m, P2)
	a = m.M
	if eq == 0 {
		DU = w
		DV = 1262
		DW = S
		DX = dh
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eq
	sE = Fn3796(m, dh, b+52, -2147483647)
	a = m.M
	sF = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < sF {
		goto cO
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = sG
	if sG != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
cO:
	sH = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < sH {
		goto cP
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = sI
	if sI != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
cP:
	hD = 0
	if sE == 0 {
		hE = 0
		k = l
		n = w
		o = 1262
		p = S
		j = c
		q = hE
		r = hD
		s = hE
		t = h
		u = i
		v = hE
		goto b
	}
	P3 = *(*int32)(unsafe.Add(a, uint32(S)+56))
	*(*int32)(unsafe.Add(a, uint32(P3)+12)) = sE
	P4 = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(P4)+uint32(_consts[80])))
	di = Fn3791(m, P5)
	a = m.M
	if di == 0 {
		hF = 0
		k = l
		n = w
		o = 1265
		p = S
		j = c
		q = hF
		r = hD
		s = hF
		t = h
		u = i
		v = hF
		goto b
	}
	P6 = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(P6)+uint32(_consts[110])))
	er = Fn3791(m, P7)
	a = m.M
	if er == 0 {
		sJ = 0
		k = l
		n = w
		o = 1266
		p = S
		j = c
		q = sJ
		r = hD
		s = sJ
		t = h
		u = i
		v = di
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	sK = Fn3796(m, di, b+52, -2147483647)
	a = m.M
	sL = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < sL {
		goto cQ
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = sM
	if sM != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
cQ:
	sN = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < sN {
		goto cR
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = sO
	if sO != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cR:
	if sK == 0 {
		sP = 0
		bP = w
		bQ = 1265
		bR = S
		bS = sP
		bT = sP
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = w
	P8 = *(*int32)(unsafe.Add(a, uint32(S)+56))
	*(*int32)(unsafe.Add(a, uint32(P8)+16)) = sK
	P9 = m.G2
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = P9 + 1971
	es = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < es {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = es + 1
	if es == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = es
	if es != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	Qa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qb = m.G9
	Qc = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[286])))
	if Qa != Qb {
		goto fD
	}
	Qd = m.Env.PyDict_SetItem(m, c, sQ, S)
	a = m.M
	sR = Qd
fE:
	if 0 <= sR {
		goto fF
	}
	aM = 1239
	aN = S
x:
	DM = 0
	aD = aM
	aE = aN
	aF = DM
	aG = DM
w:
	V = aD
	W = aE
	X = 0
	Y = aF
	Z = aG
p:
	DN = 0
	k = l
	n = DN
	o = V
	p = W
	j = c
	q = DN
	r = X
	s = Y
	t = h
	u = i
	v = Z
	goto b
fD:
	Qe = m.Env.PyObject_SetItem(m, c, sQ, S)
	a = m.M
	sR = Qe
	goto fE
fF:
	sS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < sS {
		goto cS
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = sT
	if sT != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cS:
	et = 0
	Qf = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[66])))
	aY = Fn3791(m, Qg)
	a = m.M
	if aY == 0 {
		dO = et
		dP = 1322
		goto M
	}
	Qh = m.G26
	if aY == Qh {
		goto cT
	}
	Qi = m.G14
	if aY == Qi {
		goto cT
	}
	Qj = m.G5
	if aY != Qj {
		goto fG
	}
cT:
	Qk = m.G26
	sV = base.B2i32(aY == Qk)
fH:
	sW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < sW {
		goto cU
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = sX
	if sX != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cU:
	if sV == 0 {
		goto fI
	}
	Ql = m.G1
	Qm = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[142])))
	dj = Fn3791(m, Qm)
	a = m.M
	if dj != 0 {
		goto fJ
	}
	dO = et
	dP = 1323
	goto M
fG:
	sU = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	if 0 <= sU {
		sV = sU
		goto fH
	}
	eu = 0
	k = l
	n = eu
	o = 1322
	p = aY
	j = c
	q = eu
	r = eu
	s = eu
	t = h
	u = i
	v = eu
	goto b
O:
	aM = 1326
	aN = aO
	goto x
P:
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP != 0 {
		goto fK
	}
	dO = et
	dP = 1348
	goto M
cV:
	m.Env.X_Py_Dealloc(m, tf)
	a = m.M
	goto P
fI:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto fL
	}
	dO = et
	dP = 1326
	goto M
fJ:
	Qn = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[147])))
	ev = Fn3791(m, Qo)
	a = m.M
	if ev == 0 {
		gf = 0
		k = l
		n = et
		o = 1323
		p = gf
		j = c
		q = dj
		r = gf
		s = gf
		t = h
		u = i
		v = gf
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ev
	bL = Fn3796(m, dj, b+52, -2147483647)
	a = m.M
	sY = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < sY {
		goto cW
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = sZ
	if sZ != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
cW:
	s0 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < s0 {
		goto cX
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = s1
	if s1 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cX:
	if bL == 0 {
		dQ = 1323
		dR = 0
		goto F
	}
	Qp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qq = m.G9
	Qr = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[287])))
	if Qp != Qq {
		goto fM
	}
	Qs = m.Env.PyDict_SetItem(m, c, s2, bL)
	a = m.M
	s3 = Qs
fN:
	if 0 <= s3 {
		goto fO
	}
	ew = 0
	k = l
	n = ew
	o = 1323
	p = bL
	j = c
	q = ew
	r = ew
	s = ew
	t = h
	u = i
	v = ew
	goto b
fM:
	Qt = m.Env.PyObject_SetItem(m, c, s2, bL)
	a = m.M
	s3 = Qt
	goto fN
fO:
	s4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < s4 {
		goto P
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = s5
	if s5 == 0 {
		tf = bL
		goto cV
	}
	goto P
fL:
	s6 = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[252])))
	Qv = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[253])))
	Qw = m.Env.PyDict_SetItem(m, aO, Qu, Qv)
	a = m.M
	if Qw < 0 {
		goto O
	}
	s7 = m.G1
	Qx = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[288])))
	Qy = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[71])))
	Qz = m.Env.PyDict_SetItem(m, aO, Qx, Qy)
	a = m.M
	if Qz < 0 {
		goto O
	}
	s8 = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[289])))
	QB = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[71])))
	QC = m.Env.PyDict_SetItem(m, aO, QA, QB)
	a = m.M
	if QC < 0 {
		goto O
	}
	s9 = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[229])))
	QE = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[290])))
	QF = m.Env.PyDict_SetItem(m, aO, QD, QE)
	a = m.M
	if QF < 0 {
		goto O
	}
	ex = m.G1
	hG = 0
	QG = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[291])))
	QH = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[149])))
	QI = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[42])))
	QJ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[292])))
	aZ = Fn3795(m, ex+757904, hG, QG, hG, QH, QI, QJ)
	a = m.M
	if aZ == hG {
		goto O
	}
	QK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	QL = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(aZ)+64)) = hH
	ta = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < ta {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = ta + 1
fP:
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = aO
	ey = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ey {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ey + 1
	if ey == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ey
	if ey != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ap:
	QM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QN = m.G9
	QO = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[287])))
	if QM != QN {
		goto fQ
	}
	QP = m.Env.PyDict_SetItem(m, c, tb, aZ)
	a = m.M
	tc = QP
fR:
	if 0 <= tc {
		goto fS
	}
	hI = 0
	bU = 1326
	bV = aZ
	bW = hI
	bX = hI
	bY = i
	bZ = hI
	goto B
fQ:
	QQ = m.Env.PyObject_SetItem(m, c, tb, aZ)
	a = m.M
	tc = QQ
	goto fR
fS:
	td = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < td {
		goto P
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = te
	if te != 0 {
		goto P
	}
	tf = aZ
	goto cV
fK:
	tg = 0
	th = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[294])))
	QS = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[295])))
	QT = m.Env.PyDict_SetItem(m, aP, QR, QS)
	a = m.M
	if QT < tg {
		il = tg
		goto aq
	}
	hJ = 0
	ti = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[296])))
	QV = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[295])))
	QW = m.Env.PyDict_SetItem(m, aP, QU, QV)
	a = m.M
	if QW < hJ {
		il = hJ
		goto aq
	}
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		il = hJ
		goto aq
	}
	tj = 0
	tk = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[252])))
	QY = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[297])))
	QZ = m.Env.PyDict_SetItem(m, aA, QX, QY)
	a = m.M
	if QZ < tj {
		dN = tj
		goto G
	}
	tl = 0
	tm = m.G1
	Q0 = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[298])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[299])))
	Q2 = m.Env.PyDict_SetItem(m, aA, Q0, Q1)
	a = m.M
	if Q2 < tl {
		dN = tl
		goto G
	}
	tn = 0
	to = m.G1
	Q3 = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[294])))
	Q4 = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[300])))
	Q5 = m.Env.PyDict_SetItem(m, aA, Q3, Q4)
	a = m.M
	if Q5 < tn {
		dN = tn
		goto G
	}
	tp = 0
	tq = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[296])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[301])))
	Q8 = m.Env.PyDict_SetItem(m, aA, Q6, Q7)
	a = m.M
	if Q8 < tp {
		dN = tp
		goto G
	}
	tr = 0
	ts = m.G1
	Q9 = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[229])))
	Ra = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[230])))
	Rb = m.Env.PyDict_SetItem(m, aA, Q9, Ra)
	a = m.M
	if Rb < tr {
		dN = tr
		goto G
	}
	gg = 0
	ez = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[302])))
	Rd = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[149])))
	Re = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[42])))
	Rf = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[303])))
	a0 = Fn3795(m, ez+757920, gg, Rc, gg, Rd, Re, Rf)
	a = m.M
	if a0 == gg {
		dN = gg
		goto G
	}
	Rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+68)) = aP
	tt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < tt {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = tt + 1
fT:
	*(*int32)(unsafe.Add(a, uint32(a0)+76)) = aA
	tu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < tu {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = tu + 1
fU:
	tv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < tv {
		goto cY
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = tw
	if tw != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cY:
	tx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < tx {
		goto cZ
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ty
	if ty != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cZ:
	Rh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ri = m.G9
	Rj = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(Rj)+uint32(_consts[304])))
	if Rh != Ri {
		goto fV
	}
	Rk = m.Env.PyDict_SetItem(m, c, tz, a0)
	a = m.M
	tA = Rk
fW:
	if 0 <= tA {
		goto fX
	}
	ar = 1348
	as = 0
	at = a0
	goto s
aq:
	gp = 0
	k = l
	n = il
	o = 1348
	p = gp
	j = c
	q = aP
	r = gp
	s = gp
	t = h
	u = i
	v = gp
	goto b
G:
	ik = 0
	k = l
	n = dN
	o = 1348
	p = aA
	j = c
	q = aP
	r = ik
	s = ik
	t = h
	u = i
	v = ik
	goto b
fV:
	Rl = m.Env.PyObject_SetItem(m, c, tz, a0)
	a = m.M
	tA = Rl
	goto fW
fX:
	tB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < tB {
		goto c0
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = tC
	if tC != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
c0:
	x = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if x != 0 {
		goto fY
	}
	ao = 1427
	ap = 0
r:
	DE = 0
	D5 = ao
	D6 = ap
	D7 = DE
	D8 = DE
	goto cB
f:
	DP = O
	DQ = 1427
	DR = 0
	DS = x
	goto fq
ar:
	bP = ii
	bQ = ij
	bR = ac
	bS = 0
	bT = x
	goto E
c1:
	fF = uM
	fG = 1513
	fH = a1
	goto N
H:
	bP = dM
	bQ = 1513
	bR = a1
	bS = 0
	bT = aB
	goto E
c2:
	DL = 0
	k = l
	n = DH
	o = DI
	p = DL
	j = c
	q = a2
	r = DL
	s = DJ
	t = h
	u = i
	v = DK
	goto b
c3:
	DG = 0
	DH = u8
	DI = 1528
	DJ = DG
	DK = DG
	goto c2
c4:
	DH = DF
	DI = 1528
	DJ = 0
	DK = aC
	goto c2
as:
	ih = 0
	k = l
	n = ih
	o = 1528
	p = ig
	j = c
	q = a2
	r = ih
	s = ih
	t = h
	u = i
	v = aC
	goto b
t:
	aM = 1593
	aN = R
	goto x
at:
	aD = ie
	aE = R
	aF = 0
	aG = af
	goto w
C:
	aD = 1824
	aE = bO
	aF = 0
	aG = z
	goto w
I:
	aD = dK
	aE = dL
	aF = 0
	aG = z
	goto w
q:
	dK = 1824
	dL = ad
	goto I
g:
	aM = 2223
	aN = A
	goto x
J:
	aD = dJ
	aE = A
	aF = 0
	aG = ag
	goto w
K:
	aD = dH
	aE = dI
	aF = 0
	aG = B
	goto w
h:
	dH = 2627
	dI = N
	goto K
i:
	aM = 3031
	aN = C
	goto x
L:
	aD = dG
	aE = C
	aF = 0
	aG = ah
	goto w
y:
	aD = 3430
	aE = aS
	aF = 0
	aG = y
	goto w
u:
	ar = 3430
	as = 0
	at = y
	goto s
c5:
	ar = 3430
	as = 0
	at = y
	goto s
S:
	aD = gn
	aE = ai
	aF = 0
	aG = y
	goto w
c6:
	gn = 3476
	goto S
c7:
	gn = 3709
	goto S
j:
	aM = 3829
	aN = D
	goto x
T:
	aD = gm
	aE = D
	aF = 0
	aG = aj
	goto w
c8:
	gm = 3875
	goto T
c9:
	gm = 4108
	goto T
k:
	ar = 4228
	as = 0
	at = E
	goto s
U:
	aD = gl
	aE = ak
	aF = 0
	aG = E
	goto w
da:
	gl = 4274
	goto U
db:
	gl = 4507
	goto U
l:
	aM = 4632
	aN = F
	goto x
V:
	aD = gk
	aE = F
	aF = 0
	aG = al
	goto w
dc:
	gk = 4678
	goto V
dd:
	gk = 4911
	goto V
W:
	ar = 5031
	as = 0
	at = a3
	goto s
fY:
	tD = 0
	tE = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[252])))
	Rn = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[253])))
	Ro = m.Env.PyDict_SetItem(m, x, Rm, Rn)
	a = m.M
	if Ro < tD {
		O = tD
		goto f
	}
	tF = 0
	tG = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[256])))
	Rq = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[71])))
	Rr = m.Env.PyDict_SetItem(m, x, Rp, Rq)
	a = m.M
	if Rr < tF {
		O = tF
		goto f
	}
	tH = 0
	tI = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[257])))
	Rt = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[258])))
	Ru = m.Env.PyDict_SetItem(m, x, Rs, Rt)
	a = m.M
	if Ru < tH {
		O = tH
		goto f
	}
	tJ = 0
	tK = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[259])))
	Rw = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[260])))
	Rx = m.Env.PyDict_SetItem(m, x, Rv, Rw)
	a = m.M
	if Rx < tJ {
		O = tJ
		goto f
	}
	tL = 0
	tM = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[172])))
	Rz = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[261])))
	RA = m.Env.PyDict_SetItem(m, x, Ry, Rz)
	a = m.M
	if RA < tL {
		O = tL
		goto f
	}
	tN = 0
	tO = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[160])))
	RC = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[262])))
	RD = m.Env.PyDict_SetItem(m, x, RB, RC)
	a = m.M
	if RD < tN {
		O = tN
		goto f
	}
	tP = 0
	tQ = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[162])))
	RF = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[262])))
	RG = m.Env.PyDict_SetItem(m, x, RE, RF)
	a = m.M
	if RG < tP {
		O = tP
		goto f
	}
	tR = 0
	tS = m.G1
	RH = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[263])))
	RI = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[253])))
	RJ = m.Env.PyDict_SetItem(m, x, RH, RI)
	a = m.M
	if RJ < tR {
		O = tR
		goto f
	}
	tT = 0
	tU = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[206])))
	RL = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[264])))
	RM = m.Env.PyDict_SetItem(m, x, RK, RL)
	a = m.M
	if RM < tT {
		O = tT
		goto f
	}
	tV = 0
	tW = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[140])))
	RO = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[265])))
	RP = m.Env.PyDict_SetItem(m, x, RN, RO)
	a = m.M
	if RP < tV {
		O = tV
		goto f
	}
	tX = 0
	tY = m.G1
	RQ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[266])))
	RR = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[267])))
	RS = m.Env.PyDict_SetItem(m, x, RQ, RR)
	a = m.M
	if RS < tX {
		O = tX
		goto f
	}
	tZ = 0
	t0 = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[268])))
	RU = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[262])))
	RV = m.Env.PyDict_SetItem(m, x, RT, RU)
	a = m.M
	if RV < tZ {
		O = tZ
		goto f
	}
	t1 = 0
	t2 = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[269])))
	RX = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[270])))
	RY = m.Env.PyDict_SetItem(m, x, RW, RX)
	a = m.M
	if RY < t1 {
		O = t1
		goto f
	}
	t3 = 0
	t4 = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[271])))
	R0 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[270])))
	R1 = m.Env.PyDict_SetItem(m, x, RZ, R0)
	a = m.M
	if R1 < t3 {
		O = t3
		goto f
	}
	t5 = 0
	t6 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[272])))
	R3 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[273])))
	R4 = m.Env.PyDict_SetItem(m, x, R2, R3)
	a = m.M
	if R4 < t5 {
		O = t5
		goto f
	}
	t7 = 0
	t8 = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[274])))
	R6 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[273])))
	R7 = m.Env.PyDict_SetItem(m, x, R5, R6)
	a = m.M
	if R7 < t7 {
		O = t7
		goto f
	}
	t9 = 0
	ua = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[275])))
	R9 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[273])))
	Sa = m.Env.PyDict_SetItem(m, x, R8, R9)
	a = m.M
	if Sa < t9 {
		O = t9
		goto f
	}
	ub = 0
	uc = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[276])))
	Sc = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[273])))
	Sd = m.Env.PyDict_SetItem(m, x, Sb, Sc)
	a = m.M
	if Sd < ub {
		O = ub
		goto f
	}
	ud = 0
	ue = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[213])))
	Sf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[273])))
	Sg = m.Env.PyDict_SetItem(m, x, Se, Sf)
	a = m.M
	if Sg < ud {
		O = ud
		goto f
	}
	uf = 0
	ug = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[277])))
	Si = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[305])))
	Sj = m.Env.PyDict_SetItem(m, x, Sh, Si)
	a = m.M
	if Sj < uf {
		O = uf
		goto f
	}
	uh = 0
	ui = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[279])))
	Sl = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[262])))
	Sm = m.Env.PyDict_SetItem(m, x, Sk, Sl)
	a = m.M
	if Sm < uh {
		O = uh
		goto f
	}
	uj = 0
	uk = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[280])))
	So = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[281])))
	Sp = m.Env.PyDict_SetItem(m, x, Sn, So)
	a = m.M
	if Sp < uj {
		O = uj
		goto f
	}
	ul = 0
	um = m.G1
	Sq = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[217])))
	Sr = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[282])))
	Ss = m.Env.PyDict_SetItem(m, x, Sq, Sr)
	a = m.M
	if Ss < ul {
		O = ul
		goto f
	}
	un = 0
	uo = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[225])))
	Su = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[226])))
	Sv = m.Env.PyDict_SetItem(m, x, St, Su)
	a = m.M
	if Sv < un {
		O = un
		goto f
	}
	up = 0
	uq = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[227])))
	Sx = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[228])))
	Sy = m.Env.PyDict_SetItem(m, x, Sw, Sx)
	a = m.M
	if Sy < up {
		O = up
		goto f
	}
	ur = 0
	us = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[229])))
	SA = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[306])))
	SB = m.Env.PyDict_SetItem(m, x, Sz, SA)
	a = m.M
	if SB < ur {
		O = ur
		goto f
	}
	gh = 0
	eA = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[307])))
	SD = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[149])))
	SE = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[42])))
	SF = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[308])))
	ac = Fn3795(m, eA+757936, gh, SC, gh, SD, SE, SF)
	a = m.M
	if ac == gh {
		O = gh
		goto f
	}
	SG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	hK = 0
	SH = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[285])))
	ut = m.Env.PyObject_CallObject(m, SI, hK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = ut
	if ut == 0 {
		ii = hK
		ij = 1427
		goto ar
	}
	SJ = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[80])))
	eB = Fn3791(m, SK)
	a = m.M
	if eB == 0 {
		ii = hK
		ij = 1431
		goto ar
	}
	SL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = SL
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hL
	uu = Fn3796(m, eB, b+52, -2147483647)
	a = m.M
	uv = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < uv {
		goto de
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = uw
	if uw != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
de:
	if uu == 0 {
		bP = hL
		bQ = 1431
		bR = ac
		bS = 0
		bT = x
		goto E
	}
	SM = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(SM)+8)) = uu
	SN = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(SN)+uint32(_consts[80])))
	dk = Fn3791(m, SO)
	a = m.M
	if dk == 0 {
		ii = hL
		ij = 1449
		goto ar
	}
	SP = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(SP)+uint32(_consts[129])))
	eC = Fn3791(m, SQ)
	a = m.M
	if eC == 0 {
		hM = 0
		k = l
		n = dk
		o = 1449
		p = ac
		j = c
		q = hM
		r = hM
		s = hM
		t = h
		u = i
		v = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eC
	ux = Fn3796(m, dk, b+52, -2147483647)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < uy {
		goto df
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = uz
	if uz != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
df:
	uA = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < uA {
		goto dg
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = uB
	if uB != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
dg:
	hN = 0
	if ux == 0 {
		V = 1449
		W = ac
		X = hN
		Y = 0
		Z = x
		goto p
	}
	SR = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(SR)+12)) = ux
	SS = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[80])))
	dl = Fn3791(m, ST)
	a = m.M
	if dl == 0 {
		V = 1452
		W = ac
		X = hN
		Y = 0
		Z = x
		goto p
	}
	SU = m.G1
	SV = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[110])))
	eD = Fn3791(m, SV)
	a = m.M
	if eD == 0 {
		V = 1453
		W = ac
		X = hN
		Y = dl
		Z = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eD
	uC = Fn3796(m, dl, b+52, -2147483647)
	a = m.M
	uD = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < uD {
		goto dh
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = uE
	if uE != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
dh:
	uF = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < uF {
		goto di
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = uG
	if uG != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
di:
	if uC == 0 {
		uH = 0
		V = 1452
		W = ac
		X = uH
		Y = uH
		Z = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = x
	SW = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(SW)+16)) = uC
	SX = m.G2
	*(*int32)(unsafe.Add(a, uint32(ac)+72)) = SX + 1972
	eE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eE + 1
	if eE == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eE
	if eE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	SY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SZ = m.G9
	S0 = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(S0)+uint32(_consts[309])))
	if SY != SZ {
		goto fZ
	}
	S1 = m.Env.PyDict_SetItem(m, c, uI, ac)
	a = m.M
	uJ = S1
f0:
	if 0 <= uJ {
		goto f1
	}
	aM = 1427
	aN = ac
	goto x
fZ:
	S2 = m.Env.PyObject_SetItem(m, c, uI, ac)
	a = m.M
	uJ = S2
	goto f0
f1:
	uK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < uK {
		goto dj
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = uL
	if uL != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dj:
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		ao = 1513
		ap = 0
		goto r
	}
	uM = 0
	S3 = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[172])))
	S5 = m.G5
	S6 = m.Env.PyDict_SetItem(m, a1, S4, S5)
	a = m.M
	if S6 < uM {
		goto c1
	}
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		goto c1
	}
	uN = 0
	uO = m.G1
	S7 = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[252])))
	S8 = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[253])))
	S9 = m.Env.PyDict_SetItem(m, aB, S7, S8)
	a = m.M
	if S9 < uN {
		dM = uN
		goto H
	}
	uP = 0
	uQ = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[254])))
	Tb = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[255])))
	Tc = m.Env.PyDict_SetItem(m, aB, Ta, Tb)
	a = m.M
	if Tc < uP {
		dM = uP
		goto H
	}
	uR = 0
	uS = m.G1
	Td = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[279])))
	Te = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[262])))
	Tf = m.Env.PyDict_SetItem(m, aB, Td, Te)
	a = m.M
	if Tf < uR {
		dM = uR
		goto H
	}
	uT = 0
	uU = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[172])))
	Th = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[261])))
	Ti = m.Env.PyDict_SetItem(m, aB, Tg, Th)
	a = m.M
	if Ti < uT {
		dM = uT
		goto H
	}
	uV = 0
	uW = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[229])))
	Tk = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[230])))
	Tl = m.Env.PyDict_SetItem(m, aB, Tj, Tk)
	a = m.M
	if Tl < uV {
		dM = uV
		goto H
	}
	gi = 0
	eF = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[310])))
	Tn = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[149])))
	To = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[42])))
	Tp = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[311])))
	aQ = Fn3795(m, eF+757952, gi, Tm, gi, Tn, To, Tp)
	a = m.M
	if aQ == gi {
		dM = gi
		goto H
	}
	Tq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	Tr = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+64)) = hO
	uX = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < uX {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = uX + 1
f2:
	*(*int32)(unsafe.Add(a, uint32(aQ)+68)) = a1
	uY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < uY {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = uY + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = aB
	uZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < uZ {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = uZ + 1
f4:
	u0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < u0 {
		goto dk
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = u1
	if u1 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
dk:
	u2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < u2 {
		goto dl
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = u3
	if u3 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
dl:
	Ts = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Tt = m.G9
	Tu = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[313])))
	if Ts != Tt {
		goto f5
	}
	Tv = m.Env.PyDict_SetItem(m, c, u4, aQ)
	a = m.M
	u5 = Tv
f6:
	if 0 <= u5 {
		goto f7
	}
	hP = 0
	bU = 1513
	bV = aQ
	bW = hP
	bX = hP
	bY = i
	bZ = hP
	goto B
f5:
	Tw = m.Env.PyObject_SetItem(m, c, u4, aQ)
	a = m.M
	u5 = Tw
	goto f6
f7:
	u6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < u6 {
		goto dm
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = u7
	if u7 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dm:
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		ao = 1528
		ap = 0
		goto r
	}
	u8 = 0
	Tx = m.G1
	Ty = *(*int32)(unsafe.Add(a, uint32(Tx)+uint32(_consts[172])))
	Tz = m.G5
	TA = m.Env.PyDict_SetItem(m, a2, Ty, Tz)
	a = m.M
	if TA < u8 {
		goto c3
	}
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		goto c3
	}
	u9 = 0
	va = m.G1
	TB = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[252])))
	TC = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[314])))
	TD = m.Env.PyDict_SetItem(m, aC, TB, TC)
	a = m.M
	if TD < u9 {
		DF = u9
		goto c4
	}
	vb = 0
	vc = m.G1
	TE = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[279])))
	TF = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[315])))
	TG = m.Env.PyDict_SetItem(m, aC, TE, TF)
	a = m.M
	if TG < vb {
		DF = vb
		goto c4
	}
	vd = 0
	ve = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[172])))
	TI = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[316])))
	TJ = m.Env.PyDict_SetItem(m, aC, TH, TI)
	a = m.M
	if TJ < vd {
		ig = vd
		goto as
	}
	vf = 0
	vg = m.G1
	TK = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[229])))
	TL = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[306])))
	TM = m.Env.PyDict_SetItem(m, aC, TK, TL)
	a = m.M
	if TM < vf {
		ig = vf
		goto as
	}
	gj = 0
	eG = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[317])))
	TO = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[149])))
	TP = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[42])))
	TQ = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[318])))
	aR = Fn3795(m, eG+757968, gj, TN, gj, TO, TP, TQ)
	a = m.M
	if aR == gj {
		ig = gj
		goto as
	}
	TR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	TS = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(aR)+64)) = hQ
	vh = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < vh {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = vh + 1
f8:
	*(*int32)(unsafe.Add(a, uint32(aR)+68)) = a2
	vi = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < vi {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = vi + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = aC
	vj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < vj {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = vj + 1
ga:
	vk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < vk {
		goto dn
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = vl
	if vl != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dn:
	vm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < vm {
		goto do
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = vn
	if vn != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
do:
	TT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TU = m.G9
	TV = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[319])))
	if TT != TU {
		goto gb
	}
	TW = m.Env.PyDict_SetItem(m, c, vo, aR)
	a = m.M
	vp = TW
gc:
	if 0 <= vp {
		goto gd
	}
	eH = 0
	k = l
	n = eH
	o = 1528
	p = aR
	j = c
	q = eH
	r = eH
	s = eH
	t = h
	u = i
	v = eH
	goto b
gb:
	TX = m.Env.PyObject_SetItem(m, c, vo, aR)
	a = m.M
	vp = TX
	goto gc
gd:
	vq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < vq {
		goto dp
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = vr
	if vr != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
dp:
	R = m.Env.X_PyDict_NewPresized(m, int32(13))
	a = m.M
	if R == 0 {
		ao = 1593
		ap = 0
		goto r
	}
	vs = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[320])))
	TZ = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[321])))
	T0 = m.Env.PyDict_SetItem(m, R, TY, TZ)
	a = m.M
	if T0 < 0 {
		goto t
	}
	vt = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[322])))
	T2 = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[323])))
	T3 = m.Env.PyDict_SetItem(m, R, T1, T2)
	a = m.M
	if T3 < 0 {
		goto t
	}
	vu = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[259])))
	T5 = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[324])))
	T6 = m.Env.PyDict_SetItem(m, R, T4, T5)
	a = m.M
	if T6 < 0 {
		goto t
	}
	vv = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[172])))
	T8 = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[325])))
	T9 = m.Env.PyDict_SetItem(m, R, T7, T8)
	a = m.M
	if T9 < 0 {
		goto t
	}
	vw = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[206])))
	Ub = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[207])))
	Uc = m.Env.PyDict_SetItem(m, R, Ua, Ub)
	a = m.M
	if Uc < 0 {
		goto t
	}
	vx = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[140])))
	Ue = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[326])))
	Uf = m.Env.PyDict_SetItem(m, R, Ud, Ue)
	a = m.M
	if Uf < 0 {
		goto t
	}
	vy = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[213])))
	Uh = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[327])))
	Ui = m.Env.PyDict_SetItem(m, R, Ug, Uh)
	a = m.M
	if Ui < 0 {
		goto t
	}
	vz = m.G1
	Uj = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[174])))
	Uk = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[328])))
	Ul = m.Env.PyDict_SetItem(m, R, Uj, Uk)
	a = m.M
	if Ul < 0 {
		goto t
	}
	vA = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[208])))
	Un = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[329])))
	Uo = m.Env.PyDict_SetItem(m, R, Um, Un)
	a = m.M
	if Uo < 0 {
		goto t
	}
	vB = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[217])))
	Uq = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[218])))
	Ur = m.Env.PyDict_SetItem(m, R, Up, Uq)
	a = m.M
	if Ur < 0 {
		goto t
	}
	vC = m.G1
	Us = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[225])))
	Ut = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[226])))
	Uu = m.Env.PyDict_SetItem(m, R, Us, Ut)
	a = m.M
	if Uu < 0 {
		goto t
	}
	vD = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[227])))
	Uw = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[228])))
	Ux = m.Env.PyDict_SetItem(m, R, Uv, Uw)
	a = m.M
	if Ux < 0 {
		goto t
	}
	vE = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[229])))
	Uz = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[230])))
	UA = m.Env.PyDict_SetItem(m, R, Uy, Uz)
	a = m.M
	if UA < 0 {
		goto t
	}
	eI = m.G1
	hR = 0
	UB = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[330])))
	UC = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[149])))
	UD = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[42])))
	UE = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[331])))
	af = Fn3795(m, eI+757984, hR, UB, hR, UC, UD, UE)
	a = m.M
	if af == hR {
		goto t
	}
	UF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	UG = m.G1
	UH = *(*int32)(unsafe.Add(a, uint32(UG)+uint32(_consts[233])))
	vF = m.Env.PyObject_CallObject(m, UH, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = vF
	if vF == 0 {
		ie = 1593
		goto at
	}
	UI = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[80])))
	dm = Fn3791(m, UJ)
	a = m.M
	if dm == 0 {
		ie = 1734
		goto at
	}
	UK = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[129])))
	eJ = Fn3791(m, UL)
	a = m.M
	if eJ == 0 {
		V = 1734
		W = R
		X = dm
		Y = 0
		Z = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eJ
	vG = Fn3796(m, dm, b+52, -2147483647)
	a = m.M
	vH = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < vH {
		goto dq
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = vI
	if vI != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
dq:
	vJ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < vJ {
		goto dr
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = vK
	if vK != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
dr:
	if vG == 0 {
		aD = 1734
		aE = R
		aF = 0
		aG = af
		goto w
	}
	UM = *(*int32)(unsafe.Add(a, uint32(af)+56))
	*(*int32)(unsafe.Add(a, uint32(UM)+8)) = vG
	UN = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[80])))
	dn = Fn3791(m, UO)
	a = m.M
	if dn == 0 {
		ie = 1765
		goto at
	}
	UP = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[110])))
	eK = Fn3791(m, UQ)
	a = m.M
	if eK == 0 {
		hS = 0
		k = l
		n = dn
		o = 1765
		p = R
		j = c
		q = hS
		r = hS
		s = hS
		t = h
		u = i
		v = af
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eK
	vL = Fn3796(m, dn, b+52, -2147483647)
	a = m.M
	vM = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < vM {
		goto ds
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = vN
	if vN != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
ds:
	vO = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < vO {
		goto dt
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = vP
	if vP != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
dt:
	if vL == 0 {
		vQ = 0
		V = 1765
		W = R
		X = vQ
		Y = vQ
		Z = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = R
	UR = *(*int32)(unsafe.Add(a, uint32(af)+56))
	*(*int32)(unsafe.Add(a, uint32(UR)+12)) = vL
	US = m.G2
	*(*int32)(unsafe.Add(a, uint32(af)+72)) = US + 1973
	eL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eL + 1
	if eL == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eL
	if eL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	UT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	UU = m.G9
	UV = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(UV)+uint32(_consts[332])))
	if UT != UU {
		goto ge
	}
	UW = m.Env.PyDict_SetItem(m, c, vR, af)
	a = m.M
	vS = UW
gf:
	if 0 <= vS {
		goto gg
	}
	ar = 1593
	as = 0
	at = af
	goto s
ge:
	UX = m.Env.PyObject_SetItem(m, c, vR, af)
	a = m.M
	vS = UX
	goto gf
gg:
	vT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < vT {
		goto du
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = vU
	if vU != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
du:
	z = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if z == 0 {
		ao = 1824
		ap = 0
		goto r
	}
	vV = 0
	vW = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[252])))
	UZ = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[333])))
	U0 = m.Env.PyDict_SetItem(m, z, UY, UZ)
	a = m.M
	if U0 < vV {
		bO = vV
		goto C
	}
	vX = 0
	vY = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[256])))
	U2 = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[334])))
	U3 = m.Env.PyDict_SetItem(m, z, U1, U2)
	a = m.M
	if U3 < vX {
		bO = vX
		goto C
	}
	vZ = 0
	v0 = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[257])))
	U5 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[335])))
	U6 = m.Env.PyDict_SetItem(m, z, U4, U5)
	a = m.M
	if U6 < vZ {
		bO = vZ
		goto C
	}
	v1 = 0
	v2 = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[259])))
	U8 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[336])))
	U9 = m.Env.PyDict_SetItem(m, z, U7, U8)
	a = m.M
	if U9 < v1 {
		bO = v1
		goto C
	}
	v3 = 0
	v4 = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[172])))
	Vb = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[337])))
	Vc = m.Env.PyDict_SetItem(m, z, Va, Vb)
	a = m.M
	if Vc < v3 {
		bO = v3
		goto C
	}
	v5 = 0
	v6 = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[160])))
	Ve = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[338])))
	Vf = m.Env.PyDict_SetItem(m, z, Vd, Ve)
	a = m.M
	if Vf < v5 {
		bO = v5
		goto C
	}
	v7 = 0
	v8 = m.G1
	Vg = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[162])))
	Vh = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[339])))
	Vi = m.Env.PyDict_SetItem(m, z, Vg, Vh)
	a = m.M
	if Vi < v7 {
		bO = v7
		goto C
	}
	v9 = 0
	wa = m.G1
	Vj = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[263])))
	Vk = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[340])))
	Vl = m.Env.PyDict_SetItem(m, z, Vj, Vk)
	a = m.M
	if Vl < v9 {
		ad = v9
		goto q
	}
	wb = 0
	wc = m.G1
	Vm = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[206])))
	Vn = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[341])))
	Vo = m.Env.PyDict_SetItem(m, z, Vm, Vn)
	a = m.M
	if Vo < wb {
		ad = wb
		goto q
	}
	wd = 0
	we = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[140])))
	Vq = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[342])))
	Vr = m.Env.PyDict_SetItem(m, z, Vp, Vq)
	a = m.M
	if Vr < wd {
		ad = wd
		goto q
	}
	wf = 0
	wg = m.G1
	Vs = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[268])))
	Vt = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[343])))
	Vu = m.Env.PyDict_SetItem(m, z, Vs, Vt)
	a = m.M
	if Vu < wf {
		ad = wf
		goto q
	}
	wh = 0
	wi = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[269])))
	Vw = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[344])))
	Vx = m.Env.PyDict_SetItem(m, z, Vv, Vw)
	a = m.M
	if Vx < wh {
		ad = wh
		goto q
	}
	wj = 0
	wk = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[271])))
	Vz = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[345])))
	VA = m.Env.PyDict_SetItem(m, z, Vy, Vz)
	a = m.M
	if VA < wj {
		ad = wj
		goto q
	}
	wl = 0
	wm = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[272])))
	VC = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[346])))
	VD = m.Env.PyDict_SetItem(m, z, VB, VC)
	a = m.M
	if VD < wl {
		ad = wl
		goto q
	}
	wn = 0
	wo = m.G1
	VE = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[274])))
	VF = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[347])))
	VG = m.Env.PyDict_SetItem(m, z, VE, VF)
	a = m.M
	if VG < wn {
		ad = wn
		goto q
	}
	wp = 0
	wq = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[275])))
	VI = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[348])))
	VJ = m.Env.PyDict_SetItem(m, z, VH, VI)
	a = m.M
	if VJ < wp {
		ad = wp
		goto q
	}
	wr = 0
	ws = m.G1
	VK = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[276])))
	VL = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[349])))
	VM = m.Env.PyDict_SetItem(m, z, VK, VL)
	a = m.M
	if VM < wr {
		ad = wr
		goto q
	}
	wt = 0
	wu = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[213])))
	VO = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[350])))
	VP = m.Env.PyDict_SetItem(m, z, VN, VO)
	a = m.M
	if VP < wt {
		ad = wt
		goto q
	}
	wv = 0
	ww = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[277])))
	VR = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[351])))
	VS = m.Env.PyDict_SetItem(m, z, VQ, VR)
	a = m.M
	if VS < wv {
		ad = wv
		goto q
	}
	wx = 0
	wy = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[279])))
	VU = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[352])))
	VV = m.Env.PyDict_SetItem(m, z, VT, VU)
	a = m.M
	if VV < wx {
		ad = wx
		goto q
	}
	wz = 0
	wA = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[208])))
	VX = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[329])))
	VY = m.Env.PyDict_SetItem(m, z, VW, VX)
	a = m.M
	if VY < wz {
		ad = wz
		goto q
	}
	wB = 0
	wC = m.G1
	VZ = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[280])))
	V0 = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[353])))
	V1 = m.Env.PyDict_SetItem(m, z, VZ, V0)
	a = m.M
	if V1 < wB {
		ad = wB
		goto q
	}
	wD = 0
	wE = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[217])))
	V3 = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[218])))
	V4 = m.Env.PyDict_SetItem(m, z, V2, V3)
	a = m.M
	if V4 < wD {
		ad = wD
		goto q
	}
	wF = 0
	wG = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[225])))
	V6 = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[226])))
	V7 = m.Env.PyDict_SetItem(m, z, V5, V6)
	a = m.M
	if V7 < wF {
		ad = wF
		goto q
	}
	wH = 0
	wI = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[227])))
	V9 = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[228])))
	Wa = m.Env.PyDict_SetItem(m, z, V8, V9)
	a = m.M
	if Wa < wH {
		ad = wH
		goto q
	}
	wJ = 0
	wK = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[229])))
	Wc = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[306])))
	Wd = m.Env.PyDict_SetItem(m, z, Wb, Wc)
	a = m.M
	if Wd < wJ {
		ad = wJ
		goto q
	}
	eM = m.G1
	wL = 0
	We = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[354])))
	Wf = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[149])))
	Wg = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[42])))
	Wh = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[355])))
	T = Fn3795(m, eM+758000, wL, We, wL, Wf, Wg, Wh)
	a = m.M
	if T == 0 {
		ar = 1824
		as = 0
		at = z
		goto s
	}
	Wi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	Wj = m.G1
	Wk = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[285])))
	wM = 0
	wN = m.Env.PyObject_CallObject(m, Wk, wM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = wN
	if wN == wM {
		ad = T
		goto q
	}
	Wl = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(Wl)+uint32(_consts[80])))
	eN = Fn3791(m, Wm)
	a = m.M
	if eN == 0 {
		dK = 1870
		dL = T
		goto I
	}
	Wn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Wn
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	wO = Fn3796(m, eN, b+52, -2147483647)
	a = m.M
	wP = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < wP {
		goto dv
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = wQ
	if wQ != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
dv:
	if wO == 0 {
		dK = 1870
		dL = T
		goto I
	}
	Wo = *(*int32)(unsafe.Add(a, uint32(T)+56))
	*(*int32)(unsafe.Add(a, uint32(Wo)+8)) = wO
	Wp = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(Wp)+uint32(_consts[80])))
	do = Fn3791(m, Wq)
	a = m.M
	if do == 0 {
		dK = 2103
		dL = T
		goto I
	}
	Wr = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(Wr)+uint32(_consts[129])))
	eO = Fn3791(m, Ws)
	a = m.M
	if eO == 0 {
		hT = 0
		k = l
		n = do
		o = 2103
		p = T
		j = c
		q = hT
		r = hT
		s = hT
		t = h
		u = i
		v = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eO
	wR = Fn3796(m, do, b+52, -2147483647)
	a = m.M
	wS = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < wS {
		goto dw
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = wT
	if wT != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
dw:
	wU = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < wU {
		goto dx
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = wV
	if wV != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
dx:
	if wR == 0 {
		dK = 2103
		dL = T
		goto I
	}
	Wt = *(*int32)(unsafe.Add(a, uint32(T)+56))
	*(*int32)(unsafe.Add(a, uint32(Wt)+12)) = wR
	Wu = m.G1
	Wv = *(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[80])))
	dp = Fn3791(m, Wv)
	a = m.M
	if dp == 0 {
		dK = 2154
		dL = T
		goto I
	}
	Ww = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[110])))
	eP = Fn3791(m, Wx)
	a = m.M
	if eP == 0 {
		V = 2154
		W = T
		X = dp
		Y = 0
		Z = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eP
	wW = Fn3796(m, dp, b+52, -2147483647)
	a = m.M
	wX = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < wX {
		goto dy
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = wY
	if wY != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
dy:
	wZ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < wZ {
		goto dz
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = w0
	if w0 != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
dz:
	if wW == 0 {
		w1 = 0
		V = 2154
		W = T
		X = w1
		Y = w1
		Z = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = z
	Wy = *(*int32)(unsafe.Add(a, uint32(T)+56))
	*(*int32)(unsafe.Add(a, uint32(Wy)+16)) = wW
	Wz = m.G2
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = Wz + 1974
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eQ + 1
	if eQ == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eQ
	if eQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aw:
	WA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	WB = m.G9
	WC = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[356])))
	if WA != WB {
		goto gh
	}
	WD = m.Env.PyDict_SetItem(m, c, w2, T)
	a = m.M
	w3 = WD
gi:
	if 0 <= w3 {
		goto gj
	}
	aM = 1824
	aN = T
	goto x
gh:
	WE = m.Env.PyObject_SetItem(m, c, w2, T)
	a = m.M
	w3 = WE
	goto gi
gj:
	w4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < w4 {
		goto dA
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = w5
	if w5 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
dA:
	A = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if A == 0 {
		ao = 2223
		ap = 0
		goto r
	}
	w6 = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[252])))
	WG = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[333])))
	WH = m.Env.PyDict_SetItem(m, A, WF, WG)
	a = m.M
	if WH < 0 {
		goto g
	}
	w7 = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[256])))
	WJ = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[334])))
	WK = m.Env.PyDict_SetItem(m, A, WI, WJ)
	a = m.M
	if WK < 0 {
		goto g
	}
	w8 = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[257])))
	WM = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[335])))
	WN = m.Env.PyDict_SetItem(m, A, WL, WM)
	a = m.M
	if WN < 0 {
		goto g
	}
	w9 = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[259])))
	WP = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[336])))
	WQ = m.Env.PyDict_SetItem(m, A, WO, WP)
	a = m.M
	if WQ < 0 {
		goto g
	}
	xa = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[172])))
	WS = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[337])))
	WT = m.Env.PyDict_SetItem(m, A, WR, WS)
	a = m.M
	if WT < 0 {
		goto g
	}
	xb = m.G1
	WU = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[160])))
	WV = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[338])))
	WW = m.Env.PyDict_SetItem(m, A, WU, WV)
	a = m.M
	if WW < 0 {
		goto g
	}
	xc = m.G1
	WX = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[162])))
	WY = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[339])))
	WZ = m.Env.PyDict_SetItem(m, A, WX, WY)
	a = m.M
	if WZ < 0 {
		goto g
	}
	xd = m.G1
	W0 = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[263])))
	W1 = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[340])))
	W2 = m.Env.PyDict_SetItem(m, A, W0, W1)
	a = m.M
	if W2 < 0 {
		goto g
	}
	xe = m.G1
	W3 = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[206])))
	W4 = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[341])))
	W5 = m.Env.PyDict_SetItem(m, A, W3, W4)
	a = m.M
	if W5 < 0 {
		goto g
	}
	xf = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[140])))
	W7 = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[342])))
	W8 = m.Env.PyDict_SetItem(m, A, W6, W7)
	a = m.M
	if W8 < 0 {
		goto g
	}
	xg = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[268])))
	Xa = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[343])))
	Xb = m.Env.PyDict_SetItem(m, A, W9, Xa)
	a = m.M
	if Xb < 0 {
		goto g
	}
	xh = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[269])))
	Xd = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[344])))
	Xe = m.Env.PyDict_SetItem(m, A, Xc, Xd)
	a = m.M
	if Xe < 0 {
		goto g
	}
	xi = m.G1
	Xf = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[271])))
	Xg = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[345])))
	Xh = m.Env.PyDict_SetItem(m, A, Xf, Xg)
	a = m.M
	if Xh < 0 {
		goto g
	}
	xj = m.G1
	Xi = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[272])))
	Xj = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[346])))
	Xk = m.Env.PyDict_SetItem(m, A, Xi, Xj)
	a = m.M
	if Xk < 0 {
		goto g
	}
	xk = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[274])))
	Xm = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[347])))
	Xn = m.Env.PyDict_SetItem(m, A, Xl, Xm)
	a = m.M
	if Xn < 0 {
		goto g
	}
	xl = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[275])))
	Xp = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[348])))
	Xq = m.Env.PyDict_SetItem(m, A, Xo, Xp)
	a = m.M
	if Xq < 0 {
		goto g
	}
	xm = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[276])))
	Xs = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[349])))
	Xt = m.Env.PyDict_SetItem(m, A, Xr, Xs)
	a = m.M
	if Xt < 0 {
		goto g
	}
	xn = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[213])))
	Xv = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[350])))
	Xw = m.Env.PyDict_SetItem(m, A, Xu, Xv)
	a = m.M
	if Xw < 0 {
		goto g
	}
	xo = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[277])))
	Xy = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[351])))
	Xz = m.Env.PyDict_SetItem(m, A, Xx, Xy)
	a = m.M
	if Xz < 0 {
		goto g
	}
	xp = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[279])))
	XB = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[352])))
	XC = m.Env.PyDict_SetItem(m, A, XA, XB)
	a = m.M
	if XC < 0 {
		goto g
	}
	xq = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[208])))
	XE = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[329])))
	XF = m.Env.PyDict_SetItem(m, A, XD, XE)
	a = m.M
	if XF < 0 {
		goto g
	}
	xr = m.G1
	XG = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[280])))
	XH = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[353])))
	XI = m.Env.PyDict_SetItem(m, A, XG, XH)
	a = m.M
	if XI < 0 {
		goto g
	}
	xs = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[217])))
	XK = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[218])))
	XL = m.Env.PyDict_SetItem(m, A, XJ, XK)
	a = m.M
	if XL < 0 {
		goto g
	}
	xt = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[225])))
	XN = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[226])))
	XO = m.Env.PyDict_SetItem(m, A, XM, XN)
	a = m.M
	if XO < 0 {
		goto g
	}
	xu = m.G1
	XP = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[227])))
	XQ = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[228])))
	XR = m.Env.PyDict_SetItem(m, A, XP, XQ)
	a = m.M
	if XR < 0 {
		goto g
	}
	xv = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[229])))
	XT = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[306])))
	XU = m.Env.PyDict_SetItem(m, A, XS, XT)
	a = m.M
	if XU < 0 {
		goto g
	}
	eR = m.G1
	hU = 0
	XV = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[357])))
	XW = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[149])))
	XX = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[42])))
	XY = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[358])))
	ag = Fn3795(m, eR+758016, hU, XV, hU, XW, XX, XY)
	a = m.M
	if ag == hU {
		goto g
	}
	XZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	X0 = m.G1
	X1 = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[285])))
	xw = m.Env.PyObject_CallObject(m, X1, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = xw
	if xw == 0 {
		dJ = 2223
		goto J
	}
	X2 = m.G1
	X3 = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[80])))
	eS = Fn3791(m, X3)
	a = m.M
	if eS == 0 {
		dJ = 2269
		goto J
	}
	X4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	xx = Fn3796(m, eS, b+52, -2147483647)
	a = m.M
	xy = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < xy {
		goto dB
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = xz
	if xz != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
dB:
	if xx == 0 {
		dJ = 2269
		goto J
	}
	X5 = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(X5)+8)) = xx
	X6 = m.G1
	X7 = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[80])))
	dq = Fn3791(m, X7)
	a = m.M
	if dq == 0 {
		dJ = 2502
		goto J
	}
	X8 = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(X8)+uint32(_consts[129])))
	eT = Fn3791(m, X9)
	a = m.M
	if eT == 0 {
		V = 2502
		W = A
		X = dq
		Y = 0
		Z = ag
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT
	xA = Fn3796(m, dq, b+52, -2147483647)
	a = m.M
	xB = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < xB {
		goto dC
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = xC
	if xC != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
dC:
	xD = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < xD {
		goto dD
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = xE
	if xE != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
dD:
	if xA == 0 {
		dJ = 2502
		goto J
	}
	Ya = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(Ya)+12)) = xA
	Yb = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(Yb)+uint32(_consts[80])))
	dr = Fn3791(m, Yc)
	a = m.M
	if dr == 0 {
		dJ = 2553
		goto J
	}
	Yd = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[110])))
	eU = Fn3791(m, Ye)
	a = m.M
	if eU == 0 {
		hV = 0
		k = l
		n = dr
		o = 2553
		p = A
		j = c
		q = hV
		r = hV
		s = hV
		t = h
		u = i
		v = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eU
	xF = Fn3796(m, dr, b+52, -2147483647)
	a = m.M
	xG = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < xG {
		goto dE
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = xH
	if xH != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
dE:
	xI = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < xI {
		goto dF
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = xJ
	if xJ != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
dF:
	if xF == 0 {
		xK = 0
		V = 2553
		W = A
		X = xK
		Y = xK
		Z = ag
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = A
	Yf = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(Yf)+16)) = xF
	Yg = m.G2
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = Yg + 1975
	eV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eV {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eV + 1
	if eV == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eV
	if eV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	Yh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Yi = m.G9
	Yj = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[359])))
	if Yh != Yi {
		goto gk
	}
	Yk = m.Env.PyDict_SetItem(m, c, xL, ag)
	a = m.M
	xM = Yk
gl:
	if 0 <= xM {
		goto gm
	}
	ar = 2223
	as = 0
	at = ag
	goto s
gk:
	Yl = m.Env.PyObject_SetItem(m, c, xL, ag)
	a = m.M
	xM = Yl
	goto gl
gm:
	xN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < xN {
		goto dG
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = xO
	if xO != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
dG:
	B = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if B == 0 {
		ao = 2627
		ap = 0
		goto r
	}
	xP = 0
	xQ = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[252])))
	Yn = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[333])))
	Yo = m.Env.PyDict_SetItem(m, B, Ym, Yn)
	a = m.M
	if Yo < xP {
		N = xP
		goto h
	}
	xR = 0
	xS = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[256])))
	Yq = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[334])))
	Yr = m.Env.PyDict_SetItem(m, B, Yp, Yq)
	a = m.M
	if Yr < xR {
		N = xR
		goto h
	}
	xT = 0
	xU = m.G1
	Ys = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[257])))
	Yt = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[335])))
	Yu = m.Env.PyDict_SetItem(m, B, Ys, Yt)
	a = m.M
	if Yu < xT {
		N = xT
		goto h
	}
	xV = 0
	xW = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[259])))
	Yw = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[336])))
	Yx = m.Env.PyDict_SetItem(m, B, Yv, Yw)
	a = m.M
	if Yx < xV {
		N = xV
		goto h
	}
	xX = 0
	xY = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[172])))
	Yz = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[337])))
	YA = m.Env.PyDict_SetItem(m, B, Yy, Yz)
	a = m.M
	if YA < xX {
		N = xX
		goto h
	}
	xZ = 0
	x0 = m.G1
	YB = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[160])))
	YC = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[338])))
	YD = m.Env.PyDict_SetItem(m, B, YB, YC)
	a = m.M
	if YD < xZ {
		N = xZ
		goto h
	}
	x1 = 0
	x2 = m.G1
	YE = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[162])))
	YF = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[339])))
	YG = m.Env.PyDict_SetItem(m, B, YE, YF)
	a = m.M
	if YG < x1 {
		N = x1
		goto h
	}
	x3 = 0
	x4 = m.G1
	YH = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[263])))
	YI = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[340])))
	YJ = m.Env.PyDict_SetItem(m, B, YH, YI)
	a = m.M
	if YJ < x3 {
		N = x3
		goto h
	}
	x5 = 0
	x6 = m.G1
	YK = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[206])))
	YL = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[341])))
	YM = m.Env.PyDict_SetItem(m, B, YK, YL)
	a = m.M
	if YM < x5 {
		N = x5
		goto h
	}
	x7 = 0
	x8 = m.G1
	YN = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[140])))
	YO = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[342])))
	YP = m.Env.PyDict_SetItem(m, B, YN, YO)
	a = m.M
	if YP < x7 {
		N = x7
		goto h
	}
	x9 = 0
	ya = m.G1
	YQ = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[268])))
	YR = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[343])))
	YS = m.Env.PyDict_SetItem(m, B, YQ, YR)
	a = m.M
	if YS < x9 {
		N = x9
		goto h
	}
	yb = 0
	yc = m.G1
	YT = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[269])))
	YU = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[344])))
	YV = m.Env.PyDict_SetItem(m, B, YT, YU)
	a = m.M
	if YV < yb {
		N = yb
		goto h
	}
	yd = 0
	ye = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[271])))
	YX = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[345])))
	YY = m.Env.PyDict_SetItem(m, B, YW, YX)
	a = m.M
	if YY < yd {
		N = yd
		goto h
	}
	yf = 0
	yg = m.G1
	YZ = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[272])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[346])))
	Y1 = m.Env.PyDict_SetItem(m, B, YZ, Y0)
	a = m.M
	if Y1 < yf {
		N = yf
		goto h
	}
	yh = 0
	yi = m.G1
	Y2 = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[274])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[347])))
	Y4 = m.Env.PyDict_SetItem(m, B, Y2, Y3)
	a = m.M
	if Y4 < yh {
		N = yh
		goto h
	}
	yj = 0
	yk = m.G1
	Y5 = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[275])))
	Y6 = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[348])))
	Y7 = m.Env.PyDict_SetItem(m, B, Y5, Y6)
	a = m.M
	if Y7 < yj {
		N = yj
		goto h
	}
	yl = 0
	ym = m.G1
	Y8 = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[276])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[349])))
	Za = m.Env.PyDict_SetItem(m, B, Y8, Y9)
	a = m.M
	if Za < yl {
		N = yl
		goto h
	}
	yn = 0
	yo = m.G1
	Zb = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[213])))
	Zc = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[350])))
	Zd = m.Env.PyDict_SetItem(m, B, Zb, Zc)
	a = m.M
	if Zd < yn {
		N = yn
		goto h
	}
	yp = 0
	yq = m.G1
	Ze = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[277])))
	Zf = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[351])))
	Zg = m.Env.PyDict_SetItem(m, B, Ze, Zf)
	a = m.M
	if Zg < yp {
		N = yp
		goto h
	}
	yr = 0
	ys = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[279])))
	Zi = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[352])))
	Zj = m.Env.PyDict_SetItem(m, B, Zh, Zi)
	a = m.M
	if Zj < yr {
		N = yr
		goto h
	}
	yt = 0
	yu = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[208])))
	Zl = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[329])))
	Zm = m.Env.PyDict_SetItem(m, B, Zk, Zl)
	a = m.M
	if Zm < yt {
		N = yt
		goto h
	}
	yv = 0
	yw = m.G1
	Zn = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[280])))
	Zo = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[353])))
	Zp = m.Env.PyDict_SetItem(m, B, Zn, Zo)
	a = m.M
	if Zp < yv {
		N = yv
		goto h
	}
	yx = 0
	yy = m.G1
	Zq = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[217])))
	Zr = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[218])))
	Zs = m.Env.PyDict_SetItem(m, B, Zq, Zr)
	a = m.M
	if Zs < yx {
		N = yx
		goto h
	}
	yz = 0
	yA = m.G1
	Zt = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[225])))
	Zu = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[226])))
	Zv = m.Env.PyDict_SetItem(m, B, Zt, Zu)
	a = m.M
	if Zv < yz {
		N = yz
		goto h
	}
	yB = 0
	yC = m.G1
	Zw = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[227])))
	Zx = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[228])))
	Zy = m.Env.PyDict_SetItem(m, B, Zw, Zx)
	a = m.M
	if Zy < yB {
		N = yB
		goto h
	}
	yD = 0
	yE = m.G1
	Zz = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[229])))
	ZA = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[306])))
	ZB = m.Env.PyDict_SetItem(m, B, Zz, ZA)
	a = m.M
	if ZB < yD {
		N = yD
		goto h
	}
	eW = m.G1
	yF = 0
	ZC = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[360])))
	ZD = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[149])))
	ZE = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[42])))
	ZF = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[361])))
	U = Fn3795(m, eW+758032, yF, ZC, yF, ZD, ZE, ZF)
	a = m.M
	if U == 0 {
		ar = 2627
		as = 0
		at = B
		goto s
	}
	ZG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	ZH = m.G1
	ZI = *(*int32)(unsafe.Add(a, uint32(ZH)+uint32(_consts[285])))
	yG = 0
	yH = m.Env.PyObject_CallObject(m, ZI, yG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = yH
	if yH == yG {
		N = U
		goto h
	}
	ZJ = m.G1
	ZK = *(*int32)(unsafe.Add(a, uint32(ZJ)+uint32(_consts[80])))
	eX = Fn3791(m, ZK)
	a = m.M
	if eX == 0 {
		dH = 2673
		dI = U
		goto K
	}
	ZL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ZL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	yI = Fn3796(m, eX, b+52, -2147483647)
	a = m.M
	yJ = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < yJ {
		goto dH
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = yK
	if yK != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
dH:
	if yI == 0 {
		dH = 2673
		dI = U
		goto K
	}
	ZM = *(*int32)(unsafe.Add(a, uint32(U)+56))
	*(*int32)(unsafe.Add(a, uint32(ZM)+8)) = yI
	ZN = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(ZN)+uint32(_consts[80])))
	ds = Fn3791(m, ZO)
	a = m.M
	if ds == 0 {
		dH = 2906
		dI = U
		goto K
	}
	ZP = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[129])))
	eY = Fn3791(m, ZQ)
	a = m.M
	if eY == 0 {
		hW = 0
		k = l
		n = ds
		o = 2906
		p = U
		j = c
		q = hW
		r = hW
		s = hW
		t = h
		u = i
		v = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eY
	yL = Fn3796(m, ds, b+52, -2147483647)
	a = m.M
	yM = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < yM {
		goto dI
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = yN
	if yN != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
dI:
	yO = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < yO {
		goto dJ
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = yP
	if yP != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
dJ:
	if yL == 0 {
		dH = 2906
		dI = U
		goto K
	}
	ZR = *(*int32)(unsafe.Add(a, uint32(U)+56))
	*(*int32)(unsafe.Add(a, uint32(ZR)+12)) = yL
	ZS = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[80])))
	dt = Fn3791(m, ZT)
	a = m.M
	if dt == 0 {
		dH = 2957
		dI = U
		goto K
	}
	ZU = m.G1
	ZV = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[110])))
	eZ = Fn3791(m, ZV)
	a = m.M
	if eZ == 0 {
		V = 2957
		W = U
		X = dt
		Y = 0
		Z = B
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eZ
	yQ = Fn3796(m, dt, b+52, -2147483647)
	a = m.M
	yR = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < yR {
		goto dK
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = yS
	if yS != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
dK:
	yT = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < yT {
		goto dL
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = yU
	if yU != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
dL:
	if yQ == 0 {
		yV = 0
		V = 2957
		W = U
		X = yV
		Y = yV
		Z = B
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = B
	ZW = *(*int32)(unsafe.Add(a, uint32(U)+56))
	*(*int32)(unsafe.Add(a, uint32(ZW)+16)) = yQ
	ZX = m.G2
	*(*int32)(unsafe.Add(a, uint32(U)+72)) = ZX + 1976
	e0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = e0 + 1
	if e0 == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = e0
	if e0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ay:
	ZY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ZZ = m.G9
	Z0 = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(Z0)+uint32(_consts[362])))
	if ZY != ZZ {
		goto gn
	}
	Z1 = m.Env.PyDict_SetItem(m, c, yW, U)
	a = m.M
	yX = Z1
gp:
	if 0 <= yX {
		goto gq
	}
	aM = 2627
	aN = U
	goto x
gn:
	Z2 = m.Env.PyObject_SetItem(m, c, yW, U)
	a = m.M
	yX = Z2
	goto gp
gq:
	yY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < yY {
		goto dM
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = yZ
	if yZ != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
dM:
	C = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if C == 0 {
		ao = 3031
		ap = 0
		goto r
	}
	y0 = m.G1
	Z3 = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[252])))
	Z4 = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[333])))
	Z5 = m.Env.PyDict_SetItem(m, C, Z3, Z4)
	a = m.M
	if Z5 < 0 {
		goto i
	}
	y1 = m.G1
	Z6 = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[256])))
	Z7 = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[334])))
	Z8 = m.Env.PyDict_SetItem(m, C, Z6, Z7)
	a = m.M
	if Z8 < 0 {
		goto i
	}
	y2 = m.G1
	Z9 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[257])))
	aaa = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[335])))
	aab = m.Env.PyDict_SetItem(m, C, Z9, aaa)
	a = m.M
	if aab < 0 {
		goto i
	}
	y3 = m.G1
	aac = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[259])))
	aad = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[336])))
	aae = m.Env.PyDict_SetItem(m, C, aac, aad)
	a = m.M
	if aae < 0 {
		goto i
	}
	y4 = m.G1
	aaf = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[172])))
	aag = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[337])))
	aah = m.Env.PyDict_SetItem(m, C, aaf, aag)
	a = m.M
	if aah < 0 {
		goto i
	}
	y5 = m.G1
	aai = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[160])))
	aaj = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[338])))
	aak = m.Env.PyDict_SetItem(m, C, aai, aaj)
	a = m.M
	if aak < 0 {
		goto i
	}
	y6 = m.G1
	aal = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[162])))
	aam = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[339])))
	aan = m.Env.PyDict_SetItem(m, C, aal, aam)
	a = m.M
	if aan < 0 {
		goto i
	}
	y7 = m.G1
	aao = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[263])))
	aap = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[340])))
	aaq = m.Env.PyDict_SetItem(m, C, aao, aap)
	a = m.M
	if aaq < 0 {
		goto i
	}
	y8 = m.G1
	aar = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[206])))
	aas = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[341])))
	aat = m.Env.PyDict_SetItem(m, C, aar, aas)
	a = m.M
	if aat < 0 {
		goto i
	}
	y9 = m.G1
	aau = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[140])))
	aav = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[342])))
	aaw = m.Env.PyDict_SetItem(m, C, aau, aav)
	a = m.M
	if aaw < 0 {
		goto i
	}
	za = m.G1
	aax = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[268])))
	aay = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[343])))
	aaz = m.Env.PyDict_SetItem(m, C, aax, aay)
	a = m.M
	if aaz < 0 {
		goto i
	}
	zb = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[269])))
	aaB = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[344])))
	aaC = m.Env.PyDict_SetItem(m, C, aaA, aaB)
	a = m.M
	if aaC < 0 {
		goto i
	}
	zc = m.G1
	aaD = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[271])))
	aaE = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[345])))
	aaF = m.Env.PyDict_SetItem(m, C, aaD, aaE)
	a = m.M
	if aaF < 0 {
		goto i
	}
	zd = m.G1
	aaG = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[272])))
	aaH = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[346])))
	aaI = m.Env.PyDict_SetItem(m, C, aaG, aaH)
	a = m.M
	if aaI < 0 {
		goto i
	}
	ze = m.G1
	aaJ = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[274])))
	aaK = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[347])))
	aaL = m.Env.PyDict_SetItem(m, C, aaJ, aaK)
	a = m.M
	if aaL < 0 {
		goto i
	}
	zf = m.G1
	aaM = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[275])))
	aaN = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[348])))
	aaO = m.Env.PyDict_SetItem(m, C, aaM, aaN)
	a = m.M
	if aaO < 0 {
		goto i
	}
	zg = m.G1
	aaP = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[276])))
	aaQ = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[349])))
	aaR = m.Env.PyDict_SetItem(m, C, aaP, aaQ)
	a = m.M
	if aaR < 0 {
		goto i
	}
	zh = m.G1
	aaS = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[213])))
	aaT = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[350])))
	aaU = m.Env.PyDict_SetItem(m, C, aaS, aaT)
	a = m.M
	if aaU < 0 {
		goto i
	}
	zi = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[277])))
	aaW = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[351])))
	aaX = m.Env.PyDict_SetItem(m, C, aaV, aaW)
	a = m.M
	if aaX < 0 {
		goto i
	}
	zj = m.G1
	aaY = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[279])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[352])))
	aa0 = m.Env.PyDict_SetItem(m, C, aaY, aaZ)
	a = m.M
	if aa0 < 0 {
		goto i
	}
	zk = m.G1
	aa1 = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[208])))
	aa2 = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[329])))
	aa3 = m.Env.PyDict_SetItem(m, C, aa1, aa2)
	a = m.M
	if aa3 < 0 {
		goto i
	}
	zl = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[280])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[353])))
	aa6 = m.Env.PyDict_SetItem(m, C, aa4, aa5)
	a = m.M
	if aa6 < 0 {
		goto i
	}
	zm = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[217])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[218])))
	aa9 = m.Env.PyDict_SetItem(m, C, aa7, aa8)
	a = m.M
	if aa9 < 0 {
		goto i
	}
	zn = m.G1
	aba = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[225])))
	abb = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[226])))
	abc = m.Env.PyDict_SetItem(m, C, aba, abb)
	a = m.M
	if abc < 0 {
		goto i
	}
	zo = m.G1
	abd = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[227])))
	abe = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[228])))
	abf = m.Env.PyDict_SetItem(m, C, abd, abe)
	a = m.M
	if abf < 0 {
		goto i
	}
	zp = m.G1
	abg = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[229])))
	abh = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[306])))
	abi = m.Env.PyDict_SetItem(m, C, abg, abh)
	a = m.M
	if abi < 0 {
		goto i
	}
	e1 = m.G1
	hX = 0
	abj = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[363])))
	abk = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[149])))
	abl = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[42])))
	abm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[364])))
	ah = Fn3795(m, e1+758048, hX, abj, hX, abk, abl, abm)
	a = m.M
	if ah == hX {
		goto i
	}
	abn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	abo = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[285])))
	zq = m.Env.PyObject_CallObject(m, abp, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = zq
	if zq == 0 {
		dG = 3031
		goto L
	}
	abq = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(abq)+uint32(_consts[80])))
	e2 = Fn3791(m, abr)
	a = m.M
	if e2 == 0 {
		dG = 3077
		goto L
	}
	abs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = abs
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	zr = Fn3796(m, e2, b+52, -2147483647)
	a = m.M
	zs = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < zs {
		goto dN
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = zt
	if zt != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
dN:
	if zr == 0 {
		dG = 3077
		goto L
	}
	abt = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	*(*int32)(unsafe.Add(a, uint32(abt)+8)) = zr
	abu = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(abu)+uint32(_consts[80])))
	du = Fn3791(m, abv)
	a = m.M
	if du == 0 {
		dG = 3310
		goto L
	}
	abw = m.G1
	abx = *(*int32)(unsafe.Add(a, uint32(abw)+uint32(_consts[129])))
	e3 = Fn3791(m, abx)
	a = m.M
	if e3 == 0 {
		V = 3310
		W = C
		X = du
		Y = 0
		Z = ah
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	zu = Fn3796(m, du, b+52, -2147483647)
	a = m.M
	zv = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < zv {
		goto dO
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = zw
	if zw != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
dO:
	zx = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < zx {
		goto dP
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = zy
	if zy != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
dP:
	if zu == 0 {
		dG = 3310
		goto L
	}
	aby = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	*(*int32)(unsafe.Add(a, uint32(aby)+12)) = zu
	abz = m.G1
	abA = *(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[80])))
	dv = Fn3791(m, abA)
	a = m.M
	if dv == 0 {
		dG = 3361
		goto L
	}
	abB = m.G1
	abC = *(*int32)(unsafe.Add(a, uint32(abB)+uint32(_consts[110])))
	e4 = Fn3791(m, abC)
	a = m.M
	if e4 == 0 {
		hY = 0
		k = l
		n = dv
		o = 3361
		p = C
		j = c
		q = hY
		r = hY
		s = hY
		t = h
		u = i
		v = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e4
	zz = Fn3796(m, dv, b+52, -2147483647)
	a = m.M
	zA = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < zA {
		goto dQ
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = zB
	if zB != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
dQ:
	zC = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < zC {
		goto dR
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = zD
	if zD != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
dR:
	if zz == 0 {
		zE = 0
		V = 3361
		W = C
		X = zE
		Y = zE
		Z = ah
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = C
	abD = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	*(*int32)(unsafe.Add(a, uint32(abD)+16)) = zz
	abE = m.G2
	*(*int32)(unsafe.Add(a, uint32(ah)+72)) = abE + 1977
	e5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = e5 + 1
	if e5 == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = e5
	if e5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	abF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abG = m.G9
	abH = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(abH)+uint32(_consts[365])))
	if abF != abG {
		goto gr
	}
	abI = m.Env.PyDict_SetItem(m, c, zF, ah)
	a = m.M
	zG = abI
gs:
	if 0 <= zG {
		goto gt
	}
	ar = 3031
	as = 0
	at = ah
	goto s
gr:
	abJ = m.Env.PyObject_SetItem(m, c, zF, ah)
	a = m.M
	zG = abJ
	goto gs
gt:
	zH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < zH {
		goto dS
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = zI
	if zI != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dS:
	y = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if y == 0 {
		ao = 3430
		ap = 0
		goto r
	}
	zJ = 0
	zK = m.G1
	abK = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[252])))
	abL = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[333])))
	abM = m.Env.PyDict_SetItem(m, y, abK, abL)
	a = m.M
	if abM < zJ {
		aS = zJ
		goto y
	}
	zL = 0
	zM = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[256])))
	abO = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[334])))
	abP = m.Env.PyDict_SetItem(m, y, abN, abO)
	a = m.M
	if abP < zL {
		aS = zL
		goto y
	}
	zN = 0
	zO = m.G1
	abQ = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[257])))
	abR = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[335])))
	abS = m.Env.PyDict_SetItem(m, y, abQ, abR)
	a = m.M
	if abS < zN {
		aS = zN
		goto y
	}
	zP = 0
	zQ = m.G1
	abT = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[259])))
	abU = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[336])))
	abV = m.Env.PyDict_SetItem(m, y, abT, abU)
	a = m.M
	if abV < zP {
		aS = zP
		goto y
	}
	zR = 0
	zS = m.G1
	abW = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[172])))
	abX = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[337])))
	abY = m.Env.PyDict_SetItem(m, y, abW, abX)
	a = m.M
	if abY < zR {
		aS = zR
		goto y
	}
	zT = 0
	zU = m.G1
	abZ = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[160])))
	ab0 = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[338])))
	ab1 = m.Env.PyDict_SetItem(m, y, abZ, ab0)
	a = m.M
	if ab1 < zT {
		aS = zT
		goto y
	}
	zV = 0
	zW = m.G1
	ab2 = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[162])))
	ab3 = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[339])))
	ab4 = m.Env.PyDict_SetItem(m, y, ab2, ab3)
	a = m.M
	if ab4 < zV {
		aS = zV
		goto y
	}
	zX = 0
	zY = m.G1
	ab5 = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[263])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[340])))
	ab7 = m.Env.PyDict_SetItem(m, y, ab5, ab6)
	a = m.M
	if ab7 < zX {
		aS = zX
		goto y
	}
	zZ = 0
	z0 = m.G1
	ab8 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[206])))
	ab9 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[341])))
	aca = m.Env.PyDict_SetItem(m, y, ab8, ab9)
	a = m.M
	if aca < zZ {
		aS = zZ
		goto y
	}
	z1 = 0
	z2 = m.G1
	acb = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[140])))
	acc = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[342])))
	acd = m.Env.PyDict_SetItem(m, y, acb, acc)
	a = m.M
	if acd < z1 {
		aS = z1
		goto y
	}
	z3 = 0
	z4 = m.G1
	ace = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[268])))
	acf = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[343])))
	acg = m.Env.PyDict_SetItem(m, y, ace, acf)
	a = m.M
	if acg < z3 {
		aS = z3
		goto y
	}
	z5 = m.G1
	ach = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[269])))
	aci = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[344])))
	acj = m.Env.PyDict_SetItem(m, y, ach, aci)
	a = m.M
	if acj < 0 {
		goto u
	}
	z6 = m.G1
	ack = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[271])))
	acl = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[345])))
	acm = m.Env.PyDict_SetItem(m, y, ack, acl)
	a = m.M
	if acm < 0 {
		goto u
	}
	z7 = m.G1
	acn = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[272])))
	aco = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[346])))
	acp = m.Env.PyDict_SetItem(m, y, acn, aco)
	a = m.M
	if acp < 0 {
		goto u
	}
	z8 = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[274])))
	acr = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[347])))
	acs = m.Env.PyDict_SetItem(m, y, acq, acr)
	a = m.M
	if acs < 0 {
		goto u
	}
	z9 = m.G1
	act = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[275])))
	acu = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[348])))
	acv = m.Env.PyDict_SetItem(m, y, act, acu)
	a = m.M
	if acv < 0 {
		goto u
	}
	Aa = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[276])))
	acx = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[349])))
	acy = m.Env.PyDict_SetItem(m, y, acw, acx)
	a = m.M
	if acy < 0 {
		goto u
	}
	Ab = m.G1
	acz = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[213])))
	acA = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[350])))
	acB = m.Env.PyDict_SetItem(m, y, acz, acA)
	a = m.M
	if acB < 0 {
		goto u
	}
	Ac = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[277])))
	acD = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[351])))
	acE = m.Env.PyDict_SetItem(m, y, acC, acD)
	a = m.M
	if acE < 0 {
		goto u
	}
	Ad = m.G1
	acF = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[279])))
	acG = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[352])))
	acH = m.Env.PyDict_SetItem(m, y, acF, acG)
	a = m.M
	if acH < 0 {
		goto u
	}
	Ae = m.G1
	acI = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[208])))
	acJ = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[329])))
	acK = m.Env.PyDict_SetItem(m, y, acI, acJ)
	a = m.M
	if acK < 0 {
		goto u
	}
	Af = m.G1
	acL = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[280])))
	acM = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[353])))
	acN = m.Env.PyDict_SetItem(m, y, acL, acM)
	a = m.M
	if acN < 0 {
		goto u
	}
	Ag = m.G1
	acO = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[217])))
	acP = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[218])))
	acQ = m.Env.PyDict_SetItem(m, y, acO, acP)
	a = m.M
	if acQ < 0 {
		goto u
	}
	Ah = m.G1
	acR = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[225])))
	acS = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[226])))
	acT = m.Env.PyDict_SetItem(m, y, acR, acS)
	a = m.M
	if acT < 0 {
		goto u
	}
	Ai = m.G1
	acU = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[227])))
	acV = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[228])))
	acW = m.Env.PyDict_SetItem(m, y, acU, acV)
	a = m.M
	if acW < 0 {
		goto u
	}
	Aj = m.G1
	acX = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[229])))
	acY = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[306])))
	acZ = m.Env.PyDict_SetItem(m, y, acX, acY)
	a = m.M
	if acZ < 0 {
		goto c5
	}
	e6 = m.G1
	hZ = 0
	ac0 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[366])))
	ac1 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[149])))
	ac2 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[42])))
	ac3 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[367])))
	ai = Fn3795(m, e6+758064, hZ, ac0, hZ, ac1, ac2, ac3)
	a = m.M
	if ai == hZ {
		goto c5
	}
	ac4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	ac5 = m.G1
	ac6 = *(*int32)(unsafe.Add(a, uint32(ac5)+uint32(_consts[285])))
	Ak = m.Env.PyObject_CallObject(m, ac6, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+56)) = Ak
	if Ak == 0 {
		gn = 3430
		goto S
	}
	ac7 = m.G1
	ac8 = *(*int32)(unsafe.Add(a, uint32(ac7)+uint32(_consts[80])))
	e7 = Fn3791(m, ac8)
	a = m.M
	if e7 == 0 {
		goto c6
	}
	ac9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Al = Fn3796(m, e7, b+52, -2147483647)
	a = m.M
	Am = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < Am {
		goto dT
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = An
	if An != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
dT:
	if Al == 0 {
		goto c6
	}
	ada = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	*(*int32)(unsafe.Add(a, uint32(ada)+8)) = Al
	adb = m.G1
	adc = *(*int32)(unsafe.Add(a, uint32(adb)+uint32(_consts[80])))
	dw = Fn3791(m, adc)
	a = m.M
	if dw == 0 {
		goto c7
	}
	add = m.G1
	ade = *(*int32)(unsafe.Add(a, uint32(add)+uint32(_consts[129])))
	e8 = Fn3791(m, ade)
	a = m.M
	if e8 == 0 {
		h0 = 0
		k = l
		n = dw
		o = 3709
		p = ai
		j = c
		q = h0
		r = h0
		s = h0
		t = h
		u = i
		v = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e8
	Ao = Fn3796(m, dw, b+52, -2147483647)
	a = m.M
	Ap = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Ap {
		goto dU
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = Aq
	if Aq != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
dU:
	Ar = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < Ar {
		goto dV
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = As
	if As != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
dV:
	if Ao == 0 {
		goto c7
	}
	adf = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	*(*int32)(unsafe.Add(a, uint32(adf)+12)) = Ao
	adg = m.G1
	adh = *(*int32)(unsafe.Add(a, uint32(adg)+uint32(_consts[80])))
	dx = Fn3791(m, adh)
	a = m.M
	if dx == 0 {
		gn = 3760
		goto S
	}
	adi = m.G1
	adj = *(*int32)(unsafe.Add(a, uint32(adi)+uint32(_consts[110])))
	e9 = Fn3791(m, adj)
	a = m.M
	if e9 == 0 {
		V = 3760
		W = ai
		X = dx
		Y = 0
		Z = y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e9
	At = Fn3796(m, dx, b+52, -2147483647)
	a = m.M
	Au = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < Au {
		goto dW
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = Av
	if Av != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
dW:
	Aw = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < Aw {
		goto dX
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = Ax
	if Ax != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
dX:
	if At == 0 {
		Ay = 0
		V = 3760
		W = ai
		X = Ay
		Y = Ay
		Z = y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = y
	adk = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	*(*int32)(unsafe.Add(a, uint32(adk)+16)) = At
	adl = m.G2
	*(*int32)(unsafe.Add(a, uint32(ai)+72)) = adl + 1978
	fa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fa {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fa + 1
	if fa == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fa
	if fa != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	adm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	adn = m.G9
	ado = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(ado)+uint32(_consts[368])))
	if adm != adn {
		goto gu
	}
	adp = m.Env.PyDict_SetItem(m, c, Az, ai)
	a = m.M
	AA = adp
gv:
	if 0 <= AA {
		goto gw
	}
	aM = 3430
	aN = ai
	goto x
gu:
	adq = m.Env.PyObject_SetItem(m, c, Az, ai)
	a = m.M
	AA = adq
	goto gv
gw:
	AB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < AB {
		goto dY
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = AC
	if AC != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dY:
	D = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if D == 0 {
		ao = 3829
		ap = 0
		goto r
	}
	AD = m.G1
	adr = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[252])))
	ads = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[333])))
	adt = m.Env.PyDict_SetItem(m, D, adr, ads)
	a = m.M
	if adt < 0 {
		goto j
	}
	AE = m.G1
	adu = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[256])))
	adv = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[334])))
	adw = m.Env.PyDict_SetItem(m, D, adu, adv)
	a = m.M
	if adw < 0 {
		goto j
	}
	AF = m.G1
	adx = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[257])))
	ady = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[335])))
	adz = m.Env.PyDict_SetItem(m, D, adx, ady)
	a = m.M
	if adz < 0 {
		goto j
	}
	AG = m.G1
	adA = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[259])))
	adB = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[336])))
	adC = m.Env.PyDict_SetItem(m, D, adA, adB)
	a = m.M
	if adC < 0 {
		goto j
	}
	AH = m.G1
	adD = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[172])))
	adE = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[337])))
	adF = m.Env.PyDict_SetItem(m, D, adD, adE)
	a = m.M
	if adF < 0 {
		goto j
	}
	AI = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[160])))
	adH = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[338])))
	adI = m.Env.PyDict_SetItem(m, D, adG, adH)
	a = m.M
	if adI < 0 {
		goto j
	}
	AJ = m.G1
	adJ = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[162])))
	adK = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[339])))
	adL = m.Env.PyDict_SetItem(m, D, adJ, adK)
	a = m.M
	if adL < 0 {
		goto j
	}
	AK = m.G1
	adM = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[263])))
	adN = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[340])))
	adO = m.Env.PyDict_SetItem(m, D, adM, adN)
	a = m.M
	if adO < 0 {
		goto j
	}
	AL = m.G1
	adP = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[206])))
	adQ = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[341])))
	adR = m.Env.PyDict_SetItem(m, D, adP, adQ)
	a = m.M
	if adR < 0 {
		goto j
	}
	AM = m.G1
	adS = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[140])))
	adT = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[342])))
	adU = m.Env.PyDict_SetItem(m, D, adS, adT)
	a = m.M
	if adU < 0 {
		goto j
	}
	AN = m.G1
	adV = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[268])))
	adW = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[343])))
	adX = m.Env.PyDict_SetItem(m, D, adV, adW)
	a = m.M
	if adX < 0 {
		goto j
	}
	AO = m.G1
	adY = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[269])))
	adZ = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[344])))
	ad0 = m.Env.PyDict_SetItem(m, D, adY, adZ)
	a = m.M
	if ad0 < 0 {
		goto j
	}
	AP = m.G1
	ad1 = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[271])))
	ad2 = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[345])))
	ad3 = m.Env.PyDict_SetItem(m, D, ad1, ad2)
	a = m.M
	if ad3 < 0 {
		goto j
	}
	AQ = m.G1
	ad4 = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[272])))
	ad5 = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[346])))
	ad6 = m.Env.PyDict_SetItem(m, D, ad4, ad5)
	a = m.M
	if ad6 < 0 {
		goto j
	}
	AR = m.G1
	ad7 = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[274])))
	ad8 = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[347])))
	ad9 = m.Env.PyDict_SetItem(m, D, ad7, ad8)
	a = m.M
	if ad9 < 0 {
		goto j
	}
	AS = m.G1
	aea = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[275])))
	aeb = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[348])))
	aec = m.Env.PyDict_SetItem(m, D, aea, aeb)
	a = m.M
	if aec < 0 {
		goto j
	}
	AT = m.G1
	aed = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[276])))
	aee = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[349])))
	aef = m.Env.PyDict_SetItem(m, D, aed, aee)
	a = m.M
	if aef < 0 {
		goto j
	}
	AU = m.G1
	aeg = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[213])))
	aeh = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[350])))
	aei = m.Env.PyDict_SetItem(m, D, aeg, aeh)
	a = m.M
	if aei < 0 {
		goto j
	}
	AV = m.G1
	aej = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[277])))
	aek = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[351])))
	ael = m.Env.PyDict_SetItem(m, D, aej, aek)
	a = m.M
	if ael < 0 {
		goto j
	}
	AW = m.G1
	aem = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[279])))
	aen = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[352])))
	aeo = m.Env.PyDict_SetItem(m, D, aem, aen)
	a = m.M
	if aeo < 0 {
		goto j
	}
	AX = m.G1
	aep = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[208])))
	aeq = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[329])))
	aer = m.Env.PyDict_SetItem(m, D, aep, aeq)
	a = m.M
	if aer < 0 {
		goto j
	}
	AY = m.G1
	aes = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[280])))
	aet = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[353])))
	aeu = m.Env.PyDict_SetItem(m, D, aes, aet)
	a = m.M
	if aeu < 0 {
		goto j
	}
	AZ = m.G1
	aev = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[217])))
	aew = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[218])))
	aex = m.Env.PyDict_SetItem(m, D, aev, aew)
	a = m.M
	if aex < 0 {
		goto j
	}
	A0 = m.G1
	aey = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[225])))
	aez = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[226])))
	aeA = m.Env.PyDict_SetItem(m, D, aey, aez)
	a = m.M
	if aeA < 0 {
		goto j
	}
	A1 = m.G1
	aeB = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[227])))
	aeC = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[228])))
	aeD = m.Env.PyDict_SetItem(m, D, aeB, aeC)
	a = m.M
	if aeD < 0 {
		goto j
	}
	A2 = m.G1
	aeE = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[229])))
	aeF = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[306])))
	aeG = m.Env.PyDict_SetItem(m, D, aeE, aeF)
	a = m.M
	if aeG < 0 {
		goto j
	}
	fb = m.G1
	h1 = 0
	aeH = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[369])))
	aeI = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[149])))
	aeJ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[42])))
	aeK = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[370])))
	aj = Fn3795(m, fb+758080, h1, aeH, h1, aeI, aeJ, aeK)
	a = m.M
	if aj == h1 {
		goto j
	}
	aeL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	aeM = m.G1
	aeN = *(*int32)(unsafe.Add(a, uint32(aeM)+uint32(_consts[285])))
	A3 = m.Env.PyObject_CallObject(m, aeN, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = A3
	if A3 == 0 {
		gm = 3829
		goto T
	}
	aeO = m.G1
	aeP = *(*int32)(unsafe.Add(a, uint32(aeO)+uint32(_consts[80])))
	fc = Fn3791(m, aeP)
	a = m.M
	if fc == 0 {
		goto c8
	}
	aeQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aeQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	A4 = Fn3796(m, fc, b+52, -2147483647)
	a = m.M
	A5 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < A5 {
		goto dZ
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = A6
	if A6 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
dZ:
	if A4 == 0 {
		goto c8
	}
	aeR = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aeR)+8)) = A4
	aeS = m.G1
	aeT = *(*int32)(unsafe.Add(a, uint32(aeS)+uint32(_consts[80])))
	dy = Fn3791(m, aeT)
	a = m.M
	if dy == 0 {
		goto c9
	}
	aeU = m.G1
	aeV = *(*int32)(unsafe.Add(a, uint32(aeU)+uint32(_consts[129])))
	fd = Fn3791(m, aeV)
	a = m.M
	if fd == 0 {
		V = 4108
		W = D
		X = dy
		Y = 0
		Z = aj
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fd
	A7 = Fn3796(m, dy, b+52, -2147483647)
	a = m.M
	A8 = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < A8 {
		goto d0
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = A9
	if A9 != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
d0:
	Ba = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < Ba {
		goto d1
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = Bb
	if Bb != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
d1:
	if A7 == 0 {
		goto c9
	}
	aeW = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aeW)+12)) = A7
	aeX = m.G1
	aeY = *(*int32)(unsafe.Add(a, uint32(aeX)+uint32(_consts[80])))
	dz = Fn3791(m, aeY)
	a = m.M
	if dz == 0 {
		gm = 4159
		goto T
	}
	aeZ = m.G1
	ae0 = *(*int32)(unsafe.Add(a, uint32(aeZ)+uint32(_consts[110])))
	fe = Fn3791(m, ae0)
	a = m.M
	if fe == 0 {
		h2 = 0
		k = l
		n = dz
		o = 4159
		p = D
		j = c
		q = h2
		r = h2
		s = h2
		t = h
		u = i
		v = aj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fe
	Bc = Fn3796(m, dz, b+52, -2147483647)
	a = m.M
	Bd = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < Bd {
		goto d2
	}
	Be = Bd + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = Be
	if Be != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
d2:
	Bf = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Bf {
		goto d3
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Bg
	if Bg != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
d3:
	if Bc == 0 {
		Bh = 0
		V = 4159
		W = D
		X = Bh
		Y = Bh
		Z = aj
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = D
	ae1 = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(ae1)+16)) = Bc
	ae2 = m.G2
	*(*int32)(unsafe.Add(a, uint32(aj)+72)) = ae2 + 1979
	ff = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ff {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ff + 1
	if ff == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ff
	if ff != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	ae3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae4 = m.G9
	ae5 = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(ae5)+uint32(_consts[371])))
	if ae3 != ae4 {
		goto gx
	}
	ae6 = m.Env.PyDict_SetItem(m, c, Bi, aj)
	a = m.M
	Bj = ae6
gy:
	if 0 <= Bj {
		goto gz
	}
	ar = 3829
	as = 0
	at = aj
	goto s
gx:
	ae7 = m.Env.PyObject_SetItem(m, c, Bi, aj)
	a = m.M
	Bj = ae7
	goto gy
gz:
	Bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < Bk {
		goto d4
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = Bl
	if Bl != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
d4:
	E = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if E == 0 {
		ao = 4228
		ap = 0
		goto r
	}
	Bm = m.G1
	ae8 = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[252])))
	ae9 = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[333])))
	afa = m.Env.PyDict_SetItem(m, E, ae8, ae9)
	a = m.M
	if afa < 0 {
		goto k
	}
	Bn = m.G1
	afb = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[256])))
	afc = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[334])))
	afd = m.Env.PyDict_SetItem(m, E, afb, afc)
	a = m.M
	if afd < 0 {
		goto k
	}
	Bo = m.G1
	afe = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[257])))
	aff = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[335])))
	afg = m.Env.PyDict_SetItem(m, E, afe, aff)
	a = m.M
	if afg < 0 {
		goto k
	}
	Bp = m.G1
	afh = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[259])))
	afi = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[336])))
	afj = m.Env.PyDict_SetItem(m, E, afh, afi)
	a = m.M
	if afj < 0 {
		goto k
	}
	Bq = m.G1
	afk = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[172])))
	afl = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[337])))
	afm = m.Env.PyDict_SetItem(m, E, afk, afl)
	a = m.M
	if afm < 0 {
		goto k
	}
	Br = m.G1
	afn = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[160])))
	afo = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[338])))
	afp = m.Env.PyDict_SetItem(m, E, afn, afo)
	a = m.M
	if afp < 0 {
		goto k
	}
	Bs = m.G1
	afq = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[162])))
	afr = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[339])))
	afs = m.Env.PyDict_SetItem(m, E, afq, afr)
	a = m.M
	if afs < 0 {
		goto k
	}
	Bt = m.G1
	aft = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[263])))
	afu = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[340])))
	afv = m.Env.PyDict_SetItem(m, E, aft, afu)
	a = m.M
	if afv < 0 {
		goto k
	}
	Bu = m.G1
	afw = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[206])))
	afx = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[341])))
	afy = m.Env.PyDict_SetItem(m, E, afw, afx)
	a = m.M
	if afy < 0 {
		goto k
	}
	Bv = m.G1
	afz = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[140])))
	afA = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[342])))
	afB = m.Env.PyDict_SetItem(m, E, afz, afA)
	a = m.M
	if afB < 0 {
		goto k
	}
	Bw = m.G1
	afC = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[268])))
	afD = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[343])))
	afE = m.Env.PyDict_SetItem(m, E, afC, afD)
	a = m.M
	if afE < 0 {
		goto k
	}
	Bx = m.G1
	afF = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[269])))
	afG = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[344])))
	afH = m.Env.PyDict_SetItem(m, E, afF, afG)
	a = m.M
	if afH < 0 {
		goto k
	}
	By = m.G1
	afI = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[271])))
	afJ = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[345])))
	afK = m.Env.PyDict_SetItem(m, E, afI, afJ)
	a = m.M
	if afK < 0 {
		goto k
	}
	Bz = m.G1
	afL = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[272])))
	afM = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[346])))
	afN = m.Env.PyDict_SetItem(m, E, afL, afM)
	a = m.M
	if afN < 0 {
		goto k
	}
	BA = m.G1
	afO = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[274])))
	afP = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[347])))
	afQ = m.Env.PyDict_SetItem(m, E, afO, afP)
	a = m.M
	if afQ < 0 {
		goto k
	}
	BB = m.G1
	afR = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[275])))
	afS = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[348])))
	afT = m.Env.PyDict_SetItem(m, E, afR, afS)
	a = m.M
	if afT < 0 {
		goto k
	}
	BC = m.G1
	afU = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[276])))
	afV = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[349])))
	afW = m.Env.PyDict_SetItem(m, E, afU, afV)
	a = m.M
	if afW < 0 {
		goto k
	}
	BD = m.G1
	afX = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[213])))
	afY = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[350])))
	afZ = m.Env.PyDict_SetItem(m, E, afX, afY)
	a = m.M
	if afZ < 0 {
		goto k
	}
	BE = m.G1
	af0 = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[277])))
	af1 = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[351])))
	af2 = m.Env.PyDict_SetItem(m, E, af0, af1)
	a = m.M
	if af2 < 0 {
		goto k
	}
	BF = m.G1
	af3 = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[279])))
	af4 = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[352])))
	af5 = m.Env.PyDict_SetItem(m, E, af3, af4)
	a = m.M
	if af5 < 0 {
		goto k
	}
	BG = m.G1
	af6 = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[208])))
	af7 = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[329])))
	af8 = m.Env.PyDict_SetItem(m, E, af6, af7)
	a = m.M
	if af8 < 0 {
		goto k
	}
	BH = m.G1
	af9 = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[280])))
	aga = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[353])))
	agb = m.Env.PyDict_SetItem(m, E, af9, aga)
	a = m.M
	if agb < 0 {
		goto k
	}
	BI = m.G1
	agc = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[217])))
	agd = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[218])))
	age = m.Env.PyDict_SetItem(m, E, agc, agd)
	a = m.M
	if age < 0 {
		goto k
	}
	BJ = m.G1
	agf = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[225])))
	agg = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[226])))
	agh = m.Env.PyDict_SetItem(m, E, agf, agg)
	a = m.M
	if agh < 0 {
		goto k
	}
	BK = m.G1
	agi = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[227])))
	agj = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[228])))
	agk = m.Env.PyDict_SetItem(m, E, agi, agj)
	a = m.M
	if agk < 0 {
		goto k
	}
	BL = m.G1
	agl = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[229])))
	agm = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[306])))
	agn = m.Env.PyDict_SetItem(m, E, agl, agm)
	a = m.M
	if agn < 0 {
		goto k
	}
	fg = m.G1
	h3 = 0
	ago = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[372])))
	agp = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[149])))
	agq = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[42])))
	agr = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[373])))
	ak = Fn3795(m, fg+758096, h3, ago, h3, agp, agq, agr)
	a = m.M
	if ak == h3 {
		goto k
	}
	ags = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	agt = m.G1
	agu = *(*int32)(unsafe.Add(a, uint32(agt)+uint32(_consts[285])))
	BM = m.Env.PyObject_CallObject(m, agu, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+56)) = BM
	if BM == 0 {
		gl = 4228
		goto U
	}
	agv = m.G1
	agw = *(*int32)(unsafe.Add(a, uint32(agv)+uint32(_consts[80])))
	fh = Fn3791(m, agw)
	a = m.M
	if fh == 0 {
		goto da
	}
	agx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = agx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	BN = Fn3796(m, fh, b+52, -2147483647)
	a = m.M
	BO = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < BO {
		goto d5
	}
	BP = BO + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = BP
	if BP != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
d5:
	if BN == 0 {
		goto da
	}
	agy = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	*(*int32)(unsafe.Add(a, uint32(agy)+8)) = BN
	agz = m.G1
	agA = *(*int32)(unsafe.Add(a, uint32(agz)+uint32(_consts[80])))
	dA = Fn3791(m, agA)
	a = m.M
	if dA == 0 {
		goto db
	}
	agB = m.G1
	agC = *(*int32)(unsafe.Add(a, uint32(agB)+uint32(_consts[129])))
	fi = Fn3791(m, agC)
	a = m.M
	if fi == 0 {
		h4 = 0
		k = l
		n = dA
		o = 4507
		p = ak
		j = c
		q = h4
		r = h4
		s = h4
		t = h
		u = i
		v = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fi
	BQ = Fn3796(m, dA, b+52, -2147483647)
	a = m.M
	BR = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < BR {
		goto d6
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = BS
	if BS != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
d6:
	BT = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < BT {
		goto d7
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = BU
	if BU != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
d7:
	if BQ == 0 {
		goto db
	}
	agD = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	*(*int32)(unsafe.Add(a, uint32(agD)+12)) = BQ
	agE = m.G1
	agF = *(*int32)(unsafe.Add(a, uint32(agE)+uint32(_consts[80])))
	dB = Fn3791(m, agF)
	a = m.M
	if dB == 0 {
		gl = 4558
		goto U
	}
	agG = m.G1
	agH = *(*int32)(unsafe.Add(a, uint32(agG)+uint32(_consts[110])))
	fj = Fn3791(m, agH)
	a = m.M
	if fj == 0 {
		V = 4558
		W = ak
		X = dB
		Y = 0
		Z = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fj
	BV = Fn3796(m, dB, b+52, -2147483647)
	a = m.M
	BW = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < BW {
		goto d8
	}
	BX = BW + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = BX
	if BX != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
d8:
	BY = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < BY {
		goto d9
	}
	BZ = BY + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = BZ
	if BZ != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
d9:
	if BV == 0 {
		B0 = 0
		V = 4558
		W = ak
		X = B0
		Y = B0
		Z = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = E
	agI = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	*(*int32)(unsafe.Add(a, uint32(agI)+16)) = BV
	agJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(ak)+72)) = agJ + 1980
	fk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fk {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fk + 1
	if fk == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fk
	if fk != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	agK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	agL = m.G9
	agM = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(agM)+uint32(_consts[374])))
	if agK != agL {
		goto gA
	}
	agN = m.Env.PyDict_SetItem(m, c, B1, ak)
	a = m.M
	B2 = agN
gB:
	if 0 <= B2 {
		goto gC
	}
	aM = 4228
	aN = ak
	goto x
gA:
	agO = m.Env.PyObject_SetItem(m, c, B1, ak)
	a = m.M
	B2 = agO
	goto gB
gC:
	B3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < B3 {
		goto ea
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = B4
	if B4 != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ea:
	F = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if F == 0 {
		ao = 4632
		ap = 0
		goto r
	}
	B5 = m.G1
	agP = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[252])))
	agQ = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[333])))
	agR = m.Env.PyDict_SetItem(m, F, agP, agQ)
	a = m.M
	if agR < 0 {
		goto l
	}
	B6 = m.G1
	agS = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[256])))
	agT = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[334])))
	agU = m.Env.PyDict_SetItem(m, F, agS, agT)
	a = m.M
	if agU < 0 {
		goto l
	}
	B7 = m.G1
	agV = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[257])))
	agW = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[335])))
	agX = m.Env.PyDict_SetItem(m, F, agV, agW)
	a = m.M
	if agX < 0 {
		goto l
	}
	B8 = m.G1
	agY = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[259])))
	agZ = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[336])))
	ag0 = m.Env.PyDict_SetItem(m, F, agY, agZ)
	a = m.M
	if ag0 < 0 {
		goto l
	}
	B9 = m.G1
	ag1 = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[172])))
	ag2 = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[337])))
	ag3 = m.Env.PyDict_SetItem(m, F, ag1, ag2)
	a = m.M
	if ag3 < 0 {
		goto l
	}
	Ca = m.G1
	ag4 = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[160])))
	ag5 = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[338])))
	ag6 = m.Env.PyDict_SetItem(m, F, ag4, ag5)
	a = m.M
	if ag6 < 0 {
		goto l
	}
	Cb = m.G1
	ag7 = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[162])))
	ag8 = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[339])))
	ag9 = m.Env.PyDict_SetItem(m, F, ag7, ag8)
	a = m.M
	if ag9 < 0 {
		goto l
	}
	Cc = m.G1
	aha = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[263])))
	ahb = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[340])))
	ahc = m.Env.PyDict_SetItem(m, F, aha, ahb)
	a = m.M
	if ahc < 0 {
		goto l
	}
	Cd = m.G1
	ahd = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[206])))
	ahe = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[341])))
	ahf = m.Env.PyDict_SetItem(m, F, ahd, ahe)
	a = m.M
	if ahf < 0 {
		goto l
	}
	Ce = m.G1
	ahg = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[140])))
	ahh = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[342])))
	ahi = m.Env.PyDict_SetItem(m, F, ahg, ahh)
	a = m.M
	if ahi < 0 {
		goto l
	}
	Cf = m.G1
	ahj = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[268])))
	ahk = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[343])))
	ahl = m.Env.PyDict_SetItem(m, F, ahj, ahk)
	a = m.M
	if ahl < 0 {
		goto l
	}
	Cg = m.G1
	ahm = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[269])))
	ahn = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[344])))
	aho = m.Env.PyDict_SetItem(m, F, ahm, ahn)
	a = m.M
	if aho < 0 {
		goto l
	}
	Ch = m.G1
	ahp = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[271])))
	ahq = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[345])))
	ahr = m.Env.PyDict_SetItem(m, F, ahp, ahq)
	a = m.M
	if ahr < 0 {
		goto l
	}
	Ci = m.G1
	ahs = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[272])))
	aht = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[346])))
	ahu = m.Env.PyDict_SetItem(m, F, ahs, aht)
	a = m.M
	if ahu < 0 {
		goto l
	}
	Cj = m.G1
	ahv = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[274])))
	ahw = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[347])))
	ahx = m.Env.PyDict_SetItem(m, F, ahv, ahw)
	a = m.M
	if ahx < 0 {
		goto l
	}
	Ck = m.G1
	ahy = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[275])))
	ahz = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[348])))
	ahA = m.Env.PyDict_SetItem(m, F, ahy, ahz)
	a = m.M
	if ahA < 0 {
		goto l
	}
	Cl = m.G1
	ahB = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[276])))
	ahC = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[349])))
	ahD = m.Env.PyDict_SetItem(m, F, ahB, ahC)
	a = m.M
	if ahD < 0 {
		goto l
	}
	Cm = m.G1
	ahE = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[213])))
	ahF = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[350])))
	ahG = m.Env.PyDict_SetItem(m, F, ahE, ahF)
	a = m.M
	if ahG < 0 {
		goto l
	}
	Cn = m.G1
	ahH = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[277])))
	ahI = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[351])))
	ahJ = m.Env.PyDict_SetItem(m, F, ahH, ahI)
	a = m.M
	if ahJ < 0 {
		goto l
	}
	Co = m.G1
	ahK = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[279])))
	ahL = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[352])))
	ahM = m.Env.PyDict_SetItem(m, F, ahK, ahL)
	a = m.M
	if ahM < 0 {
		goto l
	}
	Cp = m.G1
	ahN = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[208])))
	ahO = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[329])))
	ahP = m.Env.PyDict_SetItem(m, F, ahN, ahO)
	a = m.M
	if ahP < 0 {
		goto l
	}
	Cq = m.G1
	ahQ = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[280])))
	ahR = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[353])))
	ahS = m.Env.PyDict_SetItem(m, F, ahQ, ahR)
	a = m.M
	if ahS < 0 {
		goto l
	}
	Cr = m.G1
	ahT = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[217])))
	ahU = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[218])))
	ahV = m.Env.PyDict_SetItem(m, F, ahT, ahU)
	a = m.M
	if ahV < 0 {
		goto l
	}
	Cs = m.G1
	ahW = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[225])))
	ahX = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[226])))
	ahY = m.Env.PyDict_SetItem(m, F, ahW, ahX)
	a = m.M
	if ahY < 0 {
		goto l
	}
	Ct = m.G1
	ahZ = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[227])))
	ah0 = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[228])))
	ah1 = m.Env.PyDict_SetItem(m, F, ahZ, ah0)
	a = m.M
	if ah1 < 0 {
		goto l
	}
	Cu = m.G1
	ah2 = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[229])))
	ah3 = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[306])))
	ah4 = m.Env.PyDict_SetItem(m, F, ah2, ah3)
	a = m.M
	if ah4 < 0 {
		goto l
	}
	fl = m.G1
	h5 = 0
	ah5 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[375])))
	ah6 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[149])))
	ah7 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[42])))
	ah8 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[376])))
	al = Fn3795(m, fl+758112, h5, ah5, h5, ah6, ah7, ah8)
	a = m.M
	if al == h5 {
		goto l
	}
	ah9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	aia = m.G1
	aib = *(*int32)(unsafe.Add(a, uint32(aia)+uint32(_consts[285])))
	Cv = m.Env.PyObject_CallObject(m, aib, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+56)) = Cv
	if Cv == 0 {
		gk = 4632
		goto V
	}
	aic = m.G1
	aid = *(*int32)(unsafe.Add(a, uint32(aic)+uint32(_consts[80])))
	fm = Fn3791(m, aid)
	a = m.M
	if fm == 0 {
		goto dc
	}
	aie = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aie
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Cw = Fn3796(m, fm, b+52, -2147483647)
	a = m.M
	Cx = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < Cx {
		goto eb
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = Cy
	if Cy != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
eb:
	if Cw == 0 {
		goto dc
	}
	aif = *(*int32)(unsafe.Add(a, uint32(al)+56))
	*(*int32)(unsafe.Add(a, uint32(aif)+8)) = Cw
	aig = m.G1
	aih = *(*int32)(unsafe.Add(a, uint32(aig)+uint32(_consts[80])))
	dC = Fn3791(m, aih)
	a = m.M
	if dC == 0 {
		goto dd
	}
	aii = m.G1
	aij = *(*int32)(unsafe.Add(a, uint32(aii)+uint32(_consts[129])))
	fn = Fn3791(m, aij)
	a = m.M
	if fn == 0 {
		V = 4911
		W = F
		X = dC
		Y = 0
		Z = al
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fn
	Cz = Fn3796(m, dC, b+52, -2147483647)
	a = m.M
	CA = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < CA {
		goto ec
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = CB
	if CB != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ec:
	CC = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < CC {
		goto ed
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = CD
	if CD != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
ed:
	if Cz == 0 {
		goto dd
	}
	aik = *(*int32)(unsafe.Add(a, uint32(al)+56))
	*(*int32)(unsafe.Add(a, uint32(aik)+12)) = Cz
	ail = m.G1
	aim = *(*int32)(unsafe.Add(a, uint32(ail)+uint32(_consts[80])))
	dD = Fn3791(m, aim)
	a = m.M
	if dD == 0 {
		gk = 4962
		goto V
	}
	ain = m.G1
	aio = *(*int32)(unsafe.Add(a, uint32(ain)+uint32(_consts[110])))
	fo = Fn3791(m, aio)
	a = m.M
	if fo == 0 {
		h6 = 0
		k = l
		n = dD
		o = 4962
		p = F
		j = c
		q = h6
		r = h6
		s = h6
		t = h
		u = i
		v = al
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo
	CE = Fn3796(m, dD, b+52, -2147483647)
	a = m.M
	CF = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < CF {
		goto ee
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = CG
	if CG != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
ee:
	CH = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < CH {
		goto ef
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = CI
	if CI != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
ef:
	if CE == 0 {
		CJ = 0
		V = 4962
		W = F
		X = CJ
		Y = CJ
		Z = al
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = F
	aip = *(*int32)(unsafe.Add(a, uint32(al)+56))
	*(*int32)(unsafe.Add(a, uint32(aip)+16)) = CE
	aiq = m.G2
	*(*int32)(unsafe.Add(a, uint32(al)+72)) = aiq + 1981
	fp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fp {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = fp + 1
	if fp == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = fp
	if fp != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aD:
	air = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ais = m.G9
	ait = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(ait)+uint32(_consts[377])))
	if air != ais {
		goto gD
	}
	aiu = m.Env.PyDict_SetItem(m, c, CK, al)
	a = m.M
	CL = aiu
gE:
	if 0 <= CL {
		goto gF
	}
	ar = 4632
	as = 0
	at = al
	goto s
gD:
	aiv = m.Env.PyObject_SetItem(m, c, CK, al)
	a = m.M
	CL = aiv
	goto gE
gF:
	CM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < CM {
		goto eg
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = CN
	if CN != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
eg:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		ao = 5031
		ap = 0
		goto r
	}
	CO = m.G1
	aiw = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[252])))
	aix = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[253])))
	aiy = m.Env.PyDict_SetItem(m, a3, aiw, aix)
	a = m.M
	if aiy < 0 {
		goto W
	}
	CP = m.G1
	aiz = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[279])))
	aiA = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[262])))
	aiB = m.Env.PyDict_SetItem(m, a3, aiz, aiA)
	a = m.M
	if aiB < 0 {
		goto W
	}
	CQ = m.G1
	aiC = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[229])))
	aiD = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[306])))
	aiE = m.Env.PyDict_SetItem(m, a3, aiC, aiD)
	a = m.M
	if aiE < 0 {
		goto W
	}
	fq = m.G1
	h7 = 0
	aiF = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[378])))
	aiG = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[149])))
	aiH = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[42])))
	aiI = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[379])))
	a4 = Fn3795(m, fq+758128, h7, aiF, h7, aiG, aiH, aiI)
	a = m.M
	if a4 == h7 {
		goto W
	}
	aiJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	aiK = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(aiK)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = h8
	CR = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < CR {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = CR + 1
gG:
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = a3
	fr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fr {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fr + 1
	if fr == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fr
	if fr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aE:
	aiL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aiM = m.G9
	aiN = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(aiN)+uint32(_consts[380])))
	if aiL != aiM {
		goto gH
	}
	aiO = m.Env.PyDict_SetItem(m, c, CS, a4)
	a = m.M
	CT = aiO
gI:
	if 0 <= CT {
		goto gJ
	}
	fs = 0
	k = l
	n = fs
	o = 5031
	p = a4
	j = c
	q = fs
	r = fs
	s = fs
	t = h
	u = i
	v = fs
	goto b
gH:
	aiP = m.Env.PyObject_SetItem(m, c, CS, a4)
	a = m.M
	CT = aiP
	goto gI
gJ:
	CU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < CU {
		goto eh
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = CV
	if CV != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
eh:
	aiQ = m.G1
	aiR = *(*int32)(unsafe.Add(a, uint32(aiQ)+uint32(_consts[140])))
	ft = Fn3791(m, aiR)
	a = m.M
	if ft == 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aiS = m.G1
	aiT = *(*int32)(unsafe.Add(a, uint32(aiS)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aiT
	dE = Fn3796(m, ft, b+52, -2147483647)
	a = m.M
	CW = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < CW {
		goto ej
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = CX
	if CX != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
ej:
	if dE != 0 {
		goto gK
	}
	CY = 0
	ar = 5040
	as = CY
	at = CY
	goto s
ei:
	ao = 5040
	ap = 0
	goto r
gK:
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 != 0 {
		goto gL
	}
	DB = 5040
	DC = 0
gM:
	DD = 0
	bU = DB
	bV = dE
	bW = DD
	bX = DC
	bY = i
	bZ = DD
	goto B
gL:
	CZ = m.G1
	aiU = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[382])))
	aiV = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[383])))
	aiW = m.Env.PyDict_SetItem(m, a8, aiU, aiV)
	a = m.M
	if aiW < 0 {
		goto aF
	}
	C0 = m.G1
	aiX = *(*int32)(unsafe.Add(a, uint32(C0)+uint32(_consts[229])))
	aiY = *(*int32)(unsafe.Add(a, uint32(C0)+uint32(_consts[306])))
	aiZ = m.Env.PyDict_SetItem(m, a8, aiX, aiY)
	a = m.M
	if aiZ < 0 {
		goto aF
	}
	fu = m.G1
	h9 = 0
	ai0 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[384])))
	ai1 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[149])))
	ai2 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[42])))
	ai3 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[385])))
	bM = Fn3795(m, fu+758144, h9, ai0, h9, ai1, ai2, ai3)
	a = m.M
	if bM == h9 {
		goto aF
	}
	ai4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = a8
	fv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fv + 1
	if fv == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fv
	if fv != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bM
	bN = Fn3796(m, dE, b+52, -2147483647)
	a = m.M
	C1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < C1 {
		goto ek
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = C2
	if C2 != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ek:
	C3 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < C3 {
		goto el
	}
	C4 = C3 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = C4
	if C4 != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
el:
	if bN == 0 {
		goto ei
	}
	ai5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai6 = m.G9
	ai7 = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(ai7)+uint32(_consts[386])))
	if ai5 != ai6 {
		goto gN
	}
	ai8 = m.Env.PyDict_SetItem(m, c, C5, bN)
	a = m.M
	C6 = ai8
gO:
	if 0 <= C6 {
		goto gP
	}
	fw = 0
	k = l
	n = fw
	o = 5040
	p = bN
	j = c
	q = fw
	r = fw
	s = fw
	t = h
	u = i
	v = fw
	goto b
aF:
	DB = 5040
	DC = a8
	goto gM
gN:
	ai9 = m.Env.PyObject_SetItem(m, c, C5, bN)
	a = m.M
	C6 = ai9
	goto gO
gP:
	C7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < C7 {
		goto em
	}
	C8 = C7 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = C8
	if C8 != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
em:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		ao = 5069
		ap = 0
		goto r
	}
	C9 = m.G1
	aja = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[387])))
	ajb = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[388])))
	ajc = m.Env.PyDict_SetItem(m, a9, aja, ajb)
	a = m.M
	if ajc < 0 {
		goto aH
	}
	Da = m.G1
	ajd = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[229])))
	aje = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[306])))
	ajf = m.Env.PyDict_SetItem(m, a9, ajd, aje)
	a = m.M
	if ajf < 0 {
		goto aH
	}
	fx = m.G1
	ia = 0
	ajg = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[389])))
	ajh = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[149])))
	aji = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[42])))
	ajj = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[390])))
	ba = Fn3795(m, fx+758160, ia, ajg, ia, ajh, aji, ajj)
	a = m.M
	if ba == ia {
		goto aH
	}
	ajk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+76)) = a9
	fy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fy {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fy + 1
	if fy == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fy
	if fy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aI:
	ajl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajm = m.G9
	ajn = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(ajn)+uint32(_consts[186])))
	if ajl != ajm {
		goto gQ
	}
	ajo = m.Env.PyDict_SetItem(m, c, Db, ba)
	a = m.M
	Dc = ajo
gR:
	if 0 <= Dc {
		goto gS
	}
	ib = 0
	bU = 5069
	bV = ba
	bW = ib
	bX = ib
	bY = i
	bZ = ib
	goto B
aH:
	fE = 0
	k = l
	n = fE
	o = 5069
	p = a9
	j = c
	q = fE
	r = fE
	s = fE
	t = h
	u = i
	v = fE
	goto b
gQ:
	ajp = m.Env.PyObject_SetItem(m, c, Db, ba)
	a = m.M
	Dc = ajp
	goto gR
gS:
	Dd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Dd {
		goto en
	}
	De = Dd + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = De
	if De != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
en:
	bb = m.Env.PyDict_New(m)
	a = m.M
	if bb == 0 {
		ao = 5115
		ap = 0
		goto r
	}
	Df = m.G1
	ajq = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[391])))
	ajr = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[392])))
	ajs = m.Env.PyDict_SetItem(m, bb, ajq, ajr)
	a = m.M
	if ajs < 0 {
		goto aJ
	}
	Dg = m.G1
	ajt = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[229])))
	aju = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[306])))
	ajv = m.Env.PyDict_SetItem(m, bb, ajt, aju)
	a = m.M
	if ajv < 0 {
		goto aJ
	}
	fz = m.G1
	ic = 0
	ajw = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[393])))
	ajx = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[149])))
	ajy = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[42])))
	ajz = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[394])))
	bc = Fn3795(m, fz+758176, ic, ajw, ic, ajx, ajy, ajz)
	a = m.M
	if bc == ic {
		goto aJ
	}
	ajA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = bb
	fA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fA {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fA + 1
	if fA == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fA
	if fA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aK:
	ajB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajC = m.G9
	ajD = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(ajD)+uint32(_consts[395])))
	if ajB != ajC {
		goto gT
	}
	ajE = m.Env.PyDict_SetItem(m, c, Dh, bc)
	a = m.M
	Di = ajE
gU:
	if 0 <= Di {
		goto gV
	}
	fB = 0
	k = l
	n = fB
	o = 5115
	p = bc
	j = c
	q = fB
	r = fB
	s = fB
	t = h
	u = i
	v = fB
	goto b
aJ:
	id = 0
	bU = 5115
	bV = bb
	bW = id
	bX = id
	bY = i
	bZ = id
	goto B
gT:
	ajF = m.Env.PyObject_SetItem(m, c, Dh, bc)
	a = m.M
	Di = ajF
	goto gU
gV:
	Dj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < Dj {
		goto eo
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = Dk
	if Dk != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
eo:
	ajG = m.G1
	ajH = *(*int32)(unsafe.Add(a, uint32(ajG)+uint32(_consts[145])))
	bj = Fn3809(m, l, ajH, h, c)
	a = m.M
	if bj == 0 {
		ao = d7
		ap = 0
		goto r
	}
	ajI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	Fn3810(m, i, bj)
	a = m.M
	Dl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Dl {
		goto ep
	}
	Dm = Dl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Dm
	if Dm != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ep:
	Dn = 0
	Do = m.G1
	ajJ = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[42])))
	ajK = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[145])))
	ajL = m.Env.PyDict_SetItem(m, ajJ, ajK, bj)
	a = m.M
	if !(Dn <= ajL) {
		fC = 0
		k = l
		n = fC
		o = d7
		p = bj
		j = c
		q = fC
		r = fC
		s = fC
		t = h
		u = Dn
		v = fC
		goto b
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Dp {
		goto eq
	}
	Dq = Dp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Dq
	if Dq != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
eq:
	Dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Dr {
		goto er
	}
	Ds = Dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Ds
	if Ds != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
er:
	Dt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Dt {
		goto es
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Du
	if Du != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
es:
	Dv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Dv {
		goto et
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Dw
	if Dw != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
et:
	dF = m.Env.PyDict_New(m)
	a = m.M
	if dF == 0 {
		goto m
	}
	Dx = 0
	Dy = m.G1
	ajM = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[42])))
	ajN = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[396])))
	ajO = m.Env.PyDict_SetItem(m, ajM, ajN, dF)
	a = m.M
	if !(Dx <= ajO) {
		fD = 0
		gK = fD
		gL = b
		gM = fD
		gN = 1
		gO = Dx
		gP = fD
		gQ = fD
		gR = fD
		gS = dF
		goto e5
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < Dz {
		be = b
		goto A
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = DA
	if DA != 0 {
		be = b
		goto A
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	be = b
	goto A
ey:
	ajW = m.Env.PyErr_Occurred(m)
	a = m.M
	if ajW != 0 {
		be = d
		goto A
	}
	ajX = m.G1
	ajY = m.G3
	ajZ = *(*int32)(unsafe.Add(a, uint32(ajY)))
	m.Env.PyErr_SetString(m, ajZ, ajX+21095)
	a = m.M
	be = d
	goto A
eA:
	Fa = 0
	goto eB
}
